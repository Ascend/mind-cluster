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

package framework

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/schedule"
	"ascend-common/faultdetection/framework/snapshot"
)

// landRecord builds a record landed by the fake flusher with the given
// reschedule level.
func landRecord(code int64, level string) common.FaultRecord {
	return common.FaultRecord{
		Code:            fmt.Sprint(code),
		FirstOccurTime:  code,
		Origin:          common.OriginRaw,
		StaticLevel:     level,
		RescheduleLevel: level,
	}
}

func TestNewDetectorParamValidation(t *testing.T) {
	log := &callLog{}
	baseProfile := func() *fakeProfile {
		return &fakeProfile{
			name:       "npu-a5",
			domain:     "npu",
			collectors: []Collector{&fakeCollector{log: log}},
			flushers:   []Flusher{&fakeFlusher{log: log}},
			reporters:  []Reporter{newFakeReporter(log)},
		}
	}

	t.Run("should fail when config source is nil", func(t *testing.T) {
		_, err := NewDetector(baseProfile(), nil,
			newTestDevices(1), time.Second)
		convey.Convey("", t, func() {
			convey.So(err, convey.ShouldNotBeNil)
		})
	})

	t.Run("should fail when config snapshot is nil", func(t *testing.T) {
		src := &fakeConfigSource{}
		_, err := NewDetector(baseProfile(), src,
			newTestDevices(1), time.Second)
		convey.Convey("", t, func() {
			convey.So(err, convey.ShouldNotBeNil)
		})
	})

	t.Run("should fail when device list is empty", func(t *testing.T) {
		_, err := NewDetector(baseProfile(), testConfigSource(),
			nil, time.Second)
		convey.Convey("", t, func() {
			convey.So(err, convey.ShouldNotBeNil)
		})
	})

	t.Run("should fail when device list has duplicated ids", func(t *testing.T) {
		devices := append(newTestDevices(1), newTestDevices(1)...)
		_, err := NewDetector(baseProfile(), testConfigSource(),
			devices, time.Second)
		convey.Convey("", t, func() {
			convey.So(err, convey.ShouldNotBeNil)
		})
	})

	t.Run("should fail when profile is illegal", func(t *testing.T) {
		p := baseProfile()
		p.flushers = nil
		_, err := NewDetector(p, testConfigSource(), newTestDevices(1), time.Second)
		convey.Convey("", t, func() {
			convey.So(err, convey.ShouldNotBeNil)
		})
	})

	t.Run("should fall back to the default period", func(t *testing.T) {
		d, err := NewDetector(baseProfile(), testConfigSource(), newTestDevices(1), 0)
		convey.Convey("", t, func() {
			convey.So(err, convey.ShouldBeNil)
			convey.So(d.period, convey.ShouldEqual, common.DefaultDetectPeriod)
		})
	})

	t.Run("should seed the device extension table with the injected attributes", func(t *testing.T) {
		devices := newTestDevices(1)
		devices[0].Attributes = map[string]any{"logicID": int64(0), "phyID": int64(1)}
		d, err := NewDetector(baseProfile(), testConfigSource(), devices, time.Second)
		convey.Convey("", t, func() {
			convey.So(err, convey.ShouldBeNil)
			dev := d.devices["0"]
			convey.So(dev.Extensions["logicID"], convey.ShouldEqual, int64(0))
			convey.So(dev.Extensions["phyID"], convey.ShouldEqual, int64(1))
		})
	})
}

