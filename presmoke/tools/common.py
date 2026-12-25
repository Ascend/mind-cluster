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
import platform
from fnmatch import fnmatchcase


def get_arch():
    """Return the artifact architecture of the local presmoke runner."""
    machine = platform.machine().lower()
    if machine in ("aarch64", "arm64"):
        return "aarch64"
    if machine in ("x86_64", "amd64"):
        return "x86_64"
    raise RuntimeError(f"Unsupported presmoke architecture: {machine!r}")


def select_package(resource_dir, pattern):
    """Return the unique matching filename in the input directory, or None."""
    with os.scandir(resource_dir) as files:
        matches = sorted(f.name for f in files if fnmatchcase(f.name, pattern) and f.is_file())
    if len(matches) > 1:
        raise RuntimeError(f"Multiple packages matching {pattern} in {resource_dir}: {matches}")
    return matches[0] if matches else None
