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

package flusher

import (
	"context"
	"errors"
	"testing"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	fwcollect "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/collect"
)

// The hyper-plane test vocabulary: the built-in UB port-down code routes
// through the config's hyper-plane set; the drop code stays on the chip
// plane (the UB filter must not own it).
const testUBCode = int64(0x81B18603)

// fakeUBPortReader scripts the UB-port answer per device and counts the
// real queries (the cycle-share assertions read the counter).
type fakeUBPortReader struct {
	down        map[string]int
	bondingDown map[string]int
	err         error
	reads       int
}

func (f *fakeUBPortReader) PortDownCounts(_ context.Context, deviceID string) (adapter.PortDownCounts, error) {
	f.reads++
	if f.err != nil {
		return adapter.PortDownCounts{}, f.err
	}
	return adapter.PortDownCounts{
		UBDownCnt:      f.down[deviceID],
		BondingDownCnt: f.bondingDown[deviceID],
	}, nil
}

// ubEvent builds one hyper-plane event of the test device.
func ubEvent(assertion string, occurTime int64) common.FaultEvent {
	return common.FaultEvent{
		Domain:    testDeviceDomain,
		ID:        testDeviceID,
		Code:      npu.FormatFaultCode(testUBCode),
		OccurTime: occurTime,
		Assertion: assertion,
		Source:    npu.UBDiffSource,
	}
}

func TestUBFlushOccurLandsRecord(t *testing.T) {
	dev := newDevice()
	cycle := cycleOf(ubEvent(common.AssertionOccur, 1234),
		ubEvent(common.AssertionOnce, 2000),
		dropEvent(common.AssertionOccur, 1000))
	ports := &fakeUBPortReader{down: map[string]int{}}

	if err := NewUBHyperPlaneFlush(testCfg(), ports, nil, nil).Flush(context.Background(), devicesOf(dev), cycle); err != nil {
		t.Fatalf("flush: %v", err)
	}

	// the occur lands the hyper-plane record; the once event and the
	// chip-plane drop event never reach it, and the pure occur batch
	// never queries the port state
	records := dev.Faults[npu.FormatFaultCode(testUBCode)]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	if records[0].FirstOccurTime != 1234 {
		t.Errorf("first occur time = %d, want 1234", records[0].FirstOccurTime)
	}
	if records[0].Origin != common.OriginRaw {
		t.Errorf("origin = %q, want raw", records[0].Origin)
	}
	if _, ok := dev.Faults[npu.FormatFaultCode(testDropCode)]; ok {
		t.Error("the chip-plane drop code landed in the UB flusher")
	}
	if ports.reads != 0 {
		t.Errorf("reads = %d, want 0 on a pure occur batch", ports.reads)
	}
}

func TestUBFlushRecovery(t *testing.T) {
	tests := []struct {
		name        string
		down        int
		err         error
		wantRecords int
	}{
		{name: "ports up"},
		{name: "ports down", down: 2, wantRecords: 1},
		{name: "query failure", err: errors.New("port query failed"), wantRecords: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dev := newDevice()
			pending := NewPendingRevokes()
			ports := &fakeUBPortReader{down: map[string]int{dev.ID: tt.down}, err: tt.err}
			window := NewUBCycleWindow()
			ub := NewUBHyperPlaneFlush(testCfg(), ports, pending, window)

			runFlush(t, ub, dev, ubEvent(common.AssertionOccur, 1000))
			runFlush(t, ub, dev, ubEvent(common.AssertionRecover, 2000))
			records := dev.Faults[npu.FormatFaultCode(testUBCode)]
			if len(records) != tt.wantRecords {
				t.Fatalf("records after recover = %+v, want %d", records, tt.wantRecords)
			}
			if len(records) > 0 && records[0].FirstOccurTime != 1000 {
				t.Errorf("guard changed the first occur time: %+v", records[0])
			}
			if got := len(pending.Events()); got != 0 {
				t.Errorf("pending events = %d, want 0", got)
			}
			if window.State != npu.UBWindowRecovering {
				t.Errorf("window state = %d, want recovery window for the received assertion", window.State)
			}
		})
	}
}

