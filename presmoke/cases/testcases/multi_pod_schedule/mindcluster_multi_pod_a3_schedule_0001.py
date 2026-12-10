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
import unittest
import os

from presmoke.tools.kwok.simulator import ClusterSimulator
from presmoke.tools.cluster_client import K8sDistributedManage
from presmoke.tools.training_tools import CaseRoutines
from presmoke.tools.kubernetes_tools import K8sTool
from presmoke.tools.node_client import K8sNode
from presmoke.tools.job_tools import JobHelper
from presmoke.set_env import BASE_DIR


class MindclusterMultiPoda3Schedule0001(unittest.TestCase):
    base_dir = BASE_DIR
    resource_dir = os.path.join(base_dir, "multi_pod_schedule/resources_0001/")
    job_yaml = resource_dir + "job_llama-2x16.yaml"
    job_name = ["default-test-2x16"]
    k8s_manager = K8sDistributedManage()
    logger = k8s_manager.logger
    master_pod_name = job_name[0] + "-master-0"
    worker_pod_name = job_name[0] + "-worker-0"

    @classmethod
    def setUpClass(cls):
        ClusterSimulator.create_kwok_cluster_a3(
            cls, container_name="a3_container", node_name="910csuperpod", super_pod_num=1, super_pod_size=3
        )
        K8sTool.modify_volcano_yaml(cls, super_pod_size=3)

    def setUp(self) -> None:
        self.test_method_name = self._testMethodName
        self.logger.info("test method: %s", self.test_method_name)

    def test_mindcluster_a3_pod_reschedule_000(self):
        self.assertIs(ClusterSimulator.get_ready_kwok_node_count(self), 3, "kwok nodes are not ready")

    def test_mindcluster_a3_pod_reschedule_001(self):
        K8sNode.set_accelerator_type_a3(
            self, node_name="910csuperpod", node_num=3, accelerator_type="module-a3-16-super-pod"
        )
        self.assertIs(
            ClusterSimulator.get_kwok_nodes_with_accelerator_type(self, "module-a3-16-super-pod"),
            3,
            "kwok nodes with a3 accelerator type are not ready",
        )

    def test_mindcluster_a3_pod_reschedule_002(self):
        K8sTool.apply_mindcluster_v2(self)
        self.assertTrue(CaseRoutines.check_mind_cluster(self), "mind cluster is not ready")

    def test_mindcluster_a3_pod_reschedule_003(self):
        self.k8s_manager.exec_command("kubectl apply -f %s" % self.job_yaml)
        self.assertTrue(K8sTool.check_pod_status(self, self.master_pod_name, timeout=60), "master pod is not ready")
        self.assertTrue(K8sTool.check_pod_status(self, self.worker_pod_name, timeout=60), "worker pod is not ready")

    def test_mindcluster_a3_pod_reschedule_004(self):
        nodes = JobHelper.get_pod_node_mapping(self, self.job_name[0])
        self.assertEqual(len(nodes), 2)

    def test_mindcluster_a3_pod_reschedule_005(self):
        K8sTool.insert_software_fault(self, ns="default", pod_name=self.worker_pod_name)
        self.assertTrue(
            K8sTool.check_pod_status(self, self.worker_pod_name, status=["Error", "Pending"]), "worker pod is not error"
        )

    def test_mindcluster_a3_pod_reschedule_006(self):
        self.assertTrue(K8sTool.check_pod_status(self, self.job_name[0], timeout=60), "worker pod is not running")

    def test_mindcluster_a3_pod_reschedule_007(self):
        ret = JobHelper.check_pod_label_exist(self, self.worker_pod_name, "software-fault")
        self.assertFalse(ret, "worker pod is not rebuild")

    def test_mindcluster_a3_pod_reschedule_008(self):
        self.k8s_manager.exec_command("kubectl delete -f %s" % self.job_yaml)
        self.assertTrue(K8sTool.check_pod_deleted(self, self.job_name[0]), "job are still running")

    @classmethod
    def tearDownClass(cls):
        ClusterSimulator.stop_kwok_cluster(cls, "a3_container")
        cls.k8s_manager.exec_command("kubectl delete -f %s" % cls.job_yaml)
        K8sTool.reset_volcano_yaml(cls)
