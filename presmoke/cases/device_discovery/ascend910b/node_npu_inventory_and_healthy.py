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
from presmoke.cases.device_discovery.npu_inventory import NodeNpuInventory


class TestAscend910BNodeNpuInventory(NodeNpuInventory):
    def test_node_npu_inventory_and_healthy(self):
        """Compare the 910B chip count with Ascend910 resources and check the plugin's health report."""
        self.check_inventory("Ascend910B", "huawei.com/Ascend910")
