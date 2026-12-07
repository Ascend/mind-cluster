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

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
)

// EventSource returns a batch of fault events once per cycle.
// Each source decides which devices to read or which buffered events to drain.
type EventSource interface {
	// Name is the source's identity string: the unified FaultEvent.Source
	// field and the produced-event log line both carry it, so an event
	// traces back to its origin source by one vocabulary
	Name() string
	// DrainFaultEvents returns the source batch. The detection loop is its sole caller.
	DrainFaultEvents(cycle *common.CycleData,
		devs map[string]*common.DeviceStatus) []common.FaultEvent
}

// SourceCollector appends one source batch to the cycle event stream.
type SourceCollector struct {
	source EventSource
}

var _ framework.Collector = (*SourceCollector)(nil)

const collectorNameSuffix = "-collector"

// Name identifies the collector by its event source.
func (c *SourceCollector) Name() string { return c.source.Name() + collectorNameSuffix }

// NewSourceCollector wraps an event source as a collector.
func NewSourceCollector(source EventSource) *SourceCollector {
	return &SourceCollector{source: source}
}

// Collect drains the source and logs the events it appends to the cycle.
func (c *SourceCollector) Collect(_ context.Context,
	cycle *common.CycleData, devices map[string]*common.DeviceStatus) error {
	events := c.source.DrainFaultEvents(cycle, devices)
	for _, event := range events {
		logEvent(event)
	}
	cycle.EventStream = append(cycle.EventStream, events...)
	return nil
}

// logEvent records each event entering the cycle stream once.
func logEvent(event common.FaultEvent) {
	hwlog.RunLog.Infof("domain=%s source=%s code=%s assertion=%s event=%+v",
		event.Domain, event.Source, event.Code, event.Assertion, event)
}
