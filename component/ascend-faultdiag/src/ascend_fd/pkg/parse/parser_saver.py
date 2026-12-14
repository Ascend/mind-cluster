#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2025 Huawei Technologies Co., Ltd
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
# pylint: disable=too-many-lines
import argparse
import bisect
import glob
import json
import logging
import os
import re
import shutil
import subprocess
import zipfile
from abc import ABC, abstractmethod
from dataclasses import dataclass, field
from typing import Dict, List, Type

from ascend_fd.configuration.config import CUSTOM_CONFIG_PATH
from ascend_fd.model.mindie_info import MindIEParseResult, MindIEDiagResult
from ascend_fd.pkg.customize.custom_config.config_info import get_config_info, ConfigInfo, CustomFileInfo
from ascend_fd.utils import regular_table
from ascend_fd.utils.constant.dev_log_const import HISI_LOG_DIR, SLOG_DIR, BEFORE_TASK_DIR, AFTER_TASK_DIR
from ascend_fd.utils.constant.dev_log_const import HIST_DEVICE_OS_PATH_ARRAY
from ascend_fd.utils.constant.str_const import SUPER_POD_SCENE, SLOT_INFO
from ascend_fd.utils.constant.ub_const import UB_INFO_DIR, UBCTL_DIR, UBCTL_LOG_FILE, SIDE_BEFORE, SIDE_AFTER
from ascend_fd.utils.net_tools import IPAddress
from ascend_fd.utils.regular_table import DEFAULT_GENERATION_SIGN, GENERATION_SIGN_A5, NPU_CPU_SLOT_ID_MAP
from ascend_fd.utils.status import ParamError, InnerError, PathError, FileNotExistError
from ascend_fd.utils.tool import (
    safe_walk,
    get_log_module_and_time,
    path_check,
    fd_logger,
    SERIAL_NUMBER,
    check_and_format_time_str,
    echo,
    safe_list_dir,
    safe_write_open,
    safe_read_json,
    BOARD_SERIAL_NUMBER,
    collect_parse_results,
    WORKER_MAX_NUM,
    check_symlink,
    decompress_gz,
    decompress_zip,
    decompress_tar_gz,
)

logger = logging.getLogger("FAULT_DIAG")


class BaseLogSaver(ABC):
    # the log type used to indicate it in the log
    LOG_TYPE = None
    # declare if the log has a preset directory to store
    CENTRALIZED_STORAGE_DIRECTORY = None
    # the variable name of cmd arg, which is configured in cli.py
    CMD_ARG_KEYS = None

    def __init__(self):
        self.log_map: Dict[str, List[LogInfoSaver]] = {}

    def __init_subclass__(cls, **kwargs):
        super().__init_subclass__(**kwargs)
        SaverFactory.register_saver(cls.__name__, cls)

    @property
    def is_sdk_input(self):
        return bool(self.log_map)

    @abstractmethod
    def filter_log(self, file_dir: str):
        pass

    def update_log(self, source: dict):
        """
        Update log directly from sdk source.
        :param source: data from sdk, format: {source_file: LogInfoSaver}
        """
        self.log_map.update(source)


class SaverFactory:
    __registry = {}

    @classmethod
    def register_saver(cls, saver_name: str, saver_class: type):
        if not issubclass(saver_class, BaseLogSaver):
            raise ParamError(f"{saver_class} must be a subclass of BaseLogSaver")
        cls.__registry[saver_name] = saver_class

    @classmethod
    def create_saver(cls, saver_name: str):
        saver_class = cls.__registry.get(saver_name)
        if saver_class is None:
            raise ParamError(f"Invalid saver name: {saver_name}")
        return saver_class()

    @classmethod
    def batch_create_savers(cls, saver_names):
        return [cls.create_saver(name) for name in saver_names]

    @classmethod
    def list_savers_classes(cls) -> List[Type[BaseLogSaver]]:
        return list(cls.__registry.values())

    @classmethod
    def get_saver_class(cls, saver_name: str):
        saver_class = cls.__registry.get(saver_name)
        if saver_class is None:
            raise KeyError(f"Invalid saver name: {saver_name}")
        return saver_class


