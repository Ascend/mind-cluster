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

import (
	"fmt"
	"strings"
	"time"

	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

// DefragHandler manages migration rounds in scheduler memory.
type DefragHandler struct {
	run         []*jobContext
	runDeadline time.Time
	faultHandle plugin.FaultHandler
	evictFn     func(*framework.Session, *api.TaskInfo, string) error
	targetNodes map[string]map[string]struct{}
}

func (dh *DefragHandler) evictTask(ssn *framework.Session, task *api.TaskInfo, reason string) error {
	if dh.evictFn != nil {
		return dh.evictFn(ssn, task, reason)
	}
	return ssn.Evict(task, reason)
}

func NewHandler(faultHandle plugin.FaultHandler) *DefragHandler {
	return &DefragHandler{
		faultHandle: faultHandle,
		targetNodes: make(map[string]map[string]struct{}),
	}
}

func (dh *DefragHandler) Execute(env *plugin.ScheduleEnv, ssn *framework.Session) error {
	if dh == nil || ssn == nil || env == nil {
		return fmt.Errorf("defrag handler not enabled or ssn/env is nil: %s", util.ArgumentError)
	}
	if dh.run == nil {
		dh.startRun(env, ssn)
		return nil
	}
	dh.advanceRun(env, ssn)
	return nil
}

func (dh *DefragHandler) PreStopAction(env *plugin.ScheduleEnv) error {
	return nil
}

// CheckNodeNPUByTask rejects nodes outside the target node set of a migrating job.
func (dh *DefragHandler) CheckNodeNPUByTask(task *api.TaskInfo, nodeName string) error {
	targetNodes, ok := dh.targetNodes[string(task.Job)]
	if !ok {
		return nil
	}
	if _, allowed := targetNodes[nodeName]; allowed {
		klog.V(util.LogDebugLev).Infof("defrag: task %s allowed on migration target node %s",
			task.Name, nodeName)
		return nil
	}
	klog.V(util.LogDebugLev).Infof("defrag: task %s rejected on node %s outside the migration target node set",
		task.Name, nodeName)
	return fmt.Errorf("node %s is outside the migration target node set", nodeName)
}

// setMigrationSet publishes an immutable copy of one job's target node set.
func (dh *DefragHandler) setMigrationSet(jobID string, targetNodes map[string]struct{}) {
	nodes := make(map[string]struct{}, len(targetNodes))
	for name := range targetNodes {
		nodes[name] = struct{}{}
	}
	dh.targetNodes[jobID] = nodes
	klog.V(util.LogInfoLev).Infof("defrag: migration target node set installed for job %s, %d nodes",
		jobID, len(nodes))
}

func (dh *DefragHandler) clearMigrationSet(jobID string) {
	_, existed := dh.targetNodes[jobID]
	delete(dh.targetNodes, jobID)
	if existed {
		klog.V(util.LogInfoLev).Infof("defrag: migration set cleared for job %s", jobID)
	}
}

// advanceJob advances one job of the round and releases its constraint once done.
func (dh *DefragHandler) advanceJob(env *plugin.ScheduleEnv, ssn *framework.Session, jc *jobContext) {
	dh.reconcileMigration(env, ssn, jc)
	if jc.isTerminal() {
		dh.clearMigrationSet(jc.migration.JobID)
	}
}

// migrationExpired reports whether the whole round has outlived its lease.
func migrationExpired(deadline time.Time) bool {
	return !deadline.IsZero() && time.Now().After(deadline)
}

func (dh *DefragHandler) reconcileMigration(env *plugin.ScheduleEnv, ssn *framework.Session, jc *jobContext) {
	jobInfo, ok := ssn.Jobs[api.JobID(jc.migration.JobID)]
	if !ok {
		klog.V(util.LogWarningLev).Infof("defrag: job %s not found in session", jc.migration.JobID)
		return
	}

	// When the target set is no longer usable the constraint is released and
	// the job falls back to the original scheduling policy.
	if err := validateNodeSet(env, jc.targetNodes); err != nil {
		klog.V(util.LogErrorLev).Infof("defrag: target node validation failed during migration of job %s: %v",
			jc.migration.JobID, err)
		dh.failMigration(jc, fmt.Sprintf("target node validation failed: %v", err))
		return
	}

	pending, err := evaluatePlacement(jc, jobInfo)
	if err != nil {
		if pending {
			jc.pendingSessions++
			if jc.pendingSessions >= maxPendingSessions {
				klog.V(util.LogWarningLev).Infof("defrag: job %s has been unschedulable for %d consecutive sessions",
					jc.migration.JobID, jc.pendingSessions)
				dh.failMigration(jc, fmt.Sprintf("unschedulable pending timeout after %d sessions",
					maxPendingSessions))
				return
			}
		} else {
			jc.pendingSessions = 0
		}
		klog.V(util.LogDebugLev).Infof("defrag: job %s migration not complete yet: %v", jc.migration.JobID, err)
		return
	}
	jc.status = MigrationCompleted
	klog.V(util.LogInfoLev).Infof("defrag: job %s migration completed successfully", jc.migration.JobID)
}

func (dh *DefragHandler) failMigration(jc *jobContext, reason string) {
	jc.status = MigrationFailed
	appendFailureReason(jc, reason)
	appendFailureReason(jc, "defragmentation abandoned, fallback to original scheduling strategy")
	dh.clearMigrationSet(jc.migration.JobID)
	klog.V(util.LogWarningLev).Infof(
		"defrag: fallback strategy executed for job %s, constraint released: %s",
		jc.migration.JobID, jc.failureReason)
}

func (jc *jobContext) isTerminal() bool {
	return jc.status == MigrationCompleted || jc.status == MigrationFailed
}

func allTerminal(jobs []*jobContext) bool {
	for _, jc := range jobs {
		if !jc.isTerminal() {
			return false
		}
	}
	return true
}

func appendFailureReason(jc *jobContext, reason string) {
	if reason == "" || strings.Contains(jc.failureReason, reason) {
		return
	}
	if jc.failureReason != "" {
		jc.failureReason += "; "
	}
	jc.failureReason += reason
}

func checkConflictWithFaultReschedule(fh plugin.FaultHandler) bool {
	if fh == nil {
		return false
	}
	checker, ok := fh.(plugin.FaultJobConflictChecker)
	if !ok {
		return false
	}
	return checker.HasActiveFaultJobs()
}
