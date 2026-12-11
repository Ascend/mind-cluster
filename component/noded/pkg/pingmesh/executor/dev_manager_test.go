/*
Copyright 2025 Huawei Technologies Co., Ltd.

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

/*
Package executor is using for execute hccsping mesh
*/

package executor

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/devmanager"
	"ascend-common/devmanager/common"
	"nodeD/pkg/pingmesh/types"
	_ "nodeD/pkg/testtool"
)

func patchGetDeviceManagerByAutoInit(m *devmanager.DeviceManager, err error) *gomonkey.Patches {
	return gomonkey.ApplyFunc(devmanager.AutoInit, func(dType string, resetTimeout int) (devmanager.DeviceInterface, error) {
		return m, err
	})
}

func patchGetChipBaseInfos(chips []*common.ChipBaseInfo, err error) *gomonkey.Patches {
	return gomonkey.ApplyMethod(new(devmanager.DeviceManager), "GetChipBaseInfos",
		func(_ *devmanager.DeviceManager) ([]*common.ChipBaseInfo, error) {
			return chips, err
		})
}

func patchGetHccsPingMeshState(state int, err error) *gomonkey.Patches {
	return gomonkey.ApplyMethod(new(devmanager.DeviceManager), "GetHccsPingMeshState", func(
		*devmanager.DeviceManager, int32, int, uint) (int, error) {
		return state, err
	})
}

func patchGetSuperPodInfo(spInfo common.CgoSuperPodInfo, err error) *gomonkey.Patches {
	return gomonkey.ApplyMethod(new(devmanager.DeviceManager), "GetSuperPodInfo",
		func(*devmanager.DeviceManager, int32) (common.CgoSuperPodInfo, error) {
			return spInfo, err
		})
}

func TestNew(t *testing.T) {
	convey.Convey("Testing New", t, func() {
		convey.Convey("01-GetDeviceManager failed should return error", func() {
			patch := patchGetDeviceManagerByAutoInit(&devmanager.DeviceManager{}, errors.New("getDeviceManager failed"))
			defer patch.Reset()
			_, err := New()
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(errors.Is(err, ErrDeviceInfoUnavailable), convey.ShouldBeFalse)
		})
		m := &devmanager.DeviceManager{
			DevType: common.Ascend910A3,
		}
		patch := patchGetDeviceManagerByAutoInit(m, nil)
		defer patch.Reset()
		convey.Convey("02-GetChipBaseInfos failed should return error", func() {
			chipErr := errors.New("getChipBaseInfos failed")
			patch1 := patchGetChipBaseInfos(nil, chipErr)
			defer patch1.Reset()
			_, err := New()
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(errors.Is(err, ErrDeviceInfoUnavailable), convey.ShouldBeTrue)
			convey.So(errors.Is(err, chipErr), convey.ShouldBeTrue)
		})
		patch1 := patchGetChipBaseInfos([]*common.ChipBaseInfo{{}}, nil)
		defer patch1.Reset()
		convey.Convey("03-GetHccsPingMeshState failed should return error", func() {
			patch2 := patchGetHccsPingMeshState(0, errors.New("getHccsPingMeshState failed, error code: -99998"))
			defer patch2.Reset()
			_, err := New()
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(errors.Is(err, ErrDeviceInfoUnavailable), convey.ShouldBeFalse)
		})
		patch2 := patchGetHccsPingMeshState(0, nil)
		defer patch2.Reset()
		convey.Convey("04-GetSuperPodInfo failed should return error", func() {
			superPodErr := errors.New("getSuperPodInfo failed")
			patch3 := patchGetSuperPodInfo(common.CgoSuperPodInfo{}, superPodErr)
			defer patch3.Reset()
			_, err := New()
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(errors.Is(err, ErrDeviceInfoUnavailable), convey.ShouldBeTrue)
			convey.So(errors.Is(err, superPodErr), convey.ShouldBeTrue)
		})
		convey.Convey("05-GetSuperPodInfo success should return success", func() {
			patch3 := patchGetSuperPodInfo(common.CgoSuperPodInfo{}, nil)
			defer patch3.Reset()
			_, err := New()
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func TestStart(t *testing.T) {
	convey.Convey("Testing Start", t, func() {
		executor := &DevManager{
			devManager:    &devmanager.DeviceManagerMock{},
			wg:            &sync.WaitGroup{},
			commandChan:   make(chan *types.HccspingMeshPolicy, 1),
			currentPolicy: nil,
			chips:         map[string]*common.ChipBaseInfo{"0": {}},
			SuperPodId:    1,
		}
		var expected atomic.Int32
		executor.SetResultHandler(func(result *types.HccspingMeshResult) {
			expected.Add(1)
		})
		convey.Convey("01-activate is off will do nothing", func() {
			stopChan := make(chan struct{})
			go executor.Start(stopChan)
			executor.UpdateConfig(&types.HccspingMeshPolicy{
				Config: &types.HccspingMeshConfig{
					Activate: "off",
				},
				UID: "",
			})
			time.Sleep(1 * time.Second)
			convey.So(expected.Load(), convey.ShouldEqual, 0)
			close(stopChan)
		})
		convey.Convey("02-activate is on will change expected", func() {
			stopChan := make(chan struct{})
			go executor.Start(stopChan)
			executor.UpdateConfig(&types.HccspingMeshPolicy{
				Config: &types.HccspingMeshConfig{
					Activate:     "on",
					TaskInterval: 1,
				},
				DestAddr: map[string]types.DestinationAddress{
					"0": {0: "127.0.0.1"},
				},
			})
			const sleepNum = 11
			time.Sleep(sleepNum * time.Second)
			convey.So(expected.Load(), convey.ShouldEqual, 1)
			close(stopChan)
		})
	})
}

func TestStopLastTasks(t *testing.T) {
	convey.Convey("Testing stopLastTasks", t, func() {
		executor := &DevManager{
			devManager: &devmanager.DeviceManager{},
			currentPolicy: &types.HccspingMeshPolicy{
				DestAddr: map[string]types.DestinationAddress{
					"0": {
						1: "TEST",
					},
				},
			},
			chips: map[string]*common.ChipBaseInfo{"0": {}},
		}
		flag := false
		convey.Convey("01-when destAddr is valid, StopHccsPingMesh should be execute ", func() {
			patch := gomonkey.ApplyMethod(executor.devManager, "StopHccsPingMesh",
				func(_ *devmanager.DeviceManager, _ int32, _ int, _ uint) error {
					flag = true
					return nil
				})
			defer patch.Reset()
			executor.stopLastTasks()
			convey.So(flag, convey.ShouldBeTrue)
		})
	})
}
