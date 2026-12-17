/*
Copyright 2020-2025 Huawei Technologies Co., Ltd.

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
Package util is using for the total variable.
*/
package util

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"
)

// NPUJob only npu vcJob have.
type NPUJob struct {
	// the mapKey is taskID, not Name.
	Tasks              map[api.TaskID]NPUTask
	NPUTaskNum         int
	SchedulingTaskNum  int
	ReqNPUName         string
	ReqNPUNum          int
	SpBlockNPUNum      int
	TpBlockNPUNum      int
	SubHealthyStrategy string
	// ScheduleMode is the job's NPU topology scheduling mode (hard or soft).
	// Resolved once at job init from the huawei.com/schedule.mode annotation,
	// with precedence pod > podgroup > owner workload; absent/invalid defaults to soft.
	ScheduleMode ScheduleMode
	// ParameterPlaneUnhealthyTolerance indicates whether the job tolerates parameter plane unhealthy NPU.
	ParameterPlaneUnhealthyTolerance bool
	// ToleranceConfig aggregates every time-based tolerance backoff config of the
	// job. Add a new field here for each backoff type.
	ToleranceConfig JobToleranceConfig
	AffinityBlocks  map[string]int
}

// JobToleranceConfig aggregates every time-based tolerance backoff config of a
// job. Each field is the after-time in seconds: 0 allows immediately, -1 forbids
// forever and N allows after the job has been pending N seconds.
type JobToleranceConfig struct {
	// SilentUnhealthyToleranceAfterTime gates silent-fault cards.
	SilentUnhealthyToleranceAfterTime int64
	// PodErrorToleranceAfterTime gates the cards which caused the job's last
	// rescheduling, covering every fault that errors the pod, default 0 seconds.
	PodErrorToleranceAfterTime int64
	// SubHealthyToleranceAfterTime gates sub-healthy npu cards, public fault and
	// switches, default 10 seconds.
	SubHealthyToleranceAfterTime int64
}

// TimeGateAllows reports whether a time-based tolerance gate releases its
// constraint after elapsed seconds: ToleranceForbidden (-1) never, an after-time
// of 0 (or negative) immediately, and N releases once elapsed reaches N.
func TimeGateAllows(afterTime int64, elapsed int64) bool {
	if afterTime == ToleranceForbidden {
		return false
	}
	if afterTime <= 0 {
		return true
	}
	return elapsed >= afterTime
}

// ComJob all vcJob has.
type ComJob struct {
	Name          api.JobID
	ReferenceName string
	NameSpace     string
	Status        string
	Annotation    map[string]string
	Selector      map[string]string
	Label         map[string]string
	MinAvailable  int32
}

// SchedulerJobAttr vcJob's attribute.
type SchedulerJobAttr struct {
	ComJob
	*NPUJob
}

// GetPluginNameByReq get plugin name by job request resource name
func (sJob SchedulerJobAttr) GetPluginNameByReq() string {
	name := sJob.ReqNPUName
	// 1. dynamic vJobs
	if name == AscendNPUCore {
		label, ok := sJob.Label[JobKindKey]
		if !ok {
			klog.V(LogErrorLev).Infof("%s no has %s label in dyCut mode.", sJob.Name, JobKindKey)
			return ""
		}
		switch label {
		case JobKind910Value, JobKind910BValue, JobKindDefaultValue:
			name = NPU910CardName
		case JobKind310PValue:
			name = NPU310PCardName
		default:
			klog.V(LogErrorLev).Infof("%s unknown label: %s in dyCut mode.", sJob.Name, label)
			return ""
		}
	}
	return name
}

// IsLargeModelJob job is large model job
func (sJob SchedulerJobAttr) IsLargeModelJob() bool {
	return sJob.Label[TorAffinityKey] == LargeModelTag && sJob.NPUTaskNum >= fillJobMaxNPUTaskNum

}

// IsTorAffinityJob check job is tor affinity job
func (sJob *SchedulerJobAttr) IsTorAffinityJob() bool {
	if sJob == nil {
		return false
	}
	if k, ok := sJob.Label[TorAffinityKey]; ok && (k == LargeModelTag || k == NormalSchema) {
		return true
	}
	return false
}

// IsJobHasTorAffinityLabel check job has tor affinity label
func (sJob *SchedulerJobAttr) IsJobHasTorAffinityLabel() bool {
	if sJob == nil {
		return false
	}
	k, ok := sJob.Label[TorAffinityKey]
	return ok && k != NullTag
}

// IsSuperPodJob check if the job use super-pod affinity
func (sJob *SchedulerJobAttr) IsSuperPodJob() bool {
	if sJob == nil {
		return false
	}
	if sJob.ComJob.Annotation != nil {
		// schedule policy has the highest priority.
		// SchedulePolicySuperPod is not supported yet, if added, this part need add a true value branch.
		if policy, ok := sJob.ComJob.Annotation[SchedulePolicyAnnoKey]; ok {
			return policy == Chip2Node16Sp || policy == Chip2Node8Sp ||
				policy == Chip8Node8Sp || policy == Chip8Node16Sp || policy == Chip8Node8Ra64Sp ||
				policy == Chip8Node8Ra72Sp || policy == Chip16Node16Sp
		}
		// for a3 config compatibility
		if _, ok := sJob.ComJob.Annotation[SuperPodAnnoKey]; ok {
			return true
		}
	}

	// if schedule policy does not exist, use accelerator type
	if sJob.ComJob.Selector != nil {
		acceleratorType, ok := sJob.ComJob.Selector[AcceleratorTypeKeyDeprecated]
		if ok && (acceleratorType == Module910A3x16SuperPodAcceleratorType ||
			acceleratorType == Module910A3x8SuperPodAcceleratorType) {
			return true
		}
	}
	return false
}

