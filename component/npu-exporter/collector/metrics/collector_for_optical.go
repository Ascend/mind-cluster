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

// Package metrics for general collector
package metrics

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"

	colcommon "huawei.com/npu-exporter/v6/collector/common"
	"huawei.com/npu-exporter/v6/collector/container"
	"huawei.com/npu-exporter/v6/utils/logger"
)

const (
	txPower0 = "Tx_Power0"
	txPower1 = "Tx_Power1"
	txPower2 = "Tx_Power2"
	txPower3 = "Tx_Power3"

	rxPower0 = "Rx_Power0"
	rxPower1 = "Rx_Power1"
	rxPower2 = "Rx_Power2"
	rxPower3 = "Rx_Power3"

	notPresent  = "not present"
	present     = "present"
	temperature = "temperature"
	voltage     = "Vcc"

	// Npu specific constants
	txNpuPower0 = "TxPower Lane0(dBm)"
	txNpuPower1 = "TxPower Lane1(dBm)"
	txNpuPower2 = "TxPower Lane2(dBm)"
	txNpuPower3 = "TxPower Lane3(dBm)"

	rxNpuPower0 = "RxPower Lane0(dBm)"
	rxNpuPower1 = "RxPower Lane1(dBm)"
	rxNpuPower2 = "RxPower Lane2(dBm)"
	rxNpuPower3 = "RxPower Lane3(dBm)"

	opticalIndex = "optical_index"

	opticalLaneIDLabel = "lane"
)

var (
	// optical
	descOpticalState    = colcommon.BuildDesc("npu_chip_optical_state", "the npu interface receive optical-state")
	descOpticalVcc      = colcommon.BuildDesc("npu_chip_optical_vcc", "the npu interface receive optical-vcc")
	descOpticalTemp     = colcommon.BuildDesc("npu_chip_optical_temp", "the npu interface receive optical-temperature")
	descOpticalTxPower0 = colcommon.BuildDesc("npu_chip_optical_tx_power_0", "npu interface receive optical-tx-power-0")
	descOpticalTxPower1 = colcommon.BuildDesc("npu_chip_optical_tx_power_1", "npu interface receive optical-tx-power-1")
	descOpticalTxPower2 = colcommon.BuildDesc("npu_chip_optical_tx_power_2", "npu interface receive optical-tx-power-2")
	descOpticalTxPower3 = colcommon.BuildDesc("npu_chip_optical_tx_power_3", "npu interface receive optical-tx-power-3")

	descOpticalRxPower0 = colcommon.BuildDesc("npu_chip_optical_rx_power_0", "npu interface receive optical-rx-power-0")
	descOpticalRxPower1 = colcommon.BuildDesc("npu_chip_optical_rx_power_1", "npu interface receive optical-rx-power-1")
	descOpticalRxPower2 = colcommon.BuildDesc("npu_chip_optical_rx_power_2", "npu interface receive optical-rx-power-2")
	descOpticalRxPower3 = colcommon.BuildDesc("npu_chip_optical_rx_power_3", "npu interface receive optical-rx-power-3")

	// Npu specific metrics
	opticalIndexDesc    *prometheus.Desc
	opticalTxPower0Desc *prometheus.Desc
	opticalTxPower1Desc *prometheus.Desc
	opticalTxPower2Desc *prometheus.Desc
	opticalTxPower3Desc *prometheus.Desc
	opticalRxPower0Desc *prometheus.Desc
	opticalRxPower1Desc *prometheus.Desc
	opticalRxPower2Desc *prometheus.Desc
	opticalRxPower3Desc *prometheus.Desc
	opticalHostSnrDesc  *prometheus.Desc
	opticalMediaSnrDesc *prometheus.Desc
	opticalTxVppDesc    *prometheus.Desc
	opticalRxVppDesc    *prometheus.Desc

	opticalDescOnce sync.Once

	notSupportedOpticalNpuDevices = map[uint32]bool{
		api.Atlas3501PMainBoardID: true,
		api.Atlas3502PMainBoardID: true,
		api.Atlas3504PMainBoardID: true,
		api.Atlas9501DMainBoardID: true,
		api.Atlas950MainBoardID:   true,
	}
)

type opticalCache struct {
	chip      colcommon.HuaWeiAIChip
	timestamp time.Time
	// extInfo indicates the optical module information
	extInfo *common.OpticalInfo
}

