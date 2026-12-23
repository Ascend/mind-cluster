/* Copyright 2026 Huawei Technologies Co., Ltd.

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

// Package server holds the implementation of registration to kubelet, k8s pod resource interface.
package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/stretchr/testify/require"

	"Ascend-device-plugin/pkg/common"
	"Ascend-device-plugin/pkg/device"
	"ascend-common/api"
	"ascend-common/devmanager"
	npuCommon "ascend-common/devmanager/common"
)

func rankTableEID(die, fe, port int, addressType byte) string {
	eid := []byte(strings.Repeat("0", EidLenHex))
	copy(eid[EidIdxPortStart:EidIdxPortEnd], fmt.Sprintf("%02x", die<<6|port))
	copy(eid[EidIdxFeStart:EidIdxFeEnd], fmt.Sprintf("%02x", fe))
	eid[eidNetworkTypeIndex] = addressType
	return string(eid)
}

func TestIsUbgEid(t *testing.T) {
	for _, flag := range "0123456789abcdefABCDEF" {
		t.Run(string(flag), func(t *testing.T) {
			eid := rankTableEID(0, 2, 1, byte(flag))
			require.Equal(t, strings.ContainsRune("89abAB", flag), IsUbgEid(eid))
		})
	}
	require.False(t, IsUbgEid(rankTableEID(1, 3, 63, 'z')))
}

func TestRankTableManagerTopology(t *testing.T) {
	oldCardType := common.ParamOption.RealCardType
	common.ParamOption.RealCardType = api.Ascend960
	t.Cleanup(func() { common.ParamOption.RealCardType = oldCardType })

	newManager := func(podType, interconType uint32) *HwDevManager {
		driver := &devmanager.DeviceManagerMock{DevType: api.Ascend960}
		patch := gomonkey.ApplyMethodReturn(driver, "GetSuperPodInfo",
			npuCommon.CgoSuperPodInfo{SuperPodType: podType, InterconType: interconType}, nil)
		defer patch.Reset()
		hdm := &HwDevManager{
			manager:     &rankListTestManager{HwAscend910Manager: device.NewHwAscend910Manager(), driver: driver},
			groupDevice: map[string][]*common.NpuDevice{api.Ascend960: {{LogicID: 0}}},
		}
		hdm.setSuperPodInfo()
		return hdm
	}

	pod := newManager(common.ProductType960Pod, interconTypeUbg)
	server := newManager(common.ProductType960Server5809s, interconTypeUboe)
	podInfo, serverInfo := pod.getProductInfo(), server.getProductInfo()
	require.Equal(t, uint32(common.ProductType960Pod), podInfo.superPodType)
	require.Equal(t, uint32(interconTypeUbg), podInfo.interconType)
	require.Equal(t, uint32(common.ProductType960Server5809s), serverInfo.superPodType)
	require.Equal(t, uint32(interconTypeUboe), serverInfo.interconType)
}

func TestRankTableProductForm(t *testing.T) {
	oldCardType := common.ParamOption.RealCardType
	common.ParamOption.RealCardType = api.Ascend960
	t.Cleanup(func() { common.ParamOption.RealCardType = oldCardType })
	for _, tt := range []struct {
		productType uint32
		want        rankTableModel
	}{
		{common.ProductType1D, ascend960PodModel},
		{common.ProductType960Pod, ascend960PodModel},
		{common.ProductType960PodTurbo, ascend960PodModel},
		{common.ProductType960PodKVU, ascend960PodModel},
		{common.ProductType16PServer, ascend960ServerModel},
		{common.ProductType960Server5809s, ascend960ServerModel},
		{common.ProductTypeServer, nil},
		{2, nil},
		{4, nil},
		{99, nil},
	} {
		for _, boardID := range []int{3, 35, 0} {
			t.Run(fmt.Sprintf("type%d/board%d", tt.productType, boardID), func(t *testing.T) {
				model := getRankTableModel(int32(tt.productType))
				if tt.want != nil {
					require.Same(t, tt.want, model)
					return
				}
				require.Nil(t, model)
				input := rankLevelListCase{productType: tt.productType, mainBoardID: boardID}
				require.Empty(t, buildTestLevelList(t, input, newRankLevelListFixture()))
			})
		}
	}
}

type rankLevelListCase struct {
	name          string
	mainBoardID   int
	productType   uint32
	superPodID    uint32
	superPodSize  uint32
	wantL0ID      string
	wantDie0Ports []string
	wantDie1Ports []string
	interconType  uint32
}

type rankLevelListFixture struct {
	urma    []*UrmaDevice
	roce    []api.RankAddrItem
	pgEIDs  []string
	ubgEIDs []string
	uboeIPs []string
}

func newRankLevelListFixture() rankLevelListFixture {
	pg := []string{rankTableEID(0, 2, 63, '0'), rankTableEID(1, 4, 63, '0')}
	ubg := []string{rankTableEID(0, 7, 1, '8'), rankTableEID(1, 3, 63, '9'),
		rankTableEID(2, 4, 2, 'a'), rankTableEID(3, 9, 3, 'b')}
	// One URMA record contains different dies, FEs and address types.
	// Each EID must be classified independently of the record's first EID.
	eids := []string{rankTableEID(0, 99, 1, '0'), rankTableEID(1, 3, 63, '0')}
	eids = append(eids, pg...)
	eids = append(eids, rankTableEID(0, 2, 1, '0'), rankTableEID(1, 2, 63, '0'),
		rankTableEID(0, 3, 63, '0'), rankTableEID(2, 2, 63, '0'))
	eids = append(eids, ubg...)
	uboeIPs := []string{"10.0.2.1", "10.0.2.2", "10.0.2.3", "10.0.2.4"}
	for i, flag := range "cdef" {
		port := 18
		if i == 0 {
			port = 63
		}
		eid := []byte(rankTableEID(i, 10, port, byte(flag)))
		copy(eid[24:30], fmt.Sprintf("0002%02x", i+1))
		eids = append(eids, string(eid))
	}
	// The A5 IPv4 decoder rejects a first byte of 0xfe.
	eids = append(eids, rankTableEID(1, 254, 18, 'e'))
	invalidIP := []byte(rankTableEID(1, 10, 19, 'c'))
	copy(invalidIP[24:26], "zz")
	eids = append(eids, string(invalidIP))
	return rankLevelListFixture{
		urma: []*UrmaDevice{{EidList: eids}, nil}, pgEIDs: pg, ubgEIDs: ubg, uboeIPs: uboeIPs,
		roce: []api.RankAddrItem{{AddrType: addrTypeIPV4, Addr: testIPv4Address,
			Ports: []string{"d2h"}, PlaneId: api.DefaultRandAddrPlaneID}},
	}
}

func rankLevelListCases() []rankLevelListCase {
	podDie0 := []string{"0/0", "0/1", "0/2", "0/3", "0/4", "0/5", "0/6", "0/7",
		"0/8", "0/9", "0/10", "0/11", "0/12", "0/13", "0/14", "0/15"}
	podDie1 := []string{"1/4", "1/5", "1/6", "1/7", "1/8", "1/9", "1/10", "1/11"}
	serverDie0 := append(append([]string{}, podDie0...), "0/16", "0/17", "0/18", "0/19")
	serverDie1 := []string{"1/8", "1/9", "1/10", "1/11", "1/12", "1/13", "1/14", "1/15"}
	return []rankLevelListCase{
		{"pod-type15", 35, 15, 42, 64, "42_7", podDie0, podDie1, 4},
		{"pod-type16", 0, 16, 42, 64, "42_7", podDie0, podDie1, 4},
		{"pod-type23", 33, 23, 42, 64, "42_7", podDie0, podDie1, 4},
		{"server-type18", 3, 18, 42, 64, "42_7", serverDie0, serverDie1, 4},
		{"server-invalid-superpod-info", 0, 18, common.InvalidSuperPodID,
			common.InvalidSuperPodSize, "4294967295_7", serverDie0, serverDie1, 4},
	}
}

func TestRankTableLayerConfig(t *testing.T) {
	topology := rankTopology{layers: []rankLayer{ascend960Layers[api.RankLevel1], ascend960Layers[api.RankLevel3]}}
	topology.layers[0].netType = "test-network"
	levels := topology.buildLevels(&rankLayerInput{
		product: &ProductBase{superPodID: 42},
		pg:      []api.RankAddrItem{{Addr: rankTableEID(0, 2, 63, '0')}},
		roce:    newRankLevelListFixture().roce,
	})
	require.Len(t, levels, 2)
	require.Equal(t, api.RankLevel1, levels[0].Level)
	require.Equal(t, "test-network", levels[0].Info[api.LevelInfoTypeUB].NetType)
	require.Equal(t, api.RankLevel3, levels[1].Level)
	require.Equal(t, api.NetTypeCLOS, levels[1].Info[api.LevelInfoTypeRoCE].NetType)
}

func TestRankTableLevelList(t *testing.T) {
	oldCardType := common.ParamOption.RealCardType
	common.ParamOption.RealCardType = api.Ascend960
	t.Cleanup(func() {
		common.ParamOption.RealCardType = oldCardType
	})
	fixture := newRankLevelListFixture()
	for _, tt := range rankLevelListCases() {
		t.Run(tt.name, func(t *testing.T) {
			levels := buildTestLevelList(t, tt, fixture)
			assertTestLevelList(t, tt, fixture, levels)
		})
	}
}

func buildTestLevelList(t *testing.T, tt rankLevelListCase,
	fixture rankLevelListFixture) []api.RankLevel {
	t.Helper()
	product := &ProductBase{superPodType: tt.productType, superPodID: tt.superPodID,
		superPodSize: tt.superPodSize, serverIndex: 7, nodeInternalIP: testIPv4Address,
		mainBoardId: tt.mainBoardID, maxNpuCount: 8, interconType: tt.interconType}
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyFunc((*HwDevManager).getProductInfo, func(_ *HwDevManager) *ProductBase { return product })
	reads := 0
	patches.ApplyFunc((*HwDevManager).GetUrmaDeviceList,
		func(_ *HwDevManager, _ *common.NpuDevice) []*UrmaDevice {
			reads++
			return fixture.urma
		})
	patches.ApplyFunc((*HwDevManager).getROCEAddrList,
		func(_ *HwDevManager, _ *common.NpuDevice, _ int) []api.RankAddrItem { return fixture.roce })
	levels := (&HwDevManager{}).getLevelList(&common.NpuDevice{LogicID: 1, PhyID: 1})
	superPodType := int32(tt.productType)
	if common.IsPodSuperPodType(superPodType) || common.IsServerSuperPodType(superPodType) {
		require.Equal(t, 1, reads)
	} else {
		require.Zero(t, reads)
	}
	return levels
}

func testLevelInfo(t *testing.T, levels []api.RankLevel, level int, key string) api.LevelElement {
	t.Helper()
	for _, candidate := range levels {
		if candidate.Level != level {
			continue
		}
		if candidate.Info == nil {
			t.Fatalf("level %d info is nil", level)
		}
		info, ok := candidate.Info[key]
		if !ok {
			t.Fatalf("level %d has no %s info", level, key)
		}
		require.Len(t, candidate.Info, 1)
		require.Equal(t, level, info.NetLayer)
		require.Equal(t, api.NetTypeCLOS, info.NetType)
		require.Empty(t, info.NetAttr)
		return info
	}
	t.Fatalf("level %d not found", level)
	return api.LevelElement{}
}

func assertTestLevelList(t *testing.T, tt rankLevelListCase,
	fixture rankLevelListFixture, levels []api.RankLevel) {
	t.Helper()
	require.Len(t, levels, 4)
	level0 := testLevelInfo(t, levels, 0, api.LevelInfoTypeUB)
	level1 := testLevelInfo(t, levels, 1, api.LevelInfoTypeUB)
	level2 := testLevelInfo(t, levels, 2, api.LevelInfoTypeUBG)
	level3 := testLevelInfo(t, levels, 3, api.LevelInfoTypeRoCE)
	wantPG := []api.RankAddrItem{
		{AddrType: addrTypeEID, Addr: fixture.pgEIDs[0], Ports: tt.wantDie0Ports, PlaneId: "0"},
		{AddrType: addrTypeEID, Addr: fixture.pgEIDs[1], Ports: tt.wantDie1Ports, PlaneId: "1"},
	}
	require.Equal(t, tt.wantL0ID, level0.NetInstanceID)
	require.Equal(t, wantPG, level0.RankAddrList)
	require.Equal(t, fmt.Sprint(tt.superPodID), level1.NetInstanceID)
	require.Equal(t, level0.RankAddrList, level1.RankAddrList)
	require.Equal(t, api.DefaultClusterName, level2.NetInstanceID)
	wantUBG := make([]api.RankAddrItem, 0, len(fixture.ubgEIDs))
	for _, eid := range fixture.ubgEIDs {
		wantUBG = append(wantUBG, api.RankAddrItem{AddrType: addrTypeEID, Addr: eid,
			Ports: []string{"1/16", "1/17", "1/18", "1/19"}, PlaneId: api.DefaultRandAddrPlaneID})
	}
	require.Equal(t, wantUBG, level2.RankAddrList)
	require.Equal(t, fixture.roce, level3.RankAddrList)
}

func TestRankTableInterconnectLevelList(t *testing.T) {
	oldCardType := common.ParamOption.RealCardType
	common.ParamOption.RealCardType = api.Ascend960
	t.Cleanup(func() { common.ParamOption.RealCardType = oldCardType })
	fixture := newRankLevelListFixture()
	for _, productType := range []uint32{15, 16, 23, 18} {
		for _, intercon := range []uint32{0, 1, 2, 3, 4, 5, 0xffffffff} {
			t.Run(fmt.Sprintf("type%d/intercon%d", productType, intercon), func(t *testing.T) {
				tt := rankLevelListCase{productType: productType, interconType: intercon}
				levels := buildTestLevelList(t, tt, fixture)
				l0 := testLevelInfo(t, levels, 0, api.LevelInfoTypeUB)
				l1 := testLevelInfo(t, levels, 1, api.LevelInfoTypeUB)
				require.Len(t, l0.RankAddrList, len(fixture.pgEIDs))
				require.Equal(t, l0.RankAddrList, l1.RankAddrList)
				l3 := testLevelInfo(t, levels, 3, api.LevelInfoTypeRoCE)
				require.Equal(t, fixture.roce, l3.RankAddrList)
				switch {
				case intercon == 4:
					require.Len(t, levels, 4)
					l2 := testLevelInfo(t, levels, 2, api.LevelInfoTypeUBG)
					require.Len(t, l2.RankAddrList, len(fixture.ubgEIDs))
				case intercon == 2 && productType == 18:
					assertUboeLevel(t, levels, fixture.uboeIPs)
				default:
					require.Len(t, levels, 3)
				}
			})
		}
	}
}

func assertUboeLevel(t *testing.T, levels []api.RankLevel, ips []string) {
	t.Helper()
	require.Len(t, levels, 4)
	l2 := testLevelInfo(t, levels, 2, api.LevelInfoTypeUBoE)
	want := make([]api.RankAddrItem, 0, len(ips))
	for _, ip := range ips {
		want = append(want, api.RankAddrItem{AddrType: "IPV4", Addr: ip,
			Ports: []string{"1/18", "1/19"}, PlaneId: "CLUSTER"})
	}
	require.Equal(t, api.DefaultClusterName, l2.NetInstanceID)
	require.Equal(t, want, l2.RankAddrList)
}

func TestRankTableUboeEidMask(t *testing.T) {
	for _, flag := range "0123456789abcdefABCDEF" {
		t.Run(string(flag), func(t *testing.T) {
			eid := rankTableEID(0, 2, 63, byte(flag))
			require.Equal(t, strings.ContainsRune("cdefCDEF", flag), IsUboeEid(eid))
		})
	}
	require.False(t, IsUboeEid(rankTableEID(1, 3, 63, 'z')))
}

func TestRankTableLevel2AddressSelection(t *testing.T) {
	oldCardType := common.ParamOption.RealCardType
	common.ParamOption.RealCardType = api.Ascend960
	t.Cleanup(func() { common.ParamOption.RealCardType = oldCardType })
	for _, tt := range []struct {
		name     string
		podType  uint32
		intercon uint32
		flag     byte
		want     bool
	}{
		{"server-uboe", 18, 2, 'c', true},
		{"server-ubg", 18, 4, 'b', true},
		{"pod-ubg", 16, 4, 'a', true},
		{"pod-uboe-unsupported", 15, 2, 'e', false},
		{"uboe-mode-rejects-ubg-eid", 18, 2, '8', false},
		{"ubg-mode-rejects-uboe-eid", 18, 4, 'e', false},
		{"uboe-mode-rejects-ub-eid", 18, 2, '0', false},
		{"ubg-mode-rejects-ub-eid", 18, 4, '0', false},
		{"roce-mode-rejects-ubg-eid", 18, 0, '8', false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			product := rankLevelListCase{productType: tt.podType, interconType: tt.intercon}
			eid := rankTableEID(0, 2, 1, tt.flag)
			fixture := rankLevelListFixture{urma: []*UrmaDevice{{EidList: []string{eid}}}}
			levels := buildTestLevelList(t, product, fixture)
			if !tt.want {
				require.Empty(t, levels)
				return
			}
			require.Len(t, levels, 1)
			require.Equal(t, api.RankLevel2, levels[0].Level)
		})
	}
}

func TestRankTableScaleoutPGExcludedFromUB(t *testing.T) {
	oldCardType := common.ParamOption.RealCardType
	common.ParamOption.RealCardType = api.Ascend960
	t.Cleanup(func() { common.ParamOption.RealCardType = oldCardType })
	product := rankLevelListCase{productType: 18}
	ub := rankTableEID(0, 2, 63, '0')
	eids := []string{ub}
	for _, flag := range "89abcdef" {
		eids = append(eids, rankTableEID(0, 2, 63, byte(flag)))
	}
	fixture := rankLevelListFixture{urma: []*UrmaDevice{{EidList: eids}}}
	levels := buildTestLevelList(t, product, fixture)
	require.Len(t, levels, 2)
	for _, level := range []int{0, 1} {
		addresses := testLevelInfo(t, levels, level, api.LevelInfoTypeUB).RankAddrList
		require.Len(t, addresses, 1)
		require.Equal(t, ub, addresses[0].Addr)
	}
}

func TestRankTablePGSelection(t *testing.T) {
	oldCardType := common.ParamOption.RealCardType
	common.ParamOption.RealCardType = api.Ascend960
	t.Cleanup(func() { common.ParamOption.RealCardType = oldCardType })
	pg0, pg1 := rankTableEID(0, 2, 63, '0'), rankTableEID(1, 4, 63, '0')
	for _, tt := range rankLevelListCases() {
		t.Run(tt.name, func(t *testing.T) {
			want := []api.RankAddrItem{
				{AddrType: addrTypeEID, Addr: pg0, PlaneId: "0", Ports: tt.wantDie0Ports},
				{AddrType: addrTypeEID, Addr: pg1, PlaneId: "1", Ports: tt.wantDie1Ports},
			}
			input := []string{pg1, rankTableEID(1, 3, 63, '0'), pg0}
			for _, size := range []int{1, 3} {
				fixture := rankLevelListFixture{urma: []*UrmaDevice{{EidList: input[:size]}}}
				levels := buildTestLevelList(t, tt, fixture)
				require.Len(t, levels, 2)
				expected := want
				if size == 1 {
					expected = want[1:]
				}
				for _, level := range []int{api.RankLevel0, api.RankLevel1} {
					info := testLevelInfo(t, levels, level, api.LevelInfoTypeUB)
					require.Equal(t, expected, info.RankAddrList)
				}
			}
		})
	}
}
