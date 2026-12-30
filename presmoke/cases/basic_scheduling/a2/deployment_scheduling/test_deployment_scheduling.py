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
from presmoke.tools.job_tools import create_resource, delete_resource, get_npu_devices, wait_for_npu_pods


class DeploymentSchedulingTest(unittest.TestCase):
    def test_two_deployments_share_one_node(self):
        """Verify two Deployments each receive four distinct NPUs on the same node."""
        client = ClassCLI(ipv4_address, username, password)
        self.addCleanup(client.close)
        namespace = 'default'
        template = CASES_DIR / 'basic_scheduling/yaml/a2/deployment_1x4.yaml'
        names = []
        for _ in range(2):
            name = create_resource(client, namespace, template)
            self.addCleanup(delete_resource, client, namespace, 'deployment', name)
            names.append(name)

        selector = f"deploy-name in ({','.join(names)})"
        pods = wait_for_npu_pods(client, namespace, selector, count=2)
        self.assertCountEqual([pod['metadata']['labels']['deploy-name'] for pod in pods], names)
        self.assertEqual(pods[0]['spec']['nodeName'], pods[1]['spec']['nodeName'])

        first_devices = get_npu_devices(pods[0])
        second_devices = get_npu_devices(pods[1])
        self.assertEqual(len(first_devices), 4, first_devices)
        self.assertEqual(len(second_devices), 4, second_devices)
        overlap = first_devices.intersection(second_devices)
        self.assertFalse(overlap, f'NPUs assigned to both Deployments: {overlap}')
