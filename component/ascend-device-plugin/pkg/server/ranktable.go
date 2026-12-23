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
	"sort"
	"strconv"

	"Ascend-device-plugin/pkg/common"
	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
)

type rankPGKey struct {
	die int
	fe  int
}

type scaleOutRule struct {
	infoKey  string
	addrType string
	die      int
	ports    []int
}

type rankLayerInput struct {
	product     *ProductBase
	pg          []api.RankAddrItem
	scaleOutKey string
	scaleOut    []api.RankAddrItem
	roce        []api.RankAddrItem
}

type rankLayer struct {
	level   int
	netType string
	resolve func(*rankLayerInput) (key, instanceID string, addrs []api.RankAddrItem)
}

type rankTopology struct {
	layers   []rankLayer
	pgPorts  map[rankPGKey][]int
	scaleOut map[uint32]scaleOutRule
}

type rankTableModel interface {
	matches(superPodType int32) bool
	getLevelList(hdm *HwDevManager, dev *common.NpuDevice, product *ProductBase) []api.RankLevel
}

type ascend960Pod struct{ rankTopology }

func (*ascend960Pod) matches(superPodType int32) bool {
	return common.IsPodSuperPodType(superPodType)
}

type ascend960Server struct{ rankTopology }

func (*ascend960Server) matches(superPodType int32) bool {
	return common.IsServerSuperPodType(superPodType)
}

var ascend960Layers = []rankLayer{
	{api.RankLevel0, api.NetTypeCLOS, func(in *rankLayerInput) (string, string, []api.RankAddrItem) {
		return api.LevelInfoTypeUB, fmt.Sprintf("%d_%d", in.product.superPodID, in.product.serverIndex), in.pg
	}},
	{api.RankLevel1, api.NetTypeCLOS, func(in *rankLayerInput) (string, string, []api.RankAddrItem) {
		return api.LevelInfoTypeUB, fmt.Sprint(in.product.superPodID), in.pg
	}},
	{api.RankLevel2, api.NetTypeCLOS, func(in *rankLayerInput) (string, string, []api.RankAddrItem) {
		return in.scaleOutKey, api.DefaultClusterName, in.scaleOut
	}},
	{api.RankLevel3, api.NetTypeCLOS, func(in *rankLayerInput) (string, string, []api.RankAddrItem) {
		return api.LevelInfoTypeRoCE, api.DefaultClusterName, in.roce
	}},
}

var ascend960PodModel = &ascend960Pod{rankTopology{
	layers: ascend960Layers,
	pgPorts: map[rankPGKey][]int{
		{common.DieID0, common.UrmaFeId2}: common.Ascend960PodDie0PgPorts,
		{common.DieID1, common.UrmaFeId4}: common.Ascend960PodDie1PgPorts,
	},
	scaleOut: map[uint32]scaleOutRule{
		interconTypeUbg: {api.LevelInfoTypeUBG, addrTypeEID, common.DieID1, common.Ascend960UbgPorts},
	},
}}

var ascend960ServerModel = &ascend960Server{rankTopology{
	layers: ascend960Layers,
	pgPorts: map[rankPGKey][]int{
		{common.DieID0, common.UrmaFeId2}: common.Ascend960ServerDie0PgPorts,
		{common.DieID1, common.UrmaFeId4}: common.Ascend960ServerDie1PgPorts,
	},
	scaleOut: map[uint32]scaleOutRule{
		interconTypeUbg:  {api.LevelInfoTypeUBG, addrTypeEID, common.DieID1, common.Ascend960UbgPorts},
		interconTypeUboe: {api.LevelInfoTypeUBoE, addrTypeIPV4, common.DieID1, common.Ascend960ServerUboePorts},
	},
}}

// Each model selects its own product types and can reuse the common topology builder.
var rankTableModels = []rankTableModel{
	ascend960PodModel,
	ascend960ServerModel,
}

func getRankTableModel(superPodType int32) rankTableModel {
	for _, model := range rankTableModels {
		if model.matches(superPodType) {
			return model
		}
	}
	return nil
}

