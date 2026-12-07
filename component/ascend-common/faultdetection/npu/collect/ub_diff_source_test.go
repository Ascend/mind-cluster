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
)

// fakeUBPlanes routes the listed codes to the hyper/parameter planes,
// everything else falls back to the chip plane (mirroring the config
// fallback).
type fakeUBPlanes struct {
	hyperPlane map[int64]bool
	parameter  map[int64]bool
}

func (f *fakeUBPlanes) PlaneOf(code int64) string {
	if f.hyperPlane[code] {
		return npu.PlaneHyperPlane
	}
	if f.parameter[code] {
		return "parameter"
	}
	return npu.PlaneChip
}

// fakeUBPorts scripts the UB-port status query per device and counts the
// real queries.
type fakeUBPorts struct {
	down  map[string]int
	err   error
	reads int
}

func (f *fakeUBPorts) PortDownCounts(_ context.Context, deviceID string) (adapter.PortDownCounts, error) {
	f.reads++
	if f.err != nil {
		return adapter.PortDownCounts{}, f.err
	}
	return adapter.PortDownCounts{UBDownCnt: f.down[deviceID]}, nil
}

// ubDrain drives the UB diff source the way the detection loop does: the
// framework SourceCollector drains the source whole once per cycle.
func ubDrain(subs *fakeSubs, codes *fakeCodes, ports *fakeUBPorts,
	planes planeRouter) func(*common.DeviceStatus) []common.FaultEvent {
	source := NewUBDiffSource(subs, codes, ports, planes)
	collector := fwcollect.NewSourceCollector(source)
	return func(dev *common.DeviceStatus) []common.FaultEvent {
		cycle := &common.CycleData{}
		subs.snapshotResets(cycle)
		collector.Collect(context.Background(), cycle,
			map[string]*common.DeviceStatus{dev.ID: dev})
		return cycle.EventStream
	}
}

func TestUBDiffFirstFlush(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("The first drain lands the hardware-reported hyper-plane codes as occur events", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{
			"0": {npu.UBPortDownCode, 0x80E3A201, 0x81078607}}}
		planes := &fakeUBPlanes{
			hyperPlane: map[int64]bool{npu.UBPortDownCode: true},
			parameter:  map[int64]bool{0x81078607: true},
		}
		ports := &fakeUBPorts{down: map[string]int{}}
		drain := ubDrain(subs, codes, ports, planes)
		dev := newDiffDevice("0")

		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(npu.UBPortDownCode))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(out[0].Source, convey.ShouldEqual, npu.UBDiffSource)
		convey.So(out[0].Domain, convey.ShouldEqual, "npu")
		convey.So(out[0].ID, convey.ShouldEqual, "0")

		// the hardware reported a hyper-plane code, so the port state was
		// never consulted
		convey.So(ports.reads, convey.ShouldEqual, 0)

		// no gate open: the next drain yields nothing
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestUBDiffSyntheticFromPortState(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("With no hardware-reported hyper-plane code, the port state carries the synthetic code", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {0x80E3A201}}}
		planes := &fakeUBPlanes{hyperPlane: map[int64]bool{npu.UBPortDownCode: true}}
		ports := &fakeUBPorts{down: map[string]int{"0": 2}}
		drain := ubDrain(subs, codes, ports, planes)
		dev := newDiffDevice("0")

		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(npu.UBPortDownCode))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(ports.reads, convey.ShouldEqual, 1)

		// the synthetic code lands through Flush; the believed view holds it
		landRecords(dev, npu.UBPortDownCode)

		ports.down["0"] = 0
		subs.needReset["0"] = true
		out = drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(npu.UBPortDownCode))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionRecover)
		convey.So(ports.reads, convey.ShouldEqual, 2)
	})
}

