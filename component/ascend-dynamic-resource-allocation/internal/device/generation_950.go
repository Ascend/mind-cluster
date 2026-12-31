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

package device

import (
	"fmt"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/utils/ptr"

	"ascend-common/common-utils/hwlog"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// AscendNPUGeneration handles discovery, resource reporting, and mount ID mapping for whole NPUs.
type AscendNPUGeneration struct {
	AscendCommonGeneration
}

// Ascend950Generation handles Ascend950 devices.
type Ascend950Generation struct {
	AscendNPUGeneration
}

// NewAscend950Generation creates an Ascend950 generation instance.
func NewAscend950Generation() *Ascend950Generation {
	return &Ascend950Generation{}
}

// ListNpuDevices returns one physical NPU per logical ID in the device list.
// The reported count can include IDs that the device manager filtered out.
func (g *AscendNPUGeneration) ListNpuDevices() ([]NpuDevice, error) {
	devType := g.dmgr.GetDevType()
	_, devList, err := g.dmgr.GetDeviceList()
	if err != nil {
		return nil, fmt.Errorf("%s enumerate devices: %w", devType, err)
	}
	devs := make([]NpuDevice, 0, len(devList))
	for _, logicID := range devList {
		dev, err := g.buildNpuDevice(logicID)
		if err != nil {
			return nil, fmt.Errorf("%s query physical ID for logical ID %d: %w", devType, logicID, err)
		}
		devs = append(devs, dev)
	}
	hwlog.RunLog.Infof("%s enumerated %d devices", devType, len(devs))
	return devs, nil
}

// buildNpuDevice looks up the physical ID and uses it in the published device name.
func (g *AscendNPUGeneration) buildNpuDevice(logicID int32) (NpuDevice, error) {
	phyID, err := g.dmgr.GetPhysicIDFromLogicID(logicID)
	if err != nil {
		return NpuDevice{}, err
	}
	dev := NpuDevice{
		DevType:    g.dmgr.GetDevType(),
		DeviceName: fmt.Sprintf("%s-%d", consts.NPUNamePrefix, phyID),
		LogicID:    logicID,
		PhyID:      phyID,
		Kind:       PhysicalDevice,
	}
	g.fillChipName(&dev)
	return dev, nil
}

// DeviceAttributes publishes the type, physicId and chipName for 950 devices.
// chipName comes from the enumeration snapshot, so publishing never calls DCMI.
func (g *AscendNPUGeneration) DeviceAttributes(dev NpuDevice) map[resourceapi.QualifiedName]resourceapi.DeviceAttribute {
	attributes := map[resourceapi.QualifiedName]resourceapi.DeviceAttribute{
		attrKeyType:       {StringValue: ptr.To(consts.NPUNamePrefix)},
		attrKeyPhysicID:   {IntValue: ptr.To(int64(dev.PhyID))},
		attrKeyChipName:   {StringValue: ptr.To(dev.ChipName)},
		attrKeyDeviceKind: {StringValue: ptr.To(string(dev.Kind))},
	}
	return attributes
}

// DeviceCapacity returns nil because whole devices are allocated exclusively.
func (g *AscendNPUGeneration) DeviceCapacity(_ NpuDevice) map[resourceapi.QualifiedName]resourceapi.DeviceCapacity {
	return nil
}

// PhyIDToMountID resolves the current logical ID for the CDI device node.
func (g *AscendNPUGeneration) PhyIDToMountID(phyID int32) (int32, error) {
	return g.dmgr.GetLogicIDFromPhysicID(phyID)
}
