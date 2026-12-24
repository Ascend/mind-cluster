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
import os
import unittest

from ascend_fd.configuration.config import DEFAULT_USER_CONF, KNOWLEDGE_GRAPH_CONF
from ascend_fd.model.context import KGParseCtx
from ascend_fd.model.parse_info import KGParseFilePath
from ascend_fd.pkg.parse.knowledge_graph.parser.host_os_parser import HostMsgParser
from ascend_fd.pkg.parse.knowledge_graph.parser.npu_device_parse import NpuHostLogParser
from ascend_fd.utils.load_kg_config import ParseRegexMap

TESTCASE_KG_PARSE_INPUT = os.path.join(
    os.path.dirname(os.path.dirname(os.path.realpath(__file__))), "st_module_testcase", "kg_parse"
)
EVENT_CODE = "event_code"
OCCUR_TIME = "occur_time"
SOURCE_DEVICE = "source_device"


class KgParse0x40F84E00TestCase(unittest.TestCase):
    def setUp(self) -> None:
        params = {
            "default_conf": ParseRegexMap([KNOWLEDGE_GRAPH_CONF]).get_parse_regex(),
            "user_conf": ParseRegexMap([DEFAULT_USER_CONF]).get_parse_regex(),
            "start_time": "1999-10-01 03:40:50.000000",
            "end_time": "2999-10-01 03:40:50.000000",
        }
        self.host_os_parser = HostMsgParser(params)
        self.npu_host_parser = NpuHostLogParser(params)

    def test_host_os_0x40f84e00_device_id(self):
        parse_ctx = KGParseCtx(
            parse_file_path=KGParseFilePath(
                host_log_path=[os.path.join(TESTCASE_KG_PARSE_INPUT, "messages_0x40F84E00_device_id")]
            )
        )
        event_list, _ = self.host_os_parser.parse(parse_ctx, "test_task_id")
        self.assertEqual(2, len(event_list))
        self.assertEqual(
            {("0x40F84E00", "0"), ("0x40F84E00", "1")},
            {(event[EVENT_CODE], event[SOURCE_DEVICE]) for event in event_list},
        )

    def test_npu_host_kernel_0x40f84e00(self):
        file_path = os.path.join(TESTCASE_KG_PARSE_INPUT, "slog", "host", "host_kernel_0x40F84E00.log")
        event_list = self.npu_host_parser._parse_single_file(file_path)
        self.assertEqual(1, len(event_list))
        self.assertEqual("0x40F84E00", event_list[0][EVENT_CODE])
        self.assertEqual("0", event_list[0][SOURCE_DEVICE])
        self.assertEqual("2026-12-24 02:30:51.727115", event_list[0][OCCUR_TIME])