type opticalNpuCache struct {
	chip      colcommon.HuaWeiAIChip
	timestamp time.Time
	// extInfo indicates the optical module information
	extInfo []*opticalNpuPortInfo
}

type opticalNpuPortInfo struct {
	*common.OpticalNpuInfo
	moduleInfo      opticalModuleInfo
	legacyDescIndex int
}

type opticalModuleInfo struct {
	opticalType string
	hostSnr     map[int]float64
	mediaSnr    map[int]float64
	txVpp       map[int]float64
	rxVpp       map[int]float64
}

// OpticalCollector collect the optical metrics
type OpticalCollector struct {
	colcommon.MetricsCollectorAdapter
}

func initNpuOpticalDesc() {
	opticalDescOnce.Do(func() {
		initUBCardLabel()
		buildUbDesc(&opticalIndexDesc, "optical_index_num", "the npu link optical index num on ub port")
		buildUbDesc(&opticalTxPower0Desc, "optical_tx_power_0", "npu interface receive optical_tx_power_0 on ub port")
		buildUbDesc(&opticalTxPower1Desc, "optical_tx_power_1", "npu interface receive optical_tx_power_1 on ub port")
		buildUbDesc(&opticalTxPower2Desc, "optical_tx_power_2", "npu interface receive optical_tx_power_2 on ub port")
		buildUbDesc(&opticalTxPower3Desc, "optical_tx_power_3", "npu interface receive optical_tx_power_3 on ub port")
		buildUbDesc(&opticalRxPower0Desc, "optical_rx_power_0", "npu interface receive optical_rx_power_0 on ub port")
		buildUbDesc(&opticalRxPower1Desc, "optical_rx_power_1", "npu interface receive optical_rx_power_1 on ub port")
		buildUbDesc(&opticalRxPower2Desc, "optical_rx_power_2", "npu interface receive optical_rx_power_2 on ub port")
		buildUbDesc(&opticalRxPower3Desc, "optical_rx_power_3", "npu interface receive optical_rx_power_3 on ub port")
		moduleLabels := append(append([]string{}, ubCardLabel...), opticalLaneIDLabel, hccn.OpticalTypeKey)
		opticalHostSnrDesc = colcommon.BuildDescWithLabel(fmt.Sprint(api.MetricsPrefix, "optical_host_snr"),
			"host snr of the optical module on ub port, in dB", moduleLabels)
		opticalMediaSnrDesc = colcommon.BuildDescWithLabel(fmt.Sprint(api.MetricsPrefix, "optical_media_snr"),
			"media snr of the optical module on ub port, in dB", moduleLabels)
		opticalTxVppDesc = colcommon.BuildDescWithLabel(fmt.Sprint(api.MetricsPrefix, "optical_tx_vpp"),
			"tx vpp of the LPO optical module on ub port, in mV", moduleLabels)
		opticalRxVppDesc = colcommon.BuildDescWithLabel(fmt.Sprint(api.MetricsPrefix, "optical_rx_vpp"),
			"rx vpp of the LPO optical module on ub port, in mV", moduleLabels)
		initOpticalLegacyDesc()
	})
}

// IsSupported judge whether the collector is supported
func (c *OpticalCollector) IsSupported(n *colcommon.NpuCollector) bool {
	mainBoardID := n.Dmgr.GetMainBoardId()
	// For Npu devices, check if it's a supported optical model
	if colcommon.DevType == api.Ascend910A5 {
		if !notSupportedOpticalNpuDevices[mainBoardID] {
			initNpuOpticalDesc()
			return true
		}
		logForUnSupportDevice(false, colcommon.DevType, colcommon.GetCacheKey(c),
			fmt.Sprint("this mainBoardId:", mainBoardID, " is not supported"))
		return false
	}

	isSupport := n.Dmgr.IsTrainingCard()
	logForUnSupportDevice(isSupport, colcommon.DevType, colcommon.GetCacheKey(c),
		"only training card supports optical related info")
	return isSupport
}

// IsParallel returns true so OpticalCollector always runs in parallel goroutines.
func (c *OpticalCollector) IsParallel(n *colcommon.NpuCollector) bool {
	c.DcmiSupported = false
	logger.Infof("[OpticalCollector] isParallel: true")
	return true
}

