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

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8sfake "k8s.io/client-go/kubernetes/fake"
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

func fakeConfigMap(data map[string]string, labels map[string]string) *v1.ConfigMap {
	return &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Labels: labels},
		Data:       data,
	}
}

func getConfigMap(t *testing.T, client *k8sfake.Clientset) *v1.ConfigMap {
	t.Helper()
	cm, err := client.CoreV1().ConfigMaps(pinnedScheduleCMNamespace).
		Get(context.TODO(), pinnedScheduleCMName, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("get ConfigMap failed: %v", err)
	}
	return cm
}

func TestParseDefragResponse(t *testing.T) {
	if parseDefragResponse(nil) != nil ||
		parseDefragResponse(fakeConfigMap(map[string]string{responseKey: "not json"}, nil)) != nil {
		t.Fatalf("invalid responses must decode to nil")
	}
	payload, _ := json.Marshal(&DefragResponse{Code: responseOK})
	if got := parseDefragResponse(fakeConfigMap(map[string]string{responseKey: string(payload)}, nil)); got == nil || got.Code != responseOK {
		t.Fatalf("parseDefragResponse() = %+v, want the stored response", got)
	}
}

func TestParseMigrationJobs(t *testing.T) {
	env := &plugin.ScheduleEnv{ClusterCache: plugin.ClusterCache{Jobs: map[api.JobID]plugin.SchedulerJob{
		api.JobID(mockDefragJobID): {Owner: plugin.OwnerInfo{
			OwnerReference: metav1.OwnerReference{UID: "owner-uid-1"}}},
	}}}
	payload := func(jobID string) *v1.ConfigMap {
		bytes, _ := json.Marshal([]*MigrationJob{fakeMigrationJobFor(jobID,
			fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))})
		return fakeConfigMap(map[string]string{requestKey: string(bytes)}, nil)
	}
	tests := []struct {
		name    string
		cm      *v1.ConfigMap
		wantLen int
		wantErr bool
	}{
		{"nil ConfigMap", nil, 0, true},
		{"invalid json", fakeConfigMap(map[string]string{requestKey: "invalid json"}, nil), 0, true},
		{"unresolved job id", payload("owner-uid-unknown"), 0, true},
		{"valid array", payload("owner-uid-1"), 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jobs, err := parseMigrationJobs(tt.cm, env)
			if (err != nil) != tt.wantErr || len(jobs) != tt.wantLen {
				t.Fatalf("parseMigrationJobs() = %d jobs, err %v; want %d, wantErr %v",
					len(jobs), err, tt.wantLen, tt.wantErr)
			}
		})
	}
}
