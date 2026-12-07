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
	"testing"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
)

// testLinkCode is a second parameter-plane code (the link down), unknown to
// the test config: it exercises the plain transfer of the non-UBoE
// parameter-plane codes.
const testLinkCode = int64(0x81078603)

// portEvent builds one UBoE port-down event of the test device (the test
// config judges the code to RestartNPU).
func portEvent(assertion string, occurTime int64) common.FaultEvent {
	return common.FaultEvent{
		Domain:    testDeviceDomain,
		ID:        testDeviceID,
		Code:      npu.FormatFaultCode(testPortCode),
		OccurTime: occurTime,
		Assertion: assertion,
		Source:    npu.UboeDiffSource,
		Severity:  "critical",
	}
}

// linkEvent builds one link-down event (unknown to the test config, so it
// routes through the unknown-code fail-safe).
func linkEvent(assertion string, occurTime int64) common.FaultEvent {
	return common.FaultEvent{
		Domain:    testDeviceDomain,
		ID:        testDeviceID,
		Code:      npu.FormatFaultCode(testLinkCode),
		OccurTime: occurTime,
		Assertion: assertion,
		Source:    npu.DcmiSubscriptionSource,
	}
}

func TestUboeFlushOccurrence(t *testing.T) {
	dev := newDevice()
	runFlush(t, NewUboeFlush(testCfg(), nil), dev, portEvent(common.AssertionOccur, 1234))
	records := dev.Faults[npu.FormatFaultCode(testPortCode)]
	if len(records) != 1 {
		t.Fatalf("records after occur = %+v, want one", records)
	}
	record := records[0]
	if record.Code != npu.FormatFaultCode(testPortCode) || record.FirstOccurTime != 1234 ||
		record.Origin != common.OriginRaw || record.StaticLevel != levelRestart || record.RescheduleLevel != levelRestart {
		t.Errorf("unexpected UBoE record: %+v", record)
	}
}

func TestUboeFlushRepeatedOccurKeepsFirstOccurrence(t *testing.T) {
	dev := newDevice()
	uboe := NewUboeFlush(testCfg(), nil)
	ctx := context.Background()

	if err := uboe.Flush(ctx, devicesOf(dev),
		cycleOf(portEvent(common.AssertionOccur, 1000))); err != nil {
		t.Fatalf("first flush: %v", err)
	}
	if err := uboe.Flush(ctx, devicesOf(dev),
		cycleOf(portEvent(common.AssertionOccur, 2000))); err != nil {
		t.Fatalf("second flush: %v", err)
	}

	records := dev.Faults[npu.FormatFaultCode(testPortCode)]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	if records[0].FirstOccurTime != 1000 {
		t.Errorf("first occur time = %d, want 1000", records[0].FirstOccurTime)
	}
}

func TestUboeFlushRecovery(t *testing.T) {
	for _, withRecord := range []bool{true, false} {
		dev := newDevice()
		pending := NewPendingRevokes()
		uboe := NewUboeFlush(testCfg(), pending)
		if withRecord {
			runFlush(t, uboe, dev, portEvent(common.AssertionOccur, 1000))
		}
		runFlush(t, uboe, dev, portEvent(common.AssertionRecover, 2000))
		if _, exists := dev.Faults[npu.FormatFaultCode(testPortCode)]; exists {
			t.Fatalf("recovered port-down code is still active")
		}
		want := 1
		if withRecord {
			want = 0
		}
		if got := len(pending.Events()); got != want {
			t.Errorf("pending events = %d, want %d withRecord=%v", got, want, withRecord)
		}
	}
}

// TestUboeFlushLinkDownPlainTransfer pins the plain transfer of the
// non-UBoE parameter-plane codes: occur lands, recover revokes — no port
// query involved.
func TestUboeFlushLinkDownPlainTransfer(t *testing.T) {
	dev := newDevice()
	uboe := NewUboeFlush(testCfg(), nil)
	ctx := context.Background()

	if err := uboe.Flush(ctx, devicesOf(dev),
		cycleOf(linkEvent(common.AssertionOccur, 1000))); err != nil {
		t.Fatalf("occur flush: %v", err)
	}
	records := dev.Faults[npu.FormatFaultCode(testLinkCode)]
	if len(records) != 1 {
		t.Fatalf("records after occur = %d, want 1", len(records))
	}
	if records[0].StaticLevel != levelUnknown {
		t.Errorf("unknown code level = %q, want %q", records[0].StaticLevel, levelUnknown)
	}

	if err := uboe.Flush(ctx, devicesOf(dev),
		cycleOf(linkEvent(common.AssertionRecover, 2000))); err != nil {
		t.Fatalf("recover flush: %v", err)
	}
	if _, ok := dev.Faults[npu.FormatFaultCode(testLinkCode)]; ok {
		t.Error("recovered link-down record is still active")
	}
}

func TestUboeFlushSelectsParameterPlane(t *testing.T) {
	events := []common.FaultEvent{
		dropEvent(common.AssertionOccur, 1000), // chip plane
		portEvent(common.AssertionOccur, 2000), // parameter plane
		linkEvent(common.AssertionOccur, 3000), // parameter plane
	}

	dev := newDevice()
	runFlush(t, NewUboeFlush(testCfg(), nil), dev, events...)
	if len(dev.Faults) != 2 || len(dev.Faults[npu.FormatFaultCode(testPortCode)]) != 1 ||
		len(dev.Faults[npu.FormatFaultCode(testLinkCode)]) != 1 {
		t.Fatalf("faults = %+v, want only the two parameter-plane faults", dev.Faults)
	}
}

func TestUboeFlushSkipsUnknownDevice(t *testing.T) {
	dev := newDevice()
	uboe := NewUboeFlush(testCfg(), nil)
	occur := portEvent(common.AssertionOccur, 1000)
	occur.ID = "unknown"
	recover := portEvent(common.AssertionRecover, 2000)
	recover.ID = occur.ID

	runFlush(t, uboe, dev, occur, recover)

	if len(dev.Faults) != 0 {
		t.Errorf("unroutable events changed faults: %v", dev.Faults)
	}
}
