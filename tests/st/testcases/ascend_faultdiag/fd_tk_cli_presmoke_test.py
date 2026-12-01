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
"""ascend-fd-tk 预冒烟：按 fd-tk 特性表整理的 CLI 黑盒用例（40 条）。"""

import unittest
from pathlib import Path

from tests.st.lib.fd_deployer.fd_installer import fd_changed, find_wheel, get_shared_installer


def _make_dir(base, name):
    path = Path(base) / name
    path.mkdir(parents=True, exist_ok=True)
    return str(path)


def _make_conn(base, content):
    path = Path(base) / "conn.ini"
    path.write_text(content, encoding="utf-8")
    return str(path)


_TK_COMMANDS = {
    "about",
    "auto_collect",
    "auto_collect_diag",
    "auto_diag",
    "auto_inspection",
    "auto_single_diag",
    "clear",
    "clear_cache",
    "collect_bmc_dump_info",
    "exit",
    "guide",
    "help",
    "set_bmc_dump_log",
    "set_config_dir",
    "set_conn_config",
    "set_host_dump_log",
    "set_switch_dump_log",
}


def _has_repeat_command(args):
    """判断同一条命令是否重复出现。

    fd-tk 的 run_parser 对每条命令只执行第一次出现的那次，重复命令会被忽略；
    而 set_* 只修改进程内存态 diag_ctx，拆进程又会丢配置。因此含重复命令的用例
    改为通过 stdin 交互式执行，在同一次进程内按顺序跑完全部命令。
    """
    seen = set()
    for token in args:
        if token in _TK_COMMANDS:
            if token in seen:
                return True
            seen.add(token)
    return False


