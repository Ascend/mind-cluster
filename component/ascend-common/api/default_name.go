// Copyright 2025 Huawei Technologies Co., Ltd.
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

// Package api common brand moniker
package api

// common
const (
	// Pod910DeviceAnno annotation value is for generating 910 hccl rank table
	Pod910DeviceAnno = "ascend.kubectl.kubernetes.io/ascend-910-configuration"
	// PodNPUDeviceAnno annotation value is for generating npu hccl rank table
	PodNPUDeviceAnno = "ascend.kubectl.kubernetes.io/ascend-npu-configuration"
	// ResourceNamePrefix pre resource name
	ResourceNamePrefix = "huawei.com/"
	// PodRealAlloc pod annotation key, means pod real mount device
	PodRealAlloc = "AscendReal"

	// PodAnnotationAscendReal pod annotation ascend real
	PodAnnotationAscendReal = "huawei.com/AscendReal"

	// Ascend brand name
	Ascend = "Ascend"
	// AscendJob job kind is AscendJob
	AscendJob = "AscendJob"
	// AscendJobsLowerCase for ascend jobs lowercase
	AscendJobsLowerCase = "ascendjobs"

	// AscendOperator ascend-Operator
	AscendOperator = "ascend-Operator"

	// HuaweiNPU huawei npu resource name
	HuaweiNPU = "huawei.com/npu"
	// HuaweiNPUCore huawei npu-core resource name for dynamic segmentation
	HuaweiNPUCore = "huawei.com/npu-core"
	// NPULowerCase npu
	NPULowerCase = "npu"
	// AscendMinuxPrefix name prefix of ascend chip
	AscendMinuxPrefix = "npu-"
)

// common 910
const (
	// Ascend910 for 910 chip
	Ascend910 = "Ascend910"
	// Ascend910Lowercase for 910 chip lowercase
	Ascend910Lowercase = "ascend910"
	// HuaweiAscend910 ascend 910 chip with prefix
	HuaweiAscend910 = "huawei.com/Ascend910"
	// Ascend910MinuxPrefix name prefix of ascend 910 chip
	Ascend910MinuxPrefix = "Ascend910-"
	// Ascend910MinuxCase minus type of ascend 910 chip
	Ascend910MinuxCase = "ascend-910"
	// Ascend910No 910 chip number
	Ascend910No = "910"
)

// common 910 A1
const (
	// Ascend910A ascend 910A chip
	Ascend910A = "Ascend910"
	// Ascend910APattern regular expression for 910A
	Ascend910APattern = `^910`
)

// common 910 A2
const (
	// Ascend910B ascend 910B chip
	Ascend910B = "Ascend910B"
	// Ascend910BPattern regular expression for 910B
	Ascend910BPattern = `^(910B\d{1}|A2G\d{1})`
)

// common 910 A3
const (
	// Ascend910A3 ascend Ascend910A3 chip
	Ascend910A3 = "Ascend910A3"
)

// common 310
const (
	// Ascend310 ascend 310 chip
	Ascend310 = "Ascend310"
	// Ascend310Lowercase ascend 310 chip lowercase
	Ascend310Lowercase = "ascend310"
	// Ascend310No 310 chip number
	Ascend310No = "310"
	// HuaweiAscend310 ascend 310 chip with prefix
	HuaweiAscend310 = "huawei.com/Ascend310"
	// Ascend310MinuxPrefix name prefix of ascend 310 chip
	Ascend310MinuxPrefix = "Ascend310-"
)

// common 310B
const (
	// Ascend310B ascend 310B chip
	Ascend310B = "Ascend310B"
	// Ascend310BNo 310B chip number
	Ascend310BNo = "310B"
)

// common 310P
const (
	// Ascend310P ascend 310P chip
	Ascend310P = "Ascend310P"
	// Ascend310PLowercase ascend 310P chip lowercase
	Ascend310PLowercase = "ascend310P"
	// Ascend310PNo 310P chip number
	Ascend310PNo = "310P"
	// Ascend310PPattern regular expression for 310P
	Ascend310PPattern = `^(310P\d{0,1}|I2\d{0,1})`
	// HuaweiAscend310P ascend 310P chip with prefix
	HuaweiAscend310P = "huawei.com/Ascend310P"
	// Ascend310PMinuxPrefix name prefix of ascend 310P chip
	Ascend310PMinuxPrefix = "Ascend310P-"
)

// accelerator label values
const (
	// Accelerator910Label accelerator label value for 910/910B/910A3
	Accelerator910Label = "huawei-Ascend910"
	// Accelerator310Label accelerator label value for 310
	Accelerator310Label = "huawei-Ascend310"
	// Accelerator310PLabel accelerator label value for 310P
	Accelerator310PLabel = "huawei-Ascend310P"
	// AcceleratorNPULabel accelerator label value for A5 and other npu
	AcceleratorNPULabel = "huawei-npu"
)

// device plugin
const (
	// Use310PMixedInsert use 310P Mixed insert
	Use310PMixedInsert = "use310PMixedInsert"
	// Ascend310PMix dp use310PMixedInsert parameter usage
	Ascend310PMix = "ascend310P-V, ascend310P-VPro, ascend310P-IPro"
	// A300IA2Label the value of the A300I A2 node label
	A300IA2Label = "card-910b-infer"
	// Atlas300IDuo for hot reset function, sync chip healthy state
	Atlas300IDuo = "Atlas 300I Duo"
	// A300IDuoLabel the value of the A300I Duo node label
	A300IDuoLabel = "card-300i-duo"
	// UseAscendDocker UseAscendDocker parameter
	UseAscendDocker = "useAscendDocker"
)

