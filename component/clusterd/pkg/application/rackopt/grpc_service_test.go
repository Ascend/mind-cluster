/*
Copyright 2026 Huawei Technologies Co., Ltd.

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

package rackopt

import (
	"testing"

	convey "github.com/smartystreets/goconvey/convey"

	"clusterd/pkg/domain/rackopt"
)

func TestBuildRefs(t *testing.T) {
	convey.Convey("buildRefs", t, func() {
		// rack1 servers (server id 8..15), rack-local indexes 0..7.
		serverList := []rackopt.Server{
			{ServerId: 8, NodeName: "node-8"},
			{ServerId: 9, NodeName: "node-9"},
			{ServerId: 10, NodeName: "node-10"},
			{ServerId: 11, NodeName: "node-11"},
			{ServerId: 12, NodeName: "node-12"},
			{ServerId: 13, NodeName: "node-13"},
			{ServerId: 14, NodeName: "node-14"},
			{ServerId: 15, NodeName: "node-15"},
		}
		podByNode := map[string]string{"node-14": "pod-14", "node-13": "pod-13"}
		refs := buildNodeNpuRefs(serverList, []int{6, 5}, []int{0, 1, 2, 3, 4, 5, 6, 7}, podByNode)
		convey.So(len(refs), convey.ShouldEqual, 2)
		convey.So(refs[0].NodeName, convey.ShouldEqual, "node-14")
		convey.So(refs[0].PodName, convey.ShouldEqual, "pod-14")
		convey.So(refs[0].NpuList, convey.ShouldResemble, []int{0, 1, 2, 3})
		convey.So(refs[1].NodeName, convey.ShouldEqual, "node-13")
		convey.So(refs[1].NpuList, convey.ShouldResemble, []int{4, 5, 6, 7})
	})
}

func TestBuildTargetRefs(t *testing.T) {
	convey.Convey("buildTargetRefs", t, func() {
		serverList := []rackopt.Server{
			{ServerId: 8, NodeName: "node-8"},
			{ServerId: 9, NodeName: "node-9"},
			{ServerId: 10, NodeName: "node-10"},
			{ServerId: 11, NodeName: "node-11"},
			{ServerId: 12, NodeName: "node-12"},
			{ServerId: 13, NodeName: "node-13"},
			{ServerId: 14, NodeName: "node-14"},
			{ServerId: 15, NodeName: "node-15"},
		}
		refs := buildNodeNpuRefs(serverList, []int{0, 7}, []int{4, 5, 6, 7, 0, 1, 2, 3}, nil)
		convey.So(len(refs), convey.ShouldEqual, 2)
		convey.So(refs[0].NodeName, convey.ShouldEqual, "node-8")
		convey.So(refs[0].PodName, convey.ShouldEqual, "")
		convey.So(refs[0].NpuList, convey.ShouldResemble, []int{4, 5, 6, 7})
		convey.So(refs[1].NodeName, convey.ShouldEqual, "node-15")
		convey.So(refs[1].NpuList, convey.ShouldResemble, []int{0, 1, 2, 3})
	})
}