class ProcessLogSaver(BaseLogSaver):
    LOG_TYPE = "process log"
    CENTRALIZED_STORAGE_DIRECTORY = "process_log"
    CMD_ARG_KEYS = ["process_log"]

    MAX_LOG_NUM = 2
    PLOG_KEY = "plog-"
    DEVICE_LOG_KEY = "device-"

    def __init__(self):
        """
        Process Log Saver
        """
        super().__init__()
        # plog save dict
        self.plog_dict = {"run": dict(), "debug": dict(), "default": dict()}

        # device log save dict
        self.device_log_dict = {"debug": dict(), "run": dict(), "default": dict()}

        self.resuming_training_time = regular_table.MIN_TIME
        self.resuming_training_record = dict()
        self.n_seconds_recovery_record = dict()
        self.plogs_to_be_append = set()

    @staticmethod
    def _allocate_unique_pid(unique_pids: set):
        fake_unique_pid_upper_bound = 50
        for fake_pid in range(fake_unique_pid_upper_bound):
            if fake_pid not in unique_pids:
                unique_pids.add(fake_pid)
                return fake_pid
        return 0

    def filter_log(self, file_dir: str):
        """
        Add files recursively;
        :param file_dir: the directory to find
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        run_dir = ""
        for root, dirs, files in safe_walk(file_dir):
            # record the dir "plog" under the dir "run"
            if not run_dir and "plog" in dirs and root.endswith("run"):
                run_dir = os.path.join(root, "plog")
            for file in files:
                self._add_single_file(root, file)
        if run_dir:
            self._extract_resuming_training_time(run_dir)
        for pid, file_path in self.plogs_to_be_append:
            self._add_log(pid, file_path, self.plog_dict.get("run", dict()), False)

    def get_plog_dict(self):
        """
        Get the list of plog files categorized by PID
        :return: plog files dict
        """
        new_log_dict = dict()
        if self.is_sdk_input:
            self._get_sdk_log_dict(regular_table.CANN_PLOG_SOURCE, self.plog_dict)
            self._extract_resuming_training_time_by_item()
        for log_dict in self.plog_dict.values():
            for pid, plog_list in log_dict.items():
                new_log_dict.setdefault(pid, []).extend(plog_list)
        return new_log_dict

    def get_device_log_dict(self):
        """
        Get the list of device log files categorized by PID
        :return: device log files dict
        """
        new_log_dict = dict()
        if self.is_sdk_input:
            self._get_sdk_log_dict(regular_table.CANN_DEVICE_SOURCE, self.device_log_dict)
        for log_dict in self.device_log_dict.values():
            for pid, device_log_list in log_dict.items():
                new_log_dict.setdefault(pid, []).extend(device_log_list)
        return new_log_dict

    def get_resuming_training_time(self):
        return self.resuming_training_time

    def _get_sdk_log_dict(self, key: str, saved_dict: dict):
        """
        For sdk input, ensure plog can be added properly
        """
        item_list = self.log_map.get(key, [])
        if not item_list:
            return
        unique_pids = set()
        for item in item_list:
            match_re = re.match(regular_table.PLOG_ORIGIN, item.filename) or re.match(
                regular_table.PLOG_DEVICE_ORIGIN, item.filename
            )
            pid = match_re[1] if match_re else self._allocate_unique_pid(unique_pids)
            unique_pids.add(pid)
            if item.has_parent("run"):
                self._add_log(pid, item, saved_dict.get("run", {}))
                continue
            if item.has_parent("debug"):
                self._add_log(pid, item, saved_dict.get("debug", {}))
                continue
            self._add_log(pid, item, saved_dict.get("default", {}))

    def _extract_resuming_training_time_by_item(self):
        """
        Extract resuming training time by item for sdk input only
        """
        run_plog = self.plog_dict.get("run")
        if not run_plog:
            return
        pid_info_dict = dict()
        for pid, item_list in run_plog.items():
            # fmt: off
            all_lines = (
                line
                for item in item_list
                for line in item.log_lines
            )
            # fmt: on
            for line in all_lines:
                self._handle_single_resuming_training_info(line, pid, pid_info_dict)
        self._update_resuming_training_time_by_pid_info(pid_info_dict)

    def _handle_single_resuming_training_info(self, line, pid, pid_info_dict):
        if regular_table.ATTR_INIT_SUCCESS not in line:
            return
        try:
            _, log_time = get_log_module_and_time(line)
        except IndexError:
            return
        self._handle_stored_attr_init_info(str(pid), pid_info_dict, log_time)

    def _add_single_file(self, dir_path: str, file_name: str):
        """
        Add process log files by name regex, contain plog and device log;
        support two directory structures:
        1) xxx/debug or run/xxx/plog-{pid}_{time}.log or device-{pid}_{time}.log
        2) xxx/plog-{pid}_{time}.log or device-{pid}_{time}.log
        :param dir_path: the log file folder path
        :param file_name: the file name
        """
        file_path = os.path.join(dir_path, file_name)
        # add plog
        if file_name.startswith(self.PLOG_KEY):
            plog_re = re.match(regular_table.PLOG_ORIGIN, file_name)
            if plog_re:
                pid = plog_re[1]
                self._add_process_log(pid, file_path, self.plog_dict)
                return
        # add device_log
        if file_name.startswith(self.DEVICE_LOG_KEY):
            device_log_re = re.match(regular_table.DEVICE_LOG_ORIGIN, file_name)
            if device_log_re:
                pid = device_log_re[1]
                self._add_process_log(pid, file_path, self.device_log_dict)

    def _add_log(self, pid: int, log_source, log_dict: dict, has_limit: bool = True):
        """
        Stores the log file name by time.
        If the number of files exceeds the maximum, older files are deleted and the most recent files are stored;
        :param pid: PID
        :param log_source: log file path or log item
        :param log_dict: plog save dict
        """
        bisect.insort(log_dict.setdefault(pid, []), log_source)
        if has_limit and len(log_dict.get(pid, [])) > self.MAX_LOG_NUM + 1:  # choose the first and last two log
            log_dict[pid] = log_dict.get(pid, [])[:1] + log_dict.get(pid, [])[-2:]

    def _add_process_log(self, pid: int, file_path: str, log_dict: dict):
        """
        Add plog or device log file path based on the log type
        :param pid: PID
        :param file_path: plog log file path
        :param log_dict: log dict
        """
        upper_dir_name = os.path.basename(os.path.dirname(os.path.dirname(file_path)))
        if upper_dir_name in ["debug", "run"]:
            self._add_log(pid, file_path, log_dict.get(upper_dir_name, dict()))
            return
        self._add_log(pid, file_path, log_dict.get("default", dict()))

    def _extract_resuming_training_time(self, run_plog_dir):
        """
        pre-extract resuming training time for further root cluster
        :param run_plog_dir:
        """
        timeout_limit = "10"
        try:
            timeout_cmd_path = path_check(shutil.which("timeout"))
            grep_cmd_path = path_check(shutil.which("grep"))
        except argparse.ArgumentTypeError:
            return
        if not timeout_cmd_path or not grep_cmd_path:
            return
        result = subprocess.run(
            [
                timeout_cmd_path,
                timeout_limit,
                grep_cmd_path,
                "-rHE",
                "--include=plog-*",
                regular_table.ATTR_INIT_SUCCESS + "|" + regular_table.N_SECOND_RECOVERY_FINISH,
                run_plog_dir,
            ],
            text=True,
            capture_output=True,
            check=False,
        )
        # cmd return code 0 if executed successfully
        if result.returncode != 0:
            fd_logger.warning("Failed to fetching plog initialization info.")
            return
        self._update_resuming_training_time(result)

    def _update_resuming_training_time(self, result):
        """
        Update resuming training time according to the results from grep
        :param result: the results of grep cmd
        """
        pid_info_dict = dict()
        for line in result.stdout.splitlines():
            split_parts = line.split(":", 1)
            if len(split_parts) < 2:
                continue
            filename, log_line = split_parts
            plog_re = re.match(regular_table.PLOG_ORIGIN, os.path.basename(filename))
            if not plog_re:
                continue
            pid = plog_re[1]
            try:
                _, log_time = get_log_module_and_time(log_line)
            except IndexError:
                continue
            self.plogs_to_be_append.add((pid, filename))
            if regular_table.N_SECOND_RECOVERY_FINISH in log_line:
                if log_time > self.n_seconds_recovery_record.get(pid, regular_table.MIN_TIME):
                    self.n_seconds_recovery_record[pid] = log_time
                continue
            self._handle_stored_attr_init_info(pid, pid_info_dict, log_time)
        self._update_resuming_training_time_by_pid_info(pid_info_dict)

    def _update_resuming_training_time_by_pid_info(self, pid_info_dict):
        for pid, info in pid_info_dict.items():
            log_time, count = info
            log_time = regular_table.MIN_TIME if count == 1 else log_time
            self.resuming_training_record.update({pid: log_time})
        # 1. Format the original plog time to the knowledge graph standard
        # e.g., 0000-01-01-00:00:00.000000 -> 0000-01-01 00:00:00.000000
        self.resuming_training_time = check_and_format_time_str(self.resuming_training_time)

    def _handle_stored_attr_init_info(self, pid: str, pid_info_dict: dict, log_time: str):
        """
        Handle stored attr init success info, record the time on duplicated occurrence on a same pid.
        :param pid: process id
        :param pid_info_dict: a structured pid info dict
        :param log_time: log time
        """
        if pid not in pid_info_dict:
            pid_info_dict[pid] = (log_time, 1)
            return
        store_time, count = pid_info_dict.get(pid)
        if log_time <= store_time:
            pid_info_dict[pid] = (store_time, count + 1)
            return
        pid_info_dict[pid] = (log_time, count + 1)
        self.resuming_training_time = max(self.resuming_training_time, log_time)


class EnvInfoSaver(BaseLogSaver):
    LOG_TYPE = "env check"
    CENTRALIZED_STORAGE_DIRECTORY = "environment_check"
    CMD_ARG_KEYS = ["env_check"]

    NPU_INFO_KEY = ".txt"
    NPU_INFO_NAME = "npu_info_"
    HOST_METRICS_NAME = "host_metrics_"
    HOST_METRICS_KEY = ".json"

    def __init__(self):
        """
        Env Info Saver
        """
        super().__init__()
        self.npu_smi_detail_list = []
        self.npu_info_list = []
        self.host_metrics_path = ""
        self.npu_detail_list = []

    def filter_log(self, file_dir: str):
        """
        Filter env check file
        :param file_dir: env_check dir path
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        for root, _, files in safe_walk(file_dir):
            for file in files:
                self._add_single_file(root, file)

    def get_npu_info_list(self) -> list:
        """
        Get npu info list for kg parse
        :return: npu info list
        """
        return self.npu_info_list if not self.is_sdk_input else self.log_map.get(regular_table.NPU_INFO_SOURCE, [])

    def get_npu_smi_detail_list(self) -> list:
        """
        Get npu smi detail list for node parse
        :return: npu smi detail list
        """
        return self.npu_smi_detail_list

    def get_host_metrics_path(self) -> str:
        """
        Get host metrics list for kg parse
        :return: host metrics list
        """
        return self.host_metrics_path

    def get_npu_detail_list(self) -> list:
        """
        Get npu detail list for net parse
        :return: npu detail list
        """
        return self.npu_detail_list

    def _add_single_file(self, dir_path: str, file_name: str):
        """
        Add environment check files by name regex, contain npu_info、 npu_smi_detail、host_metrics、and npu_detail info;
        support four directory structures:
        1) xxx/npu_info_before/after.txt
        2) xxx/npu_smi_{npu_id}_details.csv
        3) xxx/npu_{npu_id}_details.csv
        4) xxx/host_metrics_{core_num}.json
        :param dir_path: the log file folder path
        :param file_name: the file name
        """
        if file_name.startswith(self.NPU_INFO_NAME) and file_name.endswith(self.NPU_INFO_KEY):
            self.npu_info_list.append(os.path.join(dir_path, file_name))
            return
        if re.match(regular_table.NPU_SMI_DETAILS_CSV, file_name):
            self.npu_smi_detail_list.append(os.path.join(dir_path, file_name))
            return
        if re.match(regular_table.NPU_DETAILS_CSV, file_name):
            self.npu_detail_list.append(os.path.join(dir_path, file_name))
            return
        if (
            not self.host_metrics_path
            and file_name.startswith(self.HOST_METRICS_NAME)
            and file_name.endswith(self.HOST_METRICS_KEY)
        ):
            self.host_metrics_path = os.path.join(dir_path, file_name)


class TrainLogSaver(BaseLogSaver):
    LOG_TYPE = "train log"
    CMD_ARG_KEYS = ["train_log"]

    RANK_KEY = "rank-"
    WORKER_KEY = "worker-"
    TXT_END_KEY = ".txt"
    LOG_END_KEY = ".log"
    TRAIN_LOG_LOAD_LIMIT = 20

    def __init__(self):
        """
        Train Log Saver
        """
        super().__init__()
        self.train_log_files = []
        self.logger = logging.getLogger("FAULT_DIAG")

    def get_train_log(self) -> list:
        """
        Get the mindspore train log list
        :return: train log list
        """
        return self.train_log_files if not self.is_sdk_input else self.log_map.get(regular_table.TRAIN_LOG_SOURCE, [])

    def filter_log(self, file_dir):
        """
        Filter the train log.
        :param file_dir: str of dir or list of dirs and filenames for train log
        """
        if file_dir is None:
            return
        if isinstance(file_dir, str):
            self._recognize_full_formatted_train_log(file_dir)
            return
        for src in sorted(file_dir, key=os.path.isdir):
            if os.path.isfile(src):
                self.train_log_files.append(src)
            else:
                self._recognize_partial_formatted_train_log(src)
            if len(self.train_log_files) > self.TRAIN_LOG_LOAD_LIMIT:
                self.train_log_files = self.train_log_files[: self.TRAIN_LOG_LOAD_LIMIT]
                self.logger.warning(
                    "As the quantity of input train logs exceed the limit of 20, excess logs are discarded."
                )
                echo.warning("As the quantity of input train logs exceed the limit of 20, excess logs are discarded.")
                break

    def _recognize_full_formatted_train_log(self, file_dir):
        """
        Recursively recognizing and collect full formatted train logs under file_dir
        :param file_dir: train log save dir
        """
        for root, _, files in safe_walk(file_dir):
            for file_name in files:
                if not (self._has_valid_key(file_name) and self._has_valid_suffix(file_name)):
                    continue
                self.train_log_files.append(os.path.join(root, file_name))

    def _recognize_partial_formatted_train_log(self, file_dir):
        """
        Recognize and collect valid train log only in the first-level directory
        :param file_dir: train log save dir
        """
        file_list = safe_list_dir(file_dir)
        for file_name in sorted(file_list):
            if not self._has_valid_suffix(file_name):
                continue
            self.train_log_files.append(os.path.join(file_dir, file_name))

    def _has_valid_key(self, file_name: str) -> bool:
        """
        The valid filename is supposed to have one of the certain keys
        :param file_name: the given file name
        :return: boolean of whether the file name is valid
        """
        return self.RANK_KEY in file_name or self.WORKER_KEY in file_name

    def _has_valid_suffix(self, file_name: str) -> bool:
        """
        The valid filename is supposed to have one of the certain suffixes
        :param file_name: the given file name
        :return: boolean of whether the file name is valid
        """
        return file_name.endswith(self.TXT_END_KEY) or file_name.endswith(self.LOG_END_KEY)


