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
"""Dynamic config loading: adjust the temperature collect interval online.

Prerequisites: metricConfiguration.json is mounted as a whole directory, the npu
metric group is enabled; record the process ID and the original config.
Steps: change the npu group intervalSeconds from 2 to 5. Measure the collect
interval from sample timestamps before and after the change, then restore the
original config.
Expected: the process ID stays the same; the collect interval with the 2s config
is clearly shorter than with the 5s config, which stays around 5s (the DCMI
temperature query adds about 1s per sample, so the observed gap exceeds the
configured interval).
"""

import unittest

from presmoke.cases.resource_monitoring.common_configuration.common import (
    EXPORTER_LOG,
    TEMP_METRIC,
    make_probe,
    require_ready,
    require_writable_config,
    skip_test,
)


class DynamicIntervalTest(unittest.TestCase):
    """Adjust the npu group collect interval online; verify dynamic loading without a process restart."""

    # The DCMI temperature query itself takes about 1s per sample, so a 5s
    # configured interval is observed at about 5-6.5s; tolerate 2s for the sampling
    # resolution plus the query cost.
    INTERVAL_TOLERANCE = 2.0

    @classmethod
    def setUpClass(cls):
        cls.probe = make_probe()
        cls.addClassCleanup(cls.probe.cli.close)
        require_ready(cls.probe)
        require_writable_config(cls.probe)
        cls.pid = cls.probe.exporter_pid()
        if not cls.pid:
            skip_test(
                "npu-exporter process not found on test node; "
                "requires binary deployment or hostPID so the PID can be observed"
            )
        cls.original_config = cls.probe.read_metric_config()
        cls.addClassCleanup(cls.probe.write_metric_config, cls.original_config)
        cls.npu_group = cls._find_group(cls.original_config, "npu")
        if cls.npu_group is None:
            skip_test("npu metricsGroup missing in metricConfiguration.json")

    @staticmethod
    def _find_group(config, group_name):
        for group in config:
            if group.get("metricsGroup") == group_name:
                return group
        return None

    def _set_interval(self, seconds):
        """Rewrite the npu group intervalSeconds and wait for the dynamic reload to take effect."""
        config = self.probe.read_metric_config()
        group = self._find_group(config, "npu")
        group["intervalSeconds"] = seconds
        self.probe.write_metric_config(config)
        # The collect schedule only switches on the next cycle, so wait long enough
        # that the measurement window no longer mixes the previous cadence. A
        # preceding state OFF/ON switch (dynamic_group_switch) makes the
        # temperature collector recover slowly, so a generous settle is needed.
        self.probe.wait_config_apply(seconds=35)

    def test_adjust_temperature_collect_interval(self):
        """After intervalSeconds 2->5, the temperature collect interval follows and the process is not restarted."""
        original_interval = int(self.npu_group.get("intervalSeconds", 5))
        pid_before = self.probe.exporter_pid()
        self.assertTrue(pid_before, "npu-exporter process not found")
        # Fix the starting point at 2s (switch it over first if it is not 2 already).
        if original_interval != 2:
            self._set_interval(2)
        # A missing temperature metric is an environment condition (e.g. the
        # collector still recovering from a previous group OFF/ON switch), not the
        # behavior under test, so skip instead of failing.
        if not self.probe.metric_samples(TEMP_METRIC):
            skip_test("temperature metric not visible initially (environment precondition)")
        interval_2s = self.probe.measure_interval(TEMP_METRIC, window=24, step=0.5)
        self.assertIsNotNone(interval_2s, "no temperature samples to measure interval")
        # The DCMI temperature query itself takes about 1s, so with a 2s
        # interval the observed gap is ~3s; only assert it stays clearly below
        # 4.5s (hardware floor, not a config bug).
        self.assertLess(
            interval_2s,
            4.5,
            "collect interval with the 2s config should be < 4.5s, got %.2fs" % interval_2s,
        )

        # Switch to 5s and measure again.
        self._set_interval(5)
        interval_5s = self.probe.measure_interval(TEMP_METRIC, window=32, step=0.5)
        self.assertIsNotNone(interval_5s, "no temperature samples to measure interval")
        self.assertAlmostEqual(
            5,
            interval_5s,
            delta=self.INTERVAL_TOLERANCE,
            msg="collect interval should be about 5s, got %.2fs" % interval_5s,
        )
        # Dynamic loading must really change the cadence: the 5s interval is longer.
        self.assertLess(
            interval_2s,
            interval_5s,
            "the 5s collect interval must be longer than the 2s one",
        )

        # Dynamic loading must not restart the process.
        pid_after = self.probe.exporter_pid()
        self.assertEqual(pid_before, pid_after, "npu-exporter process restarted on config reload")

        # Confirm the log shows a config-change/reload record (skip this auxiliary
        # assert when the log file is absent).
        log_exists = self.probe.cli.execute_command("test -f %s && echo yes" % EXPORTER_LOG, timeout=15)
        if (log_exists["stdout"] or "").strip() == "yes":
            self.assertTrue(
                self.probe.config_reload_logged(),
                "config reload log not found in npu-exporter log",
            )
