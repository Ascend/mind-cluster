/* Copyright 2025-2026 Huawei Technologies Co., Ltd.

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
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"ascend-common/devmanager"
	"ascend-common/devmanager/common"
	colcommon "huawei.com/npu-exporter/v6/collector/common"
	"huawei.com/npu-exporter/v6/collector/container"
	utils2 "huawei.com/npu-exporter/v6/utils"
	"huawei.com/npu-exporter/v6/utils/logger"
)

const (
	containerNameIndexOffsetInCardLabel = 1
	podNameIndexOffsetInCardLabel       = 2
	namespaceIndexOffsetInCardLabel     = 3
	cardLabelWithContainerInfoLen       = 3
	// hexBase is the base for formatting error codes as hexadecimal strings
	hexBase = 16

	healthCodeHealthy  uint32 = 0
	healthCodeWarning  uint32 = 1
	healthCodeAlarm    uint32 = 2
	healthCodeCritical uint32 = 3

	// getHealthMaxAttempts is the max number of getHealth calls in one collection cycle.
	getHealthMaxAttempts = 2

	aiCoreFreqReductionCauseMetric    = "npu_chip_info_aicore_freq_reduction_cause"
	aiCoreFreqReductionCauseLogDomain = "aicoreFreqReductionCause"
)

// defaultGetHealthTimeout is the max wait for GetDeviceHealth in one cycle.
// Exceeding it skips the health detection of the current cycle and reports Unknown.
const defaultGetHealthTimeout = 5 * time.Second

var (
	getHealthTimeout         = defaultGetHealthTimeout
	errorCodeDescs           []*prometheus.Desc
	cardLabelForProcess      = append(colcommon.CardLabel, "process_id", "container_id")
	cardLabelForSN           = append(colcommon.CardLabel, "serial_number")
	cardLabelForProduct      = append(colcommon.CardLabel, "product_type")
	cardLabelForHealthStatus = append(colcommon.CardLabel, "status")
	cardLabelForNpuName      = make([]string, len(colcommon.CardLabel))
	cardLabelForContainer    []string

	notSupportedNetworkHealthDevices = map[uint32]bool{
		api.Atlas3501PMainBoardID: true,
		api.Atlas3502PMainBoardID: true,
		api.Atlas3504PMainBoardID: true,
	}

	supportedCardNumDevices = map[string]bool{
		api.Ascend310P:  true,
		api.Ascend910A:  true,
		api.Ascend910B:  true,
		api.Ascend910A3: true,
	}
)

var (
	machineInfoNPUDesc   = colcommon.BuildDescWithLabel("machine_npu_nums", "Amount of npu installed on the machine.", nil)
	machineInfoCardDesc  = prometheus.NewDesc("machine_card_nums", "Amount of card installed on the machine.", nil, nil)
	machineHealthyDesc   = colcommon.BuildDescWithLabel("machine_healthy_npu_nums", "Amount of healthy npu on the machine.", nil)
	machineUnhealthyDesc = colcommon.BuildDescWithLabel("machine_unhealthy_npu_nums", "Amount of unhealthy npu on the machine.", nil)
	machineUnknownDesc   = colcommon.BuildDescWithLabel("machine_unknown_npu_nums",
		"Amount of the npus whose health status cannot be obtained via DCMI interface on the machine.", nil)

	descTemp    = colcommon.BuildDesc("npu_chip_info_temperature", "the npu temperature")
	descPower   = colcommon.BuildDesc("npu_chip_info_power", "the npu power")
	descVoltage = colcommon.BuildDesc("npu_chip_info_voltage", "the npu voltage")

	descAICoreFreq = colcommon.BuildDesc("npu_chip_info_aicore_current_freq",
		"the npu ai core current frequency, unit is 'MHz'")
	descAICoreFreqReductionCause = colcommon.BuildDesc(aiCoreFreqReductionCauseMetric,
		"the npu ai core frequency reduction cause, a bitmask where each bit indicates one cause "+
			"and 0 means no frequency reduction")
	descHealthStatus = colcommon.BuildDescWithLabel("npu_chip_info_health_status", "the npu health status",
		cardLabelForHealthStatus)
	descDevProcessNum = colcommon.BuildDesc("npu_chip_info_process_info_num",
		"the npu process num")

	descDevProcessInfo = colcommon.BuildDescWithLabel("npu_chip_info_process_info",
		"the npu process info, unit is 'MB'. if process run on host, container_id and container_name will be empty",
		cardLabelForProcess)

	// net status
	descNetworkStatus = colcommon.BuildDesc("npu_chip_info_network_status", "the npu network health status")
	// NPU serial number
	descNPUSerialNumber = colcommon.BuildDescWithLabel("npu_chip_info_serial_number",
		"the npu serial number information", cardLabelForSN)
	// product type
	descNPUProduct = colcommon.BuildDescWithLabel("npu_chip_info_product_type", "the npu product_type information",
		cardLabelForProduct)

	npuCtrTotalMemory = colcommon.BuildDesc("container_npu_total_memory",
		"npu total memory in container, unit is 'MB'")
	npuCtrUsedMemory = colcommon.BuildDesc("container_npu_used_memory",
		"the npu used memory in container, unit is 'MB'")

	npuCtrInfo  *prometheus.Desc = nil
	descNpuName *prometheus.Desc = nil
)

func init() {

	colcommon.BuildDescSlice(&errorCodeDescs, "npu_chip_info_error_code", "the npu error code")
	for i := 1; i < common.MaxErrorCodeLen; i++ {
		colcommon.BuildDescSlice(&errorCodeDescs, "npu_chip_info_error_code_"+strconv.Itoa(i), "the npu error code")
	}

	cardLabelForContainer = append(colcommon.CardLabel, "containerID", "containerName")
	cardLabelForContainer[0] = "npuID"
	npuCtrInfo = colcommon.BuildDescWithLabel("npu_container_info", "the container name and deviceID relationship",
		cardLabelForContainer)

	copy(cardLabelForNpuName, colcommon.CardLabel)
	cardLabelForNpuName[1] = "name"
	descNpuName = colcommon.BuildDescWithLabel("npu_chip_info_name", "the Ascend npu name with value '1'",
		cardLabelForNpuName)
}

type chipCache struct {
	chip      colcommon.HuaWeiAIChip
	timestamp time.Time

	// the healthy status of the  AI chip
	HealthStatus string `json:"health_status"`
	// the status label of the AI chip, one of Healthy/Warning/Alarm/Critical/Unknown
	HealthStatusLabel string `json:"health_status_label"`
	// the all error codes of the chip
	ErrorCodes []int64 `json:"error_codes"`
	// the temperature of the chip
	Temperature int `json:"temperature"`
	// the work power of the chip
	Power float32 `json:"power"`
	// the work voltage of the chip
	Voltage float32 `json:"voltage"`
	// the AI core current frequency of the chip
	AICoreCurrentFreq uint32 `json:"aicore_current_freq"`
	// NetHealthStatus chip network health status
	NetHealthStatus string `json:"net_health_status"`
	// DevProcessInfo chip process info
	DevProcessInfo *common.DevProcessInfo
	// FrequencyReductionCause the AI Core frequency reduction cause bitmask, -1 means query failed
	FrequencyReductionCause float64 `json:"frequency_reduction_cause"`
}

// BaseInfoCollector collects the base info of the chip
type BaseInfoCollector struct {
	colcommon.MetricsCollectorAdapter
}

// Describe collects the base info of the chip
func (c *BaseInfoCollector) Describe(ch chan<- *prometheus.Desc) {
	// base info
	ch <- machineInfoNPUDesc
	ch <- machineInfoCardDesc
	ch <- machineHealthyDesc
	ch <- machineUnhealthyDesc
	ch <- machineUnknownDesc
	ch <- descTemp
	ch <- descPower
	ch <- descVoltage
	ch <- descHealthStatus
	ch <- descNpuName
	ch <- descAICoreFreq
	ch <- descAICoreFreqReductionCause
	ch <- descNPUSerialNumber
	ch <- descDevProcessInfo
	ch <- descNPUProduct
	// status
	ch <- descNetworkStatus
	// container
	ch <- npuCtrInfo
	ch <- npuCtrTotalMemory
	ch <- npuCtrUsedMemory

	// error code
	for _, desc := range errorCodeDescs {
		ch <- desc
	}
}

// CollectToCache collects the base info of the chip
func (c *BaseInfoCollector) CollectToCache(n *colcommon.NpuCollector, chipList []colcommon.HuaWeiAIChip) {
	collectCardNum(n, c)
	for _, chip := range chipList {
		logicID := chip.LogicID

		dmgr := n.Dmgr

		freq, err := dmgr.GetDeviceFrequency(logicID, common.AICoreCurrentFreq)
		if err != nil {
			freq = common.UnRetError
		}
		temp, err := dmgr.GetDeviceTemperature(logicID)
		if err != nil {
			temp = common.RetError
		}
		vol, err := dmgr.GetDeviceVoltage(logicID)
		if err != nil {
			vol = common.UnRetError
		}

		_, errCodes, err := dmgr.GetDeviceAllErrorCode(logicID)
		if err != nil {
			errCodes = make([]int64, 0)
		}
		if len(errCodes) > 0 {
			var errCodesInHex []string
			for _, errCode := range errCodes {
				errCodesInHex = append(errCodesInHex, strings.ToUpper(strconv.FormatInt(errCode, hexBase)))
			}
			logger.Warnf("there are error(s) on chip(logicID: %v), errorCodes: %v", logicID, errCodesInHex)
		}

		healthStatus, healthStatusLabel := getHealthWithRetry(logicID, dmgr)
		cache := &chipCache{
			chip:              chip,
			AICoreCurrentFreq: freq,
			Temperature:       int(temp),
			Voltage:           vol,
			HealthStatus:      healthStatus,
			HealthStatusLabel: healthStatusLabel,
			ErrorCodes:        errCodes,
		}
		collectPower(logicID, dmgr, cache)
		collectFrequencyReductionCause(dmgr, logicID, cache)
		if isSupportNetworkHealthDevices(n.Dmgr.GetDevType(), chip.MainBoardId) {
			setNetHealthStatus(logicID, dmgr, cache)
		}
		setProcessInfo(logicID, dmgr, cache)

		cache.timestamp = time.Now()
		c.LocalCache.Store(chip.PhyId, *cache)
	}
	colcommon.UpdateCache[chipCache](n, colcommon.GetCacheKey(c), &c.LocalCache)
}

func collectCardNum(n *colcommon.NpuCollector, c *BaseInfoCollector) {
	if !supportedCardNumDevices[n.Dmgr.GetDevType()] {
		logger.LogfWithOptions(logger.ErrorLevel, logger.LogOptions{Domain: colcommon.DomainForCardNum, ID: 0, MaxCounts: 1},
			fmt.Sprintf("devType %v does not support [%v]",
				utils.MaskDevType(n.Dmgr.GetDevType()), utils2.GetDescName(machineInfoCardDesc)))
		return
	}

	cardNum, _, err := n.Dmgr.GetCardList()
	if err != nil {
		logger.LogfWithOptions(logger.ErrorLevel, logger.LogOptions{Domain: colcommon.DomainForCardNum, ID: 0}, err.Error())
		return
	}
	hwlog.ResetErrCnt(colcommon.DomainForCardNum, 0)
	c.LocalCache.Store(colcommon.MachineInfoCardDescKey, cardNum)
}

func collectPower(logicID int32, dmgr devmanager.DeviceInterface, chip *chipCache) {
	if dmgr.GetDevType() == api.Ascend310P {
		cardPower, err := dmgr.GetMcuPowerInfo(chip.chip.CardId)
		handleErr(err, colcommon.DomainForMcuPower, chip.chip.CardId)
		// Ascend310P use cardPower to replace chipPower
		chip.Power = cardPower
	} else {
		power, err := dmgr.GetDevicePowerInfo(logicID)
		handleErr(err, colcommon.DomainForChipPower, logicID)
		chip.Power = power
	}
}

func collectFrequencyReductionCause(dmgr devmanager.DeviceInterface, logicID int32, cache *chipCache) {
	cache.FrequencyReductionCause = common.RetError
	if dmgr == nil || dmgr.GetDevType() != api.Ascend910A5 {
		return
	}

	cause, err := dmgr.GetAICoreFreqReducCause(logicID)
	if err != nil {
		handleErr(err, aiCoreFreqReductionCauseLogDomain, logicID)
		return
	}
	hwlog.ResetErrCnt(aiCoreFreqReductionCauseLogDomain, logicID)
	cache.FrequencyReductionCause = float64(cause)
}

// UpdatePrometheus updates the base info of the chip
func (c *BaseInfoCollector) UpdatePrometheus(ch chan<- prometheus.Metric, n *colcommon.NpuCollector,
	containerMap map[int32][]container.DevicesInfo, chips []colcommon.HuaWeiAIChip) {

	updateSingleChip := func(chipWithVnpu colcommon.HuaWeiAIChip, cache chipCache, cardLabel []string) {
		containerInfos := geenContainerInfos(&chipWithVnpu, containerMap)
		timestamp := cache.timestamp
		doUpdateMetricWithValidateNum(ch, timestamp, float64(cache.Power), cardLabel, descPower)
		doUpdateMetricWithValidateNum(ch, timestamp, float64(cache.Voltage), cardLabel, descVoltage)
		doUpdateMetricWithValidateNum(ch, timestamp, float64(cache.AICoreCurrentFreq), cardLabel, descAICoreFreq)
		doUpdateMetricWithValidateNum(ch, timestamp, cache.FrequencyReductionCause, cardLabel,
			descAICoreFreqReductionCause)
		doUpdateMetricWithValidateNum(ch, timestamp, float64(cache.Temperature), cardLabel, descTemp)
		doUpdateMetricWithValidateNum(ch, timestamp, 1, cardLabel, descNpuName)
		doUpdateMetricWithValidateNum(ch, timestamp, float64(getHealthCode(cache.HealthStatus)),
			append(cardLabel, cache.HealthStatusLabel), descHealthStatus)
		if isSupportNetworkHealthDevices(n.Dmgr.GetDevType(), cache.chip.MainBoardId) {
			doUpdateMetricWithValidateNum(ch, timestamp, float64(getHealthCode(cache.NetHealthStatus)),
				cardLabel, descNetworkStatus)
		}

		updateContainerInfo(ch, containerInfos, cardLabel, &cache, chipWithVnpu)

		updateProcessInfoForPrometheus(ch, &cache, containerInfos, timestamp, cardLabel)
		updateErrorCodesInfo(ch, &cache, timestamp, cardLabel)
		// Update NPU serial number info
		if cache.chip.ElabelInfo != nil {
			snLabel := append(cardLabel, cache.chip.ElabelInfo.SerialNumber)
			doUpdateMetricWithValidateNum(ch, timestamp, 1, snLabel, descNPUSerialNumber)
		}
		if cache.chip.ProductType != "" {
			doUpdateMetricWithValidateNum(ch, timestamp, 1, append(cardLabel, cache.chip.ProductType), descNPUProduct)
		}
	}
	updateFrame[chipCache](colcommon.GetCacheKey(c), n, containerMap, chips, updateSingleChip)
	updateMachineInfoCardMetric(ch, &c.LocalCache)
	ch <- prometheus.MustNewConstMetric(machineInfoNPUDesc, prometheus.GaugeValue, float64(len(chips)))

	healthyNum, unhealthyNum, unknownNum := countHealthStatus(chips, getChipCaches(n, c))
	ch <- prometheus.MustNewConstMetric(machineHealthyDesc, prometheus.GaugeValue, float64(healthyNum))
	ch <- prometheus.MustNewConstMetric(machineUnhealthyDesc, prometheus.GaugeValue, float64(unhealthyNum))
	ch <- prometheus.MustNewConstMetric(machineUnknownDesc, prometheus.GaugeValue, float64(unknownNum))
}

func updateMachineInfoCardMetric(ch chan<- prometheus.Metric, localCache *sync.Map) {
	machineInfoCardCache, ok := localCache.Load(colcommon.MachineInfoCardDescKey)
	if !ok {
		return
	}
	cardNum, ok := machineInfoCardCache.(int32)
	if !ok {
		logger.Errorf("machineInfoCardCache type assertion failed, got %T", machineInfoCardCache)
		return
	}
	ch <- prometheus.MustNewConstMetric(machineInfoCardDesc, prometheus.GaugeValue, float64(cardNum))
}

func updateContainerInfo(ch chan<- prometheus.Metric, containerInfos []container.DevicesInfo,
	cardLabel []string, chip *chipCache, chipWithVnpu colcommon.HuaWeiAIChip) {
	for _, containerInfo := range containerInfos {
		containerNameArray := getContainerNameArray(containerInfo)
		if len(containerNameArray) != colcommon.ContainerNameLen {
			continue
		}
		// In the soft-share multi-container scenario the incoming cardLabel carries
		// not_displayed_for_multi_pod for namespace/pod_name/container_name. Fill each
		// slot with the real per-container values on a copy to keep the shared cardLabel untouched.
		containerLabel := make([]string, len(cardLabel))
		copy(containerLabel, cardLabel)
		containerLabel[len(containerLabel)-containerNameIndexOffsetInCardLabel] = containerNameArray[colcommon.ConNameIdx]
		containerLabel[len(containerLabel)-podNameIndexOffsetInCardLabel] = containerNameArray[colcommon.PodNameIdx]
		containerLabel[len(containerLabel)-namespaceIndexOffsetInCardLabel] = containerNameArray[colcommon.NameSpaceIdx]
		// container_name in npu_container_info is namespace_podName_containerName
		doUpdateMetric(ch, chip.timestamp, 1,
			append(containerLabel, containerInfo.ID, strings.Join(containerNameArray, "_")), npuCtrInfo)
	}
}

func updateErrorCodesInfo(ch chan<- prometheus.Metric, chip *chipCache, timestamp time.Time, cardLabel []string) {
	if len(chip.ErrorCodes) > common.MaxErrorCodeLen {
		logger.Warnf("Error code number is larger than %v, only the first %v will be reported, "+
			"all errorCode is: %v", common.MaxErrorCodeLen, common.MaxErrorCodeLen, chip.ErrorCodes)
	}
	for i := 0; i < len(chip.ErrorCodes) && i < len(errorCodeDescs); i++ {
		doUpdateMetricWithValidateNum(ch, timestamp, float64(chip.ErrorCodes[i]), cardLabel, errorCodeDescs[i])
	}
}

func updateProcessInfoForPrometheus(ch chan<- prometheus.Metric, chip *chipCache,
	containerInfos []container.DevicesInfo, timestamp time.Time, cardLabel []string) {
	devProcessInfo := chip.DevProcessInfo
	if devProcessInfo == nil {
		return
	}
	doUpdateMetric(ch, timestamp, devProcessInfo.ProcNum, cardLabel, descDevProcessNum)
	if devProcessInfo.ProcNum == 0 {
		var defaultInfo container.DevicesInfo
		if len(containerInfos) > 0 {
			defaultInfo = containerInfos[0]
		}
		processCardLabel, containerID := getDefaultProcessLabel(cardLabel, defaultInfo)
		doUpdateMetric(ch, timestamp, 0, append(processCardLabel, "", containerID), descDevProcessInfo)
		return
	}
	for i := int32(0); i < devProcessInfo.ProcNum; i++ {
		containerID := ""
		newCardLabel := make([]string, len(cardLabel))
		if len(cardLabel) > cardLabelWithContainerInfoLen {
			copy(newCardLabel, cardLabel)
			newCardLabel[len(newCardLabel)-containerNameIndexOffsetInCardLabel] = ""
			newCardLabel[len(newCardLabel)-podNameIndexOffsetInCardLabel] = ""
			newCardLabel[len(newCardLabel)-namespaceIndexOffsetInCardLabel] = ""
		}
		procInfo := devProcessInfo.DevProcArray[i]
		if containerInfo, ok := findContainerForPID(procInfo.Pid, containerInfos); ok {
			newCardLabel, containerID = buildProcessCardLabel(cardLabel, containerInfo)
		}
		doUpdateMetric(ch, timestamp, procInfo.MemUsage,
			append(newCardLabel, strconv.FormatInt(int64(procInfo.Pid), colcommon.Base), containerID), descDevProcessInfo)
	}
}

// getDefaultProcessLabel builds the card label used before/without PID-container
// matching, taking the first associated container's joined name as the container
// label while preserving the namespace/podName slots of the incoming card label.
func getDefaultProcessLabel(cardLabel []string, containerInfo container.DevicesInfo) ([]string, string) {
	containerID, containerName := "", ""
	cNameArray := getContainerNameArray(containerInfo)
	if len(cNameArray) == colcommon.ContainerNameLen {
		containerID = containerInfo.ID
		containerName = strings.Join(cNameArray, "_")
	}
	newCardLabel := make([]string, len(cardLabel))
	copy(newCardLabel, cardLabel)
	// containerName in process info is namespace_podName_containerName
	newCardLabel[len(newCardLabel)-containerNameIndexOffsetInCardLabel] = containerName
	return newCardLabel, containerID
}

// buildProcessCardLabel builds the card label for a process metric after its PID is
// matched to a container, filling the namespace/podName/containerName slots with the
// matched container's values, and returns the matched container ID.
func buildProcessCardLabel(cardLabel []string, containerInfo container.DevicesInfo) ([]string, string) {
	newCardLabel := make([]string, len(cardLabel))
	copy(newCardLabel, cardLabel)
	cNameArray := getContainerNameArray(containerInfo)
	if len(cNameArray) != colcommon.ContainerNameLen {
		return newCardLabel, containerInfo.ID
	}
	namespaceValue := cNameArray[colcommon.NameSpaceIdx]
	podNameValue := cNameArray[colcommon.PodNameIdx]
	containerName := cNameArray[colcommon.ConNameIdx]
	if len(newCardLabel) > cardLabelWithContainerInfoLen {
		// containerName in process info is namespace_podName_containerName
		newCardLabel[len(newCardLabel)-containerNameIndexOffsetInCardLabel] = strings.Join(
			[]string{namespaceValue, podNameValue, containerName}, "_")
		newCardLabel[len(newCardLabel)-podNameIndexOffsetInCardLabel] = podNameValue
		newCardLabel[len(newCardLabel)-namespaceIndexOffsetInCardLabel] = namespaceValue
	}
	return newCardLabel, containerInfo.ID
}

// findContainerForPID matches the given chip process PID to a container. It first
// checks the host PIDs cached in DevicesInfo.PIDs collected from the container
// runtime socket, then falls back to reading /proc/{pid}/cgroup (mainly works in
// binary mode where the host /proc is accessible).
func findContainerForPID(pid int32, containerInfos []container.DevicesInfo) (container.DevicesInfo, bool) {
	for _, info := range containerInfos {
		if _, ok := info.PIDs[pid]; ok {
			return info, true
		}
	}
	return container.DevicesInfo{}, false
}

// UpdateTelegraf updates the base info of the chip
func (c *BaseInfoCollector) UpdateTelegraf(ch chan<- colcommon.TelegrafMetric, n *colcommon.NpuCollector,
	containerMap map[int32][]container.DevicesInfo, chips []colcommon.HuaWeiAIChip) {
	caches := getChipCaches(n, c)
	for _, chip := range chips {
		cache, ok := caches[chip.PhyId]
		if !ok {
			continue
		}
		metric := colcommon.NewDeviceMetric(cache.chip.LogicID)

		doUpdateTelegrafWithValidateNum(metric.Fields, descTemp, float64(cache.Temperature), "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descPower, float64(cache.Power), "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descVoltage, float64(cache.Voltage), "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descAICoreFreq, float64(cache.AICoreCurrentFreq), "")
		doUpdateTelegrafWithValidateNum(metric.Fields, descAICoreFreqReductionCause,
			cache.FrequencyReductionCause, "")
		if isSupportNetworkHealthDevices(n.Dmgr.GetDevType(), chip.MainBoardId) {
			doUpdateTelegrafWithValidateNum(metric.Fields, descNetworkStatus, float64(getHealthCode(cache.NetHealthStatus)), "")
		}
		doUpdateTelegraf(metric.Fields, descNpuName, chip.ChipInfo.Name, "")

		updateProcessInfoForTelegraf(&cache, metric.Fields)
		updateErrorCode(&cache, metric.Fields)
		// Update NPU serial number info
		if cache.chip.ElabelInfo != nil {
			doUpdateTelegraf(metric.Fields, descNPUSerialNumber, cache.chip.ElabelInfo.SerialNumber, "")
		}
		if cache.chip.ProductType != "" {
			doUpdateTelegraf(metric.Fields, descNPUProduct, cache.chip.ProductType, "")
		}
		ch <- metric

		healthMetric := colcommon.NewDeviceMetric(cache.chip.LogicID)
		healthMetric.ExtraLabels = map[string]string{
			"status": cache.HealthStatusLabel,
		}
		doUpdateTelegrafWithValidateNum(healthMetric.Fields, descHealthStatus,
			float64(getHealthCode(cache.HealthStatus)), "")
		ch <- healthMetric
	}

	metric := colcommon.NewGeneralMetric()
	machineInfoCardCache, ok := c.LocalCache.Load(colcommon.MachineInfoCardDescKey)
	if ok {
		doUpdateTelegraf(metric.Fields, machineInfoCardDesc, machineInfoCardCache, "")
	}
	doUpdateTelegraf(metric.Fields, machineInfoNPUDesc, len(chips), "")
	healthyNum, unhealthyNum, unknownNum := countHealthStatus(chips, caches)
	doUpdateTelegraf(metric.Fields, machineHealthyDesc, healthyNum, "")
	doUpdateTelegraf(metric.Fields, machineUnhealthyDesc, unhealthyNum, "")
	doUpdateTelegraf(metric.Fields, machineUnknownDesc, unknownNum, "")
	ch <- metric
}

func updateErrorCode(chip *chipCache, fieldMap map[string]interface{}) {
	if len(errorCodeDescs) == 0 {
		return
	}
	descErrorCode := errorCodeDescs[0]
	for i := 0; i < len(chip.ErrorCodes); i++ {
		extInfo := ""
		if i != 0 {
			extInfo = "_" + strconv.Itoa(i)
		}
		doUpdateTelegrafWithValidateNum(fieldMap, descErrorCode, float64(chip.ErrorCodes[i]), extInfo)
	}
}

func updateProcessInfoForTelegraf(chip *chipCache, fieldMap map[string]interface{}) {
	devProcessInfo := chip.DevProcessInfo
	doUpdateTelegraf(fieldMap, descDevProcessNum, devProcessInfo.ProcNum, "")
	if devProcessInfo.ProcNum == 0 {
		doUpdateTelegraf(fieldMap, descDevProcessInfo, 0, "")
		return
	}
	for i := int32(0); i < devProcessInfo.ProcNum; i++ {
		procInfo := devProcessInfo.DevProcArray[i]
		doUpdateTelegraf(fieldMap, descDevProcessInfo, procInfo.MemUsage, "_"+strconv.Itoa(int(procInfo.Pid)))
	}
}

func setNetHealthStatus(logicID int32, dmgr devmanager.DeviceInterface, chip *chipCache) {
	chip.NetHealthStatus = colcommon.NotReport
	if !dmgr.IsTrainingCard() {
		return
	}
	chip.NetHealthStatus = getNetworkHealthy(logicID, dmgr)
}

func getNetworkHealthy(logicID int32, dmgr devmanager.DeviceInterface) string {
	netCode, err := dmgr.GetDeviceNetWorkHealth(logicID)
	logger.Debugf("chip %d network healthy code is %d", logicID, netCode)
	if err != nil {
		return colcommon.Unknown
	}
	if netCode == common.NetworkInit || netCode == common.NetworkSuccess {
		return colcommon.Healthy
	}

	return colcommon.UnHealthy
}

// healthResult carries the result of an asynchronous GetDeviceHealth call.
type healthResult struct {
	health uint32
	err    error
}

func getHealth(logicID int32, dmgr devmanager.DeviceInterface) (healthClass string, statusLabel string) {
	// GetDeviceHealth may block in the underlying DCMI call, so run it in a separate goroutine and
	// give up waiting after getHealthTimeout to avoid stalling the collector loop.
	resultCh := make(chan healthResult, 1)
	go func() {
		health, err := dmgr.GetDeviceHealth(logicID)
		resultCh <- healthResult{health: health, err: err}
	}()

	timer := time.NewTimer(getHealthTimeout)
	defer timer.Stop()

	var result healthResult
	select {
	case result = <-resultCh:
	case <-timer.C:
		logger.Warnf("get health of chip %d timed out after %v, return Unknown", logicID, getHealthTimeout)
		return colcommon.Unknown, colcommon.Unknown
	}

	if result.err != nil {
		return colcommon.Unknown, colcommon.Unknown
	}
	logger.Debugf("chip %d health code is %d", logicID, result.health)

	switch result.health {
	case healthCodeHealthy:
		return colcommon.Healthy, colcommon.Healthy
	case healthCodeWarning:
		return colcommon.UnHealthy, colcommon.Warning
	case healthCodeAlarm:
		return colcommon.UnHealthy, colcommon.Alarm
	case healthCodeCritical:
		return colcommon.UnHealthy, colcommon.Critical
	default:
		return colcommon.Unknown, colcommon.Unknown
	}
}

// getHealthWithRetry calls getHealth at most getHealthMaxAttempts times. When an attempt reports
// unknown (for example because GetDeviceHealth timed out or failed), it retries once. If the retry
// still reports unknown, unknown is returned to the collector.
func getHealthWithRetry(logicID int32, dmgr devmanager.DeviceInterface) (healthClass string, statusLabel string) {
	for attempt := 1; attempt <= getHealthMaxAttempts; attempt++ {
		healthClass, statusLabel = getHealth(logicID, dmgr)
		if healthClass != colcommon.Unknown {
			return healthClass, statusLabel
		}
		if attempt < getHealthMaxAttempts {
			logger.Warnf("get health of chip %d returned unknown, retry %d/%d",
				logicID, attempt, getHealthMaxAttempts-1)
		}
	}
	return colcommon.Unknown, colcommon.Unknown
}

func getHealthCode(health string) int {
	if health == colcommon.NotReport {
		return common.UnRetError
	}
	if health == colcommon.Unknown {
		return common.FailedValue
	}
	if colcommon.Healthy == health {
		return colcommon.HealthyCode
	}
	return colcommon.UnhealthyCode
}

func setProcessInfo(logicID int32, dmgr devmanager.DeviceInterface, hwChip *chipCache) {
	productTypes := dmgr.GetProductTypeArray()
	info, err := dmgr.GetDevProcessInfo(logicID)
	if err != nil {
		if len(productTypes) == 1 && productTypes[0] == common.Atlas200ISoc {
			logger.Debugf("process info is not supported on %s", common.Atlas200ISoc)
			hwChip.DevProcessInfo = &common.DevProcessInfo{}
			return
		}
		handleErr(err, colcommon.DomainForProcess, logicID)
		info = &common.DevProcessInfo{}
	}
	hwChip.DevProcessInfo = info
}

func isSupportNetworkHealthDevices(devType string, mainBoardId uint32) bool {
	if devType == api.Ascend910A5 && notSupportedNetworkHealthDevices[mainBoardId] {
		return false
	}
	return true
}

func getChipCaches(n *colcommon.NpuCollector, c *BaseInfoCollector) map[int32]chipCache {
	return colcommon.GetInfoFromCache[chipCache](n, colcommon.GetCacheKey(c))
}

// countHealthStatus counts the health status of the chips on the machine.
// The count is derived from the current chip list so that healthy+unhealthy+unknown
// always equals len(chips). Chips whose health status is unknown or not yet cached
// are counted as unknown.
func countHealthStatus(chips []colcommon.HuaWeiAIChip, caches map[int32]chipCache) (healthy, unhealthy, unknown int32) {
	for _, chip := range chips {
		cache, ok := caches[chip.PhyId]
		if !ok {
			unknown++
			continue
		}
		switch cache.HealthStatus {
		case colcommon.Healthy:
			healthy++
		case colcommon.UnHealthy:
			unhealthy++
		default:
			unknown++
		}
	}
	return
}
