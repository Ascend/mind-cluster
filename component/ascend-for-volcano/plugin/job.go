/*
Copyright(C)2020-2026. Huawei Technologies Co.,Ltd. All rights reserved.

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

/*
Package plugin is using for HuaWei Ascend pin affinity schedule frame.
*/
package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/cache"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/downgrade"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

// init the SchedulerJob's init.
func (sJob *SchedulerJob) init(vcJob *api.JobInfo, sHandle *ScheduleHandler) error {
	if sJob == nil || vcJob == nil {
		return errors.New("parameter is nil")
	}
	if initErr := sJob.initByJobInfo(vcJob); initErr != nil {
		return initErr
	}

	if !sJob.isJobSupportByPlugin() {
		return fmt.Errorf("%s's plugin not register", sJob.Name)
	}

	sJob.initSelfPluginByJobInfo(sHandle)
	return nil
}

func (sJob *SchedulerJob) VerifyCachedSuperPods(nodes []*api.NodeInfo, preferPreviousNode bool) bool {
	if !*sJob.JobReadyTag || len(sJob.SuperPods) == 0 {
		return false
	}
	if sJob.SuperPodsVerified {
		return true
	}
	sJob.SuperPodsVerified = true
	if sJob.IsCachedSuperPodsValid(nodes) && preferPreviousNode {
		klog.V(util.LogInfoLev).Infof("job <%s> cached super pods are still available, "+
			"schedule directly from cache, super pods num: %d", sJob.Name, len(sJob.SuperPods))
		return true
	}
	klog.V(util.LogInfoLev).Infof("job <%s> cached super pods are invalid or prefer-previous-node is disabled, "+
		"need to reschedule, preferPreviousNode: %v, super pods num: %d",
		sJob.Name, preferPreviousNode, len(sJob.SuperPods))
	return false
}

// IsCachedSuperPodsValid checks that all cached SuperPod nodes exist in the
// current candidate node set. Nodes where pods are still running are excluded
// because they are naturally occupied and absent from the candidate set.
func (sJob *SchedulerJob) IsCachedSuperPodsValid(nodes []*api.NodeInfo) bool {
	nodeSet := make(map[string]struct{}, len(nodes))
	for _, n := range nodes {
		nodeSet[n.Name] = struct{}{}
	}
	runningNodes := make(map[string]struct{})
	for _, task := range sJob.Tasks {
		if task.NodeName != "" {
			runningNodes[task.NodeName] = struct{}{}
		}
	}
	for _, sp := range sJob.SuperPods {
		for _, sn := range sp {
			if _, running := runningNodes[sn.Name]; running {
				continue
			}
			if _, ok := nodeSet[sn.Name]; !ok {
				return false
			}
		}
	}
	return true
}

// Determine if the selectors are exactly equal.
func isSelectorContains(defValue, jobValue string) bool {
	for _, v := range strings.Split(defValue, "|") {
		if strings.EqualFold(v, jobValue) {
			return true
		}
	}

	return false
}

// Determine if the two string has same element.
func isEachStringContainsSameElement(first, second, seq string) bool {
	if first == second {
		return true
	}
	fList := strings.Split(first, seq)
	sList := strings.Split(second, seq)
	for _, vFirst := range fList {
		for _, vSecond := range sList {
			if strings.EqualFold(vFirst, vSecond) {
				return true
			}
		}
	}
	return false
}

// getTaskSelectors get task's selector.
func getTaskSelectors(task *api.TaskInfo) map[string]string {
	if task == nil {
		klog.V(util.LogErrorLev).Infof("getTaskSelectors task nil.")
		return nil
	}
	return task.Pod.Spec.NodeSelector
}

// getTaskLabels get task's Labels.
func getTaskLabels(task *api.TaskInfo) map[string]string {
	if task == nil || task.Pod == nil {
		klog.V(util.LogErrorLev).Infof("getTaskLabels: task or pod is nil.")
		return nil
	}
	return task.Pod.Labels
}

// getJobSelectorFromVcJob get job selector.
func getJobSelectorFromVcJob(job *api.JobInfo) map[string]string {
	if job == nil {
		klog.V(util.LogErrorLev).Infof("getJobSelectorFromVcJob job nil.")
		return nil
	}
	var jobLabel = make(map[string]string, util.MapInitNum)
	for _, task := range job.Tasks {
		if task.Pod == nil {
			continue
		}
		taskSelectors := task.Pod.Spec.NodeSelector
		for k, v := range taskSelectors {
			label, ok := jobLabel[k]
			if !ok {
				// no task selector
				jobLabel[k] = v
				continue
			}
			if isSelectorContains(label, v) {
				// has task selector
				continue
			}
			// use '|' to join tasks
			jobLabel[k] = label + "|" + v
		}
	}
	return jobLabel
}

// getJobLabelFromVcJob get job's label, not task's.
func getJobLabelFromVcJob(job *api.JobInfo) map[string]string {
	if job == nil {
		klog.V(util.LogErrorLev).Infof("getJobLabelFromVcJob job nil.")
		return nil
	}
	resLabel := make(map[string]string, util.MapInitNum)
	if job.PodGroup != nil {
		for labelKey, labelValue := range job.PodGroup.Labels {
			resLabel[labelKey] = labelValue
		}
	}

	for _, task := range job.Tasks {
		taskSelector := getTaskLabels(task)
		for k, v := range taskSelector {
			label, ok := resLabel[k]
			if !ok {
				// no task selector
				resLabel[k] = v
				continue
			}
			if isSelectorContains(label, v) {
				// has task selector
				continue
			}
			// use '|' to join tasks
			resLabel[k] = label + "|" + v
		}
	}
	return resLabel
}

// getJobAnnotationFromJobInfo get job's annotation from podgroup and task's.
func getJobAnnotationFromJobInfo(jobInfo *api.JobInfo) map[string]string {
	var resAnno = make(map[string]string, util.MapInitNum)
	if jobInfo == nil {
		return resAnno
	}
	if jobInfo.PodGroup != nil && jobInfo.PodGroup.Annotations != nil {
		resAnno = jobInfo.PodGroup.Annotations
	}
	for _, task := range jobInfo.Tasks {
		if task == nil || task.Pod == nil {
			continue
		}
		for _, key := range annotationKeysForPodGroup {
			if _, ok := resAnno[key]; ok {
				continue
			}
			if _, ok := task.Pod.Annotations[key]; ok {
				resAnno[key] = task.Pod.Annotations[key]
			}
		}
		break
	}
	return resAnno
}

