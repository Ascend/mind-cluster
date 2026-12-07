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

"""POST /chat/stream：单轮 SSE 的线上契约（降级路径一律返回 200）。"""

from __future__ import annotations

import asyncio
import json

import pytest
from fastapi import FastAPI
from fastapi.testclient import TestClient
from langchain_core.messages import AIMessageChunk

from agent_core.api import stream_api
from agent_core.chat import events, prompts

SESSION_ID_MAX = stream_api.SESSION_ID_MAX_CHARS
# 消息上限按 UTF-8 字节数计算，该字符数的中文消息即会越界。
OVER_BUDGET_MESSAGE = "好" * (stream_api.CHAT_TEXT_MAX_BYTES // 3 + 1)


class FakeTools:
    """工具接缝的替身；with_emitter 用于捕获本轮的发布函数。"""

    def __init__(self, emitter=None):
        self.emitter = emitter

    def with_emitter(self, emitter):
        return FakeTools(emitter)

    def as_langchain_tools(self):
        return []

    def system_prompt(self):
        return "SYSTEM"


class FakeGraph:
    """编译后图的替身：先执行一轮工具调用，再输出两段文本。

    工具事件经由端点注入工具箱的发布函数发出，与真实 RegistryTool 使用的通道一致。
    """

    def __init__(self, emitter=None):
        self.emitter = emitter

    async def astream(self, state, config=None, stream_mode=None):
        if self.emitter is not None:
            await self.emitter(events.EVENT_TOOL_CALL, {"name": "faulty_device", "args": {"node": ["n1"]}})
            await self.emitter(events.EVENT_TOOL_RESULT, {"name": "faulty_device", "output": "9 条"})
        yield (AIMessageChunk(content="共"), {"langgraph_node": "agent"})
        yield (AIMessageChunk(content="9 条"), {"langgraph_node": "agent"})


def make_client():
    app = FastAPI()
    app.include_router(stream_api.router)
    return TestClient(app)


def frames_of(body: str):
    """将 SSE 响应体解析为 [(event, payload)]，丢弃注释帧。"""
    parsed = []
    for raw in body.split("\n\n"):
        event = ""
        data = []
        for line in raw.splitlines():
            if line.startswith("event:"):
                event = line[6:].strip()
            elif line.startswith("data:"):
                data.append(line[5:].strip())
        if event:
            parsed.append((event, json.loads(data[0]) if data else {}))
    return parsed


def test_stream_without_a_model_is_start_error_done_with_http_200():
    stream_api.init_stream(lambda: None, FakeTools(), None)
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-1", "message": "你好"})
    assert response.status_code == 200
    assert response.headers["content-type"].startswith("text/event-stream")
    names = [name for name, _payload in frames_of(response.text)]
    assert names == [events.EVENT_START, events.EVENT_ERROR, events.EVENT_DONE]
    payload = dict(frames_of(response.text)[1][1])
    # 无模型提示与页面占位符是同一句话，只能有一处字面（prompts.GUIDANCE_TEXT）
    assert payload["message"] == prompts.GUIDANCE_TEXT


def _broken_llm():
    raise RuntimeError("malformed llm-secret")


def _broken_graph(llm, toolbox, memory):
    raise ValueError("graph validation failed")


@pytest.mark.parametrize("seam", ["llm-provider", "graph-build"])
def test_a_broken_build_seam_degrades_to_sse_frames_not_a_500(monkeypatch, seam):
    """模型探测或执行图构建抛错时，本轮仍以 200 + start/error/done 收尾，不出 500 页面。"""
    if seam == "llm-provider":
        stream_api.init_stream(_broken_llm, FakeTools(), None)
    else:
        stream_api.init_stream(object, FakeTools(), None)
        monkeypatch.setattr(stream_api, "build_graph", _broken_graph)
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-1", "message": "你好"})
    assert response.status_code == 200
    assert response.headers["content-type"].startswith("text/event-stream")
    names = [name for name, _payload in frames_of(response.text)]
    assert names == [events.EVENT_START, events.EVENT_ERROR, events.EVENT_DONE]
    assert "本轮处理未能启动" in dict(frames_of(response.text)[1][1])["message"]


def test_stream_translates_a_turn_into_the_event_sequence(monkeypatch):
    stream_api.init_stream(object, FakeTools(), None)
    monkeypatch.setattr(stream_api, "build_graph", lambda llm, toolbox, memory: FakeGraph(toolbox.emitter))
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-1", "message": "哪些卡有故障"})
    frames = frames_of(response.text)
    assert [name for name, _payload in frames] == [
        events.EVENT_START,
        events.EVENT_TOOL_CALL,
        events.EVENT_TOOL_RESULT,
        events.EVENT_TOKEN,
        events.EVENT_TOKEN,
        events.EVENT_DONE,
    ]
    assert frames[0][1] == {"session_id": "s-1"}
    assert "".join(payload["text"] for name, payload in frames if name == events.EVENT_TOKEN) == "共9 条"
    assert frames[-1][1] == {}


@pytest.mark.parametrize(
    "error",
    [
        RuntimeError("model exploded\nTraceback (most recent call last)"),
        asyncio.CancelledError(),
    ],
    ids=["graph-error", "internal-cancel"],
)
def test_graph_failures_end_with_error_and_done_without_truncation(monkeypatch, error):
    """图抛错（含内部任务被取消）经泵转交后，本轮仍以 error+done 收尾，不得静默截断。"""

    class BrokenGraph:
        async def astream(self, state, config=None, stream_mode=None):
            raise error
            yield  # pylint: disable=unreachable  # pragma: no cover 保持其为异步生成器

    stream_api.init_stream(object, FakeTools(), None)
    monkeypatch.setattr(stream_api, "build_graph", lambda llm, toolbox, memory: BrokenGraph())
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-1", "message": "你好"})
    frames = frames_of(response.text)
    assert [name for name, _payload in frames] == [events.EVENT_START, events.EVENT_ERROR, events.EVENT_DONE]
    assert frames[1][1]["message"].startswith("模型服务不可用")
    assert "Traceback" not in frames[1][1]["message"]


@pytest.mark.parametrize(
    "error_kind",
    ["langgraph-recursion-error", "bare-recursion-error"],
)
def test_stream_turns_too_many_steps_into_the_step_ceiling_message(monkeypatch, error_kind):
    """模型反复调用工具时，本轮以「超出最大推理步数」结束，不得长时间无响应。

    langgraph 以 GraphRecursionError 表示超出步数，两代版本的类名差异均由类名判定兼容；
    内部异常替换为可读提示，并照常补发 done（done 有且仅有一帧）。
    """
    # pylint: disable=unreachable,unnecessary-lambda  # 假图靠 yield 保生成器，补丁用 lambda
    from langgraph.errors import GraphRecursionError

    error = (
        GraphRecursionError("Recursion limit of 25 reached without hitting a stop condition")
        if error_kind == "langgraph-recursion-error"
        else RecursionError("deep")
    )

    class LoopingGraph:
        async def astream(self, state, config=None, stream_mode=None):
            raise error
            yield  # pragma: no cover 保持其为异步生成器

    stream_api.init_stream(lambda: object(), FakeTools(), None)
    monkeypatch.setattr(stream_api, "build_graph", lambda llm, toolbox, memory: LoopingGraph())
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-1", "message": "一直调用工具"})
    frames = frames_of(response.text)
    assert [name for name, _payload in frames] == [events.EVENT_START, events.EVENT_ERROR, events.EVENT_DONE]
    assert frames[1][1]["message"].startswith("本轮超出最大推理步数")


def test_a_silent_gap_longer_than_the_heartbeat_yields_heartbeats_not_truncation(monkeypatch):
    """空档超过心跳间隔时必须发保活帧，且空档之后的 token 一个都不能丢。"""

    class SlowGapGraph:
        def __init__(self, emitter):
            self.emitter = emitter

        async def astream(self, state, config=None, stream_mode=None):
            yield (AIMessageChunk(content="第一"), {"langgraph_node": "agent"})
            await asyncio.sleep(0.15)
            yield (AIMessageChunk(content="段"), {"langgraph_node": "agent"})

    stream_api.init_stream(object, FakeTools(), None)
    monkeypatch.setattr(stream_api, "build_graph", lambda llm, toolbox, memory: SlowGapGraph(toolbox.emitter))
    monkeypatch.setattr(events, "HEARTBEAT_SECONDS", 0.05)
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-gap", "message": "慢工具期间请保活"})
    names = [name for name, _payload in frames_of(response.text)]
    assert names[0] == events.EVENT_START and names[-1] == events.EVENT_DONE
    assert events.EVENT_ERROR not in names
    # 心跳为 SSE 注释帧，会被 frames_of 丢弃：改为断言原始响应体，确认空档期内确实发出保活帧
    assert response.text.count(events.HEARTBEAT_FRAME) >= 1
    tokens = "".join(payload["text"] for name, payload in frames_of(response.text) if name == events.EVENT_TOKEN)
    assert tokens == "第一段"  # 空档后的第二个 token 必须保留（若被截断则只剩「第一」）


def test_the_run_ceiling_is_reachable_and_answers_with_the_timeout_error(monkeypatch):
    """整轮 deadline 仅统计等待队列的时间，到点必须发出超时 error 帧，不得无限等待。"""

    class StuckGraph:
        def __init__(self, emitter):
            self.emitter = emitter

        async def astream(self, state, config=None, stream_mode=None):
            await asyncio.sleep(1.0)
            yield (AIMessageChunk(content="到不了"), {"langgraph_node": "agent"})
            raise AssertionError("deadline must cut the turn before this streams")

    stream_api.init_stream(object, FakeTools(), None)
    monkeypatch.setattr(stream_api, "build_graph", lambda llm, toolbox, memory: StuckGraph(toolbox.emitter))
    monkeypatch.setattr(events, "HEARTBEAT_SECONDS", 0.02)
    monkeypatch.setattr(stream_api, "RUN_TIMEOUT_SECONDS", 0.08)
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-stuck", "message": "卡住的整轮"})
    frames = frames_of(response.text)
    assert [name for name, _payload in frames] == [events.EVENT_START, events.EVENT_ERROR, events.EVENT_DONE]
    assert frames[1][1]["message"].startswith("本轮处理超时")


@pytest.mark.parametrize(
    "session_id",
    ["a" * (SESSION_ID_MAX + 1), "中文", "a" * (SESSION_ID_MAX - 1) + "\n"],
    ids=["too-long", "non-whitelisted-char", "trailing-newline"],
)
def test_invalid_session_id_is_422(session_id):
    """超长、非白名单字符和带换行的 session key 一律 422（键要进日志与 checkpointer）。"""
    stream_api.init_stream(lambda: None, FakeTools(), None)
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": session_id, "message": "你好"})
    assert response.status_code == 422


def test_message_over_the_byte_budget_is_422():
    stream_api.init_stream(lambda: None, FakeTools(), None)
    client = make_client()
    response = client.post("/chat/stream", json={"session_id": "s-1", "message": OVER_BUDGET_MESSAGE})
    assert response.status_code == 422
