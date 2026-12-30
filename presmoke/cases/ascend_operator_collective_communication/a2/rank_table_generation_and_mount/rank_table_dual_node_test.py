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
"""A2 dual-node 1.0 RankTable generation and mount pre-smoke."""

import unittest
from pathlib import Path

from presmoke.cases.ascend_operator_collective_communication.rank_table_common import (
    RankTableCaseMixin,
)
from presmoke.set_env import ipv4_address

RESOURCE_DIR = Path(__file__).resolve().parent / "resources_0002"


@unittest.skipUnless(ipv4_address, "not a presmoke runner")
class RankTableDualNodeA2Test(RankTableCaseMixin, unittest.TestCase):
    """Validate A2 dual-node RankTable 1.0 generation and container mount."""

    JOB_NAME = "presmoke-a2-ranktable-2x8"
    CONFIGMAP_NAME = "rings-config-presmoke-a2-ranktable-2x8"
    CONFIGMAP_YAML = RESOURCE_DIR / "ranktable_configmap.yaml"
    JOB_YAML = RESOURCE_DIR / "ascendjob_2x8.yaml"
    EXPECTED_POD_COUNT = 2
    EXPECTED_NODE_COUNT = 2
    EXPECTED_SERVER_COUNT = 2
    EXPECTED_DEVICES_PER_POD = 8

    def test_generates_and_mounts_a2_ranktable_2x8_v1(self):
        """Verify A2 dual-node 2x8p v1.0 RankTable generation, device mapping, and rank IDs."""
        self._run_rank_table_case()
