#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026. Huawei Technologies Co.,Ltd. All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    `http://www.apache.org/licenses/LICENSE-2.0`
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================

import unittest
from contextlib import closing

from presmoke.cases.component_apply.binary_deployment.common import binary_package
from presmoke.cases.component_apply.binary_deployment.exporter import check_exporter
from presmoke.set_env import ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.component_deploy.base_deployer import NPU_EXPORTER


class NpuExporterBinaryTest(unittest.TestCase):
    def test_start_npu_exporter(self):
        """Start the NPU Exporter binary on its own loopback port."""
        with binary_package(NPU_EXPORTER, NPU_EXPORTER) as binary:
            with closing(ClassCLI(ipv4_address, username, password)) as client:
                check_exporter(client, binary, '-ip=127.0.0.1', f'-logFile={binary.parent}/npu-exporter.log')
