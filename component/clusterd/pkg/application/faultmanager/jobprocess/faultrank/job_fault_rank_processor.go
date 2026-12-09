// Copyright 2024-2025 Huawei Technologies Co., Ltd.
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

// Package faultrank contain job fault rank process
package faultrank

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/sets"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/application/faultmanager/cmprocess/recoverinplace"
	"clusterd/pkg/application/faultmanager/cmprocess/retry"
	"clusterd/pkg/application/faultmanager/jobprocess/relationfault"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/common/util"
	"clusterd/pkg/domain/custom"
	"clusterd/pkg/domain/faultdomain"
	"clusterd/pkg/domain/job"
	"clusterd/pkg/domain/pod"
	"clusterd/pkg/domain/podgroup"
	"clusterd/pkg/interface/kube"
)

// JobFaultRankProcessor process job fault rank
var JobFaultRankProcessor *jobRankFaultInfoProcessor

var (
	relationFaultLevelMap = map[string]string{
		constant.SubHealthFaultStrategy: constant.SubHealthFault,
		constant.SeparateFaultStrategy:  constant.SeparateFault,
	}
)

func init() {
	JobFaultRankProcessor = &jobRankFaultInfoProcessor{
		jobFaultInfoMap: make(map[string]constant.JobFaultInfo),
		mutex:           sync.RWMutex{},
	}
}

type jobRankFaultInfoProcessor struct {
	jobFaultInfoMap map[string]constant.JobFaultInfo
	mutex           sync.RWMutex
}

type jobPodInfoMap struct {
	podOfRank      map[string]*constant.SimplePodInfo
	deviceNumOfPod int
	jobId          string
}

func getJobPodInfoMap(jobId string) *jobPodInfoMap {
	return &jobPodInfoMap{
		podOfRank:      podInfoByPodRank(pod.GetSimplePodByJobId(jobId)),
		deviceNumOfPod: pod.GetPodDeviceNumByJobId(jobId),
		jobId:          jobId,
	}
}

func podInfoByPodRank(podInfos map[string]*constant.SimplePodInfo) map[string]*constant.SimplePodInfo {
	result := make(map[string]*constant.SimplePodInfo)
	for _, podInfo := range podInfos {
		result[podInfo.PodRank] = podInfo
	}
	return result
}

func (m *jobPodInfoMap) getPodUidAndRankByCardRank(cardRankStr string) (string, string, error) {
	if m == nil || m.deviceNumOfPod <= 0 {
		return "", "", nil
	}
	cardRank, err := strconv.Atoi(cardRankStr)
	if err != nil {
		return "", "", fmt.Errorf("convert %s err: %v", cardRankStr, err)
	}
	podRank := cardRank / m.deviceNumOfPod
	podRankStr := strconv.Itoa(podRank)
	if info, ok := m.podOfRank[podRankStr]; ok {
		return info.PodUid, podRankStr, nil
	}
	return "", "", fmt.Errorf("cardRank %s has no podRank", cardRankStr)
}

// GetJobFaultRankInfos get job fault rank information
func (processor *jobRankFaultInfoProcessor) GetJobFaultRankInfos() map[string]constant.JobFaultInfo {
	processor.mutex.RLock()
	defer processor.mutex.RUnlock()
	result := new(map[string]constant.JobFaultInfo)
	err := util.DeepCopy(result, processor.jobFaultInfoMap)
	if err != nil {
		hwlog.RunLog.Errorf("get job fault rank failed, err: %v", err)
		return nil
	}
	hwlog.RunLog.Debugf("get job fault rank: %v", util.ObjToString(*result))
	return *result
}

// GetJobFaultRankInfosFilterLevel query jobs fault rank info, and filter fault below `faultLevel`
func (processor *jobRankFaultInfoProcessor) GetJobFaultRankInfosFilterLevel(
	faultLevels []string) map[string]constant.JobFaultInfo {
	jobFaultRankInfos := processor.GetJobFaultRankInfos()
	if jobFaultRankInfos == nil {
		return nil
	}
	for jobId, jobFaultInfo := range jobFaultRankInfos {
		faultList := make([]constant.FaultRank, 0)
		for _, fault := range jobFaultInfo.FaultList {
			if !slices.Contains(faultLevels, fault.FaultLevel) {
				faultList = append(faultList, fault)
			}
		}
		jobFaultInfo.FaultList = faultList
		jobFaultRankInfos[jobId] = jobFaultInfo
	}
	return jobFaultRankInfos
}

