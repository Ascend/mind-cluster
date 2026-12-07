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

package domain

import (
	"slices"

	"ascend-common/faultdetection/framework"
	fwcollect "ascend-common/faultdetection/framework/collect"
	"ascend-common/faultdetection/framework/schedule"
	fwsnapshot "ascend-common/faultdetection/framework/snapshot"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/afterreport"
	"ascend-common/faultdetection/npu/collect"
	"ascend-common/faultdetection/npu/config"
	"ascend-common/faultdetection/npu/correlate"
	"ascend-common/faultdetection/npu/flusher"
	"ascend-common/faultdetection/npu/health"
	"ascend-common/faultdetection/npu/snapshot"
)

// ascend950ProfileName is the generation profile name, unique across the
// library.
const ascend950ProfileName = "Ascend950"

const healthSnapshotterName = "npu/health-snapshotter"

// The after-report chain names: one revoker per chain over its own shared
// store, the name carrying the chain's feature semantics.
const (
	// revokerDeferredName names the deferred-recovery revoker chain
	revokerDeferredName = "npu/deferred-recovery-revoker"
	// revokerOnceName names the once revocation revoker chain
	revokerOnceName = "npu/once-revoker"
)

// Ascend950Profile holds the Ascend950 stages and their shared runtime state.
type Ascend950Profile struct {
	reader *adapter.DcmiReader
	cfg    *config.Config
	// cycleWakeups carries subscription notifications to the detector.
	cycleWakeups <-chan struct{}
	collectors   []framework.Collector
	flushers     []framework.Flusher
	correlators  []framework.Correlator
	// snapshotters classify fault planes and judge health in assembly order.
	snapshotters   []framework.Snapshotter
	reporters      []framework.Reporter
	afterReporters []framework.AfterReporter
	// pendings is shared by the chip, UB and UBoE flushers and the recovery revoker.
	pendings *flusher.PendingRevokes
	// oncePendings is shared by the one-time fault flusher and its revoker.
	oncePendings *flusher.PendingRevokes
	// ubWindow is opened by the UB flusher and closed by the UB correlator.
	ubWindow *flusher.UBCycleWindow
}

var (
	_ framework.DetectionProfile    = (*Ascend950Profile)(nil)
	_ framework.CycleWakeupProvider = (*Ascend950Profile)(nil)
)

// NewAscend950Profile assembles the stages and attempts to subscribe to DCMI events.
func NewAscend950Profile(reader *adapter.DcmiReader, cfg *config.Config, reporters []framework.Reporter) *Ascend950Profile {
	pendings := flusher.NewPendingRevokes()
	oncePendings := flusher.NewPendingRevokes()
	ubWindow := flusher.NewUBCycleWindow()
	trigger := schedule.NewCycleTrigger()
	subs := collect.NewDcmiEventSource(reader, nil, trigger)
	return &Ascend950Profile{
		reader:       reader,
		cfg:          cfg,
		cycleWakeups: trigger.Wakeups(),
		collectors: []framework.Collector{
			fwcollect.NewSourceCollector(subs),
			fwcollect.NewSourceCollector(collect.NewDropCardSource(reader)),
			fwcollect.NewSourceCollector(collect.NewDiffSource(subs, reader, cfg)),
			fwcollect.NewSourceCollector(collect.NewUBDiffSource(subs, reader, reader, cfg)),
			fwcollect.NewSourceCollector(collect.NewUboeSource(subs, reader, reader, cfg)),
		},
		flushers: []framework.Flusher{
			flusher.NewBaseChipFlush(cfg, reader, pendings),
			flusher.NewUBHyperPlaneFlush(cfg, reader, pendings, ubWindow),
			flusher.NewOnceFlush(oncePendings),
			flusher.NewUboeFlush(cfg, pendings),
		},
		correlators: []framework.Correlator{
			correlate.NewUBCorrelator(ubWindow, cfg),
			correlate.NewUboeCorrelator(cfg, reader),
		},
		snapshotters: []framework.Snapshotter{
			snapshot.PlaneSnapshotter{},
			fwsnapshot.NewHealthSnapshotter(healthSnapshotterName, health.NewChipRule(), health.NewNetworkRule()),
		},
		afterReporters: []framework.AfterReporter{
			afterreport.NewRevoker(revokerDeferredName, pendings),
			afterreport.NewRevoker(revokerOnceName, oncePendings),
		},
		pendings:     pendings,
		oncePendings: oncePendings,
		ubWindow:     ubWindow,
		reporters:    slices.Clone(reporters),
	}
}

// Name returns the generation profile name, unique across the library.
func (p *Ascend950Profile) Name() string {
	return ascend950ProfileName
}

// Domain returns the fault source the profile belongs to.
func (p *Ascend950Profile) Domain() string {
	return npu.DomainName
}

// CycleWakeups returns the subscription's wakeup channel.
func (p *Ascend950Profile) CycleWakeups() <-chan struct{} {
	return p.cycleWakeups
}

// Collectors returns the subscription, drop-card, chip diff, UB diff and UBoE diff collectors in order.
func (p *Ascend950Profile) Collectors() []framework.Collector {
	return p.collectors
}

// Flushers returns the chip, UB, one-time and UBoE flushers in execution order.
func (p *Ascend950Profile) Flushers() []framework.Flusher {
	return p.flushers
}

// Correlators returns the UB window correlator and UBoE port-count correlator.
func (p *Ascend950Profile) Correlators() []framework.Correlator {
	return p.correlators
}

// Escalators returns nil because the Ascend950 profile has no escalation rules.
func (p *Ascend950Profile) Escalators() []framework.Escalator {
	return nil
}

// Snapshotters classifies fault planes before judging device health.
func (p *Ascend950Profile) Snapshotters() []framework.Snapshotter {
	return p.snapshotters
}

// Reporters returns the runtime's reporters in assembly order.
func (p *Ascend950Profile) Reporters() []framework.Reporter {
	return p.reporters
}

// AfterReporters returns the deferred-recovery and one-time fault revokers.
func (p *Ascend950Profile) AfterReporters() []framework.AfterReporter {
	return p.afterReporters
}
