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

// Package collect implements the NPU subscription and proactive fault sources.
package collect

import (
	"sync"
	"sync/atomic"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	subscribe "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/npu"
)

const resetDevicesKey = "npu/reset-devices"

// DcmiEventSource adds NPU control notifications to the shared subscription.
type DcmiEventSource struct {
	*subscribe.SubscriptionSource
	notifier      subscribe.SubscriptionQueueNotifier
	resetMu       sync.Mutex
	pendingResets map[string]bool
	dropped       atomic.Int64
}

// Compile-time check: the NPU wiring satisfies the framework hook
// contracts (one object, both hooks).
var (
	_ subscribe.SubscriptionInterceptor  = (*DcmiEventSource)(nil)
	_ subscribe.SubscriptionDropObserver = (*DcmiEventSource)(nil)
)

// NewDcmiEventSource installs the NPU hooks and attempts to subscribe to DCMI events.
func NewDcmiEventSource(sub subscribe.FaultEventSubscriber,
	cfg *subscribe.SubscribeConfig, notifier subscribe.SubscriptionQueueNotifier,
	opts ...subscribe.SubscriptionOption) *DcmiEventSource {
	s := &DcmiEventSource{notifier: notifier}
	options := append([]subscribe.SubscriptionOption{subscribe.WithConfig(cfg), subscribe.WithLogName(npu.DcmiSubscriptionLogName)}, opts...)
	options = append(options, subscribe.WithInterceptor(s), subscribe.WithDropObserver(s), subscribe.WithQueueNotifier(notifier))
	s.SubscriptionSource = subscribe.NewSubscriptionSource(npu.DcmiSubscriptionSource, sub, options...)
	return s
}

// InterceptEvent consumes reset-completion notifications and requests a cycle with a re-diff.
func (s *DcmiEventSource) InterceptEvent(ev *common.FaultEvent) bool {
	if ev.Code == npu.FormatFaultCode(npu.ResetFinishFaultCode) {
		s.markReset(ev.ID)
		if s.notifier != nil {
			s.notifier.Notify()
		}
		hwlog.RunLog.Infof("%s: device %s reset-finished notification, requesting re-diff", npu.DcmiSubscriptionLogName, ev.ID)
		return false
	}
	return true
}

// OnEventDropped marks the device for a re-diff and logs the drop count at intervals.
func (s *DcmiEventSource) OnEventDropped(ev common.FaultEvent) {
	n := s.dropped.Add(1)
	s.markReset(ev.ID)
	if n == 1 || n%subscribe.DefaultEventBufferSize == 0 {
		hwlog.RunLog.Warnf("%s: buffer full, dropped so far: %d", npu.DcmiSubscriptionLogName, n)
	}
}

// DrainFaultEvents reports buffer drops, drains events and shares the pending re-diff
// marks with all diff sources through the cycle scratch data.
func (s *DcmiEventSource) DrainFaultEvents(cycle *common.CycleData,
	devs map[string]*common.DeviceStatus) []common.FaultEvent {
	if n := s.dropped.Swap(0); n > 0 {
		hwlog.RunLog.Warnf("%s: %d fault events dropped for full buffer", npu.DcmiSubscriptionLogName, n)
	}
	events := s.SubscriptionSource.DrainFaultEvents(cycle, devs)
	if cycle != nil {
		s.snapshotResets(cycle)
	}
	return events
}

func (s *DcmiEventSource) markReset(deviceID string) {
	s.resetMu.Lock()
	defer s.resetMu.Unlock()
	if s.pendingResets == nil {
		s.pendingResets = make(map[string]bool)
	}
	s.pendingResets[deviceID] = true
}

// snapshotResets moves the pending set into this cycle. Marks arriving after
// the swap go into a new map and are visible in the next cycle.
func (s *DcmiEventSource) snapshotResets(cycle *common.CycleData) {
	s.resetMu.Lock()
	resets := s.pendingResets
	s.pendingResets = nil
	s.resetMu.Unlock()
	if len(resets) == 0 {
		return
	}
	if cycle.Scratch == nil {
		cycle.Scratch = make(map[string]any)
	}
	cycle.Scratch[resetDevicesKey] = resets
}
