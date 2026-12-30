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
"""Shared Kubernetes flow for launch-environment pre-smoke cases."""

import json
import logging
import shlex
import time

from presmoke.cases.ascend_operator_collective_communication.common import (
    CLEANUP_TIMEOUT,
    CONTAINER_NAME,
    JOB_NAME_LABEL,
    NAMESPACE,
    POD_READY_TIMEOUT,
    POLL_INTERVAL,
    REPLICA_TYPE_LABEL,
    SERVICE_PORT_NAME,
    SERVICE_READY_TIMEOUT,
    get_container,
    is_eligible_node,
    pod_is_ready,
    pod_role,
)

LOGGER = logging.getLogger(__name__)


class LaunchEnvironmentCaseMixin:
    """Common node, pod, service, environment, and cleanup helpers."""

    JOB_NAME = ""
    JOB_YAML = None
    NPU_RESOURCE = "huawei.com/Ascend910"
    EXPECTED_POD_COUNT = 2
    EXPECTED_NODE_COUNT = 2
    EXPECTED_DEVICES_PER_POD = 8
    EXPECTED_ROLE_COUNTS = {}

    def _assert_ready_nodes(self, client):
        output = client.run_checked("kubectl get nodes -o json", timeout=30)
        nodes = json.loads(output).get("items", [])
        eligible = [
            node.get("metadata", {}).get("name")
            for node in nodes
            if is_eligible_node(node, self.EXPECTED_DEVICES_PER_POD, self.NPU_RESOURCE)
        ]
        self.assertGreaterEqual(
            len(eligible),
            self.EXPECTED_NODE_COUNT,
            f"Need at least {self.EXPECTED_NODE_COUNT} Ready non-kwok nodes with "
            f"{self.EXPECTED_DEVICES_PER_POD} {self.NPU_RESOURCE} resources; found {eligible}",
        )
        LOGGER.info("eligible nodes for %s: %s", self.JOB_NAME, eligible)

    def _get_job_pods(self, client):
        output = client.run_checked(
            f"kubectl get pods -n {shlex.quote(NAMESPACE)} "
            f"-l {shlex.quote(JOB_NAME_LABEL + '=' + self.JOB_NAME)} -o json",
            timeout=30,
        )
        return json.loads(output).get("items", [])

    def _wait_for_pods(self, client):
        deadline = time.monotonic() + POD_READY_TIMEOUT
        last_state = "no job pods"
        latest_pods = []
        while time.monotonic() < deadline:
            pods = self._get_job_pods(client)
            latest_pods = pods
            roles = [pod_role(pod) for pod in pods]
            if len(pods) != self.EXPECTED_POD_COUNT:
                last_state = f"found {len(pods)} pods, expected {self.EXPECTED_POD_COUNT}"
            elif any(roles.count(role) != count for role, count in self.EXPECTED_ROLE_COUNTS.items()):
                last_state = f"unexpected pod roles: {roles}"
            elif not all(pod_is_ready(pod) for pod in pods):
                last_state = "not all job pods are Ready"
            else:
                return pods
            time.sleep(POLL_INTERVAL)

        self._dump_diagnostics(client, last_state, latest_pods)
        self.fail(f"Job {self.JOB_NAME} did not get the expected ready pods within {POD_READY_TIMEOUT}s: {last_state}")
        return []

    def _group_pods_by_role(self, pods):
        self.assertEqual(self.EXPECTED_POD_COUNT, len(pods))
        pods_by_role = {}
        for pod in pods:
            role = pod_role(pod)
            self.assertIn(role, self.EXPECTED_ROLE_COUNTS, f"unexpected pod role: {role}")
            pods_by_role.setdefault(role, []).append(pod)
        for role, count in self.EXPECTED_ROLE_COUNTS.items():
            self.assertEqual(count, len(pods_by_role.get(role, [])), f"unexpected {role} pod count")
        node_names = {(pod.get("spec") or {}).get("nodeName") for pod in pods}
        self.assertNotIn(None, node_names, "all job pods must be scheduled to a node")
        LOGGER.info(
            "%s job pods: %s",
            self.__class__.__name__,
            {
                role: [
                    {
                        "pod": pod["metadata"]["name"],
                        "node": (pod.get("spec") or {}).get("nodeName"),
                    }
                    for pod in role_pods
                ]
                for role, role_pods in pods_by_role.items()
            },
        )
        return pods_by_role

    def _assert_device_requests(self, pods, roles=None):
        selected_roles = set(roles) if roles is not None else None
        for pod in pods:
            role = pod_role(pod)
            if selected_roles is not None and role not in selected_roles:
                continue
            container = get_container(pod, CONTAINER_NAME)
            self.assertIsNotNone(
                container,
                f"pod {pod['metadata']['name']} has no {CONTAINER_NAME} container",
            )
            resources = container.get("resources") or {}
            for resource_type in ("requests", "limits"):
                value = (resources.get(resource_type) or {}).get(self.NPU_RESOURCE)
                self.assertEqual(
                    str(self.EXPECTED_DEVICES_PER_POD),
                    str(value),
                    f"{role} pod {pod['metadata']['name']} {resource_type} {self.NPU_RESOURCE}={value}",
                )

    def _wait_for_service(self, client, role):
        selector = shlex.quote(f"{JOB_NAME_LABEL}={self.JOB_NAME}")
        deadline = time.monotonic() + SERVICE_READY_TIMEOUT
        last_state = f"{role} service not found"
        while time.monotonic() < deadline:
            output = client.run_checked(
                f"kubectl get services -n {shlex.quote(NAMESPACE)} -l {selector} -o json",
                timeout=30,
            )
            services = json.loads(output).get("items", [])
            matched = [
                service
                for service in services
                if ((service.get("metadata") or {}).get("labels") or {}).get(REPLICA_TYPE_LABEL) == role
            ]
            if len(matched) == 1:
                return matched[0]
            last_state = f"found {len(matched)} {role} service(s)"
            time.sleep(POLL_INTERVAL)

        self._dump_diagnostics(client, last_state)
        self.fail(f"{role} service for job {self.JOB_NAME} was not found within {SERVICE_READY_TIMEOUT}s: {last_state}")
        return None

    def _assert_service_selects_pod(self, service, pod, role):
        selector = (service.get("spec") or {}).get("selector") or {}
        self.assertTrue(
            selector,
            f"{role} service {service.get('metadata', {}).get('name')} has no selector",
        )
        self.assertEqual(
            role,
            selector.get(REPLICA_TYPE_LABEL),
            f"{role} service must select {role} pod",
        )
        pod_labels = (pod.get("metadata") or {}).get("labels") or {}
        for key, value in selector.items():
            self.assertEqual(
                value,
                pod_labels.get(key),
                f"{role} service selector {key}={value} does not match {role} pod labels",
            )

    def _get_service_address(self, service, expected_port=None):
        spec = service.get("spec") or {}
        cluster_ip = spec.get("clusterIP")
        self.assertTrue(cluster_ip and cluster_ip != "None", "service has no ClusterIP")
        ports = [port for port in spec.get("ports") or [] if port.get("name") == SERVICE_PORT_NAME]
        self.assertEqual(
            1,
            len(ports),
            f"service must expose exactly one {SERVICE_PORT_NAME} port, got {ports}",
        )
        port = str(ports[0].get("port"))
        if expected_port is not None:
            self.assertEqual(
                str(expected_port),
                port,
                f"unexpected service port, expected {expected_port}, got {port}",
            )
        return cluster_ip, port

    def _read_container_env(self, client, pod):
        pod_name = pod["metadata"]["name"]
        command = (
            f"kubectl exec -n {shlex.quote(NAMESPACE)} {shlex.quote(pod_name)} -c {shlex.quote(CONTAINER_NAME)} -- env"
        )
        result = client.execute_command(command, timeout=30)
        if result["rc"] != 0:
            detail = result["stderr"] or result["stdout"] or f"rc={result['rc']}"
            self._dump_diagnostics(client, f"failed to read env from {pod_name}", [pod])
            self.fail(f"failed to read environment from {pod_name}: {detail}")
        environment = {}
        for line in result["stdout"].splitlines():
            if "=" in line:
                name, value = line.split("=", 1)
                environment[name] = value
        return environment

    def _cleanup_case_resources(self, client):
        result = client.execute_command(
            f"kubectl delete ascendjob {shlex.quote(self.JOB_NAME)} -n {shlex.quote(NAMESPACE)} --ignore-not-found",
            timeout=60,
        )
        if result["rc"] != 0:
            LOGGER.warning(
                "Failed to delete old job %s: %s",
                self.JOB_NAME,
                result["stderr"] or result["stdout"],
            )
        self._wait_for_job_pods_gone(client)
        result = client.execute_command(
            f"kubectl delete service -n {shlex.quote(NAMESPACE)} "
            f"-l {shlex.quote(JOB_NAME_LABEL + '=' + self.JOB_NAME)} --ignore-not-found",
            timeout=60,
        )
        if result["rc"] != 0:
            LOGGER.warning(
                "Failed to delete old service for job %s: %s",
                self.JOB_NAME,
                result["stderr"] or result["stdout"],
            )

    def _wait_for_job_pods_gone(self, client):
        deadline = time.monotonic() + CLEANUP_TIMEOUT
        while time.monotonic() < deadline:
            pods = self._get_job_pods(client)
            if not pods:
                return
            time.sleep(2)
        LOGGER.warning("Pods for job %s still exist after cleanup timeout", self.JOB_NAME)

    def _dump_diagnostics(self, client, reason, pods=None):
        LOGGER.error("%s diagnostics: %s", self.__class__.__name__, reason)
        commands = [
            f"kubectl get pods -n {shlex.quote(NAMESPACE)} "
            f"-l {shlex.quote(JOB_NAME_LABEL + '=' + self.JOB_NAME)} -o wide",
        ]
        for pod in pods or ():
            commands.append(f"kubectl describe pod {shlex.quote(pod['metadata']['name'])} -n {shlex.quote(NAMESPACE)}")
        commands.extend(
            [
                f"kubectl get ascendjob {shlex.quote(self.JOB_NAME)} -n {shlex.quote(NAMESPACE)} -o yaml",
                f"kubectl get podgroups -n {shlex.quote(NAMESPACE)} -o yaml",
                f"kubectl get services -n {shlex.quote(NAMESPACE)} "
                f"-l {shlex.quote(JOB_NAME_LABEL + '=' + self.JOB_NAME)} -o yaml",
                "kubectl logs -n mindx-dl deploy/ascend-operator-manager --tail=100",
            ]
        )
        for command in commands:
            result = client.execute_command(command, timeout=30)
            output = result["stdout"] or result["stderr"] or ""
            LOGGER.error("%s\n%s", command, output[-4000:])
