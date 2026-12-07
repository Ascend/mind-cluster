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

package collect

import (
	"context"
	"errors"
	"testing"

	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	fwcollect "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/health"
)

// fakeSubs scripts the subscription-state views: the failed latch is a
// plain flag, the re-diff pulse is a per-device one-shot flag.
type fakeSubs struct {
	failed    bool
	needReset map[string]bool
}

func (f *fakeSubs) SubscribeFailed() bool { return f.failed }

func (f *fakeSubs) snapshotResets(cycle *common.CycleData) {
	if len(f.needReset) == 0 {
		return
	}
	cycle.Scratch = map[string]any{resetDevicesKey: f.needReset}
	f.needReset = make(map[string]bool)
}

// fakeCodes scripts the demand-read code snapshot per device.
type fakeCodes struct {
	codes map[string][]int64
	err   error
}

func (f *fakeCodes) CurrentCodes(_ context.Context, deviceID string) ([]int64, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.codes[deviceID], nil
}

// fakePlanes routes the listed codes to the parameter plane, everything
// else falls back to the chip plane (mirroring the config fallback).
type fakePlanes struct {
	parameter map[int64]bool
}

func (f *fakePlanes) PlaneOf(code int64) string {
	if f.parameter[code] {
		return "parameter"
	}
	return npu.PlaneChip
}

func newDiffDevice(id string) *common.DeviceStatus {
	return &common.DeviceStatus{Domain: "npu", ID: id}
}

// diffDrain drives the diff source the way the detection loop does: the
// framework SourceCollector drains the source whole once per cycle; each
// call gets a fresh cycle event stream.
func diffDrain(subs *fakeSubs, codes *fakeCodes, planes planeRouter) func(*common.DeviceStatus) []common.FaultEvent {
	source := NewDiffSource(subs, codes, planes)
	collector := fwcollect.NewSourceCollector(source)
	return func(dev *common.DeviceStatus) []common.FaultEvent {
		cycle := &common.CycleData{}
		subs.snapshotResets(cycle)
		collector.Collect(context.Background(), cycle,
			map[string]*common.DeviceStatus{dev.ID: dev})
		return cycle.EventStream
	}
}

// landRecords simulates the Flush stage: raw-origin records land into the
// device state keyed by the decimal code string (the framework key format),
// making them the believed hardware view the diff reads back.
func landRecords(dev *common.DeviceStatus, codes ...int64) {
	if dev.Faults == nil {
		dev.Faults = map[string][]common.FaultRecord{}
	}
	for _, code := range codes {
		key := npu.FormatFaultCode(code)
		dev.Faults[key] = append(dev.Faults[key],
			common.FaultRecord{Code: npu.FormatFaultCode(code), Origin: common.OriginRaw})
	}
}

func TestDiffFirstFlush(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("The first drain lands the full snapshot as occur events", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {0x80E3A201, 0x40F84E00}}}
		drain := diffDrain(subs, codes, &fakePlanes{})
		dev := newDiffDevice("0")

		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 2)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(0x80E3A201))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(out[1].Code, convey.ShouldEqual, npu.FormatFaultCode(0x40F84E00))
		convey.So(out[1].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(out[0].Domain, convey.ShouldEqual, "npu")
		convey.So(out[0].ID, convey.ShouldEqual, "0")
		convey.So(out[0].Source, convey.ShouldEqual, npu.ChipDiffSource)

		// no gate open: the next drain yields nothing
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestDiffBaselineFromDeviceState(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("The baseline is the device state, not the last query", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{
			"0": {0x80E3A201, 0x80E3A202}}}
		drain := diffDrain(subs, codes, &fakePlanes{})
		dev := newDiffDevice("0")

		// the subscription path landed one code through the Flush stage;
		// the believed view now holds it
		landRecords(dev, 0x80E3A201)

		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(0x80E3A202))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		landRecords(dev, 0x80E3A202) // the Flush lands the diff event too

		// derived-origin records never enter the baseline: a derived code
		// present in the state is not a hardware-reported code
		if dev.Faults[npu.FormatFaultCode(0x40F84E00)] == nil {
			dev.Faults[npu.FormatFaultCode(0x40F84E00)] =
				[]common.FaultRecord{{Code: npu.FormatFaultCode(0x40F84E00), Origin: common.OriginDerived}}
		}
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestDiffBidirectional(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("An overflow pulse opens the gate: new codes occur, vanished codes recover", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {0x80E3A201, 0x40F84E00}}}
		drain := diffDrain(subs, codes, &fakePlanes{})
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, 0x80E3A201, 0x40F84E00)

		// the pulse arrives and the hardware view changed in both directions
		subs.needReset["0"] = true
		codes.codes["0"] = []int64{0x40F84E00, 0x80E3A202}
		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 2)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(0x80E3A202))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(out[1].Code, convey.ShouldEqual, npu.FormatFaultCode(0x80E3A201))
		convey.So(out[1].Assertion, convey.ShouldEqual, common.AssertionRecover)

		// get-and-clean: the consumed pulse does not open the gate again
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestDiffQueryFailureKeepsBaseline(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A query failure degrades this cycle only: no events, device state untouched", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {0x80E3A201}}}
		drain := diffDrain(subs, codes, &fakePlanes{})
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, 0x80E3A201)

		// failed query under an open gate: nothing fabricated
		codes.err = errors.New("query failed")
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)

		// the baseline stayed, so the re-query reconciles cleanly: no
		// spurious re-occur of the still-present code
		codes.err = nil
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestDiffPlaneFilter(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("Parameter-plane codes never enter the diff on either side", t, func() {
		planes := &fakePlanes{parameter: map[int64]bool{0x81078603: true, 0x81078607: true}}
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{
			"0": {0x80E3A201, 0x81078603}}}
		drain := diffDrain(subs, codes, planes)
		dev := newDiffDevice("0")

		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(0x80E3A201))

		// both planes land through Flush; the parameter-plane record is
		// excluded from the baseline read-back as well
		landRecords(dev, 0x80E3A201, 0x81078603)

		// a parameter-plane code appearing alone opens no diff
		subs.needReset["0"] = true
		codes.codes["0"] = []int64{0x80E3A201, 0x81078607}
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestDiffSubscribeFailedGate(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("The subscription-failure latch diffs every cycle", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}, failed: true}
		codes := &fakeCodes{codes: map[string][]int64{"0": {}}}
		drain := diffDrain(subs, codes, &fakePlanes{})
		dev := newDiffDevice("0")

		drain(dev)
		codes.codes["0"] = []int64{0x80E3A201}
		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
	})
}

