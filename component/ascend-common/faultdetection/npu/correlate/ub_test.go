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

package correlate

import (
	"context"
	"strconv"
	"testing"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
	"ascend-common/faultdetection/npu/flusher"
)

// correlateDevice builds one device state with an initialized fault table.
func correlateDevice(id string) *common.DeviceStatus {
	return &common.DeviceStatus{
		Domain: "npu",
		ID:     id,
		Faults: map[string][]common.FaultRecord{},
	}
}

// landRaw lands one raw record (the flush stage's transfer product).
func landRaw(dev *common.DeviceStatus, code int64, occur int64) {
	dev.Faults[npu.FormatFaultCode(code)] = append(dev.Faults[npu.FormatFaultCode(code)],
		common.FaultRecord{Code: npu.FormatFaultCode(code), FirstOccurTime: occur, Origin: common.OriginRaw})
}

// landDerived lands one derived record.
func landDerived(dev *common.DeviceStatus, code int64, occur int64) {
	dev.Faults[npu.FormatFaultCode(code)] = append(dev.Faults[npu.FormatFaultCode(code)],
		common.FaultRecord{Code: npu.FormatFaultCode(code), FirstOccurTime: occur, Origin: common.OriginDerived})
}

// derivedOf fetches the head derived record of the code; ok is false when
// the device carries none.
func derivedOf(dev *common.DeviceStatus, code int64) (common.FaultRecord, bool) {
	for _, record := range dev.Faults[npu.FormatFaultCode(code)] {
		if record.Origin == common.OriginDerived {
			return record, true
		}
	}
	return common.FaultRecord{}, false
}

// expiredOccurWindow builds a window machine whose occur window has run
// its full period — the correlate's clock judgement closes it (the two
// minutes planted leave the one-minute window safely behind).
func expiredOccurWindow() *flusher.UBCycleWindow {
	window := flusher.NewUBCycleWindow()
	window.State = npu.UBWindowOccurring
	window.Entered = time.Now().UnixMilli() - 2*int64(time.Minute/time.Millisecond)
	return window
}

// expiredRecoverWindow builds a window machine whose recover window has
// run its full period (the eleven minutes planted leave the ten-minute
// window safely behind).
func expiredRecoverWindow() *flusher.UBCycleWindow {
	window := flusher.NewUBCycleWindow()
	window.State = npu.UBWindowRecovering
	window.Entered = time.Now().UnixMilli() - 11*int64(time.Minute/time.Millisecond)
	return window
}

func TestUBRecoverTimeoutKeepsNodeSubHealthWhenAllDevicesStillDown(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	const deviceCount = 8
	devices := make(map[string]*common.DeviceStatus, deviceCount)
	for id := 0; id < deviceCount; id++ {
		dev := correlateDevice(strconv.Itoa(id))
		landRaw(dev, npu.UBPortDownCode, 1000)
		landDerived(dev, npu.UBSeparateFaultCode, 1000)
		devices[dev.ID] = dev
	}
	// A partial port recovery leaves the last device's raw UB record active.
	window := expiredRecoverWindow()
	cfg := config.NewConfig("../config/data/faultCode.json")
	if err := NewUBCorrelator(window, cfg).Correlate(context.Background(), devices,
		&common.CycleData{Config: cfg.Current()}); err != nil {
		t.Fatalf("correlate: %v", err)
	}
	if window.State != npu.UBWindowIdle {
		t.Fatalf("recovery window still open: %v", window.State)
	}
	for _, dev := range devices {
		if record, ok := derivedOf(dev, npu.UBSubHealFaultCode); !ok || record.RescheduleLevel != "SubHealthFault" {
			t.Errorf("device %s: missing UB sub-health: %+v", dev.ID, record)
		}
		if _, ok := derivedOf(dev, npu.UBSeparateFaultCode); ok {
			t.Errorf("device %s: stale UB isolation", dev.ID)
		}
	}
}

