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
"""ascend-clusterops-agent 预冒烟：构建镜像并部署后验证组件可用。"""

import logging
import unittest

from presmoke.tools.clusterops_deployer.clusterops_installer import ClusterOpsAgentInstaller, clusterops_changed


@unittest.skipUnless(clusterops_changed(), "component/ascend-clusterops-agent not changed in this PR")
class ClusterOpsAgentPresmokeTest(unittest.TestCase):
    """安装冒烟：agent-core 与 node-collector 就绪，工具接口可访问。"""

    @classmethod
    def setUpClass(cls):
        logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s: %(message)s")
        cls.installer = ClusterOpsAgentInstaller.shared()

    def test_pods_running_and_kubectl_plugin(self):
        """最小冒烟：agent-core 与 node-collector 就绪，kubectl 插件可用。"""
        states = self.installer.pod_states()
        for prefix in ("agent-core", "node-collector"):
            pods = [name for name in states if name.startswith(prefix)]
            self.assertTrue(pods, "%s pod not found: %s" % (prefix, states))
            for name in pods:
                self.assertEqual("Running", states[name], "%s is %s" % (name, states[name]))
        for plugin in ("ascend-diag", "clusterops"):
            code, _, _ = self.installer.shell.run("kubectl %s --help >/dev/null 2>&1" % plugin, check=False)
            self.assertEqual(0, code, "kubectl %s plugin not available" % plugin)

    def test_install_and_probe_tools_api(self):
        catalog = self.installer.tools_catalog()
        tool_names = [tool.get("name") for tool in catalog.get("tools", [])]
        self.assertIn("diagnose", tool_names)
