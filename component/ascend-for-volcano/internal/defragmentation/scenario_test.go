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
	"context"
	"os"
	"strings"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

func TestMain(m *testing.M) {
	// Scenario tests drive Execute session by session against a fake client.
	// A shared informer cache would serve revisions from an earlier session.
	cmInformerEnabled = false
	os.Exit(m.Run())
}

// migrationEntry moves one card per pod, so the resource ledger of the round is
// actually exercised.
func migrationEntry(jobID, source, target, pod string) *MigrationJob {
	return fakeMigrationJobFor(jobID, fakeRaBlockMigration(source, target, pod))
}

// scenarioHarness simulates consecutive scheduler sessions for one request.
// Between sessions the test mutates the task and node state the way the kubelet
// and NodeD would: a pod becomes Pending after eviction, Running again after
// rescheduling, and a node annotation can turn unhealthy.
type scenarioHarness struct {
	t *testing.T
	*startWorld
	dh *DefragHandler
}

func newScenarioHarness(t *testing.T, jobs ...*MigrationJob) *scenarioHarness {
	return newScenarioHarnessWithCards(t, nil, jobs...)
}

func newScenarioHarnessWithCards(t *testing.T, freeCards map[string]int,
	jobs ...*MigrationJob) *scenarioHarness {
	if len(jobs) == 0 {
		jobs = []*MigrationJob{migrationEntry(mockDefragJobID, mockSourceNode, mockTargetNode, mockPodName1)}
	}
	w := newStartWorld(t, jobs, map[string]string{enableLabel: "true"}, freeCards)
	return &scenarioHarness{t: t, startWorld: w, dh: w.handler(nil)}
}

func (h *scenarioHarness) runSession(step string) {
	h.t.Helper()
	if err := h.dh.Execute(h.env, h.ssn); err != nil {
		h.t.Fatalf("%s: Execute() error = %v", step, err)
	}
}

func (h *scenarioHarness) response() *DefragResponse {
	h.t.Helper()
	return parseDefragResponse(getConfigMap(h.t, h.client))
}

func (h *scenarioHarness) jobResponse(jobID string) JobResponse {
	h.t.Helper()
	response := h.response()
	if response == nil {
		h.t.Fatalf("no response was written")
	}
	for _, job := range response.Jobs {
		if job.JobID == jobID {
			return job
		}
	}
	h.t.Fatalf("job %s not found in the response", jobID)
	return JobResponse{}
}

func (h *scenarioHarness) jobState(jobID string) *jobContext {
	h.t.Helper()
	if h.dh.run == nil {
		h.t.Fatalf("no migration round is in flight")
	}
	for _, jc := range h.dh.run {
		if jc.migration.JobID == jobID {
			return jc
		}
	}
	h.t.Fatalf("job %s not found in the round", jobID)
	return nil
}

func (h *scenarioHarness) requireLabel(want string) {
	h.t.Helper()
	if got := getConfigMap(h.t, h.client).Labels[enableLabel]; got != want {
		h.t.Fatalf("label %s = %q, want %q", enableLabel, got, want)
	}
}

func (h *scenarioHarness) setLabel(value string) {
	h.t.Helper()
	cm := getConfigMap(h.t, h.client)
	if cm.Labels == nil {
		cm.Labels = make(map[string]string)
	}
	cm.Labels[enableLabel] = value
	if _, err := h.client.CoreV1().ConfigMaps(pinnedScheduleCMNamespace).
		Update(context.TODO(), cm, metav1.UpdateOptions{}); err != nil {
		h.t.Fatalf("update label failed: %v", err)
	}
}

func (h *scenarioHarness) setNodeUnhealthy(nodeName string) {
	node := h.env.Nodes[nodeName]
	if node.Annotation == nil {
		node.Annotation = make(map[string]string)
	}
	node.Annotation[util.NodeHealthyStatusKey] = util.NodeUnHealthy
	h.env.Nodes[nodeName] = node
}

func (h *scenarioHarness) simulate(jobID string, status api.TaskStatus, nodeName string) {
	h.t.Helper()
	task, ok := h.tasks[jobID]
	if !ok {
		h.t.Fatalf("no task registered for job %s", jobID)
	}
	task.Status = status
	task.NodeName = nodeName
}

func (h *scenarioHarness) deleteConfigMap() {
	h.t.Helper()
	if err := h.client.CoreV1().ConfigMaps(pinnedScheduleCMNamespace).
		Delete(context.TODO(), pinnedScheduleCMName, metav1.DeleteOptions{}); err != nil {
		h.t.Fatalf("delete ConfigMap failed: %v", err)
	}
}

