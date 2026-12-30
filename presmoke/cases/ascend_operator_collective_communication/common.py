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
"""Shared Kubernetes helpers for ascend-operator pre-smoke cases."""

NAMESPACE = "default"
CONTAINER_NAME = "ascend"
JOB_NAME_LABEL = "job-name"
REPLICA_TYPE_LABEL = "training.kubeflow.org/replica-type"
SERVICE_PORT_NAME = "ascendjob-port"
POD_READY_TIMEOUT = 300
SERVICE_READY_TIMEOUT = 60
CLEANUP_TIMEOUT = 60
POLL_INTERVAL = 5


def has_ready_condition(status):
    conditions = (status or {}).get("conditions") or []
    return any(item.get("type") == "Ready" and item.get("status") == "True" for item in conditions)


def is_eligible_node(node, devices_per_pod, resource_name="huawei.com/Ascend910"):
    metadata = node.get("metadata") or {}
    labels = metadata.get("labels") or {}
    annotations = metadata.get("annotations") or {}
    if labels.get("type") == "kwok" or annotations.get("kwok.x-k8s.io/node") == "fake":
        return False
    if (node.get("spec") or {}).get("unschedulable"):
        return False
    if not has_ready_condition(node.get("status")):
        return False
    allocatable = (node.get("status") or {}).get("allocatable") or {}
    try:
        return int(allocatable.get(resource_name, 0)) >= devices_per_pod
    except (TypeError, ValueError):
        return False


def pod_is_ready(pod):
    status = pod.get("status") or {}
    return status.get("phase") == "Running" and has_ready_condition(status)


def pod_role(pod):
    labels = (pod.get("metadata") or {}).get("labels") or {}
    return labels.get(REPLICA_TYPE_LABEL)


def get_container(pod, name):
    for container in (pod.get("spec") or {}).get("containers") or []:
        if container.get("name") == name:
            return container
    return None
