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
"""Install the PR runtime directly on the selected Linux executor."""

import os
import unittest
from contextlib import closing
from pathlib import Path

from presmoke.cases.component_apply.run_package.ascend_docker_runtime import common
from presmoke.set_env import PR_OUTPUT_DIR, ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.common import get_arch, select_package


class RuntimeDeploymentTest(unittest.TestCase):
    def test_install_docker_runtime(self):
        self._install('docker')

    def test_install_containerd_runtime(self):
        self._install('containerd')

    def test_install_crio_runtime(self):
        self._install('crio')

    def _install(self, scene):
        selected = os.getenv('PRESMOKE_RUNTIME_SCENE')
        if selected and selected not in common.CONFIG:
            raise ValueError(f'Unsupported PRESMOKE_RUNTIME_SCENE: {selected}')
        if selected != scene:
            self.skipTest(f'Requires PRESMOKE_RUNTIME_SCENE={scene}')
        if not PR_OUTPUT_DIR or not Path(PR_OUTPUT_DIR).is_dir():
            raise ValueError(f'Invalid PR_OUTPUT_DIR: {PR_OUTPUT_DIR!r}')
        name = select_package(PR_OUTPUT_DIR, f'Ascend-docker-runtime_?*_linux-{get_arch()}.run')
        if not name:
            self.skipTest(f'No matching Ascend Docker Runtime package in {PR_OUTPUT_DIR}')
        package = Path(PR_OUTPUT_DIR).resolve() / name
        self.assertGreater(package.stat().st_size, 0, f'Empty RUN package: {package}')
        with closing(ClassCLI(ipv4_address, username, password)) as client:
            common.check_root(client)
            self._install_package(client, scene, package)

    def _install_package(self, client, scene, package):
        common.check_service(client, scene)
        common.backup_runtime(client, scene)
        try:
            command = [
                'timeout',
                '--kill-after=5s',
                '180s',
                'bash',
                package,
                '--install',
                f'--install-scene={scene}',
                f'--install-path={common.WORK}',
            ]
            client.run_checked(command, inputList=['Y'], timeout=195)
            binary = common.WORK / 'Ascend-Docker-Runtime' / 'ascend-docker-runtime'
            self.assertTrue(binary.is_file() and os.access(binary, os.X_OK), f'Missing runtime: {binary}')
            common.check_config(scene, binary)
            common.check_service(client, scene, restart=True)
        except (Exception, KeyboardInterrupt):
            common.restore_runtime(client)
            raise
