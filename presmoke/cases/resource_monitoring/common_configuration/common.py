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
"""Common facilities for npu-exporter common-configuration presmoke cases.

Prerequisites: npu-exporter (Prometheus mode) is deployed on the test node:
- Prometheus endpoint listens on 8082 (overridable via NPU_EXPORTER_METRICS_URL);
- healthz is enabled and listens on 11256 (overridable via NPU_EXPORTER_HEALTHZ_URL).
Config-dependent cases (dynamic loading, custom metrics) additionally need
metricConfiguration.json / pluginConfiguration.json at
/user/mind-cluster/npu-exporter-config (overridable via NPU_EXPORTER_CONFIG_DIR),
writable from the node (binary deployment or a writable mount); the custom-metrics
case requires -textMetricsFilePath pointing to an existing file. Container
deployments with a read-only config dir are skipped by those cases.

This module runs curl and file operations on the test node over SSH, so the
ipv4_address / username / password environment variables are required.
"""

import base64
import json
import os
import re
import shlex
import time
import unittest

from presmoke.set_env import ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI

# Endpoint addresses can be overridden by env vars to cover binary (127.0.0.1)
# and container (Pod IP) deployments.
METRICS_URL = os.getenv("NPU_EXPORTER_METRICS_URL", "http://127.0.0.1:8082")
HEALTHZ_URL = os.getenv("NPU_EXPORTER_HEALTHZ_URL", "http://127.0.0.1:11256")
CONFIG_DIR = os.getenv("NPU_EXPORTER_CONFIG_DIR", "/user/mind-cluster/npu-exporter-config")
METRICS_CONFIG_FILE = os.path.join(CONFIG_DIR, "metricConfiguration.json")
PLUGIN_CONFIG_FILE = os.path.join(CONFIG_DIR, "pluginConfiguration.json")
EXPORTER_LOG = "/var/log/mindx-dl/npu-exporter/npu-exporter.log"

# Temperature metric of the npu group, and the utilization-group metric used as a control.
TEMP_METRIC = "npu_chip_info_temperature"
CONTROL_METRIC = "npu_chip_info_utilization"

# Sample line: name{labels} value [timestamp], timestamp in seconds (may carry decimals).
# The label set allows escaped characters (e.g. \}) inside the braces.
_METRIC_LINE = re.compile(
    r"^([a-zA-Z_:][a-zA-Z0-9_:]*)(?:\{((?:[^{}]|\\.)*)\})?\s+"
    r"([-+]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?|[-+]?(?:Inf|NaN))"
    r"(?:\s+(\d+(?:\.\d+)?))?$"
)


def _parse_labels(labels_text):
    """Parse the label set of a metric line into a dict.

    The split is quote-aware so a label value containing a comma is kept as one
    value; escaped characters (e.g. \\}) are preserved verbatim.
    """
    labels = {}
    if not labels_text:
        return labels
    start = 0
    in_quotes = False
    parts = []
    i = 0
    while i < len(labels_text):
        ch = labels_text[i]
        if ch == "\\":
            i += 2  # skip the escaped character (e.g. \" or \})
            continue
        if ch == '"':
            in_quotes = not in_quotes
        elif ch == "," and not in_quotes:
            parts.append(labels_text[start:i])
            start = i + 1
        i += 1
    parts.append(labels_text[start:])
    for part in parts:
        if part and "=" in part:
            key, item = part.split("=", 1)
            labels[key.strip()] = item.strip().strip('"')
    return labels


def skip_test(reason):
    """Print the skip reason explicitly so CI logs show it even without verbose mode."""
    print("[PRESMOKE][npu-exporter] skip: %s" % reason, flush=True)
    raise unittest.SkipTest(reason)


def make_probe(case=None):
    """Validate SSH env vars before building the probe to avoid ClassCLI raising on an empty password."""
    if not (ipv4_address and username and password):
        skip_test("ipv4_address/username/password not set, cannot access test node")
    return NpuExporterProbe(case)


def parse_metrics(text):
    """Parse Prometheus text format into {name: [(labels, value, timestamp_seconds)]}.

    labels is a dict; timestamps are normalized to seconds (ms/us timestamps are
    converted), or None when missing. NaN/Inf values are kept as floats.
    """
    samples = {}
    for raw in text.splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        match = _METRIC_LINE.match(line)
        if not match:
            continue
        name, labels_text, value, timestamp = match.groups()
        labels = _parse_labels(labels_text)
        timestamp = float(timestamp) if timestamp else None
        if timestamp is not None:
            if timestamp > 1e14:
                # Microsecond timestamps normalized to seconds.
                timestamp /= 1_000_000.0
            elif timestamp > 1e11:
                # Millisecond timestamps normalized to seconds.
                timestamp /= 1000.0
        samples.setdefault(name, []).append((labels, float(value), timestamp))
    return samples


