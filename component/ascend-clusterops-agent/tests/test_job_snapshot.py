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
# ============================================================================

"""task_status: the task CR is the only status source; Pods only fill ``pods[]``."""

# pylint: disable=redefined-outer-name  # pytest fixtures are injected by parameter name

import logging

import pytest
from agent_core import query_api
from agent_core.datasources.query_context import QueryContext
from agent_core.datasources.gateway import SourceReadResult
from agent_core.query_schemas import JobQuery, QueryFailure
from agent_core.tools import task_status as task_status_module
from agent_core.tools.task_status import task_status
from fastapi import FastAPI
from fastapi.testclient import TestClient

JOB_UID = "uid-job"


class FakeGateway:
    """Hands out one task object per CRD plural plus a single namespace-wide Pod list."""

    def __init__(self, ctx, objects=None, pods=(), pods_result=None):
        self.ctx = ctx
        self.objects = dict(objects or {})
        self.pods = list(pods)
        self.pods_result = pods_result
        self.pod_reads = 0

    def _source_id(self):
        return self.ctx.next_source_id()

    def get_custom_object(self, group, version, plural, namespace, name):
        value = self.objects.get((plural, name))
        if isinstance(value, SourceReadResult):
            return value
        if value is None:
            return SourceReadResult(status="missing", source_id=self._source_id(), error_code="SOURCE_NOT_FOUND")
        return SourceReadResult(status="ok", source_id=self._source_id(), items=[value], observed=1)

    def list_pods(self, namespace=None):
        self.pod_reads += 1
        if self.pods_result is not None:
            return self.pods_result
        return SourceReadResult(
            status="ok" if self.pods else "empty", source_id=self._source_id(), items=list(self.pods)
        )


def acjob(uid=JOB_UID, conditions=(("Running", "True"),)):
    return {
        "metadata": {"uid": uid, "name": "train-a"},
        "status": {"conditions": [{"type": kind, "status": value} for kind, value in conditions]},
    }


def vcjob(uid=JOB_UID, phase="Running"):
    return {"metadata": {"uid": uid, "name": "train-a"}, "status": {"state": {"phase": phase}}}


def pod(name, uid, owner_uid=JOB_UID, phase="Running", waiting=None, init_waiting=None):
    metadata = {"name": name, "namespace": "default", "uid": uid}
    if owner_uid:
        metadata["ownerReferences"] = [{"controller": True, "uid": owner_uid, "name": "train-a"}]
    status = {"phase": phase}
    if waiting:
        status["containerStatuses"] = [{"state": {"waiting": {"reason": waiting}}}]
    if init_waiting:
        status["initContainerStatuses"] = [{"state": {"waiting": {"reason": init_waiting}}}]
    return {"metadata": metadata, "status": status}


def run(objects=None, pods=(), pods_result=None):
    request = JobQuery(job="train-a", namespace="default")
    ctx = QueryContext(request)
    ctx.gateway = FakeGateway(ctx, objects=objects, pods=pods, pods_result=pods_result)
    return task_status(request, ctx), ctx


@pytest.mark.parametrize(
    "conditions,expected",
    [
        ((("Running", "True"),), "running"),
        ((("Restarting", "True"),), "running"),
        ((("Created", "True"),), "pending"),
        ((("Succeeded", "True"),), "completed"),
        ((("Failed", "True"),), "failed"),
        ((("Running", "True"), ("Failed", "True")), "failed"),
        ((("Running", "False"),), "unknown"),
        ((), "unknown"),
    ],
)
def test_acjob_conditions_normalize_to_the_public_status(conditions, expected):
    result, _ = run(objects={("ascendjobs", "train-a"): acjob(conditions=conditions)})

    assert result.data.jobs[0].job_type == "acjob"
    assert result.data.jobs[0].status == expected
    assert result.status == ("partial" if expected == "unknown" else "ok")


