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

import sys
import unittest
from contextlib import closing

from presmoke.cases.component_apply.run_package.ascend_docker_runtime import common as runtime
from presmoke.set_env import ipv4_address, password, username
from presmoke.tools.command_tools import ClassCLI
from presmoke.tools.component_deploy.base_deployer import (
    CORE_CONTROLLERS,
    ensure_daily_baseline,
    needs_recovery,
    restore_component,
)


class MindClusterComponentRecoverCases(unittest.TestCase):
    def test_restore_ascend_runtime(self):
        if not runtime.WORK.exists():
            return
        with closing(ClassCLI(ipv4_address, username, password)) as client:
            runtime.restore_runtime(client)

    def test_restore_daily_components(self):
        """Try every changed component even if another component failed to recover."""
        pending = []
        for component in CORE_CONTROLLERS:
            with self.subTest(component=component):
                if needs_recovery(component):
                    pending.append(component)
        if not pending:
            return

        with closing(ClassCLI(ipv4_address, username, password)) as client:
            # Restarting the container runtime can also restart the single-node API server.
            client.run_checked(
                "timeout 60s sh -c 'until kubectl get --raw=/readyz --request-timeout=5s; do sleep 2; done'",
                timeout=65,
            )
            for component in pending:
                with self.subTest(component=component):
                    restore_component(client, component)


if __name__ == '__main__':
    if len(sys.argv) > 1 and sys.argv[1] == '--ensure-daily':
        if len(sys.argv) != 3:
            sys.exit('Expected --ensure-daily GENERATION')
        if runtime.WORK.exists():
            sys.exit('Recover the pending ascend-docker-runtime installation before checking daily components')
        with closing(ClassCLI(ipv4_address, username, password)) as daily_client:
            ensure_daily_baseline(daily_client, sys.argv[2])
    elif sys.argv[1:] == ['--check']:
        dirty = [name for name in CORE_CONTROLLERS if needs_recovery(name)]
        if runtime.WORK.exists():
            dirty.append('ascend-docker-runtime')
        if dirty:
            sys.exit(f'Pending daily recovery for {dirty}. Run python3 -m unittest {__spec__.name} first.')
    else:
        unittest.main()
