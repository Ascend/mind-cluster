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

// Package health evaluates the chip and network dimensions of NPU fault snapshots.
package health

import (
	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/snapshot"
	"ascend-common/faultdetection/npu"
)

// DimensionChip is the chip health dimension: it covers the chip and
// hyperplane records (everything off the parameter plane).
const DimensionChip = "chip"

const chipRuleName = "npu/chip-health"

// ChipRule uses the highest effective level of chip and UB faults.
// The level table determines whether that level is healthy.
type ChipRule struct{}

var _ snapshot.HealthRule = (*ChipRule)(nil)

func NewChipRule() *ChipRule {
	return &ChipRule{}
}

// Name identifies the rule in logs and validation.
func (r *ChipRule) Name() string { return chipRuleName }

// Dimension returns the health dimension name.
func (r *ChipRule) Dimension() string {
	return DimensionChip
}

// HealthyState returns chip health and the highest effective chip or UB fault level.
func (r *ChipRule) HealthyState(device *common.DeviceFaultSnapshot, cfg common.ConfigSnapshot) snapshot.HealthResult {
	var names []string
	for _, recs := range device.Faults {
		for i := range recs {
			if recs[i].PublishedExtensions[npu.FaultExtensionPlane] == npu.PlaneParameter {
				continue
			}
			names = append(names, recs[i].RescheduleLevel)
		}
	}
	result := snapshot.HealthResult{State: common.HealthHealthy}
	if len(names) == 0 {
		return result
	}
	levels := cfg.Levels()
	var err error
	result.RescheduleLevel, err = levels.MostSeriousOf(names)
	if err != nil {
		hwlog.RunLog.Errorf("%s: failed to determine fault level of device %s: %v", r.Name(), device.DeviceID, err)
		result.State = common.HealthUnhealthy
		return result
	}
	if level, ok := levels.Level(result.RescheduleLevel); !ok || !level.Healthy {
		result.State = common.HealthUnhealthy
	}
	return result
}
