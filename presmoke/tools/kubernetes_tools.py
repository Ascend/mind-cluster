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
import logging
import time

from presmoke.set_env import MIND_CLUSTER_YAML_DIR

logger = logging.getLogger(__name__)


class K8sTool:
    @staticmethod
    def check_pods_status(case, names, status="Running", timeout=40):
        for name in names:
            assert K8sTool.check_pod_status(case, name, status, timeout), "pod %s not all %s" % (name, status)

        return True

    @staticmethod
    def check_pod_status(case, pod_name, status=None, timeout=40):
        if status is None:
            status = ["Running"]
        elif isinstance(status, str):
            status = [status]
        is_all_status = False
        status_cmd = "kubectl get pods -A | grep %s | awk '{print $4}'" % pod_name
        cur_time = time.time()
        while time.time() - cur_time < timeout:
            ret = case.k8s_manager.exec_command(status_cmd)
            logger.info("%s--pod_status: %s", pod_name, ret)
            if not ret or not ret.strip():
                logger.info("Warning: No pods found for %s", pod_name)
                time.sleep(5)
                continue
            for pod_status in ret.splitlines():
                if pod_status not in status:
                    time.sleep(5)
                    break
            else:
                is_all_status = True
                break
        return is_all_status

    @staticmethod
    def check_all_pods_status(case, pod_names=None, status=None, timeout=30):
        if not pod_names:
            logger.error("error: pod_names should not be nil!")
            return False
        elif isinstance(pod_names, str):
            pod_names = [pod_names]

        if status is None:
            status = ["Running"]
        elif isinstance(status, str):
            status = [status]

        logger.info(
            "start check pod status | target pod: %s | expected status: %s | timeout: %ss", pod_names, status, timeout
        )

        pod_commands = {}
        for pod in pod_names:
            cmd = f"kubectl get pods -A | grep -w {pod} | awk '{{print $4}}'"
            pod_commands[pod] = cmd

        start_time = time.time()
        while time.time() - start_time < timeout:
            all_pods_ok = True
            for pod_name, cmd in pod_commands.items():
                try:
                    ret = case.k8s_manager.exec_command(cmd)
                    ret = ret.strip()
                    logger.info("[%s] current status: %s", pod_name, ret if ret else "not found")
                    if not ret:
                        logger.warning("[%s] not found pod, wait...", pod_name)
                        all_pods_ok = False
                        break

                    if ret not in status:
                        logger.warning(
                            "[%s] status not expected, current status: %s, expected status: %s", pod_name, ret, status
                        )
                        all_pods_ok = False
                        break

                except Exception as e:
                    logger.error("[%s] exec failed: %s", pod_name, str(e))
                    all_pods_ok = False
                    break

            if all_pods_ok:
                cost_time = round(time.time() - start_time, 2)
                logger.info("all Pods have reached the desired state! Time taken: %ss", cost_time)
                return True

        logger.error("Check timed out! Not all Pods reached the desired state within %ss: %s", timeout, status)
        return False

    @staticmethod
    def check_pg_info(case, pod_group_name, info, timeout=30):
        cur_time = time.time()
        while time.time() - cur_time < timeout:
            infos = case.k8s_manager.exec_command("kubectl describe pg %s | grep %s " % (pod_group_name, info))
            if infos and info in infos:
                case.logger.info("pg %s info is %s" % (pod_group_name, infos))
                return
            time.sleep(5)
        raise RuntimeError("pg not exist")

    @staticmethod
    def check_acjob_status(case, pod_name, status='Pending', timeout=30):
        cur_time = time.time()
        namespace = case.k8s_manager.exec_command("kubectl get acjob -A| grep %s |awk '{print $1}'" % (pod_name))
        while time.time() - cur_time < timeout:
            state = case.k8s_manager.exec_command(
                "kubectl get acjob -n %s %s |awk '{print $1}'" % (namespace, pod_name)
            )
            if status in state:
                return True
            time.sleep(5)
        raise RuntimeError("the status of acjob is not %s" % status)

    @staticmethod
    def check_device_info_cm_fault_code(case, device_name, timeout=30):
        cur_time = time.time()
        while time.time() - cur_time < timeout:
            device_info_cm = case.k8s_manager.exec_command(
                "kubectl get acjob -A| grep %s |awk '{print $1}'" % (device_name)
            )
            if device_info_cm and "fault_code" in device_info_cm:
                case.logger.info("fault inject success!")
                return device_info_cm
            else:
                time.sleep(5)
        return False

    @staticmethod
    def check_pod_env(case, job_name):
        operator_env = case.k8s_manager.exec_command(
            "kubectl get pod %s -o jsonpath='{{.spec.containers[0].env}} && ll'"
        )
        for item in ("LOCAL_RANK", "MASTER_ADDR", "WORLD_SIZE", "LOCAL_WORLD_SIZE", "MASTER_PORT"):
            assert operator_env.find(item) != -1, case.logger.error("ascend-operator inject env failed")

    @staticmethod
    def check_pod_deleted(case, job_name, timeout=30):
        cur_time = time.time()
        while time.time() - cur_time < timeout:
            job_info = case.k8s_manager.exec_command("kubectl get pod -A| grep %s" % job_name)
            if job_name not in job_info:
                return True
            else:
                time.sleep(5)
        return False

    @staticmethod
    def check_all_device_available(case, work_num=16):
        for idx in range(1, 1 + work_num):
            device_name = "work%s" % idx
            device_info_configmap = case.k8s_manager.exec_command(
                "kubectl get cm -n kube-system mindx-dl-deviceinfo-%s -o json" % device_name
            )
            if device_info_configmap and "fault_code" in device_info_configmap:
                case.logger.error("fault at work %s not recovered" % device_name)
                return False
            else:
                case.logger.info("fault all recovered")
                return True

    @staticmethod
    def all_worker_execute_func(case, func, *args, **kwargs):
        workers = case.k8s_manager.exec_command("kubectl get nodes | grep work | awk '{print$1}'")
        try:
            for worker in range(workers):
                func(case, worker, *args, **kwargs)
        except Exception:
            return False
        else:
            return True

    @staticmethod
    def apply_yaml_by_file(case, yaml_path):
        return case.k8s_manager.exec_command("kubectl apply -f %s" % yaml_path)

    @staticmethod
    def delete_yaml_by_file(case, yaml_path):
        return case.k8s_manager.exec_command("kubectl delete -f %s" % yaml_path)

    @staticmethod
    def find_volcano_yaml(case):
        yaml = case.k8s_manager.master.exec_command(f'find {MIND_CLUSTER_YAML_DIR} -name "volcano-*.yaml"')
        if not yaml:
            raise RuntimeError("volcano component yaml not found!")
        return yaml

    @staticmethod
    def modify_volcano_yaml(case, super_pod_size="512", useClusterInfoManager="false"):
        logger.info("Modifying volcano yaml configuration")
        volcano_yaml_path = K8sTool.find_volcano_yaml(case)
        if super_pod_size is not None:
            case.k8s_manager.master.exec_command(
                f"sed -i 's/\"super-pod-size\": \"[0-9]\\+\"/\"super-pod-size\": \"{super_pod_size}\"/g'"
                f" \"{volcano_yaml_path}\""
            )
        if useClusterInfoManager is not None:
            case.k8s_manager.master.exec_command(
                f"sed -i 's/\"useClusterInfoManager\":\"\\(false\\|true\\)\"/\"useClusterInfoManager\":\"{useClusterInfoManager}\"/g'"
                f" \"{volcano_yaml_path}\""
            )
        K8sTool.restart_volcano(case.k8s_manager)

    @staticmethod
    def reset_volcano_yaml(case):
        volcano_yaml_path = K8sTool.find_volcano_yaml(case)
        case.k8s_manager.master.exec_command(
            f"sed -i 's/\"super-pod-size\": \"[0-9]\\+\"/\"super-pod-size\": \"48\"/g' \"{volcano_yaml_path}\""
        )
        case.k8s_manager.master.exec_command(
            f"sed -i 's/\"useClusterInfoManager\":\"\\(false\\|true\\)\"/"
            f"\"useClusterInfoManager\":\"true\"/g' \"{volcano_yaml_path}\""
        )
        K8sTool.restart_volcano(case.k8s_manager)

    @staticmethod
    def fault_inject(case):
        case.k8s_manager.master.exec_command(
            f"bash {case._fault_inject_file_path} --fault_pod_name "
            f"{case._fault_pod} --card_num 8 "
            f"--card_unhealthy \"npu-0\""
        )

    @staticmethod
    def restart_volcano(k8s_manager):
        logger.info("Restarting volcano")
        k8s_manager.master.exec_command("kubectl delete pod -n volcano-system -l app=volcano-scheduler")
        time.sleep(5)

    @staticmethod
    def apply_mindcluster(case, yaml_path=MIND_CLUSTER_YAML_DIR):
        case.k8s_manager.exec_command("chmod 777 /user/mindx-dl")
        case.k8s_manager.exec_command(
            "kubectl create ns mindx-dl && kubectl create ns volcano-system && kubectl create ns cluster-system"
        )
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f device-plugin-volcano-v*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f ascend-operator-v*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f volcano-v*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f clusterd-v*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f noded-v*.yaml")

    @staticmethod
    def insert_software_fault(case, ns="default", pod_name=""):
        case.k8s_manager.exec_command(f"kubectl label pod -n {ns} {pod_name} software-fault=occur")

    @staticmethod
    def apply_mindcluster_v2(case, yaml_path=MIND_CLUSTER_YAML_DIR):
        case.k8s_manager.master.exec_command(
            "kubectl create ns mindx-dl && kubectl create ns volcano-system && kubectl create ns cluster-system"
        )
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl delete -f device-plugin-npu-volcano-*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f device-plugin-volcano-*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f ascend-operator-*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f volcano-*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f clusterd-*.yaml")
        case.k8s_manager.exec_command(f"cd {yaml_path} && kubectl apply -f noded-*.yaml")

    @staticmethod
    def cordon_node(case, node_name):
        node_names = [node_name] if isinstance(node_name, str) else node_name
        node_names = [n for n in node_names if n]
        if node_names:
            nodes_str = ' '.join(node_names)
            case.k8s_manager.exec_command(f"kubectl cordon {nodes_str}")

    @staticmethod
    def uncordon_node(case, node_name):
        node_names = [node_name] if isinstance(node_name, str) else node_name
        node_names = [n for n in node_names if n]
        if node_names:
            nodes_str = ' '.join(node_names)
            case.k8s_manager.exec_command(f"kubectl uncordon {nodes_str}")

    @staticmethod
    def cordon_all_nodes(case):
        all_node_names = []

        for node in case.k8s_manager.master_nodes:
            all_node_names.append(node.node_name)
        for node in case.k8s_manager.worker_nodes:
            all_node_names.append(node.node_name)
        all_node_names = list(dict.fromkeys(all_node_names))
        K8sTool.cordon_node(case, all_node_names)

    @staticmethod
    def uncordon_all_nodes(case):
        all_node_names = []

        for node in case.k8s_manager.master_nodes:
            all_node_names.append(node.node_name)
        for node in case.k8s_manager.worker_nodes:
            all_node_names.append(node.node_name)
        all_node_names = list(dict.fromkeys(all_node_names))
        K8sTool.uncordon_node(case, all_node_names)

    @staticmethod
    def check_pod_start_time(case, pod_name, namespace="default"):
        cmd = (
            f"kubectl get pods {pod_name} -n {namespace} "
            f"-o jsonpath='{{.metadata.name}}{{\"\\t\"}}{{.metadata.creationTimestamp}}{{\"\\n\"}}'"
        )

        return case.k8s_manager.exec_command(cmd)
