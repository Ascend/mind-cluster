#!/usr/bin/python3
# -*- coding: utf-8 -*-

# Copyright 2025 Huawei Technologies Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

import os

from taskd.python.toolkit.constants import constants


def safe_get_file_info(file_path: str) -> str:
    if not os.path.exists(file_path):
        return ""
    try:
        with open(file_path, "r", encoding="utf-8") as f:
            if os.path.islink(file_path) or not os.path.isfile(file_path):
                return ""

            if os.path.getsize(file_path) > constants.MAX_FILE_SIZE:
                return ""
            return f.read()
    except Exception:
        return ""
