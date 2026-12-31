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

// Package device a series of device function
package device

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"
	slicesutil "k8s.io/utils/strings/slices"

	"Ascend-device-plugin/pkg/common"
	"Ascend-device-plugin/pkg/device/deviceswitch"
	"Ascend-device-plugin/pkg/device/hangdetection"
	"Ascend-device-plugin/pkg/kubeclient"
	"Ascend-device-plugin/pkg/next/devicefactory/customname"
	"ascend-common/api"
	"ascend-common/api/label"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	npuCommon "ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
)

// networkPlaneStatus indicates the link status and down ports count of a network plane
// (parameter plane or hyper plane)
type networkPlaneStatus struct {
	status       string
	downPortsNum int
}

// isFirstFlushFault for device fault init
var (
	isFirstFlushFault      = true
	subscribeToPollingTime = common.DefaultSubscribeToPollingTime * time.Minute.Milliseconds()
	faultMode              = make(map[int32]string, common.GeneralMapSize)
	lastCheckNodeLabel     int64
	useIpv4                = true
	re                     = regexp.MustCompile(`"fault_time":\d+,`)
	allFaultInfo           = make(chan npuCommon.DevFaultInfo, common.WriteEventChanLenLimit)
	faultEventLimiter      = rate.NewLimiter(
		rate.Every(time.Minute/common.WriteEventRateLimit), common.WriteEventRateLimit)

	// The parameter-plane / hyper-plane status maps below (parameterPlaneRecoverProbeBackoff, parameterPlaneDownQueryBackoff,
	// parameterPlaneLimiterMap, parameterPlaneStatusCache) are only accessed serially on the single
	// mendSubscribeFaultEvents call path, so no lock is required. Do not access them concurrently; add a lock or
	// switch to sync.Map if that call path ever becomes concurrent.
	// parameterPlaneRecoverProbeBackoff tracks the outer short-recovery probe backoff per device
	parameterPlaneRecoverProbeBackoff = make(map[int32]*recoverBackoff, common.GeneralMapSize)
	// parameterPlaneDownQueryBackoff tracks the inner known-down query throttle backoff per device
	parameterPlaneDownQueryBackoff = make(map[int32]*recoverBackoff, common.GeneralMapSize)
	// parameterPlaneLimiterMap records the rate limiter for each device to check parameter plane fault codes
	parameterPlaneLimiterMap   = make(map[int32]*rate.Limiter, common.GeneralMapSize)
	parameterPlaneStatusCache  = make(map[int32]networkPlaneStatus, common.GeneralMapSize)
	hyperPlaneLimiterMap       = make(map[int32]*rate.Limiter, common.GeneralMapSize)
	hyperPlaneStatusCache      = make(map[int32]networkPlaneStatus, common.GeneralMapSize)
	withUBOEDevicesMainBoardID = sets.NewInt(api.Atlas850MainBoardID, api.Atlas850MainBoardID2, api.Atlas850MainBoardID3)
)

const (
	ipAddrTypeV4       = 0
	ipAddrTypeV6       = 1
	ipv6LinkTypePrefix = "fe80"

	checkNodeLabelPolling     = 60 * 60
	defaultUpdateTimeInterval = 5
)

// AscendTools struct definition
type AscendTools struct {
	client       *kubeclient.ClientK8s
	dmgr         devmanager.DeviceInterface
	name         string
	unHealthyKey string
	devCount     int32
	healthDevice sets.String
	boardId      uint32
	superPodID   int32
	serverIndex  int32
	// rackID for A5
	rackID int32
	// superPodType for A5
	superPodType int32
	interconType int32
	// superPodSize for A5
	superPodSize int32
	// nodeInternalIP for A5
	nodeInternalIP string
	// record map[device_logic_id]inresetting to show
	cardInResetMap  map[int32]bool
	cardInResetLock sync.Mutex
	// record map[device_logic_id]failed times
	resetFailedTimesMap       map[int32]int
	resetFailedTimesLock      sync.Mutex
	lastUpdateTimeStamp       time.Time
	lastUpgradeFaultReason    common.UpgradeFaultReasonMap[common.LogicId]
	lastManuallySeparateNPU   string
	lastSwitchFaultInfo       common.SwitchFaultInfo
	lastUsedChipsByProcess    sets.String
	lastUsedChipsContainerMap map[string]sets.String
}

// DevManager interface for manager device
type DevManager interface {
	GetNPUs() (common.NpuAllInfo, error)
	DoWithVolcanoListAndWatch(map[string][]*common.NpuDevice, int)
	SetDmgr(devmanager.DeviceInterface)
	GetDmgr() devmanager.DeviceInterface
	GetChipAICore() int32
	GetName() string
	SetKubeClient(*kubeclient.ClientK8s)
	GetKubeClient() *kubeclient.ClientK8s
	UpdateHealth(map[string][]*common.NpuDevice, []*common.NpuDevice, string)
	GetChange(map[string][]*common.NpuDevice, map[string][]*common.NpuDevice) map[string]bool
	AddPodAnnotation(*common.PodDeviceInfo, string, string, []common.NpuDevice) error
	AppendVGroupInfo([]string)
	CheckDeviceTypeLabel() error
	CreateVirtualDevice(int32, string) (string, error)
	DestroyVirtualDevice(string) error
	GetChipAiCoreCount() (int32, error)
	SetSuperPodID(superPodID int32)
	GetSuperPodID() int32
	SetServerIndex(serverIndex int32)
	GetServerIndex() int32
	// SetSuperPodType for A5
	SetSuperPodType(int32)
	// GetSuperPodType for A5
	GetSuperPodType() int32
	SetInterconType(int32)
	GetInterconType() int32
	// SetSuperPodSize for A5
	SetSuperPodSize(int32)
	// GetSuperPodSize for A5
	GetSuperPodSize() int32
	// SetNodeInternalIPInK8s for A5
	SetNodeInternalIPInK8s(string)
	// GetNodeInternalIPInK8s for A5
	GetNodeInternalIPInK8s() string
	SetRackID(rackID int32)
	GetRackID() int32
	GetServerBoardId(devLogicID int32) (uint32, error)
	SetCardsInResetting(int32, bool)
	GetIfCardsInResetting(int32) bool
	GetResetFailedTimes(int32) int
	SetResetFailedTimes(int32, int)
	HandleDropCardFaultEvents(*common.NpuDevice)
	HandleHangCardFaultEvents([]*common.NpuDevice)
	HandleLostChipFaultEvents(*common.NpuDevice, []int32)
	HandleLostNetworkFaultEvents(*common.NpuDevice, []int32)
	HandleLostHyperPlaneFaultEvents(*common.NpuDevice, []int32)
	LogFaultModeChange(*common.NpuDevice, []int32, string)
	GetDeviceIP(deviceType string, phyID int) (string, error)
	WriteFaultToEvent(ctx context.Context)
	GetAssociatedLogicIDs(logicID, cardID, deviceID int32) ([]int32, error)
	LoadDeviceInfoCm(ctx context.Context)
	SyncCM(context.Context, map[string][]*common.NpuDevice)
}

// SetDmgr set devmanager
func (tool *AscendTools) SetDmgr(dmgr devmanager.DeviceInterface) {
	tool.dmgr = dmgr
}

// GetDmgr get devmanager
func (tool *AscendTools) GetDmgr() devmanager.DeviceInterface {
	return tool.dmgr
}

// SetKubeClient set ClientK8s
func (tool *AscendTools) SetKubeClient(client *kubeclient.ClientK8s) {
	tool.client = client
}

// GetKubeClient get ClientK8s
func (tool *AscendTools) GetKubeClient() *kubeclient.ClientK8s {
	return tool.client
}

// GetChipAICore get ai core
func (tool *AscendTools) GetChipAICore() int32 {
	return common.ParamOption.AiCoreCount
}

// GetName get chip name
func (tool *AscendTools) GetName() string {
	return tool.name
}

func (tool *AscendTools) convertLogicIDsToDeviceNames(logicIds []int32) string {
	deviceRunMode, err := common.GetDeviceRunMode()
	if err != nil {
		hwlog.RunLog.Warnf("failed to get device run mode, error: %v", err)
		return ""
	}
	deviceNamesSlice := make([]string, 0)
	for _, logicId := range logicIds {
		physicId, err := tool.GetDmgr().GetPhysicIDFromLogicID(logicId)
		if err != nil {
			hwlog.RunLog.Warnf("get physic id failed, err: %v", err)
			continue
		}
		deviceName := fmt.Sprintf("%s-%d", deviceRunMode, physicId)
		deviceNamesSlice = append(deviceNamesSlice, deviceName)
	}

	deviceNames := strings.Join(deviceNamesSlice, ",")

	return deviceNames
}

func (tool *AscendTools) handleManuallySeparateNPUFaultInfo() (string, []common.LogicId) {
	if manuallyFaultCache := common.QueryManuallyFaultNPULogicIDsByHandleStatus(common.
		ManuallySeparateNpuAll); len(manuallyFaultCache) == 0 {
		hwlog.RunLog.Debug("manually separate npu cache is empty, no need to handle manually separate npu " +
			"fault, the value of ManuallySeparateNPU field in device info configmap will be cleared")
		return "", make([]common.LogicId, 0)
	}
	logicIDsHandledFromCache := common.QueryManuallyFaultNPULogicIDsByHandleStatus(common.ManuallySeparateNpuHandled)
	deviceInfoName := tool.client.DeviceInfoName
	deviceInfo, err := tool.client.GetConfigMap(deviceInfoName, api.KubeNS)
	if err != nil {
		hwlog.RunLog.Errorf("get device info cm error: %v", err)
		return "", make([]common.LogicId, 0)
	}
	physicIDsFromDeviceInfo := tool.client.GetManuallySeparateNPUFromDeviceInfo(deviceInfo)
	removedManuallSeparate := make([]common.LogicId, 0)
	for _, logicId := range logicIDsHandledFromCache {
		physicId, err := tool.GetDmgr().GetPhysicIDFromLogicID(logicId)
		if err != nil {
			hwlog.RunLog.Warnf("get physic id failed, err: %v", err)
			common.DeleteManuallyFaultInfo(logicId)
			removedManuallSeparate = append(removedManuallSeparate, common.LogicId(logicId))
			continue
		}
		if !common.Contains[common.PhyId](physicIDsFromDeviceInfo, common.PhyId(physicId)) {
			hwlog.RunLog.Infof("card %d is not in ManuallySeparateNPU of device info configmap, "+
				"will be removed in cache", physicId)
			common.DeleteManuallyFaultInfo(logicId)
			removedManuallSeparate = append(removedManuallSeparate, common.LogicId(logicId))
		}
	}
	logicIDsAllFromCache := common.QueryManuallyFaultNPULogicIDsByHandleStatus(common.ManuallySeparateNpuAll)
	sort.Slice(logicIDsAllFromCache, func(i, j int) bool {
		return logicIDsAllFromCache[i] < logicIDsAllFromCache[j]
	})
	for _, physicId := range physicIDsFromDeviceInfo {
		logicId, err := tool.GetDmgr().GetLogicIDFromPhysicID(int32(physicId))
		if err != nil {
			hwlog.RunLog.Warnf("get logic id failed, err: %v", err)
			continue
		}
		if !common.Int32Tool.Contains(logicIDsAllFromCache, logicId) {
			hwlog.RunLog.Infof("cache does not contain card %d, card %d will be removed in ManuallySeparateNPU field "+
				"of device info configmap", physicId, physicId)
		}
	}
	common.SetManuallyFaultNPUHandled()
	manuallySeparateNPU := tool.convertLogicIDsToDeviceNames(logicIDsAllFromCache)
	return manuallySeparateNPU, removedManuallSeparate
}