func TestUBDiffCodeQueryFailureDegrades(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A failed code query degrades this cycle only: no events, no status query either", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {}}}
		planes := &fakeUBPlanes{hyperPlane: map[int64]bool{npu.UBPortDownCode: true}}
		ports := &fakeUBPorts{down: map[string]int{"0": 2}}
		drain := ubDrain(subs, codes, ports, planes)
		dev := newDiffDevice("0")
		drain(dev)
		landRecords(dev, npu.UBPortDownCode)

		// failed code query under an open gate: nothing fabricated, and
		// the status reader is never reached
		codes.err = errors.New("query failed")
		ports.reads = 0
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
		convey.So(ports.reads, convey.ShouldEqual, 0)

		// the baseline stayed, so the re-query reconciles cleanly
		codes.err = nil
		subs.needReset["0"] = true
		convey.So(drain(dev), convey.ShouldBeEmpty)
	})
}

func TestUBDiffCycleCachesPortQueryFailure(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A failed port read is shared within the cycle and retried in the next cycle", t, func() {
		subs := &fakeSubs{failed: true}
		codes := &fakeCodes{}
		planes := &fakeUBPlanes{hyperPlane: map[int64]bool{npu.UBPortDownCode: true}}
		queryErr := errors.New("hccn broken")
		ports := &fakeUBPorts{down: map[string]int{}, err: queryErr}
		source := NewUBDiffSource(subs, codes, ports, planes)
		dev := newDiffDevice("0")
		landRecords(dev, npu.UBPortDownCode)
		devices := map[string]*common.DeviceStatus{dev.ID: dev}
		cycle := &common.CycleData{}

		convey.So(source.DrainFaultEvents(cycle, devices), convey.ShouldBeEmpty)
		convey.So(ports.reads, convey.ShouldEqual, 1)

		ports.err = nil
		_, err := adapter.QueryPortDownCounts(context.Background(), cycle, ports, dev.ID)
		convey.So(err, convey.ShouldEqual, queryErr)
		convey.So(ports.reads, convey.ShouldEqual, 1)

		out := source.DrainFaultEvents(&common.CycleData{}, devices)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionRecover)
		convey.So(ports.reads, convey.ShouldEqual, 2)
	})
}

func TestUBDiffBaselineHyperPlaneOnly(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("Only raw-origin hyper-plane records form the baseline", t, func() {
		subs := &fakeSubs{needReset: map[string]bool{}}
		codes := &fakeCodes{codes: map[string][]int64{"0": {}}}
		planes := &fakeUBPlanes{
			hyperPlane: map[int64]bool{npu.UBPortDownCode: true, 0x020001002: true},
			parameter:  map[int64]bool{0x81078607: true},
		}
		ports := &fakeUBPorts{down: map[string]int{}}
		source := NewUBDiffSource(subs, codes, ports, planes)
		collector := fwcollect.NewSourceCollector(source)
		drain := func(dev *common.DeviceStatus) []common.FaultEvent {
			cycle := &common.CycleData{}
			subs.snapshotResets(cycle)
			collector.Collect(context.Background(), cycle,
				map[string]*common.DeviceStatus{dev.ID: dev})
			return cycle.EventStream
		}
		dev := newDiffDevice("0")

		// chip-plane raw record, hyper-plane derived record and a
		// parameter-plane raw record: none is a hardware-reported UB code
		landRecords(dev, 0x80E3A201, 0x81078607)
		key := npu.FormatFaultCode(0x020001002)
		dev.Faults[key] = append(dev.Faults[key],
			common.FaultRecord{Code: npu.FormatFaultCode(0x020001002), Origin: common.OriginDerived})

		// the empty fresh view yields no diff against that baseline
		convey.So(drain(dev), convey.ShouldBeEmpty)

		// the port state carries the synthetic code against the raw-only
		// baseline. The derived hyper-plane record never recovers.
		ports.down["0"] = 3
		subs.needReset["0"] = true
		out := drain(dev)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(npu.UBPortDownCode))
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
	})
}
