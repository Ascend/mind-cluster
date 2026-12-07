/*
 * Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at

 * http://www.apache.org/licenses/LICENSE-2.0

 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package driver

import (
	"context"
	"time"

	"ascend-common/common-utils/hwlog"
)

// FaultRepublishPeriod is the publish tick of the version queue: the
// publisher consumes at most one queued version per tick, capping the
// ResourceSlice write amplification at one republish per second.
const FaultRepublishPeriod = time.Second

// FaultPublishSource selects the next read-only view to publish.
// A nil view means there is nothing to publish on this tick.
type FaultPublishSource interface {
	NextView() *FaultView
}

type dequeueFaultView func() *FaultView

func (dequeue dequeueFaultView) NextView() *FaultView { return dequeue() }

// FaultPublisher attempts to publish one view from its source per tick.
type FaultPublisher struct {
	source  FaultPublishSource
	publish func(context.Context, *FaultView) error
	period  time.Duration
}

// NewFaultPublisher wires the view source and the publish callback.
func NewFaultPublisher(source FaultPublishSource,
	publish func(context.Context, *FaultView) error, period time.Duration) *FaultPublisher {
	return &FaultPublisher{source: source, publish: publish, period: period}
}

// Run loops until ctx is cancelled; the caller owns the goroutine.
func (fp *FaultPublisher) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if view := fp.source.NextView(); view != nil {
			if err := fp.publish(ctx, view); err != nil {
				hwlog.RunLog.Errorf("fault-driven publish of epoch=%d version=%d failed: %v",
					view.Epoch, view.Version, err)
			}
		}
		if !faultSleep(ctx, fp.period) {
			return
		}
	}
}
