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
    DEVICE_PLUGIN_DAEMONSET,
    CoreWorkload,
    inspect_image,
    verify_controller_image,
    verify_workload_pods,
)
from presmoke.set_env import BACKUP_YAML_DIR, MIND_CLUSTER_YAML_DIR
from presmoke.tools.common import get_arch

DEVICE_PLUGIN = 'device-plugin'
ASCEND_OPERATOR = 'ascend-operator'
NODED = 'noded'
NPU_EXPORTER = 'npu-exporter'
VOLCANO = 'volcano'
CLUSTERD = 'clusterd'
INFER_OPERATOR = 'infer-operator'
DPU_EXPORTER = 'dpu-exporter'
RDMA_DEVICE_PLUGIN = 'k8s-rdma-shared-dev-plugin'

CORE_CONTROLLERS = {
    DEVICE_PLUGIN: [DEVICE_PLUGIN_DAEMONSET],
    ASCEND_OPERATOR: ['ascend-operator-manager'],
    NODED: [NODED],
    NPU_EXPORTER: [NPU_EXPORTER],
    VOLCANO: ['volcano-controllers', 'volcano-scheduler'],
    CLUSTERD: [CLUSTERD],
    INFER_OPERATOR: ['infer-operator-manager'],
    DPU_EXPORTER: [DPU_EXPORTER],
    RDMA_DEVICE_PLUGIN: ['rdma-shared-dp-ds'],
}

DAILY_COMPONENTS = {
    # Add INFER_OPERATOR once both A2 daily jobs deploy it and back up its YAML.
    'A2': (DEVICE_PLUGIN, VOLCANO, ASCEND_OPERATOR, CLUSTERD, NODED, NPU_EXPORTER),
}

MANIFEST_PREFIXES = {
    DEVICE_PLUGIN: 'device-plugin-volcano',
    RDMA_DEVICE_PLUGIN: 'k8s-rdma-shared-dp',
}


def manifest_pattern(component):
    prefix = MANIFEST_PREFIXES.get(component, component)
    return f'{prefix}-v[0-9]*.yaml'


def daily_manifest(component):
    """Select the daily YAML before the working directory is initialized."""
    if not BACKUP_YAML_DIR:
        raise RuntimeError('Set BACKUP_YAML_DIR to the daily backup directory')
    pattern = manifest_pattern(component)
    backups = list(Path(BACKUP_YAML_DIR).glob(pattern))
    if len(backups) != 1 or not backups[0].is_file() or not backups[0].stat().st_size:
        raise RuntimeError(f'Expected one nonempty {pattern} in {BACKUP_YAML_DIR}, found {backups}')
    return backups[0]


def manifest_paths(component):
    """Find the daily baseline and the corresponding working copy."""
    if not BACKUP_YAML_DIR or not MIND_CLUSTER_YAML_DIR:
        raise RuntimeError('Set BACKUP_YAML_DIR and MIND_CLUSTER_YAML_DIR before deploying')
    backup_dir, work_dir = Path(BACKUP_YAML_DIR), Path(MIND_CLUSTER_YAML_DIR)
    if backup_dir.samefile(work_dir):
        raise RuntimeError('The working directory must be separate from the daily backup')
    backup = daily_manifest(component)
    active = list(work_dir.glob(manifest_pattern(component)))
    if len(active) > 1 or (active and not active[0].is_file()):
        raise RuntimeError(f'Invalid working manifests for {component}: {active}')
    return backup, active[0] if active else work_dir / backup.name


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


def write_manifest(current, filename, content):
    """Replace the working copy atomically, even when the version in its name changes."""
    with tempfile.TemporaryDirectory(dir=current.parent) as tmp:
        staged = Path(tmp) / filename
        staged.write_bytes(content)
        staged.replace(current)
        return current.rename(current.with_name(filename)) if current.name != filename else current


def apply_manifest(client, path, targets: list[CoreWorkload]) -> list[dict]:
    image_ids = {target.image: inspect_image(client, target.image) for target in targets}
    client.run_checked(f'kubectl apply -f {shlex.quote(str(path))}', timeout=30)
    pods = []
    for target in targets:
        pods.extend(verify_workload_pods(client, target, image_ids[target.image]))
    client.logger.info('Applied %s', path.name)
    return pods


