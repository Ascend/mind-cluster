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
Package util is using for the total variable.
*/
package util

import "regexp"

const (
	// LogErrorLev for log error.
	LogErrorLev = 1
	// LogWarningLev for log warning.
	LogWarningLev = 2
	// LogInfoLev for log information.
	LogInfoLev = 3
	// LogDebugLev for log debug.
	LogDebugLev = 4
	// ErrorInt return -1 when get error for int
	ErrorInt = -1
	// NPUIndex2 the 2 index.
	NPUIndex2 = 2
	// NPUIndex3 the 3 index.
	NPUIndex3 = 3
	// NPUIndex8 the 8 index.
	NPUIndex8 = 8
	// NPUIndex16 the 16 index.
	NPUIndex16 = 16
	// NPUIndex7 the 7 index.
	NPUIndex7 = 7
	// NPUIndex4 the 4 index.
	NPUIndex4 = 4
	// NPUIndex5 the 5 index.
	NPUIndex5 = 5
	// NPUIndex6 the 6 index.
	NPUIndex6 = 6
	// NPUIndex1 the 1 index.
	NPUIndex1 = 1
	// NPUIndex0 the 0 index.
	NPUIndex0 = 0
	// NPUIndex9 the 9 index.
	NPUIndex9 = 9
	// NPUIndex10 the 10 index.
	NPUIndex10 = 10
	// NPUIndex11 the 11 index.
	NPUIndex11 = 11
	// NPUIndex12 the 12 index.
	NPUIndex12 = 12
	// NPUIndex13 the 13 index.
	NPUIndex13 = 13
	// NPUIndex14 the 14 index.
	NPUIndex14 = 14
	// NPUIndex15 the 15 index.
	NPUIndex15 = 15
	// CoreNum32 32 core 910
	CoreNum32 = 32
	// CoreNum3 3 core 910
	CoreNum3 = 3
	// CoreNum5 5 core 910
	CoreNum5 = 5
	// CoreNum10 10 core 910
	CoreNum10 = 10
	// CoreNum6 6 core 910
	CoreNum6 = 6
	// CoreNum12 12 core 910
	CoreNum12 = 12
	// CoreNum30 30 core 910
	CoreNum30 = 30
	// CoreNum20 20 core 910
	CoreNum20 = 20
	// CoreNum25 25 core 910
	CoreNum25 = 25
	// CoreNum24 24 core 910
	CoreNum24 = 24
	// CpuNum14 14 cpu 910
	CpuNum14 = 14
	// CpuNum6 6 cpu 910
	CpuNum6 = 6
	// MapInitNum for map init length.
	MapInitNum = 3
	// Base10 for const 10.
	Base10 = 10
	// BitSize64 for const 64
	BitSize64 = 64
	// MaxSliceNum max slice number
	MaxSliceNum = 128
	// NPUHexKilo for const 1000,volcano frame used.
	NPUHexKilo = 1000
	// CMInitParamKey init param key in scheduler configmap
	CMInitParamKey = "init-params"
	// ModuleAcceleratorType for module mode.
	ModuleAcceleratorType = "module"
	// ServerTypeDual dual card
	ServerTypeDual = "dual"

	// SegmentEnable for VNPU segment enable flag. Default is "false".
	SegmentEnable = "presetVirtualDevice"

	// UseClusterInfoManager for use cluster info manager, default is true
	UseClusterInfoManager = "useClusterInfoManager"
	// ForceEnqueue for force enqueue when npu num in cluster is meet job required , default is true
	ForceEnqueue = "forceEnqueue"
	// SelfMaintainAvailCard for volcano self maintain available card, default is true
	SelfMaintainAvailCard = "self-maintain-available-card"

	// SubHealthyStrategyLabel sub-healthy handle strategy. default is grace exit
	SubHealthyStrategyLabel = "subHealthyStrategy"
	// SubHealthyIgnore ignore sub-healthy
	SubHealthyIgnore = "ignore"
	// SubHealthyGraceExit don't use sub-healthy node and grace exit
	SubHealthyGraceExit = "graceExit"
	// SubHealthyForceExit don't use sub-healthy node and force exit
	SubHealthyForceExit = "forceExit"
	// SubHealthyHotSwitch strategy name of hot switch
	SubHealthyHotSwitch = "hotSwitch"
	// DevInfoNameSpace device-plugin install Namespace
	DevInfoNameSpace = "kube-system"
	// MindXDlNameSpace mindx dl Namespace
	MindXDlNameSpace = "mindx-dl"
	// DevInfoPreName like "mindx-dl-deviceinfo-ubuntu"
	DevInfoPreName = "mindx-dl-deviceinfo-"
	// NodeDCmInfoNamePrefix is for noded to report node healthy state
	NodeDCmInfoNamePrefix = "mindx-dl-nodeinfo-"
	// SwitchCmInfoNamePrefix is the prefix for switch fault configmap
	SwitchCmInfoNamePrefix = "mindx-dl-switchinfo-"
	// NodeHealthyStatusKey  is the key of node healthy status from configmap data of noded and clusterD
	NodeHealthyStatusKey = "NodeHealthyStatus"
	// NodeSubHealthy means there is some fault on the node which is reported by nodeD, but will not immediately
	// make node unhealthy, this status will prevent new task scheduled on this node and reschedule will not consider
	// this node
	NodeSubHealthy = "SubHealthy"
	// NodeUnHealthy is the node unhealthy status reported by nodeD configmap, switch info CM and clusterD,
	// in this case pod will be rescheduling
	NodeUnHealthy = "UnHealthy"
	// NodeHealthyByNodeD is the node healthy status reported by nodeD configmap
	NodeHealthyByNodeD = "Healthy"
	// PreSeparateFaultCode  PreSeparate fault Code
	PreSeparateFaultCode = "PreSeparate"

	// SwitchNodeHealtyStatuskey same with noded there will be healthy subhealthy unhealthy status report by switch info
	SwitchNodeHealtyStatuskey = "NodeStatus"

	// DevInfoCMKey mindx-dl-deviceinfo configmap key
	DevInfoCMKey = "DeviceInfoCfg"
	// NodeInfoCMKey node info configmap key
	NodeInfoCMKey = "NodeInfo"
	// SwitchInfoCmKey is the key of switch info configmap
	SwitchInfoCmKey = "SwitchInfoCfg"
	// RePropertyCacheName rescheduling keyword in init env.cache
	RePropertyCacheName = "re-scheduling"
	// CmCheckCode Check code key
	CmCheckCode = "checkCode"
	// JobRecovery keywords for retain
	JobRecovery = "job-recovery"

	// DeleteOperator informer delete operator
	DeleteOperator = "delete"
	// AddOperator informer add operator
	AddOperator = "add"
	// UpdateOperator informer update operator
	UpdateOperator = "update"

	// CmConsumer who uses these configmap
	CmConsumer = "mx-consumer-volcano"
	// NormalCmConsumer normal who uses these configmap
	NormalCmConsumer = "mx-consumer-cim"
	// CmConsumerValue the value only for true
	CmConsumerValue = "true"
	// ClusterDeviceInfo the name of cluster device info configmap
	ClusterDeviceInfo = "cluster-info-device-"
	// ClusterNodeInfo the name of cluster node info configmap
	ClusterNodeInfo = "cluster-info-node-cm"
	// ClusterSwitchInfo the name of cluster switch info configmap
	ClusterSwitchInfo = "cluster-info-switch-"

	//VersionName version info configmap name
	VersionName = "component-versions"

	// PodPredicateTime set pod PodPredicateTime for using by device-plugin.
	PodPredicateTime = "predicate-time"
	// NodeNotMeetTopologyWarning node not satisfy the schedulable topology warning.
	NodeNotMeetTopologyWarning = "the npus on this node don't satisfy the schedulable topology"
	// ArgumentError argument nil error.
	ArgumentError = "invalid argument"
	// RankIdNotExistError rank id does not exist
	RankIdNotExistError = "rank id does not exist"
	// TopoTreeLabelError topology label does not match config
	TopoTreeLabelError = "topology label does not match config"
	// NPUResourceShortageError node don't have enough idle npu resource, but may be satisfied by eviction
	NPUResourceShortageError = "NPUResourceShortage:"
	// NPUResourceUnavailableError node's all healthy npu chips (including occupied) cannot satisfy the request
	NPUResourceUnavailableError = "NPUResourceUnavailable:"
	// JobKindKey for define the Job kind:ascend-310P, ascend-910
	JobKindKey = "ring-controller.atlas"
	// DistributedJobKey flag for distributed job
	DistributedJobKey = "distributed-job"
	// DistributedJobValue indicate distributed job
	DistributedJobValue = "true"
	// StandaloneJobValue indicate standalone job
	StandaloneJobValue = "false"

	// SuperPodAnnoKey annotation key of super pod
	SuperPodAnnoKey = "sp-block"
	// RackAnnoKey annotation key of rack.
	RackAnnoKey = "ra-block"
	// DistributedInferKey distributed infer
	DistributedInferKey = "distributed"
	// DistributedInferLabel true or false
	DistributedInferLabel = "true"
	// OperatorNameLabelKey pod label key for acjob operator name
	OperatorNameLabelKey = "training.kubeflow.org/operator-name"
)

