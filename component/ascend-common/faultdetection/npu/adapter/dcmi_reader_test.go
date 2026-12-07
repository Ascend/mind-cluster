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

package adapter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	devmgrCommon "ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
)

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

// fakeDmgr scripts the two subscription primitives over the embedded
// devmanager stub: it captures the registered hook (tests invoke it to play
// the driver callback) and injects failures per attempt.
type fakeDmgr struct {
	devmanager.DeviceManagerMock
	hook       func(devmgrCommon.DevFaultInfo)
	hookErr    error
	subErr     error
	subCalled  int
	subLogicID int32
}

func (f *fakeDmgr) SetFaultEventCallFunc(fn func(devmgrCommon.DevFaultInfo)) error {
	if f.hookErr != nil {
		return f.hookErr
	}
	f.hook = fn
	return nil
}

func (f *fakeDmgr) SubscribeDeviceFaultEvent(logicID int32) error {
	f.subCalled++
	f.subLogicID = logicID
	return f.subErr
}

// playDriver invokes the registered hook like the driver callback thread
// would; the delivered unified events come back through the returned
// channel.
func playDriver(f *fakeDmgr, infos ...devmgrCommon.DevFaultInfo) chan common.FaultEvent {
	delivered := make(chan common.FaultEvent, len(infos)+1)
	reader := NewDcmiReader(f)
	_ = reader.SubscribeFaultEvents(func(ev common.FaultEvent) {
		delivered <- ev
	})
	for _, info := range infos {
		f.hook(info) // the hook spawns the per-event goroutine inside
	}
	return delivered
}

func waitEvent(t *testing.T, delivered chan common.FaultEvent) common.FaultEvent {
	t.Helper()
	const eventDeliveryTimeout = 2 * time.Second
	select {
	case ev := <-delivered:
		return ev
	case <-time.After(eventDeliveryTimeout):
		t.Fatalf("no event delivered within %s", eventDeliveryTimeout)
		return common.FaultEvent{}
	}
}

func TestDriverDeliveryDelaysRecoveryAndPassesResetFirst(t *testing.T) {
	const chipCode = 0x40F84E00
	start := time.Now()
	delivered := playDriver(&fakeDmgr{},
		buildRawInfo(chipCode, 0, devmgrCommon.FaultRecover),
		buildRawInfo(npu.ResetFinishFaultCode, 0, devmgrCommon.FaultRecover))
	if event := waitEvent(t, delivered); event.Code != npu.FormatFaultCode(npu.ResetFinishFaultCode) {
		t.Fatalf("reset notification was delayed: %+v", event)
	}
	if event := waitEvent(t, delivered); event.Code != npu.FormatFaultCode(chipCode) || time.Since(start) < time.Second {
		t.Fatalf("recovery was delivered without waiting: %+v", event)
	}
}

func buildRawInfo(eventID int64, logicID int32, assertion int8) devmgrCommon.DevFaultInfo {
	return devmgrCommon.DevFaultInfo{
		EventID: eventID, LogicID: logicID, ModuleType: 1, ModuleID: 2,
		SubModuleType: 3, SubModuleID: 4, Severity: 2, Assertion: assertion,
		AlarmRaisedTime: 1234567890,
	}
}

func TestSubscribeFaultEventsRegistersHookAndSubscribesAll(t *testing.T) {
	convey.Convey("One attempt registers the hook and subscribes all devices", t, func() {
		f := &fakeDmgr{}
		reader := NewDcmiReader(f)

		err := reader.SubscribeFaultEvents(func(common.FaultEvent) {})

		convey.So(err, convey.ShouldBeNil)
		convey.So(f.hook, convey.ShouldNotBeNil)
		convey.So(f.subCalled, convey.ShouldEqual, 1)
		convey.So(f.subLogicID, convey.ShouldEqual, devmgrCommon.SubscribeAllDevice)
	})
}

func TestSubscribeFaultEventsAttemptFailures(t *testing.T) {
	convey.Convey("A failing hook registration aborts the attempt before subscribing", t, func() {
		f := &fakeDmgr{hookErr: errors.New("hook failed")}
		err := NewDcmiReader(f).SubscribeFaultEvents(func(common.FaultEvent) {})

		convey.So(err, convey.ShouldNotBeNil)
		convey.So(f.subCalled, convey.ShouldEqual, 0)
	})

	convey.Convey("A failing subscribe request fails the attempt", t, func() {
		f := &fakeDmgr{subErr: errors.New("subscribe failed")}
		err := NewDcmiReader(f).SubscribeFaultEvents(func(common.FaultEvent) {})

		convey.So(err, convey.ShouldNotBeNil)
		convey.So(f.subCalled, convey.ShouldEqual, 1)
	})
}

