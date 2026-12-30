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
"""A5 job validation rejects an invalid scaleout-type label."""

import json
import logging
import shlex
import time
import unittest
from pathlib import Path

from presmoke.cases.ascend_operator_collective_communication.a5.rank_table_generation_and_mount.common import (
    RankTableA5CaseMixin,
)
from presmoke.set_env import ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI

LOGGER = logging.getLogger(__name__)

NAMESPACE = "default"
RESOURCE_DIR = Path(__file__).resolve().parent / "resources_0001"
VALIDATION_TIMEOUT = 120
POLL_INTERVAL = 5
SCALEOUT_LABEL = "scaleout-type"
INVALID_SCALEOUT_VALUE = "invalid"
ERROR_TOKENS = (SCALEOUT_LABEL, INVALID_SCALEOUT_VALUE)


@unittest.skipUnless(ipv4_address, "not a presmoke runner")
class RejectInvalidScaleoutTypeA5Test(RankTableA5CaseMixin, unittest.TestCase):
    """Check A5 validation and status when scaleout-type is invalid."""

    JOB_NAME = "presmoke-a5-invalid-scaleout-type"
    CONFIGMAP_NAME = "rings-config-presmoke-a5-invalid-scaleout-type"
    CONFIGMAP_YAML = RESOURCE_DIR / "ranktable_configmap.yaml"
    JOB_YAML = RESOURCE_DIR / "ascendjob_invalid_scaleout_type.yaml"

    def test_rejects_invalid_scaleout_type(self):
        """Verify an invalid scaleout-type label is rejected and no completed valid hccl.json is produced."""
        client = ClassCLI(ipv4_address, username, password)
        self.addCleanup(client.close)
        self.addCleanup(self._cleanup_case_resources, client)
        self._cleanup_case_resources(client)

        client.run_checked(
            f"kubectl apply -f {shlex.quote(str(self.CONFIGMAP_YAML))}",
            timeout=60,
        )
        apply_result = client.execute_command(
            f"kubectl apply -f {shlex.quote(str(self.JOB_YAML))}",
            timeout=60,
        )
        job = self._wait_for_job_after_apply(client, apply_result)

        if job is None:
            self.assertNotEqual(
                apply_result["rc"],
                0,
                "kubectl apply returned success but the AscendJob was not created",
            )
            self._assert_scaleout_error(self._result_text(apply_result), "kubectl apply")
            LOGGER.info("AscendJob was rejected before creation with the expected scaleout-type error")
        else:
            failed_job = self._wait_for_failed_job(client)
            self._assert_failed_job(failed_job)
            self._check_validation_event(client)

        self._assert_no_completed_ranktable(client)

    def _wait_for_job_after_apply(self, client, apply_result):
        deadline = time.monotonic() + 10
        job = None
        while time.monotonic() < deadline:
            job = self._get_job(client)
            if job is not None or apply_result["rc"] != 0:
                break
            time.sleep(1)
        return job

    def _get_job(self, client):
        command = f"kubectl get ascendjob {shlex.quote(self.JOB_NAME)} -n {shlex.quote(NAMESPACE)} -o json"
        result = client.execute_command(command, timeout=30)
        if result["rc"] != 0:
            return None
        try:
            return json.loads(result["stdout"])
        except ValueError:
            return None

    def _wait_for_failed_job(self, client):
        deadline = time.monotonic() + VALIDATION_TIMEOUT
        last_state = "AscendJob was not found"
        while time.monotonic() < deadline:
            job = self._get_job(client)
            if job is not None:
                condition = self._failed_condition(job)
                if condition is not None:
                    return job
                last_state = "no Failed=True job condition"
            time.sleep(POLL_INTERVAL)

        self._dump_diagnostics(client, last_state)
        self.fail(f"AscendJob did not enter Failed state within {VALIDATION_TIMEOUT}s: {last_state}")

    def _failed_condition(self, job):
        conditions = ((job or {}).get("status") or {}).get("conditions") or []
        for condition in conditions:
            if not isinstance(condition, dict):
                continue
            if condition.get("type") == "Failed" and condition.get("status") == "True":
                return condition
        return None

    def _assert_failed_job(self, job):
        condition = self._failed_condition(job)
        self.assertIsNotNone(condition, "AscendJob has no Failed=True condition")
        self.assertEqual("JobValidFailed", condition.get("reason"), "unexpected Failed condition reason")
        self._assert_scaleout_error(condition.get("message") or "", "AscendJob condition")

    def _check_validation_event(self, client):
        event = self._find_validation_event(client)
        if event is None:
            LOGGER.info("no validation Event found; the Failed condition is sufficient")
            return
        self.assertEqual("InvalidScaleOutConfig", event.get("reason"), "unexpected validation event reason")
        self._assert_scaleout_error(event.get("message") or "", "validation event")
        LOGGER.info("validation event: reason=%s message=%s", event.get("reason"), event.get("message"))

    def _find_validation_event(self, client):
        command = f"kubectl get events -n {shlex.quote(NAMESPACE)} -o json"
        result = client.execute_command(command, timeout=30)
        if result["rc"] != 0:
            return None
        try:
            items = json.loads(result["stdout"]).get("items", [])
        except ValueError:
            return None
        for event in items:
            involved = event.get("involvedObject") or event.get("regarding") or {}
            if involved.get("name") != self.JOB_NAME:
                continue
            if involved.get("kind") not in (None, "", "AscendJob"):
                continue
            if event.get("reason") == "InvalidScaleOutConfig":
                return event
        return None

    def _assert_scaleout_error(self, message, source):
        text = (message or "").lower()
        missing = [token for token in ERROR_TOKENS if token not in text]
        self.assertFalse(
            missing,
            f"{source} does not clearly report invalid {SCALEOUT_LABEL}; missing {missing}: {message!r}",
        )

    def _result_text(self, result):
        return "\n".join(part for part in (result.get("stderr"), result.get("stdout")) if part)

    def _assert_no_completed_ranktable(self, client):
        pods = self._get_job_pods(client)
        self.assertEqual(
            0,
            len(pods),
            f"invalid job created Pods: {[pod['metadata']['name'] for pod in pods]}",
        )

        command = f"kubectl get configmap {shlex.quote(self.CONFIGMAP_NAME)} -n {shlex.quote(NAMESPACE)} -o json"
        result = client.execute_command(command, timeout=30)
        if result["rc"] != 0:
            text = self._result_text(result).lower()
            self.assertIn("notfound", text.replace(" ", ""), "failed to read the job ConfigMap")
            LOGGER.info("job ConfigMap does not exist; no completed hccl.json can be mounted")
            return

        try:
            configmap = json.loads(result["stdout"])
        except ValueError as exc:
            self.fail(f"invalid ConfigMap JSON for {self.CONFIGMAP_NAME}: {exc}")
        raw = (configmap.get("data") or {}).get("hccl.json")
        if not raw:
            LOGGER.info("job ConfigMap has no hccl.json; no completed RankTable was generated")
            return
        try:
            table = json.loads(raw)
        except ValueError:
            LOGGER.info("job ConfigMap hccl.json is not valid JSON; it is not a completed RankTable")
            return
        self.assertNotEqual(
            "completed",
            table.get("status") if isinstance(table, dict) else None,
            "invalid scaleout-type job produced a completed hccl.json",
        )
        LOGGER.info("job ConfigMap hccl.json status=%s", table.get("status") if isinstance(table, dict) else None)
