// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.

package rackopt

import (
	"testing"

	convey "github.com/smartystreets/goconvey/convey"

	"clusterd/pkg/common/constant"
)

func TestValidRaBlock(t *testing.T) {
	convey.Convey("validRaBlock", t, func() {
		convey.Convey("power of two in range", func() {
			convey.So(validRaBlock(1), convey.ShouldBeTrue)
			convey.So(validRaBlock(2), convey.ShouldBeTrue)
			convey.So(validRaBlock(8), convey.ShouldBeTrue)
			convey.So(validRaBlock(16), convey.ShouldBeTrue)
			convey.So(validRaBlock(64), convey.ShouldBeTrue)
		})
		convey.Convey("non power of two or out of range", func() {
			convey.So(validRaBlock(0), convey.ShouldBeFalse)
			convey.So(validRaBlock(3), convey.ShouldBeFalse)
			convey.So(validRaBlock(6), convey.ShouldBeFalse)
			convey.So(validRaBlock(65), convey.ShouldBeFalse)
			convey.So(validRaBlock(128), convey.ShouldBeFalse)
		})
	})
}

func TestParsePhyIds(t *testing.T) {
	convey.Convey("parsePhyIds", t, func() {
		convey.Convey("npu-name list", func() {
			convey.So(parsePhyIds("npu-0,npu-1", "test-pod"), convey.ShouldResemble, []int{0, 1})
		})
		convey.Convey("bare id list", func() {
			convey.So(parsePhyIds("0,1", "test-pod"), convey.ShouldResemble, []int{0, 1})
		})
		convey.Convey("device type prefixed id", func() {
			convey.So(parsePhyIds("Ascend910-2", "test-pod"), convey.ShouldResemble, []int{2})
		})
		convey.Convey("invalid names are skipped", func() {
			convey.So(parsePhyIds("vnpu-0-1_0", "test-pod"), convey.ShouldResemble, []int{})
			convey.So(parsePhyIds("bad", "test-pod"), convey.ShouldResemble, []int{})
		})
	})
}

func TestSortedMapKeys(t *testing.T) {
	convey.Convey("sortedMapKeys", t, func() {
		input := map[string]struct{}{"10": {}, "0": {}, "2": {}, "1": {}}
		convey.So(sortedMapKeys(input), convey.ShouldResemble, []string{"0", "1", "2", "10"})
	})
}

func TestVirtualRackBuilderBuild(t *testing.T) {
	convey.Convey("virtualRackBuilder.build", t, func() {
		convey.Convey("same rack builds virtual rack", func() {
			b := &virtualRackBuilder{virtualRackID: 0}
			b.addPod(1, "node-1", "1", "0", []int{0, 1, 2, 3})
			b.addPod(0, "node-0", "0", "0", []int{0, 1, 2, 3})
			vrack, ok := b.build()
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(vrack.VirtualRackId, convey.ShouldEqual, 0)
			convey.So(vrack.Size, convey.ShouldEqual, 8)
			convey.So(vrack.OriginalRackId, convey.ShouldEqual, "0")
			convey.So(len(vrack.OriginalServers), convey.ShouldEqual, 2)
			convey.So(vrack.OriginalServers[0].ServerId, convey.ShouldEqual, 0)
			convey.So(vrack.OriginalServers[1].ServerId, convey.ShouldEqual, 1)
			convey.So(vrack.OriginalNpuMapping["0"], convey.ShouldResemble, []int{0, 1, 2, 3})
			convey.So(vrack.OriginalNpuMapping["1"], convey.ShouldResemble, []int{0, 1, 2, 3})
		})
		convey.Convey("cross rack virtual rack is skipped", func() {
			b := &virtualRackBuilder{virtualRackID: 0}
			b.addPod(0, "node-0", "0", "0", []int{0})
			b.addPod(1, "node-1", "1", "1", []int{0})
			_, ok := b.build()
			convey.So(ok, convey.ShouldBeFalse)
		})
	})
}

func TestUnhealthyPhyIds(t *testing.T) {
	convey.Convey("unhealthyPhyIds", t, func() {
		dev := &constant.AdvanceDeviceFaultCm{
			CardUnHealthy:    []string{"npu-0", "npu-3"},
			NetworkUnhealthy: []string{"npu-4"},
			FaultDeviceList: map[string][]constant.DeviceFault{
				"npu-5": {{FaultLevel: constant.SubHealthFault}},
				"npu-6": {{FaultLevel: constant.NotHandleFault}},
			},
		}
		set := unhealthyPhyIds(dev)
		convey.So(set.Has("0"), convey.ShouldBeTrue)
		convey.So(set.Has("3"), convey.ShouldBeTrue)
		convey.So(set.Has("4"), convey.ShouldBeTrue)
		convey.So(set.Has("5"), convey.ShouldBeTrue)
		convey.So(set.Has("6"), convey.ShouldBeFalse)
		convey.So(set.Has("7"), convey.ShouldBeFalse)
	})
}
