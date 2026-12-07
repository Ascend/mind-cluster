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

// dropcard.go — the drop-card probe source: the synthesizer of the events
// the fault subscription can never report. A dropped card no longer
// answers, so the dcmi subscription is silent about it — the source asks
// the health probe per device every cycle and synthesizes a
// CardDropFaultCode event on every answer edge, guarding exactly the window
// no other source covers (the probe runs regardless of the subscription
// health: the dcmi health query is an independent path, and while the
// subscription is down the proactive sources are the only event flow).
package collect

import (
	"context"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	fwcollect "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/npu"
)

// CardDropFaultCode is the synthetic fault code of a dropped card: the
// device no longer answers, so the fault subscription never reports it and
// the drop-card source synthesizes the occur/recover events itself.
// Mirrors the device-plugin 0x40F84E00, configured in the RestartNPUCodes
// group.
const CardDropFaultCode int64 = 0x40F84E00

// DropCardSource is the drop-card probe source: it asks the health probe
// whether each device of the handed-over table is ready and synthesizes a
// CardDropFaultCode event on every answer edge — not-ready after ready
// yields one occur, ready after not-ready yields one recover, an unchanged
// answer yields nothing. Edge detection keeps a whole drop period to a
// single event instead of repeating it every cycle. Repeated probe errors
// with the same message are logged once per device until a successful read.
// No activation gates: the probe is the
// guard of the subscription-loss window itself, it runs every cycle
// whatever the subscription health. A probe error skips that device for
// this cycle and leaves the remembered answer untouched, so the next
// successful read still produces the correct edge (logged, never
// fabricated). Implements fwcollect.EventSource: the whole table judged per
// cycle, single consumer (the detection loop) — the state map needs no
// locking.
type DropCardSource struct {
	chipHealthReader ChipHealthReader
	dropped          map[string]bool // device id -> last probe answer (true = dropped)
	chipHealthErrors map[string]string
}

// Compile-time check: the drop-card source satisfies EventSource.
var _ fwcollect.EventSource = (*DropCardSource)(nil)

// Name marks the drop-card origin: the synthesized events and their
// produced-event log line carry it (the EventSource identity contract).
func (d *DropCardSource) Name() string { return npu.DropCardSource }

// NewDropCardSource builds the drop-card source over the injected health
// probe (the domain reader, matching the ChipHealthReader contract in
// ports.go).
func NewDropCardSource(chipHealthReader ChipHealthReader) *DropCardSource {
	return &DropCardSource{
		chipHealthReader: chipHealthReader,
		dropped:          make(map[string]bool),
		chipHealthErrors: make(map[string]string),
	}
}

// DrainFaultEvents judges every device of the handed-over table: each
// device's probe answer is compared against the remembered one and the edge
// becomes exactly one synthesized event (occur on dropping, recover on
// coming back). The per-device iteration order is unspecified (map order).
// Never fails: a probe error logs and skips that device's cycle, keeping
// the edge state for the next successful read.
func (d *DropCardSource) DrainFaultEvents(_ *common.CycleData,
	devs map[string]*common.DeviceStatus) []common.FaultEvent {
	var out []common.FaultEvent
	for _, dev := range devs {
		ready, err := d.chipHealthReader.ChipReady(context.Background(), dev.ID)
		if err != nil {
			message := err.Error()
			if previous, exists := d.chipHealthErrors[dev.ID]; !exists || previous != message {
				hwlog.RunLog.Errorf("%s/%s: health probe of device %s failed: %v",
					npu.DomainName, d.Name(), dev.ID, err)
				d.chipHealthErrors[dev.ID] = message
			}
			continue
		}
		delete(d.chipHealthErrors, dev.ID)
		dropped := !ready
		if d.dropped[dev.ID] == dropped {
			continue
		}
		d.dropped[dev.ID] = dropped

		assertion := common.AssertionRecover
		if dropped {
			assertion = common.AssertionOccur
		}
		now := time.Now().UnixMilli()
		ev := common.FaultEvent{
			Domain:      dev.Domain,
			ID:          dev.ID,
			Code:        npu.FormatFaultCode(CardDropFaultCode),
			OccurTime:   now,
			ReceiveTime: now,
			Assertion:   assertion,
			Source:      d.Name(),
		}
		out = append(out, ev)
	}
	return out
}
