/*
Copyright 2025-2026 Huawei Technologies Co., Ltd.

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

const (
	// ChipKind is the prefix of npu resource.
	ChipKind = "910"
	// HwPreName is the prefix of npu resource.
	HwPreName           = "huawei.com/"
	NPUUnhealthySuffix  = "-Unhealthy"
	NPUNetworkUnhealthy = "-NetworkUnhealthy"
	// RecoveringSuffix is the annotation suffix carrying the devices that are
	// recovering from a reset.
	RecoveringSuffix = "-Recovering"
	// DeviceFaultCmKeySuffix is the annotation suffix carrying the device fault
	// list (a JSON array of device faults) reported by the fault monitor.
	DeviceFaultCmKeySuffix = "-Fault"
	// NPUCardName for judge npu resource.
	NPUCardName = "huawei.com/npu"
	// NPU910CardName for judge 910 npu resource.
	NPU910CardName = "huawei.com/Ascend910"
	// NPUCarNamePre for getting card number.
	NPUCardNamePre = "npu-"
	// NPU910CardNamePre for getting card number.
	NPU910CardNamePre = "Ascend910-"
	// NPU310PCardName for judge 310P npu resource.
	NPU310PCardName = "huawei.com/Ascend310P"
	// NPU310CardName for judge 310 npu resource.
	NPU310CardName = "huawei.com/Ascend310"
	// NPU310CardNamePre for getting card number.
	NPU310CardNamePre = "Ascend310-"
	// NPU310PCardNamePre for getting card number.
	NPU310PCardNamePre = "Ascend310P-"
	// AscendNPUPodRealUse for NPU pod real use cards.
	AscendNPUPodRealUse = "huawei.com/AscendReal"
	// AscendNPUCore for NPU core num, like 56; Records the chip name that the scheduler assigns to the pod.
	AscendNPUCore = "huawei.com/npu-core"
	// Ascend910bName for judge Ascend910b npu resource.
	Ascend910bName = "huawei.com/Ascend910b"

	// Ascend310P device type 310P
	Ascend310P = "Ascend310P"
	// Ascend310 device type 310
	Ascend310 = "Ascend310"
	// Ascend910 device type 910
	Ascend910 = "Ascend910"
	// Pod910DeviceKey pod annotation key, for generate 910 hccl rank table
	Pod910DeviceKey = "ascend.kubectl.kubernetes.io/ascend-910-configuration"
	// PodNPUDeviceKey pod annotation key, for generate npu hccl rank table
	PodNPUDeviceKey = "ascend.kubectl.kubernetes.io/ascend-npu-configuration"
	// JobKind910Value in ring-controller.atlas.
	JobKind910Value = "ascend-910"
	// JobKind310Value in ring-controller.atlas.
	JobKind310Value = "ascend-310"
	// JobKind310PValue 310p ring controller name
	JobKind310PValue = "ascend-310P"
	// JobKind910BValue 910B ring controller name
	JobKind910BValue = "ascend-910b"
	// JobKindDefaultValue default ring controller name
	JobKindDefaultValue = "huawei.com.npu"
	// Module910bx16AcceleratorType for module mode.
	Module910bx16AcceleratorType = "module-910b-16"
	// Module910bx8AcceleratorType for module mode.
	Module910bx8AcceleratorType = "module-910b-8"
	// Module910A3x16AcceleratorType for module mode.
	Module910A3x16AcceleratorType = "module-a3-16"
	// Module910A3x16SuperPodAcceleratorType for 910A3-SuperPod hardware
	Module910A3x16SuperPodAcceleratorType = "module-a3-16-super-pod"
	// Module910A3x8SuperPodAcceleratorType for 910A3-SuperPod hardware
	Module910A3x8SuperPodAcceleratorType = "module-a3-8-super-pod"
	// Accelerator310Key accelerator key of old infer card
	Accelerator310Key = "npu-310-strategy"
)

// constants for schedule_policy
const (
	// SchedulePolicyAnnoKey annotation key for schedule policy
	SchedulePolicyAnnoKey = "huawei.com/schedule_policy"
	// SchedulePolicyA3x16 schedule policy for a3-16 server
	SchedulePolicyA3x16 = "module-a3-16"
)

const (
	// TopologyAnnoKey key of node npu topology annotation
	TopologyAnnoKey = "huawei.com/npu.topology"
	// ScheduleModeAnnoKey key of job schedule mode
	ScheduleModeAnnoKey = "huawei.com/schedule.mode"
	// DuoKeyLabel type of 310P device
	DuoKeyLabel = "duo"
)

// constants for schedule downgrade
const (
	// SchedulerDowngradeTimeoutAnnoKey key of the job level downgrade window
	// annotation in seconds: -1 disables the downgrade, [1, 86400] is the
	// window length, it wins over the global configuration when valid
	SchedulerDowngradeTimeoutAnnoKey = "huawei.com/scheduler.downgrade.timeout"
	// SchedulerDowngradedAnnoKey key of the observable pod annotation holding the
	// unix timestamp when the downgrade took effect
	SchedulerDowngradedAnnoKey = "huawei.com/scheduler.downgrade.timestamp"
	// SchedulerDowngradedLevelAnnoKey key of the observable pod annotation holding
	// the effective downgraded constraint, the JSON snapshot the policy serialized
	SchedulerDowngradedLevelAnnoKey = "huawei.com/scheduler.downgrade.effected-config"
	// DefaultDowngradedFactor npu number downgrade factor
	DefaultDowngradedFactor = 2
)

// constants for rescheduling grace delete
const (
	// RescheduleGraceOverTimeAnnoKey key of the job level grace delete timeout
	// annotation in seconds. Like other job-level annotations it is merged by
	// getJobAnnotationFromJobInfo: the PodGroup annotation wins and the pod
	// annotation is the fallback. When the job does not configure it, the
	// plugin-level grace-over-time from the volcano-scheduler-configmap is used.
	// Only values in [2, 3600] are accepted.
	RescheduleGraceOverTimeAnnoKey = "huawei.com/recover.grace-over-time"
)

// constants for fault-node tolerance backoff
const (
	// SilentFault is the fault_level of a card reported by the fault monitor as
	// silently faulting: the node stays schedulable but the card is gated by the
	// job's silent-fault tolerance.
	SilentFault = "SilentFault"
	// ToleranceForbidden is the after-time which keeps a time-gated constraint
	// (silent-fault card or pod-error card) withheld forever.
	ToleranceForbidden int64 = -1
	// SilentUnhealthyToleranceAnnoKey annotation key for the silent-fault node
	// tolerance after-time in seconds: 0 allows immediately, -1 never and N
	// allows after the job has been pending N seconds. Jobs without the
	// annotation default to DefaultSilentUnhealthyToleranceAfterTime.
	SilentUnhealthyToleranceAnnoKey = "huawei.com/silent.unhealthy-tolerance.after-time"
	// PodErrorToleranceAnnoKey annotation key for the rescheduled-node tolerance
	// after-time in seconds: it gates the node which caused the last rescheduling
	// of the job, covering every fault that errors the pod (hardware fault included),
	// not only the pod's own failure.
	PodErrorToleranceAnnoKey = "huawei.com/pod.error-tolerance.after-time"
	// DefaultSilentUnhealthyToleranceAfterTime is the default silent-fault node
	// tolerance in seconds: silent-fault cards are withheld for 600 seconds
	// unless the job configures the annotation explicitly.
	DefaultSilentUnhealthyToleranceAfterTime = 600
	// MaxSilentUnhealthyToleranceAfterTime is the upper bound of the silent-fault
	// tolerance after-time in seconds. -1 (ToleranceForbidden) keeps its meaning
	// (withheld forever); any positive value is clamped to this bound.
	MaxSilentUnhealthyToleranceAfterTime int64 = 1800
	// DefaultPodErrorToleranceAfterTime is the default rescheduled-node tolerance
	// in seconds: the node which caused the last rescheduling is withheld for 0
	// seconds.
	DefaultPodErrorToleranceAfterTime = 0
	// MaxPodErrorToleranceAfterTime is the upper bound of the pod-error tolerance
	// after-time in seconds. Pod-error is a temporary backoff, not a permanent
	// forbid, so -1 (ToleranceForbidden) is not allowed; any configured value is
	// clamped to [0, MaxPodErrorToleranceAfterTime]. The pod-error cache also
	// expires entries older than this bound.
	MaxPodErrorToleranceAfterTime int64 = 300
	// SubHealthyToleranceAnnoKey annotation key for the sub-healthy resource
	// tolerance after-time in seconds: 0 allows immediately and N allows after
	// the job has been pending N seconds. Covers sub-healthy npu cards, public
	// fault and switches.
	SubHealthyToleranceAnnoKey = "huawei.com/subhealthy.tolerance.after-time"
	// DefaultSubHealthyToleranceAfterTime is the default sub-healthy tolerance in
	// seconds: sub-healthy resources are withheld for the first 10 pending
	// seconds, then released so jobs without redundant resources still schedule.
	DefaultSubHealthyToleranceAfterTime = 10
	// MaxSubHealthyToleranceAfterTime is the upper bound of the sub-healthy
	// tolerance after-time in seconds. The valid range is [0, MaxSubHealthyToleranceAfterTime] and any
	// configured value is clamped into it.
	MaxSubHealthyToleranceAfterTime int64 = 300
)

// constants for ome inference service
const (
	// OmeInferenceServiceKey indicate this pod belongs to ome inference-service
	OmeInferenceServiceKey = "ome.io/inferenceservice"
)

// constants for MindIE
const (
	// SuperPodFitAnnoKey decide schedule policy of super-pod
	SuperPodFitAnnoKey = "sp-fit"
)

// constants for inference service
const (
	// InferServiceScheduleAnnoKey annotation key to enable inference service affinity scheduling
	InferServiceScheduleAnnoKey = "huawei.com/infer_service_schedule"
	// InferServiceScheduleEnable annotation value to enable inference service affinity scheduling
	InferServiceScheduleEnable = "true"
)

// value of schedule_policy annotation
const (
	Chip1Node2         = "chip1-node2"         // 910a card
	Chip4Node4         = "chip4-node4"         // 910a half
	Chip8Node8         = "chip8-node8"         // 910bx8
	Chip8Node16        = "chip8-node16"        // 910bx16
	Chip2Node16        = "chip2-node16"        // a3x16
	Chip2Node16Sp      = "chip2-node16-sp"     // a3x16-superpod
	Chip2Node8         = "chip2-node8"         // a3x8
	Chip2Node8Sp       = "chip2-node8-sp"      // a3x8-superpod
	Chip4Node8         = "chip4-node8"         // 350-Atlas-4p-8 and 910a module
	Chip4Node16        = "chip4-node16"        // 350-Atlas-4p-16
	Chip1Node8         = "chip1-node8"         // 350-Atlas-8
	Chip1Node16        = "chip1-node16"        // 350-Atlas-16
	Chip8Node8Sp       = "chip8-node8-sp"      // 850-SuperPod-Atlas-8, 8 npu per node
	Chip8Node16Sp      = "chip8-node16-sp"     // 950-SuperPod-Flex, 16 npu per node
	Chip16Node16Sp     = "chip16-node16-sp"    // 960-SuperPod-Flex, 16 npu per node
	Chip8Node8Ra64Sp   = "chip8-node8-ra64-sp" // 950-SuperPod-Atlas-8
	Chip8Node8Ra72Sp   = "chip8-node8-ra72-sp" // 72 NPU per rack, 8 NPU per node
	Chip1ShareShareDev = "chip1-softShareDev"  // soft share dev
	MultiLevel         = "multilevel"          // multiple topology network
)

const (
	// MinAvailableKey decide minAvailable of task
	MinAvailableKey = "huawei.com/schedule_minAvailable"
	// RecoverPolicyPathKey decide recover policy path
	RecoverPolicyPathKey = "huawei.com/recover_policy_path"
	// ReschedulingUpperLimitPod means volcano only rescheduling fault pod rather than super-pod or job
	ReschedulingUpperLimitPod = "pod"
	// ReschedulingUpperLimitJob means volcano only rescheduling fault job
	ReschedulingUpperLimitJob = "job"
	// ReschedulingPodUpgradeToJob means volcano rescheduling fault, and then rescheduling fault Job when pod pending
	ReschedulingPodUpgradeToJob = "pod,job"
)

const (
	// SuperPodRankKey logic SuperPod id annotation key
	SuperPodRankKey = "super-pod-rank"
	// SuperPodIdKey physic SuperPod id annotation key
	SuperPodIdKey = "super-pod-id"
)

const (
	// InvalidResourceRequestReason means the resource request is invalid
	InvalidResourceRequestReason = "InvalidResourceRequest"
	// InvalidArgumentReason means the argument is invalid
	InvalidArgumentReason = "InvalidArgument"
	// NotSupportPolicyReason means the schedule policy is not supported
	NotSupportPolicyReason = "NotSupportPolicy"
	// NotEnoughPodReason means the pod is not enough
	NotEnoughPodReason = "NotEnoughPod"
)

const (
	// JobEnqueueFailedReason means the job is enqueue failed
	JobEnqueueFailedReason = "JobEnqueueFailed"
	// JobValidateFailedReason means the job is validate failed
	JobValidateFailedReason = "JobValidateFailed"
	// NodePredicateFailedReason means the node predicate failed
	NodePredicateFailedReason = "NodePredicateFailed"
	// BatchOrderFailedReason means the batch order failed
	BatchOrderFailedReason = "BatchOrderFailed"
)

// constants for scheduler-share
const (
	// MaxAicoreQuota max aicore quota
	MaxAicoreQuota = 100
	// MaxNodeScoreForSoftShareDev max node score for soft share dev
	MaxNodeScoreForSoftShareDev = 200
	// MinAicoreQuota min aicore quota
	MinAicoreQuota = 1
	// MinHbmQuota min hbm quota
	MinHbmQuota = 1
	// MBPerGB is the number of MB in a GB
	MBPerGB = 1024
	// SoftShareDevCount soft share dev count
	SoftShareDevCount = 100

	// SchedulerSoftShareDevAicoreQuotaKey decide scheduler soft share device aicore quota
	SchedulerSoftShareDevAicoreQuotaKey = "huawei.com/scheduler.softShareDev.aicoreQuota"
	// SchedulerSoftShareDevHbmQuotaKey decide scheduler soft share device hbm quota
	SchedulerSoftShareDevHbmQuotaKey = "huawei.com/scheduler.softShareDev.hbmQuota"
	// SchedulerSoftShareDevPolicyKey decide scheduler soft share device policy
	SchedulerSoftShareDevPolicyKey = "huawei.com/scheduler.softShareDev.policy"
	// SchedulerSoftShareDevVNPUIdKey decide scheduler soft share device vnpu id
	SchedulerSoftShareDevVNPUIdKey = "huawei.com/scheduler.softShareDev.vnpuId"
	// SoftShareDevPolicyFixedShare fixed share
	SoftShareDevPolicyFixedShare = "fixed-share"
	// SoftShareDevPolicyElastic elastic
	SoftShareDevPolicyElastic = "elastic"
	// SoftShareDevPolicyBestEffort best effort
	SoftShareDevPolicyBestEffort = "best-effort"
)

// multi-level scheduling constants
const (
	// AffinityConfig annotation key of multilevel scheduling task-level config
	AffinityConfig = "huawei.com/affinity-config"
	// NodeLevelName resource level for node
	NodeLevelName = "node"
	// JobLevelName task level for job
	JobLevelName = "job"
	// TopoLevelPrefix prefix of task levels
	TopoLevelPrefix = "level"
	// Level1Number task level1 number
	Level1Number = 1
	// MaxLevel max levels for resource tree or task tree
	MaxLevel = 10
	// TopoTreeLabel label key of topotree name
	TopoTreeLabel = "huawei.com/topotree"
	// DefaultTopoTree default topo tree name
	DefaultTopoTree = "default"
	// TaskSpecAnno used in pod annotation when EnableGangScheduling is true
	TaskSpecAnno = "volcano.sh/task-spec"
	// SchedulerType the type of Scheduler for mindspore
	SchedulerType = "scheduler"
	// PodTypeKey pod type annotation key used to identify backup pods in hot-switch
	PodTypeKey = "podType"
	// PodTypeBackup pod type value for backup pods in hot-switch
	PodTypeBackup = "backup"
	// SchedulePluginAnno used in pod annotation when npu-affinity-schedule is needed
	SchedulePluginAnno = "volcano.sh/schedule.plugin"
)

const (
	// PendingTimes max pending sessions before upgrading rescheduling level to job level
	PendingTimes = 12
	// SpPendingTimes max pending sessions before upgrading rescheduling level to logic super-pod
	SpPendingTimes = 6
)

const (
	// ParameterPlaneUnhealthyToleranceAnnoKey annotation key for tolerating parameter plane unhealthy NPU
	ParameterPlaneUnhealthyToleranceAnnoKey = "huawei.com/parameterplane.unhealthy-tolerance"
	// ParameterPlaneUnhealthyToleranceIgnoreValue annotation value for ignoring parameter plane unhealthy NPU
	ParameterPlaneUnhealthyToleranceIgnoreValue = "ignore"
)

const (
	// ProcessRecoverExternalModeKey indicate the pod which is deleted by external platform in the process recover
	ProcessRecoverExternalModeKey = "ProcessRecoverStrategy"
)
