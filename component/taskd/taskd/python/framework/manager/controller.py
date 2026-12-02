#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2025. Huawei Technologies Co.,Ltd. All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================
import ctypes
import json
import os
import threading
import time
from dataclasses import dataclass, field, asdict
from typing import Dict

from taskd.python.cython_api import cython_api
from taskd.python.framework.common.utils import get_hccl_switch_nic_timeout
from taskd.python.toolkit.constants import constants
from taskd.python.utils.log import run_log
from mindio_ttp.controller_ttp import (
    tft_init_controller,
    tft_start_controller,
    tft_notify_controller_dump,
    tft_notify_controller_stop_train,
    tft_register_mindx_callback,
    tft_notify_controller_on_global_rank,
    tft_notify_controller_change_strategy,
    tft_destroy_controller,
)

# Compatibility handling: tft_notify_controller_prepare_action may not exist in some versions
try:
    from mindio_ttp.controller_ttp import tft_notify_controller_prepare_action
except (ImportError, AttributeError) as ex:
    run_log.warning(
        "Failed to import tft_notify_controller_prepare_action, current version may not support this method: %s", ex
    )
    tft_notify_controller_prepare_action = None


def _compatible_prepare_action(action, fault_ranks):
    run_log.warning(
        "tft_notify_controller_prepare_action is not supported in current version, "
        "skipping execution. action=%s, fault_ranks=%s",
        action,
        fault_ranks,
    )


# Select function based on whether tft_notify_controller_prepare_action was successfully imported
_prepare_action_func = (
    tft_notify_controller_prepare_action
    if tft_notify_controller_prepare_action is not None
    else _compatible_prepare_action
)

action_func_map = {
    constants.SAVE_AND_EXIT: tft_notify_controller_dump,
    constants.STOP_TRAIN: tft_notify_controller_stop_train,
    constants.PAUSE_TRAIN: tft_notify_controller_stop_train,
    constants.ON_GLOBAL_RANK: tft_notify_controller_on_global_rank,
    constants.CHANGE_STRATEGY: tft_notify_controller_change_strategy,
    constants.HOT_SWITCH: _prepare_action_func,
    constants.STOP_SWITCH: _prepare_action_func,
    constants.NEW_POD_RUNNING: _prepare_action_func,
}

# The manager plugins (such as the job rescheduling plugin) may send the destroy action repeatedly for
# one killMaster signal, while each destroy rebuilds the controller singleton. Keep the destroy state
# here so that the destroy action takes effect only once, and is retried only when the last attempt failed.
_controller_lock = threading.Lock()
_controller_destroyed = False


@dataclass
class ControllerMessage:
    action: str
    code: int
    msg: str
    strategy: str
    params: str
    timeout: int
    actions: list = field(default_factory=list)
    strategy_list: list = field(default_factory=list)
    fault_ranks: Dict[int, int] = field(default_factory=dict)


class CallBackFuncs:
    def __init__(self):
        self.callback_func_dict = {
            constants.REPORT_FAULT_RANKS_CALLBACK: report_process_fault,
            constants.STOP_COMPLETE_CALLBACK: report_stop_complete,
            constants.REPORT_STRATEGIES_CALLBACK: report_recover_strategy,
            constants.REPORT_RESULT_CALLBACK: report_recover_status,
        }


def reset_controller_destroy_state():
    """Clear the destroyed state because a new tft controller is about to be created."""
    global _controller_destroyed
    with _controller_lock:
        _controller_destroyed = False


def destroy_controller_once():
    """Destroy the tft controller once, retry only when the last destroy attempt failed."""
    global _controller_destroyed
    with _controller_lock:
        if _controller_destroyed:
            run_log.debug("mindio controller has been destroyed, skip destroy action")
            return
        run_log.info("destroy mindio controller")
        try:
            ret = tft_destroy_controller()
        except Exception as e:
            run_log.error("destroy mindio controller failed, err: %s", e)
            return
        if ret:
            run_log.error("destroy mindio controller failed, ret: %s, will retry next time", ret)
            return
        _controller_destroyed = True


