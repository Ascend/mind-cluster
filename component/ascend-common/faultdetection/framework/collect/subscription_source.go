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

// subscription_source.go — the domain-agnostic subscription source: the
// minimal fault-event flow every device domain shares. It owns the
// subscription mechanism — the lifecycle (established at construction with
// the retry policy, latched off on exhaustion), the bounded event buffer
// (plain channel, non-blocking send/receive, overflow drops the newest) and
// the failed gate (a latched subscription skips the drain). Everything
// domain-specific attaches through the optional hooks: a domain with no
// control codes and no drop bookkeeping runs the bare source, a domain like
// the NPU wires an interceptor (its reset-finished notification diverting
// into a re-diff pulse) and a drop observer (drop counting plus pulses) —
// the hooks run on the subscriber's per-event goroutine, so their state is
// their own thread-safety duty. A concrete domain wraps (embeds) the source
// to add its views on top — pulses, counters — without the base ever
// sensing them.
package collect

import (
	"sync/atomic"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
)

const (
	// DefaultEventBufferSize bounds the subscription event buffer when the
	// constructor receives no explicit size; overflow drops the newest
	// events (the arrival order of the buffered ones stays intact)
	DefaultEventBufferSize = 1024
	// DefaultRetryTimes mirrors the DP subscription policy: request the
	// subscribe up to three times, then give up for good (the polling mode
	// takes over)
	DefaultRetryTimes = 3
	// DefaultRetryInterval is the default pause between subscribe attempts
	// (one second, mirroring DP)
	DefaultRetryInterval = time.Second
)

// SubscribeConfig is the constructor-tunable subscription policy: the
// buffer capacity and the establish retry policy. The zero fields fall
// back to the defaults above, so an empty config runs the DP-shaped
// baseline.
type SubscribeConfig struct {
	// BufferSize is the buffered-event capacity (zero = DefaultEventBufferSize)
	BufferSize int
	// RetryTimes is the establish attempt count before the permanent latch
	// (zero = DefaultRetryTimes)
	RetryTimes int
	// RetryInterval is the pause between establish attempts (zero =
	// DefaultRetryInterval); negative = no pause
	RetryInterval time.Duration
}

// retryTimes resolves the effective attempt count.
func (c *SubscribeConfig) retryTimes() int {
	if c == nil || c.RetryTimes <= 0 {
		return DefaultRetryTimes
	}
	return c.RetryTimes
}

// retryInterval resolves the effective inter-attempt pause.
func (c *SubscribeConfig) retryInterval() time.Duration {
	if c == nil || c.RetryInterval == 0 {
		return DefaultRetryInterval
	}
	return c.RetryInterval
}

// bufferSize resolves the effective buffer capacity.
func (c *SubscribeConfig) bufferSize() int {
	if c == nil || c.BufferSize <= 0 {
		return DefaultEventBufferSize
	}
	return c.BufferSize
}

// FaultEventSubscriber is the fault-subscription primitive: a
// single-attempt establish with unified events fed back through onEvent,
// implemented by the domain's device-manager reader. Thread model (the cgo
// boundary lives inside the device manager — the driver can only call back
// a C export, whose single-slot hook runs on the driver callback thread):
// the implementation must spawn a per-event goroutine on that thread and do
// nothing else there — mapping, validation and the feed all happen on the
// spawned goroutine. One consequence: event arrival order is the goroutine
// scheduling order, not the driver delivery order — same-code occur/recover
// pairs may interleave, covered by the downstream stages' reconciliation.
type FaultEventSubscriber interface {
	// SubscribeFaultEvents establishes one fault subscription (callback
	// registration + subscribe request); on success the reader maps each
	// raw fault info to unified FaultEvents on the spawned goroutine
	// (ReceiveTime being the real receive moment) and feeds them into
	// onEvent; an error means this attempt failed (the retry policy belongs
	// to the caller). onEvent may be called concurrently and must return
	// without blocking.
	SubscribeFaultEvents(onEvent func(common.FaultEvent)) error
}

// SubscriptionInterceptor is the optional pre-buffer hook: it sees every
// event before the buffering decision and may divert it (return false = the
// event is consumed by the hook, never buffered — a control notification
// riding the fault channel, e.g. a reset-finished code). The hook runs on
// the subscriber's per-event goroutine; its state is its own thread-safety
// duty. Nil = off.
type SubscriptionInterceptor interface {
	// InterceptEvent decides the event's route: true continues into the
	// buffer (the hook may mutate the event in place), false ends the feed
	// InterceptEvent may be called concurrently and must return without blocking.
	InterceptEvent(ev *common.FaultEvent) bool
}

// SubscriptionDropObserver is the optional buffer-overflow hook: it sees
// every event the full buffer rejected (the event carries its identity even
// when rejected). The hook runs on the subscriber's per-event goroutine;
// its state is its own thread-safety duty. Nil = off (the drop stays a
// debug-level line).
type SubscriptionDropObserver interface {
	// OnEventDropped reacts to one rejected event — counting, throttled
	// logging or per-device marks. It may be called concurrently and must
	// return without blocking.
	OnEventDropped(ev common.FaultEvent)
}

