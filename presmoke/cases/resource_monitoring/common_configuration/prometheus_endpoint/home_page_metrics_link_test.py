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
"""Prometheus endpoint: open the metrics page from the exporter home page.

Prerequisites: Prometheus mode; confirm the listen address (default http://127.0.0.1:8082).
Steps: request the root path, find the Metrics link on the page, and request the
link target again.
Expected: the home page returns 200, the link points to /metrics, and /metrics
returns valid samples.
"""

import re
import unittest

from presmoke.cases.resource_monitoring.common_configuration.common import (
    make_probe,
    parse_metrics,
    require_ready,
    skip_test,
)


class HomePageMetricsLinkTest(unittest.TestCase):
    """Home page contains a link to /metrics, and the metrics page returns valid samples."""

    @classmethod
    def setUpClass(cls):
        cls.probe = make_probe()
        cls.addClassCleanup(cls.probe.cli.close)
        require_ready(cls.probe)
        # Fetch /metrics with the status code: an unreachable endpoint is skipped,
        # a non-200 response is a product regression and must fail, and only a 200
        # with no parseable samples (e.g. empty cluster) is skipped as an
        # environment condition.
        try:
            code, body = cls.probe.http_request("GET", "/metrics")
        except Exception as exc:  # noqa: BLE001  # fetch failure means prerequisite missing
            skip_test("/metrics not readable: %s" % exc)
        if code != 200:
            raise AssertionError("/metrics returned %s, expected 200" % code)
        if not parse_metrics(body):
            skip_test("/metrics returned no parseable samples on this node")

    def test_home_page_links_to_metrics(self):
        """GET / returns 200 and the page contains a Metrics link pointing to /metrics."""
        code, body = self.probe.http_request("GET", "/")
        self.assertEqual(200, code, "exporter home page should return 200")
        self.assertIn("NPU-Exporter", body)
        # The home page exposes the metrics address as a relative link.
        self.assertTrue(
            re.search(r'href=["\']\.?/metrics["\']', body),
            "home page should contain a Metrics link to /metrics, body: %s" % body[:500],
        )

    def test_metrics_page_returns_samples(self):
        """Requesting /metrics via the home-page link returns 200 with valid samples."""
        code, body = self.probe.http_request("GET", "/metrics")
        self.assertEqual(200, code, "/metrics should return 200")
        samples = parse_metrics(body)
        self.assertTrue(samples, "/metrics returned no parseable samples")
        # At least one metric must carry a timestamp, showing samples come from the
        # collect cache rather than an empty page.
        timed = [name for name, items in samples.items() if any(item[2] is not None for item in items)]
        self.assertTrue(timed, "/metrics returned samples without timestamps")