// Describe description of the metric
func (c *OpticalCollector) Describe(ch chan<- *prometheus.Desc) {
	if colcommon.DevType == api.Ascend910A5 {
		// Npu specific optical metrics
		initDesc(ch, opticalIndexDesc)
		initDesc(ch, opticalTxPower0Desc)
		initDesc(ch, opticalTxPower1Desc)
		initDesc(ch, opticalTxPower2Desc)
		initDesc(ch, opticalTxPower3Desc)
		initDesc(ch, opticalRxPower0Desc)
		initDesc(ch, opticalRxPower1Desc)
		initDesc(ch, opticalRxPower2Desc)
		initDesc(ch, opticalRxPower3Desc)
		initDesc(ch, opticalHostSnrDesc)
		initDesc(ch, opticalMediaSnrDesc)
		initDesc(ch, opticalTxVppDesc)
		initDesc(ch, opticalRxVppDesc)
		addOpticalLegacyMetricsDesc(ch)
		return
	}
	// Regular optical metrics
	ch <- descOpticalState
	ch <- descOpticalTxPower0
	ch <- descOpticalTxPower1
	ch <- descOpticalTxPower2
	ch <- descOpticalTxPower3
	ch <- descOpticalRxPower0
	ch <- descOpticalRxPower1
	ch <- descOpticalRxPower2
	ch <- descOpticalRxPower3
	ch <- descOpticalVcc
	ch <- descOpticalTemp
}

// CollectToCache collect the metric to cache
func (c *OpticalCollector) CollectToCache(n *colcommon.NpuCollector, chipList []colcommon.HuaWeiAIChip) {
	if colcommon.DevType == api.Ascend910A5 {
		for _, chip := range chipList {
			// Collect Npu specific optical info
			opticalInfos := collectOpticalNpuInfo(chip.LogicID)
			c.LocalCache.Store(chip.PhyId, opticalNpuCache{chip: chip, timestamp: time.Now(), extInfo: opticalInfos})
		}
		colcommon.UpdateCache[opticalNpuCache](n, colcommon.GetCacheKey(c), &c.LocalCache)
		return
	}
	for _, chip := range chipList {
		// Collect regular optical info
		opticalInfo, err := hccn.GetNPUOpticalInfo(chip.PhyId)
		if err != nil {
			logErrMetricsWithLimit(colcommon.DomainForOptical, chip.PhyId, err)
			continue
		}
		hwlog.ResetErrCnt(colcommon.DomainForOptical, chip.PhyId)
		info := getMainOptInfo(opticalInfo)
		c.LocalCache.Store(chip.PhyId, opticalCache{chip: chip, timestamp: time.Now(), extInfo: info})
	}
	colcommon.UpdateCache[opticalCache](n, colcommon.GetCacheKey(c), &c.LocalCache)
}

// UpdatePrometheus update prometheus metrics
func (c *OpticalCollector) UpdatePrometheus(ch chan<- prometheus.Metric, n *colcommon.NpuCollector,
	containerMap map[int32][]container.DevicesInfo, chips []colcommon.HuaWeiAIChip) {
	if colcommon.DevType == api.Ascend910A5 {
		// Update Npu specific optical metrics
		updateSingleChipNpu := func(chipWithVnpu colcommon.HuaWeiAIChip, cache opticalNpuCache, cardLabel []string) {
			timestamp := cache.timestamp
			promUpdateOpticalInfo(ch, cache, timestamp, cardLabel)
		}
		updateFrame[opticalNpuCache](colcommon.GetCacheKey(c), n, containerMap, chips, updateSingleChipNpu)
		return
	}
	// Update regular optical metrics
	updateSingleChip := func(chipWithVnpu colcommon.HuaWeiAIChip, cache opticalCache, cardLabel []string) {
		opticalInfo := cache.extInfo
		if opticalInfo == nil {
			return
		}
		timestamp := cache.timestamp
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalState, cardLabel, descOpticalState)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalVcc, cardLabel, descOpticalVcc)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalTemp, cardLabel, descOpticalTemp)

		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalTxPower0, cardLabel, descOpticalTxPower0)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalTxPower1, cardLabel, descOpticalTxPower1)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalTxPower2, cardLabel, descOpticalTxPower2)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalTxPower3, cardLabel, descOpticalTxPower3)

		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalRxPower0, cardLabel, descOpticalRxPower0)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalRxPower1, cardLabel, descOpticalRxPower1)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalRxPower2, cardLabel, descOpticalRxPower2)
		doUpdateMetricWithValidateNum(ch, timestamp, opticalInfo.OpticalRxPower3, cardLabel, descOpticalRxPower3)
	}
	updateFrame[opticalCache](colcommon.GetCacheKey(c), n, containerMap, chips, updateSingleChip)
}

