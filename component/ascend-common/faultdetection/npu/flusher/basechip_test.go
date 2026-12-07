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

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
)

func init() {
	hwLogConfig := hwlog.LogConfig{
		OnlyToStdout: true,
	}
	hwlog.InitRunLogger(&hwLogConfig, context.Background())
}

// Test vocabulary: the drop-card code routed to RestartNPU (a chip-plane
// code, so the filter owns it and the recover guard judges it), plus a
// parameter-plane code (filtered out of the chip flusher).
const (
	testDeviceDomain = "npu"
	testDeviceID     = "0"
	testDropCode     = int64(0x40F84E00)
	testPortCode     = int64(0x81078607)
	levelHealthy     = "SubHealthFault"
	levelRestart     = "RestartNPU"
	levelUnknown     = "SeparateNPU"
)

// fakeReader scripts the demand-read code contract: the returned snapshot
// is the hardware-authoritative full code view, err simulates a failed
// read (a dropped card no longer answers).
type fakeReader struct {
	codes []int64
	err   error
}

func (f *fakeReader) CurrentCodes(_ context.Context, _ string) ([]int64, error) {
	return f.codes, f.err
}

// testConfig builds a snapshot with an explicit default for unlisted codes.
func testConfig() common.ConfigSnapshot {
	return common.NewStaticConfigSource(
		&common.FaultCodeTable{Codes: map[string]string{
			"40f84e00": levelRestart,
			"81078607": levelRestart,
		}},
		&common.FaultLevelTable{Levels: []common.FaultLevel{
			{Name: levelHealthy, Severity: 2, Healthy: true},
			{Name: levelRestart, Severity: 6},
			{Name: levelUnknown, Severity: 8},
		}}, levelUnknown, nil)
}

// newDevice builds an empty device state.
func newDevice() *common.DeviceStatus {
	return &common.DeviceStatus{
		Domain: testDeviceDomain,
		ID:     testDeviceID,
		Faults: make(map[string][]common.FaultRecord),
	}
}

// devicesOf builds the flusher device table over one test device.
func devicesOf(dev *common.DeviceStatus) map[string]*common.DeviceStatus {
	return map[string]*common.DeviceStatus{testDeviceID: dev}
}

// testCfg builds the flusher's plane-routing config (no code file — the
// plane routing rides the built-in code sets).
func testCfg() *config.Config {
	return config.NewConfig("")
}

// cycleOf builds a cycle carrier over the given events and config.
func cycleOf(events ...common.FaultEvent) *common.CycleData {
	return &common.CycleData{Config: testConfig(), EventStream: events}
}

func runFlush(t *testing.T, flusher framework.Flusher, dev *common.DeviceStatus, events ...common.FaultEvent) {
	t.Helper()
	if err := flusher.Flush(context.Background(), devicesOf(dev), cycleOf(events...)); err != nil {
		t.Fatalf("Flush: %v", err)
	}
}

// dropEvent builds one drop-card event of the test device.
func dropEvent(assertion string, occurTime int64) common.FaultEvent {
	return common.FaultEvent{
		Domain:    testDeviceDomain,
		ID:        testDeviceID,
		Code:      npu.FormatFaultCode(testDropCode),
		OccurTime: occurTime,
		Assertion: assertion,
		Source:    npu.DropCardSource,
		Severity:  "critical",
	}
}

// TestFlushOccurLandsRecord pins the occur path: one raw record judged to
// the configured static level, with the event time and severity; a pure
// occur batch never queries the reader (the DP lazy-query contract).
func TestFlushOccurLandsRecord(t *testing.T) {
	dev := newDevice()
	cycle := cycleOf(dropEvent(common.AssertionOccur, 1234))

	base := NewBaseChipFlush(testCfg(), &fakeReader{codes: []int64{testDropCode}}, nil)
	if err := base.Flush(context.Background(), devicesOf(dev), cycle); err != nil {
		t.Fatalf("flush: %v", err)
	}

	records := dev.Faults[npu.FormatFaultCode(testDropCode)]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	record := records[0]
	if record.Code != npu.FormatFaultCode(testDropCode) {
		t.Errorf("code = %#x, want %#x", record.Code, testDropCode)
	}
	if record.FirstOccurTime != 1234 {
		t.Errorf("first occur time = %d, want 1234", record.FirstOccurTime)
	}
	if record.Origin != common.OriginRaw {
		t.Errorf("origin = %q, want %q", record.Origin, common.OriginRaw)
	}
	if record.Severity != "critical" {
		t.Errorf("severity = %q, want critical", record.Severity)
	}
	if record.StaticLevel != levelRestart || record.RescheduleLevel != levelRestart {
		t.Errorf("levels = %q/%q, want %q/%q", record.StaticLevel,
			record.RescheduleLevel, levelRestart, levelRestart)
	}
}