class HostLogSaver(BaseLogSaver):
    LOG_TYPE = "host os log"
    CMD_ARG_KEYS = ["host_log"]

    HOST_KEY = "messages"
    DMESG_KEY = "dmesg"
    SYSMON_KEY = "sysmonitor.log"
    VMCORE_KEY = "vmcore-dmesg.txt"
    SKIP_KEY = "dev-os-"
    DMIDECODE_KEY = "dmidecode.txt"

    def __init__(self):
        """
        Host Log Saver
        """
        super().__init__()
        self.host_log_files = []
        self.host_dmesg_files = []
        self.host_sysmon_files = []
        self.host_vmcore_dmesg_files = []
        self.host_dmidecode_files = []

    def filter_log(self, file_dir: str):
        """
        Filter the host os log
        :param file_dir: host os log save dir
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        for root, _, files in safe_walk(file_dir):
            # if message log in device_log, skip
            if os.path.basename(root).startswith(self.SKIP_KEY):
                continue
            for file_name in files:
                file_path = os.path.join(root, file_name)
                if file_name.startswith(self.HOST_KEY):
                    self.host_log_files.append(file_path)
                    continue
                if file_name == self.DMESG_KEY:
                    self.host_dmesg_files.append(file_path)
                    continue
                if file_name == self.SYSMON_KEY:
                    self.host_sysmon_files.append(file_path)
                    continue
                if file_name == self.DMIDECODE_KEY:
                    self.host_dmidecode_files.append(file_path)
                    continue
                if file_name == self.VMCORE_KEY:
                    self.host_vmcore_dmesg_files.append(file_path)

    def get_host_log(self) -> list:
        """
        Get the host os log list
        :return: host os log list
        """
        return self.host_log_files if not self.is_sdk_input else self.log_map.get(regular_table.OS_SOURCE, [])

    def get_dmesg_log(self) -> list:
        """
        Get the dmesg log list
        :return: dmesg log list
        """
        return self.host_dmesg_files if not self.is_sdk_input else self.log_map.get(regular_table.OS_DEMESG_SOURCE, [])

    def get_sysmon_log(self) -> list:
        """
        Get the sysmonitor.log list
        :return: sysmonitor.log list
        """
        return self.host_sysmon_files if not self.is_sdk_input else self.log_map.get(regular_table.OS_SYSMON_SOURCE, [])

    def get_vmcore_dmesg_log(self) -> list:
        """
        Get the vmcore-dmesg.txt list
        :return: vmcore-dmesg.txt list
        """
        return (
            self.host_vmcore_dmesg_files
            if not self.is_sdk_input
            else self.log_map.get(regular_table.OS_VMCORE_DMESG_SOURCE, [])
        )

    def get_dmidecode_log(self) -> list:
        """
        Get the dmidecode.txt list
        :return: dmidecode.txt list
        """
        return (
            self.host_dmidecode_files
            if not self.is_sdk_input
            else self.log_map.get(regular_table.DMI_DECODE_SOURCE, [])
        )


class BMCLogSaver(BaseLogSaver):
    LOG_TYPE = "bmc log"
    CENTRALIZED_STORAGE_DIRECTORY = "bmc_log"
    CMD_ARG_KEYS = ["bmc_log"]

    FRU_INFO_KEY = "fruinfo.txt"
    MDB_INFO_KEY = "mdb_info.log"
    REMOTE_LOG_KEY = "remote_log"
    SEL_TXT_FILE = "sel.txt"
    FDM_LOG_FILE = "fdm_log"
    APP_DUMP_KEY = "AppDump"
    DEVICE_DUMP_KEY = "DeviceDump"
    LOG_DUMP_KEY = "LogDump"
    RTOS_DUMP_KEY = "RTOSDump"
    APP_REVISION_FILE = "app_revision.txt"

    def __init__(self):
        """
        BMC Log Saver
        """
        super().__init__()
        self.fruinfo_files = []
        self.mdb_info_files = []
        self.bmc_log_list = []
        self.bmc_app_dump_log_list = []
        self.bmc_device_dump_log_list = []
        self.bmc_log_dump_log_list = []
        self.bmc_rtos_dump_log_list = []

    @staticmethod
    def pre_decompress_file(file_dir):
        for root, _, files in safe_walk(file_dir):
            for file_name in files:
                file_path = os.path.join(root, file_name)
                if file_name.endswith(".gz") and file_name.startswith("bmc_slot"):
                    decompress_tar_gz(file_path)
                    return

    def filter_log(self, file_dir: str):
        """
        Filter the bmc log
        :param file_dir: bmc log save dir
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        self.pre_decompress_file(file_dir)
        for root, _, files in safe_walk(file_dir):
            for file_name in files:
                file_path = os.path.join(root, file_name)
                if file_name == self.FRU_INFO_KEY:
                    self.fruinfo_files.append(file_path)
                    continue
                if file_name == self.MDB_INFO_KEY and "chassis" in file_path:
                    self.mdb_info_files.append(file_path)
                    continue
                if self.LOG_DUMP_KEY in file_path:
                    self.collect_remote_log(file_name, file_path)
                    continue
                if self.APP_DUMP_KEY in file_path and file_name in (self.SEL_TXT_FILE, self.FDM_LOG_FILE):
                    self.bmc_app_dump_log_list.append(file_path)
                    continue
                if self.RTOS_DUMP_KEY in file_path and file_name == self.APP_REVISION_FILE:
                    self.bmc_rtos_dump_log_list.append(file_path)
                    continue
                if not file_name.endswith(".log"):
                    continue
                if self.DEVICE_DUMP_KEY in file_path:
                    self.bmc_device_dump_log_list.append(file_path)

    def collect_remote_log(self, file_name, file_path):
        """
        Collect remote log
        :param file_name: remote log name
        :param file_path: remote log path
        """
        if self.REMOTE_LOG_KEY not in file_name:
            return
        output_file_path = file_path
        if file_name.endswith(".gz"):
            output_file_path = decompress_gz(file_path)
        if output_file_path:
            self.bmc_log_dump_log_list.append(output_file_path)

    def get_fruinfo_log(self) -> list:
        """
        Get the bmc fruinfo log list
        :return: fruinfo log list
        """
        return self.fruinfo_files

    def get_mdb_info_log(self) -> list:
        """
        Get the bmc mdb_info log list
        :return: bmc mdb_info log list
        """
        return self.mdb_info_files

    def get_bmc_log_list(self) -> list:
        return self.bmc_log_list if not self.is_sdk_input else self.log_map.get(regular_table.BMC_SOURCE, [])

    def get_bmc_app_dump_log_list(self) -> list:
        return (
            self.bmc_app_dump_log_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.BMC_APP_DUMP_SOURCE, [])
        )

    def get_bmc_device_dump_log_list(self) -> list:
        return (
            self.bmc_device_dump_log_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.BMC_DEVICE_DUMP_SOURCE, [])
        )

    def get_bmc_log_dump_log_list(self) -> list:
        return (
            self.bmc_log_dump_log_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.BMC_LOG_DUMP_SOURCE, [])
        )

    def get_bmc_rtos_dump_log_list(self) -> list:
        return (
            self.bmc_rtos_dump_log_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.BMC_RTOS_DUMP_SOURCE, [])
        )


