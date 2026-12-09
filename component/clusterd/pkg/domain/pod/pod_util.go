// Copyright 2024 Huawei Technologies Co., Ltd.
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

// Package pod a series of pod util function
package pod

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/sets"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/node"
)

const (
	torIpTag     = "sharedTorIp"
	podLabelKey  = "app"
	podGroupKey  = "scheduling.k8s.io/group-name"
	acJobNameKey = "job-name"
	vcJobNameKey = "volcano.sh/job-name"
)

// GetJobKeyByPod get job unique key by pod
func GetJobKeyByPod(info *v1.Pod) string {
	if info == nil {
		hwlog.RunLog.Errorf("serious error, get unique key failed, pod is nil")
		return ""
	}
	for _, owner := range info.GetOwnerReferences() {
		if owner.Controller != nil && *owner.Controller {
			return string(owner.UID)
		}
	}
	hwlog.RunLog.Errorf("serious error, get unique key failed, pod don't have controller")
	return ""
}

// GetPodKey get pod unique key
func GetPodKey(info *v1.Pod) string {
	if info == nil {
		hwlog.RunLog.Errorf("serious error, get unique key failed, pod is nil")
		return ""
	}
	return string(info.UID)
}

// GetPGInfo get podGroup name and namespace and job name by pod info
func GetPGInfo(info *v1.Pod) (jobName, pgName, namespace string) {
	if info == nil {
		hwlog.RunLog.Error("serious error, get podgroup name and namespace failed, pod is nil")
		return "", "", ""
	}

	// get pg name
	annotations := info.GetAnnotations()
	pgName, ok := annotations[podGroupKey]
	if !ok {
		hwlog.RunLog.Errorf("serious error, get podgroup name failed, "+
			"pod(ns=%s, name=%s) doesn`t exist %s annotation", info.Namespace, info.Name, podGroupKey)
		return "", "", ""
	}

	// get jobName
	labels := info.GetLabels()
	jobName, ok = labels[vcJobNameKey]
	if !ok {
		jobName, ok = labels[acJobNameKey]
		if !ok {
			hwlog.RunLog.Errorf("serious error, get job name failed, pod(ns=%s, name=%s) "+
				"doesn`t exist %s or %s label", info.Namespace, info.Name, acJobNameKey, vcJobNameKey)
			return "", "", ""
		}
	}

	return jobName, pgName, info.Namespace
}

// GetPodUsedDev get pod used device id list
func GetPodUsedDev(pod v1.Pod) []string {
	if pod.Annotations == nil {
		return nil
	}
	annoKey := api.Pod910DeviceAnno
	devInfo, exist := pod.Annotations[annoKey]
	if !exist {
		annoKey = api.PodNPUDeviceAnno
		devInfo, exist = pod.Annotations[annoKey]
	}
	if !exist {
		return nil
	}
	var podDev constant.PodDevice
	if err := json.Unmarshal([]byte(devInfo), &podDev); err != nil {
		hwlog.RunLog.Errorf("parse annotation %s of pod <%s/%s> failed, error: %v", annoKey,
			pod.Namespace, pod.Name, err)
		return nil
	}
	devs := make([]string, 0)
	for _, dev := range podDev.Devices {
		devs = append(devs, dev.DeviceID)
	}
	return devs
}

// GetSharedTorIpByPod get shared tor ip by pod
func GetSharedTorIpByPod(pods map[string]v1.Pod) string {
	sharedTorIps := make([]string, 0)
	sharedTorIpMap := make(map[string]struct{}, 0)
	for _, pod := range pods {
		if pod.Annotations == nil {
			continue
		}
		k, ok := pod.Annotations[torTag]
		if !ok || k != sharedTor {
			continue
		}
		sharedTorIp, ok := pod.Annotations[torIpTag]
		if !ok {
			continue
		}
		if _, ok := sharedTorIpMap[sharedTorIp]; ok {
			continue
		}
		sharedTorIps = append(sharedTorIps, sharedTorIp)
		sharedTorIpMap[sharedTorIp] = struct{}{}
	}
	if len(sharedTorIps) == 0 {
		return ""
	}
	shardTorIpBytes, err := json.Marshal(sharedTorIps)
	if err != nil {
		hwlog.RunLog.Errorf("marshal sharedTorIps failed, err: %v", err)
		return ""
	}
	return string(shardTorIpBytes)
}

// GetEnvByPod get pod env
func GetEnvByPod(pods map[string]v1.Pod, envName string) string {
	for _, po := range pods {
		find, env := getEnvFromPod(po, envName)
		if find {
			return env
		}
	}
	return ""
}

