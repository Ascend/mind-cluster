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

package reporter

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"sort"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
)

// ringReporterName is the reporter's identity in logs and validation.
const ringReporterName = "frame-ring-reporter"

// RingReporter publishes full snapshots to the frame ring from the detection loop.
type RingReporter struct {
	name string
	ring *FrameRing
	// last is the payload of the last appended frame; nil before the
	// first report
	last []common.DeviceFaultReport
}

// NewRingReporter creates a reporter with an optional domain prefix for its name.
func NewRingReporter(ring *FrameRing, domain ...string) *RingReporter {
	name := common.SharedLogPrefix + ringReporterName
	if len(domain) > 0 && domain[0] != "" {
		name = domain[0] + "/" + ringReporterName
	}
	return &RingReporter{name: name, ring: ring}
}

// Name identifies the reporter in logs and validation.
func (rr *RingReporter) Name() string { return rr.name }

// Report appends the baseline and subsequent changed payloads. Each append
// logs the device health states and effective fault levels.
func (rr *RingReporter) Report(_ context.Context,
	snapshots []common.DeviceFaultSnapshot) error {
	if rr.ring == nil {
		return fmt.Errorf("frame ring is nil")
	}
	reports := make([]common.DeviceFaultReport, len(snapshots))
	for i := range snapshots {
		reports[i] = toReport(&snapshots[i])
	}
	if rr.last != nil && reflect.DeepEqual(rr.last, reports) {
		return nil
	}
	rr.last = reports
	version := rr.ring.Append(reports)
	for _, report := range reports {
		hwlog.RunLog.Infof("%s: device summary version=%d device=%s faults=%d health=%v rescheduleLevels=%v",
			rr.Name(), version, report.DeviceID, len(report.Faults), report.Health, report.RescheduleLevels)
	}
	return nil
}

// toReport converts one snapshot to a report and sorts its fault items by code.
func toReport(snapshot *common.DeviceFaultSnapshot) common.DeviceFaultReport {
	report := common.DeviceFaultReport{
		Domain:           snapshot.Domain,
		DeviceID:         snapshot.DeviceID,
		Health:           maps.Clone(snapshot.Health),
		RescheduleLevels: maps.Clone(snapshot.RescheduleLevels),
	}
	for _, records := range snapshot.Faults {
		for i := range records {
			item := common.FaultItem{
				Code:            records[i].Code,
				Time:            records[i].FirstOccurTime,
				Severity:        records[i].Severity,
				RescheduleLevel: records[i].RescheduleLevel,
				Extensions:      maps.Clone(records[i].PublishedExtensions),
			}
			report.Faults = append(report.Faults, item)
		}
	}
	sort.Slice(report.Faults, func(i, j int) bool {
		return report.Faults[i].Code < report.Faults[j].Code
	})
	return report
}
