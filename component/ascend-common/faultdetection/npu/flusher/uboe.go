/* Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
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

package flusher

import (
	"context"

	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/framework/flush"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
)

const (
	uboeFlusherName     = "npu/uboe-flusher"
	uboeRecoverStepName = "uboe-event-recover"
	uboeOccurStepName   = "uboe-event-occur"
)

// UboeFlush applies parameter-plane fault events.
type UboeFlush struct {
	*flush.BaseFlush
	pendings *PendingRevokes
}

// Compile-time check: the plugin satisfies the Flush-stage contract.
var _ framework.Flusher = (*UboeFlush)(nil)

// NewUboeFlush binds parameter-plane routing and deferred recovery.
func NewUboeFlush(cfg *config.Config, pendings *PendingRevokes) *UboeFlush {
	f := &UboeFlush{pendings: pendings}
	filter := planeFilter{cfg: cfg, plane: npu.PlaneParameter}
	f.BaseFlush = flush.NewBaseFlush(uboeFlusherName, []flush.Filter{filter.selectEvents},
		flush.Step{Name: uboeRecoverStepName, Do: f.recoverStep},
		flush.Step{Name: uboeOccurStepName, Do: f.occurStep},
	)
	return f
}

func (f *UboeFlush) recoverStep(_ context.Context, input flush.Input) error {
	for _, event := range f.Recover(input.Devices, input.Events) {
		f.pendings.Add(event)
	}
	return nil
}

func (f *UboeFlush) occurStep(_ context.Context, input flush.Input) error {
	f.Occur(input.Devices, input.Events, input.Cycle.Config)
	return nil
}
