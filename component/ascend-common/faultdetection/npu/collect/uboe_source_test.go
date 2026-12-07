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
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/health"
)

// fakeUboePorts scripts the demand-read port-count contract per device.
type fakeUboePorts struct {
	down map[string]int
	err  error
}

func (f *fakeUboePorts) PortDownCounts(_ context.Context, deviceID string) (adapter.PortDownCounts, error) {
	if f.err != nil {
		return adapter.PortDownCounts{}, f.err
	}
	return adapter.PortDownCounts{BondingDownCnt: f.down[deviceID]}, nil
}

// fakeUboeCodes scripts the demand-read code contract per device.
type fakeUboeCodes struct {
	codes map[string][]int64
	err   error
}

func (f *fakeUboeCodes) CurrentCodes(_ context.Context, deviceID string) ([]int64, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.codes[deviceID], nil
}

// uboePlanes routes the raw UBoE port-down code to the parameter plane,
// everything else falls back to the chip plane (mirroring the config).
var uboePlanes = &fakePlanes{parameter: map[int64]bool{npu.UboePortDownCode: true}}

// uboeDrain drives the UBoE source the way the detection loop does: the
// framework SourceCollector drains the source whole once per cycle.
func uboeDrain(subs *fakeSubs, codes *fakeUboeCodes,
	ports adapter.PortDownReader) func(*common.DeviceStatus) []common.FaultEvent {
	source := NewUboeSource(subs, codes, ports, uboePlanes)
	collector := fwcollect.NewSourceCollector(source)
	return func(dev *common.DeviceStatus) []common.FaultEvent {
		cycle := &common.CycleData{}
		subs.snapshotResets(cycle)
		collector.Collect(context.Background(), cycle,
			map[string]*common.DeviceStatus{dev.ID: dev})
		return cycle.EventStream
	}
}

func TestUboeFirstFlush(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("The first drain derives the occur of the down ports", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &fakeUboePorts{down: map[string]int{"0": 1}}
		drain := uboeDrain(subs, &fakeUboeCodes{codes: map[string][]int64{}}, ports)
		dev := newDiffDevice("0")

		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(npu.UboePortDownCode))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(out[0].Domain, convey.ShouldEqual, "npu")
		convey.So(out[0].ID, convey.ShouldEqual, "0")
		convey.So(out[0].Source, convey.ShouldEqual, npu.UboeDiffSource)

		// no gate open: the next drain yields nothing
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})

	convey.Convey("All ports up on the first drain yields nothing", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &fakeUboePorts{down: map[string]int{"0": 0}}
		drain := uboeDrain(subs, &fakeUboeCodes{codes: map[string][]int64{}}, ports)
		dev := newDiffDevice("0")

		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestUboeRecoverOnPortsUp(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("Every port back up with a believed record yields one recover", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &fakeUboePorts{down: map[string]int{"0": 2}}
		drain := uboeDrain(subs, &fakeUboeCodes{codes: map[string][]int64{}}, ports)
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, npu.UboePortDownCode)

		ports.down["0"] = 0
		subs.needReset["0"] = true
		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(npu.UboePortDownCode))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionRecover)
	})
}

func TestUboeCountChangeKeepsActiveRawCode(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A change from one down port to two leaves the raw code active", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &fakeUboePorts{down: map[string]int{"0": 1}}
		drain := uboeDrain(subs, &fakeUboeCodes{codes: map[string][]int64{}}, ports)
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, npu.UboePortDownCode)

		ports.down["0"] = 2
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestUboeSteadyStateSilent(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A matching believed state yields nothing under an open gate", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &fakeUboePorts{down: map[string]int{"0": 2}}
		drain := uboeDrain(subs, &fakeUboeCodes{codes: map[string][]int64{}}, ports)
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, npu.UboePortDownCode)

		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestUboeQueryFailureKeepsState(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A query failure degrades this cycle only: no events, believed state untouched", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &fakeUboePorts{down: map[string]int{"0": 1}}
		drain := uboeDrain(subs, &fakeUboeCodes{codes: map[string][]int64{}}, ports)
		dev := newDiffDevice("0")
		landRecords(dev, npu.UboePortDownCode)

		ports.err = errors.New("hccn_tool exec failed")
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
		convey.So(hasRawOrigin(dev.Faults[npu.FormatFaultCode(npu.UboePortDownCode)]), convey.ShouldBeTrue)

		// the next successful query reconciles cleanly
		ports.err = nil
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestUboeSubscriptionFailedPolling(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A failed subscription flips the source into the persistent polling mode", t, func() {
		subs := &fakeSubs{failed: true, needReset: map[string]bool{}}
		ports := &fakeUboePorts{down: map[string]int{"0": 1}}
		drain := uboeDrain(subs, &fakeUboeCodes{codes: map[string][]int64{}}, ports)
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, npu.UboePortDownCode)

		// Polling detects recovery without a reset signal.
		ports.down["0"] = 0
		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionRecover)
	})
}

// countingUboePorts counts the hardware port queries.
type countingUboePorts struct {
	fakeUboePorts
	queries int
}

