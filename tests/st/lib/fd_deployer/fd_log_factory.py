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
"""fd 预冒烟日志造数：在临时目录按需生成最小日志集，plog 作为训练时间基准。"""

from dataclasses import dataclass
from datetime import datetime, timedelta
from pathlib import Path

PLOG_PID = "1001"
DEVICE_ID = "0"


def _time_text(value: datetime) -> str:
    return value.strftime("%Y-%m-%d-%H:%M:%S.") + "%03d.%03d" % (value.microsecond // 1000, value.microsecond % 1000)


def _file_stamp(value: datetime) -> str:
    return value.strftime("%Y%m%d%H%M%S%f")[:17]


def _write(path: Path, lines) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return path


@dataclass(frozen=True)
class TrainingWindow:
    start: datetime = datetime(2026, 1, 1, 10, 0, 0)
    end: datetime = datetime(2026, 1, 1, 10, 10, 0)

    @property
    def event_time(self) -> datetime:
        return self.start + (self.end - self.start) / 2

    @property
    def plog_stamp(self) -> str:
        return _file_stamp(self.start)


def write_plog(root: Path, window: TrainingWindow, extra_lines=None) -> Path:
    pid = PLOG_PID
    plog_dir = root / "process_log" / "debug" / "plog"
    plog_lines = [
        "[INFO] HCCL(%s,python3):%s [hcom.cc:196][plog-%s] train start" % (pid, _time_text(window.start), pid),
    ]
    plog_lines.extend(extra_lines or [])
    plog_lines.append(
        "[INFO] HCCL(%s,python3):%s [hcom.cc:264][plog-%s] train end" % (pid, _time_text(window.end), pid)
    )
    _write(plog_dir / ("plog-%s_%s.log" % (pid, window.plog_stamp)), plog_lines)

    device_dir = root / "process_log" / "debug" / ("device-%s" % DEVICE_ID)
    _write(
        device_dir / ("device-%s_%s.log" % (pid, window.plog_stamp)),
        [
            "[INFO] RUNTIME(%s,python3):%s [device_handle.cc:100] device log start" % (pid, _time_text(window.start)),
            "[INFO] RUNTIME(%s,python3):%s [device_handle.cc:101] device log end" % (pid, _time_text(window.end)),
        ],
    )
    return root


def _event_plog_lines(window: TrainingWindow, message: str):
    line = "[ERROR] HCCL(%s,python3):%s [exchanger_network.cc:237]%s %s"
    return [line % (PLOG_PID, _time_text(window.event_time), PLOG_PID, message)]


def make_host_os(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    stamp = window.event_time.strftime("%b %d %H:%M:%S")
    _write(
        root / "host_log" / "messages",
        [
            "%s localhost kernel: [0.000000] Linux version 5.10.0" % (window.start.strftime("%b %d %H:%M:%S")),
            "%s localhost kernel: Out of memory: Killed process 1234 (python3)" % stamp,
            "%s localhost kernel: oom-kill:constraint=CONSTRAINT_NONE" % stamp,
        ],
    )
    _write(
        root / "host_log" / "dmesg",
        ["[%s] Out of memory: Killed process 1234 (python3)" % window.event_time.strftime("%Y-%m-%d %H:%M:%S")],
    )
    return root


def make_device(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window, _event_plog_lines(window, "device error"))
    device_root = root / "device_log" / "hisi_logs" / ("device-%s" % DEVICE_ID) / window.plog_stamp / "log"
    _write(
        device_root / ("device-%s.log" % DEVICE_ID),
        [
            "[ERROR] RUNTIME(%s,python3):%s [device_error_proc.cc:652]%s ProcessSdmaErrorInfo:"
            "The error from device(0), there is a sdma error, CQE status is 2."
            % (PLOG_PID, _time_text(window.event_time), PLOG_PID)
        ],
    )
    _write(
        device_root / "kernel.log",
        [
            "%s UDMA 0x100 ae 0x200, event type is 2, sub type is 3" % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
        ],
    )
    return root


def make_train(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    _write(
        root / "train_log" / "rank-0.txt",
        [
            "[%s] start train rank 0" % window.start.strftime("%Y-%m-%d %H:%M:%S"),
            "[%s] RuntimeError: NPU out of memory. Tried to allocate 2.00 GiB"
            % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
            "[%s] train end" % window.end.strftime("%Y-%m-%d %H:%M:%S"),
        ],
    )
    return root


def make_env_check(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    env_dir = root / "env_check"
    _write(
        env_dir / "npu_info_before.txt",
        [
            "NPU ID                 : 0",
            "Health Status          : OK",
            "Firmware Version       : 7.5.0",
        ],
    )
    _write(
        env_dir / "npu_info_after.txt",
        [
            "NPU ID                 : 0",
            "Health Status          : Warning",
            "Firmware Version       : 7.5.0",
        ],
    )
    return root


def make_dl_log(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    stamp = window.event_time.strftime("%Y-%m-%dT%H-%M-%S.000")
    _write(root / "dl_log" / "noded" / ("noded-%s.log" % stamp), ["E0001 noded heartbeat lost"])
    _write(
        root / "dl_log" / "devicePlugin" / ("devicePlugin-%s.log" % stamp),
        ["E0002 device plugin 1520 chip pcie error"],
    )
    _write(root / "dl_log" / "volcano-scheduler" / "volcano-scheduler.log", ["E0003 scheduler error"])
    return root


def make_mindie(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    _write(
        root / "mindie_log" / "mindie-0.log",
        [
            "%s - ERROR - AI_MINDIE_LLM_TEXTGENERATOR_19 PD disaggregation link setup failed"
            % window.event_time.strftime("%Y-%m-%d %H:%M:%S,%f")[:-3],
        ],
    )
    return root


def make_amct(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    _write(
        root / "amct_log" / "amct.log",
        ["%s ERROR amct quantize failed" % window.event_time.strftime("%Y-%m-%d %H:%M:%S,%f")[:-3]],
    )
    return root


def make_pymotor(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    _write(
        root / "pymotor_vllm_log" / "vllm-0.log",
        [
            "%s - INFO - NPU threshold config invalid, virtual inference disabled"
            % window.event_time.strftime("%Y-%m-%d %H:%M:%S,%f")[:-3],
        ],
    )
    return root


def make_mmc(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    # 命中 MEMCACHE-002：batch get lease expired
    _write(
        root / "pymotor_vllm_log" / "MF-GEN-001" / "mmc-001.log",
        [
            "%s - INFO - mmc meta server start" % window.start.strftime("%Y-%m-%d %H:%M:%S,%f")[:-3],
            "%s - ERROR - batch get lease expired, key: kv_cache_test"
            % window.event_time.strftime("%Y-%m-%d %H:%M:%S,%f")[:-3],
        ],
    )
    return root


def make_bmc_dump(root: Path, window: TrainingWindow) -> Path:
    bmc_root = root / "bmc_log"
    _write(
        bmc_root / "AppDump" / "sel.txt",
        [
            "1 | %s | 2026-01-01 10:05:00 | 0x56000003 | Asserted | "
            "NPU health critical, Error Code 0x80e01801, NpuBoard1" % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
        ],
    )
    _write(
        bmc_root / "AppDump" / "fdm_log",
        [
            "Error Log Number] 1",
            "Time: %s" % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
            "Socket: NPU1",
            "Module: HBM",
            "HAM: NpuBoard1",
            "dmc_rdata_main_error",
            "dmc_rdata_mirror_error",
        ],
    )
    _write(bmc_root / "DeviceDump" / "device_info.txt", ["device-0 health status: OK"])
    _write(bmc_root / "LogDump" / "bmc.log", ["bmc log start", "bmc log end"])
    return root


def make_lcne(root: Path, window: TrainingWindow) -> Path:
    # LCNE 采集器只识别 log.log / diag.log / log_1_<ts>.log 等固定文件名
    _write(
        root / "lcne_log" / "log.log",
        [
            "%s %%LINK-3-UPDOWN: Interface 400GE1/0/1, changed state to down"
            % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
            "%s %%PHY-4-SNR: Port 400GE1/0/1 media snr abnormal" % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
        ],
    )
    return root


def make_ub(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window, _event_plog_lines(window, "UB link timeout"))
    device_root = root / "device_log"
    _write(
        device_root / "hisi_logs" / ("device-%s" % DEVICE_ID) / window.plog_stamp / "log" / "kernel.log",
        [
            "%s UDMA 0x100 ae 0x200, event type is 2, sub type is 3" % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
        ],
    )
    _write(
        device_root / "ub_info" / "dev-os-0" / "ubctl" / window.plog_stamp / "ubctl_log.txt",
        [
            '"Command: ubctl -c 0 -d 0 -m dump -p 2"',
            "rc_full_queue_cnt: 0x1",
            '"Command: ubctl -c 0 -d 0 -m dump -p 3"',
            "rc_full_queue_cnt: 0x1",
        ],
    )
    return root


def make_lost_card(root: Path, window: TrainingWindow) -> Path:
    make_bmc_dump(root, window)
    write_plog(root, window, _event_plog_lines(window, "device lost"))
    _write(
        (root / "bmc_log" / "AppDump" / "sel.txt"),
        [
            "1 | %s | 2026-01-01 10:05:00 | 0x56000005 | Asserted | "
            "NPU connection has been lost, NpuBoard1" % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
        ],
    )
    _write(
        root / "device_log" / "hisi_logs" / ("device-%s" % DEVICE_ID) / window.plog_stamp / "log" / "kernel.log",
        [
            "%s Kernel panic - not syncing: Fatal machine check" % window.event_time.strftime("%Y-%m-%d %H:%M:%S"),
        ],
    )
    return root


def make_perf(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    worker = root / "worker-0"
    times = [(window.start + timedelta(seconds=30 * index)).strftime("%Y-%m-%d %H:%M:%S") for index in range(6)]
    _write(
        worker / "nad_clean.csv",
        ["time,dev_id,power,freq,temp,rated_freq,aicore_rate"] + ["%s,0,100,800,60,1000,80" % item for item in times],
    )
    _write(
        worker / "process_1001.csv",
        ["time,pid,rss,cpu,cpu_affinity"] + ["%s,1001,1024,99.5,0-3" % item for item in times],
    )
    _write(
        worker / "mem_used.csv",
        ["time,mem_used"] + ["%s,2048" % item for item in times],
    )
    return root


def make_supernode(root: Path, window: TrainingWindow) -> Path:
    write_plog(root, window)
    make_bmc_dump(root, window)
    make_lcne(root, window)
    _write(
        root / "host_log" / "messages",
        [
            "%s localhost kernel: NPU link down" % window.event_time.strftime("%b %d %H:%M:%S"),
        ],
    )
    return root


_BUILDERS = {
    "host_os": make_host_os,
    "device": make_device,
    "train": make_train,
    "env": make_env_check,
    "dl": make_dl_log,
    "mindie": make_mindie,
    "amct": make_amct,
    "pymotor": make_pymotor,
    "mmc": make_mmc,
    "bmc": make_bmc_dump,
    "lcne": make_lcne,
    "ub": make_ub,
    "lost_card": make_lost_card,
    "perf": make_perf,
    "supernode": make_supernode,
}


def build(kind: str, root: Path, window: TrainingWindow = None) -> Path:
    if kind not in _BUILDERS:
        raise ValueError("unsupported log kind: %s" % kind)
    root = Path(root)
    root.mkdir(parents=True, exist_ok=True)
    return _BUILDERS[kind](root, window or TrainingWindow())
