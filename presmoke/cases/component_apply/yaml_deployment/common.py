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

from contextlib import closing

from presmoke.set_env import PR_OUTPUT_DIR, ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.component_deploy.deploy_component import component_package, install_component


def deploy_for_test(case, component):
    """Leave the verified deployment running for the following feature tests."""
    package = component_package(PR_OUTPUT_DIR, component)
    if package is None:
        case.skipTest(f'No matching {component} ZIP in {PR_OUTPUT_DIR}')
    with closing(ClassCLI(ipv4_address, username, password)) as client:
        pods = install_component(client, component, package)
    case.assertTrue(pods, f'No verified Pods for {component}')