# Local snapshot of the Volcano JobPhase enum (volcano.sh/apis batch/v1alpha1/job.go,
# v1.9/v1.12/v1.15). This guard keeps the mapping and this snapshot in sync; it cannot
# see upstream additions. An unmapped phase is logged as SOURCE_INVALID and falls back
# to unknown at runtime, which is the upstream-drift signal.
OFFICIAL_VCJOB_PHASES = {
    "Pending",
    "Aborting",
    "Aborted",
    "Running",
    "Restarting",
    "Completing",
    "Completed",
    "Terminating",
    "Terminated",
    "Failed",
}


@pytest.mark.parametrize(
    "phase,expected",
    [
        ("Pending", "pending"),
        ("Running", "running"),
        ("Restarting", "running"),
        ("Aborting", "running"),
        ("Completing", "completed"),
        ("Completed", "completed"),
        ("Failed", "failed"),
        ("Aborted", "failed"),
        ("Terminating", "failed"),
        ("Terminated", "failed"),
    ],
)
def test_vcjob_phase_normalizes_to_the_public_status(phase, expected):
    result, _ = run(objects={("jobs", "train-a"): vcjob(phase=phase)})

    assert result.data.jobs[0].job_type == "vcjob"
    assert result.data.jobs[0].status == expected
    assert result.status == ("partial" if expected == "unknown" else "ok")


def test_unrecognized_vcjob_phase_stays_unknown():
    result, _ = run(objects={("jobs", "train-a"): vcjob(phase="NotAJobPhase")})

    assert result.data.jobs[0].status == "unknown"
    assert result.status == "partial"


def test_unmapped_vcjob_phase_is_logged(caplog):
    with caplog.at_level(logging.WARNING):
        result, _ = run(objects={("jobs", "train-a"): vcjob(phase="NotAJobPhase")})

    assert result.data.jobs[0].status == "unknown"
    assert result.status == "partial"
    assert "SOURCE_INVALID" in caplog.text
    assert "unmapped Volcano Job phase 'NotAJobPhase'" in caplog.text


def test_vcjob_phase_map_stays_in_sync_with_local_snapshot():
    assert set(task_status_module._VCJOB_PHASES) == OFFICIAL_VCJOB_PHASES
    assert set(task_status_module._VCJOB_PHASES.values()) <= {
        "pending",
        "running",
        "completed",
        "failed",
    }


def test_pods_are_matched_by_controller_uid_deduplicated_and_sorted():
    pods = [
        pod("worker-1", "pod-b", phase="Succeeded"),
        pod("worker-0", "pod-a", phase="Running"),
        pod("worker-0", "pod-a", phase="Running"),  # same Pod seen twice: one record
        pod("old-worker", "pod-old", owner_uid="uid-previous", phase="Succeeded"),
        pod("unrelated", "pod-x", owner_uid=None, phase="Failed"),
    ]
    result, _ = run(objects={("ascendjobs", "train-a"): acjob()}, pods=pods)

    assert result.status == "ok"
    assert [(record.pod_name, record.status) for record in result.data.jobs[0].pods] == [
        ("worker-0", "running"),
        ("worker-1", "completed"),
    ]


@pytest.mark.parametrize("field", ["containerStatuses", "initContainerStatuses"])
def test_crash_loop_backoff_is_published_verbatim_for_a_running_pod(field):
    crashing = pod("worker-0", "pod-a", phase="Running")
    crashing["status"][field] = [{"state": {"waiting": {"reason": "CrashLoopBackOff"}}}]
    result, _ = run(objects={("ascendjobs", "train-a"): acjob()}, pods=[crashing])

    assert result.data.jobs[0].status == "running"  # the job status never carries a container reason
    assert result.data.jobs[0].pods[0].status == "CrashLoopBackOff"
    assert result.status == "ok"


