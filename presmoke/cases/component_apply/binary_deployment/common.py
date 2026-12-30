#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026. Huawei Technologies Co.,Ltd. All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    `http://www.apache.org/licenses/LICENSE-2.0`
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================

import tempfile
import unittest
import zipfile
from contextlib import contextmanager
from pathlib import Path

from presmoke.set_env import PR_OUTPUT_DIR
from presmoke.tools.component_deploy.deploy_component import component_package


@contextmanager
def binary_package(component, binary_name, *config_files):
    """Extract only the selected executable and its required files from the PR ZIP."""
    package = component_package(PR_OUTPUT_DIR, component)
    if package is None:
        raise unittest.SkipTest(f'No matching {component} ZIP in {PR_OUTPUT_DIR}')

    with tempfile.TemporaryDirectory(prefix='presmoke-bin-') as directory:
        with zipfile.ZipFile(package) as archive:
            for name in (binary_name, *config_files):
                matches = [item for item in archive.infolist() if Path(item.filename) == Path(name)]
                if len(matches) != 1 or not matches[0].file_size:
                    raise RuntimeError(f'Expected one nonempty {name} in {package.name}')
                archive.extract(matches[0], directory)
        binary = Path(directory) / binary_name
        binary.chmod(0o500)
        yield binary
