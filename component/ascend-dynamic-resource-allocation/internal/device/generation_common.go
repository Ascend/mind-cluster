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
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

const (
	// attrKeyType is the ResourceSlice attribute key for the device type,
	// which is always npu for NPU devices.
	attrKeyType = "type"
	// attrKeyPhysicID is the ResourceSlice attribute key for physical device ID.
	attrKeyPhysicID = "physicId"
	// attrKeyChipName is the ResourceSlice attribute key for the chip name
	// reported by dmgr.GetChipInfo.
	attrKeyChipName = "chipName"
	// attrKeyDeviceKind distinguishes physical NPUs from pre-created static vNPUs.
	// It aliases consts.AttrDeviceKind so the enumeration and publish paths can
	// never drift to different keys.
	attrKeyDeviceKind = consts.AttrDeviceKind
	// attrKeyVDevID is the DCMI virtual-device ID.
	attrKeyVDevID = "vdevId"
	// attrKeyTemplate is the original DCMI template name.
	attrKeyTemplate = "template"
	// attrKeyVNPUType is the public type selected by ResourceClaims.
	attrKeyVNPUType = "vnpuType"
)

// AscendCommonGeneration holds the device manager shared by every generation.
// Each concrete generation embeds this struct to obtain dmgr and SetDmgr
// without redeclaring them; only the genuinely per-generation logic lives in
// the embedding type.
type AscendCommonGeneration struct {
	dmgr devmanager.DeviceInterface
}

// SetDmgr satisfies DraGenerationInterface via embedding. The factory calls
// this once to hand the device manager to the generation.
func (c *AscendCommonGeneration) SetDmgr(d devmanager.DeviceInterface) {
	c.dmgr = d
}

// GetDevType returns the device type reported by the device manager.
func (c *AscendCommonGeneration) GetDevType() string {
	return c.dmgr.GetDevType()
}

// GetProductTypes returns the product type array reported by the device manager.
func (c *AscendCommonGeneration) GetProductTypes() []string {
	return c.dmgr.GetProductTypeArray()
}

// fillChipName reads the chip name once during enumeration and stores it on the
// device, so the publish path never calls DCMI. A failed read only logs and
// leaves the name empty: the card is still published, because hiding a whole
// card over one optional metadata read would take its capacity away from the
// scheduler.
func (c *AscendCommonGeneration) fillChipName(dev *NpuDevice) {
	info, err := c.dmgr.GetChipInfo(dev.LogicID)
	if err != nil || info == nil {
		hwlog.RunLog.Warnf("chip name of logic device %d is unreadable (err=%v, infoNil=%v), "+
			"publishing the device with an empty chipName", dev.LogicID, err, info == nil)
		return
	}
	dev.ChipName = info.Name
}
