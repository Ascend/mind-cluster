// Copyright 2026 Huawei Technologies Co., Ltd.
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

// Package cmprocess contain cm processor
package cmprocess

import (
	"clusterd/pkg/application/silentfault"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/faultdomain/cmmanager"
)

// DpuCenter process dpu cm info and records hardware fault timeline
var DpuCenter *dpuFaultProcessCenter

func init() {
	manager := cmmanager.DpuCenterCmManager
	DpuCenter = &dpuFaultProcessCenter{
		baseFaultCenter: newBaseFaultCenter(manager, constant.DpuProcessType),
	}

	DpuCenter.addProcessors([]constant.FaultProcessor{
		silentfault.FaultRecorderProcessor, // this processor records hardware fault timeline.
	})
}

// dpuFaultProcessCenter
type dpuFaultProcessCenter struct {
	baseFaultCenter[*constant.DpuInfo]
}
