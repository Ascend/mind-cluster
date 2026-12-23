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

"""Explicit node target existence validation for the node-scoped query tools.

A requested node that is not a Node object of this cluster is a request problem, not a
coverage gap:

* every requested node missing -> the query has no target at all, so it fails with
  ``TARGET_NOT_FOUND`` / HTTP 404 and the message
  ``all requested nodes were not found: node <name>[,<name>...] not found``;
* only some requested nodes missing -> the surviving nodes are still answered, the result
  is marked ``partial`` and one ``TARGET_NOT_FOUND`` issue carries
  ``node <name>[,<name>...] not found``.

Existence means "visible as a Node to agent-core". If the Node list itself cannot be read
completely, existence cannot be asserted: ``node_scope_known`` is set to ``False`` so the
caller withholds node data instead of trusting stale ConfigMap node keys.
"""

from __future__ import annotations

import logging
from typing import List, Optional, Set

from agent_core.datasources.query_context import QueryContext, get_gateway
from agent_core.http_status import HttpStatus
from agent_core.query_schemas import QueryFailure, QueryIssue

logger = logging.getLogger(__name__)

ALL_NODES_MISSING = "all requested nodes were not found"


def visible_node_names(gateway) -> Optional[Set[str]]:
    """Return the Node names visible to agent-core, or None when they cannot be listed.

    Full-cluster node queries must treat this set as the authoritative node universe:
    a node key read from a ConfigMap is not enough to prove that the node still exists.
    ``None`` means the listing is unavailable or incomplete, so existence cannot be
    asserted; callers decide whether to withhold node data or fall back to best effort.
    """
    result = gateway.list_nodes(None)
    if not result.ok or not result.listing_complete:
        return None
    names = {(item.get("metadata") or {}).get("name") or "" for item in result.items}
    names.discard("")
    return names


def _missing_nodes_message(names: List[str]) -> str:
    return f"node {','.join(names)} not found"


def validate_target_nodes(ctx: QueryContext) -> List[QueryIssue]:
    """Validate explicitly requested nodes and return one issue naming missing nodes.

    Raises ``QueryFailure`` when every requested node is missing. When only some are
    missing, the missing nodes are removed from ``ctx.requested_nodes`` so no source is
    read for them, and the caller must publish ``partial`` together with this issue.
    ``node=None`` (full cluster) and ``node=[]`` (explicit empty scope) are not validated.
    """
    requested = ctx.requested_nodes
    if not requested:
        return []
    ctx.node_scope_known = True
    result = get_gateway(ctx).list_nodes(None)
    if not result.ok or not result.listing_complete:
        # "Cannot determine" is not "not found": a node-scoped handler must not fall back
        # to stale ConfigMap node keys when existence cannot be asserted.
        ctx.node_scope_known = False
        logger.warning(
            "node target validation unavailable: node listing status=%s complete=%s",
            result.status,
            result.listing_complete,
        )
        return []
    present = {(item.get("metadata") or {}).get("name") or "" for item in result.items}
    missing = [name for name in requested if name not in present]
    if not missing:
        return []
    if len(missing) == len(requested):
        detail = _missing_nodes_message(missing)
        raise QueryFailure(
            "TARGET_NOT_FOUND",
            f"{ALL_NODES_MISSING}: {detail}",
            http_status=HttpStatus.NOT_FOUND,
            path="node",
        )
    ctx.requested_nodes = [name for name in requested if name not in missing]
    return [QueryIssue(code="TARGET_NOT_FOUND", path="node", message=_missing_nodes_message(missing))]
