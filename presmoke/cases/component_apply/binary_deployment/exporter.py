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

import secrets
import socket
import subprocess
import time


def _free_port():
    # Both exporters accept ports from 1025 to 40000.
    with socket.socket() as listener:
        for _ in range(20):
            port = 20000 + secrets.randbelow(20000)
            try:
                listener.bind(('127.0.0.1', port))
                return port
            except OSError:
                continue
    raise RuntimeError('No free port for the exporter')


def _wait_for_listener(client, process, port):
    """Require the same child to own the listening socket on two consecutive checks."""
    deadline = time.monotonic() + 60
    listening = False
    while time.monotonic() < deadline:
        if process.poll() is not None:
            raise AssertionError(f'Exporter exited during startup with code {process.returncode}')
        sockets = client.run_checked(['ss', '-H', '-ltnp', f'sport = :{port}'], timeout=5)
        owns_port = f'pid={process.pid},' in sockets
        if listening and owns_port and process.poll() is None:
            return
        listening = owns_port
        time.sleep(1)
    raise AssertionError(f'Exporter PID {process.pid} did not keep port {port} listening within 60s')


def check_exporter(client, binary, *options):
    """Keep a handle to the local process so only this test's exporter is stopped."""
    port = _free_port()
    command = [str(binary), f'-port={port}', '-enable-healthz=false', *options]
    with subprocess.Popen(command, cwd=binary.parent) as process:
        try:
            _wait_for_listener(client, process, port)
        finally:
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