// LoadDeviceInfoCm load device info cm into cache
func (tool *AscendTools) LoadDeviceInfoCm(ctx context.Context) {
	deviceInfoName := tool.client.DeviceInfoName
	deviceInfo, err := tool.client.GetConfigMap(deviceInfoName, api.KubeNS)
	if err != nil {
		hwlog.RunLog.Errorf("get device info cm error: %v", err)
		return
	}
	manuallySeparateNPUs := tool.client.GetManuallySeparateNPUFromDeviceInfo(deviceInfo)
	if err != nil {
		hwlog.RunLog.Errorf("get manuallySeparateNPUs from device info cm error: %v", err)
		return
	}
	// 1. load ManuallySeparateNPU
	for _, physicId := range manuallySeparateNPUs {
		logicId, err := tool.GetDmgr().GetLogicIDFromPhysicID(int32(physicId))
		if err != nil {
			hwlog.RunLog.Warnf("get logic id failed, err: %v", err)
			continue
		}
		common.SaveManuallyFaultInfo(logicId)
	}
	reasonCm, err := tool.client.GetUpgradeFaultReasonFromDeviceInfo(deviceInfo)
	if err != nil {
		hwlog.RunLog.Warnf("get reason err: %v", err)
		reasonCm = make(common.UpgradeFaultReasonMap[common.PhyId])
	}
	// 2. load upgrade fault reason
	autoFillPhyIds := reasonCm.FixManuallySeparateReason(manuallySeparateNPUs)

	// 3. convert cm to cache
	cache, err := reasonCm.ConvertCmToCache(tool.GetDmgr().GetLogicIDFromPhysicID)
	if err != nil {
		hwlog.RunLog.Errorf("convert cm to cache err: %v", err)
		return
	}
	// 4. save reason cache
	common.SaveUpgradeFaultCache(cache)
	// 5. FaultAutoFill should release in one day
	timeout := common.GetAutofillReasonReleaseTime()
	if len(autoFillPhyIds) > 0 && timeout != common.MaxReleaseTimeWindow {
		tool.asyncReleaseAutoFill(ctx, autoFillPhyIds, timeout)
	}
}

func (tool *AscendTools) asyncReleaseAutoFill(ctx context.Context, autoFillPhyIds []common.PhyId, timeout int64) {
	autoFillLogicIds := make([]common.LogicId, 0, len(autoFillPhyIds))
	for _, phyId := range autoFillPhyIds {
		logicId, err := tool.GetDmgr().GetLogicIDFromPhysicID(int32(phyId))
		if err != nil {
			hwlog.RunLog.Errorf("convert phy id %v to logic id err: %v", phyId, err)
			continue
		}
		autoFillLogicIds = append(autoFillLogicIds, common.LogicId(logicId))
	}
	hwlog.RunLog.Infof("logicIds %v will release auto fill fault after %d seconds", autoFillLogicIds, timeout)
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(timeout) * time.Second):
			hwlog.RunLog.Infof("logicIds %v release auto fill fault", autoFillLogicIds)
			for _, id := range autoFillLogicIds {
				common.RemoveTimeoutReasonCache(id, common.CodeMatcher(common.AutofillFaultCode))
			}
		}
	}()
}

// UpdateNodeDeviceInfo update device info
func (tool *AscendTools) UpdateNodeDeviceInfo(devStatusSet common.DevStatusSet,
	updateDeviceInfoFunc func(map[string]string, map[string]string, common.DevStatusSet) error) error {
	tool.checkAndInitNodeDeviceInfo()
	waitErr := wait.PollImmediate(common.Interval*time.Second, common.Timeout*time.Second, func() (bool, error) {
		if timeDiff := time.Since(tool.lastUpdateTimeStamp); timeDiff < common.MinCMReportInterval*time.Second {
			hwlog.RunLog.Debugf("cm report rate limited, last update %v ago, min interval %v",
				timeDiff, common.MinCMReportInterval*time.Second)
			return false, nil
		}

		nodeDeviceInfo := tool.GetKubeClient().GetDeviceInfoCMCache()
		deviceList := nodeDeviceInfo.DeviceInfo.DeviceList
		newDeviceList := common.MapDeepCopy(deviceList)
		if err := updateDeviceInfoFunc(deviceList, newDeviceList, devStatusSet); err != nil {
			hwlog.RunLog.Errorf("update device info failed, err: %v", err)
			return false, nil
		}
		tool.delVirDevInfo(newDeviceList)
		manuallySeparateNPU, removedManuallySeparateNPU := tool.handleManuallySeparateNPUFaultInfo()
		common.RemoveManuallySeparateReasonCache(removedManuallySeparateNPU)

		// if subscribe failed, will use get interface
		if common.SwitchSubscribeFailed && common.ParamOption.EnableSwitchFault {
			newFaults, err := deviceswitch.GetSwitchFaults()
			if err != nil {
				// keep the last known good switch fault state to avoid false fault recovery
				hwlog.RunLog.Errorf("failed to query all fault codes of switch, err: %v", err)
			} else {
				common.SetSwitchFaultCode(newFaults)
			}
		}
		switchFaultInfo := common.GetSwitchFaultInfo()
		if common.GetSyncMapLen(common.Ascend910ResetGoroutine) != 0 {
			common.UpdateSwitchFaultInfoAndFaultLevel(&switchFaultInfo)
		}
		reasonCache := common.CopyUpgradeFaultCache()

		dataSame := compareDeviceList(deviceList, newDeviceList) &&
			common.DeepEqualSwitchFaultInfo(switchFaultInfo, tool.lastSwitchFaultInfo) &&
			manuallySeparateNPU == tool.lastManuallySeparateNPU &&
			reasonCache.Equals(tool.lastUpgradeFaultReason)

		if dataSame && time.Since(tool.lastUpdateTimeStamp) < defaultUpdateTimeInterval*time.Minute {
			hwlog.RunLog.Debug("device info is not changed and timeDiff less than 5 minutes, no need to update")
			return true, nil
		}

		return tool.writeDeviceInfoCm(manuallySeparateNPU, newDeviceList, reasonCache, switchFaultInfo)
	})
	return waitErr
}

func (tool *AscendTools) writeDeviceInfoCm(manuallySeparateNPU string, newDeviceList map[string]string,
	reasonCache common.UpgradeFaultReasonMap[common.LogicId], switchFaultInfo common.SwitchFaultInfo) (bool, error) {

	reasonCm, err := reasonCache.ConvertCacheToCm(tool.GetDmgr().GetPhysicIDFromLogicID)
	if err != nil {
		hwlog.RunLog.Infof("UpdateNodeDeviceInfo ConvertCacheToCm err:%v", err)
		reasonCm = make(common.UpgradeFaultReasonMap[common.PhyId])
	}
	reasonCmStr := reasonCm.CmToString(tool.GetName())
	newDeviceList, manuallySeparateNPU, reasonCmStr = customname.ReplaceDeviceInfoPublicName(tool.name,
		newDeviceList, manuallySeparateNPU, reasonCmStr)
	if manuallySeparateNPU != "" {
		hwlog.RunLog.Infof("configmap/ManuallySeparateNPU:[%v] are unhealthy", manuallySeparateNPU)
	}
	nodeDeviceData := tool.getNodeDeviceInfoCache(newDeviceList)
	if err = tool.client.WriteDeviceInfoDataIntoCMCache(nodeDeviceData, manuallySeparateNPU,
		switchFaultInfo, reasonCmStr); err != nil {
		hwlog.RunLog.Errorf("write device info failed: %v", err)
		err = fmt.Errorf("write device info failed: %v", err)
		return false, err
	}
	tool.updateLastInfo(manuallySeparateNPU, switchFaultInfo, reasonCache)
	hwlog.RunLog.Infof("write deviceInfo into configMap cache success, time is %s",
		tool.lastUpdateTimeStamp.Format(time.RFC3339))
	removedReasonEvent := common.GetAndCleanRemovedReasonEvent()
	if len(removedReasonEvent) > 0 {
		tool.WriteUpgradeReasonRemoveEvent(removedReasonEvent)
	}
	return true, nil
}

func (tool *AscendTools) getNodeDeviceInfoCache(newDeviceList map[string]string) *common.NodeDeviceInfoCache {
	nodeDeviceData := &common.NodeDeviceInfoCache{
		DeviceInfo: common.NodeDeviceInfo{
			DeviceList: newDeviceList,
			UpdateTime: time.Now().Unix(),
		},
		SuperPodID:  tool.GetSuperPodID(),
		ServerIndex: tool.GetServerIndex(),
	}
	if api.IsNPUResourceDeviceType(common.ParamOption.RealCardType) {
		if common.IsPodSuperPodType(tool.GetSuperPodType()) {
			rackID := tool.GetRackID()
			nodeDeviceData.RackID = &rackID
		}
	}
	return nodeDeviceData
}

func (tool *AscendTools) updateLastInfo(manuallySeparateNPU string, switchFaultInfo common.SwitchFaultInfo,
	reasonCache common.UpgradeFaultReasonMap[common.LogicId]) {
	tool.lastUpdateTimeStamp = time.Now()
	tool.lastManuallySeparateNPU = manuallySeparateNPU
	tool.lastSwitchFaultInfo = switchFaultInfo
	tool.lastUpgradeFaultReason = reasonCache
}

func (tool *AscendTools) checkAndInitNodeDeviceInfo() {
	nodeDeviceInfo := tool.GetKubeClient().GetDeviceInfoCMCache()
	if nodeDeviceInfo == nil {
		var nodeDeviceData = common.NodeDeviceInfoCache{
			DeviceInfo: common.NodeDeviceInfo{
				DeviceList: make(map[string]string, 1),
				UpdateTime: time.Now().Unix(),
			},
			SuperPodID:  common.DefaultSuperPodID,
			ServerIndex: common.DefaultServerIndex,
		}
		nodeDeviceData.CheckCode = common.MakeDataHash(nodeDeviceData.DeviceInfo)
		tool.GetKubeClient().SetNodeDeviceInfoCache(&nodeDeviceData)
		hwlog.RunLog.Debug("node device info cache is empty, will create a new one")
	}
}

// compareDeviceList compare deviceList and newDeviceList are exactly the same without fault_time
func compareDeviceList(deviceList, newDeviceList map[string]string) bool {
	if deviceList == nil && newDeviceList == nil {
		return true
	}
	if deviceList == nil || newDeviceList == nil {
		return false
	}
	if len(deviceList) != len(newDeviceList) {
		return false
	}
	for key, value := range deviceList {
		val, exists := newDeviceList[key]
		if !exists {
			return false
		}
		str1 := re.ReplaceAllString(value, "")
		str2 := re.ReplaceAllString(val, "")
		if str1 != str2 {
			return false
		}
	}
	return true
}

func (tool *AscendTools) delVirDevInfo(newDeviceList map[string]string) {
	for annotationTag := range common.GetAllDeviceInfoTypeList() {
		if _, ok := newDeviceList[annotationTag]; !ok {
			continue
		}
		if common.IsVirtualDev(annotationTag) {
			delete(newDeviceList, annotationTag)
		}
	}
}

func (tool *AscendTools) assembleNpuDeviceStruct(deviType, deviceName string,
	davinCiDev common.DavinCiDev) common.NpuDevice {
	return common.NpuDevice{
		DevType:       deviType,
		DeviceName:    deviceName,
		Health:        v1beta1.Healthy,
		NetworkHealth: v1beta1.Healthy,
		LogicID:       davinCiDev.LogicID,
		PhyID:         davinCiDev.PhyID,
		CardID:        davinCiDev.CardID,
		IP:            davinCiDev.IP,
		DeviceID:      davinCiDev.DeviceID,
	}
}

func (tool *AscendTools) assemblePhyDevices(davinCiDev common.DavinCiDev, devices *[]common.NpuDevice,
	deviceTypes *[]string) {
	deviceName := fmt.Sprintf("%s-%d", tool.name, davinCiDev.PhyID)
	device := tool.assembleNpuDeviceStruct(tool.name, deviceName, davinCiDev)
	*deviceTypes = append(*deviceTypes, tool.name)
	*devices = append(*devices, device)
}

func (tool *AscendTools) assembleVirtualDevices(davinCiDev common.DavinCiDev, vDevInfos npuCommon.VirtualDevInfo,
	devices *[]common.NpuDevice, vDeviceTypes *[]string) {
	for _, subVDevInfo := range vDevInfos.VDevInfo {
		vDeviType, deviceName, err := tool.assembleSpecVirtualDevice(davinCiDev.PhyID, subVDevInfo)
		if err != nil {
			hwlog.RunLog.Error(err)
			continue
		}
		device := tool.assembleNpuDeviceStruct(vDeviType, deviceName, davinCiDev)
		*devices = append(*devices, device)
		*vDeviceTypes = append(*vDeviceTypes, vDeviType)
	}
}

