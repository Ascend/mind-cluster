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
	"context"
	"testing"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
	"ascend-common/faultdetection/npu/snapshot"
)

const testChipCode int64 = 0x40F84E00

func deviceWithFaults(records ...common.FaultRecord) *common.DeviceStatus {
	device := &common.DeviceStatus{Faults: make(map[string][]common.FaultRecord)}
	for _, record := range records {
		key := record.Code
		device.Faults[key] = append(device.Faults[key], record)
	}
	return device
}

func projectDevice(t *testing.T, device *common.DeviceStatus, cfg common.ConfigSnapshot) *common.DeviceFaultSnapshot {
	t.Helper()
	dst := &common.DeviceFaultSnapshot{Faults: make(map[string][]common.FaultSnapshot)}
	for code, records := range device.Faults {
		for _, record := range records {
			dst.Faults[code] = append(dst.Faults[code], common.FaultSnapshot{FaultRecord: record})
		}
	}
	if err := (snapshot.PlaneSnapshotter{}).Snapshot(context.Background(), dst, device, &common.CycleData{Config: cfg}); err != nil {
		t.Fatal(err)
	}
	return dst
}

func fault(code int64, level string) common.FaultRecord {
	return common.FaultRecord{Code: npu.FormatFaultCode(code), RescheduleLevel: level}
}

func TestChipRuleByPlane(t *testing.T) {
	cfg := config.Empty().Current()
	chip := NewChipRule()
	tests := []struct {
		name      string
		records   []common.FaultRecord
		unhealthy bool
	}{
		{name: "empty"},
		{name: "chip only", records: []common.FaultRecord{fault(testChipCode, "RestartNPU")}, unhealthy: true},
		{name: "UB only", records: []common.FaultRecord{fault(npu.UBPortDownCode, "RestartNPU")}, unhealthy: true},
		{name: "parameter plane", records: []common.FaultRecord{fault(npu.UboePortDownCode, "SeparateNPU")}},
		{name: "chip sub-health", records: []common.FaultRecord{fault(testChipCode, "SubHealthFault")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := deviceWithFaults(tt.records...)
			checkHealth(t, "chip", chip.HealthyState(projectDevice(t, device, cfg), cfg).State, tt.unhealthy)
		})
	}
}

func checkHealth(t *testing.T, dimension, got string, unhealthy bool) {
	t.Helper()
	want := common.HealthHealthy
	if unhealthy {
		want = common.HealthUnhealthy
	}
	if got != want {
		t.Errorf("%s health = %q, want %q", dimension, got, want)
	}
}
