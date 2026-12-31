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

// Package server holds the implementation of registration to kubelet, k8s pod resource interface.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	v1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/cache"
	"k8s.io/kubelet/pkg/apis/deviceplugin/v1beta1"

	"Ascend-device-plugin/pkg/common"
	"Ascend-device-plugin/pkg/device"
	"Ascend-device-plugin/pkg/device/deviceswitch"
	"Ascend-device-plugin/pkg/device/hangdetection"
	"Ascend-device-plugin/pkg/kubeclient"
	"Ascend-device-plugin/pkg/next/devicefactory/customname"
	"Ascend-device-plugin/pkg/plugin/builtin"
	"ascend-common/api"
	"ascend-common/api/annotation"
	"ascend-common/api/label"
	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"ascend-common/common-utils/version"
	"ascend-common/devmanager"
	npuCommon "ascend-common/devmanager/common"
	"ascend-common/devmanager/dcmi"
)

var resourceVersion = ""

var acceleratorLabelMap = map[string]string{
	api.Ascend910:   label.Accelerator910Label,
	api.Ascend910B:  label.Accelerator910Label,
	api.Ascend910A3: label.Accelerator910Label,
	api.Ascend910A5: label.AcceleratorNPULabel,
	api.Ascend960:   label.AcceleratorNPULabel,
	api.Ascend310:   label.Accelerator310Label,
	api.Ascend310P:  label.Accelerator310PLabel,
}

const (
	memoryRadix                  = 1024
	nodeAnnotationUpdateInterval = 60

	faultConfigLocalVersion = "local file"
	jitterDuration          = 1000
)

// HwDevManager manages huawei device devices.
type HwDevManager struct {
	SwitchDevManager *deviceswitch.SwitchDevManager
	groupDevice      map[string][]*common.NpuDevice
	ServerMap        map[string]InterfaceServer
	allInfo          common.NpuAllInfo
	manager          device.DevManager
	RunMode          string
	WorkMode         string
	baseNPUInfo      map[string]*common.NpuBaseInfo
	ManagerLock      sync.Mutex
	ContainerRuntime string
	unifiedResetMgr  *UnifiedHotResetManager
	labelGroup       *label.Group
	annotationGroup  *annotation.Group
	softShareManager *softShareManager
}

type shareDevResourceQuota struct {
	aicoreQuota      int
	hbmQuota         int
	schedulingPolicy int
}

// NewHwDevManager function is used to new a dev manager.
func NewHwDevManager(devM devmanager.DeviceInterface) *HwDevManager {
	var hdm HwDevManager
	if err := hdm.setAscendManager(devM); err != nil {
		hwlog.RunLog.Errorf("init hw dev manager failed, err: %v", err)
		return nil
	}
	if err := hdm.setAllDeviceAndType(); err != nil {
		hwlog.RunLog.Errorf("set all device and type failed, err: %v", err)
		return nil
	}
	if err := device.InitAllNumaNodeInfo(hdm.manager.GetDmgr(), &hdm.allInfo); err != nil {
		hwlog.RunLog.Errorf("init all numa node info failed, err: %v", err)
		// ignore err because numa node info is not critical
	}
	device.InitResetInfoMgr(hdm.manager.GetKubeClient())
	if err := hdm.checkSupportedProductType(); err != nil {
		hwlog.RunLog.Errorf("check supported product type failed, err: %v", err)
		return nil
	}
	hdm.setSuperPodInfo()
	hdm.initMarkerGroups()
	if err := hdm.UpdateNode(); err != nil {
		hwlog.RunLog.Errorf("update node label failed, err: %v", err)
		return nil
	}

	kubeClient := hdm.manager.GetKubeClient()
	if kubeClient != nil {
		deviceType := hdm.manager.GetDmgr().GetDevType()
		if !customname.IsOldDeviceType(deviceType) {
			hwlog.RunLog.Info("current device type changes to Huawei.com/npu, delete old resource name")
			err := kubeClient.RemoveOldResource(api.HuaweiAscend910)
			if err != nil {
				hwlog.RunLog.Errorf("failed to delete old resource name: %v", err)
				return nil
			}
			hwlog.RunLog.Info("delete old resource name success")
		}
	}

	if err := hdm.initPluginServer(); err != nil {
		hwlog.RunLog.Errorf("init plugin server failed, err: %v", err)
		return nil
	}
	hdm.registerSoftSharePodDeleteHandler()
	if runtime, err := hdm.manager.GetKubeClient().GetContainerRuntime(); err == nil {
		hdm.ContainerRuntime = runtime
	}
	return &hdm
}

func (hdm *HwDevManager) setAscendManager(dmgr devmanager.DeviceInterface) error {
	devType := dmgr.GetDevType()
	if !common.ParamOption.PresetVDevice && devType != api.Ascend310P && devType != api.Ascend910B &&
		devType != api.Ascend910A3 {
		return fmt.Errorf("only 310p, 910a2 and 910a3 support to set presetVirtualDevice false")
	}
	common.ParamOption.RealCardType = devType
	switch devType {
	case api.Ascend310, api.Ascend310B:
		hdm.RunMode = api.Ascend310
		hdm.manager = device.NewHwAscend310Manager()
	case api.Ascend910A, api.Ascend910B, api.Ascend910A3, api.Ascend910A5, api.Ascend960:
		hdm.RunMode = api.Ascend910
		hdm.manager = device.NewHwAscend910Manager()
		hdm.WorkMode = dmgr.GetNpuWorkMode()
	case api.Ascend310P:
		hdm.RunMode = api.Ascend310P
		hdm.manager = device.NewHwAscend310PManager()
	default:
		hwlog.RunLog.Error("found an unsupported device type")
		return fmt.Errorf("an unsupported device type")
	}
	hdm.manager.SetDmgr(dmgr)
	productTypes, err := hdm.manager.GetDmgr().GetAllProductType()
	if err != nil {
		return err
	}
	common.ParamOption.ProductTypes = productTypes
	if err = common.CheckCardUsageMode(common.ParamOption.Use310PMixedInsert, productTypes); err != nil {
		return err
	}

	if common.ParamOption.BuildScene != common.EdgeScene {
		aiCoreCount, err := hdm.manager.GetChipAiCoreCount()
		if err != nil {
			hwlog.RunLog.Errorf("get chip aicore count failed, err: %v", err)
			return err
		}
		common.ParamOption.AiCoreCount = aiCoreCount
	}
	return nil
}

// initMarkerGroups pre-initializes the label and annotation groups.
// This is called once during initialization, not on every updateNode call.
func (hdm *HwDevManager) initMarkerGroups() {
	hdm.labelGroup = label.NewLabelGroup(
		&chipNameLabeler{hdm: hdm},
		&serverTypeLabeler{hdm: hdm},
		&driverVersionLabeler{hdm: hdm},
		&acceleratorLabeler{hdm: hdm},
		&topologyLabeler{hdm: hdm},
		&chipMemoryLabeler{hdm: hdm},
		&chipBoardIDLabeler{hdm: hdm},
		&chipProductTypeLabeler{hdm: hdm},
		&acceleratorTypeLabeler{hdm: hdm},
	)

	hdm.annotationGroup = annotation.NewAnnotationGroup(
		&cardTypeAnnotator{hdm: hdm},
		&baseInfoAnnotator{hdm: hdm},
		&vdieDdieAnnotator{hdm: hdm},
		&serialNumberAnnotator{hdm: hdm},
		&serverTypeAnnotator{hdm: hdm},
		&superPodInfoAnnotator{hdm: hdm},
		&topologyAnnotator{hdm: hdm},
	)
}

// UpdateNode update server type, like Ascend910-32, and label of 910b infer card
// other common label will be updated in the future
func (hdm *HwDevManager) UpdateNode() error {
	if common.ParamOption.BuildScene == common.EdgeScene {
		return nil
	}
	hdm.manager.GetKubeClient().InitPodInformer()
	hwlog.RunLog.Info("init kube client success")

	return hdm.updateNode()
}

// getDevType get device type for node annotation
func getDevType(cardType string) string {
	if customname.IsOldDeviceType(cardType) {
		if strings.Contains(cardType, common.DevA3) {
			return common.DevA3
		}
		return ""
	}
	return api.NPULowerCase
}

func (hdm *HwDevManager) updateNode() error {
	oldNode, err := hdm.manager.GetKubeClient().GetNode()
	if err != nil || oldNode == nil {
		hwlog.RunLog.Errorf("failed to get node, err: %v, node is nil: %v", err, oldNode == nil)
		return err
	}
	// rank table needs this info for A5
	hdm.SetNodeInternalIPInK8s(oldNode)

	chipNames := hdm.getAllChipNames()
	isHeterogeneous := len(chipNames) > 1
	if isHeterogeneous {
		hwlog.RunLog.Warnf("heterogeneous chips detected: %v, skipping chip-level single-value labels", chipNames)
	}

	ctx := &label.NodeContext{
		Node:            oldNode,
		IsHeterogeneous: isHeterogeneous,
	}

	newLabelMap, err := hdm.labelGroup.WriteAll(ctx)
	if err != nil {
		hwlog.RunLog.Errorf("failed to generate node labels, err: %v", err)
		return err
	}

	newAnnotationMap, err := hdm.annotationGroup.WriteAll(ctx)
	if err != nil {
		hwlog.RunLog.Errorf("failed to generate node annotations, err: %v", err)
		return err
	}

	if len(newLabelMap) == 0 && len(newAnnotationMap) == 0 {
		return nil
	}

	newNode := oldNode.DeepCopy()
	labelRegex := regexp.MustCompile(common.LabelValueRegex)
	for key, value := range newLabelMap {
		if !labelRegex.MatchString(value) {
			hwlog.RunLog.Errorf("skip invalid label value %v, key: %v,", value, key)
			continue
		}
		newNode.Labels[key] = value
	}
	for key, value := range newAnnotationMap {
		newNode.Annotations[key] = value
	}

	// Add random jitter (0~1s) before first attempt to avoid all nodes hitting apiserver simultaneously
	time.Sleep(time.Duration(rand.Intn(jitterDuration)) * time.Millisecond)

	for i := 0; i < common.RetryUpdateCount; i++ {
		if _, _, err = hdm.manager.GetKubeClient().PatchNodeState(oldNode, newNode); err == nil {
			hwlog.RunLog.Info("update node label/annotation success")
			return nil
		}
		hwlog.RunLog.Warnf("failed to patch new label/annotation to node, err: %s, retry count: %d", err.Error(), i+1)
		time.Sleep(time.Second)
	}
	return fmt.Errorf("update node label/annotation failed")
}

