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
"""ascend-clusterops-agent 预冒烟：同名任务跨 namespace 并发诊断不串扰。

在两个 namespace 中创建同名 Job，让 agent-core 同时诊断这两个任务：关系缓存按
(namespace, job) 查 pod，JobTracker 与 node-collector 的并发去重也按 (namespace, job)
隔离，因此两个诊断都应采集成功，且只返回本 namespace 的 pod。
"""

import json
import logging
import os
import shlex
import time
import unittest

from presmoke.tools.clusterops_deployer.clusterops_installer import (
    NAMESPACE,
    ClusterOpsAgentInstaller,
    clusterops_changed,
)

LOGGER = logging.getLogger(__name__)

JOB_NAME = "clusterops-diag-same-name"
NAMESPACE_A = "clusterops-diag-a"
NAMESPACE_B = "clusterops-diag-b"
CLUSTER_SYSTEM_NS = "cluster-system"
TASK_CRDS_CM = "agent-core-task-crds"
RELCACHE_CM = "agent-core-relcache"
TASK_IMAGE = "ascend-clusterops-agent:presmoke"
READY_TIMEOUT = 180
DIAG_TIMEOUT = 1500

# 在 agent-core Pod 内并发调用 diagnose 工具：两个请求同时下发到同一个 node-collector，
# 只回传用例关心的字段，避免大字段（报告等）污染 RemoteShell 日志与解析。
DIAG_SCRIPT = r'''
import json
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor

JOB = "%(job)s"
NAMESPACES = ["%(ns_a)s", "%(ns_b)s"]
URL = "http://127.0.0.1:9700/tools/diagnose"


def compact(namespace, status, body):
    data = (body or {}).get("data") or {}
    return {
        "namespace": namespace,
        "http_status": status,
        "status": (body or {}).get("status"),
        "pods": [
            {"namespace": pod.get("namespace"), "pod_name": pod.get("pod_name")}
            for pod in (data.get("pods") or [])
        ],
        "collected": [
            {"node": item.get("node"), "ok": item.get("ok"), "error": item.get("error")}
            for item in (data.get("collected") or [])
        ],
        "incomplete_nodes": data.get("incomplete_nodes"),
        "error": data.get("error"),
    }


def call(namespace):
    payload = json.dumps({"job": JOB, "namespace": namespace, "refresh": True}).encode("utf-8")
    request = urllib.request.Request(
        URL, data=payload, headers={"Content-Type": "application/json"}, method="POST"
    )
    try:
        response = urllib.request.urlopen(request, timeout=1200)
        status, raw = response.getcode(), response.read()
    except urllib.error.HTTPError as exc:
        status, raw = exc.code, exc.read()
    try:
        body = json.loads(raw)
    except ValueError:
        body = {"raw": raw.decode("utf-8", "ignore")}
    return compact(namespace, status, body)


with ThreadPoolExecutor(max_workers=len(NAMESPACES)) as pool:
    results = list(pool.map(call, NAMESPACES))
print("DIAG_RESULTS_BEGIN")
print(json.dumps(results, ensure_ascii=False))
print("DIAG_RESULTS_END")
'''.strip()