func (hdm *HwDevManager) getModelLevelList(dev *common.NpuDevice) []api.RankLevel {
	product := hdm.getProductInfo()
	if product == nil {
		return nil
	}
	model := getRankTableModel(int32(product.superPodType))
	if model == nil {
		hwlog.RunLog.Warnf("unsupported super pod type: %d", product.superPodType)
		return []api.RankLevel{}
	}
	return model.getLevelList(hdm, dev, product)
}

func (t *rankTopology) getLevelList(hdm *HwDevManager, dev *common.NpuDevice, product *ProductBase) []api.RankLevel {
	rule, ok := t.scaleOut[product.interconType]
	if !ok {
		hwlog.RunLog.Infof("no matching rule for interconType %d", product.interconType)
	}
	parsed := ParseUrmaDevices(hdm.GetUrmaDeviceList(dev))
	pg, scaleOut := t.collectAddresses(parsed, rule)
	// RoCE is an independent candidate even when URMA is unavailable.
	return t.buildLevels(&rankLayerInput{
		product: product, pg: pg, scaleOutKey: rule.infoKey, scaleOut: scaleOut,
		roce: hdm.getROCEAddrList(dev, product.maxNpuCount),
	})
}

func (t *rankTopology) buildLevels(input *rankLayerInput) []api.RankLevel {
	levels := make([]api.RankLevel, 0, len(t.layers))
	for _, layer := range t.layers {
		key, instanceID, addrs := layer.resolve(input)
		if len(addrs) == 0 {
			continue
		}
		info := api.LevelElement{
			NetLayer: layer.level, NetInstanceID: instanceID,
			NetType: layer.netType, NetAttr: api.NetAttrEmpty, RankAddrList: addrs,
		}
		levels = append(levels, api.RankLevel{Level: layer.level, Info: map[string]api.LevelElement{key: info}})
	}
	return levels
}

// Check scale-out flags first so a disabled or mismatched L2 PG never falls back to UB.
func rankEidType(eid string) string {
	switch {
	case IsUbgEid(eid):
		return api.LevelInfoTypeUBG
	case IsUboeEid(eid):
		return api.LevelInfoTypeUBoE
	default:
		return api.LevelInfoTypeUB
	}
}

func (t *rankTopology) collectAddresses(parsed []*ParsedUrma, rule scaleOutRule) (
	[]api.RankAddrItem, []api.RankAddrItem) {
	var pg, scaleOut []api.RankAddrItem
	for _, device := range parsed {
		for _, eid := range device.Eids {
			switch rankEidType(eid.Eid) {
			case api.LevelInfoTypeUB:
				ports, ok := t.pgPorts[rankPGKey{eid.Die, eid.Fe}]
				if !eid.IsPg || !ok {
					continue
				}
				pg = append(pg, api.RankAddrItem{
					AddrType: addrTypeEID, Addr: eid.Eid, PlaneId: strconv.Itoa(eid.Die),
					Ports: formatRankPorts(eid.Die, ports),
				})
			case rule.infoKey:
				if addr, ok := rule.address(eid.Eid); ok {
					scaleOut = append(scaleOut, addr)
				}
			}
		}
	}
	sort.Slice(pg, func(i, j int) bool {
		return len(pg[i].Ports) > len(pg[j].Ports)
	})
	return pg, scaleOut
}

func (r scaleOutRule) address(eid string) (api.RankAddrItem, bool) {
	addr := eid
	if r.addrType == addrTypeIPV4 {
		ip, err := GetUboeIPv4ByEid(eid)
		if err != nil {
			return api.RankAddrItem{}, false
		}
		addr = ip
	}
	return api.RankAddrItem{
		AddrType: r.addrType, Addr: addr, PlaneId: api.DefaultRandAddrPlaneID,
		Ports: formatRankPorts(r.die, r.ports),
	}, true
}

func formatRankPorts(die int, ports []int) []string {
	portList := make([]string, 0, len(ports))
	for _, port := range ports {
		portList = append(portList, fmt.Sprintf("%d/%d", die, port))
	}
	return portList
}