func TestDriverHookDeliversMappedOccurEvent(t *testing.T) {
	convey.Convey("The driver hook delivers the mapped unified event", t, func() {
		f := &fakeDmgr{}
		delivered := playDriver(f, buildRawInfo(0x80E3A201, 5, devmgrCommon.FaultOccur))

		ev := waitEvent(t, delivered)
		convey.So(ev.Domain, convey.ShouldEqual, npu.DomainName)
		convey.So(ev.ID, convey.ShouldEqual, "5")
		convey.So(ev.Code, convey.ShouldEqual, npu.FormatFaultCode(0x80E3A201))
		convey.So(ev.OccurTime, convey.ShouldEqual, 1234567890)
		convey.So(ev.ReceiveTime, convey.ShouldBeGreaterThan, 0)
		convey.So(ev.Assertion, convey.ShouldEqual, common.AssertionOccur)
		// the Source field is the subscribing source's identity, filled by
		// the DcmiEventSource feed (the EventSource Name contract) — the
		// adapter mapping stays source-free
		convey.So(ev.Source, convey.ShouldEqual, "dcmi-subscription")
		convey.So(ev.Severity, convey.ShouldEqual, "Major")
		convey.So(ev.Extensions["module_type"], convey.ShouldEqual, int8(1))
		convey.So(ev.Extensions["module_id"], convey.ShouldEqual, int8(2))
		convey.So(ev.Extensions["sub_module_type"], convey.ShouldEqual, int8(3))
		convey.So(ev.Extensions["sub_module_id"], convey.ShouldEqual, int8(4))
	})
}

func TestDriverHookMapsAssertions(t *testing.T) {
	convey.Convey("Recover and once assertions map to the unified vocabulary", t, func() {
		f := &fakeDmgr{}
		delivered := playDriver(f,
			buildRawInfo(0x40F84E00, 1, devmgrCommon.FaultRecover),
			buildRawInfo(0x80E3A202, 2, devmgrCommon.FaultOnce),
		)

		// per-event goroutines deliver in scheduling order, not driver
		// order — assert the mapping per event, not the arrival order
		assertions := map[string]bool{}
		assertions[waitEvent(t, delivered).Assertion] = true
		assertions[waitEvent(t, delivered).Assertion] = true
		convey.So(assertions, convey.ShouldResemble, map[string]bool{
			common.AssertionRecover: true,
			common.AssertionOnce:    true,
		})
	})
}

func TestDeliverRejectsUndeliverableFaults(t *testing.T) {
	reader := NewDcmiReader(&fakeDmgr{})
	for _, info := range []devmgrCommon.DevFaultInfo{
		buildRawInfo(0, 5, devmgrCommon.FaultOccur),
		buildRawInfo(0x80E3A203, 5, int8(9)),
	} {
		reader.deliver(info, func(event common.FaultEvent) {
			t.Errorf("undeliverable input was forwarded: %+v", event)
		})
	}
}

func TestMapEventUnknownSeverityKeepsEvent(t *testing.T) {
	convey.Convey("An unknown severity keeps the event with an empty original level", t, func() {
		info := buildRawInfo(0x80E3A205, 3, devmgrCommon.FaultOccur)
		info.Severity = 99

		ev, ok := mapEvent(info)

		convey.So(ok, convey.ShouldBeTrue)
		convey.So(ev.Severity, convey.ShouldEqual, "")
	})
}

// fakeHealthDmgr overrides the health query of the embedded devmanager stub.
type fakeHealthDmgr struct {
	devmanager.DeviceManagerMock
	health    uint32
	healthErr error
}

func (f *fakeHealthDmgr) GetDeviceHealth(logicID int32) (uint32, error) {
	return f.health, f.healthErr
}

