#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026 Huawei Technologies Co., Ltd
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================

"""Parser for the ClusterD node summary: cluster-info-node-cm (health and node faults)."""

from __future__ import annotations

import json
from typing import Any, Dict, List, Optional, Tuple

from agent_core.datasources.cm_documents import iter_cm_documents
from agent_core.datasources.faults import build_fault_details
from agent_core.datasources.utils import node_from_cm_name, split_csv, timestamp_value
from agent_core.query_schemas import DeviceFaultRecord, QueryIssue

NODE_CM_PREFIX = "mindx-dl-nodeinfo-"


def node_summary_is_empty(items: List[Dict[str, Any]]) -> bool:
    """Whether cluster-info-node-cm carries no node record at all.

    ClusterD writes an empty shard value when it has no node-level fact to report (noded
    deletes a healthy, fault-free node's ``mindx-dl-nodeinfo-<node>`` CM, so nothing reaches
    the summary). That is the cleared-shard encoding used by
    ``decode_json_string(..., allow_empty=True)``, i.e. the normal "no node-level fault"
    state rather than a read or parse failure.

    A payload with any content -- invalid JSON, a list, ``null``, ``{}``, or a node entry
    with an unusable ``NodeStatus`` -- is not empty: its parse result and the status it
    implies stay unchanged.
    """
    for item in items:
        data = item.get("data") or {}
        for value in data.values():
            if not isinstance(value, str) or value.strip():
                return False
    return True


def _add_issue(issues: Optional[List[QueryIssue]], source_id: Optional[str], path: Optional[str], message: str) -> None:
    """Record one source-format issue without changing the caller's control flow."""
    if issues is None:
        return
    issues.append(QueryIssue(code="SOURCE_INVALID", source_id=source_id, path=path, message=message))


def _as_text(
    value: Any,
    field: str,
    issues: Optional[List[QueryIssue]],
    source_id: Optional[str],
    path: Optional[str],
) -> Optional[str]:
    """Return a trimmed non-empty string, or ``None`` after recording why it was unusable."""
    if value is None:
        return None
    if not isinstance(value, str):
        _add_issue(issues, source_id, path, f"{field} is {type(value).__name__}, expected a string")
        return None
    text = value.strip()
    if not text:
        _add_issue(issues, source_id, path, f"{field} is empty")
        return None
    return text


def _decode_fault_list(
    raw: Any,
    issues: Optional[List[QueryIssue]] = None,
    source_id: Optional[str] = None,
    path: Optional[str] = None,
) -> Tuple[List[Any], bool]:
    """Return ``(items, readable)`` for a FaultDevList value.

    ``readable`` separates "no node-level fault" (missing, ``null``, ``[]``) from "present
    but unusable" (scalar, object, blank or non-array string). A JSON-encoded array string
    is decoded once and kept, so a double-encoded producer value is not silently lost.
    """
    if raw is None:
        return [], True
    if isinstance(raw, list):
        return raw, True
    if not isinstance(raw, str):
        _add_issue(issues, source_id, path, f"FaultDevList is {type(raw).__name__}, expected an array")
        return [], False
    text = raw.strip()
    if not text:
        _add_issue(issues, source_id, path, "FaultDevList is an empty string")
        return [], False
    try:
        decoded = json.loads(text)
    except ValueError:
        _add_issue(issues, source_id, path, "FaultDevList is a string and not valid JSON")
        return [], False
    if not isinstance(decoded, list):
        _add_issue(issues, source_id, path, "FaultDevList string does not decode to an array")
        return [], False
    _add_issue(issues, source_id, path, "FaultDevList was encoded as a JSON string; decoded")
    return decoded, True


def fault_list_is_readable(raw: Any) -> bool:
    """Whether ``FaultDevList`` can be read as an array (used by the health completeness gate)."""
    _, readable = _decode_fault_list(raw)
    return readable


def parse_node_cm(
    items: List[Dict[str, Any]], issues: List[QueryIssue], source_id: str = ""
) -> Dict[str, Dict[str, Any]]:
    """Decode cluster-info-node-cm into node -> {fault_dev_list, node_status, update_time}."""
    out: Dict[str, Dict[str, Any]] = {}
    for name, source, decoded in iter_cm_documents(items, issues, source_id):
        if "FaultDevList" in decoded or "NodeStatus" in decoded:
            node = node_from_cm_name(str(decoded.get("CmName") or name), (NODE_CM_PREFIX,))
            out[node] = {
                "fault_dev_list": decoded.get("FaultDevList"),
                "node_status": decoded.get("NodeStatus"),
                "update_time": decoded.get("UpdateTime"),
            }
            continue
        for key, value in decoded.items():
            if not isinstance(value, dict):
                continue
            node = node_from_cm_name(str(key), (NODE_CM_PREFIX,))
            cm_name = value.get("CmName") or key
            if isinstance(cm_name, str) and cm_name.startswith(NODE_CM_PREFIX):
                node = node_from_cm_name(cm_name, (NODE_CM_PREFIX,))
            out[node] = {
                "fault_dev_list": value.get("FaultDevList"),
                "node_status": value.get("NodeStatus"),
                "update_time": value.get("UpdateTime"),
            }
    return out


def parse_node_faults(
    node_info: Dict[str, Any],
    issues: Optional[List[QueryIssue]] = None,
    source_id: Optional[str] = None,
    path: Optional[str] = None,
) -> List[DeviceFaultRecord]:
    """Build public node-level device records from ``FaultDevList[]``.

    An unreadable container yields no records and records a ``SOURCE_INVALID`` issue; a
    non-object element is skipped and recorded. ``DeviceType``/``FaultLevel`` are trimmed
    and non-string or blank values become ``None`` instead of failing response construction.
    """
    fault_dev_list, readable = _decode_fault_list(node_info.get("fault_dev_list"), issues, source_id, path)
    if not readable:
        return []

    updated = timestamp_value(node_info.get("update_time"), "ms", semantics="node_update_time")
    last_time = updated.utc if updated.utc is not None else None
    records: List[DeviceFaultRecord] = []
    for raw in fault_dev_list:
        if not isinstance(raw, dict):
            _add_issue(issues, source_id, path, f"FaultDevList item is {type(raw).__name__}, expected an object")
            continue
        device_type = _as_text(raw.get("DeviceType"), "DeviceType", issues, source_id, path)
        fault_level = _as_text(raw.get("FaultLevel"), "FaultLevel", issues, source_id, path)
        details = build_fault_details(split_csv(raw.get("FaultCode")), fault_level, last_time)
        device_id = raw.get("DeviceId")
        records.append(
            DeviceFaultRecord(
                device_id="" if device_id in (None, "") else str(device_id),
                device_type=device_type.lower() if device_type else None,
                chip_type=None,
                fault_type=device_type,
                faults=details,
                superpod=None,
            )
        )
    return records
