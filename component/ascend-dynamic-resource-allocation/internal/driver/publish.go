/*
 * Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at

 * http://www.apache.org/licenses/LICENSE-2.0

 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package driver

import (
	"context"
	"encoding/json"
	"strings"

	"k8s.io/dynamic-resource-allocation/resourceslice"

	"ascend-common/common-utils/hwlog"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// maxFaultAnnotationBytes limits the fault-detail payload. An oversized payload
// leaves the existing fault-detail annotation in place.
const maxFaultAnnotationBytes = 128 * 1024

// nodeAnnotator writes a single node annotation.
type nodeAnnotator interface {
	AddOrPatch(key, value string) error
}

// resourcePublisher writes ResourceSlices and node annotations.
type resourcePublisher struct {
	// publishSliceFn is the plugin publish path the slices walk
	publishSliceFn func(context.Context, resourceslice.DriverResources) error
	// annotator is nil when node annotation writes are unavailable.
	annotator nodeAnnotator
}

// newResourcePublisher wires the publisher over the plugin publish path
// and the node annotation port.
func newResourcePublisher(publishSliceFn func(context.Context,
	resourceslice.DriverResources) error, annotator nodeAnnotator) *resourcePublisher {
	return &resourcePublisher{publishSliceFn: publishSliceFn, annotator: annotator}
}

// PublishSlice sends the driver resources over the kubelet plugin helper
// (the helper owns the pool reconciliation: slice naming, splitting,
// shrink deletes).
func (rp *resourcePublisher) PublishSlice(ctx context.Context,
	resources resourceslice.DriverResources) error {
	return rp.publishSliceFn(ctx, resources)
}

// PublishNodeFaults patches the chip-unhealthy list and the fault-detail array.
func (rp *resourcePublisher) PublishNodeFaults(unhealthyNames []string,
	faultJSON string) {
	if rp.annotator == nil {
		if faultJSON != "" && faultJSON != "[]" {
			hwlog.RunLog.Warnf("node annotator unavailable, fault details " +
				"are logged only")
		}
		return
	}
	unhealthyValue := strings.Join(unhealthyNames, ",")
	if err := rp.annotator.AddOrPatch(consts.AnnotationNpuUnhealthy, unhealthyValue); err != nil {
		hwlog.RunLog.Errorf("publish node annotation %s failed: %v",
			consts.AnnotationNpuUnhealthy, err)
	}
	if len(faultJSON) > maxFaultAnnotationBytes {
		hwlog.RunLog.Errorf("fault detail annotation size %d exceeds the %d "+
			"byte budget, skip the write (the previous value stays)",
			len(faultJSON), maxFaultAnnotationBytes)
		return
	}
	if err := rp.annotator.AddOrPatch(consts.AnnotationNpuFault, faultJSON); err != nil {
		hwlog.RunLog.Errorf("publish node annotation %s failed: %v",
			consts.AnnotationNpuFault, err)
	}
}

// FaultTimeAndLevel records a fault code's first occurrence and effective level.
type FaultTimeAndLevel struct {
	FaultTime  int64  `json:"fault_time"`
	FaultLevel string `json:"fault_level"`
}

// DeviceFault contains the active fault codes of one type on a device.
type DeviceFault struct {
	FaultType            string                       `json:"fault_type"`
	DeviceName           string                       `json:"device_name"`
	FaultLevel           string                       `json:"fault_level"`
	FaultCode            string                       `json:"fault_code"`
	FaultTimeAndLevelMap map[string]FaultTimeAndLevel `json:"fault_time_and_level_map"`
}

// buildFaultDetailJSON encodes the groups as a JSON array, using [] for no faults.
func buildFaultDetailJSON(entries []DeviceFault) string {
	if len(entries) == 0 {
		return "[]"
	}
	data, err := json.Marshal(entries)
	if err != nil {
		hwlog.RunLog.Warnf("serialize fault detail annotation failed: %v", err)
		return "[]"
	}
	return string(data)
}