func (tool *AscendTools) assembleSpecVirtualDevice(phyID int32, vDevInfo npuCommon.CgoVDevQueryStru) (string,
	string, error) {
	coreNum := int32(vDevInfo.QueryInfo.Computing.Aic)
	if coreNum <= 0 {
		return "", "", fmt.Errorf("invalid vdev info, ai core is 0")
	}
	vDeviType, exist := common.GetTemplateName2DeviceTypeMap()[vDevInfo.QueryInfo.Name]
	if !exist {
		return "", "", fmt.Errorf("check templatename failed, templatename is %s", vDevInfo.QueryInfo.Name)
	}
	vDeviType = fmt.Sprintf("%s-%s", tool.name, vDeviType)
	devID := fmt.Sprintf("%s-%d-%d", vDeviType, vDevInfo.VDevID, phyID)
	return vDeviType, devID, nil
}

func (tool *AscendTools) assemble310PMixedPhyDevices(davinCiDev common.DavinCiDev, devices *[]common.NpuDevice,
	deviceTypes *[]string) error {
	productType, err := tool.dmgr.GetProductType(davinCiDev.LogicID)
	if err != nil {
		return fmt.Errorf("get product type failed:logicID[%v]", davinCiDev.LogicID)
	}
	ProductTypeMap := common.Get310PProductType()
	if _, ok := ProductTypeMap[productType]; !ok {
		return fmt.Errorf("%v not found", productType)
	}
	deviceName := fmt.Sprintf("%s-%d", ProductTypeMap[productType], davinCiDev.PhyID)
	device := tool.assembleNpuDeviceStruct(ProductTypeMap[productType], deviceName, davinCiDev)
	*deviceTypes = append(*deviceTypes, ProductTypeMap[productType])
	*devices = append(*devices, device)
	return nil
}

func (tool *AscendTools) removeDuplicate(allDeviceTypes *[]string) []string {
	deviceTypesMap := make(map[string]string, len(*allDeviceTypes))
	var rmDupDeviceTypes []string
	for _, deviType := range *allDeviceTypes {
		deviceTypesMap[deviType] = deviType
	}
	for _, deviType := range deviceTypesMap {
		rmDupDeviceTypes = append(rmDupDeviceTypes, deviType)
	}
	return rmDupDeviceTypes
}

func (tool *AscendTools) getRealUsedDevices() sets.String {
	podList := tool.client.GetActivePodListCache()
	usedDevice := sets.String{}
	for _, pod := range podList {
		realDevice, exist := pod.Annotations[api.PodAnnotationAscendReal]
		if !exist {
			continue
		}
		usedDevice.Insert(strings.Split(realDevice, common.CommaSepDev)...)
	}
	return usedDevice
}

// filterSoftShareDevices  filter soft share devices that still have available resources
func (tool *AscendTools) filterSoftShareDevices(
	kltUsedDevices sets.String,
	classifyDev []*common.NpuDevice,
	npuChipMemory int,
) sets.String {
	if !common.IsSupportSoftShareDevice() {
		return kltUsedDevices
	}
	if npuChipMemory == 0 {
		hwlog.RunLog.Error("support soft share device, but npuChipMemory is 0")
		return kltUsedDevices
	}
	availableDevices := sets.NewString()
	for _, device := range classifyDev {
		if device.UsedAicoreQuota < api.SoftShareDeviceMaxAICoreQuota &&
			device.UsedHbmQuota < npuChipMemory {
			availableDevices.Insert(device.DeviceName)
		}
	}
	return kltUsedDevices.Difference(availableDevices)
}

func (tool *AscendTools) getDevStatesDevSet(classifyDevs map[string][]*common.NpuDevice,
	chipMemory int) common.DevStatusSet {
	totalFreeDevices := make(map[string]sets.String, len(classifyDevs))
	totalUHDevices, totalNetUHDevices, podUsedDev, totalRCDevices :=
		sets.String{}, sets.String{}, sets.String{}, sets.String{}
	totalDeviceFaults := make([]common.DeviceFault, 0, common.GeneralMapSize)
	allDevices := sets.String{}
	if !common.ParamOption.PresetVDevice {
		podUsedDev = tool.getRealUsedDevices()
	}
	for devType, classifyDev := range classifyDevs {
		partDevStatusSet := tool.groupDevsByStatus(classifyDev, tool.name)
		allDevices = allDevices.Union(partDevStatusSet.AllDevices)
		kltUsedDevices := tool.getUsedDevices(classifyDev)
		kltUsedDevices = tool.filterSoftShareDevices(kltUsedDevices, classifyDev, chipMemory)
		freeDevs := partDevStatusSet.HealthDevices.Difference(kltUsedDevices)
		if !common.ParamOption.PresetVDevice {
			freeDevs = freeDevs.Difference(podUsedDev)
		}
		totalFreeDevices[devType] = freeDevs
		totalUHDevices = totalUHDevices.Union(partDevStatusSet.UnHealthyDevice)
		totalNetUHDevices = totalNetUHDevices.Union(partDevStatusSet.NetUnHealthyDevice)
		totalRCDevices = totalRCDevices.Union(partDevStatusSet.RecoveringDevices)
		totalDeviceFaults = append(totalDeviceFaults, partDevStatusSet.DeviceFault...)
	}
	devStatusSet := common.DevStatusSet{
		FreeHealthyDevice:  totalFreeDevices,
		UnHealthyDevice:    totalUHDevices,
		NetUnHealthyDevice: totalNetUHDevices,
		RecoveringDevices:  totalRCDevices,
		DeviceFault:        totalDeviceFaults,
		AllDevices:         allDevices,
	}
	hwlog.RunLog.Debugf("get device status devStatusSet=%#v", devStatusSet)
	return devStatusSet
}

func (tool *AscendTools) getUsedDevices(subClassDevices []*common.NpuDevice) sets.String {
	usedDevices := make([]string, 0, len(subClassDevices))
	for _, device := range subClassDevices {
		if device.PodUsed {
			usedDevices = append(usedDevices, device.DeviceName)
		}
	}
	return sets.NewString(usedDevices...)
}

func (tool *AscendTools) groupDevsByStatus(subClassDevices []*common.NpuDevice, runMode string) common.DevStatusSet {
	healthDevice, totalUHDevices, totalNetworkUHDevices, totalRCDevices :=
		sets.String{}, sets.String{}, sets.String{}, sets.String{}
	devicesFaults := make([]common.DeviceFault, 0, common.GeneralMapSize)
	allDevices := sets.NewString()
	for _, device := range subClassDevices {
		allDevices.Insert(device.DeviceName)
		deviceFaults := tool.getDeviceFaults(device)
		devicesFaults = append(devicesFaults, deviceFaults...)
		if device.NetworkHealth == v1beta1.Unhealthy {
			totalNetworkUHDevices.Insert(device.DeviceName)
		}
		if device.Status == common.NPUResettingStatus {
			totalRCDevices.Insert(device.DeviceName)
		}
		if device.Health == v1beta1.Healthy {
			healthDevice.Insert(device.DeviceName)
			continue
		}
		if !common.IsVirtualDev(device.DeviceName) {
			totalUHDevices.Insert(device.DeviceName)
			continue
		}
		if dev := fmt.Sprintf("%s-%d", runMode, device.PhyID); !totalUHDevices.Has(dev) {
			totalUHDevices.Insert(dev)
		}
	}
	hwlog.RunLog.Debugf("healthy device %#v", healthDevice)
	hwlog.RunLog.Debugf("total unhealthy devices %#v", totalUHDevices)
	hwlog.RunLog.Debugf("total network unhealthy devices %#v", totalNetworkUHDevices)
	hwlog.RunLog.Debugf("total recovering devices %#v", totalRCDevices)
	hwlog.RunLog.Debugf("device fault list is %#v", devicesFaults)
	return common.DevStatusSet{
		HealthDevices:      healthDevice,
		UnHealthyDevice:    totalUHDevices,
		NetUnHealthyDevice: totalNetworkUHDevices,
		RecoveringDevices:  totalRCDevices,
		DeviceFault:        devicesFaults,
		AllDevices:         allDevices,
	}
}

func (tool *AscendTools) getFaultTimeAndLevelMap(
	device *common.NpuDevice, allFaults map[int64]common.FaultTimeAndLevel,
	isNetworkFault bool) map[string]common.FaultTimeAndLevel {
	result := make(map[string]common.FaultTimeAndLevel)
	var events []int64
	var getFaultLevelFunc func(events []int64, logicId int32) string
	if isNetworkFault {
		events = device.NetworkFaultCodes
		getFaultLevelFunc = common.GetNetworkFaultType
	} else {
		events = device.FaultCodes
		getFaultLevelFunc = common.GetFaultType
	}
	for _, eventId := range events {
		faultLevel := getFaultLevelFunc([]int64{eventId}, device.LogicID)
		faultTime, found := device.FaultTimeMap[eventId]
		if !found {
			hwlog.RunLog.Warnf("fault time map is inconsistency with faults, map: %s, codes: %s",
				common.ObjToString(device.FaultTimeMap), common.ObjToString(events))
		}
		faultTimeAndLevel := common.FaultTimeAndLevel{
			FaultTime:  faultTime,
			FaultLevel: faultLevel,
		}
		hexFaultCode := strings.ToUpper(common.FormatFaultCodeHex(eventId))
		result[hexFaultCode] = faultTimeAndLevel
	}
	for eventId, timeAndLevel := range allFaults {
		hexFaultCode := strings.ToUpper(common.FormatFaultCodeHex(eventId))
		result[hexFaultCode] = timeAndLevel
	}
	return result
}

func (tool *AscendTools) combineFaultTimeMaps(timeoutFaultLevelAndTime,
	frequencyFaultLevelAndTime map[int64]common.FaultTimeAndLevel) map[int64]common.FaultTimeAndLevel {
	combineMap := make(map[int64]common.FaultTimeAndLevel)
	for key, value := range timeoutFaultLevelAndTime {
		combineMap[key] = value
	}
	for key, value := range frequencyFaultLevelAndTime {
		combineMap[key] = value
	}
	return combineMap
}

// getDeviceFaults get device fault list
func (tool *AscendTools) getDeviceFaults(device *common.NpuDevice) []common.DeviceFault {
	deviceFaults := make([]common.DeviceFault, 0, common.MapSizeTwo)
	if len(device.NetworkFaultCodes) != 0 || device.NetworkHealth == v1beta1.Unhealthy {
		deviceFaults = tool.getDeviceFaultsWithMode(device, device.NetworkFaultCodes, deviceFaults,
			common.NetworkFaultMode, common.CardNetworkUnhealthy)
	}
	if len(device.FaultCodes) != 0 || device.Health == v1beta1.Unhealthy {
		deviceFaults = tool.getDeviceFaultsWithMode(device, device.FaultCodes, deviceFaults,
			common.ChipFaultMode, common.CardUnhealthy)
	}
	return deviceFaults
}

func (tool *AscendTools) getDeviceFaultsWithMode(device *common.NpuDevice, faultCodes []int64,
	deviceFaults []common.DeviceFault, mode string, unhealthyType string) []common.DeviceFault {
	upgradeFaultLevelAndTime := common.GetUpgradeFaultLevelAndTime(device.LogicID, mode)
	allFaultCodes := append(faultCodes, common.Keys(upgradeFaultLevelAndTime)...)
	newCode := tool.removeDuplicateErr(allFaultCodes)
	var faultType = ""
	var isNetworkFault bool
	if mode == common.NetworkFaultMode {
		faultType = common.GetNetworkFaultType(newCode, device.LogicID)
		isNetworkFault = true
	}
	if mode == common.ChipFaultMode {
		faultType = common.GetFaultType(newCode, device.LogicID)
		isNetworkFault = false
	}
	deviceFaults = append(deviceFaults, common.DeviceFault{
		FaultType:            unhealthyType,
		NPUName:              device.DeviceName,
		LargeModelFaultLevel: faultType,
		FaultLevel:           faultType,
		FaultHandling:        faultType,
		FaultCode:            strings.ToUpper(common.Int64Tool.ToHexString(newCode)),
		FaultTimeAndLevelMap: tool.getFaultTimeAndLevelMap(device, upgradeFaultLevelAndTime, isNetworkFault),
	})
	return deviceFaults
}

func (tool *AscendTools) removeDuplicateErr(faultCodes []int64) []int64 {
	isExist := make(map[int64]bool, common.GeneralMapSize)
	newCode := make([]int64, 0)
	for _, code := range faultCodes {
		if _, exist := isExist[code]; !exist {
			newCode = append(newCode, code)
			isExist[code] = true
		}
	}
	return newCode
}