func (processor *jobRankFaultInfoProcessor) setJobFaultRankInfos(faultInfos map[string]constant.JobFaultInfo) {
	processor.mutex.Lock()
	defer processor.mutex.Unlock()
	processor.jobFaultInfoMap = faultInfos
}

func (processor *jobRankFaultInfoProcessor) findFaultRankForJob(
	advanceDeviceInfo *constant.AdvanceDeviceFaultCm, nodeName string,
	serverList map[string]constant.ServerHccl, podInfo *jobPodInfoMap) []constant.FaultRank {
	devicesOfJobOnNode, ok := serverList[nodeName]
	if advanceDeviceInfo == nil || !ok || len(devicesOfJobOnNode.DeviceList) == 0 {
		return make([]constant.FaultRank, 0)
	}
	faultRankList := make([]constant.FaultRank, 0)
	unHealthDevSet := getUnhealthyDevicesSet(advanceDeviceInfo)
	for _, deviceInfo := range devicesOfJobOnNode.DeviceList {
		deviceName := advanceDeviceInfo.DeviceType + "-" + deviceInfo.DeviceID
		faultList := advanceDeviceInfo.FaultDeviceList[deviceName]
		faultList = processor.appendFilterFaultCodeAndLevel(podInfo.jobId, nodeName, deviceName, faultList)
		retryInManagementPlane := false
		podUid, podRankStr, err := podInfo.getPodUidAndRankByCardRank(deviceInfo.RankID)
		if err != nil {
			hwlog.RunLog.Debugf("device %s's rank id is %s, getPodUidAndRankByCardRank err: %v",
				deviceInfo.DeviceIP, deviceInfo.RankID, err)
		}
		restartInPlace := processor.canDoRestartInPlace(podInfo.jobId, podRankStr)
		// scan management plane fault info. management plane may filter uce fault in uceProcessor、hcclProcessor
		for _, fault := range faultList {
			if !unHealthDevSet.Has(deviceName) && fault.FaultLevel == constant.FreeRestartNPU {
				hwlog.RunLog.Debugf("Fault %v does not affect fault rank", fault)
				continue
			}
			if fault.FaultLevel == constant.SilentFault {
				hwlog.RunLog.Debugf("silent fault does not affect fault rank, device=%s", deviceName)
				continue
			}
			faultRank := constant.FaultRank{RankId: deviceInfo.RankID, PodUid: podUid, PodRank: podRankStr,
				FaultCode: fault.FaultCode, FaultLevel: fault.FaultLevel, DoStepRetry: false,
				DoRestartInPlace: restartInPlace, DeviceId: deviceInfo.DeviceID,
			}
			if faultTimeLevel, ok := fault.FaultTimeAndLevelMap[fault.FaultCode]; ok {
				faultRank.FaultTime = faultTimeLevel.FaultTime
			}
			if faultdomain.IsUceFault(fault.FaultCode) || faultdomain.IsHcclRetryFault(fault.FaultCode) {
				retryInManagementPlane = true
				faultRank.DoStepRetry = processor.canDoStepRetry(podInfo.jobId, nodeName, deviceName)
			}
			faultRankList = append(faultRankList, faultRank)
		}
		if retryInManagementPlane {
			continue
		}
		// business plane find retry fault
		if deviceDetail, ok := processor.retryInBusinessPlane(podInfo.jobId, nodeName, deviceName); ok {
			faultRankList = append(faultRankList, constant.FaultRank{RankId: deviceInfo.RankID, PodUid: podUid,
				PodRank: podRankStr, FaultCode: faultdomain.GetRetryCodeByFaultType(deviceDetail.FaultType),
				FaultLevel:  constant.RestartBusiness,
				DoStepRetry: processor.canDoStepRetry(podInfo.jobId, nodeName, deviceName),
				DeviceId:    deviceInfo.DeviceID,
			})
		}
	}
	return faultRankList
}

