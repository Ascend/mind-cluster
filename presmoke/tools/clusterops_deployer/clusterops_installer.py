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

"""ascend-clusterops-agent 预冒烟安装器。

预冒烟不依赖 volcano 等组件已经部署完成：安装器自行构建镜像、准备命名空间和
宿主机目录、给节点打标签，然后部署 agent-core 与 node-collector，等待 Pod 就绪。
"""

import atexit
import json
import logging
import os
import platform
import re
import threading
import time
import unittest
from pathlib import Path

from presmoke.set_env import PR_OUTPUT_DIR, ipv4_address, password, username

LOGGER = logging.getLogger(__name__)

REPO_ROOT = Path(__file__).resolve().parents[3]
CLUSTEROPS_ROOT = REPO_ROOT / "component" / "ascend-clusterops-agent"
REMOTE_ROOT = "/workspace/clusterops_presmoke"
NAMESPACE = "mindx-dl"
IMAGE_TAG = "ascend-clusterops-agent:presmoke"
POD_READY_TIMEOUT = 600
API_READY_TIMEOUT = 120
BUILD_TIMEOUT = 3600
FD_RELEASE_URL = (
    "https://gitcode.com/ascend/mind-cluster/releases/download/v{version}/"
    "Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip"
)
# 分支版本通常尚未发布，预冒烟允许回退到最近已发布的 faultdiag 版本
FD_FALLBACK_VERSIONS = ("26.2.0",)

# 执行机无法访问 Docker Hub，基础镜像改为从 OBS 下载后 docker load
BASE_IMAGE = "python:3.13-slim"
# 执行机访问 PyPI 受限，构建镜像时改用可访问的 pip 镜像源
PIP_INDEX_URL = "https://repo.huaweicloud.com/repository/pypi/simple"
BASE_IMAGE_URLS = {
    "aarch64": "https://ascend-repo.obs.cn-east-2.myhuaweicloud.com/images/tmp/python_3.13-slim-aarch64.tar.gz",
    "x86_64": "https://ascend-repo.obs.cn-east-2.myhuaweicloud.com/images/tmp/python_3.13-slim_x86-64.tar.gz",
}

# node-collector 需要这些宿主机路径；缺失说明当前节点不是 NPU 节点，用例直接跳过
REQUIRED_HOST_PATHS = ("/usr/local/Ascend", "/usr/bin/msnpureport", "/bin/dmesg", "/usr/local/dcmi")


def _skip(reason):
    """跳过时显式打印原因，CI 非 verbose 模式也能在日志里看到。"""
    print("[PRESMOKE][clusterops-agent] skip: %s" % reason, flush=True)
    raise unittest.SkipTest(reason)


