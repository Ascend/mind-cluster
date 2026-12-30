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
"""Shared helpers for RankTable generation and mount pre-smoke cases."""

import json
import logging
import shlex
import time

from presmoke.cases.ascend_operator_collective_communication.common import (
    CLEANUP_TIMEOUT,
    CONTAINER_NAME,
    NAMESPACE,
    POD_READY_TIMEOUT,
    POLL_INTERVAL,
    is_eligible_node,
    pod_is_ready,
)
from presmoke.set_env import ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI

LOGGER = logging.getLogger(__name__)

RANK_TABLE_PATH = "/user/serverid/devindex/config/hccl.json"
DEVICE_ANNOTATIONS = (
    "ascend.kubectl.kubernetes.io/ascend-910-configuration",
    "ascend.kubectl.kubernetes.io/ascend-npu-configuration",
)
RANK_TABLE_READY_TIMEOUT = 240


def pod_devices(pod):
    annotations = (pod.get("metadata") or {}).get("annotations") or {}
    raw = next((annotations.get(key) for key in DEVICE_ANNOTATIONS if annotations.get(key)), None)
    if not raw:
        return None
    try:
        data = json.loads(raw)
    except ValueError:
        return None
    return data.get("devices") if isinstance(data, dict) else None


def device_pairs(devices):
    return sorted((str(device["device_id"]), str(device["device_ip"])) for device in devices)


def tables_equal(tables):
    values = list(tables.values())
    return bool(values) and all(table == values[0] for table in values[1:])


