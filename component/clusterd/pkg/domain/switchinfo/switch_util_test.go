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

// Package switchinfo for

package switchinfo

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/smartystreets/goconvey/convey"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/common/util"
)

func TestMain(m *testing.M) {
	hwLogConfig := &hwlog.LogConfig{
		OnlyToStdout: true,
	}
	hwlog.InitRunLogger(hwLogConfig, nil)
	m.Run()
}

// TestParseSwitchInfoCM test
func TestParseSwitchInfoCM(t *testing.T) {
	convey.Convey("test parse switch info", t, func() {
		config := v1.ConfigMap{
			Data: map[string]string{api.SwitchInfoCMDataKey: "invalid"},
		}
		_, err := ParseSwitchInfoCM(&config)
		convey.So(err, convey.ShouldNotBeNil)
		config = v1.ConfigMap{
			Data: map[string]string{"invalid": "invalid"},
		}
		_, err = ParseSwitchInfoCM(&config)
		convey.So(err, convey.ShouldNotBeNil)
		swit := constant.SwitchFaultInfo{
			FaultInfo:            []constant.SimpleSwitchFaultInfo{},
			FaultLevel:           "FaultLevel",
			UpdateTime:           0,
			NodeStatus:           "Healthy",
			FaultTimeAndLevelMap: map[string]constant.FaultTimeAndLevel{},
		}
		bytes, err := json.Marshal(swit)
		convey.So(err, convey.ShouldBeNil)
		config = v1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name: constant.SwitchInfoPrefix + "testName",
			},
			Data: map[string]string{api.SwitchInfoCMDataKey: string(bytes)},
		}
		_, err = ParseSwitchInfoCM(&config)
		convey.So(err, convey.ShouldBeNil)
	})
}

// TestDeepCopy test deep copy
func TestDeepCopy(t *testing.T) {
	convey.Convey("test deep copy", t, func() {
		FaultLevel := "NotHandle"
		info := constant.SwitchInfo{
			SwitchFaultInfo: constant.SwitchFaultInfo{
				FaultInfo:  []constant.SimpleSwitchFaultInfo{},
				FaultLevel: FaultLevel,
				UpdateTime: time.Now().Unix(),
				NodeStatus: "Healthy",
			},
			CmName: "",
		}
		copied, err := DeepCopy(&info)
		convey.So(err, convey.ShouldBeNil)
		convey.So(copied.FaultLevel == FaultLevel, convey.ShouldBeTrue)
	})
}

func TestGetReportSwitchInfo(t *testing.T) {
	convey.Convey("Test getReportSwitchInfo", t, func() {
		switchInfo := constant.SimpleSwitchFaultInfo{AssembledFaultCode: "code1"}
		data, err := json.Marshal(switchInfo)
		convey.So(err, convey.ShouldBeNil)
		map1 := map[string]*constant.SwitchInfoFromCM{"job1": {
			SwitchFaultInfoFromCm: constant.SwitchFaultInfoFromCm{
				FaultCode:            []string{string(data)},
				FaultTimeAndLevelMap: map[string]constant.FaultTimeAndLevel{"code1": {}}}}}
		map2 := map[string]*constant.SwitchInfo{"job1": {SwitchFaultInfo: constant.SwitchFaultInfo{
			FaultInfo:            []constant.SimpleSwitchFaultInfo{switchInfo},
			FaultTimeAndLevelMap: map[string]constant.FaultTimeAndLevel{"code1": {}}}}}
		map3 := getReportSwitchInfo(map2)
		convey.So(util.ObjToString(map3) == util.ObjToString(map1), convey.ShouldBeTrue)
		convey.Convey("nil FaultTimeAndLevelMap replaced by empty map", func() {
			input := map[string]*constant.SwitchInfo{"job2": {SwitchFaultInfo: constant.SwitchFaultInfo{}}}
			output := getReportSwitchInfo(input)
			convey.So(output["job2"].FaultTimeAndLevelMap, convey.ShouldNotBeNil)
			convey.So(len(output["job2"].FaultTimeAndLevelMap), convey.ShouldEqual, 0)
			convey.So(strings.Contains(util.ObjToString(output), "null"), convey.ShouldBeFalse)
		})
	})

}

// TestBusinessDataIsNotEqual Test business data is not equal
func TestBusinessDataIsNotEqual(t *testing.T) {
	convey.Convey("Test Get Safe Data", t, func() {
		oldSwitch := constant.SwitchInfo{
			SwitchFaultInfo: constant.SwitchFaultInfo{
				FaultInfo:  []constant.SimpleSwitchFaultInfo{},
				FaultLevel: "FaultLevel",
				NodeStatus: "Unhealthy",
			},
		}
		newSwitch := oldSwitch
		notSame := constant.SwitchInfoBusinessDataIsNotEqual(&oldSwitch, &newSwitch)
		convey.So(notSame, convey.ShouldBeFalse)
		oldSwitch.NodeStatus = "Healthy"
		notSame = constant.SwitchInfoBusinessDataIsNotEqual(&oldSwitch, &newSwitch)
		convey.So(notSame, convey.ShouldBeTrue)
	})
}

// TestParseSimpleSwitchFaultInfo test parse simpleSwitchFaultInfo
func TestParseSimpleSwitchFaultInfo(t *testing.T) {
	convey.Convey("Test  parseSimpleSwitchFaultInfo", t, func() {
		convey.Convey("parse failed, should return empty struct and error", func() {
			dataList := []string{"EventType", "AssembledFaultCode"}
			faultInfo, err := parseSimpleSwitchFaultInfo(dataList, "cm")
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(faultInfo, convey.ShouldResemble, []constant.SimpleSwitchFaultInfo{})
		})
		convey.Convey("parse success", func() {
			dataList := []string{`{"AssembledFaultCode":"code1"}`}
			faultInfo, err := parseSimpleSwitchFaultInfo(dataList, "cm")
			convey.So(err, convey.ShouldBeNil)
			convey.So(faultInfo, convey.ShouldResemble,
				[]constant.SimpleSwitchFaultInfo{{AssembledFaultCode: "code1"}})
		})
	})
}
