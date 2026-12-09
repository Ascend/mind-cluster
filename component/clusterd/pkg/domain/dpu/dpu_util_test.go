// Copyright 2026 Huawei Technologies Co., Ltd.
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

// Package dpu a series of dpu test function
package dpu

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/smartystreets/goconvey/convey"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
)

func mustMarshal(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

func TestParseDpuInfoCM(t *testing.T) {
	convey.Convey("test parse dpu info cm", t, func() {
		convey.Convey("valid cm with dpu info", func() {
			dpuInfoCfg := constant.DpuInfoCfg{
				DPUInfo: constant.DpuInfoBody{
					DPUList: []constant.DpuItem{
						{DeviceID: "0x8200", HcaName: "mlx5_0", FaultList: []constant.DpuFaultDetail{
							{FaultCode: "21000023", FaultLevel: "SubHealth"},
						}},
					},
				},
				UpdateTime: 1234567890,
			}
			data := mustMarshal(dpuInfoCfg)
			cm := &v1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: "dpuinfo-node1"},
				Data:       map[string]string{DpuInfoCMDataKey: data},
			}
			info, err := ParseDpuInfoCM(cm)
			convey.So(err, convey.ShouldBeNil)
			convey.So(info.CmName, convey.ShouldEqual, "dpuinfo-node1")
			convey.So(info.UpdateTime, convey.ShouldEqual, 1234567890)
			convey.So(len(info.DPUInfo.DPUList), convey.ShouldEqual, 1)
		})

		convey.Convey("cm without dpu info key", func() {
			cm := &v1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: "dpuinfo-node2"},
				Data:       map[string]string{"other": "val"},
			}
			_, err := ParseDpuInfoCM(cm)
			convey.So(err, convey.ShouldNotBeNil)
		})
	})
}

func TestDeepCopy(t *testing.T) {
	convey.Convey("test deep copy dpu info", t, func() {
		convey.Convey("copy non-nil dpu info", func() {
			original := &constant.DpuInfo{
				DpuInfoCfg: constant.DpuInfoCfg{
					DPUInfo: constant.DpuInfoBody{
						DPUList: []constant.DpuItem{
							{DeviceID: "0x8200", FaultList: []constant.DpuFaultDetail{
								{FaultCode: "21000023"},
							}},
						},
					},
					UpdateTime: 999,
				},
				CmName: "dpuinfo-node1",
			}
			copied := DeepCopy(original)
			convey.So(copied.CmName, convey.ShouldEqual, "dpuinfo-node1")
			convey.So(copied.DPUInfo.DPUList[0].DeviceID, convey.ShouldEqual, "0x8200")
			// modify copy, original should not change
			copied.DPUInfo.DPUList[0].DeviceID = "changed"
			convey.So(original.DPUInfo.DPUList[0].DeviceID, convey.ShouldEqual, "0x8200")
		})

		convey.Convey("copy nil", func() {
			convey.So(DeepCopy(nil), convey.ShouldBeNil)
		})
	})
}

func TestGetSafeData(t *testing.T) {
	convey.Convey("test get safe data", t, func() {
		convey.Convey("empty map returns empty slice", func() {
			result := GetSafeData(map[string]*constant.DpuInfo{})
			convey.So(len(result), convey.ShouldEqual, 0)
		})

		convey.Convey("single node returns one chunk", func() {
			dpuInfos := map[string]*constant.DpuInfo{
				"dpuinfo-node1": {
					DpuInfoCfg: constant.DpuInfoCfg{
						DPUInfo: constant.DpuInfoBody{
							DPUList: []constant.DpuItem{
								{DeviceID: "0x8200"},
							},
						},
						UpdateTime: 100,
					},
					CmName: "dpuinfo-node1",
				},
			}
			result := GetSafeData(dpuInfos)
			convey.So(len(result), convey.ShouldEqual, 1)
			convey.So(len(result[0]) > 0, convey.ShouldBeTrue)
		})
	})
}

func TestNormalizeDpuInfoCfg(t *testing.T) {
	convey.Convey("test normalizeDpuInfoCfg", t, func() {
		convey.Convey("nil slices replaced by empty slices", func() {
			info := &constant.DpuInfo{
				DpuInfoCfg: constant.DpuInfoCfg{
					DPUInfo: constant.DpuInfoBody{
						DPUList: []constant.DpuItem{
							{DeviceID: "0x8200"},
						},
						NodeEvent: &constant.DpuNodeEvent{NodeName: "node1"},
					},
					UpdateTime: 100,
				},
			}
			cfg := normalizeDpuInfoCfg(info)
			convey.So(cfg.DPUInfo.DPUList, convey.ShouldNotBeNil)
			convey.So(cfg.DPUInfo.DPUList[0].FaultList, convey.ShouldNotBeNil)
			convey.So(len(cfg.DPUInfo.DPUList[0].FaultList), convey.ShouldEqual, 0)
			convey.So(cfg.DPUInfo.DPUList[0].AffectedNPU, convey.ShouldNotBeNil)
			convey.So(len(cfg.DPUInfo.DPUList[0].AffectedNPU), convey.ShouldEqual, 0)
			convey.So(cfg.DPUInfo.NodeEvent.FaultList, convey.ShouldNotBeNil)
			convey.So(len(cfg.DPUInfo.NodeEvent.FaultList), convey.ShouldEqual, 0)
		})

		convey.Convey("nil dpu list and nil nodeEvent", func() {
			info := &constant.DpuInfo{
				DpuInfoCfg: constant.DpuInfoCfg{
					DPUInfo: constant.DpuInfoBody{},
				},
			}
			cfg := normalizeDpuInfoCfg(info)
			convey.So(cfg.DPUInfo.DPUList, convey.ShouldNotBeNil)
			convey.So(len(cfg.DPUInfo.DPUList), convey.ShouldEqual, 0)
			convey.So(cfg.DPUInfo.NodeEvent, convey.ShouldBeNil)
		})

		convey.Convey("serialized report has no null", func() {
			info := &constant.DpuInfo{
				DpuInfoCfg: constant.DpuInfoCfg{
					DPUInfo: constant.DpuInfoBody{
						NodeEvent: &constant.DpuNodeEvent{},
					},
				},
			}
			out := mustMarshal(getReportDpuInfo(map[string]*constant.DpuInfo{"dpuinfo-node1": info}))
			convey.So(strings.Contains(out, "null"), convey.ShouldBeFalse)
		})
	})
}