const (
	// AffScore0 value 0 for scored.
	AffScore0 = iota
	// AffScore1 value 1 for scored.
	AffScore1
	// AffScore2 value 2 for scored.
	AffScore2
	// AffScore3 value 3 for scored.
	AffScore3
	// AffScore4 value 4 for scored.
	AffScore4
	// AffScore5 value 5 for scored.
	AffScore5
	// AffScore6 value 6 for scored.
	AffScore6
	// AffScore7 value 7 for scored.
	AffScore7
	// AffScore8 value 8 for scored.
	AffScore8
	// AffScore15 value 15 for scored.
	AffScore15
)

const (
	// JobNotEnqueue job enqueue failed
	JobNotEnqueue = -1
	// JobEnqueue job enqueue success
	JobEnqueue = 1
	// JobEnqueueSkip skip the judgement of ascend-volcano-plugin in the job enqueue phase
	JobEnqueueSkip = 0
	// PodGroupInqueue the pg Inqueue status
	PodGroupInqueue = "Inqueue"
	// PodGroupPending the pg Pending status
	PodGroupPending = "Pending"
	// PodGroupRunning the pg Running status
	PodGroupRunning = "Running"
	// PodGroupUnknown the pg Unknown status
	PodGroupUnknown = "Unknown"
	// PodGroupUnschedulableType the pg Unschedulable Condition
	PodGroupUnschedulableType = "Unschedulable"
	// EnableFunc enable the function
	EnableFunc = "on"
	// SinglePodTag the tag of single pod rescheduling
	SinglePodTag = "pod-rescheduling"
	// ProcessRecoverEnable the tag of process rescheduling
	ProcessRecoverEnable = "process-recover-enable"
	// ProcessRecoverPause close process recover temporarily
	ProcessRecoverPause = "pause"
	// DpuResourceNameKey node annotation key for DPU resource name, written by dpu-dp
	DpuResourceNameKey = "huawei.com/dpu.resource.name"
	// PodAllocatedDpuResNameKey pod annotation key for the dpu resource names requested
	// by the pod among those registered on the node, written by the scheduler at bind time.
	PodAllocatedDpuResNameKey = "huawei.com/dpu.allocated.resource.name"
	// DPUDevicesAnnoKey pod annotation key for the selected DPU hrn (HcaName)
	// list (comma-separated), written by volcano at bind. The value is the hrn
	// name because docker-runtime consumes it as ASCEND_RDMA_DEVICES.
	DPUDevicesAnnoKey = "huawei.com/dpu"
	// CNINetworksAnnoKey pod annotation key for the multus-style network list
	// (comma-separated "ethName@ethName" entries), written by volcano at bind,
	// one entry per mounted DPU card, consumed by the CNI/runtime mount chain
	CNINetworksAnnoKey = "k8s.v1.cni.cncf.io/networks"
	// DpuFullCardNum indicates the number of DPU cards on a full-card node
	DpuFullCardNum = 8
	// DpuInfoAnnoKey node annotation key for DPU info (serialized DpuInfoCfg), written by volcano from dpu cm
	DpuInfoAnnoKey = "huawei.com/dpu.infos"
	// DpuInfoPreName dpu-dp configmap name prefix, e.g. dpuinfo-<nodeName>
	DpuInfoPreName = "dpuinfo-"
	// ClusterDpuInfo clusterd aggregated dpu configmap name prefix
	ClusterDpuInfo = "cluster-info-dpu-"
	// DpuInfoCMKey dpu info configmap data key
	DpuInfoCMKey = "DpuInfoCfg"
	// NotHandleFault dpu fault level: not handle
	NotHandleFault = "NotHandleFault"
	// SubHealthFault dpu fault level: sub-health
	SubHealthFault = "SubHealthFault"
	// TorAffinityKey the key of tor affinity
	TorAffinityKey = "tor-affinity"
	// LargeModelTag the value of large model
	LargeModelTag = "large-model-schema"
	// NormalSchema the value of normal tor affinity
	NormalSchema         = "normal-schema"
	fillJobMaxNPUTaskNum = 4
	// NullTag the value means not use tor affinity
	NullTag = "null"
	// DevSplitNum device split number
	DevSplitNum = 2
)