// GetVCJobReqNPUTypeFromJobInfo get job request resource, only NPU.
func GetVCJobReqNPUTypeFromJobInfo(vcJob *api.JobInfo) (string, int, error) {
	if vcJob == nil || vcJob.TotalRequest == nil || vcJob.PodGroup == nil {
		klog.V(util.LogInfoLev).Infof("GetVCJobReqNPUTypeFromJobInfo nil job's parameter.")
		return "", 0, errors.New("nil parameter")
	}

	vcMinResource := getVcjobMinResource(vcJob)
	for k, v := range vcMinResource.ScalarResources {
		if util.IsNPUResource(k) || util.IsStaticVnpuResource(k) {
			return string(k), int(v / util.NPUHexKilo), nil
		}
	}

	if v, ok := vcJob.PodGroup.Annotations[util.SchedulePluginAnno]; ok {
		return util.HwPreName + v, 0, nil
	}

	klog.V(util.LogDebugLev).Infof("GetVCJobReqNPUTypeFromJobInfo %+v.", vcMinResource.ScalarResources)
	return "", 0, nil
}

func getVcjobMinResource(job *api.JobInfo) *api.Resource {
	if job.PodGroup.Spec.MinResources == nil {
		return api.EmptyResource()
	}
	return api.NewResource(*job.PodGroup.Spec.MinResources)
}

// getVCTaskReqNPUTypeFromTaskInfo get task request resource, only NPU.
func getVCTaskReqNPUTypeFromTaskInfo(vcTask *api.TaskInfo) (string, int) {
	if vcTask == nil || vcTask.Resreq == nil {
		klog.V(util.LogInfoLev).Infof("getVCTaskReqNPUTypeFromTaskInfo nil job's parameter.")
		return "", 0
	}
	for k, v := range vcTask.Resreq.ScalarResources {
		if util.IsNPUResource(k) || util.IsStaticVnpuResource(k) {
			return string(k), int(v / util.NPUHexKilo)
		}
		continue
	}
	klog.V(util.LogInfoLev).Infof("getVCTaskReqNPUTypeFromTaskInfo %+v.", vcTask.Resreq.ScalarResources)
	return "", 0
}

// InitJobNPUTasks get NPUTask from jobInfo.
func InitJobNPUTasks(vcJob *api.JobInfo) map[api.TaskID]util.NPUTask {
	if vcJob == nil {
		return nil
	}
	if len(vcJob.Tasks) == 0 {
		klog.V(util.LogDebugLev).Infof("InitJobNPUTasks %s not init has no task.", vcJob.Name)
		return nil
	}
	resultMap := make(map[api.TaskID]util.NPUTask, util.MapInitNum)
	usedRanks := make(map[string]bool)
	terminatingPodNum := 0
	for taskID, taskInf := range vcJob.Tasks {
		if taskInf == nil || taskInf.Pod == nil {
			continue
		}
		initNormalJobIndex(taskInf, usedRanks)
		name, num := util.GetNPURequestFromTask(taskInf)
		resultMap[taskID] = util.NPUTask{
			Name:        taskInf.Name,
			NameSpace:   taskInf.Namespace,
			ReqNPUName:  name,
			ReqNPUNum:   num,
			Label:       getTaskLabels(taskInf),
			VTask:       &util.VTask{},
			NodeName:    taskInf.NodeName,
			Annotation:  taskInf.Pod.Annotations,
			PodStatus:   taskInf.Pod.Status.Phase,
			TaskSpecKey: getTaskID(taskInf.Pod),
		}
		if taskInf.Pod.DeletionTimestamp != nil {
			terminatingPodNum++
		}
	}
	if terminatingPodNum != 0 {
		return resultMap
	}

	return updateTaskNotUsedHcclRankIndex(resultMap, usedRanks)
}

func getTaskID(pod *v1.Pod) api.TaskID {
	if pod == nil {
		return ""
	}
	if ts, found := pod.Annotations[util.TaskSpecAnno]; found && len(ts) != 0 {
		return api.TaskID(ts)
	}

	return ""
}

// initSelfPluginByJobInfo init job's policyHandler, the deal plugin.
func (sJob *SchedulerJob) initSelfPluginByJobInfo(sHandle *ScheduleHandler) {
	if sJob == nil {
		return
	}
	if sJob.NPUJob.IsNPUJob() {
		sJob.policyHandler = sHandle.PolicyBuilder()
	}
}

// initNormalJobIndex init job's task index.
func initNormalJobIndex(taskInf *api.TaskInfo, usedRanks map[string]bool) {
	if usedRanks == nil || taskInf == nil || taskInf.Pod == nil {
		return
	}
	if taskInf.Pod.Annotations == nil {
		taskInf.Pod.Annotations = make(map[string]string)
	}
	if k, ok := taskInf.Pod.Annotations[PodRankIndexKey]; ok && taskInf.Pod.Status.Phase != v1.PodFailed {
		usedRanks[k] = true
		return
	}
	if k, ok := taskInf.Pod.Labels[statefulsetPodName]; ok {
		tmpStr := strings.Split(k, "-")
		taskInf.Pod.Annotations[PodRankIndexKey] = tmpStr[len(tmpStr)-1]
		usedRanks[tmpStr[len(tmpStr)-1]] = true
		return
	}
	for _, c := range taskInf.Pod.Spec.Containers {
		for _, env := range c.Env {
			if env.Name == vcTaskIndex {
				taskInf.Pod.Annotations[PodRankIndexKey] = env.Value
				usedRanks[env.Value] = true
				return
			}
		}
	}
}

func updateTaskNotUsedHcclRankIndex(resultMap map[api.TaskID]util.NPUTask,
	usedRanks map[string]bool) map[api.TaskID]util.NPUTask {
	if usedRanks == nil {
		return resultMap
	}
	var allocateRank []string
	for i := 0; i < len(resultMap); i++ {
		if usedRanks[strconv.Itoa(i)] {
			continue
		}
		allocateRank = append(allocateRank, strconv.Itoa(i))
	}
	if len(allocateRank) == 0 {
		return resultMap
	}
	newResultMap := make(map[api.TaskID]util.NPUTask, len(resultMap))
	var i int
	for k, v := range resultMap {
		if _, ok := v.Annotation[PodRankIndexKey]; !ok && i < len(allocateRank) {
			v.Annotation[PodRankIndexKey] = allocateRank[i]
			index, err := strconv.Atoi(allocateRank[i])
			if err != nil {
				klog.V(util.LogDebugLev).Infof("updateTaskNotUsedHcclRankIndex %s task index %s.",
					v.Name, allocateRank[i])
				continue
			}
			v.Index = index
			i++
		}
		newResultMap[k] = v
	}
	return newResultMap
}