func (processor *jobRankFaultInfoProcessor) appendFilterFaultCodeAndLevel(jobId, nodeName, deviceName string,
	faultList []constant.DeviceFault) []constant.DeviceFault {
	filterFault := recoverinplace.RecoverInplaceProcessor.GetFilterFaultCodeAndLevel(jobId, nodeName, deviceName)
	if len(filterFault) == 0 {
		return faultList
	}
	newFaultList := make([]constant.DeviceFault, 0, len(faultList)+len(filterFault))
	hasRetryStrategy := podgroup.JudgeRetryByJobKey(jobId)
	for faultCode, faultLevel := range filterFault {
		if hasRetryStrategy && (faultdomain.IsUceFault(faultCode) || faultdomain.IsHcclRetryFault(faultCode)) {
			continue
		}
		found := false
		for _, fault := range faultList {
			if fault.FaultCode == faultCode {
				found = true
				break
			}
		}
		if !found {
			newFaultList = append(newFaultList, constant.DeviceFault{FaultCode: faultCode, FaultLevel: faultLevel})
		}
	}
	newFaultList = append(newFaultList, faultList...)
	hwlog.RunLog.Debugf("jobid: %s node:%s device:%s fault list:%v, new fault list: %v",
		jobId, nodeName, deviceName, faultList, newFaultList)
	return newFaultList
}

func (processor *jobRankFaultInfoProcessor) canDoStepRetry(jobId, nodeName, deviceName string) bool {
	device, found := retry.RetryProcessor.GetRetryDeviceFromJob(jobId, nodeName, deviceName)
	if !found {
		hwlog.RunLog.Debugf("job %s's uce fault is not on node %s device %s", jobId, nodeName, deviceName)
		return false
	}
	detailInfo := device.FaultDetail
	doStepRetry := faultdomain.CanDoStepRetry(&detailInfo)
	hwlog.RunLog.Debugf("device %s stepretry %v", util.ObjToString(device), doStepRetry)
	return doStepRetry
}

func (processor *jobRankFaultInfoProcessor) canDoRestartInPlace(jobId string, podRankStr string) bool {
	return recoverinplace.RecoverInplaceProcessor.CanDoRestartInPlace(jobId, podRankStr)
}

func (processor *jobRankFaultInfoProcessor) retryInBusinessPlane(jobId, nodeName,
	deviceName string) (constant.DeviceFaultDetail, bool) {
	retryDevice, found := retry.RetryProcessor.GetRetryDeviceFromJob(jobId, nodeName, deviceName)
	// business plane didn't find retry fault
	if !found {
		hwlog.RunLog.Debugf("business plane didn't find retry fault")
		return constant.DeviceFaultDetail{}, false
	}
	detailInfo := retryDevice.FaultDetail
	// business plane found retry fault
	result := faultdomain.ValidBusinessRecoverTime(detailInfo.RecoverTime)
	if !result {
		hwlog.RunLog.Debugf("invalid BusinessRecoverTime %v", retryDevice)
	}
	return detailInfo, result
}

// Process job fault rank info
func (processor *jobRankFaultInfoProcessor) Process(info any) any {
	allConfigmap, ok := info.(constant.AllConfigmapContent)
	if !ok {
		hwlog.RunLog.Error("convert info to AllConfigmapContent failed")
		return info
	}
	hwlog.RunLog.Debugf("allConfigmap info: %#v", util.ObjToString(allConfigmap))

	jobFaultInfos := make(map[string]constant.JobFaultInfo)
	deletedJobFaultDeviceMap := make(map[string][]constant.FaultDevice)
	jobServerInfoMap := job.GetJobServerInfoMap()
	delDeviceCm := custom.FaultCache.GetDeletedDevFaultCmForNodeMap()
	delSwitchCm := custom.FaultCache.GetDeletedSwitchFaultCmForNodeMap()
	for jobId, serverList := range jobServerInfoMap.InfoMap {
		jobFaultInfo := constant.JobFaultInfo{
			JobId:        jobId,
			FaultList:    make([]constant.FaultRank, 0),
			HealthyState: constant.HealthyState,
		}
		hwlog.RunLog.Debugf("jobId:%s,serverList: %d", jobId, len(serverList))
		faultList, nodeStatusList, faultDeviceList := processor.findNodeDeviceSwitchAndDpuFault(serverList,
			allConfigmap.NodeCm, allConfigmap.SwitchCm, allConfigmap.DeviceCm, allConfigmap.DpuCm, jobId)

		// serverList for tasks that do not require NPU resources is empty,
		// and it needs to be actively constructed to generate job fault device list
		if len(serverList) == 0 {
			faultDeviceList = processor.findFaultDeviceListForEmptyServerList(jobId, allConfigmap.NodeCm)
		}
		jobFaultInfo.FaultList = faultList
		if len(jobFaultInfo.FaultList) > 0 {
			hwlog.RunLog.Debugf("jobFaultInfo: %#v", jobFaultInfo)
		}
		podStrategiesMap := relationfault.RelationProcessor.GetPodStrategiesMapsByJobId(jobId)
		hwlog.RunLog.Debugf("jobId=%s, faultRank=%v, nodeStatus=%v, podStrategiesMap=%v",
			jobId, faultList, nodeStatusList, podStrategiesMap)
		jobFaultInfo.HealthyState = getHealthState(faultList, nodeStatusList, podStrategiesMap)
		jobFaultInfo.FaultDevice = faultDeviceList
		jobFaultInfos[jobId] = jobFaultInfo
		if len(delDeviceCm) == 0 && len(delSwitchCm) == 0 {
			continue
		}
		_, _, deletedFaultDeviceList := processor.findNodeDeviceSwitchAndDpuFault(serverList,
			allConfigmap.NodeCm, delSwitchCm, delDeviceCm, nil, jobId)
		deletedJobFaultDeviceMap[jobId] = deletedFaultDeviceList
	}
	processor.setJobFaultRankInfos(jobFaultInfos)
	custom.FaultCache.SetDeletedJobFaultDeviceMap(deletedJobFaultDeviceMap)
	return nil
}