// UpdateTelegraf update telegraf metrics
func (c *OpticalCollector) UpdateTelegraf(ch chan<- colcommon.TelegrafMetric, n *colcommon.NpuCollector,
	containerMap map[int32][]container.DevicesInfo, chips []colcommon.HuaWeiAIChip) {
	if colcommon.DevType == api.Ascend910A5 {
		// Update Npu specific optical metrics
		caches := colcommon.GetInfoFromCache[opticalNpuCache](n, colcommon.GetCacheKey(c))
		for _, chip := range chips {
			cache, ok := caches[chip.PhyId]
			if !ok {
				continue
			}
			metric := colcommon.NewDeviceMetric(cache.chip.LogicID)
			telegrafUpdateOpticalInfo(cache, metric.Fields)
			ch <- metric
			for _, moduleMetric := range telegrafOpticalModuleMetrics(cache) {
				ch <- moduleMetric
			}
		}
		return
	}
	// Update regular optical metrics
	caches := colcommon.GetInfoFromCache[opticalCache](n, colcommon.GetCacheKey(c))
	for _, chip := range chips {
		cache, ok := caches[chip.PhyId]
		if !ok {
			continue
		}

		extInfo := cache.extInfo
		if extInfo == nil {
			continue
		}
		metric := colcommon.NewDeviceMetric(cache.chip.LogicID)
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalState, extInfo.OpticalState, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalVcc, extInfo.OpticalVcc, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalTemp, extInfo.OpticalTemp, "")

		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalTxPower0, extInfo.OpticalTxPower0, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalTxPower1, extInfo.OpticalTxPower1, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalTxPower2, extInfo.OpticalTxPower2, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalTxPower3, extInfo.OpticalTxPower3, "")

		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalRxPower0, extInfo.OpticalRxPower0, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalRxPower1, extInfo.OpticalRxPower1, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalRxPower2, extInfo.OpticalRxPower2, "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descOpticalRxPower3, extInfo.OpticalRxPower3, "")
		ch <- metric
	}
}

func getMainOptInfo(opticalInfo map[string]string) *common.OpticalInfo {
	mainOpticalInfo := common.OpticalInfo{}
	mainOpticalInfo.OpticalTxPower0 = hccn.GetFloatDataFromStr(opticalInfo[txPower0], txPower0)
	mainOpticalInfo.OpticalTxPower1 = hccn.GetFloatDataFromStr(opticalInfo[txPower1], txPower1)
	mainOpticalInfo.OpticalTxPower2 = hccn.GetFloatDataFromStr(opticalInfo[txPower2], txPower2)
	mainOpticalInfo.OpticalTxPower3 = hccn.GetFloatDataFromStr(opticalInfo[txPower3], txPower3)
	mainOpticalInfo.OpticalRxPower0 = hccn.GetFloatDataFromStr(opticalInfo[rxPower0], rxPower0)
	mainOpticalInfo.OpticalRxPower1 = hccn.GetFloatDataFromStr(opticalInfo[rxPower1], rxPower1)
	mainOpticalInfo.OpticalRxPower2 = hccn.GetFloatDataFromStr(opticalInfo[rxPower2], rxPower2)
	mainOpticalInfo.OpticalRxPower3 = hccn.GetFloatDataFromStr(opticalInfo[rxPower3], rxPower3)
	mainOpticalInfo.OpticalVcc = hccn.GetFloatDataFromStr(opticalInfo[voltage], voltage)
	mainOpticalInfo.OpticalTemp = hccn.GetFloatDataFromStr(opticalInfo[temperature], temperature)
	var optState float64
	if opticalInfo[present] == present {
		optState = 1.0
	} else if opticalInfo[present] == notPresent {
		optState = 0.0
	} else {
		optState = common.RetError
	}
	mainOpticalInfo.OpticalState = optState

	return &mainOpticalInfo
}