// isJobInitial Determine if the task is ready.
func isJobInitial(job *api.JobInfo) bool {
	return job.ValidTaskNum() >= job.MinAvailable && getJobTerminatingPodNum(job) == 0
}

func getJobTerminatingPodNum(job *api.JobInfo) int {
	tNum := 0
	for _, task := range job.Tasks {
		if task.Pod != nil && task.Pod.DeletionTimestamp != nil {
			tNum++
		}
	}
	return tNum
}

func (sJob *SchedulerJob) recordTorJobServerList(sHandle *ScheduleHandler) {
	if sJob == nil || sHandle == nil || sHandle.Tors == nil || !sJob.IsTorAffinityJob() {
		return
	}
	if _, found := sHandle.ServerListRecordFlag[sJob.Name]; found {
		return
	}
	torShareMap := sHandleTorsToTorShareMap(sHandle)
	jobLog := make(map[string]TorShare)
	var nodeJobs []NodeJobInfo
	for ip, v := range torShareMap {
		nodeJobs = []NodeJobInfo{}
		for _, nodeJob := range v.NodeJobs {
			if isContain(sJob.ReferenceName, nodeJob.JobName) {
				nodeJobs = append(nodeJobs, nodeJob)
			}
		}
		if len(nodeJobs) > 0 {
			jobLog[ip] = TorShare{
				IsHealthy:   v.IsHealthy,
				IsSharedTor: v.IsSharedTor,
				NodeJobs:    nodeJobs,
			}
		}
	}
	dataByte, err := json.Marshal(jobLog)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("failed to convert jobLog to dataByte %v", err)
		return
	}
	sHandle.ServerListRecordFlag[sJob.Name] = struct{}{}
	klog.V(util.LogWarningLev).Infof("record job %s , global tors info  %s", sJob.ReferenceName, string(dataByte))
}

func (sJob *SchedulerJob) updateResetConfigMap(sHandle *ScheduleHandler) {
	if sJob == nil || sHandle == nil {
		return
	}
	if k, ok := sJob.Label[util.SinglePodTag]; !ok || k != util.EnableFunc {
		return
	}
	if _, found := sHandle.ResetCMSetFlag[sJob.Name]; found {
		return
	}
	klog.V(util.LogWarningLev).Infof("job <%v> scheduling as pod scheduling is %v", sJob.Name,
		sHandle.PodScheduleFlag[sJob.Name])
	if k, ok := sJob.Label[util.ProcessRecoverEnable]; ok && k == util.EnableFunc {
		return
	}
	cm, err := k8s.GetConfigMapWithRetry(sHandle.FrameAttr.KubeClient, sJob.NameSpace,
		ResetInfoCMNamePrefix+sJob.ReferenceName)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("get reset cm err by:%s", err)
		return
	}
	cmData, ok := cm.Data[ResetInfoCMDataKey]
	if !ok {
		klog.V(util.LogWarningLev).Infof("get reset cm err by %s is not exist", ResetInfoCMDataKey)
		return
	}
	resetCm := TaskResetInfo{}
	err = json.Unmarshal([]byte(cmData), &resetCm)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("get reset cm unmarshal err:%s", err)
		return
	}
	if upErr := updateResetCm(sJob, sHandle.FrameAttr.KubeClient, resetCm,
		sHandle.PodScheduleFlag[sJob.Name]); upErr != nil {
		klog.V(util.LogWarningLev).Infof("update cm err:%s", upErr)
		return
	}
	sHandle.ResetCMSetFlag[sJob.Name] = struct{}{}
}

func updateResetCm(sJob *SchedulerJob, k8sClient kubernetes.Interface, resetCm TaskResetInfo, isSinglePod bool) error {
	resetCm.RankList = []*TaskDevInfo{}
	resetCm.UpdateTime = time.Now().Unix()
	resetCm.RetryTime++
	if !isSinglePod {
		resetCm.RetryTime = 0
	}
	checkCode := util.MakeDataHash(resetCm)
	str, err := json.Marshal(resetCm)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("get reset cm marshal err:%s", err)
		return err
	}
	upCm := &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ResetInfoCMNamePrefix + sJob.ReferenceName,
			Namespace: sJob.NameSpace,
			Labels:    map[string]string{"reset": "true"},
		},
		Data: map[string]string{
			util.CmCheckCode:   checkCode,
			ResetInfoCMDataKey: string(str),
			ResetInfoTypeKey:   PodRescheduleRestartType,
		},
	}
	_, err = k8sClient.CoreV1().ConfigMaps(sJob.NameSpace).
		Update(context.TODO(), upCm, metav1.UpdateOptions{})
	if err != nil {
		klog.V(util.LogWarningLev).Infof("set update reset cm err:%s", err)
		return err
	}
	klog.V(util.LogDebugLev).Infof("set update reset cm<%s/%s> success, data: %v", upCm.Namespace, upCm.Name,
		upCm.Data)
	return nil
}

// setJobType get job type, used in vJob temporary.
func (sJob *SchedulerJob) initVTasks(vcJob *api.JobInfo) {
	for tID, t := range vcJob.Tasks {
		tmpTask, ok := sJob.SchedulerJobAttr.NPUJob.Tasks[tID]
		if !ok {
			klog.V(util.LogDebugLev).Infof("%s not in frame tasks.", tID)
			continue
		}
		if initErr := tmpTask.InitVTask(t); initErr != nil {
			klog.V(util.LogErrorLev).Infof("Init vTask %s %s.", tID, initErr)
			continue
		}
		sJob.SchedulerJobAttr.NPUJob.Tasks[tID] = tmpTask
	}
}

func (sJob *SchedulerJob) initByJobInfo(vcJob *api.JobInfo) error {
	name, num, err := GetVCJobReqNPUTypeFromJobInfo(vcJob)
	if err != nil {
		return err
	}
	sJob.initCommonJob(vcJob)

	k, ok := sJob.Annotation[util.MinAvailableKey]
	if sJob.Owner.Kind == ReplicaSetType && !ok {
		num *= int(*sJob.Owner.Replicas)
		sJob.MinAvailable = *sJob.Owner.Replicas
	}
	if ok && vcJob.MinAvailable == util.NPUIndex1 {
		taskMinAvailable, err := strconv.Atoi(k)
		if err != nil {
			klog.V(util.LogDebugLev).Infof("get job %s minAvailable err:%s", vcJob.Name, err)
			taskMinAvailable = util.NPUIndex1
		}
		num *= taskMinAvailable
		sJob.MinAvailable = int32(taskMinAvailable)
	}

	sJob.initNPUJob(vcJob, name, num)
	return nil
}

