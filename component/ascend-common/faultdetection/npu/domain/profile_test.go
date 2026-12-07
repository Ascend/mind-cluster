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
	"context"
	"slices"
	"testing"

	"ascend-common/devmanager"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/config"
	"ascend-common/faultdetection/npu/health"
)

func TestAscend950ProfileAssembly(t *testing.T) {
	frames := testFrameService(t, npu.DomainName)
	sharedFrames := testFrameService(t, "")
	wantReporters := []framework.Reporter{frames, sharedFrames}
	profile := NewAscend950Profile(adapter.NewDcmiReader(&devmanager.DeviceManagerMock{}), config.Empty(), wantReporters)
	if profile.Domain() != npu.DomainName || profile.Name() != "Ascend950" {
		t.Errorf("profile identity = %s/%s", profile.Domain(), profile.Name())
	}
	if profile.CycleWakeups() == nil {
		t.Error("profile did not provide its subscription wakeup channel")
	}

	collectors := profile.Collectors()
	checkPluginNames(t, "Collect", collectors,
		"dcmi-subscription-collector", "drop-card-collector", "chip-diff-collector",
		"ub-diff-collector", "uboe-diff-collector")
	if !slices.Equal(collectors, profile.Collectors()) {
		t.Error("reading the profile rebuilt the collectors")
	}
	checkPluginNames(t, "Flush", profile.Flushers(),
		"npu/chip-flusher", "npu/ub-flusher", "npu/once-flusher", "npu/uboe-flusher")
	checkPluginNames(t, "Correlate", profile.Correlators(), "npu/ub-correlator", "npu/uboe-correlator")
	checkPluginNames(t, "AfterReport", profile.AfterReporters(), "npu/deferred-recovery-revoker", "npu/once-revoker")
	checkPluginNames(t, "Escalate", profile.Escalators())

	snapshotters := profile.Snapshotters()
	checkPluginNames(t, "Snapshot", snapshotters, "npu/plane-snapshotter", "npu/health-snapshotter")

	reporters := profile.Reporters()
	checkPluginNames(t, "Report", reporters, "npu/frame-ring-reporter", "shared/frame-ring-reporter")
	if !slices.Equal(reporters, wantReporters) {
		t.Fatalf("profile reporters = %v, want %v in the injected order", reporters, wantReporters)
	}
	snapshot := common.DeviceFaultSnapshot{
		Domain: npu.DomainName, DeviceID: "0",
		Faults: map[string][]common.FaultSnapshot{
			"81078607": {{FaultRecord: common.FaultRecord{
				Code: npu.FormatFaultCode(npu.UboePortDownCode), RescheduleLevel: npu.LevelNotHandleFault,
				Extensions: map[string]any{"internal": "private"},
			}}},
			"110000002": {{FaultRecord: common.FaultRecord{
				Code: npu.FormatFaultCode(0x110000002), Origin: common.OriginDerived, RescheduleLevel: "SubHealthFault",
			}}},
			"81b18603": {{FaultRecord: common.FaultRecord{
				Code: npu.FormatFaultCode(npu.UBPortDownCode), RescheduleLevel: npu.LevelNotHandleFault,
			}}},
			"80e21007": {{FaultRecord: common.FaultRecord{
				Code: npu.FormatFaultCode(0x80e21007), RescheduleLevel: npu.LevelNotHandleFault,
			}}},
		},
	}
	ctx := context.Background()
	cycle := &common.CycleData{Config: config.Empty().Current()}
	for _, plugin := range snapshotters {
		if err := plugin.Snapshot(ctx, &snapshot, nil, cycle); err != nil {
			t.Fatal(err)
		}
	}
	if err := reporters[0].Report(ctx, []common.DeviceFaultSnapshot{snapshot}); err != nil {
		t.Fatal(err)
	}

	frame, err := frames.GetSnapshot(ctx)
	if err != nil {
		t.Fatalf("read frame from injected service: %v", err)
	}
	if frame.Devices[0].Health[health.DimensionChip] != common.HealthHealthy ||
		frame.Devices[0].Health[health.DimensionNetwork] != common.HealthUnhealthy {
		t.Fatalf("unexpected health: %v", frame.Devices[0].Health)
	}
	if levels := frame.Devices[0].RescheduleLevels; levels[health.DimensionChip] != npu.LevelNotHandleFault ||
		levels[health.DimensionNetwork] != "SubHealthFault" {
		t.Fatalf("unexpected dimension levels: %v", levels)
	}
	want := map[string]string{
		"81078607": npu.PlaneParameter, "110000002": npu.PlaneParameter,
		"81b18603": npu.PlaneHyperPlane, "80e21007": npu.PlaneChip,
	}
	faults := frame.Devices[0].Faults
	if len(faults) != len(want) {
		t.Fatalf("published %d faults, want %d", len(faults), len(want))
	}
	for _, fault := range faults {
		if len(fault.Extensions) != 1 || fault.Extensions[npu.FaultExtensionPlane] != want[fault.Code] {
			t.Errorf("fault %s extensions = %v, want plane %q", fault.Code, fault.Extensions, want[fault.Code])
		}
	}

	// Reclassifying the active faults on the next cycle must publish a new
	// frame and leave the old classification available for replay.
	cycle.Config = chipOnlyConfig{cycle.Config}
	for _, plugin := range snapshotters {
		if err := plugin.Snapshot(ctx, &snapshot, nil, cycle); err != nil {
			t.Fatal(err)
		}
	}
	if err := reporters[0].Report(ctx, []common.DeviceFaultSnapshot{snapshot}); err != nil {
		t.Fatal(err)
	}
	next, err := frames.GetSnapshot(ctx)
	if err != nil {
		t.Fatalf("read reclassified frame: %v", err)
	}
	if next.Version != frame.Version+1 || next.Devices[0].Health[health.DimensionNetwork] != common.HealthHealthy {
		t.Fatalf("new config did not change the published health: %+v", next)
	}
	if levels := next.Devices[0].RescheduleLevels; levels[health.DimensionChip] != "SubHealthFault" ||
		levels[health.DimensionNetwork] != "" {
		t.Fatalf("unexpected dimension levels after reclassification: %v", levels)
	}
	if frame.Devices[0].RescheduleLevels[health.DimensionNetwork] != "SubHealthFault" {
		t.Fatal("reclassification changed the previous frame's dimension levels")
	}
	if next.Devices[0].Faults[0].Extensions[npu.FaultExtensionPlane] != npu.PlaneChip ||
		frame.Devices[0].Faults[0].Extensions[npu.FaultExtensionPlane] != npu.PlaneParameter ||
		frame.Devices[0].Health[health.DimensionNetwork] != common.HealthUnhealthy {
		t.Fatal("reclassification did not preserve the previous frame")
	}
}

type chipOnlyConfig struct{ common.ConfigSnapshot }

func (chipOnlyConfig) PlaneOf(int64) string { return npu.PlaneChip }

func checkPluginNames[P interface{ Name() string }](t *testing.T, stage string, plugins []P, want ...string) {
	t.Helper()
	got := make([]string, len(plugins))
	for i, plugin := range plugins {
		got[i] = plugin.Name()
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s plugins = %v, want %v", stage, got, want)
	}
}
