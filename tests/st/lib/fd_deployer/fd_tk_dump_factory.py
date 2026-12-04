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
"""fd-tk 预冒烟造数：按 fd-tk 采集器可识别的格式生成最小 dump 目录。"""

import html
import os
import re
import shutil
import zipfile
from pathlib import Path
from xml.sax.saxutils import escape

_SWITCH_NAME = "SW1"
_SWITCH_IP = "10.0.0.3"
_SWITCH_INTERFACE = "100GE1/0/1"
_ROOM_NAME = "RoomA"
_CABINET_ID = "CabA"


def _write(path: Path, content: str):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")


def make_bmc_ecc_dump(root) -> str:
    root = Path(root)
    _write(root / "dump_info" / "AppDump" / "bmc_network" / "network_info.txt", "IP Address : 10.0.0.2\n")
    _write(
        root / "dump_info" / "AppDump" / "frudata" / "fruinfo.txt",
        "FRU Device Description : Builtin FRU Device (FRUID 0, BMC)\nSystem Serial Number : BMC-SN-001\n",
    )
    _write(
        root / "dump_info" / "AppDump" / "event" / "sel.txt",
        "ID  | Generation Time     | Severity | Event Code | Status   | Event Description\n"
        "1   | 2026-01-01 10:00:00 | Major    | 0x80E18402 | Asserted | NPU Board1 NPU1-1 多Bit ECC故障，隔离行已满64\n",
    )
    return str(root)


def make_host_roce_dump(root) -> str:
    root = Path(root)
    _write(root / "npu_smi_log" / "npu_smi.log", "")
    _write(root / "hccn_log" / "optical.log", "")
    _write(root / "pcie_log" / "pcie.log", "")
    _write(
        root / "hccn_log" / "net_conf.log",
        "----- lldp -----\n"
        "id=0\n"
        "    Port ID TLV\n"
        "        Ifname: %s\n"
        "    System Name TLV\n"
        "        %s\n"
        "----- speed -----\n"
        "id=0\n"
        "    Speed: 400G Duplex: Full\n" % (_SWITCH_INTERFACE, _SWITCH_NAME),
    )
    return str(root)


def make_switch_dump(root, crc=False, snr=False, speed="100G") -> str:
    root = Path(root)
    content = (
        "<%s>display current-configuration\n"
        "#\n"
        "interface MEth0/0/0\n"
        " ip address %s 255.255.255.0\n"
        "#\n"
        "<%s>display interface brief\n"
        "Interface        PHY   Protocol  InUti  OutUti  inErrors  outErrors\n"
        "%s       up    up        0%%     0%%      0         0\n"
        "<%s>display interface %s\n"
        "%s current state : UP (ifindex: 1)\n"
        "Description: to host\n"
        "Port Mode: 100GE\n"
        "Speed: %s\n"
        "Duplex: Full\n"
    ) % (
        _SWITCH_NAME,
        _SWITCH_IP,
        _SWITCH_NAME,
        _SWITCH_INTERFACE,
        _SWITCH_NAME,
        _SWITCH_INTERFACE,
        _SWITCH_INTERFACE,
        speed,
    )
    if crc:
        content += (
            "<%s>display alarm active verbose\n"
            "AlarmId: 0x081300BC\n"
            "AlarmName: CRC error rising\n"
            "AlarmType: quality of service\n"
            "State : active\n"
            "Description: hwIfMonitorCrcErrorStatistics=100, hwIfMonitorCrcErrorThreshold=10, "
            "hwIfMonitorCrcErrorInterval=5, InterfaceName=%s\n" % (_SWITCH_NAME, _SWITCH_INTERFACE)
        )
    if snr:
        content += (
            "<%s>display interface hccs snr\n"
            "interfaceName   lane1   lane2   lane3   lane4   lane5   lane6   lane7   lane8\n"
            "--------------------------------------------------------------------------\n"
            "200GHL1/1/9     100000  120000  130000  140000  -       -       -       -\n"
            "--------------------------------------------------------------------------\n" % _SWITCH_NAME
        )
    _write(root / "switch.txt", content)
    return str(root)