func (hdm *HwDevManager) getNpuBaseInfo() map[string]*common.NpuBaseInfo {
	ipMap := make(map[string]*common.NpuBaseInfo, len(hdm.allInfo.AllDevs))
	for index, dev := range hdm.allInfo.AllDevs {
		tmpDev := dev
		levelList := hdm.getLevelList(&tmpDev)
		var devID *int32
		if api.IsNPUResourceDeviceType(common.ParamOption.RealCardType) {
			devID = &tmpDev.LogicID
		}
		ipMap[tmpDev.DeviceName] = &common.NpuBaseInfo{
			DeviceID:      devID,
			IP:            tmpDev.IP,
			SuperDeviceID: tmpDev.SuperDeviceID,
			// node baseDeviceInfo levelList -> rank table for A5
			LevelList: levelList,
		}
		hdm.allInfo.AllDevs[index].LevelList = levelList
	}
	return ipMap
}

func (hdm *HwDevManager) setAllDeviceAndType() error {
	kubeClient, err := kubeclient.NewClientK8s()
	if err != nil {
		hwlog.RunLog.Errorf("init k8s client failed err: %v", err.Error())
		return err
	}
	hdm.manager.SetKubeClient(kubeClient)

	if hdm.allInfo, err = hdm.manager.GetNPUs(); err != nil {
		return err
	}
	if len(hdm.allInfo.AllDevTypes) == 0 {
		return fmt.Errorf("no devices type found")
	}
	if len(hdm.allInfo.AllDevs) == 0 {
		return fmt.Errorf("no devices found")
	}
	hdm.groupDevice = device.ClassifyDevices(hdm.allInfo.AllDevs, hdm.allInfo.AllDevTypes)
	return nil
}

func (hdm *HwDevManager) getSuperPodInfo() common.SuperPodInfo {
	result := common.SuperPodInfo{
		ScaleType:    common.ScaleTypeAbnormal,
		SuperPodId:   common.SuperPodIdAbnormal,
		ServerId:     common.ServerIdAbnormal,
		RackId:       common.RackIdAbnormal,
		SuperPodType: common.SuperPodTypeAbnormal,
		Reserve:      make([]int32, 0),
	}
	for _, npuDevices := range hdm.groupDevice {
		for _, npuDevice := range npuDevices {
			superPodInfo, err := hdm.manager.GetDmgr().GetSuperPodInfo(npuDevice.LogicID)
			if err != nil {
				hwlog.RunLog.Warnf("failed to get super pod info, error: %v", err)
				continue
			}
			if api.IsNPUResourceDeviceType(common.ParamOption.RealCardType) && int(superPodInfo.RackId) < 0 {
				hwlog.RunLog.Warnf("failed to get super pod info, rack id invalid: %v", superPodInfo.RackId)
				continue
			}
			hwlog.RunLog.Infof("get super pod info: %v", superPodInfo)
			npuDevice.SuperDeviceID = superPodInfo.SdId
			if result.ScaleType != common.ScaleTypeAbnormal {
				continue
			}
			result = common.SuperPodInfo{
				ScaleType:    int32(superPodInfo.ScaleType),
				SuperPodId:   int32(superPodInfo.SuperPodId),
				ServerId:     int32(superPodInfo.ServerId),
				RackId:       int32(superPodInfo.RackId),
				SuperPodType: int32(superPodInfo.SuperPodType),
				InterconType: int32(superPodInfo.InterconType),
			}
			for i := 0; i < len(superPodInfo.Reserve); i++ {
				result.Reserve = append(result.Reserve, int32(superPodInfo.Reserve[i]))
			}
		}
	}

	return result
}

// setSuperPodInfo get super pod info then cache it
func (hdm *HwDevManager) setSuperPodInfo() {
	superPodInfo := hdm.getSuperPodInfo()
	hwlog.RunLog.Infof("get super pod id: %d, server index: %d", superPodInfo.SuperPodId, superPodInfo.ServerId)
	hdm.manager.SetSuperPodID(superPodInfo.SuperPodId)
	hdm.manager.SetServerIndex(superPodInfo.ServerId)
	if api.IsNPUResourceDeviceType(common.ParamOption.RealCardType) {
		hwlog.RunLog.Infof("get rack id: %d", superPodInfo.RackId)
		hdm.manager.SetRackID(superPodInfo.RackId)
		hwlog.RunLog.Infof("get super pod type: %d", superPodInfo.SuperPodType)
		if _, exist := hcclTopoFilePathMap[superPodInfo.SuperPodType]; !exist &&
			!npuCommon.Is960Chip(common.ParamOption.RealCardType) {
			hwlog.RunLog.Warnf("device super pod type[%d] invalid", superPodInfo.SuperPodType)
		}
		hdm.manager.SetSuperPodType(superPodInfo.SuperPodType)
		hwlog.RunLog.Infof("get interconnect type: %d", superPodInfo.InterconType)
		hdm.manager.SetInterconType(superPodInfo.InterconType)
		hwlog.RunLog.Infof("get super pod size: %d", superPodInfo.ScaleType)
		hdm.manager.SetSuperPodSize(superPodInfo.ScaleType)
	}

	// cache the interconnect type for the A960 fault judgement
	if common.ParamOption.RealCardType == api.Ascend960 {
		common.ParamOption.SuperPodInterconType = uint32(superPodInfo.InterconType)
		hwlog.RunLog.Infof("get super pod intercon type: %d", common.ParamOption.SuperPodInterconType)
	}
}

func (hdm *HwDevManager) initPluginServer() error {
	hdm.ServerMap = make(map[string]InterfaceServer, len(hdm.allInfo.AllDevTypes))
	defaultDevices, err := common.GetDefaultDevices(common.ParamOption.GetFdFlag)
	if err != nil {
		hwlog.RunLog.Error("get default device error")
		return err
	}
	hdm.softShareManager = newSoftShareManager()
	if !common.ParamOption.PresetVDevice {
		hdm.ServerMap[common.AiCoreResourceName] = newPluginServer(common.AiCoreResourceName,
			hdm.allInfo.AICoreDevs, defaultDevices, hdm.manager, hdm.softShareManager)
		return nil
	}
	for _, deviceType := range hdm.allInfo.AllDevTypes {
		hdm.ServerMap[deviceType] = newPluginServer(deviceType, hdm.groupDevice[deviceType], defaultDevices,
			hdm.manager, hdm.softShareManager)
	}
	return nil
}

func (hdm *HwDevManager) registerSoftSharePodDeleteHandler() {
	if !common.IsSupportSoftShareDevice() {
		return
	}
	kubeClient := hdm.manager.GetKubeClient()
	if kubeClient == nil || kubeClient.PodInformer == nil {
		hwlog.RunLog.Warn("kubeClient or PodInformer is nil, skip registering soft share pod delete handler")
		return
	}
	for _, server := range hdm.ServerMap {
		ps, ok := server.(*PluginServer)
		if !ok {
			continue
		}
		kubeClient.PodInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
			DeleteFunc: ps.handleSoftSharePodDelete,
		})
		hwlog.RunLog.Info("registered soft share pod delete handler")
	}
}

func (hdm *HwDevManager) checkSupportedProductType() error {
	if !common.ParamOption.PresetVDevice && common.IsContainAtlas300IDuo() {
		return fmt.Errorf("%s is not supported to dynamic virtual instance", common.Atlas300IDuo)
	}
	return nil
}

// GetNPUs will set device default health, actually, it should be based on the last status if exist
func (hdm *HwDevManager) updateDeviceHealth(curAllDevs []common.NpuDevice) {
	lastAllDevs := make(map[string]int, len(hdm.allInfo.AllDevs))
	for index, dev := range hdm.allInfo.AllDevs {
		lastAllDevs[dev.DeviceName] = index
	}
	for i, dev := range curAllDevs {
		if index, exist := lastAllDevs[dev.DeviceName]; exist && index < len(hdm.allInfo.AllDevs) {
			curAllDevs[i].Health = hdm.allInfo.AllDevs[index].Health
			curAllDevs[i].NetworkHealth = hdm.allInfo.AllDevs[index].NetworkHealth
			curAllDevs[i].FaultCodes = hdm.allInfo.AllDevs[index].FaultCodes
			curAllDevs[i].AlarmRaisedTime = hdm.allInfo.AllDevs[index].AlarmRaisedTime
			curAllDevs[i].NetworkFaultCodes = hdm.allInfo.AllDevs[index].NetworkFaultCodes
			curAllDevs[i].NetworkAlarmRaisedTime = hdm.allInfo.AllDevs[index].NetworkAlarmRaisedTime
		}
	}
}