class LCNELogSaver(BaseLogSaver):
    LOG_TYPE = "lcne log"
    CENTRALIZED_STORAGE_DIRECTORY = "lcne_log"
    CMD_ARG_KEYS = ["lcne_log", "bus_log"]

    DEVM_BDDRVADP_KEY = "devm_bddrvadp.log"
    CPDT_CHECKCC_LOG = "cpdt_checkcc.log"
    DEVM_BDDRVADP_DIR = "slot_1/tempdir"
    VARLOG_SLOT_DIR = "varlog/slot_1"
    DIAG_DISPLAY_INFO_KEY = "diag_display_info.txt"
    LOG_PATTERN = r'log_1_\d{13,15}\.log$'
    BUS_DUMP_LOG_PATTERN = re.compile(r"^log_\d{1,3}_\d{14}.log(.zip)?")
    LOG_LOG = "log.log"
    LOG_ZIP = "log.zip"
    # diaglog 源日志：diagnostic_information/diag/slot_x/ 下的 diag.zip 解压后为 diag.log
    # diaglog_<id>_<ts>.zip 解压后为diaglog_<id>_<ts>.log
    DIAG_ZIP = "diag.zip"
    DIAGLOG_ZIP_PATTERN = re.compile(r"^diaglog_\d{1,3}_\d{14}.log.zip$")
    DIAG_LOG_FILE = "diag.log"
    DIAG_LOG_PATTERN = r'diaglog_1_\d{13,15}\.log$'
    SNAP_SHOT_LOG = "nsdk_hccl_shapshot.log"

    def __init__(self):
        """
        LCNE Log Saver
        """
        super().__init__()
        self.devm_bddvadp_files = []
        self.diag_display_info_files = []
        self.cpdt_checkcc_log = ""
        self.lcne_log_list = []
        self.bus_log_dict = {}

    @staticmethod
    def pre_decompress_file(file_dir):
        for root, _, files in safe_walk(file_dir):
            for file_name in files:
                file_path = os.path.join(root, file_name)
                if "debug" in file_path and file_name.endswith(".zip") and file_name.startswith("ubm_slot"):
                    decompress_zip(file_path)
                    return

    def filter_log(self, file_dir: str):
        """
        Filter the lcne log
        :param file_dir: lcne log save dir
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        self.pre_decompress_file(file_dir)
        for root, _, files in safe_walk(file_dir):
            for file_name in files:
                file_path = os.path.join(root, file_name)
                if file_name == self.DEVM_BDDRVADP_KEY and self.DEVM_BDDRVADP_DIR in file_path:
                    self.devm_bddvadp_files.append(file_path)
                    continue
                if file_name == self.SNAP_SHOT_LOG:
                    self._add_lcne_log(file_path)
                    continue
                if self.VARLOG_SLOT_DIR in file_path and "varlog.zip" == file_name:
                    self.collect_cpdt_checkcc_log(file_path)
                    continue
                if file_name == self.DIAG_DISPLAY_INFO_KEY:
                    self.diag_display_info_files.append(file_path)
                    continue
                if file_name == self.DIAG_ZIP or self.DIAGLOG_ZIP_PATTERN.fullmatch(file_name):
                    # diag 目录源日志（diag.zip / diaglog_*.zip），解压取 log 并入 lcne_log_list
                    self.collect_diag_log(file_path)
                    continue
                if file_name == self.DIAG_LOG_FILE or re.fullmatch(self.DIAG_LOG_PATTERN, file_name):
                    # 未压缩的 diag.log / diaglog_<id>_<ts>.log（已是解压产物或直接以 .log 存在）
                    if file_path not in self.lcne_log_list:
                        self.lcne_log_list.append(file_path)
                    continue
                if file_name.endswith(self.LOG_LOG) or re.fullmatch(self.LOG_PATTERN, file_name):
                    self._add_lcne_log(file_path)
                elif file_name == self.LOG_ZIP:
                    self.collect_log_zip_log(file_path)
                if (
                    file_name == self.LOG_LOG
                    or file_name == self.LOG_ZIP
                    or self.BUS_DUMP_LOG_PATTERN.search(file_name)
                ):
                    # 拼接完整路径并添加到当前目录列表
                    self.bus_log_dict.setdefault(root, []).append(os.path.join(root, file_name))

    def collect_cpdt_checkcc_log(self, zip_file_path: str):
        """
        Decompress varlog.zip and find the cpdt_checkcc.log file path,
        meanwhile collect nsdk_hccl_shapshot.log if it is packed in the zip
        :param zip_file_path: varlog.zip file path
        """
        if not zip_file_path:
            return
        output_dir = decompress_zip(zip_file_path)
        if not output_dir:
            return
        for root, _, files in safe_walk(output_dir):
            for name in files:
                if name == self.CPDT_CHECKCC_LOG:
                    self.cpdt_checkcc_log = os.path.join(root, name)
                elif name == self.SNAP_SHOT_LOG:
                    self._add_lcne_log(os.path.join(root, name))

    def _add_lcne_log(self, file_path: str):
        if file_path not in self.lcne_log_list:
            self.lcne_log_list.append(file_path)

    def collect_diag_log(self, zip_file_path: str):
        """
        Decompress diag.zip / diaglog_*.zip under diag/slot_x and collect the log files inside:
          - diag.zip 解压后为 diag.log
          - diaglog_<id>_<ts>.zip 解压后为 diaglog_<id>_<ts>.log
        :param zip_file_path: diag.zip / diaglog_*.zip file path
        """
        if not zip_file_path:
            return
        output_dir = decompress_zip(zip_file_path)
        if not output_dir:
            return
        for root, _, files in safe_walk(output_dir):
            for name in files:
                if name != self.DIAG_LOG_FILE and not re.fullmatch(self.DIAG_LOG_PATTERN, name):
                    continue
                diag_log_path = os.path.join(root, name)
                if diag_log_path not in self.lcne_log_list:
                    self.lcne_log_list.append(diag_log_path)

    def collect_log_zip_log(self, zip_file_path: str):
        """
        Extract log.zip and collect its log.log into lcne_log_list.
        :param zip_file_path: log.zip file path
        """
        if not zip_file_path:
            return
        target_log = os.path.join(os.path.dirname(zip_file_path), self.LOG_LOG)
        try:
            with zipfile.ZipFile(zip_file_path, "r") as zip_file:
                for info in zip_file.infolist():
                    if info.is_dir() or os.path.basename(info.filename) != self.LOG_LOG:
                        continue
                    with zip_file.open(info) as src, open(target_log, "wb") as dst:
                        shutil.copyfileobj(src, dst)
                    self._add_lcne_log(target_log)
                    return
        except Exception as err:
            fd_logger.error("Failed to extract %s from %s, reason: %s", self.LOG_LOG, zip_file_path, err)
            return
        fd_logger.warning("No %s found in %s", self.LOG_LOG, zip_file_path)

    def get_cpdt_checkcc_log(self) -> str:
        return self.cpdt_checkcc_log

    def get_devm_bddvadp_log(self) -> list:
        return self.devm_bddvadp_files

    def get_diag_display_info_log(self) -> list:
        return self.diag_display_info_files

    def get_lcne_log_list(self) -> list:
        return self.lcne_log_list if not self.is_sdk_input else self.log_map.get(regular_table.LCNE_SOURCE, [])

    def get_bus_log_dict(self):
        return self.bus_log_dict


class DevLogSaver(BaseLogSaver):
    LOG_TYPE = "device log"
    CENTRALIZED_STORAGE_DIRECTORY = "device_log"
    CMD_ARG_KEYS = ["device_log"]
    HISI_DIR_TS_PATTERN = re.compile(r'^\d{14}-\d{9}$')
    HISI_LOG_WHITELIST = (
        ('log', 'kernel.log'),
        ('bbox', 'os', 'os_info.txt'),
        ('mntn', 'hbm.txt'),
        HIST_DEVICE_OS_PATH_ARRAY,
        ('bbox', 'bbox_info.txt'),
    )
    LEGACY_MODE = "legacy"

    def __init__(self):
        """
        Device Log Saver
        """
        super().__init__()
        self.slog_dict = dict()
        self.hisi_logs_list = []
        self.slog_host_list = []
        # ubctl：单字段兜底（ubctl_log.txt 文件路径）+ before/after 双槽（文件路径，组装在 saver）
        self.ubctl_log_list = []
        self.ubctl_before_list = []
        self.ubctl_after_list = []

    def resolve_device_log_mode(self, device_log_root: str) -> str:
        """
        --device_log 双模式判定：
        同时存在 before_task 与 after_task → "paired"（新结构）
        否则 → "legacy"（旧结构，目录平级挂 device_log 下）
        """
        if not device_log_root or not os.path.isdir(device_log_root):
            return self.LEGACY_MODE

        before_dir = os.path.join(device_log_root, BEFORE_TASK_DIR)
        after_dir = os.path.join(device_log_root, AFTER_TASK_DIR)
        if os.path.isdir(before_dir) and os.path.isdir(after_dir):
            return "paired"

        return self.LEGACY_MODE

    def filter_log(self, file_dir: str):
        """
        Filter device log（--device_log 双模式适配，目录名固定不修改）
        legacy：device_log/{hisi_logs, slog, ub_info}
        paired：device_log/before_task/{hisi_logs, slog, ub_info}
                device_log/after_task/{hisi_logs, slog, ub_info}
        :param file_dir: the device log root dir
        :return: slog and hisi_logs filter result
        """
        if not file_dir or not os.path.isdir(file_dir):
            return

        mode = self.resolve_device_log_mode(file_dir)
        if mode == self.LEGACY_MODE:
            # legacy：单份，统一进 after 槽
            self._scan_categories(file_dir, side=SIDE_AFTER)
            return

        # paired 模式处理：before_task 仅扫描 ub_info，hisi_logs/slog 从 after_task 解析
        self._scan_categories(os.path.join(file_dir, BEFORE_TASK_DIR), side=SIDE_BEFORE, categories=[UB_INFO_DIR])
        # after_task：hisi_logs/slog/ub_info 全扫
        self._scan_categories(os.path.join(file_dir, AFTER_TASK_DIR), side=SIDE_AFTER)

    def _scan_categories(self, root_dir: str, side: str, categories=None):
        """
        单次遍历 root_dir，收集指定类别的目录（目录名固定不修改）。
        before 侧（paired）只收 ub_info → 传 categories=[UB_INFO_DIR]；
        after / legacy 侧不传 → 默认收全量（hisi_logs/slog/ub_info 等，新类别在此按同模式扩展）。
        :param root_dir: 待扫描根（legacy=file_dir，paired=before_task/after_task）
        :param side: before / after（ubctl 双槽用）
        :param categories: 本次要收集的目录类别；None 表示全部
        """
        if not root_dir or not os.path.isdir(root_dir):
            return

        if categories is None:
            categories = [HISI_LOG_DIR, SLOG_DIR, UB_INFO_DIR]

        for root, dirs, _ in safe_walk(root_dir):
            if HISI_LOG_DIR in categories and HISI_LOG_DIR in dirs:
                hisi_log_path = os.path.join(root, HISI_LOG_DIR)
                self._filter_hisi_logs(hisi_log_path)
                categories.remove(HISI_LOG_DIR)
            if SLOG_DIR in categories and SLOG_DIR in dirs:
                slog_path = os.path.join(root, SLOG_DIR)
                self._filter_slog(slog_path)
                categories.remove(SLOG_DIR)
            if UB_INFO_DIR in categories and UB_INFO_DIR in dirs:
                self._filter_ub_info_fixed(os.path.join(root, UB_INFO_DIR), side=side)
                categories.remove(UB_INFO_DIR)

            # break 条件按本次要收集的类别计算
            if len(categories) == 0:
                break

    def _filter_ub_info_fixed(self, ub_info_root: str, side: str):
        """
        ub_info 固定层级的路径组装，全部在 saver 完成（对齐 hisi_logs_list/slog_dict）：
            ub_info_root / <dev-os-X（前缀=DEV_OS_INFO）> / ubctl / <时间戳目录> / ubctl_log.txt
        产出（都是 ubctl_log.txt 文件路径）：
          - ubctl_before_list / ubctl_after_list：before/after 槽的文件路径（UbctlLogParser 只做内存筛选）
          - ubctl_log_list：全部文件路径（single 字段兜底 / SDK 场景）
        :param ub_info_root: ub_info 目录本体（由 filter_log 外层 "ub_info" in dirs 锁定）
        :param side: before / after
        """
        if not ub_info_root or not os.path.isdir(ub_info_root):
            return
        dev_os_prefix = regular_table.DEV_OS_INFO  # = "dev-os-"（与 slog 过滤统一前缀，regular_table.L132）

        # 第1层：ub_info 下 dev-os-X 目录
        for dev_os_dir_name in safe_list_dir(ub_info_root):
            if not dev_os_dir_name.startswith(dev_os_prefix):
                continue
            # 第2层：dev-os-X / ubctl（固定子目录名）
            ubctl_root = os.path.join(ub_info_root, dev_os_dir_name, UBCTL_DIR)
            if not os.path.isdir(ubctl_root):
                continue
            # 第3层：ubctl / <时间戳目录>（目录名不校验格式，可能多份，全收）
            for ts_dir_name in safe_list_dir(ubctl_root):
                # 第4层：时间戳目录 / ubctl_log.txt（固定文件名）
                target_file = os.path.join(ubctl_root, ts_dir_name, UBCTL_LOG_FILE)
                if not os.path.isfile(target_file):
                    continue
                # 单字段：全部文件（legacy 兜底 / SDK）
                self.ubctl_log_list.append(target_file)
                # 双槽：按 before/after 收集文件路径（供 UbctlLogParser 内存筛选）
                if side == SIDE_BEFORE:
                    if target_file not in self.ubctl_before_list:
                        self.ubctl_before_list.append(target_file)
                elif target_file not in self.ubctl_after_list:
                    self.ubctl_after_list.append(target_file)

    def get_ubctl_log_list(self):
        """单字段兜底：before/after 双槽为空时，UbctlLogParser.find_log(ubctl_log_path) 直接取文件"""
        return self.ubctl_log_list if not self.is_sdk_input else self.log_map.get(regular_table.NPU_UBCTL_SOURCE, [])

    def get_ubctl_before_files(self):
        """paired 模式 before_task 的 ubctl_log.txt 文件路径列表（UbctlLogParser 内存筛选）"""
        if not self.is_sdk_input:
            return self.ubctl_before_list
        # SDK 场景无 before/after 之分，整体回 ubctl 源
        return self.log_map.get(regular_table.NPU_UBCTL_SOURCE, [])

    def get_ubctl_after_files(self):
        """paired 模式 after_task / legacy 的 ubctl_log.txt 文件路径列表（UbctlLogParser 内存筛选）"""
        if not self.is_sdk_input:
            return self.ubctl_after_list
        # SDK 场景无 before/after 之分，整体回 ubctl 源
        return self.log_map.get(regular_table.NPU_UBCTL_SOURCE, [])

    def get_hisi_logs_list(self):
        """
        Get the hisi logs files list
        :return: device hisi logs files list
        """
        return self.hisi_logs_list if not self.is_sdk_input else self.log_map.get(regular_table.NPU_HISTORY_SOURCE, [])

    def get_slog_dict(self):
        """
        Get the slog files dict
        :return: device slog files dict
        """
        if self.is_sdk_input:
            self._filter_sdk_slog()
        return self.slog_dict

    def get_slog_host_list(self):
        """
        Get the files in the host directory of slog
        :return: device slog host files list
        """
        return self.slog_host_list

    def _filter_sdk_slog(self):
        """
        Filter slog for slog saved by sdk
        """
        slog_keys = [regular_table.NPU_DEVICE_SOURCE, regular_table.NPU_OS_SOURCE]
        slog_dict = {k: v for k, v in self.log_map.items() if k in slog_keys}
        for source_list in slog_dict.values():
            for file_source in source_list:
                if (
                    file_source.path
                    and not file_source.parent_is("event")
                    and not re.match(r"device-(\d{1,3}|os)", file_source.filename)
                ):
                    continue
                self.slog_dict.setdefault(file_source.dir_name, []).append(file_source)
        for file_list in self.slog_dict.values():
            file_list.sort()

    def _filter_hisi_logs(self, hisi_logs_path: str):
        """
        Filter the hisi_logs
        :param hisi_logs_path: the hisi logs path
        """
        if not hisi_logs_path or not os.path.isdir(hisi_logs_path):
            return
        # A5 plog: device_info.txt 存放于 hisi_logs 根目录，用于 phy-logic dev-id 映射
        device_info_path = os.path.join(hisi_logs_path, regular_table.DEVICE_INFO_FILE)
        if os.path.isfile(device_info_path):
            self.hisi_logs_list.append(device_info_path)
        for device_dir in safe_list_dir(hisi_logs_path):
            history_path = os.path.join(hisi_logs_path, device_dir, regular_table.DEV_NPU_HISI_HISTORY_ORIGIN)
            if os.path.exists(history_path) and os.path.isfile(history_path):
                self.hisi_logs_list.append(history_path)
            self._filter_hisi_logs_in_device_dir(os.path.join(hisi_logs_path, device_dir))

    def _filter_hisi_logs_in_device_dir(self, device_dir: str):
        """
        Filter the hisi_logs in device_dir
        :param device_dir:  device dir in the hisi logs path
        """
        if not device_dir or not os.path.isdir(device_dir):
            return
        for sub_dir in safe_list_dir(device_dir):
            if not self.HISI_DIR_TS_PATTERN.match(sub_dir):
                continue
            ts_path = os.path.join(device_dir, sub_dir)
            for whitelist_path in self.HISI_LOG_WHITELIST:
                target_path = os.path.join(ts_path, *whitelist_path)
                if os.path.exists(target_path) and os.path.isfile(target_path):
                    self.hisi_logs_list.append(target_path)

    def _filter_slog(self, slog_path: str):
        """
        Filter the slog
        :param slog_path: the slog path
        """
        if not slog_path or not os.path.isdir(slog_path):
            return
        for dev_os_dir in safe_list_dir(slog_path):
            dev_os_path = os.path.join(slog_path, dev_os_dir)
            if dev_os_dir == "host":
                for file_name in safe_list_dir(dev_os_path):
                    if file_name == "host_kernel.log":
                        self.slog_host_list.append(os.path.join(dev_os_path, file_name))
            if not dev_os_dir.startswith(regular_table.DEV_OS_INFO) or not os.path.isdir(dev_os_path):
                continue
            self._update_slog_dev_os_files(dev_os_path)

    def _update_slog_dev_os_files(self, dev_os_path: str):
        """
        Update the log dir and log list in slog
        :param dev_os_path: dev os dir path in slog
        :return: the files dict in each dev os
        """
        if not dev_os_path or not os.path.isdir(dev_os_path):
            return
        for dir_name in safe_list_dir(dev_os_path):
            if dir_name in ["debug", "run"]:
                dir_path = os.path.join(dev_os_path, dir_name)
                self._update_device_dir(dir_path)
                continue
            if dir_name.startswith(regular_table.DEV_NPU_INFO) and os.path.isdir(os.path.join(dev_os_path, dir_name)):
                dir_path = os.path.join(dev_os_path, dir_name)
                dir_list = safe_list_dir(dir_path)
                self.slog_dict.update({dir_path: sorted(dir_list)})

    def _update_device_dir(self, device_path: str):
        """
        Update the log dir and log list in debug or run
        :param device_path: dev os dir path in debug or run
        :return: the files dict in each dev os
        """
        if not device_path or not os.path.isdir(device_path):
            return
        for sub_dir in safe_list_dir(device_path):
            if sub_dir == "event" or re.match(r"device-(\d{1,3}|os)", sub_dir):
                device_dir = os.path.join(device_path, sub_dir)
                device_list = safe_list_dir(device_dir)
                self.slog_dict.update({device_dir: sorted(device_list)})


class DlLogSaver(BaseLogSaver):
    LOG_TYPE = "dl log"
    CENTRALIZED_STORAGE_DIRECTORY = "dl_log"
    CMD_ARG_KEYS = ["dl_log"]

    DEVICE_PLUGIN_KEY = "devicePlugin"
    NODED_KEY = "noded"
    VOLCANO_SCHEDULER_KEY = "volcano-scheduler"
    VOLCANO_CONTROLLER_KEY = "volcano-controller"
    DOCKER_RUNTIME_RUN_KEY = "runtime-run"
    DOCKER_HOOK_RUN_KEY = "hook-run"
    DOCKER_RUNTIME_DIRECTORY = "docker-runtime"
    NPU_EXPORTER_KEY = "npu-exporter"
    MINDIO_KEY = "ttp_log"
    LOG_SUFFIX = ".log"
    DL_LOG_LABEL_LIST = [
        DEVICE_PLUGIN_KEY,
        NODED_KEY,
        VOLCANO_SCHEDULER_KEY,
        VOLCANO_CONTROLLER_KEY,
        NPU_EXPORTER_KEY,
        MINDIO_KEY,
    ]

    def __init__(self):
        """
        DL Log Saver
        """
        super().__init__()
        self.device_plugin_list = []
        self.noded_log_list = []
        self.volcano_scheduler_list = []
        self.volcano_controller_list = []
        self.docker_runtime_list = []
        self.npu_exporter_list = []
        self.mindio_log_list = []

    def filter_log(self, file_dir: str):
        """
        Distribute a valid dl directories path to corresponding handling functions
        :param file_dir: a dir to store various dl log dir
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        dir_list = safe_list_dir(file_dir)
        for dir_name in dir_list:
            if dir_name in self.DL_LOG_LABEL_LIST or self.DOCKER_RUNTIME_DIRECTORY in dir_name:
                self._record_dl_log(os.path.join(file_dir, dir_name))

    def get_device_plugin_list(self):
        return (
            self.device_plugin_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.DEVICEPLUGIN_SOURCE, [])
        )

    def get_volcano_scheduler_list(self):
        return (
            self.volcano_scheduler_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.VOLCANO_SCHEDULER_SOURCE, [])
        )

    def get_volcano_controller_list(self):
        return (
            self.volcano_controller_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.VOLCANO_CONTROLLER_SOURCE, [])
        )

    def get_docker_runtime_list(self):
        return (
            self.docker_runtime_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.DOCKER_RUNTIME_SOURCE, [])
        )

    def get_npu_exporter_list(self):
        return (
            self.npu_exporter_list if not self.is_sdk_input else self.log_map.get(regular_table.NPU_EXPORTER_SOURCE, [])
        )

    def get_noded_list(self):
        return self.noded_log_list if not self.is_sdk_input else self.log_map.get(regular_table.NODEDLOG_SOURCE, [])

    def get_mindio_log_list(self):
        return self.mindio_log_list if not self.is_sdk_input else self.log_map.get(regular_table.MINDIO_SOURCE, [])

    def _record_dl_log(self, dir_path):
        """
        Record valid dl log file paths to the responding list
        :param dir_path: a dir stores device plugin logs
        """
        for root, _, files in safe_walk(dir_path):
            for filename in files:
                if filename.startswith(self.DEVICE_PLUGIN_KEY) and filename.endswith(self.LOG_SUFFIX):
                    self.device_plugin_list.append(os.path.join(root, filename))
                    continue
                if filename.startswith(self.NODED_KEY) and filename.endswith(self.LOG_SUFFIX):
                    self.noded_log_list.append(os.path.join(root, filename))
                    continue
                if filename.startswith(self.VOLCANO_SCHEDULER_KEY) and filename.endswith(self.LOG_SUFFIX):
                    self.volcano_scheduler_list.append(os.path.join(root, filename))
                    continue
                if filename.startswith(self.VOLCANO_CONTROLLER_KEY) and filename.endswith(self.LOG_SUFFIX):
                    self.volcano_controller_list.append(os.path.join(root, filename))
                    continue
                if (
                    filename.startswith(self.DOCKER_RUNTIME_RUN_KEY) or filename.startswith(self.DOCKER_HOOK_RUN_KEY)
                ) and filename.endswith(self.LOG_SUFFIX):
                    self.docker_runtime_list.append(os.path.join(root, filename))
                    continue
                if filename.startswith(self.NPU_EXPORTER_KEY) and filename.endswith(self.LOG_SUFFIX):
                    self.npu_exporter_list.append(os.path.join(root, filename))
                    continue
                if filename.startswith(self.MINDIO_KEY):
                    self.mindio_log_list.append(os.path.join(root, filename))