def _column_name(index: int) -> str:
    name = ""
    index += 1
    while index:
        index, remainder = divmod(index - 1, 26)
        name = chr(ord("A") + remainder) + name
    return name


def _write_min_xlsx(path: Path, sheets):
    content_types = [
        '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>',
        '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">',
        '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>',
        '<Default Extension="xml" ContentType="application/xml"/>',
        '<Override PartName="/xl/workbook.xml" '
        'ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>',
    ]
    workbook_sheets = []
    workbook_rels = []
    sheet_files = []
    for index, (name, rows) in enumerate(sheets, 1):
        content_types.append(
            '<Override PartName="/xl/worksheets/sheet%d.xml" '
            'ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>' % index
        )
        workbook_sheets.append('<sheet name="%s" sheetId="%d" r:id="rId%d"/>' % (escape(name), index, index))
        workbook_rels.append(
            '<Relationship Id="rId%d" '
            'Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" '
            'Target="worksheets/sheet%d.xml"/>' % (index, index)
        )
        row_xml = []
        for row_index, row in enumerate(rows, 1):
            cells = []
            for column_index, value in enumerate(row):
                ref = "%s%d" % (_column_name(column_index), row_index)
                cells.append('<c r="%s" t="inlineStr"><is><t>%s</t></is></c>' % (ref, escape(str(value))))
            row_xml.append('<row r="%d">%s</row>' % (row_index, "".join(cells)))
        sheet_files.append(
            (
                "xl/worksheets/sheet%d.xml" % index,
                '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
                '<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">'
                "<sheetData>%s</sheetData></worksheet>" % "".join(row_xml),
            )
        )
    content_types.append("</Types>")

    path.parent.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as archive:
        archive.writestr("[Content_Types].xml", "".join(content_types))
        archive.writestr(
            "_rels/.rels",
            '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
            '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
            '<Relationship Id="rId1" '
            'Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" '
            'Target="xl/workbook.xml"/></Relationships>',
        )
        archive.writestr(
            "xl/workbook.xml",
            '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
            '<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" '
            'xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">'
            "<sheets>%s</sheets></workbook>" % "".join(workbook_sheets),
        )
        archive.writestr(
            "xl/_rels/workbook.xml.rels",
            '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
            '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
            "%s</Relationships>" % "".join(workbook_rels),
        )
        for name, xml in sheet_files:
            archive.writestr(name, xml)


def make_lld_config(root) -> str:
    root = Path(root)
    _write_min_xlsx(
        root / "LLD.xlsx",
        [
            (
                "灵衢L1网络对应关系",
                [
                    [
                        "服务器",
                        "机房名称",
                        "机柜编号",
                        "主机SN",
                        "L1名称",
                        "L1_IP",
                        "L1_SN",
                    ]
                ],
            ),
            (
                "灵衢L2网络对应关系",
                [
                    ["设备名", "机房名称", "机柜编号", "管理IP配置", "SN"],
                    [_SWITCH_NAME, _ROOM_NAME, _CABINET_ID, _SWITCH_IP, "SW-SN-001"],
                ],
            ),
        ],
    )
    return str(root)


def tk_tool_home(case_dir, installer_work_dir) -> Path:
    base = Path(case_dir) if os.name == "nt" else Path(installer_work_dir)
    return base / ".ascend-faultdiag-toolkit"


def reset_tk_state(tool_home):
    for sub_dir in ("cache/collect_cache", "report"):
        shutil.rmtree(Path(tool_home) / sub_dir, ignore_errors=True)


def latest_report_text(tool_home) -> str:
    reports = [path for path in (Path(tool_home) / "report").glob("*.xlsx") if not path.name.startswith("~$")]
    if not reports:
        return ""
    latest = max(reports, key=lambda path: path.stat().st_mtime)
    texts = []
    with zipfile.ZipFile(latest) as archive:
        for name in archive.namelist():
            if name.startswith("xl/worksheets/sheet") or name.endswith("sharedStrings.xml"):
                xml = archive.read(name).decode("utf-8", errors="replace")
                texts.extend(html.unescape(item) for item in re.findall(r"<t[^>]*>(.*?)</t>", xml, re.S))
    return "\n".join(texts)
