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

package util

import (
	"reflect"
	"testing"

	"k8s.io/api/core/v1"

	"volcano.sh/volcano/pkg/scheduler/api"
)

const testDpuResAnnoVal = " rdma-ub, huawei.com/ub_rdma_2 ,,huawei.com/ub_rdma_3"

func dpuNodeAnnotation() map[string]string {
	return map[string]string{DpuResourceNameKey: testDpuResAnnoVal}
}

func taskWithScalar(res map[v1.ResourceName]float64) *api.TaskInfo {
	return &api.TaskInfo{Resreq: &api.Resource{ScalarResources: res}}
}

func TestDpuResourceNames(t *testing.T) {
	cases := []struct {
		name string
		anno map[string]string
		want []string
	}{
		{"nil annotation", nil, nil},
		{"missing key", map[string]string{}, nil},
		{"empty value", map[string]string{DpuResourceNameKey: ""}, nil},
		{"blank entries trimmed", dpuNodeAnnotation(),
			[]string{"rdma-ub", "huawei.com/ub_rdma_2", "huawei.com/ub_rdma_3"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DpuResourceNames(c.anno); !reflect.DeepEqual(got, c.want) {
				t.Errorf("DpuResourceNames = %v, want %v", got, c.want)
			}
		})
	}
}

func TestIsDpuResourceName(t *testing.T) {
	anno := dpuNodeAnnotation()
	cases := []struct {
		name string
		res  string
		want bool
	}{
		{"member of the dpu set", "rdma-ub", true},
		{"second member", "huawei.com/ub_rdma_2", true},
		{"not in the dpu set", "huawei.com/other", false},
		{"empty name", "", false},
		// explicit NPU/vNPU exclusion: a node mis-reporting an NPU family
		// name inside the DPU resource annotation must not be trusted
		{"canonical npu name injected into the dpu set", NPUCardName, false},
		{"910 family name injected into the dpu set", NPU910CardName, false},
		{"static vnpu name injected into the dpu set", "huawei.com/Ascend910-2c", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsDpuResourceName(c.res, anno); got != c.want {
				t.Errorf("IsDpuResourceName(%q) = %v, want %v", c.res, got, c.want)
			}
		})
	}
}

func TestIsDpuTask(t *testing.T) {
	dpuRes := v1.ResourceName("rdma-ub")
	cases := []struct {
		name    string
		task    *api.TaskInfo
		anno    map[string]string
		wantAny bool
		wantRdm bool
	}{
		{"nil task", nil, dpuNodeAnnotation(), false, false},
		{"nil resreq", &api.TaskInfo{}, dpuNodeAnnotation(), false, false},
		{"nil annotation", taskWithScalar(map[v1.ResourceName]float64{dpuRes: 8000}), nil, false, false},
		{"one dpu card", taskWithScalar(map[v1.ResourceName]float64{dpuRes: 1000}), dpuNodeAnnotation(), true, false},
		{"full-card dpu", taskWithScalar(map[v1.ResourceName]float64{dpuRes: 8000}), dpuNodeAnnotation(), true, true},
		{"unrelated scalar only", taskWithScalar(map[v1.ResourceName]float64{"example.com/gpu": 1}), dpuNodeAnnotation(), false, false},
		{"npu task is not dpu", taskWithScalar(map[v1.ResourceName]float64{NPUCardName: 4000}), dpuNodeAnnotation(), false, false},
		{"full-card rdma keeps legacy semantics", taskWithScalar(
			map[v1.ResourceName]float64{dpuRes: 8000, "example.com/x": 1}), dpuNodeAnnotation(), true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsDpuTask(c.task, c.anno); got != c.wantAny {
				t.Errorf("IsDpuTask = %v, want %v", got, c.wantAny)
			}
			if got := IsFullDpuCardTask(c.task, c.anno); got != c.wantRdm {
				t.Errorf("IsFullDpuCardTask = %v, want %v", got, c.wantRdm)
			}
		})
	}
}