def test_non_crash_waiting_reason_keeps_the_phase_status():
    pulling = pod("worker-0", "pod-a", phase="Pending", waiting="ImagePullBackOff")
    failed = pod("worker-1", "pod-b", phase="Failed")
    result, _ = run(objects={("ascendjobs", "train-a"): acjob()}, pods=[pulling, failed])

    assert [(record.pod_name, record.status) for record in result.data.jobs[0].pods] == [
        ("worker-0", "pending"),
        ("worker-1", "failed"),
    ]


def test_missing_task_object_is_target_not_found_and_never_reads_pods():
    request = JobQuery(job="train-a", namespace="default")
    ctx = QueryContext(request)
    ctx.gateway = FakeGateway(ctx)

    with pytest.raises(QueryFailure) as caught:
        task_status(request, ctx)

    error = caught.value
    assert error.code == "TARGET_NOT_FOUND"
    assert error.http_status == 404
    assert error.path == "job"
    assert error.message == "task default/train-a not found"
    assert ctx.gateway.pod_reads == 0


def test_a_name_matching_both_task_types_returns_all_tasks(caplog):
    caplog.set_level(logging.INFO, logger=task_status_module.__name__)
    result, ctx = run(
        objects={
            ("ascendjobs", "train-a"): acjob(uid="uid-acjob"),
            ("jobs", "train-a"): vcjob(uid="uid-vcjob", phase="Failed"),
        },
        pods=[
            pod("acjob-worker", "pod-a", owner_uid="uid-acjob", phase="Running"),
            pod("vcjob-worker", "pod-b", owner_uid="uid-vcjob", phase="Failed"),
        ],
    )

    assert result.status == "ok"
    assert [(job.job_type, job.status) for job in result.data.jobs] == [
        ("acjob", "running"),
        ("vcjob", "failed"),
    ]
    assert [[record.pod_name for record in job.pods] for job in result.data.jobs] == [
        ["acjob-worker"],
        ["vcjob-worker"],
    ]
    assert ctx.gateway.pod_reads == 1
    assert "matches 2 task objects" not in caplog.text


def test_multiple_task_objects_with_unknown_status_is_partial():
    result, _ = run(
        objects={
            ("ascendjobs", "train-a"): acjob(uid="uid-acjob"),
            ("jobs", "train-a"): vcjob(uid="uid-vcjob", phase="InPlaceRestarting"),
        }
    )

    assert result.status == "partial"
    assert [(job.job_type, job.status) for job in result.data.jobs] == [
        ("acjob", "running"),
        ("vcjob", "unknown"),
    ]


@pytest.mark.parametrize("failure", ["forbidden", "unavailable"])
def test_unreadable_other_task_type_still_reports_the_unique_hit_as_partial(failure):
    objects = {
        ("ascendjobs", "train-a"): acjob(),
        ("jobs", "train-a"): SourceReadResult(status=failure, source_id="s1", error_code="SOURCE_" + failure.upper()),
    }
    result, _ = run(objects=objects)

    assert result.status == "partial"
    assert [(job.job_type, job.status) for job in result.data.jobs] == [("acjob", "running")]


@pytest.mark.parametrize("failure", ["forbidden", "unavailable"])
def test_both_task_types_unreadable_is_partial_without_reading_pods(failure):
    objects = {
        ("ascendjobs", "train-a"): SourceReadResult(
            status=failure, source_id="s1", error_code="SOURCE_" + failure.upper()
        ),
        ("jobs", "train-a"): SourceReadResult(status=failure, source_id="s2", error_code="SOURCE_" + failure.upper()),
    }
    result, ctx = run(objects=objects, pods=[pod("worker-0", "pod-a", phase="Running")])

    assert result.status == "partial"
    assert result.data.jobs == []
    assert ctx.gateway.pod_reads == 0


def test_object_without_uid_keeps_status_but_withholds_pods():
    result, _ = run(
        objects={("ascendjobs", "train-a"): acjob(uid=None, conditions=(("Failed", "True"),))},
        pods=[pod("worker-0", "pod-a", phase="Running")],
    )

    assert result.status == "partial"
    assert result.data.jobs[0].job_type == "acjob"
    assert result.data.jobs[0].status == "failed"
    assert result.data.jobs[0].pods == []