// TestFlushRepeatedOccurKeepsFirstTime pins that a repeated occur of an
// active instance never resets the first occurrence time and never
// duplicates the record.
func TestFlushRepeatedOccurKeepsFirstTime(t *testing.T) {
	dev := newDevice()
	base := NewBaseChipFlush(testCfg(), &fakeReader{codes: []int64{testDropCode}}, nil)

	cycle := cycleOf(dropEvent(common.AssertionOccur, 1000))
	if err := base.Flush(context.Background(), devicesOf(dev), cycle); err != nil {
		t.Fatalf("first flush: %v", err)
	}
	cycle = cycleOf(dropEvent(common.AssertionOccur, 2000))
	if err := base.Flush(context.Background(), devicesOf(dev), cycle); err != nil {
		t.Fatalf("second flush: %v", err)
	}

	records := dev.Faults[npu.FormatFaultCode(testDropCode)]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	if records[0].FirstOccurTime != 1000 {
		t.Errorf("first occur time = %d, want 1000", records[0].FirstOccurTime)
	}
}

func TestChipFlushRecovery(t *testing.T) {
	tests := []struct {
		name          string
		reader        fakeReader
		withoutRecord bool
		wantRecords   int
		wantPending   int
	}{
		{name: "cleared code"},
		{name: "code still reported", reader: fakeReader{codes: []int64{testDropCode}}, wantRecords: 1},
		{name: "query failure accepts event", reader: fakeReader{err: errors.New("dcmi not ready")}},
		{name: "recover before occur", withoutRecord: true, wantPending: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dev := newDevice()
			pending := NewPendingRevokes()
			base := NewBaseChipFlush(testCfg(), &tt.reader, pending)

			if !tt.withoutRecord {
				runFlush(t, base, dev, dropEvent(common.AssertionOccur, 1000))
			}
			runFlush(t, base, dev, dropEvent(common.AssertionRecover, 2000))

			records := dev.Faults[npu.FormatFaultCode(testDropCode)]
			if len(records) != tt.wantRecords {
				t.Fatalf("records after recover = %+v, want %d", records, tt.wantRecords)
			}
			if len(records) > 0 && records[0].FirstOccurTime != 1000 {
				t.Errorf("guard changed the first occur time: %+v", records[0])
			}
			if len(pending.Events()) != tt.wantPending {
				t.Errorf("pending events = %+v, want %d", pending.Events(), tt.wantPending)
			}
		})
	}
}

// countingReader wraps a scripted reader and counts the queries — the
// probe of the DP lazy-query contract.
type countingReader struct {
	fakeReader
	queries int
}

func (c *countingReader) CurrentCodes(ctx context.Context, id string) ([]int64, error) {
	c.queries++
	return c.fakeReader.CurrentCodes(ctx, id)
}

// TestFlushQueriesOnlyForRecover pins the DP lazy-query contract: the
// full-code snapshot is read only when the batch carries a recover event —
// pure occur (and event-less) batches never query, whatever the reader
// would answer.
func TestFlushQueriesOnlyForRecover(t *testing.T) {
	dev := newDevice()
	reader := &countingReader{fakeReader: fakeReader{codes: []int64{testDropCode}}}
	base := NewBaseChipFlush(testCfg(), reader, nil)
	ctx := context.Background()

	// an event-less cycle queries nothing
	if err := base.Flush(ctx, devicesOf(dev), cycleOf()); err != nil {
		t.Fatalf("event-less flush: %v", err)
	}
	// a pure occur batch queries nothing
	if err := base.Flush(ctx, devicesOf(dev), cycleOf(dropEvent(common.AssertionOccur, 1000))); err != nil {
		t.Fatalf("occur flush: %v", err)
	}
	if reader.queries != 0 {
		t.Fatalf("queries = %d, want 0 before any recover", reader.queries)
	}

	// the first recover batch reads the snapshot once
	if err := base.Flush(ctx, devicesOf(dev), cycleOf(dropEvent(common.AssertionRecover, 2000))); err != nil {
		t.Fatalf("recover flush: %v", err)
	}
	if reader.queries != 1 {
		t.Fatalf("queries = %d, want 1 after the recover batch", reader.queries)
	}
}

// TestFlushIgnoresOtherDevices pins the ownership check on event identity.
func TestFlushIgnoresOtherDevices(t *testing.T) {
	dev := newDevice()
	event := dropEvent(common.AssertionOccur, 1000)
	event.ID = "1"
	otherDomain := dropEvent(common.AssertionOccur, 1000)
	otherDomain.Domain = "other"

	cycle := cycleOf(event, otherDomain)
	if err := NewBaseChipFlush(testCfg(), &fakeReader{}, nil).Flush(context.Background(), devicesOf(dev), cycle); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(dev.Faults) != 0 {
		t.Fatalf("foreign events landed %d entries", len(dev.Faults))
	}
}