func getEnvFromPod(pod v1.Pod, envName string) (bool, string) {
	for _, container := range pod.Spec.Containers {
		find, env := getEnvFromContainer(container, envName)
		if find {
			return find, env
		}
	}
	return false, ""
}

func getEnvFromContainer(container v1.Container, envName string) (bool, string) {
	for _, env := range container.Env {
		if env.Name == envName {
			return true, env.Value
		}
	}
	return false, ""
}

// ConstructRankTableByPod construct rank table by pod
func ConstructRankTableByPod(podsInJob map[string]v1.Pod, replicas int) (constant.RankTable, int) {
	var rankTable constant.RankTable
	if replicas <= 0 {
		hwlog.RunLog.Error("illegal param replicas")
		return rankTable, 0
	}
	completedPodNum := 0
	rankTable.ServerList = make([]constant.ServerHccl, 0, replicas)
	ipSnMap := node.GetNodeIPAndSNMap()
	nodeHavePods := make(map[string]struct{})
	onePodOneNode := true
	for _, pod := range podsInJob {
		podRank := getPodRank(pod)
		if podRank == -1 || podRank >= replicas {
			hwlog.RunLog.Warnf("illegal job information, replicas is %d, but podRank is %d", replicas, podRank)
			continue
		}
		podDev, isShouldAllocated := getPodDevice(pod)
		if len(podDev.Devices) > 0 || !isShouldAllocated {
			completedPodNum++
		}
		if len(podDev.Devices) == 0 {
			continue
		}
		if _, found := nodeHavePods[pod.Spec.NodeName]; found {
			onePodOneNode = false
		}
		nodeHavePods[pod.Spec.NodeName] = struct{}{}
		serverInfo := getServerInfo(podDev, pod, ipSnMap, podRank)
		rankTable.ServerList = append(rankTable.ServerList, serverInfo)
	}
	// if pods on diff nodes then server id is host ip
	if onePodOneNode {
		for i := range rankTable.ServerList {
			rankTable.ServerList[i].ServerID = rankTable.ServerList[i].HostIp
		}
	}
	sort.Slice(rankTable.ServerList, func(i, j int) bool {
		iRankID, iErr := strconv.Atoi(rankTable.ServerList[i].DeviceList[0].RankID)
		jRankID, jErr := strconv.Atoi(rankTable.ServerList[j].DeviceList[0].RankID)
		if iErr != nil || jErr != nil {
			return false
		}
		return iRankID < jRankID
	})
	rankTable.ServerCount = strconv.Itoa(len(rankTable.ServerList))
	return rankTable, completedPodNum
}

func getContainerIdsbyPod(pod *v1.Pod) map[string]string {
	if pod == nil {
		return nil
	}
	containerIds := make(map[string]string)
	for _, containerStatus := range pod.Status.ContainerStatuses {
		containerName := containerStatus.Name
		containerId := containerStatus.ContainerID
		containerIds[containerName] = containerId
	}
	return containerIds
}

func getServerInfo(podDev constant.PodDevice, pod v1.Pod, ipSnMap map[string]string, podRank int) constant.ServerHccl {
	server := constant.ServerHccl{
		ServerID:     podDev.ServerID,
		HostIp:       podDev.HostIp,
		PodID:        podDev.PodName,
		PodNameSpace: pod.Namespace,
		ServerName:   pod.Spec.NodeName,
		SuperPodId:   podDev.SuperPodId,
		ServerSN:     getSN(pod.Spec.NodeName, podDev.HostIp, ipSnMap),
		PodName:      pod.Name,
		ContainerIds: getContainerIdsbyPod(&pod),
	}

	podDevNum := len(podDev.Devices)
	for idx, dev := range podDev.Devices {
		serverDev := constant.Device{
			DeviceID:      dev.DeviceID,
			DeviceIP:      dev.DeviceIP,
			RankID:        strconv.Itoa(podRank*podDevNum + idx),
			SuperDeviceID: dev.SuperDeviceID,
		}
		server.DeviceList = append(server.DeviceList, serverDev)
	}
	return server
}

func getSN(serverName, nodeIp string, ipSnMap map[string]string) string {
	if serverName != "" {
		return node.GetNodeSNByName(serverName)
	}
	if nodeIp != "" {
		return ipSnMap[nodeIp]
	}
	hwlog.RunLog.Warn("server name and server id are both empty")
	return ""
}

