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

package driver

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// FaultRetryBaseBackoff is the initial delay before re-opening the fault
// Watch after a failed subscription attempt; it doubles on consecutive
// failures.
const FaultRetryBaseBackoff = 100 * time.Millisecond

// FaultRetryMaxBackoff caps the backoff growth of consecutive failed
// fault-watch subscription attempts.
const FaultRetryMaxBackoff = 5 * time.Second

// FaultQueueCapacity limits the publish FIFO. An overflow drops the oldest view.
const FaultQueueCapacity = 16

// FaultView is an immutable frame indexed by device logic ID with a chip-unhealthy set.
type FaultView struct {
	// Epoch and Version are the frame coordinates the view was built from
	Epoch   uint64
	Version uint64
	// Reports holds every device report of the frame, keyed by device
	// logic ID
	Reports map[string]common.DeviceFaultReport
	// unhealthy holds the logic IDs whose chip health dimension concluded
	// Unhealthy (the npu.unhealthy annotation vocabulary)
	unhealthy map[string]struct{}
}

// Unhealthy reports whether a logic ID has an unhealthy chip verdict in this view.
func (v *FaultView) Unhealthy(logicID string) bool {
	_, ok := v.unhealthy[logicID]
	return ok
}

// Report returns the report for a logic ID, or nil if the device is absent.
func (v *FaultView) Report(logicID string) *common.DeviceFaultReport {
	report, ok := v.Reports[logicID]
	if !ok {
		return nil
	}
	return &report
}

// Health returns the verdict for a logic ID and dimension, defaulting to Healthy.
func (v *FaultView) Health(logicID, dimension string) string {
	report, ok := v.Reports[logicID]
	if !ok {
		return common.HealthHealthy
	}
	health, ok := report.Health[dimension]
	if !ok {
		return common.HealthHealthy
	}
	return health
}

func (v *FaultView) getChipAndNetworkHealthByLogicID(logicID int32) (chip, network string) {
	key := strconv.FormatInt(int64(logicID), 10)
	return v.Health(key, consts.HealthDimensionChip), v.Health(key, consts.HealthDimensionNetwork)
}

// FaultAccess consumes full frames, replaces the latest view and queues views in order.
// Latest, Dequeue and Dropped are safe for concurrent use.
type FaultAccess struct {
	client common.FaultDetectionClient
	// cacheMu protects the latest view.
	cacheMu sync.RWMutex
	cache   *FaultView
	// queueMu protects the bounded FIFO.
	queueMu sync.Mutex
	queue   []*FaultView
	// dropped counts views discarded on queue overflow.
	dropped atomic.Uint64
}

// NewFaultAccess creates a fault frame consumer.
func NewFaultAccess(client common.FaultDetectionClient) *FaultAccess {
	return &FaultAccess{client: client}
}

// Latest returns the newest consumed view, or nil before any frame arrives.
func (fa *FaultAccess) Latest() *FaultView {
	fa.cacheMu.RLock()
	defer fa.cacheMu.RUnlock()
	return fa.cache
}

// Dequeue removes the oldest queued view, or returns nil if the queue is empty.
func (fa *FaultAccess) Dequeue() *FaultView {
	fa.queueMu.Lock()
	defer fa.queueMu.Unlock()
	if len(fa.queue) == 0 {
		return nil
	}
	view := fa.queue[0]
	fa.queue[0] = nil // release the reference held by the backing array
	fa.queue = fa.queue[1:]
	return view
}

// Dropped reports how many versions were dropped from a full queue.
func (fa *FaultAccess) Dropped() uint64 {
	return fa.dropped.Load()
}

// Consume watches and stores frames until ctx is canceled. If a stream ends,
// it opens a new watch without a cursor. Failed watch attempts back off.
func (fa *FaultAccess) Consume(ctx context.Context) {
	backoff := FaultRetryBaseBackoff
	for ctx.Err() == nil {
		stream, err := fa.client.Watch(ctx, nil)
		if err != nil {
			hwlog.RunLog.Errorf("open fault watch failed: %v, retry in %s",
				err, backoff)
			if !faultSleep(ctx, backoff) {
				return
			}
			backoff = faultNextBackoff(backoff)
			continue
		}
		backoff = FaultRetryBaseBackoff
		if fa.drain(ctx, stream) {
			stream.Close()
			return // ctx cancelled: shutdown, not a failure
		}
		stream.Close() // stream ended: degrade by resubscribing
		if !faultSleep(ctx, backoff) {
			return
		}
		backoff = faultNextBackoff(backoff)
	}
}

// drain stores all frames until the stream ends and reports whether ctx was canceled.
func (fa *FaultAccess) drain(ctx context.Context,
	stream common.FrameStream) (ctxDone bool) {
	for {
		batch, err := stream.Next(ctx)
		if err == nil {
			for i := range batch.Frames {
				fa.store(batch.Frames[i])
			}
			continue
		}
		if ctx.Err() != nil {
			return true
		}
		hwlog.RunLog.Warnf("fault stream ended: %v, resubscribing", err)
		return false
	}
}

// store replaces the latest view and enqueues the view for publication.
func (fa *FaultAccess) store(frame common.Frame) {
	view := newFaultView(frame)
	fa.cacheMu.Lock()
	fa.cache = view
	fa.cacheMu.Unlock()
	fa.enqueue(view)
}

// enqueue appends a view and drops and counts the oldest view when full.
func (fa *FaultAccess) enqueue(view *FaultView) {
	fa.queueMu.Lock()
	defer fa.queueMu.Unlock()
	if len(fa.queue) >= FaultQueueCapacity {
		fa.queue[0] = nil
		fa.queue = fa.queue[1:]
		fa.dropped.Add(1)
		hwlog.RunLog.Warnf("fault version queue full (cap=%d), "+
			"dropped the oldest unpublished version", FaultQueueCapacity)
	}
	fa.queue = append(fa.queue, view)
}

// newFaultView indexes reports by logic ID and records devices with unhealthy chip verdicts.
func newFaultView(frame common.Frame) *FaultView {
	view := &FaultView{
		Epoch:   frame.Epoch,
		Version: frame.Version,
		Reports: make(map[string]common.DeviceFaultReport, len(frame.Devices)),
	}
	for _, report := range frame.Devices {
		view.Reports[report.DeviceID] = report
		if report.Health[consts.HealthDimensionChip] == common.HealthUnhealthy {
			if view.unhealthy == nil {
				view.unhealthy = make(map[string]struct{})
			}
			view.unhealthy[report.DeviceID] = struct{}{}
		}
	}
	return view
}

// faultNextBackoff doubles the backoff up to FaultRetryMaxBackoff.
func faultNextBackoff(backoff time.Duration) time.Duration {
	next := backoff * 2
	if next > FaultRetryMaxBackoff {
		return FaultRetryMaxBackoff
	}
	return next
}

// faultSleep waits for the given backoff or ctx cancellation; it reports
// whether the full wait completed.
func faultSleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}