func (processor *jobRankFaultInfoProcessor) findFaultDeviceListForEmptyServerList(jobId string,
	nodeInfos map[string]*constant.NodeInfo) []constant.FaultDevice {
	podServerList := pod.ConstructServersByJobKey(jobId)
	faultDeviceList := make([]constant.FaultDevice, 0)
	for nodeName, server := range podServerList {
		nodeInfo := nodeInfos[constant.NodeInfoPrefix+nodeName]
		faultDeviceList = append(faultDeviceList, getFaultDeviceInfoByNodeInfo(&server, nodeInfo)...)
		node := kube.GetNode(nodeName)
		if node == nil || !faultdomain.IsNodeReady(node) {
			faultDeviceList = append(faultDeviceList, convertToFaultDevice(&server, "",
				constant.SeparateNPU, constant.EmptyDeviceId, constant.FaultTypeNode))
		}
	}
	return faultDeviceList
}

func (processor *jobRankFaultInfoProcessor) findNodeDeviceSwitchAndDpuFault(
	serverList map[string]constant.ServerHccl, nodeInfos map[string]*constant.NodeInfo,
	switchInfos map[string]*constant.SwitchInfo, deviceCmForNodeMap map[string]*constant.AdvanceDeviceFaultCm,
	dpuInfos map[string]*constant.DpuInfo,
	jobId string) ([]constant.FaultRank, []string, []constant.FaultDevice) {
	faultList := make([]constant.FaultRank, 0)
	faultDeviceList := make([]constant.FaultDevice, 0)
	nodeStatusList := make([]string, 0)
	info := getJobPodInfoMap(jobId)

	for nodeName, server := range serverList {
		hwlog.RunLog.Debugf("nodeName: %s, server: %#v", nodeName, server)
		switchInfo, ok := switchInfos[constant.SwitchInfoPrefix+nodeName]
		if ok {
			nodeStatusList = append(nodeStatusList, switchInfo.NodeStatus)
		}
		faultDeviceList = append(faultDeviceList, getFaultDeviceInfoBySwitchInfo(&server, switchInfo)...)
		if ok && (switchInfo.NodeStatus == constant.UnHealthyState || switchInfo.NodeStatus == constant.SubHealthyState) {
			hwlog.RunLog.Debugf("node %s switch is %v", nodeName, switchInfo.NodeStatus)
			faultCode := strings.Join(getFaultCodeBySwitchInfo(switchInfo), constant.Comma)
			faultList = append(faultList, serverHcclToFaultRank(server, info, faultCode, switchInfo.NodeStatus)...)
		}
		// there is no subHealthy state for node
		nodeInfo, ok := nodeInfos[constant.NodeInfoPrefix+nodeName]
		if ok && nodeInfo.NodeStatus == constant.UnHealthyState {
			hwlog.RunLog.Debugf("node %s is unhealthy", nodeName)
			faultCode := strings.Join(getFaultCodeByNodeInfo(nodeInfo), constant.Comma)
			faultList = append(faultList, serverHcclToFaultRank(server, info, faultCode, "")...)
		}
		// the not-ready-fault which is because of kubelet stopping or network-down in the k8s-plane can not be
		// handled correctly for the MS process-recover
		node := kube.GetNode(nodeName)
		if node == nil || !faultdomain.IsNodeReady(node) {
			hwlog.RunLog.Debugf("node %s is not ready", nodeName)
			faultList = append(faultList, serverHcclToFaultRank(server, info, "", "")...)
			faultDeviceList = append(faultDeviceList, convertToFaultDevice(&server, "",
				constant.SeparateNPU, constant.EmptyDeviceId, constant.FaultTypeNode))
		}
		faultDeviceList = append(faultDeviceList, getFaultDeviceInfoByNodeInfo(&server, nodeInfo)...)
		advanceDeviceInfo := deviceCmForNodeMap[nodeName]
		faultRankList := processor.findFaultRankForJob(advanceDeviceInfo, nodeName, serverList, info)
		faultList = append(faultList, faultRankList...)
		faultDeviceList = append(faultDeviceList, getFautDeviceInfoByFaultRank(&server, faultRankList)...)
		faultDeviceList = append(faultDeviceList, getFaultDeviceInfoByRelationFault(jobId, nodeName, &server)...)
		faultList = append(faultList, getFaultListInfoByRelationFault(jobId, nodeName, &server, info)...)
		// DPU fault: only jobs that have requested full Dpu resources on this node are affected.
		if dpuInfos == nil {
			continue
		}
		dpuFaultRanks, dpuFaultDevices := getDpuFaultRankAndDevice(jobId, nodeName, node, server, info, dpuInfos)
		faultList = append(faultList, dpuFaultRanks...)
		faultDeviceList = append(faultDeviceList, dpuFaultDevices...)
	}
	return faultList, nodeStatusList, faultDeviceList
}