def ensure_daily_baseline(client, generation):
    """Check the live cluster once before any PR deployments, restoring each affected component once."""
    components = DAILY_COMPONENTS.get(generation)
    if not components:
        raise ValueError(f'No daily components configured for {generation}')
    for component in components:
        backup = daily_manifest(component)
        targets = parse_core_workloads(yaml.safe_load_all(backup.read_bytes()), component)
        try:
            for target in targets:
                verify_controller_image(client, target)
            for target in targets:
                verify_workload_pods(client, target, inspect_image(client, target.image))
        except AssertionError as error:
            client.logger.warning('Restoring daily %s: %s', component, error)
            # apply_manifest checks the rollout, Pod readiness and image IDs for all controllers.
            apply_manifest(client, backup, targets)
            for target in targets:
                verify_controller_image(client, target)


def needs_recovery(component):
    """Only deployments with a modified working YAML need the daily manifest reapplied."""
    if not MIND_CLUSTER_YAML_DIR or not Path(MIND_CLUSTER_YAML_DIR).is_dir():
        raise RuntimeError('Set MIND_CLUSTER_YAML_DIR to the working directory')
    if not any(Path(MIND_CLUSTER_YAML_DIR).glob(manifest_pattern(component))):
        return False
    backup, current = manifest_paths(component)
    return current.name != backup.name or current.read_bytes() != backup.read_bytes()


def restore_component(client, component):
    backup, current = manifest_paths(component)
    content = backup.read_bytes()
    targets = parse_core_workloads(yaml.safe_load_all(content), component)
    apply_manifest(client, backup, targets)
    # A failed restore must leave the working YAML available for the next recovery attempt.
    write_manifest(current, backup.name, content)


class Installer:
    def __init__(self, client, package, component_name):
        self.component_name = component_name
        self.module = client
        self.package = package
        self.arch = get_arch()
        self.extract_dir = os.path.join('/workspace/', 'dlDeployPackages', self.arch, self.component_name)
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
        pattern = manifest_pattern(self.component_name)
        matches = [path for path in Path(self.extract_dir).rglob(pattern) if path.is_file()]
        if len(matches) != 1:
            raise RuntimeError(f'Expected one {pattern} in {self.extract_dir}, found {matches}')
        return str(matches[0])

    def check_and_prepare(self):
        if self.component_name not in CORE_CONTROLLERS:
            raise RuntimeError(f'Unknown component: {self.component_name}')
        if os.path.exists(self.extract_dir):
            shutil.rmtree(self.extract_dir)
        with zipfile.ZipFile(self.package) as zf:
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

    def create_namespace(self):
        # Volcano and NPU Exporter include Namespace resources in their YAML.
        namespaces = {
            ASCEND_OPERATOR: ('mindx-dl',),
            INFER_OPERATOR: ('mindx-dl',),
            NODED: ('mindx-dl',),
            CLUSTERD: ('mindx-dl', 'cluster-system'),
        }
        for name in namespaces.get(self.component_name, ()):
            found = self.module.run_checked(f'kubectl get namespace {name} --ignore-not-found -o name', timeout=10)
            if not found.strip():
                self.module.run_checked(f'kubectl create namespace {name}', timeout=10)

    def run(self):
        backup, current = manifest_paths(self.component_name)
        if current.exists() and current.read_bytes() != backup.read_bytes():
            raise RuntimeError(f'Restore {self.component_name} before redeploying: {current}')
        self.check_and_prepare()
        manifest = Path(self.yaml_file_path)
        if not manifest.match(manifest_pattern(self.component_name)):
            raise RuntimeError(f'Unexpected manifest for {self.component_name}: {manifest}')
        documents = list(yaml.safe_load_all(manifest.read_bytes()))
        targets = parse_core_workloads(documents, self.component_name)
        self.build(targets)
        content = yaml.safe_dump_all(documents, allow_unicode=True, sort_keys=False).encode('utf-8')
        self.create_namespace()
        # Record the PR manifest before kubectl can make a partial change.
        path = write_manifest(current, manifest.name, content)
        return apply_manifest(self.module, path, targets)