func (hdm *HwDevManager) updateAllInfo() error {
	if common.ParamOption.PresetVDevice {
		return nil
	}
	element, exist := hdm.ServerMap[common.AiCoreResourceName]
	if !exist {
		return fmt.Errorf("not found %s plugin server", common.AiCoreResourceName)
	}
	pluginServer, ok := element.(*PluginServer)
	if !ok {
		return fmt.Errorf("serverMap convert %s failed", common.AiCoreResourceName)
	}
	err := pluginServer.DestroyNotUsedVNPU()
	if err != nil {
		return err
	}
	if err := hdm.manager.CheckDeviceTypeLabel(); err != nil {
		hwlog.RunLog.Warnf("device type label may not correct, %v", err)
	}
	allInfo, err := hdm.manager.GetNPUs()
	if err != nil {
		return err
	}
	hdm.updateDeviceHealth(allInfo.AllDevs)
	hdm.groupDevice = device.ClassifyDevices(allInfo.AllDevs, allInfo.AllDevTypes)
	hdm.allInfo = allInfo
	return nil
}

func (hdm *HwDevManager) handleDeviceInfoUpdate(ctx context.Context, initTime *time.Time) {
	common.LockAllDeviceInfo()
	defer common.UnlockAllDeviceInfo()

	if err := hdm.updateAllInfo(); err != nil {
		hwlog.RunLog.Error(err)
		return
	}
	hdm.syncCM(ctx, hdm.groupDevice)

	// complete the fault codes that cannot be reported by the event subscribe interface
	hdm.mendSubscribeFaultEvents()
	if err := hdm.updatePodAnnotation(); err != nil {
		hwlog.RunLog.Error(err)
	}
	hdm.updateDeviceUsedInfo(hdm.groupDevice)
	hdm.notifyToK8s(ctx, initTime)

	// if node annotation has reset fail devices but all devices are healthy, clear node annotation
	hdm.checkNodeResetInfo()
	hdm.useVolcanoNotify()
	hdm.unifiedHotReset()
	common.DelOnceRecoverFault(hdm.groupDevice)
	common.DelOnceFrequencyFault()
	common.Synchronize = true
}

func (hdm *HwDevManager) loadFaultCodeAndDeviceInfoCm(ctx context.Context) {
	// when device-plugin is started, the value of ManuallySeparateNPU and upgrade fault reason in device info configmap
	// needs to be written into cache to prevent manually separate npu IDs in cache from been lost
	interval := hdm.loadFaultCode()
	hwlog.RunLog.Infof("init poll interval is %d", interval)
	hdm.manager.LoadDeviceInfoCm(ctx)
	hdm.loadDeviceFaultFromUpgradeReason()
	go hdm.pollFaultCodeCM(ctx, interval)
}

func (hdm *HwDevManager) loadDeviceFaultFromUpgradeReason() {
	for _, devices := range hdm.groupDevice {
		for _, npuDevice := range devices {
			faultLevelAndTime := common.GetUpgradeFaultLevelAndTime(npuDevice.LogicID, common.AllFaultMode)
			for code, levelAndTime := range faultLevelAndTime {
				faultInfo := npuCommon.DevFaultInfo{
					EventID:         code,
					LogicID:         npuDevice.LogicID,
					Assertion:       npuCommon.FaultOccur,
					AlarmRaisedTime: levelAndTime.FaultTime,
				}
				common.DoSaveDevFaultInfo(faultInfo, false)
			}
		}
	}
	hdm.manager.UpdateHealth(hdm.groupDevice, hdm.allInfo.AICoreDevs, hdm.RunMode)
	for _, devices := range hdm.groupDevice {
		for _, npuDevice := range devices {
			common.SetDeviceInit(npuDevice.LogicID)
		}
	}
}

// ListenDevice ListenDevice coroutine
func (hdm *HwDevManager) ListenDevice(ctx context.Context) {
	hwlog.RunLog.Info("starting the listen device")
	hdm.subscribeFaultEvent()
	if common.ParamOption.RealCardType == api.Ascend910A3 && common.ParamOption.EnableSwitchFault {
		// will set a goroutine to query all switch faults every 5 min
		go hdm.SwitchDevManager.GetSwitchFaultCodeByInterval(ctx, time.Second*common.GetSwitchFaultCodeInterval)
	}
	hdm.loadFaultCodeAndDeviceInfoCm(ctx)
	go hdm.Serve(ctx)
	if common.ParamOption.CheckCachedPods {
		go hdm.manager.GetKubeClient().PodInformerInspector(ctx)
	}
	go hdm.updateNodeAnnotations(ctx)

	// report device fault to k8s event
	go hdm.manager.WriteFaultToEvent(ctx)

	hdm.startFaultProducer(ctx)

	initTime := time.Now()
	ticker := time.NewTicker(time.Duration(common.ParamOption.ListAndWatchPeriod) * time.Second)
	defer ticker.Stop()
	triggerTicker := time.NewTicker(time.Second)
	defer triggerTicker.Stop()
	for {
		select {
		case _, ok := <-ctx.Done():
			if !ok {
				hwlog.RunLog.Info("catch stop signal channel closed")
			}
			hwlog.RunLog.Info("listen device stop")
			return
		case <-triggerTicker.C:
			hdm.parseTriggers(ctx, initTime)
		case <-ticker.C:
			hwlog.RunLog.Debug("Periodic device info update")
			hdm.handleDeviceInfoUpdate(ctx, &initTime)
		}
	}
}

func (hdm *HwDevManager) updateNodeAnnotations(ctx context.Context) {
	ticker := time.NewTicker(nodeAnnotationUpdateInterval * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hdm.doUpdateNodeAnnotations()
		}
	}
}

func (hdm *HwDevManager) doUpdateNodeAnnotations() {
	baseInfoChange, newBaseInfo := hdm.compareBaseNPUInfo()
	if !baseInfoChange {
		hwlog.RunLog.Debug("npu IP is not changed")
		return
	}
	hwlog.RunLog.Info("base npu info changed, update node annotation")
	mashaledNpuInfo, err := json.Marshal(newBaseInfo)
	if err != nil {
		hwlog.RunLog.Errorf("failed to marshal device ip map, err: %v", err)
		return
	}

	for i := 0; i < common.RetryUpdateCount; i++ {
		// Dual-write old + new standardized key in a single API call
		if err = hdm.manager.GetKubeClient().AddAnnotations(map[string]string{
			annotation.BaseDevInfoAnnoDeprecated: string(mashaledNpuInfo),
			annotation.NPUBaseDevInfosAnnotation: string(mashaledNpuInfo),
		}); err == nil {
			hwlog.RunLog.Info("update node annotations success")
			hdm.baseNPUInfo = newBaseInfo
			return
		}
		hwlog.RunLog.Warnf("failed to patch annotations to node, err: %s, retry count: %d", err.Error(), i+1)
		time.Sleep(time.Second)
	}
}

// AddVersionToNodeAnnotation add version to node annotation
func (hdm *HwDevManager) AddVersionToNodeAnnotation(info version.Info, componentName string) {
	if hdm == nil {
		hwlog.RunLog.Error("illegal input, hdm is nil")
		return
	}
	if err := version.ReportVersionToNodeAnnotation(hdm.manager.GetKubeClient(), info, componentName); err != nil {
		hwlog.RunLog.Error(err)
	}
}

func (hdm *HwDevManager) compareBaseNPUInfo() (bool, map[string]*common.NpuBaseInfo) {
	baseInfoChange := false
	newInfo := make(map[string]*common.NpuBaseInfo, len(hdm.baseNPUInfo))
	for _, dev := range hdm.allInfo.AllDevs {
		info, ok := hdm.baseNPUInfo[dev.DeviceName]
		if !ok {
			continue
		}
		newItem := &common.NpuBaseInfo{
			IP:            info.IP,
			SuperDeviceID: info.SuperDeviceID,
		}

		newInfo[dev.DeviceName] = newItem

		ip, err := hdm.manager.GetDeviceIP(dev.DevType, int(dev.PhyID))
		if err != nil {
			hwlog.RunLog.Warnf("get %s device ip failed, err: %v", dev.DeviceName, err)
			continue
		}
		if info.IP != ip {
			baseInfoChange = true
			newItem.IP = ip
		}
	}

	return baseInfoChange, newInfo
}

func (hdm *HwDevManager) parseTriggers(ctx context.Context, initTime time.Time) {
	select {
	case <-common.GetUpdateChan():
		hwlog.RunLog.Info("Received update trigger, processing device info update")
		hdm.handleDeviceInfoUpdate(ctx, &initTime)
	default:
		hwlog.RunLog.Debug("No update trigger, skipping device info update")
	}
}