def test_incomplete_pod_listing_keeps_observed_pods_and_is_partial():
    observed = pod("worker-0", "pod-a", phase="Running")
    pods_result = SourceReadResult(
        status="unavailable",
        source_id="s3",
        items=[observed],
        error_code="SOURCE_UNAVAILABLE",
        listing_complete=False,
        observed=1,
    )
    result, _ = run(objects={("ascendjobs", "train-a"): acjob()}, pods_result=pods_result)

    assert result.status == "partial"
    assert [(record.pod_name, record.status) for record in result.data.jobs[0].pods] == [("worker-0", "running")]


def test_http_exposes_only_public_job_fields(monkeypatch):
    request = JobQuery(job="train-a", namespace="default")
    ctx = QueryContext(request)
    ctx.gateway = FakeGateway(
        ctx,
        objects={("ascendjobs", "train-a"): acjob()},
        pods=[pod("worker-0", "pod-a", phase="Running")],
    )
    monkeypatch.setattr(query_api, "QueryContext", lambda *_args, **_kwargs: ctx)
    app = FastAPI()
    app.include_router(query_api.router)
    response = TestClient(app).post("/tools/task_status", json=request.model_dump())

    assert response.status_code == 200
    payload = response.json()
    assert payload["status"] == "ok"
    assert set(payload["data"]) == {"jobs"}
    assert payload["data"]["jobs"] == [
        {
            "namespace": "default",
            "job_name": "train-a",
            "job_type": "acjob",
            "status": "running",
            "pods": [{"pod_name": "worker-0", "status": "running"}],
        }
    ]


def test_http_multiple_task_objects_returns_all_tasks(monkeypatch):
    request = JobQuery(job="train-a", namespace="default")
    ctx = QueryContext(request)
    ctx.gateway = FakeGateway(
        ctx,
        objects={
            ("ascendjobs", "train-a"): acjob(uid="uid-acjob"),
            ("jobs", "train-a"): vcjob(uid="uid-vcjob", phase="Failed"),
        },
        pods=[
            pod("acjob-worker", "pod-a", owner_uid="uid-acjob", phase="Running"),
            pod("vcjob-worker", "pod-b", owner_uid="uid-vcjob", phase="Failed"),
        ],
    )
    monkeypatch.setattr(query_api, "QueryContext", lambda *_args, **_kwargs: ctx)
    app = FastAPI()
    app.include_router(query_api.router)
    response = TestClient(app).post("/tools/task_status", json=request.model_dump())

    assert response.status_code == 200
    payload = response.json()
    assert payload["status"] == "ok"
    assert [(job["job_type"], job["status"]) for job in payload["data"]["jobs"]] == [
        ("acjob", "running"),
        ("vcjob", "failed"),
    ]
    assert payload["data"]["jobs"][0]["pods"] == [{"pod_name": "acjob-worker", "status": "running"}]
    assert payload["data"]["jobs"][1]["pods"] == [{"pod_name": "vcjob-worker", "status": "failed"}]


def test_http_missing_task_is_404_target_not_found(monkeypatch):
    request = JobQuery(job="missing-job", namespace="training")
    ctx = QueryContext(request)
    ctx.gateway = FakeGateway(ctx)
    monkeypatch.setattr(query_api, "QueryContext", lambda *_args, **_kwargs: ctx)
    app = FastAPI()
    app.include_router(query_api.router)
    response = TestClient(app).post("/tools/task_status", json=request.model_dump())

    assert response.status_code == 404
    payload = response.json()
    assert payload["tool"] == "task_status"
    assert payload["status"] == "error"
    assert payload["data"] is None
    assert payload["errors"] == [
        {
            "code": "TARGET_NOT_FOUND",
            "source_id": None,
            "path": "job",
            "message": "task training/missing-job not found",
            "retryable": False,
        }
    ]