func (sJob *SchedulerJob) initNPUJob(vcJob *api.JobInfo, npuName string, npuNum int) {
	sJob.SchedulerJobAttr.NPUJob = &util.NPUJob{ReqNPUName: npuName, ReqNPUNum: npuNum, Tasks: InitJobNPUTasks(vcJob)}
	sJob.setJobSubHealthyStrategy()
	sJob.setSpBlock()
	sJob.setTpBlock()
	sJob.setNPUTaskNumInJob()
	sJob.setSchedulingTaskNum(vcJob)
	sJob.setMultiLevelTaskSchedulingConfig(vcJob)
	sJob.setParameterPlaneUnhealthyTolerance()
	sJob.setSilentUnhealthyTolerance()
	sJob.setPodErrorTolerance()
	sJob.setSubHealthyTolerance()
	sJob.setScheduleMode()
	sJob.initVTasks(vcJob)
}

// setScheduleMode resolves the job's NPU topology schedule mode from the
// huawei.com/schedule.mode annotation and populates NPUJob.ScheduleMode.
func (sJob *SchedulerJob) setScheduleMode() {
	mode, exist := sJob.Annotation[util.ScheduleModeAnnoKey]
	if !exist {
		sJob.ScheduleMode = util.SoftScheduleMode
	} else {
		sJob.ScheduleMode = util.ParseScheduleMode(mode)
	}
}

// setParameterPlaneUnhealthyTolerance reads the huawei.com/parameterplane.unhealthy-tolerance annotation
// and populates NPUJob.ParameterPlaneUnhealthyTolerance.
// Effective for huawei.com/Ascend910 and huawei.com/npu resource types.
func (sJob *SchedulerJob) setParameterPlaneUnhealthyTolerance() {
	if sJob == nil || sJob.NPUJob == nil {
		return
	}
	if sJob.NPUJob.ReqNPUName != util.NPU910CardName && sJob.NPUJob.ReqNPUName != util.NPUCardName {
		return
	}
	val, ok := sJob.Annotation[util.ParameterPlaneUnhealthyToleranceAnnoKey]
	if ok && val == util.ParameterPlaneUnhealthyToleranceIgnoreValue || sJob.NPUTaskNum <= 1 {
		sJob.NPUJob.ParameterPlaneUnhealthyTolerance = true
	}
}

// setSilentUnhealthyTolerance reads the huawei.com/silent.unhealthy-tolerance.after-time
// annotation and populates NPUJob.ToleranceConfig.SilentUnhealthyToleranceAfterTime, defaulting to 600.
func (sJob *SchedulerJob) setSilentUnhealthyTolerance() {
	if sJob == nil || sJob.NPUJob == nil {
		return
	}
	sJob.NPUJob.ToleranceConfig.SilentUnhealthyToleranceAfterTime = util.DefaultSilentUnhealthyToleranceAfterTime
	val, ok := sJob.Annotation[util.SilentUnhealthyToleranceAnnoKey]
	if !ok {
		return
	}
	tolerance, err := strconv.ParseInt(val, base10, bitSize64)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("job %s invalid %s=%s, use default %d",
			sJob.Name, util.SilentUnhealthyToleranceAnnoKey, val, util.DefaultSilentUnhealthyToleranceAfterTime)
		return
	}
	sJob.NPUJob.ToleranceConfig.SilentUnhealthyToleranceAfterTime = clampSilentUnhealthyTolerance(tolerance)
}

// clampSilentUnhealthyTolerance clamps a silent-fault tolerance after-time into
// [ToleranceForbidden, MaxSilentUnhealthyToleranceAfterTime]. Values below -1
// are treated as -1 (withheld forever), values above the max are capped at the
// max; 0 and -1 keep their existing semantics.
func clampSilentUnhealthyTolerance(tolerance int64) int64 {
	if tolerance < util.ToleranceForbidden {
		return util.ToleranceForbidden
	}
	if tolerance > util.MaxSilentUnhealthyToleranceAfterTime {
		return util.MaxSilentUnhealthyToleranceAfterTime
	}
	return tolerance
}

// setPodErrorTolerance reads the huawei.com/pod.error-tolerance.after-time
// annotation and populates NPUJob.ToleranceConfig.PodErrorToleranceAfterTime, defaulting to 30.
func (sJob *SchedulerJob) setPodErrorTolerance() {
	if sJob == nil || sJob.NPUJob == nil {
		return
	}
	sJob.NPUJob.ToleranceConfig.PodErrorToleranceAfterTime = util.DefaultPodErrorToleranceAfterTime
	val, ok := sJob.Annotation[util.PodErrorToleranceAnnoKey]
	if !ok {
		return
	}
	tolerance, err := strconv.ParseInt(val, base10, bitSize64)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("job %s invalid %s=%s, use default %d",
			sJob.Name, util.PodErrorToleranceAnnoKey, val, util.DefaultPodErrorToleranceAfterTime)
		return
	}
	sJob.NPUJob.ToleranceConfig.PodErrorToleranceAfterTime = clampPodErrorTolerance(tolerance)
}

// clampPodErrorTolerance clamps a pod-error tolerance after-time into
// [0, MaxPodErrorToleranceAfterTime]. -1 (ToleranceForbidden) and any negative
// value are not allowed for pod-error: it is a temporary backoff, not a
// permanent forbid.
func clampPodErrorTolerance(tolerance int64) int64 {
	if tolerance < 0 {
		return 0
	}
	if tolerance > util.MaxPodErrorToleranceAfterTime {
		return util.MaxPodErrorToleranceAfterTime
	}
	return tolerance
}

// setSubHealthyTolerance reads the huawei.com/subhealthy.tolerance.after-time
// annotation and populates NPUJob.ToleranceConfig.SubHealthyToleranceAfterTime,
// defaulting to 10: sub-healthy cards and switches are withheld for the first
// 10 pending seconds, then released.
func (sJob *SchedulerJob) setSubHealthyTolerance() {
	if sJob == nil || sJob.NPUJob == nil {
		return
	}
	sJob.NPUJob.ToleranceConfig.SubHealthyToleranceAfterTime = util.DefaultSubHealthyToleranceAfterTime
	val, ok := sJob.Annotation[util.SubHealthyToleranceAnnoKey]
	if !ok {
		return
	}

	tolerance, err := strconv.ParseInt(val, base10, bitSize64)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("job %s invalid %s=%s, use default %d",
			sJob.Name, util.SubHealthyToleranceAnnoKey, val, util.DefaultSubHealthyToleranceAfterTime)
		return
	}
	sJob.NPUJob.ToleranceConfig.SubHealthyToleranceAfterTime = clampSubHealthyTolerance(sJob.Name, tolerance)
}