func TestUBFlushDefersRecoverBeforeOccur(t *testing.T) {
	dev := newDevice()
	pendings := NewPendingRevokes()
	ports := &fakeUBPortReader{down: map[string]int{}}
	flusher := NewUBHyperPlaneFlush(testCfg(), ports, pendings, nil)

	// the recover runs first (no record yet — deferred), the occur lands
	// afterwards within the same cycle (the DP step order)
	if err := flusher.Flush(context.Background(), devicesOf(dev), cycleOf(
		ubEvent(common.AssertionRecover, 500),
		ubEvent(common.AssertionOccur, 1000),
	)); err != nil {
		t.Fatalf("flush: %v", err)
	}

	if records := dev.Faults[npu.FormatFaultCode(testUBCode)]; len(records) != 1 {
		t.Fatalf("records after flush = %d, want 1 (the deferred recover must not kill the landing)", len(records))
	}
	if len(pendings.Events()) != 1 {
		t.Fatalf("pending events = %d, want 1", len(pendings.Events()))
	}
}

type healthySubscription struct{}

func (healthySubscription) SubscribeFailed() bool { return false }

func TestNPUCollectAndFlushShareCycleQueries(t *testing.T) {
	ctx := context.Background()
	dev := newDevice()
	devices := devicesOf(dev)
	cfg := testCfg()
	subs := healthySubscription{}
	codes := &countingReader{fakeReader: fakeReader{codes: []int64{testDropCode}}}
	ports := &fakeUBPortReader{
		down:        map[string]int{dev.ID: 2},
		bondingDown: map[string]int{dev.ID: 1},
	}
	chip := NewBaseChipFlush(cfg, codes, nil)
	ub := NewUBHyperPlaneFlush(cfg, ports, nil, nil)
	uboe := NewUboeFlush(cfg, nil)

	initial := cycleOf(dropEvent(common.AssertionOccur, 1000), ubEvent(common.AssertionOccur, 1000))
	if err := chip.Flush(ctx, devices, initial); err != nil {
		t.Fatalf("initial chip flush: %v", err)
	}
	if err := ub.Flush(ctx, devices, initial); err != nil {
		t.Fatalf("initial UB flush: %v", err)
	}

	cycle := cycleOf()
	for _, source := range []fwcollect.EventSource{
		collect.NewDiffSource(subs, codes, cfg),
		collect.NewUBDiffSource(subs, codes, ports, cfg),
		collect.NewUboeSource(subs, codes, ports, cfg),
	} {
		fwcollect.NewSourceCollector(source).Collect(ctx, cycle, devices)
	}
	if len(cycle.EventStream) != 1 || cycle.EventStream[0].Code != npu.FormatFaultCode(npu.UboePortDownCode) ||
		cycle.EventStream[0].Assertion != common.AssertionOccur {
		t.Fatalf("collect events = %+v, want one UBoE occur", cycle.EventStream)
	}
	if codes.queries != 1 || ports.reads != 1 {
		t.Fatalf("reads after collect = %d codes, %d ports, want 1 each", codes.queries, ports.reads)
	}

	// The Flush stage must still see the values collected earlier this cycle.
	codes.codes = nil
	ports.down[dev.ID] = 0
	ports.bondingDown[dev.ID] = 0
	cycle.EventStream = append(cycle.EventStream, dropEvent(common.AssertionRecover, 2000),
		ubEvent(common.AssertionRecover, 2000))

	for _, flusher := range []framework.Flusher{chip, ub, uboe} {
		if err := flusher.Flush(ctx, devices, cycle); err != nil {
			t.Fatalf("%s: %v", flusher.Name(), err)
		}
	}
	if codes.queries != 1 || ports.reads != 1 {
		t.Fatalf("reads after flush = %d codes, %d ports, want 1 each", codes.queries, ports.reads)
	}

	for _, code := range []int64{testDropCode, testUBCode} {
		if len(dev.Faults[npu.FormatFaultCode(code)]) != 1 {
			t.Errorf("fault %x must be retained using the collected result", code)
		}
	}
	records := dev.Faults[npu.FormatFaultCode(npu.UboePortDownCode)]
	if len(records) != 1 {
		t.Fatalf("UBoE records = %d, want 1", len(records))
	}
}
