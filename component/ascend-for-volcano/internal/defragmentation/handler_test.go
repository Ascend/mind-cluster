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
	"strings"
	"sync"
	"testing"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	k8sfake "k8s.io/client-go/kubernetes/fake"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/rescheduling"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

const (
	mockTaskName = "task1"
	mockTaskUID  = api.TaskID("uid1")
)

func fakePinnedTaskInfo(name, namespace string, jobID api.JobID, annotations map[string]string) *api.TaskInfo {
	return &api.TaskInfo{
		UID:       mockTaskUID,
		Job:       jobID,
		Name:      name,
		Namespace: namespace,
		Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Namespace:   namespace,
			UID:         types.UID(mockTaskUID),
			Annotations: annotations,
		}},
	}
}

func nodeSetOf(nodes ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(nodes))
	for _, name := range nodes {
		out[name] = struct{}{}
	}
	return out
}

type fakeNonReSchedulerHandler struct {
	plugin.FaultHandler
}

type fakeConflictHandler struct {
	fakeNonReSchedulerHandler
}

func (fakeConflictHandler) HasActiveFaultJobs() bool { return true }

func TestCheckConflictWithFaultReschedule(t *testing.T) {
	withFault := &rescheduling.ReScheduler{}
	withFault.DealReSchedulerCache = &rescheduling.DealReSchedulerCache{
		FaultJobs: map[api.JobID]*rescheduling.FaultJob{
			"job1": {IsFaultJob: true, ReScheduleKey: "force"},
		},
	}
	tests := []struct {
		name string
		fh   plugin.FaultHandler
		want bool
	}{
		{"nil handler", nil, false},
		{"unsupported handler", fakeNonReSchedulerHandler{}, false},
		{"active fault job", withFault, true},
		{"conflict checker", fakeConflictHandler{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkConflictWithFaultReschedule(tt.fh); got != tt.want {
				t.Fatalf("checkConflictWithFaultReschedule() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExecuteAndPreStop(t *testing.T) {
	var nilHandler *DefragHandler
	if err := nilHandler.Execute(&plugin.ScheduleEnv{}, nil); err == nil {
		t.Fatalf("nil handler Execute() returned no error")
	}
	if err := nilHandler.PreStopAction(nil); err != nil {
		t.Fatalf("nil handler PreStopAction() error = %v", err)
	}
	dh := NewHandler(nil)
	if err := dh.Execute(nil, nil); err == nil {
		t.Fatalf("nil env Execute() returned no error")
	}
	if err := dh.PreStopAction(nil); err != nil {
		t.Fatalf("PreStopAction() error = %v", err)
	}
	env := &plugin.ScheduleEnv{FrameAttr: plugin.VolcanoFrame{
		KubeClient: k8sfake.NewSimpleClientset()}}
	ssn := &framework.Session{Jobs: map[api.JobID]*api.JobInfo{}}
	if err := dh.Execute(env, ssn); err != nil {
		t.Fatalf("Execute() without a request error = %v", err)
	}
}

func TestTimeouts(t *testing.T) {
	if migrationExpired(time.Time{}) {
		t.Fatalf("unset clocks must not be timed out")
	}
	if migrationExpired(time.Now().Add(defragMigrationTimeout)) {
		t.Fatalf("a fresh round must not be timed out")
	}
	if !migrationExpired(time.Now().Add(-time.Second)) {
		t.Fatalf("an expired round must be timed out")
	}
}

func TestMigratingUnhealthyTargetFallsBack(t *testing.T) {
	migration := fakeMigrationJob(
		fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))
	env := fakeScheduleEnvWithNodes(
		fakeHealthyNPUNode(mockSourceNode),
		nodeWith(mockTargetNode, util.NodeHealthyStatusKey, util.NodeUnHealthy))
	jc := fakeJobContext(migration)
	dh := fakeDefragHandlerWithRun(jc)
	ssn := fakeTransitionSession(fakeTaskInfo(mockPodName1, "", api.Pending))
	dh.advanceJob(env, ssn, jc)
	if jc.status != MigrationFailed ||
		!strings.Contains(jc.failureReason, "target node validation failed") ||
		!strings.Contains(jc.failureReason, "fallback to original scheduling strategy") {
		t.Fatalf("fallback not applied: status=%v reason=%q", jc.status, jc.failureReason)
	}
}

func TestMigratingTerminatingTaskDefersPendingTimeout(t *testing.T) {
	migration := fakeMigrationJob(
		fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))
	env := fakeScheduleEnvWithNodes(fakeHealthyNPUNode(mockSourceNode), fakeHealthyNPUNode(mockTargetNode))
	jc := fakeJobContext(migration)
	jc.expectedPodCount = 2
	jc.pendingSessions = maxPendingSessions - 1
	dh := fakeDefragHandlerWithRun(jc)
	ssn := fakeTransitionSession(fakeTaskInfo(mockPodName1, "", api.Pending))
	ssn.Jobs[api.JobID(mockDefragJobID)].Tasks[api.TaskID("old-pod")] =
		fakeTerminatingTaskInfo(mockPodName2, mockSourceNode)
	dh.advanceJob(env, ssn, jc)
	if jc.status != MigrationMigrating {
		t.Fatalf("status = %v, want %v while an old pod is still terminating", jc.status, MigrationMigrating)
	}
	if jc.pendingSessions != 0 {
		t.Fatalf("pendingSessions = %d, want 0 while an old pod is still terminating", jc.pendingSessions)
	}
}

func TestCheckNodeNPUByTask(t *testing.T) {
	task := fakePinnedTaskInfo(mockTaskName, mockNamespace, mockJobID, nil)

	tests := []struct {
		name    string
		install bool
		node    string
		wantErr bool
	}{
		{"without a set every node is allowed", false, mockNode1, false},
		{"target set allows its node", true, mockNode2, false},
		{"target set rejects other nodes", true, mockNode1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dh := NewHandler(nil)
			if tt.install {
				dh.setMigrationSet(mockJobID, nodeSetOf(mockNode2))
			}
			err := dh.CheckNodeNPUByTask(task, tt.node)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CheckNodeNPUByTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMigrationSetCache(t *testing.T) {
	dh := NewHandler(nil)
	target := nodeSetOf(mockNode2, "node3")
	dh.setMigrationSet(mockJobID, target)
	// Mutating the caller map must not change the published set.
	target["node4"] = struct{}{}

	installed := dh.targetNodes[mockJobID]
	if installed == nil {
		t.Fatal("migration set was not installed")
	}
	if !hasNode(installed, mockNode2) || hasNode(installed, mockNode1) || hasNode(installed, "node4") {
		t.Fatalf("installed set = %+v, want only the copied target nodes", installed)
	}
}

func TestParallelPredicatesOnlyReadSets(t *testing.T) {
	dh := NewHandler(nil)
	dh.setMigrationSet(mockJobID, nodeSetOf(mockNode2))
	task := fakePinnedTaskInfo(mockTaskName, mockNamespace, mockJobID, nil)
	nodes := []string{mockNode1, mockNode2}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for _, node := range nodes {
				err := dh.CheckNodeNPUByTask(task, node)
				if (err == nil) != (node == mockNode2) {
					t.Errorf("unexpected predicate result on %s: %v", node, err)
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestClearMigrationSet(t *testing.T) {
	dh := NewHandler(nil)
	dh.setMigrationSet(mockDefragJobID, nodeSetOf(mockTargetNode))
	dh.clearMigrationSet(mockDefragJobID)
	if dh.targetNodes[mockDefragJobID] != nil {
		t.Fatalf("clearMigrationSet left the node set behind")
	}
}