func deepCopyGroupDevice(groupDevice map[string][]*common.NpuDevice) map[string][]*common.NpuDevice {
	newGroupDevice := make(map[string][]*common.NpuDevice, len(groupDevice))
	for deviceType, npuDevices := range groupDevice {
		newNpuDevices := make([]*common.NpuDevice, 0, len(npuDevices))
		for _, npuDevice := range npuDevices {
			newNpuDevice := &common.NpuDevice{
				FaultCodes:             npuDevice.FaultCodes,
				AlarmRaisedTime:        npuDevice.AlarmRaisedTime,
				NetworkFaultCodes:      npuDevice.NetworkFaultCodes,
				NetworkAlarmRaisedTime: npuDevice.NetworkAlarmRaisedTime,
				FaultTimeMap:           npuDevice.FaultTimeMap,
				DevType:                npuDevice.DevType,
				DeviceName:             npuDevice.DeviceName,
				Health:                 npuDevice.Health,
				NetworkHealth:          npuDevice.NetworkHealth,
				IP:                     npuDevice.IP,
				LogicID:                npuDevice.LogicID,
				PhyID:                  npuDevice.PhyID,
				CardID:                 npuDevice.CardID,
				Status:                 npuDevice.Status,
				PodUsed:                npuDevice.PodUsed,
				UsedAicoreQuota:        npuDevice.UsedAicoreQuota,
				UsedHbmQuota:           npuDevice.UsedHbmQuota,
			}
			newNpuDevices = append(newNpuDevices, newNpuDevice)
		}
		newGroupDevice[deviceType] = newNpuDevices
	}
	return newGroupDevice
}

func (hdm *HwDevManager) updateDeviceUsedInfo(groupDevice map[string][]*common.NpuDevice) {
	podUsedChips := hdm.manager.GetKubeClient().GetPodsUsedNPUByKlt()
	hwlog.RunLog.Debugf("update deviceUsedInfo podUsedChips: %v", podUsedChips)
	for _, devices := range groupDevice {
		for _, deviceInfo := range devices {
			deviceInfo.PodUsed = podUsedChips.Has(deviceInfo.DeviceName)
		}
	}
}

func (hdm *HwDevManager) pluginNotify(classifyDev []*common.NpuDevice, devType string) {
	serverMap, ok := hdm.ServerMap[devType]
	if !ok {
		hwlog.RunLog.Warnf("server map (%s) not exist", devType)
		return
	}
	pluginServer, ok := serverMap.(*PluginServer)
	if !ok {
		hwlog.RunLog.Warnf("pluginServer (%s) not ok", devType)
		return
	}
	if !pluginServer.Notify(classifyDev) {
		hwlog.RunLog.Warnf("deviceType(%s) notify failed, server may not start, please check", devType)
	}
}

func (hdm *HwDevManager) notifyToK8s(ctx context.Context, initTime *time.Time) {
	oldGroupDevice := deepCopyGroupDevice(hdm.groupDevice)
	hdm.manager.UpdateHealth(hdm.groupDevice, hdm.allInfo.AICoreDevs, hdm.RunMode)

	isDevStateChange := hdm.manager.GetChange(hdm.groupDevice, oldGroupDevice)

	for devType, isChanged := range isDevStateChange {
		server := hdm.ServerMap[devType]
		if server == nil {
			continue
		}
		if !isChanged &&
			(time.Now().Sub(*initTime) < time.Minute || server.LastSendSuccess()) &&
			time.Now().Sub(*initTime) < time.Hour {
			continue
		}
		*initTime = time.Now()
		if !common.ParamOption.PresetVDevice {
			hdm.pluginNotify(hdm.allInfo.AICoreDevs, common.AiCoreResourceName)
			return
		}
		hdm.pluginNotify(hdm.groupDevice[devType], devType)
	}
}

// InitUnifiedResetMgr initializes the unified hot reset manager
func (hdm *HwDevManager) InitUnifiedResetMgr() error {
	if hdm.unifiedResetMgr != nil {
		return nil
	}
	hdm.unifiedResetMgr = NewUnifiedHotResetManager(
		hdm.manager.GetDmgr(), hdm.manager, hdm.manager.GetKubeClient())
	pm, err := builtin.InitPluginManager(hdm.manager.GetDmgr(), hdm.manager.GetKubeClient())
	if err != nil {
		hwlog.RunLog.Errorf("init plugin manager failed: %v", err)
		return err
	}
	hdm.unifiedResetMgr.SetPluginManager(pm)
	return nil
}

func (hdm *HwDevManager) unifiedHotReset() {
	hdm.unifiedResetMgr.UnifiedHotReset(hdm.groupDevice)
}

func (hdm *HwDevManager) chipHotReset() {
	// both 910B[A800IA2] and 310 will be used as infer device
	if common.ParamOption.HotReset != common.HotResetInfer {
		hwlog.RunLog.Debugf("infer device hot reset mode error: %d", common.ParamOption.HotReset)
		return
	}
	prClient := NewPodResource()
	for devType, devices := range hdm.groupDevice {
		if common.IsVirtualDev(devType) || len(devices) == 0 {
			continue
		}
		if common.IsContainAtlas300IDuo() {
			hdm.resetDuoCard(devType, devices, prClient)
			continue
		}
		hdm.resetCommonInferCard(devType, devices, prClient)
	}
}

func (hdm *HwDevManager) resetCommonInferCard(devType string, devices []*common.NpuDevice, prClient *PodResource) {
	if hdm == nil || len(hdm.allInfo.AllDevs) == 0 {
		hwlog.RunLog.Error("invalid params")
		return
	}
	if common.ParamOption.RealCardType == api.Ascend910A3 {
		hdm.ResetServerForA3(devType, devices, prClient)
		return
	}

	if common.ParamOption.RealCardType == api.Ascend910B {
		boardId, err := hdm.manager.GetServerBoardId(hdm.allInfo.AllDevs[common.FirstDevice].LogicID)
		if err != nil {
			hwlog.RunLog.Error(err)
			return
		}
		if boardId == common.A800IA2NoneHccsBoardId || boardId == common.A800IA2NoneHccsBoardIdOld ||
			boardId == common.A300IA2BoardId || boardId == common.A300IA2GB64BoardId {
			hdm.ResetWithoutHccsServer(devType, devices, prClient)
			return
		}
		hdm.ResetHccsServer(devType, devices, prClient)
		return
	}
	for _, device := range devices {
		if device.Health == v1beta1.Healthy {
			continue
		}
		if !hdm.isPodRemove(devType, device, prClient) {
			continue
		}
		if !hdm.checkNoProc(device.LogicID) {
			continue
		}
		hdm.hotReset(device, []*common.NpuDevice{device})
	}
}

// ResetWithoutHccsServer reset server without hccs, which can reset one card at one time
func (hdm *HwDevManager) ResetWithoutHccsServer(devType string, devices []*common.NpuDevice, prClient *PodResource) {
	for _, device := range devices {
		inReset := hdm.manager.GetIfCardsInResetting(device.LogicID)
		resetFailedTimes := hdm.manager.GetResetFailedTimes(device.LogicID)
		if device.Health == v1beta1.Healthy {
			hwlog.RunLog.Debugf("Ascend910-%d is health, would not reset", device.LogicID)
			continue
		}
		if inReset {
			hwlog.RunLog.Warnf("Ascend910-%d is inReset, would not reset", device.LogicID)
			continue
		}
		if resetFailedTimes >= common.MaxResetTimes {
			hwlog.RunLog.Warnf("Ascend910-%d exceeds MaxResetTimes, would not reset", device.LogicID)
			continue
		}
		if !hdm.isPodRemove(devType, device, prClient) {
			hwlog.RunLog.Warnf("Ascend910-%d contains pod, would not reset", device.LogicID)
			continue
		}
		if !hdm.checkNoProc(device.LogicID) {
			hwlog.RunLog.Warnf("Ascend910-%d contains proc, would not reset", device.LogicID)
			continue
		}
		// to avoid blocking for minutes
		go hdm.hotReset(device, []*common.NpuDevice{device})
	}
}

func (hdm *HwDevManager) checkNoProc(logicID int32) bool {
	logicIDForCompare := fmt.Sprintf("Ascend910-%d", logicID)
	processInfo, err := hdm.manager.GetDmgr().GetDevProcessInfo(logicID)
	if err != nil || processInfo == nil {
		hwlog.RunLog.Errorf("failed to get device process, logicId: %s, err: %v, devProcessInfo: %v",
			logicIDForCompare, err, processInfo)
		return false
	}
	if processInfo.ProcNum != 0 {
		hwlog.RunLog.Errorf("found busy chip: %v", logicIDForCompare)
		return false
	}
	return true
}

// ResetHccsServer try to reset server with hccs, which need to reset all cards at once
func (hdm *HwDevManager) ResetHccsServer(devType string, devices []*common.NpuDevice, prClient *PodResource) {
	//  if all cards are healthy will do no more action, to log less
	allHealthy := true
	for _, npu := range devices {
		allHealthy = allHealthy && (npu.Health == v1beta1.Healthy)
	}
	if hdm.manager.GetResetFailedTimes(common.FirstDevice) > common.MaxResetTimes {
		hwlog.RunLog.Warnf("reset failed more than %d times without success, hot reset will be disabled "+
			"util device-plugin restarted", common.MaxResetTimes)
		return
	}
	if allHealthy || hdm.manager.GetIfCardsInResetting(common.FirstDevice) {
		return
	}

	freeDeviceNum := 0
	needReset := false
	for _, device := range devices {
		if device.Health != v1beta1.Healthy {
			needReset = true
		}
		if !hdm.isPodRemove(devType, device, prClient) {
			break
		}
		if !hdm.checkNoProc(device.LogicID) {
			break
		}
		freeDeviceNum++
	}

	if needReset && freeDeviceNum == common.Ascend910BRingsNumTrain {
		if common.FirstDevice >= len(devices) {
			hwlog.RunLog.Errorf("index out of range: giving devices index %d, "+
				"real length %d", common.FirstDevice, len(devices))
			return
		}
		hdm.hotReset(devices[common.FirstDevice], devices)
	}
}

