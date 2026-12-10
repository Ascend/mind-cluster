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

from presmoke.tools.component_deploy.deploy_ascend_operator import AscendOperatorInstaller
from presmoke.tools.component_deploy.deploy_clusterd import ClusterdInstaller
from presmoke.tools.component_deploy.deploy_device_plugin import DevicePluginInstaller
from presmoke.tools.component_deploy.deploy_noded import NodedInstaller
from presmoke.tools.component_deploy.deploy_npu_exporter import NpuExporterInstaller
from presmoke.tools.component_deploy.deploy_volcano import VolcanoInstaller
from presmoke.tools.command_tools import ClassCLI


class InstallManager:
    arch = "aarch64"

    def __init__(self, ip, username, password, resource_dir, component_name):
        self.component_name = component_name
        self.component_installer = None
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

    def execute(self):
        if self.component_installer:
            self.component_installer.step = 'build'
            self.component_installer.run()
            self.component_installer.step = 'push'
            self.component_installer.run()
            self.component_installer.step = 'install'
            self.component_installer.run()
            self.component_installer.step = 'apply'
            self.component_installer.run()

    def entry(self):
        pkgs = os.listdir(self.resource_dir)
        for pkg in pkgs:
            if self.component_name in pkg and self.arch in pkg:
                installer = self.installer_dict[self.component_name]
                installer.component_name = self.component_name
                installer.package_name = pkg
                self.component_installer = installer
                self.execute()