def _tk_cases():
    """按 fd-tk 特性表整理，一个用例可能对应多条 sheet 用例。"""
    return [
        # 交互式命令 / CLI
        {
            "id": "Tk_Cli_Guide_0001",
            "name": "guide 命令",
            "args": lambda d: ["guide"],
            "expect": ["set_conn_config", "auto_collect_diag", "clear_cache"],
        },
        {
            "id": "Tk_Cli_Help_0001",
            "name": "help 命令",
            "args": lambda d: ["help"],
            "expect": ["guide", "set_conn_config"],
        },
        {"id": "Tk_Cli_About_0001", "name": "about 命令", "args": lambda d: ["about"], "expect": ["版本"]},
        {"id": "Tk_Cli_Exit_0001", "name": "exit 命令", "args": lambda d: ["exit"], "expect": ["再见"]},
        {
            "id": "Tk_Cli_Relb_0004",
            "name": "未知命令",
            "args": lambda d: ["not_a_command"],
            "expect": ["Unsupported arguments"],
        },
        {"id": "Tk_Cli_Clear_0001", "name": "clear 命令", "args": lambda d: ["clear"], "expect": []},
        # 日志采集 / host、bmc、switch 目录配置
        {
            "id": "Tk_SetHost_Relb_0001",
            "name": "host 目录非法",
            "args": lambda d: ["set_host_dump_log", str(Path(d) / "not_exist")],
            "expect": ["不存在"],
        },
        {
            "id": "Tk_SetHost_Func_0001",
            "name": "host 目录合法",
            "args": lambda d: ["set_host_dump_log", _make_dir(d, "host")],
            "expect": ["设置成功"],
        },
        {
            "id": "Tk_SetBmc_Relb_0001",
            "name": "bmc 目录非法",
            "args": lambda d: ["set_bmc_dump_log", str(Path(d) / "not_exist")],
            "expect": ["不存在"],
        },
        {
            "id": "Tk_SetBmc_Func_0001",
            "name": "bmc 目录合法",
            "args": lambda d: ["set_bmc_dump_log", _make_dir(d, "bmc")],
            "expect": ["设置成功"],
        },
        {
            "id": "Tk_SetSwitch_Relb_0001",
            "name": "switch 目录非法",
            "args": lambda d: ["set_switch_dump_log", str(Path(d) / "not_exist")],
            "expect": ["不存在"],
        },
        {
            "id": "Tk_SetSwitch_Func_0001",
            "name": "switch 目录合法",
            "args": lambda d: ["set_switch_dump_log", _make_dir(d, "switch")],
            "expect": ["设置成功"],
        },
        # 配置目录
        {
            "id": "Tk_SetConfigDir_Relb_0001",
            "name": "配置目录非法",
            "args": lambda d: ["set_config_dir", str(Path(d) / "not_exist")],
            "expect": ["不存在"],
        },
        {
            "id": "Tk_SetConfigDir_Func_0001",
            "name": "配置目录合法",
            "args": lambda d: ["set_config_dir", _make_dir(d, "config")],
            "expect": ["设置成功"],
        },
        # 连接配置 / IP 段解析
        {
            "id": "Tk_Conn_Relb_0001",
            "name": "conn 文件不存在",
            "args": lambda d: ["set_conn_config", str(Path(d) / "no.ini")],
            "expect": ["不存在"],
        },
        {
            "id": "Tk_Conn_Func_0001",
            "name": "单 IP 配置",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1 username=root password=123456\n")],
            "expect": ["设置成功"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0004",
            "name": "非法 IP",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n999.1.1.1 username=root\n")],
            "expect": ["失败"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0005",
            "name": "起始 IP 大于结束 IP",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.3-1.1.1.1 username=root\n")],
            "expect": ["失败"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0006",
            "name": "缺少 username",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1 password=123\n")],
            "expect": ["失败"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0007",
            "name": "非法 port",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1 username=root port=abc\n")],
            "expect": ["失败"],
        },
        {
            "id": "Tk_Conn_Parse_Func_0001",
            "name": "step 大于 255",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1-1.1.2.1 username=root step=300\n")],
            "expect": ["设置成功"],
        },
        {
            "id": "Tk_Conn_Parse_Func_0002",
            "name": "step 大于 IP 段",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1-1.1.1.5 username=root step=10\n")],
            "expect": ["设置成功"],
        },
        {
            "id": "Tk_Conn_Parse_Func_0003",
            "name": "末尾 IP 不在步长内",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1-1.1.1.6 username=root step=2\n")],
            "expect": ["设置成功"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0001",
            "name": "step 非法字符",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1-1.1.1.5 username=root step=abc\n")],
            "expect": ["失败"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0002",
            "name": "step 为 0",
            "args": lambda d: ["set_conn_config", _make_conn(d, "[host]\n1.1.1.1-1.1.1.5 username=root step=0\n")],
            "expect": ["失败"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0003",
            "name": "重复 IP 去重",
            "args": lambda d: [
                "set_conn_config",
                _make_conn(d, "[host]\n1.1.1.1-1.1.1.3 username=root\n1.1.1.2-1.1.1.4 username=root\n"),
            ],
            "expect": ["设置成功"],
        },
        {
            "id": "Tk_Conn_Parse_Relb_0008",
            "name": "多个 IP 段含非法段",
            "args": lambda d: [
                "set_conn_config",
                _make_conn(d, "[host]\n1.1.1.1-1.1.1.2 username=root\n999.1.1.1-999.1.1.2 username=root\n"),
            ],
            "expect": ["失败"],
        },
        {
            "id": "Tk_Conn_Parse_Func_0004",
            "name": "host/bmc/switch 标签",
            "args": lambda d: [
                "set_conn_config",
                _make_conn(
                    d,
                    "[host]\n1.1.1.1-1.1.1.2 username=root\n"
                    "[bmc]\n2.2.2.1-2.2.2.2 username=admin\n"
                    "[switch]\n3.3.3.1-3.3.3.2 username=root\n",
                ),
            ],
            "expect": ["设置成功"],
        },
        # 命令详情
        {
            "id": "Tk_Detail_SetConfigDir",
            "name": "set_config_dir ? 详情",
            "args": lambda d: ["set_config_dir", "?"],
            "expect": ["LLD"],
        },
        {
            "id": "Tk_Detail_SetConnConfig",
            "name": "set_conn_config ? 详情",
            "args": lambda d: ["set_conn_config", "?"],
            "expect": ["[host]"],
        },
        {
            "id": "Tk_Detail_SetHost",
            "name": "set_host_dump_log ? 详情",
            "args": lambda d: ["set_host_dump_log", "?"],
            "expect": ["tool_log_collection"],
        },
        {
            "id": "Tk_Detail_SetBmc",
            "name": "set_bmc_dump_log ? 详情",
            "args": lambda d: ["set_bmc_dump_log", "?"],
            "expect": ["ipmcget"],
        },
        {
            "id": "Tk_Detail_SetSwitch",
            "name": "set_switch_dump_log ? 详情",
            "args": lambda d: ["set_switch_dump_log", "?"],
            "expect": ["diagnostic-information"],
        },
        {
            "id": "Tk_Detail_AutoCollect",
            "name": "auto_collect ? 详情",
            "args": lambda d: ["auto_collect", "?"],
            "expect": ["采集"],
        },
        # 离线采集 / 诊断 / 缓存
        {
            "id": "Tk_AutoCollect_Func_0001",
            "name": "离线 auto_collect",
            "args": lambda d: ["set_host_dump_log", _make_dir(d, "dump"), "auto_collect"],
            "expect": ["收集完成"],
        },
        {
            "id": "Tk_AutoCollectDiag_Func_0001",
            "name": "离线 auto_collect_diag",
            "args": lambda d: ["set_host_dump_log", _make_dir(d, "dump"), "auto_collect_diag"],
            "expect": ["诊断完成"],
        },
        {
            "id": "Tk_BatchDiag_Func_0001",
            "name": "分批采集后 auto_diag",
            "args": lambda d: [
                "set_host_dump_log",
                _make_dir(d, "batch1"),
                "auto_collect",
                "set_host_dump_log",
                _make_dir(d, "batch2"),
                "auto_collect",
                "auto_diag",
            ],
            "expect": ["诊断完成"],
            "expect_times": {"收集完成": 2, "诊断完成": 1},
        },
        {
            "id": "Tk_RepeatDiag_Relb_0001",
            "name": "未清缓存连续诊断",
            "args": lambda d: ["set_host_dump_log", _make_dir(d, "dump"), "auto_collect_diag", "auto_collect_diag"],
            "expect": ["诊断完成"],
            "expect_times": {"诊断完成": 2},
        },
        {
            "id": "Tk_ClearCache_Func_0001",
            "name": "clear_cache",
            "args": lambda d: ["set_host_dump_log", _make_dir(d, "dump"), "auto_collect_diag", "clear_cache"],
            "expect": ["清理完成"],
        },
        {
            "id": "Tk_Inspection_Func_0001",
            "name": "auto_inspection",
            "args": lambda d: ["set_host_dump_log", _make_dir(d, "dump"), "auto_inspection"],
            "expect": ["巡检完成"],
        },
    ]


@unittest.skipUnless(fd_changed(), "component/ascend-faultdiag not changed in this PR")
class FdTkCliPresmokeTest(unittest.TestCase):
    """fd-tk 特性表对应的 CLI 黑盒预冒烟用例。"""

    @classmethod
    def setUpClass(cls):
        if not find_wheel("ascend_faultdiag_toolkit-*.whl"):
            raise unittest.SkipTest("ascend_faultdiag_toolkit wheel not found in PR artifacts")
        cls.installer = get_shared_installer()

    def test_tk_cli_cases(self):
        base_dir = self.installer.work_dir / "tk_cases"
        for case in _tk_cases():
            with self.subTest(case=case["id"], name=case["name"]):
                case_dir = base_dir / case["id"]
                case_dir.mkdir(parents=True, exist_ok=True)
                args = case["args"](case_dir)
                if _has_repeat_command(args):
                    result = self.installer.run_tk_cli_script(args)
                else:
                    result = self.installer.run_tk_cli(*args)
                output = (result.stdout or "") + (result.stderr or "")
                print("[%s] %s" % (case["id"], case["name"]))
                print(output)
                self.assertEqual(0, result.returncode, "%s failed: %s" % (case["id"], " ".join(args)))
                self.assertNotIn("Traceback", output, "%s raised exception" % case["id"])
                for text in case["expect"]:
                    self.assertIn(text, output, "%s missing output: %s" % (case["id"], text))
                for text, times in case.get("expect_times", {}).items():
                    self.assertGreaterEqual(
                        output.count(text), times, "%s expected '%s' at least %s times" % (case["id"], text, times)
                    )