// clampSubHealthyTolerance clamps a sub-healthy tolerance after-time into
// [0, MaxSubHealthyToleranceAfterTime]. Negative values (including -1) are
// clamped to the lower bound 0; values above the max are capped at the max.
func clampSubHealthyTolerance(jobID api.JobID, tolerance int64) int64 {
	if tolerance < 0 {
		klog.V(util.LogErrorLev).Infof("job %s invalid %s=%v, less than %d, use %d",
			jobID, util.SubHealthyToleranceAnnoKey, tolerance, 0, 0)
		return 0
	}
	if tolerance > util.MaxSubHealthyToleranceAfterTime {
		klog.V(util.LogErrorLev).Infof("job %s invalid %s=%v, greater than %d, use %d",
			jobID, util.SubHealthyToleranceAnnoKey, tolerance, util.MaxSubHealthyToleranceAfterTime, util.MaxSubHealthyToleranceAfterTime)
		return util.MaxSubHealthyToleranceAfterTime
	}
	return tolerance
}

// setNPUTaskNumInJob set the NPU task number in one job. for some task has no NPU.
func (sJob *SchedulerJob) setNPUTaskNumInJob() {
	taskNum := 0
	for _, task := range sJob.Tasks {
		if task.IsNPUTask() {
			taskNum++
		}
	}
	sJob.NPUTaskNum = taskNum
}

func (sJob *SchedulerJob) initCommonJob(vcJob *api.JobInfo) {
	sJob.SchedulerJobAttr.ComJob = util.ComJob{
		Name: vcJob.UID, NameSpace: vcJob.Namespace,
		ReferenceName: util.ReferenceNameOfJob(vcJob),
		Selector:      getJobSelectorFromVcJob(vcJob),
		Label:         getJobLabelFromVcJob(vcJob),
		Status:        string(vcJob.PodGroup.Status.Phase),
		Annotation:    getJobAnnotationFromJobInfo(vcJob),
		MinAvailable:  vcJob.MinAvailable,
	}
}

func (sJob *SchedulerJob) setJobSubHealthyStrategy() {
	subHealthyStrategy, exist := sJob.Label[util.SubHealthyStrategyLabel]
	if !exist || !util.IsStrategyInSubHealthyStrategs(subHealthyStrategy) {
		subHealthyStrategy = util.SubHealthyIgnore
		klog.V(util.LogDebugLev).Infof("job=%s get label error, use default strategy=%s",
			sJob.Name, subHealthyStrategy)
	}
	sJob.SubHealthyStrategy = subHealthyStrategy
}

func (sJob *SchedulerJob) setSpBlock() {
	spBlockStr, ok := sJob.Annotation[util.SuperPodAnnoKey]
	if !ok {
		klog.V(util.LogDebugLev).Infof("cannot find parameter (%s), using default value %d of sp-block ",
			util.SuperPodAnnoKey, sJob.ReqNPUNum)
		sJob.SpBlockNPUNum = sJob.ReqNPUNum
		return
	}
	spBlock, err := strconv.Atoi(spBlockStr)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("get job %s spBlock %s failed %v", sJob.Name, spBlockStr, err)
		return
	}
	sJob.SpBlockNPUNum = spBlock
}

func (sJob *SchedulerJob) setSchedulingTaskNum(vcJob *api.JobInfo) {
	if sJob.MinAvailable != int32(len(vcJob.Tasks)) {
		sJob.SchedulingTaskNum = defaultSchedulingTaskNum
		return
	}
	sJob.SchedulingTaskNum = sJob.GetSchedulingTaskNum()
}

// roundTaskCount is the task count of one scheduling round of a job, the
// terminating tasks and the non-npu tasks stay out of the scope.
type roundTaskCount struct {
	// scoped is the number of in-scope npu tasks, the denominator of the round decisions
	scoped int
	// pending is the number of in-scope tasks still waiting for a node
	pending int
	// scheduled is the number of in-scope tasks placed (see isPlacedTask)
	scheduled int
	// evicting is the number of terminating tasks which were placed: an eviction
	// is running over the round, the scope it leaves behind is not all waiting
	evicting int
}

// countRoundTasks counts the current round of the job, the caller freezes the
// count in the round info.
func countRoundTasks(vcJob *api.JobInfo) roundTaskCount {
	count := roundTaskCount{}
	for _, task := range vcJob.Tasks {
		if !util.IsNPUTask(task) {
			continue
		}
		if isTerminatingTask(task) {
			if task.NodeName != "" {
				count.evicting++
			}
			continue
		}
		count.scoped++
		if task.NodeName == "" {
			count.pending++
		}
		if isPlacedTask(task) {
			count.scheduled++
		}
	}
	return count
}

// isTerminatingTask reports whether the pod of the task is being deleted.
func isTerminatingTask(task *api.TaskInfo) bool {
	return task != nil && task.Pod != nil && task.Pod.DeletionTimestamp != nil
}

// isPlacedTask reports whether the task completed scheduling: bound, running
// or succeeded.
func isPlacedTask(task *api.TaskInfo) bool {
	return task.Status == api.Bound || task.Status == api.Running || task.Status == api.Succeeded
}

// readDowngradeSeed reads the downgrade seed of a job from the pod markers of its
// placed pods, the durable copy of the in-memory state. The config is handed over
// as written, the newest effect time wins and the smaller config string breaks the
// tie, so the pick does not depend on the traversal order of the task map.
func readDowngradeSeed(vcJob *api.JobInfo) (string, int64) {
	config, effectTime := "", int64(0)
	for _, task := range vcJob.Tasks {
		if !util.IsNPUTask(task) || isTerminatingTask(task) || !isPlacedTask(task) {
			continue
		}
		if task.Pod == nil {
			continue
		}
		rawTime, hasTime := task.Pod.Annotations[util.SchedulerDowngradedAnnoKey]
		markerConfig, hasConfig := task.Pod.Annotations[util.SchedulerDowngradedLevelAnnoKey]
		if !hasTime || !hasConfig || markerConfig == "" {
			continue
		}
		markerTime, err := strconv.ParseInt(rawTime, util.Base10, util.BitSize64)
		if err != nil || markerTime <= 0 {
			continue
		}
		if markerTime < effectTime || (markerTime == effectTime && markerConfig > config) {
			continue
		}
		config, effectTime = markerConfig, markerTime
	}
	return config, effectTime
}

