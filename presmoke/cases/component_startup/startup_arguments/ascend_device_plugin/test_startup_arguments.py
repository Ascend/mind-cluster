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
"""Check Device Plugin startup arguments on a Linux runner without Kubernetes or NPU devices."""

import os
import platform
import re
import select
import shutil
import signal
import subprocess
import tempfile
import time
import unittest
import zipfile
from pathlib import Path

from presmoke.set_env import PR_OUTPUT_DIR

SCENE = re.compile(r"device plugin starting scene is (center|edge)\b")


def _get_binary(work_dir):
    """Extract the plugin for the runner's architecture or use the local build when no package directory is set."""
    output_dir = PR_OUTPUT_DIR or os.getenv("ATOMGIT_WORKSPACE")
    if not output_dir:
        repo = Path(__file__).resolve().parents[5]
        return repo / "component" / "ascend-device-plugin" / "output" / "device-plugin"

    pattern = f"Ascend-mindxdl-device-plugin_*_linux-{platform.machine()}.zip"
    packages = list(Path(output_dir).glob(pattern))
    if len(packages) != 1:
        raise RuntimeError(f"Expected one {pattern} in {output_dir}, found {packages}")

    binary = work_dir / "device-plugin"
    with zipfile.ZipFile(packages[0]) as package:
        entries = [item for item in package.infolist() if not item.is_dir() and Path(item.filename).name == binary.name]
        if len(entries) != 1:
            raise RuntimeError(f"Expected one device-plugin binary in {packages[0]}, found {len(entries)}")
        with package.open(entries[0]) as source, binary.open("wb") as target:
            shutil.copyfileobj(source, target)
    binary.chmod(0o500)
    return binary


class TestDevicePluginStartupArguments(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        # 1. Select the binary once. Valid arguments let the plugin proceed to driver initialization.
        if Path("/dev/davinci_manager").is_char_device():
            raise unittest.SkipTest("Run startup checks without host NPU devices mounted")
        work_dir = Path(tempfile.mkdtemp(prefix="device-plugin-")).resolve()
        cls.addClassCleanup(shutil.rmtree, work_dir)
        cls.binary = _get_binary(work_dir)
        if not cls.binary.is_file() or not os.access(cls.binary, os.X_OK):
            raise FileNotFoundError(f"Build device-plugin or point PR_OUTPUT_DIR at its package: {cls.binary}")

    def _run_until_validated(self, command, directory):
        # Stop at the startup scene message to avoid waiting for driver discovery on a host without NPUs.
        with subprocess.Popen(
            command, cwd=directory, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, start_new_session=True
        ) as process:
            output = ""
            deadline = time.monotonic() + 10
            try:
                while not SCENE.search(output):
                    remaining = deadline - time.monotonic()
                    if remaining <= 0 or not select.select([process.stdout], [], [], remaining)[0]:
                        self.fail(f"Timed out waiting for argument validation: {command}\n{output}")
                    chunk = process.stdout.read1(8192)
                    if not chunk:
                        self.assertEqual(process.wait(timeout=1), 0, f"{command}\n{output}")
                        break
                    output += chunk.decode("utf-8", errors="replace")
                return output
            finally:
                # Kill the entire Linux process group, including any driver discovery helpers.
                if process.poll() is None:
                    os.killpg(process.pid, signal.SIGKILL)  # pylint: disable=no-member

    def _check(self, *args, error=None, log_name="device-plugin.log"):
        # 2. Run each argument combination in a fresh directory because the logger changes its permissions.
        with tempfile.TemporaryDirectory() as directory:
            log_file = Path(directory) / log_name
            command = [str(self.binary), f"-logFile={log_file}", *args]
            output = self._run_until_validated(command, directory)
            # 3. Match the startup scene or the expected error because rejected arguments can still return exit code 0.
            if error is not None:
                self.assertIn(error, output, command)
                self.assertNotIn("device plugin starting", output, command)
            else:
                self.assertRegex(output, SCENE, command)
            # 4. Read any log before the temporary directory is removed so logging tests can inspect it.
            return log_file.read_text(encoding="utf-8") if log_file.is_file() else ""

    def test_preset_virtual_device(self):
        """With Volcano disabled, accept preset devices and reject dynamic partitioning."""
        self._check("-volcanoType=false", "-presetVirtualDevice=true")
        self._check(
            "-volcanoType=false",
            "-presetVirtualDevice=false",
            error="presetVirtualDevice is false, volcanoType should be true",
        )

    def test_volcano_type(self):
        """Check Volcano compatibility with preset devices and shared devices."""
        self._check("-volcanoType=true", "-presetVirtualDevice=true")
        self._check("-volcanoType=false", "-shareDevCount=2")
        self._check(
            "-volcanoType=true",
            "-shareDevCount=2",
            error="shared device feature without soft share virtualization requires volcanoType to be false",
        )

    def test_share_dev_count(self):
        """Accept the maximum share count and reject one additional share."""
        self._check("-shareDevCount=100")
        self._check("-shareDevCount=101", error="share device function params invalid")

    def test_list_watch_period(self):
        """Check the minimum ListAndWatch period and the value just below it."""
        self._check("-listWatchPeriod=3")
        self._check("-listWatchPeriod=2", error="list and watch period 2 out of range")

    def test_hot_reset(self):
        """Check a supported hot reset mode and the error for an unsupported mode."""
        self._check("-hotReset=2")
        self._check("-hotReset=1", error="hot reset mode param invalid")

    def test_device_reset_timeout(self):
        """Check the minimum device reset timeout and the value just below it."""
        self._check("-deviceResetTimeout=10")
        self._check("-deviceResetTimeout=9", error="deviceResetTimeout 9 out of range [10,600]")

    def test_log_level(self):
        """Trigger a known error to verify INFO filtering, then reject an invalid log level."""
        error = "hot reset mode param invalid"
        log = self._check("-logLevel=2", "-hotReset=1", error=error)
        self.assertIn(error, log)
        self.assertNotIn("[INFO]", log)
        self._check("-logLevel=4", error="the log level range should be [-1, 3]")

    def test_log_file(self):
        """Check that startup and error messages reach the custom log and that a directory is rejected."""
        error = "hot reset mode param invalid"
        log = self._check("-hotReset=1", log_name="custom.log", error=error)
        self.assertIn("[INFO]", log)
        self.assertIn(error, log)
        self._check(log_name=".", error="config path is not file")

    def test_max_age(self):
        """Check the upper limit on backup log retention."""
        self._check("-maxAge=700")
        self._check("-maxAge=701", error="the maxage of backup logs range is [7,700]")

    def test_max_backups(self):
        """Verify that one backup is allowed and zero backups are rejected."""
        self._check("-maxBackups=1")
        self._check("-maxBackups=0", error="the number of backup log file range is (0, 180]")
