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

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/framework/flush"
)

const (
	onceFlusherName   = "npu/once-flusher"
	onceStashStepName = "once-stash"
	onceLandStepName  = "once-land"
)

// filterOnce selects one-time events across all planes.
func filterOnce(input flush.Input) []common.FaultEvent {
	owned := make([]common.FaultEvent, 0, len(input.Events))
	for _, event := range input.Events {
		if event.Assertion == common.AssertionOnce {
			owned = append(owned, event)
		}
	}
	return owned
}

// OnceFlush records one-time faults and queues their removal after reporting.
type OnceFlush struct {
	*flush.BaseFlush
	// pendings holds events for the post-report revoker.
	pendings *PendingRevokes
}

// Compile-time check: the plugin satisfies the Flush-stage contract.
var _ framework.Flusher = (*OnceFlush)(nil)

// NewOnceFlush builds the once flusher over the shared pending store.
func NewOnceFlush(pendings *PendingRevokes) *OnceFlush {
	f := &OnceFlush{pendings: pendings}
	f.BaseFlush = flush.NewBaseFlush(onceFlusherName, []flush.Filter{filterOnce},
		flush.Step{Name: onceStashStepName, Do: f.stashStep},
		flush.Step{Name: onceLandStepName, Do: f.landStep},
	)
	return f
}

func (f *OnceFlush) stashStep(_ context.Context, input flush.Input) error {
	for _, event := range input.Events {
		f.pendings.Add(event)
	}
	return nil
}

func (f *OnceFlush) landStep(_ context.Context, input flush.Input) error {
	for _, event := range input.Events {
		f.LandEvent(input.Devices, event, input.Cycle.Config)
	}
	return nil
}
