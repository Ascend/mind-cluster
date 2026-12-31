/*
 * Copyright 2026 Huawei Technologies Co., Ltd.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package consts

import "os"

// Driver related constants.
const (
	// DriverPluginCheckpointFile is the checkpoint file name for the DRA plugin.
	DriverPluginCheckpointFile = "checkpoint.json"
	// DriverName is the DRA driver name registered with kubelet.
	DriverName = "npu.huawei.com"
	// DefaultNPULogFile is the default log file path of the NPU kubelet plugin.
	DefaultNPULogFile = "/var/log/mindx-dl/ascend-dra/npu-kubelet-plugin.log"
	// DefaultCDIRoot is the default directory where CDI spec files are generated.
	DefaultCDIRoot = "/var/run/cdi"
	// NPUNamePrefix is the unified prefix for DeviceName across all generations.
	// The full name is formatted as "<NPUNamePrefix>-<phyID>" (e.g. "npu-0").
	NPUNamePrefix = "npu"
	// PhysicalNPUDeviceKind identifies a complete physical NPU in DRA metadata.
	PhysicalNPUDeviceKind = "physical-npu"
	// StaticVNPUDeviceKind identifies a pre-created static vNPU in DRA metadata and device names.
	StaticVNPUDeviceKind = "static-vnpu"
	// DynamicVNPUDeviceKind identifies a claim-scoped vNPU created by DRA.
	DynamicVNPUDeviceKind = "dynamic-vnpu"
	// AttrDeviceKind is the ResourceSlice attribute key carrying the device
	// kind. The startup publish and the fault republish must write the same
	// key, so both take it from here instead of repeating the literal.
	AttrDeviceKind = "deviceKind"
	// Hardware resource attributes; memory is measured in MB.
	AICoreNum  = "aiCoreNum"
	AICpuNum   = "aiCpuNum"
	MemorySize = "memory"
	// AttrChipHealth is the device attribute carrying the chip-dimension
	// health conclusion (Healthy / Unhealthy); DeviceClass CEL filters on
	// it (e.g. npu-chip-healthy.huawei.com).
	AttrChipHealth = "chipHealth"
	// AttrNetworkHealth is the device attribute carrying the
	// network-dimension health conclusion (Healthy / Unhealthy);
	// DeviceClass CEL filters on it (e.g. npu-all-healthy.huawei.com).
	AttrNetworkHealth = "networkHealth"
	// HealthDimensionChip is the chip health-dimension key of the fault
	// frame report.
	HealthDimensionChip = "chip"
	// HealthDimensionNetwork is the network health-dimension key of the
	// fault frame report.
	HealthDimensionNetwork = "network"
	// FaultTypeCard is the chip or UB hyper-plane fault classification
	// carried by the fault-detail annotation.
	FaultTypeCard = "CardUnhealthy"
	// FaultTypeNetwork is the parameter-plane fault classification carried
	// by the fault-detail annotation.
	FaultTypeNetwork = "CardNetworkUnhealthy"
	// AttrFaultInfo names the fault information attribute.
	AttrFaultInfo = "faultInfo"
)

// Node annotation related constants.
const (
	// AnnotationNpuUnhealthy is the node annotation carrying the
	// comma-joined device names whose chip health dimension concluded
	// Unhealthy (huawei.com/npu.unhealthy = "npu-2,npu-4"); an empty
	// value overwrites a stale list away.
	AnnotationNpuUnhealthy = "huawei.com/npu.unhealthy"
	// AnnotationNpuFault carries active fault details grouped by device and fault type.
	AnnotationNpuFault = "huawei.com/npu.fault"
)

// Path and Environment related constants.
const (
	// DefaultDirMode is the default permission for created directories.
	DefaultDirMode = os.FileMode(0750)
	// NodeNameEnv is the environment variable holding the node name.
	NodeNameEnv = "NODE_NAME"
)

// KubeClientConfig related constants.
const (
	// DefaultKubeAPIQPS is the default QPS for Kubernetes API client.
	DefaultKubeAPIQPS = 5
	// DefaultKubeAPIBurst is the default burst for Kubernetes API client.
	DefaultKubeAPIBurst = 10
)

// Log related constants.
const (
	// DefaultLogMaxAge is the default maximum number of days for backup log files.
	DefaultLogMaxAge = 7
	// DefaultLogLevel is the default log level.
	DefaultLogLevel = 0
)