func getPodDevice(pod v1.Pod) (constant.PodDevice, bool) {
	annoKey := api.Pod910DeviceAnno
	devInfo, exist := pod.Annotations[annoKey]
	if !exist {
		annoKey = api.PodNPUDeviceAnno
		devInfo, exist = pod.Annotations[annoKey]
	}
	if !exist {
		return constant.PodDevice{}, shouldAllocated(pod.Spec.Containers)
	}
	var podDev constant.PodDevice
	if err := json.Unmarshal([]byte(devInfo), &podDev); err != nil {
		hwlog.RunLog.Errorf("parse annotation %s of pod <%s/%s> error: %v", annoKey, pod.Namespace, pod.Name, err)
	}
	return podDev, true
}

func getPodRank(pod v1.Pod) int {
	rankIndexStr, ok := pod.Annotations[api.PodRankIndexAnno]
	if !ok {
		hwlog.RunLog.Errorf("get pod annotation %s failed, pod: %s", api.PodRankIndexAnno, pod.Name)
		return -1
	}
	rankIndexInt, err := strconv.Atoi(rankIndexStr)
	if err != nil {
		hwlog.RunLog.Errorf("string to int failed, pod: %s, err: %v", pod.Name, err)
		return -1
	}
	return rankIndexInt
}

// GetPodDeviceNumByJobId get pod device num by job Key
func GetPodDeviceNumByJobId(jobKey string) int {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()
	podsInJob := podManager.jobPodMap[jobKey]

	// is inference task?
	var isInference bool

	for _, pod := range podsInJob {
		podDev, _ := getPodDevice(pod)
		if pod.Labels != nil && pod.Labels[constant.MindIeJobIdLabelKey] != "" &&
			pod.Labels[constant.MindIeAppTypeLabelKey] != "" {
			isInference = true
		}
		if len(podDev.Devices) != 0 {
			return len(podDev.Devices)
		}
	}
	// inference task, return 0
	if isInference || len(podsInJob) == 0 {
		return 0
	}
	hwlog.RunLog.Debugf("failed get pod device num, job key: %s, len(podsInJob): %d", jobKey, len(podsInJob))
	return 0
}

// GetPodByRankIndex get pod by rank index
func GetPodByRankIndex(jobKey, podRank string) v1.Pod {
	podsInJob := GetPodByJobId(jobKey)
	return GetPodByRankIndexInPods(podRank, podsInJob)
}

// GetModelFramework get model framework
func GetModelFramework(podsInJob map[string]v1.Pod) string {
	for _, pod := range podsInJob {
		modelFramework := pod.GetLabels()
		framework, ok := modelFramework[podLabelKey]
		if ok {
			return framework
		}
	}
	hwlog.RunLog.Debug("get framework from pod failed")
	return ""
}

// GetMinMember get min member
func GetMinMember(podsInJob map[string]v1.Pod) int {
	for _, pod := range podsInJob {
		annos := pod.GetAnnotations()
		minMemberStr, ok := annos[api.MinAvailableKey]
		if !ok {
			continue
		}
		minMember, err := strconv.Atoi(minMemberStr)
		if err != nil || minMember <= 0 {
			hwlog.RunLog.Errorf("minMemberStr is invalid, pod: %s, err: %v, minMember:%s",
				pod.Name, err, minMemberStr)
			return 0
		}
		return minMember
	}
	return 0
}

// DeviceAllocateIsCompleted pod need to be allocated and have already been allocated
func DeviceAllocateIsCompleted(p v1.Pod) bool {
	// pod need to be allocated
	containers := p.Spec.Containers
	if len(containers) == 0 {
		return false
	}
	if !shouldAllocated(containers) {
		return true
	}
	// pod already been allocated
	_, exist := p.Annotations[api.Pod910DeviceAnno]
	_, existNpu := p.Annotations[api.PodNPUDeviceAnno]
	return exist || existNpu
}

func shouldAllocated(containers []v1.Container) bool {
	for _, container := range containers {
		resourceLimits := container.Resources.Limits
		if len(resourceLimits) == 0 {
			continue
		}
		for resourceName := range resourceLimits {
			if strings.Contains(resourceName.String(), api.ResourceNamePrefix) {
				return true
			}
		}
	}
	return false
}

// GetPGByPod get PodGroup by pod info
func GetPGByPod(jobKey string) (jobName, pgName, namespace string) {
	podsInJob := GetPodByJobId(jobKey)
	for _, po := range podsInJob {
		jobName, pgName, namespace = GetPGInfo(&po)
		if jobName != "" && pgName != "" && namespace != "" {
			return jobName, pgName, namespace
		}
	}

	hwlog.RunLog.Errorf("job(uid=%s) relative pods is empty, get pgName, jobName failed", jobKey)
	return
}