const (
	// EnableDequeueAnnoKey pg annotation key, for set whether to enable dequeue for pg
	EnableDequeueAnnoKey = "huawei.com/schedule_enable_dequeue"
	// EnableDequeueOnVal pg annotation value, enable dequeue for pg
	EnableDequeueOnVal = "on"
	// DequeueFrequencyAnnoKey pg annotation key, for count pg dequeue frequency, written by ascend-for-volcano
	DequeueFrequencyAnnoKey = "huawei.com/schedule_dequeue_frequency"
	// EnqueueTimeAnnoKey pg annotation key, for record pg enqueue time, written by ascend-for-volcano
	EnqueueTimeAnnoKey = "huawei.com/schedule_enqueue_time"
	// EnqueueTimeOut enqueue timeout threshold, 5min millisecond timestamp
	EnqueueTimeOut = 5 * 60 * 1000
	// JobOrderHighPriority job order return val, indicating that the former job is sorted before the latter job
	JobOrderHighPriority = -1
	// JobOrderLowPriority job order return val, indicating that the former job is sorted after the latter job
	JobOrderLowPriority = 1
	// JobOrderSamePriority job order return val, indicating that the sorting of two jobs is consistent
	JobOrderSamePriority = 0
)

const (
	// Rank0 default time of pod deleted
	Rank0 = "0"
	// ReplicaTypeKey label key replica-type
	ReplicaTypeKey = "training.kubeflow.org/replica-type"
	// ReplicaTypeValueWorker replica-type label value
	ReplicaTypeValueWorker = "worker"
)

