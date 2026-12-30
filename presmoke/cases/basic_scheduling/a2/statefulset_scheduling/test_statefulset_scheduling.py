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
from uuid import uuid4

from presmoke.set_env import CASES_DIR, ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.job_tools import create_resource, delete_resource, get_npu_devices, wait_for_npu_pods


class StatefulSetSchedulingTest(unittest.TestCase):
    def test_statefulset_single_node_scheduling(self):
        """Verify the first StatefulSet Pod is Ready with eight distinct NPUs."""
        client = ClassCLI(ipv4_address, username, password)
        self.addCleanup(client.close)
        namespace = 'default'
        templates = CASES_DIR / 'basic_scheduling/yaml/a2'

        # Register cleanup before creating both resources in case only one succeeds.
        name = f'presmoke-{uuid4().hex[:16]}'
        self.addCleanup(delete_resource, client, namespace, 'service', name)
        self.addCleanup(delete_resource, client, namespace, 'statefulset', name)
        create_resource(client, namespace, templates / 'statefulset_1x8.yaml', name=name)

        pod = wait_for_npu_pods(client, namespace, f'deploy-name={name}')[0]
        self.assertEqual(pod['metadata']['name'], f'{name}-0')
        devices = get_npu_devices(pod)
        self.assertEqual(len(devices), 8, devices)