// getDpuFaultRankAndDevice aggregates DPU faults for the job on the given node. It filters by
// RDMA resource request (isJobUseRdmaOnNode), then maps each DPU fault's AffectedNPU to the
// job's NPU devices (server.DeviceList) and generates FaultRank entries with mapped fault level.
func getDpuFaultRankAndDevice(jobId, nodeName string, node *v1.Node, server constant.ServerHccl,
	info *jobPodInfoMap, dpuInfos map[string]*constant.DpuInfo) ([]constant.FaultRank,
	[]constant.FaultDevice) {
	faultRanks := make([]constant.FaultRank, 0)
	faultDevices := make([]constant.FaultDevice, 0)
	if !isJobUseRdmaOnNode(nodeName, node, info) {
		return faultRanks, faultDevices
	}
	dpuInfo, ok := dpuInfos[constant.DpuInfoPrefix+nodeName]
	if !ok || dpuInfo == nil {
		return faultRanks, faultDevices
	}
	for _, dpuItem := range dpuInfo.DPUInfo.DPUList {
		if len(dpuItem.FaultList) == 0 || len(dpuItem.AffectedNPU) == 0 {
			continue
		}
		for _, fault := range dpuItem.FaultList {
			mappedLevel := mapDpuFaultLevel(fault.FaultLevel)
			for _, affectedNpuIdx := range dpuItem.AffectedNPU {
				for _, device := range server.DeviceList {
					if !matchNpu(device, affectedNpuIdx) {
						continue
					}
					podUid, podRank, err := info.getPodUidAndRankByCardRank(device.RankID)
					if err != nil {
						hwlog.RunLog.Errorf("dpu fault map to npu failed, jobId=%s, nodeName=%s, "+
							"deviceId=%s, rankId=%s, err=%v", jobId, nodeName, device.DeviceID,
							device.RankID, err)
						continue
					}
					faultRanks = append(faultRanks, constant.FaultRank{
						RankId:     device.RankID,
						PodUid:     podUid,
						PodRank:    podRank,
						FaultCode:  fault.FaultCode,
						FaultLevel: mappedLevel,
						DeviceId:   device.DeviceID,
					})
					faultDevices = append(faultDevices, convertToFaultDevice(&server, fault.FaultCode,
						mappedLevel, device.DeviceID, constant.FaultTypeNPU))
				}
			}
		}
	}
	return faultRanks, faultDevices
}

