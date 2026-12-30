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
"""Shared PyTorch launch-environment pre-smoke flow."""

import logging
import shlex

from presmoke.cases.ascend_operator_collective_communication.launch_environment_common import (
    LaunchEnvironmentCaseMixin,
)
from presmoke.set_env import ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI

LOGGER = logging.getLogger(__name__)

MASTER_ROLE = "master"
WORKER_ROLE = "worker"


class PytorchLaunchEnvironmentCaseMixin(LaunchEnvironmentCaseMixin):
    """Validate Master and Worker PyTorch launch environment variables."""

    EXPECTED_POD_COUNT = 2
    EXPECTED_NODE_COUNT = 2
    EXPECTED_DEVICES_PER_POD = 8
    NPU_RESOURCE = "huawei.com/Ascend910"
    EXPECTED_LOCAL_WORLD_SIZE = "8"
    EXPECTED_WORLD_SIZE = "16"
    EXPECTED_MASTER_PORT = "2222"
    EXPECTED_ROLE_COUNTS = {MASTER_ROLE: 1, WORKER_ROLE: 1}
    EXPECTED_RANK_BY_ROLE = {MASTER_ROLE: "0", WORKER_ROLE: "1"}

    def _run_pytorch_launch_environment(self):
        client = ClassCLI(ipv4_address, username, password)
        self.addCleanup(client.close)
        self.addCleanup(self._cleanup_case_resources, client)
        self._cleanup_case_resources(client)

        self._assert_ready_nodes(client)
        client.run_checked(f"kubectl apply -f {shlex.quote(str(self.JOB_YAML))}", timeout=60)

        pods = self._wait_for_pods(client)
        pods_by_role = self._assert_pod_roles_and_nodes(pods)
        self._assert_device_requests(pods)
        service = self._wait_for_service(client, MASTER_ROLE)
        self._assert_service_selects_pod(service, pods_by_role[MASTER_ROLE][0], MASTER_ROLE)
        master_addr, master_port = self._get_service_address(service, self.EXPECTED_MASTER_PORT)

        environments = {
            role: self._read_container_env(client, role_pods[0]) for role, role_pods in pods_by_role.items()
        }
        self._assert_launch_environments(environments, master_addr, master_port)

    def _assert_pod_roles_and_nodes(self, pods):
        pods_by_role = self._group_pods_by_role(pods)
        node_names = {(pod.get("spec") or {}).get("nodeName") for pod in pods}
        self.assertEqual(
            self.EXPECTED_NODE_COUNT,
            len(node_names),
            f"Master and Worker must run on different nodes, got {sorted(node_names)}",
        )
        return pods_by_role

    def _assert_launch_environments(self, environments, master_addr, master_port):
        self.assertEqual(
            int(self.EXPECTED_LOCAL_WORLD_SIZE) * self.EXPECTED_POD_COUNT,
            int(self.EXPECTED_WORLD_SIZE),
            "test expectations are inconsistent",
        )
        for role, environment in environments.items():
            self.assertEqual(
                master_addr,
                environment.get("MASTER_ADDR"),
                f"{role} MASTER_ADDR does not point to master service",
            )
            self.assertEqual(
                master_port,
                environment.get("MASTER_PORT"),
                f"{role} MASTER_PORT does not point to master service port",
            )
            self.assertEqual(
                self.EXPECTED_RANK_BY_ROLE[role],
                environment.get("RANK"),
                f"unexpected {role} RANK",
            )
            self.assertEqual(
                self.EXPECTED_LOCAL_WORLD_SIZE,
                environment.get("LOCAL_WORLD_SIZE"),
                f"unexpected {role} LOCAL_WORLD_SIZE",
            )
            self.assertEqual(
                self.EXPECTED_WORLD_SIZE,
                environment.get("WORLD_SIZE"),
                f"unexpected {role} WORLD_SIZE",
            )
            LOGGER.info(
                "verified %s launch env: MASTER_ADDR=%s MASTER_PORT=%s RANK=%s LOCAL_WORLD_SIZE=%s WORLD_SIZE=%s",
                role,
                environment.get("MASTER_ADDR"),
                environment.get("MASTER_PORT"),
                environment.get("RANK"),
                environment.get("LOCAL_WORLD_SIZE"),
                environment.get("WORLD_SIZE"),
            )