class AMCTLogSaver(BaseLogSaver):
    LOG_TYPE = "amct log"
    CENTRALIZED_STORAGE_DIRECTORY = "amct_log"
    CMD_ARG_KEYS = ["amct_log"]

    AMCT_KEY = "amct"
    LOG_SUFFIX = ".log"

    def __init__(self):
        """
        AMCT Log Saver
        """
        super().__init__()
        self.amct_log_list = []

    def filter_log(self, file_dir: str):
        """
        Distribute valid amct directories path to corresponding handling functions
        :param file_dir: a dir to store various amct log dir
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        for root, _, files in safe_walk(file_dir):
            for filename in files:
                if filename.startswith(self.AMCT_KEY) and filename.endswith(self.LOG_SUFFIX):
                    self.amct_log_list.append(os.path.join(root, filename))

    def get_amct_log(self):
        return self.amct_log_list if not self.is_sdk_input else self.log_map.get(regular_table.AMCT_SOURCE, [])


class MindieLogSaver(BaseLogSaver):
    LOG_TYPE = "mindie log"
    CENTRALIZED_STORAGE_DIRECTORY = "mindie"
    CMD_ARG_KEYS = ["mindie_log"]

    MINDIE_KEY = "mindie-"
    LOG_SUFFIX = ".log"
    CERT_MODULE_KEY = "mindie-cert"
    MINDIE_CLUSTER_KEY = "mindie_cluster_log"

    def __init__(self):
        super().__init__()
        self.mindie_log_list = []
        self.mindie_cluster_log_list = []

    def filter_log(self, file_dir: str):
        """
        Filter MindIE log file into the list, excluded faults are not listed
        :param file_dir: a dir to store mindie log files
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        for root, dirs, files in safe_walk(file_dir):
            # 添加 mindIE 通过k8s导出的日志，日志包含实例信息，用于切分实例
            if self.MINDIE_CLUSTER_KEY in dirs:
                mindie_cluster_dir = os.path.join(root, self.MINDIE_CLUSTER_KEY)
                self.filter_mindie_cluster_log(mindie_cluster_dir)
            for filename in files:
                if os.path.basename(root) == self.MINDIE_CLUSTER_KEY:
                    continue
                if (
                    filename.startswith(self.MINDIE_KEY)
                    and filename.endswith(self.LOG_SUFFIX)
                    and not filename.startswith(self.CERT_MODULE_KEY)
                ):
                    self.mindie_log_list.append(os.path.join(root, filename))

    def filter_mindie_cluster_log(self, file_dir: str):
        for root, _, files in safe_walk(file_dir):
            for filename in files:
                self.mindie_cluster_log_list.append(os.path.join(root, filename))

    def get_mindie_log_list(self):
        return self.mindie_log_list if not self.is_sdk_input else self.log_map.get(regular_table.MINDIE_SOURCE, [])

    def get_mindie_clu_log_list(self):
        return (
            self.mindie_cluster_log_list
            if not self.is_sdk_input
            else self.log_map.get(regular_table.MINDIE_CLUSTER_SOURCE, [])
        )


