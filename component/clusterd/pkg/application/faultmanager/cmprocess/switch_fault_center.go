// Copyright 2024-2026 Huawei Technologies Co., Ltd.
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
	"clusterd/pkg/application/faultmanager/cmprocess/custom"
	"clusterd/pkg/application/faultmanager/cmprocess/preseparate"
	"clusterd/pkg/application/faultmanager/cmprocess/retry"
	"clusterd/pkg/application/silentfault"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/faultdomain/cmmanager"
)

// SwitchCenter process switch cm info
var SwitchCenter *switchFaultProcessCenter

func init() {
	manager := cmmanager.SwitchCenterCmManager
	SwitchCenter = &switchFaultProcessCenter{
		baseFaultCenter: newBaseFaultCenter(manager, constant.SwitchProcessType),
	}
	SwitchCenter.addProcessors([]constant.FaultProcessor{
		custom.CustomProcessor,
		retry.RetryProcessor,
		preseparate.PreSeparateFaultProcessor, // this processor process the preSeparate faults.
		silentfault.FaultRecorderProcessor,    // this processor records hardware fault timeline.
	})
}

type switchFaultProcessCenter struct {
	baseFaultCenter[*constant.SwitchInfo]
}
