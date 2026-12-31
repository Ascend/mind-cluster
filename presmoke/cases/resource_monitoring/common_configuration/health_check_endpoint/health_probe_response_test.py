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
"""Health check endpoint: check the health probe responses to different requests.

Prerequisites: healthz is enabled with the configured scheme and port (default 11256).
Steps: issue GET /, GET /missing and POST / in order, recording status code and body.
Expected: when healthy, the first returns 200 with ok, the second 404, the third 405.
"""

import unittest

from presmoke.cases.resource_monitoring.common_configuration.common import (
    HEALTHZ_URL,
    make_probe,
    require_ready,
    skip_test,
)


class HealthProbeResponseTest(unittest.TestCase):
    """The health probe only answers GET / (200 ok); other paths and methods return 404 / 405."""

    @classmethod
    def setUpClass(cls):
        cls.probe = make_probe()
        cls.addClassCleanup(cls.probe.cli.close)
        require_ready(cls.probe)
        # The health probe is a separate service; probe it on its own port.
        # Only an unreachable endpoint (port closed / healthz disabled) is skipped;
        # a reachable endpoint returning non-200 is a product regression and must fail.
        try:
            code, _ = cls.probe.http_request("GET", "/", base=cls.probe.healthz_base)
        except Exception as exc:  # noqa: BLE001  # port closed / healthz disabled means not deployed
            skip_test("healthz endpoint %s not reachable, enable it via --enable-healthz=true: %s" % (HEALTHZ_URL, exc))
        if code != 200:
            raise AssertionError("healthz GET / returned %s, expected 200" % code)

    def test_healthz_root_returns_ok(self):
        """GET / returns 200 and ok."""
        code, body = self.probe.http_request("GET", "/", base=self.probe.healthz_base)
        self.assertEqual(200, code, "healthz GET / should return 200")
        self.assertEqual("ok", body.strip(), "healthz GET / body should be ok")

    def test_healthz_missing_path_returns_404(self):
        """GET /missing returns 404."""
        code, _ = self.probe.http_request("GET", "/missing", base=self.probe.healthz_base)
        self.assertEqual(404, code, "healthz GET /missing should return 404")

    def test_healthz_post_returns_405(self):
        """POST / returns 405."""
        code, _ = self.probe.http_request("POST", "/", base=self.probe.healthz_base)
        self.assertEqual(405, code, "healthz POST / should return 405")
