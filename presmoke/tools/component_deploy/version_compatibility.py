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
# Volcano Kubernetes compatibility matrix:
#   v1.9.0 : k8s 1.21 - 1.29 (release docs: 00_obtaining_software_packages.md)
#   v1.12.0: k8s 1.21 - 1.32 (official README: volcano-sh/volcano)
#   v1.15.0: k8s 1.24 - 1.35 (official README: volcano-sh/volcano)
# Key: volcano version tuple; value: (min k8s, max k8s) major.minor tuples.
# Selection: use the latest volcano version whose k8s range covers the cluster k8s version
# (see deploy_volcano.get_yaml_path).
VOLCANO_K8S_RANGE = {
    (1, 9, 0): ((1, 21), (1, 29)),
    (1, 12, 0): ((1, 21), (1, 32)),
    (1, 15, 0): ((1, 24), (1, 35)),
}
