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
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/framework/flush"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/config"
)

const (
	ubFlusherName     = "npu/ub-flusher"
	ubRecoverStepName = "ub-hyperplane-recover"
	ubOccurStepName   = "ub-hyperplane-occur"
	ubWindowStepName  = "ub-hyperplane-window"
)

// UBHyperPlaneFlush applies UB events and feeds the UB observation window.
type UBHyperPlaneFlush struct {
	*flush.BaseFlush
	ports adapter.PortDownReader
	// pendings is the shared deferred-recovery store: a recover whose
	// record has not landed yet is cached here for the after-report stage
	// (the DP handleA950HyperPlaneFaultRecover recoverFaultMap branch);
	// nil drops the deferral
	pendings *PendingRevokes
	// window is the shared observation-window machine — the flusher only
	// feeds its event-driven transitions; every closure happens in the
	// correlate (the cluster-view early closure and the clock-driven
	// timeout); nil drops the machine
	window *UBCycleWindow
}

// Compile-time check: the plugin satisfies the Flush-stage contract.
var _ framework.Flusher = (*UBHyperPlaneFlush)(nil)

// NewUBHyperPlaneFlush binds UB routing, the port reader and shared recovery state.
func NewUBHyperPlaneFlush(cfg *config.Config, ports adapter.PortDownReader,
	pendings *PendingRevokes, window *UBCycleWindow) *UBHyperPlaneFlush {
	f := &UBHyperPlaneFlush{ports: ports, pendings: pendings, window: window}
	filter := planeFilter{cfg: cfg, plane: npu.PlaneHyperPlane}
	f.BaseFlush = flush.NewBaseFlush(ubFlusherName, []flush.Filter{filter.selectEvents},
		flush.Step{Name: ubRecoverStepName, Do: f.recoverStep},
		flush.Step{Name: ubOccurStepName, Do: f.occurStep},
		flush.Step{Name: ubWindowStepName, Do: f.windowStep},
	)
	return f
}

func (f *UBHyperPlaneFlush) recoverStep(ctx context.Context, input flush.Input) error {
	recoverable := f.guardedRecovers(ctx, input.Cycle, input.Devices, input.Events)
	for _, event := range f.Recover(input.Devices, recoverable) {
		f.pendings.Add(event)
	}
	return nil
}

func (f *UBHyperPlaneFlush) occurStep(_ context.Context, input flush.Input) error {
	f.Occur(input.Devices, input.Events, input.Cycle.Config)
	return nil
}

// windowStep uses every event owned by the UB flusher, including blocked recoveries.
func (f *UBHyperPlaneFlush) windowStep(_ context.Context, input flush.Input) error {
	f.applyWindow(input.Events)
	return nil
}

// applyWindow opens or switches the UB window from the assertions in the batch.
func (f *UBHyperPlaneFlush) applyWindow(events []common.FaultEvent) {
	if f.window == nil {
		return
	}
	var hasOccur, hasRecover bool
	for _, event := range events {
		switch event.Assertion {
		case common.AssertionOccur:
			hasOccur = true
		case common.AssertionRecover:
			hasRecover = true
		}
	}
	f.window.Transition(hasOccur, hasRecover, time.Now().UnixMilli())
}

// guardedRecovers allows recovery only when a successful query shows zero UB ports down.
func (f *UBHyperPlaneFlush) guardedRecovers(ctx context.Context,
	cycle *common.CycleData, devices map[string]*common.DeviceStatus, events []common.FaultEvent) []common.FaultEvent {
	kept := make([]common.FaultEvent, 0, len(events))
	for _, event := range events {
		if event.Assertion != common.AssertionRecover {
			continue
		}
		if common.DeviceOf(devices, event) == nil {
			continue
		}
		ports, err := adapter.QueryPortDownCounts(ctx, cycle, f.ports, event.ID)
		if err != nil {
			continue
		}
		if ports.UBDownCnt != 0 {
			hwlog.RunLog.Infof("%s: source=%s device %s recover of code %s skipped, "+
				"%d ub ports still down", f.Name(), event.Source, event.ID, event.Code, ports.UBDownCnt)
			continue
		}
		kept = append(kept, event)
	}
	return kept
}
