/* Copyright 2025 Huawei Technologies Co., Ltd.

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
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"

	v1 "k8s.io/api/core/v1"

	"Ascend-device-plugin/pkg/common"
	"Ascend-device-plugin/pkg/device"
	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"ascend-common/devmanager"
	npuCommon "ascend-common/devmanager/common"
	"ascend-common/devmanager/npu_nic"
)

const (
	npuNicMappingConfigPath = "/user/mindx-dl/npu/npu-nic-mapping.json"
	// npuNicPollInterval is the fixed interval of the nic count polling, not configurable.
	npuNicPollInterval = 5 * time.Minute
)

// NpuNicMapping is npu nic mapping config
type NpuNicMapping struct {
	NpuNics []NpuNicItem `json:"npuNics"`
}

// NpuNicItem is npu nic item
type NpuNicItem struct {
	NpuId    int      `json:"npuId"`
	NicNames []string `json:"nicNames"`
}

var (
	npuNicMappingMu     sync.RWMutex
	npuNicMappingCache  *NpuNicMapping
	npuNicMappingErr    error
	npuNicMappingLoaded bool
)

func (hdm *HwDevManager) getCardType() (string, error) {
	boardInfo, err := hdm.manager.GetDmgr().GetBoardInfo(hdm.allInfo.AllDevs[common.FirstDevice].LogicID)
	if err != nil {
		return "", err
	}

	if boardInfo.BoardId != npuCommon.A5300IBoardId && boardInfo.BoardId != npuCommon.A5300IBoardId2 &&
		boardInfo.BoardId != npuCommon.A5300IBoardId3 {
		return "", nil
	}

	mainBoardId := hdm.manager.GetDmgr().GetMainBoardId()

	if mainBoardId == common.A5300IMainBoardId {
		return common.A5300ICardName, nil
	}
	if mainBoardId == common.A5300I4PMainBoardId {
		return common.A54P300ICardName, nil
	}

	return "", nil
}

func (hdm *HwDevManager) getProductInfo() *ProductBase {
	if hdm.manager == nil {
		return nil
	}
	dmgr := hdm.manager.GetDmgr()
	if dmgr == nil {
		return nil
	}
	mainBoardId := int(dmgr.GetMainBoardId())
	return &ProductBase{
		superPodSize:   uint32(hdm.manager.GetSuperPodSize()),
		superPodID:     uint32(hdm.manager.GetSuperPodID()),
		serverIndex:    uint32(hdm.manager.GetServerIndex()),
		chassisID:      uint32(hdm.manager.GetRackID()),
		superPodType:   uint32(hdm.manager.GetSuperPodType()),
		interconType:   uint32(hdm.manager.GetInterconType()),
		nodeInternalIP: hdm.manager.GetNodeInternalIPInK8s(),
		cardType:       common.ParamOption.CardType,
		mainBoardId:    mainBoardId,
		maxNpuCount:    npuCommon.GetMaxNpuCountPerNode(mainBoardId),
	}
}

// getLevelList get node baseDeviceInfo levelList info for rank table
func (hdm *HwDevManager) getLevelList(dev *common.NpuDevice) []api.RankLevel {
	if !api.IsNPUResourceDeviceType(common.ParamOption.RealCardType) {
		hwlog.RunLog.Debugf("real card type is %v, no levelList information", common.ParamOption.RealCardType)
		return nil
	}
	if dev == nil {
		hwlog.RunLog.Error("input parameter dev is empty")
		return nil
	}
	if npuCommon.Is960Chip(common.ParamOption.RealCardType) {
		return hdm.getModelLevelList(dev)
	}
	if npuBase.productInfo = hdm.getProductInfo(); npuBase.productInfo == nil {
		return nil
	}
	if err := npuBase.SetUrmaDeviceInfoByHdm(hdm, dev); err != nil {
		hwlog.RunLog.Errorf("set urma device info by hdm failed for LogicID(%d) phyID(%d), err: %v",
			dev.LogicID, dev.PhyID, err)
		// a5 standard card no mesh scene, there is no urma device and eid info, should generate rank table level_list
	}

	maxNpuCount := npuBase.productInfo.maxNpuCount
	infoKeyArr := npuBase.getRankLevelInfoKeyArr()
	levelList := make([]api.RankLevel, 0)
	for level := 0; level < len(infoKeyArr); level++ {
		infoKey := infoKeyArr[level]
		if infoKey == "" {
			continue
		}
		rankAddrList := hdm.getRankAddrList(level, dev, maxNpuCount)
		if len(rankAddrList) == 0 {
			hwlog.RunLog.Warnf("rank addr list is empty for LogicID(%d) phyID(%d) level(%d) netType(%s)",
				dev.LogicID, dev.PhyID, level, infoKey)
			continue
		}
		info := map[string]api.LevelElement{
			infoKey: {
				NetLayer:      level,
				NetInstanceID: npuBase.getID(level),
				NetType:       npuBase.getNetTypeForLevel(level),
				NetAttr:       api.NetAttrEmpty,
				RankAddrList:  rankAddrList,
			},
		}
		levelList = append(levelList, api.RankLevel{Level: level, Info: info})
	}

	return levelList
}

// getRankAddrList for get the rank addr list in rant table for A5
func (hdm *HwDevManager) getRankAddrList(level int, dev *common.NpuDevice, maxNpuNum int) []api.RankAddrItem {
	if dev == nil {
		return nil
	}
	product := hdm.getProductInfo()
	if product == nil {
		return nil
	}

	// RoCE：same logic for both server and pod
	if level == api.RankLevel3 {
		return hdm.getROCEAddrList(dev, maxNpuNum)
	}

	// Standcard: keep the original logic
	if product.isStandCard() {
		return hdm.getRankAddrListOriginal(level, dev)
	}

	// Parse all URMA devices once (die/fe/port/PG/UBOE/IP)
	urmaList := hdm.GetUrmaDeviceList(dev)
	if len(urmaList) == 0 {
		return nil
	}
	// Parse URMA（die/fe/port/PG/UBOE/IP）
	parsed := ParseUrmaDevices(urmaList)
	// Pod scene
	if product.isPodScene() {
		return npuBase.buildPodRankAddrListParsed(level, dev, parsed)
	}
	// Server scene
	if product.isServer() {
		return npuBase.buildServerRankAddrListParsed(level, parsed)
	}
	return nil
}

// GetUrmaDeviceList get urma device eid list from dcmi
func (hdm *HwDevManager) GetUrmaDeviceList(dev *common.NpuDevice) []*UrmaDevice {
	dmgr := hdm.manager.GetDmgr()
	if dmgr == nil {
		return nil
	}

	infoList, err := dmgr.GetUrmaDevEidListAll(dev.LogicID)
	if err != nil {
		return nil
	}
	result := make([]*UrmaDevice, 0)
	for _, info := range infoList {
		u := &UrmaDevice{
			EidList: make([]string, 0),
		}
		for i := 0; i < int(info.EidCount); i++ {
			raw := info.EidInfos[i].Eid.Raw[:]
			eid := RawBytesToEidString(raw)
			u.EidList = append(u.EidList, eid)
		}
		result = append(result, u)
	}
	return result
}

// getRankAddrListOriginal for get the rank addr list in rant table for A5 stand card
func (hdm *HwDevManager) getRankAddrListOriginal(level int, dev *common.NpuDevice) []api.RankAddrItem {
	netType, feIdList := npuBase.getNetTypeAndFeIDListByRankLevel(level)
	rankAddrList := make([]api.RankAddrItem, 0)
	for _, feId := range feIdList {
		addrs := npuBase.getRandAddrByFuncEntityID(dev.PhyID, feId, netType, level)
		rankAddrList = append(rankAddrList, addrs...)
	}
	return rankAddrList
}

// InitNpuNicMappingRefresh queries the npu-nic affinity from the driver once and starts the poll task.
func (hdm *HwDevManager) InitNpuNicMappingRefresh(ctx context.Context) {
	if hdm.manager == nil {
		hwlog.RunLog.Warnf("manager is nil, skip npu-nic mapping refresh")
		return
	}
	dmgr := hdm.manager.GetDmgr()
	refreshNpuNicMapping(dmgr)
	nics, _ := npu_nic.ListNics()
	go watchNicCount(ctx, dmgr, len(nics))
}

// watchNicCount refreshes the npu-nic affinity snapshot only when the nic count changes.
func watchNicCount(ctx context.Context, dmgr devmanager.DeviceInterface, lastCount int) {
	ticker := time.NewTicker(npuNicPollInterval)
	defer ticker.Stop()
	hwlog.RunLog.Infof("npu-nic mapping poll task started, interval: %v, nic count: %d", npuNicPollInterval, lastCount)
	for {
		select {
		case <-ctx.Done():
			hwlog.RunLog.Infof("npu-nic mapping poll task stopped")
			return
		case <-ticker.C:
			lastCount = checkNicCountAndRefresh(dmgr, lastCount)
		}
	}
}

// checkNicCountAndRefresh refreshes the snapshot when the nic count changes and returns the new count.
func checkNicCountAndRefresh(dmgr devmanager.DeviceInterface, lastCount int) int {
	nics, err := npu_nic.ListNics()
	if err != nil {
		hwlog.RunLog.Debugf("poll nic devices failed: %v, keep the npu-nic mapping", err)
		return lastCount
	}
	if len(nics) == lastCount {
		return lastCount
	}
	hwlog.RunLog.Infof("nic count changed from %d to %d, refresh npu-nic mapping", lastCount, len(nics))
	if !refreshNpuNicMapping(dmgr) {
		return lastCount
	}
	return len(nics)
}

// getNpuNicMappingCache returns the npu-nic mapping from the memory snapshot.
func getNpuNicMappingCache(dmgr devmanager.DeviceInterface) (*NpuNicMapping, error) {
	if !isNpuNicMappingLoaded() {
		refreshNpuNicMapping(dmgr)
	}

	npuNicMappingMu.RLock()
	defer npuNicMappingMu.RUnlock()
	return npuNicMappingCache, npuNicMappingErr
}

// refreshNpuNicMapping queries the npu-nic affinity from the driver and updates the memory snapshot,
// returning whether a valid snapshot is available. The config file is used as the fallback at startup.
func refreshNpuNicMapping(dmgr devmanager.DeviceInterface) bool {
	mapping, err := getNpuNicMappingFromDriver(dmgr)
	if err == nil {
		setNpuNicMapping(mapping, nil)
		hwlog.RunLog.Infof("npu-nic mapping queried from driver: %v", mapping)
		return true
	}

	if isNpuNicMappingLoaded() {
		hwlog.RunLog.Warnf("refresh npu-nic mapping from driver failed: %v, use the memory snapshot", err)
		return false
	}

	hwlog.RunLog.Warnf("query npu-nic mapping from driver failed: %v, fallback to config file", err)
	mapping, err = loadNpuNicMappingFile()
	setNpuNicMapping(mapping, err)
	return err == nil && mapping != nil
}

// setNpuNicMapping updates the memory snapshot, a failed load never marks the snapshot as loaded
// so that the driver query is retried by the next refresh.
func setNpuNicMapping(mapping *NpuNicMapping, err error) {
	npuNicMappingMu.Lock()
	defer npuNicMappingMu.Unlock()
	npuNicMappingCache = mapping
	npuNicMappingErr = err
	npuNicMappingLoaded = err == nil && mapping != nil
}

// isNpuNicMappingLoaded reports whether a valid memory snapshot has been loaded.
func isNpuNicMappingLoaded() bool {
	npuNicMappingMu.RLock()
	defer npuNicMappingMu.RUnlock()
	return npuNicMappingLoaded
}

// getNpuNicMappingFromDriver queries the npu-nic affinity from dcmi. The primary nic returned by
// npu_nic.Query is the first nic of each npu.
func getNpuNicMappingFromDriver(dmgr devmanager.DeviceInterface) (*NpuNicMapping, error) {
	affinity, err := npu_nic.Query(dmgr)
	if err != nil {
		return nil, err
	}

	mapping := &NpuNicMapping{NpuNics: make([]NpuNicItem, 0, len(affinity))}
	for logicID, nicNames := range affinity {
		phyID, err := dmgr.GetPhysicIDFromLogicID(logicID)
		if err != nil {
			return nil, fmt.Errorf("get physic id of logicID(%d) failed: %w", logicID, err)
		}
		mapping.NpuNics = append(mapping.NpuNics, NpuNicItem{NpuId: int(phyID), NicNames: nicNames})
	}
	sort.Slice(mapping.NpuNics, func(i, j int) bool {
		return mapping.NpuNics[i].NpuId < mapping.NpuNics[j].NpuId
	})
	return mapping, nil
}

// loadNpuNicMappingFile loads the npu-nic mapping from the config file.
func loadNpuNicMappingFile() (*NpuNicMapping, error) {
	data, err := utils.LoadFile(npuNicMappingConfigPath)
	if err != nil {
		return nil, fmt.Errorf("read config file error: %v", err)
	}

	if data == nil {
		hwlog.RunLog.Warnf("npu-nic-mapping config file not found: %s", npuNicMappingConfigPath)
		return nil, nil
	}

	var mapping NpuNicMapping
	if err = json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("parse config file error: %v", err)
	}

	hwlog.RunLog.Infof("npu-nic-mapping config loaded: %v", mapping)
	return &mapping, nil
}

func getIPAddressType(ip string) string {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return addrTypeIPV4 // default IPv4
	}
	if parsedIP.To4() != nil {
		return addrTypeIPV4
	}
	return addrTypeIPV6
}

func getInterfaceIPsByPriority(nicNames []string) (string, error) {
	for _, nicName := range nicNames {
		ips := getInterfaceIPs(nicName)
		if len(ips) > 0 {
			return ips[0], nil
		}
		hwlog.RunLog.Warnf("interface %s has no valid IP address, checking next interface", nicName)
	}
	return "", fmt.Errorf("no valid IP address found for any interface: %v", nicNames)
}

func getInterfaceIPs(nicName string) []string {
	var ips []string
	iface, err := net.InterfaceByName(nicName)
	if err != nil {
		hwlog.RunLog.Errorf("get interface %s error: %v", nicName, err)
		return ips
	}

	addrs, err := iface.Addrs()
	if err != nil || len(addrs) == 0 {
		hwlog.RunLog.Errorf("get interface %s addrs error: %v", nicName, err)
		return ips
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipNet.IP
		// IsLoopback: IPv4(127.0.0.1) and IPv6(::1)
		// IsLinkLocalUnicast: IPv4(169.254.0.0/16) and IPv6(fe80::/10)
		// IsLinkLocalMulticast: IPv6(ff02::/16)
		if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			continue
		}
		ips = append(ips, ip.String())
	}
	return ips
}

func getNpuToNicNames(npuId int, dmgr devmanager.DeviceInterface) ([]string, error) {
	mapping, err := getNpuNicMappingCache(dmgr)
	if err != nil {
		return nil, err
	}

	if mapping == nil {
		return nil, nil
	}

	for _, item := range mapping.NpuNics {
		if item.NpuId == npuId {
			return item.NicNames, nil
		}
	}

	return nil, fmt.Errorf("npuId %d not found in mapping", npuId)
}

// getROCEAddrList get RoCE addr list of device in A5
func (hdm *HwDevManager) getROCEAddrList(dev *common.NpuDevice, maxNpuNum int) []api.RankAddrItem {
	if dev == nil {
		hwlog.RunLog.Error("device is nil")
		return []api.RankAddrItem{}
	}
	npuId := int(dev.PhyID % int32(maxNpuNum))
	var dmgr devmanager.DeviceInterface
	if hdm.manager != nil {
		dmgr = hdm.manager.GetDmgr()
	}
	nicNames, err := getNpuToNicNames(npuId, dmgr)
	if err != nil {
		hwlog.RunLog.Warnf("get npu %d nic names failed: %v, returning empty addr list", npuId, err)
		return []api.RankAddrItem{}
	}

	if nicNames == nil {
		hwlog.RunLog.Warnf("npu-nic-mapping config not found, returning empty addr list")
		return []api.RankAddrItem{}
	}

	ip, err := getInterfaceIPsByPriority(nicNames)
	if err != nil {
		hwlog.RunLog.Errorf("get roce addr list failed: %v", err)
		return []api.RankAddrItem{}
	}

	addrType := getIPAddressType(ip)
	hwlog.RunLog.Infof("get RoCE addr for NPU %d: %s (type: %s)", npuId, ip, addrType)

	return []api.RankAddrItem{
		{
			AddrType: addrType,
			Addr:     ip,
			Ports:    []string{"d2h"},
			PlaneId:  api.DefaultRandAddrPlaneID,
		},
	}
}

// GetDevManager get device manager instance
func (hdm *HwDevManager) GetDevManager() device.DevManager {
	return hdm.manager
}

// GetRackID get id of rack
func (hdm *HwDevManager) GetRackID() int32 {
	return hdm.manager.GetRackID()
}

// GetSuperPodID get id of current super pod
func (hdm *HwDevManager) GetSuperPodID() int32 {
	return hdm.manager.GetSuperPodID()
}

// GetSuperPodType get type of current super pod
func (hdm *HwDevManager) GetSuperPodType() int32 {
	return hdm.manager.GetSuperPodType()
}

// SetNodeInternalIPInK8s get super pod info then cache it
func (hdm *HwDevManager) SetNodeInternalIPInK8s(node *v1.Node) {
	if !api.IsNPUResourceDeviceType(common.ParamOption.RealCardType) {
		hwlog.RunLog.Infof("real card type is %v, no need server ip in k8s", common.ParamOption.RealCardType)
		return
	}
	if node == nil {
		hwlog.RunLog.Error("node is empty")
		return
	}
	internalIP := ""
	for _, addr := range node.Status.Addresses {
		if addr.Type == v1.NodeInternalIP {
			internalIP = addr.Address
			break
		}
	}
	hdm.manager.SetNodeInternalIPInK8s(internalIP)
	return
}
