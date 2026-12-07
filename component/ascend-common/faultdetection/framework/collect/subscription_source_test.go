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

package collect

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/schedule"
)

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

type fakeSubscriber struct {
	failures int
	attempts int
	feed     func(common.FaultEvent)
}

func (f *fakeSubscriber) SubscribeFaultEvents(onEvent func(common.FaultEvent)) error {
	f.attempts++
	if f.attempts <= f.failures {
		return errors.New("subscribe failed")
	}
	f.feed = onEvent
	return nil
}

func TestSubscriptionLifecycle(t *testing.T) {
	tests := []struct {
		name         string
		failures     int
		retryTimes   int
		wantAttempts int
		wantFailed   bool
	}{
		{name: "immediate success", wantAttempts: 1},
		{name: "retry then success", failures: 1, wantAttempts: 2},
		{name: "default retry limit", failures: 5, wantAttempts: DefaultRetryTimes, wantFailed: true},
		{name: "configured retry limit", failures: 5, retryTimes: 2, wantAttempts: 2, wantFailed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub := &fakeSubscriber{failures: tt.failures}
			source := NewSubscriptionSource("test", sub, WithConfig(&SubscribeConfig{
				RetryTimes: tt.retryTimes, RetryInterval: -1,
			}))
			if source.SubscribeFailed() != tt.wantFailed {
				t.Fatalf("SubscribeFailed() = %t, want %t", source.SubscribeFailed(), tt.wantFailed)
			}
			if events := source.DrainFaultEvents(nil, nil); len(events) != 0 {
				t.Fatalf("empty drain returned %+v", events)
			}
			if sub.attempts != tt.wantAttempts {
				t.Errorf("subscribe attempts = %d, want %d", sub.attempts, tt.wantAttempts)
			}
		})
	}
}

type divertCode string

func (d divertCode) InterceptEvent(event *common.FaultEvent) bool {
	return event.Code != string(d)
}

type recordDrops struct {
	codes []string
}

func (r *recordDrops) OnEventDropped(event common.FaultEvent) {
	r.codes = append(r.codes, event.Code)
}

type recordQueueLengths struct {
	source  *SubscriptionSource
	lengths []int
}

func (r *recordQueueLengths) Notify() {
	r.lengths = append(r.lengths, len(r.source.events))
}

func TestSubscriptionRoutesAndDrainsEvents(t *testing.T) {
	sub := &fakeSubscriber{}
	drops := &recordDrops{}
	notifier := &recordQueueLengths{}
	source := NewSubscriptionSource("test", sub, WithConfig(&SubscribeConfig{BufferSize: 2}),
		WithInterceptor(divertCode("7")), WithDropObserver(drops), WithQueueNotifier(notifier))
	notifier.source = source

	for _, code := range []string{"7", "8", "9", "10"} {
		sub.feed(common.FaultEvent{Code: code})
	}

	if !slices.Equal(notifier.lengths, []int{1, 2}) {
		t.Errorf("queue lengths at notification = %v, want [1 2]", notifier.lengths)
	}
	if !slices.Equal(drops.codes, []string{"10"}) {
		t.Errorf("dropped codes = %v, want [10]", drops.codes)
	}
	events := source.DrainFaultEvents(nil, nil)
	if len(events) != 2 || events[0].Code != "8" || events[1].Code != "9" {
		t.Fatalf("drained events = %+v, want codes 8 and 9 in order", events)
	}
	if events[0].Source != "test" || events[1].Source != "test" {
		t.Errorf("drained events are missing source: %+v", events)
	}
	if events := source.DrainFaultEvents(nil, nil); len(events) != 0 {
		t.Errorf("second drain returned %+v", events)
	}
}

func TestSubscriptionDropsOverflowWithoutObserver(t *testing.T) {
	sub := &fakeSubscriber{}
	source := NewSubscriptionSource("test", sub)
	for i := 0; i <= DefaultEventBufferSize; i++ {
		sub.feed(common.FaultEvent{Code: strconv.Itoa(i)})
	}
	events := source.DrainFaultEvents(nil, nil)
	if len(events) != DefaultEventBufferSize || events[len(events)-1].Code != strconv.Itoa(DefaultEventBufferSize-1) {
		t.Fatalf("overflow did not preserve the first %d events", DefaultEventBufferSize)
	}
}

func TestSubscriptionConcurrentFeedAndDrain(t *testing.T) {
	const producers, eventsPerProducer = 4, 16
	const total = producers * eventsPerProducer
	sub := &fakeSubscriber{}
	trigger := schedule.NewCycleTrigger()
	source := NewSubscriptionSource("test", sub, WithQueueNotifier(trigger))
	var workers sync.WaitGroup
	for worker := 0; worker < producers; worker++ {
		workers.Add(1)
		go func(worker int) {
			defer workers.Done()
			for offset := 0; offset < eventsPerProducer; offset++ {
				sub.feed(common.FaultEvent{Code: strconv.Itoa(worker*eventsPerProducer + offset)})
			}
		}(worker)
	}
	producersDone := make(chan struct{})
	go func() {
		workers.Wait()
		close(producersDone)
	}()

	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()

	var events []common.FaultEvent
collect:
	for {
		select {
		case <-trigger.Wakeups():
			events = append(events, source.DrainFaultEvents(nil, nil)...)
		case <-producersDone:
			events = append(events, source.DrainFaultEvents(nil, nil)...)
			break collect
		case <-deadline.C:
			t.Fatal("timed out feeding and draining the subscription")
		}
	}

	seen := make(map[string]bool, total)
	for _, ev := range events {
		code, err := strconv.Atoi(ev.Code)
		if err != nil || code < 0 || code >= total || seen[ev.Code] {
			t.Errorf("unexpected or repeated event: %+v", ev)
		}
		seen[ev.Code] = true
	}
	if len(seen) != total {
		t.Errorf("drained %d distinct events, want %d", len(seen), total)
	}
}
