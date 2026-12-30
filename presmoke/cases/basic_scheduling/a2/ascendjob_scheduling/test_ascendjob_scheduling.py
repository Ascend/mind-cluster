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

from presmoke.set_env import CASES_DIR, ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.job_tools import create_resource, delete_resource, get_npu_devices, wait_for_ascend_job_pod


class AscendJobSchedulingTest(unittest.TestCase):
    def test_ascendjob_single_node_scheduling(self):
        """Verify that one Ready AscendJob Pod receives eight distinct NPUs."""
        client = ClassCLI(ipv4_address, username, password)
        self.addCleanup(client.close)
        namespace = 'default'
        manifest = CASES_DIR / 'basic_scheduling/yaml/a2/ascendjob_1x8.yaml'
        job_name = create_resource(client, namespace, manifest)
        self.addCleanup(delete_resource, client, namespace, 'ascendjob', job_name)

        pod = wait_for_ascend_job_pod(client, namespace, job_name)
        devices = get_npu_devices(pod)
        self.assertEqual(len(devices), 8, devices)
