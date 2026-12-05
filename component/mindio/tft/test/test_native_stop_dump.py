# Copyright (c) Huawei Technologies Co., Ltd. 2026. All rights reserved.
# SPDX-License-Identifier: Apache-2.0
"""CPU regression for native STOP registration and dump replies. Run with the matching built TFT SDK."""

import ctypes
from contextlib import ExitStack
from pathlib import Path
import os
import socket
import subprocess
import tempfile
import threading
import unittest
from unittest.mock import patch

from mindio_ttp.controller_ttp import ttp_c2python_api as api


NATIVE_FIXTURE = r'''
#include <atomic>
#include "controller.h"

using namespace ock::ttp;

namespace {
std::atomic<int> bindResult{0};
std::atomic<int> abortResult{0};
std::atomic<int> bindCount{0};
std::atomic<int> abortCount{0};
std::atomic<int> replyStatus{-1};
}

extern "C" void ResetStops(int bind, int abort)
{
    bindResult = bind;
    abortResult = abort;
    bindCount = 0;
    abortCount = 0;
    replyStatus = -1;
}

extern "C" int BindDevice(int32_t) { ++bindCount; return bindResult.load(); }
extern "C" int AbortDevice(int32_t, uint32_t) { ++abortCount; return abortResult.load(); }
extern "C" int BindCount() { return bindCount.load(); }
extern "C" int AbortCount() { return abortCount.load(); }
extern "C" int ReplyStatus() { return replyStatus.load(); }

extern "C" int RequestDump()
{
    auto controller = Controller::GetInstance();
    auto engine = controller->engine_;
    engine->ReplyRegister(TTP_MSG_OP_CKPT_REPLY, [](const AccTcpRequestContext &ctx) {
        replyStatus.store(static_cast<const TTPReplyMsg *>(ctx.DataPtr())->status);
        return TTP_OK;
    });
    auto buffer = AccDataBuffer::Create(sizeof(CkptMsg) + 3 * sizeof(int32_t));
    auto *msg = static_cast<CkptMsg *>(buffer->DataPtrVoid());
    *msg = {};
    msg->num = 1;
    msg->step = 1;
    msg->sn = controller->actionSn_.fetch_add(1);
    msg->isTcpStoreOK = true;
    msg->ranks[0] = 0;  // group index
    msg->ranks[1] = 1;  // group size
    msg->ranks[2] = 0;  // rank
    std::vector<ActionInfo> actions{{TTP_MSG_OP_CKPT_SEND, buffer, {0}}};
    return engine->Process(ACTION_OP_SAVECKPT, actions, true, msg->sn);
}

extern "C" int RequestExit()
{
    return Controller::GetInstance()->DoNoDataAction({0}, TTP_MSG_OP_EXIT, ACTION_OP_EXIT, false);
}
'''


def build_fixture(build_dir):
    root = Path(__file__).resolve().parents[1]
    framework_lib = Path(api.__file__).resolve().parents[1] / 'framework_ttp/libttp_framework.so'
    source = build_dir / 'dump_fixture.cpp'
    source.write_text(NATIVE_FIXTURE, encoding='utf-8')
    binary = build_dir / 'dump_fixture.so'
    includes = [
        'src/csrc/framework/controller',
        'src/csrc/framework/processor',
        'src/csrc/framework',
        'src/csrc/common',
        'src/csrc/acc_links',
        'src/csrc/acc_links/common',
        'src/csrc/acc_links/security',
        'src/csrc/acc_links/under_api/openssl',
        'output/3rdparty/libboundscheck/include',
        'output/3rdparty/spdlog/include',
    ]
    subprocess.run(
        [
            'g++',
            '-std=c++17',
            '-D_GLIBCXX_USE_CXX11_ABI=0',
            '-fno-access-control',
            '-shared',
            '-fPIC',
            '-pthread',
            *(f'-I{root / path}' for path in includes),
            str(source),
            str(framework_lib),
            f'-Wl,-rpath,{framework_lib.parent}',
            '-o',
            str(binary),
        ],
        check=True,
    )
    return ctypes.CDLL(str(binary))


class NativeStopDumpTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cleanup = ExitStack()
        cls.addClassCleanup(cleanup.close)
        build_dir = cleanup.enter_context(tempfile.TemporaryDirectory(prefix='tft-native-stop-'))
        cls.native = build_fixture(Path(build_dir))
        cls.abort_addr = ctypes.cast(cls.native.AbortDevice, ctypes.c_void_p).value
        cls.bind_addr = ctypes.cast(cls.native.BindDevice, ctypes.c_void_p).value

    def setUp(self):
        env = patch.dict(os.environ, {'TTP_STOP_CLEAN_BEFORE_DUMP': '1'})
        env.start()
        self.addCleanup(env.stop)
        self.addCleanup(api.destroy_controller)
        self.assertEqual(api.init_processor(0, 1, False, False, '', True, False, False), 0)
        self.addCleanup(api.destroy_processor)

    def test_registration_timeout_bounds(self):
        for timeout_ms, expected in ((0, 1), (1, 0), (2_160_000, 0), (2_160_001, 1)):
            with self.subTest(timeout_ms=timeout_ms):
                self.assertEqual(
                    api.set_device_c_stop_callback(self.abort_addr, 3, timeout_ms, self.bind_addr), expected
                )

    def run_dump(self, bind_error, abort_error, expected, stop_clean=True):
        calls = []
        wait_results = []
        ready = threading.Event()

        def stop():
            calls.append('stop')
            return 0

        def clean():
            calls.append('clean')
            return 0

        def save(*_args):
            calls.append('save')
            return api.set_dump_status(0)

        def wait_for_actions():
            ready.set()
            wait_results.append(api.wait_next_action())
            if wait_results[-1] == 0:
                wait_results.append(api.wait_repair_action())

        os.environ['TTP_STOP_CLEAN_BEFORE_DUMP'] = '1' if stop_clean else '0'
        with socket.socket() as listener:
            listener.bind(('127.0.0.1', 0))
            port = listener.getsockname()[1]
        self.assertEqual(api.init_controller(0, 1, False, False, False), 0)
        self.assertEqual(api.start_controller('127.0.0.1', port, False, ''), 0)
        self.native.ResetStops(bind_error, abort_error)
        self.assertEqual(api.set_stop_device_callback(stop), 0)
        self.assertEqual(api.set_clean_device_callback(clean), 0)
        self.assertEqual(api.set_ckpt_callback(save), 0)
        self.assertEqual(api.set_exit_callback(lambda: None), 0)
        self.assertEqual(api.set_device_c_stop_callback(self.abort_addr, 3, 1000, self.bind_addr), 0)
        self.assertEqual(api.start_processor('127.0.0.1', port, '127.0.0.1'), 0)
        self.assertEqual(api.start_updating(1), 0)
        self.assertEqual(api.end_updating(1), 0)
        waiter = threading.Thread(target=wait_for_actions, daemon=True)
        waiter.start()
        self.assertTrue(ready.wait(timeout=5))
        before_exit = [0] if stop_clean and expected == 0 else []
        try:
            self.assertEqual(self.native.RequestDump(), expected)
            self.assertEqual(self.native.ReplyStatus(), expected)
            self.assertEqual(self.native.BindCount(), int(stop_clean))
            self.assertEqual(self.native.AbortCount(), int(stop_clean and not bind_error))
            self.assertEqual(calls, [] if expected else (['stop', 'clean', 'save'] if stop_clean else ['save']))
            self.assertEqual(wait_results, before_exit)
        finally:
            self.assertEqual(self.native.RequestExit(), 0)
            waiter.join(timeout=10)
        self.assertFalse(waiter.is_alive())
        self.assertEqual(wait_results, [*before_exit, 1])

    def test_device_binding_failure_replies_without_clean_or_save(self):
        self.run_dump(bind_error=1, abort_error=0, expected=1)

    def test_abort_failure_replies_without_clean_or_save(self):
        self.run_dump(bind_error=0, abort_error=1, expected=1)

    def test_stop_success_runs_clean_and_save(self):
        self.run_dump(bind_error=0, abort_error=0, expected=0)

    def test_disabled_stop_clean_still_saves(self):
        self.run_dump(bind_error=0, abort_error=0, expected=0, stop_clean=False)


if __name__ == '__main__':
    unittest.main()
