/*
Copyright(C)2020-2022. Huawei Technologies Co.,Ltd. All rights reserved.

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

/*
Package plugin is using for HuaWei Ascend pin affinity schedule frame.
*/
package plugin

import (
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

// PolicyBuilder PolicyBuilder plugin management
type PolicyBuilder = func() SchedulerPluginNeed

// SchedulerPluginBase the frame plugin need implement.
type SchedulerPluginBase interface {
	GetPluginName() string
	SetPluginName(string)
	GetAnnoPreVal(string) string
	SetAnnoPreVal(string)
	GetAnnoName(string) string
	SetAnnoName(string)
}

// SchedulerPluginNeed The interface that the specific plug-in needs to implement.
type SchedulerPluginNeed interface {
	// ValidNPUJob Valid the job part of npu scheduler policy, if not, disallowed.
	ValidNPUJob() *api.ValidateResult
	CheckNodeNPUByTask(*api.TaskInfo, NPUNode) error
	ScoreBestNPUNodes(*api.TaskInfo, []*api.NodeInfo, map[string]float64) error
	UseAnnotation(*api.TaskInfo, NPUNode) *NPUNode
	ReleaseAnnotation(*api.TaskInfo, NPUNode) *NPUNode
	PreStartAction(ssn *framework.Session) error
	InitMyJobPlugin(util.SchedulerJobAttr, ScheduleEnv) error
	GetMaxCardNPUNum() int
	Preemptable(preemptor *api.TaskInfo, preemptees []*api.TaskInfo, vcNode *NPUNode) ([]*api.TaskInfo, bool)
	Reclaimable(reclaimer *api.TaskInfo, reclaimees []*api.TaskInfo, vcNode *NPUNode) ([]*api.TaskInfo, bool)
}

// BackupPodAllocatedHook is an optional interface for policy handlers that need
// to update internal state when a hot-switch backup pod is allocated.
// Only multi-level scheduling implements this to refresh SuperPods with the
// backup pod's node, since the original fault pod will be deleted.
type BackupPodAllocatedHook interface {
	OnBackupPodAllocated(task *api.TaskInfo, job *SchedulerJob, nodeName string)
}

// RunningRestoreHook is an optional capability for policy handlers to re-apply
// an already-Running task's allocation on the node from the pod's existing
// annotation (unevict rollback after a discarded preempt/reclaim eviction),
// instead of re-selecting chips. The node free-top annotation and chip tree are
// restored to the pre-eviction state; the pod annotation is left untouched.
type RunningRestoreHook interface {
	RestoreAnnotation(*api.TaskInfo, NPUNode) *NPUNode
}

// DowngradeConstraintHook is an optional interface for policy handlers plugging
// into the scheduler constraint downgrade. The glue invokes it right after the
// job validation passes. The validation runs once per scheduling action, so the
// hook is invoked several times per session and must stay idempotent inside one
// session: a policy joins the downgrade by implementing this method around the
// common two-phase entry DegradeConstraintIfTimeout of the base handler, which
// keeps the settled level while the round holds scheduled tasks and derives the
// level of the wait otherwise. The level is a pure function of the session-start
// snapshot, so every invocation of a session settles one constraint.
type DowngradeConstraintHook interface {
	DowngradeConstraint(jobID api.JobID)
}

// SchedulerPlugin for volcano-npu plugin has function.
type SchedulerPlugin interface {
	SchedulerPluginBase
	SchedulerPluginNeed
}

// FaultHandler fault handler for job
type FaultHandler interface {
	Execute(*ScheduleEnv, *framework.Session) error
	CheckNodeNPUByTask(*api.TaskInfo, *NPUNode) error
	ScoreBestNPUNodes(*api.TaskInfo, map[string]float64)
	// ScoreSubHealthGrade writes the binary subHealth segment value in place: any
	// switch/card sub-healthy node gets 0; healthy nodes are not written, so they keep the
	// dimension predate default of 1.
	ScoreSubHealthGrade(map[string]float64)
	UseAnnotation(*api.TaskInfo)
	PreStopAction(*ScheduleEnv) error
	// IsNodeFault returns true if the node has any registered fault
	// (hard fault, card sub-health, or switch sub-health).
	IsNodeFault(nodeName string) bool
	// IsFaultTaskByRank returns true if the given rank was recorded as a fault
	// task in the fault job cache. Uses the fault snapshot rather than
	// real-time node health.
	IsFaultTaskByRank(jobID api.JobID, rankIndex string) bool
	// ScorePreviousFaultNodes writes 0 into scoreMap for the nodes where this
	// job's fault tasks previously landed, mirroring the ScoreBestNPUNodes
	// snapshot read. Used by the previousNode dimension when
	// prefer-previous-node is disabled, so the rescheduler-only scenario still
	// avoids previous fault landings (0) while all other entries keep their
	// base value (1 = normal candidate).
	ScorePreviousFaultNodes(*api.TaskInfo, map[string]float64)
}

type FaultJobConflictChecker interface {
	HasActiveFaultJobs() bool
}

// SchedulerBaseAttr for all volcano-npu plugin.
type SchedulerBaseAttr struct {
	// the new func add name
	pluginName string
	// in k8s annotation huawei.com/Ascend310,huawei.com/Ascend910
	annoName string
	// huawei.com/
	annoPreVal string
}

// GetPluginName get PluginName.
func (sp SchedulerBaseAttr) GetPluginName() string {
	return sp.pluginName
}

// SetPluginName set PluginName.
func (sp *SchedulerBaseAttr) SetPluginName(name string) {
	if sp == nil {
		klog.V(util.LogInfoLev).Infof("SetPluginName failed: %s.", util.ArgumentError)
		return
	}
	sp.pluginName = name
}

// GetAnnoPreVal get AnnoPreVal.
func (sp SchedulerBaseAttr) GetAnnoPreVal(reqNPUName string) string {
	klog.V(util.LogDebugLev).Infof("GetAnnoPreVal reqNPUName: %s.", reqNPUName)
	if reqNPUName == util.NPUCardName {
		return util.NPUCardNamePre
	}
	if reqNPUName == util.NPU910CardName {
		return util.NPU910CardNamePre
	}
	return sp.annoPreVal
}

// SetAnnoPreVal set AnnoPreVal.
func (sp *SchedulerBaseAttr) SetAnnoPreVal(value string) {
	if sp == nil {
		klog.V(util.LogInfoLev).Infof("SetAnnoPreVal failed: %s.", util.ArgumentError)
		return
	}
	sp.annoPreVal = value
}

// GetAnnoName get AnnoName.
func (sp SchedulerBaseAttr) GetAnnoName(reqNPUName string) string {
	klog.V(util.LogDebugLev).Infof("GetAnnoName reqNPUName: %s.", reqNPUName)
	if reqNPUName == util.NPUCardName {
		return util.NPUCardName
	}
	if reqNPUName == util.NPU910CardName {
		return util.NPU910CardName
	}
	return sp.annoName
}

// SetAnnoName set AnnoName.
func (sp *SchedulerBaseAttr) SetAnnoName(annoName string) {
	if sp == nil {
		klog.V(util.LogInfoLev).Infof("SetAnnoName failed: %s.", util.ArgumentError)
		return
	}
	sp.annoName = annoName
}
