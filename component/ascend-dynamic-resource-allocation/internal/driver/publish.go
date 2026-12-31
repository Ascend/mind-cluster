/*
 * Copyright 2026 Huawei Technologies Co., Ltd.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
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

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/dynamic-resource-allocation/resourceslice"
	"k8s.io/utils/ptr"

	"ascend-common/common-utils/hwlog"
	"ascend-dynamic-resource-allocation/internal/device"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// buildPublishedDevices assembles the ResourceSlice pool for both publish
// paths: the startup publish passes the default Healthy health, the fault
// republish passes the health of the published view. Sharing it keeps the two
// slices field-for-field identical except for the health conclusions, and the
// returned names are the published device names in inventory order. In dynamic
// hard partition mode each device also publishes its per-device capacity.
func buildPublishedDevices(nodeName string, devs []*device.NpuDevice, gen DraGenerationInterface,
	isDynamicHardPartitionMode bool, health func(logicID int32) (chip, network string)) (resourceslice.DriverResources, []string) {
	devices := make([]resourceapi.Device, 0, len(devs))
	names := make([]string, 0, len(devs))
	for _, dev := range devs {
		name := strings.ToLower(dev.DeviceName)
		var capacity map[resourceapi.QualifiedName]resourceapi.DeviceCapacity
		if isDynamicHardPartitionMode {
			capacity = gen.DeviceCapacity(*dev)
		}
		published := resourceapi.Device{
			Name:       name,
			Attributes: gen.DeviceAttributes(*dev),
			Capacity:   capacity,
		}
		if published.Attributes == nil {
			published.Attributes = make(map[resourceapi.QualifiedName]resourceapi.DeviceAttribute)
		}
		chipHealth, networkHealth := health(dev.LogicID)
		published.Attributes[resourceapi.QualifiedName(consts.AttrChipHealth)] =
			resourceapi.DeviceAttribute{StringValue: ptr.To(chipHealth)}
		published.Attributes[resourceapi.QualifiedName(consts.AttrNetworkHealth)] =
			resourceapi.DeviceAttribute{StringValue: ptr.To(networkHealth)}
		if len(capacity) > 0 {
			published.AllowMultipleAllocations = ptr.To(true)
			published.Attributes[consts.AttrDeviceKind] = resourceapi.DeviceAttribute{
				StringValue: ptr.To(consts.DynamicVNPUDeviceKind),
			}
		}
		devices = append(devices, published)
		names = append(names, name)
	}
	resources := resourceslice.DriverResources{
		Pools: map[string]resourceslice.Pool{
			nodeName: {
				Slices: []resourceslice.Slice{
					{Devices: devices},
				},
			},
		},
	}
	return resources, names
}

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