func getFaultDeviceInfoByRelationFault(jobId, nodeName string, server *constant.ServerHccl) []constant.FaultDevice {
	relationFaultList := relationfault.RelationProcessor.GetRelationFaultInfo(jobId, nodeName)
	hwlog.RunLog.Debugf("jobId: %s, nodeName: %s,  relationFaultList: %v", jobId, nodeName, relationFaultList)
	faultList := make([]constant.FaultDevice, 0)
	for _, fault := range relationFaultList {
		var faultDevice constant.FaultDevice
		if fault.FaultType == constant.SwitchFaultType {
			faultDevice = convertToFaultDevice(server, fault.FaultCode, fault.ExecutedStrategy,
				constant.EmptyDeviceId, constant.FaultTypeSwitch)
			faultDevice.SwitchChipId = strconv.FormatUint(uint64(fault.SwitchChipId), constant.FormatBase)
			faultDevice.SwitchPortId = strconv.FormatUint(uint64(fault.SwitchPortId), constant.FormatBase)
			faultDevice.SwitchFaultTime = strconv.FormatInt(fault.FaultTime, constant.FormatBase)
			faultDevice.FaultTime = fault.FaultTime
		} else if fault.FaultType == constant.DeviceFaultType {
			deviceId, err := faultdomain.GetDeviceIdByDeviceName(fault.NPUName)
			if err != nil {
				hwlog.RunLog.Errorf("jobId %s, node %s, npu name [%s] is invalid",
					jobId, nodeName, fault.NPUName)
				continue
			}
			faultDevice = convertToFaultDevice(server, fault.FaultCode, fault.ExecutedStrategy,
				deviceId, constant.FaultTypeNPU)
			faultDevice.FaultTime = fault.FaultTime
		} else {
			hwlog.RunLog.Warnf("relation fault type:[%s] is unknown", fault.FaultType)
			continue
		}
		faultList = append(faultList, faultDevice)
	}
	return faultList
}

func getFaultListInfoByRelationFault(jobId, nodeName string, server *constant.ServerHccl,
	podInfos *jobPodInfoMap) []constant.FaultRank {
	relationFaultList := relationfault.RelationProcessor.GetRelationFaultInfo(jobId, nodeName)
	faultList := make([]constant.FaultRank, 0)
	if len(relationFaultList) == 0 {
		return faultList
	}
	faultRankCache := buildFaultRankCache(server, podInfos)
	hasHandled := make(map[string]bool)
	for _, fault := range relationFaultList {
		hwlog.RunLog.Debugf("relationFault: %v", fault)
		deviceId, err := getDeviceId(fault)
		if err != nil {
			hwlog.RunLog.Errorf("jobId: %v, node: %v, get deviceId err: %v", jobId, nodeName, err)
			continue
		}
		if fault.FaultType == constant.DeviceFaultType {
			faultRank, ok := faultRankCache[deviceId]
			if !ok {
				continue
			}
			faultRank.FaultCode = fault.FaultCode
			faultRank.FaultLevel = convertRelationFaultLevel(fault.ExecutedStrategy)
			faultList = append(faultList, faultRank)
			continue
		}
		// switch fault: mark all npu as fault
		for _, deviceInfo := range server.DeviceList {
			if hasHandled[deviceInfo.DeviceID] {
				continue // skip handled npu
			}
			hasHandled[deviceInfo.DeviceID] = true
			faultRank, ok := faultRankCache[deviceInfo.DeviceID]
			if !ok {
				continue
			}
			faultRank.FaultCode = fault.FaultCode
			faultRank.FaultLevel = convertRelationFaultLevel(fault.ExecutedStrategy)
			faultList = append(faultList, faultRank)
		}
	}
	hwlog.RunLog.Debugf("faultList of relationFault: %v", faultList)
	return faultList
}

func buildFaultRankCache(server *constant.ServerHccl, podInfos *jobPodInfoMap) map[string]constant.FaultRank {
	faultRankCache := make(map[string]constant.FaultRank)
	for _, deviceInfo := range server.DeviceList {
		podUid, podRankStr, err := podInfos.getPodUidAndRankByCardRank(deviceInfo.RankID)
		if err != nil {
			hwlog.RunLog.Errorf("device %s's rank id is %s, getPodUidAndRankByCardRank err: %v",
				deviceInfo.DeviceIP, deviceInfo.RankID, err)
			continue
		}
		faultRankCache[deviceInfo.DeviceID] = constant.FaultRank{
			RankId:   deviceInfo.RankID,
			PodUid:   podUid,
			PodRank:  podRankStr,
			DeviceId: deviceInfo.DeviceID,
		}
	}
	return faultRankCache
}

func convertRelationFaultLevel(level string) string {
	faultLevel, ok := relationFaultLevelMap[level]
	if !ok {
		return level
	}
	return faultLevel
}