// Npu specific optical collection functions
func collectOpticalNpuInfo(logicID int32) []*opticalNpuPortInfo {
	var opticalInfos []*opticalNpuPortInfo
	// udie only has 0 and 1, fixed order
	dieIDs := []int{0, 1}
	legacyIndex := 0
	for _, dieID := range dieIDs {
		portIDs, ok := colcommon.NpuDevPortInfos.GetPortMap(logicID)[dieID]
		if !ok || len(portIDs) == 0 {
			continue
		}
		for _, port := range portIDs {
			portID := port.PortID
			currentLegacyIndex := legacyIndex
			legacyIndex++
			if !colcommon.NpuDevPortInfos.IsOpticalPort(logicID, dieID, portID) {
				continue
			}
			var opticalInfo *opticalNpuPortInfo
			if info, err := hccn.GetNpuOpticalInfoNpu(logicID, int32(dieID), int32(portID)); err == nil {
				opticalInfo = &opticalNpuPortInfo{
					OpticalNpuInfo:  storeOpticalNpuInfos(info, logicID, dieID, portID),
					moduleInfo:      parseOpticalModuleInfo(info, logicID, dieID, portID),
					legacyDescIndex: currentLegacyIndex,
				}
				hwlog.ResetErrCnt(fmt.Sprint(colcommon.DomainForOpticalV2, dieID, portID), logicID)
			} else {
				opticalInfo = nil
				logWarnMetricsWithLimit(fmt.Sprint(colcommon.DomainForOpticalV2, dieID, portID), logicID, dieID, portID, err)
			}
			opticalInfos = append(opticalInfos, opticalInfo)
		}
	}
	return opticalInfos
}

func promUpdateOpticalInfo(ch chan<- prometheus.Metric, cache opticalNpuCache, timestamp time.Time, cardLabel []string) {
	opticalInfo := cache.extInfo
	if opticalInfo == nil {
		return
	}
	for i := 0; i < len(opticalInfo); i++ {
		if opticalInfo[i] == nil {
			continue
		}
		extendedLabel := append(cardLabel, strconv.Itoa(opticalInfo[i].Udie), strconv.Itoa(opticalInfo[i].Port))
		promUpdateOpticalInfoNew(ch, timestamp, opticalInfo[i], extendedLabel)
		promUpdateOpticalInfoLegacy(ch, timestamp, opticalInfo[i].OpticalNpuInfo, extendedLabel,
			opticalInfo[i].legacyDescIndex)
	}
}

func promUpdateOpticalInfoNew(ch chan<- prometheus.Metric, timestamp time.Time,
	info *opticalNpuPortInfo, extendedLabel []string) {
	doUpdateMetric(ch, timestamp, info.OpticalIndex, extendedLabel, opticalIndexDesc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalTxPower0, extendedLabel, opticalTxPower0Desc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalTxPower1, extendedLabel, opticalTxPower1Desc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalTxPower2, extendedLabel, opticalTxPower2Desc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalTxPower3, extendedLabel, opticalTxPower3Desc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalRxPower0, extendedLabel, opticalRxPower0Desc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalRxPower1, extendedLabel, opticalRxPower1Desc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalRxPower2, extendedLabel, opticalRxPower2Desc)
	doUpdateMetricWithValidateNum(ch, timestamp, info.OpticalRxPower3, extendedLabel, opticalRxPower3Desc)
	promUpdateOpticalModuleInfo(ch, timestamp, extendedLabel, info)
}

func parseOpticalModuleInfo(info map[string]string, logicID int32, dieID, portID int) opticalModuleInfo {
	moduleInfo := opticalModuleInfo{opticalType: info[hccn.OpticalTypeKey]}
	switch moduleInfo.opticalType {
	case hccn.OpticalTypeODSP:
		moduleInfo.hostSnr = parseOpticalModuleValues(info, hccn.OpticalHostSnrItemPrefix, "host snr",
			logicID, dieID, portID)
		moduleInfo.mediaSnr = parseOpticalModuleValues(info, hccn.OpticalMediaSnrItemPrefix, "media snr",
			logicID, dieID, portID)
	case hccn.OpticalTypeLPO:
		moduleInfo.txVpp = parseOpticalModuleValues(info, hccn.OpticalTxVppItemPrefix, "tx vpp",
			logicID, dieID, portID)
		moduleInfo.rxVpp = parseOpticalModuleValues(info, hccn.OpticalRxVppItemPrefix, "rx vpp",
			logicID, dieID, portID)
	}
	return moduleInfo
}

