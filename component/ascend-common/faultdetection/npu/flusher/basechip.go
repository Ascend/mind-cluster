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

// Package flusher applies NPU fault events to device records and checks recovery evidence.
package flusher

import (
	"context"
	"slices"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/framework/flush"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/config"
)

const (
	chipFlusherName     = "npu/chip-flusher"
	chipRecoverStepName = "chip-recover"
	chipOccurStepName   = "chip-occur"
)

// planeFilter selects events for one configured plane, excluding one-time events.
type planeFilter struct {
	cfg   *config.Config
	plane string
}

func (p planeFilter) selectEvents(input flush.Input) []common.FaultEvent {
	owned := make([]common.FaultEvent, 0, len(input.Events))
	for _, event := range input.Events {
		if event.Assertion == common.AssertionOnce {
			continue
		}
		code, err := npu.ParseFaultCode(event.Code)
		if err == nil && p.cfg.PlaneOf(code) == p.plane {
			owned = append(owned, event)
		}
	}
	return owned
}

// BaseChipFlush applies chip-plane events and checks current codes before recovery.
type BaseChipFlush struct {
	*flush.BaseFlush
	codes adapter.CurrentCodeReader
	// pendings is the shared deferred-recovery store: a recover whose
	// record has not landed yet is cached here for the after-report stage
	// (the DP recoverFaultMap semantics); nil drops the deferral
	pendings *PendingRevokes
}

// Compile-time check: the plugin satisfies the Flush-stage contract.
var _ framework.Flusher = (*BaseChipFlush)(nil)

// NewBaseChipFlush binds chip routing, the code reader and the deferred-recovery store.
func NewBaseChipFlush(cfg *config.Config, codes adapter.CurrentCodeReader,
	pendings *PendingRevokes) *BaseChipFlush {
	f := &BaseChipFlush{codes: codes, pendings: pendings}
	filter := planeFilter{cfg: cfg, plane: npu.PlaneChip}
	f.BaseFlush = flush.NewBaseFlush(chipFlusherName, []flush.Filter{filter.selectEvents},
		flush.Step{Name: chipRecoverStepName, Do: f.recoverStep},
		flush.Step{Name: chipOccurStepName, Do: f.occurStep},
	)
	return f
}

func (f *BaseChipFlush) recoverStep(ctx context.Context, input flush.Input) error {
	recoverable := f.guardedRecovers(ctx, input.Cycle, input.Devices, input.Events)
	for _, event := range f.Recover(input.Devices, recoverable) {
		f.pendings.Add(event)
	}
	return nil
}

func (f *BaseChipFlush) occurStep(_ context.Context, input flush.Input) error {
	f.Occur(input.Devices, input.Events, input.Cycle.Config)
	return nil
}

// guardedRecovers suppresses recovery if a successful code query still includes the code.
// A failed query leaves the recovery event eligible.
func (f *BaseChipFlush) guardedRecovers(ctx context.Context,
	cycle *common.CycleData, devices map[string]*common.DeviceStatus,
	events []common.FaultEvent) []common.FaultEvent {
	kept := make([]common.FaultEvent, 0, len(events))
	for _, event := range events {
		if event.Assertion != common.AssertionRecover {
			continue
		}
		if common.DeviceOf(devices, event) == nil {
			continue
		}
		codes, err := adapter.QueryCurrentCodes(ctx, cycle, f.codes, event.ID)
		if err == nil && slices.ContainsFunc(codes, func(code int64) bool {
			return npu.FormatFaultCode(code) == event.Code
		}) {
			hwlog.RunLog.Infof("%s: source=%s device %s recover of code %s skipped, "+
				"the hardware still reports it", f.Name(), event.Source, event.ID, event.Code)
			continue
		}
		kept = append(kept, event)
	}
	return kept
}