func getDeviceId(fault *constant.FaultInfo) (string, error) {
	deviceId := ""
	if fault.FaultType == constant.SwitchFaultType {
		deviceId = constant.EmptyDeviceId
	} else if fault.FaultType == constant.DeviceFaultType {
		var err error
		deviceId, err = faultdomain.GetDeviceIdByDeviceName(fault.NPUName)
		if err != nil {
			return deviceId, err
		}
	} else {
		return deviceId, fmt.Errorf("relation fault type:[%s] is unknown", fault.FaultType)
	}
	return deviceId, nil
}

func getFautDeviceInfoByFaultRank(server *constant.ServerHccl,
	faultRankList []constant.FaultRank) []constant.FaultDevice {
	if len(faultRankList) == 0 {
		return nil
	}
	faultList := make([]constant.FaultDevice, 0)
	for _, faultRank := range faultRankList {
		faultDevice := convertToFaultDevice(server, faultRank.FaultCode, faultRank.FaultLevel,
			faultRank.DeviceId, constant.FaultTypeNPU)
		faultDevice.FaultTime = faultRank.FaultTime
		faultList = append(faultList, faultDevice)
	}
	return faultList
}

func getFaultDeviceInfoByNodeInfo(server *constant.ServerHccl, nodeInfo *constant.NodeInfo) []constant.FaultDevice {
	if nodeInfo == nil {
		return nil
	}
	faultList := make([]constant.FaultDevice, 0)
	for _, faultDev := range nodeInfo.FaultDevList {
		for _, faultCode := range faultDev.FaultCode {
			deviceId := strconv.FormatInt(faultDev.DeviceId, constant.FormatBase)
			faultDevice := convertToFaultDevice(server, faultCode, faultDev.FaultLevel,
				deviceId, faultDev.DeviceType)
			faultDevice.FaultTime = nodeInfo.UpdateTime
			faultList = append(faultList, faultDevice)
		}
	}
	return faultList
}

func getFaultDeviceInfoBySwitchInfo(server *constant.ServerHccl,
	switchInfo *constant.SwitchInfo) []constant.FaultDevice {
	if switchInfo == nil {
		return nil
	}
	faultList := make([]constant.FaultDevice, 0)
	for _, faultInfo := range switchInfo.SwitchFaultInfo.FaultInfo {
		faultDev := convertToFaultDevice(server, faultInfo.AssembledFaultCode,
			switchInfo.SwitchFaultInfo.FaultLevel, constant.EmptyDeviceId, constant.FaultTypeSwitch)
		faultDev.SwitchChipId = strconv.Itoa(int(faultInfo.SwitchChipId))
		faultDev.SwitchPortId = strconv.Itoa(int(faultInfo.SwitchPortId))
		faultDev.SwitchFaultTime = strconv.FormatInt(faultInfo.AlarmRaisedTime, constant.FormatBase)
		faultDev.FaultTime = faultInfo.AlarmRaisedTime
		faultList = append(faultList, faultDev)
	}
	return faultList
}

func convertToFaultDevice(server *constant.ServerHccl, faultCode,
	faultLevel, deviceId, deviceType string) constant.FaultDevice {
	return constant.FaultDevice{
		ServerName: server.ServerName,
		ServerSN:   server.ServerSN,
		ServerId:   server.ServerID,
		HostIp:     server.HostIp,
		DeviceId:   deviceId,
		FaultCode:  faultCode,
		FaultLevel: faultLevel,
		DeviceType: deviceType,
	}
}

func getFaultCodeByNodeInfo(nodeInfo *constant.NodeInfo) []string {
	if nodeInfo == nil {
		return nil
	}
	faultCodes := make([]string, 0)
	for _, faultDev := range nodeInfo.FaultDevList {
		faultCodes = append(faultCodes, faultDev.FaultCode...)
	}
	return util.RemoveSliceDuplicateElement(faultCodes)
}

func getFaultCodeBySwitchInfo(switchInfo *constant.SwitchInfo) []string {
	if switchInfo == nil {
		return nil
	}
	faultCodes := make([]string, 0)
	for _, faultInfo := range switchInfo.FaultInfo {
		faultCodes = append(faultCodes, faultInfo.AssembledFaultCode)
	}
	return faultCodes
}

