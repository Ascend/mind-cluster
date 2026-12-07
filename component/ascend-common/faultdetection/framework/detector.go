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

// Package framework runs the ordered fault detection stages of a device profile.
package framework

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"sync/atomic"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/snapshot"
)

// Detector owns one profile, its stage plugins and its fixed device table.
// Only the detection loop runs cycles and updates device state.
type Detector struct {
	profileName string
	domain      string

	// necessary stages
	collectors []Collector
	flushers   []Flusher
	reporters  []Reporter

	// optional stages; an empty list simply means the domain assembles none
	correlators    []Correlator // sorted by Order ascending
	escalators     []Escalator  // sorted by Order ascending
	snapshotters   []Snapshotter
	afterReporters []AfterReporter

	// devices is the fixed device state table; deviceIDs keeps the injected
	// order stable for per-device stage iteration
	devices   map[string]*common.DeviceStatus
	deviceIDs []string

	// config supplies one read-only snapshot at the start of each cycle.
	config common.ConfigSource
	// period is the fallback delay after a cycle completes.
	period       time.Duration
	cycleWakeups <-chan struct{}
	stopCtx      context.Context
	stop         context.CancelFunc
	// done is closed when the loop goroutine exits; Stop waits on it so a
	// stopped Detector has no half-visible state
	done chan struct{}

	started atomic.Bool
}

// NewDetector validates the profile and config, assembles the stages and
// initializes device state.
func NewDetector(profile DetectionProfile, config common.ConfigSource,
	devices []common.DeviceInfo, period time.Duration) (*Detector, error) {
	if err := ValidateProfile(profile); err != nil {
		return nil, err
	}
	if config == nil {
		return nil, fmt.Errorf("config source is nil")
	}
	if config.Current() == nil {
		return nil, fmt.Errorf("config snapshot is nil")
	}
	table, ids, err := initDevices(profile.Domain(), devices)
	if err != nil {
		return nil, err
	}
	d := assembleDetector(profile, config, period)
	d.devices, d.deviceIDs = table, ids
	return d, nil
}

func assembleDetector(profile DetectionProfile, config common.ConfigSource, period time.Duration) *Detector {
	stopCtx, stop := context.WithCancel(context.Background())
	d := &Detector{
		profileName:    profile.Name(),
		domain:         profile.Domain(),
		collectors:     profile.Collectors(),
		flushers:       profile.Flushers(),
		reporters:      profile.Reporters(),
		correlators:    slices.Clone(profile.Correlators()),
		escalators:     slices.Clone(profile.Escalators()),
		snapshotters:   append([]Snapshotter{snapshot.BaseSnapshotter{}}, profile.Snapshotters()...),
		afterReporters: profile.AfterReporters(),
		config:         config,
		period:         period,
		stopCtx:        stopCtx,
		stop:           stop,
		done:           make(chan struct{}),
	}

	if provider, ok := profile.(CycleWakeupProvider); ok {
		d.cycleWakeups = provider.CycleWakeups()
	}

	if d.period <= 0 {
		hwlog.RunLog.Warnf("%s/detector: profile=%s non-positive detect period %v, fallback to %v",
			d.domain, d.profileName, d.period, common.DefaultDetectPeriod)
		d.period = common.DefaultDetectPeriod
	}

	sort.SliceStable(d.correlators, func(i, j int) bool {
		return d.correlators[i].Order() < d.correlators[j].Order()
	})
	sort.SliceStable(d.escalators, func(i, j int) bool {
		return d.escalators[i].Order() < d.escalators[j].Order()
	})

	return d
}

func initDevices(domain string, devices []common.DeviceInfo) (map[string]*common.DeviceStatus, []string, error) {
	if len(devices) == 0 {
		return nil, nil, fmt.Errorf("device list is empty")
	}
	table := make(map[string]*common.DeviceStatus, len(devices))
	ids := make([]string, 0, len(devices))
	for _, info := range devices {
		if _, ok := table[info.DeviceID]; ok {
			return nil, nil, fmt.Errorf("duplicated device id in device list: %s", info.DeviceID)
		}
		dev := &common.DeviceStatus{Domain: domain, ID: info.DeviceID, Faults: make(map[string][]common.FaultRecord)}
		if len(info.Attributes) > 0 {
			dev.Extensions = maps.Clone(info.Attributes)
		}
		table[dev.ID] = dev
		ids = append(ids, dev.ID)
	}
	return table, ids, nil
}

// Start launches the detection loop in background. The first cycle runs
// immediately; subsequent cycles are driven by the timer or a wakeup.
// Start after Start returns an error;
// a stopped Detector cannot be restarted.
func (d *Detector) Start(ctx context.Context) error {
	if !d.started.CompareAndSwap(false, true) {
		return fmt.Errorf("detector of profile %s already started", d.profileName)
	}
	go d.loop(ctx)
	return nil
}

// Stop stops the detection loop and is idempotent; it waits for a running
// cycle to finish before returning, so detector state is stable afterwards.
// It has the same effect as cancelling the Start ctx.
func (d *Detector) Stop() {
	d.stop()
	if d.started.Load() {
		<-d.done
	}
}

