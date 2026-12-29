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
from pathlib import Path

from presmoke.tools.common import get_arch, select_package
from presmoke.tools.component_deploy.base_deployer import CORE_CONTROLLERS, VOLCANO, Installer
from presmoke.tools.component_deploy.deploy_volcano import VolcanoInstaller

logger = logging.getLogger(__name__)


def component_package(resource_dir, component):
    """Find this component's ZIP for the executor architecture."""
    if component not in CORE_CONTROLLERS:
        raise ValueError(f'Unsupported component: {component}')
    if not resource_dir or not Path(resource_dir).is_dir():
        raise ValueError(f'Invalid PR_OUTPUT_DIR: {resource_dir!r}')
    name = select_package(resource_dir, f'Ascend-mindxdl-{component}_?*_linux-{get_arch()}.zip')
    if not name:
        return None
    package = Path(resource_dir) / name
    if not package.stat().st_size:
        raise RuntimeError(f'Empty package: {package}')
    return package


def install_component(client, component, package):
    logger.info('Deploying %s from %s', component, package)
    installer = VolcanoInstaller if component == VOLCANO else Installer
    return installer(client, package, component).run()
