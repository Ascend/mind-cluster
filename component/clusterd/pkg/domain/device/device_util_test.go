// Copyright 2024 Huawei Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package device a series of device test function
package device

import (
	"context"
	"fmt"
	"testing"

	"github.com/smartystreets/goconvey/convey"
	v1 "k8s.io/api/core/v1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/common/util"
)

var (
	testCmName          = "test-node-name"
	testDeviceCheckCode = "aaa60c794e2dbec298a2f3c18ea64dea9a1fd2ccdb0cc577b8dfe2c3c5966965"

	testDeviceKey1   = "key1"
	testDeviceValue1 = "value1"
	testDeviceKey2   = "key2"
	testDeviceValue2 = "value2"
)

func init() {
	hwLogConfig := hwlog.LogConfig{
		OnlyToStdout: true,
	}
	hwlog.InitRunLogger(&hwLogConfig, context.Background())
}

func TestParseDeviceInfoCM(t *testing.T) {
	convey.Convey("TestParseDeviceInfoCM", t, func() {
		convey.Convey("obj without DeviceInfoCfg key", func() {
			cm := &v1.ConfigMap{}
			cm.Name = testCmName
			_, err := ParseDeviceInfoCM(cm)
			convey.So(err.Error(), convey.ShouldEndWith, api.DeviceInfoCMDataKey)
		})
		convey.Convey("obj checkCode is not equal", func() {
			cm := &v1.ConfigMap{}
			cm.Name = testCmName
			devInfoCM := constant.DeviceInfoCM{}
			devInfoCM.CheckCode = ""
			devInfoCM.SuperPodID = 1
			devInfoCM.SuperPodID = 1
			devInfoCM.DeviceInfo = constant.DeviceInfoNoName{
				UpdateTime: 0,
			}
			cm.Data = map[string]string{}
			cm.Data[api.DeviceInfoCMDataKey] = util.ObjToString(devInfoCM)
			_, err := ParseDeviceInfoCM(cm)
			convey.So(err.Error(), convey.ShouldEqual, fmt.Sprintf("device info configmap %s is not valid", cm.Name))
		})
		convey.Convey("obj checkCode is equal", func() {
			cm := &v1.ConfigMap{}
			cm.Name = testCmName
			devInfoCM := constant.DeviceInfoCM{}
			devInfoCM.CheckCode = testDeviceCheckCode
			devInfoCM.SuperPodID = 1
			devInfoCM.SuperPodID = 1
			devInfoCM.DeviceInfo = constant.DeviceInfoNoName{
				UpdateTime: 0,
			}
			cm.Data = map[string]string{}
			cm.Data[api.DeviceInfoCMDataKey] = util.ObjToString(devInfoCM)
			_, err := ParseDeviceInfoCM(cm)
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func TestDeepCopy(t *testing.T) {
	convey.Convey("TestDeepCopy", t, func() {
		convey.Convey("info is nil", func() {
			deviceInfo := DeepCopy(nil)
			convey.So(deviceInfo, convey.ShouldEqual, nil)
		})
		convey.Convey("info is normal data", func() {
			device := &constant.DeviceInfo{}
			device.CmName = testCmName
			newDevice := DeepCopy(device)
			convey.So(device.CmName, convey.ShouldEqual, newDevice.CmName)
		})
	})
}

func TestBusinessDataIsNotEqual(t *testing.T) {
	convey.Convey("TestBusinessDataIsEqual", t, func() {
		convey.Convey("data is nil", func() {
			result := constant.DeviceInfoBusinessDataIsNotEqual(nil, nil)
			convey.So(result, convey.ShouldEqual, false)
		})
		convey.Convey("oldDevInfo is nil and devInfo is not nil", func() {
			result := constant.DeviceInfoBusinessDataIsNotEqual(nil, &constant.DeviceInfo{})
			convey.So(result, convey.ShouldEqual, true)
		})
		convey.Convey("business data is not equal", func() {
			newData := getTestDeviceInfo(map[string]string{testDeviceKey1: testDeviceValue1})
			oldData := &constant.DeviceInfo{}
			result := constant.DeviceInfoBusinessDataIsNotEqual(oldData, newData)
			convey.So(result, convey.ShouldEqual, true)
		})
		convey.Convey("business data is equal, other data is not equal", func() {
			newData := getTestDeviceInfo(map[string]string{testDeviceKey1: testDeviceValue1})
			oldData := getTestDeviceInfo(map[string]string{testDeviceKey2: testDeviceValue2})
			result := constant.DeviceInfoBusinessDataIsNotEqual(oldData, newData)
			convey.So(result, convey.ShouldEqual, true)
		})
		convey.Convey("business data is equal, other data is equal", func() {
			newData := getTestDeviceInfo(map[string]string{testDeviceKey1: testDeviceValue1})
			oldData := getTestDeviceInfo(map[string]string{testDeviceKey1: testDeviceValue1})
			result := constant.DeviceInfoBusinessDataIsNotEqual(oldData, newData)
			convey.So(result, convey.ShouldEqual, false)
		})
	})
}

func getTestDeviceInfo(deviceList map[string]string) *constant.DeviceInfo {
	return &constant.DeviceInfo{
		DeviceInfoNoName: constant.DeviceInfoNoName{
			DeviceList: deviceList,
		},
	}
}
