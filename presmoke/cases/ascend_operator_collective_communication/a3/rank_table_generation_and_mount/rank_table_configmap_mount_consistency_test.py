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
"""A3 single-node 1.2 RankTable ConfigMap and mounted-content consistency pre-smoke."""

import unittest
from pathlib import Path

from presmoke.cases.ascend_operator_collective_communication.a3.rank_table_generation_and_mount.common import (
    RankTableA3CaseMixin,
)
from presmoke.set_env import ipv4_address

RESOURCE_DIR = Path(__file__).resolve().parent / "resources_0003"


@unittest.skipUnless(ipv4_address, "not a presmoke runner")
class RankTableConfigMapMountConsistencyA3Test(RankTableA3CaseMixin, unittest.TestCase):
    """Validate the A3 ConfigMap hccl.json equals the file mounted in the Pod."""

    JOB_NAME = "presmoke-a3-ranktable-consistency"
    CONFIGMAP_NAME = "rings-config-presmoke-a3-ranktable-consistency"
    CONFIGMAP_YAML = RESOURCE_DIR / "ranktable_configmap.yaml"
    JOB_YAML = RESOURCE_DIR / "ascendjob_1x16.yaml"
    EXPECTED_POD_COUNT = 1
    EXPECTED_NODE_COUNT = 1
    EXPECTED_SERVER_COUNT = 1
    EXPECTED_DEVICES_PER_POD = 16
    COMPARE_CONFIGMAP = True

    def test_configmap_and_mounted_hccl_match(self):
        """Verify A3 ConfigMap hccl.json matches the hccl.json mounted in the Pod."""
        self._run_rank_table_case()
