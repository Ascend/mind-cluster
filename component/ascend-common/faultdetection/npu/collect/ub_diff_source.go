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

// UBDiffSource reconciles current UB faults with active raw UB records.
type UBDiffSource struct {
	triggers []DeviceTrigger
	codes    adapter.CurrentCodeReader
	ports    adapter.PortDownReader
	planes   planeRouter
}

// Compile-time check: the UB diff source satisfies EventSource.
var _ fwcollect.EventSource = (*UBDiffSource)(nil)

// Name marks the UB-diff origin: the produced events and their
// produced-event log line carry it (the EventSource identity contract).
func (s *UBDiffSource) Name() string { return npu.UBDiffSource }

// NewUBDiffSource sets up the UB diff triggers and readers.
func NewUBDiffSource(subs subscriptionState,
	codes adapter.CurrentCodeReader, ports adapter.PortDownReader, planes planeRouter) *UBDiffSource {
	return &UBDiffSource{
		triggers: []DeviceTrigger{
			&firstFlushTrigger{flushed: map[string]bool{}},
			&pulseTrigger{},
			&failedTrigger{subs: subs},
			&staleTrigger{dimension: health.DimensionChip, unhealthySince: map[string]int64{}},
		},
		codes:  codes,
		ports:  ports,
		planes: planes,
	}
}

// DrainFaultEvents runs a UB diff for each triggered device.
func (s *UBDiffSource) DrainFaultEvents(cycle *common.CycleData,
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

// diff compares live UB codes with active raw records. When the code list has
// no UB faults, the shared port query determines whether to add UBPortDownCode.
func (s *UBDiffSource) diff(cycle *common.CycleData,
	dev *common.DeviceStatus) []common.FaultEvent {
	now := time.Now().UnixMilli()
	codes, err := adapter.QueryCurrentCodes(context.Background(), cycle, s.codes, dev.ID)
	if err != nil {
		return nil
	}
	fresh := make([]int64, 0, len(codes)+1)
	for _, code := range codes {
		if s.planes.PlaneOf(code) != npu.PlaneHyperPlane {
			continue
		}
		fresh = append(fresh, code)
	}
	// The port sample is needed only when the code list has no UB fault.
	if len(fresh) == 0 {
		ports, err := adapter.QueryPortDownCounts(context.Background(), cycle, s.ports, dev.ID)
		if err != nil {
			return nil
		}
		if ports.UBDownCnt > 0 {
			fresh = append(fresh, npu.UBPortDownCode)
		}
	}

	baseline := s.lastSeenCodes(dev)
	events := make([]common.FaultEvent, 0, len(fresh)+len(baseline))
	for _, code := range fresh {
		if containsCode(baseline, code) {
			continue
		}
		events = append(events, s.event(dev.ID, code, common.AssertionOccur, now))
	}
	for _, code := range baseline {
		if containsCode(fresh, code) {
			continue
		}
		events = append(events, s.event(dev.ID, code, common.AssertionRecover, now))
	}
	return events
}

// lastSeenCodes returns the UB codes represented by active raw records.
func (s *UBDiffSource) lastSeenCodes(dev *common.DeviceStatus) []int64 {
	baseline := make([]int64, 0, len(dev.Faults))
	for key, records := range dev.Faults {
		code, err := npu.ParseFaultCode(key)
		if err != nil || !hasRawOrigin(records) || s.planes.PlaneOf(code) != npu.PlaneHyperPlane {
			continue
		}
		baseline = append(baseline, code)
	}
	return baseline
}

// event builds a UB diff event using the query moment for both timestamps.
func (s *UBDiffSource) event(id string, code int64, assertion string, now int64) common.FaultEvent {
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