func (tool *AscendTools) getDavinCiDev(logicID int32) (common.DavinCiDev, error) {
	phyID, err := tool.dmgr.GetPhysicIDFromLogicID(logicID)
	if err != nil {
		return common.DavinCiDev{}, err
	}
	cardID, deviceID, err := tool.dmgr.GetCardIDDeviceID(logicID)
	if err != nil && !api.IsNPUResourceDeviceType(tool.dmgr.GetDevType()) {
		return common.DavinCiDev{}, err
	}
	ip, err := tool.GetDeviceIP("", int(phyID))
	if err != nil {
		hwlog.RunLog.Warnf("get device ip failed, err: %v", err)
		ip = ""
	}
	return common.DavinCiDev{
		LogicID:  logicID,
		PhyID:    phyID,
		CardID:   cardID,
		IP:       ip,
		DeviceID: deviceID,
	}, nil
}

func (tool *AscendTools) getVirtualDevice(logicID int32) (npuCommon.VirtualDevInfo, error) {
	virtualDevInfos, err := tool.dmgr.GetVirtualDeviceInfo(logicID)
	if err != nil {
		return npuCommon.VirtualDevInfo{}, fmt.Errorf("query virtual device info failure: %s", err)
	}
	return virtualDevInfos, nil
}

// GetDeviceIP get device ip
func (tool *AscendTools) GetDeviceIP(deviceType string, phyID int) (string, error) {
	if api.IsNPUResourceDeviceType(tool.dmgr.GetDevType()) {
		return "", nil
	}
	if common.IsVirtualDev(deviceType) {
		return api.DeviceIPDefaultCodeStr, nil
	}
	logicID, err := tool.dmgr.GetLogicIDFromPhysicID(int32(phyID))
	if err != nil {
		return "", fmt.Errorf("transfor phyID %d to logicID failed, err: %v", phyID, err)
	}
	chip, err := tool.dmgr.GetChipInfo(logicID)
	if err != nil {
		return "", fmt.Errorf("get logicID %d chip info failed, err: %v", logicID, err)
	}
	if strings.Contains(chip.Name, common.VirMark) {
		return api.DeviceIPDefaultCodeStr, nil
	}
	return tool.getDcmiDeviceIP(logicID)
}

func (tool *AscendTools) getDcmiDeviceIP(logicID int32) (string, error) {
	var deviceIp string
	var err error
	if useIpv4 {
		if deviceIp, err = tool.dmgr.GetDeviceIPAddress(logicID, ipAddrTypeV4); err == nil {
			return deviceIp, nil
		}
		useIpv4 = false
	}

	if !useIpv4 {
		deviceIp, err = tool.dmgr.GetDeviceIPAddress(logicID, ipAddrTypeV6)
		if err != nil {
			useIpv4 = true
			return "", err
		}

		if strings.Index(deviceIp, ipv6LinkTypePrefix) == 0 {
			return "", fmt.Errorf("logicID(%d) device ip %v is a link type ipv6 address", logicID, deviceIp)
		}
	}

	return deviceIp, nil
}

func buildLogicToPhyMap(allDevices []common.NpuDevice) map[int]int {
	m := make(map[int]int)
	for _, dev := range allDevices {
		m[int(dev.LogicID)] = int(dev.PhyID)
	}
	return m
}

func convertLogicToPhyIDWithLog(id int, logic2phy map[int]int) (int, error) {
	if !api.IsNPUResourceDeviceType(common.ParamOption.RealCardType) {
		return id, nil
	}
	phyID, ok := logic2phy[id]
	if !ok {
		return id, fmt.Errorf("failed to convert logicID %d to phyID: mapping not found", id)
	}
	return phyID, nil
}

func (tool *AscendTools) getDeviceListIP(devices []string, deviceType string,
	allDevices []common.NpuDevice) (map[int]string, error) {
	ascendRuntimeOptions := ""
	if common.IsVirtualDev(deviceType) {
		ascendRuntimeOptions = common.VirtualDev
	}
	_, ascendDevices, err := common.GetDeviceListID(devices, ascendRuntimeOptions)
	if err != nil {
		hwlog.RunLog.Errorf("get device list id err: %v", err)
		return nil, err
	}
	logic2phy := buildLogicToPhyMap(allDevices)
	devicesWithIP := make(map[int]string, len(devices))
	for _, id := range ascendDevices {
		mappedID, err := convertLogicToPhyIDWithLog(id, logic2phy)
		if err != nil {
			hwlog.RunLog.Errorf("convert logicID %d to phyID failed: %v", id, err)
			return nil, err
		}
		deviceIP, err := tool.GetDeviceIP(deviceType, mappedID)
		if err != nil {
			devicesWithIP[mappedID] = api.DeviceIPErrorCodeStr // set error ip if get ip failed, it will due to ranktable generator in some scenario
			hwlog.RunLog.Warnf("get device %d ip err: %v, set error ip %s",
				mappedID, err, api.DeviceIPErrorCodeStr)
			continue
		}
		devicesWithIP[mappedID] = deviceIP
	}
	return devicesWithIP, nil
}

func (tool *AscendTools) getConfigAnno(podDev *common.PodDeviceInfo, deviceType, hostIp string,
	allDevices []common.NpuDevice) (string, error) {
	ascendRuntimeOptions := ""
	if common.IsVirtualDev(deviceType) {
		ascendRuntimeOptions = common.VirtualDev
	}
	phyDevMapVirtualDev, _, err := common.GetDeviceListID(podDev.RealDevice, ascendRuntimeOptions)
	if err != nil {
		hwlog.RunLog.Errorf("get device list id failed, error: %v", err)
		return "", errors.New("get device list id failed")
	}
	ascendVisibleDevices, err := tool.getDeviceListIP(podDev.RealDevice, deviceType, allDevices)
	if err != nil {
		hwlog.RunLog.Errorf("get device list ip failed, error: %v", err)
		return "", errors.New("get device list ip failed")
	}
	info := common.ServerInfo{
		ServerID:    string(podDev.Pod.UID),
		HostIp:      hostIp,
		DeviceType:  deviceType,
		SuperPodID:  tool.GetSuperPodID(),
		RackId:      tool.GetRackID(),
		ServerIndex: fmt.Sprintf("%d", tool.GetServerIndex()),
		ServerIP:    hostIp,
	}
	configuration := common.GetPodConfiguration(phyDevMapVirtualDev, ascendVisibleDevices,
		podDev.Pod.Name, info, allDevices)
	return configuration, nil
}

// AddPodAnnotation check and update pod annotations
// correct annotation 'AscendReal', 'Ascend910', 'kltDev', 'ascend-910-configuration/ascend-npu-configuration' per 5s
func (tool *AscendTools) AddPodAnnotation(podDev *common.PodDeviceInfo, deviceType, hostIp string,
	allDevices []common.NpuDevice) error {
	if !common.ParamOption.PresetVDevice {
		tool.AppendVGroupInfo(podDev.RealDevice)
	}
	sort.Strings(podDev.KltDevice)
	sort.Strings(podDev.RealDevice)
	allUsedDev := strings.Join(podDev.RealDevice, common.CommaSepDev)
	annoChecker := []struct {
		annoKey   string
		annoValue string
	}{
		{annoKey: api.ResourceNamePrefix + common.Pod2kl, annoValue: strings.Join(podDev.KltDevice, common.CommaSepDev)},
		{annoKey: api.PodAnnotationAscendReal, annoValue: allUsedDev},
	}
	annotation := make(map[string]string)
	if !common.IsVirtualDev(deviceType) {
		for _, checker := range annoChecker {
			if podDev.Pod.Annotations[checker.annoKey] != checker.annoValue {
				hwlog.RunLog.Warnf("need correct: annotKey: %s, old value: %s, new value: %s",
					checker.annoKey, podDev.Pod.Annotations[checker.annoKey], checker.annoValue)
				annotation[checker.annoKey] = checker.annoValue
			}
		}
	}
	if tool.name == api.NPULowerCase || tool.name == api.Ascend910 || common.IsContainAll300IDuo() {
		config, err := tool.getConfigAnno(podDev, deviceType, hostIp, allDevices)
		if err == nil {
			key := api.Pod910DeviceAnno
			if tool.name == api.NPULowerCase {
				key = api.PodNPUDeviceAnno
			}
			if podDev.Pod.Annotations[key] != config {
				hwlog.RunLog.Errorf("need correct: annotKey: %s, old value: %s, new value: %s",
					key, podDev.Pod.Annotations[key], config)
				annotation[key] = config
			}
		}
	}
	if len(annotation) == 0 {
		hwlog.RunLog.Debug("annotation do not need to be updated")
		return nil
	}
	newAnnotation := customname.ReplacePodAnnotation(tool.name, annotation)
	if err := tool.client.TryUpdatePodAnnotation(&podDev.Pod, newAnnotation); err != nil {
		hwlog.RunLog.Errorf("correct pod[%s:%s] annotation failed, error: %v", podDev.Pod.Namespace, podDev.Pod.Name, err)
		return err
	}
	hwlog.RunLog.Infof("correct pod[%s:%s] annotation success", podDev.Pod.Namespace, podDev.Pod.Name)
	return nil
}

// UpdateHealth update group device healthy
func (tool *AscendTools) UpdateHealth(groupDevice map[string][]*common.NpuDevice,
	aiCoreDevs []*common.NpuDevice, runMode string) {
	// update health of device
	tool.writeNewFaultCode(groupDevice, runMode)

	setHealthyIfDuoCard(groupDevice)
	setAICoreHealthyIfVNpu(groupDevice, aiCoreDevs)
}

// GetChange check if groupDevice changes
func (tool *AscendTools) GetChange(groupDevice, oldGroupDevice map[string][]*common.NpuDevice) map[string]bool {
	isStateChange := make(map[string]bool, len(groupDevice))
	for devType, devices := range groupDevice {
		isStateChange[devType] = false
		for idx, device := range devices {
			if device.Health != oldGroupDevice[devType][idx].Health {
				isStateChange[devType] = true
			}
		}
	}
	return isStateChange
}

func setAICoreHealthyIfVNpu(groupDevice map[string][]*common.NpuDevice, aiCoreDevs []*common.NpuDevice) {
	if common.ParamOption.PresetVDevice {
		return
	}
	logicDeviceMap := make(map[int32]*common.NpuDevice, common.GeneralMapSize)
	for _, devices := range groupDevice {
		for _, device := range devices {
			logicDeviceMap[device.LogicID] = device
		}
	}
	for _, device := range aiCoreDevs {
		device.Health = logicDeviceMap[device.LogicID].Health
		device.NetworkHealth = logicDeviceMap[device.LogicID].NetworkHealth
		device.FaultCodes = logicDeviceMap[device.LogicID].FaultCodes
		device.AlarmRaisedTime = logicDeviceMap[device.LogicID].AlarmRaisedTime
		device.NetworkFaultCodes = logicDeviceMap[device.LogicID].NetworkFaultCodes
		device.NetworkAlarmRaisedTime = logicDeviceMap[device.LogicID].NetworkAlarmRaisedTime
	}
}

func setHealthyIfDuoCard(groupDevice map[string][]*common.NpuDevice) {
	if !common.IsContainAtlas300IDuo() {
		return
	}
	if common.ParamOption.HotReset != common.HotResetInfer {
		hwlog.RunLog.Debugf("not open infer device hot reset function, it's %d", common.ParamOption.HotReset)
		return
	}
	ascend310PDevices, ok := groupDevice[api.Ascend310P]
	if !ok {
		hwlog.RunLog.Debugf("not found 310P devices")
		return
	}
	unHealthyCards := getUnHealthyCard(ascend310PDevices)
	for _, device := range ascend310PDevices {
		if _, ok := unHealthyCards[device.CardID]; ok {
			device.Health = v1beta1.Unhealthy
		}
	}
}

func getUnHealthyCard(ascend310PDevices []*common.NpuDevice) map[int32]int8 {
	unHealthyCards := make(map[int32]int8, len(ascend310PDevices))
	for _, device := range ascend310PDevices {
		if device.Health == v1beta1.Healthy {
			continue
		}
		unHealthyCards[device.CardID] = 0
	}
	return unHealthyCards
}

// ClassifyDevices classify diff type devices
func ClassifyDevices(allDevs []common.NpuDevice, devTypes []string) map[string][]*common.NpuDevice {
	var classifyMap = make(map[string][]*common.NpuDevice, len(devTypes))
	for _, suffix := range devTypes {
		classifyMap[suffix] = classifyDevByType(allDevs, suffix)
	}
	return classifyMap
}