func TestScenarioMigrationSucceeds(t *testing.T) {
	h := newScenarioHarness(t)

	h.runSession("session 1: start")
	if h.dh.run == nil {
		t.Fatalf("the round did not start")
	}
	if reason := h.evictions[mockPodName1]; reason != "defragmentation" {
		t.Fatalf("eviction reason = %q, want defragmentation", reason)
	}
	h.requireLabel("true")

	h.simulate(mockDefragJobID, api.Pending, "")
	h.runSession("session 2: migrating")
	if got := h.jobState(mockDefragJobID).status; got != MigrationMigrating {
		t.Fatalf("status = %v, want %v", got, MigrationMigrating)
	}

	h.simulate(mockDefragJobID, api.Running, mockTargetNode)
	h.runSession("session 3: landed")
	if h.dh.run != nil {
		t.Fatalf("the round was not closed after every job finished")
	}
	h.requireLabel("false")
	if response := h.response(); response == nil || response.Code != responseOK {
		t.Fatalf("response = %+v, want code 200", response)
	}
	if job := h.jobResponse(mockDefragJobID); job.Status != MigrationCompleted || job.Details.Message != "success" {
		t.Fatalf("job response = %+v, want success", job)
	}
	if h.dh.targetNodes[mockDefragJobID] != nil {
		t.Fatalf("the node set outlived the migration")
	}

	h.runSession("session 4: idle")
	if h.dh.run != nil {
		t.Fatalf("a closed request was started again")
	}
}

func TestScenarioLabelDisabledAborts(t *testing.T) {
	h := newScenarioHarness(t)
	h.runSession("session 1: start")

	h.simulate(mockDefragJobID, api.Pending, "")
	h.setLabel("false")
	h.runSession("session 2: label disabled")

	if h.dh.run != nil {
		t.Fatalf("the round was not closed")
	}
	if h.dh.targetNodes[mockDefragJobID] != nil {
		t.Fatalf("the node set of an unfinished job was not cleared")
	}
	job := h.jobResponse(mockDefragJobID)
	if job.Status != MigrationFailed || !strings.Contains(job.Details.Message, "no longer true") {
		t.Fatalf("job response = %+v, want an abort reason", job)
	}
	h.requireLabel("false")
}

func TestScenarioSetInstallPreservesLayout(t *testing.T) {
	h := newScenarioHarness(t)
	job := h.env.Jobs[mockDefragJobID]
	job.SuperPods = map[string][]plugin.SuperNode{"0": {{Name: mockSourceNode}}}
	job.SuperPodsVerified = true
	job.JobReadyTag = new(bool)
	h.env.Jobs[mockDefragJobID] = job

	h.runSession("install sets")
	got := h.env.Jobs[mockDefragJobID]
	if len(got.SuperPods) != 1 || got.SuperPods["0"][0].Name != mockSourceNode ||
		!got.SuperPodsVerified || *got.JobReadyTag {
		t.Fatalf("migration must not modify the job layout: %+v", got)
	}
	if targetNodes := h.dh.targetNodes[mockDefragJobID]; targetNodes == nil ||
		!hasNode(targetNodes, mockTargetNode) || hasNode(targetNodes, mockNode1) {
		t.Fatalf("target set = %+v, want only target nodes allowed", targetNodes)
	}

	h.simulate(mockDefragJobID, api.Pending, "")
	h.runSession("same set, new session")
	if targetNodes := h.dh.targetNodes[mockDefragJobID]; targetNodes == nil ||
		!hasNode(targetNodes, mockTargetNode) {
		t.Fatalf("migration set changed unexpectedly: %+v", targetNodes)
	}

	// A target node that turns unhealthy releases the constraint immediately
	// and lets the job fall back to the original scheduling policy.
	h.setNodeUnhealthy(mockTargetNode)
	h.runSession("target unhealthy")
	if h.dh.run != nil {
		t.Fatalf("the round was not closed after the target became unusable")
	}
	if h.dh.targetNodes[mockDefragJobID] != nil {
		t.Fatal("migration node set survived the fallback")
	}
	jobResp := h.jobResponse(mockDefragJobID)
	if jobResp.Status != MigrationFailed ||
		!strings.Contains(jobResp.Details.Message, "target node validation failed") ||
		!strings.Contains(jobResp.Details.Message, "fallback to original scheduling strategy") {
		t.Fatalf("job response = %+v, want a target validation fallback", jobResp)
	}
}

