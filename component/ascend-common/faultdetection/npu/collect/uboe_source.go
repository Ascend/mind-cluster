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

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	fwcollect "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/health"
)

// UboeSource reconciles parameter-plane faults using fault codes and bonding-port state.
type UboeSource struct {
	triggers []DeviceTrigger
	codes    adapter.CurrentCodeReader
	ports    adapter.PortDownReader
	planes   planeRouter
}

// Compile-time check: the UBoE source satisfies EventSource.
var _ fwcollect.EventSource = (*UboeSource)(nil)

// Name marks the UBoE origin: the re-derived events and their produced-event
// log line carry it (the EventSource identity contract).
func (s *UboeSource) Name() string { return npu.UboeDiffSource }

// NewUboeSource creates the UBoE source over the subscription views (the
// health latch the sibling sources hold), the demand-read code reader, the
// combined port reader and the
// plane router.
func NewUboeSource(subs subscriptionState,
	codes adapter.CurrentCodeReader, ports adapter.PortDownReader, planes planeRouter) *UboeSource {
	return &UboeSource{
		triggers: []DeviceTrigger{
			&firstFlushTrigger{flushed: map[string]bool{}},
			&pulseTrigger{},
			&failedTrigger{subs: subs},
			&staleTrigger{dimension: health.DimensionNetwork, rearm: true, unhealthySince: map[string]int64{}},
		},
		codes:  codes,
		ports:  ports,
		planes: planes,
	}
}

// DrainFaultEvents reconciles triggered devices with the cycle's on-demand reads.
func (s *UboeSource) DrainFaultEvents(cycle *common.CycleData,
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
			out = append(out, s.probe(cycle, dev)...)
		}
	}
	return out
}

// probe compares current parameter-plane codes with active raw records.
// When no parameter-plane code is reported, the bonding-port snapshot determines
// whether UboePortDownCode is active.
// A failed code or port read emits no events.
func (s *UboeSource) probe(cycle *common.CycleData, dev *common.DeviceStatus) []common.FaultEvent {
	now := time.Now().UnixMilli()
	codes, err := adapter.QueryCurrentCodes(context.Background(), cycle, s.codes, dev.ID)
	if err != nil {
		return nil
	}
	fresh := make([]int64, 0, len(codes)+1)
	for _, code := range codes {
		if s.planes.PlaneOf(code) != npu.PlaneParameter {
			continue
		}
		fresh = append(fresh, code)
	}
	var events []common.FaultEvent
	// A failed fallback port read cannot confirm recovery.
	if len(fresh) == 0 {
		ports, err := adapter.QueryPortDownCounts(context.Background(), cycle, s.ports, dev.ID)
		if err != nil {
			return nil
		}
		down := ports.BondingDownCnt
		hwlog.RunLog.Debugf("%s/%s: device %s down-port count %d, "+
			"no parameter-plane code reported", npu.DomainName, s.Name(), dev.ID, down)
		if down > 0 {
			fresh = append(fresh, npu.UboePortDownCode)
		}
	}

	baseline := s.lastSeenCodes(dev)
	for _, code := range fresh {
		if containsCode(baseline, code) {
			continue
		}
		events = append(events, s.event(dev, code, common.AssertionOccur, now))
	}
	for _, code := range baseline {
		if containsCode(fresh, code) {
			continue
		}
		events = append(events, s.event(dev, code, common.AssertionRecover, now))
	}
	return events
}

// event builds a UBoE diff event using the query moment for both timestamps.
func (s *UboeSource) event(dev *common.DeviceStatus, code int64, assertion string,
	now int64) common.FaultEvent {
	return common.FaultEvent{
		Domain:      dev.Domain,
		ID:          dev.ID,
		Code:        npu.FormatFaultCode(code),
		OccurTime:   now,
		ReceiveTime: now,
		Assertion:   assertion,
		Source:      s.Name(),
	}
}

// lastSeenCodes returns the parameter-plane codes represented by active raw records.
func (s *UboeSource) lastSeenCodes(dev *common.DeviceStatus) []int64 {
	baseline := make([]int64, 0, len(dev.Faults))
	for key, records := range dev.Faults {
		code, err := npu.ParseFaultCode(key)
		if err != nil || !hasRawOrigin(records) || s.planes.PlaneOf(code) != npu.PlaneParameter {
			continue
		}
		baseline = append(baseline, code)
	}
	return baseline
}