def init_controller():
    register_callback_func()
    run_log.info("will init mindio controller")
    world_size = os.getenv(constants.WORLD_SIZE) or os.getenv(constants.MS_WORKER_NUM)
    process_recover = os.getenv(constants.PROCESS_RECOVER)
    process_recover = process_recover == "on"

    elastic_training = False
    high_availability_strategy = os.getenv(constants.HIGH_AVAILABILITY_STRATEGY)
    if high_availability_strategy:
        strategy_list = high_availability_strategy.split(',')
        if constants.ELASTIC_TRAINING in strategy_list:
            elastic_training = True

    if world_size is None:
        run_log.error("init mindio controller failed, world_size: %s", world_size)
        raise ValueError
    server_addr = os.getenv(constants.POD_IP)
    ttp_port = os.getenv(constants.TTP_PORT)
    if server_addr is None or ttp_port is None:
        run_log.error(
            "start_mindio_controller failed, server_addr(POD_IP): %s, ttp_port(TTP_PORT):%s"
            " if POD_IP/TTP_PORT is None, please add environment variables in yaml"
            " by referring to the document.",
            server_addr,
            ttp_port,
        )
        raise ValueError

    run_log.info(
        "init mindio controller info: world_size:%s, process_recover:%s, downgrade_train:%s "
        "start mindio controller info: server_addr:%s, ttp_port:%s",
        int(world_size),
        process_recover,
        elastic_training,
        server_addr,
        int(ttp_port),
    )
    try:
        tft_init_controller(
            constants.MINDX_START_CONTROLLER_RANK, int(world_size), False, process_recover, elastic_training
        )
        # A new controller has been created, so the next destroy action must reach the native API again.
        reset_controller_destroy_state()
        tft_start_controller(server_addr, int(ttp_port), False, "")
    except Exception as e:
        run_log.error("init mindio/start mindio controller failed, Exception: %s", e)


def register_callback_func():
    callback = CallBackFuncs()
    for key, value in callback.callback_func_dict.items():
        rsp = tft_register_mindx_callback(key, value)
        if rsp != 0:
            run_log.error("Callback fun register failed, action:%s, func:%s", key, value)


def backend_send_callback(data_ptr) -> int:
    try:
        data_str = ctypes.cast(data_ptr, ctypes.c_char_p).value.decode('utf-8')
        run_log.info("manager recv data: %s", data_str)
        data_json = json.loads(data_str)
        if data_json is None:
            run_log.error("manager recv data is None")
            return 1
        fault_ranks = data_json.get("fault_ranks", {})
        msg_fault_ranks = {}
        for key, value in fault_ranks.items():
            try:
                msg_fault_ranks[int(key)] = int(value)
            except (ValueError, TypeError) as e:
                run_log.error("Invalid fault_rank key-value pair: %s=%s, error: %s", key, value, e)
                return 1
        data = ControllerMessage(
            actions=data_json.get("actions", []),
            action=data_json.get("action", ""),
            code=data_json.get("code", 0),
            msg=data_json.get("msg", ""),
            strategy=data_json.get("strategy", ""),
            strategy_list=data_json.get("strategy_list", []),
            fault_ranks=msg_fault_ranks,
            params=data_json.get("params", ""),
            timeout=data_json.get("timeout", 0),
        )
    except Exception as e:
        run_log.error("backend_callback parse message failed, reason: %s", e)
        return 1
    run_log.info("manager receive data: %s", data)
    for action in data.actions:
        send_msg_to_controller(action, data)
    return 0


