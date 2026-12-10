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
"""ascend-faultdiag whl 安装器，供预冒烟用例复用。"""

import atexit
import logging
import os
import platform
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from presmoke.set_env import PR_OUTPUT_DIR

LOGGER = logging.getLogger(__name__)

REPO_ROOT = Path(__file__).resolve().parents[3]
FD_ROOT = REPO_ROOT / "component" / "ascend-faultdiag"


def fd_changed(change_file=None):
    """本次 PR 是否涉及 ascend-faultdiag（组件代码或预冒烟用例）；change.txt 不存在时不跳过。"""
    workspace = Path(os.getenv("ATOMGIT_WORKSPACE", str(REPO_ROOT.parent)))
    change_file = Path(change_file) if change_file else workspace / "change.txt"
    try:
        content = change_file.read_text(encoding="utf-8", errors="ignore")
    except OSError:
        return True
    return any(
        key in content
        for key in (
            "component/ascend-faultdiag",
            "presmoke/cases/testcases/ascend_faultdiag",
            "presmoke/tools/fd_deployer",
        )
    )


def wheel_arch():
    machine = platform.machine().lower()
    return "linux_aarch64" if machine in ("aarch64", "arm64") else "linux_x86_64"


def artifact_dirs():
    workspace = Path(os.getenv("ATOMGIT_WORKSPACE", str(REPO_ROOT.parent)))
    dirs = []
    if PR_OUTPUT_DIR:
        dirs.append(Path(PR_OUTPUT_DIR))
    dirs.extend([workspace / "artifacts", workspace])
    return [item for item in dirs if item.is_dir()]


_WHEEL_CACHE = {}


def find_wheel(pattern):
    """在 PR 产物目录中查找 wheel；结果缓存，避免同一进程重复全量扫描。"""
    if pattern not in _WHEEL_CACHE:
        hits = None
        for base in artifact_dirs():
            matches = list(base.rglob(pattern))
            if matches:
                # 同一目录可能残留多次构建的 wheel，按修改时间取最新的，避免装到旧包
                hits = max(matches, key=lambda item: item.stat().st_mtime)
                break
        _WHEEL_CACHE[pattern] = hits
    return _WHEEL_CACHE[pattern]


class FdInstaller:
    """在临时 venv 中安装 fd wheel，并提供 CLI 调用封装。"""

    def __init__(self, work_dir=None, pip_timeout=1800, timeout=1800):
        self.repo_root = REPO_ROOT
        self.fd_root = FD_ROOT
        self.workspace = Path(os.getenv("ATOMGIT_WORKSPACE", str(self.repo_root.parent)))
        self.work_dir = Path(work_dir) if work_dir else Path(tempfile.mkdtemp(prefix="fd_presmoke_"))
        self._owns_work_dir = work_dir is None
        self.venv_dir = self.work_dir / "venv"
        self.python = self.venv_dir / ("Scripts/python.exe" if os.name == "nt" else "bin/python")
        self.fd_cli = self.python.parent / ("ascend-fd.exe" if os.name == "nt" else "ascend-fd")
        self.pip_timeout = pip_timeout
        self.timeout = timeout
        self._installed = False

    def install(self):
        if self._installed:
            return self
        LOGGER.info("create venv: %s", self.venv_dir)
        subprocess.run(
            [sys.executable, "-m", "venv", "--system-site-packages", str(self.venv_dir)],
            check=True,
            timeout=300,
        )

        arch = wheel_arch()
        # 英文包 alan_faultdiag 提供的是 alan-fd 入口，与预冒烟覆盖的 ascend-fd 不一致，故只匹配中文包
        fd_whl = find_wheel("ascend_faultdiag-*%s*.whl" % arch)
        if not fd_whl:
            raise RuntimeError("ascend_faultdiag wheel for %s not found, search dirs: %s" % (arch, artifact_dirs()))
        packages = [str(fd_whl)]
        # toolkit whl 为 py3-none-any，优先找带架构标识的包，找不到再回退到通用包
        tk_whl = find_wheel("ascend_faultdiag_toolkit-*%s*.whl" % arch) or find_wheel("ascend_faultdiag_toolkit-*.whl")
        if tk_whl:
            packages.append(str(tk_whl))
        self._pip_install(*packages)
        # wheel 的 install_requires 为空，补齐运行依赖；装不上时由实际 import 暴露
        self._pip_install("-r", str(self.fd_root / "src" / "requirements.txt"), check=False)
        self._pip_install("-r", str(self.fd_root / "toolkit_src" / "requirements.txt"), check=False)

        if not self.fd_cli.is_file():
            raise RuntimeError("ascend-fd command not found after install: %s" % self.fd_cli)
        self._installed = True
        return self

    def cleanup(self):
        if self._owns_work_dir:
            shutil.rmtree(self.work_dir, ignore_errors=True)

    def env(self):
        env = os.environ.copy()
        # 确保 import/调用的是 venv 中安装的产物，而不是仓库源码
        env.pop("PYTHONPATH", None)
        env["PYTHONDONTWRITEBYTECODE"] = "1"
        env["HOME"] = str(self.work_dir)
        # 固定父子进程的编解码，避免 CI 非 UTF-8 locale 下中文输出解码失败
        env["PYTHONIOENCODING"] = "utf-8"
        env["LANG"] = "C.UTF-8"
        env["LC_ALL"] = "C.UTF-8"
        return env

    def run_cli(self, *args, timeout=None):
        """执行安装后的 ascend-fd 子命令。"""
        cmd = [str(self.fd_cli), *[str(arg) for arg in args]]
        LOGGER.info("run fd cli: %s", " ".join(cmd))
        return subprocess.run(
            cmd,
            env=self.env(),
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=timeout or self.timeout,
            check=False,
        )

    def run_tk_cli(self, *args, timeout=None):
        """执行安装后的 fd-tk 命令。"""
        cmd = [str(self.python), "-m", "ascend_fd_tk.cli", *[str(arg) for arg in args]]
        LOGGER.info("run fd-tk cli: %s", " ".join(cmd))
        return subprocess.run(
            cmd,
            env=self.env(),
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=timeout or self.timeout,
            check=False,
        )

    def run_tk_cli_script(self, commands, timeout=None):
        """交互式执行多条 fd-tk 命令；同一进程内执行，重复命令也能保留内存态配置。"""
        cmd = [str(self.python), "-m", "ascend_fd_tk.cli"]
        LOGGER.info("run fd-tk script: %s", commands)
        return subprocess.run(
            cmd,
            input="\n".join(str(item) for item in commands) + "\n",
            env=self.env(),
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=timeout or self.timeout,
            check=False,
        )

    def _pip_install(self, *args, check=True):
        cmd = [str(self.python), "-m", "pip", "install", "--no-input", "-q", *args]
        LOGGER.info("pip install %s", " ".join(args))
        subprocess.run(cmd, check=check, timeout=self.pip_timeout)


_SHARED_INSTALLER = None


def get_shared_installer():
    """所有 fd 预冒烟用例共用一个 venv，避免重复安装依赖。"""
    global _SHARED_INSTALLER
    if _SHARED_INSTALLER is None:
        if not find_wheel("ascend_faultdiag-*%s*.whl" % wheel_arch()):
            raise unittest.SkipTest(
                "ascend_faultdiag wheel not found in PR artifacts, search dirs: %s" % artifact_dirs()
            )
        _SHARED_INSTALLER = FdInstaller().install()
        atexit.register(_SHARED_INSTALLER.cleanup)
    return _SHARED_INSTALLER
