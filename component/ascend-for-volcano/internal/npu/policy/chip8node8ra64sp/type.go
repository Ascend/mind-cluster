/* Copyright 2025 Huawei Technologies Co., Ltd.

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

// Package chip8node8ra64sp for any struct used in a5
package chip8node8ra64sp

import (
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/npu/base"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

type chip8node8ra64sp struct {
	base.NPUHandler
	jobParams
	uBMemParams
	isSoftSuperPodAffinity bool
	isInferServiceJob      bool
	inferServiceID         string
	// the chain to find the next strategy
	nextStrategyChain map[strategyKey]strategyKey
	rackNodeNum       int
}

type strategyKey string

// the enum of strategyKey
const (
	// RackSchedule the rack schedule strategy selecting nodes in one rack
	RackSchedule = "RackSchedule"
	// UBMemSchedule the schedule strategy in on ubmem
	UBMemSchedule = "UBMemSchedule"
	// SuperPodSchedule the superPod schedule strategy selecting nodes in one superPod
	SuperPodSchedule = "SuperPodSchedule"
	// MulSuperPodsSchedule the multiple superPod schedule strategy selecting nodes in multiple superPods
	MulSuperPodsSchedule = "MultiSuperPodsSchedule"
	// InferServiceSchedule the inference service affinity schedule strategy
	InferServiceSchedule strategyKey = "InferServiceSchedule"
)

type inferServiceRackInfo struct {
	rackID     int32
	superPodID int32
	freeNodes  int
}

type inferServiceSPInfo struct {
	superPodID  int32
	idleRackNum int
	freeNodeNum int
}

type jobParams struct {
	spBlock           int // node num
	tpBlock           int // node num
	configuredSpBlock int // node num
	configuredRaBlock int // node num,raBlock is same as tpBlock
	totalCount        int
	netUnhealthyKey   string
	faultNPUKey       string
}

type superPodsInfo struct {
	superPodTable superPodOrderTable
	spCount       int
}

type superPodOrderTable = [][][]superPod

// sample node base info record each NPUNode but more sample
type nodeBaseInfo struct {
	name       string
	superPodID int32
	rackID     int32
	ubMemID    int32
}

type superPod = map[string]nodeBaseInfo

type jobCheckerFunc func() *api.ValidateResult

type nodeCheckerFunc func(*api.TaskInfo, plugin.NPUNode) error

type rackNpuTopType [rackNodeNum9][nodeNPUNum]bool

type uBMemParams struct {
	isUBMemScene bool
	uBMemRackNum int
}

const (
	// SuperPodAnnoKey the key of sp-block
	SuperPodAnnoKey = "sp-block"
	// SuperPodx8 the real label of a5 node
	SuperPodx8 = "900SuperPod-npu-8"
	// SuperPodx8SchedulerName maxNodeNPUNum is 8
	SuperPodx8SchedulerName  = util.HwPreName + util.Ascend910 + SuperPodx8
	superPodAffinity         = "super-pod-affinity"
	softRequire              = "soft"
	SchedulePolicy8Px8Ra64Sp = "8p-8-ra64-sp"
	SchedulePolicy8Px8Ra72Sp = "8p-8-ra72-sp"
)
