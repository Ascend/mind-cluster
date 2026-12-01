#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2025 Huawei Technologies Co., Ltd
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
# ==============================================================================
"""
Function: Init modules
Modified Records: 2025-04-21, 2026-11-27
"""

__all__ = [
    "parse_fault_type",
    "parse_root_cluster",
    "diag_root_cluster",
    "parse_knowledge_graph",
    "diag_knowledge_graph",
]

from ascend_fd.sdk.fault_type_parse_interface import parse_fault_type
from ascend_fd.sdk.rc_parse_interface import parse_root_cluster
from ascend_fd.sdk.rc_diag_interface import diag_root_cluster
from ascend_fd.sdk.kg_parse_interface import parse_knowledge_graph
from ascend_fd.sdk.kg_diag_interface import diag_knowledge_graph
