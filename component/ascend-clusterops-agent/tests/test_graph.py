#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026 Huawei Technologies Co., Ltd
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================

"""chat.graph：ReAct 图装配与流式事件。

覆盖 `create_agent` 收到的模型、工具对象、系统提示词、checkpointer 与图名；每轮只送入新的
用户消息（历史保存在 checkpointer 中）。事件序列的逐帧断言见 test_stream_api.py。
"""

from __future__ import annotations

import asyncio

import pytest
from langchain_core.messages import AIMessageChunk, HumanMessage

from agent_core.chat import events
from agent_core.chat import graph as graph_mod


class FakeTools:
    """build_graph 需要的两件事：工具对象与系统提示词。"""

    def as_langchain_tools(self):
        return ["tool-object"]

    def system_prompt(self):
        return "SYSTEM"


class FakeLLM:
    """普通模型替身：工具由 create_agent 自行绑定，此处不做绑定。"""


@pytest.mark.parametrize("with_memory", [True, False], ids=["with-memory", "no-memory"])
def test_build_graph_wires_model_tools_and_memory(monkeypatch, with_memory):
    """模型、工具集、系统提示词、checkpointer 与图名都交给 create_agent（记忆可有可无）。"""
    captured = {}

    def fake_create(model, tools, **kwargs):
        captured["model"] = model
        captured["tools"] = tools
        captured.update(kwargs)
        return "GRAPH"

    monkeypatch.setattr(graph_mod, "create_agent", fake_create)
    llm = FakeLLM()
    memory = object() if with_memory else None
    assert graph_mod.build_graph(llm, FakeTools(), memory) == "GRAPH"
    assert captured["model"] is llm
    assert captured["tools"] == ["tool-object"]
    assert captured["checkpointer"] is memory
    assert captured["name"] == "clusterops-react"
    assert captured["system_prompt"] == "SYSTEM"


class FakeStreamGraph:
    """编译后图的替身：经本轮队列发出两帧工具事件，随后发出两段文本。"""

    def __init__(self, queue=None):
        self.calls = []
        self.queue = queue

    async def astream(self, state, config=None, stream_mode=None):
        self.calls.append({"state": state, "config": config, "stream_mode": stream_mode})
        if self.queue is not None:
            await self.queue.put((events.EVENT_TOOL_CALL, {"name": "faulty_device", "args": {"node": "node-1"}}))
            await self.queue.put((events.EVENT_TOOL_RESULT, {"name": "faulty_device", "output": "9 条故障记录"}))
        yield (AIMessageChunk(content="你"), {"langgraph_node": "agent"})
        yield (AIMessageChunk(content="好"), {"langgraph_node": "agent"})


async def _drain(session_id="s-1", message="哪些卡有故障"):
    """跑一轮对话；队列在事件循环内部创建（3.9 会提前绑定 asyncio 对象）。"""
    queue = asyncio.Queue()
    graph = FakeStreamGraph(queue)
    frames = [item async for item in graph_mod.astream_chat_events(graph, session_id, message, queue)]
    return frames, graph


def test_astream_passes_thread_id_and_only_the_new_message():
    _frames, graph = asyncio.run(_drain(session_id="s-42", message="你好"))
    call = graph.calls[0]
    assert call["config"]["configurable"]["thread_id"] == "s-42"
    assert call["config"]["recursion_limit"] == graph_mod.RECURSION_LIMIT
    assert call["stream_mode"] == "messages"
    assert [type(m) for m in call["state"]["messages"]] == [HumanMessage]
    assert call["state"]["messages"][0].content == "你好"


def test_closing_the_stream_early_is_clean():
    """客户端中途断开时 aclose 不得抛异常：必须等 chunk_task 收尾再关流，否则 aclose 的
    RuntimeError 会盖住 provider 的真实异常。
    """

    class SlowStreamGraph:
        """模型尚未产出：astream 迟迟不给第一帧，chunk_task 因此阻塞在 __anext__ 上。"""

        async def astream(self, state, config=None, stream_mode=None):
            await asyncio.sleep(5)
            yield (AIMessageChunk(content="迟到的回答"), {"langgraph_node": "agent"})

    async def scenario():
        queue = asyncio.Queue()
        stream = graph_mod.astream_chat_events(SlowStreamGraph(), "s-9", "哪些卡有故障", queue)
        # py3.9 没有内置 anext，因此显式调用 __anext__
        consumer = asyncio.ensure_future(stream.__anext__())  # pylint: disable=unnecessary-dunder-call
        await asyncio.sleep(0.2)  # 使内部那次 __anext__ 真正开始执行
        consumer.cancel()  # 客户端断开 → 消费方被取消 → 生成器 finally 分支收尾
        with pytest.raises(asyncio.CancelledError):
            await consumer

    asyncio.run(scenario())


def test_the_system_prompt_reaches_the_model_exactly_once():
    """多轮对话里系统提示词只注入一次，且历史逐轮累积完整。"""
    from langchain_core.messages import AIMessage, SystemMessage
    from langgraph.checkpoint.memory import MemorySaver

    from agent_core.adapters.tool_adapter import ToolAdapter
    from agent_core.chat.skill_loader import SkillLoader
    from agent_core.chat.tool_control import AgentTools, ToolControl
    from tests.fixtures.offline_model import ScriptedModel  # 共享的离线模型替身

    # 使用真实的工具接缝：create_agent 以真实工具对象构建工具节点
    toolbox = AgentTools(adapter=ToolAdapter(), control=ToolControl(), skills=SkillLoader())
    model = ScriptedModel(responses=[AIMessage(content="第一轮的回答"), AIMessage(content="记得")])
    graph = graph_mod.build_graph(model, toolbox, MemorySaver())

    async def two_turns():
        for message in ("第一问", "第二问"):
            async for _ in graph.astream(
                {"messages": [HumanMessage(content=message)]},
                {"configurable": {"thread_id": "s-once"}, "recursion_limit": graph_mod.RECURSION_LIMIT},
                stream_mode="messages",
            ):
                pass

    asyncio.run(two_turns())
    assert model.seen, "the model was never called"
    for call_index, messages in enumerate(model.seen):
        systems = [m for m in messages if isinstance(m, SystemMessage)]
        assert len(systems) == 1, f"call {call_index} saw {len(systems)} system messages"
        assert systems[0].content == toolbox.system_prompt()
    # 历史完整：第二轮携带上一轮的问答与新问题
    second = [type(m).__name__ for m in model.seen[-1]]
    assert second == ["SystemMessage", "HumanMessage", "AIMessage", "HumanMessage"]
