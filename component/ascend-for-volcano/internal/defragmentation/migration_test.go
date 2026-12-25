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
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

const (
	mockDefragJobID = "ns1/jobId1"
	mockSourceNode  = "sourceNode1"
	mockTargetNode  = "targetNode1"
	mockPodName1    = "pod1"
	mockPodName2    = "pod2"
	mockJobID       = "jobId1"
	mockJobID2      = "ns1/jobId2"
	mockNamespace   = "ns1"
	mockNode1       = "node1"
	mockNode2       = "node2"
)

func fakeRaBlockMigration(srcNode, tgtNode, podName string) *RaBlockMigration {
	return &RaBlockMigration{
		Source: []*RaBlockInfo{{NodeName: srcNode, PodName: podName, NPUList: []int{0}}},
		Target: []*RaBlockInfo{{NodeName: tgtNode, NPUList: []int{1}}},
	}
}

func fakeMigrationJobFor(jobID string, raBlocks ...*RaBlockMigration) *MigrationJob {
	return &MigrationJob{
		JobID:      jobID,
		RaBlockSet: raBlocks,
	}
}

func fakeMigrationJob(raBlocks ...*RaBlockMigration) *MigrationJob {
	return fakeMigrationJobFor(mockDefragJobID, raBlocks...)
}

// fakeTargetNodes builds the target node set directly from the request.
func fakeTargetNodes(migration *MigrationJob) map[string]struct{} {
	targetNodes := make(map[string]struct{})
	if migration == nil {
		return targetNodes
	}
	for _, block := range migration.RaBlockSet {
		if block == nil {
			continue
		}
		for _, target := range block.Target {
			if target != nil && target.NodeName != "" {
				targetNodes[target.NodeName] = struct{}{}
			}
		}
	}
	return targetNodes
}

// fakeJobContext builds the per-job state used by one state-machine pass.
func fakeJobContext(migration *MigrationJob) *jobContext {
	return &jobContext{
		migration:   migration,
		targetNodes: fakeTargetNodes(migration),
		status:      MigrationMigrating,
	}
}

func fakeDefragHandler() *DefragHandler {
	return NewHandler(nil)
}

// fakeDefragHandlerWithRun returns a handler whose in-flight round carries jc.
func fakeDefragHandlerWithRun(jc *jobContext) *DefragHandler {
	dh := fakeDefragHandler()
	dh.run = []*jobContext{jc}
	return dh
}

func fakeTaskInfo(name, nodeName string, status api.TaskStatus) *api.TaskInfo {
	phase := v1.PodPending
	if status == api.Running {
		phase = v1.PodRunning
	}
	return &api.TaskInfo{
		Name: name,
		Resreq: &api.Resource{ScalarResources: map[v1.ResourceName]float64{
			util.NPU910CardName: util.NPUHexKilo,
		}},
		TransactionContext: api.TransactionContext{NodeName: nodeName, Status: status},
		Pod: &v1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: name},
			Status:     v1.PodStatus{Phase: phase},
		},
	}
}

func fakeNonNPUTaskInfo(name, nodeName string, status api.TaskStatus) *api.TaskInfo {
	return &api.TaskInfo{
		Name:               name,
		TransactionContext: api.TransactionContext{NodeName: nodeName, Status: status},
	}
}

// fakeTerminatingTaskInfo builds an evicted pod that is still being deleted.
func fakeTerminatingTaskInfo(name, nodeName string) *api.TaskInfo {
	task := fakeTaskInfo(name, nodeName, api.Running)
	now := metav1.Now()
	task.Pod.DeletionTimestamp = &now
	return task
}

func fakeJobInfo(tasks ...*api.TaskInfo) *api.JobInfo {
	job := &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{}}
	for i, task := range tasks {
		job.Tasks[api.TaskID(mockPodName1+string(rune('A'+i)))] = task
	}
	return job
}

// fakeSession builds a session in which every given job holds exactly one task.
func fakeSession(tasks map[api.JobID]*api.TaskInfo) *framework.Session {
	ssn := &framework.Session{Jobs: map[api.JobID]*api.JobInfo{}}
	for jobID, task := range tasks {
		ssn.Jobs[jobID] = fakeJobInfo(task)
	}
	return ssn
}

// fakeTransitionSession builds a session whose defrag job holds one task.
func fakeTransitionSession(task *api.TaskInfo) *framework.Session {
	return fakeSession(map[api.JobID]*api.TaskInfo{api.JobID(mockDefragJobID): task})
}

