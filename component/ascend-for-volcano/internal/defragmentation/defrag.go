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
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

func (dh *DefragHandler) startRun(env *plugin.ScheduleEnv, ssn *framework.Session) {
	startCMInformer(env.FrameAttr.KubeClient)
	cm, err := loadDefragConfigMap(env.FrameAttr.KubeClient)
	if err != nil {
		klog.V(util.LogDebugLev).Infof("defrag: no migration request to start: %v", err)
		return
	}
	if cm.Labels[enableLabel] != "true" {
		return
	}
	if parseDefragResponse(cm) != nil {
		klog.V(util.LogInfoLev).Infof("defrag: request was already handled, disabling it")
		if err := disableDefragRequest(env); err != nil {
			klog.V(util.LogWarningLev).Infof("defrag: disable handled request failed: %v", err)
		}
		return
	}
	jobs, err := parseMigrationJobs(cm, env)
	if err != nil {
		rejectRequest(env, nil, err)
		return
	}
	if checkConflictWithFaultReschedule(dh.faultHandle) {
		klog.V(util.LogInfoLev).Infof("defrag: fault rescheduling in progress, migration yields")
		return
	}
	run, err := prepareRound(env, ssn, jobs)
	if err != nil {
		rejectRequest(env, run, err)
		return
	}
	for _, jc := range run {
		dh.setMigrationSet(jc.migration.JobID, jc.targetNodes)
	}
	dh.run = run
	dh.runDeadline = time.Now().Add(defragMigrationTimeout)
	for _, jc := range run {
		dh.evictJobPods(ssn, jc)
	}
	klog.V(util.LogInfoLev).Infof("defrag: started migration round with %d jobs", len(run))
}

// prepareRound validates every entry, builds plans and checks node placement.
func prepareRound(env *plugin.ScheduleEnv, ssn *framework.Session,
	jobs []*MigrationJob) ([]*jobContext, error) {
	run := make([]*jobContext, 0, len(jobs))
	for _, job := range jobs {
		run = append(run, &jobContext{migration: job, status: MigrationMigrating})
	}
	if err := validateRun(env, ssn, run); err != nil {
		return run, err
	}
	if err := prepareRunPlans(ssn, run); err != nil {
		return run, err
	}
	if err := validateRunPlacement(env, run); err != nil {
		return run, err
	}
	return run, nil
}

// rejectRequest writes failure without installing pins or evicting pods.
func rejectRequest(env *plugin.ScheduleEnv, run []*jobContext, err error) {
	klog.V(util.LogErrorLev).Infof("defrag: migration request rejected, nothing was evicted: %v", err)
	if writeErr := writeDefragResponse(env, buildRejectResponse(run, err)); writeErr != nil {
		klog.V(util.LogErrorLev).Infof("defrag: write rejection response failed: %v", writeErr)
	}
}

// advanceRun moves every unfinished job of the running round one step forward.
func (dh *DefragHandler) advanceRun(env *plugin.ScheduleEnv, ssn *framework.Session) {
	if !allTerminal(dh.run) {
		if migrationExpired(dh.runDeadline) {
			dh.timeoutRun(env)
			return
		}
		if reason := abortReason(env); reason != "" {
			dh.abortRun(env, reason)
			return
		}
		for _, jc := range dh.run {
			if !jc.isTerminal() {
				dh.advanceJob(env, ssn, jc)
			}
		}
	}
	if allTerminal(dh.run) {
		dh.finishRun(env)
	}
}

// timeoutRun fails every unfinished job once the round lease expires and closes
// the round immediately.
func (dh *DefragHandler) timeoutRun(env *plugin.ScheduleEnv) {
	klog.V(util.LogWarningLev).Infof("defrag: migration round timed out after %v", defragMigrationTimeout)
	for _, jc := range dh.run {
		if jc.isTerminal() {
			continue
		}
		dh.failMigration(jc, "migration timeout")
	}
	dh.finishRun(env)
}

func abortReason(env *plugin.ScheduleEnv) string {
	cm, err := loadDefragConfigMap(env.FrameAttr.KubeClient)
	if err != nil {
		klog.V(util.LogDebugLev).Infof("defrag: migration request is not readable, the round continues: %v", err)
		return ""
	}
	if cm.Labels[enableLabel] == "true" {
		return ""
	}
	return fmt.Sprintf("migration aborted: label %s is no longer true", enableLabel)
}

func (dh *DefragHandler) abortRun(env *plugin.ScheduleEnv, reason string) {
	klog.V(util.LogWarningLev).Infof("defrag: %s", reason)
	for _, jc := range dh.run {
		if jc.isTerminal() {
			continue
		}
		dh.clearMigrationSet(jc.migration.JobID)
		jc.status = MigrationFailed
		appendFailureReason(jc, reason)
	}
	dh.finishRun(env)
}

// finishRun writes the round result; failed writes are retried next session.
func (dh *DefragHandler) finishRun(env *plugin.ScheduleEnv) {
	response := buildRunResponse(dh.run)
	if err := writeDefragResponse(env, response); err != nil {
		if apierrors.IsNotFound(err) {
			logFinalResponse(response)
			dh.run = nil
			dh.runDeadline = time.Time{}
			return
		}
		klog.V(util.LogErrorLev).Infof("defrag: write migration response failed, retrying next session: %v", err)
		return
	}
	dh.run = nil
	dh.runDeadline = time.Time{}
}
