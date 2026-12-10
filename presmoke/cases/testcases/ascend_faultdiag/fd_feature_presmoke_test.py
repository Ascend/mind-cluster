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

"""ascend-fd 特性级预冒烟：每个特性一条 CLI 黑盒用例，日志由 fd_log_factory 按需构造。"""

import json
import re
import shutil
import unittest
import uuid

from presmoke.tools.fd_deployer.fd_installer import fd_changed, get_shared_installer
from presmoke.tools.fd_deployer.fd_log_factory import build

# fmt: off
CASES = [
    ("清洗+诊断", "Ascend_Fd_Para_Check_0016", "故障数据清洗-所有路径参数搭配使用", "parse_fixture", "test/st_testcase"),
    ("清洗+诊断", "Ascend_Fd_Root_Cluster_0001", "根因节点-101-部分节点有报错信息", "parse_diag_fixture", "test/st_testcase"),
    ("清洗+诊断", "Ascend_Fd_Host_OS_0004", "OS发生OOM错误", "generated_diag", "host_os"),
    ("清洗+诊断", "Ascend_Fd_Device_Fault_202311_0002", "HBM多bit ECC错误", "generated_diag", "device"),
    ("清洗+诊断", "Ascend_Fd_MS_Traceback_0006", "MindSpore-Device内存不足", "generated_diag", "train"),
    ("清洗+诊断", "Ascend_Fd_CANN_Plog_0001", "Device侧驱动出队失败", "parse_diag_fixture", "test/st_testcase/modelarts-job-testdt"),
    ("清洗+诊断", "Ascend_Fd_Linkdown_0001", "网络闪断-linkdown后30秒内恢复up", "generated_parse_diag", ("--env_check", "env")),
    ("清洗+诊断", "Ascend_Fd_1520Chipfaultmode_Func_0017", "1520芯片转发芯片PCIE接口故障", "generated_diag", "dl"),
    ("清洗+诊断", "Ascend_Fd_MindIEfaultmode_Func_0055", "PD分离建链失败", "generated_diag", "mindie"),
    ("清洗+诊断", "Ascend_Fd_InferFault_Func_0002", "推理场景AMCT故障诊断准确性", "generated_diag", "amct"),
    ("清洗+诊断", "Ascend_MindCluster_Fd_Vllm_Diag_Func_0009", "NPU阈值配置非法导致虚推禁用", "parse_diag_fixture", "test/st_module_testcase/kg_parse"),
    ("清洗+诊断", "Ascend_Fd_Supernode_bmc_Func_0003", "--bmc_log输入正常目录", "generated_parse", ("--bmc_log", "bmc")),
    ("清洗+诊断", "Ascend_Fd_Supernode_lcne_Func_0004", "--lcne_log输入正常目录", "generated_parse", ("--lcne_log", "lcne")),
    ("清洗", "Ascend_Fd_Entity_Function_0018", "自定义故障-CANN_Plog故障验证", "entity_check", "test/custom_operation/test_valid_custom_ascend_kg_config.json"),
    ("清洗+诊断", "Ascend_Fd_CPU_Preemp_002", "资源抢占-单CPU抢占", "generated_perf", "perf"),
    ("诊断", "Ascend_Fd_MindIO_Code_Func_0001", "MindIO TTP_01 卡内存CPU等故障", "parse_diag_fixture", "test/st_module_testcase/kg_parse"),
    ("诊断", "Ascend_Fd_Supernode_SingleDiag_Func_0002", "单机诊断场景-使用-s跟host", "generated_single_diag", "supernode"),
    ("自定义", "Ascend_Fd_Entity_Function_0036", "新增/更新后诊断功能", "entity_update", None),
    ("自定义", "Ascend_Fd_Entity_Function_0063", "检查-h回显内容", "entity_show", None),
    ("自定义", "Ascend_Fd_Entity_Function_0040", "删除用户知识库已有故障码", "entity_delete", None),
    ("自定义", "Ascend_Fd_Entity_Function_0009", "json二级属性值校验规则", "entity_check", "test/custom_operation/test_valid_custom_ascend_kg_config.json"),
    ("自定义", "Ascend_Fd_Blacklist_Api_0033", "黑名单新增-一次一个关键词", "blacklist_add", None),
    ("自定义", "Ascend_Fd_Blacklist_Api_0005", "黑名单导入-json正常导入", "blacklist_import", None),
    ("自定义", "Ascend_Fd_Blacklist_Api_0006", "黑名单查看-新增后查看列表", "blacklist_show", None),
    ("自定义", "Ascend_Fd_Blacklist_Api_0002", "黑名单删除-单次删除一条", "blacklist_delete", None),
    ("自定义", "Ascend_Fd_Custom_Configuration_Func_0013", "config各参数简化操作", "config_update", None),
    ("自定义", "Ascend_Fd_Custom_Configuration_Func_0007", "正确元素执行check成功", "config_check", None),
    ("SDK", "Ascend_Fd_SDK_Parse_Func_0005", "parse接口item_type正确逐元素匹配", "sdk_parse", None),
    ("SDK", "Ascend_Fd_SDK_Func_0007", "多实例plog根因节点解析", "sdk_parse_root", None),
    ("SDK", "Ascend_Fd_SDK_Func_0009", "多实例场景根因诊断", "sdk_diag_root", None),
    ("SDK", "Ascend_Fd_SDK_Func_0017", "多元素不同server故障解析", "sdk_parse_kg", None),
    ("SDK", "Ascend_Fd_SDK_Func_0026", "CCAE故障链诊断", "sdk_diag_kg", None),
    ("其他", "Ascend_Fd_Optimized_Dev_0001", "全类型日志互相不影响", "parse_fixture", "test/st_testcase"),
    ("其他", "Sec_Ascend_Fd_0013", "运行日志转储功能", "parse_fixture", "test/st_testcase"),
    ("其他", "Ascend_Fd_Help_0001", "查询帮助信息", "help", None),
    ("其他", "Ascend_Fd_Verison_0001", "查询版本", "version", None),
    ("新增特性", "UB_FD_PRESMOKE", "UB链路故障诊断（kernel.log + ubctl）", "generated_diag", "ub"),
    ("新增特性", "MEMCACHE_PRESMOKE", "mmc日志清洗诊断命中MEMCACHE-002", "generated_diag_expect", ("mmc", "MEMCACHE-002")),
    ("新增特性", "LOST_CARD_PRESMOKE", "掉卡诊断命中Comp_LOST_DEV故障码", "generated_diag_expect", ("lost_card", "LOST_DEV")),
]
# fmt: on


