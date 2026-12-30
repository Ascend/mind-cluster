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
"""A2 dual-node PyTorch launch environment pre-smoke."""

import unittest
from pathlib import Path

from presmoke.cases.ascend_operator_collective_communication.pytorch_launch_environment_common import (
    PytorchLaunchEnvironmentCaseMixin,
)
from presmoke.set_env import ipv4_address

RESOURCE_DIR = Path(__file__).resolve().parent / "resources_0001"


@unittest.skipUnless(ipv4_address, "not a presmoke runner")
class PytorchLaunchEnvironmentA2Test(PytorchLaunchEnvironmentCaseMixin, unittest.TestCase):
    """Validate A2 Master and Worker PyTorch launch environment variables."""

    JOB_NAME = "presmoke-a2-pytorch-launch-2x8"
    JOB_YAML = RESOURCE_DIR / "ascendjob_2x8.yaml"
    NPU_RESOURCE = "huawei.com/Ascend910"
    EXPECTED_DEVICES_PER_POD = 8
    EXPECTED_LOCAL_WORLD_SIZE = "8"
    EXPECTED_WORLD_SIZE = "16"

    def test_dual_node_pytorch_launch_environment(self):
        """Verify A2 dual-node 2x8p PyTorch Master and Worker launch environment variables."""
        self._run_pytorch_launch_environment()
