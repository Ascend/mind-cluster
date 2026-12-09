// Copyright 2025 Huawei Technologies Co., Ltd.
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

// Package node test for statistic funcs about node
package node

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/api/annotation"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/node"
)

const (
	nodeSN   = "nodeSN"
	nodeName = "nodeName"
)

var nodeInfo *v1.Node

func TestUpdateNodeInfoCache(t *testing.T) {
	nodeInfo = &v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name:        nodeName,
			Annotations: map[string]string{annotation.NodeSNAnnotationDeprecated: nodeSN},
		},
	}

	convey.Convey("test func UpdateNodeInfoCache, node is nil", t, testUpdateCache)
	convey.Convey("test func UpdateNodeInfoCache, add node when node does not exist", t, testUpdateCacheNotExistWhenAdd)
	convey.Convey("test func UpdateNodeInfoCache, add node when node exist", t, testUpdateCacheExistWhenAdd)
	convey.Convey("test func UpdateNodeInfoCache, delete node when node exist", t, testUpdateCacheExistWhenDel)
	convey.Convey("test func UpdateNodeInfoCache, delete node when node does not exist", t, testUpdateCacheNotExistWhenDel)
	convey.Convey("test func UpdateNodeInfoCache, invalid operator", t, testUpdateCacheInvalidOpera)
	convey.Convey("test func UpdateNodeInfoCache, label does not exist", t, testLabelNotExist)
}

func testUpdateCache() {
	UpdateNodeInfoCache(nil, nil, constant.AddOperator)
	name, exist := node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, "")
	convey.So(exist, convey.ShouldEqual, false)
}

func testUpdateCacheNotExistWhenAdd() {
	name, exist := node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, "")
	convey.So(exist, convey.ShouldEqual, false)
	UpdateNodeInfoCache(nil, nodeInfo, constant.AddOperator)
	name, exist = node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, nodeName)
	convey.So(exist, convey.ShouldEqual, true)
}

func testUpdateCacheExistWhenAdd() {
	name, exist := node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, nodeName)
	convey.So(exist, convey.ShouldEqual, true)
	UpdateNodeInfoCache(nil, nodeInfo, constant.AddOperator)
	name, exist = node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, nodeName)
	convey.So(exist, convey.ShouldEqual, true)
}

func testUpdateCacheExistWhenDel() {
	name, exist := node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, nodeName)
	convey.So(exist, convey.ShouldEqual, true)
	UpdateNodeInfoCache(nil, nodeInfo, constant.DeleteOperator)
	name, exist = node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, "")
	convey.So(exist, convey.ShouldEqual, false)
}

func testUpdateCacheNotExistWhenDel() {
	name, exist := node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, "")
	convey.So(exist, convey.ShouldEqual, false)
	UpdateNodeInfoCache(nil, nodeInfo, constant.DeleteOperator)
	name, exist = node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, "")
	convey.So(exist, convey.ShouldEqual, false)
}

func testUpdateCacheInvalidOpera() {
	UpdateNodeInfoCache(nil, nodeInfo, "invalid operator")
	name, exist := node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, "")
	convey.So(exist, convey.ShouldEqual, false)
}

func testLabelNotExist() {
	node1 := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name:        nodeName,
			Annotations: map[string]string{"label not exist": nodeSN},
		},
	}
	UpdateNodeInfoCache(nil, node1, constant.AddOperator)
	name, exist := node.GetNodeNameBySN(nodeSN)
	convey.So(name, convey.ShouldEqual, "")
	convey.So(exist, convey.ShouldEqual, false)
}