func TestDetectorStageOrderAndGranularity(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	profile := &fakeProfile{
		name:        "npu-a5",
		domain:      "npu",
		collectors:  []Collector{&fakeCollector{log: log}},
		flushers:    []Flusher{&fakeFlusher{log: log}},
		reporters:   []Reporter{reporter},
		correlators: []Correlator{&fakeCorrelator{order: 1, log: log}},
		escalators:  []Escalator{&fakeEscalatorA{log: log}},
		healthRules: []snapshot.HealthRule{
			&fakeHealthRule{dimension: dimChip, codes: []int64{100, 300, 400},
				levels: testLevelTable(), healthyLevel: levelSubHealth}},
		afterReporters: []AfterReporter{&fakeAfterReporter{log: log}},
	}

	d, err := NewDetector(profile, testConfigSource(), newTestDevices(2),
		time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		defer d.Stop()
		convey.So(waitFor(time.Second, func() bool {
			return len(log.snapshot()) >= 7
		}), convey.ShouldBeTrue)
		d.Stop()

		// full pipeline of one cycle over two devices (Collect once per
		// cycle, the fake logs per device), report before after
		convey.So(log.snapshot(), convey.ShouldResemble, []string{
			"collect:0", "collect:1",
			"flush:0", "flush:1",
			"correlate:1",
			"report:2",
			"after",
		})

		// full payload: every device snapshot carries the domain type and a
		// healthy chip dimension (no active record)
		batch := reporter.lastBatch()
		convey.So(len(batch), convey.ShouldEqual, 2)
		convey.So(batch[0].Domain, convey.ShouldEqual, "npu")
		convey.So(batch[0].DeviceID, convey.ShouldEqual, "0")
		convey.So(batch[0].Health, convey.ShouldResemble,
			map[string]string{dimChip: common.HealthHealthy})
		convey.So(batch[1].Health, convey.ShouldResemble,
			map[string]string{dimChip: common.HealthHealthy})
		convey.So(d.devices["0"].LastHealth, convey.ShouldResemble, batch[0].Health)
		convey.So(d.devices["1"].LastHealth, convey.ShouldResemble, batch[1].Health)
	})
}

func TestDetectorMinimalProfileRuns(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	profile := &fakeProfile{
		name:       "switch",
		domain:     "switch",
		collectors: []Collector{&fakeCollector{log: log}},
		flushers:   []Flusher{&fakeFlusher{log: log}},
		reporters:  []Reporter{reporter},
	}

	d, err := NewDetector(profile, testConfigSource(), newTestDevices(1), time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		convey.So(waitFor(time.Second, func() bool {
			return reporter.count() >= 1
		}), convey.ShouldBeTrue)
		d.Stop()

		// optional stages are simply absent: no correlate/after
		convey.So(log.snapshot(), convey.ShouldResemble, []string{
			"collect:0", "flush:0", "report:1",
		})
		// no health rules assembled: snapshot carries no health conclusion
		convey.So(reporter.lastBatch()[0].Health, convey.ShouldBeNil)
	})
}

func TestDetectorCollectErrorMovesStageOn(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	first := &fakeCollector{log: log}
	first.failCount.Store(1)
	second := &fakeCollectorB{log: log}

	d, err := NewDetector(&fakeProfile{
		name:       "npu-a5",
		domain:     "npu",
		collectors: []Collector{first, second},
		flushers:   []Flusher{&fakeFlusher{log: log}},
		reporters:  []Reporter{reporter},
	}, testConfigSource(), newTestDevices(2), time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		convey.So(waitFor(time.Second, func() bool {
			return reporter.count() >= 1
		}), convey.ShouldBeTrue)
		d.Stop()

		// a failing Collect is logged and the stage moves on: the next
		// collector still receives the full device list, and the cycle
		// completes with both devices flushed and reported
		convey.So(log.snapshot(), convey.ShouldResemble, []string{
			"collect:0", "collect:1", "collectB:0", "collectB:1",
			"flush:0", "flush:1", "report:2",
		})
	})
}

func TestDetectorFlushErrorSkipsDevice(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	profile := &fakeProfile{
		name:       "npu-a5",
		domain:     "npu",
		collectors: []Collector{&fakeCollector{log: log}},
		flushers: []Flusher{
			&fakeFlusher{log: log, failOn: "0", land: map[string][]common.FaultRecord{
				"1": {landRecord(100, levelSubHealth)}}}},
		reporters:   []Reporter{reporter},
		correlators: []Correlator{&fakeCorrelator{order: 1, log: log}},
	}

	d, err := NewDetector(profile, testConfigSource(), newTestDevices(2),
		time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		convey.So(waitFor(time.Second, func() bool {
			return reporter.count() >= 1
		}), convey.ShouldBeTrue)
		d.Stop()

		calls := log.snapshot()
		// the flusher failed on device 0 (its land was skipped) but device
		// 1 flushed normally; correlate and report still ran
		convey.So(calls, convey.ShouldContain, "flush:0")
		convey.So(calls, convey.ShouldContain, "flush:1")
		convey.So(calls, convey.ShouldContain, "correlate:1")
		convey.So(calls, convey.ShouldContain, "report:2")

		// the report still carries the full payload of both devices, but
		// only device 1 has the landed record
		batch := reporter.lastBatch()
		convey.So(len(batch), convey.ShouldEqual, 2)
		convey.So(len(batch[0].Faults), convey.ShouldEqual, 0)
		convey.So(len(batch[1].Faults["100"]), convey.ShouldEqual, 1)
	})
}

