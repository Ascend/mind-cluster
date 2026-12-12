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

// Package pod a series of pod storage function
package pod

import (
	"sync"

	"k8s.io/api/core/v1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/common/util"
)

const (
	maxPodNum  = 1000000
	initPodNum = 1000
	torTag     = "isSharedTor"
	sharedTor  = "1"
	initJobNum = 100
)

var (
	podManager                      Manager
	runningEventChan                = make(chan *v1.Pod, constant.MaxEventChanLen)
	deletedEventChan                = make(chan *v1.Pod, constant.MaxEventChanLen)
	hotSwitchStatusMap              = &sync.Map{}
	backupPodsAfterSourcePodDeleted = &sync.Map{}
)

// Manager use for pod data manager
type Manager struct {
	podMap      map[string]v1.Pod
	nodePodMap  map[string]map[string]v1.Pod // key: node name, value: pods in node
	jobPodMap   map[string]map[string]v1.Pod
	jobReqMap   map[string]map[string]struct{} // key: job id, value: union of observed resource request names
	podMapMutex sync.RWMutex
}

func init() {
	podManager.podMap = make(map[string]v1.Pod, initPodNum)
	podManager.nodePodMap = make(map[string]map[string]v1.Pod)
	podManager.jobPodMap = make(map[string]map[string]v1.Pod, initJobNum)
	podManager.jobReqMap = make(map[string]map[string]struct{}, initJobNum)
	podManager.podMapMutex = sync.RWMutex{}
}

// SavePod save pod with lock, Please do not add time-consuming code
func SavePod(podInfo *v1.Pod) {
	podManager.podMapMutex.Lock()
	podKey, jobKey := addPodInCache(podInfo)
	podManager.podMapMutex.Unlock()

	if IsNewPodForHotSwitch(podInfo) {
		if !hasHandled(podKey) && podInfo.Status.Phase == v1.PodRunning {
			hwlog.RunLog.Infof("hotswitch new pod running, jobKey=%s, podName=%s", jobKey, podInfo.Name)
			runningEventChan <- podInfo
			hotSwitchStatusMap.Store(podKey, struct{}{})
		}
	}
}

// UpdatePod save pod with lock, Please do not add time-consuming code
func UpdatePod(oldPod *v1.Pod, newPod *v1.Pod) {
	podManager.podMapMutex.Lock()
	podKey, jobKey := updatePodInCache(oldPod, newPod)
	podManager.podMapMutex.Unlock()

	if IsNewPodForHotSwitch(newPod) {
		if !hasHandled(podKey) && newPod.Status.Phase == v1.PodRunning {
			hwlog.RunLog.Infof("hotswitch new pod running, jobKey=%s, podName=%s", jobKey, newPod.Name)
			runningEventChan <- newPod
			hotSwitchStatusMap.Store(podKey, struct{}{})
		}
	}
}

// DeletePod delete pod with lock, Please do not add time-consuming code
func DeletePod(podInfo *v1.Pod) {
	podManager.podMapMutex.Lock()
	_, jobKey := deletePodInCache(podInfo)
	podManager.podMapMutex.Unlock()

	value, exists := podInfo.Annotations[api.InHotSwitchFlowKey]
	if exists && value == api.InHotSwitchFlowValue {
		hwlog.RunLog.Infof("hotswitch pod deleted, jobKey=%s, podName=%s, phase:%s", jobKey, podInfo.Name, podInfo.Status.Phase)
		deletedEventChan <- podInfo
		// fault pod deleted, genn job summary info again
		backupNewPodName, ok := podInfo.Annotations[api.BackupNewPodNameKey]
		if ok {
			backupPodsAfterSourcePodDeleted.Store(backupNewPodName, struct{}{})
		}
	}
}

// GetPodByJobId get pod by jobId
func GetPodByJobId(jobKey string) map[string]v1.Pod {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()
	localPodMap := podManager.jobPodMap[jobKey]
	newPodMap := new(map[string]v1.Pod)
	err := util.DeepCopy(newPodMap, localPodMap)
	if err != nil {
		hwlog.RunLog.Errorf("copy podMap failed, err：%v", err)
	}
	return *newPodMap
}

// GetPodByPodId get pod by podid
func GetPodByPodId(podId string) (v1.Pod, bool) {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()
	pod, exist := podManager.podMap[podId]
	if !exist {
		hwlog.RunLog.Errorf("pod %s is not exist in pod storage", podId)
		return v1.Pod{}, false
	}
	return pod, true
}

// GetPodsByNodeName get pods by node name
func GetPodsByNodeName(nodeName string) (map[string]v1.Pod, bool) {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()
	pods, exist := podManager.nodePodMap[nodeName]
	if !exist {
		hwlog.RunLog.Debugf("node %s is not exist in pod storage", nodeName)
		return map[string]v1.Pod{}, false
	}
	result := make(map[string]v1.Pod, len(pods))
	for podKey, podInfo := range pods {
		result[podKey] = *podInfo.DeepCopy()
	}
	return result, true
}

// GetPodByJobIdAndPodName get pod by jobId and pod name
func GetPodByJobIdAndPodName(jobKey, podName string) (v1.Pod, bool) {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()
	localPodMap := podManager.jobPodMap[jobKey]

	for _, pod := range localPodMap {
		if pod.Name == podName {
			return pod, true
		}
	}
	hwlog.RunLog.Errorf("pod %s is not exist in pod storage", podName)
	return v1.Pod{}, false
}

