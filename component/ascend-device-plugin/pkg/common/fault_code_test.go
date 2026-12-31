/* Copyright 2023 Huawei Technologies Co., Ltd.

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

// Package common a series of common function
package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	"golang.org/x/time/rate"
	"k8s.io/apimachinery/pkg/util/sets"

	"ascend-common/common-utils/utils"
	"ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
)

// TestLoadFaultCodeFromFile for test LoadFaultCodeFromFile
func TestLoadFaultCodeFromFile(t *testing.T) {
	convey.Convey("test LoadFaultCodeFromFile", t, func() {
		convey.Convey("utils.LoadFile err", func() {
			mockLoadFile := gomonkey.ApplyFuncReturn(utils.LoadFile, nil, errors.New("failed"))
			defer mockLoadFile.Reset()
			convey.So(LoadFaultCodeFromFile(), convey.ShouldNotBeNil)
		})
		convey.Convey("test LoadFaultCodeFromFile", func() {
			mockLoadFile := gomonkey.ApplyFuncReturn(utils.LoadFile, nil, nil)
			defer mockLoadFile.Reset()
			mockUnmarshal := gomonkey.ApplyFuncReturn(json.Unmarshal, errors.New("failed"))
			defer mockUnmarshal.Reset()
			convey.So(LoadFaultCodeFromFile(), convey.ShouldNotBeNil)
		})
		convey.Convey("utils.LoadFile success", func() {
			fileInfo := faultFileInfo{
				NotHandleFaultCodes: []string{"80E21007"},
				SeparateNPUCodes:    []string{"80E3A201"},
				PreSeparateNPUCodes: []string{"81078603"},
			}
			codeBytes, err := json.Marshal(fileInfo)
			convey.So(err, convey.ShouldBeNil)
			mockLoadFile := gomonkey.ApplyFuncReturn(utils.LoadFile, codeBytes, nil)
			defer mockLoadFile.Reset()
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{})
			defer mockFaultTypeCode.Reset()
			convey.So(LoadFaultCodeFromFile(), convey.ShouldBeNil)
			convey.So(faultTypeCode.NotHandleFaultCodes, convey.ShouldResemble, []int64{2162298887})
			convey.So(faultTypeCode.SeparateNPUCodes, convey.ShouldResemble, []int64{2162401793})
			convey.So(len(faultTypeCode.RestartBusinessCodes), convey.ShouldEqual, 0)
		})
	})
}

// TestMappingChipFaultToNetworkFaultCodesNotSupport for test mappingChipFaultToNetworkFaultCodesNotSupport
func TestMappingChipFaultToNetworkFaultCodesNotSupport(t *testing.T) {
	convey.Convey("TestMappingChipFaultToNetworkFaultCodesNotSupport", t, func() {
		convey.Convey("01-RestartRequestCodes has networkFaultCodes, NotHandleFaultNetworkCodes should be updated", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				RestartRequestCodes: []int64{2164753923},
			})
			defer mockFaultTypeCode.Reset()
			mappingChipFaultToNetworkFaultCodesNotSupport(&faultTypeCode)
			convey.So(faultTypeCode.NotHandleFaultNetworkCodes, convey.ShouldResemble, []int64{2164753923})
		})
		convey.Convey("02-RestartBusinessCodes has networkFaultCodes, NotHandleFaultNetworkCodes should be updated", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				RestartBusinessCodes: []int64{2164753923},
			})
			defer mockFaultTypeCode.Reset()
			mappingChipFaultToNetworkFaultCodesNotSupport(&faultTypeCode)
			convey.So(faultTypeCode.NotHandleFaultNetworkCodes, convey.ShouldResemble, []int64{2164753923})
		})
		convey.Convey("RestartNPUCodes has networkFaultCodes, NotHandleFaultNetworkCodes should be updated", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				RestartNPUCodes: []int64{2164753923},
			})
			defer mockFaultTypeCode.Reset()
			mappingChipFaultToNetworkFaultCodesNotSupport(&faultTypeCode)
			convey.So(faultTypeCode.NotHandleFaultNetworkCodes, convey.ShouldResemble, []int64{2164753923})
		})
		convey.Convey("FreeRestartNPUCodes has networkFaultCodes, NotHandleFaultNetworkCodes should be updated", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				FreeRestartNPUCodes: []int64{2164753923},
			})
			defer mockFaultTypeCode.Reset()
			mappingChipFaultToNetworkFaultCodesNotSupport(&faultTypeCode)
			convey.So(faultTypeCode.NotHandleFaultNetworkCodes, convey.ShouldResemble, []int64{2164753923})
		})
	})
}

// TestLoadSwitchFaultCodeFromFile for test LoadSwitchFaultCodeFromFile
func TestLoadSwitchFaultCodeFromFile(t *testing.T) {
	convey.Convey("TestLoadSwitchFaultCodeFromFile", t, func() {
		convey.Convey("01-utils.LoadFile err, should return error", func() {
			mockLoadFile := gomonkey.ApplyFuncReturn(utils.LoadFile, nil, errors.New("failed"))
			defer mockLoadFile.Reset()
			convey.So(LoadSwitchFaultCodeFromFile(), convey.ShouldNotBeNil)
		})
		convey.Convey("02-utils.LoadFile success, should return error", func() {
			mockLoadFile := gomonkey.ApplyFuncReturn(utils.LoadFile, nil, nil)
			defer mockLoadFile.Reset()
			mockUnmarshal := gomonkey.ApplyFuncReturn(json.Unmarshal, errors.New("failed"))
			defer mockUnmarshal.Reset()
			convey.So(LoadSwitchFaultCodeFromFile(), convey.ShouldNotBeNil)
		})
	})
}

// TestLoadFaultCustomizationFromFile for test LoadFaultCustomizationFromFile
func TestLoadFaultCustomizationFromFile(t *testing.T) {
	convey.Convey("TestLoadFaultCustomizationFromFile", t, func() {
		convey.Convey("01-utils.LoadFile err, should return error", func() {
			mockLoadFile := gomonkey.ApplyFuncReturn(utils.LoadFile, nil, errors.New("failed"))
			defer mockLoadFile.Reset()
			convey.So(LoadFaultCustomizationFromFile(), convey.ShouldNotBeNil)
		})
		convey.Convey("02-utils.LoadFile success, should return error", func() {
			mockLoadFile := gomonkey.ApplyFuncReturn(utils.LoadFile, nil, nil)
			defer mockLoadFile.Reset()
			mockUnmarshal := gomonkey.ApplyFuncReturn(json.Unmarshal, errors.New("failed"))
			defer mockUnmarshal.Reset()
			convey.So(LoadFaultCustomizationFromFile(), convey.ShouldNotBeNil)
		})
	})
}

// TestLoadFaultCustomization for test LoadFaultCustomization
func TestLoadFaultCustomization(t *testing.T) {
	convey.Convey("TestLoadFaultCustomization", t, func() {
		// 01-load fault customization with empty configuration, should return nil
		faultCustomization := FaultCustomization{
			FaultFrequency: nil,
		}
		codeBytes, err := json.Marshal(faultCustomization)
		convey.So(err, convey.ShouldBeNil)
		err = LoadFaultCustomization(codeBytes)
		convey.So(err, convey.ShouldBeNil)
	})
}

// TestGetFaultTypeByCode for test GetFaultTypeByCode
func TestGetFaultTypeByCode(t *testing.T) {
	convey.Convey("test GetFaultTypeByCode", t, func() {
		faultCodes := []int64{1}
		convey.Convey("fault type NormalNPU", func() {
			convey.So(GetFaultTypeByCode(nil), convey.ShouldEqual, NormalNPU)
		})
		convey.Convey("fault type NotHandleFault", func() {
			faultTypeCode = FaultTypeCode{NotHandleFaultCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, NotHandleFault)
		})
		convey.Convey("fault type SeparateNPU", func() {
			faultTypeCode = FaultTypeCode{SeparateNPUCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, SeparateNPU)
			faultTypeCode = FaultTypeCode{}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, SeparateNPU)
		})
		convey.Convey("fault type RestartNPU", func() {
			faultTypeCode = FaultTypeCode{RestartNPUCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, RestartNPU)
		})
		convey.Convey("fault type FreeRestartNPU", func() {
			faultTypeCode = FaultTypeCode{FreeRestartNPUCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, FreeRestartNPU)
		})
		convey.Convey("fault type RestartBusiness", func() {
			faultTypeCode = FaultTypeCode{RestartBusinessCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, RestartBusiness)
		})
		convey.Convey("fault type RestartRequest", func() {
			faultTypeCode = FaultTypeCode{RestartRequestCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, RestartRequest)
		})
		convey.Convey("fault type PreSeparateNPU", func() {
			faultTypeCode = FaultTypeCode{PreSeparateNPUCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, PreSeparateNPU)
		})
		convey.Convey("fault type SubHealthFault", func() {
			faultTypeCode = FaultTypeCode{SubHealthFaultCodes: faultCodes}
			convey.So(GetFaultTypeByCode(faultCodes), convey.ShouldEqual, SubHealthFault)
		})
		convey.Convey("SubHealthFault priority higher than NotHandleFault", func() {
			subHealthCode := int64(1)
			notHandleCode := int64(2)
			faultTypeCode = FaultTypeCode{SubHealthFaultCodes: []int64{subHealthCode},
				NotHandleFaultCodes: []int64{notHandleCode}}
			convey.So(GetFaultTypeByCode([]int64{notHandleCode, subHealthCode}), convey.ShouldEqual, SubHealthFault)
		})
	})
}

// TestSetDeviceInit for test SetDeviceInit
func TestSetDeviceInit(t *testing.T) {
	initId := int32(0)
	initLogicIDsLen := 1
	convey.Convey("test SetDeviceInit", t, func() {
		convey.Convey("SetDeviceInit success", func() {
			initLogicIDs = nil
			SetDeviceInit(initId)
			convey.So(len(initLogicIDs), convey.ShouldEqual, initLogicIDsLen)
		})
	})
}

// TestGetAndCleanLogicID for test GetAndCleanLogicID
func TestGetAndCleanLogicID(t *testing.T) {
	convey.Convey("test GetAndCleanLogicID", t, func() {
		convey.Convey("initLogicIDs is empty", func() {
			initLogicIDs = nil
			convey.So(GetAndCleanLogicID(), convey.ShouldBeNil)
		})
		convey.Convey("initLogicIDs is not empty", func() {
			testIDs := []int32{1}
			initLogicIDs = testIDs
			convey.So(GetAndCleanLogicID(), convey.ShouldResemble, testIDs)
		})
	})
}

// TestSetNewFaultAndCacheOnceRecoverFault for test SetNewFaultAndCacheOnceRecoverFault
func TestSetNewFaultAndCacheOnceRecoverFault(t *testing.T) {
	convey.Convey("test SetNewFaultAndCacheOnceRecoverFault", t, func() {
		convey.Convey("device is nil, should return directly", func() {
			queryCalls := 0
			getCurFaultCodes := func(_ int32) sets.Int64 {
				queryCalls++
				return sets.NewInt64()
			}
			SetNewFaultAndCacheOnceRecoverFault(0, nil, nil, getCurFaultCodes)
			convey.So(len(recoverFaultMap), convey.ShouldEqual, 0)
			convey.So(queryCalls, convey.ShouldEqual, 0)
		})
		convey.Convey("no chip fault recover, should not query current fault codes", func() {
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			queryCalls := 0
			getCurFaultCodes := func(_ int32) sets.Int64 {
				queryCalls++
				return sets.NewInt64()
			}
			device := &NpuDevice{}
			chipFaultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: 1},
				{Assertion: common.FaultOnce, EventID: 2},
			}
			SetNewFaultAndCacheOnceRecoverFault(0, chipFaultInfos, device, getCurFaultCodes)
			convey.So(queryCalls, convey.ShouldEqual, 0)
		})
		convey.Convey("mixed chip events should preserve occur, recover and once handling", func() {
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			queryCalls := 0
			getCurFaultCodes := func(_ int32) sets.Int64 {
				queryCalls++
				return sets.NewInt64()
			}
			const logicID int32 = 0
			chipFaultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover},
				{Assertion: common.FaultRecover, EventID: 1},
				{Assertion: common.FaultOnce},
			}
			device := &NpuDevice{LogicID: logicID, FaultCodes: []int64{1}}
			SetNewFaultAndCacheOnceRecoverFault(logicID, chipFaultInfos, device, getCurFaultCodes)
			convey.So(queryCalls, convey.ShouldEqual, 1)
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{0})
			convey.So(len(recoverFaultMap[logicID]), convey.ShouldEqual, 2)
		})
		convey.Convey("multiple chip fault recovers, should query current fault codes once", func() {
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			queryCalls := 0
			getCurFaultCodes := func(_ int32) sets.Int64 {
				queryCalls++
				return sets.NewInt64()
			}
			const (
				firstFaultCode  = int64(0x100)
				secondFaultCode = int64(0x101)
			)
			device := &NpuDevice{FaultCodes: []int64{firstFaultCode, secondFaultCode}}
			chipFaultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: firstFaultCode},
				{Assertion: common.FaultRecover, EventID: secondFaultCode},
			}
			SetNewFaultAndCacheOnceRecoverFault(0, chipFaultInfos, device, getCurFaultCodes)
			convey.So(queryCalls, convey.ShouldEqual, 1)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
		})
		convey.Convey("same fault code recovers in multiple modules, should retain code from DCMI", func() {
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			queryCalls := 0
			const faultCode int64 = 0x102
			getCurFaultCodes := func(_ int32) sets.Int64 {
				queryCalls++
				return sets.NewInt64(faultCode)
			}
			device := &NpuDevice{FaultCodes: []int64{faultCode}}
			chipFaultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: faultCode, ModuleID: 1},
				{Assertion: common.FaultRecover, EventID: faultCode, ModuleID: 2},
			}
			SetNewFaultAndCacheOnceRecoverFault(0, chipFaultInfos, device, getCurFaultCodes)
			convey.So(queryCalls, convey.ShouldEqual, 1)
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{faultCode})
		})
		convey.Convey("recover code absent from DCMI, should remove code", func() {
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			queryCalls := 0
			const faultCode int64 = 0x103
			getCurFaultCodes := func(_ int32) sets.Int64 {
				queryCalls++
				return sets.NewInt64()
			}
			device := &NpuDevice{FaultCodes: []int64{faultCode}}
			chipFaultInfos := []common.DevFaultInfo{{Assertion: common.FaultRecover, EventID: faultCode}}
			SetNewFaultAndCacheOnceRecoverFault(0, chipFaultInfos, device, getCurFaultCodes)
			convey.So(queryCalls, convey.ShouldEqual, 1)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
		})
		convey.Convey("A950 card type, a950 chip fault steps should be applied", func() {
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: CardDropFaultCode},
			}
			device := &NpuDevice{LogicID: logicID}
			classified := ClassifyFaultInfos(faultInfos)
			SetNewFaultAndCacheOnceRecoverFault(logicID, classified[ChipFaultKey], device,
				func(_ int32) sets.Int64 { return sets.NewInt64() })
			convey.So(device.FaultCodes, convey.ShouldContain, CardDropFaultCode)
			convey.So(device.AlarmRaisedTime, convey.ShouldBeGreaterThan, 0)
		})
	})
}

// TestSetNetworkNewFaultAndCacheOnceRecoverFault for test SetNetworkNewFaultAndCacheOnceRecoverFault
func TestSetNetworkNewFaultAndCacheOnceRecoverFault(t *testing.T) {
	convey.Convey("test SetNetworkNewFaultAndCacheOnceRecoverFault", t, func() {
		convey.Convey("device is nil", func() {
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover},
			}
			SetNetworkNewFaultAndCacheOnceRecoverFault(0, faultInfos, nil)
			convey.So(faultInfos, convey.ShouldNotBeNil)

		})
		convey.Convey("SetNetworkNewFaultAndCacheOnceRecoverFault success", func() {
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
			logicID := int32(0)
			eventId0 := int64(0)
			eventId1 := int64(1)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover},
				{Assertion: common.FaultRecover, EventID: eventId1},
				{Assertion: common.FaultOnce, EventID: eventId0},
				{Assertion: common.FaultOccur, EventID: LinkDownFaultCode},
				{Assertion: common.FaultRecover, EventID: LinkDownFaultCode},
				{Assertion: common.FaultOnce, EventID: LinkDownFaultCode},
			}
			device := &NpuDevice{NetworkFaultCodes: []int64{LinkDownFaultCode}}
			expectedNetworkFaultCodes := []int64{LinkDownFaultCode, LinkDownFaultCode}
			expectedRecoverNetworkFaultMapLen := 1
			originNetworkFaultCodes := NetworkFaultCodes
			defer func() { NetworkFaultCodes = originNetworkFaultCodes }()
			NetworkFaultCodes = sets.NewInt64()
			NetworkFaultCodes.Insert(LinkDownFaultCode)
			classified := ClassifyFaultInfos(faultInfos)
			SetNetworkNewFaultAndCacheOnceRecoverFault(logicID, classified[ParameterPlaneFaultKey], device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble, expectedNetworkFaultCodes)
			convey.So(len(recoverNetworkFaultMap[logicID]), convey.ShouldEqual, expectedRecoverNetworkFaultMapLen)
		})
		convey.Convey("A950 card type, a950 parameter plane fault steps should be applied", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: UBOEPortDownCode},
			}
			device := &NpuDevice{LogicID: logicID}
			classified := ClassifyFaultInfos(faultInfos)
			patchSnapshot := gomonkey.ApplyFuncReturn(hccn.GetUBPortsDownSnapshot,
				common.UBPortsDownSnapshot{BondingDownCnt: 1}, nil)
			defer patchSnapshot.Reset()
			SetNetworkNewFaultAndCacheOnceRecoverFault(logicID, classified[ParameterPlaneFaultKey], device)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOESubHealFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOEPortDownCode)
			convey.So(device.NetworkAlarmRaisedTime, convey.ShouldBeGreaterThan, 0)
		})
		convey.Convey("A950 card type recover, should remove precise fault codes when no port down", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBOEPortDownCode},
			}
			device := &NpuDevice{
				LogicID:           logicID,
				NetworkFaultCodes: []int64{UBOEPortDownCode, UBOEPreSeparateFaultCode, UBOESubHealFaultCode},
			}
			classified := ClassifyFaultInfos(faultInfos)
			patchSnapshot := gomonkey.ApplyFuncReturn(hccn.GetUBPortsDownSnapshot,
				common.UBPortsDownSnapshot{BondingDownCnt: common.PortNoDownCount}, nil)
			defer patchSnapshot.Reset()
			SetNetworkNewFaultAndCacheOnceRecoverFault(logicID, classified[ParameterPlaneFaultKey], device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
			convey.So(len(recoverNetworkFaultMap[logicID]), convey.ShouldEqual, 0)
		})
		convey.Convey("A950 card type recover, event not in NetworkFaultCodes should be cached", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBOEPortDownCode},
				{Assertion: common.FaultOnce, EventID: UBOEPortDownCode},
			}
			device := &NpuDevice{LogicID: logicID}
			classified := ClassifyFaultInfos(faultInfos)
			patchSnapshot := gomonkey.ApplyFuncReturn(hccn.GetUBPortsDownSnapshot,
				common.UBPortsDownSnapshot{BondingDownCnt: common.PortNoDownCount}, nil)
			defer patchSnapshot.Reset()
			SetNetworkNewFaultAndCacheOnceRecoverFault(logicID, classified[ParameterPlaneFaultKey], device)
			convey.So(recoverNetworkFaultMap[logicID], convey.ShouldResemble,
				[]int64{UBOEPortDownCode, UBOEPortDownCode})
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})
		convey.Convey("A950 card type recover with port still down, should re-occur precise fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBOEPortDownCode},
			}
			device := &NpuDevice{
				LogicID:           logicID,
				NetworkFaultCodes: []int64{UBOEPortDownCode, UBOEPreSeparateFaultCode, UBOESubHealFaultCode},
			}
			classified := ClassifyFaultInfos(faultInfos)
			patchSnapshot := gomonkey.ApplyFuncReturn(hccn.GetUBPortsDownSnapshot,
				common.UBPortsDownSnapshot{BondingDownCnt: 1}, nil)
			defer patchSnapshot.Reset()
			SetNetworkNewFaultAndCacheOnceRecoverFault(logicID, classified[ParameterPlaneFaultKey], device)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOESubHealFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOEPortDownCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldNotContain, UBOEPreSeparateFaultCode)
		})
	})
}

// TestSetHyperPlaneNewFaultAndCacheOnceRecoverFault for test SetHyperPlaneNewFaultAndCacheOnceRecoverFault
func TestSetHyperPlaneNewFaultAndCacheOnceRecoverFault(t *testing.T) {
	convey.Convey("test SetHyperPlaneNewFaultAndCacheOnceRecoverFault", t, func() {
		convey.Convey("device is nil, should return directly", func() {
			SetHyperPlaneNewFaultAndCacheOnceRecoverFault(0, nil, nil)
			convey.So(len(recoverFaultMap), convey.ShouldEqual, 0)
		})
		convey.Convey("base card type with empty steps, should not modify device", func() {
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: UBPortDownCode},
			}
			device := &NpuDevice{LogicID: logicID}
			classified := ClassifyFaultInfos(faultInfos)
			SetHyperPlaneNewFaultAndCacheOnceRecoverFault(logicID, classified[HyperPlaneFaultKey], device)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
		})
		convey.Convey("A950 card type occur, should only add port down code, not separate fault code", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: UBPortDownCode},
			}
			device := &NpuDevice{LogicID: logicID}
			classified := ClassifyFaultInfos(faultInfos)
			SetHyperPlaneNewFaultAndCacheOnceRecoverFault(logicID, classified[HyperPlaneFaultKey], device)
			convey.So(device.FaultCodes, convey.ShouldContain, UBPortDownCode)
			convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
		})
		convey.Convey("A950 card type recover, should remove precise fault codes when no port down", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBPortDownCode},
			}
			device := &NpuDevice{
				LogicID:    logicID,
				FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode, UBSubHealFaultCode},
			}
			classified := ClassifyFaultInfos(faultInfos)
			patchSnapshot := gomonkey.ApplyFuncReturn(hccn.GetUBPortsDownSnapshot,
				common.UBPortsDownSnapshot{UBDownCnt: common.PortNoDownCount}, nil)
			defer patchSnapshot.Reset()
			SetHyperPlaneNewFaultAndCacheOnceRecoverFault(logicID, classified[HyperPlaneFaultKey], device)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
			convey.So(len(recoverFaultMap[logicID]), convey.ShouldEqual, 0)
		})
		convey.Convey("A950 card type recover with port still down, should delay separate fault "+
			"within the report window", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			ubFaultRecoverTime = 0
			logicID := int32(0)
			faultInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBPortDownCode},
			}
			device := &NpuDevice{
				LogicID:    logicID,
				FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode, UBSubHealFaultCode},
			}
			classified := ClassifyFaultInfos(faultInfos)
			patchSnapshot := gomonkey.ApplyFuncReturn(hccn.GetUBPortsDownSnapshot,
				common.UBPortsDownSnapshot{UBDownCnt: 1}, nil)
			defer patchSnapshot.Reset()
			SetHyperPlaneNewFaultAndCacheOnceRecoverFault(logicID, classified[HyperPlaneFaultKey], device)
			convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			convey.So(device.FaultCodes, convey.ShouldContain, UBPortDownCode)
			convey.So(ubFaultRecoverTime, convey.ShouldBeGreaterThan, 0)
		})
	})
}

// TestA950HyperPlaneNewOverallFaultModify for test a950HyperPlaneNewOverallFaultModify
func TestA950HyperPlaneNewOverallFaultModify(t *testing.T) {
	convey.Convey("test a950HyperPlaneNewOverallFaultModify", t, func() {
		convey.Convey("A950 checks the original fault code without querying ports", func() {
			previous := ParamOption.RealCardType
			defer func() { ParamOption.RealCardType = previous }()
			ParamOption.RealCardType = Ascend910A5
			queried := false
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports, func(int32) ([]common.UBPort, error) {
				queried = true
				return nil, nil
			})
			defer patch.Reset()
			devices := []*NpuDevice{{FaultCodes: []int64{UBPortDownCode}}}
			convey.So(isHyperPlaneOverallFault(devices), convey.ShouldBeTrue)
			convey.So(queried, convey.ShouldBeFalse)
		})

		convey.Convey("first cycle with partial devices having the fault, should keep pending "+
			"and not report separate fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			// simulate 8 cards, only 4 cards' 8603 fault is processed in the first cycle
			curTime := time.Now().UnixMilli()
			devices := make([]*NpuDevice, 0, 8)
			for i := 0; i < 4; i++ {
				devices = append(devices, &NpuDevice{
					LogicID:      int32(i),
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				})
			}
			for i := 4; i < 8; i++ {
				devices = append(devices, &NpuDevice{LogicID: int32(i)})
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			for i := 0; i < 4; i++ {
				convey.So(devices[i].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
				convey.So(devices[i].FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
			}
		})
		convey.Convey("second cycle with still not all devices having the fault, should promote "+
			"to separate fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := []*NpuDevice{
				{
					LogicID:      0,
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				},
				{LogicID: 1},
			}
			// first cycle: only records the fault
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			// second cycle: the fault was already reported in the previous cycle, promote it
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
			convey.So(devices[0].FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
		})
		convey.Convey("all devices have the fault, should convert to sub heal fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := make([]*NpuDevice, 0, 8)
			for i := 0; i < 8; i++ {
				devices = append(devices, &NpuDevice{
					LogicID:      int32(i),
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				})
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			for _, device := range devices {
				convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
		})
		convey.Convey("fault recovered then re-occurred, should also be delayed by one cycle", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := []*NpuDevice{
				{
					LogicID:      0,
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				},
				{LogicID: 1},
			}
			// first cycle: records the fault
			a950HyperPlaneNewOverallFaultModify(devices)
			// fault recovered, the confirm flag should be cleared
			devices[0].FaultCodes = []int64{}
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(ubPortDownConfirmedMap[devices[0].LogicID], convey.ShouldBeFalse)
			// fault re-occurred, should be delayed by one cycle again
			devices[0].FaultCodes = []int64{UBPortDownCode}
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
		})
		convey.Convey("already promoted separate fault should convert to sub heal fault when all "+
			"devices have the fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := make([]*NpuDevice, 0, 8)
			for i := 0; i < 8; i++ {
				faultCodes := []int64{UBPortDownCode}
				if i == 0 {
					faultCodes = append(faultCodes, UBSeparateFaultCode)
				}
				devices = append(devices, &NpuDevice{
					LogicID:      int32(i),
					FaultCodes:   faultCodes,
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				})
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			for _, device := range devices {
				convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
		})
		convey.Convey("within fault recover report window, should not promote to separate fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = map[int32]bool{0: true}
			ubFaultRecoverTime = time.Now().Unix()
			curTime := time.Now().UnixMilli()
			devices := []*NpuDevice{
				{
					LogicID:      0,
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				},
				{LogicID: 1},
			}
			// the fault was already confirmed in a previous cycle, but the device is in the
			// report window after fault recovery, so promotion should be blocked
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
		})
		convey.Convey("report window expired, should promote to separate fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = map[int32]bool{0: true}
			ubFaultRecoverTime = time.Now().Unix() - UBSeparateFaultReportWindow - 1
			curTime := time.Now().UnixMilli()
			devices := []*NpuDevice{
				{
					LogicID:      0,
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				},
				{LogicID: 1},
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
		})
		convey.Convey("fault fully recovered after report window, should clear the window cache", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = map[int32]bool{0: true}
			ubFaultRecoverTime = time.Now().Unix()
			devices := []*NpuDevice{
				{LogicID: 0},
				{LogicID: 1},
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(ubFaultRecoverTime, convey.ShouldEqual, 0)
			convey.So(ubPortDownConfirmedMap[0], convey.ShouldBeFalse)
		})
		convey.Convey("switch fault during recover window, should reset the stale window on "+
			"sub-health conversion", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = map[int32]bool{0: true, 1: true}
			// window anchored before the switch fault and already expired
			ubFaultRecoverTime = time.Now().Unix() - UBSeparateFaultReportWindow - 1
			curTime := time.Now().UnixMilli()
			devices := []*NpuDevice{
				{
					LogicID:      0,
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				},
				{
					LogicID:      1,
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				},
			}
			// all devices have the port down fault, switch fault converts it to 0002 sub-health
			// and resets the stale window, so the staggered port recovery after the switch
			// fault is protected by a fresh window anchored at its own first recovery
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
			convey.So(devices[1].FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
			convey.So(ubFaultRecoverTime, convey.ShouldEqual, 0)
		})
		convey.Convey("single device dropped by CardDrop flag, other devices should convert to sub heal", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := make([]*NpuDevice, 0, 8)
			for i := 0; i < 8; i++ {
				device := &NpuDevice{
					LogicID:      int32(i),
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				}
				if i == 0 {
					// the resetting device is dropped, it can not report its UB port status
					device.FaultCodes = []int64{CardDropFaultCode}
					device.FaultTimeMap = map[int64]int64{CardDropFaultCode: curTime}
					device.CardDrop = true
				}
				devices = append(devices, device)
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			for i := 1; i < 8; i++ {
				convey.So(devices[i].FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
				convey.So(devices[i].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
			convey.So(devices[0].FaultCodes, convey.ShouldContain, CardDropFaultCode)
		})
		convey.Convey("single device dropped by fault code only, other devices should convert to sub heal", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := make([]*NpuDevice, 0, 8)
			for i := 0; i < 8; i++ {
				device := &NpuDevice{
					LogicID:      int32(i),
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				}
				if i == 0 {
					// the CardDrop flag is rebuilt every cycle, the fault code is the persistent evidence
					device.FaultCodes = []int64{CardDropFaultCode}
					device.FaultTimeMap = map[int64]int64{CardDropFaultCode: curTime}
				}
				devices = append(devices, device)
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			for i := 1; i < 8; i++ {
				convey.So(devices[i].FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
				convey.So(devices[i].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
		})
		convey.Convey("all devices are dropped, should not be a node level fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			devices := []*NpuDevice{
				{LogicID: 0, CardDrop: true, FaultCodes: []int64{CardDropFaultCode}},
				{LogicID: 1, CardDrop: true, FaultCodes: []int64{CardDropFaultCode}},
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			for _, device := range devices {
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
			convey.So(ubFaultRecoverTime, convey.ShouldEqual, 0)
		})
		convey.Convey("dropped device should not get sub heal fault and can be separated later", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := make([]*NpuDevice, 0, 8)
			for i := 0; i < 8; i++ {
				device := &NpuDevice{
					LogicID:      int32(i),
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				}
				if i == 0 {
					device.FaultCodes = []int64{CardDropFaultCode}
					device.FaultTimeMap = map[int64]int64{CardDropFaultCode: curTime}
					device.CardDrop = true
				}
				devices = append(devices, device)
			}
			// the resetting device must not be given a sub heal fault code it can not recover from
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
			for i := 1; i < 8; i++ {
				convey.So(devices[i].FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
			}
			// the device recovers and then has a single device UB port down fault
			devices[0].CardDrop = false
			devices[0].FaultCodes = Int64Tool.Remove(devices[0].FaultCodes, CardDropFaultCode)
			devices[0].FaultCodes = append(devices[0].FaultCodes, UBPortDownCode)
			for i := 1; i < 8; i++ {
				devices[i].FaultCodes = []int64{}
				devices[i].FaultTimeMap = map[int64]int64{}
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			a950HyperPlaneNewOverallFaultModify(devices)
			convey.So(devices[0].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
		})
		convey.Convey("dropped device with UB port down fault should still get sub heal fault", func() {
			ParamOption.RealCardType = Ascend910A5
			defer func() { ParamOption = Option{} }()
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			curTime := time.Now().UnixMilli()
			devices := make([]*NpuDevice, 0, 8)
			for i := 0; i < 8; i++ {
				device := &NpuDevice{
					LogicID:      int32(i),
					FaultCodes:   []int64{UBPortDownCode},
					FaultTimeMap: map[int64]int64{UBPortDownCode: curTime},
				}
				if i == 0 {
					// the device reported its UB port status before it dropped
					device.FaultCodes = []int64{UBPortDownCode, CardDropFaultCode}
					device.FaultTimeMap = map[int64]int64{UBPortDownCode: curTime, CardDropFaultCode: curTime}
					device.CardDrop = true
				}
				devices = append(devices, device)
			}
			a950HyperPlaneNewOverallFaultModify(devices)
			for _, device := range devices {
				convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
			}
			// 8603 is the only recovery path of the sub heal fault code, it must be kept
			convey.So(devices[0].FaultCodes, convey.ShouldContain, UBPortDownCode)
		})
	})
}

// TestDelOnceRecoverFault for test DelOnceRecoverFault
func TestDelOnceRecoverFault(t *testing.T) {
	convey.Convey("test DelOnceRecoverFault", t, func() {
		convey.Convey("DelOnceRecoverFault success", func() {
			faultCodes := []int64{1}
			networkFaultCodes := []int64{LinkDownFaultCode}
			logicId := int32(0)
			expectedNum := 0
			device := &NpuDevice{LogicID: logicId, FaultCodes: faultCodes, NetworkFaultCodes: networkFaultCodes}
			recoverFaultMap = map[int32][]int64{
				logicId: faultCodes,
			}
			recoverNetworkFaultMap = map[int32][]int64{
				logicId: networkFaultCodes,
			}
			groupDevice := map[string][]*NpuDevice{
				"test": {device},
			}
			DelOnceRecoverFault(groupDevice)
			convey.So(len(device.FaultCodes), convey.ShouldEqual, expectedNum)
			convey.So(len(recoverFaultMap), convey.ShouldEqual, expectedNum)
			convey.So(len(device.NetworkFaultCodes), convey.ShouldEqual, expectedNum)
			convey.So(len(recoverNetworkFaultMap), convey.ShouldEqual, expectedNum)
		})
	})
}

// TestDelOnceFrequencyFault for test TestDelOnceFrequencyFault
func TestDelOnceFrequencyFault(t *testing.T) {
	convey.Convey("test DelOnceFrequencyFault", t, func() {
		convey.Convey("DelOnceFrequencyFault success", func() {
			logicId := int32(0)
			frequencyValue := []int64{3, 5, 6}
			eventId := "80C98008"
			result := 0
			faultFrequencyCache := &FaultFrequencyCache{
				Frequency: map[int32][]int64{
					logicId: frequencyValue,
				},
			}
			faultFrequencyMap = map[string]*FaultFrequencyCache{
				eventId: faultFrequencyCache,
			}
			recoverFaultFrequencyMap = map[int32]sets.String{
				logicId: sets.NewString(eventId),
			}
			DelOnceFrequencyFault()
			convey.So(len(faultFrequencyMap[eventId].Frequency[logicId]), convey.ShouldEqual, result)
			convey.So(len(recoverFaultFrequencyMap), convey.ShouldEqual, result)
		})
	})
}

// TestDoSaveDevFaultInfo for test DoSaveDevFaultInfo
func TestDoSaveDevFaultInfo(t *testing.T) {
	convey.Convey("test DoSaveDevFaultInfo", t, func() {
		convey.Convey("DoSaveDevFaultInfo success", func() {
			expectedNum0 := 0
			expectedNum1 := 1
			eventId := int64(1)
			patch := gomonkey.ApplyGlobalVar(&devFaultInfoMap, make(map[int32][]common.DevFaultInfo, GeneralMapSize))
			defer patch.Reset()
			DoSaveDevFaultInfo(common.DevFaultInfo{}, false)
			convey.So(len(devFaultInfoMap), convey.ShouldEqual, expectedNum0)
			DoSaveDevFaultInfo(common.DevFaultInfo{EventID: eventId}, false)
			convey.So(len(devFaultInfoMap), convey.ShouldEqual, expectedNum1)
		})
	})
}

// TestTakeOutDevFaultInfo for test TakeOutDevFaultInfo
func TestTakeOutDevFaultInfo(t *testing.T) {
	convey.Convey("test TakeOutDevFaultInfo", t, func() {
		convey.Convey("TakeOutDevFaultInfo success", func() {
			expectedNum := 0
			eventId := int64(1)
			logicId := int32(0)
			patch := gomonkey.ApplyGlobalVar(&devFaultInfoMap, make(map[int32][]common.DevFaultInfo, GeneralMapSize))
			defer patch.Reset()
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, expectedNum)
			testInfo := []common.DevFaultInfo{{EventID: eventId}}
			devFaultInfoMap[logicId] = testInfo
			convey.So(GetAndCleanFaultInfo()[logicId], convey.ShouldResemble, testInfo)
			convey.So(len(devFaultInfoMap[logicId]), convey.ShouldEqual, expectedNum)
		})
	})
}

// TestGetNetworkFaultTypeByCode for test GetNetworkFaultTypeByCode
func TestGetNetworkFaultTypeByCode(t *testing.T) {
	convey.Convey("test GetNetworkFaultTypeByCode", t, func() {
		faultCodes := []int64{LinkDownFaultCode}
		testFaultCode := int64(1)
		convey.Convey("fault type NormalNetwork", func() {
			convey.So(GetNetworkFaultTypeByCode(nil), convey.ShouldEqual, NormalNetwork)
		})
		convey.Convey("fault type NotHandleFault", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				NotHandleFaultNetworkCodes: faultCodes,
				NotHandleFaultCodes:        []int64{testFaultCode},
			})
			defer mockFaultTypeCode.Reset()
			convey.So(GetNetworkFaultTypeByCode(faultCodes), convey.ShouldEqual, NotHandleFault)
		})
		convey.Convey("fault type SeparateNPU", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				SeparateNPUNetworkCodes: faultCodes,
				NotHandleFaultCodes:     []int64{testFaultCode},
			})
			defer mockFaultTypeCode.Reset()
			convey.So(GetNetworkFaultTypeByCode(faultCodes), convey.ShouldEqual, SeparateNPU)
		})
		convey.Convey("fault type PreSeparateNPU", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				PreSeparateNPUNetworkCodes: faultCodes,
				NotHandleFaultCodes:        []int64{testFaultCode},
			})
			defer mockFaultTypeCode.Reset()
			convey.So(GetNetworkFaultTypeByCode(faultCodes), convey.ShouldEqual, PreSeparateNPU)
		})
		convey.Convey("fault type SubHealthFault", func() {
			subHealthFaultCodes := []int64{UBOESubHealFaultCode}
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{
				SubHealthFaultNetworkCodes: subHealthFaultCodes,
				NotHandleFaultCodes:        []int64{testFaultCode},
			})
			defer mockFaultTypeCode.Reset()
			convey.So(GetNetworkFaultTypeByCode(subHealthFaultCodes), convey.ShouldEqual, SubHealthFault)
		})
		convey.Convey("empty rules use the default fault type", func() {
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{})
			defer mockFaultTypeCode.Reset()
			convey.So(GetNetworkFaultTypeByCode(faultCodes), convey.ShouldEqual, PreSeparateNPU)
		})
	})
}

func TestNetworkFaultTypeUsesLoadedRulesWithoutReadingFile(t *testing.T) {
	faultTypeCodeLock.Lock()
	oldFaultTypeCode := faultTypeCode
	faultTypeCodeLock.Unlock()
	t.Cleanup(func() {
		faultTypeCodeLock.Lock()
		faultTypeCode = oldFaultTypeCode
		faultTypeCodeLock.Unlock()
	})

	faultCodeFormatMapLock.Lock()
	oldFormatMap := faultCodeFormatMap
	faultCodeFormatMap = make(map[int64]string)
	faultCodeFormatMapLock.Unlock()
	t.Cleanup(func() {
		faultCodeFormatMapLock.Lock()
		faultCodeFormatMap = oldFormatMap
		faultCodeFormatMapLock.Unlock()
	})

	if err := LoadFaultCode([]byte(`{"SeparateNPUNetworkCodes":["81078603"]}`)); err != nil {
		t.Fatal(err)
	}
	if err := LoadFaultCode([]byte("{")); err == nil {
		t.Fatal("invalid fault configuration unexpectedly succeeded")
	}
	loadCalls := 0
	patch := gomonkey.ApplyFunc(utils.LoadFile, func(string) ([]byte, error) {
		loadCalls++
		return nil, errors.New("unexpected file read")
	})
	defer patch.Reset()

	if got := GetNetworkFaultTypeByCode([]int64{LinkDownFaultCode}); got != SeparateNPU {
		t.Fatalf("network fault type = %s, want %s", got, SeparateNPU)
	}
	if loadCalls != 0 {
		t.Fatalf("network fault classification read the local file %d times", loadCalls)
	}
}

// TestDevFaultInfoBasedTimeAscendLen for test DevFaultInfoBasedTimeAscend.Len
func TestDevFaultInfoBasedTimeAscendLen(t *testing.T) {
	convey.Convey("test DevFaultInfoBasedTimeAscend.Len success", t, func() {
		devFault := []common.DevFaultInfo{{}}
		convey.So(DevFaultInfoBasedTimeAscend(devFault).Len(), convey.ShouldEqual, len(devFault))
	})
}

// TestDevFaultInfoBasedTimeAscendSwap for test DevFaultInfoBasedTimeAscend.Swap
func TestDevFaultInfoBasedTimeAscendSwap(t *testing.T) {
	convey.Convey("test DevFaultInfoBasedTimeAscend.Swap success", t, func() {
		devFault := DevFaultInfoBasedTimeAscend([]common.DevFaultInfo{{EventID: 0}, {EventID: 1}})
		iKey, jKey := 0, 1
		if len(devFault) > iKey && len(devFault) > jKey {
			expectIVal, expectJVal := devFault[jKey], devFault[iKey]
			devFault.Swap(iKey, jKey)
			convey.So(devFault[iKey], convey.ShouldResemble, expectIVal)
			convey.So(devFault[jKey], convey.ShouldResemble, expectJVal)
		}
	})
}

// TestDevFaultInfoBasedTimeAscendLess for test DevFaultInfoBasedTimeAscend.Less
func TestDevFaultInfoBasedTimeAscendLess(t *testing.T) {
	convey.Convey("test DevFaultInfoBasedTimeAscend.Less success", t, func() {
		devFault := DevFaultInfoBasedTimeAscend([]common.DevFaultInfo{{AlarmRaisedTime: 0}, {AlarmRaisedTime: 1}})
		iKey, jKey := 0, 1
		convey.So(devFault.Less(iKey, jKey), convey.ShouldBeTrue)
	})
}

// TestQueryManuallyFaultInfoByLogicID for test QueryManuallyFaultInfoByLogicID
func TestQueryManuallyFaultInfoByLogicID(t *testing.T) {
	convey.Convey("test QueryManuallyFaultInfoByLogicID", t, func() {
		convey.Convey("test valid logicID", func() {
			logicID := int32(10)
			_, ok := manuallySeparateNpuMap[logicID]
			convey.So(QueryManuallyFaultInfoByLogicID(logicID), convey.ShouldEqual, ok)
		})
		convey.Convey("test invalid logicID", func() {
			logicID := int32(20)
			convey.So(QueryManuallyFaultInfoByLogicID(logicID), convey.ShouldBeFalse)
		})
	})
}

// TestSetManuallyFaultNPUHandled for test SetManuallyFaultNPUHandled
func TestSetManuallyFaultNPUHandled(t *testing.T) {
	convey.Convey("test SetManuallyFaultNPUHandled success", t, func() {
		logicId := int32(0)
		manuallySeparateNpuMap = map[int32]ManuallyFaultInfo{logicId: {FirstHandle: true}}
		expectVal := map[int32]ManuallyFaultInfo{logicId: {FirstHandle: false}}
		SetManuallyFaultNPUHandled()
		convey.So(manuallySeparateNpuMap, convey.ShouldResemble, expectVal)
	})
}

// TestCollectEachFaultEvent for test collectEachFaultEvent
func TestCollectEachFaultEvent(t *testing.T) {
	convey.Convey("test collectEachFaultEvent success", t, func() {
		logicID := int32(0)
		linkDownFaultTimeout := int64(30)
		linkDownRecoverTimeout := int64(60)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				FaultDuration: FaultDuration{
					FaultTimeout:   linkDownFaultTimeout,
					RecoverTimeout: linkDownRecoverTimeout,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}
		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur},
			{EventID: CardDropFaultCode, Assertion: common.FaultOccur},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover},
		}
		collectEachFaultEvent(logicID, faultInfos)
		expected1 := 1
		expected2 := 2
		convey.So(len(faultDurationMap), convey.ShouldEqual, expected1)
		convey.So(len(faultDurationMap[linkDownFaultCodeStr].Duration[logicID].FaultEventQueue),
			convey.ShouldEqual, expected2)
	})
}

// TestSortFaultEventsInAscendingOrder for test sortFaultEventsInAscendingOrder
func TestSortFaultEventsInAscendingOrder(t *testing.T) {
	convey.Convey("test sortFaultEventsInAscendingOrder success", t, func() {
		logicID := int32(0)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		CardDropFaultCodeStr := FormatFaultCodeHex(CardDropFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
			CardDropFaultCodeStr: {
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  SeparateNPU,
				},
			},
		}
		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 4},
			{EventID: CardDropFaultCode, Assertion: common.FaultRecover, AlarmRaisedTime: 3},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover, AlarmRaisedTime: 1},
			{EventID: CardDropFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 2},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover, AlarmRaisedTime: 9},
		}

		linkDownFaultExpectVal := []common.DevFaultInfo{{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
			AlarmRaisedTime: 1}, {EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 4}, {
			EventID: LinkDownFaultCode, Assertion: common.FaultRecover, AlarmRaisedTime: 9}}

		cardDropFaultExpectVal := []common.DevFaultInfo{{EventID: CardDropFaultCode, Assertion: common.FaultOccur,
			AlarmRaisedTime: 2}, {EventID: CardDropFaultCode, Assertion: common.FaultRecover, AlarmRaisedTime: 3}}

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		sortFaultEventsInAscendingOrder(logicID, CardDropFaultCodeStr)
		convey.So(faultDurationMap[linkDownFaultCodeStr].Duration[logicID].FaultEventQueue, convey.ShouldResemble,
			linkDownFaultExpectVal)
		convey.So(faultDurationMap[CardDropFaultCodeStr].Duration[logicID].FaultEventQueue, convey.ShouldResemble,
			cardDropFaultExpectVal)
	})
}

// TestMergeContinuousElementBasedAssertion for test mergeContinuousElementBasedAssertion
func TestMergeContinuousElementBasedAssertion(t *testing.T) {
	convey.Convey("test deFaultInfo is empty ,merge fault occur continuous assertion failed ,return", t, func() {
		devFaultInfo := &[]common.DevFaultInfo{}
		mergeContinuousElementBasedAssertion(devFaultInfo)
		convey.So(*devFaultInfo, convey.ShouldResemble, []common.DevFaultInfo{})
	})

	convey.Convey("test merge fault occur continuous assertion success", t, func() {
		devFaultInfo := []common.DevFaultInfo{{Assertion: common.FaultOccur}, {Assertion: common.FaultOccur}}
		expectVal := []common.DevFaultInfo{{Assertion: common.FaultOccur}}
		mergeContinuousElementBasedAssertion(&devFaultInfo)
		convey.So(devFaultInfo, convey.ShouldResemble, expectVal)
	})

	convey.Convey("test merge fault recover continuous assertion success", t, func() {
		devFaultInfo := []common.DevFaultInfo{{Assertion: common.FaultRecover}, {Assertion: common.FaultRecover},
			{Assertion: common.FaultRecover}}
		expectVal := []common.DevFaultInfo{{Assertion: common.FaultRecover}}
		mergeContinuousElementBasedAssertion(&devFaultInfo)
		convey.So(devFaultInfo, convey.ShouldResemble, expectVal)
	})

	convey.Convey("test merge mix fault continuous assertion success", t, func() {
		devFaultInfo := []common.DevFaultInfo{{Assertion: common.FaultRecover}, {Assertion: common.FaultRecover},
			{Assertion: common.FaultOccur}, {Assertion: common.FaultOccur}}
		expectVal := []common.DevFaultInfo{{Assertion: common.FaultRecover}, {Assertion: common.FaultOccur}}
		mergeContinuousElementBasedAssertion(&devFaultInfo)
		convey.So(devFaultInfo, convey.ShouldResemble, expectVal)
	})
}

// TestClearFirstEventBasedOnFaultStatus for test clearFirstEventBasedOnFaultStatus
func TestClearFirstEventBasedOnFaultStatus(t *testing.T) {
	convey.Convey("test clearFirstEventBasedOnFaultStatus timeout success", t, func() {
		faultDurationData := FaultDurationData{
			TimeoutStatus: false,
			FaultEventQueue: []common.DevFaultInfo{{
				EventID:         LinkDownFaultCode,
				Assertion:       common.FaultRecover,
				AlarmRaisedTime: 2}, {
				EventID:         LinkDownFaultCode,
				Assertion:       common.FaultOccur,
				AlarmRaisedTime: 4,
			}}}
		expectVal := []common.DevFaultInfo{{
			EventID:         LinkDownFaultCode,
			Assertion:       common.FaultOccur,
			AlarmRaisedTime: 4}}
		clearFirstEventBasedOnFaultStatus(&faultDurationData)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
	})

	convey.Convey("test clearFirstEventBasedOnFaultStatus recover success", t, func() {
		faultDurationData := FaultDurationData{
			TimeoutStatus: true,
			FaultEventQueue: []common.DevFaultInfo{{
				EventID:         LinkDownFaultCode,
				Assertion:       common.FaultOccur,
				AlarmRaisedTime: 2}, {
				EventID:         LinkDownFaultCode,
				Assertion:       common.FaultRecover,
				AlarmRaisedTime: 4,
			}}}
		expectVal := []common.DevFaultInfo{{
			EventID:         LinkDownFaultCode,
			Assertion:       common.FaultRecover,
			AlarmRaisedTime: 4}}
		clearFirstEventBasedOnFaultStatus(&faultDurationData)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
	})
}

// TestCleanFaultQueue for test cleanFaultQueue when fault time status is false
func TestCleanFaultQueueWhenFaultTimeStatusFalse(t *testing.T) {
	convey.Convey("test CleanFaultQueue when fault time status is false", t, func() {
		logicID := int32(0)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		CardDropFaultCodeStr := FormatFaultCodeHex(CardDropFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: false}},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
			CardDropFaultCodeStr: {
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  SeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 165},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover, AlarmRaisedTime: 100},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 150},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 150},
		}
		expectVal := []common.DevFaultInfo{{
			EventID:         LinkDownFaultCode,
			Assertion:       common.FaultOccur,
			AlarmRaisedTime: 150}}

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		convey.So(faultDurationMap[linkDownFaultCodeStr].Duration[logicID].FaultEventQueue,
			convey.ShouldResemble, expectVal)
	})
}

// TestCleanFaultQueue for test cleanFaultQueue when fault time status is true
func TestCleanFaultQueueWhenFaultTimeStatusTrue(t *testing.T) {
	convey.Convey("test CleanFaultQueue when fault time status is true", t, func() {
		logicID := int32(0)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: true,
					FaultEventQueue: []common.DevFaultInfo{}}},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 165},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover, AlarmRaisedTime: 100},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: 150},
		}
		expectVal := []common.DevFaultInfo{{
			EventID:         LinkDownFaultCode,
			Assertion:       common.FaultRecover,
			AlarmRaisedTime: 100}, {
			EventID:         LinkDownFaultCode,
			Assertion:       common.FaultOccur,
			AlarmRaisedTime: 150,
		}}

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		convey.So(faultDurationMap[linkDownFaultCodeStr].Duration[logicID].FaultEventQueue,
			convey.ShouldResemble, expectVal)
	})
}

// TestHandleFaultQueueCase01 for test handleFaultQueue case 01
func TestHandleFaultQueueCase01(t *testing.T) {
	convey.Convey("test handleFaultQueue case 01", t, func() {
		logicID := int32(0)
		alarmRaisedTime50, alarmRaisedTime81, alarmRaisedTime82 := int64(50), int64(81), int64(82)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: alarmRaisedTime50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: alarmRaisedTime81 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: alarmRaisedTime82 * SecondMagnification},
		}
		expectVal := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: alarmRaisedTime50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: alarmRaisedTime81 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: alarmRaisedTime82 * SecondMagnification},
		}

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		handleFaultQueue(logicID, linkDownFaultCodeStr)

		faultDurationData := faultDurationMap[linkDownFaultCodeStr].Duration[logicID]
		faultDurationTime := int64(31)
		convey.So(faultDurationData.TimeoutStatus, convey.ShouldEqual, true)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
		convey.So(faultDurationData.FaultDurationTime, convey.ShouldEqual, faultDurationTime*SecondMagnification)
		convey.So(faultDurationData.FaultRecoverDurationTime, convey.ShouldEqual, 0)
	})
}

// TestHandleFaultQueueCase02 for test handleFaultQueue case 02
func TestHandleFaultQueueCase02(t *testing.T) {
	convey.Convey("test handleFaultQueue case 02", t, func() {
		logicID := int32(0)
		alarmRaisedTime30, alarmRaisedTime50, alarmRaisedTime80 := int64(30), int64(50), int64(80)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {FaultEventQueue: []common.DevFaultInfo{}}},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: alarmRaisedTime50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: alarmRaisedTime80 * SecondMagnification},
		}
		expectVal := make([]common.DevFaultInfo, 0)

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		handleFaultQueue(logicID, linkDownFaultCodeStr)

		faultDurationData := faultDurationMap[linkDownFaultCodeStr].Duration[logicID]
		convey.So(faultDurationData.TimeoutStatus, convey.ShouldEqual, false)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
		convey.So(faultDurationData.FaultDurationTime, convey.ShouldEqual, alarmRaisedTime30*SecondMagnification)
		convey.So(faultDurationData.FaultRecoverDurationTime, convey.ShouldEqual, 0)
	})
}

// TestHandleFaultQueueCase03 for test handleFaultQueue case 03
func TestHandleFaultQueueCase03(t *testing.T) {
	convey.Convey("test handleFaultQueue case 03", t, func() {
		logicID := int32(0)
		alarmRaisedTime50, alarmRaisedTime80, alarmRaisedTime82, alarmRaisedTime112 :=
			int64(50), int64(80), int64(82), int64(112)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: alarmRaisedTime50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: alarmRaisedTime80 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: alarmRaisedTime82 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: alarmRaisedTime112 * SecondMagnification},
		}
		expectVal := make([]common.DevFaultInfo, 0)

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		handleFaultQueue(logicID, linkDownFaultCodeStr)

		alarmRaisedTime30 := int64(30)
		faultDurationData := faultDurationMap[linkDownFaultCodeStr].Duration[logicID]
		convey.So(faultDurationData.TimeoutStatus, convey.ShouldEqual, false)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
		convey.So(faultDurationData.FaultDurationTime, convey.ShouldEqual, alarmRaisedTime30*SecondMagnification)
		convey.So(faultDurationData.FaultRecoverDurationTime, convey.ShouldEqual, 0)
	})
}

// TestHandleFaultQueueCase04 for test handleFaultQueue case 04
func TestHandleFaultQueueCase04(t *testing.T) {
	convey.Convey("test handleFaultQueue case 04", t, func() {
		logicID := int32(0)
		alarmRaisedTime50, AlarmRaisedTime110 := int64(50), int64(110)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: true}},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: alarmRaisedTime50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: AlarmRaisedTime110 * SecondMagnification},
		}
		expectVal := make([]common.DevFaultInfo, 0)

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		handleFaultQueue(logicID, linkDownFaultCodeStr)

		alarmRaisedTime60 := int64(60)
		faultDurationData := faultDurationMap[linkDownFaultCodeStr].Duration[logicID]
		convey.So(faultDurationData.TimeoutStatus, convey.ShouldEqual, true)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
		convey.So(faultDurationData.FaultDurationTime, convey.ShouldEqual, 0)
		convey.So(faultDurationData.FaultRecoverDurationTime, convey.ShouldEqual, alarmRaisedTime60*SecondMagnification)
	})
}

// TestHandleFaultQueueCase05 for test handleFaultQueue case 05
func TestHandleFaultQueueCase05(t *testing.T) {
	convey.Convey("test handleFaultQueue case 05", t, func() {
		logicID := int32(0)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		AlarmRaisedTime50, AlarmRaisedTime111, AlarmRaisedTime112 := int64(50), int64(111), int64(112)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: true}},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: AlarmRaisedTime50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: AlarmRaisedTime111 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: AlarmRaisedTime112 * SecondMagnification},
		}
		expectVal := make([]common.DevFaultInfo, 0)

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		handleFaultQueue(logicID, linkDownFaultCodeStr)

		AlarmRaisedTime1, AlarmRaisedTime61 := int64(1), int64(61)
		faultDurationData := faultDurationMap[linkDownFaultCodeStr].Duration[logicID]
		convey.So(faultDurationData.TimeoutStatus, convey.ShouldEqual, false)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
		convey.So(faultDurationData.FaultDurationTime, convey.ShouldEqual,
			AlarmRaisedTime1*SecondMagnification)
		convey.So(faultDurationData.FaultRecoverDurationTime, convey.ShouldEqual,
			AlarmRaisedTime61*SecondMagnification)
	})
}

// TestHandleFaultQueueCase06 for test handleFaultQueue case 06
func TestHandleFaultQueueCase06(t *testing.T) {
	convey.Convey("test handleFaultQueue case 06", t, func() {
		logicID := int32(0)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: true,
					FaultEventQueue: []common.DevFaultInfo{}}},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}
		AlarmRaisedTime50, AlarmRaisedTime111, AlarmRaisedTime142 := int64(50), int64(111), int64(142)
		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: AlarmRaisedTime50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: AlarmRaisedTime111 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: AlarmRaisedTime142 * SecondMagnification},
		}
		expectVal := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: AlarmRaisedTime111 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: AlarmRaisedTime142 * SecondMagnification},
		}

		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownFaultCodeStr)
		cleanFaultQueue(logicID, linkDownFaultCodeStr)
		handleFaultQueue(logicID, linkDownFaultCodeStr)

		faultDurationData := faultDurationMap[linkDownFaultCodeStr].Duration[logicID]
		AlarmRaisedTime31, AlarmRaisedTime61 := int64(31), int64(61)
		convey.So(faultDurationData.TimeoutStatus, convey.ShouldEqual, true)
		convey.So(faultDurationData.FaultEventQueue, convey.ShouldResemble, expectVal)
		convey.So(faultDurationData.FaultDurationTime, convey.ShouldEqual,
			AlarmRaisedTime31*SecondMagnification)
		convey.So(faultDurationData.FaultRecoverDurationTime, convey.ShouldEqual,
			AlarmRaisedTime61*SecondMagnification)
	})
}

// TestResetFaultCustomizationCache for test ResetFaultCustomizationCache
func TestResetFaultCustomizationCache(t *testing.T) {
	convey.Convey("test ResetFaultCustomizationCache success", t, func() {
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			"80E18005": {
				Frequency: make(map[int32][]int64, GeneralMapSize),
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         2,
					FaultHandling: ManuallySeparateNPU,
				},
			},
		}
		faultDurationMap = map[string]*FaultDurationCache{
			"81078603": {
				Duration: make(map[int32]FaultDurationData, GeneralMapSize),
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		expectVal := 0
		ResetFaultCustomizationCache()
		convey.So(len(faultFrequencyMap), convey.ShouldEqual, expectVal)
		convey.So(len(faultDurationMap), convey.ShouldEqual, expectVal)
	})
}

// TestSaveManuallyFaultInfo for test SaveManuallyFaultInfo
func TestSaveManuallyFaultInfo(t *testing.T) {
	convey.Convey("test SaveManuallyFaultInfo", t, func() {
		convey.Convey("test valid logicID", func() {
			manuallySeparateNpuMap = make(map[int32]ManuallyFaultInfo, GeneralMapSize)
			logicID, expectVal := int32(10), 1
			SaveManuallyFaultInfo(logicID)
			convey.So(len(manuallySeparateNpuMap), convey.ShouldEqual, expectVal)
		})
		convey.Convey("test invalid logicID", func() {
			manuallySeparateNpuMap = make(map[int32]ManuallyFaultInfo, GeneralMapSize)
			logicID, expectVal := int32(20), 0
			SaveManuallyFaultInfo(logicID)
			convey.So(len(manuallySeparateNpuMap), convey.ShouldEqual, expectVal)
		})
	})
}

// TestDeleteManuallyFaultInfo for test DeleteManuallyFaultInfo
func TestDeleteManuallyFaultInfo(t *testing.T) {
	convey.Convey("test DeleteManuallyFaultInfo", t, func() {
		convey.Convey("test valid logicID", func() {
			mockMap := gomonkey.ApplyGlobalVar(&manuallySeparateNpuMap, map[int32]ManuallyFaultInfo{
				int32(10): {},
			})
			defer mockMap.Reset()
			logicID, expectVal := int32(10), 0
			DeleteManuallyFaultInfo(logicID)
			convey.So(len(manuallySeparateNpuMap), convey.ShouldEqual, expectVal)
		})
		convey.Convey("test invalid logicID", func() {
			mockMap := gomonkey.ApplyGlobalVar(&manuallySeparateNpuMap, map[int32]ManuallyFaultInfo{
				int32(10): {},
			})
			defer mockMap.Reset()
			logicID, expectVal := int32(20), 1
			DeleteManuallyFaultInfo(logicID)
			convey.So(len(manuallySeparateNpuMap), convey.ShouldEqual, expectVal)
		})
		convey.Convey("test not exist logicID", func() {
			mockMap := gomonkey.ApplyGlobalVar(&manuallySeparateNpuMap, map[int32]ManuallyFaultInfo{
				int32(10): {},
			})
			defer mockMap.Reset()
			logicID, expectVal := int32(11), 1
			DeleteManuallyFaultInfo(logicID)
			convey.So(len(manuallySeparateNpuMap), convey.ShouldEqual, expectVal)
		})
	})
}

// TestValidateFaultFrequencyCustomizationPart1 for test validateFaultFrequencyCustomization
func TestValidateFaultFrequencyCustomizationPart1(t *testing.T) {
	convey.Convey("test validateFaultFrequencyCustomization success", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{"80C98000", "80B78000"},
			FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         3,
				FaultHandling: ManuallySeparateNPU,
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, true)
	})
}

// TestValidateFaultFrequencyCustomizationPart2 for test validateFaultFrequencyCustomization
func TestValidateFaultFrequencyCustomizationPart2(t *testing.T) {
	convey.Convey("test validateFaultFrequencyCustomization failed case1", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{},
			FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         3,
				FaultHandling: ManuallySeparateNPU,
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
	convey.Convey("test validateFaultFrequencyCustomization failed case2", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{"80C98000", "80B78000"},
			FaultFrequency: FaultFrequency{
				TimeWindow:    59,
				Times:         3,
				FaultHandling: ManuallySeparateNPU,
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
	convey.Convey("test validateFaultFrequencyCustomization failed case3", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{"80C98000", "80B78000"},
			FaultFrequency: FaultFrequency{
				TimeWindow:    60,
				Times:         0,
				FaultHandling: ManuallySeparateNPU,
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
	convey.Convey("test validateFaultFrequencyCustomization failed case4", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{"80C98000", "80B78000"},
			FaultFrequency: FaultFrequency{
				TimeWindow:    60,
				Times:         2,
				FaultHandling: "separatesNPU",
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
}

// TestValidateFaultFrequencyCustomizationPart3 for test validateFaultFrequencyCustomization
func TestValidateFaultFrequencyCustomizationPart3(t *testing.T) {
	convey.Convey("test validateFaultFrequencyCustomization success", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{"80C98000", "80B78000"},
			FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         3,
				FaultHandling: SeparateNPU,
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
}

// TestValidateFaultFrequencyCustomizationEscalationMode verifies that the
// validate step accepts any EscalationMode value instead of discarding the whole
// config entry: an invalid value is accepted and later falls back to the derived
// mode during load, an explicit value passes through unchanged (TC-D).
func TestValidateFaultFrequencyCustomizationEscalationMode(t *testing.T) {
	convey.Convey("TC-D: invalid EscalationMode is accepted, config is not discarded", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{"80C98000"},
			FaultFrequency: FaultFrequency{
				TimeWindow:     86400,
				Times:          2,
				FaultHandling:  ManuallySeparateNPU,
				EscalationMode: "invalid-mode",
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, true)
	})
	convey.Convey("TC-D: explicit combined passes validation", t, func() {
		faultFrequencyCustomization := FaultFrequencyCustomization{
			EventId: []string{"80C98000"},
			FaultFrequency: FaultFrequency{
				TimeWindow:     86400,
				Times:          2,
				FaultHandling:  ManuallySeparateNPU,
				EscalationMode: ModeCombined,
			},
		}
		result := validateFaultFrequencyCustomization(&faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, true)
	})
}

// TestLoadFaultFrequencyCustomizationCase1 for test loadFaultFrequencyCustomization
func TestLoadFaultFrequencyCustomizationCase1(t *testing.T) {
	convey.Convey("test loadFaultFrequencyCustomization success case1", t, func() {
		faultCode1 := "80C98000"
		faultCode2 := "80E18005"
		faultFrequencyCustomizations := []FaultFrequencyCustomization{{
			EventId: []string{faultCode1}, FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         2,
				FaultHandling: ManuallySeparateNPU,
			}}, {
			EventId: []string{faultCode2, faultCode1}, FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         3,
				FaultHandling: ManuallySeparateNPU}}}
		expectVal := map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode1): {Frequency: make(map[int32][]int64, common.MaxErrorCodeCount),
				LastFaultTime:        map[int32]int64{},
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:        86400,
					Times:             2,
					ReleaseTimeWindow: MaxReleaseTimeWindow,
					FaultHandling:     ManuallySeparateNPU,
					EscalationMode:    ModeIndependent}},
			strings.ToLower(faultCode2): {Frequency: make(map[int32][]int64, common.MaxErrorCodeCount),
				LastFaultTime:        map[int32]int64{},
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:        86400,
					Times:             3,
					ReleaseTimeWindow: MaxReleaseTimeWindow,
					FaultHandling:     ManuallySeparateNPU,
					EscalationMode:    ModeIndependent}}}
		faultFrequencyMap = make(map[string]*FaultFrequencyCache, common.MaxErrorCodeCount)
		loadFaultFrequencyCustomization(faultFrequencyCustomizations, sets.NewString())
		convey.So(faultFrequencyMap, convey.ShouldResemble, expectVal)
		ResetFaultCustomizationCache()
	})
}

// TestLoadFaultFrequencyCustomizationCase2 for test loadFaultFrequencyCustomization
func TestLoadFaultFrequencyCustomizationCase2(t *testing.T) {
	convey.Convey("test loadFaultFrequencyCustomization success case2", t, func() {
		faultCode1 := "80C98000"
		faultCode2 := "80E18005"
		faultFrequencyCustomizations := []FaultFrequencyCustomization{{
			EventId: []string{faultCode1}, FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         0,
				FaultHandling: ManuallySeparateNPU,
			}}, {
			EventId: []string{faultCode2}, FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         3,
				FaultHandling: ManuallySeparateNPU}}}
		expectVal := map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode2): {Frequency: make(map[int32][]int64, common.MaxErrorCodeCount),
				FaultFrequency: FaultFrequency{
					TimeWindow:        86400,
					Times:             3,
					FaultHandling:     ManuallySeparateNPU,
					ReleaseTimeWindow: MaxReleaseTimeWindow,
					EscalationMode:    ModeIndependent}}}
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode1): {Frequency: make(map[int32][]int64, common.MaxErrorCodeCount),
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         2,
					FaultHandling: ManuallySeparateNPU}},
			strings.ToLower(faultCode2): {Frequency: make(map[int32][]int64, common.MaxErrorCodeCount),
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         3,
					FaultHandling: ManuallySeparateNPU}}}
		loadFaultFrequencyCustomization(faultFrequencyCustomizations, sets.NewString())
		convey.So(faultFrequencyMap, convey.ShouldResemble, expectVal)
		ResetFaultCustomizationCache()
	})
}

// TestLoadFaultFrequencyCustomizationWithEscalationMode for test loadFaultFrequencyCustomization
// deriving the default EscalationMode from durationConfiguredIds
func TestLoadFaultFrequencyCustomizationWithEscalationMode(t *testing.T) {
	convey.Convey("test loadFaultFrequencyCustomization with duration config derives combined", t, func() {
		faultCode := "81078603"
		faultFrequencyCustomizations := []FaultFrequencyCustomization{{
			EventId: []string{faultCode}, FaultFrequency: FaultFrequency{
				TimeWindow:        86400,
				Times:             5,
				FaultHandling:     ManuallySeparateNPU,
				ReleaseTimeWindow: 172800,
			}}}
		durationConfiguredIds := sets.NewString(strings.ToLower(faultCode))
		faultFrequencyMap = make(map[string]*FaultFrequencyCache, common.MaxErrorCodeCount)
		loadFaultFrequencyCustomization(faultFrequencyCustomizations, durationConfiguredIds)
		convey.So(faultFrequencyMap[strings.ToLower(faultCode)].EscalationMode, convey.ShouldEqual, ModeCombined)
		ResetFaultCustomizationCache()
	})
	convey.Convey("test loadFaultFrequencyCustomization without duration config derives independent", t, func() {
		faultCode := "80C98000"
		faultFrequencyCustomizations := []FaultFrequencyCustomization{{
			EventId: []string{faultCode}, FaultFrequency: FaultFrequency{
				TimeWindow:    86400,
				Times:         2,
				FaultHandling: ManuallySeparateNPU,
			}}}
		faultFrequencyMap = make(map[string]*FaultFrequencyCache, common.MaxErrorCodeCount)
		loadFaultFrequencyCustomization(faultFrequencyCustomizations, sets.NewString())
		convey.So(faultFrequencyMap[strings.ToLower(faultCode)].EscalationMode, convey.ShouldEqual, ModeIndependent)
		ResetFaultCustomizationCache()
	})
	convey.Convey("test loadFaultFrequencyCustomization with explicit independent keeps independent", t, func() {
		faultCode := "81078603"
		faultFrequencyCustomizations := []FaultFrequencyCustomization{{
			EventId: []string{faultCode}, FaultFrequency: FaultFrequency{
				TimeWindow:        86400,
				Times:             5,
				FaultHandling:     ManuallySeparateNPU,
				ReleaseTimeWindow: 172800,
				EscalationMode:    ModeIndependent,
			}}}
		durationConfiguredIds := sets.NewString(strings.ToLower(faultCode))
		faultFrequencyMap = make(map[string]*FaultFrequencyCache, common.MaxErrorCodeCount)
		loadFaultFrequencyCustomization(faultFrequencyCustomizations, durationConfiguredIds)
		convey.So(faultFrequencyMap[strings.ToLower(faultCode)].EscalationMode, convey.ShouldEqual, ModeIndependent)
		ResetFaultCustomizationCache()
	})
}

// TestDeriveEscalationMode for test deriveEscalationMode
func TestDeriveEscalationMode(t *testing.T) {
	convey.Convey("test deriveEscalationMode", t, func() {
		durationIds := sets.NewString("81078603")
		convey.Convey("empty mode with duration config derives combined", func() {
			convey.So(deriveEscalationMode("", "81078603", durationIds), convey.ShouldEqual, ModeCombined)
		})
		convey.Convey("empty mode without duration config derives independent", func() {
			convey.So(deriveEscalationMode("", "80C98000", durationIds), convey.ShouldEqual, ModeIndependent)
		})
		convey.Convey("explicit combined with duration config keeps combined", func() {
			convey.So(deriveEscalationMode(ModeCombined, "81078603", durationIds), convey.ShouldEqual, ModeCombined)
		})
		convey.Convey("explicit combined without duration config falls back to independent", func() {
			convey.So(deriveEscalationMode(ModeCombined, "80C98000", durationIds), convey.ShouldEqual, ModeIndependent)
		})
		convey.Convey("explicit independent keeps independent", func() {
			convey.So(deriveEscalationMode(ModeIndependent, "81078603", durationIds), convey.ShouldEqual, ModeIndependent)
		})
		convey.Convey("invalid mode falls back to default derivation", func() {
			convey.So(deriveEscalationMode("invalid", "81078603", durationIds), convey.ShouldEqual, ModeCombined)
			convey.So(deriveEscalationMode("invalid", "80C98000", durationIds), convey.ShouldEqual, ModeIndependent)
		})
	})
}

// TestInsertFrequencyFaultOccurByMode verifies that counting happens only when the
// cached EscalationMode matches the expected mode.
func TestInsertFrequencyFaultOccurByMode(t *testing.T) {
	convey.Convey("test insertFrequencyFaultOccur counts only when mode matches", t, func() {
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			"81078603": {
				Frequency:            make(map[int32][]int64),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency:       FaultFrequency{EscalationMode: ModeCombined},
			},
			"80c98000": {
				Frequency:            make(map[int32][]int64),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency:       FaultFrequency{EscalationMode: ModeIndependent},
			},
		}
		// combined cache + expected independent -> skipped, no count
		insertFrequencyFaultOccur(0, 0x81078603, 1000, ModeIndependent)
		convey.So(len(faultFrequencyMap["81078603"].Frequency[0]), convey.ShouldEqual, 0)
		// independent cache + expected independent -> counted once
		insertFrequencyFaultOccur(0, 0x80c98000, 1000, ModeIndependent)
		convey.So(len(faultFrequencyMap["80c98000"].Frequency[0]), convey.ShouldEqual, 1)
		// no frequency config -> skipped, nothing to count
		insertFrequencyFaultOccur(0, 0x80e18005, 1000, ModeIndependent)
		convey.So(faultFrequencyMap["80e18005"], convey.ShouldBeNil)
		ResetFaultCustomizationCache()
	})
}

// TestInsertFrequencyFaultRecoverByMode verifies that recovery is marked only when
// the cached EscalationMode matches the expected mode.
func TestInsertFrequencyFaultRecoverByMode(t *testing.T) {
	convey.Convey("test insertFrequencyFaultRecover marks recovery only when mode matches", t, func() {
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			"81078603": {
				Frequency:            make(map[int32][]int64),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency:       FaultFrequency{EscalationMode: ModeCombined},
			},
			"80c98000": {
				Frequency:            make(map[int32][]int64),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency:       FaultFrequency{EscalationMode: ModeIndependent},
			},
		}
		// combined cache + expected independent -> skipped, no recover mark
		insertFrequencyFaultRecover(0, 0x81078603, 2000, ModeIndependent)
		convey.So(faultFrequencyMap["81078603"].LastFaultRecoverTime[0], convey.ShouldEqual, int64(0))
		// independent cache + expected independent -> marked
		insertFrequencyFaultRecover(0, 0x80c98000, 2000, ModeIndependent)
		convey.So(faultFrequencyMap["80c98000"].LastFaultRecoverTime[0], convey.ShouldEqual, int64(2000))
		// no frequency config -> skipped
		insertFrequencyFaultRecover(0, 0x80e18005, 2000, ModeIndependent)
		convey.So(faultFrequencyMap["80e18005"], convey.ShouldBeNil)
		ResetFaultCustomizationCache()
	})
}

// TestEscalationModeBaseline pins the current combined-mode behavior before the dual-mode change.
// TC-A01: 81078603 configured with freq+duration, no EscalationMode field.
// - occur does NOT directly count frequency (combined: duration guard skips insert)
// - timeout DOES count frequency once (handleFaultQueue inserts on timeout transition)
func TestEscalationModeBaseline(t *testing.T) {
	convey.Convey("TC-A01 baseline: freq+duration no mode -> combined behavior", t, func() {
		logicID := int32(0)
		linkDownCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		faultFrequencyMap = map[string]*FaultFrequencyCache{
			linkDownCodeStr: {
				Frequency:            make(map[int32][]int64, GeneralMapSize),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  PreSeparateNPU,
					EscalationMode: ModeCombined,
				},
			},
		}
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownCodeStr: {
				Duration: make(map[int32]FaultDurationData, GeneralMapSize),
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		// Step 1: trigger occur -> frequency cache stays 0 (duration guard skips insert)
		device := &NpuDevice{LogicID: logicID}
		occurFaultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: 50 * SecondMagnification},
		}
		baseChipFaultOccur(occurFaultInfos, device)
		convey.So(len(faultFrequencyMap[linkDownCodeStr].Frequency[logicID]), convey.ShouldEqual, 0)

		// Step 2: simulate timeout via handleFaultQueue -> frequency cache becomes 1
		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: 50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: 81 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: 82 * SecondMagnification},
		}
		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownCodeStr)
		cleanFaultQueue(logicID, linkDownCodeStr)
		handleFaultQueue(logicID, linkDownCodeStr)

		convey.So(faultDurationMap[linkDownCodeStr].Duration[logicID].TimeoutStatus, convey.ShouldBeTrue)
		convey.So(len(faultFrequencyMap[linkDownCodeStr].Frequency[logicID]), convey.ShouldEqual, 1)
	})
}

// TestEscalationModeIndependentOccur TC-C01: independent mode, occur directly counts frequency.
func TestEscalationModeIndependentOccur(t *testing.T) {
	convey.Convey("TC-C01: independent mode occur directly counts frequency", t, func() {
		logicID := int32(0)
		linkDownCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		faultFrequencyMap = map[string]*FaultFrequencyCache{
			linkDownCodeStr: {
				Frequency:            make(map[int32][]int64, GeneralMapSize),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  PreSeparateNPU,
					EscalationMode: ModeIndependent,
				},
			},
		}
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownCodeStr: {
				Duration: make(map[int32]FaultDurationData, GeneralMapSize),
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		device := &NpuDevice{LogicID: logicID}
		occurFaultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: 50 * SecondMagnification},
		}
		baseChipFaultOccur(occurFaultInfos, device)
		convey.So(len(faultFrequencyMap[linkDownCodeStr].Frequency[logicID]), convey.ShouldEqual, 1)
	})
}

// TestEscalationModeIndependentTimeout TC-C02: independent mode, timeout does NOT count frequency.
func TestEscalationModeIndependentTimeout(t *testing.T) {
	convey.Convey("TC-C02: independent mode timeout does not count frequency", t, func() {
		logicID := int32(0)
		linkDownCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		faultFrequencyMap = map[string]*FaultFrequencyCache{
			linkDownCodeStr: {
				Frequency:            make(map[int32][]int64, GeneralMapSize),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  PreSeparateNPU,
					EscalationMode: ModeIndependent,
				},
			},
		}
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownCodeStr: {
				Duration: make(map[int32]FaultDurationData, GeneralMapSize),
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}

		faultInfos := []common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: 50 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultRecover,
				AlarmRaisedTime: 81 * SecondMagnification},
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur,
				AlarmRaisedTime: 82 * SecondMagnification},
		}
		collectEachFaultEvent(logicID, faultInfos)
		sortFaultEventsInAscendingOrder(logicID, linkDownCodeStr)
		cleanFaultQueue(logicID, linkDownCodeStr)
		handleFaultQueue(logicID, linkDownCodeStr)

		convey.So(faultDurationMap[linkDownCodeStr].Duration[logicID].TimeoutStatus, convey.ShouldBeTrue)
		convey.So(len(faultFrequencyMap[linkDownCodeStr].Frequency[logicID]), convey.ShouldEqual, 0)
	})
}

// TestEscalationModeFreqOnlyDefaultIndependent TC-A02: freq only, no mode field, occur directly counts.
func TestEscalationModeFreqOnlyDefaultIndependent(t *testing.T) {
	convey.Convey("TC-A02: freq only no mode -> independent, occur directly counts", t, func() {
		logicID := int32(0)
		faultCode := "80C98000"
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode): {
				Frequency:            make(map[int32][]int64, GeneralMapSize),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  ManuallySeparateNPU,
					EscalationMode: ModeIndependent,
				},
			},
		}
		faultDurationMap = make(map[string]*FaultDurationCache)

		eventId, err := strconv.ParseInt(faultCode, Hex, 0)
		convey.So(err, convey.ShouldBeNil)
		device := &NpuDevice{LogicID: logicID}
		occurFaultInfos := []common.DevFaultInfo{
			{EventID: eventId, Assertion: common.FaultOccur, AlarmRaisedTime: 50 * SecondMagnification},
		}
		baseChipFaultOccur(occurFaultInfos, device)
		convey.So(len(faultFrequencyMap[strings.ToLower(faultCode)].Frequency[logicID]),
			convey.ShouldEqual, 1)
	})
}

// TestEscalationModeIndependentEscalationChain verifies the full independent-mode
// escalation chain (TC-C03): each occur counts directly, and once the accumulated
// count reaches Times the fault escalates to the configured FaultHandling level.
func TestEscalationModeIndependentEscalationChain(t *testing.T) {
	convey.Convey("TC-C03: independent mode accumulates occurs and escalates at Times", t, func() {
		logicID := int32(0)
		faultCode := "80C98000"
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode): {
				Frequency:            make(map[int32][]int64, GeneralMapSize),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  PreSeparateNPU,
					EscalationMode: ModeIndependent,
				},
			},
		}
		faultDurationMap = make(map[string]*FaultDurationCache)

		eventId, err := strconv.ParseInt(faultCode, Hex, 0)
		convey.So(err, convey.ShouldBeNil)
		device := &NpuDevice{LogicID: logicID}
		now := time.Now().UnixMilli()

		// first occur: counted once, below Times so no escalation yet
		baseChipFaultOccur([]common.DevFaultInfo{
			{EventID: eventId, Assertion: common.FaultOccur, AlarmRaisedTime: now - 1000},
		}, device)
		convey.So(len(faultFrequencyMap[strings.ToLower(faultCode)].Frequency[logicID]),
			convey.ShouldEqual, 1)
		convey.So(GetFaultTypeFromFaultFrequency(logicID, ChipFaultMode), convey.ShouldEqual, NormalNPU)

		// second occur reaches Times: escalates to the configured level
		baseChipFaultOccur([]common.DevFaultInfo{
			{EventID: eventId, Assertion: common.FaultOccur, AlarmRaisedTime: now},
		}, device)
		convey.So(len(faultFrequencyMap[strings.ToLower(faultCode)].Frequency[logicID]),
			convey.ShouldEqual, 2)
		convey.So(GetFaultTypeFromFaultFrequency(logicID, ChipFaultMode), convey.ShouldEqual, PreSeparateNPU)
	})
}

// TestEscalationModeIndependentRecover verifies that in independent mode a recover
// event records the recover time without consuming an occur count, and an
// occur-recover-occur cycle still accumulates towards escalation (TC-C04).
func TestEscalationModeIndependentRecover(t *testing.T) {
	convey.Convey("TC-C04: independent mode recover records time, does not add count", t, func() {
		logicID := int32(0)
		faultCode := "80C98000"
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode): {
				Frequency:            make(map[int32][]int64, GeneralMapSize),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  PreSeparateNPU,
					EscalationMode: ModeIndependent,
				},
			},
		}
		faultDurationMap = make(map[string]*FaultDurationCache)

		eventId, err := strconv.ParseInt(faultCode, Hex, 0)
		convey.So(err, convey.ShouldBeNil)
		device := &NpuDevice{LogicID: logicID}
		now := time.Now().UnixMilli()

		// occur -> recover: recover only records the recover time, no extra count
		baseChipFaultOccur([]common.DevFaultInfo{
			{EventID: eventId, Assertion: common.FaultOccur, AlarmRaisedTime: now - 2000},
		}, device)
		handleNpuFaultRecover(logicID, device, common.DevFaultInfo{
			EventID: eventId, Assertion: common.FaultRecover, AlarmRaisedTime: now - 1000,
		})
		convey.So(len(faultFrequencyMap[strings.ToLower(faultCode)].Frequency[logicID]),
			convey.ShouldEqual, 1)
		convey.So(faultFrequencyMap[strings.ToLower(faultCode)].LastFaultRecoverTime[logicID],
			convey.ShouldEqual, now-1000)

		// a new occur after recover keeps counting towards escalation
		baseChipFaultOccur([]common.DevFaultInfo{
			{EventID: eventId, Assertion: common.FaultOccur, AlarmRaisedTime: now},
		}, device)
		convey.So(len(faultFrequencyMap[strings.ToLower(faultCode)].Frequency[logicID]),
			convey.ShouldEqual, 2)
		convey.So(GetFaultTypeFromFaultFrequency(logicID, ChipFaultMode), convey.ShouldEqual, PreSeparateNPU)
	})
}

// TestEscalationModeIndependentContinuousCounting verifies that after reaching
// Times the counting continues, each new occur is still recorded and the
// escalation level is maintained (TC-C05).
func TestEscalationModeIndependentContinuousCounting(t *testing.T) {
	convey.Convey("TC-C05: independent mode keeps counting past the threshold", t, func() {
		logicID := int32(0)
		faultCode := "80C98000"
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode): {
				Frequency:            make(map[int32][]int64, GeneralMapSize),
				LastFaultTime:        make(map[int32]int64),
				LastFaultRecoverTime: make(map[int32]int64),
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  PreSeparateNPU,
					EscalationMode: ModeIndependent,
				},
			},
		}
		faultDurationMap = make(map[string]*FaultDurationCache)

		eventId, err := strconv.ParseInt(faultCode, Hex, 0)
		convey.So(err, convey.ShouldBeNil)
		device := &NpuDevice{LogicID: logicID}
		now := time.Now().UnixMilli()

		for i := 0; i < 3; i++ {
			baseChipFaultOccur([]common.DevFaultInfo{
				{EventID: eventId, Assertion: common.FaultOccur, AlarmRaisedTime: now - int64(3-i)*1000},
			}, device)
		}
		convey.So(len(faultFrequencyMap[strings.ToLower(faultCode)].Frequency[logicID]),
			convey.ShouldEqual, 3)
		convey.So(GetFaultTypeFromFaultFrequency(logicID, ChipFaultMode), convey.ShouldEqual, PreSeparateNPU)
	})
}

// TestLoadFaultCustomizationPublishesConsistentMode verifies that a reload publishes
// the duration config and its derived EscalationMode together and carries over runtime state.
func TestLoadFaultCustomizationPublishesConsistentMode(t *testing.T) {
	convey.Convey("reload publishes duration config + derived mode atomically", t, func() {
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		logicID := int32(0)
		linkDownCodeStr := FormatFaultCodeHex(LinkDownFaultCode) // 81078603: freq + duration
		freqOnlyCode := strings.ToLower("80C98000")              // freq only, no duration

		// seed runtime state that must survive the reload
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			linkDownCodeStr: {
				Frequency:            map[int32][]int64{logicID: {50 * SecondMagnification}},
				LastFaultTime:        map[int32]int64{logicID: 50 * SecondMagnification},
				LastFaultRecoverTime: map[int32]int64{},
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  PreSeparateNPU,
					EscalationMode: ModeCombined,
				},
			},
			freqOnlyCode: {
				Frequency:            map[int32][]int64{},
				LastFaultTime:        map[int32]int64{},
				LastFaultRecoverTime: map[int32]int64{},
				FaultFrequency: FaultFrequency{
					TimeWindow:     86400,
					Times:          2,
					FaultHandling:  ManuallySeparateNPU,
					EscalationMode: ModeIndependent,
				},
			},
		}
		faultDurationMap = map[string]*FaultDurationCache{
			linkDownCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {
					TimeoutStatus:     true,
					FaultAlarmTime:    50 * SecondMagnification,
					FaultDurationTime: 40 * SecondMagnification,
				}},
				FaultDuration: FaultDuration{FaultTimeout: 30, RecoverTimeout: 60, FaultHandling: PreSeparateNPU},
			},
		}

		cfg := `{
  "FaultFrequency": [
    {"EventId": ["81078603"], "TimeWindow": 86400, "Times": 2, "FaultHandling": "PreSeparateNPU", "ReleaseTimeWindow": 172800},
    {"EventId": ["80C98000"], "TimeWindow": 86400, "Times": 2, "FaultHandling": "ManuallySeparateNPU"}
  ],
  "FaultDuration": [
    {"EventId": ["81078603"], "FaultTimeout": 30, "RecoverTimeout": 60, "FaultHandling": "PreSeparateNPU"}
  ]
}`
		err := LoadFaultCustomization([]byte(cfg))
		convey.So(err, convey.ShouldBeNil)

		// the published pair is consistent: has duration -> combined, no duration -> independent
		convey.So(faultFrequencyMap[linkDownCodeStr].EscalationMode, convey.ShouldEqual, ModeCombined)
		convey.So(faultFrequencyMap[freqOnlyCode].EscalationMode, convey.ShouldEqual, ModeIndependent)
		// runtime state is carried over, not dropped by the atomic swap
		convey.So(faultFrequencyMap[linkDownCodeStr].Frequency[logicID],
			convey.ShouldResemble, []int64{50 * SecondMagnification})
		convey.So(faultFrequencyMap[freqOnlyCode].Frequency[logicID], convey.ShouldBeEmpty)
		convey.So(faultDurationMap[linkDownCodeStr].Duration[logicID].TimeoutStatus, convey.ShouldBeTrue)
	})
}

// TestLoadFaultCustomizationReloadModeSwitch verifies hot reload of the
// EscalationMode (TC-E01/E02): reloading the same fault code with a different
// explicit mode publishes the new mode, carries over the accumulated frequency
// cache, and makes subsequent occurs behave per the new mode (independent counts
// directly, combined does not).
func TestLoadFaultCustomizationReloadModeSwitch(t *testing.T) {
	convey.Convey("TC-E: reload switches mode and runtime behavior follows", t, func() {
		logicID := int32(0)
		linkDownCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		defer func() { recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize) }()

		independentCfg := `{
  "FaultFrequency": [
    {"EventId": ["81078603"], "TimeWindow": 86400, "Times": 2, "FaultHandling": "PreSeparateNPU", "ReleaseTimeWindow": 172800, "EscalationMode": "independent"}
  ],
  "FaultDuration": [
    {"EventId": ["81078603"], "FaultTimeout": 30, "RecoverTimeout": 60, "FaultHandling": "PreSeparateNPU"}
  ]
}`
		combinedCfg := `{
  "FaultFrequency": [
    {"EventId": ["81078603"], "TimeWindow": 86400, "Times": 2, "FaultHandling": "PreSeparateNPU", "ReleaseTimeWindow": 172800, "EscalationMode": "combined"}
  ],
  "FaultDuration": [
    {"EventId": ["81078603"], "FaultTimeout": 30, "RecoverTimeout": 60, "FaultHandling": "PreSeparateNPU"}
  ]
}`

		err := LoadFaultCustomization([]byte(independentCfg))
		convey.So(err, convey.ShouldBeNil)
		convey.So(faultFrequencyMap[linkDownCodeStr].EscalationMode, convey.ShouldEqual, ModeIndependent)

		// independent mode: occur counts directly
		device := &NpuDevice{LogicID: logicID}
		baseChipFaultOccur([]common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: time.Now().UnixMilli()},
		}, device)
		convey.So(len(faultFrequencyMap[linkDownCodeStr].Frequency[logicID]), convey.ShouldEqual, 1)

		// reload to combined: mode switches, accumulated count survives
		err = LoadFaultCustomization([]byte(combinedCfg))
		convey.So(err, convey.ShouldBeNil)
		convey.So(faultFrequencyMap[linkDownCodeStr].EscalationMode, convey.ShouldEqual, ModeCombined)
		convey.So(len(faultFrequencyMap[linkDownCodeStr].Frequency[logicID]), convey.ShouldEqual, 1)

		// combined mode: occur no longer counts directly
		baseChipFaultOccur([]common.DevFaultInfo{
			{EventID: LinkDownFaultCode, Assertion: common.FaultOccur, AlarmRaisedTime: time.Now().UnixMilli()},
		}, device)
		convey.So(len(faultFrequencyMap[linkDownCodeStr].Frequency[logicID]), convey.ShouldEqual, 1)
	})
}

// TestLoadFaultCustomizationConcurrentReload verifies the merged single-lock
// reload path (build + atomic swap under one lock hold) under concurrent fault
// handling: fault events contending with a reload never deadlock, and a reader
// holding both locks never observes a duration config and a derived
// EscalationMode that disagree. Run with -race to also assert memory safety.
func TestLoadFaultCustomizationConcurrentReload(t *testing.T) {
	convey.Convey("concurrent reload and fault handling stays consistent", t, func() {
		ResetFaultCustomizationCache()
		defer ResetFaultCustomizationCache()

		logicID := int32(1)
		codeStr := FormatFaultCodeHex(LinkDownFaultCode)

		combinedCfg := `{
  "FaultFrequency": [
    {"EventId": ["81078603"], "TimeWindow": 86400, "Times": 2, "FaultHandling": "PreSeparateNPU", "ReleaseTimeWindow": 172800}
  ],
  "FaultDuration": [
    {"EventId": ["81078603"], "FaultTimeout": 30, "RecoverTimeout": 60, "FaultHandling": "PreSeparateNPU"}
  ]
}`
		independentCfg := `{
  "FaultFrequency": [
    {"EventId": ["81078603"], "TimeWindow": 86400, "Times": 2, "FaultHandling": "PreSeparateNPU", "ReleaseTimeWindow": 172800}
  ]
}`

		stop := make(chan struct{})
		inconsistent := make(chan string, 1)
		var wg sync.WaitGroup

		// checker: the published duration/frequency pair must always satisfy the
		// derivation rule (has duration config -> combined, otherwise independent).
		// It takes both locks in the same fixed order as the reload, so it can
		// only ever observe a fully-published pair.
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				faultDurationMapLock.Lock()
				faultFrequencyMapLock.Lock()
				_, hasDuration := faultDurationMap[codeStr]
				if cache, ok := faultFrequencyMap[codeStr]; ok {
					expected := ModeIndependent
					if hasDuration {
						expected = ModeCombined
					}
					if cache.EscalationMode != expected {
						select {
						case inconsistent <- fmt.Sprintf("event %s: EscalationMode=%s, expected %s (hasDuration=%v)",
							codeStr, cache.EscalationMode, expected, hasDuration):
						default:
						}
					}
				}
				faultFrequencyMapLock.Unlock()
				faultDurationMapLock.Unlock()
			}
		}()

		// fault event producers contend on the frequency hot path
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					default:
					}
					insertFrequencyFaultOccur(logicID, LinkDownFaultCode, time.Now().UnixMilli(), ModeIndependent)
				}
			}()
		}

		// a single reloader alternates between the two configs (production
		// serializes reloads through the single configmap poll goroutine)
		wg.Add(1)
		go func() {
			defer wg.Done()
			cfg := combinedCfg
			for {
				select {
				case <-stop:
					return
				default:
				}
				_ = LoadFaultCustomization([]byte(cfg))
				if cfg == combinedCfg {
					cfg = independentCfg
				} else {
					cfg = combinedCfg
				}
			}
		}()

		time.Sleep(100 * time.Millisecond)
		close(stop)
		wg.Wait()

		select {
		case msg := <-inconsistent:
			convey.So(msg, convey.ShouldBeEmpty)
		default:
		}

		// deterministic final state: a reload with duration config publishes combined
		convey.So(LoadFaultCustomization([]byte(combinedCfg)), convey.ShouldBeNil)
		convey.So(faultDurationMap[codeStr], convey.ShouldNotBeNil)
		convey.So(faultFrequencyMap[codeStr].EscalationMode, convey.ShouldEqual, ModeCombined)

		// a reload without duration config publishes independent and drops the duration entry
		convey.So(LoadFaultCustomization([]byte(independentCfg)), convey.ShouldBeNil)
		convey.So(faultDurationMap[codeStr], convey.ShouldBeNil)
		convey.So(faultFrequencyMap[codeStr].EscalationMode, convey.ShouldEqual, ModeIndependent)
	})
}

// TestValidateFaultDurationCustomizationPart1 for test validateFaultDurationCustomization
func TestValidateFaultDurationCustomizationPart1(t *testing.T) {
	convey.Convey("test validateFaultFrequencyCustomization success", t, func() {
		faultFrequencyCustomization := FaultDurationCustomization{
			EventId: []string{"81078603"},
			FaultDuration: FaultDuration{
				FaultTimeout:   30,
				RecoverTimeout: 60,
				FaultHandling:  PreSeparateNPU,
			},
		}
		result := validateFaultDurationCustomization(faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, true)
	})
}

// TestValidateFaultDurationCustomization for test validateFaultDurationCustomization
func TestValidateFaultDurationCustomizationPart2(t *testing.T) {
	convey.Convey("test validateFaultFrequencyCustomization failed case1", t, func() {
		faultFrequencyCustomization := FaultDurationCustomization{
			EventId: []string{},
			FaultDuration: FaultDuration{
				FaultTimeout:   30,
				RecoverTimeout: 60,
				FaultHandling:  PreSeparateNPU,
			},
		}
		result := validateFaultDurationCustomization(faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
	convey.Convey("test validateFaultFrequencyCustomization failed case2", t, func() {
		faultFrequencyCustomization := FaultDurationCustomization{
			EventId: []string{"81078603"},
			FaultDuration: FaultDuration{
				FaultTimeout:   -1,
				RecoverTimeout: 60,
				FaultHandling:  PreSeparateNPU,
			},
		}
		result := validateFaultDurationCustomization(faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
	convey.Convey("test validateFaultFrequencyCustomization failed case3", t, func() {
		faultFrequencyCustomization := FaultDurationCustomization{
			EventId: []string{"81078603"},
			FaultDuration: FaultDuration{
				FaultTimeout:   30,
				RecoverTimeout: -1,
				FaultHandling:  PreSeparateNPU,
			},
		}
		result := validateFaultDurationCustomization(faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
	convey.Convey("test validateFaultFrequencyCustomization failed case4", t, func() {
		faultFrequencyCustomization := FaultDurationCustomization{
			EventId: []string{"81078603"},
			FaultDuration: FaultDuration{
				FaultTimeout:   30,
				RecoverTimeout: 60,
				FaultHandling:  ManuallySeparateNPU,
			},
		}
		result := validateFaultDurationCustomization(faultFrequencyCustomization)
		convey.So(result, convey.ShouldEqual, false)
	})
}

// TestLoadFaultDurationCustomizationCase1 for test loadFaultDurationCustomizationCase1
func TestLoadFaultDurationCustomizationCase1(t *testing.T) {
	convey.Convey("test loadFaultDurationCustomizationCase1 success case1", t, func() {
		faultCode1 := "81078603"
		faultCode2 := "80E0180F"
		faultDurationCustomization := []FaultDurationCustomization{{
			EventId: []string{faultCode1}, FaultDuration: FaultDuration{
				FaultTimeout:   30,
				RecoverTimeout: 60,
				FaultHandling:  PreSeparateNPU,
			}}, {
			EventId: []string{faultCode2, faultCode1}, FaultDuration: FaultDuration{
				FaultTimeout:   120,
				RecoverTimeout: 0,
				FaultHandling:  RestartBusiness}}}
		expectVal := map[string]*FaultDurationCache{
			strings.ToLower(faultCode1): {Duration: make(map[int32]FaultDurationData, common.MaxErrorCodeCount),
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU}},
			strings.ToLower(faultCode2): {Duration: make(map[int32]FaultDurationData, common.MaxErrorCodeCount),
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  RestartBusiness}}}
		faultDurationMap = make(map[string]*FaultDurationCache, common.MaxErrorCodeCount)
		loadFaultDurationCustomization(faultDurationCustomization)
		convey.So(faultDurationMap, convey.ShouldResemble, expectVal)
	})
}

// TestLoadFaultDurationCustomizationCase2 for test loadFaultDurationCustomizationCase1
func TestLoadFaultDurationCustomizationCase2(t *testing.T) {
	convey.Convey("test loadFaultDurationCustomizationCase1 success case2", t, func() {
		faultCode1 := "81078603"
		faultCode2 := "80E0180F"
		faultDurationCustomization := []FaultDurationCustomization{{
			EventId: []string{faultCode1}, FaultDuration: FaultDuration{
				FaultTimeout:   -1,
				RecoverTimeout: 60,
				FaultHandling:  PreSeparateNPU,
			}}, {
			EventId: []string{faultCode2}, FaultDuration: FaultDuration{
				FaultTimeout:   120,
				RecoverTimeout: 0,
				FaultHandling:  RestartBusiness}}}
		expectVal := map[string]*FaultDurationCache{
			strings.ToLower(faultCode2): {Duration: make(map[int32]FaultDurationData, common.MaxErrorCodeCount),
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  RestartBusiness}}}
		faultDurationMap = map[string]*FaultDurationCache{
			strings.ToLower(faultCode1): {Duration: make(map[int32]FaultDurationData, common.MaxErrorCodeCount),
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU}},
			strings.ToLower(faultCode2): {Duration: make(map[int32]FaultDurationData, common.MaxErrorCodeCount),
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  RestartBusiness}}}
		loadFaultDurationCustomization(faultDurationCustomization)
		convey.So(faultDurationMap, convey.ShouldResemble, expectVal)
	})
}

// TestGetMostSeriousFaultType for test getMostSeriousFaultType
func TestGetMostSeriousFaultType(t *testing.T) {
	convey.Convey("test getMostSeriousFaultType success case1", t, func() {
		fautTypes := []string{NotHandleFault, ManuallySeparateNPU}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, ManuallySeparateNPU)
	})
	convey.Convey("test getMostSeriousFaultType success case2", t, func() {
		fautTypes := []string{NotHandleFault, SeparateNPU}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, SeparateNPU)
	})
	convey.Convey("test getMostSeriousFaultType success case3", t, func() {
		fautTypes := []string{NotHandleFault, PreSeparateNPU}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, PreSeparateNPU)
	})
	convey.Convey("test getMostSeriousFaultType success case4", t, func() {
		fautTypes := []string{NotHandleFault, RestartNPU}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, RestartNPU)
	})
	convey.Convey("test getMostSeriousFaultType success case5", t, func() {
		fautTypes := []string{NotHandleFault, FreeRestartNPU}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, FreeRestartNPU)
	})
	convey.Convey("test getMostSeriousFaultType success case6", t, func() {
		fautTypes := []string{NotHandleFault, RestartBusiness}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, RestartBusiness)
	})
	convey.Convey("test getMostSeriousFaultType success case7", t, func() {
		fautTypes := []string{NotHandleFault, RestartRequest}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, RestartRequest)
	})
	convey.Convey("test getMostSeriousFaultType success case8", t, func() {
		fautTypes := []string{NotHandleFault, SubHealthFault}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, SubHealthFault)
	})
	convey.Convey("test getMostSeriousFaultType success case9", t, func() {
		fautTypes := []string{NotHandleFault, NotHandleFault}
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, NotHandleFault)
	})
	convey.Convey("test getMostSeriousFaultType success case10", t, func() {
		fautTypes := make([]string, 0)
		convey.So(getMostSeriousFaultType(fautTypes), convey.ShouldEqual, NormalNPU)
	})
}

// TestGetFaultTypeFromFaultFrequency for test GetFaultTypeFromFaultFrequency
func TestGetFaultTypeFromFaultFrequency(t *testing.T) {
	convey.Convey("test GetFaultTypeFromFaultFrequency success case1", t, func() {
		logicId := int32(0)
		faultCode := "80E18005"
		timeDiff := int64(2000)
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode): {
				Frequency: map[int32][]int64{
					logicId: {time.Now().UnixMilli() - timeDiff},
				},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         3,
					FaultHandling: ManuallySeparateNPU,
				},
			},
		}
		convey.So(GetFaultTypeFromFaultFrequency(logicId, NetworkFaultMode), convey.ShouldEqual, NormalNPU)
	})

	convey.Convey("test GetFaultTypeFromFaultFrequency success case2", t, func() {
		logicId := int32(0)
		faultCode := "80E18005"
		firstTime, secondTime, thirdTime := int64(10000), int64(8000), int64(2000)
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode): {
				Frequency: map[int32][]int64{
					logicId: {time.Now().UnixMilli() - firstTime, time.Now().UnixMilli() - secondTime,
						time.Now().UnixMilli() - thirdTime},
				},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         3,
					FaultHandling: ManuallySeparateNPU,
				},
			},
		}
		manuallySeparateNpuMap = make(map[int32]ManuallyFaultInfo, GeneralMapSize)
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		convey.So(GetFaultTypeFromFaultFrequency(logicId, ChipFaultMode), convey.ShouldEqual, ManuallySeparateNPU)
		convey.So(manuallySeparateNpuMap[logicId].FirstHandle, convey.ShouldEqual, true)
		convey.So(recoverFaultFrequencyMap[logicId].Has(strings.ToLower("80E18005")), convey.ShouldBeTrue)
		ResetFaultCustomizationCache()
	})
}

// TestGetFaultTypeFromFaultFrequencyMultiMatch verifies that when multiple frequency faults match the same
// logic id, all matched fault levels are accumulated instead of being overwritten by the last one.
func TestGetFaultTypeFromFaultFrequencyMultiMatch(t *testing.T) {
	convey.Convey("test GetFaultTypeFromFaultFrequency with multiple matched frequency faults", t, func() {
		logicId := int32(0)
		now := time.Now().UnixMilli()
		manuallyCode := "80e01801"
		restartCode := "8c204e00"
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			manuallyCode: {
				Frequency: map[int32][]int64{logicId: {now}},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         1,
					FaultHandling: ManuallySeparateNPU,
				},
			},
			restartCode: {
				Frequency: map[int32][]int64{logicId: {now}},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         1,
					FaultHandling: RestartBusiness,
				},
			},
		}
		manuallySeparateNpuMap = make(map[int32]ManuallyFaultInfo, GeneralMapSize)
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		convey.So(GetFaultTypeFromFaultFrequency(logicId, ChipFaultMode), convey.ShouldEqual, ManuallySeparateNPU)
		convey.So(manuallySeparateNpuMap[logicId].FirstHandle, convey.ShouldEqual, true)
		ResetFaultCustomizationCache()
	})
}

// TestGetFaultTypeFromFaultDurationPart1 for test GetFaultTypeFromFaultDuration
func TestGetFaultTypeFromFaultDurationPart1(t *testing.T) {
	convey.Convey("test GetFaultTypeFromFaultDuration success part1", t, func() {
		logicId := int32(0)
		faultCode := "80E0180F"
		faultDurationTime := int64(121)
		faultDurationMap = map[string]*FaultDurationCache{
			strings.ToLower(faultCode): {
				Duration: map[int32]FaultDurationData{
					logicId: {
						TimeoutStatus:            true,
						FaultEventQueue:          []common.DevFaultInfo{},
						FaultDurationTime:        faultDurationTime * SecondMagnification,
						FaultRecoverDurationTime: 0,
					},
				},
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  RestartBusiness,
				},
			},
		}
		convey.So(GetFaultTypeFromFaultDuration(logicId, ChipFaultMode), convey.ShouldEqual, RestartBusiness)
	})
}

// TestGetFaultTypeFromFaultDurationPart2 for test GetFaultTypeFromFaultDuration
func TestGetFaultTypeFromFaultDurationPart2(t *testing.T) {
	convey.Convey("test GetFaultTypeFromFaultDuration success part2", t, func() {
		logicId := int32(0)
		faultCode := "81078603"
		faultDurationTime := int64(25)
		faultDurationMap = map[string]*FaultDurationCache{
			strings.ToLower(faultCode): {
				Duration: map[int32]FaultDurationData{
					logicId: {
						TimeoutStatus:            false,
						FaultEventQueue:          []common.DevFaultInfo{},
						FaultDurationTime:        faultDurationTime * SecondMagnification,
						FaultRecoverDurationTime: 0,
					},
				},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
		}
		convey.So(GetFaultTypeFromFaultDuration(logicId, NetworkFaultMode), convey.ShouldEqual, NormalNPU)
	})
}

// TestGetFaultType for test GetFaultType
func TestGetFaultType(t *testing.T) {
	convey.Convey("test GetFaultType success", t, func() {
		logicId := int32(0)
		faultCode := "80E0180F"
		faultCodes := []int64{0x80E0180F, 0x80C98002}
		firstTime, secondTime, thirdTime := int64(10000), int64(8000), int64(2000)
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode): {
				Frequency: map[int32][]int64{
					logicId: {time.Now().UnixMilli() - firstTime, time.Now().UnixMilli() - secondTime,
						time.Now().UnixMilli() - thirdTime},
				},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         3,
					FaultHandling: ManuallySeparateNPU,
				},
			},
		}
		faultDurationTime := int64(121)
		faultDurationMap = map[string]*FaultDurationCache{
			strings.ToLower(faultCode): {
				Duration: map[int32]FaultDurationData{
					logicId: {
						TimeoutStatus:            true,
						FaultEventQueue:          []common.DevFaultInfo{},
						FaultDurationTime:        faultDurationTime * SecondMagnification,
						FaultRecoverDurationTime: 0,
					},
				},
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  RestartBusiness,
				},
			},
		}
		manuallySeparateNpuMap = make(map[int32]ManuallyFaultInfo, GeneralMapSize)
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
		convey.So(GetFaultType(faultCodes, logicId), convey.ShouldEqual, ManuallySeparateNPU)
		convey.So(manuallySeparateNpuMap[logicId].FirstHandle, convey.ShouldEqual, true)
		convey.So(recoverFaultFrequencyMap[logicId].Has(strings.ToLower(faultCode)), convey.ShouldBeTrue)
	})
}

// TestGetFaultTypeFromUpgradeFault for test GetFaultType
func TestGetFaultTypeFromUpgradeFault(t *testing.T) {
	convey.Convey("test TestGetFaultTypeFromUpgradeFault success", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFunc(GetUpgradeFaultLevelAndTime, func(logicId int32, mode string) map[int64]FaultTimeAndLevel {
			res := make(map[int64]FaultTimeAndLevel)
			res[AivBusFaultCode] = FaultTimeAndLevel{FaultLevel: PreSeparateNPU}
			res[AicBusFaultCode] = FaultTimeAndLevel{FaultLevel: ManuallySeparateNPU}
			return res
		})
		faultType := GetFaultType([]int64{}, 0)
		convey.So(ManuallySeparateNPU, convey.ShouldEqual, faultType)
	})
}

// TestGetNetworkFaultType for test GetNetworkFaultType
func TestGetNetworkFaultType(t *testing.T) {
	convey.Convey("test GetNetworkFaultType success", t, func() {
		logicId := int32(0)
		faultCode := "81078603"
		faultCodes := []int64{0x81078603}
		faultDurationTime := int64(31)
		mockFaultVar := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{}).
			ApplyGlobalVar(&faultDurationMap, map[string]*FaultDurationCache{
				strings.ToLower(faultCode): {
					Duration: map[int32]FaultDurationData{
						logicId: {
							TimeoutStatus:            true,
							FaultEventQueue:          []common.DevFaultInfo{},
							FaultDurationTime:        faultDurationTime * SecondMagnification,
							FaultRecoverDurationTime: 0,
						},
					},
					FaultDuration: FaultDuration{
						FaultTimeout:   30,
						RecoverTimeout: 60,
						FaultHandling:  PreSeparateNPU,
					},
				},
			}).
			ApplyGlobalVar(&faultFrequencyMap, map[string]*FaultFrequencyCache{}).
			ApplyGlobalVar(&recoverFaultFrequencyMap, map[int32]sets.String{})

		defer mockFaultVar.Reset()
		convey.So(GetNetworkFaultType(faultCodes, logicId), convey.ShouldEqual, PreSeparateNPU)
	})
}

// TestSetAlarmRaisedTime for test setAlarmRaisedTime
func TestSetAlarmRaisedTime(t *testing.T) {
	alarmRaisedTime := int64(123)
	convey.Convey("test setAlarmRaisedTime success case1", t, func() {
		device := NpuDevice{
			FaultCodes:      []int64{0x80C98002, 0x80C98003},
			AlarmRaisedTime: alarmRaisedTime,
		}
		setAlarmRaisedTime(&device)
		convey.So(device.AlarmRaisedTime, convey.ShouldEqual, alarmRaisedTime)
	})

	convey.Convey("test setAlarmRaisedTime success case2", t, func() {
		device := NpuDevice{
			FaultCodes:      []int64{},
			AlarmRaisedTime: alarmRaisedTime,
		}
		setAlarmRaisedTime(&device)
		convey.So(device.AlarmRaisedTime, convey.ShouldEqual, 0)
	})

	convey.Convey("test setAlarmRaisedTime success case3", t, func() {
		device := NpuDevice{
			FaultCodes:      []int64{0x80C98002},
			AlarmRaisedTime: 0,
		}
		setAlarmRaisedTime(&device)
		convey.So(device.AlarmRaisedTime, convey.ShouldBeGreaterThan, 0)
	})
}

// TestSetNetworkAlarmRaisedTime for test setNetworkAlarmRaisedTime
func TestSetNetworkAlarmRaisedTime(t *testing.T) {
	networkAlarmRaisedTime := int64(125)
	convey.Convey("test setNetworkAlarmRaisedTime success case1", t, func() {
		device := NpuDevice{
			NetworkFaultCodes:      []int64{0x81078603},
			NetworkAlarmRaisedTime: networkAlarmRaisedTime,
		}
		setNetworkAlarmRaisedTime(&device)
		convey.So(device.NetworkAlarmRaisedTime, convey.ShouldEqual, networkAlarmRaisedTime)
	})

	convey.Convey("test setNetworkAlarmRaisedTime success case2", t, func() {
		device := NpuDevice{
			NetworkFaultCodes:      []int64{},
			NetworkAlarmRaisedTime: networkAlarmRaisedTime,
		}
		setNetworkAlarmRaisedTime(&device)
		convey.So(device.NetworkAlarmRaisedTime, convey.ShouldEqual, 0)
	})

	convey.Convey("test setNetworkAlarmRaisedTime success case3", t, func() {
		device := NpuDevice{
			NetworkFaultCodes:      []int64{0x81078603},
			NetworkAlarmRaisedTime: 0,
		}
		setNetworkAlarmRaisedTime(&device)
		convey.So(device.NetworkAlarmRaisedTime, convey.ShouldBeGreaterThan, 0)
	})
}

// TestGetChangedDevFaultInfo for test GetChangedDevFaultInfo
func TestGetChangedDevFaultInfo(t *testing.T) {
	convey.Convey("test GetChangedDevFaultInfo when device is nil", t, func() {
		oldErrCodes := make([]int64, 0)
		newErrCodes := []int64{0x81078603}
		devFaultInfos := GetChangedDevFaultInfo(nil, oldErrCodes, newErrCodes)
		convey.So(len(devFaultInfos), convey.ShouldEqual, 0)
	})
	convey.Convey("test GetChangedDevFaultInfo success case1", t, func() {
		device := NpuDevice{LogicID: 0}
		oldErrCodes := make([]int64, 0)
		newErrCodes := []int64{0x81078603}
		devFaultInfos := GetChangedDevFaultInfo(&device, oldErrCodes, newErrCodes)
		convey.So(len(devFaultInfos), convey.ShouldEqual, 1)
		convey.So(devFaultInfos[0].Assertion, convey.ShouldEqual, common.FaultOccur)
		convey.So(devFaultInfos[0].EventID, convey.ShouldEqual, 0x81078603)
	})

	convey.Convey("test GetChangedDevFaultInfo success case2", t, func() {
		device := NpuDevice{LogicID: 0}
		oldErrCodes := []int64{0x81078603}
		newErrCodes := make([]int64, 0)
		devFaultInfos := GetChangedDevFaultInfo(&device, oldErrCodes, newErrCodes)
		convey.So(len(devFaultInfos), convey.ShouldEqual, 1)
		convey.So(devFaultInfos[0].Assertion, convey.ShouldEqual, common.FaultRecover)
		convey.So(devFaultInfos[0].EventID, convey.ShouldEqual, 0x81078603)
	})

	convey.Convey("test GetChangedDevFaultInfo success case3", t, func() {
		device := NpuDevice{LogicID: 0}
		oldErrCodes := []int64{0x81078603}
		newErrCodes := []int64{0x81078603}
		devFaultInfos := GetChangedDevFaultInfo(&device, oldErrCodes, newErrCodes)
		convey.So(len(devFaultInfos), convey.ShouldEqual, 0)
	})
}

// TestGetTimeoutFaultCodes for test GetTimeoutFaultLevelAndCodes
func TestGetTimeoutFaultCodes(t *testing.T) {
	convey.Convey("test GetTimeoutFaultCodes success", t, func() {
		logicID := int32(0)
		linkDownFaultCodeStr := FormatFaultCodeHex(LinkDownFaultCode)
		CardDropFaultCodeStr := FormatFaultCodeHex(CardDropFaultCode)
		ResetFinishFaultCodeStr := FormatFaultCodeHex(ResetFinishFaultCode)
		origNetworkFaultCodes := NetworkFaultCodes
		defer func() { NetworkFaultCodes = origNetworkFaultCodes }()
		NetworkFaultCodes = sets.NewInt64(LinkDownFaultCode)
		faultDurationMap = map[string]*FaultDurationCache{
			CardDropFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: true}},
				FaultDuration: FaultDuration{
					FaultTimeout:   120,
					RecoverTimeout: 0,
					FaultHandling:  SeparateNPU,
				},
			},
			linkDownFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: false}},
				FaultDuration: FaultDuration{
					FaultTimeout:   30,
					RecoverTimeout: 60,
					FaultHandling:  PreSeparateNPU,
				},
			},
			ResetFinishFaultCodeStr: {
				Duration: map[int32]FaultDurationData{logicID: {TimeoutStatus: true}},
				FaultDuration: FaultDuration{
					FaultTimeout:   240,
					RecoverTimeout: 0,
					FaultHandling:  SeparateNPU,
				},
			},
		}
		expectedChipFaultCodesLen := 2
		expectedNetworkFaultCodes := make(map[int64]FaultTimeAndLevel)
		convey.So(len(GetTimeoutFaultLevelAndCodes(ChipFaultMode, logicID)), convey.ShouldResemble, expectedChipFaultCodesLen)
		convey.So(GetTimeoutFaultLevelAndCodes(NetworkFaultMode, logicID), convey.ShouldResemble, expectedNetworkFaultCodes)
	})
}

// TestGetFrequencyFaultCodes for test GetFrequencyFaultLevelAndCodes
func TestGetFrequencyFaultCodes(t *testing.T) {
	convey.Convey("test GetTimeoutFaultCodes success", t, func() {
		logicID := int32(0)
		faultCode1 := "80C98000"
		faultCode2 := "80C98008"
		faultCode3 := "80E18005"
		firstTime, secondTime, thirdTime := int64(10), int64(8), int64(2)
		origNetworkFaultCodes := NetworkFaultCodes
		defer func() { NetworkFaultCodes = origNetworkFaultCodes }()
		NetworkFaultCodes = sets.NewInt64(LinkDownFaultCode)
		faultFrequencyMap = map[string]*FaultFrequencyCache{
			strings.ToLower(faultCode1): {
				Frequency: map[int32][]int64{
					logicID: {time.Now().Unix() - firstTime},
				},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         2,
					FaultHandling: ManuallySeparateNPU,
				},
			},
			strings.ToLower(faultCode2): {
				Frequency: map[int32][]int64{
					logicID: {time.Now().Unix() - firstTime, time.Now().Unix() - secondTime,
						time.Now().Unix() - thirdTime},
				},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         2,
					FaultHandling: ManuallySeparateNPU,
				},
			},
			strings.ToLower(faultCode3): {
				Frequency: map[int32][]int64{
					logicID: {time.Now().Unix() - firstTime},
				},
				FaultFrequency: FaultFrequency{
					TimeWindow:    86400,
					Times:         0,
					FaultHandling: ManuallySeparateNPU,
				},
			},
		}
		expectedChipFaultCodesLen := 2
		expectedNetworkFaultCodes := make(map[int64]FaultTimeAndLevel)
		convey.So(len(GetFrequencyFaultLevelAndCodes(ChipFaultMode, logicID)), convey.ShouldResemble, expectedChipFaultCodesLen)
		convey.So(GetFrequencyFaultLevelAndCodes(NetworkFaultMode, logicID), convey.ShouldResemble, expectedNetworkFaultCodes)
		ResetFaultCustomizationCache()
	})
}

// TestLoadVaildSwitchFaultCode for test loadValidSwitchFaultCode
func TestLoadVaildSwitchFaultCode(t *testing.T) {
	convey.Convey("test loadValidSwitchFaultCode", t, func() {
		switchFileInfo := SwitchFaultFileInfo{
			NotHandleFaultCodes: []string{generalFaultCode},
		}
		convey.Convey("when switch fault is invalid, should not load switch fault code", func() {
			mockFunc := gomonkey.ApplyFuncReturn(isValidSwitchFaultCode, false)
			defer mockFunc.Reset()
			loadValidSwitchFaultCode(switchFileInfo.NotHandleFaultCodes, &NotHandleFaultCodes,
				"NotHandleFaultCodes")
			convey.So(len(NotHandleFaultCodes) == 0, convey.ShouldBeTrue)
		})
		convey.Convey("when switch fault is valid, should load switch fault code", func() {
			loadValidSwitchFaultCode(switchFileInfo.NotHandleFaultCodes, &NotHandleFaultCodes,
				"NotHandleFaultCodes")
			convey.So(len(NotHandleFaultCodes) > 0, convey.ShouldBeTrue)
		})
	})
}

// TestLoadSwitchFaultCode  Test LoadSwitchFaultCode
func TestLoadSwitchFaultCode(t *testing.T) {
	convey.Convey("test LoadSwitchFaultCode", t, func() {
		switchFileInfo := SwitchFaultFileInfo{
			NotHandleFaultCodes:      []string{generalFaultCode},
			RestartRequestFaultCodes: []string{generalFaultCode},
			SubHealthFaultCodes:      []string{generalFaultCode},
			SeparateFaultCodes:       []string{generalFaultCode},
			PreSeparateFaultCodes:    []string{generalFaultCode},
		}
		bytes, err := json.Marshal(switchFileInfo)
		convey.So(err, convey.ShouldBeNil)
		convey.Convey("when switch fault unmarchal failed, should return error", func() {
			mockFunc := gomonkey.ApplyFuncReturn(json.Unmarshal, errors.New("failed"))
			defer mockFunc.Reset()
			err = LoadSwitchFaultCode(bytes)
			convey.So(err, convey.ShouldNotBeNil)
		})
		convey.Convey("when switch fault is not valid, should filter this fault", func() {
			mockFunc := gomonkey.ApplyFuncReturn(isValidSwitchFaultCode, false)
			defer mockFunc.Reset()
			err = LoadSwitchFaultCode(bytes)
			convey.So(err, convey.ShouldBeNil)
			convey.So(len(NotHandleFaultCodes) == 0, convey.ShouldBeTrue)
			convey.So(len(RestartRequestFaultCodes) == 0, convey.ShouldBeTrue)
			convey.So(len(SubHealthFaultCodes) == 0, convey.ShouldBeTrue)
			convey.So(len(SeparateFaultCodes) == 0, convey.ShouldBeTrue)
			convey.So(len(PreSeparateFaultCodes) == 0, convey.ShouldBeTrue)
		})
		convey.Convey("when switch fault is valid, should update fault codes slice", func() {
			err = LoadSwitchFaultCode(bytes)
			convey.So(err, convey.ShouldBeNil)
			convey.So(len(NotHandleFaultCodes) > 0, convey.ShouldBeTrue)
			convey.So(len(RestartRequestFaultCodes) > 0, convey.ShouldBeTrue)
			convey.So(len(SubHealthFaultCodes) > 0, convey.ShouldBeTrue)
			convey.So(len(SeparateFaultCodes) > 0, convey.ShouldBeTrue)
			convey.So(len(PreSeparateFaultCodes) > 0, convey.ShouldBeTrue)
			convey.So(NotHandleFaultCodes[firstFaultIdx] == generalFaultCode, convey.ShouldBeTrue)
			convey.So(RestartRequestFaultCodes[firstFaultIdx] == generalFaultCode, convey.ShouldBeTrue)
			convey.So(SubHealthFaultCodes[firstFaultIdx] == generalFaultCode, convey.ShouldBeTrue)
			convey.So(SeparateFaultCodes[firstFaultIdx] == generalFaultCode, convey.ShouldBeTrue)
			convey.So(PreSeparateFaultCodes[firstFaultIdx] == generalFaultCode, convey.ShouldBeTrue)
		})
	})
}

// TestHbmFaultManager  Test HbmFaultManager
func TestHbmFaultManager(t *testing.T) {
	var fakeAlarmRaisedTime int64 = 123456789
	convey.Convey("test new fault manager", t, func() {
		hbmFaultManager := NewHbmFaultManager()
		convey.So(hbmFaultManager, convey.ShouldNotBeNil)
	})
	convey.Convey("test update hbm occur time ", t, func() {
		hbmFaultManager := NewHbmFaultManager()
		faultInfo := common.DevFaultInfo{
			LogicID:         1,
			EventID:         HbmDoubleBitFaultCode,
			AlarmRaisedTime: fakeAlarmRaisedTime,
		}
		hbmFaultManager.updateHbmOccurTime(faultInfo)
		hbmOccurTime, ok := hbmFaultManager.HbmOccurTimeCache[1]
		convey.So(ok, convey.ShouldBeTrue)
		convey.So(hbmOccurTime, convey.ShouldEqual, fakeAlarmRaisedTime)
	})
	convey.Convey("test fault event in que ", t, func() {
		hbmFaultManager := NewHbmFaultManager()
		faultInfo := common.DevFaultInfo{
			LogicID:         1,
			EventID:         AivBusFaultCode,
			AlarmRaisedTime: fakeAlarmRaisedTime,
		}
		hbmFaultManager.aicFaultEventInQue(faultInfo)
		faultInfoList, ok := hbmFaultManager.AicFaultEventQue[1]
		convey.So(ok, convey.ShouldBeTrue)
		convey.So(len(faultInfoList), convey.ShouldEqual, 1)
		convey.So(faultInfoList[0].AlarmRaisedTime, convey.ShouldEqual, fakeAlarmRaisedTime)
	})
	convey.Convey("test fault event in que ", t, func() {
		hbmFaultManager := NewHbmFaultManager()
		faultInfo := common.DevFaultInfo{
			LogicID:         1,
			EventID:         AicBusFaultCode,
			AlarmRaisedTime: 100000000,
		}
		hbmFaultManager.aicFaultEventInQue(faultInfo)
		faultInfoList := hbmFaultManager.aicFaultEventOutQue(1)
		convey.So(len(faultInfoList), convey.ShouldEqual, 1)
		convey.So(faultInfoList[0].AlarmRaisedTime, convey.ShouldEqual, 100000000)
		convey.So(faultInfoList[0].EventID, convey.ShouldEqual, AicBusFaultCode)
	})
	convey.Convey("test fault event in que ", t, func() {
		hbmFaultManager := NewHbmFaultManager()
		faultInfo := common.DevFaultInfo{
			LogicID:         1,
			EventID:         AicBusFaultCode,
			AlarmRaisedTime: 300,
		}
		hbmFaultManager.aicFaultEventInQue(faultInfo)
		faultInfoList := hbmFaultManager.aicFaultEventOutQue(1)
		convey.So(len(faultInfoList), convey.ShouldEqual, 0)
	})
}

func TestUpdateDeviceFaultTimeMap(t *testing.T) {
	t.Run("Test_updateDeviceFaultTimeMap", func(t *testing.T) {
		npuDevice := &NpuDevice{
			FaultTimeMap: make(map[int64]int64),
		}
		eventId := int64(4326743278)
		faultInfo := common.DevFaultInfo{
			EventID:         eventId,
			AlarmRaisedTime: time.Now().UnixMilli(),
		}
		isAdd := true
		updateDeviceFaultTimeMap(npuDevice, faultInfo, isAdd)
		faultTime, found := npuDevice.FaultTimeMap[eventId]
		if !found {
			t.Errorf("cannot found fault time")
			return
		}
		if faultTime != faultInfo.AlarmRaisedTime {
			t.Errorf("cannot found fault error")
			return
		}

		isAdd = false
		updateDeviceFaultTimeMap(npuDevice, faultInfo, isAdd)
		_, found = npuDevice.FaultTimeMap[eventId]
		if found {
			t.Errorf("found fault time")
			return
		}
	})
}

// TestNewFaultInfosForHBMErr for test newFaultInfosForHBMErr
func TestNewFaultInfosForHBMErr(t *testing.T) {
	convey.Convey("test newFaultInfosForHBMErr", t, func() {
		// 01-The occurrence time interval between HbmDoubleBitFaultCode and AicBusFaultCode fault is less than threshold, should delete aic fault
		faultInfo := []common.DevFaultInfo{
			{
				LogicID:         1,
				EventID:         AicBusFaultCode,
				AlarmRaisedTime: 3000,
			},
			{
				LogicID:         1,
				EventID:         HbmDoubleBitFaultCode,
				AlarmRaisedTime: 3400,
				Assertion:       common.FaultOccur,
			},
		}
		newFaultInfos := newFaultInfosForHBMErr(1, faultInfo)
		convey.So(len(newFaultInfos), convey.ShouldEqual, 1)
		convey.So(newFaultInfos[0], convey.ShouldResemble, faultInfo[1])
	})
}

// TestQueryManuallyFaultNPULogicIDsByHandleStatus for test QueryManuallyFaultNPULogicIDsByHandleStatus
func TestQueryManuallyFaultNPULogicIDsByHandleStatus(t *testing.T) {
	convey.Convey("test queryManuallyFaultNPULogicIDsByHandleStatus", t, func() {
		convey.Convey("01-handleStatus is FirstHandle and FirstHandle is true in map, should contain logic id", func() {
			manuallySeparateNpuMap = map[int32]ManuallyFaultInfo{1: {LogicID: 1, FirstHandle: true}}
			convey.So(QueryManuallyFaultNPULogicIDsByHandleStatus(ManuallySeparateNpuFirstHandle), convey.ShouldResemble, []int32{1})
		})
		convey.Convey("02-handleStatus is handled and FirstHandle is false, should contain logic id", func() {
			manuallySeparateNpuMap = map[int32]ManuallyFaultInfo{1: {LogicID: 1, FirstHandle: false}}
			convey.So(QueryManuallyFaultNPULogicIDsByHandleStatus(ManuallySeparateNpuHandled), convey.ShouldResemble, []int32{1})
		})
		convey.Convey("03-handleStatus is all, should contain logic id", func() {
			manuallySeparateNpuMap = map[int32]ManuallyFaultInfo{1: {LogicID: 1}}
			convey.So(QueryManuallyFaultNPULogicIDsByHandleStatus(ManuallySeparateNpuAll), convey.ShouldResemble, []int32{1})
		})
		convey.Convey("04-handleStatus is other value, should return empty list", func() {
			manuallySeparateNpuMap = map[int32]ManuallyFaultInfo{1: {LogicID: 1}}
			convey.So(QueryManuallyFaultNPULogicIDsByHandleStatus("other"), convey.ShouldResemble, []int32{})
		})
	})
}

// TestGetFaultAssertionName for test GetFaultAssertionName
func TestGetFaultAssertionName(t *testing.T) {
	convey.Convey("test getFaultAssertionName", t, func() {
		// 01-assertion is valid, should return valid string
		convey.So(GetFaultAssertionName(common.FaultRecover), convey.ShouldEqual, AssertionRecovery)
		convey.So(GetFaultAssertionName(common.FaultOccur), convey.ShouldEqual, AssertionOccur)
		convey.So(GetFaultAssertionName(common.FaultOnce), convey.ShouldEqual, AssertionNotice)
		// 02-assertion is invalid, should return empty string
		convey.So(GetFaultAssertionName(3), convey.ShouldEqual, "")
	})
}

// TestCheckErrorMessage for test CheckErrorMessage
func TestCheckErrorMessage(t *testing.T) {
	convey.Convey("test checkErrorMessage", t, func() {
		// 01-error msg contain target string, should return true
		convey.So(CheckErrorMessage(errors.New("contain error code: 8102"), "8102"), convey.ShouldBeTrue)
		// 02-error msg do not contain target string, should return false
		convey.So(CheckErrorMessage(errors.New("contain error code: 8102"), "8103"), convey.ShouldBeFalse)
	})
}

// TestIsValidSwitchFaultCode for test isValidSwitchFaultCode
func TestIsValidSwitchFaultCode(t *testing.T) {
	convey.Convey("test isValidSwitchFaultCode max length", t, func() {
		code := strings.Repeat("a", MaxLengthOfFaultCode) + "]"
		ret := isValidSwitchFaultCode(code)
		convey.So(ret, convey.ShouldEqual, false)
	})
	convey.Convey("test isValidSwitchFaultCode don't match format", t, func() {
		ret := isValidSwitchFaultCode("aaaa")
		convey.So(ret, convey.ShouldEqual, false)
	})
}

// TestGetUpgradeFaultLevelAndTime for test GetUpgradeFaultLevelAndTime
func TestGetUpgradeFaultLevelAndTime(t *testing.T) {
	convey.Convey("test TestGetUpgradeFaultLevelAndTime should succeed", t, func() {
		InsertUpgradeFaultCache(LogicId(0), time.Now().UnixMilli(), HbmDoubleBitFaultCodeStr,
			ManuallySeparateNPU, FrequencyUpgradeType)
		faultLevelAndTime := GetUpgradeFaultLevelAndTime(0, ChipFaultMode)
		num, err := strconv.ParseInt(HbmDoubleBitFaultCodeStr, Hex, 0)
		convey.So(err, convey.ShouldEqual, err)
		convey.So(faultLevelAndTime[num].FaultLevel, convey.ShouldEqual, ManuallySeparateNPU)
		RemoveTimeoutReasonCache(LogicId(0))
	})
}

// TestRegisterFaultCodeFormat for test registerFaultCodeFormat
func TestRegisterFaultCodeFormat(t *testing.T) {
	convey.Convey("test registerFaultCodeFormat", t, func() {
		convey.Convey("register 9-digit code with leading zero", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			registerFaultCodeFormat("020001002")
			convey.So(faultCodeFormatMap[0x020001002], convey.ShouldEqual, "020001002")
		})
		convey.Convey("register 8-digit code without leading zero", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			registerFaultCodeFormat("81078603")
			convey.So(faultCodeFormatMap[0x81078603], convey.ShouldEqual, "81078603")
		})
		convey.Convey("register invalid hex string should not panic", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			registerFaultCodeFormat("invalid")
			convey.So(len(faultCodeFormatMap), convey.ShouldEqual, 0)
		})
		convey.Convey("duplicate registration should keep first format", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			registerFaultCodeFormat("020001002")
			registerFaultCodeFormat("20001002")
			convey.So(faultCodeFormatMap[0x020001002], convey.ShouldEqual, "020001002")
		})
	})
}

// TestRegisterFaultCodeFormats for test registerFaultCodeFormats
func TestRegisterFaultCodeFormats(t *testing.T) {
	convey.Convey("test registerFaultCodeFormats", t, func() {
		convey.Convey("batch register multiple codes", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			codes := []string{"020001002", "020000002", "81078603"}
			registerFaultCodeFormats(codes)
			convey.So(faultCodeFormatMap[0x020001002], convey.ShouldEqual, "020001002")
			convey.So(faultCodeFormatMap[0x020000002], convey.ShouldEqual, "020000002")
			convey.So(faultCodeFormatMap[0x81078603], convey.ShouldEqual, "81078603")
			convey.So(len(faultCodeFormatMap), convey.ShouldEqual, 3)
		})
		convey.Convey("batch register empty slice", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			registerFaultCodeFormats([]string{})
			convey.So(len(faultCodeFormatMap), convey.ShouldEqual, 0)
		})
	})
}

// TestFormatFaultCodeHex for test FormatFaultCodeHex
func TestFormatFaultCodeHex(t *testing.T) {
	convey.Convey("test FormatFaultCodeHex", t, func() {
		convey.Convey("code with leading zero in format map should return 9-digit string", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, map[int64]string{
				0x020001002: "020001002",
			})
			defer mockFormatMap.Reset()
			convey.So(FormatFaultCodeHex(0x020001002), convey.ShouldEqual, "020001002")
		})
		convey.Convey("code without leading zero in format map should return 8-digit string", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, map[int64]string{
				0x81078603: "81078603",
			})
			defer mockFormatMap.Reset()
			convey.So(FormatFaultCodeHex(0x81078603), convey.ShouldEqual, "81078603")
		})
		convey.Convey("code not in format map should fall back to simple hex", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			convey.So(FormatFaultCodeHex(0x81078603), convey.ShouldEqual, "81078603")
		})
		convey.Convey("code with leading zero not in format map should drop leading zero", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			convey.So(FormatFaultCodeHex(0x020001002), convey.ShouldEqual, "20001002")
		})
	})
}

// TestLoadFaultCodeRegistersFormat for test that LoadFaultCode registers hex formats
func TestLoadFaultCodeRegistersFormat(t *testing.T) {
	convey.Convey("test LoadFaultCode registers format cache", t, func() {
		convey.Convey("codes from faultCode.json should be in format map after loading", func() {
			mockFormatMap := gomonkey.ApplyGlobalVar(&faultCodeFormatMap, make(map[int64]string))
			defer mockFormatMap.Reset()
			mockFaultTypeCode := gomonkey.ApplyGlobalVar(&faultTypeCode, FaultTypeCode{})
			defer mockFaultTypeCode.Reset()

			fileInfo := faultFileInfo{
				NotHandleFaultCodes:  []string{"81078603", "020001002"},
				RestartRequestCodes:  []string{"80C98008"},
				RestartBusinessCodes: []string{"80E01801"},
				RestartNPUCodes:      []string{"8C03A000"},
				FreeRestartNPUCodes:  []string{"8C0E4E00"},
				SeparateNPUCodes:     []string{"80E3A201"},
				PreSeparateNPUCodes:  []string{"110001024"},
				SubHealthFaultCodes:  []string{"020000002", "110000002"},
			}
			codeBytes, err := json.Marshal(fileInfo)
			convey.So(err, convey.ShouldBeNil)
			convey.So(LoadFaultCode(codeBytes), convey.ShouldBeNil)

			// 9-digit codes with leading zero should preserve format
			convey.So(faultCodeFormatMap[0x020001002], convey.ShouldEqual, "020001002")
			convey.So(faultCodeFormatMap[0x020000002], convey.ShouldEqual, "020000002")
			// 9-digit codes without leading zero should keep original format
			convey.So(faultCodeFormatMap[0x110001024], convey.ShouldEqual, "110001024")
			convey.So(faultCodeFormatMap[0x110000002], convey.ShouldEqual, "110000002")
			// 8-digit codes should keep 8-digit format
			convey.So(faultCodeFormatMap[0x81078603], convey.ShouldEqual, "81078603")
			convey.So(faultCodeFormatMap[0x80C98008], convey.ShouldEqual, "80c98008")
		})
	})
}

// TestDelOnceFrequencyFaultClearsAllCodes checks that every pending code for a device is cleared.
func TestDelOnceFrequencyFaultClearsAllCodes(t *testing.T) {
	faultFrequencyMapLock.Lock()
	oldFrequencyMap := faultFrequencyMap
	oldRecoverMap := recoverFaultFrequencyMap
	defer func() {
		faultFrequencyMapLock.Lock()
		faultFrequencyMap = oldFrequencyMap
		recoverFaultFrequencyMap = oldRecoverMap
		faultFrequencyMapLock.Unlock()
	}()
	const logicID int32 = 42
	faultFrequencyMap = map[string]*FaultFrequencyCache{
		"first":  {Frequency: map[int32][]int64{logicID: {1, 2}}},
		"second": {Frequency: map[int32][]int64{logicID: {3, 4}}},
	}
	recoverFaultFrequencyMap = map[int32]sets.String{
		logicID: sets.NewString("first", "second", "removed"),
	}
	faultFrequencyMapLock.Unlock()

	DelOnceFrequencyFault()

	faultFrequencyMapLock.RLock()
	defer faultFrequencyMapLock.RUnlock()
	for _, code := range []string{"first", "second"} {
		if got := len(faultFrequencyMap[code].Frequency[logicID]); got != 0 {
			t.Errorf("frequency for %s has %d entries, want 0", code, got)
		}
	}
	if len(recoverFaultFrequencyMap) != 0 {
		t.Error("pending frequency faults were not cleared")
	}
}

// TestFaultTypeConcurrentReloadAndRead verifies readers see a complete old or new rule set.
func TestFaultTypeConcurrentReloadAndRead(t *testing.T) {
	faultCodeFormatMapLock.Lock()
	oldFormatMap := faultCodeFormatMap
	faultCodeFormatMap = make(map[int64]string)
	faultCodeFormatMapLock.Unlock()
	defer func() {
		faultCodeFormatMapLock.Lock()
		faultCodeFormatMap = oldFormatMap
		faultCodeFormatMapLock.Unlock()
	}()
	faultTypeCodeLock.Lock()
	oldFaultTypeCode := faultTypeCode
	faultTypeCodeLock.Unlock()
	defer func() {
		faultTypeCodeLock.Lock()
		faultTypeCode = oldFaultTypeCode
		faultTypeCodeLock.Unlock()
	}()
	first := []byte(`{"SeparateNPUCodes":["80C98008"]}`)
	second := []byte(`{"PreSeparateNPUCodes":["80C98008"]}`)
	if err := LoadFaultCode(first); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			if err := LoadFaultCode(second); err != nil {
				t.Error(err)
			}
			if err := LoadFaultCode(first); err != nil {
				t.Error(err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			got := GetFaultTypeByCode([]int64{0x80C98008})
			if got != SeparateNPU && got != PreSeparateNPU {
				t.Errorf("unexpected fault type during reload: %s", got)
			}
		}
	}()
	wg.Wait()
}

// TestFaultSeverityConcurrentCallbackAndClassification exercises the callback and severity fallback together.
func TestFaultSeverityConcurrentCallbackAndClassification(t *testing.T) {
	const eventID int64 = 0x7eff0011
	oldUpdateTriggerChan := updateTriggerChan
	updateTriggerChan = make(chan struct{}, 1)
	defer func() { updateTriggerChan = oldUpdateTriggerChan }()
	oldLimiter := limiter
	limiter = rate.NewLimiter(rate.Inf, 1000)
	faultSeverityMapLock.Lock()
	oldSeverity, hadSeverity := faultSeverityMap[eventID]
	faultSeverityMap[eventID] = FaultSeverityMinor
	faultSeverityMapLock.Unlock()
	devFaultInfoMapLock.Lock()
	oldFaultInfoMap := devFaultInfoMap
	devFaultInfoMap = make(map[int32][]common.DevFaultInfo)
	devFaultInfoMapLock.Unlock()
	defer func() {
		limiter = oldLimiter
		faultSeverityMapLock.Lock()
		if hadSeverity {
			faultSeverityMap[eventID] = oldSeverity
		} else {
			delete(faultSeverityMap, eventID)
		}
		faultSeverityMapLock.Unlock()
		devFaultInfoMapLock.Lock()
		devFaultInfoMap = oldFaultInfoMap
		devFaultInfoMapLock.Unlock()
	}()

	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 100; i++ {
			DoSaveDevFaultInfo(common.DevFaultInfo{EventID: eventID, Severity: FaultSeverityMinor}, false)
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 100; i++ {
			if got := getFaultTypeBySeverity([]int64{eventID}); got != NotHandleFault {
				t.Errorf("severity classification = %s, want %s", got, NotHandleFault)
			}
		}
	}()
	close(start)
	wg.Wait()
}

// TestNetworkFaultTypeConcurrentReloadAndRead checks network classifications during configuration updates.
func TestNetworkFaultTypeConcurrentReloadAndRead(t *testing.T) {
	faultCodeFormatMapLock.Lock()
	oldFormatMap := faultCodeFormatMap
	faultCodeFormatMap = make(map[int64]string)
	faultCodeFormatMapLock.Unlock()
	defer func() {
		faultCodeFormatMapLock.Lock()
		faultCodeFormatMap = oldFormatMap
		faultCodeFormatMapLock.Unlock()
	}()
	faultTypeCodeLock.Lock()
	oldFaultTypeCode := faultTypeCode
	faultTypeCodeLock.Unlock()
	defer func() {
		faultTypeCodeLock.Lock()
		faultTypeCode = oldFaultTypeCode
		faultTypeCodeLock.Unlock()
	}()
	first := []byte(`{"NotHandleFaultCodes":["1"],"SeparateNPUNetworkCodes":["81078603"]}`)
	second := []byte(`{"NotHandleFaultCodes":["1"],"PreSeparateNPUNetworkCodes":["81078603"]}`)
	if err := LoadFaultCode(first); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 100; i++ {
			if err := LoadFaultCode(second); err != nil {
				t.Error(err)
			}
			if err := LoadFaultCode(first); err != nil {
				t.Error(err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 200; i++ {
			got := GetNetworkFaultTypeByCode([]int64{LinkDownFaultCode})
			if got != SeparateNPU && got != PreSeparateNPU {
				t.Errorf("unexpected network fault type during reload: %s", got)
			}
		}
	}()
	close(start)
	wg.Wait()
}

// TestNetworkFaultTypeConcurrentMappedReload verifies mapped network rules are published together.
func TestNetworkFaultTypeConcurrentMappedReload(t *testing.T) {
	faultCodeFormatMapLock.Lock()
	oldFormatMap := faultCodeFormatMap
	faultCodeFormatMap = make(map[int64]string)
	faultCodeFormatMapLock.Unlock()
	t.Cleanup(func() {
		faultCodeFormatMapLock.Lock()
		faultCodeFormatMap = oldFormatMap
		faultCodeFormatMapLock.Unlock()
	})

	faultTypeCodeLock.Lock()
	oldFaultTypeCode := faultTypeCode
	faultTypeCodeLock.Unlock()
	t.Cleanup(func() {
		faultTypeCodeLock.Lock()
		faultTypeCode = oldFaultTypeCode
		faultTypeCodeLock.Unlock()
	})

	separate := []byte(`{"SeparateNPUCodes":["81078603"]}`)
	notHandle := []byte(`{"NotHandleFaultCodes":["81078603"]}`)
	if err := LoadFaultCode(separate); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 200; i++ {
			if err := LoadFaultCode(notHandle); err != nil {
				t.Error(err)
			}
			if err := LoadFaultCode(separate); err != nil {
				t.Error(err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 400; i++ {
			got := GetNetworkFaultTypeByCode([]int64{LinkDownFaultCode})
			if got != SeparateNPU && got != NotHandleFault {
				t.Errorf("network fault type during mapped reload = %s", got)
			}
		}
	}()
	close(start)
	wg.Wait()
}

// TestIsA960CardType tests the A6 card type judgement
func TestIsA960CardType(t *testing.T) {
	convey.Convey("test isA960CardType", t, func() {
		defer func() { ParamOption = Option{} }()
		convey.Convey("returns true for the A6 card type", func() {
			ParamOption.RealCardType = Ascend960
			convey.So(isA960CardType(), convey.ShouldBeTrue)
		})
		convey.Convey("returns false for the A5 card type so it never enters the A960 branch", func() {
			ParamOption.RealCardType = Ascend910A5
			convey.So(isA960CardType(), convey.ShouldBeFalse)
		})
		convey.Convey("returns false for other card types", func() {
			ParamOption.RealCardType = "Ascend910"
			convey.So(isA960CardType(), convey.ShouldBeFalse)
		})
	})
}

// TestA960OverallDowngrade tests that all cards having the UB port down code downgrades the
// separate code to the sub healthy code, and the two planes are judged independently
func TestA960OverallDowngrade(t *testing.T) {
	convey.Convey("test a960HyperPlaneNewOverallFaultModify downgrade", t, func() {
		defer func() {
			ParamOption = Option{}
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			a960LastPortDownCounts = make(map[int32]a960PortDownCounts, GeneralMapSize)
			ubFaultRecoverTime = 0
		}()
		ParamOption.RealCardType = Ascend960
		// the UBG judgement only runs when the node reports UBG networking
		ParamOption.SuperPodInterconType = ubgInterconType
		// the overall judgement queries the port list, never call the real hccn_tool in UT
		patchAllPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
			func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1), nil })
		defer patchAllPorts.Reset()
		// the port status helper queries the enable state, keep it wired in UT
		patchAllEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchAllEnable.Reset()
		devices := []*NpuDevice{
			{LogicID: 0, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			{LogicID: 1, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
		}
		a960HyperPlaneNewOverallFaultModify(devices)
		for _, device := range devices {
			convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
		}

		// the switch fault downgrade only handles the hyper plane codes, the UBG precise code is
		// reported independently on the occur event and is not touched by the periodic judgement
		convey.Convey("the switch fault downgrade does not touch the UBG codes", func() {
			ubgDevices := []*NpuDevice{
				{LogicID: 5, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode},
					NetworkFaultCodes: []int64{UBPortDownCode}},
				{LogicID: 6, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			ubPortDownConfirmedMap[5] = true
			ubPortDownConfirmedMap[6] = true
			defer func() {
				ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
				ubFaultRecoverTime = 0
			}()
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if logicID == 5 {
						return buildA960Ports(1, 16, 17, 18, 19), nil
					}
					return buildA960Ports(1), nil
				})
			defer patchPorts.Reset()
			a960HyperPlaneNewOverallFaultModify(ubgDevices)
			for _, device := range ubgDevices {
				convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
			// the periodic judgement does not produce the UBG precise code
			convey.So(ubgDevices[0].NetworkFaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(ubgDevices[1].NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("a port query failure keeps the previous judgement", func() {
			queryFailDevices := []*NpuDevice{
				{LogicID: 50, FaultCodes: []int64{UBPortDownCode}},
			}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return nil, errors.New("mock error") })
			defer patchPorts.Reset()
			a960HyperPlaneNewOverallFaultModify(queryFailDevices)
			// neither downgraded nor isolated, the codes stay untouched
			convey.So(queryFailDevices[0].FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(queryFailDevices[0].NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		// the switch fault must be detected even inside the recover window
		convey.Convey("switch fault is still detected inside the recover window", func() {
			ubFaultRecoverTime = time.Now().Unix()
			defer func() { ubFaultRecoverTime = 0 }()
			windowDevices := []*NpuDevice{
				{LogicID: 40, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
				{LogicID: 41, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1), nil })
			defer patchPorts.Reset()
			a960HyperPlaneNewOverallFaultModify(windowDevices)
			for _, device := range windowDevices {
				convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
		})

		// a card whose only failure is a UBG port must not downgrade the others
		convey.Convey("a UBG only card does not downgrade the other cards", func() {
			mixedDevices := []*NpuDevice{
				// card 0: one UBG port down, the original code is in the network field
				{LogicID: 30, NetworkFaultCodes: []int64{UBPortDownCode}},
				// card 1 and 2: one non-UBG port down, already isolated
				{LogicID: 31, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
				{LogicID: 32, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			ubPortDownConfirmedMap[31] = true
			ubPortDownConfirmedMap[32] = true
			defer func() {
				ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
				ubFaultRecoverTime = 0
			}()
			patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
				func(logicID, udieID, portID int32) bool { return true })
			defer patchEnable.Reset()
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if logicID == 30 {
						return buildA960Ports(16), nil
					}
					return buildA960Ports(1), nil
				})
			defer patchPorts.Reset()
			a960HyperPlaneNewOverallFaultModify(mixedDevices)
			// card 0 only has a UBG fault, the periodic judgement does not touch it
			convey.So(mixedDevices[0].FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
			convey.So(mixedDevices[0].NetworkFaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			// card 1 and 2 keep the separate code, they are really broken
			for _, device := range mixedDevices[1:] {
				convey.So(device.FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
			}
		})

		// the downgraded code must not be produced again on the following cycles
		convey.Convey("downgraded code is not produced again", func() {
			devices2 := []*NpuDevice{
				{LogicID: 7, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
				{LogicID: 8, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			ubPortDownConfirmedMap[7] = true
			ubPortDownConfirmedMap[8] = true
			defer func() {
				ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
				ubFaultRecoverTime = 0
			}()
			// both cards still have a non-UBG port down
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1), nil })
			defer patchPorts.Reset()
			// first cycle: downgrade, second cycle: must stay downgraded
			a960HyperPlaneNewOverallFaultModify(devices2)
			a960HyperPlaneNewOverallFaultModify(devices2)
			for _, device := range devices2 {
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
				convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
			}
		})
	})
}

// TestA960UBGParameterPlaneFaultOccurReportsImmediately tests that the UBG precise code is reported
// on the occur event, the same as the UBOE parameter plane of the A5 and A960 series
func TestA960UBGParameterPlaneFaultOccurReportsImmediately(t *testing.T) {
	convey.Convey("test A960 UBG parameter plane occur", t, func() {
		defer func() {
			ParamOption = Option{}
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		patchPorts := func(downPorts []int, err error) *gomonkey.Patches {
			return gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if err != nil {
						return nil, err
					}
					return buildA960Ports(downPorts...), nil
				})
		}
		occur := func(logicID int32, assertion int8) []common.DevFaultInfo {
			return []common.DevFaultInfo{
				{Assertion: assertion, EventID: UBPortDownCode, LogicID: logicID},
			}
		}

		convey.Convey("all four UBG ports down reports the pre separate code immediately", func() {
			device := &NpuDevice{LogicID: 20}
			patch := patchPorts([]int{16, 17, 18, 19}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultOccur(20, occur(20, common.FaultOccur), device)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGPreSeparateFaultCode})
			convey.So(device.FaultTimeMap[UBPortDownCode], convey.ShouldNotEqual, 0)
			convey.So(device.FaultTimeMap[UBGPreSeparateFaultCode], convey.ShouldEqual,
				device.FaultTimeMap[UBPortDownCode])
		})

		convey.Convey("1~3 UBG ports down reports the sub healthy code immediately", func() {
			device := &NpuDevice{LogicID: 21}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultOccur(21, occur(21, common.FaultOccur), device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("the once event also reports immediately", func() {
			device := &NpuDevice{LogicID: 22}
			patch := patchPorts([]int{16, 17, 18}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultOccur(22, occur(22, common.FaultOnce), device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("no wired UBG port down reports nothing", func() {
			device := &NpuDevice{LogicID: 23}
			patch := patchPorts(nil, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultOccur(23, occur(23, common.FaultOccur), device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("a port query failure skips the reporting", func() {
			device := &NpuDevice{LogicID: 24, NetworkFaultCodes: []int64{UBPortDownCode}}
			patch := patchPorts(nil, errors.New("mock error"))
			defer patch.Reset()
			initLogicIDs = nil
			defer func() { initLogicIDs = nil }()
			a960UBGParameterPlaneFaultOccur(24, occur(24, common.FaultOccur), device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(Int32Tool.Contains(initLogicIDs, 24), convey.ShouldBeTrue)
		})

		convey.Convey("an outdated precise code is replaced with the current level", func() {
			device := &NpuDevice{LogicID: 25,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode}}
			patch := patchPorts([]int{16, 17, 18, 19}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultOccur(25, occur(25, common.FaultOccur), device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGPreSeparateFaultCode})
		})

		convey.Convey("other assertion kinds and codes are ignored", func() {
			device := &NpuDevice{LogicID: 26}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultOccur(26, []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBPortDownCode, LogicID: 26},
				{Assertion: common.FaultOccur, EventID: LinkDownFaultCode, LogicID: 26},
			}, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})
	})
}

// TestA960HyperPlaneFaultEventsReuseA5 tests that the hyper plane fault events of the A960 series are
// handled by the steps of the A5 series, and the original code is kept only while a UB port is down
func TestA960HyperPlaneFaultEventsReuseA5(t *testing.T) {
	convey.Convey("test A960 hyper plane fault events", t, func() {
		defer func() {
			ParamOption = Option{}
			ubFaultRecoverTime = 0
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = uboeInterconType
		recoverInfos := []common.DevFaultInfo{{Assertion: common.FaultRecover, EventID: UBPortDownCode, LogicID: 0}}
		patchSnapshot := func(snapshot common.UBPortsDownSnapshot) *gomonkey.Patches {
			return gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot,
				func(phyID int32) (common.UBPortsDownSnapshot, error) { return snapshot, nil })
		}

		convey.Convey("a UB port still down keeps the original code and opens the report window", func() {
			device := &NpuDevice{LogicID: 0, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}}
			patch := patchSnapshot(common.UBPortsDownSnapshot{UBDownCnt: 1})
			defer patch.Reset()
			SetHyperPlaneNewFaultAndCacheOnceRecoverFault(0, recoverInfos, device)
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(ubFaultRecoverTime, convey.ShouldBeGreaterThan, 0)
		})

		convey.Convey("only UBOE ports down clears the original code and opens no window", func() {
			device := &NpuDevice{LogicID: 0, FaultCodes: []int64{UBPortDownCode}}
			patch := patchSnapshot(common.UBPortsDownSnapshot{BondingDownCnt: 1})
			defer patch.Reset()
			SetHyperPlaneNewFaultAndCacheOnceRecoverFault(0, recoverInfos, device)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
			convey.So(ubFaultRecoverTime, convey.ShouldEqual, 0)
		})
	})
}

// TestGetA960HyperPlaneNewOverallFaultSteps tests the overall step list of the A960 series
func TestGetA960HyperPlaneNewOverallFaultSteps(t *testing.T) {
	convey.Convey("test getA960HyperPlaneNewOverallFaultSteps", t, func() {
		steps := getA960HyperPlaneNewOverallFaultSteps([]*NpuDevice{{LogicID: 0}})
		convey.So(len(steps), convey.ShouldEqual, 1)
		convey.So(steps[0].Name, convey.ShouldEqual, "a960HyperPlaneNewOverallFaultModify")
	})
}

// TestAppendPreciseFaultCode tests the two precise code helpers used by the A960 judgement
func TestAppendNetworkPreciseFaultCode(t *testing.T) {
	convey.Convey("test append network precise fault code", t, func() {
		device := &NpuDevice{LogicID: 1}
		appendNetworkPreciseFaultCode(device, common.DevFaultInfo{EventID: UBPortDownCode, LogicID: 1},
			UBOEPreSeparateFaultCode)
		convey.So(device.NetworkFaultCodes, convey.ShouldResemble, []int64{UBOEPreSeparateFaultCode})
		convey.So(device.FaultCodes, convey.ShouldBeEmpty)
		convey.So(device.FaultTimeMap[UBOEPreSeparateFaultCode], convey.ShouldNotEqual, 0)
	})
}

// TestClearA960ParameterPlaneFaultCodes tests removing the UBG codes from NetworkFaultCodes
func TestClearA960ParameterPlaneFaultCodes(t *testing.T) {
	convey.Convey("test clearA960ParameterPlaneFaultCodes", t, func() {
		convey.Convey("removes the UBG codes and the original code", func() {
			device := &NpuDevice{
				LogicID:           2,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode, UBGSubHealFaultCode},
			}
			clearA960ParameterPlaneFaultCodes(device, UBPortDownCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})
		convey.Convey("keeps the codes that were never present untouched", func() {
			device := &NpuDevice{LogicID: 3}
			clearA960ParameterPlaneFaultCodes(device, UBPortDownCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})
	})
}

// TestA960HyperPlaneDelayUsesA5Logic tests that the A6 hyper plane overall judgement reuses
// the A5 delay logic, including the one cycle confirmation, the separate code promotion and the
// independence from the UBG parameter plane codes
func TestA960HyperPlaneDelayUsesA5Logic(t *testing.T) {
	convey.Convey("test A960 hyper plane delay reuses A5 logic", t, func() {
		defer func() {
			ParamOption = Option{}
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			ubFaultRecoverTime = 0
			a960LastPortDownCounts = make(map[int32]a960PortDownCounts, GeneralMapSize)
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		curTime := time.Now().UnixMilli()
		devices := []*NpuDevice{
			{LogicID: 0, FaultCodes: []int64{UBPortDownCode},
				NetworkFaultCodes: []int64{UBGSubHealFaultCode, UBPortDownCode},
				FaultTimeMap:      map[int64]int64{UBPortDownCode: curTime}},
			{LogicID: 1},
		}
		// the first cycle only records the confirmation
		a960HyperPlaneNewOverallFaultModify(devices)
		convey.So(devices[0].FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
		convey.So(ubPortDownConfirmedMap[0], convey.ShouldBeTrue)
		// the second cycle promotes the separate code, the UBG codes are not touched
		a960HyperPlaneNewOverallFaultModify(devices)
		convey.So(devices[0].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
		convey.So(devices[0].NetworkFaultCodes, convey.ShouldResemble,
			[]int64{UBGSubHealFaultCode, UBPortDownCode})
	})
}

// TestA960SwitchFaultWithCardDrop tests that a dropped device is excluded from the A960 switch
// fault judgement and follows the shared A5 delay logic
func TestA960SwitchFaultWithCardDrop(t *testing.T) {
	convey.Convey("test A960 switch fault with card drop", t, func() {
		defer func() {
			ParamOption = Option{}
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			a960LastPortDownCounts = make(map[int32]a960PortDownCounts, GeneralMapSize)
			ubFaultRecoverTime = 0
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		// the port status helper queries the enable state, keep it wired in UT
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()

		convey.Convey("a dropped device does not deny the switch fault and gets no sub heal code", func() {
			devices := []*NpuDevice{
				// the dropped device can not report its UB port status
				{LogicID: 0, CardDrop: true},
				{LogicID: 1, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
				{LogicID: 2, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			queried := make(map[int32]bool)
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					queried[logicID] = true
					return buildA960Ports(1), nil
				})
			defer patchPorts.Reset()
			patchSnapshot := gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot,
				func(phyID int32) (common.UBPortsDownSnapshot, error) {
					return common.UBPortsDownSnapshot{UBDownCnt: 1}, nil
				})
			defer patchSnapshot.Reset()
			a960HyperPlaneNewOverallFaultModify(devices)
			// the other devices are downgraded
			for _, device := range devices[1:] {
				convey.So(device.FaultCodes, convey.ShouldContain, UBSubHealFaultCode)
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSeparateFaultCode)
			}
			// the dropped device is left untouched and its ports are never queried
			convey.So(devices[0].FaultCodes, convey.ShouldBeEmpty)
			convey.So(queried[0], convey.ShouldBeFalse)
			convey.So(queried[1], convey.ShouldBeTrue)
		})

		convey.Convey("no device can report its port status means no switch fault", func() {
			devices := []*NpuDevice{
				{LogicID: 3, CardDrop: true},
				{LogicID: 4, FaultCodes: []int64{CardDropFaultCode}},
			}
			convey.So(isHyperPlaneOverallFault(devices), convey.ShouldBeFalse)
		})

		convey.Convey("a dropped device follows the shared A5 delay logic", func() {
			device := &NpuDevice{LogicID: 5, CardDrop: true, FaultCodes: []int64{UBPortDownCode}}
			ubPortDownConfirmedMap[5] = true
			a960HyperPlaneNewOverallFaultModify([]*NpuDevice{device})
			convey.So(device.FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})
	})
}

// TestA960SwitchFaultWithQueryFailure tests that a device whose port state can not be queried
// makes the switch fault unknowable: no downgrade is performed, while the per card judgement of
// the other devices still runs
func TestA960SwitchFaultWithQueryFailure(t *testing.T) {
	convey.Convey("test A960 switch fault with query failure", t, func() {
		defer func() {
			ParamOption = Option{}
			ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
			a960LastPortDownCounts = make(map[int32]a960PortDownCounts, GeneralMapSize)
			ubFaultRecoverTime = 0
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		// the port status helper queries the enable state, keep it wired in UT
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()

		convey.Convey("a device whose query fails blocks the switch fault downgrade", func() {
			devices := []*NpuDevice{
				// the port state of this device can not be queried
				{LogicID: 10, FaultCodes: []int64{UBPortDownCode}},
				{LogicID: 11, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
				{LogicID: 12, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if logicID == 10 {
						return nil, errors.New("mock error")
					}
					return buildA960Ports(1), nil
				})
			defer patchPorts.Reset()
			// the switch fault can not be confirmed while one device can not be queried
			convey.So(isHyperPlaneOverallFault(devices), convey.ShouldBeFalse)
			a960HyperPlaneNewOverallFaultModify(devices)
			for _, device := range devices {
				convey.So(device.FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
			}
			// the separate codes of the queryable devices are kept
			convey.So(devices[1].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
			convey.So(devices[2].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
		})

		convey.Convey("the per card judgement still runs when a device query fails", func() {
			devices := []*NpuDevice{
				{LogicID: 13, FaultCodes: []int64{UBPortDownCode}},
				{LogicID: 14, FaultCodes: []int64{UBPortDownCode}},
			}
			ubPortDownConfirmedMap[14] = true
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if logicID == 13 {
						return nil, errors.New("mock error")
					}
					return buildA960Ports(1), nil
				})
			defer patchPorts.Reset()
			a960HyperPlaneNewOverallFaultModify(devices)
			// no downgrade, but the fault of the queryable device is still reported
			convey.So(devices[0].FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(devices[1].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
			convey.So(devices[1].FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
		})

		convey.Convey("a device with only UBG ports down prevents the downgrade", func() {
			devices := []*NpuDevice{
				{LogicID: 20, FaultCodes: []int64{UBPortDownCode}},
				// only a UBG port is down on this device
				{LogicID: 21, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if logicID == 20 {
						return buildA960Ports(1), nil
					}
					return buildA960Ports(16), nil
				})
			defer patchPorts.Reset()
			patchSnapshot := gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot,
				func(phyID int32) (common.UBPortsDownSnapshot, error) {
					return common.UBPortsDownSnapshot{UBDownCnt: 1}, nil
				})
			defer patchSnapshot.Reset()
			convey.So(isHyperPlaneOverallFault(devices), convey.ShouldBeFalse)
			a960HyperPlaneNewOverallFaultModify(devices)
			// no downgrade, the separate code of the queryable device is kept
			convey.So(devices[1].FaultCodes, convey.ShouldContain, UBSeparateFaultCode)
			convey.So(devices[1].FaultCodes, convey.ShouldNotContain, UBSubHealFaultCode)
		})

		convey.Convey("no queryable device keeps the previous judgement", func() {
			devices := []*NpuDevice{
				{LogicID: 30, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}},
			}
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return nil, errors.New("mock error") })
			defer patchPorts.Reset()
			convey.So(isHyperPlaneOverallFault(devices), convey.ShouldBeFalse)
			a960HyperPlaneNewOverallFaultModify(devices)
			// neither downgraded nor given a new code
			convey.So(devices[0].FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode, UBSeparateFaultCode})
		})
	})
}

// TestA960HyperPlaneFaultSteps checks the hyper plane steps for each networking type.
func TestA960HyperPlaneFaultSteps(t *testing.T) {
	convey.Convey("test getA960HyperPlaneFaultSteps", t, func() {
		previous := ParamOption
		defer func() { ParamOption = previous }()
		ParamOption.RealCardType = Ascend960
		checkSteps := func(networking uint32, recoverName, occurName string) {
			ParamOption.SuperPodInterconType = networking
			steps := getA960HyperPlaneFaultSteps(0, nil, &NpuDevice{})
			convey.So(len(steps), convey.ShouldEqual, 2)
			convey.So(steps[0].Name, convey.ShouldEqual, recoverName)
			convey.So(steps[1].Name, convey.ShouldEqual, occurName)
		}
		checkSteps(ubgInterconType, "a960HyperPlaneFaultRecover", "a960HyperPlaneFaultOccur")
		checkSteps(uboeInterconType, "a950HyperPlaneFaultRecover", "a950HyperPlaneFaultOccur")
		checkSteps(0, "a950HyperPlaneFaultRecover", "a950HyperPlaneFaultOccur")
	})
}

// TestA960ParameterPlaneFaultSteps tests the parameter plane step list of the A960 series
func TestA960ParameterPlaneFaultSteps(t *testing.T) {
	convey.Convey("test getA960ParameterPlaneFaultSteps", t, func() {
		previous := ParamOption
		defer func() { ParamOption = previous }()
		ParamOption.RealCardType = Ascend960
		checkSteps := func(networking uint32, recoverName, occurName string) {
			ParamOption.SuperPodInterconType = networking
			steps := getA960ParameterPlaneFaultSteps(0, nil, &NpuDevice{})
			convey.So(len(steps), convey.ShouldEqual, 2)
			convey.So(steps[0].Name, convey.ShouldEqual, recoverName)
			convey.So(steps[1].Name, convey.ShouldEqual, occurName)
		}
		checkSteps(uboeInterconType, "uboeParameterPlaneFaultRecover", "uboeParameterPlaneFaultOccur")
		checkSteps(ubgInterconType, "a960UBGParameterPlaneFaultRecover", "a960UBGParameterPlaneFaultOccur")
		checkSteps(0, "a960UBGParameterPlaneFaultRecover", "a960UBGParameterPlaneFaultOccur")
	})
}

// TestA960ParameterPlaneFaultStepsBody tests the parameter plane recover and occur steps. The UBG
// original code lives in the network field, the precise code follows the ports that are still down.
func TestA960ParameterPlaneFaultStepsBody(t *testing.T) {
	convey.Convey("test A960 parameter plane fault steps", t, func() {
		defer func() {
			ParamOption = Option{}
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
			a960LastPortDownCounts = make(map[int32]a960PortDownCounts, GeneralMapSize)
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		// the port status helper queries the enable state, keep it wired in UT
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		patchPorts := func(downPorts []int, err error) *gomonkey.Patches {
			return gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if err != nil {
						return nil, err
					}
					return buildA960Ports(downPorts...), nil
				})
		}
		recoverInfos := []common.DevFaultInfo{
			{Assertion: common.FaultRecover, EventID: UBPortDownCode, LogicID: 0},
		}

		convey.Convey("every UBG port up clears the UBG codes and the original code", func() {
			device := &NpuDevice{
				LogicID:           0,
				FaultCodes:        []int64{UBSeparateFaultCode},
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode, UBGSubHealFaultCode},
			}
			patch := patchPorts(nil, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultRecover(0, recoverInfos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
			// the hyper plane codes are not touched by the parameter plane step
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{UBSeparateFaultCode})
		})

		convey.Convey("UBG ports still down update the level and keep the original code", func() {
			device := &NpuDevice{LogicID: 0,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode}}
			// three of the four UBG ports are still down
			patch := patchPorts([]int{16, 17, 18}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultRecover(0, recoverInfos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("the level is kept when it already matches the ports still down", func() {
			device := &NpuDevice{LogicID: 0,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode}}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultRecover(0, recoverInfos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("recover query failure keeps the parameter plane codes untouched", func() {
			previous := initLogicIDs
			initLogicIDs = nil
			defer func() { initLogicIDs = previous }()
			device := &NpuDevice{LogicID: 0,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode}}
			patch := patchPorts(nil, errors.New("mock error"))
			defer patch.Reset()
			a960UBGParameterPlaneFaultRecover(0, recoverInfos, device)
			convey.So(GetAndCleanLogicID(), convey.ShouldResemble, []int32{device.LogicID})
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGPreSeparateFaultCode})
		})

		convey.Convey("the recover event of another code is ignored", func() {
			device := &NpuDevice{LogicID: 0,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode}}
			patch := patchPorts(nil, nil)
			defer patch.Reset()
			infos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: LinkDownFaultCode, LogicID: 0},
			}
			a960UBGParameterPlaneFaultRecover(0, infos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("occur reports the original and precise codes immediately", func() {
			device := &NpuDevice{LogicID: 2}
			infos := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: UBPortDownCode, LogicID: 2},
				{Assertion: common.FaultOnce, EventID: UBPortDownCode, LogicID: 2},
			}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			a960UBGParameterPlaneFaultOccur(2, infos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("the once fault is cached for the end-of-cycle cleanup", func() {
			device := &NpuDevice{LogicID: 3,
				NetworkFaultCodes: []int64{UBPortDownCode}}
			infos := []common.DevFaultInfo{
				{Assertion: common.FaultOnce, EventID: UBPortDownCode, LogicID: 3},
			}
			a960UBGParameterPlaneFaultRecover(3, infos, device)
			convey.So(recoverNetworkFaultMap[3], convey.ShouldResemble, []int64{UBPortDownCode})
		})
	})
}

// TestClassifyFaultInfosForA960UBG tests the fault category of the A960 series. The UB port down
// fault code stays in the hyper plane category, it is split by the port position before the
// classification, see HandleA960UBPortFaultEvents
func TestClassifyFaultInfosForA960UBG(t *testing.T) {
	convey.Convey("test classify fault infos of the A960 series", t, func() {
		defer func() { ParamOption = Option{} }()
		ParamOption.RealCardType = Ascend960
		infos := []common.DevFaultInfo{{Assertion: common.FaultOccur, EventID: UBPortDownCode, LogicID: 0}}

		convey.Convey("the UB port down code stays in the hyper plane category", func() {
			ParamOption.SuperPodInterconType = ubgInterconType
			classified := ClassifyFaultInfos(infos)
			convey.So(len(classified[HyperPlaneFaultKey]), convey.ShouldEqual, 1)
			convey.So(classified[HyperPlaneFaultKey][0].EventID, convey.ShouldEqual, UBPortDownCode)
			convey.So(classified[ParameterPlaneFaultKey], convey.ShouldBeEmpty)
			convey.So(classified[ChipFaultKey], convey.ShouldBeEmpty)
		})

		convey.Convey("any other networking delivers the code to the hyper plane only", func() {
			ParamOption.SuperPodInterconType = 0
			classified := ClassifyFaultInfos(infos)
			convey.So(len(classified[HyperPlaneFaultKey]), convey.ShouldEqual, 1)
			convey.So(classified[ParameterPlaneFaultKey], convey.ShouldBeEmpty)
		})

		convey.Convey("the A5 card is not affected", func() {
			ParamOption.RealCardType = Ascend910A5
			ParamOption.SuperPodInterconType = ubgInterconType
			classified := ClassifyFaultInfos(infos)
			convey.So(len(classified[HyperPlaneFaultKey]), convey.ShouldEqual, 1)
			convey.So(classified[ParameterPlaneFaultKey], convey.ShouldBeEmpty)
		})

		convey.Convey("the other fault codes keep their own category", func() {
			ParamOption.SuperPodInterconType = ubgInterconType
			classified := ClassifyFaultInfos([]common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: UBOEPortDownCode, LogicID: 0},
				{Assertion: common.FaultOccur, EventID: CardDropFaultCode, LogicID: 0},
			})
			convey.So(len(classified[ParameterPlaneFaultKey]), convey.ShouldEqual, 1)
			convey.So(classified[ParameterPlaneFaultKey][0].EventID, convey.ShouldEqual, UBOEPortDownCode)
			convey.So(len(classified[ChipFaultKey]), convey.ShouldEqual, 1)
			convey.So(classified[HyperPlaneFaultKey], convey.ShouldBeEmpty)
		})

		convey.Convey("the other hyper plane codes are delivered to the hyper plane only", func() {
			ParamOption.SuperPodInterconType = ubgInterconType
			classified := ClassifyFaultInfos([]common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBSeparateFaultCode, LogicID: 0},
			})
			convey.So(len(classified[HyperPlaneFaultKey]), convey.ShouldEqual, 1)
			convey.So(classified[ParameterPlaneFaultKey], convey.ShouldBeEmpty)
		})
	})
}

// TestA960UBPortFaultEntryDispatch tests that the UB port down fault events of the A960 series in
// UBG networking are split by the port position and each plane handles its own codes
func TestA960UBPortFaultEntryDispatch(t *testing.T) {
	convey.Convey("test A960 UB port fault entry dispatch", t, func() {
		defer func() {
			ParamOption = Option{}
			ubFaultRecoverTime = 0
			recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
			a960LastPortDownCounts = make(map[int32]a960PortDownCounts, GeneralMapSize)
			initLogicIDs = nil
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		occur := []common.DevFaultInfo{{Assertion: common.FaultOccur, EventID: UBPortDownCode, LogicID: 0}}
		recoverInfos := []common.DevFaultInfo{{Assertion: common.FaultRecover, EventID: UBPortDownCode, LogicID: 0}}

		convey.Convey("a UBG port down event only reaches the parameter plane", func() {
			device := &NpuDevice{LogicID: 0}
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(16), nil })
			defer patch.Reset()
			remaining := HandleA960UBPortFaultEvents(0, occur, device)
			convey.So(remaining, convey.ShouldBeEmpty)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("a hyper plane port down event only reaches the hyper plane", func() {
			device := &NpuDevice{LogicID: 1}
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1), nil })
			defer patch.Reset()
			remaining := HandleA960UBPortFaultEvents(1, occur, device)
			convey.So(remaining, convey.ShouldBeEmpty)
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("both ports down deliver the event to both planes", func() {
			device := &NpuDevice{LogicID: 2}
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1, 16), nil })
			defer patch.Reset()
			remaining := HandleA960UBPortFaultEvents(2, occur, device)
			convey.So(remaining, convey.ShouldBeEmpty)
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("a recover event of the UBG plane clears the UBG codes only", func() {
			device := &NpuDevice{
				LogicID:           3,
				FaultCodes:        []int64{UBPortDownCode, UBSeparateFaultCode},
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode},
			}
			// the UBG ports recovered, the hyper plane ports did not change
			a960LastPortDownCounts[3] = a960PortDownCounts{ubDownCnt: 1, ubgDownCnt: 1}
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1), nil })
			defer patch.Reset()
			remaining := HandleA960UBPortFaultEvents(3, recoverInfos, device)
			convey.So(remaining, convey.ShouldBeEmpty)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
			// the hyper plane codes are untouched and the window stays closed
			convey.So(device.FaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBSeparateFaultCode})
			convey.So(ubFaultRecoverTime, convey.ShouldEqual, 0)
		})

		convey.Convey("a recover event of the UBG plane with some ports still down updates the level", func() {
			device := &NpuDevice{
				LogicID:           4,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode},
			}
			a960LastPortDownCounts[4] = a960PortDownCounts{ubDownCnt: 0, ubgDownCnt: 4}
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(16, 17, 18), nil })
			defer patch.Reset()
			HandleA960UBPortFaultEvents(4, recoverInfos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("a recover event clears the UBG codes when the last count is already zero", func() {
			device := &NpuDevice{
				LogicID:           10,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode},
			}
			a960LastPortDownCounts[10] = a960PortDownCounts{ubDownCnt: 0, ubgDownCnt: 0}
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(), nil })
			defer patch.Reset()
			remaining := HandleA960UBPortFaultEvents(10, recoverInfos, device)
			convey.So(remaining, convey.ShouldBeEmpty)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("a recover event of the hyper plane clears the hyper plane code only", func() {
			device := &NpuDevice{
				LogicID:           5,
				FaultCodes:        []int64{UBPortDownCode, UBSeparateFaultCode},
				NetworkFaultCodes: []int64{UBPortDownCode},
			}
			// the hyper plane ports recovered, the UBG ports did not change
			a960LastPortDownCounts[5] = a960PortDownCounts{ubDownCnt: 1, ubgDownCnt: 1}
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(16), nil })
			defer patch.Reset()
			HandleA960UBPortFaultEvents(5, recoverInfos, device)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(ubFaultRecoverTime, convey.ShouldEqual, 0)
		})

		convey.Convey("a hyper plane recover with some ports still down opens the window", func() {
			device := &NpuDevice{
				LogicID:           6,
				FaultCodes:        []int64{UBPortDownCode, UBSeparateFaultCode},
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode},
			}
			a960LastPortDownCounts[6] = a960PortDownCounts{ubDownCnt: 2, ubgDownCnt: 1}
			// one hyper plane port recovered, one is still down, the UBG port did not change
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1, 16), nil })
			defer patch.Reset()
			HandleA960UBPortFaultEvents(6, recoverInfos, device)
			convey.So(device.FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode})
			convey.So(ubFaultRecoverTime, convey.ShouldNotEqual, 0)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGPreSeparateFaultCode})
		})

		convey.Convey("a failed port query during recovery schedules a retry", func() {
			initLogicIDs = nil
			queries := 0
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					queries++
					if queries == 1 {
						// Classification sees all ports up before the recovery query fails.
						return buildA960Ports(), nil
					}
					return nil, errors.New("recovery query failed")
				})
			defer patch.Reset()
			checkRecovery := func(device *NpuDevice) {
				recoverInfos[0].LogicID = device.LogicID
				HandleA960UBPortFaultEvents(device.LogicID, recoverInfos, device)
				convey.So(queries, convey.ShouldEqual, 2)
				convey.So(GetAndCleanLogicID(), convey.ShouldResemble, []int32{device.LogicID})
			}

			convey.Convey("the hyper plane keeps its fault codes", func() {
				device := &NpuDevice{LogicID: 8, FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}}
				checkRecovery(device)
				convey.So(device.FaultCodes, convey.ShouldResemble, []int64{UBPortDownCode, UBSeparateFaultCode})
			})

			convey.Convey("the UBG parameter plane keeps its fault codes", func() {
				device := &NpuDevice{LogicID: 9, NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode}}
				checkRecovery(device)
				convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
					[]int64{UBPortDownCode, UBGPreSeparateFaultCode})
			})
		})

		convey.Convey("a port query failure skips the dispatch and marks the device for re-sync", func() {
			device := &NpuDevice{LogicID: 7}
			initLogicIDs = nil
			patch := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return nil, errors.New("mock error") })
			defer patch.Reset()
			remaining := HandleA960UBPortFaultEvents(7, occur, device)
			convey.So(remaining, convey.ShouldBeEmpty)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
			convey.So(Int32Tool.Contains(initLogicIDs, 7), convey.ShouldBeTrue)
		})

		convey.Convey("the other fault codes are returned unchanged", func() {
			device := &NpuDevice{LogicID: 8}
			infos := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: LinkDownFaultCode, LogicID: 8},
			}
			remaining := HandleA960UBPortFaultEvents(8, infos, device)
			convey.So(len(remaining), convey.ShouldEqual, 1)
			convey.So(remaining[0].EventID, convey.ShouldEqual, LinkDownFaultCode)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("any other networking keeps the events for the normal classification", func() {
			ParamOption.SuperPodInterconType = 0
			device := &NpuDevice{LogicID: 9}
			remaining := HandleA960UBPortFaultEvents(9, occur, device)
			convey.So(len(remaining), convey.ShouldEqual, 1)
			convey.So(remaining[0].EventID, convey.ShouldEqual, UBPortDownCode)
			convey.So(device.FaultCodes, convey.ShouldBeEmpty)
		})
	})
}

// TestMendA960HyperPlaneFaultEvents tests the hyper plane mending of the A960 series in UBG
// networking: the original code lives in the chip field and only the non-UBG ports are judged
func TestMendA960HyperPlaneFaultEvents(t *testing.T) {
	convey.Convey("test MendA960HyperPlaneFaultEvents", t, func() {
		defer func() { ParamOption = Option{} }()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		patchPorts := func(downPorts []int, err error) *gomonkey.Patches {
			return gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if err != nil {
						return nil, err
					}
					return buildA960Ports(downPorts...), nil
				})
		}

		convey.Convey("no event when the hyper plane original code matches the port state", func() {
			device := &NpuDevice{LogicID: 0,
				FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}}
			patch := patchPorts([]int{1}, nil)
			defer patch.Reset()
			MendA960HyperPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a missing hyper plane original code generates an occur event", func() {
			device := &NpuDevice{LogicID: 1}
			patch := patchPorts([]int{1}, nil)
			defer patch.Reset()
			MendA960HyperPlaneFaultEvents(device)
			faultInfo := GetAndCleanFaultInfo()[1]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, common.FaultOccur)
		})

		convey.Convey("a stale hyper plane original code generates a recover event", func() {
			device := &NpuDevice{LogicID: 2,
				FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}}
			patch := patchPorts(nil, nil)
			defer patch.Reset()
			MendA960HyperPlaneFaultEvents(device)
			faultInfo := GetAndCleanFaultInfo()[2]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, common.FaultRecover)
		})

		convey.Convey("a UBG port fault generates no hyper plane event", func() {
			device := &NpuDevice{LogicID: 3}
			patch := patchPorts([]int{16, 17, 18, 19}, nil)
			defer patch.Reset()
			MendA960HyperPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a UBG original code in the network field generates no hyper plane event", func() {
			device := &NpuDevice{LogicID: 4,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode}}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			MendA960HyperPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a port query failure generates no event", func() {
			device := &NpuDevice{LogicID: 5}
			patch := patchPorts(nil, errors.New("mock error"))
			defer patch.Reset()
			MendA960HyperPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a dropped device is skipped", func() {
			device := &NpuDevice{LogicID: 6, CardDrop: true}
			MendA960HyperPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("any other networking does nothing", func() {
			ParamOption.SuperPodInterconType = 0
			device := &NpuDevice{LogicID: 7}
			MendA960HyperPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})
	})
}

// TestMendA960UBGParamPlaneFaultEvents tests the parameter plane mending of the A960 series in UBG
// networking: the original code lives in the network field and only the UBG ports are judged
func TestMendA960UBGParamPlaneFaultEvents(t *testing.T) {
	convey.Convey("test MendA960UBGParamPlaneFaultEvents", t, func() {
		defer func() { ParamOption = Option{} }()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()
		patchPorts := func(downPorts []int, err error) *gomonkey.Patches {
			return gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) {
					if err != nil {
						return nil, err
					}
					return buildA960Ports(downPorts...), nil
				})
		}

		convey.Convey("no event when the UBG original code matches the port state", func() {
			device := &NpuDevice{LogicID: 10,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode}}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a missing UBG original code generates an occur event", func() {
			device := &NpuDevice{LogicID: 11, NetworkFaultCodes: []int64{UBGSubHealFaultCode}}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			faultInfo := GetAndCleanFaultInfo()[11]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, common.FaultOccur)
		})

		convey.Convey("a stale UBG original code generates a recover event", func() {
			device := &NpuDevice{LogicID: 12,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode}}
			patch := patchPorts(nil, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			faultInfo := GetAndCleanFaultInfo()[12]
			convey.So(len(faultInfo), convey.ShouldEqual, 1)
			convey.So(faultInfo[0].EventID, convey.ShouldEqual, UBPortDownCode)
			convey.So(faultInfo[0].Assertion, convey.ShouldEqual, common.FaultRecover)
		})

		convey.Convey("a hyper plane port fault generates no UBG event", func() {
			device := &NpuDevice{LogicID: 13}
			patch := patchPorts([]int{1}, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a hyper plane original code in the chip field generates no UBG event", func() {
			device := &NpuDevice{LogicID: 14,
				FaultCodes: []int64{UBPortDownCode, UBSeparateFaultCode}}
			patch := patchPorts(nil, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a port query failure generates no event", func() {
			device := &NpuDevice{LogicID: 15}
			patch := patchPorts(nil, errors.New("mock error"))
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a dropped device is skipped", func() {
			device := &NpuDevice{LogicID: 16, CardDrop: true}
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
		})

		convey.Convey("a stale UBG level is corrected without generating an event", func() {
			device := &NpuDevice{LogicID: 18,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode},
				FaultTimeMap:      map[int64]int64{UBPortDownCode: 1234}}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
			convey.So(device.FaultTimeMap[UBGSubHealFaultCode], convey.ShouldEqual, 1234)
		})

		convey.Convey("the UBG level is promoted when every wired UBG port is down", func() {
			device := &NpuDevice{LogicID: 19,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGSubHealFaultCode}}
			patch := patchPorts([]int{16, 17, 18, 19}, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGPreSeparateFaultCode})
		})

		convey.Convey("a missing precise code is produced when the original code exists", func() {
			device := &NpuDevice{LogicID: 20, NetworkFaultCodes: []int64{UBPortDownCode}}
			patch := patchPorts([]int{16}, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGSubHealFaultCode})
		})

		convey.Convey("a residual precise code without the original code is cleared", func() {
			device := &NpuDevice{LogicID: 21, NetworkFaultCodes: []int64{UBGPreSeparateFaultCode}}
			patch := patchPorts(nil, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("a matching UBG level keeps the codes without an event", func() {
			device := &NpuDevice{LogicID: 22,
				NetworkFaultCodes: []int64{UBPortDownCode, UBGPreSeparateFaultCode}}
			patch := patchPorts([]int{16, 17, 18, 19}, nil)
			defer patch.Reset()
			MendA960UBGParamPlaneFaultEvents(device)
			convey.So(len(GetAndCleanFaultInfo()), convey.ShouldEqual, 0)
			convey.So(device.NetworkFaultCodes, convey.ShouldResemble,
				[]int64{UBPortDownCode, UBGPreSeparateFaultCode})
		})
	})
}

// TestA960UBOEFaultSteps tests that A960 handles UBOE port down events like A5 only in UBOE networking.
func TestA960UBOEFaultSteps(t *testing.T) {
	convey.Convey("test A960 UBOE port down fault", t, func() {
		defer func() {
			ParamOption = Option{}
			recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = uboeInterconType
		// A5 counts the ports whose type is ETH, so only the snapshot is mocked here
		patchSnapshot := func(downCnt int) *gomonkey.Patches {
			return gomonkey.ApplyFunc(hccn.GetUBPortsDownSnapshot,
				func(phyID int32) (common.UBPortsDownSnapshot, error) {
					return common.UBPortsDownSnapshot{BondingDownCnt: downCnt}, nil
				})
		}

		convey.Convey("one bonding port down reports the sub healthy code", func() {
			device := &NpuDevice{LogicID: 0}
			patch := patchSnapshot(1)
			defer patch.Reset()
			occur := []common.DevFaultInfo{{Assertion: common.FaultOccur, EventID: UBOEPortDownCode, LogicID: 0}}
			SetNetworkNewFaultAndCacheOnceRecoverFault(0, occur, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOESubHealFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldNotContain, UBOEPreSeparateFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOEPortDownCode)
		})

		convey.Convey("two bonding ports down report the pre separate code", func() {
			device := &NpuDevice{LogicID: 1}
			patch := patchSnapshot(2)
			defer patch.Reset()
			occur := []common.DevFaultInfo{{Assertion: common.FaultOccur, EventID: UBOEPortDownCode, LogicID: 1}}
			SetNetworkNewFaultAndCacheOnceRecoverFault(1, occur, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOEPreSeparateFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldNotContain, UBOESubHealFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOEPortDownCode)
		})

		convey.Convey("no bonding port down records nothing", func() {
			device := &NpuDevice{LogicID: 2}
			patch := patchSnapshot(0)
			defer patch.Reset()
			occur := []common.DevFaultInfo{{Assertion: common.FaultOccur, EventID: UBOEPortDownCode, LogicID: 2}}
			SetNetworkNewFaultAndCacheOnceRecoverFault(2, occur, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("recover reports the precise code again by the ports still down", func() {
			device := &NpuDevice{
				LogicID:           3,
				NetworkFaultCodes: []int64{UBOEPortDownCode, UBOEPreSeparateFaultCode},
			}
			patch := patchSnapshot(1)
			defer patch.Reset()
			recoverInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBOEPortDownCode, LogicID: 3},
			}
			SetNetworkNewFaultAndCacheOnceRecoverFault(3, recoverInfos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldNotContain, UBOEPreSeparateFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOESubHealFaultCode)
			convey.So(device.NetworkFaultCodes, convey.ShouldContain, UBOEPortDownCode)
		})

		convey.Convey("recover with every port up clears all the codes", func() {
			device := &NpuDevice{
				LogicID:           4,
				NetworkFaultCodes: []int64{UBOEPortDownCode, UBOESubHealFaultCode},
			}
			patch := patchSnapshot(0)
			defer patch.Reset()
			recoverInfos := []common.DevFaultInfo{
				{Assertion: common.FaultRecover, EventID: UBOEPortDownCode, LogicID: 4},
			}
			SetNetworkNewFaultAndCacheOnceRecoverFault(4, recoverInfos, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("UBG networking ignores the UBOE port down code", func() {
			ParamOption.SuperPodInterconType = ubgInterconType
			device := &NpuDevice{LogicID: 5}
			occur := []common.DevFaultInfo{{Assertion: common.FaultOccur, EventID: UBOEPortDownCode, LogicID: 5}}
			SetNetworkNewFaultAndCacheOnceRecoverFault(5, occur, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})

		convey.Convey("unknown networking ignores RoCE and UBOE port down events", func() {
			ParamOption.SuperPodInterconType = 0
			device := &NpuDevice{LogicID: 5}
			occur := []common.DevFaultInfo{
				{Assertion: common.FaultOccur, EventID: LinkDownFaultCode, LogicID: 5},
				{Assertion: common.FaultOccur, EventID: UBOEPortDownCode, LogicID: 5},
			}
			SetNetworkNewFaultAndCacheOnceRecoverFault(5, occur, device)
			convey.So(device.NetworkFaultCodes, convey.ShouldBeEmpty)
		})
	})
}
