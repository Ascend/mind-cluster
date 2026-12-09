#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2025 Huawei Technologies Co., Ltd.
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
# f-string logging and exit() are used widely in the whole repository, keep them for consistency
# pylint: disable=logging-fstring-interpolation
import json
import time
import queue
import uuid

from dataclasses import asdict
from taskd.python.utils.log import run_log
from taskd.python.toolkit.fault_checker.fault_check import grace_exit_pids, stop_pids
from taskd.python.framework.agent.base_agent.agent_network import (
    get_message_manager,
    network_send_message,
    get_msg_network_instance,
)
from taskd.python.framework.common.type import MsgBody, MessageInfo
from taskd.python.framework.common.utils import get_report_fault_timeout
from taskd.python.toolkit.constants import constants


DEFAULT_DST = {"role": "Mgr", "server_rank": "0", "process_rank": "-1"}


DEFAULT_MSG_TYPE = "DEFAULT"
STATUS_MSG_TYPE = "STATUS"


class BaseAgent:
    """
    BaseAgent manages the lifecycle of the training process,
    including monitoring, starting, and stopping the training process.
    At the same time, respond to the manager's message instructions to complete fault recovery.
    """

    def __init__(self):
        self.node_rank = -1
        self.local_world_size = 0
        self.local_rank = []
        self.pids = {}
        self.local_fault_rank = []
        self._func_map = {}
        self.command_map = {}
        self.network_config = None
        self.msg_queue = queue.Queue()
        self.report_fault_time = None

    def register_callbacks(self, operator, func):
        self._func_map[operator] = func

    def check_new_fault(self, fault_ranks: list) -> bool:
        return not sorted(self.local_fault_rank) == sorted(fault_ranks)

    def initialize_workers(self, msg):
        raise NotImplementedError

    def stop_workers(self, msg):
        raise NotImplementedError

    def exit_agent(self, msg):
        raise NotImplementedError

    def restart_workers(self, msg):
        raise NotImplementedError

    def handle_message(self):
        while not self.msg_queue.empty():
            try:
                item = self.msg_queue.get_nowait()
            except queue.Empty:
                return
            self.command_map.get(item.code)(item)

    def grace_exit(self, msg):
        run_log.info(f'receive {msg.msg_type} command, start to grace exit workers')
        try:
            grace_exit_pids(self.pids)
        except Exception as e:
            run_log.error(f'grace_exit encountered an exception: {e}')
        finally:
            stop_pids(self.pids)

    def send_message_to_manager(self, command, code, report_info, extension: dict = None):
        if isinstance(report_info, str):
            report_json = report_info
        else:
            report_json = json.dumps(asdict(report_info))
        msg_body = MsgBody(
            msg_type=command,
            code=code,
            message=report_json,
            extension=extension if extension is not None else {},
        )
        body_json = json.dumps(asdict(msg_body))
        msg_info = MessageInfo(uuid=str(uuid.uuid4()), biz_type=DEFAULT_MSG_TYPE, dst=DEFAULT_DST, body=body_json)
        network_send_message(msg_info, code)

    def register_to_manager(self):
        """Register agent to taskd manager, must be called before reporting any business message."""
        msg_manager = get_message_manager()
        msg_manager.register(self.network_config.pos.server_rank)

    def check_network(self):
        time_cost = 0
        while True:
            if time_cost > constants.INIT_NETWORK_TIMEOUT:
                run_log.error('waiting for message manager timeout')
                raise ValueError("failed to initialized agent network, initialization message_manager timeout")
            if get_msg_network_instance() is None:
                run_log.info('waiting for message manager')
                time.sleep(1)
                time_cost += 1
                continue
            run_log.info('message manager is ready')
            break

    def is_report_timeout(self) -> bool:
        if self.report_fault_time is None:
            return False
        timeout = get_report_fault_timeout()
        if timeout == constants.REPORT_FAULT_TIMEOUT_DISABLED:
            return False
        current_time = time.time()
        elapsed_time = current_time - self.report_fault_time
        if elapsed_time > timeout:
            run_log.error(f'Fault report timeout after {elapsed_time:.2f}s (limit: {timeout}s)')
            return True
        return False
