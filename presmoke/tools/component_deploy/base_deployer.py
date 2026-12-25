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
import os
import re
import shlex
import shutil
import tempfile
import zipfile
from pathlib import Path

import yaml

from presmoke.tools.kubernetes_tools import (
    CoreWorkload,
    inspect_image,
    needs_daily_restore,
    verify_workload_pods,
)
from presmoke.set_env import BACKUP_YAML_DIR, MIND_CLUSTER_YAML_DIR
from presmoke.tools.common import get_arch

CORE_CONTROLLERS = {
    'device-plugin': ['ascend-device-plugin-daemonset'],
    'ascend-operator': ['ascend-operator-manager'],
    'noded': ['noded'],
    'npu-exporter': ['npu-exporter'],
    'volcano': ['volcano-controllers', 'volcano-scheduler'],
    'clusterd': ['clusterd'],
}


def manifest_pattern(component):
    prefix = 'device-plugin-volcano' if component == 'device-plugin' else component
    return f'{prefix}-v[0-9]*.yaml'


def manifest_paths(component):
    """Find the daily baseline and the corresponding working copy."""
    if not BACKUP_YAML_DIR or not MIND_CLUSTER_YAML_DIR:
        raise RuntimeError('Set BACKUP_YAML_DIR and MIND_CLUSTER_YAML_DIR before deploying')
    backup_dir, work_dir = Path(BACKUP_YAML_DIR), Path(MIND_CLUSTER_YAML_DIR)
    if backup_dir.samefile(work_dir):
        raise RuntimeError('The working directory must be separate from the daily backup')
    pattern = manifest_pattern(component)
    backups = list(backup_dir.glob(pattern))
    active = list(work_dir.glob(pattern))
    if len(backups) != 1 or not backups[0].is_file() or not backups[0].stat().st_size:
        raise RuntimeError(f'Expected one nonempty {pattern} in {backup_dir}, found {backups}')
    if len(active) > 1 or (active and not active[0].is_file()):
        raise RuntimeError(f'Invalid working manifests for {component}: {active}')
    return backups[0], active[0] if active else work_dir / backups[0].name


def parse_core_workloads(documents, component: str) -> list[CoreWorkload]:
    """Select the core controllers. All other resources stay in the manifest for apply."""
    required = CORE_CONTROLLERS[component]
    targets = {}
    for doc in documents:
        if not doc or doc.get('kind') not in ('DaemonSet', 'Deployment'):
            continue
        meta = doc['metadata']
        name = meta['name']
        if name not in required:
            continue
        if name in targets:
            raise RuntimeError(f'Ambiguous core controller {name} for {component}')
        spec = doc['spec']
        pod = spec['template']['spec']
        if not pod.get('containers') or not pod['containers'][0].get('image'):
            raise RuntimeError(f'{name} is missing the first container image')
        labels = spec.get('selector', {}).get('matchLabels')
        if not labels:
            raise RuntimeError(f'{name} requires nonempty matchLabels')
        targets[name] = CoreWorkload(
            namespace=meta.get('namespace', 'default'),
            kind=doc['kind'],
            name=name,
            match_labels=labels,
            pod_spec=pod,
        )
    missing = set(required).difference(targets)
    if missing:
        raise RuntimeError(f'Missing core controllers for {component}: {sorted(missing)}')
    return list(targets.values())


def apply_manifest(client, current, filename, content, targets: list[CoreWorkload]) -> list[dict]:
    """Publish the working YAML once the selected Pods are Ready and use the expected images."""
    image_ids = {target.image: inspect_image(client, target.image) for target in targets}
    with tempfile.TemporaryDirectory(dir=current.parent) as tmp:
        temp_yaml = Path(tmp) / filename
        temp_yaml.write_bytes(content)
        client.run_checked(f'kubectl apply -f {shlex.quote(str(temp_yaml))}', timeout=30)
        pods = []
        for target in targets:
            pods.extend(verify_workload_pods(client, target, image_ids[target.image]))
        temp_yaml.replace(current)
        if current.name != filename:
            current.rename(current.with_name(filename))
    client.logger.info('Applied %s', filename)
    return pods


def restore_component(client, component):
    backup, current = manifest_paths(component)
    content = backup.read_bytes()
    targets = parse_core_workloads(yaml.safe_load_all(content), component)
    apply_manifest(client, current, backup.name, content, targets)


def ensure_daily_baseline(client):
    """Check all six components before selecting this PR's packages."""
    for component in CORE_CONTROLLERS:
        backup, _ = manifest_paths(component)
        targets = parse_core_workloads(yaml.safe_load_all(backup.read_bytes()), component)
        # Check both Volcano controllers before changing either one.
        restore_required = False
        for target in targets:
            if needs_daily_restore(client, target):
                restore_required = True
            else:
                verify_workload_pods(client, target, inspect_image(client, target.image))
        if restore_required:
            client.logger.warning('Restoring leftover presmoke deployment: %s', component)
            restore_component(client, component)