@unittest.skipUnless(clusterops_changed(), "component/ascend-clusterops-agent not changed in this PR")
@unittest.skipUnless(os.getenv("ipv4_address"), "not a presmoke runner")
class ClusterOpsNamespaceIsolationPresmokeTest(unittest.TestCase):
    """同名任务跨 namespace 并发诊断：pod 查询、采集聚合均按 namespace 隔离。"""

    task_crds_backup = None

    @classmethod
    def setUpClass(cls):
        logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s: %(message)s")
        cls.installer = ClusterOpsAgentInstaller.shared()
        cls.shell = cls.installer.shell
        cls.addClassCleanup(cls._cleanup)
        cls._enable_batch_job_task()
        cls._create_same_name_jobs()
        cls._wait_relcache_indexed()

    def test_concurrent_diagnose_same_name_jobs(self):
        """两个 namespace 的同名 Job 并发诊断：各自只看到本 namespace 的 pod 且采集成功。"""
        results = self._concurrent_diagnose()
        self.assertEqual(2, len(results), results)
        by_namespace = {item["namespace"]: item for item in results}
        self.assertEqual({NAMESPACE_A, NAMESPACE_B}, set(by_namespace), results)
        for namespace in (NAMESPACE_A, NAMESPACE_B):
            item = by_namespace[namespace]
            self.assertTrue(item["pods"], "no pod returned for ns %s: %s" % (namespace, item))
            self.assertEqual(
                {namespace},
                {pod["namespace"] for pod in item["pods"]},
                "diagnosis mixed pods across namespaces: %s" % item["pods"],
            )
            self.assertEqual(1, len(item["collected"]), "expected one node result: %s" % item["collected"])
            collected = item["collected"][0]
            self.assertEqual(self.installer.node_name, collected["node"])
            self.assertTrue(collected["ok"], "node collect failed for ns %s: %s" % (namespace, collected))

    @classmethod
    def _enable_batch_job_task(cls):
        """把 batch/v1 Job 加入任务 CR 清单并重启 agent-core，关系缓存才会收录这两个 Job 的 pod。"""
        code, out, _ = cls.shell.run("kubectl -n %s get cm %s -o json" % (CLUSTER_SYSTEM_NS, TASK_CRDS_CM), check=False)
        if code != 0:
            # 配置缺失时 agent-core 不按 ownerRef 过滤（启动时读不到配置），Job pod 天然会被收录
            LOGGER.warning("task CR ConfigMap not found, relcache indexes all task pods: %s", out[-500:])
            return
        task_crds = (json.loads(out).get("data") or {}).get("task_crds.yaml", "")
        if "kind: Job" in task_crds:
            LOGGER.info("batch/v1 Job already configured as a task CR")
            return
        cls.task_crds_backup = task_crds
        updated = task_crds.rstrip("\n") + "\n  - api_version: batch/v1\n    kind: Job\n"
        patch = shlex.quote(json.dumps({"data": {"task_crds.yaml": updated}}))
        cls.shell.run("kubectl -n %s patch cm %s --type merge -p %s" % (CLUSTER_SYSTEM_NS, TASK_CRDS_CM, patch))
        cls._restart_agent_core()

    @classmethod
    def _restart_agent_core(cls):
        """重启 agent-core 让任务 CR 配置生效，并等待 /tools 恢复。"""
        cls.shell.run("kubectl -n %s rollout restart deploy/agent-core" % NAMESPACE)
        cls.shell.run("kubectl -n %s rollout status deploy/agent-core --timeout=300s" % NAMESPACE, timeout=360)
        deadline = time.time() + READY_TIMEOUT
        while time.time() < deadline:
            try:
                catalog = cls.installer.tools_catalog()
                if "diagnose" in [tool.get("name") for tool in catalog.get("tools", [])]:
                    return
            except Exception as exc:  # noqa: BLE001  # 启动期探测失败属预期，继续轮询
                LOGGER.info("waiting agent-core /tools: %s", exc)
            time.sleep(5)
        raise AssertionError("agent-core /tools not ready within %ss" % READY_TIMEOUT)

    @classmethod
    def _create_same_name_jobs(cls):
        """两个 namespace 各创建一个同名 Job，pod 固定调度到 node-collector 所在节点。"""
        for namespace in (NAMESPACE_A, NAMESPACE_B):
            cls.shell.run("kubectl get ns %s >/dev/null 2>&1 || kubectl create ns %s" % (namespace, namespace))
        specs = []
        for namespace in (NAMESPACE_A, NAMESPACE_B):
            specs.append(
                "apiVersion: batch/v1\n"
                "kind: Job\n"
                "metadata:\n"
                "  name: %s\n"
                "  namespace: %s\n"
                "spec:\n"
                "  backoffLimit: 0\n"
                "  template:\n"
                "    spec:\n"
                "      restartPolicy: Never\n"
                "      nodeSelector:\n"
                "        kubernetes.io/hostname: %s\n"
                "      tolerations:\n"
                "        - operator: Exists\n"
                "      containers:\n"
                "        - name: task\n"
                "          image: %s\n"
                "          imagePullPolicy: IfNotPresent\n"
                '          command: ["python", "-c", "import time; time.sleep(3600)"]'
                % (JOB_NAME, namespace, cls.installer.node_name, TASK_IMAGE)
            )
        cls.shell.run("kubectl apply -f - <<'K8S'\n%s\nK8S" % "\n---\n".join(specs))
        for namespace in (NAMESPACE_A, NAMESPACE_B):
            cls._wait_job_pod_ready(namespace)

    @classmethod
    def _wait_job_pod_ready(cls, namespace):
        """等 Job 的 pod Ready；pod 还没创建时 kubectl wait 会立即报错，需要重试。"""
        deadline = time.time() + READY_TIMEOUT
        last_error = "job pod not created"
        while time.time() < deadline:
            code, out, _ = cls.shell.run(
                "kubectl -n %s wait --for=condition=Ready pod -l job-name=%s --timeout=60s" % (namespace, JOB_NAME),
                timeout=90,
                check=False,
            )
            if code == 0:
                return
            last_error = out
            time.sleep(5)
        cls.shell.run("kubectl -n %s get pods -o wide" % namespace, check=False)
        raise AssertionError("same-name job pod not ready in ns %s: %s" % (namespace, last_error[-1000:]))

    @classmethod
    def _wait_relcache_indexed(cls):
        """等关系缓存收录两个同名 Job 的 pod（pod 变更后立即同步快照 ConfigMap）。"""
        expected = {(NAMESPACE_A, JOB_NAME), (NAMESPACE_B, JOB_NAME)}
        deadline = time.time() + READY_TIMEOUT
        while time.time() < deadline:
            if expected <= cls._indexed_jobs():
                return
            time.sleep(5)
        raise AssertionError("relcache did not index both same-name jobs within %ss" % READY_TIMEOUT)

    @classmethod
    def _indexed_jobs(cls):
        code, out, _ = cls.shell.run("kubectl -n %s get cm %s -o json" % (CLUSTER_SYSTEM_NS, RELCACHE_CM), check=False)
        if code != 0:
            return set()
        try:
            snapshot = (json.loads(out).get("data") or {}).get("snapshot") or "{}"
            pods = json.loads(snapshot).get("pods") or []
        except ValueError:
            return set()
        return {(pod.get("namespace"), pod.get("owner_name")) for pod in pods}

    def _concurrent_diagnose(self):
        script = DIAG_SCRIPT % {"job": JOB_NAME, "ns_a": NAMESPACE_A, "ns_b": NAMESPACE_B}
        command = "kubectl exec -i -n %s deploy/agent-core -- python - <<'PY'\n%s\nPY" % (NAMESPACE, script)
        code, out, _ = self.shell.run(command, timeout=DIAG_TIMEOUT, check=False)
        if "DIAG_RESULTS_BEGIN" not in out or "DIAG_RESULTS_END" not in out:
            self.fail("concurrent diagnose produced no result (rc=%s): %s" % (code, out[-2000:]))
        payload = out[out.index("DIAG_RESULTS_BEGIN") + len("DIAG_RESULTS_BEGIN") : out.index("DIAG_RESULTS_END")]
        return json.loads(payload.strip())

    @classmethod
    def _cleanup(cls):
        """删除测试 namespace，恢复任务 CR 配置并重启 agent-core 使配置复原。"""
        try:
            for namespace in (NAMESPACE_A, NAMESPACE_B):
                cls.shell.run("kubectl delete ns %s --ignore-not-found --wait=false" % namespace, check=False)
            if cls.task_crds_backup is not None:
                patch = shlex.quote(json.dumps({"data": {"task_crds.yaml": cls.task_crds_backup}}))
                cls.shell.run(
                    "kubectl -n %s patch cm %s --type merge -p %s" % (CLUSTER_SYSTEM_NS, TASK_CRDS_CM, patch),
                    check=False,
                )
                cls._restart_agent_core()
        except Exception:  # noqa: BLE001  # 清理失败不能覆盖用例本身的异常
            LOGGER.exception("cleanup namespace isolation test failed")