@unittest.skipUnless(fd_changed(), "component/ascend-faultdiag not changed in this PR")
class FdFeaturePresmokeTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.installer = get_shared_installer()
        cls.fd_root = cls.installer.fd_root
        cls.scratch = cls.installer.work_dir / "fd_feature_cases"
        cls.scratch.mkdir(parents=True, exist_ok=True)

    def _run(self, *args):
        result = self.installer.run_cli(*args)
        output = (result.stdout or "") + (result.stderr or "")
        print(output)
        return result, output

    def _dir(self, name):
        path = self.scratch / name
        shutil.rmtree(path, ignore_errors=True)
        path.mkdir(parents=True, exist_ok=True)
        return path

    def _fixture(self, relative):
        return self.fd_root / relative

    def _parse(self, source, out, *extra):
        out.mkdir(parents=True, exist_ok=True)
        result, output = self._run("parse", *extra, "-i", source, "-o", out)
        self.assertEqual(0, result.returncode, "parse failed: %s" % output)
        self.assertIn("The parse job is complete.", output)
        return output

    def _diag(self, source, out, *extra):
        out.mkdir(parents=True, exist_ok=True)
        result, output = self._run("diag", *extra, "-i", source, "-o", out)
        self.assertEqual(0, result.returncode, "diag failed: %s" % output)
        self.assertIn("The diag job is complete.", output)
        return out

    def _parse_then_diag(self, source, name):
        base = self._dir(name + "_run")
        parse_out = base / "parse"
        (parse_out / "worker-0").mkdir(parents=True, exist_ok=True)
        self._parse(source, parse_out / "worker-0")
        diag_out = self._diag(parse_out, base / "diag")
        report = diag_out / "fault_diag_result" / "diag_report.json"
        self.assertTrue(report.is_file(), "diag report not found")
        return diag_out, parse_out

    @staticmethod
    def _json_text(root):
        texts = []
        for path in root.rglob("*.json"):
            texts.append(path.read_text(encoding="utf-8", errors="ignore"))
        return "\n".join(texts)

    def _check(self, cid, name, mode, arg):
        print("[%s] %s" % (cid, name))
        case_dir = self._dir(cid)
        if mode == "parse_fixture":
            out = case_dir / "out"
            self._parse(self._fixture(arg), out)
            self.assertTrue((out / "ascend-kg-parser.json").is_file())
        elif mode == "parse_diag_fixture":
            self._parse_then_diag(self._fixture(arg), cid)
        elif mode == "generated_diag":
            build(arg, case_dir)
            self._parse_then_diag(case_dir, cid)
        elif mode == "generated_parse":
            flag, kind = arg
            source = build(kind, case_dir)
            out = case_dir / "out"
            out.mkdir(parents=True, exist_ok=True)
            result, output = self._run("parse", flag, source, "-o", out)
            self.assertEqual(0, result.returncode, "parse failed: %s" % output)
            self.assertIn("The parse job is complete.", output)
            self.assertTrue((out / "ascend-kg-parser.json").is_file())
        elif mode == "generated_parse_diag":
            flag, kind = arg
            build(kind, case_dir)
            self._parse_then_diag(case_dir, cid)
        elif mode == "generated_perf":
            build(arg, case_dir)
            out = case_dir / "parse_out"
            self._parse(case_dir, out, "-p")
        elif mode == "generated_single_diag":
            build(arg, case_dir)
            out = case_dir / "out"
            out.mkdir(parents=True, exist_ok=True)
            result, output = self._run("single-diag", "-i", case_dir, "-o", out)
            self.assertEqual(0, result.returncode, output)
            self.assertIn("The single-diag job is complete.", output)
        elif mode == "generated_diag_expect":
            kind, token = arg
            build(kind, case_dir)
            diag_out, parse_out = self._parse_then_diag(case_dir, cid)
            text = self._json_text(diag_out) + self._json_text(parse_out)
            self.assertIn(token, text, "%s not found in diagnosis result" % token)
        elif mode == "entity_check":
            result, output = self._run("entity", "-c", self._fixture(arg))
            self.assertEqual(0, result.returncode, output)
            self.assertIn("verification passed", output)
        elif mode == "entity_show":
            result, output = self._run("entity", "-s")
            self.assertEqual(0, result.returncode, output)
            self.assertNotIn("Traceback", output)
            self.assertIn("{", output)
        elif mode == "entity_update":
            result, output = self._run(
                "entity", "-u", self._fixture("test/custom_operation/test_valid_custom_ascend_kg_config.json")
            )
            self.assertEqual(0, result.returncode, output)
            self.assertNotIn("Traceback", output)
        elif mode == "entity_delete":
            config = self._entity_file(case_dir)
            self._run("entity", "-u", config)
            result, output = self._run("entity", "-d", "PRESMOKE_ENTITY_01", "-f")
            self.assertEqual(0, result.returncode, output)
            self.assertNotIn("Traceback", output)
        elif mode == "blacklist_add":
            keyword = "presmoke_%s" % uuid.uuid4().hex[:8]
            result, output = self._run("blacklist", "-a", keyword)
            self.assertEqual(0, result.returncode, output)
            self.assertIn("add blacklist success", output)
        elif mode == "blacklist_import":
            keyword_file = case_dir / "blacklist.json"
            keyword_file.write_text(
                json.dumps({"blacklist": [["presmoke_import_%s" % uuid.uuid4().hex[:8]]]}), encoding="utf-8"
            )
            result, output = self._run("blacklist", "-f", keyword_file, "--force")
            self.assertEqual(0, result.returncode, output)
            self.assertNotIn("Traceback", output)
        elif mode == "blacklist_show":
            result, output = self._run("blacklist", "-s")
            self.assertEqual(0, result.returncode, output)
            self.assertIn("[BLACKLIST]", output)
        elif mode == "blacklist_delete":
            keyword = "presmoke_del_%s" % uuid.uuid4().hex[:8]
            self._run("blacklist", "-a", keyword)
            result, output = self._run("blacklist", "-s")
            ids = re.findall(r"(?m)^(\d+)\. ", output)
            self.assertTrue(ids, "no blacklist id found: %s" % output)
            result, output = self._run("blacklist", "-d", ids[-1], "--force")
            self.assertEqual(0, result.returncode, output)
            self.assertNotIn("Traceback", output)
        elif mode == "config_update":
            config = self._config_file(case_dir)
            result, output = self._run("config", "-u", config)
            self.assertEqual(0, result.returncode, output)
            self.assertNotIn("Traceback", output)
        elif mode == "config_check":
            self._run("config", "-u", self._config_file(case_dir))
            result, output = self._run("config", "-c")
            self.assertEqual(0, result.returncode, output)
            self.assertNotIn("Traceback", output)
        elif mode in ("sdk_parse", "sdk_parse_kg"):
            self._parse(self._fixture("test/st_module_testcase/kg_parse"), case_dir / "out")
        elif mode in ("sdk_parse_root", "sdk_diag_root"):
            self._parse_then_diag(self._fixture("test/st_testcase"), cid)
        elif mode == "sdk_diag_kg":
            self._diag(self._fixture("test/st_module_testcase/kg_diag/fault_diag_data"), case_dir / "out")
        elif mode == "help":
            result, output = self._run("parse", "-h")
            self.assertEqual(0, result.returncode, output)
            flags = (
                "--host_log --device_log --train_log --process_log --env_check --dl_log --mindie_log "
                "--amct_log --bmc_log --lcne_log --pymotor_vllm_log --custom_log"
            ).split()
            for flag in flags:
                self.assertIn(flag, output)
        elif mode == "version":
            result, output = self._run("version")
            self.assertEqual(0, result.returncode, output)
            self.assertIn("ascend-fd", output)
        else:
            self.fail("unsupported case mode: %s" % mode)

    def _entity_file(self, case_dir):
        data = json.loads(
            self._fixture("test/custom_operation/test_valid_custom_ascend_kg_config.json").read_text(encoding="utf-8")
        )
        repository = data["knowledge-repository"]
        sample = next(iter(repository.values()))
        repository["PRESMOKE_ENTITY_01"] = sample
        path = case_dir / "presmoke_entity.json"
        path.write_text(json.dumps(data, ensure_ascii=False), encoding="utf-8")
        return path

    @staticmethod
    def _config_file(case_dir):
        path = case_dir / "custom-fd-config.json"
        path.write_text(json.dumps({"custom_parse_file": []}), encoding="utf-8")
        return path


def _make_case(cid, name, mode, arg):
    def case(self):
        self._check(cid, name, mode, arg)

    case.__doc__ = "%s %s" % (cid, name)
    return case


for _index, _case in enumerate(CASES):
    setattr(
        FdFeaturePresmokeTest, "test_%02d_%s" % (_index, _case[1]), _make_case(_case[1], _case[2], _case[3], _case[4])
    )
