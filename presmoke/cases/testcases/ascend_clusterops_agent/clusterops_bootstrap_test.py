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
"""discover 阶段最先被 import：触发 clusterops-agent 自动安装，并校验 import 已生效。"""

import os
import unittest

from presmoke.tools.clusterops_deployer.clusterops_installer import ClusterOpsAgentInstaller, clusterops_changed


@unittest.skipUnless(clusterops_changed(), "component/ascend-clusterops-agent not changed in this PR")
@unittest.skipUnless(os.getenv("ipv4_address"), "not a presmoke runner")
class ClusterOpsBootstrapTest(unittest.TestCase):
    def test_install_triggered_on_import(self):
        """安装只能在 import 阶段完成，状态不是 ready 说明自动安装没有生效。"""
        self.assertEqual("ready", os.getenv("CLUSTEROPS_PRESMOKE_STATUS"), "install not triggered by import")
        self.assertTrue(ClusterOpsAgentInstaller.shared().deployed, "clusterops-agent not deployed")
