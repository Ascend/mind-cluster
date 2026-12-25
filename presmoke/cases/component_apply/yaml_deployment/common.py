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
from presmoke.set_env import PR_OUTPUT_DIR, ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.component_deploy.base_deployer import restore_component
from presmoke.tools.component_deploy.deploy_component import InstallManager


def deploy_for_test(case, component):
    """Require a PR package for a standalone case and restore the daily deployment on exit."""
    client = ClassCLI(ipv4_address, username, password)
    case.addCleanup(client.close)
    manager = InstallManager(ipv4_address, username, password, PR_OUTPUT_DIR, component)
    pods = manager.entry()
    case.assertTrue(pods, f'No {component} package in {PR_OUTPUT_DIR}')
    case.addCleanup(restore_component, client, component)
