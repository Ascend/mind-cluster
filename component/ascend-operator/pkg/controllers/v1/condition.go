/*
Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
*/

/*
Package controllers is using for reconcile AscendJob.
*/

package v1

import (
	commonv1 "github.com/kubeflow/common/pkg/apis/common/v1"
	"github.com/kubeflow/common/pkg/util"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// updateJobCondition updates the job condition and moves it to the end of status.Conditions.
//
// setCondition of kubeflow returns directly when type/status/reason are unchanged: it neither
// reorders the array nor refreshes the timestamps. A condition asserted again after another
// condition was appended therefore stays in the middle, while the State printer column of AscendJob
// reads .status.conditions[-1:].type. Every Created condition that can be asserted again after the
// job has been running goes through this wrapper, so it moves back to the end even when its content
// is unchanged. The remaining direct util.UpdateJobConditions calls (the creation event, the
// Restarting write during pod reconciliation and the Failed writes of the terminal paths) do not
// need the move: they already append to the end, or the main state path re-asserts them.
func updateJobCondition(status *commonv1.JobStatus, condType commonv1.JobConditionType, reason, message string) {
	// setCondition of kubeflow refuses to update the conditions of a failed job, the move below must
	// honor the same terminal guard, otherwise it could move Running/Created behind Failed.
	if util.IsFailed(*status) {
		return
	}

	// UpdateJobConditions of kubeflow always returns nil, so the error is not checked here.
	util.UpdateJobConditions(status, condType, reason, message)

	moveConditionToEnd(status.Conditions, condType)
}

// moveConditionToEnd moves the condition of the given type to the end of the array without changing
// its length, and refreshes lastUpdateTime to the current observation time.
// lastTransitionTime is kept unchanged because the condition status does not change.
func moveConditionToEnd(conditions []commonv1.JobCondition, condType commonv1.JobConditionType) {
	index := indexOfCondition(conditions, condType)
	if index < 0 || index == len(conditions)-1 {
		return
	}

	condition := conditions[index]
	condition.LastUpdateTime = metav1.Now()
	copy(conditions[index:], conditions[index+1:])
	conditions[len(conditions)-1] = condition
}

// indexOfCondition returns the index of the condition with the given type, -1 if it does not exist.
func indexOfCondition(conditions []commonv1.JobCondition, condType commonv1.JobConditionType) int {
	for index := range conditions {
		if conditions[index].Type == condType {
			return index
		}
	}
	return -1
}
