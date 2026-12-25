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
	"encoding/json"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	k8sfake "k8s.io/client-go/kubernetes/fake"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

// startWorld is a minimal session for startRun: the request ConfigMap plus the
// nodes and tasks the request refers to.
type startWorld struct {
	client    *k8sfake.Clientset
	env       *plugin.ScheduleEnv
	ssn       *framework.Session
	tasks     map[string]*api.TaskInfo
	evictions map[string]string
}

func newStartWorld(t *testing.T, jobs []*MigrationJob, labels map[string]string,
	freeCards map[string]int) *startWorld {
	t.Helper()
	payload, err := json.Marshal(jobs)
	if err != nil {
		t.Fatalf("marshal migration jobs failed: %v", err)
	}
	cm := fakeConfigMap(map[string]string{requestKey: string(payload)}, labels)
	cm.Name = pinnedScheduleCMName
	cm.Namespace = pinnedScheduleCMNamespace
	client := k8sfake.NewSimpleClientset(cm)
	w := &startWorld{
		client: client,
		env: &plugin.ScheduleEnv{
			FrameAttr:    plugin.VolcanoFrame{KubeClient: client},
			ClusterCache: plugin.ClusterCache{Nodes: map[string]plugin.NPUNode{}, Jobs: map[api.JobID]plugin.SchedulerJob{}},
		},
		ssn:       &framework.Session{Jobs: map[api.JobID]*api.JobInfo{}},
		tasks:     map[string]*api.TaskInfo{},
		evictions: map[string]string{},
	}
	jobAttr := util.SchedulerJobAttr{NPUJob: &util.NPUJob{ReqNPUNum: 1}}
	for _, job := range jobs {
		w.env.Jobs[api.JobID(job.JobID)] = plugin.SchedulerJob{
			SchedulerJobAttr: jobAttr,
			Owner: plugin.OwnerInfo{
				OwnerReference: metav1.OwnerReference{UID: types.UID(job.JobID)},
			},
		}
		var tasks []*api.TaskInfo
		for _, block := range job.RaBlockSet {
			for _, src := range block.Source {
				w.env.Nodes[src.NodeName] = nodeWithFreeCards(src.NodeName, freeCards)
				if src.PodName != "" {
					tasks = append(tasks, fakeTaskInfo(src.PodName, src.NodeName, api.Running))
				}
			}
			for _, tgt := range block.Target {
				w.env.Nodes[tgt.NodeName] = nodeWithFreeCards(tgt.NodeName, freeCards)
			}
		}
		w.ssn.Jobs[api.JobID(job.JobID)] = fakeJobInfo(tasks...)
		if len(tasks) > 0 {
			w.tasks[job.JobID] = tasks[0]
		}
	}
	return w
}

// nodeWithFreeCards builds a node of the world. A nil map gives every node a
// generous amount of free cards, an explicit map pins the exact number.
func nodeWithFreeCards(name string, freeCards map[string]int) plugin.NPUNode {
	if freeCards == nil {
		return fakeNPUNodeWithFreeCards(name, 8)
	}
	if free, ok := freeCards[name]; ok {
		return fakeNPUNodeWithFreeCards(name, free)
	}
	return fakeHealthyNPUNode(name)
}

func (w *startWorld) handler(faultHandle plugin.FaultHandler) *DefragHandler {
	dh := NewHandler(faultHandle)
	dh.evictFn = func(_ *framework.Session, task *api.TaskInfo, reason string) error {
		w.evictions[task.Name] = reason
		task.Status = api.Releasing
		return nil
	}
	return dh
}

func (w *startWorld) storeResponse(t *testing.T, response *DefragResponse) {
	t.Helper()
	payload, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response failed: %v", err)
	}
	cm := getConfigMap(t, w.client)
	cm.Data[responseKey] = string(payload)
	if _, err := w.client.CoreV1().ConfigMaps(pinnedScheduleCMNamespace).
		Update(context.TODO(), cm, metav1.UpdateOptions{}); err != nil {
		t.Fatalf("store response failed: %v", err)
	}
}

func TestStartRun(t *testing.T) {
	validJob := func() *MigrationJob {
		return fakeMigrationJob(fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))
	}
	enabled := map[string]string{enableLabel: "true"}

	t.Run("an already handled request is not started again", func(t *testing.T) {
		w := newStartWorld(t, []*MigrationJob{validJob()}, enabled, map[string]int{mockTargetNode: 1})
		w.storeResponse(t, &DefragResponse{Code: responseOK})
		dh := w.handler(nil)
		dh.startRun(w.env, w.ssn)
		if dh.run != nil || len(w.evictions) != 0 {
			t.Fatalf("startRun() restarted a handled request: run=%v evictions=%v", dh.run, w.evictions)
		}
		if label := getConfigMap(t, w.client).Labels[enableLabel]; label != "false" {
			t.Fatalf("label = %q, want false", label)
		}
	})

	t.Run("an unreadable request is rejected", func(t *testing.T) {
		cm := fakeConfigMap(map[string]string{requestKey: "not json"}, enabled)
		cm.Name = pinnedScheduleCMName
		cm.Namespace = pinnedScheduleCMNamespace
		w := newStartWorld(t, []*MigrationJob{validJob()}, enabled, map[string]int{mockTargetNode: 1})
		if _, err := w.client.CoreV1().ConfigMaps(pinnedScheduleCMNamespace).
			Update(context.TODO(), cm, metav1.UpdateOptions{}); err != nil {
			t.Fatalf("store request failed: %v", err)
		}
		dh := w.handler(nil)
		dh.startRun(w.env, w.ssn)
		if dh.run != nil || len(w.evictions) != 0 {
			t.Fatalf("startRun() accepted an unreadable request")
		}
		stored := getConfigMap(t, w.client)
		response := parseDefragResponse(stored)
		if response == nil || response.Code != responseFailed || stored.Labels[enableLabel] != "false" {
			t.Fatalf("the request was not rejected with a response: %+v", response)
		}
	})

	t.Run("one invalid entry rejects the whole round", func(t *testing.T) {
		invalid := &MigrationJob{JobID: mockJobID2}
		w := newStartWorld(t, []*MigrationJob{validJob(), invalid}, enabled, map[string]int{mockTargetNode: 1})
		dh := w.handler(nil)
		dh.startRun(w.env, w.ssn)
		if dh.run != nil || len(w.evictions) != 0 {
			t.Fatalf("startRun() started a partially valid round: run=%v evictions=%v", dh.run, w.evictions)
		}
		response := parseDefragResponse(getConfigMap(t, w.client))
		if response == nil || response.Code != responseFailed || len(response.Jobs) != 2 ||
			response.Jobs[1].Details.Message == "" {
			t.Fatalf("rejection response = %+v, want both entries with a reason", response)
		}
	})

	t.Run("a fault rescheduling conflict yields without a response", func(t *testing.T) {
		w := newStartWorld(t, []*MigrationJob{validJob()}, enabled, map[string]int{mockTargetNode: 1})
		dh := w.handler(fakeConflictHandler{})
		dh.startRun(w.env, w.ssn)
		if dh.run != nil || len(w.evictions) != 0 {
			t.Fatalf("startRun() did not yield to fault rescheduling")
		}
		cm := getConfigMap(t, w.client)
		if cm.Data[responseKey] != "" || cm.Labels[enableLabel] != "true" {
			t.Fatalf("a yielding round must keep the request untouched: %v/%q",
				cm.Data[responseKey], cm.Labels[enableLabel])
		}
	})
}
