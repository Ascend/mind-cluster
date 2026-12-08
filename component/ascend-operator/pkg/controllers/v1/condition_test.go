/*
Copyright 2026 Huawei Technologies Co., Ltd.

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
Package controllers is using for reconcile AscendJob.
*/

package v1

import (
	"testing"
	"time"

	commonv1 "github.com/kubeflow/common/pkg/apis/common/v1"
	"github.com/kubeflow/common/pkg/util"
	"github.com/smartystreets/goconvey/convey"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const conditionTestReason = "TestReason"

func newCondition(condType commonv1.JobConditionType) commonv1.JobCondition {
	return commonv1.JobCondition{Type: condType, Status: corev1.ConditionTrue, Reason: conditionTestReason}
}

func conditionTypes(conditions []commonv1.JobCondition) []commonv1.JobConditionType {
	types := make([]commonv1.JobConditionType, 0, len(conditions))
	for _, cond := range conditions {
		types = append(types, cond.Type)
	}
	return types
}

// moveConditionCase is a test case of moveConditionToEnd
type moveConditionCase struct {
	name       string
	conditions []commonv1.JobCondition
	condType   commonv1.JobConditionType
	expect     []commonv1.JobConditionType
}

func newMoveConditionCases() []moveConditionCase {
	return []moveConditionCase{
		{
			name:       "empty conditions should do nothing",
			conditions: []commonv1.JobCondition{},
			condType:   commonv1.JobRunning,
			expect:     []commonv1.JobConditionType{},
		},
		{
			name:       "condition already at the end should keep the order",
			conditions: []commonv1.JobCondition{newCondition(commonv1.JobCreated), newCondition(commonv1.JobRunning)},
			condType:   commonv1.JobRunning,
			expect:     []commonv1.JobConditionType{commonv1.JobCreated, commonv1.JobRunning},
		},
		{
			name: "condition in the middle should be moved to the end",
			conditions: []commonv1.JobCondition{
				newCondition(commonv1.JobRunning),
				newCondition(commonv1.JobCreated),
			},
			condType: commonv1.JobRunning,
			expect:   []commonv1.JobConditionType{commonv1.JobCreated, commonv1.JobRunning},
		},
		{
			name:       "condition not exist should keep the order",
			conditions: []commonv1.JobCondition{newCondition(commonv1.JobCreated)},
			condType:   commonv1.JobSucceeded,
			expect:     []commonv1.JobConditionType{commonv1.JobCreated},
		},
	}
}

// TestMoveConditionToEnd test moveConditionToEnd
func TestMoveConditionToEnd(t *testing.T) {
	convey.Convey("moveConditionToEnd", t, func() {
		for _, tc := range newMoveConditionCases() {
			moveConditionToEnd(tc.conditions, tc.condType)
			convey.Convey(tc.name, func() {
				convey.So(conditionTypes(tc.conditions), convey.ShouldResemble, tc.expect)
			})
		}
	})
}

// TestMoveConditionToEndRefreshTime test the timestamps of the moved condition
func TestMoveConditionToEndRefreshTime(t *testing.T) {
	convey.Convey("moveConditionToEnd", t, func() {
		oldUpdate := metav1.NewTime(time.Now().Add(-time.Hour))
		transition := metav1.NewTime(time.Now().Add(-2 * time.Hour))
		conditions := []commonv1.JobCondition{
			{
				Type: commonv1.JobRunning, Status: corev1.ConditionTrue, Reason: conditionTestReason,
				LastUpdateTime: oldUpdate, LastTransitionTime: transition,
			},
			newCondition(commonv1.JobCreated),
		}
		moveConditionToEnd(conditions, commonv1.JobRunning)
		convey.Convey("moved condition should refresh lastUpdateTime and keep lastTransitionTime", func() {
			moved := conditions[len(conditions)-1]
			convey.So(moved.Type, convey.ShouldEqual, commonv1.JobRunning)
			convey.So(moved.LastUpdateTime.After(oldUpdate.Time), convey.ShouldBeTrue)
			convey.So(moved.LastTransitionTime, convey.ShouldResemble, transition)
		})
	})
}

// updateConditionCase is a test case of updateJobCondition
type updateConditionCase struct {
	name       string
	conditions []commonv1.JobCondition
	condType   commonv1.JobConditionType
	expect     []commonv1.JobConditionType
}

func newUpdateConditionCases() []updateConditionCase {
	return []updateConditionCase{
		{
			name:     "new condition should be appended",
			condType: commonv1.JobRunning,
			expect:   []commonv1.JobConditionType{commonv1.JobRunning},
		},
		{
			name:       "unchanged condition in the middle should be moved to the end",
			conditions: []commonv1.JobCondition{newCondition(commonv1.JobRunning), newCondition(commonv1.JobCreated)},
			condType:   commonv1.JobRunning,
			expect:     []commonv1.JobConditionType{commonv1.JobCreated, commonv1.JobRunning},
		},
		{
			name:       "unchanged created condition at the head should be moved to the end",
			conditions: []commonv1.JobCondition{newCondition(commonv1.JobCreated), newCondition(commonv1.JobRunning)},
			condType:   commonv1.JobCreated,
			expect:     []commonv1.JobConditionType{commonv1.JobRunning, commonv1.JobCreated},
		},
		{
			name:       "restarting condition should replace running and stay at the end",
			conditions: []commonv1.JobCondition{newCondition(commonv1.JobCreated), newCondition(commonv1.JobRunning)},
			condType:   commonv1.JobRestarting,
			expect:     []commonv1.JobConditionType{commonv1.JobCreated, commonv1.JobRestarting},
		},
	}
}

// TestUpdateJobCondition test updateJobCondition
func TestUpdateJobCondition(t *testing.T) {
	convey.Convey("updateJobCondition", t, func() {
		for _, tc := range newUpdateConditionCases() {
			status := &commonv1.JobStatus{Conditions: tc.conditions}
			updateJobCondition(status, tc.condType, conditionTestReason, "message")
			convey.Convey(tc.name, func() {
				convey.So(conditionTypes(status.Conditions), convey.ShouldResemble, tc.expect)
			})
		}
	})
}

// TestUpdateJobConditionFailedGuard covers the terminal guard: kubeflow setCondition refuses to touch
// the conditions of a failed job, the wrapper must not move anything either.
func TestUpdateJobConditionFailedGuard(t *testing.T) {
	convey.Convey("updateJobCondition should keep a failed job unchanged", t, func() {
		oldUpdate := metav1.NewTime(time.Now().Add(-time.Hour))
		running := newCondition(commonv1.JobRunning)
		running.LastUpdateTime = oldUpdate
		status := &commonv1.JobStatus{
			Conditions: []commonv1.JobCondition{running, newCondition(commonv1.JobFailed)},
		}

		updateJobCondition(status, commonv1.JobRunning, conditionTestReason, "message")

		convey.So(conditionTypes(status.Conditions), convey.ShouldResemble,
			[]commonv1.JobConditionType{commonv1.JobRunning, commonv1.JobFailed})
		convey.So(status.Conditions[0].LastUpdateTime, convey.ShouldResemble, oldUpdate)
	})
}

// TestConditionOrderRecovers covers the reported issue: a running job's pod group regresses to
// Pending, isPodGroupSynced asserts Created, then the pod group comes back. The State printer
// column reads .status.conditions[-1:].type, it must go back to Running. The second regression
// keeps the same reason, which kubeflow treats as a no-op, Created must still move to the end.
func TestConditionOrderRecovers(t *testing.T) {
	status := &commonv1.JobStatus{}
	convey.Convey("condition order recovers after the pod group regresses and comes back", t, func() {
		convey.Convey("01-job is created", func() {
			convey.So(util.UpdateJobConditions(status, commonv1.JobCreated, "JobCreated", "job is create"),
				convey.ShouldBeNil)
			convey.So(conditionTypes(status.Conditions), convey.ShouldResemble,
				[]commonv1.JobConditionType{commonv1.JobCreated})
		})
		convey.Convey("02-job is running", func() {
			updateJobCondition(status, commonv1.JobRunning, util.JobRunningReason, "running")
			convey.So(conditionTypes(status.Conditions), convey.ShouldResemble,
				[]commonv1.JobConditionType{commonv1.JobCreated, commonv1.JobRunning})
		})
		convey.Convey("03-pod group regresses to pending, created moves to the end", func() {
			updateJobCondition(status, commonv1.JobCreated, podGroupPendingReason,
				"the cluster resource is not enough")
			convey.So(conditionTypes(status.Conditions), convey.ShouldResemble,
				[]commonv1.JobConditionType{commonv1.JobRunning, commonv1.JobCreated})
		})
		convey.Convey("04-pod group recovers, running moves back to the end", func() {
			updateJobCondition(status, commonv1.JobRunning, util.JobRunningReason, "running")
			convey.So(conditionTypes(status.Conditions), convey.ShouldResemble,
				[]commonv1.JobConditionType{commonv1.JobCreated, commonv1.JobRunning})
		})
		convey.Convey("05-pod group regresses again with the same reason, created moves to the end", func() {
			updateJobCondition(status, commonv1.JobCreated, podGroupPendingReason,
				"the cluster resource is not enough")
			convey.So(conditionTypes(status.Conditions), convey.ShouldResemble,
				[]commonv1.JobConditionType{commonv1.JobRunning, commonv1.JobCreated})
		})
		convey.Convey("06-pod group recovers again, running moves back to the end", func() {
			updateJobCondition(status, commonv1.JobRunning, util.JobRunningReason, "running")
			convey.So(conditionTypes(status.Conditions), convey.ShouldResemble,
				[]commonv1.JobConditionType{commonv1.JobCreated, commonv1.JobRunning})
		})
	})
}