func TestGetTaskReqs(t *testing.T) {
	dpuRes := v1.ResourceName("rdma-ub")
	hard := HardScheduleMode
	cases := []struct {
		name string
		task *api.TaskInfo
		anno map[string]string
		want ReqRequests
	}{
		{"nil task", nil, dpuNodeAnnotation(), ReqRequests{}},
		{"no npu no dpu", taskWithScalar(map[v1.ResourceName]float64{"example.com/gpu": 1}), dpuNodeAnnotation(), ReqRequests{}},
		{"pure npu", taskWithScalar(map[v1.ResourceName]float64{NPUCardName: 4000}), dpuNodeAnnotation(),
			ReqRequests{NPUCardName: {ReqNum: 4, Mode: hard}}},
		{"pure dpu", taskWithScalar(map[v1.ResourceName]float64{dpuRes: 2000}), dpuNodeAnnotation(),
			ReqRequests{"rdma-ub": {ReqNum: 2, Mode: hard}}},
		{"mixed npu and dpu", taskWithScalar(map[v1.ResourceName]float64{NPUCardName: 8000, dpuRes: 4000}), dpuNodeAnnotation(),
			ReqRequests{NPUCardName: {ReqNum: 8, Mode: hard}, "rdma-ub": {ReqNum: 4, Mode: hard}}},
		{"static vnpu not recorded (out of scope)", taskWithScalar(
			map[v1.ResourceName]float64{"huawei.com/Ascend910-2c": 1000}), dpuNodeAnnotation(),
			ReqRequests{}},
		{"dpu name not in node annotation ignored", taskWithScalar(
			map[v1.ResourceName]float64{v1.ResourceName("huawei.com/ub_rdma_9"): 8000}), dpuNodeAnnotation(),
			ReqRequests{}},
		{"non-positive counts ignored", taskWithScalar(map[v1.ResourceName]float64{dpuRes: 0}), dpuNodeAnnotation(),
			ReqRequests{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := GetTaskReqs(c.task, c.anno, hard, false)
			if len(got) != len(c.want) {
				t.Fatalf("GetTaskReqs keys = %v, want %v", keysOf(got), keysOf(c.want))
			}
			for key, wantReq := range c.want {
				gotReq, ok := got[key]
				if !ok {
					t.Fatalf("GetTaskReqs missing key %q", key)
				}
				if gotReq == wantReq {
					t.Fatalf("GetTaskReqs[%q] shares pointer with want", key)
				}
				if gotReq.ReqNum != wantReq.ReqNum || gotReq.Mode != wantReq.Mode ||
					gotReq.AllowNetUnhealthy != wantReq.AllowNetUnhealthy {
					t.Errorf("GetTaskReqs[%q] = %+v, want num=%d mode=%v allow=%v",
						key, gotReq, wantReq.ReqNum, wantReq.Mode, wantReq.AllowNetUnhealthy)
				}
			}
		})
	}
}

func TestGetTaskReqsAggregatesNPUFamily(t *testing.T) {
	task := taskWithScalar(map[v1.ResourceName]float64{
		NPUCardName: 2000, NPU910CardName: 2000, "huawei.com/Ascend910-4c": 1000})
	got := GetTaskReqs(task, dpuNodeAnnotation(), SoftScheduleMode, true)
	if len(got) != 1 {
		t.Fatalf("keys = %v, want only %q", keysOf(got), NPUCardName)
	}
	req := got[NPUCardName]
	if req.ReqNum != 4 || req.Mode != SoftScheduleMode || !req.AllowNetUnhealthy {
		t.Errorf("NPU req = %+v, want num=4 soft allow=true", req)
	}
}

func keysOf(reqs ReqRequests) []string {
	keys := make([]string, 0, len(reqs))
	for k := range reqs {
		keys = append(keys, k)
	}
	return keys
}