@dataclass
class LogInfoSaver:
    source_file: str
    path: str
    device_id: int
    log_lines: list
    modification_time: str
    component: str

    def __lt__(self, other) -> bool:
        if not isinstance(other, LogInfoSaver):
            return NotImplemented
        return self.filename < other.filename

    @property
    def filename(self) -> str:
        if os.sep not in self.path:
            return self.path
        return os.path.basename(self.path)

    @property
    def dir_name(self) -> str:
        if os.sep not in self.path:
            return self.path
        return os.path.dirname(self.path)

    @property
    def device_id_str(self) -> str:
        return str(self.device_id) if self.device_id != -1 else "Unknown"

    def has_parent(self, keyword: str) -> bool:
        if os.sep not in self.path:
            return False
        split_path = self.path.split(os.sep)
        return keyword in split_path

    def parent_is(self, keyword: str) -> bool:
        return os.path.basename(os.path.dirname(self.path.rstrip(os.sep))) == keyword


class HostSnInfo:
    def __init__(self, log_dir, serial_number):
        self.log_dir = log_dir
        self.serial_number = serial_number


class BMCSNInfo:
    def __init__(self, slot_id, log_dir, serial_number, board_serial_number):
        self.slot_id = slot_id
        self.log_dir = log_dir
        self.serial_number = serial_number
        self.board_serial_number = board_serial_number


class LCNESNInfo:
    def __init__(self, slot_id, log_dir, serial_number, board_serial_number):
        self.slot_id = slot_id
        self.log_dir = log_dir
        self.serial_number = serial_number
        self.board_serial_number = board_serial_number


class EmptyObject:
    def __init__(self):
        self.__dict__ = {}