class Installer:
    component_name = ''
    user_id = 9000
    group_id = 9000

    def __init__(self, client, resource_dir):
        self.module = client
        self.resources_dir = resource_dir
        self.package_name = ""
        self.arch = get_arch()
        self.package_dir = os.path.join('/workspace/', 'dlPackage', self.arch, self.component_name)
        self.extract_dir = os.path.join('/workspace/', 'dlDeployPackages', self.arch, self.component_name)
        self.dl_log = '/var/log/mindx-dl'
        self.registry = os.getenv('PRESMOKE_IMAGE_REGISTRY', '').strip().rstrip('/')
        self.yaml_file_path = ''

    def get_k8s_version(self):
        """return the cluster k8s version as a tuple, e.g. (1, 28, 15)"""
        output = self.module.run_checked('kubelet --version', timeout=10)
        version = re.search(r'Kubernetes v(\d+\.\d+(?:\.\d+)?)', output)
        if not version:
            raise RuntimeError(f'failed to get kubelet version: {output}')
        return tuple(int(part) for part in version.group(1).split('.'))

    def get_yaml_path(self):
        """Return the deployment YAML selected by the component installer."""
        raise NotImplementedError

    def check_and_prepare(self):
        if self.component_name not in CORE_CONTROLLERS:
            raise RuntimeError(f'Unknown component: {self.component_name}')
        if os.path.exists(self.package_dir):
            shutil.rmtree(self.package_dir)
        shutil.copytree(self.resources_dir, self.package_dir)
        src = os.path.join(self.package_dir, self.package_name)
        if os.path.exists(self.extract_dir):
            shutil.rmtree(self.extract_dir)
        with zipfile.ZipFile(src) as zf:
            zf.extractall(self.extract_dir)
        yaml_file = self.get_yaml_path()
        if not os.path.exists(yaml_file):
            raise RuntimeError('failed to find yaml file: {}'.format(yaml_file))
        self.yaml_file_path = yaml_file

    def build(self, targets: list[CoreWorkload]):
        images = []
        for target in targets:
            original = target.image
            if not isinstance(original, str) or not re.fullmatch(r'[\w][\w./-]*:[\w.-]+', original):
                raise RuntimeError(f'Invalid image {original!r} in {self.yaml_file_path}')
            image = f'{self.registry}/{original}' if self.registry else f'{original}-presmoke'
            # Only containers sharing the main image should use this build.
            pod = target.pod_spec
            for container in pod.get('initContainers', []) + pod['containers']:
                if container['image'] == original:
                    container['image'] = image
                    container['imagePullPolicy'] = 'Always' if self.registry else 'Never'
            images.append(image)

        self.build_images(images, os.path.dirname(self.yaml_file_path))
        if self.registry:
            for image in images:
                self.module.run_checked(f'docker push {shlex.quote(image)}', timeout=30)

    def build_images(self, images, build_dir):
        if len(images) != 1:
            raise RuntimeError(f'Expected one image for {self.component_name}, got {images}')
        self.module.run_checked(f'docker build -t {shlex.quote(images[0])} .', path=build_dir, timeout=60)

    def create_log_dir(self):
        log_path = os.path.join(self.dl_log, self.component_name)
        if not os.path.exists(log_path):
            if not hasattr(os, 'chown'):
                raise NotImplementedError("Creating component log directories requires os.chown")
            os.makedirs(log_path, 0o750)
            shutil.chown(log_path, user=self.user_id, group=self.group_id)

    def install(self):
        # The container uses numeric IDs. Do not change a group on the host.
        self.create_log_dir()

    def create_namespace(self):
        # Volcano and NPU Exporter include Namespace resources in their YAML.
        namespaces = {
            'ascend-operator': ('mindx-dl',),
            'noded': ('mindx-dl',),
            'clusterd': ('mindx-dl', 'cluster-system'),
        }
        for name in namespaces.get(self.component_name, ()):
            found = self.module.run_checked(f'kubectl get namespace {name} --ignore-not-found -o name', timeout=10)
            if not found.strip():
                self.module.run_checked(f'kubectl create namespace {name}', timeout=10)

    def run(self):
        self.check_and_prepare()
        backup, current = manifest_paths(self.component_name)
        manifest = Path(self.yaml_file_path)
        if not manifest.match(manifest_pattern(self.component_name)):
            raise RuntimeError(f'Unexpected manifest for {self.component_name}: {manifest}')
        documents = list(yaml.safe_load_all(manifest.read_bytes()))
        targets = parse_core_workloads(documents, self.component_name)
        self.build(targets)
        content = yaml.safe_dump_all(documents, allow_unicode=True, sort_keys=False).encode('utf-8')
        self.install()
        self.create_namespace()
        try:
            return apply_manifest(self.module, current, manifest.name, content, targets)
        except Exception as error:
            # kubectl may update some resources before reporting a failure.
            self.module.logger.error('Deploying %s failed, restoring %s', self.component_name, backup)
            try:
                restore_component(self.module, self.component_name)
            except Exception as recovery_error:
                raise RuntimeError(f'Deployment failed: {error}. Recovery failed: {recovery_error}') from recovery_error
            raise