func (sJob *SchedulerJob) setMultiLevelTaskSchedulingConfig(jobInfo *api.JobInfo) {
	affinityBlocks, err := GetAffinityBlocks(sJob.Annotation)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("get job %s affinity-config failed: %v", jobInfo.UID, err)
		return
	}
	sJob.AffinityBlocks = affinityBlocks
}

// GetAffinityBlocks get affinity blocks from annotation map
func GetAffinityBlocks(annotation map[string]string) (map[string]int, error) {
	if annotation == nil {
		return nil, nil
	}
	policy, ok := annotation[util.SchedulePolicyAnnoKey]
	if !ok || policy != util.MultiLevel {
		return nil, nil
	}
	affinityConfigStr, ok := annotation[util.AffinityConfig]
	if !ok {
		return nil, errors.New("job is not multilevel job")
	}
	splits := strings.Split(affinityConfigStr, ",")
	affinityBlocks := make(map[string]int, len(splits))
	const kvPairNum = 2
	for _, split := range splits {
		configPair := strings.Split(split, "=")
		if len(configPair) != kvPairNum {
			return nil, errors.New("config pair is not correct")
		}
		num, err := strconv.Atoi(configPair[1])
		if err != nil {
			return nil, errors.New("value of pair is not integer")
		}
		affinityBlocks[configPair[0]] = num
	}
	return affinityBlocks, nil
}

// UpdateJobPendingMessage update job pending message
func (sJob *SchedulerJob) UpdateJobPendingMessage(message, nodeName string) {
	sJob.Lock()
	defer sJob.Unlock()
	if _, ok := sJob.Reason[message]; !ok {
		sJob.Reason[message] = make(sets.String)
	}
	sJob.Reason[message].Insert(nodeName)
}

// isNPUJob check SchedulerJob is npu job
func (sJob SchedulerJob) isNPUJob() bool {
	return sJob.policyHandler != nil
}

// validJobFn valid job.
func (sJob SchedulerJob) validJobFn() *api.ValidateResult {
	if int32(len(sJob.Tasks)) < sJob.MinAvailable {
		return &api.ValidateResult{
			Message: fmt.Sprintf("job %s task num %d "+
				"less than replicas %d", sJob.Name, len(sJob.Tasks), sJob.MinAvailable),
			Reason: util.NotEnoughPodReason,
			Pass:   false,
		}
	}
	if k, ok := sJob.Annotation[util.MinAvailableKey]; ok {
		_, err := strconv.Atoi(k)
		if err != nil {
			return &api.ValidateResult{
				Message: fmt.Sprintf("job %s task minAvailable %v is invalid", sJob.Name, k),
				Reason:  util.InvalidArgumentReason,
				Pass:    false,
			}
		}
	}
	if sJob.policyHandler == nil {
		if sJob.NPUJob != nil && sJob.NPUJob.IsNPUJob() {
			klog.V(util.LogErrorLev).Infof("%s validNPUJob fail by "+
				"job<%s> policyHandler is nil.", PluginName, sJob.Name)
			err := fmt.Errorf("%s validNPUJob fail by "+
				"job<%s> policyHandler is nil", PluginName, sJob.ComJob.Name)
			return &api.ValidateResult{
				Pass:    false,
				Reason:  util.NotSupportPolicyReason,
				Message: err.Error(),
			}
		}
		return nil
	}

	if util.IsStaticVnpuResource(v1.ResourceName(sJob.ReqNPUName)) {
		klog.V(util.LogInfoLev).Infof("%s valid ok, virtual device %s.", sJob.Name, sJob.ReqNPUName)
		return nil
	}

	if result := sJob.policyHandler.ValidNPUJob(); result != nil {
		klog.V(util.LogErrorLev).Infof("%s validNPUJob failed:%s.", PluginName, result.Message)
		return result
	}
	klog.V(util.LogInfoLev).Infof("%s valid ok.", sJob.Name)
	sJob.downgradeConstraintAfterValid()
	return nil
}

// downgradeConstraintAfterValid settles the constraint downgrade right after the
// validation passes, so every stage of the session (predicate, scoring,
// binding) sees one constraint instead of a mid-scoring constraint change. The
// validation runs once per scheduling action, the policy entry derives the level
// from the session-start snapshot, so the repeated invocations settle one constraint.
func (sJob SchedulerJob) downgradeConstraintAfterValid() {
	// a non positive session window means the downgrade is off for the job
	if downgrade.SessionWindow(sJob.Name) <= 0 {
		return
	}
	if downgradeHook, ok := sJob.policyHandler.(DowngradeConstraintHook); ok {
		downgradeHook.DowngradeConstraint(sJob.Name)
	}
}

// rejectWholeCardOnSoftShareNode rejects a whole-card task when the node enables
// chip soft-share (VCANN-RT): after soft-split, the physical card is virtualized
// into soft-share slices and can only serve soft-share (chip1softsharedev) tasks.
//
// A soft-share task is identified by BOTH the soft-share policy label
// (huawei.com/scheduler.softShareDev.policy) and the schedule policy annotation
// set to chip1-softShareDev. A whole-card task has neither, so it must be
// rejected on a soft-share node.
func (sJob SchedulerJob) rejectWholeCardOnSoftShareNode(task *api.TaskInfo, node NPUNode) error {
	if node.Label[util.SchedulerSoftShareDevEnableNodeLabel] != "true" {
		return nil
	}
	_, hasSoftSharePolicyLabel := sJob.Label[util.SchedulerSoftShareDevPolicyKey]
	if hasSoftSharePolicyLabel && sJob.Annotation[util.SchedulePolicyAnnoKey] == util.Chip1ShareShareDev {
		return nil
	}
	return fmt.Errorf("node %s enables chip soft share dev, whole-card task %s is not allowed",
		node.Name, task.Name)
}