func TestScenarioTimeoutFallsBackAndClearsConstraint(t *testing.T) {
	h := newScenarioHarness(t)
	h.runSession("session 1: start")

	h.simulate(mockDefragJobID, api.Pending, "")
	h.dh.runDeadline = time.Now().Add(-time.Second)
	h.runSession("session 2: migration timeout")
	if h.dh.run != nil {
		t.Fatalf("the round was not closed")
	}
	if h.dh.targetNodes[mockDefragJobID] != nil {
		t.Fatal("migration node set survived the timeout fallback")
	}
	job := h.jobResponse(mockDefragJobID)
	if job.Status != MigrationFailed || !strings.Contains(job.Details.Message, "migration timeout") ||
		!strings.Contains(job.Details.Message, "fallback to original scheduling strategy") {
		t.Fatalf("job response = %+v, want a timeout fallback", job)
	}
	task := fakePinnedTaskInfo(mockPodName1, mockNamespace, api.JobID(mockDefragJobID), nil)
	if err := h.dh.CheckNodeNPUByTask(task, mockNode1); err != nil {
		t.Fatalf("constraint still rejects nodes after fallback: %v", err)
	}
}

func TestScenarioGlobalTimeoutClosesPartiallyCompletedRound(t *testing.T) {
	h := newScenarioHarness(t,
		migrationEntry(mockDefragJobID, mockSourceNode, mockTargetNode, mockPodName1),
		migrationEntry(mockJobID2, mockNode1, mockNode2, mockPodName2),
	)
	h.runSession("session 1: start")
	h.simulate(mockDefragJobID, api.Running, mockTargetNode)
	h.simulate(mockJobID2, api.Pending, "")
	h.runSession("session 2: job1 completed, job2 migrating")
	if got := h.jobState(mockDefragJobID).status; got != MigrationCompleted {
		t.Fatalf("job1 status = %v, want %v", got, MigrationCompleted)
	}
	if got := h.jobState(mockJobID2).status; got != MigrationMigrating {
		t.Fatalf("job2 status = %v, want %v", got, MigrationMigrating)
	}

	h.dh.runDeadline = time.Now().Add(-time.Second)
	h.runSession("session 3: global timeout")
	if h.dh.run != nil {
		t.Fatalf("the round was not closed after the global timeout")
	}
	if h.dh.targetNodes[mockJobID2] != nil {
		t.Fatalf("job2 node set survived the timeout")
	}
	if response := h.response(); response == nil || response.Code != responseFailed {
		t.Fatalf("response = %+v, want a failed round", response)
	}
	if job := h.jobResponse(mockDefragJobID); job.Status != MigrationCompleted {
		t.Fatalf("job1 response = %+v, want Completed", job)
	}
	job := h.jobResponse(mockJobID2)
	if job.Status != MigrationFailed || !strings.Contains(job.Details.Message, "migration timeout") {
		t.Fatalf("job2 response = %+v, want a timeout failure", job)
	}
}

func TestScenarioUnschedulablePendingFailsAfterTenSessions(t *testing.T) {
	h := newScenarioHarness(t)
	h.runSession("session 1: start")
	h.simulate(mockDefragJobID, api.Pending, "")

	for i := 1; i <= maxPendingSessions; i++ {
		h.runSession("pending session")
		if i < maxPendingSessions && h.dh.run == nil {
			t.Fatalf("the round ended before %d pending sessions", maxPendingSessions)
		}
	}
	if h.dh.run != nil {
		t.Fatalf("the round was not closed after %d pending sessions", maxPendingSessions)
	}
	if h.dh.targetNodes[mockDefragJobID] != nil {
		t.Fatal("migration node set survived the unschedulable fallback")
	}
	job := h.jobResponse(mockDefragJobID)
	if job.Status != MigrationFailed ||
		!strings.Contains(job.Details.Message, "unschedulable pending timeout") ||
		!strings.Contains(job.Details.Message, "fallback to original scheduling strategy") {
		t.Fatalf("job response = %+v, want an unschedulable pending failure", job)
	}
}

func TestScenarioMultipleJobsMixedOutcome(t *testing.T) {
	h := newScenarioHarness(t,
		migrationEntry(mockDefragJobID, mockSourceNode, mockTargetNode, mockPodName1),
		migrationEntry(mockJobID2, mockNode1, mockNode2, mockPodName2),
	)

	h.runSession("session 1")
	if len(h.evictions) != 2 {
		t.Fatalf("evictions = %v, want both jobs", h.evictions)
	}
	h.requireLabel("true")

	// job2's target goes down and it releases its constraint; job1 keeps migrating.
	h.simulate(mockDefragJobID, api.Pending, "")
	h.simulate(mockJobID2, api.Pending, "")
	h.setNodeUnhealthy(mockNode2)
	h.runSession("session 2")
	if got := h.jobState(mockJobID2).status; got != MigrationFailed {
		t.Fatalf("job2 status = %v, want %v", got, MigrationFailed)
	}
	if h.dh.targetNodes[mockJobID2] != nil {
		t.Fatal("job2 constraint was not cleared after its fallback")
	}
	if got := h.jobState(mockDefragJobID).status; got != MigrationMigrating {
		t.Fatalf("job1 status = %v, want %v", got, MigrationMigrating)
	}

	// job1 completes, the round closes with job2 failed.
	h.simulate(mockJobID2, api.Running, mockNode1)
	h.simulate(mockDefragJobID, api.Running, mockTargetNode)
	h.runSession("session 3")
	if h.dh.run != nil {
		t.Fatalf("the round was not closed")
	}
	if response := h.response(); response == nil || response.Code != responseFailed {
		t.Fatalf("response = %+v, want a failed round", response)
	}
	if job := h.jobResponse(mockDefragJobID); job.Status != MigrationCompleted {
		t.Fatalf("job1 response = %+v, want Completed", job)
	}
	job := h.jobResponse(mockJobID2)
	if job.Status != MigrationFailed || !strings.Contains(job.Details.Message, "target node validation failed") {
		t.Fatalf("job2 response = %+v, want a target validation fallback", job)
	}
	h.requireLabel("false")
}

