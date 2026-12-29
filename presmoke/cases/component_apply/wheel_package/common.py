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
import shutil
import subprocess
import tempfile
import unittest
import zipfile
from fnmatch import fnmatchcase
from pathlib import Path
from uuid import uuid4

from presmoke.set_env import PR_OUTPUT_DIR
from presmoke.tools.common import get_arch, select_package

DEFAULT_IMAGE = 'python:3.13-slim'
TASKD = 'taskd'
MINDIO_ACP = 'mindio_acp'
MINDIO_TTP = 'mindio_ttp'


def _stage_wheel(module, directory):
    arch = get_arch()
    wheel_pattern = f'{module}-?*-linux_{arch}.whl'
    # build_job_compile.sh publishes a TaskD ZIP and individual MindIO wheels.
    artifact_pattern = f'Ascend-mindxdl-{module}_?*_linux-{arch}.zip' if module == TASKD else wheel_pattern
    name = select_package(PR_OUTPUT_DIR, artifact_pattern)
    if not name:
        return None

    artifact = Path(PR_OUTPUT_DIR) / name
    if artifact.suffix == '.zip':
        with zipfile.ZipFile(artifact) as package:
            matches = [item for item in package.infolist() if fnmatchcase(Path(item.filename).name, wheel_pattern)]
            if len(matches) != 1 or not matches[0].file_size:
                raise RuntimeError(f'Expected one nonempty {wheel_pattern} in {name}')
            wheel = directory / Path(matches[0].filename).name
            with package.open(matches[0]) as source, wheel.open('xb') as target:
                shutil.copyfileobj(source, target)
    else:
        wheel = directory / name
        shutil.copyfile(artifact, wheel)
        if not wheel.stat().st_size:
            raise RuntimeError(f'Empty wheel: {name}')
    wheel.chmod(0o644)
    return wheel


def install_wheels(*modules, base_image=None):
    """Install local wheels in a fresh container with Python and pip already available."""
    if not modules:
        raise ValueError('Specify at least one wheel')
    if not PR_OUTPUT_DIR or not Path(PR_OUTPUT_DIR).is_dir():
        raise ValueError(f'Invalid PR_OUTPUT_DIR: {PR_OUTPUT_DIR!r}')
    image = base_image or os.getenv('PRESMOKE_WHEEL_IMAGE') or DEFAULT_IMAGE
    container = f'presmoke-whl-{uuid4().hex}'
    command = ['run', '--rm', '--pull=never', '--network=none', '--name', container, '--entrypoint=python3']
    with tempfile.TemporaryDirectory(prefix='presmoke-whl-') as temp:
        paths = []
        for module in modules:
            wheel = _stage_wheel(module, Path(temp))
            if wheel is None:
                if len(modules) == 1:
                    raise unittest.SkipTest(f'No matching {module} wheel in {PR_OUTPUT_DIR}')
                raise FileNotFoundError(f'Missing required {module} wheel in {PR_OUTPUT_DIR}')
            path = f'/wheels/{wheel.name}'
            command.extend(['--volume', f'{wheel}:{path}:ro'])
            paths.append(path)

        command.extend([image, '-m', 'pip', 'install', '--no-index', '--no-deps', '--force-reinstall', *paths])
        docker = shutil.which('docker')
        if not docker:
            raise FileNotFoundError('Docker CLI not found in PATH')
        try:
            subprocess.run([docker, *command], check=True, timeout=60)
        except (subprocess.TimeoutExpired, KeyboardInterrupt):
            subprocess.run([docker, 'rm', '-f', container], check=False, timeout=30)
            raise
