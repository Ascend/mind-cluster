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
	"time"

	"ascend-common/faultdetection/common"
	fwcollect "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/health"
)

const (
	firstFlushTriggerName         = "first-flush"
	resetPulseTriggerName         = "need-reset-pulse"
	subscriptionFailedTriggerName = "subscribe-failed"
	staleTriggerName              = "unhealthy-stale"
)

// firstFlushTrigger requests one initial diff per device, including when that query fails.
type firstFlushTrigger struct {
	flushed map[string]bool // device id -> first flush done
}

func (t *firstFlushTrigger) Name() string { return firstFlushTriggerName }

func (t *firstFlushTrigger) Triggered(_ *common.CycleData, dev *common.DeviceStatus) bool {
	if t.flushed[dev.ID] {
		return false
	}
	t.flushed[dev.ID] = true
	return true
}

// pulseTrigger requests a diff after a reset completion or dropped subscription event.
type pulseTrigger struct{}

func (t *pulseTrigger) Name() string { return resetPulseTriggerName }

func (t *pulseTrigger) Triggered(cycle *common.CycleData, dev *common.DeviceStatus) bool {
	if cycle == nil {
		return false
	}
	resets, _ := cycle.Scratch[resetDevicesKey].(map[string]bool)
	return resets[dev.ID]
}

// failedTrigger requests polling each cycle after subscription setup fails.
type failedTrigger struct {
	subs subscriptionState
}

func (t *failedTrigger) Name() string { return subscriptionFailedTriggerName }

func (t *failedTrigger) Triggered(_ *common.CycleData, _ *common.DeviceStatus) bool {
	return t.subs.SubscribeFailed()
}

// staleTrigger requests a diff after the selected health dimension stays unhealthy.
type staleTrigger struct {
	dimension      string
	rearm          bool
	unhealthySince map[string]int64 // device id -> first unhealthy observation, ms
}

func (t *staleTrigger) Name() string { return staleTriggerName }

func (t *staleTrigger) Triggered(_ *common.CycleData, dev *common.DeviceStatus) bool {
	if dev.LastHealth[t.dimension] != common.HealthUnhealthy {
		delete(t.unhealthySince, dev.ID)
		return false
	}
	now := time.Now().UnixMilli()
	since, ok := t.unhealthySince[dev.ID]
	if !ok {
		t.unhealthySince[dev.ID] = now
		return false
	}
	if now-since <= npu.DiffStaleAfter.Milliseconds() {
		return false
	}
	if t.rearm {
		t.unhealthySince[dev.ID] = now
	}
	return true
}

// DiffSource reconciles current chip fault codes with active raw chip records.
type DiffSource struct {
	triggers []DeviceTrigger
	codes    adapter.CurrentCodeReader
	planes   planeRouter
}

// Compile-time check: the diff source satisfies EventSource.
var _ fwcollect.EventSource = (*DiffSource)(nil)

// Name marks the chip-diff origin: the produced events and their
// produced-event log line carry it (the EventSource identity contract).
func (s *DiffSource) Name() string { return npu.ChipDiffSource }

// NewDiffSource sets up the chip diff triggers, code reader and plane router.
func NewDiffSource(subs subscriptionState,
	codes adapter.CurrentCodeReader, planes planeRouter) *DiffSource {
	return &DiffSource{
		triggers: []DeviceTrigger{
			&firstFlushTrigger{flushed: map[string]bool{}},
			&pulseTrigger{},
			&failedTrigger{subs: subs},
			&staleTrigger{dimension: health.DimensionChip, unhealthySince: map[string]int64{}},
		},
		codes:  codes,
		planes: planes,
	}
}

// DrainFaultEvents runs a diff for each triggered device. A failed read emits no events.
func (s *DiffSource) DrainFaultEvents(cycle *common.CycleData,
	devs map[string]*common.DeviceStatus) []common.FaultEvent {
	var out []common.FaultEvent
	for _, dev := range devs {
		open := false
		for _, trigger := range s.triggers {
			if trigger.Triggered(cycle, dev) {
				open = true
			}
		}
		if open {
			out = append(out, s.diff(cycle, dev)...)
		}
	}
	return out
}

// diff emits occurrences for new chip codes and recoveries for missing codes.
func (s *DiffSource) diff(cycle *common.CycleData, dev *common.DeviceStatus) []common.FaultEvent {
	now := time.Now().UnixMilli()
	codes, err := adapter.QueryCurrentCodes(context.Background(), cycle, s.codes, dev.ID)
	if err != nil {
		return nil
	}
	chip := make([]int64, 0, len(codes))
	for _, code := range codes {
		if s.planes.PlaneOf(code) != npu.PlaneChip {
			continue
		}
		chip = append(chip, code)
	}

	baseline := s.lastSeenCodes(dev)
	events := make([]common.FaultEvent, 0, len(chip)+len(baseline))
	for _, code := range chip {
		if containsCode(baseline, code) {
			continue
		}
		events = append(events, s.event(dev.ID, code, common.AssertionOccur, now))
	}
	for _, code := range baseline {
		if containsCode(chip, code) {
			continue
		}
		events = append(events, s.event(dev.ID, code, common.AssertionRecover, now))
	}
	return events
}

// lastSeenCodes returns the chip codes represented by active raw records.
func (s *DiffSource) lastSeenCodes(dev *common.DeviceStatus) []int64 {
	baseline := make([]int64, 0, len(dev.Faults))
	for key, records := range dev.Faults {
		code, err := npu.ParseFaultCode(key)
		if err != nil || !hasRawOrigin(records) || s.planes.PlaneOf(code) != npu.PlaneChip {
			continue
		}
		baseline = append(baseline, code)
	}
	return baseline
}

// hasRawOrigin reports whether the record instances hold a raw-origin one.
func hasRawOrigin(records []common.FaultRecord) bool {
	for _, rec := range records {
		if rec.Origin == common.OriginRaw {
			return true
		}
	}
	return false
}

// event builds a chip diff event using the query moment for both timestamps.
func (s *DiffSource) event(id string, code int64, assertion string, now int64) common.FaultEvent {
	return common.FaultEvent{
		Domain:      npu.DomainName,
		ID:          id,
		Code:        npu.FormatFaultCode(code),
		OccurTime:   now,
		ReceiveTime: now,
		Assertion:   assertion,
		Source:      s.Name(),
	}
}

// containsCode reports whether the snapshot holds the code.
func containsCode(codes []int64, code int64) bool {
	for _, c := range codes {
		if c == code {
			return true
		}
	}
	return false
}
