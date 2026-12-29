#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026. Huawei Technologies Co.,Ltd. All rights reserved.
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
import unittest

from presmoke.cases.component_apply.yaml_deployment.common import deploy_for_test
from presmoke.tools.component_deploy.base_deployer import RDMA_DEVICE_PLUGIN


class RdmaDevicePluginDeploymentTest(unittest.TestCase):
    def test_rdma_device_plugin_deployment(self):
        """Deploy the RDMA device plugin and verify the running image."""
        deploy_for_test(self, RDMA_DEVICE_PLUGIN)