func TestDetectorCorrelatorErrorSkipsPlugin(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	profile := &fakeProfile{
		name:       "npu-a5",
		domain:     "npu",
		collectors: []Collector{&fakeCollector{log: log}},
		flushers:   []Flusher{&fakeFlusher{log: log}},
		reporters:  []Reporter{reporter},
		correlators: []Correlator{
			&fakeCorrelator{order: 1, log: log, err: fmt.Errorf("correlate failed")},
			&fakeCorrelator{order: 2, log: log}},
	}

	d, err := NewDetector(profile, testConfigSource(), newTestDevices(1),
		time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		convey.So(waitFor(time.Second, func() bool {
			return reporter.count() >= 1
		}), convey.ShouldBeTrue)
		d.Stop()

		calls := log.snapshot()
		// the failed correlator is skipped, the second one still runs and
		// the cycle completes
		convey.So(calls, convey.ShouldContain, "correlate:1")
		convey.So(calls, convey.ShouldContain, "correlate:2")
		convey.So(calls, convey.ShouldContain, "report:1")
	})
}

func TestDetectorEscalateOrderAndGrading(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	profile := &fakeProfile{
		name:       "npu-a5",
		domain:     "npu",
		collectors: []Collector{&fakeCollector{log: log}},
		flushers: []Flusher{
			&fakeFlusher{log: log, land: map[string][]common.FaultRecord{
				"0": {landRecord(100, levelNormal),
					landRecord(200, levelNormal)}}}},
		reporters: []Reporter{reporter},
		// A (order 1): NormalNPU -> SubHealthFault, failing on code 200;
		// B (order 2): SubHealthFault -> SeparateNPU
		escalators: []Escalator{
			&fakeEscalatorA{log: log, failCode: 200},
			&fakeEscalatorB{log: log}},
	}

	d, err := NewDetector(profile, testConfigSource(), newTestDevices(1),
		time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		convey.So(waitFor(time.Second, func() bool {
			return reporter.count() >= 1
		}), convey.ShouldBeTrue)
		d.Stop()

		calls := log.snapshot()
		convey.So(calls[0], convey.ShouldEqual, "collect:0")
		convey.So(calls[1], convey.ShouldEqual, "flush:0")
		convey.So(calls[len(calls)-1], convey.ShouldEqual, "report:1")

		// record iteration order is random (map): compare the escalation
		// portion sorted, plus the A-before-B order on code 100
		escalations := append([]string(nil), calls[2:len(calls)-1]...)
		sort.Strings(escalations)
		convey.So(escalations, convey.ShouldResemble, []string{
			"escalateA:100", "escalateA:200", "escalateB:100"})
		convey.So(indexOf(calls, "escalateA:100") < indexOf(calls, "escalateB:100"),
			convey.ShouldBeTrue)

		batch := reporter.lastBatch()
		convey.So(len(batch), convey.ShouldEqual, 1)
		// code 100 escalated by both escalators in Order: SeparateNPU
		convey.So(batch[0].Faults["100"][0].RescheduleLevel,
			convey.ShouldEqual, levelSeparate)
		// code 200 skipped on the first escalator's error: level untouched
		convey.So(batch[0].Faults["200"][0].RescheduleLevel,
			convey.ShouldEqual, levelNormal)
		// static level never rewritten
		convey.So(batch[0].Faults["100"][0].StaticLevel,
			convey.ShouldEqual, levelNormal)
	})
}