class NpuExporterProbe:
    """Probe/operate npu-exporter on the test node: HTTP endpoints, process, config files and metric parsing."""

    def __init__(self, case=None):
        self.cli = ClassCLI(ipv4_address, username, password)
        if case is not None:
            case.addCleanup(self.cli.close)
        self.metrics_base = METRICS_URL.rstrip("/")
        self.healthz_base = HEALTHZ_URL.rstrip("/")

    # ---------- HTTP endpoints ----------

    def http_request(self, method, path="/", base=None):
        """Return (status_code, body) with one curl that appends the code as the last line.

        A single request is used so healthz (rate-limited to 5 req/s) is not hit
        twice per call.
        """
        base = base or self.metrics_base
        cmd = "curl -s -m 5 -w '\\n%%{http_code}' -X %s %s%s" % (method, base, path)
        out = self.cli.run_checked(cmd, timeout=15)
        body, _, code = out.rpartition("\n")
        return int(code.strip()), body

    def get_metrics(self):
        """Fetch the full /metrics text."""
        _, body = self.http_request("GET", "/metrics")
        return body

    def metric_samples(self, metric):
        """Return all samples of a metric as [(labels, value, timestamp)]."""
        return parse_metrics(self.get_metrics()).get(metric, [])

    def latest_sample_timestamp(self, metric):
        """Return the newest sample timestamp (seconds) of a metric, or None if absent."""
        stamps = [item[2] for item in self.metric_samples(metric) if item[2] is not None]
        return max(stamps) if stamps else None

    def metric_values(self, metric):
        """Return all sample values of a metric."""
        return [item[1] for item in self.metric_samples(metric)]

    # ---------- Process ----------

    def exporter_pid(self):
        """Return the npu-exporter (Prometheus mode) PID (string), or an empty string if not found.

        The character class [n] keeps pgrep -f from matching the shell that runs
        this command itself. The trailing `-[^-]` selects the Go-style single-dash
        flags (`-port=8082`) of the real exporter and skips the clabagent
        npu-exporter plugin (`--ip 127.0.0.1 --port 9501`) that also matches
        `[n]pu-exporter`.
        """
        result = self.cli.execute_command("pgrep -f '[n]pu-exporter -[^-]' | head -n1", timeout=15)
        return (result["stdout"] or "").strip()

    def exporter_command_line(self):
        """Return the full command line of the real npu-exporter, or an empty string if not found."""
        result = self.cli.execute_command("ps -ef | grep '[n]pu-exporter -[^-]' | head -n1", timeout=15)
        return (result["stdout"] or "").strip()

    def exporter_owner(self):
        """Return the owner of the exporter process, used for custom metrics file ownership checks."""
        pid = self.exporter_pid()
        if not pid:
            return ""
        result = self.cli.execute_command("ps -o user= -p %s" % pid, timeout=15)
        return (result["stdout"] or "").strip()

    def in_container(self):
        """Whether the exporter process runs inside a container (docker/k8s).

        Used by config cases: the config dir reachable from the node is not the one
        the exporter reads unless it is a writable mount.
        """
        pid = self.exporter_pid()
        if not pid:
            return False
        result = self.cli.execute_command("cat /proc/%s/cgroup 2>/dev/null" % pid, timeout=15)
        cgroup = (result["stdout"] or "").lower()
        return any(token in cgroup for token in ("docker", "kubepods", "containerd", "libpod"))

    def exporter_container_id(self):
        """Return the 64-hex container id from the exporter cgroup, or an empty string."""
        pid = self.exporter_pid()
        if not pid:
            return ""
        result = self.cli.execute_command("cat /proc/%s/cgroup 2>/dev/null" % pid, timeout=15)
        match = re.search(r"([0-9a-f]{64})", result["stdout"] or "")
        return match.group(1) if match else ""

    def container_config_writable(self):
        """Whether the config dir is writable from inside the exporter container.

        A read-only rootfs (config baked into the image) returns False; dynamic
        config cases then skip because the node cannot trigger a real reload.
        """
        cid = self.exporter_container_id()
        if not cid:
            return False
        marker = os.path.join(CONFIG_DIR, ".presmoke_write_check")
        cmd = "docker exec %s sh -c 'touch %s 2>/dev/null && rm -f %s' && echo yes" % (cid, marker, marker)
        result = self.cli.execute_command(cmd, timeout=15)
        return (result["stdout"] or "").strip() == "yes"

    def text_metrics_file_path(self):
        """Parse -textMetricsFilePath from startup args (first path), or None if not configured."""
        command_line = self.exporter_command_line()
        if not command_line:
            return None
        match = re.search(r"-textMetricsFilePath[= ](\S+)", command_line)
        return match.group(1).split(",")[0].strip() if match else None

    # ---------- Config files ----------

    def read_json_file(self, path):
        out = self.cli.run_checked("cat %s" % shlex.quote(path), timeout=15)
        return json.loads(out)

    def write_json_file(self, path, payload):
        """Write a JSON file via base64 to avoid shell quote-escaping and stdin hang issues."""
        text = json.dumps(payload)
        encoded = base64.b64encode(text.encode("utf-8")).decode("ascii")
        result = self.cli.execute_command("echo %s | base64 -d > %s" % (encoded, shlex.quote(path)), timeout=15)
        if result["rc"] != 0:
            detail = result["stderr"] or result["stdout"] or "no output"
            raise RuntimeError("write %s failed (rc=%s): %s" % (path, result["rc"], detail))

    def read_metric_config(self):
        return self.read_json_file(METRICS_CONFIG_FILE)

    def write_metric_config(self, payload):
        self.write_json_file(METRICS_CONFIG_FILE, payload)

    def trigger_reload(self):
        """Write metricConfiguration.json back as-is to trigger the fsnotify dynamic reload (200ms debounce).

        Write-back may fail on read-only ConfigMap mounts; in that case just wait for
        the debounce window, because existing file paths are re-read every collect
        cycle anyway.
        """
        try:
            self.write_metric_config(self.read_metric_config())
        except Exception as exc:  # noqa: BLE001  # read-only mount / no permission: skip write-back
            print("[PRESMOKE][npu-exporter] trigger_reload write-back skipped: %s" % exc, flush=True)
        self.wait_config_apply(seconds=3)

    def read_plugin_config(self):
        return self.read_json_file(PLUGIN_CONFIG_FILE)

    def write_plugin_config(self, payload):
        self.write_json_file(PLUGIN_CONFIG_FILE, payload)

    def wait_config_apply(self, seconds=5):
        """Wait for the dynamic config reload (200ms debounce + first collect schedule) to take effect."""
        time.sleep(seconds)

    def config_reload_logged(self):
        """Whether the log tail shows a config-change/reload record, as auxiliary evidence.

        Only the last 200 lines are inspected so a recent reload is verified instead
        of matching the whole history. Returns False when the log file is missing or
        unreadable; callers decide whether to keep asserting.
        """
        result = self.cli.execute_command(
            "tail -n 200 %s | grep -E 'detected config change|reloading metrics/plugin config'" % EXPORTER_LOG,
            timeout=15,
        )
        return bool((result["stdout"] or "").strip())

    # ---------- Measurement ----------

    def measure_interval(self, metric=TEMP_METRIC, window=16, step=0.5):
        """Sample for window seconds and return the median interval (seconds) between sample-timestamp updates.

        Resolution is governed by step; sample timestamps advance with the collect
        cycle of the metric group, so the median difference between consecutive
        distinct timestamps approximates the actual collect interval of that group.
        """
        stamps = []
        deadline = time.time() + window
        while time.time() < deadline:
            latest = self.latest_sample_timestamp(metric)
            if latest is not None and (not stamps or abs(latest - stamps[-1]) > 1e-6):
                stamps.append(latest)
            time.sleep(step)
        if len(stamps) < 2:
            return None
        diffs = sorted(b - a for a, b in zip(stamps, stamps[1:]) if b > a)
        if not diffs:
            return None
        return diffs[len(diffs) // 2]


def require_ready(probe):
    """Check common prerequisites (SSH env + Prometheus endpoint); skip the case when missing.

    Cases that additionally need the config files call require_writable_config or
    read the config themselves, so pure HTTP cases (healthz, home page) are not
    blocked by an absent host config dir on container deployments.
    """
    if not (ipv4_address and username and password):
        skip_test("ipv4_address/username/password not set, cannot access test node")
    try:
        code, _ = probe.http_request("GET", "/")
    except Exception as exc:  # noqa: BLE001  # curl failure or refused connection means not deployed
        skip_test("npu-exporter Prometheus endpoint %s not reachable: %s" % (probe.metrics_base, exc))
    if code != 200:
        skip_test("npu-exporter Prometheus endpoint %s not reachable" % probe.metrics_base)


def require_writable_config(probe):
    """Cases that rewrite config dynamically check writability first; skip when the config cannot be modified.

    A root test user passes `test -w` even on read-only files, and when the exporter
    runs in a container with a read-only config dir (config baked into the image),
    writing the host-path copy would not affect the exporter, so such environments
    are skipped instead of producing false failures.
    """
    try:
        probe.read_metric_config()
    except Exception as exc:  # noqa: BLE001  # missing file or no permission means prerequisite missing
        skip_test("metricConfiguration.json not readable: %s" % exc)
    if probe.in_container() and not probe.container_config_writable():
        skip_test(
            "npu-exporter runs in a container with a read-only config dir; "
            "dynamic config cases need a writable config mount or binary deployment"
        )
    writable = probe.cli.execute_command("test -w %s && echo yes" % METRICS_CONFIG_FILE, timeout=15)
    if (writable["stdout"] or "").strip() != "yes":
        skip_test("metricConfiguration.json %s is not writable on test node" % METRICS_CONFIG_FILE)
