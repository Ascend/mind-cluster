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

	"ascend-common/faultdetection/common"
)

// DetectionProfile provides the plugins for one device domain and generation.
// Collectors, Flushers and Reporters must be non-empty.
type DetectionProfile interface {
	// Name identifies the profile in logs and validation.
	Name() string
	// Domain identifies the device domain used by device states and fault events.
	Domain() string
	// Collectors returns the collectors in cycle execution order.
	Collectors() []Collector
	// Flushers returns the flushers in cycle execution order.
	Flushers() []Flusher
	// Correlators returns optional correlators, which run in ascending Order.
	Correlators() []Correlator
	// Escalators returns optional escalators, which run in ascending Order for each active record.
	Escalators() []Escalator
	// Snapshotters returns optional domain snapshot plugins in execution order.
	// The framework copies the base fields before invoking these plugins.
	Snapshotters() []Snapshotter
	// Reporters returns the sinks that receive the same snapshot batch in list order.
	Reporters() []Reporter
	// AfterReporters returns optional hooks that run after reporting.
	AfterReporters() []AfterReporter
}

// CycleWakeupProvider is an optional DetectionProfile capability. The
// channel signals pending work for the profile's detector. A nil or closed
// channel leaves the detector on its periodic schedule.
type CycleWakeupProvider interface {
	CycleWakeups() <-chan struct{}
}

// Collector appends fault events once per cycle from the device table.
// Collectors leave device state and fault levels unchanged.
type Collector interface {
	// Name returns the plugin name for logging and validation; it should be
	// unique within its stage list of one profile
	Name() string
	// Collect appends events to cycle. Events appended before an error are retained.
	Collect(ctx context.Context, cycle *common.CycleData,
		devices map[string]*common.DeviceStatus) error
}

// Flusher applies raw fault events to the device table once per cycle.
type Flusher interface {
	// Name returns the plugin name for logging and validation; it should be
	// unique within its stage list of one profile
	Name() string
	// Flush updates device fault records. An error does not stop the other flushers.
	Flush(ctx context.Context, devices map[string]*common.DeviceStatus,
		cycle *common.CycleData) error
}

// Correlator adds or removes derived fault records using the device table.
// It leaves raw records unchanged and performs no hardware queries.
type Correlator interface {
	// Name returns the plugin name for logging and validation; it should be
	// unique within its stage list of one profile
	Name() string
	// Order returns the execution priority; must be unique among the
	// correlators of one profile; smaller values run first
	Order() int
	// Correlate runs the derived judgement over all devices; an error skips
	// only this plugin
	Correlate(ctx context.Context, devs map[string]*common.DeviceStatus,
		cycle *common.CycleData) error
}

// Escalator applies escalation rules to the effective level of each active record.
type Escalator interface {
	// Name returns the plugin name for logging and validation; it should be
	// unique within its stage list of one profile
	Name() string
	// Order returns the execution priority; must be unique among the
	// escalators of one profile; smaller values run first
	Order() int
	// Escalate may update only rec.RescheduleLevel. On error, no further
	// escalators run for this record.
	Escalate(dev *common.DeviceStatus, rec *common.FaultRecord) error
}

// Snapshotter prepares one device snapshot after Escalate. The source
// device and cycle config are read-only. Plugins run in assembly order and
// leave the destination unchanged on error.
type Snapshotter interface {
	Name() string
	Snapshot(ctx context.Context, dst *common.DeviceFaultSnapshot,
		device *common.DeviceStatus, cycle *common.CycleData) error
}

// Reporter receives the full snapshot batch once per cycle.
// Reporters leave snapshots and device state unchanged.
type Reporter interface {
	// Name returns the plugin name for logging and validation; it should be
	// unique within its stage list of one profile
	Name() string
	// Report delivers the snapshot batch. Report errors are logged by the detector.
	Report(ctx context.Context, snapshots []common.DeviceFaultSnapshot) error
}

// AfterReporter cleans up temporary records in the live table after reporting.
// Published snapshots and frames remain read-only.
type AfterReporter interface {
	// Name returns the plugin name for logging and validation; it should be
	// unique within its stage list of one profile
	Name() string
	// AfterReport updates the live table. Errors are logged by the detector.
	AfterReport(devs map[string]*common.DeviceStatus) error
}