func TestDetectorHealthJudgement(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	profile := &fakeProfile{
		name:       "npu-a5",
		domain:     "npu",
		collectors: []Collector{&fakeCollector{log: log}},
		flushers: []Flusher{
			&fakeFlusher{log: log, land: map[string][]common.FaultRecord{
				// dev0 chip dimension: most serious = PreSeparateNPU
				"0": {landRecord(100, levelSubHealth),
					landRecord(300, levelPreSeparate), landRecord(200, levelSeparate)},
				// dev1 net dimension: SubHealthFault, within threshold
				"1": {landRecord(200, levelSubHealth)},
				// dev2 chip dimension: unknown level fails safe (most serious)
				"2": {landRecord(400, "bogus-level")},
			}}},
		reporters: []Reporter{reporter},
		healthRules: []snapshot.HealthRule{
			&fakeHealthRule{dimension: dimChip, codes: []int64{100, 300, 400},
				levels: testLevelTable(), healthyLevel: levelSubHealth},
			&fakeHealthRule{dimension: dimNet, codes: []int64{200},
				levels: testLevelTable(), healthyLevel: levelSubHealth}},
	}

	d, err := NewDetector(profile, testConfigSource(), newTestDevices(4),
		time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		convey.So(waitFor(time.Second, func() bool {
			return reporter.count() >= 1
		}), convey.ShouldBeTrue)
		d.Stop()

		batch := reporter.lastBatch()
		convey.So(len(batch), convey.ShouldEqual, 4)
		convey.So(batch[0].RescheduleLevels, convey.ShouldResemble, map[string]string{
			dimChip: levelPreSeparate,
			dimNet:  levelSeparate,
		})
		convey.So(batch[1].RescheduleLevels, convey.ShouldResemble, map[string]string{dimNet: levelSubHealth})
		convey.So(batch[2].RescheduleLevels, convey.ShouldResemble, map[string]string{dimChip: levelSeparate})
		convey.So(batch[3].RescheduleLevels, convey.ShouldBeEmpty)
		// dev0: both dimensions exceed their thresholds.
		convey.So(batch[0].Health, convey.ShouldResemble, map[string]string{
			dimChip: common.HealthUnhealthy,
			dimNet:  common.HealthUnhealthy,
		})
		// dev1: net at SubHealthFault is within threshold, chip no record
		convey.So(batch[1].Health, convey.ShouldResemble, map[string]string{
			dimChip: common.HealthHealthy,
			dimNet:  common.HealthHealthy,
		})
		// dev2: unknown level ranks as the most serious -> Unhealthy
		convey.So(batch[2].Health, convey.ShouldResemble, map[string]string{
			dimChip: common.HealthUnhealthy,
			dimNet:  common.HealthHealthy,
		})
	})
}

func TestDetectorSnapshotIsolation(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	profile := &fakeProfile{
		name:       "npu-a5",
		domain:     "npu",
		collectors: []Collector{&fakeCollector{log: log}},
		flushers: []Flusher{
			&fakeFlusher{log: log, land: map[string][]common.FaultRecord{
				"0": {landRecord(100, levelSubHealth)}}}},
		reporters: []Reporter{reporter},
		// after-report hook empties the fault table, simulating the
		// once-fault stash cleanup after the snapshot was delivered
		afterReporters: []AfterReporter{
			&fakeAfterReporter{log: log, clearFault: true}},
	}

	d, err := NewDetector(profile, testConfigSource(), newTestDevices(1),
		time.Minute)
	convey.Convey("", t, func() {
		convey.So(err, convey.ShouldBeNil)

		ctx := context.Background()
		convey.So(d.Start(ctx), convey.ShouldBeNil)
		convey.So(waitFor(time.Second, func() bool {
			calls := log.snapshot()
			return len(calls) >= 4 && calls[len(calls)-1] == "after"
		}), convey.ShouldBeTrue)
		d.Stop()

		// report ran before after (the stash was visible in the snapshot)
		convey.So(log.snapshot(), convey.ShouldResemble,
			[]string{"collect:0", "flush:0", "report:1", "after"})

		// delivered snapshot keeps the record although the live state was
		// cleared by the after-report hook afterwards
		batch := reporter.lastBatch()
		convey.So(len(batch[0].Faults["100"]), convey.ShouldEqual, 1)
		convey.So(len(d.devices["0"].Faults), convey.ShouldEqual, 0)
	})
}

