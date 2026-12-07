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

// onceEventOf builds one once event over an explicit code (the once
// flusher owns every plane, so the tests drive chip, parameter and
// hyper-plane codes through it).
func onceEventOf(code int64, occurTime int64) common.FaultEvent {
	return common.FaultEvent{
		Domain:    testDeviceDomain,
		ID:        testDeviceID,
		Code:      npu.FormatFaultCode(code),
		OccurTime: occurTime,
		Assertion: common.AssertionOnce,
		Source:    "test",
	}
}

// TestOnceFlushLandsAndStashes pins the DP once shape: the record lands
// (exposed by the report of the cycle) and the event is stashed for the
// after-report revocation.
func TestOnceFlushLandsAndStashes(t *testing.T) {
	dev := newDevice()
	pendings := NewPendingRevokes()

	if err := NewOnceFlush(pendings).Flush(context.Background(),
		devicesOf(dev), cycleOf(dropEvent(common.AssertionOnce, 1000))); err != nil {
		t.Fatalf("flush: %v", err)
	}

	records := dev.Faults[npu.FormatFaultCode(testDropCode)]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	if records[0].FirstOccurTime != 1000 {
		t.Errorf("first occur time = %d, want 1000", records[0].FirstOccurTime)
	}
	if records[0].Origin != common.OriginRaw {
		t.Errorf("origin = %q, want raw", records[0].Origin)
	}
	if events := pendings.Events(); len(events) != 1 || events[0].Code != npu.FormatFaultCode(testDropCode) {
		t.Errorf("stashed events = %v, want the once event", events)
	}
}

// TestOnceFlushOwnsEveryPlane pins the unified membership: the assertion,
// not the plane, routes the event — chip, parameter and hyper-plane once
// events all pass the filter and land.
func TestOnceFlushOwnsEveryPlane(t *testing.T) {
	dev := newDevice()
	pendings := NewPendingRevokes()
	codes := []int64{testDropCode, testPortCode, npu.UBPortDownCode}

	events := make([]common.FaultEvent, 0, len(codes))
	for i, code := range codes {
		events = append(events, onceEventOf(code, int64(1000+i)))
	}
	if err := NewOnceFlush(pendings).Flush(context.Background(),
		devicesOf(dev), cycleOf(events...)); err != nil {
		t.Fatalf("flush: %v", err)
	}

	for _, code := range codes {
		if records := dev.Faults[npu.FormatFaultCode(code)]; len(records) != 1 {
			t.Errorf("code %x: records = %d, want 1", code, len(records))
		}
	}
	if events := pendings.Events(); len(events) != len(codes) {
		t.Errorf("stashed events = %d, want %d", len(events), len(codes))
	}
}

// TestOnceFlushKeepsFirstOccurTime pins the repeated-occur contract: a
// second once of the same code refreshes nothing — the record keeps its
// first occurrence time and the stash carries both events (the post-report
// double revocation is a no-op on the second head removal).
func TestOnceFlushKeepsFirstOccurTime(t *testing.T) {
	dev := newDevice()
	pendings := NewPendingRevokes()
	flusher := NewOnceFlush(pendings)

	if err := flusher.Flush(context.Background(),
		devicesOf(dev), cycleOf(onceEventOf(testDropCode, 1000))); err != nil {
		t.Fatalf("first flush: %v", err)
	}
	if err := flusher.Flush(context.Background(),
		devicesOf(dev), cycleOf(onceEventOf(testDropCode, 2000))); err != nil {
		t.Fatalf("second flush: %v", err)
	}

	records := dev.Faults[npu.FormatFaultCode(testDropCode)]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	if records[0].FirstOccurTime != 1000 {
		t.Errorf("first occur time = %d, want the original 1000", records[0].FirstOccurTime)
	}
	if events := pendings.Events(); len(events) != 2 {
		t.Errorf("stashed events = %d, want 2", len(events))
	}
}

// TestOnceFlushIgnoresOtherAssertions pins the disjoint ownership: occur
// and recover events never pass the once filter (the plane flushers own
// them).
func TestOnceFlushIgnoresOtherAssertions(t *testing.T) {
	events := []common.FaultEvent{
		dropEvent(common.AssertionOccur, 1000),
		dropEvent(common.AssertionRecover, 2000),
	}
	dev := newDevice()
	pending := NewPendingRevokes()
	runFlush(t, NewOnceFlush(pending), dev, events...)
	if len(dev.Faults) != 0 || len(pending.Events()) != 0 {
		t.Fatalf("faults = %+v, pending = %+v, want both empty", dev.Faults, pending.Events())
	}
}

// TestOnceFlushUnknownDeviceStashesUnconditionally pins the DP stash
// branch: the event is stashed without a device lookup — the consumer
// routes it (and skips the unknown device); an unknown device's event
// never lands a record.
func TestOnceFlushUnknownDeviceStashesUnconditionally(t *testing.T) {
	dev := newDevice()
	pendings := NewPendingRevokes()
	event := onceEventOf(testDropCode, 1000)
	event.ID = "foreign-device"

	if err := NewOnceFlush(pendings).Flush(context.Background(),
		devicesOf(dev), cycleOf(event)); err != nil {
		t.Fatalf("flush: %v", err)
	}

	if len(dev.Faults) != 0 {
		t.Errorf("the unknown device's event landed %d entries", len(dev.Faults))
	}
	if events := pendings.Events(); len(events) != 1 {
		t.Errorf("stashed events = %d, want 1 (the stash is unconditional)", len(events))
	}
}
