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
	"testing"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	subscribe "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/framework/schedule"
	"ascend-common/faultdetection/npu"
)

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

type fakeSubscriber struct {
	feed func(common.FaultEvent)
}

func (f *fakeSubscriber) SubscribeFaultEvents(onEvent func(common.FaultEvent)) error {
	f.feed = onEvent
	return nil
}

func TestDcmiResetFinishAndOverflowRequestRediff(t *testing.T) {
	const normalFault = 0x80E3A201
	sub := &fakeSubscriber{}
	trigger := schedule.NewCycleTrigger()
	source := NewDcmiEventSource(sub, &subscribe.SubscribeConfig{BufferSize: 1}, trigger)
	for _, ev := range []common.FaultEvent{
		{ID: "reset", Code: npu.FormatFaultCode(npu.ResetFinishFaultCode)},
		{ID: "queued", Code: npu.FormatFaultCode(normalFault)},
		{ID: "overflow", Code: npu.FormatFaultCode(normalFault)},
		{ID: "overflow", Code: npu.FormatFaultCode(normalFault + 1)},
	} {
		sub.feed(ev)
	}

	cycle := &common.CycleData{}
	events := source.DrainFaultEvents(cycle, nil)
	if len(events) != 1 || events[0].ID != "queued" || events[0].Code != npu.FormatFaultCode(normalFault) {
		t.Fatalf("drained events = %+v, want only the buffered fault", events)
	}

	for _, id := range []string{"reset", "overflow"} {
		for _, gate := range []pulseTrigger{{}, {}, {}} {
			if !gate.Triggered(cycle, &common.DeviceStatus{ID: id}) {
				t.Errorf("device %q pulse is missing from a diff gate", id)
			}
		}
	}
	gate := &pulseTrigger{}
	if gate.Triggered(cycle, &common.DeviceStatus{ID: "queued"}) {
		t.Error("successfully queued fault unexpectedly requested a re-diff")
	}
	next := &common.CycleData{}
	source.DrainFaultEvents(next, nil)
	if gate.Triggered(next, &common.DeviceStatus{ID: "reset"}) {
		t.Error("reset pulse survived another cycle")
	}
}

func TestDcmiResetWakesWithoutEnqueue(t *testing.T) {
	sub := &fakeSubscriber{}
	trigger := schedule.NewCycleTrigger()
	source := NewDcmiEventSource(sub, nil, trigger)
	sub.feed(common.FaultEvent{ID: "0", Code: npu.FormatFaultCode(npu.ResetFinishFaultCode), Assertion: common.AssertionRecover})
	select {
	case <-trigger.Wakeups():
	default:
		t.Fatal("reset did not wake the detector")
	}

	cycle := &common.CycleData{}
	if events := source.DrainFaultEvents(cycle, nil); len(events) != 0 {
		t.Fatalf("reset became a fault event: %v", events)
	}
	sub.feed(common.FaultEvent{ID: "0", Code: npu.FormatFaultCode(123), Assertion: common.AssertionRecover, OccurTime: 42})
	events := source.DrainFaultEvents(&common.CycleData{}, nil)
	if len(events) != 1 || events[0].Code != npu.FormatFaultCode(123) || events[0].OccurTime != 42 {
		t.Errorf("unexpected recovery events: %+v", events)
	}
}