class RankTableCaseMixin:
    """Shared flow for RankTable generation and mount cases."""

    JOB_NAME = ""
    CONFIGMAP_NAME = ""
    CONFIGMAP_YAML = None
    JOB_YAML = None
    EXPECTED_POD_COUNT = 1
    EXPECTED_NODE_COUNT = 1
    EXPECTED_SERVER_COUNT = 1
    EXPECTED_DEVICES_PER_POD = 8
    EXPECTED_RANK_TABLE_VERSION = "1.0"
    NPU_RESOURCE = "huawei.com/Ascend910"
    COMPARE_CONFIGMAP = False

    def _run_rank_table_case(self):
        client = ClassCLI(ipv4_address, username, password)
        self.addCleanup(client.close)

        self._cleanup_case_resources(client)
        self.addCleanup(self._cleanup_case_resources, client)
        self._assert_ready_nodes(client)

        client.run_checked(
            f"kubectl apply -f {shlex.quote(str(self.CONFIGMAP_YAML))}",
            timeout=60,
        )
        client.run_checked(
            f"kubectl apply -f {shlex.quote(str(self.JOB_YAML))}",
            timeout=60,
        )

        allocations = self._wait_for_pod_allocations(client)
        self._assert_pod_nodes(allocations)
        pod_names = [pod["metadata"]["name"] for pod, _ in allocations]
        config_table = None
        if self.COMPARE_CONFIGMAP:
            config_table = self._wait_for_configmap_rank_table(client)
        tables = self._wait_for_rank_tables(client, pod_names)
        if config_table is not None:
            tables = {f"ConfigMap/{self.CONFIGMAP_NAME}": config_table, **tables}
        self._assert_rank_table(allocations, tables)
        self._assert_pod_allocations_unchanged(client, allocations)

    def _assert_ready_nodes(self, client):
        output = client.run_checked("kubectl get nodes -o json", timeout=30)
        nodes = json.loads(output).get("items", [])
        eligible = [
            node["metadata"]["name"]
            for node in nodes
            if is_eligible_node(node, self.EXPECTED_DEVICES_PER_POD, self.NPU_RESOURCE)
        ]
        self.assertGreaterEqual(
            len(eligible),
            self.EXPECTED_NODE_COUNT,
            f"Need at least {self.EXPECTED_NODE_COUNT} Ready non-kwok nodes with "
            f"{self.EXPECTED_DEVICES_PER_POD} {self.NPU_RESOURCE} resources; found {eligible}",
        )
        LOGGER.info("eligible nodes for %s: %s", self.JOB_NAME, eligible)

    def _wait_for_pod_allocations(self, client):
        deadline = time.monotonic() + POD_READY_TIMEOUT
        last_state = "no job pod"
        last_pod_names = []
        while time.monotonic() < deadline:
            pods = self._get_job_pods(client)
            last_pod_names = [pod["metadata"]["name"] for pod in pods]
            if len(pods) != self.EXPECTED_POD_COUNT:
                last_state = f"found {len(pods)} pods, expected {self.EXPECTED_POD_COUNT}"
                time.sleep(POLL_INTERVAL)
                continue

            allocations = []
            pending_reason = ""
            for pod in pods:
                if not pod_is_ready(pod):
                    pending_reason = f"pod {pod['metadata']['name']} is not ready"
                    break
                devices = pod_devices(pod)
                if not devices or len(devices) != self.EXPECTED_DEVICES_PER_POD:
                    pending_reason = f"pod {pod['metadata']['name']} has {len(devices or [])} devices"
                    break
                allocations.append((pod, devices))
            if pending_reason:
                last_state = pending_reason
                time.sleep(POLL_INTERVAL)
                continue

            for pod, devices in allocations:
                LOGGER.info(
                    "pod %s device allocation: %s",
                    pod["metadata"]["name"],
                    device_pairs(devices),
                )
            return allocations

        self._dump_diagnostics(client, last_state, last_pod_names)
        self.fail(
            f"Pods did not receive {self.EXPECTED_DEVICES_PER_POD} NPUs each within {POD_READY_TIMEOUT}s: {last_state}"
        )
        return []

    def _wait_for_rank_tables(self, client, pod_names):
        deadline = time.monotonic() + RANK_TABLE_READY_TIMEOUT
        last_state = "hccl.json not readable"
        while time.monotonic() < deadline:
            tables = {}
            for pod_name in pod_names:
                table, error = self._read_rank_table(client, pod_name)
                if error:
                    last_state = error
                    continue
                if table.get("status") != "completed":
                    last_state = f"hccl.json on {pod_name} status={table.get('status')}"
                    continue
                tables[pod_name] = table
            if len(tables) == len(pod_names) and tables_equal(tables):
                for pod_name, table in tables.items():
                    LOGGER.info("hccl.json on %s: %s", pod_name, json.dumps(table, ensure_ascii=False))
                return tables
            if len(tables) == len(pod_names):
                last_state = "hccl.json differs between pods"
            time.sleep(POLL_INTERVAL)

        self._dump_diagnostics(client, last_state, pod_names)
        self.fail(f"hccl.json did not reach completed within {RANK_TABLE_READY_TIMEOUT}s: {last_state}")
        return {}

    def _read_rank_table(self, client, pod_name):
        command = (
            f"kubectl exec -n {shlex.quote(NAMESPACE)} {shlex.quote(pod_name)} "
            f"-c {shlex.quote(CONTAINER_NAME)} -- cat {shlex.quote(RANK_TABLE_PATH)}"
        )
        result = client.execute_command(command, timeout=30)
        if result["rc"] != 0:
            detail = result["stderr"] or result["stdout"] or f"rc={result['rc']}"
            return None, f"kubectl exec on {pod_name} failed: {detail}"
        try:
            table = json.loads(result["stdout"])
        except ValueError as exc:
            return None, f"invalid hccl.json on {pod_name}: {exc}"
        if not isinstance(table, dict):
            return None, f"unexpected hccl.json type on {pod_name}: {type(table).__name__}"
        return table, None

    def _read_rank_table_configmap(self, client):
        command = f"kubectl get configmap {shlex.quote(self.CONFIGMAP_NAME)} -n {shlex.quote(NAMESPACE)} -o json"
        result = client.execute_command(command, timeout=30)
        if result["rc"] != 0:
            detail = result["stderr"] or result["stdout"] or f"rc={result['rc']}"
            return None, f"kubectl get configmap {self.CONFIGMAP_NAME} failed: {detail}"
        try:
            configmap = json.loads(result["stdout"])
        except ValueError as exc:
            return None, f"invalid ConfigMap JSON for {self.CONFIGMAP_NAME}: {exc}"
        data = configmap.get("data") if isinstance(configmap, dict) else None
        raw = (data or {}).get("hccl.json")
        if not raw:
            return None, f"ConfigMap {self.CONFIGMAP_NAME} does not contain hccl.json"
        try:
            table = json.loads(raw)
        except ValueError as exc:
            return None, f"invalid hccl.json in ConfigMap {self.CONFIGMAP_NAME}: {exc}"
        if not isinstance(table, dict):
            return None, (f"unexpected hccl.json type in ConfigMap {self.CONFIGMAP_NAME}: {type(table).__name__}")
        return table, None

    def _wait_for_configmap_rank_table(self, client):
        deadline = time.monotonic() + RANK_TABLE_READY_TIMEOUT
        last_state = "ConfigMap hccl.json not readable"
        while time.monotonic() < deadline:
            table, error = self._read_rank_table_configmap(client)
            if error:
                last_state = error
            elif table.get("status") != "completed":
                last_state = f"ConfigMap hccl.json status={table.get('status')}"
            else:
                LOGGER.info(
                    "hccl.json in ConfigMap %s: %s",
                    self.CONFIGMAP_NAME,
                    json.dumps(table, ensure_ascii=False),
                )
                return table
            time.sleep(POLL_INTERVAL)

        self._dump_diagnostics(client, last_state)
        self.fail(
            f"ConfigMap {self.CONFIGMAP_NAME} hccl.json did not reach completed within "
            f"{RANK_TABLE_READY_TIMEOUT}s: {last_state}"
        )
        return None

    def _assert_pod_nodes(self, allocations):
        node_names = {(pod.get("spec") or {}).get("nodeName") for pod, _ in allocations}
        self.assertTrue(all(node_names), "all pods must be scheduled to a node")
        self.assertEqual(
            self.EXPECTED_NODE_COUNT,
            len(node_names),
            f"expected {self.EXPECTED_NODE_COUNT} different node(s), got {sorted(node_names)}",
        )

    def _assert_rank_table(self, allocations, tables):
        self.assertEqual(self.EXPECTED_POD_COUNT, len(allocations))
        first_table = next(iter(tables.values()))
        for pod_name, table in tables.items():
            self.assertEqual(first_table, table, f"hccl.json differs on {pod_name}")
        self.assertEqual("completed", first_table.get("status"))
        self.assertEqual(self.EXPECTED_RANK_TABLE_VERSION, first_table.get("version"))
        self.assertEqual(str(self.EXPECTED_SERVER_COUNT), str(first_table.get("server_count")))

        servers = first_table.get("server_list")
        self.assertIsInstance(servers, list)
        self.assertEqual(self.EXPECTED_SERVER_COUNT, len(servers))
        expected_groups = [
            self._device_group(f"pod {pod['metadata']['name']}", devices) for pod, devices in allocations
        ]
        actual_groups = []
        for index, server in enumerate(servers):
            self.assertIsInstance(server, dict)
            actual_groups.append(self._device_group(f"hccl server[{index}]", server.get("device")))
        self.assertEqual(sorted(expected_groups), sorted(actual_groups))

        expected_total = self.EXPECTED_POD_COUNT * self.EXPECTED_DEVICES_PER_POD
        rank_ids = sorted(int(device["rank_id"]) for server in servers for device in server["device"])
        self.assertEqual(list(range(expected_total)), rank_ids)
        self.assertEqual(expected_total, len(set(rank_ids)))
        LOGGER.info(
            "verified hccl.json: version=%s server_count=%s devices=%s",
            first_table.get("version"),
            first_table.get("server_count"),
            expected_total,
        )

    def _device_group(self, label, devices):
        self.assertIsInstance(devices, list, f"{label}: device list is missing")
        self.assertEqual(self.EXPECTED_DEVICES_PER_POD, len(devices), f"{label}: unexpected device count")
        pairs = device_pairs(devices)
        self.assertEqual(
            len(pairs),
            len({device_id for device_id, _ in pairs}),
            f"{label}: duplicate device id",
        )
        return tuple(pairs)

    def _assert_pod_allocations_unchanged(self, client, allocations):
        pods = self._get_job_pods(client)
        self.assertEqual(self.EXPECTED_POD_COUNT, len(pods))
        pods_by_uid = {pod["metadata"]["uid"]: pod for pod in pods}
        for pod, devices in allocations:
            self.assertIn(pod["metadata"]["uid"], pods_by_uid, "pod was recreated")
            current_devices = pod_devices(pods_by_uid[pod["metadata"]["uid"]])
            self.assertIsNotNone(current_devices, "device allocation annotation disappeared")
            self.assertEqual(device_pairs(devices), device_pairs(current_devices))

    def _get_job_pods(self, client):
        selector = shlex.quote(f"job-name={self.JOB_NAME}")
        output = client.run_checked(
            f"kubectl get pods -n {shlex.quote(NAMESPACE)} -l {selector} -o json",
            timeout=30,
        )
        return json.loads(output).get("items", [])

    def _cleanup_case_resources(self, client):
        result = client.execute_command(
            f"kubectl delete ascendjob {shlex.quote(self.JOB_NAME)} -n {shlex.quote(NAMESPACE)} --ignore-not-found",
            timeout=60,
        )
        if result["rc"] != 0:
            LOGGER.warning("Failed to delete old job %s: %s", self.JOB_NAME, result["stderr"] or result["stdout"])
        self._wait_for_job_pods_gone(client)
        result = client.execute_command(
            f"kubectl delete configmap {shlex.quote(self.CONFIGMAP_NAME)} "
            f"-n {shlex.quote(NAMESPACE)} --ignore-not-found",
            timeout=60,
        )
        if result["rc"] != 0:
            LOGGER.warning(
                "Failed to delete old ConfigMap %s: %s",
                self.CONFIGMAP_NAME,
                result["stderr"] or result["stdout"],
            )

    def _wait_for_job_pods_gone(self, client):
        deadline = time.monotonic() + CLEANUP_TIMEOUT
        while time.monotonic() < deadline:
            result = client.execute_command(
                f"kubectl get pods -n {shlex.quote(NAMESPACE)} -l {shlex.quote('job-name=' + self.JOB_NAME)} -o json",
                timeout=30,
            )
            if result["rc"] != 0:
                return
            try:
                if not json.loads(result["stdout"]).get("items"):
                    return
            except ValueError:
                return
            time.sleep(2)
        LOGGER.warning("Pods for job %s still exist after cleanup timeout", self.JOB_NAME)

    def _dump_diagnostics(self, client, reason, pod_names=None):
        commands = [
            f"kubectl get pods -n {shlex.quote(NAMESPACE)} -l {shlex.quote('job-name=' + self.JOB_NAME)} -o wide",
        ]
        for pod_name in pod_names or ():
            commands.append(f"kubectl describe pod {shlex.quote(pod_name)} -n {shlex.quote(NAMESPACE)}")
        commands.extend(
            [
                f"kubectl get ascendjob {shlex.quote(self.JOB_NAME)} -n {shlex.quote(NAMESPACE)} -o yaml",
                f"kubectl get configmap {shlex.quote(self.CONFIGMAP_NAME)} -n {shlex.quote(NAMESPACE)} -o yaml",
                "kubectl logs -n mindx-dl deploy/ascend-operator-manager --tail=100",
            ]
        )
        LOGGER.error("RankTable test diagnostics: %s", reason)
        for command in commands:
            result = client.execute_command(command, timeout=30)
            output = result["stdout"] or result["stderr"] or ""
            LOGGER.error("%s\n%s", command, output[-4000:])
