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
# pylint: disable=duplicate-code

"""ascend-fd 预冒烟：安装 whl 后，用 ascend-fd CLI 做黑盒验证。"""

import json
import shutil
import unittest
import uuid

from presmoke.tools.fd_deployer.fd_installer import fd_changed, get_shared_installer


@unittest.skipUnless(fd_changed(), "component/ascend-faultdiag not changed in this PR")
class FdCliPresmokeTest(unittest.TestCase):
    """ascend-fd CLI 黑盒用例。"""

    @classmethod
    def setUpClass(cls):
        cls.installer = get_shared_installer()
        cls.fd_root = cls.installer.fd_root
        cls.scratch = cls.installer.work_dir / "fd_cli"
        cls.scratch.mkdir(parents=True, exist_ok=True)

    @staticmethod
    def _output(result):
        return (result.stdout or "") + (result.stderr or "")

    def _run(self, *args):
        result = self.installer.run_cli(*args)
        output = self._output(result)
        print(output)
        return result, output

    def _new_dir(self, name):
        path = self.scratch / name
        # CLI 会拒绝非空输出目录，重跑前先清空，避免残留产物导致用例误失败
        shutil.rmtree(path, ignore_errors=True)
        path.mkdir(parents=True, exist_ok=True)
        return path

    def test_version(self):
        result, output = self._run("version")
        self.assertEqual(0, result.returncode)
        self.assertIn("ascend-fd", output)

    def test_parse_invalid_input(self):
        output_dir = self._new_dir("parse_invalid_input_out")
        result, output = self._run("parse", "-i", self.scratch / "not_exist", "-o", output_dir)
        # ascend-fd 的 main() 会吞掉异常，进程仍返回 0，需要看输出里的 failed
        self.assertTrue(result.returncode != 0 or "failed" in output.lower(), "invalid input should be rejected")

    def test_parse_without_input(self):
        output_dir = self._new_dir("parse_no_input_out")
        result, output = self._run("parse", "-o", output_dir)
        self.assertEqual(0, result.returncode)
        self.assertIn("failed", output)

    def test_parse_output_not_empty(self):
        output_dir = self._new_dir("parse_non_empty_out")
        (output_dir / "occupied.txt").write_text("x", encoding="utf-8")
        result, output = self._run("parse", "-i", self.fd_root / "test" / "st_testcase", "-o", output_dir)
        self.assertEqual(0, result.returncode)
        self.assertIn("failed", output)

    def test_parse_full(self):
        output_dir = self._new_dir("parse_full_out")
        result, output = self._run("parse", "-i", self.fd_root / "test" / "st_testcase", "-o", output_dir)
        self.assertEqual(0, result.returncode)
        self.assertIn("The parse job is complete.", output)
        for name in ("ascend-kg-parser.json", "ascend-rc-parser.json"):
            self.assertTrue((output_dir / name).is_file(), "parse output %s not found" % name)

    def test_diag_with_fixture(self):
        input_dir = self.fd_root / "test" / "st_module_testcase" / "kg_diag" / "fault_diag_data"
        output_dir = self._new_dir("diag_fixture_out")
        result, output = self._run("diag", "-i", input_dir, "-o", output_dir)
        self.assertEqual(0, result.returncode)
        self.assertIn("The diag job is complete.", output)
        report = output_dir / "fault_diag_result" / "diag_report.json"
        self.assertTrue(report.is_file(), "diag report not found")
        with open(report, encoding="utf-8") as file_stream:
            json.load(file_stream)

    def test_diag_invalid_input(self):
        output_dir = self._new_dir("diag_invalid_input_out")
        result, output = self._run("diag", "-i", self.scratch / "not_exist", "-o", output_dir)
        # ascend-fd 的 main() 会吞掉异常，进程仍返回 0，需要看输出里的 failed
        self.assertTrue(result.returncode != 0 or "failed" in output.lower(), "invalid input should be rejected")

    def test_parse_then_diag(self):
        base = self.scratch / "parse_diag"
        # parse 会拒绝非空输出目录，重跑前先清空整棵目录树
        shutil.rmtree(base, ignore_errors=True)
        parse_root = base / "parse"
        node_output = parse_root / "worker-0"
        diag_output = base / "diag"
        node_output.mkdir(parents=True, exist_ok=True)
        diag_output.mkdir(parents=True, exist_ok=True)

        result, output = self._run("parse", "-i", self.fd_root / "test" / "st_testcase", "-o", node_output)
        self.assertEqual(0, result.returncode)
        self.assertIn("The parse job is complete.", output)

        result, output = self._run("diag", "-i", parse_root, "-o", diag_output)
        self.assertEqual(0, result.returncode)
        self.assertIn("The diag job is complete.", output)
        report = diag_output / "fault_diag_result" / "diag_report.json"
        self.assertTrue(report.is_file(), "diag report not found")
        with open(report, encoding="utf-8") as file_stream:
            self.assertTrue(json.load(file_stream), "diag report is empty")

    def test_single_diag_full(self):
        output_dir = self._new_dir("single_diag_out")
        result, output = self._run("single-diag", "-i", self.fd_root / "test" / "st_testcase", "-o", output_dir)
        self.assertEqual(0, result.returncode)
        self.assertIn("The single-diag job is complete.", output)
        report = output_dir / "fault_diag_result" / "diag_report.json"
        self.assertTrue(report.is_file(), "single-diag report not found")

    def test_entity_show(self):
        result, output = self._run("entity", "-s")
        self.assertEqual(0, result.returncode)
        self.assertNotIn("Traceback", output)
        self.assertIn("{", output)

    def test_entity_check(self):
        entity_file = self.fd_root / "test" / "custom_operation" / "test_valid_custom_ascend_kg_config.json"
        result, output = self._run("entity", "-c", entity_file)
        self.assertEqual(0, result.returncode)
        self.assertIn("verification passed", output)

    def test_config_show(self):
        result, output = self._run("config", "-s")
        self.assertEqual(0, result.returncode)
        self.assertNotIn("Traceback", output)
        self.assertIn("{", output)

    def test_blacklist_show(self):
        result, output = self._run("blacklist", "-s")
        self.assertEqual(0, result.returncode)
        self.assertIn("[BLACKLIST]", output)

    def test_blacklist_add(self):
        # 使用唯一关键字，避免重复执行时因关键字已存在而失败
        keyword = "fd_presmoke_%s" % uuid.uuid4().hex[:8]
        result, output = self._run("blacklist", "-a", keyword)
        self.assertEqual(0, result.returncode)
        self.assertIn("add blacklist success", output)