const (
	// SeparateFaultStrategy Separate task
	SeparateFaultStrategy = "Separate"
	// SubHealthFaultStrategy SubHealth task
	SubHealthFaultStrategy = "SubHealth"
	// RelationFault fault type of relation fault
	RelationFault = "RelationFaultSeparate"
)

const (
	// Permit indicates permits job to be pipelined
	Permit = 1
	// Abstain indicates abstains in voting job to be pipelined
	Abstain = 0
	// Reject indicates  rejects job to be pipelined
	Reject = -1
)

const (
	// Namespace check item podName namespace
	Namespace = "namespace"
	// PodName check item podName
	PodName = "podName"
	// PodNameMaxLength pod name max length
	PodNameMaxLength = 253
	// PodNameSpaceMaxLength pod namespace max length
	PodNameSpaceMaxLength = 63
	// PodAnnotationMaxLength pod annotation max data length 1MB
	PodAnnotationMaxLength = 1024 * 1024
	// MaxDevicesNum max device num
	MaxDevicesNum = 100
)

const (
	// AppTypeLabelKey job type label key
	AppTypeLabelKey = "app"
	// ControllerAppType controller app type
	ControllerAppType = "mindie-ms-controller"
	// CoordinatorAppType coordinator app type
	CoordinatorAppType = "mindie-ms-coordinator"
)

// HotSwitch
const (
	// NeedVolcanoOpeKey for volcano
	NeedVolcanoOpeKey = "needVolcanoOpe"
	// OpeTypeDelete operation type delete
	OpeTypeDelete = "delete"
)

// Node label and annotation keys centralized for ascend-for-volcano.
const (
	// NPUServerTypeLabel unified server type label key
	NPUServerTypeLabel = "huawei.com/npu.server.type"

	// NPUBaseDevInfosAnnotation unified base device info annotation key
	NPUBaseDevInfosAnnotation = "huawei.com/npu.base-device-infos"

	// NPUChipNameLabel unified chip name label key
	NPUChipNameLabel = "huawei.com/npu.chip.name"

	// TopoLabelServerId topological label for server id
	TopoLabelServerId = "huawei.com/topotree.serverid"

	// NPUChipProductTypeLabel unified chip product type label key
	NPUChipProductTypeLabel = "huawei.com/npu.chip.product-type"
)

// values for node labels
const (
	// labelSanitizeRegex the regex for sanitizing node labels
	labelSanitizeRegex = `[^A-Za-z0-9\-_. ]`
	// Atlas300IDuoLabel the value of the A300I Duo node label
	Atlas300IDuoLabel = "Atlas 300I Duo"

	// Deprecated: A300IDuoLabel the value of the A300I Duo node label
	A300IDuoLabel = "card-300i-duo"
)

// Node label and annotation keys for soft share dev
const (
	// NPUChipMemoryLabelKey unified npu chip memory label key
	NPUChipMemoryLabelKey = "huawei.com/npu.chip.memory"

	// SchedulerSoftShareDevEnableNodeLabel node label for scheduler soft share dev
	SchedulerSoftShareDevEnableNodeLabel = "huawei.com/scheduler.chip1softsharedev.enable"
)