class SuperpodInfoSaver:
    def __init__(self):
        """
        超节点内host、bmc、lcne关联关系：
        A2/A3：
            【Host】<----整机SN----->【BMC】<----Board SN----->【UBM】
        A5：
            server:
                【Host】<----整机SN----->【BMC】<----整机SN----->【UBM】
            pod:
                【Host】<----整机SN----->【[BMC CPU]<----SlotId----->[BMC NPU]】<----SlotId----->【UBM CPU/NPU】
        """
        self.generation_info = DEFAULT_GENERATION_SIGN
        self.host_info_by_sn = {}  # {sn:HostSnInfo}

        self.bmc_info_by_board_sn = {}  # {board_sn:BMCSNInfo}
        self.bmc_info_by_sn = {}  # {sn:BMCSNInfo}
        self.bmc_info_by_slot = {}  # {slot:BMCSNInfo}

        self.lcne_info_by_board_sn = {}  # {board_sn:LCNESNInfo}
        self.lcne_info_by_sn = {}  # {sn:LCNESNInfo}
        self.lcne_info_by_slot = {}  # {slot:LCNESNInfo}

    def add_host_info(self, host_info_instance):
        if host_info_instance.serial_number:
            self.host_info_by_sn[host_info_instance.serial_number] = host_info_instance

    def add_bmc_sn_info(self, bmc_sn_info_instance):
        if bmc_sn_info_instance.board_serial_number:
            self.bmc_info_by_board_sn[bmc_sn_info_instance.board_serial_number] = bmc_sn_info_instance
        if bmc_sn_info_instance.serial_number:
            self.bmc_info_by_sn[bmc_sn_info_instance.serial_number] = bmc_sn_info_instance
        if bmc_sn_info_instance.slot_id:
            self.bmc_info_by_slot[bmc_sn_info_instance.slot_id] = bmc_sn_info_instance

    def add_lcne_sn_info(self, lcne_sn_info_instance):
        if lcne_sn_info_instance.board_serial_number:
            self.lcne_info_by_board_sn[lcne_sn_info_instance.board_serial_number] = lcne_sn_info_instance
        if lcne_sn_info_instance.serial_number:
            self.lcne_info_by_sn[lcne_sn_info_instance.serial_number] = lcne_sn_info_instance
        if lcne_sn_info_instance.slot_id:
            self.lcne_info_by_slot[lcne_sn_info_instance.slot_id] = lcne_sn_info_instance

    def find_host_by_bmc_worker_name(self, bmc_worker_name):
        # A5 pod
        if SLOT_INFO in bmc_worker_name and self.generation_info == GENERATION_SIGN_A5:
            return self._find_from_worker_name(bmc_worker_name)
        # A5 server or A2/A3
        for bmc_sn_info_instance in self.bmc_info_by_sn.values():
            log_dir_split = bmc_sn_info_instance.log_dir.split("/")
            instance_worker_name = log_dir_split[1] if len(log_dir_split) > 1 else None
            if instance_worker_name == bmc_worker_name:
                return self.host_info_by_sn.get(bmc_sn_info_instance.serial_number)
        return None

    def find_host_by_lcne_worker_name(self, lcne_worker_name):
        # A5 pod
        if SLOT_INFO in lcne_worker_name and self.generation_info == GENERATION_SIGN_A5:
            return self._find_from_worker_name(lcne_worker_name)
        # A5 server or A2/A3
        trav_dict = self.lcne_info_by_sn if self.generation_info == GENERATION_SIGN_A5 else self.lcne_info_by_board_sn
        for lcne_sn_info_instance in trav_dict.values():
            log_dir_split = lcne_sn_info_instance.log_dir.split("/")
            insinstance_worker_name = log_dir_split[1] if len(log_dir_split) > 1 else None
            if insinstance_worker_name == lcne_worker_name:
                return self._find_from_lcne(lcne_sn_info_instance)
        return None

    def save_to_json(self, save_path, file_name):
        topo_infos = []
        # Traverse all bmc_info_by_board_sn as connection hubs
        for host_sn_info_instance in self.host_info_by_sn.values():
            bmc_sn_info_instance = self.bmc_info_by_sn.get(host_sn_info_instance.serial_number)
            cpu_npu_slot_id_map = {v: k for k, v in NPU_CPU_SLOT_ID_MAP.items()}
            top_info_bmc = []
            top_info_lcne = []
            if bmc_sn_info_instance and bmc_sn_info_instance.slot_id:
                # A5 pod
                cpu_slot_id = bmc_sn_info_instance.slot_id
                npu_slot_id = cpu_npu_slot_id_map.get(cpu_slot_id, "")
                cpu_bmc_sn_info_instance = self.bmc_info_by_slot.get(cpu_slot_id)
                if cpu_bmc_sn_info_instance:
                    top_info_bmc.append(cpu_bmc_sn_info_instance.__dict__)
                npu_bmc_sn_info_instance = self.bmc_info_by_slot.get(npu_slot_id)
                if npu_bmc_sn_info_instance:
                    top_info_bmc.append(npu_bmc_sn_info_instance.__dict__)

                cpu_lcne_sn_info_instance = self.lcne_info_by_slot.get(cpu_slot_id)
                if cpu_lcne_sn_info_instance:
                    top_info_lcne.append(cpu_lcne_sn_info_instance.__dict__)
                npu_lcne_sn_info_instance = self.lcne_info_by_slot.get(npu_slot_id)
                if npu_lcne_sn_info_instance:
                    top_info_lcne.append(npu_lcne_sn_info_instance.__dict__)
            elif bmc_sn_info_instance:
                # A5 server or A2/A3
                top_info_bmc.append(bmc_sn_info_instance.__dict__)

                lcne_sn_info_instance = self.lcne_info_by_board_sn.get(bmc_sn_info_instance.board_serial_number)
                if self.generation_info == GENERATION_SIGN_A5:
                    lcne_sn_info_instance = self.lcne_info_by_sn.get(bmc_sn_info_instance.serial_number)
                if lcne_sn_info_instance:
                    top_info_lcne.append(lcne_sn_info_instance.__dict__)
            topo_info = {
                "host": (host_sn_info_instance or EmptyObject()).__dict__,
                "bmc": top_info_bmc,
                "lcne": top_info_lcne,
            }
            topo_infos.append(topo_info)
        with safe_write_open(os.path.join(save_path, file_name), mode='w+', encoding='utf-8') as file_stream:
            file_stream.write(json.dumps({"super_pod_topo_info": topo_infos}, ensure_ascii=False))

    def _find_from_lcne(self, lcne_sn_info_instance):
        bmc_sn_info_info_instance = self.bmc_info_by_board_sn.get(lcne_sn_info_instance.board_serial_number)
        if self.generation_info == GENERATION_SIGN_A5:
            bmc_sn_info_info_instance = self.bmc_info_by_sn.get(lcne_sn_info_instance.serial_number)
        host_info_instance = bmc_sn_info_info_instance and self.host_info_by_sn.get(
            bmc_sn_info_info_instance.serial_number
        )
        return host_info_instance

    def _find_from_worker_name(self, worker_name):
        slot_id = worker_name.split("_")[-1]
        if slot_id in NPU_CPU_SLOT_ID_MAP:
            # slot_id是npu板的。需要找到cpu板的slot_id
            slot_id = NPU_CPU_SLOT_ID_MAP.get(slot_id, "")
        bmc_sn_info_instance = self.bmc_info_by_slot.get(slot_id)
        return self.host_info_by_sn.get(bmc_sn_info_instance.serial_number) if bmc_sn_info_instance else None


@dataclass
class ServiceInfo:
    pid: str
    worker_name: str
    logic_device_id = ""
    phy_device_id = ""
    device_ip = ""

    def update_device_info(self, info_dict):
        """
        Update the base device info from base info dict
        :param info_dict: the base info
        """
        self.logic_device_id = info_dict.get("logic_device_id", "")
        self.phy_device_id = info_dict.get("phy_device_id", "")
        self.device_ip = info_dict.get("device_ip", "")

    def get_device_info_dict(self):
        """
        Get device info
        """
        return {
            "logic_device_id": self.logic_device_id,
            "phy_device_id": self.phy_device_id,
            "device_ip": self.device_ip,
        }


@dataclass
class InferGroup:
    infer_group_name: str
    device_num: int


