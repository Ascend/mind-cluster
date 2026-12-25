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
from pathlib import Path

from presmoke.tools.component_deploy.base_deployer import Installer, manifest_pattern


class DevicePluginInstaller(Installer):
    component_name = 'device-plugin'

    def get_yaml_path(self):
        pattern = manifest_pattern(self.component_name)
        matches = [path for path in Path(self.extract_dir).rglob(pattern) if path.is_file()]
        if len(matches) != 1:
            raise RuntimeError(f'Expected one {pattern} in {self.extract_dir}, found {matches}')
        return str(matches[0])
