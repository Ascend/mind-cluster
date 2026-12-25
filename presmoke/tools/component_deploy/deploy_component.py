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
import os

from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.common import select_package
from presmoke.tools.component_deploy.deploy_ascend_operator import AscendOperatorInstaller
from presmoke.tools.component_deploy.deploy_clusterd import ClusterdInstaller
from presmoke.tools.component_deploy.deploy_device_plugin import DevicePluginInstaller
from presmoke.tools.component_deploy.deploy_noded import NodedInstaller
from presmoke.tools.component_deploy.deploy_npu_exporter import NpuExporterInstaller
from presmoke.tools.component_deploy.deploy_volcano import VolcanoInstaller

logger = logging.getLogger(__name__)


class InstallManager:
    def __init__(self, ip, username, password, resource_dir, component_name):
        if not resource_dir or not os.path.isdir(resource_dir):
            raise ValueError(f"Invalid package directory: {resource_dir!r}")
        self.component_name = component_name
        self.resource_dir = resource_dir
        cli = ClassCLI(ip, username, password)
        self.installer_dict = {
            'device-plugin': DevicePluginInstaller(cli, resource_dir),
            'ascend-operator': AscendOperatorInstaller(cli, resource_dir),
            'noded': NodedInstaller(cli, resource_dir),
            'npu-exporter': NpuExporterInstaller(cli, resource_dir),
            'volcano': VolcanoInstaller(cli, resource_dir),
            'clusterd': ClusterdInstaller(cli, resource_dir),
        }

    def entry(self):
        """Return the verified Pods, or an empty list when the PR has no package for this component."""
        installer = self.installer_dict[self.component_name]
        pattern = f"Ascend-mindxdl-{self.component_name}_?*_linux-{installer.arch}.zip"
        package = select_package(self.resource_dir, pattern)
        if not package:
            other = select_package(self.resource_dir, f"Ascend-mindxdl-{self.component_name}_?*_linux-*.zip")
            if other:
                raise RuntimeError(f'Expected {installer.arch} package for {self.component_name}, got {other}')
            logger.info("No %s package for %s, keeping existing deployment", installer.arch, self.component_name)
            return []

        logger.info("Deploying %s from %s", self.component_name, package)
        installer.package_name = package
        return installer.run()
