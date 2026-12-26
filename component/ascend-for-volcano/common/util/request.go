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

package util

import "volcano.sh/volcano/pkg/scheduler/api"

// ScheduleMode indicates how strictly a task's NPU topology request must be satisfied.
type ScheduleMode string

const (
	// HardScheduleMode enforces strict topology locality: the requested chips
	// must fit within a single topology domain, otherwise the node is rejected.
	HardScheduleMode ScheduleMode = "hard"
	// SoftScheduleMode relaxes the topology constraint: the node fits as long as
	// it has enough usable chips, or enough chips that can be reclaimed by eviction.
	SoftScheduleMode ScheduleMode = "soft"
)

// Request describes a task's per-resource chip request used for topology
// fitting and chip selection.
type Request struct {
	// ReqNum is the chip count requested for the resource named by the
	// enclosing ReqRequests key (the NPU key or a DPU resource name); the
	// resource identity lives in the key, not in the request value.
	ReqNum int
	Mode   ScheduleMode
	// AllowNetUnhealthy tolerates parameter-plane network faults: when true,
	// chips whose parameter plane is unhealthy may still be fitted or selected.
	// Mirrors the huawei.com/parameterplane.unhealthy-tolerance annotation.
	AllowNetUnhealthy bool
}

// ParseScheduleMode converts a schedule.mode annotation value to a ScheduleMode.
// Only the literal "hard" selects HardScheduleMode; every other value
// (including empty or invalid) selects SoftScheduleMode.
func ParseScheduleMode(val string) ScheduleMode {
	if ScheduleMode(val) == HardScheduleMode {
		return HardScheduleMode
	}
	return SoftScheduleMode
}

// ReqRequests groups a task's per-resource requests by resource name, pairing
// with the node's per-resource trees by the same key; each Request keeps
// ReqNum/Mode/AllowNetUnhealthy and takes its identity from the map key.
type ReqRequests map[string]*Request

// GetTaskReqs extracts per-resource request counts: the NPU-family request
// lands on the canonical NPU key, plus one entry per requested DPU resource
// (names from the node's huawei.com/dpu.resource.name annotation). Returns
// empty when the task requests neither NPU nor DPU.
func GetTaskReqs(task *api.TaskInfo, nodeAnnotation map[string]string,
	mode ScheduleMode, allowNetUnhealthy bool) ReqRequests {
	if task == nil || task.Resreq == nil {
		return ReqRequests{}
	}
	reqs := ReqRequests{}
	dpuNames := DpuResourceNames(nodeAnnotation)
	dpuSet := make(map[string]bool, len(dpuNames))
	for _, name := range dpuNames {
		dpuSet[name] = true
	}
	for k, v := range task.Resreq.ScalarResources {
		count := int(v / NPUHexKilo)
		if count <= 0 {
			continue
		}
		req := &Request{ReqNum: count, Mode: mode, AllowNetUnhealthy: allowNetUnhealthy}
		if IsNPUResource(k) {
			if _, exists := reqs[NPUCardName]; exists {
				reqs[NPUCardName].ReqNum += count
				continue
			}
			reqs[NPUCardName] = req
			continue
		}
		if dpuSet[string(k)] {
			reqs[string(k)] = req
		}
	}
	return reqs
}