func TestDetectorTriggerAndLifecycle(t *testing.T) {
	// newDetector builds an isolated detector with its own log and reporter
	// so counters never leak across subtests.
	newDetector := func(period time.Duration) (*Detector, *fakeReporter, *callLog) {
		log := &callLog{}
		reporter := newFakeReporter(log)
		profile := &fakeProfile{
			name:       "npu-a5",
			domain:     "npu",
			collectors: []Collector{&fakeCollector{log: log}},
			flushers:   []Flusher{&fakeFlusher{log: log}},
			reporters:  []Reporter{reporter},
		}
		d, err := NewDetector(profile, testConfigSource(), newTestDevices(1), period)
		if err != nil {
			t.Fatalf("NewDetector: %v", err)
		}
		return d, reporter, log
	}

	t.Run("periodic cycles run without a wakeup provider", func(t *testing.T) {
		d, reporter, _ := newDetector(10 * time.Millisecond)
		defer d.Stop()
		if err := d.Start(context.Background()); err != nil {
			t.Fatalf("Start: %v", err)
		}
		if !waitFor(time.Second, func() bool { return reporter.count() >= 2 }) {
			t.Fatal("the timer did not start a cycle after startup")
		}
	})

	t.Run("closing wakeups keeps periodic detection", func(t *testing.T) {
		d, reporter, _ := newDetector(250 * time.Millisecond)
		wakeups := make(chan struct{})
		d.cycleWakeups = wakeups
		defer d.Stop()
		if err := d.Start(context.Background()); err != nil {
			t.Fatalf("Start: %v", err)
		}
		select {
		case <-reporter.signal:
		case <-time.After(time.Second):
			t.Fatal("initial cycle did not publish")
		}
		close(wakeups)
		select {
		case <-reporter.signal:
			t.Fatal("closing the wakeup channel triggered a cycle")
		case <-time.After(25 * time.Millisecond):
		}
		select {
		case <-reporter.signal:
		case <-time.After(time.Second):
			t.Fatal("periodic detection did not resume after wakeups closed")
		}
	})

	t.Run("second Start should fail", func(t *testing.T) {
		d, _, _ := newDetector(time.Minute)
		defer d.Stop()
		ctx := context.Background()
		convey.Convey("", t, func() {
			convey.So(d.Start(ctx), convey.ShouldBeNil)
			convey.So(d.Start(ctx), convey.ShouldNotBeNil)
		})
	})

	t.Run("Stop waits for exit and is idempotent", func(t *testing.T) {
		d, reporter, _ := newDetector(time.Minute)
		defer d.Stop()
		if err := d.Start(context.Background()); err != nil {
			t.Fatalf("Start: %v", err)
		}
		if !waitFor(time.Second, func() bool { return reporter.count() == 1 }) {
			t.Fatal("initial cycle did not publish")
		}
		d.Stop()
		d.Stop()
		select {
		case <-d.done:
		default:
			t.Fatal("Stop returned before the loop exited")
		}
	})

	t.Run("context cancellation stops the loop", func(t *testing.T) {
		d, reporter, _ := newDetector(time.Minute)
		ctx, cancel := context.WithCancel(context.Background())
		defer d.Stop()
		defer cancel()

		if err := d.Start(ctx); err != nil {
			t.Fatalf("Start: %v", err)
		}
		if !waitFor(time.Second, func() bool { return reporter.count() == 1 }) {
			t.Fatal("initial cycle did not publish")
		}
		cancel()
		select {
		case <-d.done:
		case <-time.After(time.Second):
			t.Fatal("context cancellation did not stop the loop")
		}
	})
}

type wakeupProfile struct {
	*fakeProfile
	wakeups <-chan struct{}
}

func (p *wakeupProfile) CycleWakeups() <-chan struct{} { return p.wakeups }

type gatedFlusher struct {
	Flusher
	entered chan struct{}
	proceed chan struct{}
}

func (f *gatedFlusher) Flush(ctx context.Context, devices map[string]*common.DeviceStatus,
	cycle *common.CycleData) error {
	f.entered <- struct{}{}
	select {
	case <-f.proceed:
	case <-ctx.Done():
		return ctx.Err()
	}
	return f.Flusher.Flush(ctx, devices, cycle)
}