func TestScenarioDeploymentSetMigration(t *testing.T) {
	h := newScenarioHarness(t)
	jobID := api.JobID(mockDefragJobID)
	job := h.env.Jobs[jobID]
	job.Owner.Kind = plugin.ReplicaSetType
	h.env.Jobs[jobID] = job
	// The request only lists pod1; the other NPU replica is not listed, so its
	// node joins the target set.
	h.ssn.Jobs[jobID] = fakeJobInfo(
		fakeTaskInfo(mockPodName1, mockSourceNode, api.Running),
		fakeTaskInfo("staying-pod", mockSourceNode, api.Running),
	)

	h.runSession("deployment start")
	if len(h.evictions) != 2 {
		t.Fatalf("evictions = %v, want both old replicas", h.evictions)
	}
	jc := h.jobState(mockDefragJobID)
	if !hasNode(jc.targetNodes, mockTargetNode) || !hasNode(jc.targetNodes, mockSourceNode) {
		t.Fatalf("targetNodes = %+v, want unlisted pod node in the target set", jc.targetNodes)
	}
	targetSet := h.dh.targetNodes[mockDefragJobID]
	if targetSet == nil || !hasNode(targetSet, mockTargetNode) || !hasNode(targetSet, mockSourceNode) ||
		hasNode(targetSet, mockNode1) {
		t.Fatalf("target set = %+v, want target set with the unlisted pod node", targetSet)
	}

	h.ssn.Jobs[jobID] = fakeJobInfo(
		fakeTaskInfo("new-migrating", "", api.Pending),
		fakeTaskInfo("new-staying", "", api.Pending),
	)
	h.runSession("deployment pending")
	if got := h.jobState(mockDefragJobID).status; got != MigrationMigrating {
		t.Fatalf("status = %v, want %v", got, MigrationMigrating)
	}

	h.ssn.Jobs[jobID] = fakeJobInfo(
		fakeTaskInfo("new-migrating", mockTargetNode, api.Running),
		fakeTaskInfo("new-staying", mockSourceNode, api.Running),
	)
	h.runSession("deployment running")
	if h.dh.run != nil {
		t.Fatalf("the round was not closed")
	}
	if job := h.jobResponse(mockDefragJobID); job.Status != MigrationCompleted {
		t.Fatalf("job response = %+v, want Completed", job)
	}
}

func TestScenarioSwapBetweenFullNodes(t *testing.T) {
	// Neither node has a free card: the round only balances because each job
	// releases the cards the other one waits for.
	h := newScenarioHarnessWithCards(t, map[string]int{mockNode1: 0, mockNode2: 0},
		migrationEntry(mockDefragJobID, mockNode1, mockNode2, mockPodName1),
		migrationEntry(mockJobID2, mockNode2, mockNode1, mockPodName2),
	)

	h.runSession("session 1: swap start")
	if h.dh.run == nil {
		t.Fatalf("the swap was rejected")
	}
	if len(h.evictions) != 2 {
		t.Fatalf("evictions = %v, want both jobs", h.evictions)
	}

	h.simulate(mockDefragJobID, api.Running, mockNode2)
	h.simulate(mockJobID2, api.Running, mockNode1)
	h.runSession("session 2: swapped")
	if h.dh.run != nil {
		t.Fatalf("the round was not closed")
	}
	if response := h.response(); response == nil || response.Code != responseOK {
		t.Fatalf("response = %+v, want code 200", response)
	}
}

func TestScenarioDeletedRequestKeepsGoing(t *testing.T) {
	h := newScenarioHarness(t)
	h.runSession("session 1: start")

	h.deleteConfigMap()
	h.simulate(mockDefragJobID, api.Running, mockTargetNode)
	h.runSession("session 2: request deleted")

	if h.dh.run != nil {
		t.Fatalf("the round was not closed")
	}
	if h.dh.targetNodes[mockDefragJobID] != nil {
		t.Fatalf("the node set outlived the migration")
	}
}