func classifyDevByType(allDevs []common.NpuDevice, suffix string) []*common.NpuDevice {
	var classifyDev []*common.NpuDevice
	for index, device := range allDevs {
		if device.DevType == suffix {
			classifyDev = append(classifyDev, &allDevs[index])
		}
	}
	return classifyDev
}

func (tool *AscendTools) isHealthy(device *common.NpuDevice) string {
	faultType := common.GetFaultType(device.FaultCodes, device.LogicID)
	if faultType == common.NormalNPU || faultType == common.NotHandleFault || faultType == common.SubHealthFault {
		return v1beta1.Healthy
	}
	if faultType == common.PreSeparateNPU && tool.npuIsUsedNow(device.DeviceName) {
		hwlog.RunLog.Infof("detect %s but device is used, device name: %s", faultType, device.DeviceName)
		return v1beta1.Healthy
	}
	return v1beta1.Unhealthy
}

func (tool *AscendTools) isNetworkHealthy(device *common.NpuDevice) string {
	faultType := common.GetNetworkFaultType(device.NetworkFaultCodes, device.LogicID)
	if faultType == common.NormalNPU || faultType == common.NotHandleFault {
		return v1beta1.Healthy
	}

	return v1beta1.Unhealthy
}

func (tool *AscendTools) npuIsUsedNow(deviceName string) bool {
	podList := tool.client.GetActivePodListCache()
	for _, pod := range podList {
		annotationTag := fmt.Sprintf("%s%s", api.ResourceNamePrefix, getAscend910Name())
		tmpNpu, ok := pod.Annotations[annotationTag]
		if !ok || len(tmpNpu) == 0 || len(tmpNpu) > common.PodAnnotationMaxLength {
			continue
		}
		deviceStrList := strings.Split(tmpNpu, common.CommaSepDev)
		if slicesutil.Index(deviceStrList, deviceName) != -1 {
			return true
		}
	}
	return false
}

func (tool *AscendTools) getVGroupID(device string) (uint32, error) {
	phyID, virID, err := common.GetDeviceID(device, common.VirtualDev)
	if err != nil {
		return 0, err
	}
	logicID, err := tool.dmgr.GetLogicIDFromPhysicID(int32(phyID))
	if err != nil {
		return 0, err
	}
	virtualDevInfos, err := tool.dmgr.GetVirtualDeviceInfo(logicID)
	if err != nil {
		return 0, fmt.Errorf("query virtual device info failure: %s", err)
	}
	for _, vDevInfo := range virtualDevInfos.VDevInfo {
		if vDevInfo.VDevID == uint32(virID) {
			return vDevInfo.QueryInfo.Base.VfgID, nil
		}
	}
	return 0, fmt.Errorf("not found virtual device info, %s", device)
}

// AppendVGroupInfo append virtual group id info after device name
func (tool *AscendTools) AppendVGroupInfo(allocateDevice []string) {
	hwlog.RunLog.Debugf("allocateDevice:%v", allocateDevice)
	for i, device := range allocateDevice {
		if !common.IsVirtualDev(device) {
			continue
		}
		vGroupID, err := tool.getVGroupID(device)
		if err != nil {
			hwlog.RunLog.Warn(err)
			continue
		}
		allocateDevice[i] = fmt.Sprintf("%s%s%d", device, common.UnderLine, vGroupID)
	}
}

// CheckDeviceTypeLabel check device type label
func (tool *AscendTools) CheckDeviceTypeLabel() error {
	if time.Now().Unix()-lastCheckNodeLabel < checkNodeLabelPolling {
		return nil
	}
	curNode, err := tool.client.GetNode()
	if err != nil {
		return err
	}
	deviceType, exist := label.GetNodeLabel(curNode, label.NPUServerTypeLabel, label.NPUServerTypeLabelDeprecated)
	if !exist {
		return fmt.Errorf("label of [%s]&[%s]not exist", label.NPUServerTypeLabel, label.NPUServerTypeLabelDeprecated)
	}
	deviceTypeInfos := strings.Split(deviceType, npuCommon.Minus)
	if len(deviceTypeInfos) < common.ServerTypeInfoMinLen {
		return fmt.Errorf("length of device type info %d is invalid", len(deviceTypeInfos))
	}
	if !strings.HasPrefix(deviceTypeInfos[0], tool.name) {
		return fmt.Errorf("label chip name %s is not meet real chip name %s", deviceTypeInfos[0], tool.name)
	}
	aiCore, err := strconv.Atoi(deviceTypeInfos[1])
	if err != nil {
		return fmt.Errorf("convert label ai core failed, error is %v", err)
	}
	if aiCore != int(common.ParamOption.AiCoreCount) {
		return fmt.Errorf("label ai core %d not equal real chip ai core %d", aiCore, common.ParamOption.AiCoreCount)
	}
	return nil
}

// CreateVirtualDevice create virtual device
func (tool *AscendTools) CreateVirtualDevice(phyID int32, templateName string) (string, error) {
	createInfo := npuCommon.CgoCreateVDevRes{
		VDevID:       common.DefaultIDForCreateVNPU,
		VfgID:        common.DefaultIDForCreateVNPU,
		TemplateName: templateName,
	}
	logicID, err := tool.dmgr.GetLogicIDFromPhysicID(phyID)
	if err != nil {
		return "", err
	}
	createOut, err := tool.dmgr.CreateVirtualDevice(logicID, createInfo)
	if err != nil {
		hwlog.RunLog.Error(err)
		return "", fmt.Errorf(common.NPUSegmentFailed)
	}
	hwlog.RunLog.Infof("create %s from device %d success", createInfo.TemplateName, phyID)
	vDevType, exist := common.GetTemplateName2DeviceTypeMap()[templateName]
	if !exist {
		return "", fmt.Errorf("check templatename failed, templatename is %s", templateName)
	}
	vDevName := fmt.Sprintf("%s-%s-%d-%d", tool.name, vDevType, createOut.VDevID, phyID)
	return vDevName, nil
}