func TestChipReady(t *testing.T) {
	convey.Convey("A successful health query means the chip answers", t, func() {
		ready, err := NewDcmiReader(&fakeHealthDmgr{}).ChipReady(context.Background(), "0")

		convey.So(err, convey.ShouldBeNil)
		convey.So(ready, convey.ShouldBeTrue)
	})

	convey.Convey("The not-ready hardware error is the normal negative answer", t, func() {
		f := &fakeHealthDmgr{healthErr: errors.New("dcmi_get_device_health failed: -8012 Not ready yet")}
		ready, err := NewDcmiReader(f).ChipReady(context.Background(), "0")

		convey.So(err, convey.ShouldBeNil)
		convey.So(ready, convey.ShouldBeFalse)
	})

	convey.Convey("Any other read failure is an error, not a dropped card", t, func() {
		f := &fakeHealthDmgr{healthErr: errors.New("-8013 invalid parameter")}
		ready, err := NewDcmiReader(f).ChipReady(context.Background(), "0")

		convey.So(err, convey.ShouldNotBeNil)
		convey.So(ready, convey.ShouldBeFalse)
	})

	convey.Convey("A non-logic-id device id is a probe error", t, func() {
		ready, err := NewDcmiReader(&fakeHealthDmgr{}).ChipReady(context.Background(), "npu-0")

		convey.So(err, convey.ShouldNotBeNil)
		convey.So(ready, convey.ShouldBeFalse)
	})
}

func TestCurrentCodes(t *testing.T) {
	convey.Convey("A successful read returns the full raw code snapshot", t, func() {
		f := &fakeCodesDmgr{codes: []int64{0x80E3A201, 0x40F84E00}}
		codes, err := NewDcmiReader(f).CurrentCodes(context.Background(), "5")

		convey.So(err, convey.ShouldBeNil)
		convey.So(codes, convey.ShouldResemble, []int64{0x80E3A201, 0x40F84E00})
	})

	convey.Convey("A non-logic-id device id is a read error", t, func() {
		_, err := NewDcmiReader(&fakeCodesDmgr{}).CurrentCodes(context.Background(), "npu-0")

		convey.So(err, convey.ShouldNotBeNil)
	})
}

// fakeCodesDmgr overrides the all-error-code query of the embedded
// devmanager stub.
type fakeCodesDmgr struct {
	devmanager.DeviceManagerMock
	codes []int64
}

func (f *fakeCodesDmgr) GetDeviceAllErrorCode(logicID int32) (int32, []int64, error) {
	return logicID, f.codes, nil
}

type fakePhysDmgr struct {
	devmanager.DeviceManagerMock
	phyErr error
}

func (f *fakePhysDmgr) GetPhysicIDFromLogicID(logicID int32) (int32, error) {
	if f.phyErr != nil {
		return 0, f.phyErr
	}
	return logicID + 100, nil
}

func TestPortDownCounts(t *testing.T) {
	ctx := context.Background()
	want := PortDownCounts{UBDownCnt: 2, BondingDownCnt: 1}
	var queriedIDs []int32
	var queryErr error
	patch := gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot, func(phyID int32) (PortDownCounts, error) {
		queriedIDs = append(queriedIDs, phyID)
		return want, queryErr
	})
	t.Cleanup(patch.Reset)

	reader := NewDcmiReader(&fakePhysDmgr{})
	if _, err := reader.PortDownCounts(ctx, "npu-0"); err == nil {
		t.Error("port query accepted a non-logic ID")
	}
	mappingErr := errors.New("mapping failed")
	if _, err := NewDcmiReader(&fakePhysDmgr{phyErr: mappingErr}).PortDownCounts(ctx, "0"); !errors.Is(err, mappingErr) {
		t.Errorf("mapping failure = %v, want %v", err, mappingErr)
	}
	if len(queriedIDs) != 0 {
		t.Errorf("invalid device reached the hardware: %v", queriedIDs)
	}

	if got, err := reader.PortDownCounts(ctx, "5"); err != nil || got != want {
		t.Errorf("PortDownCounts() = (%+v, %v), want %+v", got, err, want)
	}
	queryErr = errors.New("port snapshot failed")
	if got, err := reader.PortDownCounts(ctx, "5"); !errors.Is(err, queryErr) || got != (PortDownCounts{}) {
		t.Errorf("failed snapshot = (%+v, %v), want zero counts and %v", got, err, queryErr)
	}
	if len(queriedIDs) != 2 || queriedIDs[0] != 105 || queriedIDs[1] != 105 {
		t.Errorf("hardware queries = %v, want one per call for physical ID 105", queriedIDs)
	}
}
