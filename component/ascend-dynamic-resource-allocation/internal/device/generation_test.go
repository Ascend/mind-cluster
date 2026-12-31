/*
 * Copyright 2026 Huawei Technologies Co., Ltd.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package device

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	. "github.com/smartystreets/goconvey/convey"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/utils/ptr"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	"ascend-common/devmanager/common"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// =============================================================================
// Test case data (decoupled from the test process below)
// =============================================================================

// listNpuDevicesCase is a data-driven case for ListNpuDevices on both 910 and
// 950 generations. The runner maps `scenario` to a specific gomonkey setup.
type listNpuDevicesCase struct {
	name      string
	scenario  string // "ok", "getDeviceListErr", "buildNpuDeviceErr"
	devNum    int32
	devList   []int32
	expectLen int
	expectErr bool
}

// ascend910ListCases covers ListNpuDevices branches for 910:
//   - GetDeviceList error
//   - zero devices (empty result, no error)
//   - happy path with several devices
//   - buildNpuDevice error mid-loop
var ascend910ListCases = []listNpuDevicesCase{
	{name: "GetDeviceList returns error", scenario: "getDeviceListErr", expectErr: true},
	{name: "zero devices", scenario: "ok", devNum: 0, devList: nil, expectLen: 0},
	{
		name:      "two devices happy path",
		scenario:  "ok",
		devNum:    2,
		devList:   []int32{0, 1},
		expectLen: 2,
	},
	{
		name:      "buildNpuDevice error mid-loop",
		scenario:  "buildNpuDeviceErr",
		devNum:    1,
		devList:   []int32{0},
		expectErr: true,
	},
}

// ascend950ListCases mirrors ascend910ListCases for the 950 generation.
var ascend950ListCases = []listNpuDevicesCase{
	{name: "GetDeviceList returns error", scenario: "getDeviceListErr", expectErr: true},
	{name: "zero devices", scenario: "ok", devNum: 0, devList: nil, expectLen: 0},
	{
		name:      "one device happy path",
		scenario:  "ok",
		devNum:    1,
		devList:   []int32{0},
		expectLen: 1,
	},
	{
		name:      "buildNpuDevice error mid-loop",
		scenario:  "buildNpuDeviceErr",
		devNum:    1,
		devList:   []int32{0},
		expectErr: true,
	},
}

// buildNpuDevice910Case covers the private 910 buildNpuDevice, which also
// exercises getDeviceIP branches through its success path.
type buildNpuDevice910Case struct {
	name      string
	scenario  string // "phyErr","cardErr","ipv4Ok","ipv4ErrIpv6Ok","ipv6LinkLocal","ipv6Err"
	logicID   int32
	expectIP  string
	expectErr bool
}

// buildNpu910Cases covers every branch of buildNpuDevice and getDeviceIP:
//   - GetPhysicIDFromLogicID error
//   - GetCardIDDeviceID error
//   - IPv4 path returns an address
//   - IPv4 error, IPv6 fallback returns an address
//   - IPv6 link-local address rejected (getDeviceIP errors, buildNpuDevice sets "")
//   - both IPv4 and IPv6 error (getDeviceIP errors, buildNpuDevice sets "")
var buildNpu910Cases = []buildNpuDevice910Case{
	{name: "GetPhysicIDFromLogicID error", scenario: "phyErr", expectErr: true},
	{name: "GetCardIDDeviceID error", scenario: "cardErr", expectErr: true},
	{name: "IPv4 address returned", scenario: "ipv4Ok", logicID: 0, expectIP: "192.168.0.1"},
	{name: "IPv4 error IPv6 fallback ok", scenario: "ipv4ErrIpv6Ok", logicID: 0, expectIP: "2001:db8::1"},
	{name: "IPv6 link-local rejected", scenario: "ipv6LinkLocal", logicID: 0, expectIP: ""},
	{name: "both IPv4 and IPv6 error", scenario: "ipv6Err", logicID: 0, expectIP: ""},
}

// getDeviceIP910Case covers getDeviceIP directly (white-box).
type getDeviceIP910Case struct {
	name      string
	scenario  string // "ipv4Ok","ipv4ErrIpv6Ok","ipv6LinkLocal","ipv6Err"
	logicID   int32
	expectIP  string
	expectErr bool
}

var getDeviceIP910Cases = []getDeviceIP910Case{
	{name: "IPv4 ok", scenario: "ipv4Ok", logicID: 0, expectIP: "192.168.0.1"},
	{name: "IPv4 error IPv6 ok", scenario: "ipv4ErrIpv6Ok", logicID: 0, expectIP: "2001:db8::1"},
	{name: "IPv6 link-local returns error", scenario: "ipv6LinkLocal", logicID: 0, expectErr: true},
	{name: "both IPv4 and IPv6 error", scenario: "ipv6Err", logicID: 0, expectErr: true},
}

// buildNpuDevice950Case covers the private 950 buildNpuDevice.
type buildNpuDevice950Case struct {
	name      string
	scenario  string // "phyErr","ok"
	logicID   int32
	expectErr bool
}

var buildNpu950Cases = []buildNpuDevice950Case{
	{name: "GetPhysicIDFromLogicID error", scenario: "phyErr", expectErr: true},
	{name: "happy path", scenario: "ok", logicID: 3, expectErr: false},
}

// patchGetChipInfoErr stubs DeviceManagerMock.GetChipInfo to fail.
func patchGetChipInfoErr(p *gomonkey.Patches) {
	p.ApplyMethod(dmmType, "GetChipInfo",
		func(_ *devmanager.DeviceManagerMock, _ int32) (*common.ChipInfo, error) {
			return nil, errSentinel
		})
}

// countChipInfoReads stubs GetChipInfo and counts how often it is called.
func countChipInfoReads(p *gomonkey.Patches,
	reply func(logicID int32) (*common.ChipInfo, error)) *int {
	reads := 0
	p.ApplyMethod(dmmType, "GetChipInfo",
		func(_ *devmanager.DeviceManagerMock, logicID int32) (*common.ChipInfo, error) {
			reads++
			return reply(logicID)
		})
	return &reads
}

// deviceAttrCase covers DeviceAttributes for both generations.
type deviceAttrCase struct {
	name string
	dev  NpuDevice
}

var deviceAttrCases = []deviceAttrCase{
	{name: "populated device", dev: NpuDevice{DevType: "Ascend910", PhyID: 7, LogicID: 3,
		AICore: 20, AICpu: 6, ChipName: common.Chip910}},
	{name: "zero-value device", dev: NpuDevice{}},
}

// commonGenCase covers AscendCommonGeneration SetDmgr/GetDevType/GetProductTypes.
type commonGenCase struct {
	name           string
	devType        string
	productTypes   []string
	expectDevType  string
	expectProducts int
}

var commonGenCases = []commonGenCase{
	{name: "910 type", devType: "Ascend910", productTypes: []string{"Ascend910"}, expectDevType: "Ascend910", expectProducts: 1},
	{name: "950 type", devType: "Ascend950", productTypes: []string{"Ascend950"}, expectDevType: "Ascend950", expectProducts: 1},
	{name: "empty product types", devType: "Ascend910", productTypes: nil, expectDevType: "Ascend910", expectProducts: 0},
}

// =============================================================================
// Shared gomonkey helpers (the "process" half)
// =============================================================================

var dmmType = reflect.TypeOf(&devmanager.DeviceManagerMock{})

// patchGetDeviceList stubs DeviceManagerMock.GetDeviceList.
func patchGetDeviceList(p *gomonkey.Patches, devNum int32, devList []int32, err error) {
	p.ApplyMethod(dmmType, "GetDeviceList",
		func(_ *devmanager.DeviceManagerMock) (int32, []int32, error) {
			return devNum, devList, err
		})
}

// patchGetProductTypeArray stubs DeviceManagerMock.GetProductTypeArray.
func patchGetProductTypeArray(p *gomonkey.Patches, products []string) {
	p.ApplyMethod(dmmType, "GetProductTypeArray",
		func(_ *devmanager.DeviceManagerMock) []string { return products })
}

// patchGetDevType stubs DeviceManagerMock.GetDevType.
func patchGetDevType(p *gomonkey.Patches, devType string) {
	p.ApplyMethod(dmmType, "GetDevType",
		func(_ *devmanager.DeviceManagerMock) string { return devType })
}

func patchGetDeviceHbmInfo(p *gomonkey.Patches, info *common.HbmInfo, err error) {
	p.ApplyMethod(dmmType, "GetDeviceHbmInfo",
		func(_ *devmanager.DeviceManagerMock, _ int32) (*common.HbmInfo, error) {
			return info, err
		})
}

func patchGetDeviceHbmInfoByLogicID(p *gomonkey.Patches,
	getInfo func(int32) (*common.HbmInfo, error)) {
	p.ApplyMethod(dmmType, "GetDeviceHbmInfo",
		func(_ *devmanager.DeviceManagerMock, logicID int32) (*common.HbmInfo, error) {
			return getInfo(logicID)
		})
}

// captureRunLog records the lines logged through one hwlog.RunLog method.
func captureRunLog(p *gomonkey.Patches, method string) *[]string {
	lines := make([]string, 0)
	p.ApplyMethodFunc(hwlog.RunLog, method, func(format string, args ...interface{}) {
		lines = append(lines, fmt.Sprintf(format, args...))
	})
	return &lines
}

// countVNPUInventoryReads stubs GetVirtualDeviceInfo and counts the reads.
func countVNPUInventoryReads(p *gomonkey.Patches,
	reply func(logicID int32) (common.VirtualDevInfo, error)) *int {
	reads := 0
	p.ApplyMethod(dmmType, "GetVirtualDeviceInfo",
		func(_ *devmanager.DeviceManagerMock, logicID int32) (common.VirtualDevInfo, error) {
			reads++
			return reply(logicID)
		})
	return &reads
}

// patch910CardIdentityByLogicID derives the phyID from the logicID.
func patch910CardIdentityByLogicID(p *gomonkey.Patches, phyID func(logicID int32) int32) {
	p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
		func(_ *devmanager.DeviceManagerMock, logicID int32) (int32, error) {
			return phyID(logicID), nil
		})
	p.ApplyMethod(dmmType, "GetCardIDDeviceID",
		func(_ *devmanager.DeviceManagerMock, _ int32) (int32, int32, error) { return 0, 0, nil })
	patch910IPScenario(p, "ipv4Ok")
}

func patchGetVirtualDeviceInfo(p *gomonkey.Patches, info common.VirtualDevInfo, err error) {
	p.ApplyMethod(dmmType, "GetVirtualDeviceInfo",
		func(_ *devmanager.DeviceManagerMock, _ int32) (common.VirtualDevInfo, error) {
			return info, err
		})
}

func patchGetVirtualDeviceInfoByLogicID(p *gomonkey.Patches,
	getInfo func(int32) (common.VirtualDevInfo, error)) {
	p.ApplyMethod(dmmType, "GetVirtualDeviceInfo",
		func(_ *devmanager.DeviceManagerMock, logicID int32) (common.VirtualDevInfo, error) {
			return getInfo(logicID)
		})
}

func newStaticVNPUInfo(vDevID uint32, template string, aiCore float32) common.VirtualDevInfo {
	return common.VirtualDevInfo{
		TotalResource: common.CgoSocTotalResource{VDevNum: 1},
		VDevInfo: []common.CgoVDevQueryStru{{
			VDevID: vDevID,
			QueryInfo: common.CgoVDevQueryInfo{
				Name:      template,
				Computing: common.CgoComputingResource{Aic: aiCore},
			},
		}},
	}
}

// patch910IPScenario stubs GetDeviceIPAddress for the named IP scenario. The
// double dispatches on ipType so a single stub serves both the v4 and v6
// fallback call paths that getDeviceIP performs.
func patch910IPScenario(p *gomonkey.Patches, scenario string) {
	p.ApplyMethod(dmmType, "GetDeviceIPAddress",
		func(_ *devmanager.DeviceManagerMock, _ int32, ipType int32) (string, error) {
			switch scenario {
			case "ipv4Ok":
				return "192.168.0.1", nil
			case "ipv4ErrIpv6Ok":
				if ipType == ipAddrTypeV4 {
					return "", errSentinel
				}
				return "2001:db8::1", nil
			case "ipv6LinkLocal":
				if ipType == ipAddrTypeV4 {
					return "", errSentinel
				}
				return "fe80::1", nil
			case "ipv6Err":
				return "", errSentinel
			}
			return "", nil
		})
}

// setup910BuildScenario applies the gomonkey stubs needed for one 910
// buildNpuDevice branch, identified by scenario. It is the bridge between the
// data-driven cases (buildNpu910Cases) and the actual test execution.
func setup910BuildScenario(p *gomonkey.Patches, scenario string) {
	phy := func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 1, nil }
	card := func(_ *devmanager.DeviceManagerMock, _ int32) (int32, int32, error) { return 0, 0, nil }
	switch scenario {
	case "phyErr":
		p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
			func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 0, errSentinel })
		return
	case "cardErr":
		p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID", phy)
		p.ApplyMethod(dmmType, "GetCardIDDeviceID",
			func(_ *devmanager.DeviceManagerMock, _ int32) (int32, int32, error) { return 0, 0, errSentinel })
		return
	}
	// success-oriented branches: phy + card succeed, IP behaviour varies.
	p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID", phy)
	p.ApplyMethod(dmmType, "GetCardIDDeviceID", card)
	patch910IPScenario(p, scenario)
}

// =============================================================================
// Test process (uses the case data above)
// =============================================================================

func TestAscendCommonGeneration(t *testing.T) {
	Convey("AscendCommonGeneration SetDmgr/GetDevType/GetProductTypes", t, func() {
		for idx, tc := range commonGenCases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				g := NewAscend910Generation() // embeds AscendCommonGeneration
				mock := &devmanager.DeviceManagerMock{DevType: tc.devType}
				p := gomonkey.NewPatches()
				defer p.Reset()
				patchGetProductTypeArray(p, tc.productTypes)
				g.SetDmgr(mock)
				So(g.GetDevType(), ShouldEqual, tc.expectDevType)
				So(len(g.GetProductTypes()), ShouldEqual, tc.expectProducts)
			})
		}
	})
}

func TestAscend910Generation_ListNpuDevices(t *testing.T) {
	Convey("Ascend910 ListNpuDevices", t, func() {
		for idx, tc := range ascend910ListCases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				g, _ := new910WithMock()
				p := gomonkey.NewPatches()
				defer p.Reset()
				switch tc.scenario {
				case "getDeviceListErr":
					patchGetDeviceList(p, 0, nil, errSentinel)
				case "ok":
					patchGetDeviceList(p, tc.devNum, tc.devList, nil)
					setup910BuildScenario(p, "ipv4Ok")
				case "buildNpuDeviceErr":
					patchGetDeviceList(p, tc.devNum, tc.devList, nil)
					setup910BuildScenario(p, "phyErr")
				}
				devs, err := g.ListNpuDevices()
				if tc.expectErr {
					So(err, ShouldNotBeNil)
					So(devs, ShouldBeNil)
				} else {
					So(err, ShouldBeNil)
					So(len(devs), ShouldEqual, tc.expectLen)
				}
			})
		}
	})
}

func TestAscend910Generation_buildNpuDevice(t *testing.T) {
	Convey("Ascend910 buildNpuDevice", t, func() {
		for idx, tc := range buildNpu910Cases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				g, _ := new910WithMock()
				p := gomonkey.NewPatches()
				defer p.Reset()
				setup910BuildScenario(p, tc.scenario)
				dev, err := g.buildNpuDevice(tc.logicID)
				if tc.expectErr {
					So(err, ShouldNotBeNil)
					So(dev, ShouldResemble, NpuDevice{})
				} else {
					So(err, ShouldBeNil)
					So(dev.IP, ShouldEqual, tc.expectIP)
					So(dev.DevType, ShouldEqual, api.Ascend910)
					So(dev.LogicID, ShouldEqual, tc.logicID)
				}
			})
		}
	})
}

func TestAscend910Generation_getDeviceIP(t *testing.T) {
	Convey("Ascend910 getDeviceIP", t, func() {
		for idx, tc := range getDeviceIP910Cases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				g, _ := new910WithMock()
				p := gomonkey.NewPatches()
				defer p.Reset()
				patch910IPScenario(p, tc.scenario)
				ip, err := g.getDeviceIP(tc.logicID)
				if tc.expectErr {
					So(err, ShouldNotBeNil)
					So(ip, ShouldEqual, "")
				} else {
					So(err, ShouldBeNil)
					So(ip, ShouldEqual, tc.expectIP)
				}
			})
		}
	})
}

func TestAscend910Generation_DeviceAttributes(t *testing.T) {
	Convey("Ascend910 DeviceAttributes reports physical identity", t, func() {
		g, _ := new910WithMock()
		for idx, tc := range deviceAttrCases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				attrs := g.DeviceAttributes(tc.dev)
				So(len(attrs), ShouldEqual, 6)
				So(*attrs[consts.AICoreNum].IntValue, ShouldEqual, tc.dev.AICore)
				So(*attrs[consts.AICpuNum].IntValue, ShouldEqual, tc.dev.AICpu)
				So(attrs[consts.MemorySize], ShouldResemble, resourceapi.DeviceAttribute{})
				So(attrs[attrKeyType], ShouldResemble,
					resourceapi.DeviceAttribute{StringValue: ptr.To(consts.NPUNamePrefix)})
				So(attrs[attrKeyPhysicID], ShouldResemble,
					resourceapi.DeviceAttribute{IntValue: ptr.To(int64(tc.dev.PhyID))})
				So(attrs[attrKeyChipName], ShouldResemble,
					resourceapi.DeviceAttribute{StringValue: ptr.To(tc.dev.ChipName)})
				So(attrs[attrKeyDeviceKind], ShouldResemble,
					resourceapi.DeviceAttribute{StringValue: ptr.To(string(tc.dev.Kind))})
			})
		}
		Convey("DeviceAttributes reads the snapshot and never DCMI", func() {
			p := gomonkey.NewPatches()
			defer p.Reset()
			reads := countChipInfoReads(p, func(int32) (*common.ChipInfo, error) {
				return &common.ChipInfo{Name: common.Chip910}, nil
			})
			attrs := g.DeviceAttributes(NpuDevice{LogicID: 1, ChipName: "910B"})
			So(*reads, ShouldEqual, 0)
			So(attrs[attrKeyChipName], ShouldResemble,
				resourceapi.DeviceAttribute{StringValue: ptr.To("910B")})
		})
	})
}

func TestAscend950Generation_ListNpuDevices(t *testing.T) {
	Convey("Ascend950 ListNpuDevices", t, func() {
		for idx, tc := range ascend950ListCases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				g, _ := new950WithMock()
				p := gomonkey.NewPatches()
				defer p.Reset()
				switch tc.scenario {
				case "getDeviceListErr":
					patchGetDeviceList(p, 0, nil, errSentinel)
				case "ok":
					patchGetDeviceList(p, tc.devNum, tc.devList, nil)
					p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
						func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 0, nil })
				case "buildNpuDeviceErr":
					patchGetDeviceList(p, tc.devNum, tc.devList, nil)
					p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
						func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 0, errSentinel })
				}
				devs, err := g.ListNpuDevices()
				if tc.expectErr {
					So(err, ShouldNotBeNil)
					So(devs, ShouldBeNil)
				} else {
					So(err, ShouldBeNil)
					So(len(devs), ShouldEqual, tc.expectLen)
				}
			})
		}
	})
}

func TestAscend950Generation_buildNpuDevice(t *testing.T) {
	Convey("Ascend950 buildNpuDevice", t, func() {
		for idx, tc := range buildNpu950Cases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				g, _ := new950WithMock()
				p := gomonkey.NewPatches()
				defer p.Reset()
				switch tc.scenario {
				case "phyErr":
					p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
						func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 0, errSentinel })
				case "ok":
					p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
						func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 5, nil })
				}
				dev, err := g.buildNpuDevice(tc.logicID)
				if tc.expectErr {
					So(err, ShouldNotBeNil)
					So(dev, ShouldResemble, NpuDevice{})
				} else {
					So(err, ShouldBeNil)
					So(dev.PhyID, ShouldEqual, 5)
					So(dev.LogicID, ShouldEqual, tc.logicID)
					So(dev.DevType, ShouldEqual, api.Ascend910A5)
					So(dev.DeviceName, ShouldEqual, "npu-5")
				}
			})
		}
	})
}

func TestAscend950Generation_DeviceAttributes(t *testing.T) {
	Convey("Ascend950 DeviceAttributes reports physical identity", t, func() {
		g, _ := new950WithMock()
		for idx, tc := range deviceAttrCases {
			Convey(fmt.Sprintf("case#%d %s", idx, tc.name), func() {
				attrs := g.DeviceAttributes(tc.dev)
				So(len(attrs), ShouldEqual, 4)
				So(attrs[attrKeyType], ShouldResemble,
					resourceapi.DeviceAttribute{StringValue: ptr.To(consts.NPUNamePrefix)})
				So(attrs[attrKeyPhysicID], ShouldResemble,
					resourceapi.DeviceAttribute{IntValue: ptr.To(int64(tc.dev.PhyID))})
				So(attrs[attrKeyChipName], ShouldResemble,
					resourceapi.DeviceAttribute{StringValue: ptr.To(tc.dev.ChipName)})
				So(attrs[attrKeyDeviceKind], ShouldResemble,
					resourceapi.DeviceAttribute{StringValue: ptr.To(string(tc.dev.Kind))})
			})
		}
		Convey("DeviceAttributes reads the snapshot and never DCMI", func() {
			p := gomonkey.NewPatches()
			defer p.Reset()
			reads := countChipInfoReads(p, func(int32) (*common.ChipInfo, error) {
				return &common.ChipInfo{Name: common.Chip910}, nil
			})
			attrs := g.DeviceAttributes(NpuDevice{LogicID: 1, ChipName: "910B"})
			So(*reads, ShouldEqual, 0)
			So(attrs[attrKeyChipName], ShouldResemble,
				resourceapi.DeviceAttribute{StringValue: ptr.To("910B")})
		})
	})
}

func TestAscend910Generation_ChipNameSnapshot(t *testing.T) {
	Convey("Ascend910 reads chipName once during enumeration", t, func() {
		g, _ := new910WithMock()
		Convey("buildNpuDevice stores the chip name in the snapshot", func() {
			p := gomonkey.NewPatches()
			defer p.Reset()
			setup910BuildScenario(p, "ipv4Ok")
			dev, err := g.buildNpuDevice(3)
			So(err, ShouldBeNil)
			So(dev.ChipName, ShouldEqual, common.Chip910)
		})
		Convey("an unreadable chip name keeps the card and publishes an empty chipName", func() {
			p := gomonkey.NewPatches()
			defer p.Reset()
			setup910BuildScenario(p, "ipv4Ok")
			patchGetChipInfoErr(p)
			dev, err := g.buildNpuDevice(3)
			So(err, ShouldBeNil)
			So(dev.ChipName, ShouldBeEmpty)
			So(g.DeviceAttributes(dev)[attrKeyChipName], ShouldResemble,
				resourceapi.DeviceAttribute{StringValue: ptr.To("")})
		})
		Convey("a static vNPU inherits the physical chip name", func() {
			physical := NpuDevice{DevType: api.Ascend910B, PhyID: 1, LogicID: 1, ChipName: "910B-HBM"}
			devs := g.buildStaticVNPUDevices(physical,
				newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 5))
			So(len(devs), ShouldEqual, 1)
			So(devs[0].ChipName, ShouldEqual, "910B-HBM")
		})
	})
}

func TestAscend950Generation_ChipNameSnapshot(t *testing.T) {
	Convey("Ascend950 reads chipName once during enumeration", t, func() {
		g, _ := new950WithMock()
		Convey("buildNpuDevice stores the chip name in the snapshot", func() {
			p := gomonkey.NewPatches()
			defer p.Reset()
			p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
				func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 3, nil })
			dev, err := g.buildNpuDevice(3)
			So(err, ShouldBeNil)
			So(dev.ChipName, ShouldEqual, common.Chip910)
		})
		Convey("an unreadable chip name keeps the card and publishes an empty chipName", func() {
			p := gomonkey.NewPatches()
			defer p.Reset()
			p.ApplyMethod(dmmType, "GetPhysicIDFromLogicID",
				func(_ *devmanager.DeviceManagerMock, _ int32) (int32, error) { return 3, nil })
			patchGetChipInfoErr(p)
			dev, err := g.buildNpuDevice(3)
			So(err, ShouldBeNil)
			So(dev.ChipName, ShouldBeEmpty)
			So(g.DeviceAttributes(dev)[attrKeyChipName], ShouldResemble,
				resourceapi.DeviceAttribute{StringValue: ptr.To("")})
		})
	})
}

func TestAscend960GenerationDiscovery(t *testing.T) {
	g, m := newAscend960GenerationForTest()
	devices, err := g.ListNpuDevices()
	if err != nil || len(devices) != 2 {
		t.Fatalf("discovery: devices=%+v error=%v", devices, err)
	}
	wantChipNames := []string{"Ascend960ModelA", "Ascend960ModelB"}
	for i, want := range []NpuDevice{
		{DevType: api.Ascend960, DeviceName: "npu-42", LogicID: 3, PhyID: 42, Kind: PhysicalDevice,
			ChipName: wantChipNames[0]},
		{DevType: api.Ascend960, DeviceName: "npu-45", LogicID: 7, PhyID: 45, Kind: PhysicalDevice,
			ChipName: wantChipNames[1]},
	} {
		if devices[i] != want {
			t.Fatalf("device %d: got %+v, want %+v", i, devices[i], want)
		}
		attrs := g.DeviceAttributes(devices[i])
		if len(attrs) != 4 || attrs[attrKeyType].StringValue == nil || *attrs[attrKeyType].StringValue != "npu" ||
			attrs[attrKeyPhysicID].IntValue == nil || *attrs[attrKeyPhysicID].IntValue != int64(want.PhyID) ||
			attrs[attrKeyChipName].StringValue == nil || *attrs[attrKeyChipName].StringValue != wantChipNames[i] ||
			attrs[attrKeyDeviceKind].StringValue == nil || *attrs[attrKeyDeviceKind].StringValue != "physical-npu" {
			t.Fatalf("incorrect published identity for %s: %+v", want.DeviceName, attrs)
		}
		if g.DeviceCapacity(devices[i]) != nil {
			t.Fatalf("whole device %s advertises shared capacity", want.DeviceName)
		}
	}
	if !slices.Equal(m.chipCalls, m.logicIDs) {
		t.Fatalf("model queries: got %v, want %v", m.chipCalls, m.logicIDs)
	}
}

func TestAscend960GenerationAttributesChipQueryFailure(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*ascend960DeviceManager)
	}{
		{"query error", func(m *ascend960DeviceManager) { m.chipErr = errSentinel }},
		{"nil chip info", func(m *ascend960DeviceManager) { m.chips[3] = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, m := newAscend960GenerationForTest()
			tc.setup(m)
			devices, err := g.ListNpuDevices()
			if err != nil || len(devices) != 2 {
				t.Fatalf("discovery: devices=%+v error=%v", devices, err)
			}
			if devices[0].ChipName != "" {
				t.Fatalf("failed chip query must leave the chip name empty: %+v", devices[0])
			}
			attrs := g.DeviceAttributes(devices[0])
			attr, ok := attrs[attrKeyChipName]
			if !ok || attr.StringValue == nil || *attr.StringValue != "" || len(attrs) != 4 {
				t.Fatalf("failed chip query must publish an empty chipName attribute: %+v", attrs)
			}
		})
	}
}

func TestAscend960GenerationDiscoveryErrors(t *testing.T) {
	t.Run("device list", func(t *testing.T) {
		g, m := newAscend960GenerationForTest()
		m.listErr = errSentinel
		if devices, err := g.ListNpuDevices(); !errors.Is(err, errSentinel) || devices != nil {
			t.Fatalf("list failure: devices=%+v error=%v", devices, err)
		}
	})
	t.Run("second physical ID lookup", func(t *testing.T) {
		g, m := newAscend960GenerationForTest()
		delete(m.physicalIDs, m.logicIDs[1])
		if devices, err := g.ListNpuDevices(); !errors.Is(err, errSentinel) || devices != nil {
			t.Fatalf("mapping failure: devices=%+v error=%v", devices, err)
		}
	})
}

func TestAscend960GenerationFilteredList(t *testing.T) {
	g, m := newAscend960GenerationForTest()
	// DCMI can filter IDs without reducing the reported count.
	m.count = 3
	devices, err := g.ListNpuDevices()
	if err != nil || len(devices) != len(m.logicIDs) {
		t.Fatalf("filtered list: devices=%+v error=%v", devices, err)
	}
}

func TestAscend960GenerationSixteenDevicesAndIDBoundaries(t *testing.T) {
	g, m := newAscend960GenerationForTest()
	const count = 16
	lastID := int32(common.HiAIMaxCardNum*common.HiAIMaxDeviceNum - 1)
	m.count = count
	m.logicIDs = make([]int32, count)
	for i := range m.logicIDs {
		id := int32(i)
		if i == count-1 {
			id = lastID
		}
		m.logicIDs[i] = id
		m.physicalIDs[id] = lastID - id
	}
	devices, err := g.ListNpuDevices()
	if err != nil || len(devices) != count || devices[0].PhyID != lastID || devices[count-1].PhyID != 0 {
		t.Fatalf("valid 16-device inventory rejected: devices=%+v error=%v", devices, err)
	}
}

func TestAscend960GenerationMountID(t *testing.T) {
	g, m := newAscend960GenerationForTest()
	for _, expected := range []int32{3, 7} {
		m.mountID = expected
		got, err := g.PhyIDToMountID(42)
		if err != nil || got != expected {
			t.Fatalf("mount mapping: got %d error=%v, want %d", got, err, expected)
		}
	}
	if len(m.mountCalls) != 2 || m.mountCalls[0] != 42 || m.mountCalls[1] != 42 {
		t.Fatalf("mapping must be queried on every call: %v", m.mountCalls)
	}
	m.mountErr = errSentinel
	if _, err := g.PhyIDToMountID(42); !errors.Is(err, errSentinel) {
		t.Fatalf("mapping failure must be returned without physical-ID fallback: %v", err)
	}
}

func TestAscend910Generation_ListStaticVNPUDevices(t *testing.T) {
	tests := []struct {
		name, devType, template, expectedType string
		aiCore                                float32
	}{
		{"910A", api.Ascend910A, common.Vir02, api.Ascend910 + common.Minus + common.Core2, 2},
		{"910B/A2", api.Ascend910B, common.Vir05C1G16,
			api.Ascend910 + common.Minus + common.Core5Cpu1Gb16, 5},
		{"910A3", api.Ascend910A3, common.Vir05C1G16,
			api.Ascend910 + common.Minus + common.Core5Cpu1Gb16, 5},
	}
	for _, tt := range tests {
		Convey(tt.name+" discovers a selectable static vNPU", t, func() {
			g, _ := new910WithMock()
			p := gomonkey.NewPatches()
			defer p.Reset()
			patchGetDeviceList(p, 1, []int32{0}, nil)
			setup910BuildScenario(p, "ipv4Ok")
			patchGetDevType(p, tt.devType)
			patchGetVirtualDeviceInfo(p, newStaticVNPUInfo(common.MinVDevID, tt.template, tt.aiCore), nil)
			devices, err := g.ListNpuDevices()
			So(err, ShouldBeNil)
			So(devices, ShouldHaveLength, 1)
			So(devices[0].Kind, ShouldEqual, StaticVNPUDevice)
			expectedName := fmt.Sprintf("%s%s%d%s%d", consts.StaticVNPUDeviceKind, common.Minus,
				common.MinVDevID, common.Minus, 1)
			So(devices[0].DeviceName, ShouldEqual, expectedName)
			So(devices[0].VDevID, ShouldEqual, uint32(common.MinVDevID))
			So(devices[0].TemplateName, ShouldEqual, tt.template)
			So(devices[0].VNPUType, ShouldEqual, tt.expectedType)
			So(devices[0].AICore, ShouldEqual, int64(tt.aiCore))
		})
	}
}

func TestAscend910Generation_StaticVNPUDiscoveryBranches(t *testing.T) {
	Convey("supported device without vNPU publishes physical device", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfo(p, common.VirtualDevInfo{}, nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 1)
		So(devices[0].Kind, ShouldEqual, PhysicalDevice)
	})
	Convey("an unreadable inventory warns and skips the card", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		reads := countVNPUInventoryReads(p, func(int32) (common.VirtualDevInfo, error) {
			return common.VirtualDevInfo{}, errSentinel
		})
		logs := captureRunLog(p, "Warnf")
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(*reads, ShouldEqual, 1)
		So(devices, ShouldHaveLength, 0)
		So(strings.Join(*logs, "\n"), ShouldContainSubstring, "absent from the ResourceSlice")
		So(strings.Join(*logs, "\n"), ShouldContainSubstring,
			"physical device 1 (logic device 0) is absent from the ResourceSlice")
		So(strings.Join(*logs, "\n"), ShouldContainSubstring, errSentinel.Error())
	})
	Convey("an inventory whose slices contradict its count skips the card", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfo(p, common.VirtualDevInfo{
			TotalResource: common.CgoSocTotalResource{VDevNum: 1},
		}, nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 0)
	})
	Convey("a chip without vNPU capability publishes the whole card", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 2, []int32{0, 1}, nil)
		patch910CardIdentityByLogicID(p, func(logicID int32) int32 { return logicID + 7 })
		patchGetDevType(p, api.Ascend910B)
		notSupported := errors.New("query vNPU info failed, error is: -8255")
		reads := countVNPUInventoryReads(p, func(int32) (common.VirtualDevInfo, error) {
			return common.VirtualDevInfo{}, notSupported
		})
		logs := captureRunLog(p, "Infof")
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 2)
		So(devices[0].Kind, ShouldEqual, PhysicalDevice)
		So(devices[1].Kind, ShouldEqual, PhysicalDevice)
		// Every card answers for itself: a capability answer from one card is
		// never turned into a conclusion about the others.
		So(*reads, ShouldEqual, 2)
		So(strings.Join(*logs, "\n"), ShouldContainSubstring,
			"physical device 7 (logic device 0) does not support vNPU, publishing the whole card")
	})
	Convey("a capability answer from one card does not decide the others", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 3, []int32{0, 1, 2}, nil)
		patch910CardIdentityByLogicID(p, func(logicID int32) int32 { return logicID + 7 })
		patch910IPScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		notSupported := errors.New("query vNPU info failed, error is: -8255")
		reads := countVNPUInventoryReads(p, func(logicID int32) (common.VirtualDevInfo, error) {
			if logicID == 1 {
				return common.VirtualDevInfo{}, notSupported
			}
			return newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 5), nil
		})
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		// Card 1 answers for itself only: cards 0 and 2 are still queried.
		So(*reads, ShouldEqual, 3)
		So(devices, ShouldHaveLength, 3)
		So(devices[0].Kind, ShouldEqual, StaticVNPUDevice)
		So(devices[1].Kind, ShouldEqual, PhysicalDevice)
		So(devices[2].Kind, ShouldEqual, StaticVNPUDevice)
	})
	Convey("a container restriction is not a missing vNPU capability", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfo(p, common.VirtualDevInfo{},
			errors.New("query vNPU info failed, error is: -8013"))
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldBeEmpty)
	})
	Convey("a torn inventory publishes the slices that parsed", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		torn := newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 5)
		torn.TotalResource.VDevNum = 2
		patchGetVirtualDeviceInfo(p, torn, nil)
		logs := captureRunLog(p, "Warnf")
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 1)
		So(devices[0].Kind, ShouldEqual, StaticVNPUDevice)
		So(devices[0].VDevID, ShouldEqual, common.MinVDevID)
		So(strings.Join(*logs, "\n"), ShouldContainSubstring,
			"physical device 1 (logic device 0) has a torn vNPU inventory")
		So(strings.Join(*logs, "\n"), ShouldContainSubstring,
			"hardware reports 2 slices, snapshot lists 1")
	})
	Convey("a torn inventory listing one slice twice publishes it once", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		entry := newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 5).VDevInfo[0]
		patchGetVirtualDeviceInfo(p, common.VirtualDevInfo{
			TotalResource: common.CgoSocTotalResource{VDevNum: 2},
			VDevInfo:      []common.CgoVDevQueryStru{entry, entry},
		}, nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 1)
	})
	Convey("a card with no recordable static vNPU is skipped", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		// The snapshot is valid, but the only slice reports no usable AI core.
		patchGetVirtualDeviceInfo(p, newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 0), nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 0)
	})
	Convey("one skipped card does not stop the others", t, func() {
		g, _ := new910WithMock()
		p := gomonkey.NewPatches()
		defer p.Reset()
		patchGetDeviceList(p, 2, []int32{0, 1}, nil)
		patch910CardIdentityByLogicID(p, func(logicID int32) int32 { return logicID + 7 })
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfoByLogicID(p, func(logicID int32) (common.VirtualDevInfo, error) {
			if logicID == 0 {
				return common.VirtualDevInfo{}, errSentinel
			}
			return newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 5), nil
		})
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 1)
		So(devices[0].Kind, ShouldEqual, StaticVNPUDevice)
		So(devices[0].PhyID, ShouldEqual, 8)
	})
}

func TestAscend910Generation_buildStaticVNPUDevices(t *testing.T) {
	physical := NpuDevice{LogicID: 0, PhyID: 7, DevType: api.Ascend910B, Kind: PhysicalDevice}
	tests := []struct {
		name      string
		info      common.VirtualDevInfo
		wantCount int
	}{
		{"valid vNPU", newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 5), 1},
		{"count mismatch", common.VirtualDevInfo{TotalResource: common.CgoSocTotalResource{VDevNum: 1}}, 0},
		{"invalid vDev ID", newStaticVNPUInfo(common.MinVDevID-1, common.Vir05C1G16, 5), 0},
		{"unsupported template", newStaticVNPUInfo(common.MinVDevID, common.Vir02, 2), 0},
		{"invalid AI core", newStaticVNPUInfo(common.MinVDevID, common.Vir05C1G16, 0), 0},
		{"invalid entry does not hide a valid sibling", common.VirtualDevInfo{
			TotalResource: common.CgoSocTotalResource{VDevNum: 2},
			VDevInfo: []common.CgoVDevQueryStru{
				{
					VDevID: common.MinVDevID - 1,
					QueryInfo: common.CgoVDevQueryInfo{
						Name:      common.Vir05C1G16,
						Computing: common.CgoComputingResource{Aic: 5},
					},
				},
				{
					VDevID: common.MinVDevID,
					QueryInfo: common.CgoVDevQueryInfo{
						Name:      common.Vir05C1G16,
						Computing: common.CgoComputingResource{Aic: 5},
					},
				},
			},
		}, 1},
	}
	for _, tt := range tests {
		Convey(tt.name, t, func() {
			devices := NewAscend910Generation().buildStaticVNPUDevices(physical, tt.info)
			So(devices, ShouldHaveLength, tt.wantCount)
			if tt.wantCount == 1 {
				expectedName := fmt.Sprintf("%s%s%d%s%d", consts.StaticVNPUDeviceKind, common.Minus,
					common.MinVDevID, common.Minus, physical.PhyID)
				So(devices[0].DeviceName, ShouldEqual, expectedName)
			}
		})
	}
}

func TestNpuDeviceKindValues(t *testing.T) {
	Convey("DRA device kind values match DeviceClass selectors", t, func() {
		So(string(PhysicalDevice), ShouldEqual, consts.PhysicalNPUDeviceKind)
		So(string(StaticVNPUDevice), ShouldEqual, consts.StaticVNPUDeviceKind)
	})
}

// TestDegradedReasons pins the wire values of the degradation reasons.
func TestHardwareResourceTotals(t *testing.T) {
	dev := NpuDevice{}
	if err := dev.setDynamicVNPUResources(common.CgoComputingResource{Aic: 20, DeviceAicpu: 6, MemorySize: ^uint64(0)}, 32768); err != nil {
		t.Fatal(err)
	}
	dev.Kind = PhysicalDevice
	attrs := NewAscend910Generation().DeviceCapacity(dev)
	capacity := attrs[consts.AICoreNum]
	if dev.AICore != 20 || dev.AICpu != 6 || dev.MemorySize != 32768 || capacity.Value.Value() != 20 {
		t.Fatalf("hardware totals: %+v, capacity=%v", dev, attrs)
	}
}

func TestSetResourcesMemorySentinel(t *testing.T) {
	for _, mem := range []uint64{0, 16384, maxInt64ResourceValue, maxInt64ResourceValue + 1, ^uint64(0) - 1, ^uint64(0)} {
		static := NpuDevice{PhyID: 3}
		err := static.setStaticVNPUResources(common.CgoComputingResource{Aic: 32, DeviceAicpu: 8, MemorySize: mem})
		if err != nil || static.AICore != 32 || static.AICpu != 8 || static.MemorySize != 0 {
			t.Fatalf("static vNPU must ignore the DCMI memory %d: err=%v dev=%+v", mem, err, static)
		}
	}
	static := NpuDevice{PhyID: 3}
	if err := static.setStaticVNPUResources(common.CgoComputingResource{Aic: -1}); err == nil {
		t.Fatal("negative AICore was accepted")
	}
	dynamic := NpuDevice{PhyID: 7}
	err := dynamic.setDynamicVNPUResources(common.CgoComputingResource{Aic: 32, DeviceAicpu: 8, MemorySize: ^uint64(0)}, 32768)
	if err != nil || dynamic.AICore != 32 || dynamic.MemorySize != 32768 {
		t.Fatalf("dynamic HBM: err=%v dev=%+v", err, dynamic)
	}
	emptyHBM := NpuDevice{PhyID: 8}
	err = emptyHBM.setDynamicVNPUResources(common.CgoComputingResource{Aic: 32, DeviceAicpu: 8, MemorySize: 16384}, 0)
	if err != nil || emptyHBM.MemorySize != 0 {
		t.Fatalf("zero HBM capacity: err=%v dev=%+v", err, emptyHBM)
	}
	rejectedHBM := NpuDevice{PhyID: 9}
	err = rejectedHBM.setDynamicVNPUResources(common.CgoComputingResource{Aic: 32, DeviceAicpu: 8}, ^uint64(0))
	if err == nil || rejectedHBM.AICore != 0 || rejectedHBM.MemorySize != 0 {
		t.Fatalf("oversized HBM was stored: err=%v dev=%+v", err, rejectedHBM)
	}
}

func TestAscend910Generation_PresetCardAndStaticMemory(t *testing.T) {
	unsliced := func(mem uint64) common.VirtualDevInfo {
		return common.VirtualDevInfo{
			TotalResource: common.CgoSocTotalResource{
				Computing: common.CgoComputingResource{Aic: 32, DeviceAicpu: 8, MemorySize: mem},
			},
		}
	}
	prepare := func(p *gomonkey.Patches, info common.VirtualDevInfo) *Ascend910Generation {
		g, _ := new910WithMock()
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910A)
		patchGetVirtualDeviceInfo(p, info, nil)
		return g
	}
	Convey("unsliced card omits AICore, AICpu, and memory", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g := prepare(p, unsliced(^uint64(0)))
		patchGetDeviceHbmInfo(p, nil, errSentinel)
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 1)
		So(devices[0].Kind, ShouldEqual, PhysicalDevice)
		So(devices[0].AICore, ShouldEqual, int64(0))
		So(devices[0].AICpu, ShouldEqual, int64(0))
		So(devices[0].MemorySize, ShouldEqual, int64(0))
		attrs := g.DeviceAttributes(devices[0])
		So(attrs[consts.AICoreNum], ShouldResemble, resourceapi.DeviceAttribute{})
		So(attrs[consts.AICpuNum], ShouldResemble, resourceapi.DeviceAttribute{})
		So(attrs[consts.MemorySize], ShouldResemble, resourceapi.DeviceAttribute{})
		So(*attrs[attrKeyDeviceKind].StringValue, ShouldEqual, string(PhysicalDevice))
	})
	Convey("static vNPU never publishes memory whatever DCMI reports", t, func() {
		for _, mem := range []uint64{0, 16384, maxInt64ResourceValue, maxInt64ResourceValue + 1, ^uint64(0)} {
			p := gomonkey.NewPatches()
			info := newStaticVNPUInfo(common.MinVDevID, common.Vir02, 2)
			info.VDevInfo[0].QueryInfo.Computing.DeviceAicpu = 1
			info.VDevInfo[0].QueryInfo.Computing.MemorySize = mem
			g := prepare(p, info)
			logs := captureRunLog(p, "Errorf")
			devices, err := g.ListNpuDevices()
			So(err, ShouldBeNil)
			So(devices, ShouldHaveLength, 1)
			So(devices[0].Kind, ShouldEqual, StaticVNPUDevice)
			So(devices[0].DeviceName, ShouldEqual, "static-vnpu-100-1")
			So(devices[0].VDevID, ShouldEqual, uint32(common.MinVDevID))
			So(devices[0].TemplateName, ShouldEqual, common.Vir02)
			So(devices[0].AICore, ShouldEqual, int64(2))
			So(devices[0].AICpu, ShouldEqual, int64(1))
			So(devices[0].MemorySize, ShouldEqual, int64(0))
			attrs := g.DeviceAttributes(devices[0])
			So(attrs[consts.MemorySize], ShouldResemble, resourceapi.DeviceAttribute{})
			So(*attrs[consts.AICoreNum].IntValue, ShouldEqual, int64(2))
			So(*attrs[consts.AICpuNum].IntValue, ShouldEqual, int64(1))
			So(*attrs[attrKeyTemplate].StringValue, ShouldEqual, common.Vir02)
			So(*attrs[attrKeyVDevID].IntValue, ShouldEqual, int64(common.MinVDevID))
			joined := strings.Join(*logs, "\n")
			So(joined, ShouldNotContainSubstring, "absent from the ResourceSlice")
			So(joined, ShouldNotContainSubstring, "invalid DCMI memory size")
			p.Reset()
		}
	})
}

func TestAscend910Generation_DynamicPoolMemory(t *testing.T) {
	pool := func(mem uint64, aiCore float32) common.VirtualDevInfo {
		return common.VirtualDevInfo{
			TotalResource: common.CgoSocTotalResource{
				Computing: common.CgoComputingResource{Aic: aiCore, DeviceAicpu: 8, MemorySize: mem},
			},
		}
	}
	prepare := func(p *gomonkey.Patches, info common.VirtualDevInfo) *Ascend910Generation {
		g, _ := new910WithMock()
		g.PresetVirtualDevice = false
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfo(p, info, nil)
		return g
	}
	Convey("dynamic memory is the HBM capacity and ignores the pool quota", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g := prepare(p, pool(^uint64(0), 32))
		patchGetDeviceHbmInfo(p, &common.HbmInfo{MemorySize: 32768}, nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 1)
		So(devices[0].Kind, ShouldEqual, PhysicalDevice)
		So(devices[0].MemorySize, ShouldEqual, int64(32768))
		So(*g.DeviceAttributes(devices[0])[consts.MemorySize].IntValue, ShouldEqual, int64(32768))
		So(devices[0].AICore, ShouldEqual, int64(32))
		So(devices[0].AICpu, ShouldEqual, int64(8))
	})
	Convey("successful zero HBM capacity is published as zero", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g := prepare(p, pool(16384, 32))
		patchGetDeviceHbmInfo(p, &common.HbmInfo{MemorySize: 0}, nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(devices, ShouldHaveLength, 1)
		So(devices[0].MemorySize, ShouldEqual, int64(0))
		So(*g.DeviceAttributes(devices[0])[consts.MemorySize].IntValue, ShouldEqual, int64(0))
	})
	for _, tt := range []struct {
		name   string
		info   *common.HbmInfo
		err    error
		reason string
	}{
		{name: "HBM query error fails enumeration", err: errSentinel, reason: "query HBM on physical device"},
		{name: "empty HBM info fails enumeration", reason: "query HBM returned empty memory info"},
		{name: "all-ones HBM fails enumeration", info: &common.HbmInfo{MemorySize: ^uint64(0)}, reason: "invalid HBM memory size"},
	} {
		Convey(tt.name, t, func() {
			p := gomonkey.NewPatches()
			defer p.Reset()
			g := prepare(p, pool(16384, 32))
			patchGetDeviceHbmInfo(p, tt.info, tt.err)
			devices, err := g.ListNpuDevices()
			So(err, ShouldNotBeNil)
			So(devices, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, tt.reason)
		})
	}
	Convey("zero AI core on a dynamic-capable chip fails enumeration", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g := prepare(p, pool(1024, 0))
		patchGetDeviceHbmInfo(p, &common.HbmInfo{MemorySize: 32768}, nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldNotBeNil)
		So(devices, ShouldBeNil)
		So(err.Error(), ShouldContainSubstring, "invalid AI core capacity")
	})
	Convey("every chip reads its own HBM capacity", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g, _ := new910WithMock()
		g.PresetVirtualDevice = false
		patchGetDeviceList(p, 2, []int32{0, 1}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfoByLogicID(p, func(logicID int32) (common.VirtualDevInfo, error) {
			return pool(16384, 32), nil
		})
		calls := 0
		patchGetDeviceHbmInfoByLogicID(p, func(logicID int32) (*common.HbmInfo, error) {
			calls++
			if logicID == 0 {
				return &common.HbmInfo{MemorySize: 32768}, nil
			}
			return &common.HbmInfo{MemorySize: 65536}, nil
		})
		devices, err := g.ListNpuDevices()
		So(err, ShouldBeNil)
		So(calls, ShouldEqual, 2)
		So(devices, ShouldHaveLength, 2)
		So(devices[0].MemorySize, ShouldEqual, int64(32768))
		So(devices[1].MemorySize, ShouldEqual, int64(65536))
	})
	Convey("one chip with an invalid HBM reading fails enumeration", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g, _ := new910WithMock()
		g.PresetVirtualDevice = false
		patchGetDeviceList(p, 2, []int32{0, 1}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfoByLogicID(p, func(logicID int32) (common.VirtualDevInfo, error) {
			return pool(16384, 32), nil
		})
		patchGetDeviceHbmInfoByLogicID(p, func(logicID int32) (*common.HbmInfo, error) {
			if logicID == 0 {
				return &common.HbmInfo{MemorySize: 32768}, nil
			}
			return &common.HbmInfo{MemorySize: maxInt64ResourceValue + 1}, nil
		})
		devices, err := g.ListNpuDevices()
		So(err, ShouldNotBeNil)
		So(devices, ShouldBeNil)
		So(err.Error(), ShouldContainSubstring, "invalid HBM memory size")
	})
	Convey("dynamic inventory query failure keeps the error chain", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g, _ := new910WithMock()
		g.PresetVirtualDevice = false
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfo(p, common.VirtualDevInfo{}, errSentinel)
		devices, err := g.ListNpuDevices()
		// Dynamic mode stops the enumeration instead of publishing a card.
		So(errors.Is(err, errSentinel), ShouldBeTrue)
		So(devices, ShouldHaveLength, 0)
	})
	Convey("dynamic inventory inconsistency is returned as its own error", t, func() {
		p := gomonkey.NewPatches()
		defer p.Reset()
		g, _ := new910WithMock()
		g.PresetVirtualDevice = false
		patchGetDeviceList(p, 1, []int32{0}, nil)
		setup910BuildScenario(p, "ipv4Ok")
		patchGetDevType(p, api.Ascend910B)
		patchGetVirtualDeviceInfo(p, common.VirtualDevInfo{
			TotalResource: common.CgoSocTotalResource{VDevNum: 2},
		}, nil)
		devices, err := g.ListNpuDevices()
		So(err, ShouldNotBeNil)
		So(err.Error(), ShouldContainSubstring, "inconsistent DCMI vNPU inventory on logic device 0")
		So(devices, ShouldHaveLength, 0)
	})
}
