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

from presmoke.set_env import BASE_DIR
from presmoke.tools.training_tools import CaseRoutines
from presmoke.tools.kwok.simulator import ClusterSimulator
from presmoke.tools.cluster_client import K8sDistributedManage
from presmoke.tools.kubernetes_tools import K8sTool
from presmoke.tools.node_client import K8sNode

NODE_NUM = 8
NODE_NAME = "910ax8"
MODULE_910B_8 = "module-910b-8"


class MindclusterAscend800ta2MutliNodeSchedule0004(unittest.TestCase):
    resource_dir = BASE_DIR + "multi_node_schedule/resources_0001/"
    statefulset_yaml_path = resource_dir + "statefulset_multi_node-8x8.yaml"
    statefulset_name = "default-test-statefulset-8pod-8npu"
    k8s_manager = K8sDistributedManage()
    logger = k8s_manager.logger

    @classmethod
    def setUpClass(cls):
        cls.k8s_manager.exec_command("kubectl delete -f %s" % cls.statefulset_yaml_path)
        ClusterSimulator.create_kwok_cluster(
            cls, container_name="a2_container", node_name=NODE_NAME, node_num=NODE_NUM + 2
        )

    def setUp(self) -> None:
        self.test_method_name = self._testMethodName
        self.logger.info("test method: %s", self.test_method_name)

    def test_multinode_schedule_statefulset_000(self):
        self.assertIs(ClusterSimulator.get_ready_kwok_node_count(self), NODE_NUM + 2, "kwok nodes are not ready")

    def test_multinode_schedule_statefulset_001(self):
        K8sTool.apply_mindcluster(self)
        self.assertTrue(CaseRoutines.check_mind_cluster(self), "mindcluster is not ready")

    def test_multinode_schedule_statefulset_002(self):
        K8sNode.set_accelerator_type(self, node_name=NODE_NAME, node_num=NODE_NUM + 2, accelerator_type=MODULE_910B_8)
        self.assertIs(
            ClusterSimulator.get_kwok_nodes_with_accelerator_type(self),
            NODE_NUM + 2,
            "kwok nodes with accelerator type are not ready",
        )

    def test_multinode_schedule_statefulset_003(self):
        K8sTool.cordon_all_nodes(self)
        self.k8s_manager.exec_command("kubectl delete -f %s" % self.statefulset_yaml_path)
        self.k8s_manager.exec_command("kubectl apply -f %s" % self.statefulset_yaml_path)
        self.assertTrue(K8sTool.check_pod_status(self, self.statefulset_name), "pod is not running")

    def test_multinode_schedule_statefulset_004(self):
        self.assertTrue(K8sTool.check_pod_status(self, self.statefulset_name), "pod is not running")
        ClusterSimulator.inject_kwok_software_fault(self, namespace="default", pod_name=self.statefulset_name + "-0")
        self.assertTrue(K8sTool.check_pod_status(self, self.statefulset_name, timeout=120), "pod is not running")

    def test_multinode_schedule_statefulset_005(self):
        self.k8s_manager.exec_command("kubectl delete -f %s" % self.statefulset_yaml_path)
        ret = self.k8s_manager.exec_command(f"kubectl get pod {self.statefulset_name}")
        self.assertTrue(len(ret) == 0, "job delete fail")

    def test_multinode_schedule_statefulset_006(self):
        ClusterSimulator.stop_kwok_cluster(self, "a2_container")
        self.assertIs(ClusterSimulator.get_ready_kwok_node_count(self), 0)

    @classmethod
    def tearDownClass(cls):
        cls.k8s_manager.exec_command("kubectl delete -f %s" % cls.statefulset_yaml_path)
        ClusterSimulator.stop_kwok_cluster(cls, "a2_container")
        K8sTool.uncordon_all_nodes(cls)
