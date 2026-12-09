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

// Package node a series of node function
package node

import (
	"fmt"
	"testing"
	"time"

	"github.com/smartystreets/goconvey/convey"
	v1 "k8s.io/api/core/v1"

	"ascend-common/api"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/common/util"
)

var (
	testCmName        = "test-node-name"
	testNodeCheckCode = "4c97cddcb947bd707778eb50b0986a69768afc2ef3e4f351db0b92e9d07d1fed"
)

func TestParseNodeInfoCM(t *testing.T) {
	convey.Convey("TestParseNodeInfoCM", t, func() {
		convey.Convey("obj is nil", func() {
			_, err := ParseNodeInfoCM(nil)
			convey.So(err.Error(), convey.ShouldEqual, "not node info configmap")
		})
		convey.Convey("obj without NodeInfo key, should return err", func() {
			cm := &v1.ConfigMap{}
			cm.Name = testCmName
			_, err := ParseNodeInfoCM(cm)
			convey.So(err.Error(), convey.ShouldEndWith, api.NodeInfoCMDataKey)
		})
		convey.Convey("obj checkCode is not equal, should return err", func() {
			cm := &v1.ConfigMap{}
			cm.Name = testCmName
			nodeInfoCM := constant.NodeInfoCM{}
			nodeInfoCM.CheckCode = ""
			nodeInfoCM.NodeInfo = constant.NodeInfoNoName{}
			cm.Data = map[string]string{}
			cm.Data[api.NodeInfoCMDataKey] = util.ObjToString(nodeInfoCM)
			_, err := ParseNodeInfoCM(cm)
			convey.So(err.Error(), convey.ShouldEqual, fmt.Sprintf("node info configmap %s is not valid", cm.Name))
		})
		convey.Convey("obj checkCode is equal, err should be nil", func() {
			cm := &v1.ConfigMap{}
			cm.Name = testCmName
			nodeInfoCM := constant.NodeInfoCM{}
			nodeInfoCM.CheckCode = testNodeCheckCode
			nodeInfoCM.NodeInfo = constant.NodeInfoNoName{}
			cm.Data = map[string]string{}
			cm.Data[api.NodeInfoCMDataKey] = util.ObjToString(nodeInfoCM)
			_, err := ParseNodeInfoCM(cm)
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func TestParseUpdateTime(t *testing.T) {
	convey.Convey("TestParseUpdateTime", t, func() {
		convey.Convey("updateTimeStr is empty", func() {
			result := parseUpdateTime("")
			convey.So(result, convey.ShouldEqual, 0)
		})
		convey.Convey("updateTimeStr is invalid", func() {
			result := parseUpdateTime("invalid-time")
			convey.So(result, convey.ShouldEqual, 0)
		})
		convey.Convey("updateTimeStr is valid RFC3339, should return milliseconds", func() {
			timeStr := "2024-01-01T00:00:00Z"
			parsed, err := time.Parse(time.RFC3339, timeStr)
			convey.So(err, convey.ShouldBeNil)
			result := parseUpdateTime(timeStr)
			convey.So(result, convey.ShouldEqual, parsed.UnixMilli())
		})
		convey.Convey("updateTimeStr with timezone offset, should return milliseconds", func() {
			timeStr := "2024-06-15T08:30:45+08:00"
			parsed, err := time.Parse(time.RFC3339, timeStr)
			convey.So(err, convey.ShouldBeNil)
			result := parseUpdateTime(timeStr)
			convey.So(result, convey.ShouldEqual, parsed.UnixMilli())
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
			node := &constant.NodeInfo{}
			node.CmName = testCmName
			newNode := DeepCopy(node)
			convey.So(newNode.CmName, convey.ShouldEqual, node.CmName)
		})
	})
}

func TestBusinessDataIsNotEqual(t *testing.T) {
	convey.Convey("Test BusinessDataIsNotEqual", t, func() {
		convey.Convey("both oldNodeInfo and newNodeInfo are nil", func() {
			result := constant.NodeInfoBusinessDataIsNotEqual(nil, nil)
			convey.So(result, convey.ShouldEqual, false)
		})
		convey.Convey("oldNodeInfo is nil,newNodeInfo is not nil", func() {
			newData := getTestNodeInfo("", nil)
			result := constant.NodeInfoBusinessDataIsNotEqual(nil, newData)

			convey.So(result, convey.ShouldEqual, true)
		})
		convey.Convey("oldNodeInfo and newNodeInfo are not equal", func() {
			newData := getTestNodeInfo("unhealthy", nil)
			oldData := getTestNodeInfo("healthy", nil)
			result := constant.NodeInfoBusinessDataIsNotEqual(newData, oldData)
			convey.So(result, convey.ShouldEqual, true)
		})
		convey.Convey("oldNodeInfo and newNodeInfo are equal", func() {
			newData := getTestNodeInfo("unhealthy", nil)
			oldData := getTestNodeInfo("unhealthy", nil)
			result := constant.NodeInfoBusinessDataIsNotEqual(newData, oldData)
			convey.So(result, convey.ShouldEqual, false)
		})
	})
}

func getTestNodeInfo(status string, faultList []*constant.FaultDev) *constant.NodeInfo {
	return &constant.NodeInfo{
		NodeInfoNoName: constant.NodeInfoNoName{
			NodeStatus:   status,
			FaultDevList: faultList,
		},
	}
}