// TestUBCorrelateEarlyOccurClosure: a converged occur batch closes the
// window early and swaps in the whole-node sub-health — the separate
// codes revoke, the sub-health derives on every device.
func TestUBCorrelateEarlyOccurClosure(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	window := flusher.NewUBCycleWindow()
	window.State = npu.UBWindowOccurring
	window.Entered = 1000
	a, b := correlateDevice("0"), correlateDevice("1")
	landRaw(a, npu.UBPortDownCode, 500)
	landRaw(b, npu.UBPortDownCode, 900)
	landDerived(a, npu.UBSeparateFaultCode, 400) // a stale separate to sweep
	cfg := config.NewConfig("../config/data/faultCode.json")
	correlator := NewUBCorrelator(window, cfg)

	if err := correlator.Correlate(context.Background(),
		map[string]*common.DeviceStatus{"0": a, "1": b},
		&common.CycleData{Config: cfg.Current()}); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	if window.State != npu.UBWindowIdle {
		t.Errorf("window state = %d, want idle (early closure)", window.State)
	}
	for _, dev := range []*common.DeviceStatus{a, b} {
		record, ok := derivedOf(dev, npu.UBSubHealFaultCode)
		if !ok {
			t.Fatalf("device %s: no derived sub-health", dev.ID)
		}
		if record.Origin != common.OriginDerived || record.FirstOccurTime == 0 {
			t.Errorf("device %s: sub-health record = %+v", dev.ID, record)
		}
		if record.RescheduleLevel != "SubHealthFault" {
			t.Errorf("device %s: derived level = %q, want SubHealthFault", dev.ID, record.RescheduleLevel)
		}
		if _, ok := derivedOf(dev, npu.UBSeparateFaultCode); ok {
			t.Errorf("device %s: the separate code survived the epoch", dev.ID)
		}
	}
	// the raw records stay untouched
	if records := a.Faults[npu.FormatFaultCode(npu.UBPortDownCode)]; len(records) != 1 ||
		records[0].Origin != common.OriginRaw {
		t.Errorf("the raw UB-port-down record was modified")
	}
}

// TestUBCorrelateEarlyRecoverClosure: a converged recover batch closes the
// window early and revokes every derived hyper-plane code.
func TestUBCorrelateEarlyRecoverClosure(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	window := flusher.NewUBCycleWindow()
	window.State = npu.UBWindowRecovering
	window.Entered = 1000
	a, b := correlateDevice("0"), correlateDevice("1")
	landDerived(a, npu.UBSeparateFaultCode, 400)
	landDerived(b, npu.UBSubHealFaultCode, 400)
	correlator := NewUBCorrelator(window, config.Empty())

	if err := correlator.Correlate(context.Background(),
		map[string]*common.DeviceStatus{"0": a, "1": b},
		&common.CycleData{Config: config.Empty()}); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	if window.State != npu.UBWindowIdle {
		t.Errorf("window state = %d, want idle (early closure)", window.State)
	}
	for _, dev := range []*common.DeviceStatus{a, b} {
		if _, ok := derivedOf(dev, npu.UBSeparateFaultCode); ok {
			t.Errorf("device %s: separate survived the recovery", dev.ID)
		}
		if _, ok := derivedOf(dev, npu.UBSubHealFaultCode); ok {
			t.Errorf("device %s: sub-health survived the recovery", dev.ID)
		}
	}
}

// TestUBCorrelateOccurTimeoutSwapsIsolation: the clock-driven closure
// of a partial batch swaps in the per-device isolation — carriers derive
// it anchored at the raw record, recovered devices sweep their derived
// codes.
func TestUBCorrelateOccurTimeoutSwapsIsolation(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	a, b := correlateDevice("0"), correlateDevice("1")
	landRaw(a, npu.UBPortDownCode, 1000)
	landDerived(a, npu.UBSubHealFaultCode, 900) // a stale sub-health to replace
	landDerived(b, npu.UBSeparateFaultCode, 900)
	window := expiredOccurWindow()
	correlator := NewUBCorrelator(window, config.Empty())
	cfg := common.NewStaticConfigSource(&common.FaultCodeTable{Codes: map[string]string{
		"020001002": npu.LevelPreSeparateNPU,
	}}, nil, npu.UnknownCodeLevel, nil)

	if err := correlator.Correlate(context.Background(),
		map[string]*common.DeviceStatus{"0": a, "1": b},
		&common.CycleData{Config: cfg}); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	if window.State != npu.UBWindowIdle {
		t.Errorf("window state = %d, want idle (the clock closure)", window.State)
	}
	record, ok := derivedOf(a, npu.UBSeparateFaultCode)
	if !ok {
		t.Fatalf("device 0: no derived separate after the timeout")
	}
	if record.FirstOccurTime != 1000 {
		t.Errorf("device 0: separate anchored at %d, want the raw record's 1000", record.FirstOccurTime)
	}
	if record.RescheduleLevel != npu.LevelPreSeparateNPU {
		t.Errorf("device 0: derived level = %q, want %s", record.RescheduleLevel, npu.LevelPreSeparateNPU)
	}
	if _, ok := derivedOf(a, npu.UBSubHealFaultCode); ok {
		t.Errorf("device 0: the stale sub-health survived the isolation")
	}
	if _, ok := derivedOf(b, npu.UBSeparateFaultCode); ok {
		t.Errorf("device 1: the recovered device kept its separate code")
	}
}