func TestDetectorCycleWakeups(t *testing.T) {
	log := &callLog{}
	reporter := newFakeReporter(log)
	flusher := &gatedFlusher{
		Flusher: &fakeFlusher{log: log},
		entered: make(chan struct{}, 4),
		proceed: make(chan struct{}),
	}
	trigger := schedule.NewCycleTrigger()
	profile := &wakeupProfile{
		fakeProfile: &fakeProfile{
			name: "wakeup-test", domain: "npu",
			collectors: []Collector{&fakeCollector{log: log}},
			flushers:   []Flusher{flusher},
			reporters:  []Reporter{reporter},
		},
		wakeups: trigger.Wakeups(),
	}
	detector, err := NewDetector(profile, testConfigSource(), newTestDevices(1), time.Minute)
	if err != nil {
		t.Fatalf("NewDetector: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer detector.Stop()
	defer cancel()

	await := func(signal <-chan struct{}, description string) {
		t.Helper()
		select {
		case <-signal:
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for %s", description)
		}
	}
	assertNoCycle := func() {
		t.Helper()
		select {
		case <-flusher.entered:
			t.Fatal("unexpected detection cycle")
		case <-time.After(25 * time.Millisecond):
		}
	}
	finishCycle := func() {
		t.Helper()
		select {
		case flusher.proceed <- struct{}{}:
		case <-time.After(time.Second):
			t.Fatal("timed out releasing the flusher")
		}
		await(reporter.signal, "cycle report")
	}

	trigger.Notify()
	if err := detector.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	await(flusher.entered, "initial cycle")
	finishCycle()
	assertNoCycle()

	trigger.Notify()
	await(flusher.entered, "cycle woken while idle")
	for i := 0; i < 5; i++ {
		trigger.Notify()
	}
	assertNoCycle()
	finishCycle()

	await(flusher.entered, "one follow-up cycle for the pending wakeups")
	finishCycle()
	assertNoCycle()
}

// indexOf returns the first index of s in list, or -1 when absent.
func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}

// Test dimension and level vocabularies of the fakes; level names are
// config-file vocabulary, kept as plain literals here.
const (
	dimChip = "chip"
	dimNet  = "net"

	levelNormal      = "NormalNPU"
	levelSubHealth   = "SubHealthFault"
	levelPreSeparate = "PreSeparateNPU"
	levelSeparate    = "SeparateNPU"
)

// testLevelTable is the fault level table of the detector tests; Severity
// orders the levels, larger being more serious.
func testLevelTable() *common.FaultLevelTable {
	return &common.FaultLevelTable{
		Levels: []common.FaultLevel{
			{Name: levelNormal, Severity: 0, Healthy: true},
			{Name: levelSubHealth, Severity: 1, Healthy: true},
			{Name: levelPreSeparate, Severity: 2, Healthy: false},
			{Name: levelSeparate, Severity: 3, Healthy: false},
		},
	}
}

func init() {
	hwLogConfig := hwlog.LogConfig{
		OnlyToStdout: true,
	}
	hwlog.InitRunLogger(&hwLogConfig, context.Background())
}

// callLog records stage invocations in order across goroutines.
type callLog struct {
	mu    sync.Mutex
	calls []string
}

func (l *callLog) add(call string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls = append(l.calls, call)
}

func (l *callLog) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.calls...)
}

// fakeCollector logs one entry per handed-over device per Collect; failCount
// collects errors for the first N calls (atomic: flipped from the test
// goroutine).
type fakeCollector struct {
	log       *callLog
	failCount atomic.Int32
}

func (c *fakeCollector) Name() string { return "collectorA" }

func (c *fakeCollector) Collect(_ context.Context, _ *common.CycleData,
	devices map[string]*common.DeviceStatus) error {
	// the collect stage's per-device iteration order is unspecified (the
	// contract hands over the device table); sort the ids so the pipeline
	// log assertions stay stable
	ids := make([]string, 0, len(devices))
	for id := range devices {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c.log.add("collect:" + id)
	}
	if c.failCount.Load() > 0 {
		c.failCount.Add(-1)
		return fmt.Errorf("collect failed")
	}
	return nil
}

// fakeCollectorB is a second collector type for the multi-collector tests
// (plugin types must be unique within one stage list).
type fakeCollectorB struct {
	log       *callLog
	failCount atomic.Int32
}

func (c *fakeCollectorB) Name() string { return "collectorB" }

func (c *fakeCollectorB) Collect(_ context.Context, _ *common.CycleData,
	devices map[string]*common.DeviceStatus) error {
	ids := make([]string, 0, len(devices))
	for id := range devices {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c.log.add("collectB:" + id)
	}
	if c.failCount.Load() > 0 {
		c.failCount.Add(-1)
		return fmt.Errorf("collect failed")
	}
	return nil
}

// fakeFlusher logs per-device flush calls; failOn makes the flush of that
// device fail (the error is returned after all devices are processed — the
// failed device's land is skipped), land lands the given records into the
// device state on every call (keyed by device ID, simulating the
// event-to-state transfer).
type fakeFlusher struct {
	log    *callLog
	failOn string
	land   map[string][]common.FaultRecord
}

func (f *fakeFlusher) Name() string { return "flusher" }

