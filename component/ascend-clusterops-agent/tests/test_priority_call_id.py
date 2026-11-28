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

"""Check that the WebUI assigns a tool result to the card for that invocation."""

import shutil
import subprocess
from pathlib import Path

import pytest


BROWSER = r"""
import assert from "node:assert/strict";
import { createAssistantTurn } from "./views/chat.js";

class Element {
  constructor() {
    this.children = [];
    this.classList = { add() {}, remove() {} };
  }
  appendChild(child) { this.children.push(child); }
  insertBefore(child, before) { this.children.splice(this.children.indexOf(before), 0, child); }
  addEventListener() {}
  find(className) {
    if (this.className === className) return this;
    for (const child of this.children) {
      const match = child.find(className);
      if (match) return match;
    }
  }
}
globalThis.document = { createElement: () => new Element() };
const flow = new Element();
const turn = createAssistantTurn(flow);
const start = (name, id, job) => turn.addToolCall({ name, call_id: id, args: { job } });
const finish = (name, id, output) => turn.setToolResult({ name, call_id: id, output });
const cards = () => flow.find("msg-tools-list").children;
const summaries = () => cards().map(card => card.find("tool-summary").textContent);

start("task_status", "a", "task-a");
start("task_status", "b", "task-b");
assert.deepEqual(cards().map(card => JSON.parse(card.find("tool-args").textContent).job), ["task-a", "task-b"]);
const waiting = summaries()[0];
finish("task_status", "b", "B failed");
assert.deepEqual(summaries(), [waiting, "B failed"]);

finish("task_status", "unknown-id", "unknown");
finish("diagnose", "a", "wrong name");
assert.deepEqual(summaries(), [waiting, "B failed"]);

start("task_status", undefined, "old-task");
finish("task_status", undefined, "old result");
assert.deepEqual(summaries(), [waiting, "B failed", "old result"]);

finish("task_status", "b", "duplicate result");
finish("task_status", "a", "A succeeded");
assert.deepEqual(summaries(), ["A succeeded", "B failed", "old result"]);
"""


@pytest.mark.skipif(shutil.which("node") is None, reason="requires Node.js")
def test_webui_matches_card_to_call(tmp_path):
    ui = Path(__file__).resolve().parents[1] / "agent-core" / "webui"
    shutil.copytree(ui / "views", tmp_path / "views")
    (tmp_path / "package.json").write_text('{"type":"module"}', encoding="utf-8")
    runner = tmp_path / "run.mjs"
    runner.write_text(BROWSER, encoding="utf-8")
    subprocess.run([shutil.which("node"), str(runner)], check=True, timeout=30)