// ResetServerForA3 reset server device for a3
func (hdm *HwDevManager) ResetServerForA3(devType string, devices []*common.NpuDevice, prClient *PodResource) {
	coverIdSet := sets.NewInt32()
	for _, npuDevice := range devices {
		if npuDevice.Health == v1beta1.Healthy || coverIdSet.Has(npuDevice.LogicID) {
			continue
		}
		cardID, deviceID, err := hdm.manager.GetDmgr().GetCardIDDeviceID(npuDevice.LogicID)
		if err != nil {
			hwlog.RunLog.Errorf("get card id and device id failed, logic id: %d err: %v",
				npuDevice.LogicID, err)
			continue
		}
		logicIDs, err := hdm.manager.GetAssociatedLogicIDs(npuDevice.LogicID, cardID, deviceID)
		if err != nil || len(logicIDs) == 0 {
			hwlog.RunLog.Errorf("invalid associated logic id list %v, err: %v", logicIDs, err)
			continue
		}
		idSet := sets.NewInt32(logicIDs...)
		deviceList := make([]*common.NpuDevice, 0, len(logicIDs))
		freeDeviceNum := 0
		for _, dev := range devices {
			if !idSet.Has(dev.LogicID) {
				continue
			}
			deviceList = append(deviceList, dev)
			inReset := hdm.manager.GetIfCardsInResetting(dev.LogicID)
			resetFailedTimes := hdm.manager.GetResetFailedTimes(dev.LogicID)
			podRemoved := hdm.isPodRemove(devType, dev, prClient)
			noProc := hdm.checkNoProc(dev.LogicID)
			if inReset || resetFailedTimes >= common.MaxResetTimes || !podRemoved || !noProc {
				hwlog.RunLog.Infof("device %v can't reset, "+
					"inReset: %v, resetFailedTimes: %v, podRemoved: %v, noProc: %v",
					dev.DeviceName, inReset, resetFailedTimes, podRemoved, noProc)
				break
			}
			freeDeviceNum++
		}
		if freeDeviceNum == len(logicIDs) {
			hwlog.RunLog.Infof("start reset device, logic id list %v", logicIDs)
			// to avoid blocking for minutes
			go hdm.hotReset(npuDevice, deviceList)
		}
		coverIdSet.Insert(logicIDs...)
	}
}

func (hdm *HwDevManager) resetDuoCard(devType string, devices []*common.NpuDevice, prClient *PodResource) {
	var cardResetOnce = make(map[int32][]*common.NpuDevice, 1)
	for _, device := range devices {
		cardResetOnce[device.CardID] = append(cardResetOnce[device.CardID], device)
	}
	for _, deviceChip := range cardResetOnce {
		if hdm.isDuoCardChipHealthy(deviceChip) {
			continue
		}
		if !hdm.isDuoRemove(devType, deviceChip, prClient) {
			continue
		}
		if len(deviceChip) == 0 {
			hwlog.RunLog.Error("device chip is empty")
			continue
		}
		hdm.hotReset(deviceChip[0], deviceChip)
	}
}

func (hdm *HwDevManager) isDuoRemove(devType string, deviceChip []*common.NpuDevice, prClient *PodResource) bool {
	for _, dev := range deviceChip {
		if !hdm.isPodRemove(devType, dev, prClient) {
			return false
		}
	}
	return true
}

func (hdm *HwDevManager) isDuoCardChipHealthy(deviceChip []*common.NpuDevice) bool {
	for _, dev := range deviceChip {
		if dev.Health == v1beta1.Unhealthy {
			return false
		}
	}
	return true
}

func (hdm *HwDevManager) getChipMemory() int {
	chipMemory := 0
	if common.HasOnChipMemory() {
		hwlog.RunLog.Debug("get node on-chip-memory info")
		hbmInfo, err := hdm.manager.GetDmgr().GetDeviceHbmInfo(hdm.allInfo.AllDevs[common.FirstDevice].LogicID)
		if err != nil {
			hwlog.RunLog.Warnf("failed to get node on-chip-memory info, err: %s", err)
		} else {
			chipMemory = int(hbmInfo.MemorySize)
		}
	}
	return chipMemory
}

func (hdm *HwDevManager) useVolcanoNotify() {
	if common.ParamOption.BuildScene == common.EdgeScene {
		return
	}
	if hdm.manager.GetKubeClient() == nil {
		hwlog.RunLog.Error("kube client is nil, can't interacting with k8s")
		return
	}
	common.DpStartReset.Do(func() {
		if err := hdm.manager.GetKubeClient().AnnotationReset(); err != nil {
			hwlog.RunLog.Warn("device plugin first reset annotation and config map error")
		}
	})
	chipMemory := hdm.getChipMemory()
	hdm.manager.DoWithVolcanoListAndWatch(hdm.groupDevice, chipMemory)
}

// SignCatch stop system sign catch
func (hdm *HwDevManager) SignCatch(cancel context.CancelFunc) {
	osSignChan := common.NewSignWatcher(syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL)
	if osSignChan == nil {
		hwlog.RunLog.Error("the stop signal is not initialized")
		return
	}
	select {
	case s, signEnd := <-osSignChan:
		if signEnd == false {
			hwlog.RunLog.Info("catch stop signal channel is closed")
			return
		}
		hwlog.RunLog.Infof("Received signal: %s, shutting down.", s.String())
		cancel()
		hdm.stopAllSever()
		hdm.manager.GetDmgr().ShutDown()
		hdm.SwitchDevManager.ShutDownSwitch()
	}
}

// Serve Serve function
func (hdm *HwDevManager) Serve(ctx context.Context) {
	if common.IsSupportSoftShareDevice() && hdm.softShareManager != nil {
		kubeClient := hdm.manager.GetKubeClient()
		if kubeClient != nil && kubeClient.Clientset != nil && kubeClient.NodeName != "" {
			workerCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			go hdm.softShareManager.reconcilePeriodically(workerCtx, kubeClient)
		}
	}
	// initiate a global socket path watcher
	hwlog.RunLog.Info("Serve start")
	watcher, err := common.NewFileWatch()
	if err != nil {
		hwlog.RunLog.Error("createSocketWatcher error")
		return
	}
	defer func() {
		if watcher == nil {
			hwlog.RunLog.Error("watcher is nil")
			return
		}
		if err := watcher.FileWatcher.Close(); err != nil {
			hwlog.RunLog.Errorf("close file watcher, err: %v", err)
		}
	}()

	// create restart signal
	restartSignal := common.NewSignWatcher(syscall.SIGHUP)

	for {
		allSuccess := hdm.startAllServer(watcher)
		if hdm.handleEvents(ctx, restartSignal, watcher) {
			break
		}
		if !allSuccess {
			time.Sleep(common.SleepTime * time.Second)
		}
	}
}

func (hdm *HwDevManager) handleEvents(ctx context.Context, restartSignal chan os.Signal,
	watcher *common.FileWatch) bool {

	if restartSignal == nil {
		hwlog.RunLog.Error("the restart signal is not initialized")
		return true
	}

	select {
	case <-ctx.Done():
		hwlog.RunLog.Info("stop signal received, stop device plugin")
		return true
	case sig, ok := <-restartSignal:
		if ok {
			hwlog.RunLog.Infof("restart signal %s received, restart device plugin", sig)
			hdm.setRestartForAll()
		}
	case event := <-watcher.FileWatcher.Events:
		if event.Op&fsnotify.Remove == fsnotify.Remove {
			_, deleteFile := filepath.Split(event.Name)
			hdm.handleDeleteEvent(deleteFile)
		}
		if event.Name == v1beta1.KubeletSocket && event.Op&fsnotify.Create == fsnotify.Create {
			hwlog.RunLog.Info("notify: kubelet.sock file created.")
		}
	default:
		time.Sleep(common.CheckFailurePeriodSecond)
	}
	return false
}

func (hdm *HwDevManager) stopAllSever() {
	for deviceType := range hdm.ServerMap {
		hwlog.RunLog.Infof("stop server type %s", deviceType)
		hdm.ServerMap[deviceType].Stop()
	}
	hwlog.RunLog.Info("stop all server done")
}

func (hdm *HwDevManager) setRestartForAll() {
	for deviceType := range hdm.ServerMap {
		hdm.ServerMap[deviceType].SetRestartFlag(true)
	}
}

func (hdm *HwDevManager) startAllServer(socketWatcher *common.FileWatch) bool {
	success := true
	for deviceType, serverInterface := range hdm.ServerMap {
		if !serverInterface.GetRestartFlag() {
			continue
		}
		if err := serverInterface.Start(socketWatcher); err != nil {
			hwlog.RunLog.Errorf("Could not contact Kubelet for %s, retrying. "+
				"Did you enable the device plugin feature gate?", deviceType)
			success = false
		} else {
			serverInterface.SetRestartFlag(false)
		}
	}
	return success
}

func (hdm *HwDevManager) handleDeleteEvent(deleteFile string) {
	for deviceType := range hdm.ServerMap {
		candidateSocketFilename := fmt.Sprintf("%s.sock", deviceType)
		if candidateSocketFilename == deleteFile {
			hwlog.RunLog.Warnf("notify: sock file %s deleted, please check !", deleteFile)
		}
	}
}

func (hdm *HwDevManager) updatePodAnnotation() error {
	nodeIp, err := hdm.manager.GetKubeClient().GetNodeIpCache()
	if err != nil {
		return fmt.Errorf("get node server id failed: %v", err)
	}
	if !common.ParamOption.PresetVDevice {
		return hdm.updateSpecTypePodAnnotation(common.AiCoreResourceName, nodeIp)
	}
	for _, devType := range hdm.allInfo.AllDevTypes {
		// for 310P vnpu no need update
		if common.IsVirtualDev(devType) && !strings.HasPrefix(devType, api.Ascend910) {
			continue
		}
		if err := hdm.updateSpecTypePodAnnotation(devType, nodeIp); err != nil {
			hwlog.RunLog.Warnf("update pod annotation failed, %v", err)
		}
	}
	return nil
}