func TestChipFlushSelectsChipPlane(t *testing.T) {
	events := []common.FaultEvent{
		dropEvent(common.AssertionOccur, 1000),
		dropEvent(common.AssertionRecover, 2000),
		dropEvent(common.AssertionOnce, 3000),
		{Domain: testDeviceDomain, ID: testDeviceID, Code: npu.FormatFaultCode(testPortCode),
			Assertion: common.AssertionOccur},
	}

	dev := newDevice()
	pending := NewPendingRevokes()
	runFlush(t, NewBaseChipFlush(testCfg(), nil, pending), dev, events...)
	if records := dev.Faults[npu.FormatFaultCode(testDropCode)]; len(records) != 1 || records[0].FirstOccurTime != 1000 {
		t.Fatalf("chip records = %+v, want one occurrence at 1000", records)
	}
	if len(dev.Faults) != 1 {
		t.Fatalf("device faults = %+v, want only the chip fault", dev.Faults)
	}
	if recoveries := pending.Events(); len(recoveries) != 1 || recoveries[0].Assertion != common.AssertionRecover {
		t.Fatalf("pending = %+v, want one chip recovery", recoveries)
	}
}

// TestFlushSkipsUnhandledAssertion pins that the base flusher does not
// land assertion kinds it does not own — the once events are filtered out
// for the once flusher.
func TestFlushSkipsUnhandledAssertion(t *testing.T) {
	dev := newDevice()
	cycle := cycleOf(dropEvent(common.AssertionOnce, 1000))

	if err := NewBaseChipFlush(testCfg(), &fakeReader{}, nil).Flush(context.Background(), devicesOf(dev), cycle); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(dev.Faults) != 0 {
		t.Fatalf("once event landed %d entries", len(dev.Faults))
	}
}

// TestFlushRecoversBeforeOccursInOneBatch pins the DP step order
// (getBaseChipFaultSteps): within one batch the recover events run before
// the occur events regardless of the stream order, so a batch carrying
// both sides of one fault converges to the record being active — the
// stream-order alternative would let the recover undo the record the same
// batch just landed.
func TestFlushRecoversBeforeOccursInOneBatch(t *testing.T) {
	for _, order := range []string{"occur-first", "recover-first"} {
		dev := newDevice()
		var events []common.FaultEvent
		occur := dropEvent(common.AssertionOccur, 1000)
		recover := dropEvent(common.AssertionRecover, 2000)
		if order == "occur-first" {
			events = []common.FaultEvent{occur, recover}
		} else {
			events = []common.FaultEvent{recover, occur}
		}

		// a nil reader bypasses the guard (the empty-set semantics),
		// isolating the event-layer step order: the recover is not
		// guarded and runs before the occur, finding no record to revoke
		// (a no-op) — the occur's record then survives
		if err := NewBaseChipFlush(testCfg(), nil, nil).Flush(context.Background(), devicesOf(dev), cycleOf(events...)); err != nil {
			t.Fatalf("%s flush: %v", order, err)
		}
		records := dev.Faults[npu.FormatFaultCode(testDropCode)]
		if len(records) != 1 {
			t.Fatalf("%s: records = %d, want 1", order, len(records))
		}
		if records[0].FirstOccurTime != 1000 {
			t.Errorf("%s: first occur time = %d, want 1000", order, records[0].FirstOccurTime)
		}
	}
}

// TestChipFlushDefersRecoverBeforeOccur pins the DP deferred
// recovery (the handleNpuFaultRecover cache branch): a recover arriving
// before its record lands — the same-cycle recover-first batch — is cached
// instead of dropped, so the record lands and survives the flush for the
// after-report stage (the afterreport plugin revokes it).
func TestChipFlushDefersRecoverBeforeOccur(t *testing.T) {
	dev := newDevice()
	pendings := NewPendingRevokes()
	base := NewBaseChipFlush(testCfg(), &fakeReader{}, pendings)
	ctx := context.Background()

	// the recover runs first (no record yet — deferred), the occur lands
	// afterwards within the same cycle
	if err := base.Flush(ctx, devicesOf(dev), cycleOf(
		dropEvent(common.AssertionRecover, 500),
		dropEvent(common.AssertionOccur, 1000),
	)); err != nil {
		t.Fatalf("flush: %v", err)
	}
	records := dev.Faults[npu.FormatFaultCode(testDropCode)]
	if len(records) != 1 {
		t.Fatalf("records after flush = %d, want 1 (the deferred recover must not kill the landing)", len(records))
	}
	if len(pendings.Events()) != 1 {
		t.Fatalf("pending events = %d, want 1", len(pendings.Events()))
	}
}