// rejectSuperPodNodeWithBackoffCards rejects a whole-node (super-pod) job's
// candidate node at predicate time when the node still holds a card that is
// withheld for the job. A super-pod occupies the entire node, so a single
// sub-healthy, silent-fault or pod-error card inside its tolerance window
// invalidates the whole node; the chip-affinity handlers already withhold such
// cards per-card for non-super-pod jobs, but super-pod jobs must be rejected
// up front.
func (sJob SchedulerJob) rejectSuperPodNodeWithBackoffCards(node NPUNode) error {
	if !sJob.IsSuperPodJob() || sJob.NPUJob == nil {
		return nil
	}
	root := node.ChipTopo
	if root == nil {
		return nil
	}
	elapsed, ok := cache.SessionElapsed(sJob.Name)
	if !ok {
		klog.V(util.LogWarningLev).Infof("SchedulerJob cannot get job %s elapsed time", sJob.Name)
		return nil
	}
	if !util.TimeGateAllows(sJob.ToleranceConfig.SilentUnhealthyToleranceAfterTime, elapsed) &&
		len(root.SilentFaultChips()) > 0 {
		klog.V(util.LogDebugLev).Infof("super-pod job %s rejects node %s: silent-fault cards within tolerance",
			sJob.Name, node.Name)
		return fmt.Errorf("%s node<%s> has silent-fault card within tolerance for super-pod job",
			util.NPUResourceUnavailableError, node.Name)
	}
	if !util.TimeGateAllows(sJob.ToleranceConfig.SubHealthyToleranceAfterTime, elapsed) &&
		len(root.SubHealthChips(node.Name)) > 0 {
		klog.V(util.LogDebugLev).Infof("super-pod job %s rejects node %s: sub-healthy cards within tolerance",
			sJob.Name, node.Name)
		return fmt.Errorf("%s node<%s> has sub-healthy card within tolerance for super-pod job",
			util.NPUResourceUnavailableError, node.Name)
	}
	now := time.Now().Unix()
	for _, faultTime := range cache.PodErrorCards(node.Name) {
		if !util.TimeGateAllows(sJob.ToleranceConfig.PodErrorToleranceAfterTime, now-faultTime) {
			klog.V(util.LogDebugLev).Infof("super-pod job %s rejects node %s: pod-error cards within tolerance",
				sJob.Name, node.Name)
			return fmt.Errorf("%s node<%s> has pod-error card within tolerance for super-pod job",
				util.NPUResourceUnavailableError, node.Name)
		}
	}
	return nil
}

// PreCheckNodePredicate PreCheck Predicate nodes.
func (sJob SchedulerJob) preCheckNodePredicate(taskInfo *api.TaskInfo, vcNode NPUNode) error {
	if err := vcNode.checkNPUResourceStable(sJob); err != nil {
		return err
	}
	if err := sJob.checkNodeNum(taskInfo, vcNode); err != nil {
		return err
	}
	return nil
}

func (sJob SchedulerJob) isPodScheduling() bool {
	return sJob.SchedulingTaskNum != defaultSchedulingTaskNum && sJob.SchedulingTaskNum != 0
}

func (sJob SchedulerJob) preCheckForTorHasAcrossJob(isNSLBv2 bool, jobName api.JobID) bool {
	if sJob.Name == jobName {
		return false
	}
	if sJob.Status != util.PodGroupRunning {
		return false
	}
	if !sJob.IsLargeModelJob() && isNSLBv2 {
		return false
	}
	return true
}

func updatePodsPendingReason(job *api.JobInfo, tID api.TaskID, reason string) {
	if tID != "" {
		if t, ok := job.Tasks[tID]; ok {
			updatePodPendingReason(t, reason)
			return
		}
		return
	}

	for _, task := range job.Tasks {
		updatePodPendingReason(task, reason)
	}
}

// SetJobPendingReason set the pod and podGroup pending reason.
func (sHandle *ScheduleHandler) SetJobPendingReason(vcJob *api.JobInfo, reason interface{}) error {
	if sHandle == nil || vcJob == nil {
		klog.V(util.LogErrorLev).Infof("SetJobPendingReason not init jobs.")
		return errors.New(util.ArgumentError)
	}
	var reasonTmp string

	switch value := reason.(type) {
	case string:
		// job failed
		vcJob.JobFitErrors = value
		reasonTmp = value
		// for write pending reason into pod
		updatePodsPendingReason(vcJob, "", reasonTmp)
	case map[api.TaskID]*api.FitErrors:
		vcJob.NodesFitErrors = value
		for tID, nodeErrors := range value {
			// for write pending reason into pod
			updatePodsPendingReason(vcJob, tID, nodeErrors.Error())
			reasonTmp += nodeErrors.Error()
		}
		if sJob, ok := sHandle.Jobs[vcJob.UID]; ok {
			sHandle.recordJobPendingMessage(&sJob)
		}
	default:
		return fmt.Errorf("assert reason(%T) failed", reason)
	}
	// for write pending reason into vcjob
	sHandle.updatePodGroupPendingReason(vcJob, reasonTmp)
	return nil
}

// updatePodGroupPendingReason update pg
func (sHandle *ScheduleHandler) updatePodGroupPendingReason(job *api.JobInfo, reason string) {
	job.JobFitErrors = reason

	if len(job.PodGroup.Status.Conditions) == 0 {
		return
	}

	jc := job.PodGroup.Status.Conditions[0].DeepCopy()
	jc.Type = util.PodGroupUnschedulableType
	jc.Status = v1.ConditionTrue
	jc.LastTransitionTime = metav1.Now()
	jc.TransitionID = string(sHandle.FrameAttr.UID)
	jc.Reason = reason
	jc.Message = reason

	for k, value := range job.PodGroup.Status.Conditions {
		if strings.Contains(value.Message, reason) {
			job.PodGroup.Status.Conditions[k].LastTransitionTime = jc.LastTransitionTime
			job.PodGroup.Status.Conditions[k].TransitionID = jc.TransitionID
			return
		}
	}

	job.PodGroup.Status.Conditions = append(job.PodGroup.Status.Conditions, *jc)
}

// recordJobPendingMessage record the job pending message to log
func (sHandle *ScheduleHandler) recordJobPendingMessage(vcJob *SchedulerJob) {
	vcJob.Lock()
	defer vcJob.Unlock()
	if util.MakeDataHash(sHandle.PendingMessage[vcJob.Name]) == util.MakeDataHash(vcJob.Reason) {
		return
	}
	for reason, nodes := range vcJob.Reason {
		nodeNames := ""
		for nodeName := range nodes {
			nodeNames += nodeName + " "
		}
		klog.V(util.LogWarningLev).Infof("job %s schedule failed by:%s node list is %s",
			vcJob.Name, reason, nodeNames)
	}
	sHandle.PendingMessage[vcJob.Name] = vcJob.Reason
}