// updateSpecTypePodAnnotation will update annotation of pod and
// try to clear reset info config map which may not be initialized after rescheduling
func (hdm *HwDevManager) updateSpecTypePodAnnotation(deviceType, serverID string) error {
	pluginServer, err := hdm.getPluginServer(deviceType)
	if err != nil {
		return fmt.Errorf("failed to get plugin server for device type %s: %s", deviceType, err)
	}
	podList := hdm.manager.GetKubeClient().GetActivePodListCache()
	podDeviceInfo, err := pluginServer.GetKltAndRealAllocateDev(podList)
	if err != nil {
		return err
	}
	hdm.updateQuota(podDeviceInfo)
	for _, deviceInfo := range podDeviceInfo {
		hwlog.RunLog.Debugf("pods: %s, %s, %s", deviceInfo.Pod.Name, deviceInfo.Pod.Status.Phase, deviceInfo.Pod.UID)
		_, existRealAlloc := deviceInfo.Pod.Annotations[api.PodAnnotationAscendReal]
		if existRealAlloc {
			hwlog.RunLog.Debug("The field AscendReal exists; device plugin skips writing the annotation")
			continue
		}
		if len(deviceInfo.KltDevice) == 0 || len(deviceInfo.RealDevice) == 0 {
			hwlog.RunLog.Warnf("%s %s klt device or real device is empty", deviceInfo.Pod.Namespace,
				deviceInfo.Pod.Name)
			continue
		}
		hwlog.RunLog.Debugf("%s, %d, %v", deviceInfo.Pod.Name, len(deviceInfo.KltDevice), deviceInfo.RealDevice)
		hwlog.RunLog.Debug("Write annotation via device plugin")
		if err := hdm.manager.AddPodAnnotation(deviceInfo, deviceType, serverID, hdm.allInfo.AllDevs); err != nil {
			hwlog.RunLog.Errorf("update pod %s_%s annotation failed, %v", deviceInfo.Pod.Namespace,
				deviceInfo.Pod.Name, err)
		}
	}
	return nil
}

func (hdm *HwDevManager) getPluginServer(deviceType string) (*PluginServer, error) {
	element, exist := hdm.ServerMap[deviceType]
	if !exist {
		return nil, fmt.Errorf("plugin server for device type %s not found in ServerMap", deviceType)
	}
	pluginServer, ok := element.(*PluginServer)
	if !ok {
		return nil, fmt.Errorf("failed to convert ServerMap element to *PluginServer for device type %s", deviceType)
	}
	return pluginServer, nil
}

func (hdm *HwDevManager) calculateCardUsedResourceQuota(
	podDeviceInfoList []*common.PodDeviceInfo) (map[string]shareDevResourceQuota, error) {
	cardUsedResourceQuotaMap := make(map[string]shareDevResourceQuota)
	if len(podDeviceInfoList) == 0 {
		return cardUsedResourceQuotaMap, nil
	}
	for _, deviceInfo := range podDeviceInfoList {
		hwlog.RunLog.Debugf("pods: %s, %s, %s", deviceInfo.Pod.Name, deviceInfo.Pod.Status.Phase, deviceInfo.Pod.UID)
		ascendReal, existRealAlloc := deviceInfo.Pod.Annotations[api.PodAnnotationAscendReal]
		if !existRealAlloc {
			continue
		}
		aicoreQuota, err := hdm.parseAnnotationIntValue(
			deviceInfo.Pod, api.SchedulerSoftShareDevAicoreQuotaKey, "AI Core quota")
		if err != nil {
			hwlog.RunLog.Debugf("pod %s/%s: %v", deviceInfo.Pod.Namespace, deviceInfo.Pod.Name, err)
			continue
		}
		hbmQuota, err := hdm.parseAnnotationIntValue(
			deviceInfo.Pod, api.SchedulerSoftShareDevHbmQuotaKey, "HBM quota")
		if err != nil {
			hwlog.RunLog.Debugf("pod %s/%s: %v", deviceInfo.Pod.Namespace, deviceInfo.Pod.Name, err)
			continue
		}
		policy, err := hdm.parseAnnotationIntValue(deviceInfo.Pod, api.SchedulerSoftShareDevPolicyKey, "policy")
		if err != nil {
			hwlog.RunLog.Debugf("pod %s/%s: %v", deviceInfo.Pod.Namespace, deviceInfo.Pod.Name, err)
			continue
		}
		existingQuota := cardUsedResourceQuotaMap[ascendReal]
		cardUsedResourceQuotaMap[ascendReal] = shareDevResourceQuota{
			aicoreQuota:      existingQuota.aicoreQuota + aicoreQuota,
			hbmQuota:         existingQuota.hbmQuota + hbmQuota,
			schedulingPolicy: policy,
		}
	}
	return cardUsedResourceQuotaMap, nil
}

func (hdm *HwDevManager) parseAnnotationIntValue(pod v1.Pod, annoKey, desc string) (int, error) {
	if pod.Annotations == nil {
		return 0, fmt.Errorf("pod annotations is nil, cannot get %s", desc)
	}
	annoValue, exist := pod.Annotations[annoKey]
	if !exist {
		return 0, fmt.Errorf("%s annotation %s not found", desc, annoKey)
	}
	if annoKey == api.SchedulerSoftShareDevPolicyKey {
		annoValue = common.ConvertSchedulingPolicyToIntStr(annoValue)
	}
	intValue, err := strconv.Atoi(annoValue)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s from annotation %s (value: %s): %w",
			desc, annoKey, annoValue, err)
	}
	return intValue, nil
}

func (hdm *HwDevManager) updateQuota(podDeviceInfo []*common.PodDeviceInfo) {
	cardUsedResourceQuotaMap, err := hdm.calculateCardUsedResourceQuota(podDeviceInfo)
	if err != nil {
		hwlog.RunLog.Warnf("failed to calculate card used resource quota: %v", err)
		return
	}
	for i, dev := range hdm.allInfo.AllDevs {
		UsedResourceQuota, ok := cardUsedResourceQuotaMap[dev.DeviceName]
		if !ok {
			continue
		}
		hdm.allInfo.AllDevs[i].UsedAicoreQuota = UsedResourceQuota.aicoreQuota
		hdm.allInfo.AllDevs[i].UsedHbmQuota = UsedResourceQuota.hbmQuota
	}
	return
}

func (hdm *HwDevManager) hotReset(device *common.NpuDevice, devices []*common.NpuDevice) {
	hwlog.RunLog.Infof("will start to reset device %s", device.DeviceName)
	hdm.manager.SetCardsInResetting(device.LogicID, true)
	var isResetExec = false
	successResetDevList := sets.NewInt32()
	if err := wait.PollImmediate(time.Second, time.Minute, func() (bool, error) {
		if err := hdm.execResetChip(device.LogicID, &isResetExec); err != nil {
			hwlog.RunLog.Errorf("get device boot status failed, err: %v", err)
			return false, err
		}
		// check all device state that hot reset together
		for _, dev := range devices {
			if successResetDevList.Has(dev.LogicID) {
				continue
			}
			bootState, err := hdm.manager.GetDmgr().GetDeviceBootStatus(dev.LogicID)
			if err != nil {
				hwlog.RunLog.Errorf("get device %v boot status failed, err: %v", dev.LogicID, err)
				return false, err
			}
			if bootState != common.BootStartFinish {
				hwlog.RunLog.Warnf("device %v bootState(%d), starting...", dev.LogicID, bootState)
				return false, nil
			}
			successResetDevList.Insert(dev.LogicID)
		}
		common.SetDeviceInit(device.LogicID)
		return true, nil
	}); err != nil {
		hwlog.RunLog.Warnf("hot reset failed, timeout or err: %v", err)
		hdm.manager.SetCardsInResetting(device.LogicID, false)
		hdm.manager.SetResetFailedTimes(device.LogicID, hdm.manager.GetResetFailedTimes(device.LogicID)+1)
		return
	}
	hdm.manager.SetResetFailedTimes(device.LogicID, 0)
	hdm.manager.SetCardsInResetting(device.LogicID, false)
	hwlog.RunLog.Info("hot reset success")
}

func (hdm *HwDevManager) isPodRemove(devType string, device *common.NpuDevice, prClient *PodResource) bool {
	podList := hdm.manager.GetKubeClient().GetAllPodListCache()
	element, exist := hdm.ServerMap[devType]
	if !exist {
		hwlog.RunLog.Errorf("not found %s plugin server", devType)
		return false
	}
	pluginServer, ok := element.(*PluginServer)
	if !ok {
		hwlog.RunLog.Errorf("serverMap convert %s failed", devType)
		return false
	}
	if !prClient.IsPodMoveComplete(device.DeviceName, podList, pluginServer) {
		hwlog.RunLog.Warn("service pod has not been migrated or destroyed, wait for scanning again.")
		return false
	}
	return true
}

func (hdm *HwDevManager) execResetChip(logicID int32, isResetExec *bool) error {
	if *isResetExec {
		return nil
	}
	hwlog.RunLog.Infof("start device logicID(%d) reset...", logicID)
	if err := hdm.manager.GetDmgr().SetDeviceReset(logicID); err != nil {
		hwlog.RunLog.Errorf("hot reset failed, err: %v", err)
		return err
	}
	*isResetExec = true
	hwlog.RunLog.Infof("logicID(%d) exec set device reset function success", logicID)
	return nil
}

