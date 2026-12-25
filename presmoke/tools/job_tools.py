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
from typing import Dict

logger = logging.getLogger(__name__)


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
