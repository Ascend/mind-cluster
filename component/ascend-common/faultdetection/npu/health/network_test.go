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
	"testing"

	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
)

func TestChipAndNetworkHealthByLevel(t *testing.T) {
	cfg := config.Empty().Current()
	chip, network := NewChipRule(), NewNetworkRule()
	tests := []struct {
		level       string
		chipDown    bool
		networkDown bool
	}{
		{level: "NotHandleFault"},
		{level: "SubHealthFault", networkDown: true},
		{"RestartRequest", true, true},
		{"RestartBusiness", true, true},
		{"FreeRestartNPU", true, true},
		{"RestartNPU", true, true},
		{"PreSeparateNPU", true, true},
		{"SeparateNPU", true, true},
		{"ManuallySeparateNPU", true, true},
		{"NoSuchLevel", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			device := deviceWithFaults(fault(testChipCode, tt.level), fault(npu.UboePortDownCode, tt.level))
			checkHealth(t, "chip", chip.HealthyState(projectDevice(t, device, cfg), cfg).State, tt.chipDown)
			checkHealth(t, "network", network.HealthyState(projectDevice(t, device, cfg), cfg).State, tt.networkDown)
		})
	}
}