func TestPreparePlan(t *testing.T) {
	migration := fakeMigrationJob(fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))

	t.Run("request target nodes form the target set", func(t *testing.T) {
		ssn := fakeTransitionSession(fakeTaskInfo(mockPodName1, mockSourceNode, api.Running))
		jc := &jobContext{migration: migration}
		if err := preparePlan(ssn, jc); err != nil {
			t.Fatalf("preparePlan() error = %v", err)
		}
		if !hasNode(jc.targetNodes, mockTargetNode) || hasNode(jc.targetNodes, mockSourceNode) {
			t.Fatalf("targetNodes = %+v, want only target nodes from the request", jc.targetNodes)
		}
	})

	t.Run("unlisted NPU pod node enters the target set and CPU pod is ignored", func(t *testing.T) {
		ssn := &framework.Session{Jobs: map[api.JobID]*api.JobInfo{
			api.JobID(mockDefragJobID): fakeJobInfo(
				fakeTaskInfo(mockPodName1, mockSourceNode, api.Running),
				fakeTaskInfo(mockPodName2, mockNode1, api.Running),
				fakeNonNPUTaskInfo("router", mockNode2, api.Running),
			),
		}}
		jc := &jobContext{migration: migration}
		if err := preparePlan(ssn, jc); err != nil {
			t.Fatalf("preparePlan() error = %v", err)
		}
		if !hasNode(jc.targetNodes, mockNode1) {
			t.Fatalf("unlisted NPU pod node must be in the target set: %+v", jc.targetNodes)
		}
		if hasNode(jc.targetNodes, mockNode2) {
			t.Fatalf("CPU pod node must not enter the target set: %+v", jc.targetNodes)
		}
	})

	t.Run("missing job is rejected", func(t *testing.T) {
		jc := &jobContext{migration: migration}
		if err := preparePlan(&framework.Session{Jobs: map[api.JobID]*api.JobInfo{}}, jc); err == nil {
			t.Fatalf("preparePlan() accepted a missing job")
		}
	})
}

func hasNode(nodes map[string]struct{}, name string) bool {
	_, ok := nodes[name]
	return ok
}

func TestPrepareRunPlans(t *testing.T) {
	single := func() *MigrationJob {
		return fakeMigrationJob(fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))
	}

	t.Run("a valid round builds every plan", func(t *testing.T) {
		jc := &jobContext{migration: single()}
		ssn := fakeTransitionSession(fakeTaskInfo(mockPodName1, mockSourceNode, api.Running))
		if err := prepareRunPlans(ssn, []*jobContext{jc}); err != nil {
			t.Fatalf("prepareRunPlans() error = %v", err)
		}
		if !hasNode(jc.targetNodes, mockTargetNode) {
			t.Fatalf("targetNodes = %+v, want a resolved target set", jc.targetNodes)
		}
	})

	t.Run("a plan failure records the job reason", func(t *testing.T) {
		jc := &jobContext{migration: single()}
		err := prepareRunPlans(&framework.Session{Jobs: map[api.JobID]*api.JobInfo{}}, []*jobContext{jc})
		if err == nil {
			t.Fatalf("prepareRunPlans() accepted a job missing from the session")
		}
		if jc.failureReason == "" || len(jc.targetNodes) != 0 {
			t.Fatalf("failureReason = %q targetNodes = %+v, want a recorded reason and no target set",
				jc.failureReason, jc.targetNodes)
		}
	})
}

func TestEvaluatePlacement(t *testing.T) {
	migration := fakeMigrationJob(
		fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1),
		fakeRaBlockMigration(mockNode2, mockNode1, mockPodName2))
	jc := fakeJobContext(migration)
	jc.expectedPodCount = 2

	t.Run("a transiently missing replica is not complete", func(t *testing.T) {
		jobInfo := fakeJobInfo(fakeTaskInfo(mockPodName1, mockTargetNode, api.Running))
		if pending, err := evaluatePlacement(jc, jobInfo); err == nil ||
			pending || !strings.Contains(err.Error(), "1/2") {
			t.Fatalf("evaluatePlacement() pending = %v error = %v, want a 1/2 replica error", pending, err)
		}
	})

	t.Run("a non-running replica is not complete", func(t *testing.T) {
		jobInfo := fakeJobInfo(
			fakeTaskInfo(mockPodName1, mockTargetNode, api.Running),
			fakeTaskInfo(mockPodName2, "", api.Pending))
		if pending, err := evaluatePlacement(jc, jobInfo); err == nil || !pending {
			t.Fatalf("evaluatePlacement() pending = %v error = %v, want a pending replica", pending, err)
		}
	})

	t.Run("all replicas running on target nodes complete", func(t *testing.T) {
		jobInfo := fakeJobInfo(
			fakeTaskInfo(mockPodName1, mockTargetNode, api.Running),
			fakeTaskInfo(mockPodName2, mockNode1, api.Running))
		if pending, err := evaluatePlacement(jc, jobInfo); err != nil || pending {
			t.Fatalf("evaluatePlacement() pending = %v error = %v, want nil", pending, err)
		}
	})

	t.Run("a terminating old replica defers the pending judgement", func(t *testing.T) {
		jobInfo := fakeJobInfo(
			fakeTerminatingTaskInfo(mockPodName1, mockSourceNode),
			fakeTaskInfo(mockPodName2, "", api.Pending))
		if pending, err := evaluatePlacement(jc, jobInfo); err == nil || pending ||
			!strings.Contains(err.Error(), "terminating") {
			t.Fatalf("evaluatePlacement() pending = %v error = %v, want a terminating error", pending, err)
		}
	})

	t.Run("a terminating old replica defers completion", func(t *testing.T) {
		single := &jobContext{migration: migration, expectedPodCount: 1}
		jobInfo := fakeJobInfo(
			fakeTerminatingTaskInfo(mockPodName1, mockSourceNode),
			fakeTaskInfo(mockPodName2, mockTargetNode, api.Running))
		if pending, err := evaluatePlacement(single, jobInfo); err == nil || pending ||
			!strings.Contains(err.Error(), "terminating") {
			t.Fatalf("evaluatePlacement() pending = %v error = %v, want a terminating error", pending, err)
		}
	})
}