// ConstructServersByJobKey Construct server hccl list by job key
func ConstructServersByJobKey(jobKey string) map[string]constant.ServerHccl {
	podMap := GetPodByJobId(jobKey)
	servers := make(map[string]constant.ServerHccl, len(podMap))
	onePodOneNode := JudgePodOnDiffNode(podMap)
	for _, pod := range podMap {
		if pod.Spec.NodeName == "" {
			hwlog.RunLog.Debugf("job: %s server pod %s is not scheduled", jobKey, pod.Name)
			return nil
		}
		nodeName := pod.Spec.NodeName
		serverId := string(pod.UID)

		// if pods on diff nodes then server id is node ip. used in mindie.
		if onePodOneNode {
			serverId = node.GetNodeIpByName(nodeName)
		}
		servers[nodeName] = constant.ServerHccl{
			ServerID:     serverId,
			HostIp:       node.GetNodeIpByName(nodeName),
			PodID:        pod.Name,
			PodNameSpace: pod.Namespace,
			ServerName:   nodeName,
			ServerSN:     node.GetNodeSNByName(nodeName),
			PodName:      pod.Name,
			ContainerIds: getContainerIdsbyPod(&pod),
		}
	}
	return servers
}

// JudgePodOnDiffNode judge pods whether on diff nodes
func JudgePodOnDiffNode(podMap map[string]v1.Pod) bool {
	nodePodFlg := make(map[string]struct{})
	onePodOneNode := true
	for _, pod := range podMap {
		if _, found := nodePodFlg[pod.Spec.NodeName]; found {
			onePodOneNode = false
		}
		nodePodFlg[pod.Spec.NodeName] = struct{}{}
	}
	return onePodOneNode
}

// GetUsedDevicesByNodeName get used devices by node name
func GetUsedDevicesByNodeName(nodeName string) sets.String {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()

	usedDevice := sets.String{}
	if podManager.nodePodMap == nil {
		return usedDevice
	}
	if _, exist := podManager.nodePodMap[nodeName]; !exist {
		return usedDevice
	}
	for _, pod := range podManager.nodePodMap[nodeName] {
		if pod.Status.Phase == v1.PodFailed || pod.Status.Phase == v1.PodSucceeded {
			continue
		}
		ascendReal, exist := pod.Annotations[api.PodAnnotationAscendReal]
		if !exist || ascendReal == "" {
			continue
		}
		usedDevice = usedDevice.Insert(strings.Split(ascendReal, constant.Comma)...)
	}
	return usedDevice
}

// HasVolcanoTaskOnNode is used to judge whether the node has volcano scheduled tasks
func HasVolcanoTaskOnNode(nodeName string) bool {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()

	if podManager.nodePodMap == nil {
		return false
	}
	if _, exist := podManager.nodePodMap[nodeName]; !exist {
		return false
	}
	for _, pod := range podManager.nodePodMap[nodeName] {
		if pod.Status.Phase == v1.PodFailed || pod.Status.Phase == v1.PodSucceeded {
			continue
		}
		if pgName, exist := pod.Annotations[podGroupKey]; exist && pgName != "" {
			return true
		}
	}
	return false
}

// GetPodByRankIndexInPods get pod by rank index in pods
func GetPodByRankIndexInPods(podRank string, podsInJob map[string]v1.Pod) v1.Pod {
	for _, pod := range podsInJob {
		if pod.Annotations[api.PodRankIndexAnno] == podRank {
			return pod
		}
	}
	return v1.Pod{}
}

// CreateDevNameJobMap create dev name job map. devType: eg. Ascend910
func CreateDevNameJobMap(nodeName string, devType string) map[string]string {
	devJobMap := make(map[string]string)
	pods, exist := GetPodsByNodeName(nodeName)
	if !exist {
		return nil
	}
	for _, podInfo := range pods {
		jobId := GetJobKeyByPod(&podInfo)
		if jobId == "" {
			continue
		}
		usedDevs := GetPodUsedDev(podInfo)
		for _, devId := range usedDevs {
			devName := convertDevIdToName(devId, devType)
			devJobMap[devName] = jobId
		}
	}
	return devJobMap
}

func convertDevIdToName(id string, devType string) string {
	return fmt.Sprintf("%s-%s", devType, id)
}

// GetJobIdByDev get job id by dev
func GetJobIdByDev(devJobMap map[string]string, devName string) string {
	if len(devJobMap) == 0 {
		return ""
	}
	jobId, ok := devJobMap[devName]
	if !ok {
		return ""
	}
	return jobId
}

// CheckPodIsNotSoftShareDev check pod is softShareDev
func CheckPodIsNotSoftShareDev(podId string) bool {
	localPod, ok := GetPodByPodId(podId)
	if !ok {
		return true
	}
	return localPod.Annotations == nil || localPod.Annotations[api.SchedulePolicyAnnoKey] != api.Chip1SoftShareDev
}
