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
import json
import logging
import tempfile
import time
from pathlib import Path
from typing import Dict
from uuid import uuid4

logger = logging.getLogger(__name__)


def create_resource(client, namespace, yaml_path, name=None) -> str:
    """Replace ${NAME} with a shared or generated name and return the created resource's name."""
    template = Path(yaml_path)
    name = name or f'presmoke-{uuid4().hex[:8]}'
    content = template.read_text(encoding='utf-8').replace('${NAME}', name)
    with tempfile.TemporaryDirectory() as directory:
        manifest = Path(directory) / template.name
        manifest.write_text(content, encoding='utf-8')
        return client.run_checked(
            ['kubectl', 'create', '-n', namespace, '-f', manifest, '-o', 'jsonpath={.metadata.name}'], timeout=15
        )


def delete_resource(client, namespace, resource_type, name):
    """Delete a resource and wait for its dependents to be removed."""
    options = ['--cascade=foreground', '--ignore-not-found', '--timeout=30s']
    client.run_checked(['kubectl', 'delete', resource_type, name, '-n', namespace, *options], timeout=35)


def get_npu_devices(pod) -> set[str]:
    """Return the distinct NPU names recorded for this Pod."""
    allocated = pod['metadata'].get('annotations', {}).get('huawei.com/AscendReal', '')
    return {name.strip() for name in allocated.split(',') if name.strip()}


def _npu_pod_ready(pod):
    if pod['metadata'].get('deletionTimestamp') or not get_npu_devices(pod):
        return False
    conditions = pod.get('status', {}).get('conditions') or []
    return any(c['type'] == 'Ready' and c['status'] == 'True' for c in conditions)


def wait_for_npu_pods(client, namespace, selector, count=1, timeout=60) -> list[dict]:
    """Wait for all selected Pods to be Ready with NPU allocations in the same query."""
    query = ['kubectl', 'get', 'pods', '-n', namespace, '-l', selector]
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        pods = json.loads(client.run_checked([*query, '-o', 'json'], timeout=5))['items']
        if len(pods) == count and all(_npu_pod_ready(pod) for pod in pods):
            return pods
        time.sleep(2)

    status = client.run_checked(query, timeout=5) or 'No Pods found'
    raise AssertionError(
        f'{namespace}/{selector}: expected {count} Ready Pod(s) with assigned NPUs within {timeout}s\n{status}'
    )


def wait_for_ascend_job_pod(client, namespace, job_name, timeout=60) -> dict:
    """Wait for one AscendJob Pod to be Ready with assigned NPUs."""
    selector = f'training.kubeflow.org/job-name={job_name}'
    return wait_for_npu_pods(client, namespace, selector, timeout=timeout)[0]


class JobHelper:
    @staticmethod
    def get_pod_node_mapping(case, job_name) -> Dict:
        logger.info("Getting mapping relationship between pod name and node name")
        mapping = {}
        cmd = f"kubectl get pods -n default -l job-name={job_name} -o=jsonpath='{{range .items[*]}}{{.metadata.name}} {{.spec.nodeName}}{{\"\\n\"}}{{end}}'  "
        res = case.k8s_manager.master.exec_command(cmd)
        for line in res.splitlines():
            if line.strip():
                parts = line.strip().split()
                if len(parts) == 2:
                    pod_name, node_name = parts
                    mapping[pod_name] = node_name
        return mapping

    @staticmethod
    def check_pod_label_exist(case, pod_name, label_name, ns="default") -> bool:
        cmd = "kubectl get pod -n {} {} --show-labels | grep -o \"{}\"".format(ns, pod_name, label_name)
        res = case.k8s_manager.master.exec_command(cmd)
        if label_name in res:
            return True
        return False

    @staticmethod
    def get_server_count_from_ranktable(case, ranktable_path):
        """
        Get server_count from hccl.json and return as integer
        """
        cmd = f"cat {ranktable_path}"
        res = case.k8s_manager.master.exec_command(cmd)

        if not res:
            print("Error: Unable to get file content or content is empty")
            return 0

        try:
            data = json.loads(res)
            server_count = int(data.get("server_count", 0))
            return server_count

        except json.JSONDecodeError as e:
            print(f"Error: JSON parsing failed - {e}")
            return 0
        except (ValueError, TypeError) as e:
            print(f"Error: server_count format conversion failed - {e}")
            return 0
