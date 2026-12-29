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
import os
import shutil
import tempfile
from pathlib import Path

CONFIG = {
    'docker': Path('/etc/docker/daemon.json'),
    'containerd': Path('/etc/containerd/config.toml'),
    'crio': Path('/etc/crio/crio.conf.d/99-ascend-runtime.conf'),
}
DRIVER_LISTS = Path('/etc/ascend-docker-runtime.d')
# This directory outlives unittest so that feature jobs use the PR runtime.
WORK = Path('/usr/local/presmoke-ascend-runtime')
DOCKER = ('docker', '--host=unix:///var/run/docker.sock')


def check_root(client):
    local_uid = getattr(os, 'geteuid', lambda: None)()
    if local_uid != 0:
        raise RuntimeError('Run the runtime tests as root on the Linux executor')
    if client.run_checked('id -u', timeout=10) != '0':
        raise RuntimeError('Runtime installation and recovery require root over SSH')


def crictl(scene):
    socket = f'unix:///run/{scene}/{scene}.sock'
    return 'crictl', '--runtime-endpoint', socket, '--image-endpoint', socket


def check_service(client, scene, restart=False):
    if restart:
        client.run_checked('systemctl daemon-reload', timeout=30)
        client.run_checked(['systemctl', 'restart', scene], timeout=120)
    client.run_checked(['systemctl', 'is-active', scene], timeout=30)
    if scene == 'docker':
        client.run_checked([*DOCKER, 'info'], timeout=30)
        return
    info = client.run_checked([*crictl(scene), 'info'], timeout=30)
    conditions = json.loads(info)['status']['conditions']
    if not any(c['type'] == 'RuntimeReady' and c['status'] is True for c in conditions):
        raise RuntimeError(f'{scene} is not RuntimeReady: {conditions}')


def check_config(scene, binary):
    config = CONFIG[scene]
    if scene == 'docker':
        data = json.loads(config.read_text(encoding='utf-8'))
        default = data['default-runtime']
        path = data['runtimes']['ascend']['path']
    else:
        try:
            import tomllib
        except ImportError:
            import tomli as tomllib

        with config.open('rb') as stream:
            data = tomllib.load(stream)
        if scene == 'crio':
            runtime = data['crio']['runtime']
            default = runtime['default_runtime']
            path = runtime['runtimes']['ascend']['runtime_path']
        else:
            plugins = {1: 'cri', 2: 'io.containerd.grpc.v1.cri', 3: 'io.containerd.cri.v1.runtime'}
            runtime = data['plugins'][plugins[data.get('version', 2)]]['containerd']
            default = runtime['default_runtime_name']
            path = runtime['runtimes']['ascend']['options']['BinaryName']
    if default != 'ascend' or path != str(binary):
        raise RuntimeError(f'{config}: expected ascend at {binary}, got default={default}, path={path}')


def backup_runtime(client, scene):
    """Keep the original engine config and driver lists until recovery has succeeded."""
    WORK.mkdir(mode=0o700)
    try:
        for path in (CONFIG[scene], DRIVER_LISTS):
            if path.resolve() != path or path.is_mount():
                raise RuntimeError(f'Cannot safely replace {path}')
            if path.exists():
                client.run_checked(['cp', '-a', path, WORK / path.name], timeout=30)
            else:
                (WORK / f'{path.name}.absent').touch()
        (WORK / 'scene').write_text(scene, encoding='utf-8')
    except (Exception, KeyboardInterrupt):
        shutil.rmtree(WORK)
        raise


def _restore_path(client, path):
    original = WORK / path.name
    absent = (WORK / f'{path.name}.absent').exists()
    if not absent and not original.exists():
        raise RuntimeError(f'Missing runtime backup: {original}')
    if absent and not path.exists():
        return
    with tempfile.TemporaryDirectory(dir=path.parent) as tmp:
        saved = Path(tmp) / 'saved'
        if not absent:
            client.run_checked(['cp', '-a', original, saved], timeout=30)
        tested = Path(tmp) / 'tested'
        if path.exists():
            path.rename(tested)
        if not absent:
            try:
                saved.rename(path)
            except OSError:
                if tested.exists():
                    tested.rename(path)
                raise


def restore_runtime(client):
    if WORK.is_symlink() or not (WORK / 'scene').is_file():
        raise RuntimeError(f'Invalid runtime backup directory: {WORK}')
    scene = (WORK / 'scene').read_text(encoding='utf-8')
    check_root(client)
    _restore_path(client, CONFIG[scene])
    _restore_path(client, DRIVER_LISTS)
    check_service(client, scene, restart=True)
    # Keep both the PR executable and backups if restoration or the restart fails.
    shutil.rmtree(WORK)