// GetSimplePodByJobId get pod by jobId
func GetSimplePodByJobId(jobKey string) map[string]*constant.SimplePodInfo {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()
	localPodMap := podManager.jobPodMap[jobKey]
	result := make(map[string]*constant.SimplePodInfo)
	for uid, pod := range localPodMap {
		// podRank may be empty string
		podRank := pod.Annotations[api.PodRankIndexAnno]
		reqTotal := make(map[string]int64)
		for _, container := range pod.Spec.Containers {
			for resName, quantity := range container.Resources.Requests {
				reqTotal[string(resName)] += quantity.Value()
			}
		}
		result[uid] = &constant.SimplePodInfo{
			PodUid:           uid,
			PodRank:          podRank,
			NodeName:         pod.Spec.NodeName,
			ResourceRequests: reqTotal,
		}
	}
	return result
}

// GetRunningEventChan get running event chan
func GetRunningEventChan() chan *v1.Pod {
	return runningEventChan
}

// GetDeletedEventChan get deleted event chan
func GetDeletedEventChan() chan *v1.Pod {
	return deletedEventChan
}

func IsNewPodForHotSwitch(pod *v1.Pod) bool {
	value, exists := pod.Annotations[api.PodTypeKey]
	return exists && value == api.PodTypeBackup
}

func hasHandled(podKey string) bool {
	_, exists := hotSwitchStatusMap.Load(podKey)
	return exists
}

// IsBackupPodAfterSourcePodDeleted check if backup pod deleted
func IsBackupPodAfterSourcePodDeleted(name string) bool {
	if _, exist := backupPodsAfterSourcePodDeleted.Load(name); exist {
		return true
	}
	return false
}

// DeleteFromBackupPodsMaps delete backup pod from map
func DeleteFromBackupPodsMaps(name string) {
	backupPodsAfterSourcePodDeleted.Delete(name)
}

func updatePodInCache(oldPod *v1.Pod, newPod *v1.Pod) (string, string) {
	_, _ = deletePodInCache(oldPod)
	return addPodInCache(newPod)
}

func addPodInCache(podInfo *v1.Pod) (string, string) {
	podKey := GetPodKey(podInfo)
	podManager.podMap[podKey] = *podInfo
	if podInfo.Spec.NodeName != "" {
		if podManager.nodePodMap[podInfo.Spec.NodeName] == nil {
			podManager.nodePodMap[podInfo.Spec.NodeName] = make(map[string]v1.Pod)
		}
		podManager.nodePodMap[podInfo.Spec.NodeName][podKey] = *podInfo
	}

	jobKey := GetJobKeyByPod(podInfo)
	if jobKey != "" {
		if podManager.jobPodMap[jobKey] == nil {
			podManager.jobPodMap[jobKey] = map[string]v1.Pod{}
		}
		podManager.jobPodMap[jobKey][podKey] = *podInfo
		mergeJobRequests(jobKey, podInfo.Spec.Containers)
	}
	return podKey, jobKey
}

// mergeJobRequests unions the container request names into the job's remembered set. The set
// only grows (pod templates are immutable) and is not cleared on pod deletion, so it stays
// stable across the job-wide pod restart of rescheduling, during which the live pod cache is
// transiently empty. The caller must hold the lock.
func mergeJobRequests(jobKey string, containers []v1.Container) {
	set := podManager.jobReqMap[jobKey]
	if set == nil {
		set = make(map[string]struct{})
		podManager.jobReqMap[jobKey] = set
	}
	for _, container := range containers {
		for resName := range container.Resources.Requests {
			set[string(resName)] = struct{}{}
		}
	}
}

// HasJobRequest reports whether the job has ever been observed requesting any of the given
// resource names. The observation is maintained by SavePod/UpdatePod and survives pod deletion
// (e.g. the job-wide pod restart of rescheduling), so it is more stable than iterating the
// live pods of the job. Clear it with DeleteJobRequests when the job is deleted.
func HasJobRequest(jobKey string, resNames map[string]struct{}) bool {
	podManager.podMapMutex.RLock()
	defer podManager.podMapMutex.RUnlock()
	for name := range podManager.jobReqMap[jobKey] {
		if _, ok := resNames[name]; ok {
			return true
		}
	}
	return false
}

// DeleteJobRequests deletes the job's remembered request names, called when the job is deleted
func DeleteJobRequests(jobKey string) {
	podManager.podMapMutex.Lock()
	defer podManager.podMapMutex.Unlock()
	delete(podManager.jobReqMap, jobKey)
}

func deletePodInCache(podInfo *v1.Pod) (string, string) {
	podKey := GetPodKey(podInfo)
	delete(podManager.podMap, podKey)
	if podInfo.Spec.NodeName != "" {
		if podManager.nodePodMap[podInfo.Spec.NodeName] != nil {
			delete(podManager.nodePodMap[podInfo.Spec.NodeName], GetPodKey(podInfo))
			if len(podManager.nodePodMap[podInfo.Spec.NodeName]) == 0 {
				delete(podManager.nodePodMap, podInfo.Spec.NodeName)
			}
		}
	}

	jobKey := GetJobKeyByPod(podInfo)
	if jobKey != "" {
		if len(podManager.jobPodMap[jobKey]) > 0 {
			delete(podManager.jobPodMap[jobKey], GetPodKey(podInfo))
			if len(podManager.jobPodMap[jobKey]) == 0 {
				delete(podManager.jobPodMap, jobKey)
			}
		}
	}
	return podKey, jobKey
}
