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

// Package flush provides ordered steps and helpers for applying raw fault events.
package flush

import (
	"context"
	"fmt"
	"slices"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
)

// Input carries the device table, cycle data and events for this flusher.
// Filtering leaves the original Cycle.EventStream unchanged.
type Input struct {
	Devices map[string]*common.DeviceStatus
	Cycle   *common.CycleData
	Events  []common.FaultEvent
}

// Step names and defines one operation in a flush sequence.
type Step struct {
	Name string
	Do   func(context.Context, Input) error
}

// Filter selects the events passed to the next filter or to the steps.
type Filter func(Input) []common.FaultEvent

// BaseFlush runs the domain's filters and steps in their configured order.
type BaseFlush struct {
	name    string
	filters []Filter
	steps   []Step
}

var _ framework.Flusher = (*BaseFlush)(nil)

// NewBaseFlush copies the configured filter and step lists.
func NewBaseFlush(name string, filters []Filter, steps ...Step) *BaseFlush {
	return &BaseFlush{name: name, filters: slices.Clone(filters), steps: slices.Clone(steps)}
}

// Name identifies the flusher in logs and validation.
func (b *BaseFlush) Name() string { return b.name }

// Flush runs the configured filters and steps with the current cycle's data.
// A failed step stops this flusher and returns an error with the step name.
func (b *BaseFlush) Flush(ctx context.Context, devices map[string]*common.DeviceStatus,
	cycle *common.CycleData) error {
	input := Input{Devices: devices, Cycle: cycle, Events: cycle.EventStream}
	for _, filter := range b.filters {
		input.Events = filter(input)
	}
	for _, step := range b.steps {
		if err := step.Do(ctx, input); err != nil {
			return fmt.Errorf("flush step %q: %w", step.Name, err)
		}
	}
	return nil
}

// Occur applies occurrence events to the device table.
func (b *BaseFlush) Occur(devices map[string]*common.DeviceStatus,
	events []common.FaultEvent, cfg common.ConfigSnapshot) {
	for _, event := range events {
		if event.Assertion != common.AssertionOccur {
			continue
		}
		b.LandEvent(devices, event, cfg)
	}
}

// LandEvent routes a selected fault event and logs the creation of its record.
func (b *BaseFlush) LandEvent(devices map[string]*common.DeviceStatus,
	event common.FaultEvent, cfg common.ConfigSnapshot) {
	dev := common.DeviceOf(devices, event)
	if dev == nil || !Land(dev, event, cfg) {
		return
	}
	hwlog.RunLog.Infof("%s: source=%s device %s fault code %s occurs, the record lands",
		b.name, event.Source, dev.ID, event.Code)
}

// Recover removes matching records and returns recovery events with no active record.
func (b *BaseFlush) Recover(devices map[string]*common.DeviceStatus,
	events []common.FaultEvent) []common.FaultEvent {
	var unmatched []common.FaultEvent
	for _, event := range events {
		if event.Assertion != common.AssertionRecover {
			continue
		}
		dev := common.DeviceOf(devices, event)
		if dev == nil {
			continue
		}
		if !Revoke(dev, event.Code) {
			unmatched = append(unmatched, event)
			continue
		}
		// the state-change result line: the record actually revoked (a
		// deferred recover logs at its post-report revocation instead)
		hwlog.RunLog.Infof("%s: source=%s device %s fault code %s recovers, the record revokes",
			b.name, event.Source, dev.ID, event.Code)
	}
	return unmatched
}

// Land writes a fault event into the device state, one record per code.
// A repeated occur keeps FirstOccurTime and replaces the severity and levels.
// Reports whether a new record landed (false = repeated occur).
func Land(dev *common.DeviceStatus, event common.FaultEvent,
	cfg common.ConfigSnapshot) bool {
	key := event.Code
	level, _ := cfg.LevelOf(key, event.Severity)
	if records := dev.Faults[key]; len(records) > 0 {
		record := &records[0]
		record.Severity = event.Severity
		record.StaticLevel = level
		record.RescheduleLevel = level
		return false
	}

	dev.Faults[key] = []common.FaultRecord{{
		Code:            event.Code,
		FirstOccurTime:  FirstOccurTime(event),
		Origin:          common.OriginRaw,
		Severity:        event.Severity,
		StaticLevel:     level,
		RescheduleLevel: level,
	}}
	return true
}

// Revoke removes the first record for the code and reports whether it existed.
func Revoke(dev *common.DeviceStatus, code string) bool {
	records := dev.Faults[code]
	if len(records) == 0 {
		return false
	}
	if len(records) == 1 {
		delete(dev.Faults, code)
	} else {
		dev.Faults[code] = records[1:]
		hwlog.RunLog.Warnf("%s/flush: device %s fault code %s has %d records after revoking the first",
			dev.Domain, dev.ID, code, len(records)-1)
	}
	return true
}

// FirstOccurTime takes the event occurrence time, falling back to the
// receive time when the source reported none.
func FirstOccurTime(event common.FaultEvent) int64 {
	if event.OccurTime != 0 {
		return event.OccurTime
	}
	return event.ReceiveTime
}