def clusterops_changed(change_file=None):
    """本次 PR 是否涉及 ascend-clusterops-agent（组件代码或预冒烟用例）；change.txt 不存在时不跳过。"""
    workspace = Path(os.getenv("ATOMGIT_WORKSPACE", str(REPO_ROOT.parent)))
    change_file = Path(change_file) if change_file else workspace / "change.txt"
    try:
        content = change_file.read_text(encoding="utf-8", errors="ignore")
    except OSError:
        return True
    return any(
        key in content
        for key in (
            "component/ascend-clusterops-agent",
            "presmoke/cases/testcases/ascend_clusterops_agent",
            "presmoke/tools/clusterops_deployer",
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


def find_package():
    for base in artifact_dirs():
        hits = sorted(base.rglob("Ascend-mindxdl-ascend-clusterops-agent_*.zip"))
        if hits:
            return hits[0]
    return None


def find_fd_wheel():
    arch = wheel_arch()
    for base in artifact_dirs():
        hits = sorted(base.rglob("ascend_faultdiag-*%s*.whl" % arch))
        if hits:
            return hits[0]
    local_build = CLUSTEROPS_ROOT.parent / "ascend-faultdiag" / "build"
    hits = sorted(local_build.glob("ascend_faultdiag-*.whl"))
    return hits[0] if hits else None


class RemoteShell:
    """在 K8s 管理节点上执行命令，并支持上传预冒烟产物。"""

    def __init__(self, host, user, secret, port=22):
        import paramiko  # 延迟导入，避免无 SSH 依赖的开发环境在收集用例时失败

        self.host = host
        self.client = paramiko.SSHClient()
        self.client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        self.client.connect(host, port, user, secret, look_for_keys=False, timeout=30)

    def close(self):
        self.client.close()

    def run(self, command, timeout=300, check=True):
        LOGGER.info("run remote: %s", command)
        _, stdout, _ = self.client.exec_command(command, timeout=timeout)
        channel = stdout.channel
        channel.set_combine_stderr(True)
        # 合并 stderr 后一次性读取，避免 docker build 等长输出把管道写满导致阻塞
        out = stdout.read().decode("utf-8", "ignore").strip()
        code = channel.recv_exit_status()
        if out:
            LOGGER.info("output: %s", out[-2000:])
        if check and code != 0:
            raise RuntimeError("command failed (rc=%s): %s\n%s" % (code, command, out))
        return code, out, ""

    def put(self, local_path, remote_path):
        LOGGER.info("upload %s -> %s", local_path, remote_path)
        sftp = self.client.open_sftp()
        try:
            sftp.put(str(local_path), remote_path)
        finally:
            sftp.close()


_INSTANCE = None
_LOCK = threading.Lock()
_STATUS_ENV = "CLUSTEROPS_PRESMOKE_STATUS"
_REASON_ENV = "CLUSTEROPS_PRESMOKE_REASON"


class ClusterOpsAgentInstaller:
    """构建镜像、安装 kubectl 插件并完成 agent-core / node-collector 的最小化部署。"""

    def __init__(self, package, fd_wheel=None):
        self.package = Path(package)
        self.fd_wheel = Path(fd_wheel) if fd_wheel else None
        self.shell = None
        self.node_name = ""
        self.deployed = False

    @classmethod
    def shared(cls, package=None, fd_wheel=None):
        """返回进程内唯一的安装实例；未安装时按需安装一次。"""
        global _INSTANCE
        with _LOCK:
            if _INSTANCE is None:
                package = package or find_package()
                if not package:
                    _skip("ascend-clusterops-agent package not found in PR artifacts")
                fd_wheel = fd_wheel if fd_wheel is not None else find_fd_wheel()
                print("[PRESMOKE][clusterops-agent] package: %s" % package, flush=True)
                print("[PRESMOKE][clusterops-agent] fd wheel: %s" % fd_wheel, flush=True)
                _INSTANCE = cls(package, fd_wheel).install()
                atexit.register(_INSTANCE.cleanup)
            return _INSTANCE

    def install(self):
        self.shell = RemoteShell(ipv4_address, username, password)
        try:
            self._check_environment()
            self._upload_package()
            self._build_image()
            self._prepare_cluster()
            self._apply_manifests()
            self._wait_pods_ready()
            self._install_kubectl_plugin()
            self._wait_agent_api_ready()
            self.deployed = True
        except unittest.SkipTest:
            self.cleanup()
            raise
        except Exception:
            self._dump_diagnostics()
            self.cleanup()
            raise
        return self

    def _check_environment(self):
        for tool in ("kubectl", "docker"):
            code, _, _ = self.shell.run("command -v %s" % tool, check=False)
            if code != 0:
                _skip("presmoke node has no %s" % tool)
        code, out, _ = self.shell.run("kubectl get nodes --no-headers")
        nodes = [
            line.split()
            for line in out.splitlines()
            if len(line.split()) >= 2 and line.split()[1] in ("Ready", "NotReady", "Unknown")
        ]
        if not nodes:
            _skip("no node found")
        ready_nodes = [item[0] for item in nodes if item[1] == "Ready"]
        if not ready_nodes:
            _skip("no Ready node: %s" % out)
        self.node_name = ready_nodes[0]
        for path in REQUIRED_HOST_PATHS:
            code, _, _ = self.shell.run("test -e %s" % path, check=False)
            if code != 0:
                _skip("host path %s not found, not an NPU node" % path)

    def _upload_package(self):
        self.shell.run("rm -rf %s && mkdir -p %s/pkg" % (REMOTE_ROOT, REMOTE_ROOT))
        self.shell.put(self.package, "%s/pkg/%s" % (REMOTE_ROOT, self.package.name))
        if self.fd_wheel:
            self.shell.put(self.fd_wheel, "%s/pkg/%s" % (REMOTE_ROOT, self.fd_wheel.name))
        self.shell.run(
            "cd %s/pkg && unzip -o %s -d %s/build >/dev/null" % (REMOTE_ROOT, self.package.name, REMOTE_ROOT)
        )
        if self.fd_wheel:
            self.shell.run("cp %s/pkg/%s %s/build/" % (REMOTE_ROOT, self.fd_wheel.name, REMOTE_ROOT))
        for name in ("Dockerfile", "agent-core.yaml", "node-collector.yaml"):
            self.shell.run("test -f %s/build/%s" % (REMOTE_ROOT, name))

    def _package_version(self):
        match = re.search(r"_([0-9][^_]*)_linux\.zip$", self.package.name)
        return match.group(1) if match else ""

    def _prepare_fd_wheel(self):
        """镜像构建需要 fd whl：优先用 PR 产物，没有则按版本从发布件远端下载。"""
        if self.fd_wheel:
            return
        version = self._package_version()
        if not version:
            _skip("cannot read version from package name: %s" % self.package.name)
        _, machine, _ = self.shell.run("uname -m")
        arch = "aarch64" if machine.strip() == "aarch64" else "x86_64"
        candidates = [version] + [item for item in FD_FALLBACK_VERSIONS if item != version]
        for fd_version in candidates:
            url = FD_RELEASE_URL.format(version=fd_version, arch=arch)
            code, _, _ = self.shell.run(
                "cd %s/pkg && (wget -q -O fd.zip %s || curl -fsSL -o fd.zip %s)" % (REMOTE_ROOT, url, url),
                check=False,
                timeout=900,
            )
            if code == 0:
                if fd_version != version:
                    print(
                        "[PRESMOKE][clusterops-agent] faultdiag %s not released, fallback to %s"
                        % (version, fd_version),
                        flush=True,
                    )
                break
        else:
            _skip("download ascend-faultdiag package failed, tried: %s" % candidates)
        self.shell.run(
            "cd %s/pkg && unzip -o fd.zip 'ascend_faultdiag-*.whl' -d %s/build >/dev/null" % (REMOTE_ROOT, REMOTE_ROOT)
        )

    def _prepare_base_image(self):
        """确保 Dockerfile 的 FROM 基础镜像已存在；缺失时从 OBS 下载并 docker load。"""
        code, _, _ = self.shell.run("docker image inspect %s >/dev/null 2>&1" % BASE_IMAGE, check=False)
        if code == 0:
            LOGGER.info("base image %s already present, skip load", BASE_IMAGE)
            return
        _, machine, _ = self.shell.run("uname -m")
        arch = "aarch64" if machine.strip() == "aarch64" else "x86_64"
        url = BASE_IMAGE_URLS[arch]
        self.shell.run(
            "cd %s/pkg && (wget -q -O base_image.tar.gz %s || curl -fsSL -o base_image.tar.gz %s) && "
            "gunzip -f base_image.tar.gz" % (REMOTE_ROOT, url, url),
            timeout=1800,
        )
        _, load_out, _ = self.shell.run("docker load -i %s/pkg/base_image.tar" % REMOTE_ROOT, timeout=1800)
        code, _, _ = self.shell.run("docker image inspect %s >/dev/null 2>&1" % BASE_IMAGE, check=False)
        if code != 0:
            raise RuntimeError("base image %s not available after load: %s\n%s" % (BASE_IMAGE, url, load_out[-2000:]))
        self.shell.run("rm -f %s/pkg/base_image.tar" % REMOTE_ROOT, check=False)

    def _build_image(self):
        self._prepare_fd_wheel()
        self._prepare_base_image()
        # 只改远端解压出来的副本：给 pip 注入可用镜像源，避免构建时访问 PyPI 失败
        self.shell.run(
            "cd %s/build && sed -i 's#pip install --no-cache-dir#pip install --no-cache-dir -i %s#g' Dockerfile"
            % (REMOTE_ROOT, PIP_INDEX_URL)
        )
        self.shell.run(
            "cd %s/build && docker build --no-cache -t %s ." % (REMOTE_ROOT, IMAGE_TAG), timeout=BUILD_TIMEOUT
        )
        # containerd 运行时需要把镜像再导入一次，docker 运行时直接可见
        _, runtime, _ = self.shell.run(
            "kubectl get nodes -o wide --no-headers | awk '{print $NF}' | head -n1", check=False
        )
        if "containerd" in runtime.lower():
            self.shell.run(
                "docker save %s -o %s/image.tar && ctr -n k8s.io images import %s/image.tar"
                % (IMAGE_TAG, REMOTE_ROOT, REMOTE_ROOT),
                timeout=600,
            )

    def _prepare_cluster(self):
        for ns in (NAMESPACE, "cluster-system"):
            self.shell.run("kubectl get ns %s >/dev/null 2>&1 || kubectl create ns %s" % (ns, ns))
        self.shell.run(
            "mkdir -p /var/log/mindx-dl/agent-core /user/clusterops/agent-core "
            "/var/log/mindx-dl/node-collector /user/clusterops/node-collector"
        )
        self.shell.run(
            "chown -R 9000:9000 /var/log/mindx-dl/agent-core /user/clusterops/agent-core && "
            "chown -R 0:0 /var/log/mindx-dl/node-collector /user/clusterops/node-collector"
        )
        self.shell.run("kubectl label node %s masterselector=dls-master-node --overwrite" % self.node_name)

    def _apply_manifests(self):
        # 镜像换成预冒烟现场构建的 tag；node-collector 只在当前节点运行，避免多节点分发镜像
        self.shell.run(
            "cd %s/build && sed -i 's#image: ascend-clusterops-agent:[^ ]*#image: %s#g' agent-core.yaml node-collector.yaml"
            % (REMOTE_ROOT, IMAGE_TAG)
        )
        self.shell.run(
            "cd %s/build && sed -i 's#workerselector: dls-worker-node#kubernetes.io/hostname: %s#' node-collector.yaml"
            % (REMOTE_ROOT, self.node_name)
        )
        self.shell.run("kubectl apply -f %s/build/agent-core.yaml" % REMOTE_ROOT)
        self.shell.run("kubectl apply -f %s/build/node-collector.yaml" % REMOTE_ROOT)

    def _pod_status_and_ready(self):
        """返回命名空间内 Pod 名称到 (READY, STATUS) 的映射。"""
        _, out, _ = self.shell.run("kubectl get pods -n %s --no-headers" % NAMESPACE, check=False)
        states = {}
        for line in out.splitlines():
            parts = line.split()
            if len(parts) >= 3:
                states[parts[0]] = (parts[1], parts[2])
        return states

    def pod_states(self):
        """返回命名空间内 Pod 名称到状态的映射。"""
        return {name: status for name, (_, status) in self._pod_status_and_ready().items()}

    def _wait_pods_ready(self):
        deadline = time.time() + POD_READY_TIMEOUT
        states = {}
        while time.time() < deadline:
            states = self._pod_status_and_ready()
            agent_ready = any(
                name.startswith("agent-core") and status == "Running" and ready == "1/1"
                for name, (ready, status) in states.items()
            )
            collector_ready = any(
                name.startswith("node-collector") and status == "Running" and ready == "1/1"
                for name, (ready, status) in states.items()
            )
            if agent_ready and collector_ready:
                LOGGER.info("pods ready: %s", states)
                return
            time.sleep(10)
        raise AssertionError("clusterops-agent pods not ready within %ss: %s" % (POD_READY_TIMEOUT, states))

    def _wait_agent_api_ready(self):
        """Pod 就绪不代表 9700 已监听（清单未配置探针），继续轮询 /tools 直到应用可用。"""
        deadline = time.time() + API_READY_TIMEOUT
        last_error = "not probed"
        while time.time() < deadline:
            try:
                catalog = self.tools_catalog()
                tool_names = [tool.get("name") for tool in catalog.get("tools", [])]
                if "diagnose" in tool_names:
                    return
                last_error = "diagnose not found in tools: %s" % tool_names
            except Exception as exc:  # noqa: BLE001  # 启动期连接失败属预期，继续重试
                last_error = str(exc)
            LOGGER.info("agent-core /tools not ready yet: %s", last_error)
            time.sleep(5)
        raise AssertionError("clusterops-agent /tools not ready within %ss: %s" % (API_READY_TIMEOUT, last_error))

    def _install_kubectl_plugin(self):
        """安装软件包自带的 kubectl 插件，并确认 kubectl 能解析到插件。"""
        plugin_dir = "%s/build/kubectl-plugin" % REMOTE_ROOT
        self.shell.run("test -f %s/install.sh" % plugin_dir)
        code, _, _ = self.shell.run("cd %s && bash install.sh" % plugin_dir, check=False, timeout=120)
        if code != 0:
            # 精简系统可能没有 sudo，直接以当前用户复制插件并补可执行权限
            self.shell.run(
                "cd %s && cp kubectl-ascend_diag kubectl-clusterops clusterops_query_client.py "
                "/usr/local/bin/ && chmod +x /usr/local/bin/kubectl-ascend_diag /usr/local/bin/kubectl-clusterops"
                % plugin_dir
            )
        for name in ("ascend-diag", "clusterops"):
            self.shell.run("kubectl %s --help >/dev/null 2>&1" % name)

    def tools_catalog(self):
        command = (
            "kubectl exec -n %s deploy/agent-core -- python -c "
            "\"import urllib.request;print(urllib.request.urlopen('http://127.0.0.1:9700/tools',timeout=10).read().decode())\""
            % NAMESPACE
        )
        _, out, _ = self.shell.run(command, timeout=60)
        payload = out[out.index("{") : out.rindex("}") + 1]
        return json.loads(payload)

    def cleanup(self):
        if not self.shell:
            return
        try:
            for name in ("node-collector.yaml", "agent-core.yaml"):
                self.shell.run("kubectl delete -f %s/build/%s --ignore-not-found" % (REMOTE_ROOT, name), check=False)
            self.shell.run("rm -rf %s" % REMOTE_ROOT, check=False)
        except Exception:  # noqa: BLE001  # 清理失败不能覆盖用例本身的异常
            LOGGER.exception("cleanup clusterops-agent failed")
        finally:
            self._close()

    def _close(self):
        if self.shell:
            self.shell.close()
            self.shell = None

    def _dump_diagnostics(self):
        if not self.shell:
            return
        for command in (
            "kubectl get pods -n %s -o wide" % NAMESPACE,
            "kubectl describe pods -n %s | tail -n 80" % NAMESPACE,
        ):
            try:
                self.shell.run(command, check=False, timeout=60)
            except Exception:  # noqa: BLE001  # 诊断信息只用于日志，不能覆盖原始异常
                LOGGER.exception("dump diagnostics failed: %s", command)


def _auto_install():
    """测试文件 import 本模块时自动安装一次；跳过/失败直接让该测试模块收集阶段跳过/失败。"""
    status = os.getenv(_STATUS_ENV)
    if status == "ready":
        return
    if status == "skipped":
        raise unittest.SkipTest(os.getenv(_REASON_ENV, "clusterops-agent install skipped"))
    if status == "failed":
        raise RuntimeError(os.getenv(_REASON_ENV, "clusterops-agent install failed"))
    if not ipv4_address or not clusterops_changed():
        return
    try:
        ClusterOpsAgentInstaller.shared()
    except unittest.SkipTest as exc:
        os.environ[_STATUS_ENV] = "skipped"
        os.environ[_REASON_ENV] = str(exc)
        raise
    except Exception as exc:
        os.environ[_STATUS_ENV] = "failed"
        os.environ[_REASON_ENV] = "%s: %s" % (type(exc).__name__, exc)
        raise
    os.environ[_STATUS_ENV] = "ready"


_auto_install()
