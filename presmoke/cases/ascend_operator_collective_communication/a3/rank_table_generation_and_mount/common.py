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
"""Shared helpers for A3 SuperPoD RankTable 1.2 pre-smoke cases."""

from presmoke.cases.ascend_operator_collective_communication.rank_table_common import (
    RankTableCaseMixin,
)


class RankTableA3CaseMixin(RankTableCaseMixin):
    """Extend the shared RankTable flow with A3 v1.2 device checks."""

    EXPECTED_RANK_TABLE_VERSION = "1.2"

    def _device_group(self, label, devices):
        self.assertIsInstance(devices, list, f"{label}: device list is missing")
        self.assertEqual(self.EXPECTED_DEVICES_PER_POD, len(devices), f"{label}: unexpected device count")

        keys = []
        for device in devices:
            self.assertIsInstance(device, dict, f"{label}: device entry is not an object")
            device_id = str(device.get("device_id", "")).strip()
            super_device_id = str(device.get("super_device_id", "")).strip()
            self.assertTrue(device_id, f"{label}: device_id is missing")
            self.assertTrue(super_device_id, f"{label}: super_device_id is missing")
            self.assertNotEqual("-2", super_device_id, f"{label}: abnormal super_device_id")
            keys.append((device_id, str(device.get("device_ip", "")), super_device_id))

        self.assertEqual(
            len(keys),
            len({key[0] for key in keys}),
            f"{label}: duplicate device_id",
        )
        self.assertEqual(
            len(keys),
            len({key[2] for key in keys}),
            f"{label}: duplicate super_device_id",
        )
        return tuple(sorted(keys))

    def _assert_rank_table(self, allocations, tables):
        super()._assert_rank_table(allocations, tables)
        self._assert_unique_super_device_ids(allocations)
        self._assert_super_pod_mapping(next(iter(tables.values())))

    def _assert_unique_super_device_ids(self, allocations):
        super_device_ids = []
        for _, devices in allocations:
            for device in devices:
                super_device_ids.append(str(device.get("super_device_id", "")).strip())
        self.assertEqual(
            self.EXPECTED_POD_COUNT * self.EXPECTED_DEVICES_PER_POD,
            len(super_device_ids),
            "unexpected number of super_device_ids",
        )
        self.assertEqual(
            len(super_device_ids),
            len(set(super_device_ids)),
            "duplicate super_device_id across pods",
        )

    def _assert_super_pod_mapping(self, table):
        super_pods = table.get("super_pod_list")
        self.assertIsInstance(super_pods, list, "hccl.json v1.2 super_pod_list is missing")
        self.assertTrue(super_pods, "hccl.json v1.2 super_pod_list is empty")

        server_ids = {
            str(server.get("server_id"))
            for server in table.get("server_list") or []
            if isinstance(server, dict) and server.get("server_id")
        }
        mapped_server_ids = []
        for index, super_pod in enumerate(super_pods):
            self.assertIsInstance(super_pod, dict, f"super_pod_list[{index}] is not an object")
            self.assertTrue(
                str(super_pod.get("super_pod_id", "")).strip(),
                f"super_pod_list[{index}] has no super_pod_id",
            )
            servers = super_pod.get("server_list")
            self.assertIsInstance(servers, list, f"super_pod_list[{index}] server_list is missing")
            self.assertTrue(servers, f"super_pod_list[{index}] server_list is empty")
            for server in servers:
                self.assertIsInstance(server, dict, f"super_pod_list[{index}] server is not an object")
                self.assertTrue(server.get("server_id"), f"super_pod_list[{index}] has a server without server_id")
                mapped_server_ids.append(server.get("server_id"))

        self.assertEqual(
            len(mapped_server_ids),
            len(set(mapped_server_ids)),
            "super_pod_list contains duplicate server mappings",
        )
        self.assertEqual(
            server_ids,
            set(mapped_server_ids),
            "super_pod_list does not map every server in server_list",
        )
