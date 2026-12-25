/*
Copyright(C)2026. Huawei Technologies Co.,Ltd. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package defragmentation

import "time"

type MigrationStatus string

const (
	MigrationMigrating MigrationStatus = "Migrating"
	MigrationCompleted MigrationStatus = "Completed"
	MigrationFailed    MigrationStatus = "Failed"
)

// Keys, label and identity of the resource-optimization-invoke ConfigMap.
const (
	pinnedScheduleCMName      = "resource-optimization-invoke"
	pinnedScheduleCMNamespace = "volcano-system"
	enableLabel               = "mx-npu-superpod-optimize-consumer-cim"
	requestKey                = "request"
	responseKey               = "response"
)

// Migration timeout: the whole round must finish within 300s from its start.
const (
	defragMigrationTimeout = 300 * time.Second
)

// Migration request limits.
const (
	maxMigrationJobs       = 64
	maxMigrationPodsPerJob = 64
	maxPendingSessions     = 10
)

// Eviction reasons used by defragmentation.
const (
	evictReasonDefrag = "defragmentation"
)

// Response codes written into the ConfigMap response field.
const (
	responseOK     = 200
	responseFailed = 500
)

// MigrationJob is one request entry; it is read once and never written back.
type MigrationJob struct {
	JobID      string              `json:"JobID"`
	RaBlockSet []*RaBlockMigration `json:"raBlockSet"`
}

// RaBlockMigration groups source and target block info for a shard.
type RaBlockMigration struct {
	Source []*RaBlockInfo `json:"source"`
	Target []*RaBlockInfo `json:"target"`
}

// RaBlockInfo describes a single pod's location (source or target).
type RaBlockInfo struct {
	NodeName string `json:"nodeName"`
	NPUList  []int  `json:"npuList"`
	PodName  string `json:"podName"`
}

// DefragResponse is written into the response key when a run ends.
type DefragResponse struct {
	Code    int           `json:"code"`
	Details DefragDetails `json:"details"`
	Jobs    []JobResponse `json:"jobs,omitempty"`
}

// JobResponse is the result of one entry of the request.
type JobResponse struct {
	JobID      string              `json:"jobID"`
	Status     MigrationStatus     `json:"status"`
	RaBlockSet []*RaBlockMigration `json:"raBlockSet"`
	Details    DefragDetails       `json:"details"`
}

// DefragDetails provides human-readable result information.
type DefragDetails struct {
	Message string `json:"message"`
}

// jobContext is the in-memory state of one job in a round.
type jobContext struct {
	migration        *MigrationJob
	targetNodes      map[string]struct{}
	expectedPodCount int
	pendingSessions  int
	status           MigrationStatus
	failureReason    string
}