// gateOf fetches one of the source's self-assembled activation gates by
// name, so tests reach the private trigger state without reaching into the
// source itself.
func gateOf(triggers []DeviceTrigger, name string) DeviceTrigger {
	for _, trigger := range triggers {
		if trigger.Name() == name {
			return trigger
		}
	}
	return nil
}

func TestDiffUnhealthyCadence(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("The self-held unhealthy view opens the gate after five minutes", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {}}}
		source := NewDiffSource(subs, codes, &fakePlanes{})
		stale := gateOf(source.triggers, "unhealthy-stale").(*staleTrigger)
		collector := fwcollect.NewSourceCollector(source)
		drain := func(dev *common.DeviceStatus) []common.FaultEvent {
			cycle := &common.CycleData{}
			subs.snapshotResets(cycle)
			collector.Collect(context.Background(), cycle,
				map[string]*common.DeviceStatus{dev.ID: dev})
			return cycle.EventStream
		}
		dev := newDiffDevice("0")
		landRecords(dev, 0x80E3A201)
		dev.LastHealth = map[string]string{health.DimensionChip: common.HealthHealthy,
			health.DimensionNetwork: common.HealthUnhealthy}
		drain(dev) // Run the independent initial diff.
		convey.So(stale.unhealthySince, convey.ShouldBeEmpty)

		// first unhealthy observation only starts the tracking
		dev.LastHealth[health.DimensionChip] = common.HealthUnhealthy
		drain(dev)
		convey.So(stale.unhealthySince["0"], convey.ShouldBeGreaterThan, 0)
		convey.So(drain(dev), convey.ShouldBeEmpty)

		// past the cadence the gate opens; the hardware now reports a new
		// code and lost the old one (baseline 0x80E3A201 both ways)
		codes.codes["0"] = []int64{0x80E3A202}
		stale.unhealthySince["0"] -= npu.DiffStaleAfter.Milliseconds() + 1
		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 2)

		// A healthy verdict clears the timer even while a fault record remains.
		dev.LastHealth[health.DimensionChip] = common.HealthHealthy
		convey.So(drain(dev), convey.ShouldBeEmpty)
		_, tracked := stale.unhealthySince["0"]
		convey.So(tracked, convey.ShouldBeFalse)
	})
}

func TestDiffResetFinishGate(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A reset-finished pulse opens the gate for exactly that device", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {0x80E3A201}}}
		drain := diffDrain(subs, codes, &fakePlanes{})
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, 0x80E3A201)

		// the chip reset cleared the hardware codes; the notification
		// pulses the device and the diff recovers the stale baseline
		subs.needReset["0"] = true
		codes.codes["0"] = []int64{}
		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(0x80E3A201))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionRecover)

		// get-and-clean: the consumed pulse does not open the gate again
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestDiffPerDeviceIsolation(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("Devices judge independently", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{
			"0": {0x80E3A201}, "1": {}}}
		drain := diffDrain(subs, codes, &fakePlanes{})

		out := drain(newDiffDevice("0"))
		convey.So(len(out), convey.ShouldEqual, 1)

		// device 1 flushes independently; device 0 gains nothing
		convey.So(drain(newDiffDevice("1")), convey.ShouldBeEmpty)
		subs.needReset["1"] = true
		convey.So(drain(newDiffDevice("1")), convey.ShouldBeEmpty)
		convey.So(drain(newDiffDevice("0")), convey.ShouldBeEmpty)
	})
}
