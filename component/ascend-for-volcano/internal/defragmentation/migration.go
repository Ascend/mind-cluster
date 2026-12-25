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

	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

func isDefragNPUTask(task *api.TaskInfo) bool {
	if task == nil {
		return false
	}
	_, req := util.GetNPURequestFromTask(task)
	return req > 0
}

// preparePlan builds the target node set of one job. The set comes from the
// ConfigMap request; NPU pods not listed in the request keep their current node
// in the target set so the whole-job reschedule may place them back.
func preparePlan(ssn *framework.Session, jc *jobContext) error {
	jobInfo, ok := ssn.Jobs[api.JobID(jc.migration.JobID)]
	if !ok {
		return fmt.Errorf("job %s not found in session", jc.migration.JobID)
	}
	targetNodes := make(map[string]struct{})
	listedPods := make(map[string]struct{})
	for _, raBlock := range jc.migration.RaBlockSet {
		for _, source := range raBlock.Source {
			listedPods[source.PodName] = struct{}{}
		}
		for _, target := range raBlock.Target {
			targetNodes[target.NodeName] = struct{}{}
		}
	}
	expected := 0
	for _, task := range jobInfo.Tasks {
		if !isDefragNPUTask(task) {
			continue
		}
		expected++
		if task.NodeName == "" {
			continue
		}
		if _, listed := listedPods[task.Name]; listed {
			continue
		}
		targetNodes[task.NodeName] = struct{}{}
	}
	if len(targetNodes) == 0 {
		return fmt.Errorf("no target node set resolved for job %s", jc.migration.JobID)
	}
	if expected <= 0 {
		return fmt.Errorf("job %s has no NPU replicas", jc.migration.JobID)
	}
	jc.targetNodes = targetNodes
	jc.expectedPodCount = expected
	klog.V(util.LogInfoLev).Infof("defrag: job %s target node set resolved, %d nodes, %d expected pods",
		jc.migration.JobID, len(targetNodes), expected)
	return nil
}

// prepareRunPlans builds the per-job plans once the whole round passed validation.
func prepareRunPlans(ssn *framework.Session, run []*jobContext) error {
	for _, jc := range run {
		if err := preparePlan(ssn, jc); err != nil {
			wrapped := fmt.Errorf("job %s plan preparation failed: %w", jc.migration.JobID, err)
			jc.failureReason = wrapped.Error()
			return wrapped
		}
	}
	return nil
}

// evaluatePlacement checks that every expected NPU pod is running. The pending
// flag reports whether any NPU pod is still waiting for node assignment.
func evaluatePlacement(jc *jobContext, jobInfo *api.JobInfo) (pending bool, err error) {
	expected := jc.expectedPodCount
	if expected <= 0 {
		return false, fmt.Errorf("job %s has no NPU replicas", jc.migration.JobID)
	}
	placed := 0
	var terminatingTask, pendingTask *api.TaskInfo
	for _, task := range jobInfo.Tasks {
		if !isDefragNPUTask(task) {
			continue
		}
		if isTaskTerminating(task) {
			terminatingTask = task
			continue
		}
		if task.Status == api.Pending {
			pendingTask = task
			continue
		}
		if isTaskPodRunning(task) {
			placed++
		}
	}
	if terminatingTask != nil {
		return false, fmt.Errorf("job %s still has NPU task %s terminating", jc.migration.JobID, terminatingTask.Name)
	}
	if pendingTask != nil {
		return true, fmt.Errorf("npu task %s is Pending", pendingTask.Name)
	}
	if placed < expected {
		return false, fmt.Errorf("%d/%d NPU pods are running", placed, expected)
	}
	return false, nil
}

// evictJobPods evicts every running pod of the job at round start.
func (dh *DefragHandler) evictJobPods(ssn *framework.Session, jc *jobContext) {
	jobInfo, ok := ssn.Jobs[api.JobID(jc.migration.JobID)]
	if !ok {
		return
	}
	for _, taskInfo := range jobInfo.Tasks {
		if !isDefragNPUTask(taskInfo) || !isTaskPodRunning(taskInfo) {
			continue
		}
		if err := dh.evictTask(ssn, taskInfo, evictReasonDefrag); err != nil {
			klog.V(util.LogErrorLev).Infof("defrag: evict pod %s failed: %v", taskInfo.Name, err)
			continue
		}
		klog.V(util.LogDebugLev).Infof("defrag: evicted pod %s", taskInfo.Name)
	}
}

func findJobTask(jobInfo *api.JobInfo, name string) *api.TaskInfo {
	for _, task := range jobInfo.Tasks {
		if task != nil && task.Name == name {
			return task
		}
	}
	return nil
}

func isTaskPodRunning(taskInfo *api.TaskInfo) bool {
	if taskInfo == nil || taskInfo.Status != api.Running || taskInfo.Pod == nil {
		return false
	}
	return taskInfo.Pod.Status.Phase == v1.PodRunning && taskInfo.Pod.DeletionTimestamp == nil
}

func isTaskTerminating(taskInfo *api.TaskInfo) bool {
	return taskInfo != nil && taskInfo.Pod != nil && taskInfo.Pod.DeletionTimestamp != nil
}
