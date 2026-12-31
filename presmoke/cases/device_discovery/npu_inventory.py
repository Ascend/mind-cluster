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
"""Read-only device discovery checks for whole-chip Device Plugin deployments."""

import json
import logging
import shlex
import time
import unittest
from datetime import datetime

from presmoke.tools.cluster_client import K8sDistributedManage

BASE_INFOS = "huawei.com/npu.base-device-infos"
SERVER_TYPE = "huawei.com/npu.server.type"
# Device Plugin refreshes unchanged information every five minutes.
MAX_CM_AGE = 360


def _device_map(mapping):
    """Map each compute chip's physical ID to its NPU ID for npu-smi -i."""
    devices = {}
    id_column = None
    for line in mapping.splitlines():
        if "NPU ID" in line and "Chip Name" in line:
            # Use Chip Phy-ID on Ascend 950 and fall back to Chip Logic ID on older 910B drivers.
            if "Chip Phy-ID" in line:
                id_column = 3
            elif "Chip Logic ID" in line:
                id_column = 2
            continue
        if id_column is None:
            continue
        fields = line.split(maxsplit=id_column + 1)
        if len(fields) != id_column + 2 or not fields[0].isdigit() or fields[-1].lower() == "mcu":
            continue
        if fields[id_column].isdigit():
            devices[int(fields[id_column])] = int(fields[0])
    return devices


def _ready(status):
    return any(c["type"] == "Ready" and c["status"] == "True" for c in status.get("conditions", []))


class NpuNodeCase(unittest.TestCase):
    def setUp(self):
        """Identify the Kubernetes node that corresponds to the SSH host running npu-smi."""
        self._deadline = None
        self.node = K8sDistributedManage().master
        self.addCleanup(self.node.SSH_connect.close)
        # The SSH management network can differ from the kubelet network.
        self.host_ips = {self.node.ip}
        if not self.node.node_name:
            self.node.node_name = self._run("hostname").strip()
            self.host_ips.update(self._run("hostname -I").split())
        self.assertTrue(self.node.node_name, f"Cannot identify the Kubernetes node for {self.node.ip}")

    def _run(self, command):
        timeout = 15
        if self._deadline is not None:
            timeout = min(timeout, self._deadline - time.monotonic())
            self.assertGreater(timeout, 0, "Inventory check timed out")
        result = self.node.execute_command(command, timeout=timeout)
        self.assertEqual(result["rc"], 0, f"{command} failed: {result['stderr']}")
        return result["stdout"]

    def _get_devices(self):
        devices = _device_map(self._run("npu-smi info -m"))
        self.assertTrue(devices, "No compute chips found in npu-smi info -m")
        return devices

    def _get_node(self):
        node = json.loads(self._run(f"kubectl get node {shlex.quote(self.node.node_name)} -o json"))
        internal_ips = {a["address"] for a in node["status"]["addresses"] if a["type"] == "InternalIP"}
        self.assertTrue(self.host_ips & internal_ips, f"{self.node.node_name} does not match the SSH host")
        self.assertTrue(_ready(node["status"]), f"Node {self.node.node_name} is not Ready")
        return node

    def _base_infos(self, metadata):
        raw = metadata.get("annotations", {}).get(BASE_INFOS)
        self.assertIsInstance(raw, str, f"Missing or invalid {BASE_INFOS}")
        try:
            infos = json.loads(raw)
        except json.JSONDecodeError as error:
            self.fail(f"Invalid JSON in {BASE_INFOS}: {error}")
        self.assertIsInstance(infos, dict, BASE_INFOS)
        return infos


class NodeNpuInventory(NpuNodeCase):
    def _plugin_start(self):
        """Use the active plugin's start time to reject reports left by an earlier instance."""
        pods = json.loads(
            self._run(
                "kubectl -n kube-system get pods -l name=ascend-device-plugin-ds "
                f"--field-selector spec.nodeName={shlex.quote(self.node.node_name)} -o json"
            )
        )
        running = [
            pod
            for pod in pods["items"]
            if not pod["metadata"].get("deletionTimestamp")
            and pod["status"]["phase"] == "Running"
            and _ready(pod["status"])
        ]
        self.assertEqual(len(running), 1, f"Expected one ready Device Plugin on {self.node.node_name}")
        container = running[0]["status"]["containerStatuses"][0]
        started = container["state"]["running"]["startedAt"]
        logging.info("Device Plugin %s started at %s", container["image"], started)
        return datetime.fromisoformat(started.replace("Z", "+00:00")).timestamp()

    def _check_node(self, server_type, resource, count):
        node = self._get_node()
        metadata = node["metadata"]
        self.assertEqual(metadata["labels"][SERVER_TYPE].split("-")[0], server_type, SERVER_TYPE)
        infos = self._base_infos(metadata)
        self.assertEqual(len(infos), count, BASE_INFOS)
        prefix = resource.split("/")[-1]
        for key in infos:
            self.assertRegex(key, rf"^{prefix}-[0-9]+$", BASE_INFOS)
        for field in ("capacity", "allocatable"):
            self.assertEqual(int(node["status"][field][resource]), count, f"Node {field} for {resource}")

    def _check_cm(self, resource, started):
        name = f"mindx-dl-deviceinfo-{self.node.node_name}"
        cm = json.loads(self._run(f"kubectl -n kube-system get cm {shlex.quote(name)} -o json"))
        info = json.loads(cm["data"]["DeviceInfoCfg"])["DeviceInfo"]
        updated = int(info["UpdateTime"])
        now = int(self._run("date +%s"))
        self.assertGreaterEqual(updated, started, f"{name} predates Device Plugin")
        self.assertTrue(0 <= now - updated <= MAX_CM_AGE, f"{name} age is {now - updated}s")
        # Workloads change the free list. Check only the three device lists that must be empty.
        for suffix in ("Unhealthy", "NetworkUnhealthy", "Recovering"):
            key = f"{resource}-{suffix}"
            self.assertEqual(info["DeviceList"][key], "", f"{name} {key}")

    def check_inventory(self, server_type, resource):
        """Allow 60 seconds for the Node and ConfigMap to agree with the driver in one pass."""
        self._deadline = time.monotonic() + 60
        while True:
            try:
                # 1. Identify the ready plugin and count distinct compute chips reported by npu-smi.
                started = self._plugin_start()
                count = len(self._get_devices())
                # 2. Check the Node type, device annotation, capacity and allocatable count.
                self._check_node(server_type, resource, count)
                # 3. Verify that the plugin's ConfigMap is current and reports no unhealthy or recovering devices.
                self._check_cm(resource, started)
            except (AssertionError, KeyError, ValueError) as error:
                # The plugin updates the Node and ConfigMap separately. Retry the entire check while they converge.
                remaining = self._deadline - time.monotonic()
                if remaining > 0:
                    time.sleep(min(5, remaining))
                if time.monotonic() >= self._deadline:
                    self.fail(f"{self.node.node_name}: inventory timed out after 60s: {error}")
                continue
            self.assertLessEqual(time.monotonic(), self._deadline, "Inventory check exceeded 60s")
            logging.info("%s reports %d healthy %s devices", self.node.node_name, count, resource)
            return
