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
)

// fakeProbe is the test ChipHealthReader: a settable answer and error.
type fakeProbe struct {
	ready bool
	err   error
	calls int
}

func (p *fakeProbe) ChipReady(_ context.Context, _ string) (bool, error) {
	p.calls++
	return p.ready, p.err
}

// dropDrain drives the drop-card source the way the detection loop does:
// the framework SourceCollector drains the source whole once per cycle;
// each call gets a fresh cycle event stream.
func dropDrain(probe ChipHealthReader) func(ids ...string) []common.FaultEvent {
	source := NewDropCardSource(probe)
	collector := fwcollect.NewSourceCollector(source)
	return func(ids ...string) []common.FaultEvent {
		devs := make(map[string]*common.DeviceStatus, len(ids))
		for _, id := range ids {
			devs[id] = &common.DeviceStatus{Domain: "npu", ID: id}
		}
		cycle := &common.CycleData{}
		collector.Collect(context.Background(), cycle, devs)
		return cycle.EventStream
	}
}

func TestDropCardEdges(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("An answer edge yields exactly one synthesized event", t, func() {
		probe := &fakeProbe{ready: true}
		drain := dropDrain(probe)

		// a ready device emits nothing
		convey.So(drain("0"), convey.ShouldBeEmpty)

		// ready -> not ready: one occur
		probe.ready = false
		out := drain("0")
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)
		convey.So(out[0].Code, convey.ShouldEqual, npu.FormatFaultCode(CardDropFaultCode))
		convey.So(out[0].Domain, convey.ShouldEqual, "npu")
		convey.So(out[0].ID, convey.ShouldEqual, "0")
		convey.So(out[0].Source, convey.ShouldEqual, npu.DropCardSource)
		convey.So(out[0].OccurTime, convey.ShouldBeGreaterThan, 0)
		convey.So(out[0].ReceiveTime, convey.ShouldBeGreaterThan, 0)

		// still not ready: no repeated event
		convey.So(drain("0"), convey.ShouldBeEmpty)

		// not ready -> ready: one recover
		probe.ready = true
		out = drain("0")
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionRecover)
	})
}

func TestDropCardProbeErrorKeepsState(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("A probe error skips the device, keeping the remembered answer", t, func() {
		probe := &fakeProbe{ready: false}
		drain := dropDrain(probe)

		// the first check lands the drop edge
		out := drain("0")
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].Assertion, convey.ShouldEqual, common.AssertionOccur)

		// the probe fails: no event, and the drop state must survive
		probe.err = errors.New("dcmi timeout")
		convey.So(drain("0"), convey.ShouldBeEmpty)
		convey.So(drain("0"), convey.ShouldBeEmpty)

		// the probe recovers with the same answer: still no duplicate edge
		probe.err = nil
		convey.So(drain("0"), convey.ShouldBeEmpty)
		probe.err = errors.New("dcmi timeout")
		convey.So(drain("0"), convey.ShouldBeEmpty)
	})
}

func TestDropCardPerDeviceIsolation(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	convey.Convey("The edge state is per device", t, func() {
		probe := &fakeProbe{ready: false}
		drain := dropDrain(probe)

		// device 0 dropped at its first check, device 1 was ready at its
		// first check: exactly one occur and no recover
		out := drain("0")
		probe.ready = true
		out = append(out, drain("1")...)
		convey.So(len(out), convey.ShouldEqual, 1)
		convey.So(out[0].ID, convey.ShouldEqual, "0")
	})
}
