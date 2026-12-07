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
	"ascend-common/faultdetection/framework/flush"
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

func TestSeverityFallbackFeedsTheCorrespondingHealthDimension(t *testing.T) {
	cfg := config.Empty().Current()
	chip, network := NewChipRule(), NewNetworkRule()
	for _, tc := range []struct {
		code        int64
		chipDown    bool
		networkDown bool
	}{
		{code: testChipCode, chipDown: true},
		{code: npu.UboePortDownCode, networkDown: true},
	} {
		device := deviceWithFaults()
		flush.Land(device, common.FaultEvent{Code: npu.FormatFaultCode(tc.code), Severity: npu.SeverityMinor}, cfg)
		checkHealth(t, "chip with Minor fault", chip.HealthyState(projectDevice(t, device, cfg), cfg).State, false)
		checkHealth(t, "network with Minor fault", network.HealthyState(projectDevice(t, device, cfg), cfg).State, false)

		flush.Land(device, common.FaultEvent{Code: npu.FormatFaultCode(tc.code), Severity: "Major"}, cfg)
		checkHealth(t, "chip with Major fault", chip.HealthyState(projectDevice(t, device, cfg), cfg).State, tc.chipDown)
		checkHealth(t, "network with Major fault", network.HealthyState(projectDevice(t, device, cfg), cfg).State, tc.networkDown)
	}
}

func TestHealthRulesByPlane(t *testing.T) {
	cfg := config.Empty().Current()
	chip, network := NewChipRule(), NewNetworkRule()
	if chip.Name() != "npu/chip-health" || chip.Dimension() != "chip" {
		t.Errorf("chip rule name/dimension = %s/%s", chip.Name(), chip.Dimension())
	}
	if network.Name() != "npu/network-health" || network.Dimension() != "network" {
		t.Errorf("network rule name/dimension = %s/%s", network.Name(), network.Dimension())
	}

	chipFault := fault(testChipCode, "RestartNPU")
	ubFault := fault(npu.UBPortDownCode, "RestartNPU")
	networkFault := fault(npu.UboePortDownCode, "SeparateNPU")
	tests := []struct {
		name        string
		records     []common.FaultRecord
		chipDown    bool
		networkDown bool
	}{
		{name: "empty"},
		{name: "chip only", records: []common.FaultRecord{chipFault}, chipDown: true},
		{name: "UB only", records: []common.FaultRecord{ubFault}, chipDown: true},
		{name: "UBoE only", records: []common.FaultRecord{networkFault}, networkDown: true},
		{
			name: "unmapped code belongs to chip", chipDown: true,
			records: []common.FaultRecord{fault(0xDEADBEEF, "RestartNPU")},
		},
		{
			name: "worst level in each plane wins", chipDown: true, networkDown: true,
			records: []common.FaultRecord{
				fault(testChipCode, "SubHealthFault"), ubFault,
				fault(npu.UboePortDownCode, "NotHandleFault"), networkFault,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := deviceWithFaults(tt.records...)
			checkHealth(t, "chip", chip.HealthyState(projectDevice(t, device, cfg), cfg).State, tt.chipDown)
			checkHealth(t, "network", network.HealthyState(projectDevice(t, device, cfg), cfg).State, tt.networkDown)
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
