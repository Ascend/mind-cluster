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
"""Dynamic config loading: turn the NPU metric group off and back on online.

Prerequisites: the metric config is mounted as a whole directory, the npu group
and the control group (utilization) are both enabled; record the process ID.
Steps: set the npu group state to OFF, wait for the reload and cache refresh,
then query; switch back to ON and query again.
Expected: the process ID stays the same; the temperature metric disappears first
and comes back later, while the control-group metric keeps reporting data.
"""

import time
import unittest

from presmoke.cases.resource_monitoring.common_configuration.common import (
    CONTROL_METRIC,
    TEMP_METRIC,
    make_probe,
    require_ready,
    require_writable_config,
    skip_test,
)


class DynamicGroupSwitchTest(unittest.TestCase):
    """Turn the npu group off and back on online; verify dynamic loading without affecting other metric groups."""

    @classmethod
    def setUpClass(cls):
        cls.probe = make_probe()
        cls.addClassCleanup(cls.probe.cli.close)
        require_ready(cls.probe)
        require_writable_config(cls.probe)
        if not cls.probe.exporter_pid():
            skip_test(
                "npu-exporter process not found on test node; "
                "requires binary deployment or hostPID so the PID can be observed"
            )
        cls.original_config = cls.probe.read_metric_config()
        cls.addClassCleanup(cls.probe.write_metric_config, cls.original_config)
        cls.npu_group = cls._find_group(cls.original_config, "npu")
        cls.control_group = cls._find_group(cls.original_config, "utilization")
        if cls.npu_group is None:
            skip_test("npu metricsGroup missing in metricConfiguration.json")
        if cls.control_group is None:
            skip_test("utilization metricsGroup (control group) missing in metricConfiguration.json")
        if str(cls.npu_group.get("state", "ON")).upper() != "ON":
            skip_test("npu metricsGroup is not ON initially")

    @staticmethod
    def _find_group(config, group_name):
        for group in config:
            if group.get("metricsGroup") == group_name:
                return group
        return None

    def _set_state(self, group_name, state):
        """Rewrite the state of the given metric group and wait for the dynamic reload and cache refresh."""
        config = self.probe.read_metric_config()
        group = self._find_group(config, group_name)
        group["state"] = state
        self.probe.write_metric_config(config)
        # Reload debounce 200ms + cache refresh within one full collect cycle.
        self.probe.wait_config_apply(seconds=8)

    def test_off_then_on_npu_group(self):
        """Temperature metric disappears after the npu group is OFF and comes back after ON; the control group stays; PID unchanged."""
        pid_before = self.probe.exporter_pid()
        self.assertTrue(pid_before, "npu-exporter process not found")

        # Initially: both the npu temperature metric and the control metric are visible.
        # A missing metric here is an environment condition (e.g. empty cluster), not
        # the behavior under test, so skip instead of failing.
        if not self.probe.metric_samples(TEMP_METRIC):
            skip_test("temperature metric not visible initially (environment precondition)")
        if not self.probe.metric_samples(CONTROL_METRIC):
            skip_test("control metric not visible initially (environment precondition)")

        # Turn the npu group OFF.
        self._set_state("npu", "OFF")
        deadline = time.time() + 60
        while time.time() < deadline and self.probe.metric_samples(TEMP_METRIC):
            time.sleep(3)
        self.assertFalse(
            self.probe.metric_samples(TEMP_METRIC),
            "temperature metric should disappear after npu group is OFF",
        )
        self.assertTrue(
            self.probe.metric_samples(CONTROL_METRIC),
            "control metric should still be present while npu group is OFF",
        )
        self.assertEqual(pid_before, self.probe.exporter_pid(), "npu-exporter restarted on group OFF")

        # Restore the npu group.
        self._set_state("npu", "ON")
        deadline = time.time() + 120
        while time.time() < deadline and not self.probe.metric_samples(TEMP_METRIC):
            time.sleep(3)
        self.assertTrue(
            self.probe.metric_samples(TEMP_METRIC),
            "temperature metric should come back after npu group is ON",
        )
        self.assertTrue(self.probe.metric_samples(CONTROL_METRIC), "control metric should remain present")
        self.assertEqual(pid_before, self.probe.exporter_pid(), "npu-exporter restarted on group ON")