func (f *fakeFlusher) Flush(ctx context.Context, devices map[string]*common.DeviceStatus,
	cycle *common.CycleData) error {
	var err error
	for _, id := range sortedDeviceIDs(devices) {
		f.log.add("flush:" + id)
		if f.failOn == id {
			err = fmt.Errorf("flush failed on %s", id)
			continue
		}
		for _, rec := range f.land[id] {
			key := rec.Code
			devices[id].Faults[key] = append(devices[id].Faults[key], rec)
		}
	}
	return err
}

// sortedDeviceIDs lists the device ids in a deterministic order.
func sortedDeviceIDs(devices map[string]*common.DeviceStatus) []string {
	ids := make([]string, 0, len(devices))
	for id := range devices {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// fakeCorrelator logs one call per cycle tagged by Order.
type fakeCorrelator struct {
	order int
	log   *callLog
	err   error
}

func (c *fakeCorrelator) Name() string {
	return fmt.Sprintf("correlator-%d", c.order)
}

func (c *fakeCorrelator) Order() int { return c.order }

func (c *fakeCorrelator) Correlate(ctx context.Context, devs map[string]*common.DeviceStatus,
	cycle *common.CycleData) error {
	c.log.add(fmt.Sprintf("correlate:%d", c.order))
	return c.err
}

// fakeEscalatorA is the order-1 escalator: NormalNPU -> SubHealthFault,
// failing on failCode (record-skip grading).
type fakeEscalatorA struct {
	failCode int64
	log      *callLog
}

func (e *fakeEscalatorA) Name() string { return "escalatorA" }

func (e *fakeEscalatorA) Order() int { return 1 }

func (e *fakeEscalatorA) Escalate(dev *common.DeviceStatus,
	rec *common.FaultRecord) error {
	e.log.add(fmt.Sprintf("escalateA:%s", rec.Code))
	if rec.Code == fmt.Sprint(e.failCode) {
		return fmt.Errorf("escalate failed on %s", rec.Code)
	}
	if rec.RescheduleLevel == levelNormal {
		rec.RescheduleLevel = levelSubHealth
	}
	return nil
}

// fakeEscalatorB is the order-2 escalator: SubHealthFault -> SeparateNPU.
type fakeEscalatorB struct {
	log *callLog
}

func (e *fakeEscalatorB) Name() string { return "escalatorB" }

func (e *fakeEscalatorB) Order() int { return 2 }

func (e *fakeEscalatorB) Escalate(dev *common.DeviceStatus,
	rec *common.FaultRecord) error {
	e.log.add(fmt.Sprintf("escalateB:%s", rec.Code))
	if rec.RescheduleLevel == levelSubHealth {
		rec.RescheduleLevel = levelSeparate
	}
	return nil
}

// fakeHealthRule declares one dimension; it carries its own membership
// (the domain routing vocabulary a real rule holds) and threshold logic —
// the most serious active level, ranked over the injected vocabulary, is
// still judged healthy. The dimension judgement algorithm mirrors the one
// a real domain rule would assemble.
type fakeHealthRule struct {
	dimension    string
	codes        []int64
	levels       *common.FaultLevelTable
	healthyLevel string
}

func (h *fakeHealthRule) Name() string { return h.dimension }

func (h *fakeHealthRule) Dimension() string { return h.dimension }

// HealthyState judges the dimension over the device state: the plain
// code-set membership selects the active records, the most serious
// RescheduleLevel ranked over the vocabulary decides against the
// threshold; no matching record stays Healthy.
func (h *fakeHealthRule) HealthyState(dev *common.DeviceFaultSnapshot, _ common.ConfigSnapshot) snapshot.HealthResult {
	var names []string
	for _, recs := range dev.Faults {
		for i := range recs {
			if h.match(recs[i].Code) {
				names = append(names, recs[i].RescheduleLevel)
			}
		}
	}
	result := snapshot.HealthResult{State: common.HealthHealthy}
	if len(names) == 0 {
		return result
	}
	result.RescheduleLevel, _ = h.levels.MostSeriousOf(names)
	rank, ok := h.levels.Rank(result.RescheduleLevel)
	threshold, _ := h.levels.Rank(h.healthyLevel)
	if !ok || rank > threshold {
		result.State = common.HealthUnhealthy
	}
	return result
}

// match reports membership by plain code-set lookup.
func (h *fakeHealthRule) match(code string) bool {
	for _, c := range h.codes {
		if fmt.Sprint(c) == code {
			return true
		}
	}
	return false
}

// fakeReporter stashes every report batch and signals each call; the stash
// copies the snapshots so assertions are independent of later state changes.
type fakeReporter struct {
	log    *callLog
	signal chan struct{}
	mu     sync.Mutex
	batch  [][]common.DeviceFaultSnapshot
	err    error
}

func newFakeReporter(log *callLog) *fakeReporter {
	return &fakeReporter{log: log, signal: make(chan struct{}, 1)}
}

func (r *fakeReporter) Name() string { return "reporter" }

func (r *fakeReporter) Report(ctx context.Context,
	snapshots []common.DeviceFaultSnapshot) error {
	r.log.add(fmt.Sprintf("report:%d", len(snapshots)))
	r.mu.Lock()
	copied := make([]common.DeviceFaultSnapshot, len(snapshots))
	copy(copied, snapshots)
	r.batch = append(r.batch, copied)
	r.mu.Unlock()
	select {
	case r.signal <- struct{}{}:
	default:
	}
	return r.err
}

func (r *fakeReporter) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.batch)
}

