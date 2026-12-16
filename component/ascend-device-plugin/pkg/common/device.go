/* Copyright 2022 Huawei Technologies Co., Ltd.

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

// Package common a series of common function
package common

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager/common"
)

const (
	// NotHandleFaultLevel NotHandle Fault Level
	NotHandleFaultLevel = 0
	// SubHealthFaultLevel SubHealth Fault Level
	SubHealthFaultLevel = 1
	// RestartRequestFaultLevel RestartRequest Fault Level
	RestartRequestFaultLevel = 2
	// PreSeparateFaultLevel PreSeparate Fault Level
	PreSeparateFaultLevel = 3
	// SeparateFaultLevel Separate Fault Level
	SeparateFaultLevel = 4
	// NotHandleFaultLevelStr NotHandle Fault Level Str
	NotHandleFaultLevelStr = "NotHandle"
	// SubHealthFaultLevelStr SubHealth Fault Level Str
	SubHealthFaultLevelStr = "SubHealthFault"
	// RestartRequestFaultLevelStr RestartRequest Fault Level Str
	RestartRequestFaultLevelStr = "RestartRequest"
	// PreSeparateFaultLevelStr PreSeparate Fault Level Str
	PreSeparateFaultLevelStr = "PreSeparate"
	// SeparateFaultLevelStr Separate Fault Level Str
	SeparateFaultLevelStr = "Separate"
)

const (
	nodeHealthy     = "Healthy"
	nodeSubHealthy  = "SubHealthy"
	nodePreSeparate = "PreSeparate"
	nodeUnHealthy   = "UnHealthy"
)

var (
	// SwitchFaultLevelMapLock Lock SwitchFaultLevelMap to avoid concurrence write and read
	SwitchFaultLevelMapLock sync.Mutex
	// SwitchFaultLevelMap record every switch fault code and it's level
	SwitchFaultLevelMap = make(map[string]int, GeneralMapSize)
	// SwitchFaultLock is used for CurrentSwitchFault which may be used concurrence
	SwitchFaultLock sync.Mutex
	// CurrentSwitchFault store all switch fault which will be reported to device-info configmap
	currentSwitchFault       = make([]SwitchFaultEvent, 0, GeneralMapSize)
	switchFaultCodeLevelToCm = map[string]int{}
)

// GetDeviceID get device physical id and virtual by device name
func GetDeviceID(deviceName string, ascendRuntimeOptions string) (int, int, error) {
	// share mode of ascend310 ascend310P:davinci-devID-index, like Ascend310P-0-99
	if ShareDev() {
		deviceName = deviceName[:strings.LastIndex(deviceName, common.Minus)]
	}
	// hiAIAscend310Prefix: davinci-mini
	// vnpu: davinci-coreNum-vid-devID, like Ascend910-2c-111-0
	// ascend310:  davinci-mini0
	idSplit := strings.Split(deviceName, common.Minus)

	if len(idSplit) < PhyDeviceLen {
		return 0, 0, fmt.Errorf("id: %s is invalid", deviceName)
	}
	phyIDStr := idSplit[len(idSplit)-1]
	// for virtual device, index 2 data means it's id
	var virID int
	if ascendRuntimeOptions == VirtualDev && len(idSplit) == VirDeviceLen {
		var err error
		virID, err = strconv.Atoi(idSplit[PhyDeviceLen])
		if err != nil {
			return 0, 0, fmt.Errorf("convert vnpu id %s failed, erros is %v", idSplit[PhyDeviceLen], err)
		}
	}
	if index := strings.Index(phyIDStr, UnderLine); index > 0 {
		phyIDStr = phyIDStr[:index]
	}
	phyID, err := strconv.Atoi(phyIDStr)
	if err != nil {
		return 0, 0, fmt.Errorf("convert physical id %s failed, erros is %v", phyIDStr, err)
	}
	return phyID, virID, nil
}

// GetSwitchFaultInfo GetSwitch Fault Info by CurrentSwitchFault and fault config of switch
func GetSwitchFaultInfo() SwitchFaultInfo {
	if ParamOption.RealCardType != api.Ascend910A3 || !ParamOption.EnableSwitchFault {
		return SwitchFaultInfo{}
	}

	SwitchFaultLock.Lock()
	defer SwitchFaultLock.Unlock()

	// UpdateSwitchFaultLevel replaces the map instead of modifying it in place,
	// so snapshot the reference under lock to avoid concurrent read and write of the map
	SwitchFaultLevelMapLock.Lock()
	switchFaultLevelMap := SwitchFaultLevelMap
	SwitchFaultLevelMapLock.Unlock()

	reportFaultCodes := make([]string, 0)
	tmpFaultCodeLevelMap := make(map[string]int)
	tmpFaultTimeAndLevelMap := make(map[string]FaultTimeAndLevel)
	for _, faultInfo := range getSwitchFaultCode() {
		if _, ok := switchFaultLevelMap[faultInfo.AssembledFaultCode]; !ok {
			hwlog.RunLog.Warnf("received unregisterd faultCode:%s, will not report", faultInfo.AssembledFaultCode)
			continue
		}
		faultStr, err := getSimpleSwitchFaultStr(faultInfo)
		if err != nil {
			continue
		}
		if GetSyncMapLen(Ascend910ResetGoroutine) == 0 {
			tmpFaultCodeLevelMap[faultInfo.AssembledFaultCode] = switchFaultLevelMap[faultInfo.AssembledFaultCode]
		} else {
			tmpFaultCodeLevelMap[faultInfo.AssembledFaultCode] = switchFaultCodeLevelToCm[faultInfo.AssembledFaultCode]
		}
		reportFaultCodes = append(reportFaultCodes, faultStr)
		faultTimeAndLevelKey := faultInfo.AssembledFaultCode + "_" + strconv.Itoa(int(faultInfo.SwitchChipId)) + "_" +
			strconv.Itoa(int(faultInfo.SwitchPortId))
		tmpFaultTimeAndLevelMap[faultTimeAndLevelKey] = FaultTimeAndLevel{
			FaultTime:  faultInfo.AlarmRaisedTime,
			FaultLevel: convertToSwitchLevelStr(tmpFaultCodeLevelMap[faultInfo.AssembledFaultCode]),
		}
	}
	switchFaultCodeLevelToCm = tmpFaultCodeLevelMap
	faultLevel, NodeStatus := getSwitchFaultLevelAndNodeStatus(switchFaultLevelMap)
	return SwitchFaultInfo{
		FaultCode:            reportFaultCodes,
		FaultLevel:           faultLevel,
		UpdateTime:           time.Now().Unix(),
		NodeStatus:           NodeStatus,
		FaultTimeAndLevelMap: tmpFaultTimeAndLevelMap,
	}
}

// UpdateSwitchFaultInfoAndFaultLevel update switch fault info and fault code level when care in resetting
func UpdateSwitchFaultInfoAndFaultLevel(si *SwitchFaultInfo) {
	if si == nil {
		return
	}
	si.NodeStatus = nodeHealthy
	SwitchFaultLock.Lock()
	defer SwitchFaultLock.Unlock()
	tmpSwitchFaultCodeLevelToCm := make(map[string]int)
	for fCode := range switchFaultCodeLevelToCm {
		tmpSwitchFaultCodeLevelToCm[fCode] = NotHandleFaultLevel
	}
	switchFaultCodeLevelToCm = tmpSwitchFaultCodeLevelToCm
}

// checkL1toL2PlaneDown must be used with SwitchFaultLock held, it reads currentSwitchFault
func checkL1toL2PlaneDown() bool {
	cnt := make(map[uint]map[uint]struct{})
	for _, code := range currentSwitchFault {
		if code.PeerPortDevice != PeerDeviceL2Port || int8(code.Assertion) != common.FaultOccur {
			continue
		}
		if _, ok := cnt[code.SwitchChipId]; !ok {
			cnt[code.SwitchChipId] = make(map[uint]struct{})
		}
		cnt[code.SwitchChipId][code.SwitchPortId] = struct{}{}
	}
	allDown := false
	for chipId, downPorts := range cnt {
		if len(downPorts) == L1ToL2PlanePortNum {
			hwlog.RunLog.Warnf("chip %v L1toL2AllDown", chipId)
			allDown = true
		}
	}
	return allDown
}

// getSwitchFaultLevelAndNodeStatus get the fault level and node status of the switch,
// switchFaultLevelMap is an immutable snapshot taken by the caller, so the whole
// report is calculated against one consistent version of the fault config
func getSwitchFaultLevelAndNodeStatus(switchFaultLevelMap map[string]int) (string, string) {
	if len(currentSwitchFault) == 0 {
		return "", nodeHealthy
	}

	maxFaultLevel := calculateMaxSwitchFaultLevel(switchFaultLevelMap)

	return mapFaultLevelToStatus(maxFaultLevel)
}

// calculateMaxSwitchFaultLevel calculate the highest fault level of the switch.
// The caller must hold SwitchFaultLock: this function reads currentSwitchFault and
// switchFaultCodeLevelToCm without locking. switchFaultLevelMap is an immutable
// snapshot, so it can be read without SwitchFaultLevelMapLock.
func calculateMaxSwitchFaultLevel(switchFaultLevelMap map[string]int) int {
	maxLevel := 0
	for _, code := range currentSwitchFault {
		assembledCode := code.AssembledFaultCode
		if level, ok := switchFaultCodeLevelToCm[assembledCode]; ok {
			if level > maxLevel {
				maxLevel = level
			}
			continue
		}
		if level := switchFaultLevelMap[assembledCode]; level > maxLevel {
			maxLevel = level
		}
	}
	// Check if the L1/L2 plane is down and force the highest level to be a separation fault
	if checkL1toL2PlaneDown() {
		maxLevel = SeparateFaultLevel
	}
	return maxLevel
}

// mapFaultLevelToStatus map the fault levels to string and node statuses
func mapFaultLevelToStatus(level int) (string, string) {
	type levelStatus struct {
		faultLevelStr string
		nodeStatus    string
	}
	levelMap := map[int]levelStatus{
		NotHandleFaultLevel:      {NotHandleFaultLevelStr, nodeHealthy},
		SubHealthFaultLevel:      {SubHealthFaultLevelStr, nodeSubHealthy},
		RestartRequestFaultLevel: {RestartRequestFaultLevelStr, nodeUnHealthy},
		PreSeparateFaultLevel:    {PreSeparateFaultLevelStr, nodePreSeparate},
		SeparateFaultLevel:       {SeparateFaultLevelStr, nodeUnHealthy},
	}
	if status, ok := levelMap[level]; ok {
		return status.faultLevelStr, status.nodeStatus
	}
	hwlog.RunLog.Warnf("unknown fault level %v, will not report", level)
	return NotHandleFaultLevelStr, nodeHealthy
}

// getSimpleSwitchFaultStr convert fault info to string to display in switch fault info configmap
func getSimpleSwitchFaultStr(faultInfo SwitchFaultEvent) (string, error) {
	type simpleSwitchFaultInfo struct {
		EventType          uint
		AssembledFaultCode string
		PeerPortDevice     uint
		PeerPortId         uint
		SwitchChipId       uint
		SwitchPortId       uint
		Severity           uint
		Assertion          uint
		AlarmRaisedTime    int64
	}

	bytes, err := json.Marshal(simpleSwitchFaultInfo{
		EventType:          faultInfo.EventType,
		AssembledFaultCode: faultInfo.AssembledFaultCode,
		PeerPortDevice:     faultInfo.PeerPortDevice,
		PeerPortId:         faultInfo.PeerPortId,
		SwitchChipId:       faultInfo.SwitchChipId,
		SwitchPortId:       faultInfo.SwitchPortId,
		Severity:           faultInfo.Severity,
		Assertion:          faultInfo.Assertion,
		AlarmRaisedTime:    faultInfo.AlarmRaisedTime,
	})
	if err != nil {
		hwlog.RunLog.Warnf("failed to convert fault:%#v, err: %v", faultInfo, err)
		return "", err
	}
	return string(bytes), nil
}

// SetSwitchFaultCode set switch fault code
func SetSwitchFaultCode(newFaults []SwitchFaultEvent) {
	SwitchFaultLock.Lock()
	defer SwitchFaultLock.Unlock()
	currentSwitchFault = newFaults
}

// GetSwitchFaultCode get switch fault code
func GetSwitchFaultCode() []SwitchFaultEvent {
	SwitchFaultLock.Lock()
	defer SwitchFaultLock.Unlock()
	return getSwitchFaultCode()
}

// getSwitchFaultCode get switch fault code without lock, the caller must hold SwitchFaultLock
func getSwitchFaultCode() []SwitchFaultEvent {
	return currentSwitchFault
}

// UpdateSwitchFaultCode update switch fault code atomically, updateFunc takes the current faults
// as input and its return value will be set as the new faults
func UpdateSwitchFaultCode(updateFunc func(faults []SwitchFaultEvent) []SwitchFaultEvent) {
	if updateFunc == nil {
		return
	}
	SwitchFaultLock.Lock()
	defer SwitchFaultLock.Unlock()
	currentSwitchFault = updateFunc(currentSwitchFault)
}

// GetDeviceListID get device id by input device name
func GetDeviceListID(devices []string, ascendRuntimeOptions string) (map[int]int, []int, error) {
	if len(devices) > MaxDevicesNum {
		return nil, nil, fmt.Errorf("device num excceed max num, when get device list id")
	}
	var ascendVisibleDevices []int
	phyDevMapVirtualDev := make(map[int]int, MaxDevicesNum)
	for _, id := range devices {
		deviceID, virID, err := GetDeviceID(id, ascendRuntimeOptions)
		if err != nil {
			hwlog.RunLog.Errorf("get device ID err: %v", err)
			return nil, nil, err
		}
		if ascendRuntimeOptions == VirtualDev {
			ascendVisibleDevices = append(ascendVisibleDevices, virID)
			phyDevMapVirtualDev[virID] = deviceID
			continue
		}
		ascendVisibleDevices = append(ascendVisibleDevices, deviceID)
	}
	return phyDevMapVirtualDev, ascendVisibleDevices, nil
}

// ShareDev open the share dev function
func ShareDev() bool {
	return ParamOption.ShareCount > 1 &&
		(ParamOption.RealCardType == api.Ascend310B || ParamOption.RealCardType == api.Ascend310P)
}

// IsVirtualDev used to judge whether a physical device or a virtual device
func IsVirtualDev(devType string) bool {
	return GetPattern()["vir910"].MatchString(devType) || GetPattern()["vir310p"].MatchString(devType)
}

// ToString convert input data to string
func ToString(devices sets.String, sepType string) string {
	return strings.Join(devices.List(), sepType)
}

// ConvertDevListToSets convert devices to Sets
func ConvertDevListToSets(devices, sepType string) sets.String {
	if devices == "" {
		return sets.String{}
	}
	deviceInfo := strings.Split(devices, sepType)
	if len(deviceInfo) > MaxDevicesNum {
		hwlog.RunLog.Error("The number of device exceeds the upper limit")
		return sets.String{}
	}
	if sepType == DotSepDev {
		return labelToSets(deviceInfo)
	}
	return deviceInfoToSets(deviceInfo)
}

// for label, check device format, must 0.1.2 and more
func labelToSets(deviceInfo []string) sets.String {
	deviceSets := sets.String{}
	for _, device := range deviceInfo {
		if _, isValidNum := IsValidNumber(device); isValidNum {
			deviceSets.Insert(device)
		}
	}
	return deviceSets
}

// for device info, check device format, must Ascend910-0,Ascend910-1 and more
func deviceInfoToSets(deviceInfo []string) sets.String {
	// pattern no need to defined as global variable, only used here
	key := api.Ascend910Lowercase
	if api.IsNPUResourceDeviceType(ParamOption.RealCardType) {
		key = api.NPULowerCase
	}
	deviceSets := sets.String{}
	for _, device := range deviceInfo {
		if match := GetPattern()[key].MatchString(device); !match {
			hwlog.RunLog.Warnf("device %s is illegal", device)
			continue
		}
		deviceSets.Insert(device)
	}
	return deviceSets
}

// IsValidNumber input checkVal is a valid number
func IsValidNumber(checkVal string) (int64, bool) {
	if strings.Contains(checkVal, UnderLine) {
		hwlog.RunLog.Warnf("device id %s invalid", checkVal)
		return -1, false
	}
	conversionRes, err := strconv.ParseInt(checkVal, BaseDec, BitSize)
	if err != nil {
		hwlog.RunLog.Warnf("current device id invalid, err: %v", err)
		return -1, false
	}
	return conversionRes, true
}

// GetAICore get ai core num by template name
func GetAICore(templateName string) (int, error) {
	infos := strings.Split(templateName, UnderLine)
	aiCoreStr := strings.Replace(infos[0], "vir", "", 1)
	return strconv.Atoi(aiCoreStr)
}

// FakeAiCoreDevice fake ai core devices
func FakeAiCoreDevice(dev DavinCiDev, aiCoreDevices *[]*NpuDevice) {
	if aiCoreDevices == nil {
		return
	}
	aiCoreDevCount := len(*aiCoreDevices)
	for core := int32(0); core < ParamOption.AiCoreCount; core++ {
		*aiCoreDevices = append(*aiCoreDevices, &NpuDevice{
			DevType:       AiCoreResourceName,
			DeviceName:    fmt.Sprintf("%s-%d", AiCoreResourceName, aiCoreDevCount),
			Health:        v1beta1.Healthy,
			NetworkHealth: v1beta1.Healthy,
			PhyID:         dev.PhyID,
			LogicID:       dev.LogicID,
		})
		aiCoreDevCount++
	}
}

// GetTemplateName2DeviceTypeMap get virtual device type by template
func GetTemplateName2DeviceTypeMap() map[string]string {
	return common.GetTemplateName2DeviceTypeMap()
}

// GetVNPUSegmentInfo get vpu segment info
func GetVNPUSegmentInfo(deviceInfos []string) (int32, string, error) {
	if len(deviceInfos) != AnnotationVNPUInfoSplitLen {
		return 0, "", fmt.Errorf("deviceInfos length should be %d, but %d",
			AnnotationVNPUInfoSplitLen, len(deviceInfos))
	}
	phyID, err := strconv.Atoi(deviceInfos[0])
	if err != nil {
		return 0, "", fmt.Errorf("phy id info is invalid %s", deviceInfos[0])
	}
	if phyID > MaxDevicesNum {
		return 0, "", fmt.Errorf("phy id is too big %d", phyID)
	}
	return int32(phyID), deviceInfos[1], nil
}

// CheckCardUsageMode check card usage mode
func CheckCardUsageMode(use310PMixedInsert bool, productTypes []string) error {
	if !use310PMixedInsert {
		return nil
	}
	if len(productTypes) == 0 {
		return fmt.Errorf("do not get product type,only supports ascend310P-V, ascend310P-VPro, " +
			"ascend310P-IPro card mixed insert mode")
	}
	DeviceTypeMap := Get310PProductType()
	for _, productType := range productTypes {
		if _, ok := DeviceTypeMap[productType]; !ok {
			return fmt.Errorf("only supports ascend310P-V, ascend310P-VPro, ascend310P-IPro " +
				"card mixed insert mode")
		}
	}
	return nil
}

// DeepEqualSwitchFaultInfo compare two  SwitchFaultInfo
func DeepEqualSwitchFaultInfo(this, other SwitchFaultInfo) bool {
	if len(this.FaultCode) != len(other.FaultCode) {
		return false
	}
	for _, code := range this.FaultCode {
		if !StringTool.Contains(other.FaultCode, code) {
			return false
		}
	}
	if this.FaultLevel != other.FaultLevel {
		return false
	}
	if this.NodeStatus != other.NodeStatus {
		return false
	}
	return true
}

func convertToSwitchLevelStr(level int) string {
	faultLevelStr := ""
	switch level {
	case NotHandleFaultLevel:
		faultLevelStr = NotHandleFaultLevelStr
	case SubHealthFaultLevel:
		faultLevelStr = SubHealthFaultLevelStr
	case RestartRequestFaultLevel:
		faultLevelStr = RestartRequestFaultLevelStr
	case PreSeparateFaultLevel:
		faultLevelStr = PreSeparateFaultLevelStr
	case SeparateFaultLevel:
		faultLevelStr = SeparateFaultLevelStr
	default:
		faultLevelStr = NotHandleFaultLevelStr
	}
	return faultLevelStr
}

// GetAscend910Key Dynamically obtain the device CM key
func GetAscend910Key(attr string) string {
	if api.IsNPUResourceDeviceType(ParamOption.RealCardType) {
		return api.HuaweiNPU + attr
	}
	return api.HuaweiAscend910 + attr
}