def send_msg_to_controller(action, data):
    if action == constants.RESTARTCONTROLLER:
        restart_controller()
        return
    if action == constants.DESTRYCONTROLLER:
        destroy_controller_once()
        return

    try:
        run_log.info("do action %s, data=%s", action, data)
        func = action_func_map.get(action)
        if func is None:
            raise ValueError(f"action {action} unregistered")
        if action == 'save_and_exit':
            func()
        elif action == "pause_train":
            timeout = data.timeout
            if timeout == 0:
                timeout = get_hccl_switch_nic_timeout()
            func(data.fault_ranks, constants.STOP_TRAIN_PAUSE, timeout)
            run_log.info("will pause train, timeout=%s", timeout)
        elif action == 'stop_train':
            func(data.fault_ranks, constants.STOP_TRAIN_ABORT)
        elif action == 'on_global_rank':
            if data.timeout == 0:
                func(data.fault_ranks)
            else:
                func(data.fault_ranks, data.timeout)
        elif action == 'change_strategy':
            func(data.strategy, data.params)
        elif action == 'hot switch':
            run_log.info("notify prepare not switch, fault_rank=%s", data.fault_ranks)
            func(action, data.fault_ranks)
        elif action == 'stop switch':
            run_log.info("notify stop not switch, fault_rank=%s", data.fault_ranks)
            func(action, data.fault_ranks)
        elif action == 'new pod running':
            # only print log info
            run_log.info("new pod running")
        run_log.info("do action %s finish,  data=%s", action, data)
    except Exception as e:
        run_log.info("do action %s err, err=%s, data=%s", action, e, data)


def restart_controller():
    run_log.info("restart controller")
    destroy_controller_once()
    time.sleep(1)
    init_controller()
    run_log.info("restart controller finish")


def report_stop_complete(code: int, msg: str, fault_ranks: dict):
    run_log.info("call ReportStopComplete, msg:%s, fault_ranks=%s", msg, fault_ranks)
    message = ControllerMessage(
        actions=[],
        action="stop_complete",
        code=code,
        msg=msg,
        fault_ranks=fault_ranks,
        strategy="",
        strategy_list=[],
        params="",
        timeout=0,
    )
    controller_send_to_backend(message)


def report_recover_strategy(fault_ranks: dict, strategy_list: list):
    run_log.info("call ReportRecoverStrategy, fault_ranks:%s, strategy_list:%s", fault_ranks, strategy_list)
    message = ControllerMessage(
        actions=[],
        action="recover_strategy",
        code=0,
        msg="",
        fault_ranks=fault_ranks,
        strategy_list=strategy_list,
        strategy="",
        params="",
        timeout=0,
    )
    controller_send_to_backend(message)


def report_recover_status(code: int, msg: str, fault_ranks: dict, strategy: str):
    run_log.info("call ReportRecoverStatus, strategy: %s, msg: %s", strategy, msg)
    message = ControllerMessage(
        actions=[],
        action="recover_status",
        code=code,
        msg=msg,
        fault_ranks=fault_ranks,
        strategy=strategy,
        strategy_list=[],
        params="",
        timeout=0,
    )
    controller_send_to_backend(message)


def report_process_fault(fault_ranks: dict, fault_codes: dict = None):
    run_log.info("call ReportProcessFault, fault_ranks:%s", fault_ranks)
    message = ControllerMessage(
        actions=[],
        action="process_fault",
        code=0,
        msg="",
        fault_ranks=fault_ranks,
        strategy="",
        strategy_list=[],
        params="",
        timeout=0,
    )
    controller_send_to_backend(message)


def controller_send_to_backend(message):
    msg_json = json.dumps(asdict(message)).encode('utf-8')
    run_log.info("controller_send_to_backend msg_json: %s", msg_json)
    try:
        if cython_api.lib is None:
            run_log.error('controller_send_to_backend cython_api.lib is None')
            return
        send_func = cython_api.lib.SendMessageToBackend
        send_func.argtypes = [ctypes.c_char_p]
        send_func.restype = ctypes.c_int
        res = send_func(msg_json)
        if res != 0:
            run_log.error("controller_send_to_backend send message failed, res: %s", res)
    except Exception as e:
        run_log.error("controller_send_to_backend send message failed, error: %s", e)
    return