// SubscriptionQueueNotifier signals pending work after an event is queued.
// Notify may be called concurrently and must return without blocking.
type SubscriptionQueueNotifier interface {
	Notify()
}

// SubscriptionOption configures one SubscriptionSource at construction —
// the options must be complete before the subscribe establishes (the
// successful attempt's callback goroutines may start feeding immediately).
type SubscriptionOption func(*SubscriptionSource)

// WithConfig sets the subscription policy (the buffer capacity and the
// establish retry policy); a nil config or unset fields fall back to the
// defaults (see SubscribeConfig).
func WithConfig(cfg *SubscribeConfig) SubscriptionOption {
	return func(s *SubscriptionSource) { s.cfg = cfg }
}

// WithLogName sets the qualified name used for subscription lifecycle logs.
func WithLogName(name string) SubscriptionOption {
	return func(s *SubscriptionSource) { s.logName = name }
}

// WithInterceptor attaches the optional pre-buffer hook (nil = no-op).
func WithInterceptor(interceptor SubscriptionInterceptor) SubscriptionOption {
	return func(s *SubscriptionSource) { s.interceptor = interceptor }
}

// WithDropObserver attaches the optional buffer-overflow hook (nil = no-op).
func WithDropObserver(observer SubscriptionDropObserver) SubscriptionOption {
	return func(s *SubscriptionSource) { s.dropObserver = observer }
}

// WithQueueNotifier attaches the optional notification for successful enqueues.
func WithQueueNotifier(notifier SubscriptionQueueNotifier) SubscriptionOption {
	return func(s *SubscriptionSource) { s.queueNotifier = notifier }
}

// SubscriptionSource drains a bounded buffer of subscription events in enqueue order.
type SubscriptionSource struct {
	name    string
	logName string
	cfg     *SubscribeConfig
	// events is the bounded event buffer; its capacity comes from the
	// config (zero = DefaultEventBufferSize)
	events chan common.FaultEvent
	failed atomic.Bool
	sub    FaultEventSubscriber
	// These hooks run inline in onEvent and must return without blocking.
	interceptor   SubscriptionInterceptor
	dropObserver  SubscriptionDropObserver
	queueNotifier SubscriptionQueueNotifier
}

// Compile-time check: the subscription source satisfies EventSource.
var _ EventSource = (*SubscriptionSource)(nil)

// NewSubscriptionSource applies the options and attempts to subscribe before returning.
// Exhausting the configured retries leaves the source permanently failed.
func NewSubscriptionSource(name string, sub FaultEventSubscriber,
	opts ...SubscriptionOption) *SubscriptionSource {
	s := &SubscriptionSource{name: name, logName: common.SharedLogPrefix + name, sub: sub}
	for _, opt := range opts {
		opt(s)
	}
	s.events = make(chan common.FaultEvent, s.cfg.bufferSize())
	s.subscribe()
	return s
}

// Name marks the subscription origin: every event the source feeds and its
// produced-event log line carry it (the EventSource identity contract).
func (s *SubscriptionSource) Name() string { return s.name }

// DrainFaultEvents drains buffered events. It returns no events after subscription failure.
func (s *SubscriptionSource) DrainFaultEvents(_ *common.CycleData,
	_ map[string]*common.DeviceStatus) []common.FaultEvent {
	if s.failed.Load() {
		return nil
	}
	var out []common.FaultEvent
	for {
		select {
		case ev := <-s.events:
			out = append(out, ev)
		default:
			return out
		}
	}
}

// SubscribeFailed reports whether subscription setup exhausted its retries.
func (s *SubscriptionSource) SubscribeFailed() bool {
	return s.failed.Load()
}

// subscribe retries registration and latches failure when the attempts are exhausted.
func (s *SubscriptionSource) subscribe() {
	times := s.cfg.retryTimes()
	var err error
	for i := 0; i < times; i++ {
		if err = s.sub.SubscribeFaultEvents(s.feed); err == nil {
			hwlog.RunLog.Infof("%s: fault subscription established on attempt %d", s.logName, i+1)
			return
		}
		if i < times-1 {
			time.Sleep(s.cfg.retryInterval())
		}
	}
	s.failed.Store(true)
	hwlog.RunLog.Errorf("%s: subscribe failed after %d attempts, the polling mode takes over: %v",
		s.logName, times, err)
}

// feed runs the interceptor before enqueueing. A successful enqueue notifies
// the detector. A full buffer rejects the incoming event and informs the drop observer.
func (s *SubscriptionSource) feed(ev common.FaultEvent) {
	ev.Source = s.name
	hwlog.RunLog.Debugf("%s: received event device=%s code=%s assertion=%s", s.logName, ev.ID, ev.Code, ev.Assertion)
	// The pre-buffer hook may divert a control notification before it enters the stream.
	if s.interceptor != nil && !s.interceptor.InterceptEvent(&ev) {
		return
	}
	select {
	case s.events <- ev:
		if s.queueNotifier != nil {
			s.queueNotifier.Notify()
		}
	default:
		if s.dropObserver != nil {
			s.dropObserver.OnEventDropped(ev)
			return
		}
		hwlog.RunLog.Debugf("%s: buffer full, the event of device %s is dropped", s.logName, ev.ID)
	}
}
