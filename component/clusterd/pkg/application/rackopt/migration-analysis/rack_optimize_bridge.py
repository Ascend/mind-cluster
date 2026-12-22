#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026 Huawei Technologies Co., Ltd
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================

"""ClusterD super-pod fragmentation Python bridge script.

Responsibilities:
1. Read the super-pod rack/virtual-rack input JSON aggregated by ClusterD from stdin (clusterd terms);
2. Build existing analysis framework objects (SuperPod/Chassis/Server/NPU/fragment);
3. Call ResourceOptimizer.optimizer_resources to get the migration plan;
4. Convert plan field names from the framework's snake_case/chassis/fragment terms to clusterd's
   camelCase/rack terms and print the JSON to stdout.

The existing analysis framework is composed of independent top-level modules: superpod, chassis,
server, npu, fragment and resource_optimizer, which must already be on sys.path.
"""

import json
import sys

from superpod import SuperPod
from chassis import Chassis
from server import Server
from npu import NPU
from fragment import fragment
from resource_optimizer import ResourceOptimizer

# framework output field names (snake_case + chassis/fragment terms) -> clusterd field names (camelCase + rack terms)
_OUTPUT_FIELD_MAP = {
    "task_id": "jobId",
    "fragment_id": "virtualRackId",
    "size": "size",
    "source_chassis": "sourceRack",
    "original_server_indexes": "originalServerIndexes",
    "original_npu_indexes": "originalNpuIndexes",
    "target_chassis": "targetRack",
    "new_server_indexes": "newServerIndexes",
    "new_npu_mapping": "newNpuMapping",
    "new_npu_indexes": "newNpuIndexes",
}

# framework emits chassis ids as int, but clusterd rack ids are strings; convert these fields back.
_STRING_FIELDS = {"sourceRack", "targetRack"}


def _to_int(value, default=0):
    """Convert external input to int safely, returning a default value on failure."""
    try:
        return int(value)
    except (TypeError, ValueError):
        return default


def _build_superpod(data):
    """Build the framework SuperPod and return (SuperPod, {(rack_id, server_id): Server})."""
    superpod_id = _to_int(data.get("superPodId"))
    sp = SuperPod(superpod_id=superpod_id)
    server_by_key = {}

    for rack in data.get("rackList", []):
        chassis_id = _to_int(rack.get("rackId"))
        servers = []
        for server_data in rack.get("serverList", []):
            server_id = server_data.get("serverId")
            npu_list = [
                NPU(
                    npu_id=npu.get("npuId"),
                    group_id=npu.get("groupId"),
                    healthy=npu.get("healthy"),
                    allocated=npu.get("allocated"),
                )
                for npu in server_data.get("npuList", [])
            ]
            server = Server(
                server_id=server_id,
                npu_list=npu_list,
                healthy=server_data.get("healthy"),
            )
            servers.append(server)
            server_by_key[(chassis_id, server_id)] = server
        sp.add_chassis(Chassis(chassis_id=chassis_id, server_list=servers))

    return sp, server_by_key


def _build_fragments(data, server_by_key):
    """Build framework fragments; each fragment reuses Server objects from the SuperPod as original_servers."""
    fragments = []
    for job in data.get("jobList", []):
        job_id = job.get("jobId")
        for vrack in job.get("virtualRackList", []):
            original_chassis_id = _to_int(vrack.get("originalRackId"))
            original_servers = []
            for ref in vrack.get("originalServers", []):
                server = server_by_key.get((original_chassis_id, ref.get("serverId")))
                if server is not None:
                    original_servers.append(server)
            fragments.append(
                fragment(
                    fragment_id=_to_int(vrack.get("virtualRackId")),
                    task_id=job_id,
                    size=_to_int(vrack.get("size")),
                    original_chassis_id=original_chassis_id,
                    original_servers=original_servers,
                    original_npu_mapping={
                        int(key): list(value) for key, value in vrack.get("originalNpuMapping", {}).items()
                    },
                )
            )
    return fragments


def _convert_plan(plan):
    """Convert one migration plan's field names from framework terms to clusterd terms."""
    converted = {}
    for key, value in plan.items():
        target_key = _OUTPUT_FIELD_MAP.get(key, key)
        if target_key in _STRING_FIELDS and value is not None:
            value = str(value)
        converted[target_key] = value
    return converted


def main():
    """Read stdin JSON, invoke the optimizer and print the migration plan JSON in camelCase/rack terms."""
    data = json.load(sys.stdin)
    sp, server_by_key = _build_superpod(data)
    fragments = _build_fragments(data, server_by_key)

    result = ResourceOptimizer(sp).optimize_resources(fragments)
    migration_plan = [_convert_plan(plan) for plan in result.get("migration_plan", [])]
    print(json.dumps({"migrationPlan": migration_plan}))


if __name__ == "__main__":
    main()