func parseOpticalModuleValues(info map[string]string, prefix, valueName string,
	logicID int32, dieID, portID int) map[int]float64 {
	values := make(map[int]float64)
	for item, value := range info {
		lane, ok := parseOpticalItemLane(item, prefix)
		if !ok {
			continue
		}
		number, err := strconv.ParseFloat(strings.TrimSpace(value), colcommon.BitSize)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			hwlog.RunLog.Debugf("parse %s failed, logicID=%d, udie=%d, port=%d, item=%s, value=%s",
				valueName, logicID, dieID, portID, item, value)
			continue
		}
		values[lane] = number
	}
	return values
}

func parseOpticalItemLane(item, prefix string) (int, bool) {
	if !strings.HasPrefix(item, prefix) {
		return 0, false
	}
	var lane int
	if _, err := fmt.Sscanf(strings.TrimPrefix(item, prefix), "%d", &lane); err != nil || lane < 0 {
		return 0, false
	}
	return lane, true
}

func promUpdateOpticalModuleInfo(ch chan<- prometheus.Metric, timestamp time.Time, baseLabels []string,
	info *opticalNpuPortInfo) {
	switch info.moduleInfo.opticalType {
	case hccn.OpticalTypeODSP:
		for lane, value := range info.moduleInfo.hostSnr {
			doUpdateMetric(ch, timestamp, value, appendOpticalModuleLabels(baseLabels, info, lane), opticalHostSnrDesc)
		}
		for lane, value := range info.moduleInfo.mediaSnr {
			doUpdateMetric(ch, timestamp, value, appendOpticalModuleLabels(baseLabels, info, lane), opticalMediaSnrDesc)
		}
	case hccn.OpticalTypeLPO:
		for lane, value := range info.moduleInfo.txVpp {
			doUpdateMetric(ch, timestamp, value, appendOpticalModuleLabels(baseLabels, info, lane), opticalTxVppDesc)
		}
		for lane, value := range info.moduleInfo.rxVpp {
			doUpdateMetric(ch, timestamp, value, appendOpticalModuleLabels(baseLabels, info, lane), opticalRxVppDesc)
		}
	}
}

func appendOpticalModuleLabels(baseLabels []string, info *opticalNpuPortInfo, lane int) []string {
	labels := make([]string, 0, len(baseLabels)+2)
	labels = append(labels, baseLabels...)
	labels = append(labels, strconv.Itoa(lane), info.moduleInfo.opticalType)
	return labels
}

func telegrafUpdateOpticalInfo(cache opticalNpuCache, fieldMap map[string]interface{}) {
	opticalInfo := cache.extInfo
	if opticalInfo == nil {
		return
	}
	for i := 0; i < len(opticalInfo); i++ {
		if opticalInfo[i] == nil {
			continue
		}
		extInfo := fmt.Sprint("_", opticalInfo[i].Udie, "_", opticalInfo[i].Port)
		doUpdateTelegraf(fieldMap, opticalIndexDesc, opticalInfo[i].OpticalIndex, extInfo)

		doUpdateTelegrafWithValidateNum(fieldMap, opticalTxPower0Desc, opticalInfo[i].OpticalTxPower0, extInfo)
		doUpdateTelegrafWithValidateNum(fieldMap, opticalTxPower1Desc, opticalInfo[i].OpticalTxPower1, extInfo)
		doUpdateTelegrafWithValidateNum(fieldMap, opticalTxPower2Desc, opticalInfo[i].OpticalTxPower2, extInfo)
		doUpdateTelegrafWithValidateNum(fieldMap, opticalTxPower3Desc, opticalInfo[i].OpticalTxPower3, extInfo)

		doUpdateTelegrafWithValidateNum(fieldMap, opticalRxPower0Desc, opticalInfo[i].OpticalRxPower0, extInfo)
		doUpdateTelegrafWithValidateNum(fieldMap, opticalRxPower1Desc, opticalInfo[i].OpticalRxPower1, extInfo)
		doUpdateTelegrafWithValidateNum(fieldMap, opticalRxPower2Desc, opticalInfo[i].OpticalRxPower2, extInfo)
		doUpdateTelegrafWithValidateNum(fieldMap, opticalRxPower3Desc, opticalInfo[i].OpticalRxPower3, extInfo)
	}
}

