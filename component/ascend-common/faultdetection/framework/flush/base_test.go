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

package flush

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
)

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

// Test vocabulary: one configured code (levelRestart), one unconfigured
// (exercising the unknown-code fallback).
const (
	testDomain   = "npu"
	testID       = "0"
	testCode     = "40f84e00"
	otherCode    = "[0x00f10509,132333,cpu,na]"
	levelRestart = "RestartNPU"
	levelUnknown = "SeparateNPU"
)

// testConfig builds a snapshot with an explicit default for unlisted codes.
func testConfig() common.ConfigSnapshot {
	return common.NewStaticConfigSource(
		&common.FaultCodeTable{Codes: map[string]string{"40f84e00": levelRestart}},
		&common.FaultLevelTable{Levels: []common.FaultLevel{
			{Name: levelRestart, Severity: 6},
			{Name: levelUnknown, Severity: 8},
		}}, levelUnknown, nil)
}

// eventOf builds one event of the test device.
func eventOf(assertion string, code string, occurTime int64) common.FaultEvent {
	return common.FaultEvent{
		Domain: testDomain, ID: testID, Code: code, Assertion: assertion,
		OccurTime: occurTime, ReceiveTime: occurTime + 10, Severity: "critical",
	}
}

// newDevice builds an empty device state; devicesOf wraps it as a table.
func newDevice() *common.DeviceStatus {
	return &common.DeviceStatus{
		Domain: testDomain, ID: testID, Faults: make(map[string][]common.FaultRecord),
	}
}

func devicesOf(dev *common.DeviceStatus) map[string]*common.DeviceStatus {
	return map[string]*common.DeviceStatus{testID: dev}
}

func TestBaseFlushRunsFiltersAndStepsInOrder(t *testing.T) {
	dev := newDevice()
	devices := devicesOf(dev)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cycle := &common.CycleData{EventStream: []common.FaultEvent{
		eventOf(common.AssertionOccur, testCode, 1000),
		eventOf(common.AssertionOccur, otherCode, 1000),
	}}
	var order []string
	base := NewBaseFlush("test", []Filter{
		func(input Input) []common.FaultEvent {
			order = append(order, "first filter")
			return input.Events[1:]
		},
		func(input Input) []common.FaultEvent {
			order = append(order, "second filter")
			if len(input.Events) != 1 || input.Events[0].Code != otherCode {
				t.Fatalf("second filter input = %+v, want only %x", input.Events, otherCode)
			}
			return input.Events
		},
	},
		Step{Name: "b", Do: func(got context.Context, input Input) error {
			order = append(order, "b")
			if got != ctx || input.Cycle != cycle || input.Devices[testID] != dev {
				t.Fatal("step did not receive the current flush context, cycle and device table")
			}
			if len(input.Events) != 1 || input.Events[0].Code != otherCode {
				t.Fatalf("step input = %+v, want only %x", input.Events, otherCode)
			}
			return nil
		}},
		Step{Name: "a", Do: func(_ context.Context, _ Input) error {
			order = append(order, "a")
			return nil
		}},
	)
	if err := base.Flush(ctx, devices, cycle); err != nil {
		t.Fatal(err)
	}
	if want := []string{"first filter", "second filter", "b", "a"}; !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	if len(cycle.EventStream) != 2 || cycle.EventStream[0].Code != testCode {
		t.Fatalf("cycle event stream changed: %+v", cycle.EventStream)
	}
}

func TestBaseFlushStopsAtFailedStep(t *testing.T) {
	want := errors.New("step failed")
	base := NewBaseFlush("test", nil,
		Step{Name: "recover", Do: func(_ context.Context, input Input) error {
			if len(input.Events) != 1 || input.Events[0].Code != testCode {
				t.Fatalf("step input = %+v, want unfiltered events", input.Events)
			}
			return want
		}},
		Step{Name: "occur", Do: func(_ context.Context, _ Input) error {
			t.Fatal("a step ran after the failed recovery")
			return nil
		}},
	)
	cycle := &common.CycleData{EventStream: []common.FaultEvent{eventOf(common.AssertionRecover, testCode, 2000)}}
	if err := base.Flush(context.Background(), nil, cycle); !errors.Is(err, want) ||
		!strings.Contains(err.Error(), "recover") {
		t.Fatalf("flush error = %v, want the recovery step error", err)
	}
}

func TestBaseOccurSavesRecord(t *testing.T) {
	dev := newDevice()
	base := NewBaseFlush("test", nil)

	// the occur saves the record: the configured level, the event time and
	// severity, one record per code
	base.Occur(devicesOf(dev), []common.FaultEvent{
		eventOf(common.AssertionOccur, testCode, 1000)}, testConfig())
	records := dev.Faults[testCode]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	record := records[0]
	if record.StaticLevel != levelRestart || record.RescheduleLevel != levelRestart {
		t.Errorf("levels = %q/%q, want %q", record.StaticLevel, record.RescheduleLevel, levelRestart)
	}
	if record.FirstOccurTime != 1000 || record.Severity != "critical" {
		t.Errorf("time/severity = %d/%q, want 1000/critical", record.FirstOccurTime, record.Severity)
	}

	// a repeated occur keeps the first time and refreshes the severity
	repeat := eventOf(common.AssertionOccur, testCode, 2000)
	repeat.Severity = "major"
	base.Occur(devicesOf(dev), []common.FaultEvent{repeat}, testConfig())
	records = dev.Faults[testCode]
	if len(records) != 1 {
		t.Fatalf("records after repeat = %d, want 1", len(records))
	}
	if records[0].FirstOccurTime != 1000 || records[0].Severity != "major" {
		t.Errorf("time/severity = %d/%q, want 1000/major",
			records[0].FirstOccurTime, records[0].Severity)
	}

	// an unconfigured code takes the snapshot's fail-safe resolution
	base.Occur(devicesOf(dev), []common.FaultEvent{
		eventOf(common.AssertionOccur, otherCode, 1000)}, testConfig())
	if got := dev.Faults[otherCode][0].StaticLevel; got != levelUnknown {
		t.Errorf("unknown-code level = %q, want %q", got, levelUnknown)
	}
}