func (hdm *HwDevManager) subscribeFaultEvent() {
	hdm.subscribeNpuFaultEvent()
	hdm.subscribeSwitchFaultEvent()
}

func (hdm *HwDevManager) subscribeSwitchFaultEvent() {
	if common.ParamOption.RealCardType != api.Ascend910A3 || !common.ParamOption.EnableSwitchFault {
		return
	}
	for i := 0; i < common.GeneralSubscribeTime; i++ {
		if err := hdm.SwitchDevManager.SubscribeSwitchFaults(); err != nil {
			time.Sleep(time.Second)
			continue
		}
		return
	}
	common.SwitchSubscribeFailed = true
	hwlog.RunLog.Error("request Subscribe Switch FaultEvent failed, the subscribe way is closed")
}

// subscribeNpuFaultEvent subscribe fault happened on npus
func (hdm *HwDevManager) subscribeNpuFaultEvent() {
	if err := common.LoadFaultCodeFromFile(); err != nil {
		common.SubscribeFailed = true
		hwlog.RunLog.Errorf("load faultCode.json failed, the subscribe way is closed, err: %v", err)
		return
	}
	if hdm.RunMode != api.Ascend910 {
		hwlog.RunLog.Debug("subscribe mode only support 910 now")
		common.SubscribeFailed = true
		return
	}
	if err := hdm.manager.GetDmgr().SetFaultEventCallFunc(common.SaveDevFaultInfo); err != nil {
		common.SubscribeFailed = true
		hwlog.RunLog.Errorf("set fault event call back function failed, the subscribe way is closed, err: %v", err)
		return
	}
	for i := 0; i < common.GeneralSubscribeTime; i++ {
		if err := hdm.manager.GetDmgr().SubscribeDeviceFaultEvent(npuCommon.SubscribeAllDevice); err != nil {
			time.Sleep(time.Second)
			continue
		}
		return
	}
	common.SubscribeFailed = true
	hwlog.RunLog.Errorf("request SubscribeDeviceFaultEvent failed, the subscribe way is closed")
}

// syncCM sync hot reset cm with kubernetes
func (hdm *HwDevManager) syncCM(ctx context.Context, groupDevice map[string][]*common.NpuDevice) {
	hdm.manager.SyncCM(ctx, groupDevice)
	return
}

func (hdm *HwDevManager) pollFaultCodeCM(ctx context.Context, interval int) {
	for {
		select {
		case _, ok := <-ctx.Done():
			if !ok {
				hwlog.RunLog.Info("stop signal channel closed")
			}
			hwlog.RunLog.Info("poll fault code cm stop")
			return
		default:
			time.Sleep(time.Duration(interval) * time.Second)
			hwlog.RunLog.Debugf("polling '%s' configmap", common.FaultCodeCMName)
			interval = hdm.loadFaultCode()
		}
	}
}

func (hdm *HwDevManager) loadFaultCode() int {
	interval := common.PollFaultCodeCMInterval
	configMap, err := hdm.manager.GetKubeClient().GetConfigMap(common.FaultCodeCMName, api.KubeNS)
	if err != nil {
		if apierrors.IsNotFound(err) {
			hwlog.RunLog.Infof("configmap '%s' not found, fallback to local fault config", common.FaultCodeCMName)
			// initFaultInfoFromFile marks resourceVersion with faultConfigLocalVersion after success,
			// so that the configmap will be reloaded when it is created later
			initFaultInfoFromFile()
		} else {
			hwlog.RunLog.Warnf("cannot access '%s' configmap, keep current config, reason: %v",
				common.FaultCodeCMName, err)
		}
	} else {
		updateFaultConfigFromCm(configMap)
		interval = getFaultCodeCMPollInterval(configMap)
	}
	return interval
}

func updateFaultConfigFromCm(configMap *v1.ConfigMap) {
	if resourceVersion == configMap.ResourceVersion {
		return
	}
	hwlog.RunLog.Infof("detect '%s' configmap changed", common.FaultCodeCMName)
	resourceVersion = configMap.ResourceVersion
	loadFaultCode(configMap)
	if common.ParamOption.RealCardType == api.Ascend910A3 && common.ParamOption.EnableSwitchFault {
		loadSwitchFaultCode(configMap)
		deviceswitch.UpdateSwitchFaultLevel()
	}
	loadFaultCustomization(configMap)
	hwlog.RunLog.Infof("handling '%s' configmap change complete", common.FaultCodeCMName)
}

func initFaultInfoFromFile() {
	// skip repeated loading if local fault config has been loaded successfully before
	if resourceVersion == faultConfigLocalVersion {
		return
	}
	loadFailed := false
	if err := common.LoadFaultCodeFromFile(); err != nil {
		hwlog.RunLog.Errorf("load fault code from file failed, err: %v", err)
		loadFailed = true
	}
	if err := common.LoadFaultCustomizationFromFile(); err != nil {
		hwlog.RunLog.Errorf("load fault customization from file failed, err: %v", err)
		loadFailed = true
	}
	if common.ParamOption.RealCardType == api.Ascend910A3 && common.ParamOption.EnableSwitchFault {
		if err := common.LoadSwitchFaultCodeFromFile(); err != nil {
			hwlog.RunLog.Errorf("load switch fault code from file failed, err: %v", err)
			loadFailed = true
		} else {
			deviceswitch.UpdateSwitchFaultLevel()
		}
	}
	// only mark as loaded when all fault configs are loaded successfully,
	if !loadFailed {
		resourceVersion = faultConfigLocalVersion
	}
}

func loadFaultCode(configMap *v1.ConfigMap) {
	faultCode, ok := configMap.Data[common.FaultCodeKey]
	if !ok {
		hwlog.RunLog.Errorf("cannot find key '%s' in CM, try to load faultCode.json", common.FaultCodeKey)
		if err := common.LoadFaultCodeFromFile(); err != nil {
			hwlog.RunLog.Errorf("load fault code from faultCode.json failed, err: %v", err)
			return
		}
		hwlog.RunLog.Infof("load fault code from faultCode.json success")
		return
	}
	if err := common.LoadFaultCode([]byte(faultCode)); err != nil {
		hwlog.RunLog.Errorf("load fault code from configmap failed, try to load faultCode.json, err: %v", err)
		if err = common.LoadFaultCodeFromFile(); err != nil {
			hwlog.RunLog.Errorf("load fault code from faultCode.json failed, err: %v", err)
			return
		}
		hwlog.RunLog.Infof("load fault code from faultCode.json success")
		return
	}
	hwlog.RunLog.Infof("load fault code from configmap success")
}

func loadSwitchFaultCode(configMap *v1.ConfigMap) {
	switchFaultCode, ok := configMap.Data[common.SwitchFaultCodeKey]
	if !ok {
		hwlog.RunLog.Errorf("cannot find key '%s' in CM, try to load SwitchFaultCode.json", common.SwitchFaultCodeKey)
		if err := common.LoadSwitchFaultCodeFromFile(); err != nil {
			hwlog.RunLog.Errorf("load switch fault code from SwitchFaultCode.json failed, err: %v", err)
			return
		}
		hwlog.RunLog.Info("load switch fault code from file success")
		return
	}
	if err := common.LoadSwitchFaultCode([]byte(switchFaultCode)); err != nil {
		hwlog.RunLog.Errorf("failed to load switch fault code from configmap, err: %s, "+
			"will try to load from file", err.Error())
		if err := common.LoadSwitchFaultCodeFromFile(); err != nil {
			hwlog.RunLog.Errorf("load switch fault code from SwitchFaultCode.json failed, err: %v", err)
			return
		}
		hwlog.RunLog.Info("load switch fault code from file success")
		return
	}
	hwlog.RunLog.Info("load switch fault code from configmap success")
}

func loadFaultCustomization(configMap *v1.ConfigMap) {
	faultCustomization, ok := configMap.Data[common.FaultCustomizationKey]
	if !ok {
		hwlog.RunLog.Warnf("did not find key(%s) in configmap, "+
			"reset fault customization", common.FaultCustomizationKey)
		common.ResetFaultCustomizationCache()
		if err := common.LoadFaultCustomizationFromFile(); err != nil {
			hwlog.RunLog.Errorf("load fault customization from faultCustomization.json failed, err: %v", err)
			return
		}
		hwlog.RunLog.Infof("load fault customization from faultCustomization.json success")
		return
	}
	if err := common.LoadFaultCustomization([]byte(faultCustomization)); err != nil {
		hwlog.RunLog.Errorf("load fault customization from cm failed, err: %v", err)
		common.ResetFaultCustomizationCache()
		if err = common.LoadFaultCustomizationFromFile(); err != nil {
			hwlog.RunLog.Errorf("load fault customization from faultCustomization.json failed, err: %v", err)
			return
		}
		hwlog.RunLog.Infof("Use default faultCustomization.json")
		return
	}
	hwlog.RunLog.Infof("load fault customization from configmap complete")
}

