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

// ub_window.go — the UB hyper-plane observation-window state machine: an
// occurrence batch opens a one-minute occur window (the arriving faults
// may straddle cycles, so the cluster judgement waits for the batch to
// close — the whole-node sub-health when every device joins in time, the
// per-device separate code when it does not), a recovery batch opens a
// ten-minute recover window (the ports come back one by one, so the
// outward verdicts freeze until the whole node is clearly back). The
// machine splits across the two stages that own its halves: the flusher
// runs the event-driven transitions only, the correlate owns every
// closure — the cluster-view early closure and the clock-driven timeout —
// both over the same shared window instance (the assembly-point sharing
// pattern of PendingRevokes).

package flusher

import (
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/npu"
)

// The window-closure verdicts distinguish occurrence and recovery timeouts.
const (
	UBVerdictOccurTimeout   = "occur-timeout"
	UBVerdictRecoverTimeout = "recover-timeout"
)

const (
	// ubOccurWindow is the occur observation period: the batch waits one
	// minute for the per-device faults to arrive before the cluster
	// judgement falls back to the per-device isolation
	ubOccurWindow = time.Minute
	// ubRecoverWindow is the recover observation period: the outward
	// verdicts freeze ten minutes for the ports to come back one by one
	ubRecoverWindow = 10 * time.Minute
)

// UBCycleWindow is the cross-cycle observation-window state, shared
// between the hyper-plane flusher (the event-driven transitions) and the
// correlate executor (every closure — early on the cluster view, timeout
// on the aged clock). The detection loop is single-goroutine, so the
// plain struct needs no lock.
type UBCycleWindow struct {
	// State is the window the machine currently sits in
	State int
	// Entered is the window opening time in unix milliseconds. A
	// same-direction event never resets it — the arriving batch must not
	// extend its own wait; a direction switch reopens the window.
	Entered int64
}

// NewUBCycleWindow builds the window machine in the idle state.
func NewUBCycleWindow() *UBCycleWindow {
	return &UBCycleWindow{State: npu.UBWindowIdle}
}

// Transition applies the event-driven half (the flusher's rules): an occur
// assertion opens or switches to the occur window, a recover one to the
// recover window; both sides of one batch converge to the occur window
// (the fresh occurrence wins); a same-direction event in an open window
// keeps the opening time; a no-event cycle keeps the window and only lets
// the clock run.
func (w *UBCycleWindow) Transition(hasOccur, hasRecover bool, now int64) {
	switch {
	case hasOccur:
		if w.State != npu.UBWindowOccurring {
			w.State = npu.UBWindowOccurring
			w.Entered = now
			hwlog.RunLog.Infof("npu/ub-window: the ub occur observation window opens")
		}
	case hasRecover:
		if w.State != npu.UBWindowRecovering {
			w.State = npu.UBWindowRecovering
			w.Entered = now
			hwlog.RunLog.Infof("npu/ub-window: the ub recover observation window opens")
		}
	}
}

// Close collapses the window to idle (the timeout or the early closure):
// the published verdicts of the closed epoch stay until the next window.
func (w *UBCycleWindow) Close() {
	w.State = npu.UBWindowIdle
}

// Expired judges the clock-driven closure (the correlate's half): a window
// that has run its full period closes itself and yields its verdict; the
// idle state and a running window yield nothing. The flusher never calls
// it — the closure and its execution belong to the correlate alone.
func (w *UBCycleWindow) Expired(now int64) (string, bool) {
	switch w.State {
	case npu.UBWindowOccurring:
		if now-w.Entered >= ubOccurWindow.Milliseconds() {
			w.Close()
			return UBVerdictOccurTimeout, true
		}
	case npu.UBWindowRecovering:
		if now-w.Entered >= ubRecoverWindow.Milliseconds() {
			w.Close()
			return UBVerdictRecoverTimeout, true
		}
	}
	return "", false
}
