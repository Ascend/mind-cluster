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
	"fmt"

	"ascend-common/faultdetection/framework/snapshot"
)

// The stage-kind vocabulary: the stage names the validation error messages
// spell out, one constant per stage kind.
const (
	// stageKindCollector names the Collect stage kind
	stageKindCollector = "collector"
	// stageKindFlusher names the Flush stage kind
	stageKindFlusher = "flusher"
	// stageKindReporter names the Report stage kind
	stageKindReporter = "reporter"
	// stageKindAfterReporter names the AfterReport stage kind
	stageKindAfterReporter = "after-reporter"
	// stageKindCorrelator names the Correlate stage kind
	stageKindCorrelator = "correlator"
	// stageKindEscalator names the Escalate stage kind
	stageKindEscalator   = "escalator"
	stageKindSnapshotter = "snapshotter"
)

// ValidateProfile checks the profile identity, required plugins, plugin names,
// execution orders, and health rules before detector construction.
func ValidateProfile(profile DetectionProfile) error {
	if err := checkIdentity(profile); err != nil {
		return err
	}
	if err := checkNecessaryStages(profile); err != nil {
		return err
	}
	snapshotters := profile.Snapshotters()
	if err := checkPluginNames(profile, snapshotters); err != nil {
		return err
	}
	if err := checkPluginOrders(profile); err != nil {
		return err
	}
	return checkHealthRules(snapshotters)
}

func checkIdentity(profile DetectionProfile) error {
	if profile == nil {
		return fmt.Errorf("detection profile is nil")
	}
	if profile.Name() == "" {
		return fmt.Errorf("detection profile name is empty")
	}
	if profile.Domain() == "" {
		return fmt.Errorf("detection profile domain is empty")
	}
	return nil
}

func checkNecessaryStages(profile DetectionProfile) error {
	name := profile.Name()
	if len(profile.Collectors()) == 0 {
		return fmt.Errorf("profile %s assembles no %s", name, stageKindCollector)
	}
	if len(profile.Flushers()) == 0 {
		return fmt.Errorf("profile %s assembles no %s", name, stageKindFlusher)
	}
	if len(profile.Reporters()) == 0 {
		return fmt.Errorf("profile %s assembles no %s", name, stageKindReporter)
	}
	return nil
}

func checkPluginNames(profile DetectionProfile, snapshotters []Snapshotter) error {
	pluginLists := []struct {
		kind    string
		plugins []any
	}{
		{stageKindCollector, toAny(profile.Collectors())},
		{stageKindFlusher, toAny(profile.Flushers())},
		{stageKindCorrelator, toAny(profile.Correlators())},
		{stageKindEscalator, toAny(profile.Escalators())},
		{stageKindSnapshotter, append([]any{snapshot.BaseSnapshotter{}}, toAny(snapshotters)...)},
		{stageKindReporter, toAny(profile.Reporters())},
		{stageKindAfterReporter, toAny(profile.AfterReporters())},
	}
	for _, list := range pluginLists {
		if err := checkUniqueNames(list.kind, list.plugins); err != nil {
			return err
		}
	}
	return nil
}

func checkPluginOrders(profile DetectionProfile) error {
	if err := checkUniqueOrders(stageKindCorrelator, profile.Correlators()); err != nil {
		return err
	}
	return checkUniqueOrders(stageKindEscalator, profile.Escalators())
}

func checkHealthRules(snapshotters []Snapshotter) error {
	dimensions := make(map[string]struct{})
	for _, plugin := range snapshotters {
		health, ok := plugin.(*snapshot.HealthSnapshotter)
		if !ok {
			continue
		}
		if err := snapshot.ValidateDimensions(health, dimensions); err != nil {
			return err
		}
	}
	return nil
}

func checkUniqueNames(kind string, plugins []any) error {
	seen := make(map[string]struct{}, len(plugins))
	for _, p := range plugins {
		if p == nil {
			return fmt.Errorf("%s plugin is nil", kind)
		}
		n, ok := p.(interface{ Name() string })
		if !ok {
			return fmt.Errorf("%s plugin %T carries no name", kind, p)
		}
		name := n.Name()
		if _, ok := seen[name]; ok {
			return fmt.Errorf("duplicated %s plugin name: %s", kind, name)
		}
		seen[name] = struct{}{}
	}
	return nil
}

func checkUniqueOrders[T interface{ Order() int }](kind string, plugins []T) error {
	seen := make(map[int]struct{}, len(plugins))
	for _, plugin := range plugins {
		order := plugin.Order()
		if _, ok := seen[order]; ok {
			return fmt.Errorf("duplicated %s order: %d", kind, order)
		}
		seen[order] = struct{}{}
	}
	return nil
}

func toAny[T any](plugins []T) []any {
	out := make([]any, len(plugins))
	for i, p := range plugins {
		out[i] = p
	}
	return out
}
