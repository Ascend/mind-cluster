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
import shlex
import time
from dataclasses import dataclass

from presmoke.set_env import MIND_CLUSTER_YAML_DIR

logger = logging.getLogger(__name__)

DEVICE_PLUGIN_DAEMONSET = 'ascend-device-plugin-daemonset'


@dataclass
class CoreWorkload:
    """Read the component image from the first regular container in the original Pod template."""

    namespace: str
    kind: str
    name: str
    match_labels: dict
    pod_spec: dict

    @property
    def image(self) -> str:
        return self.pod_spec['containers'][0]['image']

    def kubectl_args(self) -> str:
        resource = f'{self.kind.lower()}/{self.name}'
        return f'{shlex.quote(resource)} -n {shlex.quote(self.namespace)}'


def verify_controller_image(client, target: CoreWorkload):
    """Check the live template even if a stale tag points to the same local image ID."""
    resource = target.kubectl_args()
    output = client.run_checked(f'kubectl get {resource} --ignore-not-found -o json', timeout=10)
    if not output.strip():
        raise AssertionError(f'Missing {resource}')
    containers = json.loads(output)['spec']['template']['spec']['containers']
    main = target.pod_spec['containers'][0]['name']
    image = next((c['image'] for c in containers if c['name'] == main), None)
    if image != target.image:
        raise AssertionError(f'{resource}: expected {target.image}, got {image}')


def inspect_image(client, image: str) -> list[str]:
    """Record the local Docker ID and any registry digests before apply."""
    fmt = '{{.Id}}{{range .RepoDigests}} docker-pullable://{{.}}{{end}}'
    command = f'docker image inspect --format {shlex.quote(fmt)} {shlex.quote(image)}'
    ids = client.run_checked(command, timeout=10).split()
    if not ids or not ids[0].startswith('sha256:'):
        raise RuntimeError(f'Cannot identify local image {image}')
    return ids


def verify_workload_pods(client, target: CoreWorkload, image_ids: list[str]) -> list[dict]:
    """Require every active Pod to be Ready and running the expected image."""
    resource = target.kubectl_args()
    selector = shlex.quote(','.join(f'{key}={value}' for key, value in target.match_labels.items()))
    query = f'kubectl get pods -n {shlex.quote(target.namespace)} -l {selector}'
    # The previous Device Plugin Pod can take 30 seconds to terminate before its replacement starts.
    rollout_timeout = 60 if target.name == DEVICE_PLUGIN_DAEMONSET else 40
    try:
        client.run_checked(
            f'kubectl rollout status {resource} --timeout={rollout_timeout}s', timeout=rollout_timeout + 5
        )
    except RuntimeError:
        result = client.execute_command(f'{query} -o wide', timeout=5)
        detail = result['stdout'] or result['stderr']
        client.logger.error('Rollout failed for %s: %s', resource, client.redact(detail))
        raise

    items = json.loads(client.run_checked(f'{query} -o json', timeout=10))['items']
    pods = [pod for pod in items if not pod['metadata'].get('deletionTimestamp')]
    if not pods:
        raise AssertionError(f'No active Pods for {resource} with selector {selector}')

    for pod in pods:
        name = pod['metadata']['name']
        status = pod['status']
        if not any(c['type'] == 'Ready' and c['status'] == 'True' for c in status.get('conditions', [])):
            raise AssertionError(f'{name} is not Ready')
        main = target.pod_spec['containers'][0]['name']
        actual_ids = {
            c['imageID'].removeprefix('docker://')
            for c in status.get('containerStatuses', [])
            if c.get('name') == main and c.get('imageID')
        }
        if actual_ids.isdisjoint(image_ids):
            raise AssertionError(f'{name}: expected {target.image} {image_ids}, got {actual_ids}')
    client.logger.info('%s: verified %d Ready Pods running %s', resource, len(pods), target.image)
    return pods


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