// JobValid the job valid, used by volcano frame.
func (sHandle *ScheduleHandler) JobValid(obj interface{}) *api.ValidateResult {
	klog.V(util.LogDebugLev).Infof("enter job valid")
	defer klog.V(util.LogDebugLev).Infof("leave job valid")

	if sHandle == nil {
		return &api.ValidateResult{Pass: false, Reason: objectNilError,
			Message: fmt.Sprintf("validJobFn [%#v] failed:%s", obj, objectNilError)}
	}
	job, ok := obj.(*api.JobInfo)
	if !ok {
		reason := "job convert failed"
		klog.V(util.LogErrorLev).Infof("%s :%#v.", reason, obj)
		return &api.ValidateResult{Pass: false, Reason: reason,
			Message: fmt.Sprintf("validJobFn [%#v] failed:%s", obj, reason)}
	}
	// DRA jobs are allocated by the DRA driver. Bypass all Ascend validation,
	// including the first-session, PodGroup and virtual-device checks.
	if util.IsDRAJob(job) {
		klog.V(util.LogInfoLev).Infof("%s job <%s> is DRA job, bypass job valid.", PluginName, job.Name)
		return nil
	}
	if *sHandle.FrameAttr.IsFirstSession {
		return &api.ValidateResult{Pass: false, Reason: objectNilError,
			Message: fmt.Sprintf("validJobFn [%#v] failed:%s", obj, objectNilError)}
	}
	var result *api.ValidateResult
	defer func() {
		if result != nil && !result.Pass {
			sHandle.ValidResult[job.UID] = result
		}
	}()

	if !isJobInitial(job) {
		klog.V(util.LogWarningLev).Infof("%s job(%s) not ready:%s.", PluginName, job.Name,
			job.PodGroup.Status.Phase)
		result = &api.ValidateResult{Pass: false, Reason: util.NotEnoughPodReason,
			Message: fmt.Sprintf("the pods of job is not enough, req: %d, actual: %d", job.MinAvailable,
				job.ValidTaskNum())}
		return result
	}
	if result = validVirtualDevJob(job); result != nil {
		return result
	}
	vcJob, ok := sHandle.Jobs[job.UID]
	if !ok {
		klog.V(util.LogDebugLev).Infof("%s %s not support or init", PluginName, job.Name)
		return nil
	}

	result = vcJob.validJobFn()
	return result
}

// downgradeWindow returns the effective downgrade window seconds of the job:
// the job level annotation wins over the global configuration, -1 (off) and
// in-range values pass through, an out-of-range value settles on the boundary
// and an unparsable one falls back to the default.
func (sJob SchedulerJob) downgradeWindow(globalWindow int) int {
	raw, ok := sJob.Annotation[util.SchedulerDowngradeTimeoutAnnoKey]
	if !ok {
		return globalWindow
	}
	window, err := strconv.ParseInt(raw, util.Base10, util.BitSize64)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("job <%s> downgrade timeout is unparsable [%s],"+
			" set default: %ds", sJob.Name, util.SafePrint(raw), DefaultSchedulerDowngradeTimeout)
		return DefaultSchedulerDowngradeTimeout
	}
	if window == int64(SchedulerDowngradeDisabled) {
		return SchedulerDowngradeDisabled
	}
	return clampSchedulerDowngradeTimeout(window)
}

// SetJobPendReasonByNodesCase In nodes select case, set node failed and add failed reason.
func (sHandle ScheduleHandler) SetJobPendReasonByNodesCase(job *api.JobInfo) {
	if int32(len(job.Tasks)-len(job.NodesFitErrors)) >= job.MinAvailable {
		klog.V(util.LogDebugLev).Infof("%s not block by nodes(tasks:%d -> jobMin:%d -> nodeErrs:%d).", job.Name,
			len(job.Tasks), job.MinAvailable, len(job.NodesFitErrors))
		return
	}
	if setErr := sHandle.SetJobPendingReason(job, job.NodesFitErrors); setErr != nil {
		klog.V(util.LogErrorLev).Infof("%s setJobFailed err:%s.", PluginName, setErr)
	}
}

// checkNodeNum Check whether the number of cards on the node meets the task requirements.
func (sJob *SchedulerJob) checkNodeNum(taskInfo *api.TaskInfo, vcNode NPUNode) error {
	if sJob == nil || taskInfo == nil {
		return errors.New(objectNilError)
	}
	vcTask, ok := sJob.NPUJob.Tasks[taskInfo.UID]
	if !ok {
		klog.V(util.LogDebugLev).Infof("checkNodeNum %+v.", sJob.SchedulerJobAttr.NPUJob)
		return fmt.Errorf("no %s in SchedulerJob", taskInfo.UID)
	}
	nodeNPUNum, ok := vcNode.Idle[v1.ResourceName(vcTask.ReqNPUName)]
	if !ok {
		return fmt.Errorf("not have %s", vcTask.ReqNPUName)
	}
	if int(nodeNPUNum/util.NPUHexKilo) < vcTask.ReqNPUNum {
		return fmt.Errorf("%s %s, task requires %d NPU cards but node idle is %d",
			util.NPUResourceShortageError, vcTask.ReqNPUName, vcTask.ReqNPUNum, int(nodeNPUNum/util.NPUHexKilo))
	}
	return nil
}

// isJobSupportByPlugin judge job whether has it's plugin.
func (sJob SchedulerJob) isJobSupportByPlugin() bool {
	if sJob.ReqNPUNum <= 0 {
		return true
	}
	name := sJob.GetPluginNameByReq()
	if name == "" {
		return false
	}
	return true
}

// GetJobInfoAllocatedTaskNum get job allocated task num
func GetJobInfoAllocatedTaskNum(jobInfo *api.JobInfo) int32 {
	allocated := int32(0)
	if jobInfo == nil {
		return allocated
	}
	for _, task := range jobInfo.Tasks {
		if task.NodeName != "" {
			allocated++
		}
	}
	return allocated
}

func validVirtualDevJob(job *api.JobInfo) *api.ValidateResult {
	for _, task := range job.Tasks {
		npuName, rNpuNum := util.GetNPURequestFromTask(task)
		if util.IsStaticVnpuResource(v1.ResourceName(npuName)) && (rNpuNum > util.NPUIndex1) {
			err := fmt.Errorf("job %s task num is <%v>, request vnpu num <%v> more than 1 virtual device"+
				", keep job pending ", job.Name, len(job.Tasks), rNpuNum)
			klog.V(util.LogDebugLev).Info(err.Error())
			return &api.ValidateResult{Pass: false, Reason: util.InvalidResourceRequestReason, Message: err.Error()}
		}
	}
	return nil
}