// loop runs detection cycles serially. A pending wakeup can start the next
// cycle before the fallback timer expires.
func (d *Detector) loop(ctx context.Context) {
	defer close(d.done)
	wakeups := d.cycleWakeups
	if ctx.Err() != nil || d.stopCtx.Err() != nil {
		return
	}
	select {
	case <-wakeups:
	default:
	}
	d.runCycle(ctx)
	timer := time.NewTimer(d.period)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-d.stopCtx.Done():
			return
		case <-timer.C:
		case _, open := <-wakeups:
			if !open {
				wakeups = nil
				continue
			}
			if !timer.Stop() {
				<-timer.C
			}
		}

		// The cycle handles events already queued. Wakeups sent during the
		// cycle remain pending for the next one.
		select {
		case <-wakeups:
		default:
		}
		if ctx.Err() != nil || d.stopCtx.Err() != nil {
			return
		}
		d.runCycle(ctx)
		timer.Reset(d.period)
	}
}

// runCycle executes one full pipeline pass: Collect -> Flush -> Correlate
// -> Escalate -> Snapshot -> Report -> AfterReport. Each stage is a Detector
// method (the composite of its stage plugins); the per-stage error grading
// lives inside the stage method.
func (d *Detector) runCycle(ctx context.Context) {
	// resolve the snapshot once at the cycle start: stages and the health
	// judgement of this cycle all see this one config version
	cycle := &common.CycleData{Config: d.config.Current()}

	d.Collect(ctx, cycle)
	d.Flush(ctx, cycle)
	d.Correlate(ctx, cycle)
	d.Escalate()
	snapshots := d.Snapshot(ctx, cycle)
	for i, id := range d.deviceIDs {
		d.devices[id].LastHealth = maps.Clone(snapshots[i].Health)
	}
	d.Report(ctx, snapshots)
	d.AfterReport()
}

// Collect runs the Collect stage: once per cycle, every collector receives
// the device table and produces this cycle's fault events into the cycle's
// event stream; an error is logged (the events already appended stay) and
// the next collector still runs.
func (d *Detector) Collect(ctx context.Context, cycle *common.CycleData) {
	for _, c := range d.collectors {
		if err := c.Collect(ctx, cycle, d.devices); err != nil {
			hwlog.RunLog.Errorf("%s: profile=%s collect failed, stage moves on: %v", c.Name(), d.profileName, err)
		}
	}
}

// Flush runs the Flush stage: per flusher, the only event-to-state transfer
// entry over all devices; an error skips that flusher.
func (d *Detector) Flush(ctx context.Context, cycle *common.CycleData) {
	for _, f := range d.flushers {
		if err := f.Flush(ctx, d.devices, cycle); err != nil {
			hwlog.RunLog.Errorf("%s: profile=%s flush failed, flusher skipped: %v", f.Name(), d.profileName, err)
		}
	}
}

// Correlate runs the Correlate stage: once per cycle per plugin in Order
// ascending; an error skips that plugin.
func (d *Detector) Correlate(ctx context.Context, cycle *common.CycleData) {
	for _, c := range d.correlators {
		if err := c.Correlate(ctx, d.devices, cycle); err != nil {
			hwlog.RunLog.Errorf("%s: profile=%s correlate failed, plugin skipped: %v", c.Name(), d.profileName, err)
		}
	}
}

// Escalate runs the Escalate stage: every active record of every device in
// Order ascending; an error skips that record.
func (d *Detector) Escalate() {
	for _, id := range d.deviceIDs {
		dev := d.devices[id]
		for _, recs := range dev.Faults {
			for i := range recs {
				d.escalateRecord(dev, &recs[i])
			}
		}
	}
}

// Snapshot runs the assembled snapshotters in order for each device.
func (d *Detector) Snapshot(ctx context.Context, cycle *common.CycleData) []common.DeviceFaultSnapshot {
	snapshots := make([]common.DeviceFaultSnapshot, 0, len(d.deviceIDs))
	for _, id := range d.deviceIDs {
		var snapshot common.DeviceFaultSnapshot
		for _, plugin := range d.snapshotters {
			if err := plugin.Snapshot(ctx, &snapshot, d.devices[id], cycle); err != nil {
				hwlog.RunLog.Errorf("%s: profile=%s device=%s snapshot failed: %v", plugin.Name(), d.profileName, id, err)
			}
		}
		snapshots = append(snapshots, snapshot)
	}
	return snapshots
}

// Report delivers the cycle-end snapshots: fan-out delivery, every
// reporter receives the same snapshot batch; synchronous and non-blocking
// by contract, each reporter's error is logged independently and never
// skips the rest.
func (d *Detector) Report(ctx context.Context,
	snapshots []common.DeviceFaultSnapshot) {
	for _, r := range d.reporters {
		if err := r.Report(ctx, snapshots); err != nil {
			hwlog.RunLog.Errorf("%s: profile=%s report failed: %v", r.Name(), d.profileName, err)
		}
	}
}

// AfterReport restores high-order temporary state after the frames are
// immutable; errors are logged and left to the next cycle's
// reconciliation.
func (d *Detector) AfterReport() {
	for _, ar := range d.afterReporters {
		if err := ar.AfterReport(d.devices); err != nil {
			hwlog.RunLog.Errorf("%s: profile=%s after-report failed: %v", ar.Name(), d.profileName, err)
		}
	}
}

// escalateRecord applies all escalators to one record in Order; an error
// skips the record (the remaining escalators of this record are skipped,
// other records continue).
func (d *Detector) escalateRecord(dev *common.DeviceStatus,
	rec *common.FaultRecord) {
	for _, e := range d.escalators {
		if err := e.Escalate(dev, rec); err != nil {
			hwlog.RunLog.Errorf("%s: profile=%s escalate failed on record %s, record skipped: %v",
				e.Name(), d.profileName, rec.Code, err)
			break
		}
	}
}