// DestroyVirtualDevice destroy virtual device
func (tool *AscendTools) DestroyVirtualDevice(deviceName string) error {
	phyID, virID, err := common.GetDeviceID(deviceName, common.VirtualDev)
	if err != nil {
		return fmt.Errorf("get device id failed, %v", err)
	}
	logicID, err := tool.dmgr.GetLogicIDFromPhysicID(int32(phyID))
	if err != nil {
		return err
	}
	for i := 0; i < common.RetryUpdateCount; i++ {
		if err = tool.dmgr.DestroyVirtualDevice(logicID, uint32(virID)); err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	return err
}

// GetChipAiCoreCount get chip aicore count
func (tool *AscendTools) GetChipAiCoreCount() (int32, error) {
	_, logicIDs, err := tool.dmgr.GetDeviceList()
	if err != nil {
		return 0, err
	}
	if len(logicIDs) < 1 {
		return 0, fmt.Errorf("not found logicIDs")
	}
	for _, logicID := range logicIDs {
		cgoVDevInfo, err := tool.dmgr.GetVirtualDeviceInfo(logicID)
		if err != nil && strings.Contains(err.Error(), strconv.Itoa(common.DeviceNotSupport)) {
			return common.DeviceNotSupport, nil
		}
		if err != nil {
			// if not support found aicore number, setting a default value
			hwlog.RunLog.Infof("not found aicore number by dcmi: %v", err)
			return common.DefaultAiCoreNum, nil
		}
		return tool.getAiCoreCount(cgoVDevInfo)
	}
	return 0, fmt.Errorf("not get aicore count")
}

func (tool *AscendTools) getAiCoreCount(cgoVDevInfo npuCommon.VirtualDevInfo) (int32, error) {
	chipAICore := cgoVDevInfo.TotalResource.Computing.Aic
	if chipAICore < common.MinAICoreNum || chipAICore > common.MaxAICoreNum {
		return 0, fmt.Errorf("invalid ai core num %f", chipAICore)
	}
	return int32(chipAICore), nil
}

// writeNewFaultCode writes fault code and health to device
func (tool *AscendTools) writeNewFaultCode(deviceMap map[string][]*common.NpuDevice, runMode string) {
	devFaultInfoMap := common.GetAndCleanFaultInfo()
	for _, devices := range deviceMap {
		for _, device := range devices {
			tool.flushFaultCodesWithInitForSingleDevice(device, devFaultInfoMap)
			common.CountFaultDuration(device, devFaultInfoMap)
		}
		tool.modifyFaultCodesForMultiDevices(devices)
		for _, device := range devices {
			device.Health = tool.isHealthy(device)
			if runMode == api.Ascend910 {
				device.NetworkHealth = tool.isNetworkHealthy(device)
			}
		}
	}
	isFirstFlushFault = false
}

func (tool *AscendTools) getCurDeviceFaultCode(logicID int32) sets.Int64 {
	if tool == nil || tool.dmgr == nil {
		return sets.Int64{}
	}
	_, faultCodes, err := tool.dmgr.GetDeviceAllErrorCode(logicID)
	if err != nil {
		hwlog.RunLog.Errorf("get device current fault code by logicID(%d) failed, err: %v", logicID, err)
		return sets.Int64{}
	}
	hwlog.RunLog.Debugf("device(%d) current fault code: %v", logicID, faultCodes)
	return sets.NewInt64(faultCodes...)
}

func (tool *AscendTools) flushFaultCodesWithInitForSingleDevice(device *common.NpuDevice,
	devFaultInfoMap map[int32][]npuCommon.DevFaultInfo) {
	logicID := device.LogicID
	if devFaultInfo, ok := devFaultInfoMap[logicID]; ok {
		for _, faultInfo := range devFaultInfo {
			select {
			case allFaultInfo <- faultInfo:
				hwlog.RunLog.Debugf("fault %#v has been put into queue", faultInfo)
			default:
				hwlog.RunLog.Warnf("there is too many fault already in queue, queue len:%d, "+
					"will not write to k8s event: %#v", len(allFaultInfo), faultInfo)
			}
		}
	}
	// the UB port down fault events of the A960 series in UBG networking are split by the port
	// position and delivered to the entry of each plane, the other events keep the normal flow
	faultInfos := common.HandleA960UBPortFaultEvents(logicID, devFaultInfoMap[logicID], device)
	classified := common.ClassifyFaultInfos(faultInfos)
	common.SetNewFaultAndCacheOnceRecoverFault(device.LogicID, classified[common.ChipFaultKey], device,
		tool.getCurDeviceFaultCode)
	common.SetNetworkNewFaultAndCacheOnceRecoverFault(device.LogicID, classified[common.ParameterPlaneFaultKey], device)
	common.SetHyperPlaneNewFaultAndCacheOnceRecoverFault(device.LogicID, classified[common.HyperPlaneFaultKey], device)
}

func (tool *AscendTools) modifyFaultCodesForMultiDevices(devices []*common.NpuDevice) {
	common.SetHyperPlaneNewOverallFault(devices)
}

func moreThanFiveMin(device *common.NpuDevice) bool {
	if device.AlarmRaisedTime == 0 {
		return false
	}
	return time.Now().UnixMilli()-device.AlarmRaisedTime > subscribeToPollingTime
}

func networkMoreThanFiveMin(device *common.NpuDevice) bool {
	if device.NetworkAlarmRaisedTime == 0 {
		return false
	}
	return time.Now().UnixMilli()-device.NetworkAlarmRaisedTime > subscribeToPollingTime
}

// recoverBackoff tracks the escalating step and last check time for a link-down recovery probe.
type recoverBackoff struct {
	step      int
	lastCheck time.Time
}

// interval returns the re-check interval for the current backoff step. Steps within the ladder use its
// escalating seconds; once the ladder is exhausted the interval converges to the original five-minute
// cadence (EveryNetworkQueryDuration).
func (b *recoverBackoff) interval() time.Duration {
	step := b.step
	if step < 0 {
		step = 0
	}
	if step >= len(common.RecoverNetworkQueryBackoff) {
		return common.EveryNetworkQueryDuration * time.Minute
	}
	return time.Duration(common.RecoverNetworkQueryBackoff[step]) * time.Second
}

// elapsed reports whether the re-check interval has elapsed since the last check. A zero lastCheck (no
// prior record) is treated as already elapsed so the first probe runs immediately.
func (b *recoverBackoff) elapsed(now time.Time) bool {
	return b.lastCheck.IsZero() || now.Sub(b.lastCheck) >= b.interval()
}

func (b *recoverBackoff) advance(now time.Time) {
	b.step++
	b.lastCheck = now
}

// markChecked records a check without stepping the ladder, used to seed the down-state throttle.
func (b *recoverBackoff) markChecked(now time.Time) {
	b.lastCheck = now
}

func parameterPlaneRecoverProbeBackoffFor(phyID int32) *recoverBackoff {
	backoff := parameterPlaneRecoverProbeBackoff[phyID]
	if backoff == nil {
		backoff = &recoverBackoff{}
		parameterPlaneRecoverProbeBackoff[phyID] = backoff
	}
	return backoff
}

func parameterPlaneDownQueryBackoffFor(phyID int32) *recoverBackoff {
	backoff := parameterPlaneDownQueryBackoff[phyID]
	if backoff == nil {
		backoff = &recoverBackoff{}
		parameterPlaneDownQueryBackoff[phyID] = backoff
	}
	return backoff
}

// parameterPlaneShortIntervalReached reports whether the short recover-check interval has elapsed for the
// given device, escalating according to the recovery backoff ladder with each successive check.
func parameterPlaneShortIntervalReached(phyID int32) bool {
	backoff, ok := parameterPlaneRecoverProbeBackoff[phyID]
	if !ok {
		// No prior check record (e.g. a LinkDown delivered directly by the fault subscription): treat the short
		// interval as already reached so the first recovery probe runs immediately. The backoff step and check
		// time are then advanced by generateNetworkFaultEventsBasedOnFaultCacheChange.
		return true
	}
	return backoff.elapsed(time.Now())
}

// parameterPlaneDownQueryAllowed reports whether a known-down link may be actively queried again, enforcing
// the short recover interval so non-short-interval trigger paths cannot bypass the five-minute rate limit.
func parameterPlaneDownQueryAllowed(phyID int32) bool {
	now := time.Now()
	backoff := parameterPlaneDownQueryBackoffFor(phyID)
	if !backoff.elapsed(now) {
		return false
	}
	backoff.advance(now)
	return true
}

// LogFaultModeChange print logs when fault mode changed
func (tool *AscendTools) LogFaultModeChange(device *common.NpuDevice, initLogicIDs []int32, newMode string) {
	if device == nil {
		return
	}
	var oldMode string
	var ok bool
	if oldMode, ok = faultMode[device.LogicID]; !ok {
		faultMode[device.LogicID] = newMode
		return
	}
	if oldMode == newMode {
		return
	}
	faultMode[device.LogicID] = newMode
	if newMode == common.Polling {
		var reason string
		if device.Health == v1beta1.Unhealthy && moreThanFiveMin(device) {
			reason = "fault raised more than five minutes"
		} else if device.NetworkHealth == v1beta1.Unhealthy && networkMoreThanFiveMin(device) {
			reason = "network fault raised more than five minutes"
		} else if common.Int32Tool.Contains(initLogicIDs, device.LogicID) {
			reason = "device reset"
		} else if common.SubscribeFailed {
			reason = "subscribe failed"
		} else if isFirstFlushFault {
			reason = "first flush fault"
		} else {
			reason = "unknown reason"
		}
		hwlog.RunLog.Infof("fault get mode downgrade. logicId: %v, cause by : %v", device.LogicID, reason)
		return
	}
	hwlog.RunLog.Infof("fault get mode upgrade. logicId: %v", device.LogicID)
}

func (tool *AscendTools) getNPUsByShareMode(davinCiDev common.DavinCiDev) []common.NpuDevice {
	shareDevices := make([]common.NpuDevice, 0, common.ParamOption.ShareCount)
	for index := uint(0); index < common.ParamOption.ShareCount; index++ {
		deviceName := fmt.Sprintf("%s-%d-%d", tool.name, davinCiDev.PhyID, index)
		device := tool.assembleNpuDeviceStruct(tool.name, deviceName, davinCiDev)
		shareDevices = append(shareDevices, device)
	}
	return shareDevices
}

func (tool *AscendTools) assembleShareModeDevices(davinCiDev common.DavinCiDev, devices *[]common.NpuDevice,
	deviceTypes *[]string) {
	device := tool.getNPUsByShareMode(davinCiDev)
	*devices = append(*devices, device...)
	*deviceTypes = append(*deviceTypes, tool.name)
}

// GetServerBoardId get server board id
func (tool *AscendTools) GetServerBoardId(devLogicID int32) (uint32, error) {
	if tool.boardId != common.EmptyBoardId {
		return tool.boardId, nil
	}
	boardInfo, err := tool.dmgr.GetBoardInfo(devLogicID)
	if err != nil {
		hwlog.RunLog.Errorf("failed to get boardId, err: %s", err.Error())
		return common.EmptyBoardId, fmt.Errorf("get device usage error")
	}
	tool.boardId = boardInfo.BoardId
	return tool.boardId, nil
}

// GetIfCardsInResetting get whether all cards in resetting process
func (tool *AscendTools) GetIfCardsInResetting(deviceLogicId int32) bool {
	tool.cardInResetLock.Lock()
	defer tool.cardInResetLock.Unlock()
	return tool.cardInResetMap[deviceLogicId]
}

// SetCardsInResetting set the indicator of whether all cards in resetting process
func (tool *AscendTools) SetCardsInResetting(deviceLogicId int32, reset bool) {
	tool.cardInResetLock.Lock()
	defer tool.cardInResetLock.Unlock()
	tool.cardInResetMap[deviceLogicId] = reset
}

// GetResetFailedTimes get how many times has the reset process failed in a row
func (tool *AscendTools) GetResetFailedTimes(deviceLogicId int32) int {
	tool.resetFailedTimesLock.Lock()
	defer tool.resetFailedTimesLock.Unlock()
	counter, exist := tool.resetFailedTimesMap[deviceLogicId]
	if !exist {
		return 0
	}
	return counter
}

// SetResetFailedTimes set the counter of how many times the reset process has failed
func (tool *AscendTools) SetResetFailedTimes(deviceLogicId int32, count int) {
	tool.resetFailedTimesLock.Lock()
	defer tool.resetFailedTimesLock.Unlock()
	tool.resetFailedTimesMap[deviceLogicId] = count
}

// WriteFaultToEvent write fault to event
func (tool *AscendTools) WriteFaultToEvent(ctx context.Context) {
	for {
		select {
		case _, ok := <-ctx.Done():
			if !ok {
				hwlog.RunLog.Info("stop signal channel closed")
			}
			hwlog.RunLog.Info("write fault to k8s event stop")
			return
		case faultInfo := <-allFaultInfo:
			if !faultEventLimiter.Allow() {
				hwlog.RunLog.Warn("write k8s event limiter overflowed")
				hwlog.RunLog.Warnf("current event for fault:%#v will be discard", faultInfo)
				continue
			}
			if err := tool.doWriteFaultToEvent(faultInfo); err != nil {
				hwlog.RunLog.Errorf("failed to write device fault to k8s event, %v", err)
				continue
			}
		}
	}
}

func (tool *AscendTools) WriteUpgradeReasonRemoveEvent(reasonCache common.UpgradeFaultReasonMap[common.LogicId]) {
	reasonCm, err := reasonCache.ConvertCacheToCm(tool.GetDmgr().GetPhysicIDFromLogicID)
	if err != nil {
		hwlog.RunLog.Errorf("convert reason event err: %v", err)
		return
	}
	reasonStr := reasonCm.CmToString(tool.GetName())
	if !faultEventLimiter.Allow() {
		hwlog.RunLog.Warn("write k8s event limiter overflowed")
		hwlog.RunLog.Warnf("current event for upgrade reason:%v will be discard", reasonStr)
		return
	}
	podName, err := common.GetPodNameFromEnv()
	if err != nil {
		hwlog.RunLog.Errorf("failed to get pod name, %v", err)
		return
	}
	nodeName, err := kubeclient.GetNodeNameFromEnv()
	if err != nil {
		hwlog.RunLog.Errorf("failed to get node name, %v", err)
		return
	}
	now := time.Now().UnixMilli()
	name := fmt.Sprintf("%s.%v.%v", podName, common.EventReleaseUpgradeFault, now)
	event := &v1.Event{
		ObjectMeta: metav1.ObjectMeta{Namespace: api.KubeNS,
			Name: name,
		},
		Type:      v1.EventTypeNormal,
		Message:   reasonStr,
		EventTime: metav1.MicroTime{Time: time.UnixMilli(now)},
		Reason:    common.EventReleaseUpgradeFault, Action: common.EventReleaseUpgradeFault,
		Source: v1.EventSource{Component: common.Component, Host: nodeName},
		InvolvedObject: v1.ObjectReference{
			Kind: common.ResourceKindPod, Namespace: api.KubeNS, Name: podName,
		},
		ReportingController: common.Component, ReportingInstance: podName,
	}

	if _, err := tool.client.CreateEvent(event); err != nil {
		hwlog.RunLog.Errorf("failed to create release upgrade fault event %s, %v", reasonStr, err)
	}
	hwlog.RunLog.Infof("successfully create event for upgrade fault reason: %#v", reasonStr)
}

// doWriteFaultToEvent writing fault event to cache
func (tool *AscendTools) doWriteFaultToEvent(faultInfo npuCommon.DevFaultInfo) error {
	cardID, deviceID, err := tool.dmgr.GetCardIDDeviceID(faultInfo.LogicID)
	if err != nil && !api.IsNPUResourceDeviceType(tool.dmgr.GetDevType()) {
		return fmt.Errorf("failed to get cardID and deviceID, %w", err)
	}
	nodeName, err := kubeclient.GetNodeNameFromEnv()
	if err != nil {
		return fmt.Errorf("failed to get node name, %w", err)
	}
	podName, err := common.GetPodNameFromEnv()
	if err != nil {
		return fmt.Errorf("failed to get pod name, %w", err)
	}
	assertionName := common.GetFaultAssertionName(faultInfo.Assertion)
	if assertionName == "" {
		return fmt.Errorf("failed to get name of assertion: %d", faultInfo.Assertion)
	}
	var faultLevelName string
	if !common.NetworkFaultCodes.Has(faultInfo.EventID) {
		faultLevelName = common.GetFaultTypeByCode([]int64{faultInfo.EventID})
	} else {
		faultLevelName = common.GetNetworkFaultTypeByCode([]int64{faultInfo.EventID})
	}
	faultInfo.AlarmRaisedTime = time.Now().UnixMilli()

	// Decide whether to report cardID/deviceID or logicID based on device type
	var devInfo string
	if !api.IsNPUResourceDeviceType(tool.dmgr.GetDevType()) {
		devInfo = fmt.Sprintf("cardID:%d, deviceID:%d", cardID, deviceID)
	} else {
		devInfo = fmt.Sprintf("logicID:%d", faultInfo.LogicID)
	}

	event := &v1.Event{
		ObjectMeta: metav1.ObjectMeta{Namespace: api.KubeNS,
			Name: fmt.Sprintf("%s.%d%d", podName, faultInfo.AlarmRaisedTime, faultInfo.LogicID),
		},
		Type: v1.EventTypeWarning,
		Message: fmt.Sprintf("device fault, nodeName:%s, assertion:%s, %s, "+
			"faultCodes:%s, faultLevelName:%s, alarmRaisedTime:%s", nodeName, assertionName, devInfo,
			strings.ToUpper(common.FormatFaultCodeHex(faultInfo.EventID)), faultLevelName,
			time.UnixMilli(faultInfo.AlarmRaisedTime).Format(common.TimeFormat)),
		EventTime: metav1.MicroTime{Time: time.UnixMilli(faultInfo.AlarmRaisedTime)},
		Reason:    assertionName, Action: faultLevelName,
		Source: v1.EventSource{Component: common.Component, Host: nodeName},
		InvolvedObject: v1.ObjectReference{
			Kind: common.ResourceKindPod, Namespace: api.KubeNS, Name: podName,
		},
		ReportingController: common.Component, ReportingInstance: podName,
	}
	if faultInfo.Assertion != npuCommon.FaultOccur {
		event.Type = v1.EventTypeNormal
	}
	if _, err := tool.client.CreateEvent(event); err != nil {
		return fmt.Errorf("failed to create event, %v", err)
	}
	hwlog.RunLog.Infof("successfully create event for fault: %#v", faultInfo)
	return nil
}

// SetSuperPodID set super pod id
func (tool *AscendTools) SetSuperPodID(superPodID int32) {
	tool.superPodID = superPodID
}

// GetSuperPodID getting super pod id
func (tool *AscendTools) GetSuperPodID() int32 {
	return tool.superPodID
}

// SetServerIndex setting the index from server
func (tool *AscendTools) SetServerIndex(serverIndex int32) {
	tool.serverIndex = serverIndex
}

// GetServerIndex getting the index from server
func (tool *AscendTools) GetServerIndex() int32 {
	return tool.serverIndex
}

// HandleDropCardFaultEvents handle drop card fault events that may be lost by the fault subscription interface
func (tool *AscendTools) HandleDropCardFaultEvents(npuDevice *common.NpuDevice) {
	if common.SubscribeFailed {
		return
	}
	tool.generateCardDropFaultEvents(npuDevice)
}

func (tool *AscendTools) generateCardDropFaultEvents(npuDevice *common.NpuDevice) {
	if !npuDevice.CardDrop && tool.checkCardDropFault(npuDevice.LogicID) {
		faultInfo := npuCommon.DevFaultInfo{
			EventID:         common.CardDropFaultCode,
			LogicID:         npuDevice.LogicID,
			Assertion:       npuCommon.FaultOccur,
			AlarmRaisedTime: time.Now().UnixMilli(),
		}
		npuDevice.CardDrop = true
		hwlog.RunLog.Info("generate card drop occur fault event")
		common.DoSaveDevFaultInfo(faultInfo, false)
	}

	if npuDevice.CardDrop && !tool.checkCardDropFault(npuDevice.LogicID) {
		faultInfo := npuCommon.DevFaultInfo{
			EventID:         common.CardDropFaultCode,
			LogicID:         npuDevice.LogicID,
			Assertion:       npuCommon.FaultRecover,
			AlarmRaisedTime: time.Now().UnixMilli(),
		}
		npuDevice.CardDrop = false
		hwlog.RunLog.Info("generate card drop recover fault event")
		common.DoSaveDevFaultInfo(faultInfo, false)
	}
}

func (tool *AscendTools) checkCardDropFault(logicID int32) bool {
	_, err := tool.dmgr.GetDeviceHealth(logicID)
	if common.CheckErrorMessage(err, npuCommon.DeviceNotReadyErrCodeStr) {
		hwlog.RunLog.Errorf("logic id %d, error message contains %s, device does not ready, "+
			"the card may be dropped", logicID, npuCommon.DeviceNotReadyErrCodeStr)
		return true
	}

	return false
}

var registerHangOnce sync.Once

// HandleHangCardFaultEvents handle hang card fault events
func (tool *AscendTools) HandleHangCardFaultEvents(devices []*common.NpuDevice) {
	if len(devices) == 0 {
		return
	}
	registerHangOnce.Do(func() {
		for _, device := range devices {
			hangdetection.RegisterLogicIDForProducer(device.LogicID)
		}
	})

	hwlog.RunLog.Debugf("load hang fault start")
	for _, faultInfo := range hangdetection.GetAndCleanAllHangFaultCache() {
		if faultInfo != nil {
			common.DoSaveDevFaultInfo(*faultInfo, faultInfo.Assertion != npuCommon.FaultOccur)
		}
	}
	hwlog.RunLog.Debugf("load hang fault end")
}

// HandleLostChipFaultEvents handle chip fault events that may be lost by the fault subscription interface
func (tool *AscendTools) HandleLostChipFaultEvents(device *common.NpuDevice, initLogicIDs []int32) {
	if device == nil {
		return
	}
	needHandleLostChipFaultCondition := isFirstFlushFault || (common.Int32Tool.Contains(initLogicIDs,
		device.LogicID)) || common.SubscribeFailed || (device.Health == v1beta1.Unhealthy && moreThanFiveMin(device))
	if !needHandleLostChipFaultCondition {
		return
	}
	tool.generateChipFaultEventsBasedOnFaultCacheChange(device)
}

func (tool *AscendTools) generateChipFaultEventsBasedOnFaultCacheChange(device *common.NpuDevice) {
	_, errCodes, err := tool.dmgr.GetDeviceAllErrorCode(device.LogicID)
	if err != nil {
		hwlog.RunLog.Errorf("get device fault failed logic: %d, err: %v", device.LogicID, err)
		return
	}
	chipFaultCodes := make([]int64, 0, npuCommon.MaxErrorCodeCount)
	for _, faultCode := range errCodes {
		if common.NetworkFaultCodes.Has(faultCode) || common.HyperPlaneFaultCodes.Has(faultCode) {
			continue
		}
		chipFaultCodes = append(chipFaultCodes, faultCode)
	}
	originalFaultCodes := getOriginalFaultCodes(device.FaultCodes)
	chipFaultEvents := common.GetChangedDevFaultInfo(device, originalFaultCodes, chipFaultCodes)
	for _, chipFaultEvent := range chipFaultEvents {
		hwlog.RunLog.Info("generate chip fault event based on chip fault cache change")
		common.DoSaveDevFaultInfo(chipFaultEvent, false)
	}
}

func getOriginalFaultCodes(faultCodes []int64) []int64 {
	originalFaultCodes := make([]int64, 0, len(faultCodes))
	for _, faultCode := range faultCodes {
		if common.NetworkFaultCodes.Has(faultCode) || common.HyperPlaneFaultCodes.Has(faultCode) {
			continue
		}
		originalFaultCodes = append(originalFaultCodes, faultCode)
	}
	return originalFaultCodes
}

// HandleLostNetworkFaultEvents handle parameter plane (network) fault events that may be lost by the fault
// subscription interface
func (tool *AscendTools) HandleLostNetworkFaultEvents(device *common.NpuDevice, initLogicIDs []int32) {
	if device == nil {
		return
	}
	// The short recover-check interval is intentionally scoped to the RoCE parameter plane only
	// (LinkDownFaultCode 0x81078603). A5/UBOE parameter plane produces UBOEPortDownCode (0x81078607) instead,
	// so on A5 devices a down parameter plane link keeps the original five-minute cadence and does not enter
	// this fast-recovery branch. See generateOriginalFaultCodeFromParameterPlaneStatus for the code split.
	needHandleLostNetworkFaultCondition := isFirstFlushFault || (common.Int32Tool.Contains(initLogicIDs,
		device.LogicID)) || common.SubscribeFailed || (device.NetworkHealth == v1beta1.Unhealthy &&
		networkMoreThanFiveMin(device)) || (common.Int64Tool.Contains(device.NetworkFaultCodes,
		common.LinkDownFaultCode) && parameterPlaneShortIntervalReached(device.PhyID))
	if !needHandleLostNetworkFaultCondition {
		return
	}
	tool.generateNetworkFaultEventsBasedOnFaultCacheChange(device)
}

// generateNetworkFaultEventsBasedOnFaultCacheChange only handles the parameter plane fault (the
// RoCE/UBoE codes and the UBG port down code), the hyper plane (UB ports) fault is handled
// independently by generateHyperPlaneFaultEventsBasedOnFaultCacheChange
func (tool *AscendTools) generateNetworkFaultEventsBasedOnFaultCacheChange(device *common.NpuDevice) {
	// in UBG networking the UBG ports report the UB port down fault code and store the original
	// code in the network field, the parameter plane mending judges them by the UBG port state
	if common.IsA960UBGScenario() {
		common.MendA960UBGParamPlaneFaultEvents(device)
	}
	_, errCodes, err := tool.dmgr.GetDeviceAllErrorCode(device.LogicID)
	if err != nil {
		hwlog.RunLog.Errorf("get device fault failed logic: %d, err: %v", device.LogicID, err)
		return
	}
	wasLinkDown := common.Int64Tool.Contains(device.NetworkFaultCodes, common.LinkDownFaultCode)

	networkFaultCodes := make([]int64, 0, npuCommon.MaxErrorCodeCount)
	for _, faultCode := range errCodes {
		if !common.NetworkFaultCodes.Has(faultCode) {
			continue
		}
		networkFaultCodes = append(networkFaultCodes, faultCode)
	}
	networkFaultCodes = tool.queryParameterPlaneStatusWithoutFaultCode(networkFaultCodes, device)

	nowLinkDown := common.Int64Tool.Contains(networkFaultCodes, common.LinkDownFaultCode)
	reconcileLinkDownRecoverBackoff(device.PhyID, wasLinkDown, nowLinkDown)
	originalNetworkFaultCodes := getOriginalNetworkFaultCodes(device.NetworkFaultCodes)
	networkFaultEvents := common.GetChangedDevFaultInfo(device, originalNetworkFaultCodes, networkFaultCodes)
	for _, networkFaultEvent := range networkFaultEvents {
		hwlog.RunLog.Infof("device %d generate network fault event %v based"+
			" on network fault cache change", device.PhyID, networkFaultEvent)
		common.DoSaveDevFaultInfo(networkFaultEvent, false)
	}
}

// reconcileLinkDownRecoverBackoff updates the outer recovery backoff for phyID based on the LinkDown fault's
// before/after state: newly down seeds from the shortest interval, still down escalates to the next interval,
// and recovered resets it. It is a no-op when there is no LinkDown before or after, so non-LinkDown trigger
// paths never disturb the backoff.
func reconcileLinkDownRecoverBackoff(phyID int32, wasLinkDown, nowLinkDown bool) {
	switch {
	case !wasLinkDown && nowLinkDown:
		parameterPlaneRecoverProbeBackoff[phyID] = &recoverBackoff{lastCheck: time.Now()}
	case wasLinkDown && nowLinkDown:
		parameterPlaneRecoverProbeBackoffFor(phyID).advance(time.Now())
	case wasLinkDown && !nowLinkDown:
		delete(parameterPlaneRecoverProbeBackoff, phyID)
	}
}

// HandleLostHyperPlaneFaultEvents handle hyper plane (UB ports) fault events that may be lost by the fault
// subscription interface. It actively queries the UB network port status and reports the hyper plane fault codes.
func (tool *AscendTools) HandleLostHyperPlaneFaultEvents(device *common.NpuDevice, initLogicIDs []int32) {
	if device == nil || tool.WithoutHyperPlane() {
		return
	}
	needHandleLostHyperPlaneFaultCondition := isFirstFlushFault || (common.Int32Tool.Contains(initLogicIDs,
		device.LogicID)) || common.SubscribeFailed || (device.Health == v1beta1.Unhealthy && moreThanFiveMin(device))
	if !needHandleLostHyperPlaneFaultCondition {
		return
	}
	tool.generateHyperPlaneFaultEventsBasedOnFaultCacheChange(device)
}

// generateHyperPlaneFaultEventsBasedOnFaultCacheChange queries the UB (hyper plane) network port status and
// generates hyper plane fault events based on the fault cache change, which is independent of the parameter plane
func (tool *AscendTools) generateHyperPlaneFaultEventsBasedOnFaultCacheChange(device *common.NpuDevice) {
	// in UBG networking the hyper plane only owns the non-UBG ports, the UBG ports belong to the
	// parameter plane and are mended by the network mending
	if common.IsA960UBGScenario() {
		common.MendA960HyperPlaneFaultEvents(device)
		return
	}
	_, errCodes, err := tool.dmgr.GetDeviceAllErrorCode(device.LogicID)
	if err != nil {
		hwlog.RunLog.Errorf("get device fault failed logic: %d, err: %v", device.LogicID, err)
		return
	}
	hyperPlaneFaultCodes := make([]int64, 0, npuCommon.MaxErrorCodeCount)
	for _, faultCode := range errCodes {
		if !common.HyperPlaneFaultCodes.Has(faultCode) {
			continue
		}
		hyperPlaneFaultCodes = append(hyperPlaneFaultCodes, faultCode)
	}

	hyperPlaneFaultCodes = tool.queryHyperPlaneStatusWithoutFaultCode(hyperPlaneFaultCodes, device)
	originalHyperPlaneFaultCodes := getOriginalHyperPlaneFaultCodes(device.FaultCodes)
	hyperPlaneFaultEvents := common.GetChangedDevFaultInfo(device, originalHyperPlaneFaultCodes, hyperPlaneFaultCodes)
	for _, hyperPlaneFaultEvent := range hyperPlaneFaultEvents {
		hwlog.RunLog.Infof("device %d generate hyper plane fault event %v based"+
			" on hyper plane fault cache change", device.PhyID, hyperPlaneFaultEvent)
		common.DoSaveDevFaultInfo(hyperPlaneFaultEvent, false)
	}
}

// getOriginalNetworkFaultCodes builds the baseline of original parameter plane (network) fault codes for diffing,
// which is extracted from device.NetworkFaultCodes and excludes detail custom parameter plane codes.
func getOriginalNetworkFaultCodes(networkFaultCodes []int64) []int64 {
	originalNetworkFaultCodes := make([]int64, 0, len(networkFaultCodes))
	for _, faultCode := range networkFaultCodes {
		// the UB port down fault code of the A960 series in UBG networking is stored in the network
		// field as the original code of the UBG ports. The RoCE network diff does not probe the UBG
		// ports, so the code must not take part in the comparison, otherwise a recover event would be
		// generated for every cycle while the UBG fault is still there
		if npuCommon.DetailCustomParameterPlaneFaultCodesSet.Has(faultCode) ||
			faultCode == common.UBPortDownCode {
			continue
		}
		originalNetworkFaultCodes = append(originalNetworkFaultCodes, faultCode)
	}
	return originalNetworkFaultCodes
}

// getOriginalHyperPlaneFaultCodes builds the baseline of original hyper plane fault codes for diffing,
// which is extracted from device.FaultCodes and excludes non-hyper-plane and detail custom hyper plane codes.
func getOriginalHyperPlaneFaultCodes(faultCodes []int64) []int64 {
	originalHyperPlaneFaultCodes := make([]int64, 0, len(faultCodes))
	for _, faultCode := range faultCodes {
		if !common.HyperPlaneFaultCodes.Has(faultCode) {
			continue
		}
		if npuCommon.DetailCustomFaultCodesSet.Has(faultCode) {
			continue
		}
		originalHyperPlaneFaultCodes = append(originalHyperPlaneFaultCodes, faultCode)
	}
	return originalHyperPlaneFaultCodes
}

func (tool *AscendTools) queryParameterPlaneStatusWithoutFaultCode(faultCodes []int64, device *common.NpuDevice) []int64 {
	newFaultCodes := faultCodes
	// Some scene which is not necessary to query the parameter plane status:
	// 1. A parameter plane fault code already exists, which means a fault event can be obtained.
	// 2. 310 series equipment without parameter plane
	// 3. A5 series equipment without UBOE Device
	if len(faultCodes) != 0 || tool.WithoutParameterPlane() {
		return newFaultCodes
	}
	linkStatus := tool.getParameterPlaneStatusCache(device.PhyID)
	hwlog.RunLog.Debugf("device %d link status : %s, network up ports: %d,network healthy: %s",
		device.PhyID, linkStatus.status, linkStatus.downPortsNum, device.NetworkHealth)
	if linkStatus.status == npuCommon.NPUNetworkLinkDownStatus {
		faultCode, hasFault := tool.generateOriginalFaultCodeFromParameterPlaneStatus(linkStatus)
		if hasFault {
			newFaultCodes = append(newFaultCodes, faultCode)
			hwlog.RunLog.Debugf("device %d generate network fault code %d based on link down fault ,"+
				"network health: %s", device.PhyID, faultCode, device.NetworkHealth)
		}
	}
	return newFaultCodes
}

func (tool *AscendTools) generateOriginalFaultCodeFromParameterPlaneStatus(networkStatus networkPlaneStatus) (int64, bool) {
	if networkStatus.downPortsNum == 0 {
		return 0, false
	}
	if tool.usesUBOEPorts() {
		return common.UBOEPortDownCode, true
	}
	return common.LinkDownFaultCode, true
}

func (tool *AscendTools) getParameterPlaneStatusCache(phyID int32) networkPlaneStatus {
	linkStatusCache, ok := parameterPlaneStatusCache[phyID]
	// wasDown records whether the cached status was already down before this query. When the down-state
	// throttle inside allowParameterPlaneStatusQuery allows and runs, it already seeds the down backoff via
	// parameterPlaneDownQueryAllowed; only a fresh query that newly detects down (the cache was empty or up)
	// needs to seed it here, otherwise lastCheck would be written twice in the same poll.
	wasDown := ok && linkStatusCache.status == npuCommon.NPUNetworkLinkDownStatus
	if !tool.allowParameterPlaneStatusQuery(phyID, linkStatusCache, ok) {
		return linkStatusCache
	}
	var status networkPlaneStatus
	if tool.usesUBOEPorts() {
		status = getUboeParameterPlaneStatus(phyID)
	} else {
		status = getRoceParameterPlaneStatus(phyID)
	}
	if status.status == npuCommon.NPUNetworkLinkDownStatus && !wasDown {
		parameterPlaneDownQueryBackoffFor(phyID).markChecked(time.Now())
	}
	// When the link recovers from down back to up, reset the down-query throttle backoff so the next down
	// period starts a fresh escalation from the shortest interval instead of continuing the stale ladder.
	if wasDown && status.status == npuCommon.NPUNetworkLinkUpStatus {
		delete(parameterPlaneDownQueryBackoff, phyID)
	}
	return status
}

// allowParameterPlaneStatusQuery decides whether to actively query the parameter plane link status. A
// known-down RoCE parameter plane link is queried at most once per short recover interval so
// that recovery is detected promptly; for the devices that report the parameter plane status through
// the UBOE ports and all other cases the five-minute rate limit applies, keeping the short recover
// interval scoped to the RoCE parameter plane only.
func (tool *AscendTools) allowParameterPlaneStatusQuery(phyID int32, cache networkPlaneStatus, cached bool) bool {
	if cached && cache.status == npuCommon.NPUNetworkLinkDownStatus && !tool.usesUBOEPorts() {
		return parameterPlaneDownQueryAllowed(phyID)
	}
	networkLimiter, ok := parameterPlaneLimiterMap[phyID]
	if !ok {
		hwlog.RunLog.Infof("init device %d network limiter", phyID)
		networkLimiter = rate.NewLimiter(
			rate.Every(common.EveryNetworkQueryDuration*time.Minute/common.NetworkQueryRateLimit),
			common.NetworkQueryRateLimit)
		parameterPlaneLimiterMap[phyID] = networkLimiter
	}
	return networkLimiter.Allow()
}

func getRoceParameterPlaneStatus(phyID int32) networkPlaneStatus {
	linkStatus, err := hccn.GetNPULinkStatus(phyID)
	if err != nil {
		hwlog.RunLog.Errorf("get device %d link status failed, err: %v", phyID, err)
		parameterPlaneStatusCache[phyID] = networkPlaneStatus{
			status:       npuCommon.NPUNetworkLinkDownStatus,
			downPortsNum: npuCommon.RoceParameterPlanePortAllDownCount,
		}
		return parameterPlaneStatusCache[phyID]
	}
	currentDownPortsNum := npuCommon.PortNoDownCount
	if linkStatus == npuCommon.NPUNetworkLinkDownStatus {
		currentDownPortsNum = npuCommon.RoceParameterPlanePortAllDownCount
	}
	parameterPlaneStatusCache[phyID] = networkPlaneStatus{
		status:       linkStatus,
		downPortsNum: currentDownPortsNum,
	}
	return parameterPlaneStatusCache[phyID]
}

// buildNetworkPlaneStatus builds network plane status from down ports count,
// link is down if any port is down, up otherwise
func buildNetworkPlaneStatus(downPortsNum int) networkPlaneStatus {
	status := npuCommon.NPUNetworkLinkDownStatus
	if downPortsNum <= npuCommon.PortNoDownCount {
		status = npuCommon.NPUNetworkLinkUpStatus
	}
	return networkPlaneStatus{status: status, downPortsNum: downPortsNum}
}

func getUboeParameterPlaneStatus(phyID int32) networkPlaneStatus {
	snapshot, err := hccn.GetUBPortsDownSnapshot(phyID)
	if err != nil {
		hwlog.RunLog.Errorf("device %d uboe port status query failed", phyID)
		snapshot.BondingDownCnt = npuCommon.UBOEParameterPlanePortAllDownCount
	}
	status := buildNetworkPlaneStatus(snapshot.BondingDownCnt)
	parameterPlaneStatusCache[phyID] = status
	return status
}

func (tool *AscendTools) withUBOEDevice() bool {
	return withUBOEDevicesMainBoardID.Has(int(tool.dmgr.GetMainBoardId()))
}

// WithoutParameterPlane indicate device has no parameter plane that can be queried actively.
// The parameter plane ports of the A960 series are reported through the UBOE ports in UBOE
// networking only. In UBG networking they are found by the hyper plane status query, so the
// parameter plane query, which reads the RoCE link status, is skipped in UBG networking and in any
// other networking.
func (tool *AscendTools) WithoutParameterPlane() bool {
	devType := tool.dmgr.GetDevType()
	if devType == api.Ascend960 {
		return !common.IsUBOENetworking()
	}
	return devType == api.Ascend310B ||
		devType == api.Ascend310P ||
		devType == api.Ascend310 ||
		tool.dmgr.GetDevType() == api.Ascend910A5 && !tool.withUBOEDevice()
}

func (tool *AscendTools) queryHyperPlaneStatusWithoutFaultCode(faultCodes []int64,
	device *common.NpuDevice) []int64 {
	newFaultCodes := faultCodes
	// Some scene which is not necessary to query the hyper plane status:
	// 1. A hyper plane fault code already exists, which means a fault event can be obtained.
	// 2. Non-A5 series equipment without hyper plane (UB ports).
	if len(faultCodes) != 0 || tool.WithoutHyperPlane() {
		return newFaultCodes
	}
	linkStatus := tool.getHyperPlaneStatusCache(device.PhyID)
	if linkStatus.downPortsNum < 0 {
		hwlog.RunLog.Warnf("device %d ub port status query failed, down ports num is %d, "+
			"skip generating hyper plane fault code", device.PhyID, linkStatus.downPortsNum)
		return newFaultCodes
	}
	if linkStatus.status == npuCommon.NPUNetworkLinkDownStatus {
		faultCode, hasFault := tool.generateOriginalFaultCodeFromHyperPlaneStatus(linkStatus)
		if hasFault {
			newFaultCodes = append(newFaultCodes, faultCode)
			hwlog.RunLog.Infof("device %d generate fault code %#x based on ub link down fault,"+
				" device health: %s", device.PhyID, faultCode, device.Health)
		}
	}
	return newFaultCodes
}

func (tool *AscendTools) generateOriginalFaultCodeFromHyperPlaneStatus(hyperStatus networkPlaneStatus) (int64, bool) {
	if hyperStatus.downPortsNum <= npuCommon.PortNoDownCount {
		return 0, false
	}
	return common.UBPortDownCode, true
}

func (tool *AscendTools) getHyperPlaneStatusCache(phyID int32) networkPlaneStatus {
	hyperPlaneLimiter, ok := hyperPlaneLimiterMap[phyID]
	if !ok {
		hwlog.RunLog.Infof("init device %d ub limiter", phyID)
		hyperPlaneLimiter = rate.NewLimiter(
			rate.Every(common.EveryNetworkQueryDuration*time.Minute/common.NetworkQueryRateLimit),
			common.NetworkQueryRateLimit)
		hyperPlaneLimiterMap[phyID] = hyperPlaneLimiter
	}
	linkStatusCache, ok := hyperPlaneStatusCache[phyID]
	if !hyperPlaneLimiter.Allow() && ok {
		return linkStatusCache
	}
	return getUBHyperPlaneStatus(phyID)
}

func getUBHyperPlaneStatus(phyID int32) networkPlaneStatus {
	snapshot, err := hccn.GetUBPortsDownSnapshot(phyID)
	if err != nil {
		invalidUBHyperPlanePortDownCount := -1
		snapshot.UBDownCnt = invalidUBHyperPlanePortDownCount
	}
	status := buildNetworkPlaneStatus(snapshot.UBDownCnt)
	hyperPlaneStatusCache[phyID] = status
	return status
}

// WithoutHyperPlane indicate device has no hyper plane (UB ports).
// The A960 series has UB ports as well. In UBG networking the UBG ports report the same port type
// and the same fault code as the hyper plane ports, they are split by the port position and handled
// by the parameter plane, and the hyper plane mending only counts the non-UBG ports.
func (tool *AscendTools) WithoutHyperPlane() bool {
	devType := tool.dmgr.GetDevType()
	return devType != api.Ascend910A5 && devType != api.Ascend960
}

// usesUBOEPorts reports whether the parameter plane status is reported through the UBOE ports. It is
// true for the A5 series, and for the A960 series in UBOE networking. Any other device reports the
// parameter plane status through the RoCE link.
func (tool *AscendTools) usesUBOEPorts() bool {
	devType := tool.dmgr.GetDevType()
	return devType == api.Ascend910A5 || (devType == api.Ascend960 && common.IsUBOENetworking())
}
