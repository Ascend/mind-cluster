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

package afterreport

import (
	"context"
	"testing"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
	"ascend-common/faultdetection/npu/flusher"
)

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

const testDropCode int64 = 0x40F84E00

func dropEvent(assertion string, time int64) common.FaultEvent {
	return common.FaultEvent{
		Domain: "npu", ID: "0", Code: npu.FormatFaultCode(testDropCode), Assertion: assertion, OccurTime: time,
	}
}

func TestRevokerClearsFaultAfterItsReportCycle(t *testing.T) {
	cfg := config.Empty()
	tests := []struct {
		name   string
		new    func(*flusher.PendingRevokes) framework.Flusher
		events []common.FaultEvent
	}{
		{
			name: "npu/deferred-recovery-revoker",
			new: func(pending *flusher.PendingRevokes) framework.Flusher {
				return flusher.NewBaseChipFlush(cfg, nil, pending)
			},
			events: []common.FaultEvent{
				dropEvent(common.AssertionRecover, 500),
				dropEvent(common.AssertionOccur, 1000),
			},
		},
		{
			name: "npu/once-revoker",
			new: func(pending *flusher.PendingRevokes) framework.Flusher {
				return flusher.NewOnceFlush(pending)
			},
			events: []common.FaultEvent{dropEvent(common.AssertionOnce, 1000)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dev := &common.DeviceStatus{Domain: "npu", ID: "0", Faults: map[string][]common.FaultRecord{}}
			devices := map[string]*common.DeviceStatus{dev.ID: dev}
			pending := flusher.NewPendingRevokes()
			revoker := NewRevoker(tt.name, pending)
			if revoker.Name() != tt.name {
				t.Errorf("revoker name = %q, want %q", revoker.Name(), tt.name)
			}

			cycle := &common.CycleData{Config: cfg.Current(), EventStream: tt.events}
			if err := tt.new(pending).Flush(context.Background(), devices, cycle); err != nil {
				t.Fatalf("Flush: %v", err)
			}
			if len(dev.Faults[npu.FormatFaultCode(testDropCode)]) != 1 || len(pending.Events()) != 1 {
				t.Fatalf("fault must survive for reporting with one pending revocation: %v, %v",
					dev.Faults, pending.Events())
			}
			if err := revoker.AfterReport(devices); err != nil {
				t.Fatalf("AfterReport: %v", err)
			}
			if len(dev.Faults) != 0 || len(pending.Events()) != 0 {
				t.Errorf("revocation left faults %v or pending events %v", dev.Faults, pending.Events())
			}
		})
	}
}

func TestRevokerSkipsAbsentFaultsAndKeepsLaterRecords(t *testing.T) {
	first := common.FaultRecord{Code: npu.FormatFaultCode(testDropCode), FirstOccurTime: 1000}
	second := common.FaultRecord{Code: npu.FormatFaultCode(testDropCode), FirstOccurTime: 2000}
	dev := &common.DeviceStatus{Domain: "npu", ID: "0", Faults: map[string][]common.FaultRecord{
		npu.FormatFaultCode(testDropCode): {first, second},
	}}
	event := dropEvent(common.AssertionRecover, 500)
	missingDevice := event
	missingDevice.ID = "missing"
	missingCode := event
	missingCode.Code = npu.FormatFaultCode(testDropCode + 1)
	pending := flusher.NewPendingRevokes()
	for _, item := range []common.FaultEvent{missingDevice, missingCode, event} {
		pending.Add(item)
	}

	if err := NewRevoker("test", pending).AfterReport(map[string]*common.DeviceStatus{dev.ID: dev}); err != nil {
		t.Fatalf("AfterReport: %v", err)
	}
	records := dev.Faults[npu.FormatFaultCode(testDropCode)]
	if len(records) != 1 || records[0].FirstOccurTime != second.FirstOccurTime || len(pending.Events()) != 0 {
		t.Errorf("remaining records = %+v, pending events = %v", records, pending.Events())
	}
}