func telegrafOpticalModuleMetrics(cache opticalNpuCache) []colcommon.TelegrafMetric {
	metrics := make([]colcommon.TelegrafMetric, 0)
	for _, info := range cache.extInfo {
		if info == nil {
			continue
		}
		switch info.moduleInfo.opticalType {
		case hccn.OpticalTypeODSP:
			for lane, value := range info.moduleInfo.hostSnr {
				metrics = appendOpticalModuleTelegrafMetric(metrics, cache.chip.LogicID, opticalHostSnrDesc, info, lane, value)
			}
			for lane, value := range info.moduleInfo.mediaSnr {
				metrics = appendOpticalModuleTelegrafMetric(metrics, cache.chip.LogicID, opticalMediaSnrDesc, info, lane, value)
			}
		case hccn.OpticalTypeLPO:
			for lane, value := range info.moduleInfo.txVpp {
				metrics = appendOpticalModuleTelegrafMetric(metrics, cache.chip.LogicID, opticalTxVppDesc, info, lane, value)
			}
			for lane, value := range info.moduleInfo.rxVpp {
				metrics = appendOpticalModuleTelegrafMetric(metrics, cache.chip.LogicID, opticalRxVppDesc, info, lane, value)
			}
		}
	}
	return metrics
}

func appendOpticalModuleTelegrafMetric(metrics []colcommon.TelegrafMetric, logicID int32, desc *prometheus.Desc,
	info *opticalNpuPortInfo, lane int, value float64) []colcommon.TelegrafMetric {
	metric := colcommon.NewDeviceMetric(logicID)
	metric.ExtraLabels = map[string]string{
		ubDieIDLabel:        strconv.Itoa(info.Udie),
		ubPortIDLabel:       strconv.Itoa(info.Port),
		opticalLaneIDLabel:  strconv.Itoa(lane),
		hccn.OpticalTypeKey: info.moduleInfo.opticalType,
	}
	doUpdateTelegraf(metric.Fields, desc, value, "")
	return append(metrics, metric)
}

func storeOpticalNpuInfos(info map[string]string, logicID int32, dieID, portID int) *common.OpticalNpuInfo {
	opticalInfo := common.OpticalNpuInfo{}
	if val, ok := storeSingleOpticalNpuInfo(info[txNpuPower0], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalTxPower0 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[txNpuPower1], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalTxPower1 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[txNpuPower2], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalTxPower2 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[txNpuPower3], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalTxPower3 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[rxNpuPower0], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalRxPower0 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[rxNpuPower1], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalRxPower1 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[rxNpuPower2], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalRxPower2 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[rxNpuPower3], logicID, dieID, portID, "float").(float64); ok {
		opticalInfo.OpticalRxPower3 = val
	}
	if val, ok := storeSingleOpticalNpuInfo(info[opticalIndex], logicID, dieID, portID, "int").(int); ok {
		opticalInfo.OpticalIndex = val
	}
	opticalInfo.Udie = dieID
	opticalInfo.Port = portID
	return &opticalInfo
}

func storeSingleOpticalNpuInfo(str string, logicID int32, uDie, port int, convertType string) interface{} {
	switch convertType {
	case "int":
		var data int
		var err error
		if data, err = hccn.GetIntDataFromStrNpu(str); err != nil {
			hwlog.RunLog.Errorf("storeSingleOpticalNpuInfo failed,logicID: %d, udie:%d, port:%d, error is :%v",
				logicID, uDie, port, err)
			return data
		}
		return data
	case "float":
		var data float64
		var err error
		if data, err = hccn.GetFloatDataFromStrNpu(str); err != nil {
			hwlog.RunLog.Errorf("storeSingleOpticalNpuInfo failed,logicID: %d, udie:%d, port:%d, error is :%v",
				logicID, uDie, port, err)
			return data
		}
		return data
	default:
		hwlog.RunLog.Errorf("storeSingleOpticalNpuInfo failed,logicID: %d, udie:%d, port:%d,"+
			" error is : inputType error", logicID, uDie, port)
		return common.RetError
	}
}
