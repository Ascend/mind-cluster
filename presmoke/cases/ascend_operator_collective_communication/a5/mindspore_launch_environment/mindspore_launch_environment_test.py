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
"""A5 MindSpore Scheduler and Worker launch environment pre-smoke."""

import logging
import shlex
import unittest
from pathlib import Path

from presmoke.cases.ascend_operator_collective_communication.launch_environment_common import (
    LaunchEnvironmentCaseMixin,
)
from presmoke.set_env import ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI

LOGGER = logging.getLogger(__name__)

SCHEDULER_ROLE = "scheduler"
WORKER_ROLE = "worker"
RESOURCE_DIR = Path(__file__).resolve().parent / "resources_0001"


@unittest.skipUnless(ipv4_address, "not a presmoke runner")
class MindSporeLaunchEnvironmentA5Test(LaunchEnvironmentCaseMixin, unittest.TestCase):
    """Validate A5 Scheduler and Worker MindSpore launch environment variables."""

    JOB_NAME = "presmoke-a5-mindspore-launch-2x8"
    JOB_YAML = RESOURCE_DIR / "ascendjob_2x8.yaml"
    NPU_RESOURCE = "huawei.com/npu"
    EXPECTED_NODE_COUNT = 2
    EXPECTED_POD_COUNT = 3
    EXPECTED_DEVICES_PER_POD = 8
    EXPECTED_ROLE_COUNTS = {SCHEDULER_ROLE: 1, WORKER_ROLE: 2}
    EXPECTED_LOCAL_WORKER = "8"
    EXPECTED_WORKER_NUM = "16"
    EXPECTED_MS_ROLE_SCHED = "MS_SCHED"
    EXPECTED_MS_ROLE_WORKER = "MS_WORKER"
    EXPECTED_SCHED_PORT = "2222"

    def test_mindspore_launch_environment(self):
        """Verify A5 MindSpore Scheduler and Worker roles, scheduler endpoint, and worker process counts."""
        client = ClassCLI(ipv4_address, username, password)
        self.addCleanup(client.close)
        self.addCleanup(self._cleanup_case_resources, client)
        self._cleanup_case_resources(client)

        self._assert_ready_nodes(client)
        client.run_checked(f"kubectl apply -f {shlex.quote(str(self.JOB_YAML))}", timeout=60)

        pods = self._wait_for_pods(client)
        pods_by_role = self._group_pods_by_role(pods)
        scheduler = pods_by_role[SCHEDULER_ROLE][0]
        workers = pods_by_role[WORKER_ROLE]
        self._assert_device_requests(workers, roles=(WORKER_ROLE,))

        service = self._wait_for_service(client, SCHEDULER_ROLE)
        self._assert_service_selects_pod(service, scheduler, SCHEDULER_ROLE)
        service_ip, service_port = self._get_service_address(service, self.EXPECTED_SCHED_PORT)
        scheduler_env = self._read_container_env(client, scheduler)
        worker_envs = [self._read_container_env(client, worker) for worker in workers]
        scheduler_ip = (scheduler.get("status") or {}).get("podIP")
        self.assertTrue(scheduler_ip, "scheduler pod has no Pod IP")
        self._assert_mindspore_environments(
            scheduler_env,
            worker_envs,
            scheduler_ip,
            service_ip,
            service_port,
        )

    def _assert_mindspore_environments(
        self,
        scheduler_env,
        worker_envs,
        scheduler_ip,
        service_ip,
        service_port,
    ):
        self.assertEqual(
            self.EXPECTED_MS_ROLE_SCHED,
            scheduler_env.get("MS_ROLE"),
            "unexpected Scheduler MS_ROLE",
        )
        self.assertEqual(
            scheduler_ip,
            scheduler_env.get("MS_SCHED_HOST"),
            "Scheduler MS_SCHED_HOST must be the Scheduler Pod IP",
        )
        self.assertEqual(
            service_port,
            scheduler_env.get("MS_SCHED_PORT"),
            "unexpected Scheduler MS_SCHED_PORT",
        )

        for index, environment in enumerate(worker_envs):
            label = f"Worker[{index}] {environment.get('MS_NODE_RANK', '')}".strip()
            self.assertEqual(
                self.EXPECTED_MS_ROLE_WORKER,
                environment.get("MS_ROLE"),
                f"unexpected {label} MS_ROLE",
            )
            self.assertEqual(
                service_ip,
                environment.get("MS_SCHED_HOST"),
                f"{label} MS_SCHED_HOST must be the Scheduler Service ClusterIP",
            )
            self.assertEqual(
                service_port,
                environment.get("MS_SCHED_PORT"),
                f"unexpected {label} MS_SCHED_PORT",
            )
            self.assertEqual(
                self.EXPECTED_LOCAL_WORKER,
                environment.get("MS_LOCAL_WORKER"),
                f"unexpected {label} MS_LOCAL_WORKER",
            )
            self.assertEqual(
                self.EXPECTED_WORKER_NUM,
                environment.get("MS_WORKER_NUM"),
                f"unexpected {label} MS_WORKER_NUM",
            )
            LOGGER.info(
                "verified %s env: MS_ROLE=%s MS_SCHED_HOST=%s MS_SCHED_PORT=%s MS_LOCAL_WORKER=%s MS_WORKER_NUM=%s",
                label,
                environment.get("MS_ROLE"),
                environment.get("MS_SCHED_HOST"),
                environment.get("MS_SCHED_PORT"),
                environment.get("MS_LOCAL_WORKER"),
                environment.get("MS_WORKER_NUM"),
            )

        LOGGER.info(
            "verified Scheduler env: MS_ROLE=%s MS_SCHED_HOST=%s MS_SCHED_PORT=%s",
            scheduler_env.get("MS_ROLE"),
            scheduler_env.get("MS_SCHED_HOST"),
            scheduler_env.get("MS_SCHED_PORT"),
        )
