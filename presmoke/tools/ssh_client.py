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
import logging
import shlex
import socket
from time import monotonic, sleep

import paramiko

from presmoke.set_env import SSH_LOG_LEVEL


RESULT_CODE = "rc"
INPUT_LIST = "input"
STD_OUT = "stdout"
STD_ERR = "stderr"


class ClassSsh:
    BASIC_WAIT_STR = "[>#]"
    MSG_TOO_LONG = "MSG_TOO_LONG"
    SSH_SERVER_TYPE_LINUX = "Linux"
    SSH_SERVER_TYPE_WINDOWS = "Windows"
    RESULT_MSG_MAX_LEN = 10000
    CMD_SENDONLY_FLAG = "sendonly"

    def __init__(self, ip, username, password, port=22, **kwargs):
        self.logger = logging.getLogger("ssh-mindcluster")
        logging_level = SSH_LOG_LEVEL
        logging.basicConfig(level=logging_level, format='%(asctime)s - %(name)s - %(levelname)s - %(message)s')
        self.ip = ip
        self.username = username
        self.password = password
        self.port = port
        self.linesep = '\n'
        self.__sshClient = None
        self.__channel = None
        self.sshServerType = ""
        self.DEFAULT_WAIT_STR = ClassSsh.BASIC_WAIT_STR

        self.RECV_TMOUT = False
        self.SEND_ONLY = False

        self.keyType = ""
        self.keyFile = ""
        if kwargs and len(kwargs) != 0:
            pass
        if not password and self.keyType == "":
            raise RuntimeError("no passwd")

    def redact(self, value):
        """Mask this connection's password in diagnostics only."""
        text = str(value)
        return text.replace(self.password, '***') if self.password else text

    def login(self, ssh_server_type=SSH_SERVER_TYPE_LINUX):
        self.sshServerType = ssh_server_type
        try:
            connectInfo = self.connect()
            self.__sshClient = connectInfo.get("client")
            self.__channel = connectInfo.get("channel")
            return connectInfo.get(STD_OUT)
        except Exception as exc:
            raise RuntimeError(f"SSH login failed for {self.ip}: {self.redact(exc)}") from None

    def connect(self):
        self.logger.info("Connect to %s", self.ip)
        auth = {"password": self.password} if self.password else {"key_filename": self.keyFile}
        max_attempts = 3
        attempt = 1
        while True:
            ssh = paramiko.SSHClient()
            ssh.set_missing_host_key_policy(paramiko.AutoAddPolicy())
            try:
                ssh.connect(
                    self.ip,
                    self.port,
                    self.username,
                    timeout=5,
                    banner_timeout=5,
                    auth_timeout=5,
                    look_for_keys=False,
                    **auth,
                )
                return {"client": ssh, "channel": None, "stdout": "Successfully connected"}
            except (OSError, EOFError, paramiko.SSHException) as exc:
                ssh.close()
                fatal = isinstance(exc, (paramiko.AuthenticationException, paramiko.BadHostKeyException))
                if fatal or attempt >= max_attempts:
                    raise
                self.logger.warning(
                    "SSH connection to %s failed (attempt %d/%d): %s. Retrying in 1s",
                    self.ip,
                    attempt,
                    max_attempts,
                    self.redact(exc),
                )
                attempt += 1
                sleep(1)

    def close(self):
        if self.__channel:
            self.__channel.shutdown(2)
            self.__channel.close()
        if self.__sshClient:
            self.__sshClient.close()
        self.__channel = None
        self.__sshClient = None

    @staticmethod
    def _read_result(channel, timeout):
        """Drain both streams so a full stderr buffer cannot block stdout."""
        out, err = bytearray(), bytearray()
        start = monotonic()
        while True:
            if timeout is not None and monotonic() - start >= timeout:
                raise socket.timeout()
            finished = channel.exit_status_ready()
            has_out = channel.recv_ready()
            has_err = channel.recv_stderr_ready()
            if not has_out and not has_err:
                if finished:
                    break
                sleep(0.05)
                continue
            if has_out:
                out.extend(channel.recv(32768))
            if has_err:
                err.extend(channel.recv_stderr(32768))

        return {
            RESULT_CODE: channel.recv_exit_status(),
            STD_OUT: out.decode("utf-8", "replace").strip(),
            STD_ERR: err.decode("utf-8", "replace").strip(),
        }

    def cmd(self, cmd_spec, timeout=60):
        """Reconnect before dispatch only. A failed read must never replay a command."""
        cmd_parts = cmd_spec.get("command", [])
        if not cmd_parts:
            return {RESULT_CODE: -1, STD_OUT: "", STD_ERR: "empty command"}

        cmdstr = " ".join(cmd_parts)
        directory = cmd_spec.get("directory", "")
        if directory:
            cmdstr = f"cd {shlex.quote(directory)} && {cmdstr}"

        self.logger.info("Sending ssh cmd(ip=%s): %s", self.ip, self.redact(cmdstr))
        try:
            transport = self.__sshClient.get_transport() if self.__sshClient else None
            if not transport or not transport.is_active():
                self.close()
                self.login()

            stdin, stdout, _ = self.__sshClient.exec_command(cmdstr, timeout=timeout)
            with stdout.channel as channel:
                for value in cmd_spec.get(INPUT_LIST, []):
                    if isinstance(value, str):
                        stdin.write(value if value.endswith("\n") else value + "\n")
                        stdin.flush()
                result = self._read_result(channel, timeout)
            if result[RESULT_CODE] != 0:
                self.logger.warning(
                    "cmd failed with rc=%d. stderr: %s", result[RESULT_CODE], self.redact(result[STD_ERR])
                )
            return result
        except socket.timeout:
            self.logger.error("cmd timeout after %ss: %s", timeout, self.redact(cmdstr))
            return {RESULT_CODE: -1, STD_OUT: "", STD_ERR: "TIMEOUT"}
        except Exception as exc:
            message = self.redact(exc) or type(exc).__name__
            self.logger.error("SSH command failed: %s", message)
            return {RESULT_CODE: -1, STD_OUT: "", STD_ERR: message}