// docker runtime
const (
	// AscendDockerRuntime ascend-docker-runtime
	AscendDockerRuntime = "ascend-docker-runtime"
	// AscendDockerHook ascend-docker-hook
	AscendDockerHook = "ascend-docker-hook"
	// AscendDockerDestroy ascend-docker-destroy
	AscendDockerDestroy = "ascend-docker-destroy"
	// AscendDockerCli ascend-docker-cli
	AscendDockerCli = "ascend-docker-cli"

	// AscendDockerRuntimeEnv env variable
	AscendDockerRuntimeEnv = "ASCEND_DOCKER_RUNTIME"
	// AscendVisibleDevicesEnv env variable
	AscendVisibleDevicesEnv = "ASCEND_VISIBLE_DEVICES"
	// AscendRdmaDevicesEnv selects RDMA HCAs by their sysfs names.
	// Request devices by full HCA name and parse them independently of NPU indices.
	AscendRdmaDevicesEnv = "ASCEND_RDMA_DEVICES"
	// AscendRuntimeOptionsEnv env variable
	AscendRuntimeOptionsEnv = "ASCEND_RUNTIME_OPTIONS"
	// AscendRuntimeMountsEnv env variable
	AscendRuntimeMountsEnv = "ASCEND_RUNTIME_MOUNTS"
	// AscendAllowLinkEnv env variable
	AscendAllowLinkEnv = "ASCEND_ALLOW_LINK"
	// AscendUBDrvMountEnv env variable, set to True or empty to mount UB driver files
	AscendUBDrvMountEnv = "ASCEND_UB_DRV_MOUNT"
	// EnableUBDrvMount enable UB driver mount
	EnableUBDrvMount = "True"
	// DisableUBDrvMount disable UB driver mount
	DisableUBDrvMount = "False"
	// AscendVnpuSpescEnv env variable
	AscendVnpuSpescEnv = "ASCEND_VNPU_SPECS"

	// RunTimeLogDir dir path of runtime
	RunTimeLogDir = "/var/log/ascend-docker-runtime/"
	// HookRunLogPath run log path of hook
	HookRunLogPath = "/var/log/ascend-docker-runtime/hook-run.log"
	// InstallHelperRunLogPath run log path of install helper
	InstallHelperRunLogPath = "/var/log/ascend-docker-runtime/install-helper-run.log"
	// RunTimeRunLogPath run log path of runtime
	RunTimeRunLogPath = "/var/log/ascend-docker-runtime/runtime-run.log"

	// RunTimeDConfigPath config path
	RunTimeDConfigPath = "/etc/ascend-docker-runtime.d"
)

// npu exporter
const (
	// DevicePathPattern device path pattern
	DevicePathPattern = `^/dev/davinci\d+$`
	// HccsBWProfilingTimeStr  preset parameter name
	HccsBWProfilingTimeStr = "hccsBWProfilingTime"
	// Hccs log options domain value
	Hccs = "hccs"
	// Prefix pre statistic info
	Prefix = "npu_chip_info_hccs_statistic_info_"
	// BwPrefix pre bandwidth info
	BwPrefix = "npu_chip_info_hccs_bandwidth_info_"
	// AscendDeviceInfo
	AscendDeviceInfo = "ASCEND_VISIBLE_DEVICES"

	MetricsPrefix = "npu_chip_info_"
)

// main board identifiers
const (
	// Atlas3501PMainBoardID board id of Atlas350 MainBoard
	Atlas3501PMainBoardID = 0x68
	// Atlas3502PMainBoardID board id of Atlas350 2P MainBoard
	Atlas3502PMainBoardID = 0x6b
	// Atlas3504PMainBoardID board id of Atlas350 4P MainBoard
	Atlas3504PMainBoardID = 0x6c
	// Atlas950MainBoardID board id of Atlas950 1D MainBoard
	Atlas950MainBoardID = 0x07
	// Atlas9501DMainBoardID board id of Atlas950 1D MainBoard
	Atlas9501DMainBoardID = 0x03
	// Atlas850MainBoardID board id of Atlas850 Server MainBoard
	Atlas850MainBoardID = 0x23
	// Atlas850MainBoardID2 board id of Atlas850 Server MainBoard
	Atlas850MainBoardID2 = 0x25
	// Atlas850MainBoardID3 board id of Atlas850 Server MainBoard
	Atlas850MainBoardID3 = 0x27
	// UbxMainBoardID board id of UBX training card MainBoard
	UbxMainBoardID = 0x44
	// Atlas950FlexMainBoardID1 board id of PC168P training card MainBoard
	Atlas950FlexMainBoardID1 = 0x2d
	// Atlas950FlexMainBoardID2 board id of PC168P training card MainBoard
	Atlas950FlexMainBoardID2 = 0x2f
)

const (
	// AscendJobKind is the kind name
	AscendJobKind = "AscendJob"
	// DefaultContainerName the default container name for AscendJob.
	DefaultContainerName = "ascend"
	// DefaultPortName is name of the port used to communicate between other process.
	DefaultPortName = "ascendjob-port"
	// ControllerName is the name of controller,used in log.
	ControllerName = "ascendjob-controller"
	// OperatorName name of operator
	OperatorName = "ascend-operator"
	// LogModuleName name of log module
	LogModuleName = "hwlog"
	// OperatorLogFilePath Operator log file name
	OperatorLogFilePath = "/var/log/mindx-dl/ascend-operator/ascend-operator.log"
)

// ascend-dynamic-resource-allocation
const (
	// DefaultLogFile is the legacy default log file path of the DRA component.
	// Deprecated: the NPU DRA plugin uses its own default log path; this
	// constant is retained for API compatibility.
	DefaultLogFile = "/var/log/mindx-dl/ascend-dra/ascend-dra.log"
	// DefaultCDIProviderDir is the default CDI provider config directory.
	DefaultCDIProviderDir = ""
)
