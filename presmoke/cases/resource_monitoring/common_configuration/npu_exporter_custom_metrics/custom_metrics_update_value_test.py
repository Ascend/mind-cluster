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
"""Custom metrics file: update the value of the same custom metric.

Prerequisites: exporter is started with -textMetricsFilePath pointing to the custom
metrics file, and the text metric group is enabled in the plugin config (the file
may be empty; the exporter picks it up on the first reload).
Steps: write name, desc, a microsecond timestamp and a non-empty data_list in 1.0
format; keep the labels unchanged, change value from 1 to 2, refresh the timestamp
and fetch again.
Expected: the same series reads 1 first, then 2, and the second sample is updated;
the temporary file is cleaned up at the end of the case.
"""

import base64
import copy
import shlex
import time
import unittest

from presmoke.cases.resource_monitoring.common_configuration.common import (
    make_probe,
    require_ready,
    require_writable_config,
    skip_test,
)

# Temporarily lower the text group collect interval to this value (restored at the end).
TEXT_GROUP_INTERVAL = 2


class CustomMetricsUpdateValueTest(unittest.TestCase):
    """Update the value of the same custom metric via the metrics file; verify the exporter picks up content changes."""

    @classmethod
    def setUpClass(cls):
        cls.probe = make_probe()
        cls.addClassCleanup(cls.probe.cli.close)
        require_ready(cls.probe)
        # Triggering reload needs writing back metricConfiguration.json; a read-only
        # mount cannot bring the new file into collection.
        require_writable_config(cls.probe)
        cls.metrics_file = cls.probe.text_metrics_file_path()
        if not cls.metrics_file:
            skip_test("-textMetricsFilePath not configured on npu-exporter")
        # With container deployment the metrics file lives inside the container and
        # may not be writable from the node; check writability first.
        writable = cls.probe.cli.execute_command("test -w %s && echo yes" % shlex.quote(cls.metrics_file), timeout=15)
        if (writable["stdout"] or "").strip() != "yes":
            skip_test("custom metrics file %s is not writable on test node" % cls.metrics_file)
        # Back up the original file content, ownership and mode bits, and restore
        # them at the end. An originally-empty file is restored as an empty file
        # (the exporter is started with -textMetricsFilePath pointing to it), while
        # an originally-absent file is removed again.
        cls.original_content = None
        exists = cls.probe.cli.execute_command("test -f %s && echo yes" % shlex.quote(cls.metrics_file), timeout=15)
        cls.original_exists = (exists["stdout"] or "").strip() == "yes"
        result = cls.probe.cli.execute_command("cat %s" % shlex.quote(cls.metrics_file), timeout=15)
        if result["rc"] == 0 and (result["stdout"] or "").strip():
            cls.original_content = result["stdout"]
        stat = cls.probe.cli.execute_command("stat -c '%%a %%U:%%G' %s" % shlex.quote(cls.metrics_file), timeout=15)
        cls.original_mode_owner = stat["stdout"].strip()
        cls.addClassCleanup(cls._restore_metrics_file)
        # Pick an unused metric name to avoid colliding with existing or historical cases.
        cls.metric_name = "presmoke_custom_metric_update"
        cls.metric_desc = "presmoke custom metric for value update test"
        # Write the value=1 metrics file and trigger one config reload (write back
        # metricConfiguration.json) so the exporter re-runs preCheckPaths and adds the
        # new file to validPaths, instead of waiting for the file to show up on its own.
        cls._write_metrics_file(cls._make_payload(1, int(time.time() * 1_000_000)), reload=True)
        cls.collect_interval = 60
        text_group = None
        try:
            cls.plugin_config = cls.probe.read_plugin_config()
            for group in cls.plugin_config:
                if group.get("metricsGroup") == "text":
                    text_group = group
                    cls.collect_interval = int(group.get("intervalSeconds", 60))
                    break
            cls.addClassCleanup(cls.probe.write_plugin_config, copy.deepcopy(cls.plugin_config))
            for group in cls.plugin_config:
                if group.get("metricsGroup") == "text":
                    group["intervalSeconds"] = TEXT_GROUP_INTERVAL
                    break
            cls.probe.write_plugin_config(cls.plugin_config)
            cls.probe.wait_config_apply(seconds=3)
        except Exception as exc:  # noqa: BLE001  # read-only plugin config: run with the original interval (slower but still valid)
            print(
                "[PRESMOKE][npu-exporter] plugin config not adjustable, keep interval %ss: %s"
                % (cls.collect_interval, exc),
                flush=True,
            )
        # The text metric group must be enabled, otherwise the custom metrics file
        # is never collected and the case would time out instead of skipping.
        # (Checked outside the try block so skip_test is not swallowed by except.)
        if text_group is None or str(text_group.get("state", "ON")).upper() != "ON":
            skip_test("text metricsGroup missing or not ON in pluginConfiguration.json")

    @classmethod
    def _restore_metrics_file(cls):
        """Restore the custom metrics file: write back the original content (or delete it),
        and restore the ownership and mode bits recorded before the test.
        """
        # The file may have been chowned to the exporter and locked to 400; make it
        # writable again before restoring the original content.
        cls.probe.cli.execute_command("chmod u+w %s 2>/dev/null || true" % shlex.quote(cls.metrics_file), timeout=15)
        if cls.original_content:
            encoded = base64.b64encode(cls.original_content.encode("utf-8")).decode("ascii")
            cls.probe.cli.execute_command(
                "echo %s | base64 -d > %s" % (encoded, shlex.quote(cls.metrics_file)), timeout=15
            )
            if cls.original_mode_owner:
                mode, _, owner_group = cls.original_mode_owner.partition(" ")
                cls.probe.cli.execute_command("chmod %s %s" % (mode, shlex.quote(cls.metrics_file)), timeout=15)
                cls.probe.cli.execute_command("chown %s %s" % (owner_group, shlex.quote(cls.metrics_file)), timeout=15)
        elif cls.original_exists:
            # The file existed but was empty: recreate it empty (the exporter needs
            # the path to exist) and restore the ownership/mode bits.
            cls.probe.cli.execute_command(": > %s" % shlex.quote(cls.metrics_file), timeout=15)
            if cls.original_mode_owner:
                mode, _, owner_group = cls.original_mode_owner.partition(" ")
                cls.probe.cli.execute_command("chmod %s %s" % (mode, shlex.quote(cls.metrics_file)), timeout=15)
                cls.probe.cli.execute_command("chown %s %s" % (owner_group, shlex.quote(cls.metrics_file)), timeout=15)
        else:
            cls.probe.cli.execute_command("rm -f %s" % shlex.quote(cls.metrics_file), timeout=15)

    @classmethod
    def _make_payload(cls, value, timestamp_us):
        """Build the 1.0-format custom metrics file content, keeping the labels unchanged."""
        return {
            "version": "1.0",
            "name": cls.metric_name,
            "desc": cls.metric_desc,
            "timestamp": timestamp_us,
            "data_list": [
                {
                    "value": value,
                    "label": {"device": "0", "link": "0", "presmoke": "update"},
                }
            ],
        }

    @classmethod
    def _write_metrics_file(cls, payload, reload=True):
        """Write the metrics file and fix permissions: readable by owner, no execute bit.

        The file is made writable before the overwrite (after a previous write it is
        owned by the exporter with mode 400, which the test user may not write),
        then re-locked to 400 for the exporter. reload is only needed when the file
        is first picked up: trigger a config reload so the exporter re-runs
        preCheckPaths and adds the new file to validPaths.
        """
        # Make the file writable by the test user before overwriting it.
        cls.probe.cli.execute_command("chmod u+w %s 2>/dev/null || true" % shlex.quote(cls.metrics_file), timeout=15)
        cls.probe.write_json_file(cls.metrics_file, payload)
        owner = cls.probe.exporter_owner()
        if owner:
            cls.probe.cli.execute_command("chown %s %s" % (owner, shlex.quote(cls.metrics_file)), timeout=15)
        # Keep read permission and drop the execute bit to satisfy the custom
        # metrics file constraints.
        cls.probe.cli.execute_command("chmod 400 %s" % shlex.quote(cls.metrics_file), timeout=15)
        if reload:
            cls.probe.trigger_reload()

    def _wait_for_value(self, expected, timeout=120):
        """Poll /metrics until the metric shows the expected value; return the value."""
        deadline = time.time() + timeout
        last_values = []
        while time.time() < deadline:
            samples = self.probe.metric_samples(self.metric_name)
            last_values = [sample[1] for sample in samples]
            if any(abs(value - expected) < 1e-6 for value in last_values):
                return expected
            time.sleep(2)
        self.fail(
            "metric %s value %s not observed within %ss, last samples: %s"
            % (self.metric_name, expected, timeout, last_values)
        )

    def test_update_same_metric_value(self):
        """The same series reads 1 first; after the file is updated it reads 2."""
        # First fetch: value=1 with unchanged labels.
        self._wait_for_value(1)
        first_samples = self.probe.metric_samples(self.metric_name)
        self.assertTrue(first_samples, "custom metric not exposed after first write")
        first = first_samples[0]
        self.assertEqual(1, first[1])
        self.assertEqual("0", first[0].get("device"))
        self.assertEqual("0", first[0].get("link"))

        # Keep labels unchanged, change value to 2 and refresh the timestamp.
        # (The file is already in validPaths, so no reload is needed; the next
        # collect cycle picks up the change.)
        new_timestamp_us = int(time.time() * 1_000_000)
        self._write_metrics_file(self._make_payload(2, new_timestamp_us), reload=False)

        # Second fetch: the same series reads value=2.
        self._wait_for_value(2)
        second_samples = self.probe.metric_samples(self.metric_name)
        self.assertTrue(second_samples, "custom metric missing after value update")
        second = second_samples[0]
        self.assertEqual(2, second[1])
        self.assertEqual(first[0], second[0], "labels must stay unchanged on update")
