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
"""Check Ascend 950 SuperPod labels and device coverage against the local driver."""

from presmoke.cases.device_discovery.npu_inventory import BASE_INFOS, NpuNodeCase


class TestAscend950Topology(NpuNodeCase):
    def _smi_fields(self, info_type, npu_id, *required):
        command = f"npu-smi info -t {info_type} -i {npu_id}"
        fields = {}
        for line in self._run(command).splitlines():
            name, sep, value = line.partition(":")
            if sep and name.strip() in required:
                fields[name.strip()] = value.strip()
        for name in required:
            self.assertTrue(fields.get(name), f"{command} returned no {name}")
        return fields

    def _expected_labels(self, npu_id):
        pod = self._smi_fields("spod-info", npu_id, "Chassis ID", "Server Index", "Super Pod ID")
        board = self._smi_fields("board", npu_id, "Board ID", "Chip Name")
        memory = self._smi_fields("memory", npu_id, "HBM Capacity(MB)")
        hbm_mb = int(memory["HBM Capacity(MB)"])
        self.assertGreater(hbm_mb, 0, "HBM Capacity(MB)")
        return {
            "huawei.com/topotree.rackid": str(int(pod["Chassis ID"])),
            "huawei.com/topotree.serverid": str(int(pod["Server Index"])),
            "huawei.com/topotree.superpodid": str(int(pod["Super Pod ID"])),
            "huawei.com/npu.chip.boardid": f"0x{int(board['Board ID'], 0):02x}",
            "huawei.com/npu.chip.memory": f"{hbm_mb // 1024}G",
            "huawei.com/npu.chip.name": board["Chip Name"],
        }

    def test_ascend950_topology(self):
        # 1. Use the first compute chip's NPU ID to query the node's topology, board and HBM capacity.
        devices = self._get_devices()
        expected = self._expected_labels(next(iter(devices.values())))

        # 2. Compare all six Node labels with the values obtained from npu-smi.
        metadata = self._get_node()["metadata"]
        for key, value in expected.items():
            with self.subTest(label=key):
                self.assertEqual(metadata["labels"].get(key), value, key)

        # 3. Require one nonempty JSON object per physical chip ID, regardless of its individual fields.
        infos = self._base_infos(metadata)
        self.assertSetEqual(set(infos), {f"npu-{phy_id}" for phy_id in devices}, BASE_INFOS)
        for name, info in infos.items():
            with self.subTest(device=name):
                self.assertIsInstance(info, dict, BASE_INFOS)
                self.assertTrue(info, f"Empty {BASE_INFOS} entry for {name}")
