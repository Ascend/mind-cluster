# Copyright (c) Huawei Technologies Co., Ltd. 2026. All rights reserved.
# SPDX-License-Identifier: Apache-2.0
"""Run against the matching built TFT SDK. Each child starts with an empty logger registry."""

import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


def initialize(roles):
    from mindio_ttp.controller_ttp import ttp_c2python_api as api

    log_dir = os.environ['TTP_LOG_PATH']
    for role in roles:
        if role == 'controller':
            ret = api.init_controller(-1, 2, False, False, False)
        else:
            if role == 'retry':
                invalid_dir = Path(log_dir) / 'file'
                invalid_dir.touch()
                os.environ['TTP_LOG_PATH'] = str(invalid_dir)
            ret = api.init_processor(0, 2, False, False, '', False, False, False)
            os.environ['TTP_LOG_PATH'] = log_dir
        if ret != 0:
            raise RuntimeError(f'{role} initialization failed with {ret}')


class TestNativeFileLogger(unittest.TestCase):
    def check_logs(self, mode, roles):
        with tempfile.TemporaryDirectory() as directory:
            env = dict(
                os.environ,
                TTP_LOG_PATH=directory,
                TTP_LOG_STDOUT='0',
                TTP_LOG_LEVEL='INFO',
                TTP_LOG_MODE=mode,
                TTP_ENABLE_STARTUP_HEARTBEAT_GUARD='1',
            )
            result = subprocess.run(
                [sys.executable, __file__, '--child', *roles],
                env=env,
                capture_output=True,
                text=True,
                timeout=20,
                check=False,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            logs = list(Path(directory).glob('ttp_log.log*'))
            self.assertEqual(len(logs), 1)
            content = logs[0].read_text(encoding='utf-8')
            self.assertEqual(content.count('TTP_ENABLE_STARTUP_HEARTBEAT_GUARD=1'), 1)
            self.assertIn('Init controller success', content)
            if 'processor' in roles:
                self.assertIn('processor:0 initialize success', content)
            if 'retry' in roles:
                self.assertIn('Create logger path failed', result.stderr)

    def test_shared_logger(self):
        for mode in ('PER_PROC', 'ONLY_ONE'):
            for roles in [('controller', 'controller'), ('processor', 'controller'), ('controller', 'processor')]:
                with self.subTest(mode=mode, roles=roles):
                    self.check_logs(mode, roles)

    def test_retry_after_initialization_error(self):
        for mode in ('PER_PROC', 'ONLY_ONE'):
            with self.subTest(mode=mode):
                self.check_logs(mode, ['retry', 'controller'])


if __name__ == '__main__':
    if sys.argv[1:2] == ['--child']:
        initialize(sys.argv[2:])
    else:
        unittest.main()