// TestUBCorrelateRecoverTimeoutSwapsIsolation covers a partial UB fault.
func TestUBCorrelateRecoverTimeoutSwapsIsolation(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	a, b := correlateDevice("0"), correlateDevice("1")
	landRaw(a, npu.UBPortDownCode, 1000)
	landDerived(a, npu.UBSubHealFaultCode, 900)
	landDerived(b, npu.UBSubHealFaultCode, 900)
	window := expiredRecoverWindow()
	correlator := NewUBCorrelator(window, config.Empty())

	if err := correlator.Correlate(context.Background(),
		map[string]*common.DeviceStatus{"0": a, "1": b},
		&common.CycleData{Config: config.Empty()}); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	if window.State != npu.UBWindowIdle {
		t.Errorf("window state = %d, want idle (the clock closure)", window.State)
	}

	if record, ok := derivedOf(a, npu.UBSeparateFaultCode); !ok || record.FirstOccurTime != 1000 {
		t.Errorf("device 0: isolation = (%+v, %v), want separate anchored at 1000", record, ok)
	}
	if _, ok := derivedOf(a, npu.UBSubHealFaultCode); ok {
		t.Errorf("device 0: the sub-health survived the isolation")
	}
	if _, ok := derivedOf(b, npu.UBSubHealFaultCode); ok {
		t.Errorf("device 1: the recovered device kept its sub-health")
	}
}

// TestUBCorrelateRunningWindowKeeps: a running window with no closure yet
// freezes the outward verdicts — nothing swaps, nothing revokes.
func TestUBCorrelateRunningWindowKeeps(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	window := flusher.NewUBCycleWindow()
	window.State = npu.UBWindowRecovering
	window.Entered = time.Now().UnixMilli()
	a := correlateDevice("0")
	landRaw(a, npu.UBPortDownCode, 500)
	landDerived(a, npu.UBSubHealFaultCode, 400)
	correlator := NewUBCorrelator(window, config.Empty())

	if err := correlator.Correlate(context.Background(),
		map[string]*common.DeviceStatus{"0": a},
		&common.CycleData{Config: config.Empty()}); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	if window.State != npu.UBWindowRecovering {
		t.Errorf("window state = %d, want recovering (still running)", window.State)
	}
	if _, ok := derivedOf(a, npu.UBSubHealFaultCode); !ok {
		t.Error("the running window must keep the swapped-in sub-health")
	}
}

// TestUBCorrelateRepeatedSwapKeepsOccur: repeated swaps of the same
// verdict never reset the derived record's first occurrence.
func TestUBCorrelateRepeatedSwapKeepsOccur(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	a, b := correlateDevice("0"), correlateDevice("1")
	landRaw(a, npu.UBPortDownCode, 1000)
	// b carries no raw record: the cluster view never converges, so the
	// clock closure (not the early one) drives the publications
	correlator := NewUBCorrelator(expiredOccurWindow(), config.Empty())
	devices := map[string]*common.DeviceStatus{"0": a, "1": b}

	if err := correlator.Correlate(context.Background(), devices,
		&common.CycleData{Config: config.Empty()}); err != nil {
		t.Fatalf("first correlate: %v", err)
	}
	// the clock closure is one-shot (the window collapses to idle), so the
	// second publication plants a fresh expired window first
	correlator.window = expiredOccurWindow()
	if err := correlator.Correlate(context.Background(), devices,
		&common.CycleData{Config: config.Empty()}); err != nil {
		t.Fatalf("second correlate: %v", err)
	}

	records := a.Faults[npu.FormatFaultCode(npu.UBSeparateFaultCode)]
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1 (no duplicates)", len(records))
	}
	if records[0].FirstOccurTime != 1000 {
		t.Errorf("first occur time = %d, want the original 1000", records[0].FirstOccurTime)
	}
}

// TestUBCorrelateKeepsExistingIsolation pins the single-record invariant.
func TestUBCorrelateKeepsExistingIsolation(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	a := correlateDevice("0")
	landRaw(a, npu.UBPortDownCode, 500)
	landRaw(a, npu.UBSeparateFaultCode, 600)
	// a spare non-carrying device keeps the cluster view unconverged, so
	// the clock closure (not the early one) drives the publication
	b := correlateDevice("1")
	correlator := NewUBCorrelator(expiredOccurWindow(), config.Empty())

	if err := correlator.Correlate(context.Background(),
		map[string]*common.DeviceStatus{"0": a, "1": b},
		&common.CycleData{Config: config.Empty()}); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	records := a.Faults[npu.FormatFaultCode(npu.UBSeparateFaultCode)]
	if len(records) != 1 || records[0].Origin != common.OriginRaw {
		t.Errorf("records = %+v, want the single raw record untouched", records)
	}
}

// TestUBCorrelateEmptyTableNeverConverges: an empty device table carries
// no cluster verdict — the running window stays (the clock closure never
// fires inside the fresh window either).
func TestUBCorrelateEmptyTableNeverConverges(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	window := flusher.NewUBCycleWindow()
	window.State = npu.UBWindowOccurring
	window.Entered = time.Now().UnixMilli()
	correlator := NewUBCorrelator(window, config.Empty())

	if err := correlator.Correlate(context.Background(),
		map[string]*common.DeviceStatus{}, &common.CycleData{Config: config.Empty()}); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	if window.State != npu.UBWindowOccurring {
		t.Errorf("window state = %d, want occurring (an empty table never converges)", window.State)
	}
}