// IsMultiLevelJob check if the job uses multilevel affinity
func (sJob *SchedulerJobAttr) IsMultiLevelJob() bool {
	if sJob == nil || sJob.ComJob.Annotation == nil {
		return false
	}
	policy, ok := sJob.ComJob.Annotation[SchedulePolicyAnnoKey]
	if !ok || policy != MultiLevel {
		return false
	}
	return true
}

// IsVJob Determine whether is the NPU virtual job.
// Dynamic segmentation: huawei.com/npu-core.
// static segmentation: huawei.com/Ascend910-Y.
// no segmentation: huawei.com/Ascend910.
func (nJob *NPUJob) IsVJob() bool {
	if nJob == nil {
		return false
	}
	if len(strings.Split(nJob.ReqNPUName, "-")) > 1 {
		return true
	}
	return false
}

// IsNPUJob Determine whether is the NPU job.
// Dynamic segmentation: huawei.com/npu-core.
// static segmentation: huawei.com/Ascend910-Y.
// no segmentation: huawei.com/Ascend910.
func (nJob *NPUJob) IsNPUJob() bool {
	if nJob == nil {
		return false
	}
	return strings.Contains(nJob.ReqNPUName, HwPreName)
}

// GetSchedulingTaskNum get the num of scheduling task
func (nJob *NPUJob) GetSchedulingTaskNum() int {
	if nJob == nil {
		return 0
	}
	schedulingTaskNum := 0
	for _, task := range nJob.Tasks {
		if task.NodeName == "" {
			schedulingTaskNum++
		}
	}

	return schedulingTaskNum
}

// CountBackupTasks returns the number of backup pods in hot-switch scenarios.
// Backup pods are identified by the podType=backup annotation on the task.
func (nJob *NPUJob) CountBackupTasks() int {
	if nJob == nil {
		return 0
	}
	count := 0
	for _, task := range nJob.Tasks {
		if task.Annotation[PodTypeKey] == PodTypeBackup {
			count++
		}
	}
	return count
}

// ReferenceNameOfJob get name of job
func ReferenceNameOfJob(job *api.JobInfo) string {
	if job != nil && job.PodGroup != nil && len(job.PodGroup.OwnerReferences) > 0 {
		return job.PodGroup.OwnerReferences[0].Name
	}
	return ""
}

// UuidOfJob get uid of job
func UuidOfJob(job *api.JobInfo) types.UID {
	if job != nil && job.PodGroup != nil && len(job.PodGroup.OwnerReferences) > 0 {
		return job.PodGroup.OwnerReferences[0].UID
	}
	return ""
}

// TaskValidateHelper task validate helper
type TaskValidateHelper struct {
	ValidateTask           map[api.TaskID]struct{}
	InvalidResourceRequest map[api.TaskID]int
	InvalidTask            map[api.TaskID]error
}

// NewTaskValidateHelper create a new TaskValidateHelper
func NewTaskValidateHelper() *TaskValidateHelper {
	return &TaskValidateHelper{
		ValidateTask:           make(map[api.TaskID]struct{}),
		InvalidResourceRequest: make(map[api.TaskID]int),
		InvalidTask:            make(map[api.TaskID]error),
	}
}

// HasTask check taskID is in TaskValidateHelper
func (h *TaskValidateHelper) HasTask(taskID api.TaskID) bool {
	if _, ok := h.ValidateTask[taskID]; ok {
		return true
	}
	_, ok := h.InvalidResourceRequest[taskID]
	return ok
}

// AddValidateTask add taskID to TaskValidateHelper
func (h *TaskValidateHelper) AddValidateTask(taskID api.TaskID) {
	h.ValidateTask[taskID] = struct{}{}
}

// AddInvalidResourceRequest add taskID to TaskValidateHelper
func (h *TaskValidateHelper) AddInvalidResourceRequest(taskID api.TaskID, resourceRequest int) {
	h.InvalidResourceRequest[taskID] = resourceRequest
}

func (h *TaskValidateHelper) AddInvalidTask(taskID api.TaskID, err error) {
	h.InvalidTask[taskID] = err
}

// TaskValidResult get task validate result
func (h *TaskValidateHelper) TaskValidResult(expected string) *api.ValidateResult {
	actual := ""
	for taskID, resourceRequest := range h.InvalidResourceRequest {
		actual += fmt.Sprintf("task<%s> req npu: %d", taskID, resourceRequest)
	}
	for taskID, err := range h.InvalidTask {
		actual += fmt.Sprintf("task<%s> has error: %v", taskID, err)
	}

	if actual != "" {
		return &api.ValidateResult{
			Pass:    false,
			Reason:  InvalidResourceRequestReason,
			Message: fmt.Sprintf("expected: %s, actual: %s, ", expected, actual),
		}
	}
	return nil
}