// Deprecated: Node label and annotation keys centralized for ascend-for-volcano.
const (
	// Deprecated: AcceleratorDeprecated is the old accelerator label key,
	// Not migrated to new prefix; consumers derive chipKind from chip.name. Will be removed in Phase 2.
	AcceleratorDeprecated = "accelerator"

	// Deprecated: ServerTypeDeprecated is the old server type label key,
	// replaced by NPUServerTypeLabel. Will be removed in Phase 2.
	ServerTypeDeprecated = "servertype"

	// Deprecated: AcceleratorTypeKeyDeprecated for selector.
	// Will be removed in Phase 2.
	AcceleratorTypeKeyDeprecated = "accelerator-type"

	// Deprecated: NPUChipMemoryLabelKeyDeprecated is the old npu chip memory label key,
	// replaced by NPUChipMemoryLabelKey. Will be removed in Phase 2.
	NPUChipMemoryLabelKeyDeprecated = "mind-cluster/npu-chip-memory"

	// Deprecated: ServerIndexKeyDeprecated serverIndex key of node annotations for A5,
	// replaced by TopoLabelServerId label. Will be removed in Phase 2.
	ServerIndexKeyDeprecated = "serverIndex"

	// Deprecated: BaseDeviceInfoKeyDeprecated is the old base device info annotation key,
	// replaced by NPUBaseDevInfosAnnotation. Will be removed in Phase 2.
	BaseDeviceInfoKeyDeprecated = "baseDeviceInfos"

	// Deprecated: ChipTypeKeyDeprecated is the old chip name label key,
	// replaced by NPUChipNameLabel. Will be removed in Phase 2.
	ChipTypeKeyDeprecated = "node.kubernetes.io/npu.chip.name"

	// Deprecated: InferCardKeyDeprecated is the old infer card label key,
	// replaced by NPUChipProductTypeLabel. Will be removed in Phase 2.
	InferCardKeyDeprecated = "infer-card-type"
)

var (
	podRegexp = map[string]*regexp.Regexp{
		Namespace: regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`),
		PodName:   regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`),
	}

	// ascend910VirtualDevNameReg matches the trimmed name of a static segmentation
	// 910 vNPU resource, e.g. Ascend910-2c trimmed from huawei.com/Ascend910-2c.
	ascend910VirtualDevNameReg = regexp.MustCompile(Ascend910 + "-([2-6]|8|10|12|16)c")

	// ascend310VirtualDevNameReg matches the trimmed name of a static segmentation
	// 310P vNPU resource, e.g. Ascend310P-1c trimmed from huawei.com/Ascend310P-1c.
	ascend310VirtualDevNameReg = regexp.MustCompile(Ascend310P + "-(1|2|4)c")

	// subHealthyStrategs subHealthy Strategs
	subHealthyStrategs = []string{SubHealthyIgnore, SubHealthyGraceExit, SubHealthyForceExit, SubHealthyHotSwitch}
)

// VTemplate for vNode resource
type VTemplate struct {
	// ChipKind Ascend910/Ascend310P
	ChipKind   string
	AICore     int
	AICPU      int
	DVPPEnable string
}

// VResource resource dimensions
type VResource struct {
	Aicore int
	Aicpu  int
	DVPP   string
}

// Instance is for annotation
type Instance struct { // Instance
	PodName    string   `json:"pod_name"`  // pod Name
	ServerID   string   `json:"server_id"` // serverdId
	ServerIP   string   `json:"server_ip"` // server ip for A5
	HostIp     string   `json:"host_ip"`   // hostIp
	SuperPodId int32    `json:"super_pod_id"`
	RackId     int32    `json:"rack_id"`
	Devices    []Device `json:"devices"`      // dev
	SeverIndex string   `json:"server_index"` // severIndex for A5
}

// Device id for Instcance
type Device struct { // Device
	DeviceID      string `json:"device_id"` // device id
	DeviceIP      string `json:"device_ip"` // device ip
	SuperDeviceID string `json:"super_device_id,omitempty"`
	// rank level info in rank table for A5
	LevelList []RankLevel `json:"levelList,omitempty"`
}

// NpuBaseInfo npu base info
type NpuBaseInfo struct {
	DeviceID      *int32 `json:"DeviceID,omitempty"`
	IP            string
	SuperDeviceID uint32
	// rank level info in rank table for A5
	LevelList []RankLevel `json:"levelList,omitempty"`
}
