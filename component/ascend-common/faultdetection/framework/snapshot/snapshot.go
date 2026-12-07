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

package snapshot

import (
	"context"
	"fmt"
	"maps"

	"ascend-common/faultdetection/common"
)

// BaseSnapshotter copies device identity and active faults.
type BaseSnapshotter struct{}

const baseSnapshotterName = common.SharedLogPrefix + "base-snapshotter"

func (BaseSnapshotter) Name() string { return baseSnapshotterName }

func (BaseSnapshotter) Snapshot(_ context.Context, dst *common.DeviceFaultSnapshot,
	device *common.DeviceStatus, _ *common.CycleData) error {
	dst.Domain = device.Domain
	dst.DeviceID = device.ID
	dst.Faults = make(map[string][]common.FaultSnapshot, len(device.Faults))
	for code, records := range device.Faults {
		faults := make([]common.FaultSnapshot, len(records))
		for i, record := range records {
			faults[i].FaultRecord = record
		}
		dst.Faults[code] = faults
	}
	return nil
}

// HealthResult holds one dimension's health verdict and effective fault level.
// An empty level means the dimension has no effective fault level.
type HealthResult struct {
	State           string
	RescheduleLevel string
}

// HealthRule decides one dimension from the copied faults and cycle config.
// Each rule defines its own membership and health threshold.
type HealthRule interface {
	// Name returns the plugin name for logging and validation; it should be
	// unique within its stage list of one profile
	Name() string
	// Dimension returns a unique health dimension name.
	Dimension() string
	// HealthyState returns the health and effective level of the dimension.
	HealthyState(snapshot *common.DeviceFaultSnapshot, cfg common.ConfigSnapshot) HealthResult
}

// HealthSnapshotter publishes the conclusions of the assembled dimension rules.
type HealthSnapshotter struct {
	name  string
	rules []HealthRule
}

// NewHealthSnapshotter assembles a health plugin for the Snapshot stage.
func NewHealthSnapshotter(name string, rules ...HealthRule) *HealthSnapshotter {
	return &HealthSnapshotter{name: name, rules: rules}
}

func (h *HealthSnapshotter) Name() string { return h.name }

func (h *HealthSnapshotter) Snapshot(_ context.Context, dst *common.DeviceFaultSnapshot,
	_ *common.DeviceStatus, cycle *common.CycleData) error {
	if len(h.rules) == 0 {
		return nil
	}
	health := make(map[string]string, len(dst.Health)+len(h.rules))
	maps.Copy(health, dst.Health)
	for _, rule := range h.rules {
		dimension := rule.Dimension()
		result := rule.HealthyState(dst, cycle.Config)
		health[dimension] = result.State
		if result.RescheduleLevel == "" {
			delete(dst.RescheduleLevels, dimension)
			continue
		}
		if dst.RescheduleLevels == nil {
			dst.RescheduleLevels = make(map[string]string, len(h.rules))
		}
		dst.RescheduleLevels[dimension] = result.RescheduleLevel
	}
	dst.Health = health
	return nil
}

// ValidateDimensions adds the rule dimensions to the profile's set and checks their uniqueness.
func ValidateDimensions(h *HealthSnapshotter, dimensions map[string]struct{}) error {
	for _, rule := range h.rules {
		if rule == nil {
			return fmt.Errorf("health rule is nil")
		}
		dimension := rule.Dimension()
		if dimension == "" {
			return fmt.Errorf("health rule dimension is empty")
		}
		if _, ok := dimensions[dimension]; ok {
			return fmt.Errorf("duplicated health dimension: %s", dimension)
		}
		dimensions[dimension] = struct{}{}
	}
	return nil
}
