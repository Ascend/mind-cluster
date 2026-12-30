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
"""Shared helpers for A5 RankTable 2.0 generation and mount pre-smoke cases."""

from presmoke.cases.ascend_operator_collective_communication.rank_table_common import (
    RankTableCaseMixin,
)

POD_RANK_INDEX_ANNO = "hccl/rankIndex"


class RankTableA5CaseMixin(RankTableCaseMixin):
    """Extend the shared RankTable flow with A5 v2.0 rank checks."""

    EXPECTED_RANK_TABLE_VERSION = "2.0"
    NPU_RESOURCE = "huawei.com/npu"

    def _require_int(self, data, field, label):
        self.assertIsInstance(data, dict, f"{label}: rank entry is not an object")
        value = data.get(field)
        self.assertIsInstance(value, int, f"{label}: {field} is not an integer")
        self.assertNotIsInstance(value, bool, f"{label}: {field} is a boolean")
        return value

    def _allocated_device_id(self, device, label):
        value = device.get("device_id")
        self.assertNotIsInstance(value, bool, f"{label}: device_id is a boolean")
        if isinstance(value, int):
            return value
        self.assertIsInstance(value, str, f"{label}: device_id is not a string or integer")
        try:
            return int(value)
        except ValueError as exc:
            raise AssertionError(f"{label}: invalid device_id {value!r}: {exc}") from exc

    def _pod_rank_index(self, pod, label):
        annotations = (pod.get("metadata") or {}).get("annotations") or {}
        raw = annotations.get(POD_RANK_INDEX_ANNO)
        self.assertIsNotNone(raw, f"{label}: missing Pod annotation {POD_RANK_INDEX_ANNO}")
        try:
            return int(raw)
        except (TypeError, ValueError) as exc:
            raise AssertionError(f"{label}: invalid Pod annotation {POD_RANK_INDEX_ANNO}={raw!r}: {exc}") from exc

    def _expected_ranks_by_id(self, allocations):
        expected = {}
        rank_indexes = []
        for pod, devices in allocations:
            pod_name = pod["metadata"]["name"]
            rank_index = self._pod_rank_index(pod, pod_name)
            self.assertNotIn(rank_index, rank_indexes, f"duplicate Pod rank index {rank_index}")
            rank_indexes.append(rank_index)
            self.assertIsInstance(devices, list, f"pod {pod_name}: device list is missing")
            self.assertEqual(
                self.EXPECTED_DEVICES_PER_POD,
                len(devices),
                f"pod {pod_name}: unexpected device count",
            )

            sorted_devices = []
            seen_devices = set()
            for device in devices:
                self.assertIsInstance(device, dict, f"pod {pod_name}: device entry is not an object")
                device_id = self._allocated_device_id(device, f"pod {pod_name}")
                self.assertNotIn(device_id, seen_devices, f"pod {pod_name}: duplicate device_id {device_id}")
                seen_devices.add(device_id)
                sorted_devices.append((device_id, device))
            sorted_devices.sort(key=lambda item: item[0])

            # The operator assigns rank_id from the Pod rank index and the
            # device index inside that Pod's allocation.
            for device_index, (device_id, device) in enumerate(sorted_devices):
                rank_id = rank_index * self.EXPECTED_DEVICES_PER_POD + device_index
                self.assertNotIn(rank_id, expected, f"duplicate expected rank_id {rank_id}")
                expected[rank_id] = (pod_name, device_id, device)

        self.assertEqual(
            set(range(self.EXPECTED_POD_COUNT)),
            set(rank_indexes),
            f"unexpected Pod rank indexes: {sorted(rank_indexes)}",
        )
        expected_total = self.EXPECTED_POD_COUNT * self.EXPECTED_DEVICES_PER_POD
        self.assertEqual(
            set(range(expected_total)),
            set(expected),
            f"expected rank ids do not cover 0..{expected_total - 1}: {sorted(expected)}",
        )
        return expected

    def _allocation_levels(self, device, label):
        levels = device.get("levelList")
        self.assertIsInstance(levels, list, f"{label}: levelList is missing")
        self.assertTrue(levels, f"{label}: levelList is empty")
        by_layer = {}
        for entry in levels:
            self.assertIsInstance(entry, dict, f"{label}: levelList entry is not an object")
            layer = self._require_int(entry, "level", f"{label} levelList")
            info = entry.get("info")
            self.assertIsInstance(info, dict, f"{label}: level {layer} info is missing")
            self.assertTrue(info, f"{label}: level {layer} info is empty")
            for element in info.values():
                self.assertIsInstance(element, dict, f"{label}: level {layer} element is not an object")
                by_layer.setdefault(layer, []).append(element)
        return by_layer

    def _assert_levels(self, rank, device, label):
        expected_levels = self._allocation_levels(device, label)
        actual_levels = rank.get("level_list")
        self.assertIsInstance(actual_levels, list, f"{label}: level_list is missing")
        self.assertTrue(actual_levels, f"{label}: level_list is empty")
        seen_layers = set()
        # The operator may omit level 2/3 based on the selected scale-out
        # network, but every emitted level must match the allocation topology.
        for element in actual_levels:
            self.assertIsInstance(element, dict, f"{label}: level_list entry is not an object")
            layer = self._require_int(element, "net_layer", f"{label} level_list")
            self.assertNotIn(layer, seen_layers, f"{label}: duplicate net_layer {layer}")
            seen_layers.add(layer)
            self.assertIn(layer, expected_levels, f"{label}: net_layer {layer} not present in allocation")
            self.assertIn(
                element,
                expected_levels[layer],
                f"{label}: level_list for net_layer {layer} does not match allocation topology",
            )
        for required_layer in (0, 1):
            if required_layer in expected_levels:
                self.assertIn(
                    required_layer,
                    seen_layers,
                    f"{label}: missing net_layer {required_layer} from allocation topology",
                )

    def _assert_rank_table(self, allocations, tables):
        self.assertEqual(self.EXPECTED_POD_COUNT, len(allocations))
        first_table = next(iter(tables.values()))
        for pod_name, table in tables.items():
            self.assertEqual(first_table, table, f"hccl.json differs on {pod_name}")
        self.assertEqual("completed", first_table.get("status"))
        self.assertEqual(self.EXPECTED_RANK_TABLE_VERSION, first_table.get("version"))

        expected_total = self.EXPECTED_POD_COUNT * self.EXPECTED_DEVICES_PER_POD
        self.assertEqual(
            expected_total,
            first_table.get("rank_count"),
            f"expected rank_count={expected_total}, got {first_table.get('rank_count')}",
        )
        rank_list = first_table.get("rank_list")
        self.assertIsInstance(rank_list, list, "rank_list is missing")
        self.assertEqual(expected_total, len(rank_list), "unexpected rank_list length")

        expected_by_rank = self._expected_ranks_by_id(allocations)
        rank_ids = []
        for index, rank in enumerate(rank_list):
            label = f"rank_list[{index}]"
            self.assertIsInstance(rank, dict, f"{label} is not an object")
            rank_id = self._require_int(rank, "rank_id", label)
            pod_name, expected_device_id, expected_device = expected_by_rank.get(rank_id, (None, None, None))
            self.assertIsNotNone(expected_device, f"{label}: unexpected rank_id {rank_id}")
            label = f"rank_list[{index}] rank_id={rank_id} pod={pod_name}"
            local_id = self._require_int(rank, "local_id", label)
            device_id = self._require_int(rank, "device_id", label)
            self.assertEqual(local_id, device_id, f"{label}: local_id and device_id differ")
            self.assertEqual(expected_device_id, device_id, f"{label}: device_id does not match Pod allocation")
            self._assert_levels(rank, expected_device, label)
            rank_ids.append(rank_id)

        self.assertEqual(
            set(range(expected_total)),
            set(rank_ids),
            f"rank_id is not a unique 0..{expected_total - 1} set: {sorted(rank_ids)}",
        )
        self.assertEqual(len(rank_ids), len(set(rank_ids)), "duplicate rank_id")