func TestBaseRecoverRemovesRecord(t *testing.T) {
	dev := newDevice()
	base := NewBaseFlush("test", nil)
	dev.Faults[testCode] = []common.FaultRecord{{Code: testCode}}

	// the matched record is removed and nothing comes back
	if unmatched := base.Recover(devicesOf(dev),
		[]common.FaultEvent{eventOf(common.AssertionRecover, testCode, 2000)}); unmatched != nil {
		t.Fatalf("matched recover came back unmatched: %d events", len(unmatched))
	}
	if _, ok := dev.Faults[testCode]; ok {
		t.Fatal("recovered record is still active")
	}
}

func TestBaseRecoverReturnsUnmatched(t *testing.T) {
	dev := newDevice()
	base := NewBaseFlush("test", nil)

	// a recover without a record comes back unmatched — the deferral is
	// the caller's business
	recover := eventOf(common.AssertionRecover, testCode, 500)
	unmatched := base.Recover(devicesOf(dev), []common.FaultEvent{recover})
	if len(unmatched) != 1 || unmatched[0].Code != testCode {
		t.Fatalf("unmatched = %d events, want the recover back", len(unmatched))
	}

	// a recover of a foreign device is skipped and not returned
	foreign := eventOf(common.AssertionRecover, testCode, 500)
	foreign.ID = "1"
	if got := base.Recover(devicesOf(dev), []common.FaultEvent{foreign}); got != nil {
		t.Fatalf("foreign recover returned %d events, want none", len(got))
	}
	// the base never lands anything on a recover pass
	if len(dev.Faults) != 0 {
		t.Fatalf("recover pass left %d entries", len(dev.Faults))
	}
}

func TestBasePassesSkipForeignAndOtherAssertions(t *testing.T) {
	dev := newDevice()
	base := NewBaseFlush("test", nil)
	foreign := eventOf(common.AssertionOccur, testCode, 1000)
	foreign.ID = "1"
	foreignDomain := eventOf(common.AssertionOccur, testCode, 1000)
	foreignDomain.Domain = "other"

	base.Occur(devicesOf(dev), []common.FaultEvent{
		foreign, foreignDomain,
		eventOf(common.AssertionRecover, testCode, 1000),
		eventOf(common.AssertionOnce, testCode, 1000),
	}, testConfig())
	if len(dev.Faults) != 0 {
		t.Fatalf("foreign or non-occur events landed %d entries", len(dev.Faults))
	}

	occur := eventOf(common.AssertionOccur, testCode, 1000)
	if !Land(dev, occur, testConfig()) {
		t.Fatal("failed to seed the active fault")
	}
	if got := base.Recover(devicesOf(dev), []common.FaultEvent{occur}); got != nil {
		t.Fatalf("occur event treated as unmatched recover: %d", len(got))
	}
	if _, ok := dev.Faults[testCode]; !ok {
		t.Fatal("occur event revoked the record on the recover pass")
	}
}

func TestLandAndRevokePrimitives(t *testing.T) {
	dev := newDevice()

	if !Land(dev, eventOf(common.AssertionOccur, testCode, 1000), testConfig()) {
		t.Fatal("first land reported false")
	}
	dev.Faults[testCode][0].StaticLevel = levelUnknown
	dev.Faults[testCode][0].RescheduleLevel = levelUnknown
	if Land(dev, eventOf(common.AssertionOccur, testCode, 2000), testConfig()) {
		t.Fatal("repeated land reported true")
	}
	if len(dev.Faults[testCode]) != 1 {
		t.Fatalf("records = %d, want 1 (the repeated occur never duplicates)", len(dev.Faults[testCode]))
	}
	if rec := dev.Faults[testCode][0]; rec.StaticLevel != levelRestart || rec.RescheduleLevel != levelRestart || rec.FirstOccurTime != 1000 {
		t.Fatalf("unexpected record after repeated occurrence: %+v", rec)
	}
	if !Revoke(dev, testCode) {
		t.Fatal("head revocation reported false")
	}
	if Revoke(dev, testCode) {
		t.Fatal("revocation of an empty slice reported true")
	}
	// firstOccurTime falls back to the receive time
	event := eventOf(common.AssertionOccur, testCode, 0)
	if FirstOccurTime(event) != event.ReceiveTime {
		t.Fatalf("first occur time = %d, want the receive-time fallback", FirstOccurTime(event))
	}
}
