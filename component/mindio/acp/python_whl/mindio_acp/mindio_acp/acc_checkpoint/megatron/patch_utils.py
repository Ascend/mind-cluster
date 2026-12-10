# coding=utf-8
# Copyright Huawei Technologies Co., Ltd. 2024.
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

from mindspeed.patch_utils import Patch


class PatchManager:
    """
    Manage patches and solve invalid patch problem caused by duplicate patch and other complicated problems.
    """

    _patch_info_collection = {}

    @staticmethod
    def register_patch(orig_func_name, new_func=None, force_patch=False, create_dummy=False):
        if orig_func_name not in PatchManager._patch_info_collection:
            PatchManager._patch_info_collection[orig_func_name] = Patch(orig_func_name, new_func, create_dummy)
        else:
            PatchManager._patch_info_collection.get(orig_func_name).set_patch_func(new_func, force_patch)

    @staticmethod
    def apply_patches():
        for patch in PatchManager._patch_info_collection.values():
            patch.apply_patch()
