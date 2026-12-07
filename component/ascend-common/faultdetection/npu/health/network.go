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

package health

import (
	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/snapshot"
	"ascend-common/faultdetection/npu"
)

// DimensionNetwork identifies health for the parameter plane.
const DimensionNetwork = "network"

const networkRuleName = "npu/network-health"

// networkHealthyLevel is the only effective fault level that keeps the network healthy.
const networkHealthyLevel = npu.LevelNotHandleFault

// NetworkRule evaluates faults on the parameter plane.
type NetworkRule struct{}

var _ snapshot.HealthRule = (*NetworkRule)(nil)

func NewNetworkRule() *NetworkRule {
	return &NetworkRule{}
}

// Name identifies the rule in logs.
func (r *NetworkRule) Name() string {
	return networkRuleName
}

// Dimension keys the conclusion by: the network dimension.
func (r *NetworkRule) Dimension() string {
	return DimensionNetwork
}

// HealthyState returns network health and the highest effective parameter-plane level.
// The network is healthy when there is no matching fault or the level is NotHandleFault.
func (r *NetworkRule) HealthyState(device *common.DeviceFaultSnapshot, cfg common.ConfigSnapshot) snapshot.HealthResult {
	var names []string
	for _, recs := range device.Faults {
		for i := range recs {
			if recs[i].PublishedExtensions[npu.FaultExtensionPlane] != npu.PlaneParameter {
				continue
			}
			names = append(names, recs[i].RescheduleLevel)
		}
	}
	result := snapshot.HealthResult{State: common.HealthHealthy}
	if len(names) == 0 {
		return result
	}
	var err error
	result.RescheduleLevel, err = cfg.Levels().MostSeriousOf(names)
	if err != nil {
		hwlog.RunLog.Errorf("%s: failed to determine fault level of device %s: %v", r.Name(), device.DeviceID, err)
		result.State = common.HealthUnhealthy
		return result
	}
	if result.RescheduleLevel != networkHealthyLevel {
		result.State = common.HealthUnhealthy
	}
	return result
}