func (r *fakeReporter) lastBatch() []common.DeviceFaultSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.batch) == 0 {
		return nil
	}
	return r.batch[len(r.batch)-1]
}

// fakeAfterReporter logs one call per cycle; clearFaults simulates the
// once-fault cleanup by emptying every device's fault table after report.
type fakeAfterReporter struct {
	log        *callLog
	clearFault bool
}

func (a *fakeAfterReporter) Name() string { return "after-reporter" }

func (a *fakeAfterReporter) AfterReport(devs map[string]*common.DeviceStatus) error {
	a.log.add("after")
	if a.clearFault {
		for _, dev := range devs {
			dev.Faults = make(map[string][]common.FaultRecord)
		}
	}
	return nil
}

// fakeConfigSource is the test ConfigSource; a nil snapshot expresses the
// constructor-validation failure. Everything else uses the real
// StaticConfigSource.
type fakeConfigSource struct {
	snapshot common.ConfigSnapshot
}

func (s *fakeConfigSource) Current() common.ConfigSnapshot {
	return s.snapshot
}

// testConfigSource builds the real StaticConfigSource over the test code
// table (100/300/400 feed the chip dimension, 200 feeds net) and level
// table.
func testConfigSource() *fakeConfigSource {
	return &fakeConfigSource{snapshot: common.NewStaticConfigSource(
		&common.FaultCodeTable{Codes: map[string]string{
			"64":  levelSubHealth,
			"c8":  levelSubHealth,
			"12c": levelPreSeparate,
			"190": levelSubHealth,
		}},
		testLevelTable(), "", nil)}
}

// fakeProfile assembles the full-stage contract; every optional stage
// list left nil simply means the domain assembles none.
type fakeProfile struct {
	name           string
	domain         string
	collectors     []Collector
	flushers       []Flusher
	reporters      []Reporter
	correlators    []Correlator
	escalators     []Escalator
	healthRules    []snapshot.HealthRule
	afterReporters []AfterReporter
}

func (p *fakeProfile) Name() string   { return p.name }
func (p *fakeProfile) Domain() string { return p.domain }
func (p *fakeProfile) Collectors() []Collector {
	return p.collectors
}
func (p *fakeProfile) Flushers() []Flusher       { return p.flushers }
func (p *fakeProfile) Reporters() []Reporter     { return p.reporters }
func (p *fakeProfile) Correlators() []Correlator { return p.correlators }
func (p *fakeProfile) Escalators() []Escalator   { return p.escalators }
func (p *fakeProfile) Snapshotters() []Snapshotter {
	if len(p.healthRules) == 0 {
		return nil
	}
	return []Snapshotter{snapshot.NewHealthSnapshotter("fake-health-snapshotter", p.healthRules...)}
}
func (p *fakeProfile) AfterReporters() []AfterReporter {
	return p.afterReporters
}

// newTestDevices builds a device list of n devices with string ids "0".."n-1".
func newTestDevices(n int) []common.DeviceInfo {
	devices := make([]common.DeviceInfo, 0, n)
	for i := 0; i < n; i++ {
		devices = append(devices, common.DeviceInfo{
			Domain:   "npu",
			DeviceID: fmt.Sprintf("%d", i),
			Name:     fmt.Sprintf("npu-%d", i),
		})
	}
	return devices
}

// waitFor polls cond until it holds or the timeout elapses; returns whether
// cond eventually held.
func waitFor(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return cond()
}
