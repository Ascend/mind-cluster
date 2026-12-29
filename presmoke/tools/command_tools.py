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
import shlex

from presmoke.tools.ssh_client import ClassSsh


class ClassCLI(ClassSsh):
    def execute_command(self, command, timeout=60, path=None, inputList=None):
        command_dict = {"command": [command], "input": inputList or []}
        if path:
            command_dict["directory"] = path
        return self.cmd(command_dict, timeout=timeout)

    def run_checked(self, command, timeout=60, path=None, inputList=None):
        """Run a shell command or a sequence of arguments and return stdout on success."""
        if isinstance(command, (list, tuple)):
            command = shlex.join(map(str, command))
        result = self.execute_command(command, timeout=timeout, path=path, inputList=inputList)
        if result["rc"] != 0:
            detail = result["stderr"] or result["stdout"] or "no output"
            message = f"Command failed on {self.ip} (rc={result['rc']}): {command}\n{detail}"
            raise RuntimeError(self.redact(message))
        return result["stdout"]
