/* Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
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

package domain

import (
	"fmt"
	"strconv"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/npu/config"
)

// npuDeviceNamePrefix is the unified device name prefix; the full name is
// formatted as "<prefix>-<phyID>" (e.g. "npu-0").
const npuDeviceNamePrefix = "npu"

// The identity-attribute keys of the enumerated devices: the logic/physical
// ids travel as identity attributes (e.g. the per-device publish needs the
// physical id).
const (
	// attrLogicID is the chip logic id attribute key
	attrLogicID = "logicID"
	// attrPhyID is the chip physical id attribute key
	attrPhyID = "phyID"
)

// Ascend950Generation is the Ascend950 generation implementation.
type Ascend950Generation struct {
	CommonGeneration
}

// Compile-time check: the generation satisfies the intra-domain contract.
var _ Generation = (*Ascend950Generation)(nil)

// NewAscend950Generation creates an Ascend950 generation instance.
func NewAscend950Generation() *Ascend950Generation {
	return &Ascend950Generation{}
}

// EnumerateDevices uses logic IDs for events, device state and frame identity.
// Display names use physical IDs. Device attributes carry both IDs.
func (g *Ascend950Generation) EnumerateDevices() ([]common.DeviceInfo, error) {
	devNum, devList, err := g.dmgr.GetDeviceList()
	if err != nil {
		return nil, fmt.Errorf("fault detection: enumerate npu devices: %w", err)
	}
	devices := make([]common.DeviceInfo, 0, devNum)
	for i := int32(0); i < devNum; i++ {
		logicID := devList[i]
		phyID, err := g.dmgr.GetPhysicIDFromLogicID(logicID)
		if err != nil {
			return nil, fmt.Errorf("fault detection: npu device %d physical id: %w", logicID, err)
		}
		devices = append(devices, common.DeviceInfo{
			DeviceID: strconv.Itoa(int(logicID)),
			Name:     fmt.Sprintf("%s-%d", npuDeviceNamePrefix, phyID),
			Type:     g.dmgr.GetDevType(),
			Attributes: map[string]any{
				attrLogicID: int64(logicID),
				attrPhyID:   int64(phyID),
			},
		})
	}
	return devices, nil
}

// Profile creates the Ascend950 stages with a device reader and the NPU config.
func (g *Ascend950Generation) Profile(cfg *config.Config, reporters []framework.Reporter) framework.DetectionProfile {
	return NewAscend950Profile(g.NewReader(), cfg, reporters)
}
