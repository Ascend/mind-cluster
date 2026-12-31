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
"""Run both static vNPU mount tests serially on a dedicated node with eight 910B cards."""

import json
import re
import shlex
import time
import uuid
from typing import NamedTuple

from presmoke.cases.device_discovery.npu_inventory import SERVER_TYPE, NpuNodeCase
from presmoke.tools.kubernetes_tools import DEVICE_PLUGIN_DAEMONSET

TEMPLATE = "vir05_1c_8g"
WHOLE = "huawei.com/Ascend910"
VIRTUAL = "huawei.com/Ascend910-5c.1cpu.8g"
GET_PLUGIN = f"kubectl -n kube-system get ds {DEVICE_PLUGIN_DAEMONSET} -o json"
PLUGIN_LOG = "/var/log/mindx-dl/devicePlugin/devicePlugin.log"
CHECKPOINT = "/var/lib/kubelet/device-plugins/kubelet_internal_checkpoint"


class Vnpu(NamedTuple):
    vid: str
    group: str
    container: str
    status: str
    template: str


class TestAscend910BStaticVnpuMount(NpuNodeCase):
    def setUp(self):
        super().setUp()
        # 1. Record the eight whole cards and check that the first compute chip supports the template.
        node = self._get_node()
        metadata = node["metadata"]
        self.assertEqual(metadata["labels"][SERVER_TYPE].split("-")[0], "Ascend910B")
        self.hostname = metadata["labels"]["kubernetes.io/hostname"]
        self.namespace = f"static-vnpu-{uuid.uuid4().hex[:10]}"
        self.cards = set(self._base_infos(metadata))
        self.assertEqual(len(self.cards), 8)
        self._check_resources(node, split=False)
        npu, chip = next(
            fields[:2]
            for line in self._run("npu-smi info -m").splitlines()
            if (fields := line.split()) and fields[0].isdigit() and fields[2].isdigit()
        )
        self.target = f"-i {npu} -c {chip}"
        self.assertIn("docker", self._run("npu-smi info -t vnpu-mode"))
        self.assertRegex(self._run(f"npu-smi info -t health {self.target}"), r"Health Status\s*:\s*OK\b")
        self.assertIn(TEMPLATE, self._run(f"npu-smi info -t template-info {self.target}"))
        self.assertIsNone(self._instance())

        # Save the plugin command for cleanup and the image ID to check after each restart.
        ds = json.loads(self._run(GET_PLUGIN))
        self.assertEqual(ds["status"]["desiredNumberScheduled"], 1)
        self.original = ds["spec"]["template"]["spec"]["containers"][0]["args"][0]
        self.assertIn("-presetVirtualDevice=true", self.original)
        # The Ascend runtime injects True. Override it in the shell before starting the plugin.
        self.direct = "export ASCEND_DOCKER_RUNTIME=False && exec " + self.original
        self.selector = f"-l name=ascend-device-plugin-ds --field-selector spec.nodeName={self.node.node_name}"
        plugin = self._ready_plugin()
        self.plugin_uid = plugin["metadata"]["uid"]
        self.image_id = plugin["status"]["containerStatuses"][0]["imageID"]
        self.idle = None

    def test_runtime_mount(self):
        """Verify that the Ascend runtime mounts the vNPU selected by the plugin."""
        self._check_mount(direct=False)

    def test_device_plugin_mount(self):
        """Verify that the plugin supplies the vNPU device mapping directly to Docker."""
        self._check_mount(direct=True)

    def _check_mount(self, direct):
        # 2. Create one static vNPU and record its driver-assigned ID and idle state.
        # unittest runs cleanups in reverse order so the Pod exits before the vNPU is destroyed.
        self.addCleanup(self._restore_plugin)
        self.addCleanup(self._destroy_vnpu)
        self._run(f"npu-smi set -t create-vnpu {self.target} -f {TEMPLATE}")
        self.idle = self._instance()
        self.assertIsNotNone(self.idle)
        self.assertEqual(self.idle.template, TEMPLATE)
        self._run(f"test -c /dev/vdavinci{self.idle.vid}")

        # 3. Restart the plugin and confirm the selected mount mode in its startup log.
        self._restart_plugin(direct)
        # 4. Wait for seven whole cards and one vNPU, then capture the advertised device name.
        device = self._wait(lambda: self._check_resources(self._get_node(), split=True))

        # 5. Request one template resource and verify that the probe starts on the target node.
        log_start = self._log_start()
        pod = self._create_pod()
        self.assertEqual(pod["spec"]["nodeName"], self.node.node_name)
        container = pod["status"]["containerStatuses"][0]
        self.assertEqual(container["restartCount"], 0)

        # 6. Match the probe's Pod UID in the kubelet checkpoint to verify its exact allocation.
        self.assertEqual(self._allocated_devices(pod["metadata"]["uid"]), [device])
        # 7. Check device isolation, major and minor numbers, and the mount mode used during Allocate.
        self._check_container(container, direct, log_start)

    def _allocated_devices(self, pod_uid):
        entries = json.loads(self._run(f"cat {CHECKPOINT}"))["Data"]["PodDeviceEntries"]
        return [
            name
            for entry in entries
            if entry["PodUID"] == pod_uid and entry["ContainerName"] == "probe" and entry["ResourceName"] == VIRTUAL
            for names in entry["DeviceIDs"].values()
            for name in names
        ]

    def _check_container(self, container, direct, log_start):
        vid = self.idle.vid
        host = f"/dev/vdavinci{vid}"
        guest = f"/dev/davinci{vid}"
        execute = f"kubectl -n {self.namespace} exec probe -c probe --"
        devices = self._run(f"{execute} ls -1 /dev").splitlines()
        self.assertEqual([d for d in devices if re.fullmatch(r"v?davinci[0-9]+", d)], [f"davinci{vid}"])
        self.assertEqual(self._run(f"{execute} stat -Lc '%t:%T' {guest}"), self._run(f"stat -Lc '%t:%T' {host}"))
        log = self._run(f"tail -c +{log_start} {PLUGIN_LOG}")
        if direct:
            self.assertIn("device-plugin will use origin mount way", log)
            cid = container["containerID"].removeprefix("docker://")
            mounts = json.loads(self._run("docker inspect -f '{{json .HostConfig.Devices}}' " + shlex.quote(cid)))
            self.assertIn((host, guest), [(m["PathOnHost"], m["PathInContainer"]) for m in mounts])
        else:
            self.assertIn("device-plugin will use ascend-docker to mount", log)
            self.assertEqual(self._run(f"{execute} printenv ASCEND_VISIBLE_DEVICES"), vid)
            self.assertIn("VIRTUAL", self._run(f"{execute} printenv ASCEND_RUNTIME_OPTIONS").split(","))

    def _instance(self):
        info = self._run(f"npu-smi info -t info-vnpu {self.target}")
        if "Total number of vnpu: 0" in info:
            return None
        # Vnpu ID | Vgroup ID | Container ID | Status | Template Name
        rows = [[field.strip() for field in line.strip().strip("|").split("|")] for line in info.splitlines()]
        instances = [Vnpu(*row) for row in rows if len(row) == 5 and row[0].isdigit()]
        self.assertEqual(len(instances), 1, info)
        return instances[0]

    def _wait(self, check):
        self._deadline = time.monotonic() + 60
        try:
            while True:
                try:
                    result = check()
                    self.assertLessEqual(time.monotonic(), self._deadline, "Static vNPU check exceeded 60s")
                    return result
                except AssertionError:
                    remaining = self._deadline - time.monotonic()
                    if remaining > 0:
                        time.sleep(min(5, remaining))
                    if time.monotonic() >= self._deadline:
                        raise
        finally:
            self._deadline = None

    def _ready_plugin(self):
        query = f"kubectl -n kube-system get pods {self.selector} -o json"
        pods = [p for p in json.loads(self._run(query))["items"] if not p["metadata"].get("deletionTimestamp")]
        self.assertEqual(len(pods), 1)
        self.assertIn("Ready", [c["type"] for c in pods[0]["status"].get("conditions", []) if c["status"] == "True"])
        return pods[0]

    def _log_start(self):
        return int(self._run(f"stat -c %s {PLUGIN_LOG}")) + 1

    def _restart_plugin(self, direct):
        log_start = self._log_start()
        current = json.loads(self._run(GET_PLUGIN))["spec"]["template"]["spec"]["containers"][0]["args"][0]
        command = self.direct if direct else self.original
        if current == command:
            self.node.run_checked(f"kubectl -n kube-system delete pod {self.selector} --timeout=60s", timeout=65)
        else:
            # Patch only the command so that cleanup preserves other DaemonSet settings.
            path = "/spec/template/spec/containers/0/args/0"
            patch = [
                {"op": "test", "path": path, "value": self.original if direct else self.direct},
                {"op": "replace", "path": path, "value": command},
            ]
            patch_cmd = f"kubectl -n kube-system patch ds {DEVICE_PLUGIN_DAEMONSET} --type=json"
            self._run(f"{patch_cmd} -p {shlex.quote(json.dumps(patch))}")

        def new_plugin():
            pod = self._ready_plugin()
            self.assertNotEqual(pod["metadata"]["uid"], self.plugin_uid)
            self.assertEqual(pod["spec"]["containers"][0]["args"][0], command)
            self.assertEqual(pod["status"]["containerStatuses"][0]["imageID"], self.image_id)
            return pod["metadata"]["uid"]

        self.plugin_uid = self._wait(new_plugin)
        mode = "false" if direct else "true"
        self.assertIn(f"device-plugin set npu docker as: {mode}", self._run(f"tail -c +{log_start} {PLUGIN_LOG}"))

    def _check_resources(self, node, split):
        names = set(self._base_infos(node["metadata"]))
        whole = self.cards & names
        device = None
        if split:
            # The whole card missing from the annotation identifies the vNPU's physical parent.
            removed = self.cards - names
            self.assertEqual(len(removed), 1)
            physical_id = removed.pop().removeprefix("Ascend910-")
            device = f"{VIRTUAL.removeprefix('huawei.com/')}-{self.idle.vid}-{physical_id}"
            self.assertEqual(names - whole, {device})
        else:
            self.assertEqual(names, self.cards)
        for field in ("capacity", "allocatable"):
            resources = node["status"][field]
            self.assertEqual(int(resources.get(WHOLE, 0)), len(whole))
            if split or field == "allocatable":
                self.assertEqual(int(resources.get(VIRTUAL, 0)), int(split))
        cm = json.loads(self._run(f"kubectl -n kube-system get cm mindx-dl-deviceinfo-{self.node.node_name} -o json"))
        free = json.loads(cm["data"]["DeviceInfoCfg"])["DeviceInfo"]["DeviceList"][WHOLE]
        self.assertEqual(set(free.split(",")), whole)
        return device

    def _create_pod(self):
        self._run(f"kubectl create namespace {self.namespace}")
        # Delete the namespace first during cleanup to release the probe's allocation.
        self.addCleanup(self.node.run_checked, f"kubectl delete namespace {self.namespace} --timeout=90s", timeout=95)
        pod = {
            "apiVersion": "v1",
            "kind": "Pod",
            "metadata": {"name": "probe"},
            "spec": {
                "nodeSelector": {"kubernetes.io/hostname": self.hostname},
                "restartPolicy": "Never",
                "automountServiceAccountToken": False,
                "containers": [
                    {
                        "name": "probe",
                        "image": "ubuntu:22.04",
                        "imagePullPolicy": "Never",
                        "command": ["sleep", "600"],
                        "resources": {"requests": {VIRTUAL: 1}, "limits": {VIRTUAL: 1}},
                    }
                ],
            },
        }
        kubectl = f"kubectl -n {self.namespace}"
        self._run(f"printf %s {shlex.quote(json.dumps(pod))} | {kubectl} create -f -")
        self.node.run_checked(f"{kubectl} wait --for=condition=Ready pod/probe --timeout=90s", timeout=95)
        return json.loads(self._run(f"{kubectl} get pod probe -o json"))

    def _destroy_vnpu(self):
        # 8. After the Pod exits, wait for the same static vNPU to return to its original idle state.
        self.idle = self.idle or self._instance()
        if self.idle is None:
            return
        self.assertEqual(self.idle.template, TEMPLATE)
        self._wait(lambda: self.assertEqual(self._instance(), self.idle))
        # 9. Destroy the recorded vNPU and verify that its host device disappears.
        vid = self.idle.vid
        self._run(f"npu-smi set -t destroy-vnpu {self.target} -v {vid}")
        self.assertIsNone(self._instance())
        self._run(f"test ! -e /dev/vdavinci{vid}")

    def _restore_plugin(self):
        # 10. Restart the plugin with its original command and verify that all eight whole cards return.
        if self.idle is not None:
            self._restart_plugin(direct=False)
            self._wait(lambda: self._check_resources(self._get_node(), split=False))
