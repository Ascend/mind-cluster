/*
Copyright 2020-2025 Huawei Technologies Co., Ltd.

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
Package plugin is using for HuaWei Ascend pin affinity schedule.
*/
package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v2"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/api/core/v1"
	k8serror "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/klog/v2"
	"volcano.sh/apis/pkg/apis/scheduling"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/conf"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/cache"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/downgrade"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/version"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/config"
)

// InitNPUSession init npu plugin and nodes.
func (sHandle *ScheduleHandler) InitNPUSession(ssn *framework.Session) error {
	if sHandle == nil || ssn == nil {
		klog.V(util.LogDebugLev).Infof("InitNPUSession failed: %s.", util.ArgumentError)
		return errors.New(util.ArgumentError)
	}
	klog.V(util.LogDebugLev).Infof("enter %s InitNPUSession.", PluginName)
	defer klog.V(util.LogDebugLev).Infof("leave %s InitNPUSession.", PluginName)
	sHandle.CheckResult = CheckResult{
		ValidResult:         map[api.JobID]*api.ValidateResult{},
		EnqueueError:        map[api.JobID]error{},
		BatchOrderError:     map[api.JobID]error{},
		NodePredicateErrors: &NodePredicateError{NodeError: map[api.JobID]map[string]sets.String{}},
	}
	sHandle.PredicatedNodes = make(map[api.JobID]sets.String)
	sHandle.InitVolcanoFrameFromSsn(ssn)
	sHandle.reportVersion()
	sHandle.initCmInformer()
	sHandle.InitNodesFromSsn(ssn)
	sHandle.InitJobsFromSsn(ssn)
	sHandle.initJobScheduleInfoRecorder()

	sHandle.InitTorNodeInfo(ssn)
	sHandle.initJobsPlugin()
	sHandle.initCache()
	sHandle.initAffinityCache()
	sHandle.ClusterCache.AffinityCache = sHandle.AffinityCache
	sHandle.reconcileTimingState(ssn.Jobs)
	sHandle.startFaultHandler(ssn)
	sHandle.preStartPlugin(ssn)
	return nil
}

// InitJobsFromSsn init all jobs in ssn.
func (sHandle *ScheduleHandler) InitJobsFromSsn(ssn *framework.Session) {
	if sHandle == nil || ssn == nil {
		klog.V(util.LogInfoLev).Infof("InitJobsFromSsn failed: %s.", util.ArgumentError)
		return
	}
	newJobs := make(map[api.JobID]SchedulerJob, util.MapInitNum)
	for jobID, jobInfo := range ssn.Jobs {
		// If the job is DRA job, ascend-volcano-plugin will not handle it, bypass it.
		if util.IsDRAJob(jobInfo) {
			klog.V(util.LogInfoLev).Infof("job <%s/%s> is DRA job, bypass ascend-volcano-plugin.",
				jobInfo.Namespace, jobInfo.Name)
			continue
		}
		// get ownerInfo, deployment job need
		ownerInfo, err := getOwnerInfo(jobInfo, sHandle.FrameAttr)
		if err != nil {
			klog.V(util.LogWarningLev).Infof("%s getOwnerInfo failed: %s.", jobInfo.Name, util.SafePrint(err))
			continue
		}
		sJob := SchedulerJob{
			Owner:             ownerInfo,
			SuperPods:         sHandle.Jobs[jobID].SuperPods,
			JobReadyTag:       util.PtrInit(true),
			UnscheduledReason: newUnscheduledReason(),
			A5Fields:          A5Fields{},
		}
		if err := sJob.init(jobInfo, sHandle); err != nil {
			klog.V(util.LogWarningLev).Infof("%s InitJobsFromSsn failed: %s.", jobInfo.Name, util.SafePrint(err))
			continue
		}
		// here we should sync a5 fields for use later in scheduling
		sJob.updateSchedulerForA5Fields(sHandle.Jobs[jobID].A5Fields)
		newJobs[jobID] = sJob
	}
	sHandle.Jobs = newJobs
}

// initJobScheduleInfoRecorder update job schedule info recorder.
func (sHandle *ScheduleHandler) initJobScheduleInfoRecorder() {
	tmpRecorder := NewJobScheduleInfoRecorder()
	for jobID, sJob := range sHandle.Jobs {
		// mark the job which server list has been recorded in logs
		if _, ok := sHandle.ServerListRecordFlag[jobID]; ok && sJob.Status == util.PodGroupRunning {
			tmpRecorder.ServerListRecordFlag[jobID] = struct{}{}
		}
		// mark the job which reset configmap has been set
		if _, ok := sHandle.ResetCMSetFlag[jobID]; ok && sJob.SchedulingTaskNum == 0 {
			tmpRecorder.ResetCMSetFlag[jobID] = struct{}{}
		}
		// default value is last session scheduled info that job is in job scheduling or pod scheduling
		tmpRecorder.PodScheduleFlag[jobID] = sHandle.PodScheduleFlag[jobID]
		// if job is need scheduled in this scheduling session, record job is job scheduling or pod scheduling
		// if job is no need scheduled, use last session recorder.
		if sJob.isPodScheduling() {
			tmpRecorder.PodScheduleFlag[jobID] = sJob.SchedulingTaskNum != len(sJob.Tasks)
		}
		// record job last session pending message, for onsessionclose to compare pending message is change
		tmpRecorder.PendingMessage[jobID] = sHandle.PendingMessage[jobID]
	}
	sHandle.JobScheduleInfoRecorder = tmpRecorder

}

func getOwnerInfo(jobInfo *api.JobInfo, vf VolcanoFrame) (OwnerInfo, error) {
	if jobInfo == nil {
		return OwnerInfo{}, errors.New(util.ArgumentError)
	}
	owner := getPodGroupOwnerRef(jobInfo.PodGroup.PodGroup)
	if owner.Kind != ReplicaSetType {
		return OwnerInfo{OwnerReference: owner}, nil
	}
	rs, err := getReplicaSet(vf, jobInfo.Namespace, owner.Name)
	if err != nil {
		return OwnerInfo{}, err
	}
	return OwnerInfo{OwnerReference: owner, Replicas: rs.Spec.Replicas, Annotations: rs.Annotations}, nil
}