class ParsedDataSaver:
    def __init__(self, data_path, args):
        """
        Parse data saver;
        :param data_path: fault diag data dir path
        """
        self.data_path = data_path
        self.worker_path_dict = dict()

        self.infer_task_flag = False
        self.board_sn_exist_tag = False
        self.bmc_dir_exist = False
        self.lcne_dir_exist = False

        self.cluster_info = dict()
        self.pid_device_dict = dict()
        self.ip_infer_group = dict()
        self.container_worker_map = dict()
        self.collect_infer_group = []
        self.infer_instance = ""
        self.infer_group_2_worker_path = dict()
        self.mindie_parse_result = MindIEParseResult()
        self.mindie_diag_result = MindIEDiagResult()
        self.infer_groups_device_map = dict()

        self.bmc_path_dict = dict()
        self.lcne_path_dict = dict()
        self.all_worker_path_dict = dict()
        self.scene = args.scene if hasattr(args, 'scene') else None
        self.output_path = args.output_path if hasattr(args, 'output_path') else None
        self.super_pod_info_saver = SuperpodInfoSaver()
        self.init_worker_data()
        self.init_infer_task()

    @staticmethod
    def get_server_info_dict(worker_dir):
        """
        Get the server info from server_info.json in each worker dir
        :param worker_dir: worker dir
        :return: device info
        """
        server_info_file = os.path.join(worker_dir, regular_table.SERVER_INFO_FILE)
        if not os.path.exists(server_info_file) or not os.path.isfile(server_info_file):
            return dict()
        server_info_dict = safe_read_json(server_info_file)
        return server_info_dict

    def init_worker_data(self):
        """
        Init parsed data by worker dir
        """
        if not self.data_path or not os.path.isdir(self.data_path):
            return
        for worker_dir in safe_list_dir(self.data_path):
            server_info_file = os.path.join(self.data_path, worker_dir, regular_table.SERVER_INFO_FILE)
            if os.path.isfile(server_info_file):
                server_info_dict = safe_read_json(server_info_file)
                self.board_sn_exist_tag = BOARD_SERIAL_NUMBER in server_info_dict

            if self.scene == SUPER_POD_SCENE:
                self.init_super_pod(worker_dir)
            else:
                worker_dir_path = os.path.join(self.data_path, worker_dir)
                if not os.path.isdir(worker_dir_path):
                    continue
                self.worker_path_dict.update({worker_dir: worker_dir_path})
                self.all_worker_path_dict.update({worker_dir: worker_dir_path})
        if self.scene == SUPER_POD_SCENE and not (self.bmc_dir_exist and self.lcne_dir_exist):
            fd_logger.error(
                "The bmc or lcne dir not exist in %s, not applicable to super_pod scenario diagnosis.",
                self.data_path,
            )
            raise InnerError(
                "The bmc or lcne dir not exist in {}, not applicable to super_pod scenario diagnosis.".format(
                    self.data_path
                )
            )

    def init_super_pod(self, worker_dir):
        for super_dir in safe_list_dir(os.path.join(self.data_path, worker_dir)):
            worker_dir_path = os.path.join(self.data_path, worker_dir, super_dir)
            server_info_dict = self.get_server_info_dict(worker_dir_path)
            if not os.path.isdir(worker_dir_path):
                continue
            if 'bmc' in worker_dir:
                self.bmc_dir_exist = True
                self.bmc_path_dict.update({f"BMC:{super_dir}": worker_dir_path})
                self.all_worker_path_dict.update({f"BMC:{super_dir}": worker_dir_path})
                slot_id = super_dir.split("_")[-1] if SLOT_INFO in super_dir else ""
                self.super_pod_info_saver.add_bmc_sn_info(
                    BMCSNInfo(
                        slot_id,
                        os.path.join(worker_dir, super_dir),
                        server_info_dict.get(SERIAL_NUMBER, ""),
                        server_info_dict.get(BOARD_SERIAL_NUMBER, ""),
                    )
                )
            elif 'lcne' in worker_dir:
                self.lcne_dir_exist = True
                self.lcne_path_dict.update({f"LCNE:{super_dir}": worker_dir_path})
                self.all_worker_path_dict.update({f"LCNE:{super_dir}": worker_dir_path})
                slot_id = super_dir.split("_")[-1] if SLOT_INFO in super_dir else ""
                self.super_pod_info_saver.add_lcne_sn_info(
                    LCNESNInfo(
                        slot_id,
                        os.path.join(worker_dir, super_dir),
                        server_info_dict.get(SERIAL_NUMBER, ""),
                        server_info_dict.get(BOARD_SERIAL_NUMBER, ""),
                    )
                )
            else:
                self.worker_path_dict.update({super_dir: worker_dir_path})
                self.all_worker_path_dict.update({super_dir: worker_dir_path})
                self.super_pod_info_saver.add_host_info(
                    HostSnInfo(os.path.join(worker_dir, super_dir), server_info_dict.get(SERIAL_NUMBER, ""))
                )

    def init_infer_task(self):
        """
        Init infer task
        """
        # 查找mindie-cluster-info.json文件，判断是否为推理任务
        for worker_dir_path in self.worker_path_dict.values():
            rc_infer_file = os.path.join(worker_dir_path, regular_table.INFER_FILE)
            if os.path.exists(rc_infer_file):
                self.cluster_info = safe_read_json(rc_infer_file)
                self.infer_task_flag = True
                break
        if not self.infer_task_flag:
            return
        # 解析server-info.json，保存container_ip和device实例
        ip_device_dict = {}  # {container_ip: [device_instance...]}
        for worker_name, worker_dir_path in self.worker_path_dict.items():
            server_info_path = os.path.join(worker_dir_path, regular_table.CONTAINER_FILE)
            if not os.path.exists(server_info_path):
                logger.warning("The file does not exist: %s", server_info_path)
                continue
            container_info = safe_read_json(server_info_path)
            container_ip = container_info.get("container_ip", "")
            self.container_worker_map.update({container_ip: worker_name})
            for pid, device_info in container_info.get("device_info", {}).items():
                device_instance = ServiceInfo(pid, worker_name)
                device_instance.update_device_info(device_info)
                ip_device_dict.setdefault(container_ip, []).append(device_instance)
                # 使用worker_name+pid作为key防止不同节点同pid覆盖
                self.pid_device_dict.update({(worker_name + pid): device_instance})
            self.mindie_parse_result.link_error_info_map.update(container_info.get("link_error_info", {}))
            self.mindie_parse_result.pull_kv_error_map.update(container_info.get("pull_kv_error_info", {}))
        # 处理mindie-cluster-info.json内容，保存container_ip和infer_group实例
        infer_group_dict = {}
        for infer_group_name, ip_list in self.cluster_info.items():
            for ip in ip_list:
                device_instance_list = ip_device_dict.get(ip, [])
                # 计算每个推理组的device_num
                if infer_group_name in infer_group_dict:
                    infer_group_instance = infer_group_dict.get(infer_group_name)
                    infer_group_instance.device_num += len(device_instance_list)
                else:
                    infer_group_instance = InferGroup(infer_group_name, len(device_instance_list))
                    infer_group_dict.update({infer_group_name: infer_group_instance})
                self.ip_infer_group.update({ip: infer_group_instance})
        # 获取采集到日志的推理组
        for worker_dir_path in self.worker_path_dict.values():
            server_info_path = os.path.join(worker_dir_path, regular_table.CONTAINER_FILE)
            if not os.path.exists(server_info_path):
                logger.warning("The file does not exist: %s", server_info_path)
                continue
            container_info = safe_read_json(server_info_path)
            container_ip = container_info.get("container_ip", "")
            infer_group_instance = self.ip_infer_group.get(container_ip)
            if not infer_group_instance:
                raise InnerError("Divide P/D instance failed. Please check the rankTable info from Pod log")
            self.infer_group_2_worker_path.setdefault(infer_group_instance.infer_group_name, []).append(worker_dir_path)
            if not infer_group_instance or infer_group_instance.infer_group_name in self.collect_infer_group:
                continue
            self.collect_infer_group.append(infer_group_instance.infer_group_name)
        self.coll_global_device_ip_info()

    def coll_global_device_ip_info(self):
        """
        Collecting Global vNIC information
        """
        for worker_name, worker_dir_path in self.worker_path_dict.items():
            path_list = collect_parse_results(worker_dir_path, "rc-parser.json")
            rc_parser_file = path_list[0] if path_list else ""
            if not os.path.exists(rc_parser_file):
                logger.warning("The file does not exist: %s", rc_parser_file)
                continue
            rc_parser_dict = safe_read_json(rc_parser_file)
            for pid_info in rc_parser_dict.values():
                base_info = pid_info.get("base", dict())
                phy_device_id = base_info.get("phy_device_id", "")
                device_ip = base_info.get("device_ip")
                if device_ip and IPAddress.is_valid_ip(device_ip):
                    device_id = phy_device_id or base_info.get("logic_device_id", "")
                    self.infer_groups_device_map.update({device_ip: (worker_name, device_id)})
                vNic_ip = base_info.get("vNic_ip")
                if vNic_ip and IPAddress.is_valid_ip(vNic_ip):
                    self.infer_groups_device_map.update({vNic_ip: (worker_name, phy_device_id)})

    def get_worker_plog_dict(self):
        """
        Get the parsed plog path list categorized by worker id;
        :return: worker plog dict
        """
        worker_plog_dict = dict()
        for worker_name, worker_dir in self.worker_path_dict.items():
            plog_list = []
            for file in safe_list_dir(worker_dir):
                if file.startswith("plog-parser-"):
                    plog_list.append(os.path.join(worker_dir, file))
            worker_plog_dict.update({worker_name: plog_list})
        return worker_plog_dict

    def get_device_info_from_json(self, worker_name):
        """
        Get the device info from device_ip_info.json in each worker dir
        :param worker_name: worker name
        :return: device info
        """
        worker_dir = self.get_worker_dir_path(worker_name)
        device_file = os.path.join(worker_dir, regular_table.DEVICE_IP_FILE)
        if not os.path.exists(device_file) or not os.path.isfile(device_file):
            return dict()
        device_info_dict = safe_read_json(device_file)
        return device_info_dict

    def get_worker_dir_path(self, worker_name):
        """
        Get the worker dir path by worker id;
        :param worker_name: worker name
        :return: worker dir
        """
        return self.all_worker_path_dict.get(worker_name, "")

    def get_all_worker_dir_path(self):
        """
        Get all worker dir path categorized by worker id;
        :return: worker dir dict
        """
        return self.worker_path_dict


@dataclass
class MatchedCustomInfo:
    custom_file_info: CustomFileInfo = None
    custom_log_list: List[str] = field(default_factory=list)
    sdk_custom_log_map: Dict[str, List[LogInfoSaver]] = None


class CustomLogSaver(BaseLogSaver):
    LOG_TYPE = "custom log"
    CMD_ARG_KEYS = ["custom_log"]

    def __init__(self):
        super().__init__()
        self.custom_config = get_config_info() if os.path.exists(CUSTOM_CONFIG_PATH) else ConfigInfo()
        self.custom_info_list = []

    def filter_log(self, file_dir: str):
        """
        Filter custom log file
        :param file_dir: custom log dir path
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        for file_info in self.custom_config.custom_parse_file:
            file_path_glob = os.path.join(file_dir, file_info.file_path_glob)
            loop_num = 0
            each_custom_log_list = []
            for file_path in glob.iglob(file_path_glob):
                try:
                    file_path = check_symlink(file_path)
                except (PathError, FileNotExistError) as err:
                    logger.warning("Failed to check custom parsing file path: [%s], error: %s", file_path, str(err))
                    continue
                if not os.path.isfile(file_path):
                    logger.warning("The path should be a file: %s", file_path)
                    continue
                if loop_num > WORKER_MAX_NUM:
                    logger.warning("The number of files matched by %s exceeds %s.", file_path_glob, WORKER_MAX_NUM)
                    break
                each_custom_log_list.append(file_path)
                loop_num += 1

            matched_info = MatchedCustomInfo(custom_file_info=file_info, custom_log_list=each_custom_log_list)
            self.custom_info_list.append(matched_info)

    def get_custom_log_list(self) -> list:
        """
        Get custom log list for kg parse
        :return: custom log list
        """
        log_list = []
        for info in self.custom_info_list:
            log_list.extend(info.custom_log_list)
        return log_list

    def get_custom_info_list(self) -> list:
        """
        Get custom info list for kg parse
        :return: custom info list
        """
        if self.is_sdk_input:
            matched_info = MatchedCustomInfo(sdk_custom_log_map=self.log_map)
            self.custom_info_list.append(matched_info)
        return self.custom_info_list


class PyMotorVLLMLogSaver(BaseLogSaver):
    """
    Saver for PyMotor + vLLM logs from shared log directory.

    Collects vllm-*.log (vLLM + PyMotor NodeManager/EngineServer),
    mindie-motor-*.log (PyMotor controller/coordinator) and mmc-*.log (Memcache) files.
    """

    LOG_TYPE = "pymotor_vllm log"
    CENTRALIZED_STORAGE_DIRECTORY = "pymotor_vllm_log"
    CMD_ARG_KEYS = ["pymotor_vllm_log"]

    def __init__(self):
        super().__init__()
        self.pymotor_vllm_log_list = []

    def filter_log(self, file_dir: str):
        """
        Filter vLLM, PyMotor and Memcache log files from shared directory.
        :param file_dir: directory containing vllm-*.log, mindie-motor-*.log and mmc-*.log
        """
        if not file_dir or not os.path.isdir(file_dir):
            return
        for root, _, files in safe_walk(file_dir):
            for filename in files:
                if (
                    re.match(regular_table.VLLM_FILENAME_PATTERN, filename)
                    or re.match(regular_table.PYMOTOR_FILENAME_PATTERN, filename)
                    or re.match(regular_table.MMC_FILENAME_PATTERN, filename)
                ):
                    self.pymotor_vllm_log_list.append(os.path.join(root, filename))

    def get_pymotor_vllm_log_list(self):
        """
        Get list of PyMotor/vLLM log file paths.
        :return: list of file paths
        """
        if self.is_sdk_input:
            return self.log_map.get(regular_table.PYMOTOR_VLLM_SOURCE, [])
        return self.pymotor_vllm_log_list