func (c *countingUboePorts) PortDownCounts(ctx context.Context, id string) (adapter.PortDownCounts, error) {
	c.queries++
	return c.fakeUboePorts.PortDownCounts(ctx, id)
}

// TestUboeFullCodeQueryDiff pins the DP HandleLostNetworkFaultEvents
// alignment: the fresh view leads with the full-code query, and the status
// query only runs when no parameter-plane code is reported.
func TestUboeFullCodeQueryDiff(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A reported parameter-plane code skips the status query", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &countingUboePorts{fakeUboePorts: fakeUboePorts{down: map[string]int{"0": 2}}}
		codes := &fakeUboeCodes{codes: map[string][]int64{"0": {npu.UboePortDownCode}}}
		drain := uboeDrain(subs, codes, ports)
		dev := newDiffDevice("0")
		landRecords(dev, npu.UboePortDownCode)

		subs.needReset["0"] = true
		out := drain(dev)
		// the code-set diff sees both sides present: silent
		convey.So(out, convey.ShouldBeEmpty)
		// an existing code means a fault event can be obtained — the heavy
		// status query never runs (the DP
		// queryParameterPlaneStatusWithoutFaultCode skip)
		convey.So(ports.queries, convey.ShouldEqual, 0)
	})

	convey.Convey("A code the believed state lacks yields one occur, a stale one one recover", t, func() {
		// 0x81078603 is the DP LinkDownFaultCode, a parameter-plane code
		linkDown := int64(0x81078603)
		planes := &fakePlanes{parameter: map[int64]bool{
			npu.UboePortDownCode: true, linkDown: true}}
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeUboeCodes{codes: map[string][]int64{"0": {linkDown}}}
		source := NewUboeSource(subs, codes,
			&fakeUboePorts{down: map[string]int{"0": 0}}, planes)
		collector := fwcollect.NewSourceCollector(source)
		dev := newDiffDevice("0")
		landRecords(dev, npu.UboePortDownCode)

		subs.needReset["0"] = true
		cycle := &common.CycleData{}
		subs.snapshotResets(cycle)
		collector.Collect(context.Background(), cycle,
			map[string]*common.DeviceStatus{dev.ID: dev})
		out := cycle.EventStream
		convey.So(len(out), convey.ShouldEqual, 2)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(linkDown))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(out[1].Code, convey.ShouldEqual, npu.FormatFaultCode(npu.UboePortDownCode))
		convey.So(out[1].Assertion, convey.ShouldEqual, common.AssertionRecover)
	})

	convey.Convey("A code-query failure degrades the cycle before any status query", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		ports := &countingUboePorts{fakeUboePorts: fakeUboePorts{down: map[string]int{"0": 1}}}
		codes := &fakeUboeCodes{err: errors.New("dcmi read failed")}
		drain := uboeDrain(subs, codes, ports)
		dev := newDiffDevice("0")
		landRecords(dev, npu.UboePortDownCode)

		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
		convey.So(hasRawOrigin(dev.Faults[npu.FormatFaultCode(npu.UboePortDownCode)]), convey.ShouldBeTrue)
		convey.So(ports.queries, convey.ShouldEqual, 0)
	})
}

func TestUboeStaleDiffUsesNetworkHealth(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	const linkDown int64 = 0x81078603
	source := NewUboeSource(&fakeSubs{}, &fakeUboeCodes{}, &fakeUboePorts{},
		&fakePlanes{parameter: map[int64]bool{linkDown: true}})
	trigger := gateOf(source.triggers, "unhealthy-stale").(*staleTrigger)
	dev := newDiffDevice("0")
	devices := map[string]*common.DeviceStatus{dev.ID: dev}
	drain := func() []common.FaultEvent { return source.DrainFaultEvents(&common.CycleData{}, devices) }
	drain() // Run the independent initial diff before installing the baseline.
	landRecords(dev, linkDown)
	dev.LastHealth = map[string]string{health.DimensionChip: common.HealthUnhealthy,
		health.DimensionNetwork: common.HealthHealthy}
	if events := drain(); len(events) != 0 || len(trigger.unhealthySince) != 0 {
		t.Fatalf("chip health triggered a network diff: %+v", events)
	}
	dev.LastHealth[health.DimensionNetwork] = common.HealthUnhealthy
	if events := drain(); len(events) != 0 || trigger.unhealthySince[dev.ID] == 0 {
		t.Fatalf("first unhealthy network observation: events=%+v, timer=%v", events, trigger.unhealthySince)
	}
	trigger.unhealthySince[dev.ID] -= npu.DiffStaleAfter.Milliseconds() + 1
	if events := drain(); len(events) != 1 || events[0].Assertion != common.AssertionRecover ||
		events[0].Code != npu.FormatFaultCode(linkDown) {
		t.Fatalf("network stale diff did not recover the parameter-plane fault: %+v", events)
	}
	if events := drain(); len(events) != 0 {
		t.Fatalf("network stale diff did not rearm its timer: %+v", events)
	}
}