func getReplicaSet(vf VolcanoFrame, namespace, name string) (*appsv1.ReplicaSet, error) {
	var rs *appsv1.ReplicaSet
	var ok bool
	key := namespace + "/" + name
	obj, exist, err := vf.informerFactory.Apps().V1().ReplicaSets().Informer().GetIndexer().GetByKey(key)
	if err != nil || !exist {
		klog.V(util.LogWarningLev).Infof("Get rs from indexer failed err: %s, exist: %v.", util.SafePrint(err), exist)
		rs, err = vf.KubeClient.AppsV1().ReplicaSets(namespace).Get(context.TODO(), name,
			metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
	} else {
		rs, ok = obj.(*appsv1.ReplicaSet)
		if !ok {
			return nil, errors.New("the object is not a replicaset")
		}
	}
	return rs, nil
}

func getPodGroupOwnerRef(pg scheduling.PodGroup) metav1.OwnerReference {
	for _, ref := range pg.OwnerReferences {
		if *ref.Controller == true {
			return ref
		}
	}
	return metav1.OwnerReference{}
}

// getJobTemplate get template of all possible segmentation jobs
func (sHandle *ScheduleHandler) getJobTemplate() map[string]map[string]util.VResource {
	jobTemplate := map[string]map[string]util.VResource{
		util.Ascend310P: {
			VNPUTempVir01:        {Aicore: 1, Aicpu: 1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir02:        {Aicore: util.NPUIndex2, Aicpu: util.NPUIndex2, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir02C1:      {Aicore: util.NPUIndex2, Aicpu: 1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir04:        {Aicore: util.NPUIndex4, Aicpu: util.NPUIndex4, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir04C3:      {Aicore: util.NPUIndex4, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir04C3NDVPP: {Aicore: util.NPUIndex4, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledOff},
			VNPUTempVir04C4cDVPP: {Aicore: util.NPUIndex4, Aicpu: util.NPUIndex4, DVPP: AscendDVPPEnabledOn},
		},
		util.Ascend910: {
			VNPUTempVir02: {Aicore: util.NPUIndex2, Aicpu: 1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir04: {Aicore: util.NPUIndex4, Aicpu: 1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir08: {Aicore: util.NPUIndex8, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir16: {Aicore: util.NPUIndex16, Aicpu: util.NPUIndex7, DVPP: AscendDVPPEnabledNull},
		},
		ChipTypeB1: {
			VNPUTempVir06: {Aicore: util.NPUIndex6, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir03: {Aicore: util.NPUIndex3, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir12: {Aicore: util.NPUIndex12, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
		ChipTypeB2C: {
			VNPUTempVir06: {Aicore: util.NPUIndex6, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir03: {Aicore: util.NPUIndex3, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir12: {Aicore: util.NPUIndex12, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
		ChipTypeB2: {
			VNPUTempVir06: {Aicore: util.NPUIndex6, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir03: {Aicore: util.NPUIndex3, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir12: {Aicore: util.NPUIndex12, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
		ChipTypeB3: {
			VNPUTempVir05: {Aicore: util.NPUIndex5, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir10: {Aicore: util.NPUIndex10, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
		ChipTypeB4: {
			VNPUB4TempVir05:     {Aicore: util.NPUIndex5, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUB4TempVir10C3NM: {Aicore: util.NPUIndex10, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledOff},
			VNPUB4TempVir10C4M:  {Aicore: util.NPUIndex10, Aicpu: util.NPUIndex4, DVPP: AscendDVPPEnabledOn},
			VNPUB4TempVir10:     {Aicore: util.NPUIndex10, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
		ChipTypeB41: {
			VNPUTempVir05: {Aicore: util.NPUIndex5, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir10: {Aicore: util.NPUIndex10, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
		ServerTypeA3X20: {
			VNPUTempVir05: {Aicore: util.NPUIndex5, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir10: {Aicore: util.NPUIndex10, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
		ServerTypeA3X24: {
			VNPUTempVir06: {Aicore: util.NPUIndex6, Aicpu: util.NPUIndex1, DVPP: AscendDVPPEnabledNull},
			VNPUTempVir12: {Aicore: util.NPUIndex12, Aicpu: util.NPUIndex3, DVPP: AscendDVPPEnabledNull},
		},
	}
	return jobTemplate
}

// InitVolcanoFrameFromSsn init frame parameter from ssn.
func (sHandle *ScheduleHandler) InitVolcanoFrameFromSsn(ssn *framework.Session) {
	if sHandle == nil || ssn == nil {
		klog.V(util.LogErrorLev).Infof("InitVolcanoFrameFromSsn failed: %s.", util.ArgumentError)
		return
	}
	configs := getConfigurationByKey(initConfsFromSsn(ssn.Configurations))
	sHandle.FrameAttr.UID = ssn.UID
	sHandle.FrameAttr.KubeClient = ssn.KubeClient()
	sHandle.FrameAttr.informerFactory = ssn.InformerFactory()
	sHandle.FrameAttr.VJobTemplate = sHandle.getJobTemplate()
	sHandle.initDynamicParameters(configs)
	sHandle.initStaticParameters(configs)
}

// initStaticParameters
func (sHandle *ScheduleHandler) initStaticParameters(configs map[string]string) {
	sHandle.FrameAttr.OnceInit.Do(func() {
		sHandle.FrameAttr.NslbVersion = getNslbVersion(configs)
		sHandle.FrameAttr.SharedTorNum = getShardTorNum(configs)
		sHandle.FrameAttr.UseClusterD = getUseClusterDConfig(configs)
		sHandle.FrameAttr.ForceEnqueue = getForceEnqueueConfig(configs)
		sHandle.FrameAttr.SelfMaintainAvailCard = getSelfMaintainAvailCard(configs)
		klog.V(util.LogInfoLev).Info("param nslbVersion, sharedTorNum, useClusterInfoManager, forceEnqueue and self-maintain-mount-card " +
			"init success. can not change them and it will not be changed during normal operation of the volcano")
		klog.V(util.LogInfoLev).Infof("init static parameters, nslbVersion <%v>, sharedTorNum <%v>, useClusterD <%v>, "+
			"forceEnqueue <%v>, selfMaintainAvailCard <%v>", sHandle.FrameAttr.NslbVersion, sHandle.FrameAttr.SharedTorNum,
			sHandle.FrameAttr.UseClusterD, sHandle.FrameAttr.ForceEnqueue, sHandle.FrameAttr.SelfMaintainAvailCard)
	})
}

// initDynamicParameters
func (sHandle *ScheduleHandler) initDynamicParameters(configs map[string]string) {
	if sHandle == nil || configs == nil {
		klog.V(util.LogInfoLev).Infof("InitCache failed: %s.", util.ArgumentError)
		return
	}
	oldSuperPodSize := sHandle.FrameAttr.SuperPodSize
	oldReservePodSize := sHandle.FrameAttr.ReservePodSize
	oldGraceDeleteTime := sHandle.FrameAttr.GraceDeleteTime
	oldPresetVirtualDevice := sHandle.FrameAttr.PresetVirtualDevice
	oldResourceLevelsInfo := sHandle.FrameAttr.ResourceLevelsInfo
	oldPreferPreviousNode := sHandle.FrameAttr.PreferPreviousNode
	oldSchedulerDowngradeTimeout := sHandle.FrameAttr.SchedulerDowngradeTimeout

	sHandle.FrameAttr.SuperPodSize = getSizeOfSuperPod(configs)
	sHandle.FrameAttr.ReservePodSize = getReserveNodes(configs, sHandle.FrameAttr.SuperPodSize)
	sHandle.FrameAttr.GraceDeleteTime = getGraceDeleteTime(configs)
	sHandle.FrameAttr.PresetVirtualDevice = getPresetVirtualDeviceConfig(configs)
	sHandle.FrameAttr.ResourceLevelsInfo = initResourceLevels(configs)
	sHandle.FrameAttr.PreferPreviousNode = getPreferPreviousNodeConfig(configs)
	sHandle.FrameAttr.SchedulerDowngradeTimeout = getSchedulerDowngradeTimeout(configs)

	if sHandle.FrameAttr.SuperPodSize != oldSuperPodSize ||
		sHandle.FrameAttr.ReservePodSize != oldReservePodSize ||
		sHandle.FrameAttr.GraceDeleteTime != oldGraceDeleteTime ||
		sHandle.FrameAttr.PresetVirtualDevice != oldPresetVirtualDevice ||
		!reflect.DeepEqual(sHandle.FrameAttr.ResourceLevelsInfo, oldResourceLevelsInfo) ||
		sHandle.FrameAttr.PreferPreviousNode != oldPreferPreviousNode ||
		sHandle.FrameAttr.SchedulerDowngradeTimeout != oldSchedulerDowngradeTimeout {
		klog.V(util.LogInfoLev).Infof("init dynamic parameters, superPodSize <%v>, reservePodSize <%v>, "+
			"graceDeleteTime <%v>, presetVirtualDevice <%v>, resourceLevelsInfo <%v>, preferPreviousNode <%v>, "+
			"schedulerDowngradeTimeout <%v>", sHandle.FrameAttr.SuperPodSize, sHandle.FrameAttr.ReservePodSize,
			sHandle.FrameAttr.GraceDeleteTime, sHandle.FrameAttr.PresetVirtualDevice, sHandle.FrameAttr.ResourceLevelsInfo,
			sHandle.FrameAttr.PreferPreviousNode, sHandle.FrameAttr.SchedulerDowngradeTimeout)
	}
}

// initStaticParameters
func (sHandle *ScheduleHandler) reportVersion() {
	sHandle.FrameAttr.VersionOnceInit.Do(func() {
		info := version.Get()
		sHandle.reportVersionToConfigMap(info, "ascend-for-volcano")
	})
}

func (sHandle *ScheduleHandler) reportVersionToConfigMap(info version.Info, componentName string) {
	cmData := map[string]string{componentName: version.ToJSON(info)}
	newCM := &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      util.VersionName,
			Namespace: util.MindXDlNameSpace,
		},
		Data: cmData,
	}

	backoff := 1 * time.Second
	for attempt := 0; attempt < 3; attempt++ {
		_, err := k8s.CreateConfigMap(sHandle.FrameAttr.KubeClient, newCM)
		if err == nil {
			return
		}
		if !k8serror.IsAlreadyExists(err) {
			klog.V(util.LogErrorLev).Infof("create cm failed, err is %v", err)
			break
		}

		_, err = k8s.PatchCMData(sHandle.FrameAttr.KubeClient, util.VersionName, util.MindXDlNameSpace, cmData)
		if err == nil {
			return
		}
		klog.V(util.LogErrorLev).Infof("patch cm data failed, err is %v", err)
		time.Sleep(backoff)
		backoff *= 2
	}
	klog.V(util.LogErrorLev).Infof("failed to report %s version to configmap after 3 attempts", componentName)
}

func initResourceLevels(configs map[string]string) map[string][]util.ResourceTreeLevel {
	levels, err := getConfigLevels(configs)
	if err != nil {
		levels = map[string][]util.ResourceTreeLevel{}
		klog.V(util.LogInfoLev).Infof("init resource levels failed: %v, set resource-level-config to empty", err)
	}
	klog.V(util.LogInfoLev).Infof("init resourceLevels success, effected levels: %v", levels)
	return levels
}

func getConfigLevels(configurations map[string]string) (map[string][]util.ResourceTreeLevel, error) {
	confStr, ok := configurations[configResourceLevelConfig]
	if !ok {
		return nil, errors.New("resource-level-config doesn't exist")
	}

	var levelConfigs map[string]map[string]util.ResourceTreeLevel
	if err := json.Unmarshal([]byte(confStr), &levelConfigs); err != nil {
		return nil, fmt.Errorf("ummarshal config failed, %v", err)
	}

	resourceTreeLevels := make(map[string][]util.ResourceTreeLevel, len(levelConfigs))
	for topoKey, levelConfig := range levelConfigs {
		if len(levelConfigs) == 0 {
			klog.V(util.LogErrorLev).Infof("get %v resource level config failed, config is empty", topoKey)
			continue
		}
		level, err := getConfigLevel(levelConfig)
		if err != nil {
			klog.V(util.LogErrorLev).Infof("get %v resource level config failed, %v", topoKey, err)
			continue
		}
		resourceTreeLevels[topoKey] = level
	}
	if len(resourceTreeLevels) == 0 {
		return nil, errors.New("no valid resource config exist")
	}
	return resourceTreeLevels, nil
}

func getConfigLevel(levelConfig map[string]util.ResourceTreeLevel) ([]util.ResourceTreeLevel, error) {
	singleTopoTree := []util.ResourceTreeLevel{{Type: util.LevelTypeTree, Label: util.TopoTreeLabel}}
	for i := len(levelConfig); i >= util.Level1Number; i-- {
		treeLevel, ok := levelConfig[util.TopoLevelPrefix+strconv.Itoa(i)]
		if !ok {
			return nil, errors.New("topo-level config is not continuous")
		}
		level := util.ResourceTreeLevel{Label: treeLevel.Label, Type: util.LevelTypeMiddle}
		if i == util.Level1Number {
			level.ReservedNode = treeLevel.ReservedNode
		}
		singleTopoTree = append(singleTopoTree, level)
	}
	singleTopoTree = append(singleTopoTree, util.ResourceTreeLevel{Type: util.LevelTypeNode})

	return singleTopoTree, nil
}

// initConfsFromSsn init confs from session
func initConfsFromSsn(confs []conf.Configuration) []config.Configuration {
	var out []byte
	var err error
	newConfs := make([]config.Configuration, len(confs))
	for idx, cfg := range confs {
		newCfg := &config.Configuration{}
		out, err = yaml.Marshal(cfg)
		if err != nil {
			klog.V(util.LogInfoLev).Infof("Marshal configuration failed: %s.", err)
			continue
		}
		if err = yaml.Unmarshal(out, newCfg); err != nil {
			klog.V(util.LogInfoLev).Infof("Unmarshal configuration failed: %s.", err)
			continue
		}
		newConfs[idx] = *newCfg
	}
	return newConfs
}

// initJobsPlugin init job by plugins.
func (sHandle *ScheduleHandler) initJobsPlugin() {
	for _, vcJob := range sHandle.Jobs {
		if vcJob.policyHandler == nil {
			if vcJob.ReqNPUNum > 0 {
				klog.V(util.LogWarningLev).Infof("initJobsPlugin %s's plugin not register.", vcJob.Name)
			}
			continue
		}
		if err := vcJob.policyHandler.InitMyJobPlugin(vcJob.SchedulerJobAttr, sHandle.ScheduleEnv); err != nil {
			klog.V(util.LogErrorLev).Infof("initJobsPlugin %s init myJobPlugin err %v.", vcJob.Name, err)
			continue
		}
	}
}

// initCache init ScheduleHandler's cache.
func (sHandle *ScheduleHandler) initCache() {
	data := make(map[string]map[string]string, util.MapInitNum)
	data[util.RePropertyCacheName] = make(map[string]string, util.MapInitNum)
	data[util.JobRecovery] = make(map[string]string, util.MapInitNum)
	sHandle.OutputCache = ScheduleCache{
		Names:      make(map[string]string, util.MapInitNum),
		Namespaces: make(map[string]string, util.MapInitNum),
		Data:       data,
		Labels:     make(map[string]map[string]string, util.MapInitNum)}
}

// roundInfo freezes the round state of one job of the session: the session
// job, the task buckets, the all-waiting verdict and the downgrade switch,
// read once per session. Both reconciliations and both session snapshots
// derive from this frozen pass, so the two stores can never count one job
// differently in one session.
type roundInfo struct {
	jobInfo    *api.JobInfo
	count      roundTaskCount
	allWaiting bool
	// downgradeWindow is the effective downgrade window seconds of the round:
	// the job level annotation wins over the global configuration, a negative
	// value means the downgrade is off for the job
	downgradeWindow int
}

// reconcileTimingState reconciles the package-wide timeout and downgrade
// states once per session: one frozen pass, then each store runs its own
// lifecycle (sweep, per-job mutations, session snapshot) over the same
// numbers, before the session hooks read them. The downgrade lifecycle runs
// first: its seed gate must see the wait clocks carried from the earlier
// sessions only, a wait clock started later in this reconciliation would mask
// a restarted process.
func (sHandle *ScheduleHandler) reconcileTimingState(ssnJobs map[api.JobID]*api.JobInfo) {
	rounds := sHandle.collectRoundInfo(ssnJobs)
	sHandle.reconcileDowngrade(rounds)
	sHandle.reconcileWaitClock(rounds)
}

// isAliveJob reports whether the job is still held by the schedule env, the
// liveness both cross-session stores sweep by.
func (sHandle *ScheduleHandler) isAliveJob(jobID api.JobID) bool {
	_, ok := sHandle.Jobs[jobID]
	return ok
}

// collectRoundInfo walks the jobs of the session once and freezes their round
// info: the wait clock is on by default, every job carries it. It writes
// nothing: the mutations and the snapshots belong to the two reconciliations.
func (sHandle *ScheduleHandler) collectRoundInfo(ssnJobs map[api.JobID]*api.JobInfo) map[api.JobID]roundInfo {
	rounds := make(map[api.JobID]roundInfo, len(sHandle.Jobs))
	for jobID, vcJob := range sHandle.Jobs {
		jobInfo := ssnJobs[jobID]
		if jobInfo == nil {
			continue
		}
		count := countRoundTasks(jobInfo)
		// an eviction over the round leaves a scope behind which is not all
		// waiting: the evicted tasks were placed a moment ago
		allWaiting := count.pending == count.scoped && count.evicting == 0
		rounds[jobID] = roundInfo{
			jobInfo:         jobInfo,
			count:           count,
			allWaiting:      allWaiting,
			downgradeWindow: vcJob.downgradeWindow(sHandle.FrameAttr.SchedulerDowngradeTimeout),
		}
	}
	return rounds
}

// reconcileDowngrade runs the session lifecycle of common/downgrade over the
// round info: sweep the dead jobs, drop the constraint of the job-level
// rescheduled rounds, lazily seed the state of the others from the pod
// markers, then stamp the session guard of the downgrade-enabled jobs. It
// must run before the wait clock reconciliation: the seed gate recognizes a
// restarted process by the absence of a carried wait clock, and a wait clock
// started later in this reconciliation would mask it.
func (sHandle *ScheduleHandler) reconcileDowngrade(rounds map[api.JobID]roundInfo) {
	downgrade.Sweep(sHandle.isAliveJob)
	guards := make(map[api.JobID]bool, len(rounds))
	windows := make(map[api.JobID]int, len(rounds))
	for jobID, round := range rounds {
		if round.downgradeWindow <= 0 {
			continue
		}
		reconcileEvictionGuard(jobID, round)
		// job-level reschedule (the whole scope is waiting again): the level
		// starts over, the new round waits its windows from scratch; its wait
		// clock was already dropped by the job-level restart itself (see
		// doRestartJob); pod-level reschedule (part of the scope still
		// scheduled, or guarded by an eviction mark) keeps its level and clock
		if downgrade.IsEffective(jobID) && round.allWaiting && !downgrade.PodEvictionProtected(jobID) {
			downgrade.ResetConstraint(jobID)
		} else {
			seedDowngradeFromPods(jobID, round.jobInfo)
		}
		guards[jobID] = round.allWaiting
		windows[jobID] = round.downgradeWindow
	}
	downgrade.StampSession(guards, windows)
}

// reconcileEvictionGuard watches the eviction in flight over the round: placed
// tasks being deleted while others survive mark a pod-level reschedule, the
// settled constraint of such a job survives the all-waiting round the eviction
// leaves behind; the whole scope being deleted at once is the shape of a
// job-level reschedule, the guard is dropped so the reset goes through.
func reconcileEvictionGuard(jobID api.JobID, round roundInfo) {
	if round.count.evicting == 0 {
		return
	}
	if round.count.scoped == 0 {
		downgrade.ClearPodEviction(jobID)
		return
	}
	downgrade.MarkPodEviction(jobID)
}

// reconcileWaitClock runs the session lifecycle of common/cache over the
// round info: sweep the dead jobs, end the fully placed rounds, start the
// wait clock of the jobs the scheduler first sees waiting this session, then
// stamp the elapsed snapshot every task of the session reads alike. A freshly
// started clock freezes with elapsed zero and decides conservatively, the
// waited windows are counted from the next session on.
func (sHandle *ScheduleHandler) reconcileWaitClock(rounds map[api.JobID]roundInfo) {
	cache.Sweep(sHandle.isAliveJob)
	waitingRounds := make(map[api.JobID]bool, len(rounds))
	for jobID, round := range rounds {
		// the round is complete only in the committed states: a pipelined task
		// still rolls back to pending, so a rolled back round keeps its wait
		// clock alive and the elapsed time accumulates across the rollback;
		// the eviction window of a job-level reschedule holds no live task
		// either (scoped 0), the wait clock of that round was already dropped
		// by the job-level restart itself (see doRestartJob), nothing is left
		// to end here
		if round.count.scheduled == round.count.scoped && round.count.scoped > 0 {
			cache.EndRound(jobID)
		}
		// the wait starts when the scheduler first sees the job waiting, the
		// queue starvation before the first predicate is waited time too; the
		// clock restarts at the boundaries of a round: the placement completes
		// or the job-level restart rebuilds the whole scope (see doRestartJob);
		// the intermediate pod rebuilds of one round accumulate their wait
		if round.count.pending > 0 {
			cache.RecordWaitStart(jobID)
		}
		waitingRounds[jobID] = round.allWaiting
	}
	cache.StampSession(waitingRounds)
}

// seedDowngradeFromPods recovers the downgrade state from the pod markers when
// the process holds nothing about the job: no record and no wait clock.
func seedDowngradeFromPods(jobID api.JobID, jobInfo *api.JobInfo) {
	if downgrade.HasState(jobID) {
		return
	}
	if _, hasClock := cache.WaitStartTime(jobID); hasClock {
		return
	}
	seedConfig, seedTime := readDowngradeSeed(jobInfo)
	downgrade.SeedDowngrade(jobID, seedConfig, seedTime)
}

// initAffinityCache initializes the pod-to-node affinity cache.
// The cache is created only once and survives across scheduler sessions.
//
// Bounded to PreferPreviousNode: PrefNodeMap is consumed only by the previousNode
// dimension's on-branch and the legacy addPreferPreviousNodeScore/TaskOrderFn
// (both self-gated). The rescheduler-only off-branch sources previous fault
// landings from the fault snapshot (ScorePreviousFaultNodes) instead, so the
// cache never needs to exist while the feature is disabled.
//
// On first creation (cold start after scheduler restart), the cache is seeded
// from the current pod→node assignments of all active jobs. Subsequent sessions
// only refresh timestamps and evict expired entries — cache content is maintained
// by NPUAllocateFunc/DeallocateFunc event-driven writes.
func (sHandle *ScheduleHandler) initAffinityCache() {
	if !sHandle.FrameAttr.PreferPreviousNode {
		return
	}

	if sHandle.AffinityCache == nil {
		sHandle.AffinityCache = cache.NewPodNodeAffinityCache()
		// One-time cold start: seed cache from currently running pods.
		for _, job := range sHandle.Jobs {
			if job.Owner.UID == "" {
				continue
			}
			for _, task := range job.Tasks {
				if task.NodeName == "" {
					continue
				}
				rankIndex := getRankFromTask(task)
				if rankIndex == "" {
					continue
				}
				sHandle.AffinityCache.RecordAssignment(job.Owner.UID, rankIndex, task.NodeName)
			}
		}
		klog.V(util.LogInfoLev).Info("affinity cache: initialized new in-memory cache from running pods")
	} else {
		// Refresh timestamps for active owners so TTL counts from last seen session.
		for _, job := range sHandle.Jobs {
			if job.Owner.UID != "" {
				sHandle.AffinityCache.RefreshOwner(job.Owner.UID)
			}
		}
		// Evict owners not seen within TTL (PG deleted long ago)
		sHandle.AffinityCache.EvictExpired(cache.DefaultTTL)
	}

	// Pre-load PrefNodeMap for each active job so scoring reads from this
	// snapshot without querying the cache again during session scheduling.
	for jobID, job := range sHandle.Jobs {
		if job.Owner.UID != "" {
			job.PrefNodeMap = sHandle.AffinityCache.GetPreferredNodeMap(job.Owner.UID)
			sHandle.Jobs[jobID] = job
		}
	}
}

// getRankFromTask extracts the rank index string from a task, preferring the
// hccl/rankIndex annotation, falling back to task.Index.
func getRankFromTask(task util.NPUTask) string {
	if task.Annotation != nil {
		if rank, ok := task.Annotation[PodRankIndexKey]; ok && rank != "" {
			return rank
		}
	}
	if task.Index >= 0 {
		return strconv.Itoa(task.Index)
	}
	return ""
}

// preStartPlugin preStart plugin action.
func (sHandle *ScheduleHandler) preStartPlugin(ssn *framework.Session) {
	for _, job := range sHandle.Jobs {
		// policyHandler of non-NPU job not be inited
		if job.policyHandler == nil {
			continue
		}
		if err := job.policyHandler.PreStartAction(ssn); err != nil {
			if strings.Contains(err.Error(), util.ArgumentError) {
				continue
			}
			klog.V(util.LogWarningLev).Infof("PreStartPlugin %s %s.", job.Name, err)
		}
	}
}

func (sHandle *ScheduleHandler) saveCacheToCm() {
	for spName, cmName := range sHandle.ScheduleEnv.OutputCache.Names {
		nameSpace, okSp := sHandle.ScheduleEnv.OutputCache.Namespaces[spName]
		data, okData := sHandle.ScheduleEnv.OutputCache.Data[spName]
		if !okSp || !okData {
			klog.V(util.LogErrorLev).Infof("SaveCacheToCm %s no namespace or Data in cache.", spName)
			continue
		}

		data, err := k8s.UpdateConfigmapIncrementally(sHandle.FrameAttr.KubeClient, nameSpace, cmName, data)
		if err != nil {
			klog.V(util.LogInfoLev).Infof("get old %s configmap failed: %v, write new data into cm", spName, err)
		}
		var tmpCM = &v1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:      cmName,
				Namespace: nameSpace,
				Labels:    sHandle.ScheduleEnv.OutputCache.Labels[spName],
			},
			Data: data,
		}
		if err := k8s.CreateOrUpdateConfigMap(sHandle.FrameAttr.KubeClient, tmpCM, cmName, nameSpace); err != nil {
			klog.V(util.LogErrorLev).Infof("CreateOrUpdateConfigMap : %s.", util.SafePrint(err))
		}
	}
}

// BeforeCloseHandler do the action before ssn close.
func (sHandle *ScheduleHandler) BeforeCloseHandler() {
	if sHandle == nil {
		klog.V(util.LogInfoLev).Infof("BeforeCloseHandler failed: %s.", util.ArgumentError)
		return
	}
	for _, job := range sHandle.Jobs {
		if job.SchedulingTaskNum == 0 {
			job.recordTorJobServerList(sHandle)
			job.updateResetConfigMap(sHandle)
		}
	}
	if sHandle.FaultHandle != nil {
		if err := sHandle.FaultHandle.PreStopAction(&sHandle.ScheduleEnv); err != nil {
			klog.V(util.LogErrorLev).Infof("PreStopPlugin  %s.", util.SafePrint(err))
		}
	}

	sHandle.saveCacheToCm()

	if sHandle.Tors == nil || sHandle.Tors.GetNSLBVersion() == defaultNSLBVersion {
		return
	}
	err := sHandle.cacheToShareCM()
	if err != nil {
		klog.V(util.LogErrorLev).Infof("cacheToShareCM error: %v", err)
	}
}

// initCmInformer init cm informer, support cluster info manager and device plugin
func (sHandle *ScheduleHandler) initCmInformer() {
	if sHandle.FrameAttr.KubeClient == nil {
		klog.V(util.LogErrorLev).Info("kube client in session is nil")
		return
	}
	k8s.InitCmInformer(sHandle.FrameAttr.KubeClient, sHandle.FrameAttr.UseClusterD)
}

// startFaultHandler initialize re-scheduler
func (sHandle *ScheduleHandler) startFaultHandler(ssn *framework.Session) {
	if sHandle.FaultHandle == nil {
		return
	}
	if preErr := sHandle.FaultHandle.Execute(&sHandle.ScheduleEnv, ssn); preErr != nil {
		klog.V(util.LogWarningLev).Infof("PreStartAction failed by %s", preErr)
		return
	}
}

// cacheToShareCM cache tors info to configmap
func (sHandle *ScheduleHandler) cacheToShareCM() error {
	data := make(map[string]string, 1)
	toShareMap := sHandleTorsToTorShareMap(sHandle)
	dataByte, err := json.Marshal(toShareMap)
	if err != nil {
		return fmt.Errorf("marshal tor configmap data error %v", err)
	}
	data[GlobalTorInfoKey] = string(dataByte[:])
	putCM := &v1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: TorShareCMName,
		Namespace: cmNameSpace}, Data: data}
	if err := k8s.CreateOrUpdateConfigMap(sHandle.FrameAttr.KubeClient, putCM, TorShareCMName,
		cmNameSpace); err != nil {
		klog.V(util.LogInfoLev).Infof("cacheToShareCM CreateOrUpdateConfigMap error: %s", util.SafePrint(err))
	}
	return nil
}

func sHandleTorsToTorShareMap(sHandle *ScheduleHandler) map[string]TorShare {
	torShareMap := make(map[string]TorShare)
	if sHandle.Tors == nil || sHandle.Tors.Tors == nil {
		return torShareMap
	}
	var nodeJobs []NodeJobInfo
	var jobList []string
	var nodeJob NodeJobInfo
	for _, tor := range sHandle.Tors.Tors {
		nodeJobs = []NodeJobInfo{}
		for _, server := range tor.Servers {
			jobList = []string{}
			for jobName := range server.Jobs {
				jobList = append(jobList, jobName)
			}
			nodeJob = NodeJobInfo{
				NodeIp:   server.IP,
				NodeName: server.Name,
				JobName:  jobList,
			}
			nodeJobs = append(nodeJobs, nodeJob)
		}
		torShareMap[tor.IP] = TorShare{
			IsHealthy:   tor.IsHealthy,
			IsSharedTor: tor.IsSharedTor,
			NodeJobs:    nodeJobs,
		}
	}
	return torShareMap
}

func isContain(target string, strArray []string) bool {
	for _, each := range strArray {
		if each == target {
			return true
		}
	}
	return false
}

// TaskOrderFn Sort the selected tasks.
// Non-fault (healthy) pods are ordered before fault pods, so healthy pods
// claim their original nodes first. Within each group, tasks are ordered by rank.
func (sHandle *ScheduleHandler) TaskOrderFn(InterfaceA interface{}, InterfaceB interface{}) int {
	taskInfoA, ok := InterfaceA.(*api.TaskInfo)
	if !ok {
		klog.V(util.LogDebugLev).Info("TaskOrderFn failed, object is not a TaskInfo")
		return taskOrderSamePriority
	}
	taskInfoB, ok := InterfaceB.(*api.TaskInfo)
	if !ok {
		klog.V(util.LogDebugLev).Info("TaskOrderFn failed, object is not a TaskInfo")
		return taskOrderSamePriority
	}

	// DRA tasks take no part in Ascend-specific task ordering.
	if util.IsDRATask(taskInfoA) || util.IsDRATask(taskInfoB) {
		return taskOrderSamePriority
	}

	job, ok := sHandle.Jobs[taskInfoA.Job]
	if !ok {
		klog.V(util.LogDebugLev).Infof("TaskOrderFn (%s/%s): job is not exist", taskInfoA.Namespace, taskInfoA.Name)
		return taskOrderSamePriority
	}

	rRankId := sHandle.resolveRankIndex(taskInfoB, job)
	lRankId := sHandle.resolveRankIndex(taskInfoA, job)

	podGroupEnable, exist := job.Label[PodGroupScheduleKey]
	if exist && podGroupEnable == PodGroupScheduleValue {
		lRank, lErr := strconv.Atoi(lRankId)
		rRank, rErr := strconv.Atoi(rRankId)
		if lErr != nil || rErr != nil {
			return taskOrderSamePriority
		}
		if lRank < rRank {
			return taskOrderHighPriority
		}
		return taskOrderLowPriority

	}
	if sHandle.FrameAttr.PreferPreviousNode {
		lNode := sHandle.AffinityCache.GetPreferredNode(job.Owner.UID, lRankId)
		rNode := sHandle.AffinityCache.GetPreferredNode(job.Owner.UID, rRankId)
		if lNode != rNode {
			if lNode != "" {
				return taskOrderHighPriority
			}
			return taskOrderLowPriority
		}
	}
	return taskOrderSamePriority
}

// isFaultPod returns true if the task's rank is recorded as a fault task in
// the fault job cache. Uses the fault snapshot rather than real-time node
// health, so tasks whose nodes recovered are still recognized as fault pods.
func (sHandle *ScheduleHandler) isFaultPod(task *api.TaskInfo, job SchedulerJob) bool {
	if sHandle.FaultHandle == nil {
		return false
	}
	rankIndex := sHandle.resolveRankIndex(task, job)
	if rankIndex == "" {
		return false
	}
	return sHandle.FaultHandle.IsFaultTaskByRank(task.Job, rankIndex)
}

// resolveRankIndex returns the rank for a task, trying the pod annotation
// first, then falling back to the task's index in the job.  Deployment-type
// tasks may not have the annotation set yet at scoring time.
func (sHandle *ScheduleHandler) resolveRankIndex(task *api.TaskInfo, vcJob SchedulerJob) string {
	if task == nil || task.Pod == nil {
		return ""
	}
	if rankIndex, ok := task.Pod.Annotations[PodRankIndexKey]; ok && rankIndex != "" {
		return rankIndex
	}
	if nTask, ok := vcJob.Tasks[task.UID]; ok {
		return strconv.Itoa(nTask.Index)
	}
	return ""
}

func (sHandle *ScheduleHandler) obtainTaskRankId(task *api.TaskInfo) (int, error) {
	if task == nil || task.Pod == nil {
		klog.V(util.LogDebugLev).Infof("obtainTaskRankId failed: %s.", util.ArgumentError)
		return 0, errors.New(util.ArgumentError)
	}
	rankIndex, ok := task.Pod.Annotations[PodRankIndexKey]
	if !ok {
		klog.V(util.LogDebugLev).Infof("obtainTaskRankId task(%s/%s): rankIndex not exist",
			task.Namespace, task.Name)
		return 0, errors.New(util.RankIdNotExistError)
	}
	rankId, err := strconv.Atoi(rankIndex)
	if err != nil {
		klog.V(util.LogDebugLev).Infof("obtainTaskRankId task(%s/%s): rankIndex(%s) is not int",
			task.Namespace, task.Name, rankIndex)
		return 0, errors.New(util.ArgumentError)
	}
	return rankId, nil
}

// BatchNodeOrderFn Score the selected nodes.
func (sHandle *ScheduleHandler) BatchNodeOrderFn(task *api.TaskInfo,
	nodes []*api.NodeInfo) (map[string]float64, error) {
	if sHandle == nil || task == nil || len(nodes) == 0 {
		klog.V(util.LogDebugLev).Infof("BatchNodeOrderFn failed: %s.", util.ArgumentError)
		return nil, errors.New(util.ArgumentError)
	}
	klog.V(util.LogDebugLev).Infof("Enter batchNodeOrderFn")
	defer klog.V(util.LogDebugLev).Infof("leaving batchNodeOrderFn")

	// non-NPU tasks (including pure-DPU, which the predicate rejects) skip
	// this plugin's node scoring
	if !util.IsNPUTask(task) {
		return nil, nil
	}
	if len(sHandle.Nodes) == 0 {
		klog.V(util.LogDebugLev).Infof("%s batchNodeOrderFn %s.", PluginName, util.ArgumentError)
		return nil, nil
	}
	// init score-map
	scoreMap := initScoreMap(nodes)
	vcJob, ok := sHandle.Jobs[task.Job]
	if !ok {
		klog.V(util.LogDebugLev).Infof("BatchNodeOrderFn %s not req npu.", task.Name)
		return scoreMap, nil
	}
	if !vcJob.isNPUJob() {
		klog.V(util.LogDebugLev).Infof("BatchNodeOrderFn vc-job:%#v is not npu job.", vcJob)
		return nil, nil
	}

	if v, ok := vcJob.policyHandler.(ScoreFrameworkAware); ok && v.ScoreFrameworkAware() {
		return sHandle.batchNodeOrderByFramework(task, nodes, vcJob)
	}

	// 1. Policy-level mandatory scoring (super pod, multi-level, normal topology constraints)
	errGet := vcJob.policyHandler.ScoreBestNPUNodes(task, nodes, scoreMap)

	// 2. Add preference for the pod's previous node (tiebreaker, +AffScore4)
	sHandle.addPreferPreviousNodeScore(task, scoreMap, vcJob)

	// 3. Fault handling score reduction (sub-healthy -1, fault node -64)
	if sHandle.FaultHandle != nil {
		sHandle.FaultHandle.ScoreBestNPUNodes(task, scoreMap)
	}

	for nodeName := range scoreMap {
		scoreMap[nodeName] *= sHandle.ScoreWeight
	}
	if errGet != nil {
		// get suitable node failed
		klog.V(util.LogErrorLev).Infof("batchNodeOrderFn task[%s] failed by err:[%s].", task.Name, util.SafePrint(errGet))
		return scoreMap, errGet
	}
	klog.V(util.LogDebugLev).Infof("batchNodeOrderFn Get task:%s for NPU %+v.", task.Name, scoreMap)

	return scoreMap, nil
}

// addPreferPreviousNodeScore boosts a node in the score map based on
// pod-to-node affinity from prior scheduling sessions.
//
// Score map nodes are divided into three categories:
//   - selfNode:  the current pod's previous node (from PrefNodeMap[myRank])
//   - peerNodes: nodes previously used by other pods of the same job
//   - otherNodes: all remaining nodes
//
// Scoring rules:
//
//	Fault pod:
//	  1. otherNodes → boost the best-scoring otherNode
//	  2. selfNode   → fallback: boost selfNode if it is still in scoreMap
//
//	Non-fault pod:
//	  1. selfNode   → boost selfNode if in scoreMap
//	  2. otherNodes → boost the best-scoring otherNode
//	  3. peerNodes  → boost the best-scoring peerNode (lowest priority)
func (sHandle *ScheduleHandler) addPreferPreviousNodeScore(
	task *api.TaskInfo, scoreMap map[string]float64, vcJob SchedulerJob) {

	if vcJob.IsSuperPodJob() || vcJob.IsMultiLevelJob() || vcJob.IsJobHasTorAffinityLabel() {
		klog.V(util.LogDebugLev).Infof("addPreferPreviousNodeScore: skip, job %s is super-pod or multi-level or nslb",
			vcJob.Name)
		return
	}

	if !sHandle.FrameAttr.PreferPreviousNode {
		klog.V(util.LogDebugLev).Info("addPreferPreviousNodeScore: skip, prefer-previous-node is disabled")
		return
	}
	if task == nil || len(scoreMap) == 0 {
		klog.V(util.LogDebugLev).Infof("addPreferPreviousNodeScore: skip, task=%v scoreMapLen=%d",
			task != nil, len(scoreMap))
		return
	}

	rankIndex := sHandle.resolveRankIndex(task, vcJob)
	if rankIndex == "" {
		klog.V(util.LogDebugLev).Infof("addPreferPreviousNodeScore: skip, task %s has no rank index",
			task.Name)
		return
	}

	prefMap := vcJob.PrefNodeMap
	if prefMap == nil || len(prefMap) == 0 {
		klog.V(util.LogDebugLev).Infof("addPreferPreviousNodeScore: skip, no PrefNodeMap for "+
			"owner=%s", vcJob.Owner.UID)
		return
	}

	myRank, err := strconv.Atoi(rankIndex)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("convert task %s rank %s failed", task.Name, rankIndex)
		return
	}

	sHandle.applyPreviousNodePreference(task, scoreMap, prefMap, myRank, vcJob)
}

// applyPreviousNodePreference categorizes scoreMap nodes and applies a scoring
// bonus according to the fault/non-fault priority rules.
func (sHandle *ScheduleHandler) applyPreviousNodePreference(
	task *api.TaskInfo, scoreMap map[string]float64, prefMap map[int]string,
	myRank int, vcJob SchedulerJob) {

	cat := categorizeNodes(scoreMap, prefMap, myRank)
	bonus := cat.maxScore + defaultPreferPreviousScore

	if sHandle.isFaultPod(task, vcJob) {
		sHandle.boostFaultPod(task, scoreMap, cat, bonus, myRank)
		return
	}
	sHandle.boostNonFaultPod(task, scoreMap, cat, bonus, myRank)
}

// nodeCategories holds the three-class partition of scoreMap nodes plus the
// global max score across all entries.
type nodeCategories struct {
	selfNode   string
	peerNodes  map[string]float64
	otherNodes map[string]float64
	maxScore   float64
}

// categorizeNodes partitions scoreMap into selfNode / peerNodes / otherNodes
// and returns the global max score.
func categorizeNodes(scoreMap map[string]float64, prefMap map[int]string, myRank int) nodeCategories {
	cat := nodeCategories{selfNode: prefMap[myRank]}

	peerSet := make(map[string]struct{})
	for rank, node := range prefMap {
		if rank != myRank {
			peerSet[node] = struct{}{}
		}
	}

	cat.peerNodes = make(map[string]float64)
	cat.otherNodes = make(map[string]float64)

	for nodeName, score := range scoreMap {
		if score > cat.maxScore {
			cat.maxScore = score
		}
		if nodeName == cat.selfNode {
			continue
		}
		if _, isPeer := peerSet[nodeName]; isPeer {
			cat.peerNodes[nodeName] = score
		} else {
			cat.otherNodes[nodeName] = score
		}
	}
	return cat
}

// boostFaultPod applies the fault-pod scoring rules: prefer otherNodes first,
// fall back to selfNode if no other nodes are available.
func (sHandle *ScheduleHandler) boostFaultPod(
	task *api.TaskInfo, scoreMap map[string]float64,
	cat nodeCategories, bonus float64, myRank int) {

	if best := nodeWithMaxScore(cat.otherNodes); best != "" {
		scoreMap[best] = bonus
		klog.V(util.LogInfoLev).Infof("addPreferPreviousNodeScore: fault pod task=%s rank=%d "+
			"boosted otherNode=%s score=%.0f", task.Name, myRank, best, bonus)
		return
	}
	if cat.selfNode != "" {
		if _, exists := scoreMap[cat.selfNode]; exists {
			scoreMap[cat.selfNode] = bonus
			klog.V(util.LogInfoLev).Infof("addPreferPreviousNodeScore: fault pod task=%s rank=%d "+
				"fallback selfNode=%s score=%.0f", task.Name, myRank, cat.selfNode, bonus)
		}
	}
}

// boostNonFaultPod applies the non-fault-pod scoring rules: selfNode first,
// then otherNodes, then peerNodes (lowest priority).
func (sHandle *ScheduleHandler) boostNonFaultPod(
	task *api.TaskInfo, scoreMap map[string]float64,
	cat nodeCategories, bonus float64, myRank int) {

	if cat.selfNode != "" {
		if _, exists := scoreMap[cat.selfNode]; exists {
			scoreMap[cat.selfNode] = bonus
			klog.V(util.LogInfoLev).Infof("addPreferPreviousNodeScore: task=%s rank=%d "+
				"boosted selfNode=%s score=%.0f", task.Name, myRank, cat.selfNode, bonus)
			return
		}
	}
	if best := nodeWithMaxScore(cat.otherNodes); best != "" {
		scoreMap[best] = bonus
		klog.V(util.LogInfoLev).Infof("addPreferPreviousNodeScore: task=%s rank=%d "+
			"boosted otherNode=%s score=%.0f", task.Name, myRank, best, bonus)
		return
	}
	if best := nodeWithMaxScore(cat.peerNodes); best != "" {
		scoreMap[best] = bonus
		klog.V(util.LogInfoLev).Infof("addPreferPreviousNodeScore: task=%s rank=%d "+
			"boosted peerNode=%s score=%.0f", task.Name, myRank, best, bonus)
	}
}

// nodeWithMaxScore returns the node name with the highest score in the given
// map, or empty string if the map is empty.
func nodeWithMaxScore(nodes map[string]float64) string {
	var best string
	var max float64
	for name, score := range nodes {
		if best == "" || score > max {
			best = name
			max = score
		}
	}
	return best
}

// getConfigurationByKey called by GetConfigFromSchedulerConfigMap
func getConfigurationByKey(configurations []config.Configuration) map[string]string {
	for _, cf := range configurations {
		if cf.Name == util.CMInitParamKey {
			return cf.Arguments
		}
	}
	return map[string]string{}
}

// getSizeOfSuperPod get size of super pod
func getSizeOfSuperPod(configurations map[string]string) int {
	if _, configured := configurations[sizeOfSuperPodKey]; !configured {
		return defaultSuperPodSize
	}
	superPodSize, err := getSuperPodInfoFromConfig(sizeOfSuperPodKey, configurations)
	if err != nil || superPodSize == 0 {
		klog.V(util.LogWarningLev).Infof("get super-pod-size failed: %v, set default super-pod-size: %d",
			err, defaultSuperPodSize)
		superPodSize = defaultSuperPodSize
	}
	return superPodSize
}

// getReserveNodes get reserve nodes
func getReserveNodes(configurations map[string]string, superPodSize int) int {
	reserve, err := getSuperPodInfoFromConfig(reserveNodesKey, configurations)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("get reserve-nodes failed: %v, set default reserve-nodes: %d",
			err, defaultReserveNodes)
		reserve = defaultReserveNodes
	}
	if reserve == 0 {
		klog.V(util.LogDebugLev).Infof("get reserve-nodes: %d", reserve)
		return 0
	}
	if reserve >= superPodSize {
		validRes := 0
		if superPodSize > defaultReserveNodes {
			validRes = defaultReserveNodes
		}
		klog.V(util.LogWarningLev).Infof("reserve-nodes(%d) is larger than super-pod-size(%d), set reserve-nodes: %d",
			reserve, superPodSize, validRes)
		reserve = validRes
	}
	klog.V(util.LogDebugLev).Infof("get reserve-nodes: %d", reserve)
	return reserve
}

func getSuperPodInfoFromConfig(key string, configurations map[string]string) (int, error) {
	if len(configurations) == 0 {
		return 0, fmt.Errorf("volcano scheduler config init-params map is nil")
	}
	value, ok := configurations[key]
	if !ok {
		return 0, fmt.Errorf("%s configuration not exist", key)
	}

	res, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("cannot convert %s configuration, err: %v", key, err)
	}
	if res < 0 {
		return 0, fmt.Errorf("%s configuration should not be negative number", key)
	}
	return res, nil
}

// checkGraceDeleteTimeValid used by GetGraceDeleteTime for validity checking
func checkGraceDeleteTimeValid(overTime int64) bool {
	if overTime < minGraceOverTime || overTime > maxGraceOverTime {
		klog.V(util.LogWarningLev).Infof("GraceOverTime value should be range [2, 3600], configured is [%d], "+
			"GraceOverTime will not be changed", overTime)
		return false
	}
	// use user's configuration to set grace over time
	klog.V(util.LogInfoLev).Infof("set GraceOverTime to new value [%d].", overTime)
	return true
}

// getGraceDeleteTime get grace delete time
func getGraceDeleteTime(conf map[string]string) int64 {
	klog.V(util.LogDebugLev).Info("enter GetGraceDeleteTime ...")
	defer klog.V(util.LogDebugLev).Info("leave GetGraceDeleteTime ...")
	if len(conf) == 0 {
		klog.V(util.LogWarningLev).Infof("GetGraceDeleteTime failed: %s, no conf", util.ArgumentError)
		return DefaultGraceOverTime
	}
	// get grace over time by user configuration
	overTimeStr, ok := conf[GraceOverTimeKey]
	if !ok {
		klog.V(util.LogWarningLev).Info("set GraceOverTime failed and will not be changed, " +
			"key grace-over-time doesn't exists.")
		return DefaultGraceOverTime
	}
	overTime, err := strconv.ParseInt(overTimeStr, util.Base10, util.BitSize64)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("set GraceOverTime failed and will not be changed, "+
			"grace-over-time is invalid [%s].", util.SafePrint(overTimeStr))
		return DefaultGraceOverTime
	}
	// check time validity
	if !checkGraceDeleteTimeValid(overTime) {
		return DefaultGraceOverTime
	}
	return overTime
}

// getSchedulerDowngradeTimeout get the global scheduler downgrade timeout in
// seconds: -1 disables the feature globally, an unparsable or absent value
// falls back to the default, an out-of-range value settles on the boundary.
func getSchedulerDowngradeTimeout(conf map[string]string) int {
	if len(conf) == 0 {
		return DefaultSchedulerDowngradeTimeout
	}
	timeoutStr, ok := conf[util.SchedulerDowngradeTimeoutAnnoKey]
	if !ok {
		klog.V(util.LogDebugLev).Infof("key %s doesn't exist, set default scheduler downgrade timeout: %ds",
			util.SchedulerDowngradeTimeoutAnnoKey, DefaultSchedulerDowngradeTimeout)
		return DefaultSchedulerDowngradeTimeout
	}
	timeout, err := strconv.ParseInt(timeoutStr, util.Base10, util.BitSize64)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("scheduler downgrade timeout is unparsable [%s], set default: %ds",
			util.SafePrint(timeoutStr), DefaultSchedulerDowngradeTimeout)
		return DefaultSchedulerDowngradeTimeout
	}
	if timeout == SchedulerDowngradeDisabled {
		return SchedulerDowngradeDisabled
	}
	return clampSchedulerDowngradeTimeout(timeout)
}

// clampSchedulerDowngradeTimeout clamps the timeout into the valid range:
// an out-of-range value settles on the nearest boundary with a warn log.
func clampSchedulerDowngradeTimeout(timeout int64) int {
	if timeout < minSchedulerDowngradeTimeout {
		klog.V(util.LogWarningLev).Infof("scheduler downgrade timeout [%d] is below the lower bound %d, clamp to %ds",
			timeout, minSchedulerDowngradeTimeout, minSchedulerDowngradeTimeout)
		return minSchedulerDowngradeTimeout
	}
	if timeout > maxSchedulerDowngradeTimeout {
		klog.V(util.LogWarningLev).Infof("scheduler downgrade timeout [%d] is above the upper bound %d, clamp to %ds",
			timeout, maxSchedulerDowngradeTimeout, maxSchedulerDowngradeTimeout)
		return maxSchedulerDowngradeTimeout
	}
	return int(timeout)
}

// getUseClusterDConfig check use cluster info manager by config, default true
func getUseClusterDConfig(conf map[string]string) bool {
	useClusterInfoManager, ok := conf[util.UseClusterInfoManager]
	if !ok {
		klog.V(util.LogWarningLev).Info("CheckUseCIMByConfig doesn't exist useClusterInfoManager.")
		return true
	}
	return useClusterInfoManager == "true"
}

func getForceEnqueueConfig(conf map[string]string) bool {
	forceEnqueue, ok := conf[util.ForceEnqueue]
	if !ok {
		klog.V(util.LogWarningLev).Info("forceEnqueue doesn't exist in config, set as true.")
		return true
	}
	return forceEnqueue == "true"
}

// getSelfMaintainAvailCard check volcano self maintain available card by config, default true
func getSelfMaintainAvailCard(conf map[string]string) bool {
	selfMaintainAvailCard, ok := conf[util.SelfMaintainAvailCard]
	if !ok {
		klog.V(util.LogWarningLev).Info("CheckUseCIMByConfig doesn't exist self-maintain-available-card.")
		return true
	}
	return selfMaintainAvailCard == "true"
}

// getPresetVirtualDeviceConfig get VNPU segmentEnable by init plugin parameters, return true if static
func getPresetVirtualDeviceConfig(conf map[string]string) bool {
	// get segmentEnable by user configuration
	segmentEnable, ok := conf[util.SegmentEnable]
	if !ok {
		klog.V(util.LogWarningLev).Info("checkVNPUSegmentEnable doesn't exist presetVirtualDevice.")
		return true
	}
	return segmentEnable == "true"
}

// getPreferPreviousNodeConfig reads prefer-previous-node feature flag from config.
func getPreferPreviousNodeConfig(conf map[string]string) bool {
	enabled, ok := conf[preferPreviousNodeKey]
	if !ok {
		return false
	}
	return enabled == "true"
}

// getShardTorNum get shared tor num from configmap
func getShardTorNum(conf map[string]string) int {
	str := conf[keyOfSharedTorNum]
	sharedTorNum, err := strconv.Atoi(str)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("getSharedTorNum %s.", err)
		return shareTorNum2
	}
	if sharedTorNum != shareTorNum1 && sharedTorNum != shareTorNum2 {
		klog.V(util.LogWarningLev).Info("sharedTorNum is illegal. use default config")
		return shareTorNum2
	}
	return sharedTorNum
}

// getNslbVersion get nslb version from config
func getNslbVersion(conf map[string]string) string {
	nslbVersion := conf[keyOfNSLBVersion]
	if nslbVersion != defaultNSLBVersion && nslbVersion != NSLB2Version {
		klog.V(util.LogWarningLev).Info("nslbVersion is illegal. use default config")
		return defaultNSLBVersion
	}
	return nslbVersion
}