func getFaultCodeCMPollInterval(configMap *v1.ConfigMap) int {
	intervalStr, ok := configMap.Data[common.PollIntervalKey]
	if !ok {
		hwlog.RunLog.Infof("cannot find 'PollInterval', use default interval: %d", common.PollFaultCodeCMInterval)
		return common.PollFaultCodeCMInterval
	}
	interval, err := strconv.Atoi(intervalStr)
	if err != nil {
		hwlog.RunLog.Errorf("failed to parse 'PollInterval': %s, use default interval: %d", intervalStr,
			common.PollFaultCodeCMInterval)
		return common.PollFaultCodeCMInterval
	}
	if interval < common.PollFaultCodeCMMinInterval || interval > common.PollFaultCodeCMMaxInterval {
		hwlog.RunLog.Errorf("'PollInterval' exceed limit (%d~%d), 'PollInterval': %d, use default interval: %d",
			common.PollFaultCodeCMMinInterval, common.PollFaultCodeCMMaxInterval, interval,
			common.PollFaultCodeCMInterval)
		return common.PollFaultCodeCMInterval
	}
	return interval
}

func (hdm *HwDevManager) mendSubscribeFaultEvents() {
	initLogicIDs := common.GetAndCleanLogicID()
	for _, npuDevices := range hdm.groupDevice {
		for _, npuDevice := range npuDevices {

			if common.SubscribeFailed {
				hdm.manager.LogFaultModeChange(npuDevice, initLogicIDs, common.Polling)
			} else {
				hdm.manager.LogFaultModeChange(npuDevice, initLogicIDs, common.Subscribe)
			}
			hdm.manager.HandleDropCardFaultEvents(npuDevice)
			hdm.manager.HandleLostChipFaultEvents(npuDevice, initLogicIDs)
			hdm.manager.HandleLostNetworkFaultEvents(npuDevice, initLogicIDs)
			hdm.manager.HandleLostHyperPlaneFaultEvents(npuDevice, initLogicIDs)
		}
		hdm.manager.HandleHangCardFaultEvents(npuDevices)
	}
}

func (hdm *HwDevManager) checkNodeResetInfo() {
	client := hdm.manager.GetKubeClient()
	if client == nil {
		return
	}
	resetInfo := device.ReadResetInfo()
	newResetInfo := device.ResetInfo{}
	newThirdPartyResetDevs, tpChanged := checkDeviceStatus(resetInfo.ThirdPartyResetDevs, hdm.groupDevice)
	newManualResetDevs, manChanged := checkDeviceStatus(resetInfo.ManualResetDevs, hdm.groupDevice)
	if !tpChanged && !manChanged {
		return
	}
	newResetInfo.ThirdPartyResetDevs = newThirdPartyResetDevs
	newResetInfo.ManualResetDevs = newManualResetDevs
	newResetInfo = checkOverRetryDev(newResetInfo)
	device.WriteResetInfo(newResetInfo, device.WMOverwrite, true)
}

func flattenMap(m map[string][]*common.NpuDevice) []*common.NpuDevice {
	var result []*common.NpuDevice
	for _, values := range m {
		for _, value := range values {
			result = append(result, value)
		}
	}
	return result
}

func checkDeviceStatus(failDevs []device.ResetDevice,
	groupDev map[string][]*common.NpuDevice) ([]device.ResetDevice, bool) {
	isChange := false
	var newDevs []device.ResetDevice = nil
	devMap := make(map[int32]*common.NpuDevice)
	for _, dev := range flattenMap(groupDev) {
		if dev.Health != v1beta1.Healthy {
			hwlog.RunLog.Debugf("device not recover, health %v, faultCode num %v", dev.Health,
				len(dev.FaultCodes))
			continue
		}
		devMap[dev.PhyID] = dev
		device.FreeBusyDev(dev.LogicID)
		// device recovered, set reset times to 0, then that device could be reset again
		device.SetResetCnt(dev.LogicID, 0)
	}
	for _, failDev := range failDevs {
		if _, exist := devMap[failDev.PhyID]; !exist {
			newDevs = append(newDevs, failDev)
			continue
		}

		isChange = true
	}
	return newDevs, isChange
}

func checkOverRetryDev(info device.ResetInfo) device.ResetInfo {
	ret := device.ResetInfo{
		ThirdPartyResetDevs: make([]device.ResetDevice, 0, len(info.ThirdPartyResetDevs)),
		ManualResetDevs:     info.ManualResetDevs,
	}
	for _, dev := range info.ThirdPartyResetDevs {
		if device.GetResetCnt(dev.LogicID) <= common.MaxResetTimes {
			ret.ThirdPartyResetDevs = append(ret.ThirdPartyResetDevs, dev)
			continue
		}
		ret.ManualResetDevs = append(ret.ManualResetDevs, dev)
	}
	return ret
}

// DoSetMultiDiePolicyForA3 set multi die policy for a3
func (hdm *HwDevManager) DoSetMultiDiePolicyForA3() {
	if hdm.manager.GetDmgr().GetDevType() != api.Ascend910A3 {
		return
	}
	if !common.ParamOption.UseSingleDieMode {
		if err := hdm.manager.GetDmgr().SetMultiDiePolicy(dcmi.MultiDieUnion); err != nil {
			hwlog.RunLog.Warnf("do set multi die policy %v failed, err: %v", dcmi.MultiDieUnion, err)
		}
		return
	}
	if err := hdm.manager.GetDmgr().SetMultiDiePolicy(dcmi.MultiDieIndep); err != nil {
		hwlog.RunLog.Warnf("do set multi die policy %v failed, err: %v", dcmi.MultiDieIndep, err)
	}
}

func (hdm *HwDevManager) startFaultProducer(ctx context.Context) {
	// start the hang detection fault producer
	go hangdetection.StartHangDetectionProducer(ctx, hdm.manager.GetDmgr())
}

// getDieIDAnnotations returns die-ID maps for all devices.
// A5 (deviceType=npu) gets DDIE IDs; non-A5 gets VDIE IDs. They are mutually exclusive.
func (hdm *HwDevManager) getDieIDAnnotations() map[dcmi.DieType]map[string]string {
	ret := map[dcmi.DieType]map[string]string{
		dcmi.VDIE: make(map[string]string),
		dcmi.DDIE: make(map[string]string),
	}

	dieType := devmanager.GetDieTypeByDevType(common.ParamOption.RealCardType)

	for _, dev := range hdm.allInfo.AllDevs {
		dieID := hdm.getDieID(dev.LogicID, dieType)
		if dieID == "" {
			continue
		}
		ret[dieType][strconv.Itoa(int(dev.PhyID))] = dieID
	}
	return ret
}

// getDieID gets a single die ID (VDIE or DDIE) for a device by logic ID.
// Returns empty string on error or empty result; errors are logged internally.
func (hdm *HwDevManager) getDieID(logicID int32, dieType dcmi.DieType) string {
	dieTypeName := "vdie"
	if dieType == dcmi.DDIE {
		dieTypeName = "ddie"
	}
	dieID, err := hdm.manager.GetDmgr().GetDieID(logicID, dieType)
	if err != nil {
		hwlog.RunLog.Warnf("failed to get %s id for logicID %d, err: %v", dieTypeName, logicID, err)
		return ""
	}
	return dieID
}

// getChipSerialNumbers returns chip serial numbers from elabel for all cards.
func (hdm *HwDevManager) getChipSerialNumbers() map[string]string {
	serialNumbers := make(map[string]string)
	existIDs := make(map[int32]bool)

	for _, dev := range hdm.allInfo.AllDevs {
		var id int32
		var idType string
		if dev.CardID != -1 {
			id = dev.CardID
			idType = "cardID"
		} else {
			id = dev.LogicID
			idType = "logicID"
		}
		if existIDs[id] {
			continue
		}
		existIDs[id] = true

		elabelInfo, err := hdm.manager.GetDmgr().GetCardElabelV2(id)
		if err != nil {
			hwlog.RunLog.Warnf("failed to get elabel by %s %d, err: %v", idType, id, err)
			continue
		}
		if elabelInfo.SerialNumber != "" && elabelInfo.SerialNumber != "NA" {
			serialNumbers[strconv.Itoa(int(dev.PhyID))] = elabelInfo.SerialNumber
		}
	}

	if len(serialNumbers) == 0 {
		hwlog.RunLog.Warn("no chip serial numbers obtained from any card")
	}
	return serialNumbers
}

// getProductType returns the product type from DcGetProductType for the first device.
func (hdm *HwDevManager) getProductType() string {
	devType := hdm.manager.GetDmgr().GetDevType()
	if devType != api.Ascend310P {
		// product type is only supported for 310P
		hwlog.RunLog.Warnf("product type is not supported for this device [%v]", utils.MaskDevType(devType))
		return ""
	}
	if len(hdm.allInfo.AllDevs) == 0 {
		return ""
	}
	productType, err := hdm.manager.GetDmgr().GetProductType(hdm.allInfo.AllDevs[common.FirstDevice].LogicID)
	if err != nil {
		hwlog.RunLog.Warnf("failed to get product type: %v", err)
		return ""
	}
	return productType
}

// getAllChipNames returns all distinct chip names from all devices.
func (hdm *HwDevManager) getAllChipNames() []string {
	chipNameSet := make(map[string]bool)
	for _, dev := range hdm.allInfo.AllDevs {
		chipInfo, err := hdm.manager.GetDmgr().GetChipInfo(dev.LogicID)
		if err != nil {
			hwlog.RunLog.Warnf("failed to get chip info for logicID %d: %v", dev.LogicID, err)
			continue
		}
		if chipInfo.Name == "" {
			hwlog.RunLog.Warnf("chip name is empty for logicID %d", dev.LogicID)
			continue
		}
		chipNameSet[chipInfo.Name] = true
	}
	names := make([]string, 0, len(chipNameSet))
	for name := range chipNameSet {
		names = append(names, name)
	}
	return names
}
