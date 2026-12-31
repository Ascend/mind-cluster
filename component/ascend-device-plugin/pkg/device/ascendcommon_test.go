/* Copyright 2022 Huawei Technologies Co., Ltd.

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

// Package device a series of device function
package device

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/assert"
	"golang.org/x/time/rate"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"Ascend-device-plugin/pkg/common"
	"Ascend-device-plugin/pkg/device/deviceswitch"
	"Ascend-device-plugin/pkg/device/hangdetection"
	"Ascend-device-plugin/pkg/kubeclient"
	"ascend-common/api"
	"ascend-common/api/label"
	"ascend-common/devmanager"
	npuCommon "ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
)

const (
	phyIDNum        = 1
	logicIDNum      = 2
	vDevIDNum       = 3
	aiCoreNum       = 4
	aiCoreCount     = 8
	vDevChipID      = 100
	FaultOnce       = 1
	NoneFault       = 0
	routineWaitTime = 50 * time.Millisecond

	atlas300VPro = "Atlas 300V Pro"

	numTwo        = 2
	numFifty      = 50
	numOneHundred = 100
)

func TestWriteUpgradeReasonRemoveEvent(t *testing.T) {
	tool := mockAscendTools()
	previousLimiter := faultEventLimiter
	t.Cleanup(func() { faultEventLimiter = previousLimiter })
	reasonKey := common.UpgradeFaultReasonKey{FaultCode: "0xABC", FaultLevel: "isolate"}
	reasons := common.UpgradeFaultReasonMap[common.LogicId]{
		2: {reasonKey: {UpgradeTime: 1, UpgradeFaultReasonKey: reasonKey}},
	}
	getPodName := gomonkey.ApplyFuncReturn(common.GetPodNameFromEnv, "device-plugin", nil)
	getNodeName := gomonkey.ApplyFuncReturn(kubeclient.GetNodeNameFromEnv, "compute-node", nil)
	defer getPodName.Reset()
	defer getNodeName.Reset()
	eventErr := errors.New("event API unavailable")
	var event *v1.Event
	createEvent := gomonkey.ApplyMethodFunc(tool.client, "CreateEvent", func(got *v1.Event) (*v1.Event, error) {
		event = got
		return nil, eventErr
	})
	defer createEvent.Reset()

	t.Run("writes a release event with the physical device name", func(t *testing.T) {
		faultEventLimiter = rate.NewLimiter(rate.Inf, 1)
		tool.WriteUpgradeReasonRemoveEvent(reasons)
		if event == nil || event.Reason != common.EventReleaseUpgradeFault || event.Source.Host != "compute-node" ||
			event.InvolvedObject.Name != "device-plugin" || !strings.Contains(event.Message, "Ascend910-1") ||
			!strings.Contains(event.Message, "0xABC") {
			t.Fatalf("unexpected release event: %+v", event)
		}
	})
	t.Run("does not publish without an event budget", func(t *testing.T) {
		faultEventLimiter = rate.NewLimiter(0, 0)
		event = nil
		tool.WriteUpgradeReasonRemoveEvent(reasons)
		if event != nil {
			t.Fatalf("unexpected release event after rate limit: %+v", event)
		}
	})
	t.Run("does not publish if physical ID lookup fails", func(t *testing.T) {
		faultEventLimiter = rate.NewLimiter(rate.Inf, 1)
		patch := gomonkey.ApplyMethodReturn(tool.dmgr, "GetPhysicIDFromLogicID", int32(0), errors.New("device missing"))
		defer patch.Reset()
		event = nil
		tool.WriteUpgradeReasonRemoveEvent(reasons)
		if event != nil {
			t.Fatalf("unexpected release event without a physical ID: %+v", event)
		}
	})
	t.Run("does not publish without pod or node metadata", func(t *testing.T) {
		faultEventLimiter = rate.NewLimiter(rate.Inf, 1)
		for _, getName := range []func() (string, error){common.GetPodNameFromEnv, kubeclient.GetNodeNameFromEnv} {
			patch := gomonkey.ApplyFuncReturn(getName, "", errors.New("name missing"))
			event = nil
			tool.WriteUpgradeReasonRemoveEvent(reasons)
			patch.Reset()
			if event != nil {
				t.Fatalf("unexpected release event without pod or node metadata: %+v", event)
			}
		}
	})
}

func TestAscend960HyperPlaneStatus(t *testing.T) {
	const phyID int32 = 5
	previousLimiters, previousStatus := hyperPlaneLimiterMap, hyperPlaneStatusCache
	t.Cleanup(func() { hyperPlaneLimiterMap, hyperPlaneStatusCache = previousLimiters, previousStatus })
	hyperPlaneLimiterMap = make(map[int32]*rate.Limiter)
	hyperPlaneStatusCache = make(map[int32]networkPlaneStatus)
	tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
	var queryCount int
	patch := gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot, func(int32) (npuCommon.UBPortsDownSnapshot, error) {
		queryCount++
		if queryCount == 1 {
			return npuCommon.UBPortsDownSnapshot{UBDownCnt: 2}, nil
		}
		return npuCommon.UBPortsDownSnapshot{}, errors.New("UB counters unavailable")
	})
	defer patch.Reset()
	if got := tool.getHyperPlaneStatusCache(phyID); got.status != npuCommon.NPUNetworkLinkDownStatus || got.downPortsNum != 2 {
		t.Fatalf("hyperplane status = %+v, want 2 down ports", got)
	}
	hyperPlaneLimiterMap[phyID] = rate.NewLimiter(0, 0)
	if got := tool.getHyperPlaneStatusCache(phyID); got.downPortsNum != 2 || queryCount != 1 {
		t.Fatalf("rate-limited status = %+v after %d queries, want the cached result", got, queryCount)
	}
	hyperPlaneLimiterMap[phyID] = rate.NewLimiter(rate.Inf, 1)
	if got := tool.getHyperPlaneStatusCache(phyID); got.downPortsNum != -1 || queryCount != 2 {
		t.Fatalf("failed query status = %+v after %d queries, want an unavailable count", got, queryCount)
	}
}

func TestAsyncReleaseAutoFill(t *testing.T) {
	convey.Convey("should release auto fill when all ids convert successfully", t, func() {
		tool := mockAscendTools()
		patches := gomonkey.NewPatches()
		defer patches.Reset()

		var removeCacheCalled int32 = 0
		patches.ApplyFunc(common.RemoveTimeoutReasonCache,
			func(id common.LogicId, matchers ...common.ReasonKeyMatcher) {
				atomic.StoreInt32(&removeCacheCalled, 1)
			})

		patches.ApplyFunc(time.After, func(d time.Duration) <-chan time.Time {
			ch := make(chan time.Time, 1)
			ch <- time.Now()
			return ch
		})

		tool.asyncReleaseAutoFill(context.Background(), []common.PhyId{phyIDNum}, 0)
		time.Sleep(routineWaitTime)
		called := atomic.LoadInt32(&removeCacheCalled)
		convey.So(called, convey.ShouldEqual, 1)
	})
}

func deepCopyGroupDevice(groupDevice map[string][]*common.NpuDevice) map[string][]*common.NpuDevice {
	newGroupDevice := make(map[string][]*common.NpuDevice, len(groupDevice))
	for deviceType, npuDevices := range groupDevice {
		newNpuDevices := make([]*common.NpuDevice, 0, len(npuDevices))
		for _, npuDevice := range npuDevices {
			newNpuDevice := &common.NpuDevice{
				FaultCodes:             npuDevice.FaultCodes,
				AlarmRaisedTime:        npuDevice.AlarmRaisedTime,
				NetworkFaultCodes:      npuDevice.NetworkFaultCodes,
				NetworkAlarmRaisedTime: npuDevice.NetworkAlarmRaisedTime,
				DevType:                npuDevice.DevType,
				DeviceName:             npuDevice.DeviceName,
				Health:                 npuDevice.Health,
				NetworkHealth:          npuDevice.NetworkHealth,
				IP:                     npuDevice.IP,
				LogicID:                npuDevice.LogicID,
				PhyID:                  npuDevice.PhyID,
				CardID:                 npuDevice.CardID,
			}
			newNpuDevices = append(newNpuDevices, newNpuDevice)
		}
		newGroupDevice[deviceType] = newNpuDevices
	}
	return newGroupDevice
}

// TestGetChipAICore for test GetChipAICore
func TestGetChipAICore(t *testing.T) {
	convey.Convey("test GetChipAICore", t, func() {
		// 01-stub ParamOption, get chip ai core success, should be equal to coreCnt
		coreCnt := int32(8)
		tool := mockAscendTools()
		mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{AiCoreCount: coreCnt})
		defer mockOption.Reset()
		convey.So(tool.GetChipAICore() == coreCnt, convey.ShouldBeTrue)
	})
}

// TestGetName for test GetName
func TestGetName(t *testing.T) {
	convey.Convey("test GetName", t, func() {
		// 01-get ascend tools name success, should be equal to toolName
		tool := mockAscendTools()
		toolName := "mock tool"
		tool.name = toolName
		convey.So(tool.GetName() == toolName, convey.ShouldBeTrue)
	})
}

// TestConvertLogicIDsToDeviceNames for test convertLogicIDsToDeviceNames
func TestConvertLogicIDsToDeviceNames(t *testing.T) {
	convey.Convey("test convertLogicIDsToDeviceNames", t, func() {
		convey.Convey("01-get device run mode failed, should return empty string", func() {
			tool := mockAscendTools()
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{RealCardType: ""})
			defer mockOption.Reset()
			logicIds := []int32{3}
			convey.So(tool.convertLogicIDsToDeviceNames(logicIds), convey.ShouldEqual, "")
		})
		convey.Convey("02-convert logic ids to device names success, should return Ascend910-1", func() {
			tool := mockAscendTools()
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{RealCardType: api.Ascend910A3})
			defer mockOption.Reset()
			logicIds := []int32{3}
			convey.So(tool.convertLogicIDsToDeviceNames(logicIds), convey.ShouldEqual, api.Ascend910MinuxPrefix+"1")
		})
	})
}

// TestHandleManuallySeparateNPUFaultInfo for test  handleManuallySeparateNPUFaultInfo
func TestHandleManuallySeparateNPUFaultInfo(t *testing.T) {
	convey.Convey("test handleManuallySeparateNPUFaultInfo", t, func() {
		convey.Convey("01-get device run mode fail, should return empty string", func() {
			tool := mockAscendTools()
			info, ids := tool.handleManuallySeparateNPUFaultInfo()
			convey.So(info, convey.ShouldEqual, "")
			convey.So(ids, convey.ShouldResemble, make([]common.LogicId, 0))
		})
		tool := mockAscendTools()
		mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{RealCardType: api.Ascend910A3})
		defer mockOption.Reset()
		convey.Convey("02-manually fault cache is empty, should return empty string", func() {
			info, ids := tool.handleManuallySeparateNPUFaultInfo()
			convey.So(info, convey.ShouldEqual, "")
			convey.So(ids, convey.ShouldResemble, make([]common.LogicId, 0))
		})
		mockStatus := gomonkey.ApplyFuncReturn(common.QueryManuallyFaultNPULogicIDsByHandleStatus, []int32{3})
		defer mockStatus.Reset()
		mockMethod := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)),
			"GetManuallySeparateNPUFromDeviceInfo",
			func(_ *kubeclient.ClientK8s, _ *v1.ConfigMap) []common.PhyId {
				return []common.PhyId{common.PhyId(1)}
			}).ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)),
			"GetConfigMap", func(_ *kubeclient.ClientK8s, _, _ string) (*v1.ConfigMap, error) {
				return nil, nil
			})
		defer mockMethod.Reset()
		convey.Convey("03-handle fault info success, manually separate npu 1, should return Ascend910-1", func() {
			info, _ := tool.handleManuallySeparateNPUFaultInfo()
			convey.So(info, convey.ShouldEqual, api.Ascend910MinuxPrefix+"1")
		})
	})
}

// TestIsDeviceStatusChange testIsDeviceStatusChange
func TestIsDeviceStatusChange(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test IsDeviceStatusChange true", t, func() {
		devices := map[string][]*common.NpuDevice{api.Ascend910: {{Health: v1beta1.Healthy}}}
		aiCoreDevice := []*common.NpuDevice{{Health: v1beta1.Healthy}}
		oldDevice := deepCopyGroupDevice(devices)
		tool.UpdateHealth(devices, aiCoreDevice, api.Ascend910)
		res := tool.GetChange(devices, oldDevice)
		convey.So(res, convey.ShouldNotBeNil)
	})
	tool = AscendTools{name: api.Ascend310P, client: &kubeclient.ClientK8s{},
		dmgr: &devmanager.DeviceManagerMockErr{}}
	convey.Convey("test IsDeviceStatusChange which chip is unhealthy ", t, func() {
		devices := map[string][]*common.NpuDevice{api.Ascend310P: {{Health: v1beta1.Unhealthy}}}
		aiCoreDevice := []*common.NpuDevice{{Health: v1beta1.Unhealthy}}
		oldDevice := deepCopyGroupDevice(devices)
		tool.UpdateHealth(devices, aiCoreDevice, api.Ascend310P)
		res := tool.GetChange(devices, oldDevice)
		convey.So(res, convey.ShouldNotBeNil)
	})
}

// TestSetAICoreHealthyIfVNpu for test setAICoreHealthyIfVNpu
func TestSetAICoreHealthyIfVNpu(t *testing.T) {
	convey.Convey("test setAICoreHealthyIfVNpu", t, func() {
		groupDevices := map[string][]*common.NpuDevice{api.Ascend910: {{LogicID: 1, Health: v1beta1.Healthy}}}
		aiCoreDevs := []*common.NpuDevice{{LogicID: 1, Health: v1beta1.Unhealthy}}
		convey.Convey("01-presetVDevice is false, not update aiCoreDevs", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{PresetVDevice: false})
			defer mockOption.Reset()
			setAICoreHealthyIfVNpu(groupDevices, aiCoreDevs)
			convey.So(aiCoreDevs[0].Health == v1beta1.Healthy, convey.ShouldBeTrue)
		})
		convey.Convey("presetVDevice is true, update aiCoreDevs, aiCoreDevs[0] should be Unhealthy", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{PresetVDevice: true})
			defer mockOption.Reset()
			setAICoreHealthyIfVNpu(groupDevices, aiCoreDevs)
			convey.So(aiCoreDevs[0].Health == v1beta1.Healthy, convey.ShouldBeFalse)
		})
	})
}

// TestSetHealthyIfDuoCard for test setHealthyIfDuoCard
func TestSetHealthyIfDuoCard(t *testing.T) {
	convey.Convey("test setHealthyIfDuoCard", t, func() {
		convey.Convey("01-not contain atlas 300IDuo, should not update groupDevice", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{ProductTypes: []string{}})
			defer mockOption.Reset()
			setHealthyIfDuoCard(map[string][]*common.NpuDevice{})
		})
		convey.Convey("02-HotReset is false, should not update groupDevice", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption,
				common.Option{ProductTypes: []string{common.Atlas300IDuo}, HotReset: common.HotResetTrainOffLine})
			defer mockOption.Reset()
			setHealthyIfDuoCard(map[string][]*common.NpuDevice{})
		})
		convey.Convey("03-not found devices, should not update groupDevice", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption,
				common.Option{ProductTypes: []string{common.Atlas300IDuo}, HotReset: common.HotResetInfer})
			defer mockOption.Reset()
			setHealthyIfDuoCard(map[string][]*common.NpuDevice{})
		})
		convey.Convey("04-update unhealthy card status, should update groupDevice", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption,
				common.Option{ProductTypes: []string{common.Atlas300IDuo}, HotReset: common.HotResetInfer})
			defer mockOption.Reset()
			groupDevices := map[string][]*common.NpuDevice{
				api.Ascend310P: {{CardID: 0, Health: v1beta1.Healthy}, {CardID: 0, Health: v1beta1.Unhealthy}},
			}
			setHealthyIfDuoCard(groupDevices)
			convey.So(groupDevices[api.Ascend310P][0].Health == v1beta1.Healthy, convey.ShouldBeFalse)
		})
	})
}

// TestIsHealthy for test isHealthy
func TestIsHealthy(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test isHealthy", t, func() {
		device := &common.NpuDevice{
			FaultCodes: []int64{int64(0x80C98008), int64(0x80CB8008)},
			LogicID:    0,
			DeviceName: "Ascend910-0",
		}
		convey.Convey("01-normal npu is healthy, device should be healthy", func() {
			mockFaultType := gomonkey.ApplyFuncReturn(common.GetFaultType, common.NormalNPU)
			defer mockFaultType.Reset()
			convey.So(tool.isHealthy(device) == v1beta1.Healthy, convey.ShouldBeTrue)
		})
		convey.Convey("02-PreSeparate npu is healthy and npu is used now, device should be healthy", func() {
			mockFaultType := gomonkey.ApplyFuncReturn(common.GetFaultType, common.PreSeparateNPU)
			defer mockFaultType.Reset()
			mockNpuIsUseNow := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)), "npuIsUsedNow",
				func(_ *AscendTools, deviceName string) bool { return true })
			defer mockNpuIsUseNow.Reset()
			convey.So(tool.isHealthy(device) == v1beta1.Healthy, convey.ShouldBeTrue)
		})
		convey.Convey("03-PreSeparate npu is healthy and npu is not used now, device should be unhealthy", func() {
			mockFaultType := gomonkey.ApplyFuncReturn(common.GetFaultType, common.PreSeparateNPU)
			defer mockFaultType.Reset()
			mockNpuIsUseNow := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)), "npuIsUsedNow",
				func(_ *AscendTools, deviceName string) bool { return false })
			defer mockNpuIsUseNow.Reset()
			convey.So(tool.isHealthy(device) == v1beta1.Unhealthy, convey.ShouldBeTrue)
		})
	})
}

// TestIsNetworkHealthy for test isNetworkHealthy
func TestIsNetworkHealthy(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test isNetworkHealthy", t, func() {
		device := &common.NpuDevice{}
		convey.Convey("01-network faultType is NormalNpu, network should be healthy", func() {
			mockFaultType := gomonkey.ApplyFuncReturn(common.GetNetworkFaultType, common.NormalNPU)
			defer mockFaultType.Reset()
			convey.So(tool.isNetworkHealthy(device) == v1beta1.Healthy, convey.ShouldBeTrue)
		})
		convey.Convey("02-network faultType is PreSeparateNpu, network should be unhealthy", func() {
			mockFaultType := gomonkey.ApplyFuncReturn(common.GetNetworkFaultType, common.PreSeparateNPU)
			defer mockFaultType.Reset()
			convey.So(tool.isNetworkHealthy(device) == v1beta1.Unhealthy, convey.ShouldBeTrue)
		})
	})
}

// TestMoreThanFiveMin for test moreThanFiveMin
func TestMoreThanFiveMin(t *testing.T) {
	convey.Convey("test moreThanFiveMin", t, func() {
		// 01-AlarmRaisedTime is 0, should return false
		device := &common.NpuDevice{AlarmRaisedTime: 0}
		convey.So(moreThanFiveMin(device), convey.ShouldBeFalse)
		// 02-more then five minutes, should return true
		device.AlarmRaisedTime = 3000
		convey.So(moreThanFiveMin(device), convey.ShouldBeTrue)
	})
}

// TestNetworkMoreThanFiveMin for test networkMoreThanFiveMin
func TestNetworkMoreThanFiveMin(t *testing.T) {
	convey.Convey("test networkMoreThanFiveMin", t, func() {
		// 01-AlarmRaisedTime is 0, should return false
		device := &common.NpuDevice{NetworkAlarmRaisedTime: 0}
		convey.So(networkMoreThanFiveMin(device), convey.ShouldBeFalse)
		// 02-more then five minutes, should return true
		device.NetworkAlarmRaisedTime = 3000
		convey.So(networkMoreThanFiveMin(device), convey.ShouldBeTrue)
	})
}

// TestLogFaultModeChange for test LogFaultModeChange
func TestLogFaultModeChange(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test LogFaultModeChange", t, func() {
		convey.Convey("01-faultMode is empty, should update fault mode", func() {
			device := &common.NpuDevice{LogicID: 1}
			mockFaultMode := gomonkey.ApplyGlobalVar(&faultMode, map[int32]string{})
			defer mockFaultMode.Reset()
			tool.LogFaultModeChange(device, []int32{0, 1}, common.Polling)
			convey.So(faultMode[1] == common.Polling, convey.ShouldBeTrue)
		})
		convey.Convey("02-old mode is equal to new mode, should not update fault mode", func() {
			device := &common.NpuDevice{LogicID: 1}
			mockFaultMode := gomonkey.ApplyGlobalVar(&faultMode, map[int32]string{1: common.Polling})
			defer mockFaultMode.Reset()
			tool.LogFaultModeChange(device, []int32{0, 1}, common.Polling)
			convey.So(faultMode[1] == common.Polling, convey.ShouldBeTrue)
		})
		convey.Convey("03-old mode is different from new mode, should update fault mode", func() {
			device := &common.NpuDevice{LogicID: 1, Health: v1beta1.Unhealthy, AlarmRaisedTime: 3000}
			mockFaultMode := gomonkey.ApplyGlobalVar(&faultMode, map[int32]string{1: common.Subscribe})
			defer mockFaultMode.Reset()
			tool.LogFaultModeChange(device, []int32{0, 1}, common.Polling)
			convey.So(faultMode[1] == common.Polling, convey.ShouldBeTrue)
		})
	})
}

// TestGetNPUsByShareMode for test getNPUsByShareMode
func TestGetNPUsByShareMode(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test getNPUsByShareMode", t, func() {
		// 01-stub ShareCount, get npu by share mode success, share devices number is equal to ShareCount
		mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{ShareCount: 2})
		defer mockOption.Reset()
		davinCiDev := common.DavinCiDev{LogicID: 1, PhyID: 1, CardID: 1, IP: "127.0.0.1"}
		numNum := 2
		devs := tool.getNPUsByShareMode(davinCiDev)
		convey.So(len(devs) == numNum, convey.ShouldBeTrue)
		convey.So(devs[0].IP == "127.0.0.1", convey.ShouldBeTrue)
		convey.So(devs[0].DeviceName == api.Ascend910MinuxPrefix+"1-0", convey.ShouldBeTrue)
	})
}

// TestAssembleShareModeDevices for test assembleShareModeDevices
func TestAssembleShareModeDevices(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test assembleShareModeDevices", t, func() {
		// 01-get npu by share mode success, update npuDevs and devTypes
		mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{ShareCount: 1})
		defer mockOption.Reset()
		davinCiDev := common.DavinCiDev{LogicID: 1, PhyID: 1, CardID: 1, IP: "127.0.0.1"}
		npuDevs := &[]common.NpuDevice{}
		devTypes := &[]string{}
		tool.assembleShareModeDevices(davinCiDev, npuDevs, devTypes)
		convey.So(len(*npuDevs) == 1, convey.ShouldBeTrue)
		convey.So(len(*devTypes) == 1, convey.ShouldBeTrue)
		convey.So((*npuDevs)[0].IP == "127.0.0.1", convey.ShouldBeTrue)
	})
}

// TestGetServerBoardId for test GetServerBoardId
func TestGetServerBoardId(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test GetServerBoardId", t, func() {
		devLogicID := int32(2)
		convey.Convey("01-board id is not empty, should return nil", func() {
			tool.boardId = common.A800IA2NoneHccsBoardId
			_, err := tool.GetServerBoardId(devLogicID)
			convey.So(err, convey.ShouldBeNil)
		})
		convey.Convey("02-board id is empty, should return nil", func() {
			tool.boardId = common.EmptyBoardId
			boardId, err := tool.GetServerBoardId(devLogicID)
			convey.So(err, convey.ShouldBeNil)
			convey.So(boardId == 0, convey.ShouldBeTrue)
		})
	})
}

// TestWriteFaultToEvent for test writeFaultToEvent
func TestWriteFaultToEvent(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test writeFaultToEvent", t, func() {
		mockDoWriteFaultToEventMethod := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"doWriteFaultToEvent", func(_ *AscendTools, faultInfo npuCommon.DevFaultInfo) error {
				return errors.New("write fault to event fail")
			})
		defer mockDoWriteFaultToEventMethod.Reset()
		allFaultInfo <- npuCommon.DevFaultInfo{LogicID: 0, Assertion: FaultOnce, EventID: common.CardDropFaultCode}
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(time.Second)
			cancel()
		}()
		tool.WriteFaultToEvent(ctx)
	})
}

type cardIDLookupFailureDriver struct {
	devmanager.DeviceManagerMock
	lookupErr error
}

func (driver *cardIDLookupFailureDriver) GetCardIDDeviceID(int32) (int32, int32, error) {
	return 0, 0, driver.lookupErr
}

func TestGetDavinCiDevCardIDLookupFailure(t *testing.T) {
	const privateTestIP = "192.168.1.100"
	lookupErr := errors.New("card ID unavailable")
	driver := &cardIDLookupFailureDriver{lookupErr: lookupErr}
	tool := AscendTools{dmgr: driver}
	patch := gomonkey.ApplyMethodReturn(&tool, "GetDeviceIP", privateTestIP, nil)
	defer patch.Reset()

	driver.DevType = api.Ascend960
	got, err := tool.getDavinCiDev(2)
	if err != nil || got.LogicID != 2 || got.PhyID != 1 || got.IP != privateTestIP {
		t.Fatalf("getDavinCiDev(Ascend960) = %+v, %v; want device info despite card ID lookup failure", got, err)
	}

	driver.DevType = api.Ascend910B
	if _, err := tool.getDavinCiDev(2); !errors.Is(err, lookupErr) {
		t.Fatalf("getDavinCiDev(Ascend910B) error = %v, want %v", err, lookupErr)
	}
	t.Run("keeps the NPU when its IP is unavailable", func(t *testing.T) {
		ipPatch := gomonkey.ApplyMethodReturn(&tool, "GetDeviceIP", "", lookupErr)
		defer ipPatch.Reset()
		driver.DevType = api.Ascend960
		got, err := tool.getDavinCiDev(2)
		if err != nil || got.LogicID != 2 || got.PhyID != 1 || got.IP != "" {
			t.Fatalf("getDavinCiDev() = %+v, %v; want the physical device without an IP", got, err)
		}
	})
	t.Run("rejects a device with no physical ID", func(t *testing.T) {
		phyPatch := gomonkey.ApplyMethodReturn(driver, "GetPhysicIDFromLogicID", int32(0), lookupErr)
		defer phyPatch.Reset()
		if _, err := tool.getDavinCiDev(2); !errors.Is(err, lookupErr) {
			t.Fatalf("getDavinCiDev() error = %v, want %v", err, lookupErr)
		}
	})
}

// TestDoWriteFaultToEvent for test doWriteFaultToEvent
func TestDoWriteFaultToEvent(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test doWriteFaultToEvent", t, func() {
		mockGetNodeNameFromEnv := gomonkey.ApplyFuncReturn(kubeclient.GetNodeNameFromEnv, "mock node", nil)
		defer mockGetNodeNameFromEnv.Reset()
		mockGetPodNameFromEnv := gomonkey.ApplyFuncReturn(common.GetPodNameFromEnv, "mock pod", nil)
		defer mockGetPodNameFromEnv.Reset()
		mockCreateEvent := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)),
			"CreateEvent", func(_ *kubeclient.ClientK8s, evt *v1.Event) (*v1.Event, error) { return nil, nil })
		defer mockCreateEvent.Reset()
		convey.Convey("01-assertion is invalid, should return error", func() {
			faultInfo := npuCommon.DevFaultInfo{LogicID: 0, Assertion: 3, EventID: common.CardDropFaultCode}
			convey.So(tool.doWriteFaultToEvent(faultInfo), convey.ShouldNotBeNil)
		})
		convey.Convey("02-write fault to event success, should return nil", func() {
			faultInfo := npuCommon.DevFaultInfo{LogicID: 0, Assertion: npuCommon.FaultRecover, EventID: common.LinkDownFaultCode}
			convey.So(tool.doWriteFaultToEvent(faultInfo), convey.ShouldBeNil)
		})
		convey.Convey("03-Ascend960 still reports an event when the card ID is unavailable", func() {
			lookupErr := errors.New("card ID unavailable")
			driver := &cardIDLookupFailureDriver{lookupErr: lookupErr}
			faultTool := AscendTools{client: tool.client, dmgr: driver}
			faultInfo := npuCommon.DevFaultInfo{Assertion: npuCommon.FaultRecover, EventID: common.LinkDownFaultCode}

			driver.DevType = api.Ascend960
			convey.So(faultTool.doWriteFaultToEvent(faultInfo), convey.ShouldBeNil)

			driver.DevType = api.Ascend910B
			convey.So(errors.Is(faultTool.doWriteFaultToEvent(faultInfo), lookupErr), convey.ShouldBeTrue)
		})
	})
}

// TestHandleDropCardFaultEvents for test HandleDropCardFaultEvents
func TestHandleDropCardFaultEvents(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test HandleDropCardFaultEvents", t, func() {
		mockSaveDevFaultInfo := gomonkey.ApplyFunc(common.DoSaveDevFaultInfo,
			func(devFaultInfo npuCommon.DevFaultInfo, enableDelay bool) {})
		defer mockSaveDevFaultInfo.Reset()
		convey.Convey("01-occur fault event, CardDrop should be true", func() {
			mockCheckCardDropFault := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"checkCardDropFault", func(_ *AscendTools, logicID int32) bool { return true })
			defer mockCheckCardDropFault.Reset()
			npuDevice := &common.NpuDevice{LogicID: 1, CardDrop: false}
			tool.generateCardDropFaultEvents(npuDevice)
			convey.So(npuDevice.CardDrop, convey.ShouldBeTrue)
		})
		convey.Convey("recover fault event, CardDrop should be false", func() {
			mockCheckCardDropFault := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"checkCardDropFault", func(_ *AscendTools, logicID int32) bool { return false })
			defer mockCheckCardDropFault.Reset()
			npuDevice := &common.NpuDevice{LogicID: 1, CardDrop: true}
			tool.generateCardDropFaultEvents(npuDevice)
			convey.So(npuDevice.CardDrop, convey.ShouldBeFalse)
		})
	})
}

// TestCheckCardDropFault for test checkCardDropFault
func TestCheckCardDropFault(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test checkCardDropFault", t, func() {
		convey.Convey("01-check card drop fault fail, should return false", func() {
			convey.So(tool.checkCardDropFault(1), convey.ShouldBeFalse)
		})
		convey.Convey("02-check card drop fault success, should return true", func() {
			mockGetDeviceIPAddress := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceHealth", func(_ *devmanager.DeviceManagerMock, logicID int32) (uint32, error) {
					return 0, errors.New("error is " + npuCommon.DeviceNotReadyErrCodeStr)
				})
			defer mockGetDeviceIPAddress.Reset()
			convey.So(tool.checkCardDropFault(1), convey.ShouldBeTrue)
		})
	})
}

// TestHandleLostChipFaultEvents for test HandleLostChipFaultEvents
func TestHandleLostChipFaultEvents(t *testing.T) {
	convey.Convey("test HandleLostChipFaultEvents", t, func() {
		device := &common.NpuDevice{
			FaultCodes: []int64{},
			LogicID:    1,
		}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, true)
		defer mockGlobalVar.Reset()
		convey.Convey("01-get device all error code fail, devFaultInfoMap should not be updated", func() {
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, nil, errors.New("mock failure message")
				},
			}}
			tool.HandleLostChipFaultEvents(device, nil)
			faultInfo := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfo) == 0, convey.ShouldBeTrue)
		})
		convey.Convey("02-handle lost chip fault event, devFaultInfoMap should be updated", func() {
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, []int64{common.LinkDownFaultCode, common.CardDropFaultCode}, nil
				},
			}}
			tool.HandleLostChipFaultEvents(device, nil)
			faultInfoMap := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfoMap) == 1, convey.ShouldBeTrue)
			faultInfo, ok := faultInfoMap[1]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(len(faultInfo) == 1, convey.ShouldBeTrue)
			convey.So(faultInfo[0].EventID == common.CardDropFaultCode, convey.ShouldBeTrue)
		})
	})
}

// TestInitialChipFaultReconciliationQueriesOnce verifies startup reconciliation without a redundant DCMI query.
func TestInitialChipFaultReconciliationQueriesOnce(t *testing.T) {
	convey.Convey("initial chip fault reconciliation should query DCMI only once", t, func() {
		const logicID int32 = 1
		const chipFaultCode int64 = 0xABCDEF
		var callCount int32
		device := &common.NpuDevice{LogicID: logicID}
		tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
			getDeviceAllErrorCode: func(queriedLogicID int32) (int32, []int64, error) {
				if queriedLogicID != logicID {
					t.Errorf("unexpected logic ID: %d", queriedLogicID)
				}
				atomic.AddInt32(&callCount, 1)
				return 1, []int64{chipFaultCode}, nil
			},
		}}

		common.GetAndCleanFaultInfo()
		common.GetAndCleanLogicID()
		drainAllFaultInfoForTest()
		defer func() {
			common.GetAndCleanFaultInfo()
			common.GetAndCleanLogicID()
			drainAllFaultInfoForTest()
		}()

		firstFlushPatch := gomonkey.ApplyGlobalVar(&isFirstFlushFault, false)
		defer firstFlushPatch.Reset()

		common.SetDeviceInit(logicID)
		initLogicIDs := common.GetAndCleanLogicID()
		tool.HandleLostChipFaultEvents(device, initLogicIDs)
		convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 1)

		deviceMap := map[string][]*common.NpuDevice{api.Ascend910: {device}}
		tool.writeNewFaultCode(deviceMap, api.Ascend910)
		convey.So(device.FaultCodes, convey.ShouldContain, chipFaultCode)
		convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 1)
		select {
		case faultInfo := <-allFaultInfo:
			convey.So(faultInfo.EventID, convey.ShouldEqual, chipFaultCode)
			convey.So(faultInfo.Assertion, convey.ShouldEqual, npuCommon.FaultOccur)
		default:
			t.Fatal("startup fault event should be queued")
		}
	})
}

// TestParameterPlaneShortIntervalReached for test parameterPlaneShortIntervalReached
func TestParameterPlaneShortIntervalReached(t *testing.T) {
	convey.Convey("test parameterPlaneShortIntervalReached", t, func() {
		// 01-no last check record, should reach the short interval immediately
		parameterPlaneRecoverProbeBackoff = make(map[int32]*recoverBackoff, common.GeneralMapSize)
		convey.So(parameterPlaneShortIntervalReached(1), convey.ShouldBeTrue)

		// 02-just checked, should not reach the short interval
		parameterPlaneRecoverProbeBackoff[1] = &recoverBackoff{lastCheck: time.Now()}
		convey.So(parameterPlaneShortIntervalReached(1), convey.ShouldBeFalse)

		// 03-first backoff step uses the shortest interval, should reach once it elapses
		parameterPlaneRecoverProbeBackoff[1] = &recoverBackoff{
			step:      0,
			lastCheck: time.Now().Add(-time.Duration(common.RecoverNetworkQueryBackoff[0]+1) * time.Second),
		}
		convey.So(parameterPlaneShortIntervalReached(1), convey.ShouldBeTrue)

		// 04-a later backoff step uses a longer interval
		stepInterval := time.Duration(common.RecoverNetworkQueryBackoff[3]) * time.Second
		parameterPlaneRecoverProbeBackoff[1] = &recoverBackoff{
			step:      3,
			lastCheck: time.Now().Add(-(stepInterval - time.Second)),
		}
		convey.So(parameterPlaneShortIntervalReached(1), convey.ShouldBeFalse)
		parameterPlaneRecoverProbeBackoff[1].lastCheck = time.Now().Add(-(stepInterval + time.Second))
		convey.So(parameterPlaneShortIntervalReached(1), convey.ShouldBeTrue)

		// 05-step beyond the ladder falls back to the five-minute cadence
		parameterPlaneRecoverProbeBackoff[1] = &recoverBackoff{
			step:      len(common.RecoverNetworkQueryBackoff),
			lastCheck: time.Now().Add(-(common.EveryNetworkQueryDuration*time.Minute - time.Minute)),
		}
		convey.So(parameterPlaneShortIntervalReached(1), convey.ShouldBeFalse)
		parameterPlaneRecoverProbeBackoff[1].lastCheck = time.Now().Add(-(common.EveryNetworkQueryDuration*time.Minute + time.Minute))
		convey.So(parameterPlaneShortIntervalReached(1), convey.ShouldBeTrue)
	})
}

// TestParameterPlaneDownQueryAllowed for test parameterPlaneDownQueryAllowed
func TestParameterPlaneDownQueryAllowed(t *testing.T) {
	convey.Convey("test parameterPlaneDownQueryAllowed", t, func() {
		// 01-no record, should allow and advance the backoff step
		parameterPlaneDownQueryBackoff = make(map[int32]*recoverBackoff, common.GeneralMapSize)
		convey.So(parameterPlaneDownQueryAllowed(1), convey.ShouldBeTrue)
		convey.So(parameterPlaneDownQueryBackoff[1].step, convey.ShouldEqual, 1)

		// 02-queried just now, should not allow
		parameterPlaneDownQueryBackoff[1] = &recoverBackoff{lastCheck: time.Now()}
		convey.So(parameterPlaneDownQueryAllowed(1), convey.ShouldBeFalse)

		// 03-queried longer than the current backoff interval ago, should allow and advance the step
		parameterPlaneDownQueryBackoff[1] = &recoverBackoff{
			step:      0,
			lastCheck: time.Now().Add(-time.Duration(common.RecoverNetworkQueryBackoff[0]+1) * time.Second),
		}
		convey.So(parameterPlaneDownQueryAllowed(1), convey.ShouldBeTrue)
		convey.So(parameterPlaneDownQueryBackoff[1].step, convey.ShouldEqual, 1)
	})
}

// TestAllowParameterPlaneStatusQuery for test allowParameterPlaneStatusQuery
func TestAllowParameterPlaneStatusQuery(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test allowParameterPlaneStatusQuery", t, func() {
		// 01-known down RoCE (non-A5) link is queried at most once per short recover interval
		resetNetWorkLimiter()
		downCache := networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus}
		convey.So(tool.allowParameterPlaneStatusQuery(1, downCache, true), convey.ShouldBeTrue)
		convey.So(tool.allowParameterPlaneStatusQuery(1, downCache, true), convey.ShouldBeFalse)
		convey.So(len(parameterPlaneDownQueryBackoff), convey.ShouldEqual, 1)

		// 02-first query without cache initializes the limiter and is allowed
		resetNetWorkLimiter()
		convey.So(tool.allowParameterPlaneStatusQuery(1, networkPlaneStatus{}, false), convey.ShouldBeTrue)
		convey.So(parameterPlaneLimiterMap[1] != nil, convey.ShouldBeTrue)

		// 03-known down A5/UBOE link keeps the five-minute rate limit instead of the short interval
		toolA5 := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
		resetNetWorkLimiter()
		convey.So(toolA5.allowParameterPlaneStatusQuery(1, downCache, true), convey.ShouldBeTrue)
		convey.So(toolA5.allowParameterPlaneStatusQuery(1, downCache, true), convey.ShouldBeFalse)
		convey.So(len(parameterPlaneDownQueryBackoff), convey.ShouldEqual, 0)
		convey.So(parameterPlaneLimiterMap[1] != nil, convey.ShouldBeTrue)
	})
}

// TestHandleLostNetworkFaultEventsForLinkDownShortInterval verifies that the short recover interval is
// only triggered by LinkDownFaultCode (81078603), not by other parameter plane network fault codes.
// The short interval is intentionally scoped to the RoCE parameter plane; A5/UBOE parameter plane
// (UBOEPortDownCode 81078607) keeps the five-minute cadence and is not covered by this mechanism.
func TestHandleLostNetworkFaultEventsForLinkDownShortInterval(t *testing.T) {
	convey.Convey("test HandleLostNetworkFaultEvents short interval gate", t, func() {
		parameterPlaneRecoverProbeBackoff = make(map[int32]*recoverBackoff, common.GeneralMapSize)

		convey.Convey("01-linkdown exists and short interval reached, should trigger handling", func() {
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyGlobalVar(&isFirstFlushFault, false)
			patches.ApplyGlobalVar(&common.SubscribeFailed, false)
			called := false
			patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"generateNetworkFaultEventsBasedOnFaultCacheChange",
				func(_ *AscendTools, _ *common.NpuDevice) {
					called = true
				})
			device := &common.NpuDevice{LogicID: 1, NetworkFaultCodes: []int64{common.LinkDownFaultCode}}
			tool := AscendTools{}
			tool.HandleLostNetworkFaultEvents(device, nil)
			convey.So(called, convey.ShouldBeTrue)
		})

		convey.Convey("02-linkdown exists but short interval not yet reached, should not trigger handling", func() {
			parameterPlaneRecoverProbeBackoff[1] = &recoverBackoff{lastCheck: time.Now()}
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyGlobalVar(&isFirstFlushFault, false)
			patches.ApplyGlobalVar(&common.SubscribeFailed, false)
			called := false
			patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"generateNetworkFaultEventsBasedOnFaultCacheChange",
				func(_ *AscendTools, _ *common.NpuDevice) {
					called = true
				})
			device := &common.NpuDevice{LogicID: 1, PhyID: 1, NetworkFaultCodes: []int64{common.LinkDownFaultCode}}
			tool := AscendTools{}
			tool.HandleLostNetworkFaultEvents(device, nil)
			convey.So(called, convey.ShouldBeFalse)
		})

		convey.Convey("03-other network fault code (UBOE/A5) exists, should not trigger handling", func() {
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyGlobalVar(&isFirstFlushFault, false)
			patches.ApplyGlobalVar(&common.SubscribeFailed, false)
			called := false
			patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"generateNetworkFaultEventsBasedOnFaultCacheChange",
				func(_ *AscendTools, _ *common.NpuDevice) {
					called = true
				})
			// A5/UBOE parameter plane produces UBOEPortDownCode rather than LinkDownFaultCode, so a down link on
			// A5 is intentionally excluded from the short recover interval and keeps the five-minute cadence.
			device := &common.NpuDevice{LogicID: 1, NetworkFaultCodes: []int64{common.UBOEPortDownCode}}
			tool := AscendTools{}
			tool.HandleLostNetworkFaultEvents(device, nil)
			convey.So(called, convey.ShouldBeFalse)
		})
	})
}

// TestGenerateNetworkFaultEventsRefreshShortInterval verifies that the short recover interval timer is
// advanced only when a LinkDown recovery probe queries successfully, not on failed or non-LinkDown triggers.
func TestGenerateNetworkFaultEventsRefreshShortInterval(t *testing.T) {
	convey.Convey("test generateNetworkFaultEventsBasedOnFaultCacheChange short interval refresh", t, func() {
		convey.Convey("01-linkdown probe succeeds, timer should advance", func() {
			resetNetWorkLimiter()
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {})
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, []int64{common.LinkDownFaultCode}, nil
				},
			}}
			device := &common.NpuDevice{LogicID: 1, NetworkFaultCodes: []int64{common.LinkDownFaultCode}}
			tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
			backoff, ok := parameterPlaneRecoverProbeBackoff[device.PhyID]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(backoff.step, convey.ShouldEqual, 1)
		})

		convey.Convey("02-query fails, timer should not advance", func() {
			resetNetWorkLimiter()
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, nil, errors.New("mock failure")
				},
			}}
			device := &common.NpuDevice{LogicID: 1, NetworkFaultCodes: []int64{common.LinkDownFaultCode}}
			tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
			_, ok := parameterPlaneRecoverProbeBackoff[device.PhyID]
			convey.So(ok, convey.ShouldBeFalse)
		})

		convey.Convey("03-linkdown newly detected by active query, timer should be seeded", func() {
			resetNetWorkLimiter()
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {})
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, []int64{common.LinkDownFaultCode}, nil
				},
			}}
			device := &common.NpuDevice{LogicID: 1, NetworkFaultCodes: []int64{}}
			tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
			backoff, ok := parameterPlaneRecoverProbeBackoff[device.PhyID]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(backoff.step, convey.ShouldEqual, 0)
		})

		convey.Convey("04-non-linkdown result, timer should not advance", func() {
			resetNetWorkLimiter()
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {})
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, []int64{}, nil
				},
			}}
			patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
					return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
						downPortsNum: npuCommon.PortNoDownCount}
				})
			device := &common.NpuDevice{LogicID: 1, NetworkFaultCodes: []int64{}}
			tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
			_, ok := parameterPlaneRecoverProbeBackoff[device.PhyID]
			convey.So(ok, convey.ShouldBeFalse)
		})
	})
}

// TestGetParameterPlaneStatusCacheResetDownQueryBackoffOnRecovery tests the down-query backoff is reset on recovery.
func TestGetParameterPlaneStatusCacheResetDownQueryBackoffOnRecovery(t *testing.T) {
	convey.Convey("test getParameterPlaneStatusCache resets down query backoff on recovery", t, func() {
		resetNetWorkLimiter()
		// Simulate a down link whose throttle backoff has already escalated to a later step.
		parameterPlaneStatusCache[1] = networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus}
		parameterPlaneDownQueryBackoff[1] = &recoverBackoff{step: 5, lastCheck: time.Now().Add(-time.Hour)}

		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFunc(getRoceParameterPlaneStatus, func(_ int32) networkPlaneStatus {
			return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus}
		})

		tool := mockAscendTools()
		status := tool.getParameterPlaneStatusCache(1)
		convey.So(status.status, convey.ShouldEqual, npuCommon.NPUNetworkLinkUpStatus)
		_, ok := parameterPlaneDownQueryBackoff[1]
		convey.So(ok, convey.ShouldBeFalse)
	})
}

// TestGenerateNetworkFaultEventsResetRecoverBackoffOnRecovery tests the recover backoff is reset on recovery.
func TestGenerateNetworkFaultEventsResetRecoverBackoffOnRecovery(t *testing.T) {
	convey.Convey("test generateNetworkFaultEventsBasedOnFaultCacheChange resets recover backoff on recovery", t, func() {
		resetNetWorkLimiter()
		parameterPlaneRecoverProbeBackoff[1] = &recoverBackoff{step: 3, lastCheck: time.Now().Add(-time.Hour)}

		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {})
		patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
				return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
					downPortsNum: npuCommon.PortNoDownCount}
			})
		tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
			getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
				return 1, []int64{}, nil
			},
		}}
		device := &common.NpuDevice{LogicID: 1, PhyID: 1, NetworkFaultCodes: []int64{common.LinkDownFaultCode}}
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
		_, ok := parameterPlaneRecoverProbeBackoff[1]
		convey.So(ok, convey.ShouldBeFalse)
	})
}

// TestHandleLostNetworkFaultEvents for test HandleLostNetworkFaultEvents
func TestHandleLostNetworkFaultEvents(t *testing.T) {
	convey.Convey("test HandleLostNetworkFaultEvents", t, func() {
		device := &common.NpuDevice{
			FaultCodes: []int64{},
			LogicID:    1,
		}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, true)
		defer mockGlobalVar.Reset()

		convey.Convey("01-get device all error code fail, devFaultInfoMap should not be updated", func() {
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, nil, errors.New("mock failure message")
				},
			}}
			tool.HandleLostNetworkFaultEvents(device, nil)
			faultInfo := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfo) == 0, convey.ShouldBeTrue)
		})
		convey.Convey("02-handle lost network fault event, devFaultInfoMap should be updated", func() {
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 1, []int64{common.LinkDownFaultCode, common.CardDropFaultCode}, nil
				},
			}}
			tool.HandleLostNetworkFaultEvents(device, nil)
			faultInfoMap := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfoMap) == 1, convey.ShouldBeTrue)
			faultInfo, ok := faultInfoMap[1]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(len(faultInfo) == 1, convey.ShouldBeTrue)
			convey.So(faultInfo[0].EventID == common.LinkDownFaultCode, convey.ShouldBeTrue)
		})
	})
}

// TestHandleLostHyperPlaneFaultEvents for test HandleLostHyperPlaneFaultEvents
func TestHandleLostHyperPlaneFaultEvents(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test HandleLostHyperPlaneFaultEvents", t, func() {
		device := &common.NpuDevice{
			FaultCodes: []int64{},
			LogicID:    1,
			PhyID:      0,
		}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, true)
		defer mockGlobalVar.Reset()

		convey.Convey("01-get device all error code fail, devFaultInfoMap should not be updated", func() {
			mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, logicID int32) (int32, []int64, error) {
					return 1, nil, errors.New("mock failure message")
				})
			defer mockGetDeviceAllErrorCode.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			faultInfo := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfo) == 0, convey.ShouldBeTrue)
		})
		convey.Convey("02-handle lost hyper plane fault event, devFaultInfoMap should be updated", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
			mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, logicID int32) (int32, []int64, error) {
					return 1, []int64{common.UBPortDownCode, common.CardDropFaultCode}, nil
				})
			defer mockGetDeviceAllErrorCode.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			faultInfoMap := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfoMap) == 1, convey.ShouldBeTrue)
			faultInfo, ok := faultInfoMap[1]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(len(faultInfo) == 1, convey.ShouldBeTrue)
			convey.So(faultInfo[0].EventID == common.UBPortDownCode, convey.ShouldBeTrue)
		})
		convey.Convey("03-no hyper plane fault code and device is not A5, should not query ub port status",
			func() {
				mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
					"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, logicID int32) (int32, []int64, error) {
						return 0, []int64{}, nil
					})
				defer mockGetDeviceAllErrorCode.Reset()
				tool.HandleLostHyperPlaneFaultEvents(device, nil)
				faultInfo := common.GetAndCleanFaultInfo()
				convey.So(len(faultInfo) == 0, convey.ShouldBeTrue)
			})
	})
}

// TestGenerateHyperPlaneFaultEventsBasedOnFaultCacheChange for test
// generateHyperPlaneFaultEventsBasedOnFaultCacheChange
func TestGenerateHyperPlaneFaultEventsBasedOnFaultCacheChange(t *testing.T) {
	convey.Convey("test generateHyperPlaneFaultEventsBasedOnFaultCacheChange", t, func() {
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
		device := &common.NpuDevice{LogicID: 0, DeviceID: 0, PhyID: 0, FaultCodes: []int64{}}

		convey.Convey("01-get device fault failed, should return directly", func() {
			mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
					return -1, nil, errors.New("get device fault failed")
				})
			defer mockGetDeviceAllErrorCode.Reset()
			tool.generateHyperPlaneFaultEventsBasedOnFaultCacheChange(device)
			faultInfo := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfo) == 0, convey.ShouldBeTrue)
		})

		convey.Convey("02-hyper plane fault codes is not empty, should save fault event", func() {
			mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
					return 1, []int64{common.UBPortDownCode}, nil
				})
			defer mockGetDeviceAllErrorCode.Reset()
			saveCalled := false
			mockSave := gomonkey.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {
				saveCalled = true
			})
			defer mockSave.Reset()
			tool.generateHyperPlaneFaultEventsBasedOnFaultCacheChange(device)
			convey.So(saveCalled, convey.ShouldBeTrue)
		})

		convey.Convey("03-no hyper plane fault code, ub link down, should generate fault code and save",
			func() {
				mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
					"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
						return 0, []int64{}, nil
					})
				defer mockGetDeviceAllErrorCode.Reset()
				mockGetHyperPlaneStatus := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
					"getHyperPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
						return networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus,
							downPortsNum: 8}
					})
				defer mockGetHyperPlaneStatus.Reset()
				saveCalled := false
				mockSave := gomonkey.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {
					saveCalled = true
				})
				defer mockSave.Reset()
				tool.generateHyperPlaneFaultEventsBasedOnFaultCacheChange(device)
				convey.So(saveCalled, convey.ShouldBeTrue)
			})

		convey.Convey("04-no hyper plane fault code, ub link up, should not save fault event", func() {
			mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
					return 0, []int64{}, nil
				})
			defer mockGetDeviceAllErrorCode.Reset()
			mockGetHyperPlaneStatus := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"getHyperPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
					return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
						downPortsNum: npuCommon.PortNoDownCount}
				})
			defer mockGetHyperPlaneStatus.Reset()
			saveCalled := false
			mockSave := gomonkey.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {
				saveCalled = true
			})
			defer mockSave.Reset()
			tool.generateHyperPlaneFaultEventsBasedOnFaultCacheChange(device)
			convey.So(saveCalled, convey.ShouldBeFalse)
		})

		convey.Convey("05-device is not A5, should skip ub port status query", func() {
			notA5Tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910B}}
			mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
					return 0, []int64{}, nil
				})
			defer mockGetDeviceAllErrorCode.Reset()
			queryCalled := false
			mockGetHyperPlaneStatus := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"getHyperPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
					queryCalled = true
					return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
						downPortsNum: npuCommon.PortNoDownCount}
				})
			defer mockGetHyperPlaneStatus.Reset()
			notA5Tool.generateHyperPlaneFaultEventsBasedOnFaultCacheChange(device)
			convey.So(queryCalled, convey.ShouldBeFalse)
		})
	})
}

// TestAssembleVirtualDevices testAssembleVirtualDevices
func TestAssembleVirtualDevices(t *testing.T) {
	convey.Convey("test assembleVirtualDevices", t, func() {
		tool := AscendTools{name: api.Ascend910, client: &kubeclient.ClientK8s{},
			dmgr: &devmanager.DeviceManagerMock{}}

		var device []common.NpuDevice
		var deivceType []string
		davinCiDev := common.DavinCiDev{
			PhyID:   phyIDNum,
			LogicID: logicIDNum,
		}

		QueryInfo := npuCommon.CgoVDevQueryInfo{
			Computing: npuCommon.CgoComputingResource{Aic: aiCoreNum},
			Name:      "vir16",
		}
		vDevInfos := npuCommon.VirtualDevInfo{
			VDevInfo: []npuCommon.CgoVDevQueryStru{{QueryInfo: QueryInfo, VDevID: vDevIDNum}},
		}
		tool.assembleVirtualDevices(davinCiDev, vDevInfos, &device, &deivceType)
		testRes := common.NpuDevice{
			DevType:       common.Ascend910vir16,
			DeviceName:    fmt.Sprintf("%s-%d-%d", common.Ascend910vir16, vDevIDNum, phyIDNum),
			Health:        v1beta1.Healthy,
			NetworkHealth: v1beta1.Healthy,
			LogicID:       logicIDNum,
			PhyID:         phyIDNum,
		}
		convey.So(device, convey.ShouldContain, testRes)
	})
}

// TestAddPodAnnotation1 for test the interface AddPodAnnotation, part 1
func TestAddPodAnnotation1(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test AddPodAnnotation 1", t, func() {
		convey.Convey("GetDeviceListID failed", func() {
			err := tool.AddPodAnnotation(&common.PodDeviceInfo{
				Pod:        v1.Pod{},
				KltDevice:  nil,
				RealDevice: []string{api.Ascend910},
			}, common.Ascend910vir2, "", nil)
			convey.So(err, convey.ShouldBeNil)
		})
		mockTryUpdatePodAnnotation := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)),
			"TryUpdatePodAnnotation", func(_ *kubeclient.ClientK8s, pod *v1.Pod,
				annotation map[string]string) error {
				return nil
			})
		defer mockTryUpdatePodAnnotation.Reset()
		convey.Convey("physical device 310P", func() {
			tool.name = api.Ascend310P
			err := tool.AddPodAnnotation(&common.PodDeviceInfo{
				Pod:        v1.Pod{},
				KltDevice:  nil,
				RealDevice: []string{api.Ascend310P + "-0"},
			}, api.Ascend310P, "", nil)
			convey.So(err, convey.ShouldBeNil)
		})
		convey.Convey("virtual device", func() {
			err := tool.AddPodAnnotation(&common.PodDeviceInfo{
				Pod:        v1.Pod{},
				KltDevice:  nil,
				RealDevice: []string{common.Ascend310Pc2 + "-100-0"},
			}, common.Ascend310Pc2, "", nil)
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

// TestAddPodAnnotation2 for test the interface AddPodAnnotation, part 2
func TestAddPodAnnotation2(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test AddPodAnnotation 2", t, func() {
		mockTryUpdatePodAnnotation := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)),
			"TryUpdatePodAnnotation", func(_ *kubeclient.ClientK8s, pod *v1.Pod,
				annotation map[string]string) error {
				return nil
			})
		defer mockTryUpdatePodAnnotation.Reset()
		mockGetLogicIDFromPhysicID := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
			"GetLogicIDFromPhysicID", func(_ *devmanager.DeviceManagerMock, physicID int32) (int32, error) {
				return 0, nil
			})
		defer mockGetLogicIDFromPhysicID.Reset()
		convey.Convey("GetDeviceIPAddress failed", func() {
			mockGetDeviceIPAddress := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceIPAddress", func(_ *devmanager.DeviceManagerMock, logicID, ipType int32) (
					string, error) {
					return "", fmt.Errorf("error")
				})
			defer mockGetDeviceIPAddress.Reset()
			err := tool.AddPodAnnotation(&common.PodDeviceInfo{
				Pod:        v1.Pod{},
				KltDevice:  nil,
				RealDevice: []string{api.Ascend910 + "-0"},
			}, api.Ascend910, "", nil)
			convey.So(err, convey.ShouldBeNil)
		})
		convey.Convey("GetDeviceIPAddress ok", func() {
			mockGetDeviceIPAddress := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetDeviceIPAddress", func(_ *devmanager.DeviceManagerMock, logicID, ipType int32) (
					string, error) {
					return "", nil
				})
			defer mockGetDeviceIPAddress.Reset()
			err := tool.AddPodAnnotation(&common.PodDeviceInfo{
				Pod:        v1.Pod{},
				KltDevice:  nil,
				RealDevice: []string{api.Ascend910 + "-0"},
			}, api.Ascend910, "", nil)
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

// TestAddPodAnnotation3 for test the interface AddPodAnnotation, part 3
func TestAddPodAnnotation3(t *testing.T) {
	tool := mockAscendTools()
	convey.Convey("test AddPodAnnotation 3", t, func() {
		mockTryUpdatePodAnnotation := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)),
			"TryUpdatePodAnnotation", func(_ *kubeclient.ClientK8s, pod *v1.Pod,
				annotation map[string]string) error {
				return nil
			})
		defer mockTryUpdatePodAnnotation.Reset()
		convey.Convey("GetLogicIDFromPhysicID failed", func() {
			mockGetLogicIDFromPhysicID := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetLogicIDFromPhysicID", func(_ *devmanager.DeviceManagerMock, physicID int32) (int32, error) {
					return 0, fmt.Errorf("error")
				})
			defer mockGetLogicIDFromPhysicID.Reset()
			err := tool.AddPodAnnotation(&common.PodDeviceInfo{
				Pod:        v1.Pod{},
				KltDevice:  nil,
				RealDevice: []string{api.Ascend910 + "-0"},
			}, api.Ascend910, "", nil)
			convey.So(err, convey.ShouldBeNil)
		})
		convey.Convey("ParseInt failed", func() {
			tool.name = api.Ascend910
			err := tool.AddPodAnnotation(&common.PodDeviceInfo{
				Pod:        v1.Pod{},
				KltDevice:  nil,
				RealDevice: []string{api.Ascend910 + "-a"},
			}, api.Ascend910, "", nil)
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

// TestCreateVirtualDevice testCreateVirtualDevice
func TestCreateVirtualDevice(t *testing.T) {
	tool := AscendTools{name: api.Ascend310P, client: &kubeclient.ClientK8s{},
		dmgr: &devmanager.DeviceManagerMock{}}
	convey.Convey("test CreateVirtualDevice", t, func() {
		convey.Convey("CreateVirtualDevice success", func() {
			mockGetLogicIDFromPhysicID := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetLogicIDFromPhysicID", func(_ *devmanager.DeviceManagerMock, physicID int32) (int32, error) {
					return 0, nil
				})
			mockCreate := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"CreateVirtualDevice", func(_ *devmanager.DeviceManagerMock, logicID int32,
					vDevInfo npuCommon.CgoCreateVDevRes) (npuCommon.CgoCreateVDevOut, error) {
					return npuCommon.CgoCreateVDevOut{}, nil
				})
			defer mockCreate.Reset()
			defer mockGetLogicIDFromPhysicID.Reset()
			_, err := tool.CreateVirtualDevice(0, "vir01")
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

// TestDestroyVirtualDevice testDestroyVirtualDevice
func TestDestroyVirtualDevice(t *testing.T) {
	tool := AscendTools{name: api.Ascend310P, client: &kubeclient.ClientK8s{},
		dmgr: &devmanager.DeviceManagerMock{}}
	convey.Convey("test DestroyVirtualDevice", t, func() {
		convey.Convey("DestroyVirtualDevice success", func() {
			mockGetLogicIDFromPhysicID := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetLogicIDFromPhysicID", func(_ *devmanager.DeviceManagerMock, physicID int32) (int32, error) {
					return 0, nil
				})
			mockDestroy := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"DestroyVirtualDevice", func(_ *devmanager.DeviceManagerMock, _ int32, _ uint32) error {
					return nil
				})
			defer mockDestroy.Reset()
			defer mockGetLogicIDFromPhysicID.Reset()
			err := tool.DestroyVirtualDevice("Ascend310P-1c-100-0")
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

// TestGetChipAiCoreCount testGetChipAiCoreCount
func TestGetChipAiCoreCount(t *testing.T) {
	tool := AscendTools{name: api.Ascend310P, client: &kubeclient.ClientK8s{},
		dmgr: &devmanager.DeviceManagerMock{}}
	res := getVirtualDevInfo(aiCoreNum)
	mockLogicIDs := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
		"GetDeviceList", func(_ *devmanager.DeviceManagerMock) (int32, []int32, error) {
			return 1, []int32{0}, nil
		})
	mockVirtual := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
		"GetVirtualDeviceInfo", func(_ *devmanager.DeviceManagerMock, _ int32) (
			npuCommon.VirtualDevInfo, error) {
			return res, nil
		})
	defer mockVirtual.Reset()
	defer mockLogicIDs.Reset()
	convey.Convey("test GetChipAiCoreCount 1", t, func() {
		convey.Convey("GetChipAiCoreCount failed", func() {
			_, err := tool.GetChipAiCoreCount()
			convey.So(err, convey.ShouldNotBeNil)
		})
	})
	res = getVirtualDevInfo(aiCoreCount)
	convey.Convey("test GetChipAiCoreCount 2", t, func() {
		convey.Convey("GetChipAiCoreCount success", func() {
			_, err := tool.GetChipAiCoreCount()
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func getVirtualDevInfo(aic float32) npuCommon.VirtualDevInfo {
	return npuCommon.VirtualDevInfo{
		TotalResource: npuCommon.CgoSocTotalResource{
			Computing: npuCommon.CgoComputingResource{
				Aic: aic,
			},
		},
		VDevInfo: []npuCommon.CgoVDevQueryStru{
			{
				VDevID: vDevChipID,
			},
		},
	}
}

// TestAppendVGroupInfo testAppendVGroupInfo
func TestAppendVGroupInfo(t *testing.T) {
	tool := AscendTools{name: api.Ascend310P, client: &kubeclient.ClientK8s{},
		dmgr: &devmanager.DeviceManagerMock{}}
	res := getVirtualDevInfo(aiCoreCount)
	convey.Convey("test AppendVGroupInfo", t, func() {
		convey.Convey("AppendVGroupInfo success", func() {
			mockGetLogicIDFromPhysicID := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetLogicIDFromPhysicID", func(_ *devmanager.DeviceManagerMock, physicID int32) (int32, error) {
					return 0, nil
				})
			mockVirtual := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetVirtualDeviceInfo", func(_ *devmanager.DeviceManagerMock, _ int32) (
					npuCommon.VirtualDevInfo, error) {
					return res, nil
				})
			defer mockVirtual.Reset()
			defer mockGetLogicIDFromPhysicID.Reset()
			allocateDevice := []string{
				"Ascend310P-1c-100-0",
			}
			tool.AppendVGroupInfo(allocateDevice)
			convey.So(len(allocateDevice), convey.ShouldEqual, 1)
		})
	})
}

// TestCheckDeviceTypeLabel testCheckDeviceTypeLabel
func TestCheckDeviceTypeLabel(t *testing.T) {
	tool := AscendTools{name: api.Ascend310P, client: &kubeclient.ClientK8s{},
		dmgr: &devmanager.DeviceManagerMock{}}
	node := getMockNode()
	convey.Convey("test CheckDeviceTypeLabel", t, func() {
		convey.Convey("CheckDeviceTypeLabel get node failed", func() {
			mockNode := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)), "GetNode",
				func(_ *kubeclient.ClientK8s) (*v1.Node, error) {
					return nil, fmt.Errorf("failed to get node")
				})
			defer mockNode.Reset()
			err := tool.CheckDeviceTypeLabel()
			convey.So(err, convey.ShouldNotBeNil)
		})
		convey.Convey("CheckDeviceTypeLabel success", func() {
			mockNode := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)), "GetNode",
				func(_ *kubeclient.ClientK8s) (*v1.Node, error) {
					return node, nil
				})
			defer mockNode.Reset()
			delete(node.Labels, label.NPUServerTypeLabel)
			err := tool.CheckDeviceTypeLabel()
			convey.So(err, convey.ShouldNotBeNil)
			common.ParamOption.AiCoreCount = aiCoreCount
			node.Labels[label.NPUServerTypeLabel] = api.Ascend310PMinuxPrefix + "8"
			err = tool.CheckDeviceTypeLabel()
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func getMockNode() *v1.Node {
	labels := make(map[string]string, 1)
	labels[label.NPUServerTypeLabel] = "Ascend310P-8"
	return &v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Labels: labels,
		},
	}
}

// TestAssemble310PMixedPhyDevices test assemble310PMixedPhyDevices
func TestAssemble310PMixedPhyDevices(t *testing.T) {
	convey.Convey("test assembleVirtualDevices", t, func() {
		tool := AscendTools{name: api.Ascend310P, client: &kubeclient.ClientK8s{},
			dmgr: &devmanager.DeviceManagerMock{}}
		var device []common.NpuDevice
		var deivceType []string
		davinCiDev := common.DavinCiDev{
			PhyID:   phyIDNum,
			LogicID: logicIDNum,
		}
		mockProductType := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
			"GetProductType",
			func(_ *devmanager.DeviceManagerMock, logicID int32) (string, error) {
				return atlas300VPro, nil
			})
		defer mockProductType.Reset()
		productTypeMap := common.Get310PProductType()
		tool.assemble310PMixedPhyDevices(davinCiDev, &device, &deivceType)
		testRes := common.NpuDevice{
			DevType:       productTypeMap[atlas300VPro],
			DeviceName:    fmt.Sprintf("%s-%d", productTypeMap[atlas300VPro], phyIDNum),
			Health:        v1beta1.Healthy,
			NetworkHealth: v1beta1.Healthy,
			LogicID:       logicIDNum,
			PhyID:         phyIDNum,
		}
		convey.So(device, convey.ShouldContain, testRes)
	})
}

// TestIfCardsInResetting test if card in reset
func TestIfCardsInResetting(t *testing.T) {
	convey.Convey("test if card in reset func", t, func() {
		tool := NewHwAscend910Manager()
		tool.SetCardsInResetting(common.FirstDevice, true)
		convey.So(tool.GetIfCardsInResetting(common.FirstDevice), convey.ShouldEqual, true)
		convey.So(tool.GetIfCardsInResetting(logicIDNum), convey.ShouldBeFalse)
		tool.SetCardsInResetting(common.FirstDevice, false)
		convey.So(tool.GetIfCardsInResetting(common.FirstDevice), convey.ShouldBeFalse)
	})
}

// TestGetResetFailedTimes test get reset failed times
func TestGetResetFailedTimes(t *testing.T) {
	convey.Convey("test set reset failed times", t, func() {
		tool := NewHwAscend910Manager()
		tool.SetResetFailedTimes(common.FirstDevice, FaultOnce)
		convey.So(tool.GetResetFailedTimes(common.FirstDevice), convey.ShouldEqual, FaultOnce)
		convey.So(tool.GetResetFailedTimes(logicIDNum), convey.ShouldEqual, NoneFault)
	})
}

func TestRemoveDuplicateErr(t *testing.T) {
	convey.Convey("test remove duplicate errors", t, func() {
		code98008 := int64(0x80C98008)
		codeB8008 := int64(0x80CB8008)
		code98002 := int64(0x80C98002)
		code98003 := int64(0x80C98003)
		code98009 := int64(0x80C98009)
		codeB8002 := int64(0x80CB8002)
		codeB8009 := int64(0x80CB8009)
		oldErrors := []int64{code98008, code98002, code98003, code98009, codeB8002, codeB8008, codeB8009}
		tool := NewHwAscend910Manager()
		newErrors := tool.removeDuplicateErr(oldErrors)
		convey.So(len(oldErrors), convey.ShouldEqual, len(newErrors))
		baseErrors := []int64{code98008, codeB8008}
		oldErrors = []int64{code98008, code98008, code98008, code98008, code98008, code98008, codeB8008, codeB8008}
		newErrors = tool.removeDuplicateErr(oldErrors)
		convey.So(len(baseErrors), convey.ShouldEqual, len(newErrors))
	})
}

// TestNpuIsUsedNow for test npuIsUsedNow
func TestNpuIsUsedNow(t *testing.T) {
	convey.Convey("test npuIsUsedNow", t, func() {
		tool := mockAscendTools()
		annotationTag := fmt.Sprintf("%s%s", api.ResourceNamePrefix, api.Ascend910)
		pods := []v1.Pod{
			{ObjectMeta: metav1.ObjectMeta{Name: "mock pod1", Annotations: map[string]string{annotationTag: ""}}},
			{ObjectMeta: metav1.ObjectMeta{Name: "mock pod2", Annotations: map[string]string{annotationTag: "device1,device2"}}},
		}
		mockMethod := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)), "GetActivePodListCache",
			func(_ *kubeclient.ClientK8s) []v1.Pod { return pods })
		defer mockMethod.Reset()
		convey.Convey("01-device exist, should return true", func() {
			convey.So(tool.npuIsUsedNow("device1"), convey.ShouldBeTrue)
		})
		convey.Convey("02-device not exist, should return false", func() {
			convey.So(tool.npuIsUsedNow("device3"), convey.ShouldBeFalse)
		})
	})
}

// TestGetRealUsedDevices for test getRealUsedDevices
func TestGetRealUsedDevices(t *testing.T) {
	convey.Convey("test getRealUsedDevices", t, func() {
		tool := mockAscendTools()
		annotationTag := api.PodAnnotationAscendReal
		pods := []v1.Pod{
			{ObjectMeta: metav1.ObjectMeta{Name: "mock pod1", Annotations: map[string]string{"test tag": "device3"}}},
			{ObjectMeta: metav1.ObjectMeta{Name: "mock pod2", Annotations: map[string]string{annotationTag: "device1,device2"}}},
		}
		mockMethod := gomonkey.ApplyMethod(reflect.TypeOf(new(kubeclient.ClientK8s)), "GetActivePodListCache",
			func(_ *kubeclient.ClientK8s) []v1.Pod { return pods })
		defer mockMethod.Reset()
		podUsedDev := tool.getRealUsedDevices()
		// 01-annotationTag has target device, should contain target device
		convey.So(podUsedDev.Has("device1"), convey.ShouldBeTrue)
		// 02-annotationTag has not target device, should not contain target device
		convey.So(podUsedDev.Has("device3"), convey.ShouldBeFalse)
	})
}

func TestGetDevStatesDevSet(t *testing.T) {
	convey.Convey("test getDevStatesDevSet", t, func() {
		tool := mockAscendTools()
		mockGetRealUsedDevices := gomonkey.ApplyPrivateMethod(reflect.TypeOf(&tool), "getRealUsedDevices",
			func(_ *AscendTools) sets.String { return sets.String{} })
		mockGroupDevsByStatus := gomonkey.ApplyPrivateMethod(reflect.TypeOf(&tool), "groupDevsByStatus",
			func(_ *AscendTools, subClassDevices []*common.NpuDevice, runMode string) common.DevStatusSet {
				return common.DevStatusSet{HealthDevices: sets.String{"Ascend910-0": sets.Empty{}}}
			})
		mockGetPodsUsedNpu := mockGetPodsUsedNpuByCommon()
		defer func() {
			mockGetRealUsedDevices.Reset()
			mockGroupDevsByStatus.Reset()
			mockGetPodsUsedNpu.Reset()
		}()
		mockClassifyDevs := map[string][]*common.NpuDevice{api.Ascend910: {{Health: v1beta1.Healthy}}}
		common.ParamOption.PresetVDevice = true
		res := tool.getDevStatesDevSet(mockClassifyDevs, 0)
		convey.So(len(res.FreeHealthyDevice), convey.ShouldEqual, 1)
		convey.So(len(res.UnHealthyDevice), convey.ShouldEqual, 0)
		convey.So(len(res.NetUnHealthyDevice), convey.ShouldEqual, 0)
		convey.So(len(res.RecoveringDevices), convey.ShouldEqual, 0)
		convey.So(len(res.DeviceFault), convey.ShouldEqual, 0)
	})
}

func TestGetServerIndex(t *testing.T) {
	convey.Convey("test GetServerIndex", t, func() {
		tool := mockAscendTools()
		convey.Convey("default serverIndex should be 0", func() {
			convey.So(tool.GetServerIndex(), convey.ShouldEqual, int32(0))
		})
		convey.Convey("should return the value set by SetServerIndex", func() {
			tool.SetServerIndex(3)
			convey.So(tool.GetServerIndex(), convey.ShouldEqual, int32(3))
		})
	})
}

func mockAscendTools() AscendTools {
	return AscendTools{name: api.Ascend910, client: &kubeclient.ClientK8s{}, dmgr: &devmanager.DeviceManagerMock{}}
}

type faultCodeDeviceManagerMock struct {
	devmanager.DeviceManagerMock
	getDeviceAllErrorCode func(int32) (int32, []int64, error)
}

func (d *faultCodeDeviceManagerMock) GetDeviceAllErrorCode(logicID int32) (int32, []int64, error) {
	if d.getDeviceAllErrorCode != nil {
		return d.getDeviceAllErrorCode(logicID)
	}
	return d.DeviceManagerMock.GetDeviceAllErrorCode(logicID)
}

// A device has both network fault and card fault, `getDeviceFaults` should return two `DeviceFault`
func TestAscendToolsGetDeviceFaults(t *testing.T) {
	t.Run("getDeviceFaults", func(t *testing.T) {
		tool := &AscendTools{}
		base16 := 16
		var faultTime1 int64 = 100000
		var faultTime2 int64 = 110000
		var faultTime3 int64 = 120000
		device := &common.NpuDevice{
			FaultCodes:             []int64{int64(0x80C98008), int64(0x80CB8008)},
			AlarmRaisedTime:        100000,
			NetworkFaultCodes:      []int64{int64(common.LinkDownFaultCode)},
			NetworkAlarmRaisedTime: 110000,
			FaultTimeMap: map[int64]int64{
				int64(0x80C98008):               faultTime1,
				int64(0x80CB8008):               faultTime2,
				int64(common.LinkDownFaultCode): faultTime3,
			},
			DeviceName: "Ascend910-0",
		}
		got := tool.getDeviceFaults(device)
		want := []common.DeviceFault{{
			FaultType:            common.CardNetworkUnhealthy,
			NPUName:              "Ascend910-0",
			LargeModelFaultLevel: common.GetNetworkFaultType(device.NetworkFaultCodes, device.LogicID),
			FaultLevel:           common.GetNetworkFaultType(device.NetworkFaultCodes, device.LogicID),
			FaultHandling:        common.GetNetworkFaultType(device.NetworkFaultCodes, device.LogicID),
			FaultCode:            strings.ToUpper(common.Int64Tool.ToHexString(device.NetworkFaultCodes)),
			FaultTimeAndLevelMap: map[string]common.FaultTimeAndLevel{
				strings.ToUpper(strconv.FormatInt(common.LinkDownFaultCode, base16)): {faultTime3,
					common.GetNetworkFaultType(device.NetworkFaultCodes, device.LogicID)},
			},
		}, {
			FaultType:            common.CardUnhealthy,
			NPUName:              "Ascend910-0",
			LargeModelFaultLevel: common.GetFaultType(device.FaultCodes, device.LogicID),
			FaultLevel:           common.GetFaultType(device.FaultCodes, device.LogicID),
			FaultHandling:        common.GetFaultType(device.FaultCodes, device.LogicID),
			FaultCode:            strings.ToUpper(common.Int64Tool.ToHexString(device.FaultCodes)),
			FaultTimeAndLevelMap: map[string]common.FaultTimeAndLevel{
				strings.ToUpper(strconv.FormatInt(int64(0x80C98008), base16)): {faultTime1,
					common.GetFaultType([]int64{0x80C98008}, device.LogicID),
				},
				strings.ToUpper(strconv.FormatInt(int64(0x80CB8008), base16)): {faultTime2,
					common.GetFaultType([]int64{0x80CB8008}, device.LogicID)},
			},
		},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("getDeviceFaults() = %v, want %v", got, want)
		}
	})
}

// initTestObjects initializes test objects
func initTestObjects() (*AscendTools, *common.NpuDevice) {
	tool := &AscendTools{
		dmgr: &devmanager.DeviceManager{},
	}
	device := &common.NpuDevice{
		LogicID:           0,
		DeviceID:          0,
		NetworkHealth:     v1beta1.Healthy,
		NetworkFaultCodes: []int64{},
	}
	return tool, device
}

func resetNetWorkLimiter() {
	parameterPlaneLimiterMap = make(map[int32]*rate.Limiter, common.GeneralMapSize)
	parameterPlaneStatusCache = make(map[int32]networkPlaneStatus, common.GeneralMapSize)
	parameterPlaneRecoverProbeBackoff = make(map[int32]*recoverBackoff, common.GeneralMapSize)
	parameterPlaneDownQueryBackoff = make(map[int32]*recoverBackoff, common.GeneralMapSize)
}

// testGetDeviceFaultFailed returns closure for get device fault failed scenario
func testGetDeviceFaultFailed(tool *AscendTools, device *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return -1, nil, errors.New("get device fault failed")
			})
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
	}
}

// testNetworkFaultCodesNotEmpty returns closure for network fault codes not empty scenario
func testNetworkFaultCodesNotEmpty(tool *AscendTools, device *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		mockFaultCode := int64(0x81078603)
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return 1, []int64{mockFaultCode}, nil
			})
		oldNetworkFaultCodes := common.NetworkFaultCodes
		common.NetworkFaultCodes = sets.NewInt64()
		common.NetworkFaultCodes.Insert(mockFaultCode)
		defer func() { common.NetworkFaultCodes = oldNetworkFaultCodes }()
		saveCalled := false
		patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {
			saveCalled = true
		})
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
		convey.So(saveCalled, convey.ShouldBeTrue)
	}
}

// testNetworkFaultCodesEmptyLinkStatusFailed returns closure for link status failed scenario
func testNetworkFaultCodesEmptyLinkStatusFailed(tool *AscendTools, device *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
				return networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus,
					downPortsNum: npuCommon.PortNoDownCount}
			})
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
	}
}

// testNetworkFaultCodesEmptyHealthyLinkDown returns closure for healthy but link down scenario
func testNetworkFaultCodesEmptyHealthyLinkDown(tool *AscendTools, device *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
				return networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus,
					downPortsNum: npuCommon.RoceParameterPlanePortAllDownCount}
			})
		saveCalled := false
		patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {
			saveCalled = true
		})
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
		convey.So(saveCalled, convey.ShouldBeTrue)
	}
}

// testNetworkFaultCodesEmptyHealthMatchLink returns closure for health status matches link status scenario
func testNetworkFaultCodesEmptyHealthMatchLink(tool *AscendTools, device *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
				return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
					downPortsNum: npuCommon.PortNoDownCount}
			})
		saveCalled := false
		patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {
			saveCalled = true
		})
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
		convey.So(saveCalled, convey.ShouldBeFalse)
	}
}

// TestGenerateNetworkFaultEventsBasedOnFaultCacheChange main test function
func TestGenerateNetworkFaultEventsBasedOnFaultCacheChange(t *testing.T) {
	convey.Convey("test generateNetworkFaultEventsBasedOnFaultCacheChange", t, func() {
		tool, device := initTestObjects()

		// Call sub-scenarios by passing closure to Convey
		convey.Convey("get device fault failed",
			testGetDeviceFaultFailed(tool, device))
		convey.Convey("network fault codes is not empty",
			testNetworkFaultCodesNotEmpty(tool, device))
		convey.Convey("network fault codes is empty, get link status failed",
			testNetworkFaultCodesEmptyLinkStatusFailed(tool, device))
		convey.Convey("network fault codes is empty, device healthy but link down",
			testNetworkFaultCodesEmptyHealthyLinkDown(tool, device))
		convey.Convey("network fault codes is empty, device health status matches link status",
			testNetworkFaultCodesEmptyHealthMatchLink(tool, device))
		convey.Convey("network limiter initialization",
			testNetworkLimiterInitialization(tool, device))
		convey.Convey("network limiter rate limiting",
			testNetworkLimiterRateLimiting(tool, device))
		convey.Convey("network limiter multiple devices",
			testNetworkLimiterMultipleDevices(tool,
				&common.NpuDevice{LogicID: 0, DeviceID: 3,
					NetworkHealth: v1beta1.Healthy, NetworkFaultCodes: []int64{}},
				&common.NpuDevice{LogicID: 1, DeviceID: 4,
					NetworkHealth: v1beta1.Healthy, NetworkFaultCodes: []int64{}}))
	})
}

// testNetworkLimiterInitialization tests network limiter initialization
func testNetworkLimiterInitialization(tool *AscendTools, device *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
				return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
					downPortsNum: npuCommon.PortNoDownCount}
			})
		patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {})

		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
	}
}

// testNetworkLimiterRateLimiting tests network limiter rate limiting functionality
func testNetworkLimiterRateLimiting(tool *AscendTools, device *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
				return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
					downPortsNum: npuCommon.PortNoDownCount}
			})
		patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {})

		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
	}
}

// testNetworkLimiterMultipleDevices tests network limiter with multiple devices
func testNetworkLimiterMultipleDevices(tool *AscendTools, device1, device2 *common.NpuDevice) func() {
	return func() {
		defer resetNetWorkLimiter()
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceAllErrorCode",
			func(_ *devmanager.DeviceManager, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		patches.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
			"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
				return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
					downPortsNum: npuCommon.PortNoDownCount}
			})
		patches.ApplyFunc(common.DoSaveDevFaultInfo, func(_ npuCommon.DevFaultInfo, _ bool) {})

		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device1)
		tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device2)
	}
}

// TestCompareDeviceList for test compareDeviceList
func TestCompareDeviceList(t *testing.T) {
	convey.Convey("test compareDeviceList", t, func() {
		convey.Convey("01-deviceList and newDeviceList are both nil, should return true", func() {
			res := compareDeviceList(nil, nil)
			convey.So(res, convey.ShouldBeTrue)
		})
		convey.Convey("02-deviceList is nil and newDeviceList is not nil, should return false", func() {
			res := compareDeviceList(nil, map[string]string{})
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("03-deviceList and newDeviceList length are different, should return false", func() {
			deviceList := map[string]string{"key1": "value1"}
			newDeviceList := map[string]string{"key1": "value1", "key2": "value2"}
			res := compareDeviceList(deviceList, newDeviceList)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("04-deviceList and newDeviceList only key are different, should return false", func() {
			deviceList := map[string]string{"key1": "value"}
			newDeviceList := map[string]string{"key2": "value"}
			res := compareDeviceList(deviceList, newDeviceList)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("05-deviceList and newDeviceList only value are different, should return false", func() {
			deviceList := map[string]string{"key": "value1"}
			newDeviceList := map[string]string{"key": "value2"}
			res := compareDeviceList(deviceList, newDeviceList)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("06-deviceList and newDeviceList only fault_time are different, should return true", func() {
			deviceList := map[string]string{`key`: `key:value,"fault_time":11111,key:value`}
			newDeviceList := map[string]string{`key`: `key:value,"fault_time":22222,key:value`}
			res := compareDeviceList(deviceList, newDeviceList)
			convey.So(res, convey.ShouldBeTrue)
		})
		convey.Convey("07-deviceList and newDeviceList are same, should return true", func() {
			deviceList := map[string]string{"key": "value"}
			newDeviceList := map[string]string{"key": "value"}
			res := compareDeviceList(deviceList, newDeviceList)
			convey.So(res, convey.ShouldBeTrue)
		})
	})
}

func TestGetUsedDevices(t *testing.T) {
	tool := &AscendTools{}
	tests := []struct {
		name           string
		input          []*common.NpuDevice
		expectedOutput sets.String
	}{
		{
			name:           "01-nil input, should return empty sets.String",
			input:          nil,
			expectedOutput: sets.NewString(),
		},
		{
			name: "02-no devices used, should return empty sets.String",
			input: []*common.NpuDevice{
				{DeviceName: "device0", PodUsed: false},
				{DeviceName: "device1", PodUsed: false},
			},
			expectedOutput: sets.NewString(),
		},
		{
			name: "03-some devices used, , should return used devices",
			input: []*common.NpuDevice{
				{DeviceName: "device0", PodUsed: true},
				{DeviceName: "device1", PodUsed: false},
				{DeviceName: "device2", PodUsed: true},
			},
			expectedOutput: sets.NewString("device0", "device2"),
		},
	}

	convey.Convey("getUsedDevices tests", t, func() {
		for _, tt := range tests {
			convey.Convey(tt.name, func() {
				result := tool.getUsedDevices(tt.input)
				convey.So(result, convey.ShouldEqual, tt.expectedOutput)
			})
		}
	})
}

func TestGetCurDeviceFaultCode(t *testing.T) {
	convey.Convey("test getCurDeviceFaultCode", t, func() {
		const chipFaultCode int64 = 123456
		convey.Convey("when DCMI query fails, should return empty result", func() {
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
					return 0, nil, errors.New("get device fault code failed")
				},
			}}
			res := tool.getCurDeviceFaultCode(0)
			convey.So(res.Len(), convey.ShouldEqual, 0)
		})
		convey.Convey("when DCMI query succeeds, should return current fault code set", func() {
			var queriedLogicID int32
			tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
				getDeviceAllErrorCode: func(logicID int32) (int32, []int64, error) {
					queriedLogicID = logicID
					return 0, []int64{chipFaultCode}, nil
				},
			}}
			res := tool.getCurDeviceFaultCode(7)
			convey.So(queriedLogicID, convey.ShouldEqual, int32(7))
			convey.So(res, convey.ShouldResemble, sets.NewInt64(chipFaultCode))
		})
	})
}

func TestFlushFaultCodesWithInitForSingleDeviceQueryCurFaultCodesWhenRecover(t *testing.T) {
	convey.Convey("test flushFaultCodesWithInitForSingleDevice query cur fault codes when recover", t, func() {
		var callCount int32
		const chipFaultCode int64 = 123456
		var currentFaultCodes []int64
		tool := AscendTools{dmgr: &faultCodeDeviceManagerMock{
			getDeviceAllErrorCode: func(_ int32) (int32, []int64, error) {
				atomic.AddInt32(&callCount, 1)
				return 1, currentFaultCodes, nil
			},
		}}
		oldNetworkFaultCodes := common.NetworkFaultCodes
		common.NetworkFaultCodes = sets.NewInt64(common.LinkDownFaultCode)
		defer func() { common.NetworkFaultCodes = oldNetworkFaultCodes }()
		drainAllFaultInfoForTest()
		defer drainAllFaultInfoForTest()

		convey.Convey("when fault does not recover, should skip dcmi query", func() {
			atomic.StoreInt32(&callCount, 0)
			currentFaultCodes = nil
			device := &common.NpuDevice{LogicID: 0}
			devFaultInfoMap := map[int32][]npuCommon.DevFaultInfo{
				0: {
					{LogicID: 0, Assertion: npuCommon.FaultOccur, EventID: chipFaultCode},
				},
			}
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 0)
		})

		convey.Convey("when no fault info for device, should skip dcmi query", func() {
			atomic.StoreInt32(&callCount, 0)
			currentFaultCodes = nil
			device := &common.NpuDevice{LogicID: 0}
			devFaultInfoMap := map[int32][]npuCommon.DevFaultInfo{}
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 0)
		})

		convey.Convey("when only network fault recovers, should skip dcmi query", func() {
			atomic.StoreInt32(&callCount, 0)
			currentFaultCodes = nil
			device := &common.NpuDevice{LogicID: 0}
			devFaultInfoMap := map[int32][]npuCommon.DevFaultInfo{
				0: {
					{LogicID: 0, Assertion: npuCommon.FaultRecover, EventID: common.LinkDownFaultCode},
				},
			}
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 0)
		})

		convey.Convey("when chip fault recovers, should query dcmi once", func() {
			atomic.StoreInt32(&callCount, 0)
			currentFaultCodes = nil
			device := &common.NpuDevice{LogicID: 0}
			devFaultInfoMap := map[int32][]npuCommon.DevFaultInfo{
				0: {
					{LogicID: 0, Assertion: npuCommon.FaultRecover, EventID: chipFaultCode},
				},
			}
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 1)
		})

		convey.Convey("when network and chip fault both recover, should query dcmi once", func() {
			atomic.StoreInt32(&callCount, 0)
			currentFaultCodes = nil
			device := &common.NpuDevice{LogicID: 0}
			devFaultInfoMap := map[int32][]npuCommon.DevFaultInfo{
				0: {
					{LogicID: 0, Assertion: npuCommon.FaultRecover, EventID: common.LinkDownFaultCode},
					{LogicID: 0, Assertion: npuCommon.FaultRecover, EventID: chipFaultCode},
				},
			}
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 1)
		})

		convey.Convey("when multiple chip faults recover, should query dcmi once", func() {
			atomic.StoreInt32(&callCount, 0)
			currentFaultCodes = nil
			device := &common.NpuDevice{LogicID: 0}
			devFaultInfoMap := map[int32][]npuCommon.DevFaultInfo{
				0: {
					{LogicID: 0, Assertion: npuCommon.FaultRecover, EventID: chipFaultCode},
					{LogicID: 0, Assertion: npuCommon.FaultRecover, EventID: chipFaultCode + 1},
				},
			}
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 1)
		})

		convey.Convey("when DCMI still reports recovered code, should retain device fault code", func() {
			atomic.StoreInt32(&callCount, 0)
			currentFaultCodes = []int64{chipFaultCode}
			device := &common.NpuDevice{LogicID: 0, FaultCodes: []int64{chipFaultCode}}
			devFaultInfoMap := map[int32][]npuCommon.DevFaultInfo{
				0: {
					{LogicID: 0, ModuleID: 1, Assertion: npuCommon.FaultRecover, EventID: chipFaultCode},
					{LogicID: 0, ModuleID: 2, Assertion: npuCommon.FaultRecover, EventID: chipFaultCode},
				},
			}
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			convey.So(atomic.LoadInt32(&callCount), convey.ShouldEqual, 1)
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{chipFaultCode})
		})
	})
}

func drainAllFaultInfoForTest() {
	for {
		select {
		case <-allFaultInfo:
		default:
			return
		}
	}
}

func TestGetNodeDeviceInfoCache(t *testing.T) {
	convey.Convey("test getNodeDeviceInfoCache", t, func() {
		tool := mockAscendTools()
		var superPodID int32 = 1
		var serverIndex int32 = 1
		var rackID int32 = 1
		tool.SetSuperPodID(superPodID)
		tool.SetServerIndex(serverIndex)
		tool.SetRackID(rackID)
		convey.Convey("case 1: not A5 get node device info cache not have rack id", func() {
			mockRealCardType := common.ParamOption.RealCardType
			common.ParamOption.RealCardType = api.Ascend910
			defer func() {
				common.ParamOption.RealCardType = mockRealCardType
			}()
			cache := tool.getNodeDeviceInfoCache(make(map[string]string))
			convey.So(cache.SuperPodID, convey.ShouldEqual, superPodID)
			convey.So(cache.ServerIndex, convey.ShouldEqual, serverIndex)
			convey.So(cache.RackID, convey.ShouldBeNil)
		})
		convey.Convey("case 3: A5 Server type get node device info cache not have rack id", func() {
			mockRealCardType := common.ParamOption.RealCardType
			common.ParamOption.RealCardType = api.Ascend910A5
			tool.SetSuperPodType(common.ProductTypeServer)
			defer func() {
				common.ParamOption.RealCardType = mockRealCardType
			}()
			cache := tool.getNodeDeviceInfoCache(make(map[string]string))
			convey.So(cache.SuperPodID, convey.ShouldEqual, superPodID)
			convey.So(cache.ServerIndex, convey.ShouldEqual, serverIndex)
			convey.So(cache.RackID, convey.ShouldBeNil)
		})
		convey.Convey("case 4: A5 Card type get node device info cache not have rack id", func() {
			mockRealCardType := common.ParamOption.RealCardType
			common.ParamOption.RealCardType = api.Ascend910A5
			tool.SetSuperPodType(common.ProductType1PCard)
			defer func() {
				common.ParamOption.RealCardType = mockRealCardType
			}()
			cache := tool.getNodeDeviceInfoCache(make(map[string]string))
			convey.So(cache.SuperPodID, convey.ShouldEqual, superPodID)
			convey.So(cache.ServerIndex, convey.ShouldEqual, serverIndex)
			convey.So(cache.RackID, convey.ShouldBeNil)
		})
	})
}

type filterSoftShareDevicesTestCase struct {
	name            string
	mockSupportSoft bool
	npuChipMemory   int
	kltUsedDevices  sets.String
	classifyDev     []*common.NpuDevice
	expected        sets.String
}

func TestFilterSoftShareDevices(t *testing.T) {
	tests := []filterSoftShareDevicesTestCase{
		{
			name:            "Not supporting soft shared devices, directly return the original set",
			mockSupportSoft: false,
			npuChipMemory:   common.MBPerGB,
			kltUsedDevices:  sets.NewString("npu0", "npu1"),
			classifyDev:     []*common.NpuDevice{},
			expected:        sets.NewString("npu0", "npu1"),
		},
		{
			name:            "Supporting soft shared devices but memory is 0, directly return the original set",
			mockSupportSoft: true,
			npuChipMemory:   0,
			kltUsedDevices:  sets.NewString("npu2"),
			classifyDev:     []*common.NpuDevice{},
			expected:        sets.NewString("npu2"),
		},
		{
			name:            "sufficient device resources filter available devices",
			mockSupportSoft: true,
			npuChipMemory:   numTwo * common.MBPerGB,
			kltUsedDevices:  sets.NewString("npu0", "npu1", "npu2"),
			classifyDev: []*common.NpuDevice{
				{
					DeviceName:      "npu0",
					UsedAicoreQuota: numFifty,
					UsedHbmQuota:    common.MBPerGB,
				},
				{
					DeviceName:      "npu1",
					UsedAicoreQuota: numOneHundred,
					UsedHbmQuota:    numTwo * common.MBPerGB,
				},
			},
			expected: sets.NewString("npu1", "npu2"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patch := gomonkey.ApplyFuncReturn(common.IsSupportSoftShareDevice, tt.mockSupportSoft)
			defer patch.Reset()
			tool := &AscendTools{}
			result := tool.filterSoftShareDevices(tt.kltUsedDevices, tt.classifyDev, tt.npuChipMemory)
			assert.True(t, tt.expected.Equal(result), "expected %v, got %v",
				tt.expected.List(), result.List())
		})
	}
}

// TestQueryNetworkStatusWithoutRoCEDev tests the network error code in device without RoCE
func TestQueryNetworkStatusWithoutRoCEDev(t *testing.T) {
	convey.Convey("Test queryParameterPlaneStatusWithoutFaultCode function", t, func() {
		// Test case 1: faultCodes is not empty
		convey.Convey("When faultCodes is not empty, should return directly", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{}}
			faultCodes := []int64{123, 456}
			device := &common.NpuDevice{DeviceID: 0}
			result := tool.queryParameterPlaneStatusWithoutFaultCode(faultCodes, device)
			convey.So(result, convey.ShouldResemble, faultCodes)
		})

		// Test case 2: AscendTools.WithoutParameterPlane() returns true
		convey.Convey("When WithoutParameterPlane returns true, should return directly", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{}}
			faultCodes := []int64{}
			device := &common.NpuDevice{DeviceID: 0}
			patch := gomonkey.ApplyMethod(reflect.TypeOf(new(AscendTools)), "WithoutParameterPlane",
				func(_ *AscendTools) bool { return true })
			defer patch.Reset()
			result := tool.queryParameterPlaneStatusWithoutFaultCode(faultCodes, device)
			convey.So(result, convey.ShouldBeEmpty)
		})

		// Test case 3: WithoutParameterPlane returns false and link status is normal
		convey.Convey("When WithoutParameterPlane false and link status normal", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{}}
			faultCodes := []int64{}
			device := &common.NpuDevice{DeviceID: 0, PhyID: 0}
			patchWithoutRoCE := gomonkey.ApplyMethod(reflect.TypeOf(new(AscendTools)), "WithoutParameterPlane",
				func(_ *AscendTools) bool { return false })
			defer patchWithoutRoCE.Reset()
			patchGetNetworkStatus := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
					return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
						downPortsNum: npuCommon.RoceParameterPlanePortAllDownCount}
				})
			defer patchGetNetworkStatus.Reset()
			result := tool.queryParameterPlaneStatusWithoutFaultCode(faultCodes, device)
			convey.So(result, convey.ShouldBeEmpty)
		})

		// Test case 4: WithoutParameterPlane returns false and link status is abnormal
		convey.Convey("When WithoutParameterPlane false and link status abnormal", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{}}
			faultCodes := []int64{}
			device := &common.NpuDevice{DeviceID: 0, PhyID: 0}
			patchWithoutRoCE := gomonkey.ApplyMethod(reflect.TypeOf(new(AscendTools)), "WithoutParameterPlane",
				func(_ *AscendTools) bool { return false })
			defer patchWithoutRoCE.Reset()
			patchGetNetworkStatus := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
					return networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus,
						downPortsNum: npuCommon.PortNoDownCount}
				})
			defer patchGetNetworkStatus.Reset()
			result := tool.queryParameterPlaneStatusWithoutFaultCode(faultCodes, device)
			convey.So(result, convey.ShouldNotContain, common.LinkDownFaultCode)
		})

		// Test case 5: Ascend910A5 device with all ports up should return no fault code
		convey.Convey("When Ascend910A5 device and all ports up", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
			faultCodes := []int64{}
			device := &common.NpuDevice{DeviceID: 0, PhyID: 0}
			patchWithoutRoCE := gomonkey.ApplyMethod(reflect.TypeOf(new(AscendTools)), "WithoutParameterPlane",
				func(_ *AscendTools) bool { return false })
			defer patchWithoutRoCE.Reset()
			patchGetNetworkStatus := gomonkey.ApplyPrivateMethod(reflect.TypeOf(new(AscendTools)),
				"getParameterPlaneStatusCache", func(_ *AscendTools, _ int32) networkPlaneStatus {
					return networkPlaneStatus{status: npuCommon.NPUNetworkLinkUpStatus,
						downPortsNum: npuCommon.UBOEParameterPlanePortAllDownCount}
				})
			defer patchGetNetworkStatus.Reset()
			result := tool.queryParameterPlaneStatusWithoutFaultCode(faultCodes, device)
			convey.So(result, convey.ShouldBeEmpty)
		})
	})
}

// TestWithoutParameterPlane for test WithoutParameterPlane
func TestWithoutParameterPlane(t *testing.T) {
	convey.Convey("test WithoutParameterPlane", t, func() {
		convey.Convey("01-Ascend310 without parameter plane, should return true", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend310}}
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeTrue)
		})
		convey.Convey("02-Ascend310P without parameter plane, should return true", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend310P}}
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeTrue)
		})
		convey.Convey("03-Ascend310B without parameter plane, should return true", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend310B}}
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeTrue)
		})
		convey.Convey("04-Ascend910A5 without UBOE device, should return true", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeTrue)
		})
		convey.Convey("05-Ascend910A5 with UBOE device, should return false", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
			patch := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)), "GetMainBoardId",
				func(_ *devmanager.DeviceManagerMock) uint32 { return api.Atlas850MainBoardID })
			defer patch.Reset()
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeFalse)
		})
		convey.Convey("06-Ascend910 with parameter plane, should return false", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910}}
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeFalse)
		})
		convey.Convey("07-A960 in UBOE networking reports the parameter plane through the UBOE ports", func() {
			defer func() { common.ParamOption = common.Option{} }()
			common.ParamOption.SuperPodInterconType = 2
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeFalse)
		})
		convey.Convey("08-A960 in any other networking has no parameter plane to query", func() {
			defer func() { common.ParamOption = common.Option{} }()
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
			common.ParamOption.SuperPodInterconType = 4
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeTrue)
			common.ParamOption.SuperPodInterconType = 0
			convey.So(tool.WithoutParameterPlane(), convey.ShouldBeTrue)
		})
	})
}

func TestUpdateNodeDeviceInfoRateLimit(t *testing.T) {
	convey.Convey("test UpdateNodeDeviceInfo cm report rate limit", t, func() {
		tool := &AscendTools{
			name:   api.Ascend910,
			client: &kubeclient.ClientK8s{},
			dmgr:   &devmanager.DeviceManagerMock{},
		}

		var writeCmCalled bool
		var updateFuncCalled bool
		var condSucceeded bool

		patches := gomonkey.NewPatches().
			ApplyPrivateMethod(tool, "checkAndInitNodeDeviceInfo", func(_ *AscendTools) {}).
			ApplyMethod(reflect.TypeOf(&kubeclient.ClientK8s{}), "GetDeviceInfoCMCache",
				func(_ *kubeclient.ClientK8s) *common.NodeDeviceInfoCache {
					return &common.NodeDeviceInfoCache{
						DeviceInfo: common.NodeDeviceInfo{
							DeviceList: map[string]string{"Ascend910-0": `{"health":"healthy"}`},
							UpdateTime: time.Now().Unix(),
						},
					}
				}).
			ApplyPrivateMethod(tool, "handleManuallySeparateNPUFaultInfo",
				func(_ *AscendTools) (string, []common.LogicId) { return "", nil }).
			ApplyPrivateMethod(tool, "delVirDevInfo", func(_ *AscendTools, _ map[string]string) {}).
			ApplyFuncReturn(common.GetSwitchFaultInfo, common.SwitchFaultInfo{}).
			ApplyFuncReturn(common.GetSyncMapLen, 0).
			ApplyFuncReturn(common.CopyUpgradeFaultCache, common.UpgradeFaultReasonMap[common.LogicId]{}).
			ApplyPrivateMethod(tool, "writeDeviceInfoCm",
				func(_ *AscendTools, _ string, _ map[string]string,
					_ common.UpgradeFaultReasonMap[common.LogicId], _ common.SwitchFaultInfo) (bool, error) {
					writeCmCalled = true
					return true, nil
				}).
			ApplyFunc(wait.PollImmediate,
				func(_, _ time.Duration, condition wait.ConditionFunc) error {
					ok, _ := condition()
					condSucceeded = ok
					return nil
				})
		defer patches.Reset()

		noopUpdateBase := func(deviceList, newDeviceList map[string]string, _ common.DevStatusSet) error {
			return nil
		}
		changeUpdateBase := func(deviceList, newDeviceList map[string]string, _ common.DevStatusSet) error {
			newDeviceList["Ascend910-1"] = `{"health":"healthy"}`
			return nil
		}
		noopUpdate := func(a, b map[string]string, c common.DevStatusSet) error {
			updateFuncCalled = true
			return noopUpdateBase(a, b, c)
		}
		changeUpdate := func(a, b map[string]string, c common.DevStatusSet) error {
			updateFuncCalled = true
			return changeUpdateBase(a, b, c)
		}

		tests := []struct {
			name                 string
			timestamp            time.Time
			updateFunc           func(map[string]string, map[string]string, common.DevStatusSet) error
			wantWriteCm          bool
			wantCondSucceed      bool
			wantUpdateFuncCalled bool
		}{
			{
				name:                 "should return false to retry when rate limited within 1s",
				timestamp:            time.Now(),
				updateFunc:           changeUpdate,
				wantWriteCm:          false,
				wantCondSucceed:      false,
				wantUpdateFuncCalled: false,
			},
			{
				name:                 "should proceed when lastUpdateTimeStamp is zero",
				timestamp:            time.Time{},
				updateFunc:           noopUpdate,
				wantWriteCm:          true,
				wantCondSucceed:      true,
				wantUpdateFuncCalled: true,
			},
			{
				name:                 "should proceed when min interval has passed",
				timestamp:            time.Now().Add(-2 * time.Second),
				updateFunc:           changeUpdate,
				wantWriteCm:          true,
				wantCondSucceed:      true,
				wantUpdateFuncCalled: true,
			},
		}

		for _, tt := range tests {
			convey.Convey(tt.name, func() {
				tool.lastUpdateTimeStamp = tt.timestamp
				writeCmCalled = false
				updateFuncCalled = false
				condSucceeded = false
				err := tool.UpdateNodeDeviceInfo(common.DevStatusSet{}, tt.updateFunc)
				convey.So(err, convey.ShouldBeNil)
				convey.So(writeCmCalled, convey.ShouldEqual, tt.wantWriteCm)
				convey.So(condSucceeded, convey.ShouldEqual, tt.wantCondSucceed)
				convey.So(updateFuncCalled, convey.ShouldEqual, tt.wantUpdateFuncCalled)
			})
		}
	})
}

func TestBuildLogicToPhyMap(t *testing.T) {
	convey.Convey("test buildLogicToPhyMap", t, func() {
		all := []common.NpuDevice{
			{LogicID: 0, PhyID: 10},
			{LogicID: 1, PhyID: 11},
			{LogicID: 2, PhyID: 12},
		}

		m := buildLogicToPhyMap(all)

		convey.So(m[0], convey.ShouldEqual, 10)
		convey.So(m[1], convey.ShouldEqual, 11)
		convey.So(m[2], convey.ShouldEqual, 12)
	})
}

func TestConvertLogicToPhyIDWithLog(t *testing.T) {
	convey.Convey("test convertLogicToPhyIDWithLog", t, func() {

		logic2phy := map[int]int{
			0: 10,
			1: 11,
		}

		convey.Convey("not A5, return logicID", func() {
			common.ParamOption.RealCardType = api.Ascend910B
			id, err := convertLogicToPhyIDWithLog(1, logic2phy)
			convey.So(err, convey.ShouldBeNil)
			convey.So(id, convey.ShouldEqual, 1)
		})

		convey.Convey("A5 and mapping exists", func() {
			common.ParamOption.RealCardType = api.Ascend910A5
			id, err := convertLogicToPhyIDWithLog(1, logic2phy)
			convey.So(err, convey.ShouldBeNil)
			convey.So(id, convey.ShouldEqual, 11)
		})

		convey.Convey("A5 but mapping missing", func() {
			common.ParamOption.RealCardType = api.Ascend910A5
			id, err := convertLogicToPhyIDWithLog(99, logic2phy)
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(id, convey.ShouldEqual, 99)
		})
	})
}

func TestGetDeviceListIP(t *testing.T) {
	tool := &AscendTools{name: api.Ascend910}

	convey.Convey("test getDeviceListIP", t, func() {
		common.ParamOption.RealCardType = api.Ascend910A5
		mockGetDeviceListID := gomonkey.ApplyFunc(
			common.GetDeviceListID,
			func(devices []string, opt string) (map[int]int, []int, error) {
				return nil, []int{0, 1}, nil
			})
		defer mockGetDeviceListID.Reset()

		mockGetDeviceIP := gomonkey.ApplyMethod(
			reflect.TypeOf(new(AscendTools)),
			"GetDeviceIP",
			func(_ *AscendTools, deviceType string, phyID int) (string, error) {
				if phyID == 10 {
					return "1.1.1.1", nil
				}
				if phyID == 11 {
					return "2.2.2.2", nil
				}
				return "", fmt.Errorf("unexpected phyID %d", phyID)
			})
		defer mockGetDeviceIP.Reset()

		allDevices := []common.NpuDevice{
			{LogicID: 0, PhyID: 10},
			{LogicID: 1, PhyID: 11},
		}

		devices := []string{"0", "1"}
		res, err := tool.getDeviceListIP(devices, api.Ascend910, allDevices)

		convey.So(err, convey.ShouldBeNil)
		convey.So(res[10], convey.ShouldEqual, "1.1.1.1")
		convey.So(res[11], convey.ShouldEqual, "2.2.2.2")
	})
}

func TestWithUBOEDevice(t *testing.T) {
	convey.Convey("test withUBOEDevice", t, func() {
		convey.Convey("return false when main board id is Atlas950MainBoardID", func() {
			patches := gomonkey.ApplyMethodReturn(&devmanager.DeviceManagerMock{},
				"GetMainBoardId", uint32(api.Atlas950MainBoardID))
			defer patches.Reset()
			tools := mockAscendTools()
			convey.So(tools.withUBOEDevice(), convey.ShouldBeFalse)
		})

		convey.Convey("return false when main board id is Atlas9501DMainBoardID", func() {
			patches := gomonkey.ApplyMethodReturn(&devmanager.DeviceManagerMock{},
				"GetMainBoardId", uint32(api.Atlas9501DMainBoardID))
			defer patches.Reset()
			tools := mockAscendTools()
			convey.So(tools.withUBOEDevice(), convey.ShouldBeFalse)
		})

		convey.Convey("return true when main board id is Atlas850MainBoardID", func() {
			patches := gomonkey.ApplyMethodReturn(&devmanager.DeviceManagerMock{},
				"GetMainBoardId", uint32(api.Atlas850MainBoardID))
			defer patches.Reset()
			tools := mockAscendTools()
			convey.So(tools.withUBOEDevice(), convey.ShouldBeTrue)
		})

		convey.Convey("return true when main board id is Atlas850MainBoardID2", func() {
			patches := gomonkey.ApplyMethodReturn(&devmanager.DeviceManagerMock{},
				"GetMainBoardId", uint32(api.Atlas850MainBoardID2))
			defer patches.Reset()
			tools := mockAscendTools()
			convey.So(tools.withUBOEDevice(), convey.ShouldBeTrue)
		})

		convey.Convey("return true when main board id is Atlas850MainBoardID3", func() {
			patches := gomonkey.ApplyMethodReturn(&devmanager.DeviceManagerMock{},
				"GetMainBoardId", uint32(api.Atlas850MainBoardID3))
			defer patches.Reset()
			tools := mockAscendTools()
			convey.So(tools.withUBOEDevice(), convey.ShouldBeTrue)
		})

		convey.Convey("return false when main board id is not in UBOE set", func() {
			patches := gomonkey.ApplyMethodReturn(&devmanager.DeviceManagerMock{},
				"GetMainBoardId", uint32(0xFF))
			defer patches.Reset()
			tools := mockAscendTools()
			convey.So(tools.withUBOEDevice(), convey.ShouldBeFalse)
		})
	})
}

func TestHandleHangCardFaultEvents(t *testing.T) {
	convey.Convey("test HandleHangCardFaultEvents", t, func() {
		tool := mockAscendTools()
		convey.Convey("when devices is empty, should return immediately", func() {
			tool.HandleHangCardFaultEvents(nil)
		})
		convey.Convey("when devices is not empty, should register logicIDs and process fault cache", func() {
			hangdetection.RegisterLogicIDForProducer(int32(1))
			devFault1 := &npuCommon.DevFaultInfo{LogicID: 1, EventID: npuCommon.HangFaultCode, Assertion: npuCommon.FaultOccur}
			called := false
			patches := gomonkey.ApplyFunc(common.DoSaveDevFaultInfo, func(faultInfo npuCommon.DevFaultInfo, _ bool) {
				if faultInfo.LogicID == devFault1.LogicID {
					convey.So(faultInfo.Assertion, convey.ShouldEqual, devFault1.Assertion)
				}
				called = true
			}).ApplyFunc(hangdetection.GetAndCleanAllHangFaultCache, func() []*npuCommon.DevFaultInfo {
				return []*npuCommon.DevFaultInfo{devFault1}
			})
			defer patches.Reset()
			devices := []*common.NpuDevice{{LogicID: 1}}
			tool.HandleHangCardFaultEvents(devices)
			convey.So(called, convey.ShouldBeTrue)
		})
	})
}

// TestAscendToolsModifyFaultCodesForMultiDevices for test modifyFaultCodesForMultiDevices
func TestAscendToolsModifyFaultCodesForMultiDevices(t *testing.T) {
	convey.Convey("test modifyFaultCodesForMultiDevices", t, func() {
		convey.Convey("base card type, should not modify device fault codes", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{RealCardType: api.Ascend910})
			defer mockOption.Reset()
			tool := mockAscendTools()
			devices := []*common.NpuDevice{
				{LogicID: 0, FaultCodes: []int64{common.UBPortDownCode, common.UBSeparateFaultCode}},
			}
			originFaultCodes := make([]int64, len(devices[0].FaultCodes))
			copy(originFaultCodes, devices[0].FaultCodes)
			tool.modifyFaultCodesForMultiDevices(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldResemble, originFaultCodes)
		})
		convey.Convey("A950 card type, not all devices have UBPortDownCode, should not modify", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{RealCardType: api.Ascend910A5})
			defer mockOption.Reset()
			tool := mockAscendTools()
			devices := []*common.NpuDevice{
				{LogicID: 0, FaultCodes: []int64{common.UBPortDownCode, common.UBSeparateFaultCode}},
				{LogicID: 1, FaultCodes: []int64{common.UBSeparateFaultCode}},
			}
			tool.modifyFaultCodesForMultiDevices(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldResemble,
				[]int64{common.UBPortDownCode, common.UBSeparateFaultCode})
			convey.So(devices[1].FaultCodes, convey.ShouldResemble,
				[]int64{common.UBSeparateFaultCode})
		})
		convey.Convey("A950 card type, all devices have UBPortDownCode, should convert separate to sub heal", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{RealCardType: api.Ascend910A5})
			defer mockOption.Reset()
			tool := mockAscendTools()
			devices := []*common.NpuDevice{
				{LogicID: 0, FaultCodes: []int64{common.UBPortDownCode, common.UBSeparateFaultCode}},
				{LogicID: 1,
					FaultCodes: []int64{common.UBPortDownCode, common.UBSeparateFaultCode, common.UBSubHealFaultCode}},
			}
			tool.modifyFaultCodesForMultiDevices(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldNotContain, common.UBSeparateFaultCode)
			convey.So(devices[0].FaultCodes, convey.ShouldContain, common.UBSubHealFaultCode)
			convey.So(devices[0].FaultCodes, convey.ShouldContain, common.UBPortDownCode)
			convey.So(devices[0].FaultTimeMap[common.UBSeparateFaultCode], convey.ShouldEqual, 0)
			convey.So(devices[0].FaultTimeMap[common.UBSubHealFaultCode], convey.ShouldBeGreaterThan, 0)

			convey.So(devices[1].FaultCodes, convey.ShouldNotContain, common.UBSeparateFaultCode)
			convey.So(devices[1].FaultCodes, convey.ShouldContain, common.UBSubHealFaultCode)
			convey.So(countFaultCode(devices[1].FaultCodes, common.UBSubHealFaultCode), convey.ShouldEqual, 1)
		})
		convey.Convey("A950 card type, device is nil, should return directly", func() {
			mockOption := gomonkey.ApplyGlobalVar(&common.ParamOption, common.Option{RealCardType: api.Ascend910A5})
			defer mockOption.Reset()
			tool := mockAscendTools()
			devices := []*common.NpuDevice{
				{LogicID: 0, FaultCodes: []int64{common.UBPortDownCode}},
				nil,
			}
			tool.modifyFaultCodesForMultiDevices(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldResemble,
				[]int64{common.UBPortDownCode})
		})
	})
}

func countFaultCode(faultCodes []int64, code int64) int {
	cnt := 0
	for _, c := range faultCodes {
		if c == code {
			cnt++
		}
	}
	return cnt
}

// TestGetDeviceIP for test GetDeviceIP
func TestGetDeviceIP(t *testing.T) {
	convey.Convey("test GetDeviceIP", t, func() {
		convey.Convey("A5 returns empty ip", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
			ip, err := tool.GetDeviceIP(api.Ascend910, 0)
			convey.So(err, convey.ShouldBeNil)
			convey.So(ip, convey.ShouldEqual, "")
		})
		convey.Convey("virtual device returns default ip", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{}}
			ip, err := tool.GetDeviceIP("Ascend910-2c", 0)
			convey.So(err, convey.ShouldBeNil)
			convey.So(ip, convey.ShouldEqual, api.DeviceIPDefaultCodeStr)
		})
		convey.Convey("GetLogicIDFromPhysicID failed", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{}}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
				"GetLogicIDFromPhysicID", func(_ *devmanager.DeviceManagerMock, phyID int32) (int32, error) {
					return 0, fmt.Errorf("mock error")
				})
			defer patches.Reset()
			ip, err := tool.GetDeviceIP(api.Ascend910, 0)
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(ip, convey.ShouldEqual, "")
		})
	})
}

func TestUpdateNodeDeviceInfoSwitchFaultWhenSubscribeFailed(t *testing.T) {
	convey.Convey("test switch fault when subscribe failed", t, func() {
		const (
			lastSwitchFaultCode = "0x00f1ff09"
			newSwitchFaultCode  = "0x00f1ff0a"
		)

		tool := &AscendTools{
			name:   api.Ascend910,
			client: &kubeclient.ClientK8s{},
			dmgr:   &devmanager.DeviceManagerMock{},
		}

		originalSubscribeFailed := common.SwitchSubscribeFailed
		originalEnableSwitchFault := common.ParamOption.EnableSwitchFault
		originalCardType := common.ParamOption.RealCardType
		common.SwitchSubscribeFailed = true
		common.ParamOption.EnableSwitchFault = true
		common.ParamOption.RealCardType = api.Ascend910A3
		common.SwitchFaultLevelMapLock.Lock()
		common.SwitchFaultLevelMap[lastSwitchFaultCode] = common.SeparateFaultLevel
		common.SwitchFaultLevelMap[newSwitchFaultCode] = common.SeparateFaultLevel
		common.SwitchFaultLevelMapLock.Unlock()
		defer func() {
			common.SwitchSubscribeFailed = originalSubscribeFailed
			common.ParamOption.EnableSwitchFault = originalEnableSwitchFault
			common.ParamOption.RealCardType = originalCardType
			common.SwitchFaultLevelMapLock.Lock()
			delete(common.SwitchFaultLevelMap, lastSwitchFaultCode)
			delete(common.SwitchFaultLevelMap, newSwitchFaultCode)
			common.SwitchFaultLevelMapLock.Unlock()
			common.SetSwitchFaultCode([]common.SwitchFaultEvent{})
		}()

		var writtenSwitchFaultInfo common.SwitchFaultInfo
		var pollSucceeded bool
		patches := gomonkey.NewPatches().
			ApplyPrivateMethod(tool, "checkAndInitNodeDeviceInfo", func(_ *AscendTools) {}).
			ApplyMethod(reflect.TypeOf(&kubeclient.ClientK8s{}), "GetDeviceInfoCMCache",
				func(_ *kubeclient.ClientK8s) *common.NodeDeviceInfoCache {
					return &common.NodeDeviceInfoCache{
						DeviceInfo: common.NodeDeviceInfo{DeviceList: map[string]string{}},
					}
				}).
			ApplyPrivateMethod(tool, "handleManuallySeparateNPUFaultInfo",
				func(_ *AscendTools) (string, []common.LogicId) { return "", nil }).
			ApplyPrivateMethod(tool, "delVirDevInfo", func(_ *AscendTools, _ map[string]string) {}).
			ApplyFuncReturn(common.CopyUpgradeFaultCache, common.UpgradeFaultReasonMap[common.LogicId]{}).
			ApplyPrivateMethod(tool, "writeDeviceInfoCm",
				func(_ *AscendTools, _ string, _ map[string]string,
					_ common.UpgradeFaultReasonMap[common.LogicId], switchFaultInfo common.SwitchFaultInfo) (bool, error) {
					writtenSwitchFaultInfo = switchFaultInfo
					return true, nil
				}).
			ApplyFunc(wait.PollImmediate, func(_, _ time.Duration, condition wait.ConditionFunc) error {
				pollSucceeded, _ = condition()
				return nil
			})
		defer patches.Reset()

		updateFunc := func(_, _ map[string]string, _ common.DevStatusSet) error {
			return nil
		}

		convey.Convey("01-query failed, keep the last known switch fault", func() {
			common.SetSwitchFaultCode([]common.SwitchFaultEvent{{AssembledFaultCode: lastSwitchFaultCode}})
			writtenSwitchFaultInfo = common.SwitchFaultInfo{}
			pollSucceeded = false
			failedPatches := gomonkey.ApplyFuncReturn(deviceswitch.GetSwitchFaults,
				[]common.SwitchFaultEvent{}, fmt.Errorf("query switch fault failed"))
			defer failedPatches.Reset()

			err := tool.UpdateNodeDeviceInfo(common.DevStatusSet{}, updateFunc)
			convey.So(err, convey.ShouldBeNil)
			convey.So(pollSucceeded, convey.ShouldBeTrue)
			convey.So(len(common.GetSwitchFaultCode()), convey.ShouldEqual, 1)
			convey.So(common.GetSwitchFaultCode()[0].AssembledFaultCode, convey.ShouldEqual, lastSwitchFaultCode)
			convey.So(len(writtenSwitchFaultInfo.FaultCode), convey.ShouldEqual, 1)
			convey.So(writtenSwitchFaultInfo.FaultLevel, convey.ShouldEqual, common.SeparateFaultLevelStr)
		})

		convey.Convey("02-query succeed, update to the queried switch fault", func() {
			common.SetSwitchFaultCode([]common.SwitchFaultEvent{{AssembledFaultCode: lastSwitchFaultCode}})
			writtenSwitchFaultInfo = common.SwitchFaultInfo{}
			pollSucceeded = false
			succeedPatches := gomonkey.ApplyFuncReturn(deviceswitch.GetSwitchFaults,
				[]common.SwitchFaultEvent{{AssembledFaultCode: newSwitchFaultCode}}, nil)
			defer succeedPatches.Reset()

			err := tool.UpdateNodeDeviceInfo(common.DevStatusSet{}, updateFunc)
			convey.So(err, convey.ShouldBeNil)
			convey.So(pollSucceeded, convey.ShouldBeTrue)
			convey.So(len(common.GetSwitchFaultCode()), convey.ShouldEqual, 1)
			convey.So(common.GetSwitchFaultCode()[0].AssembledFaultCode, convey.ShouldEqual, newSwitchFaultCode)
			convey.So(len(writtenSwitchFaultInfo.FaultCode), convey.ShouldEqual, 1)
			convey.So(writtenSwitchFaultInfo.FaultLevel, convey.ShouldEqual, common.SeparateFaultLevelStr)
		})
	})
}

// TestUsesUBOEPorts tests which devices report the parameter plane status through the UBOE ports
func TestUsesUBOEPorts(t *testing.T) {
	convey.Convey("test usesUBOEPorts", t, func() {
		defer func() { common.ParamOption = common.Option{} }()
		convey.Convey("the A5 series always uses the UBOE ports", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
			convey.So(tool.usesUBOEPorts(), convey.ShouldBeTrue)
		})
		convey.Convey("the A960 series uses the UBOE ports only in UBOE networking", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
			common.ParamOption.SuperPodInterconType = 2
			convey.So(tool.usesUBOEPorts(), convey.ShouldBeTrue)
			common.ParamOption.SuperPodInterconType = 4
			convey.So(tool.usesUBOEPorts(), convey.ShouldBeFalse)
			common.ParamOption.SuperPodInterconType = 0
			convey.So(tool.usesUBOEPorts(), convey.ShouldBeFalse)
		})
		convey.Convey("any other device does not use the UBOE ports", func() {
			tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910B}}
			common.ParamOption.SuperPodInterconType = 2
			convey.So(tool.usesUBOEPorts(), convey.ShouldBeFalse)
		})
	})
}

// TestWithoutHyperPlane tests which devices are treated as having no hyper plane
func TestWithoutHyperPlane(t *testing.T) {
	convey.Convey("test WithoutHyperPlane", t, func() {
		a5 := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}}
		a6 := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		other := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend910B}}
		convey.So(a5.WithoutHyperPlane(), convey.ShouldBeFalse)
		// the A960 series has UB ports, its UBG ports are found by the same query
		convey.So(a6.WithoutHyperPlane(), convey.ShouldBeFalse)
		convey.So(other.WithoutHyperPlane(), convey.ShouldBeTrue)
	})
}

// TestGenerateOriginalFaultCodeFromParameterPlaneStatusForA960 tests the fault code generated for a
// down parameter plane port of the A960 series
func TestGenerateOriginalFaultCodeFromParameterPlaneStatusForA960(t *testing.T) {
	convey.Convey("A960 device with a down parameter plane port", t, func() {
		defer func() { common.ParamOption = common.Option{} }()
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		downStatus := networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus, downPortsNum: 1}
		convey.Convey("UBOE networking reports the UBOE port down fault code", func() {
			common.ParamOption.SuperPodInterconType = 2
			faultCode, hasFault := tool.generateOriginalFaultCodeFromParameterPlaneStatus(downStatus)
			convey.So(hasFault, convey.ShouldBeTrue)
			convey.So(faultCode, convey.ShouldEqual, common.UBOEPortDownCode)
		})
		convey.Convey("any other networking keeps reporting the link down fault code", func() {
			common.ParamOption.SuperPodInterconType = 4
			faultCode, hasFault := tool.generateOriginalFaultCodeFromParameterPlaneStatus(downStatus)
			convey.So(hasFault, convey.ShouldBeTrue)
			convey.So(faultCode, convey.ShouldEqual, common.LinkDownFaultCode)
		})
	})
}

// TestAllowParameterPlaneStatusQueryForA960UBOE tests that a known down UBOE link of the A960 series
// keeps the five-minute rate limit instead of the short recover interval
func TestAllowParameterPlaneStatusQueryForA960UBOE(t *testing.T) {
	convey.Convey("A960 device in UBOE networking", t, func() {
		defer func() {
			common.ParamOption = common.Option{}
			resetNetWorkLimiter()
		}()
		common.ParamOption.SuperPodInterconType = 2
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		resetNetWorkLimiter()
		downCache := networkPlaneStatus{status: npuCommon.NPUNetworkLinkDownStatus}
		convey.So(tool.allowParameterPlaneStatusQuery(1, downCache, true), convey.ShouldBeTrue)
		convey.So(tool.allowParameterPlaneStatusQuery(1, downCache, true), convey.ShouldBeFalse)
		// the short recover interval is not used
		convey.So(len(parameterPlaneDownQueryBackoff), convey.ShouldEqual, 0)
		convey.So(parameterPlaneLimiterMap[1] != nil, convey.ShouldBeTrue)
	})
}

// TestGetParameterPlaneStatusCacheForA960UBOE tests that the A960 series reads the UBOE port status
// in UBOE networking
func TestGetParameterPlaneStatusCacheForA960UBOE(t *testing.T) {
	convey.Convey("A960 device in UBOE networking", t, func() {
		defer func() {
			common.ParamOption = common.Option{}
			resetNetWorkLimiter()
		}()
		common.ParamOption.SuperPodInterconType = 2
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		resetNetWorkLimiter()
		mockSnapshot := gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot,
			func(phyID int32) (npuCommon.UBPortsDownSnapshot, error) {
				return npuCommon.UBPortsDownSnapshot{BondingDownCnt: 2}, nil
			})
		defer mockSnapshot.Reset()
		status := tool.getParameterPlaneStatusCache(1)
		convey.So(status.status, convey.ShouldEqual, npuCommon.NPUNetworkLinkDownStatus)
		convey.So(status.downPortsNum, convey.ShouldEqual, 2)
	})
}

// TestHandleLostHyperPlaneFaultEventsForA960 tests that UB ports which are already down are
// reported for the A960 series. The UBG ports have the same port type, so they are found as well.
func TestHandleLostHyperPlaneFaultEventsForA960(t *testing.T) {
	convey.Convey("A960 device with UB ports down", t, func() {
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		device := &common.NpuDevice{FaultCodes: []int64{}, LogicID: 1}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, true)
		defer mockGlobalVar.Reset()
		mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
			"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		defer mockGetDeviceAllErrorCode.Reset()
		patchSnapshot := func(snapshot npuCommon.UBPortsDownSnapshot, err error) *gomonkey.Patches {
			return gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot,
				func(phyID int32) (npuCommon.UBPortsDownSnapshot, error) { return snapshot, err })
		}

		convey.Convey("a down port generates the original fault code", func() {
			// every case uses its own physical id, the status of one case does not affect the others
			device.PhyID = 0
			patch := patchSnapshot(npuCommon.UBPortsDownSnapshot{UBDownCnt: 1}, nil)
			defer patch.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			faultInfoMap := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfoMap), convey.ShouldEqual, 1)
			faultInfo := faultInfoMap[1]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, common.UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, npuCommon.FaultOccur)
		})

		convey.Convey("every port up generates no event", func() {
			device.PhyID = 1
			patch := patchSnapshot(npuCommon.UBPortsDownSnapshot{}, nil)
			defer patch.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a failed port query generates no event", func() {
			device.PhyID = 2
			patch := patchSnapshot(npuCommon.UBPortsDownSnapshot{}, errors.New("mock error"))
			defer patch.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a recorded fault whose ports are up generates a recover event", func() {
			device.PhyID = 3
			device.FaultCodes = []int64{common.UBPortDownCode}
			patch := patchSnapshot(npuCommon.UBPortsDownSnapshot{}, nil)
			defer patch.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			faultInfoMap := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfoMap), convey.ShouldEqual, 1)
			faultInfo := faultInfoMap[1]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, common.UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, npuCommon.FaultRecover)
		})
	})
}

// TestHandleLostNetworkFaultEventsForA960 tests that a UBOE port which is already down is reported
// with the UBOE port down fault code when the A960 series runs UBOE networking
func TestHandleLostNetworkFaultEventsForA960(t *testing.T) {
	convey.Convey("A960 device in UBOE networking", t, func() {
		defer func() {
			common.ParamOption = common.Option{}
			resetNetWorkLimiter()
		}()
		common.ParamOption.SuperPodInterconType = 2
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		device := &common.NpuDevice{FaultCodes: []int64{}, NetworkFaultCodes: []int64{}, LogicID: 1, PhyID: 20}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, true)
		defer mockGlobalVar.Reset()
		mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
			"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		defer mockGetDeviceAllErrorCode.Reset()

		convey.Convey("a down UBOE port reports the UBOE port down fault code", func() {
			resetNetWorkLimiter()
			mockSnapshot := gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot,
				func(phyID int32) (npuCommon.UBPortsDownSnapshot, error) {
					return npuCommon.UBPortsDownSnapshot{BondingDownCnt: 1}, nil
				})
			defer mockSnapshot.Reset()
			tool.HandleLostNetworkFaultEvents(device, nil)
			faultInfoMap := common.GetAndCleanFaultInfo()
			convey.So(len(faultInfoMap), convey.ShouldEqual, 1)
			faultInfo := faultInfoMap[1]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, common.UBOEPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, npuCommon.FaultOccur)
		})
	})
}

// TestHandleLostNetworkFaultEventsForA960UBG tests that the RoCE link status is not queried for the
// A960 series in UBG networking, the UBG ports are found by the hyper plane query instead
func TestHandleLostNetworkFaultEventsForA960UBG(t *testing.T) {
	convey.Convey("A960 device in UBG networking", t, func() {
		defer func() { common.ParamOption = common.Option{} }()
		common.ParamOption.SuperPodInterconType = 4
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		device := &common.NpuDevice{FaultCodes: []int64{}, NetworkFaultCodes: []int64{}, LogicID: 1, PhyID: 30}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, true)
		defer mockGlobalVar.Reset()
		mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
			"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		defer mockGetDeviceAllErrorCode.Reset()
		linkQueried := false
		mockLink := gomonkey.ApplyFunc(hccn.GetNPULinkStatus,
			func(phyID int32) (string, error) {
				linkQueried = true
				return "", nil
			})
		defer mockLink.Reset()

		tool.HandleLostNetworkFaultEvents(device, nil)
		convey.So(linkQueried, convey.ShouldBeFalse)
		// no RoCE link down fault is reported
		convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
	})
}

// TestHandleLostNetworkFaultEventsForA960UBGNetworkRaw tests that the UBG original code stored in
// the network field is not compared by the RoCE network diff and that a consistent UBG port state
// generates no event
func TestHandleLostNetworkFaultEventsForA960UBGNetworkRaw(t *testing.T) {
	convey.Convey("A960 device in UBG networking with the original code in the network field", t, func() {
		defer func() { common.ParamOption = common.Option{} }()
		common.ParamOption.RealCardType = api.Ascend960
		common.ParamOption.SuperPodInterconType = 4
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		device := &common.NpuDevice{
			FaultCodes:             []int64{},
			NetworkFaultCodes:      []int64{common.UBPortDownCode, common.UBGSubHealFaultCode},
			LogicID:                1,
			PhyID:                  30,
			NetworkHealth:          v1beta1.Unhealthy,
			NetworkAlarmRaisedTime: time.Now().UnixMilli() - subscribeToPollingTime - time.Second.Milliseconds(),
		}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, false)
		defer mockGlobalVar.Reset()
		mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
			"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		defer mockGetDeviceAllErrorCode.Reset()
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
			func(logicID int32) ([]npuCommon.UBPort, error) {
				return []npuCommon.UBPort{{UDieId: 1, PortID: 16, PortType: hccn.UBPortName,
					LinkStatus: hccn.LinkDown}}, nil
			})
		defer patchPorts.Reset()

		tool.HandleLostNetworkFaultEvents(device, nil)
		// the RoCE diff excludes 8603 and the UBG port state matches the stored code, so no event
		convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
	})
}

// TestHandleLostHyperPlaneFaultEventsForA960UBG tests the hyper plane mending of the A960 series in
// UBG networking: only the hyper plane original code is mended, judged by the non-UBG ports, and a
// network fault does not trigger the hyper plane mending
func TestHandleLostHyperPlaneFaultEventsForA960UBG(t *testing.T) {
	convey.Convey("A960 device in UBG networking", t, func() {
		defer func() { common.ParamOption = common.Option{} }()
		common.ParamOption.RealCardType = api.Ascend960
		common.ParamOption.SuperPodInterconType = 4
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		device := &common.NpuDevice{
			FaultCodes:             []int64{},
			NetworkFaultCodes:      []int64{common.UBPortDownCode, common.UBGSubHealFaultCode},
			LogicID:                1,
			PhyID:                  30,
			Health:                 v1beta1.Healthy,
			AlarmRaisedTime:        time.Now().UnixMilli(),
			NetworkHealth:          v1beta1.Unhealthy,
			NetworkAlarmRaisedTime: time.Now().UnixMilli() - subscribeToPollingTime - time.Second.Milliseconds(),
		}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, false)
		defer mockGlobalVar.Reset()
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		buildPorts := func(downPorts ...int) []npuCommon.UBPort {
			downSet := make(map[int]struct{}, len(downPorts))
			for _, id := range downPorts {
				downSet[id] = struct{}{}
			}
			ports := make([]npuCommon.UBPort, 0, 6)
			for _, portID := range []int{16, 17, 18, 19} {
				status := hccn.LinkUp
				if _, ok := downSet[portID]; ok {
					status = hccn.LinkDown
				}
				ports = append(ports, npuCommon.UBPort{UDieId: 1, PortID: portID,
					PortType: hccn.UBPortName, LinkStatus: status})
			}
			for _, portID := range []int{1, 2} {
				status := hccn.LinkUp
				if _, ok := downSet[portID]; ok {
					status = hccn.LinkDown
				}
				ports = append(ports, npuCommon.UBPort{UDieId: 0, PortID: portID,
					PortType: hccn.UBPortName, LinkStatus: status})
			}
			return ports
		}

		convey.Convey("a network fault does not trigger the hyper plane mending", func() {
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(1), nil })
			defer patchPorts.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a hyper plane fault triggers the mending and generates the missing code", func() {
			device.Health = v1beta1.Unhealthy
			device.AlarmRaisedTime = time.Now().UnixMilli() - subscribeToPollingTime - time.Second.Milliseconds()
			device.NetworkFaultCodes = []int64{}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(1), nil })
			defer patchPorts.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			faultInfo := common.GetAndCleanFaultInfo()[1]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, common.UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, npuCommon.FaultOccur)
		})

		convey.Convey("a UBG port fault generates no hyper plane event", func() {
			device.Health = v1beta1.Unhealthy
			device.AlarmRaisedTime = time.Now().UnixMilli() - subscribeToPollingTime - time.Second.Milliseconds()
			device.FaultCodes = []int64{}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(16), nil })
			defer patchPorts.Reset()
			tool.HandleLostHyperPlaneFaultEvents(device, nil)
			convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})
	})
}

// TestHandleLostNetworkFaultEventsForA960UBGMend tests the UBG parameter plane mending of the
// A960 series: a long lasting network fault triggers the mending, and the UBG original code is
// judged by the UBG port state and stored in the network field
func TestHandleLostNetworkFaultEventsForA960UBGMend(t *testing.T) {
	convey.Convey("A960 device in UBG networking", t, func() {
		defer func() { common.ParamOption = common.Option{} }()
		common.ParamOption.RealCardType = api.Ascend960
		common.ParamOption.SuperPodInterconType = 4
		tool := AscendTools{dmgr: &devmanager.DeviceManagerMock{DevType: api.Ascend960}}
		device := &common.NpuDevice{
			FaultCodes:             []int64{},
			NetworkFaultCodes:      []int64{common.UBGSubHealFaultCode},
			LogicID:                1,
			PhyID:                  30,
			NetworkHealth:          v1beta1.Unhealthy,
			NetworkAlarmRaisedTime: time.Now().UnixMilli() - subscribeToPollingTime - time.Second.Milliseconds(),
		}
		mockGlobalVar := gomonkey.ApplyGlobalVar(&isFirstFlushFault, false)
		defer mockGlobalVar.Reset()
		mockGetDeviceAllErrorCode := gomonkey.ApplyMethod(reflect.TypeOf(new(devmanager.DeviceManagerMock)),
			"GetDeviceAllErrorCode", func(_ *devmanager.DeviceManagerMock, _ int32) (int32, []int64, error) {
				return 0, []int64{}, nil
			})
		defer mockGetDeviceAllErrorCode.Reset()
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		buildPorts := func(downPorts ...int) []npuCommon.UBPort {
			downSet := make(map[int]struct{}, len(downPorts))
			for _, id := range downPorts {
				downSet[id] = struct{}{}
			}
			ports := make([]npuCommon.UBPort, 0, 6)
			for _, portID := range []int{16, 17, 18, 19} {
				status := hccn.LinkUp
				if _, ok := downSet[portID]; ok {
					status = hccn.LinkDown
				}
				ports = append(ports, npuCommon.UBPort{UDieId: 1, PortID: portID,
					PortType: hccn.UBPortName, LinkStatus: status})
			}
			for _, portID := range []int{1, 2} {
				status := hccn.LinkUp
				if _, ok := downSet[portID]; ok {
					status = hccn.LinkDown
				}
				ports = append(ports, npuCommon.UBPort{UDieId: 0, PortID: portID,
					PortType: hccn.UBPortName, LinkStatus: status})
			}
			return ports
		}

		convey.Convey("non-UBG networking skips UBG parameter plane mending", func() {
			common.ParamOption.SuperPodInterconType = 0
			called := false
			patch := gomonkey.ApplyFunc(common.MendA960UBGParamPlaneFaultEvents,
				func(*common.NpuDevice) { called = true })
			defer patch.Reset()
			tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
			convey.So(called, convey.ShouldBeFalse)
		})

		convey.Convey("a missing UBG original code generates an occur event", func() {
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(16), nil })
			defer patchPorts.Reset()
			tool.HandleLostNetworkFaultEvents(device, nil)
			faultInfo := common.GetAndCleanFaultInfo()[1]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, common.UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, npuCommon.FaultOccur)
		})

		convey.Convey("the UBG original code matching the port state generates no event", func() {
			device.NetworkFaultCodes = []int64{common.UBPortDownCode, common.UBGSubHealFaultCode}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(16), nil })
			defer patchPorts.Reset()
			tool.HandleLostNetworkFaultEvents(device, nil)
			convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a stale UBG original code generates a recover event", func() {
			device.NetworkFaultCodes = []int64{common.UBPortDownCode, common.UBGSubHealFaultCode}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(), nil })
			defer patchPorts.Reset()
			tool.HandleLostNetworkFaultEvents(device, nil)
			faultInfo := common.GetAndCleanFaultInfo()[1]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, common.UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, npuCommon.FaultRecover)
		})

		convey.Convey("a hyper plane port fault generates no UBG event", func() {
			device.NetworkFaultCodes = []int64{common.UBGSubHealFaultCode}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(1), nil })
			defer patchPorts.Reset()
			tool.HandleLostNetworkFaultEvents(device, nil)
			convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a network fault without five minutes does not trigger the mending", func() {
			device.NetworkFaultCodes = []int64{common.UBGSubHealFaultCode}
			device.NetworkAlarmRaisedTime = time.Now().UnixMilli()
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]npuCommon.UBPort, error) { return buildPorts(16), nil })
			defer patchPorts.Reset()
			tool.HandleLostNetworkFaultEvents(device, nil)
			convey.So(len(common.GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})
	})
}