func serverHcclToFaultRank(server constant.ServerHccl, podInfos *jobPodInfoMap, faultCode string, nodeStatus string) []constant.FaultRank {
	faultRanks := make([]constant.FaultRank, 0, len(server.DeviceList))
	for _, device := range server.DeviceList {
		podUid, podRank, err := podInfos.getPodUidAndRankByCardRank(device.RankID)
		if err != nil {
			hwlog.RunLog.Errorf("device %s's rank id is %s getPodUidAndRankByCardRank err: %v",
				device.DeviceIP, device.RankID, err)
		}
		faultLevel := constant.SeparateNPU
		// compatible with switch
		if nodeStatus == constant.SubHealthyState {
			faultLevel = constant.SubHealthFault
		}
		faultRanks = append(faultRanks, constant.FaultRank{
			RankId:      device.RankID,
			PodUid:      podUid,
			PodRank:     podRank,
			FaultCode:   faultCode,
			FaultLevel:  faultLevel,
			DoStepRetry: false,
		})
	}
	return faultRanks
}

func getHealthState(faultList []constant.FaultRank, nodeStatusList []string,
	podStrategiesMap map[string]string) string {
	hasSubHealthFault := false
	for _, faultRank := range faultList {
		if faultRank.FaultLevel != constant.SubHealthFault &&
			faultRank.FaultLevel != constant.NotHandleFault &&
			faultRank.FaultLevel != constant.PreSeparateFaultLevelStr &&
			faultRank.FaultLevel != constant.PreSeparateNPU {
			return constant.UnHealthyState
		}
		// npu, switch: subhealthy staus faultLevel is subhealthy
		if faultRank.FaultLevel == constant.SubHealthFault {
			hasSubHealthFault = true
		}
	}
	for _, status := range nodeStatusList {
		if status == constant.UnHealthyState {
			return constant.UnHealthyState
		}
		if status == constant.SubHealthyState {
			hasSubHealthFault = true
		}
	}
	for _, strategy := range podStrategiesMap {
		if strategy == constant.SeparateFaultStrategy {
			return constant.UnHealthyState
		}
		if strategy == constant.SubHealthFaultStrategy {
			hasSubHealthFault = true
		}
	}
	if hasSubHealthFault {
		return constant.SubHealthyState
	}
	return constant.HealthyState
}

func getUnhealthyDevicesSet(advanceDeviceInfo *constant.AdvanceDeviceFaultCm) sets.String {
	unHealthDevSet := sets.NewString(advanceDeviceInfo.CardUnHealthy...)
	unHealthDevSet.Insert(advanceDeviceInfo.NetworkUnhealthy...)
	return unHealthDevSet
}

// isJobUseRdmaOnNode checks whether the job requests full DPU resources on the given node.
func isJobUseRdmaOnNode(nodeName string, node *v1.Node, info *jobPodInfoMap) bool {
	if node == nil || info == nil {
		return false
	}
	rdmaResName, ok := node.Annotations[constant.DpuResourceNameKey]
	if !ok || rdmaResName == "" {
		return false
	}
	rdmaResSet := make(map[string]bool)
	for _, name := range strings.Split(rdmaResName, constant.Comma) {
		if name = strings.TrimSpace(name); name != "" {
			rdmaResSet[name] = true
		}
	}
	if len(rdmaResSet) == 0 {
		return false
	}
	for _, podInfo := range info.podOfRank {
		if podInfo.NodeName != nodeName {
			continue
		}
		for resName, total := range podInfo.ResourceRequests {
			if rdmaResSet[resName] && int(total) == constant.DpuFullCardNum {
				return true
			}
		}
	}
	return false
}

// mapDpuFaultLevel maps a DPU fault level string (reported by dpu-dp) to the clusterd
// FaultLevel constant used by getHealthState. DPU sub-health faults are mapped to
// SubHealthFault ; DPU other faults fall through to SeparateNPU.
func mapDpuFaultLevel(dpuFaultLevel string) string {
	switch dpuFaultLevel {
	case constant.SubHealthFault, constant.NotHandleFault:
		return dpuFaultLevel
	case constant.SeparateDPU:
		return constant.SeparateNPU
	default:
		// unknown DPU fault level return NotHandleFault
		return constant.NotHandleFault
	}
}

// matchNpu checks whether the server device corresponds to the given affected NPU index.
func matchNpu(device constant.Device, affectedNpuIdx int) bool {
	if device.DeviceID == "" {
		return false
	}
	idx, err := strconv.Atoi(device.DeviceID)
	if err != nil {
		return false
	}
	return idx == affectedNpuIdx
}
