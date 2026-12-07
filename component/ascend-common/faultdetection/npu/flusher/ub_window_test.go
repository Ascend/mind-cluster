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

package flusher

import (
	"context"
	"testing"
	"time"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
)

// TestUBWindowTransitions pins the event-driven rules: the occur side wins
// a mixed batch, a same-direction event never resets the opening time, a
// switch reopens the window.
func TestUBWindowTransitions(t *testing.T) {
	cases := []struct {
		name       string
		state      int
		entered    int64
		hasOccur   bool
		hasRecover bool
		now        int64
		wantState  int
		wantEntry  int64
	}{
		{"idle opens on occur", npu.UBWindowIdle, 0, true, false, 100, npu.UBWindowOccurring, 100},
		{"idle opens on recover", npu.UBWindowIdle, 0, false, true, 100, npu.UBWindowRecovering, 100},
		{"mixed batch converges to occur", npu.UBWindowIdle, 0, true, true, 100, npu.UBWindowOccurring, 100},
		{"same-direction event keeps the opening", npu.UBWindowOccurring, 50, true, false, 100, npu.UBWindowOccurring, 50},
		{"recover switches and reopens", npu.UBWindowOccurring, 50, false, true, 100, npu.UBWindowRecovering, 100},
		{"occur switches and reopens", npu.UBWindowRecovering, 50, true, false, 100, npu.UBWindowOccurring, 100},
		{"same-direction recover keeps the opening", npu.UBWindowRecovering, 50, false, true, 100, npu.UBWindowRecovering, 50},
		{"a no-event cycle keeps the window", npu.UBWindowOccurring, 50, false, false, 100, npu.UBWindowOccurring, 50},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			window := &UBCycleWindow{State: tc.state, Entered: tc.entered}
			window.Transition(tc.hasOccur, tc.hasRecover, tc.now)
			if window.State != tc.wantState || window.Entered != tc.wantEntry {
				t.Errorf("transition = (state %d, entered %d), want (%d, %d)",
					window.State, window.Entered, tc.wantState, tc.wantEntry)
			}
		})
	}
}

// TestUBWindowExpired pins the time-driven closures: a window that has run
// its full period closes itself with its verdict, a running one yields
// nothing.
func TestUBWindowExpired(t *testing.T) {
	const msMinute = int64(ubOccurWindow / time.Millisecond)
	const msTenMinutes = int64(ubRecoverWindow / time.Millisecond)

	cases := []struct {
		name        string
		state       int
		entered     int64
		now         int64
		wantVerdict string
		wantClosed  bool
	}{
		{"running occur window yields nothing", npu.UBWindowOccurring, 1000, 1000 + msMinute - 1, "", false},
		{"full occur period closes with the timeout", npu.UBWindowOccurring, 1000, 1000 + msMinute, UBVerdictOccurTimeout, true},
		{"running recover window yields nothing", npu.UBWindowRecovering, 1000, 1000 + msTenMinutes - 1, "", false},
		{"full recover period closes with the timeout", npu.UBWindowRecovering, 1000, 1000 + msTenMinutes, UBVerdictRecoverTimeout, true},
		{"idle never expires", npu.UBWindowIdle, 0, 999999, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			window := &UBCycleWindow{State: tc.state, Entered: tc.entered}
			verdict, closed := window.Expired(tc.now)
			if closed != tc.wantClosed || verdict != tc.wantVerdict {
				t.Errorf("expired = (%q, %v), want (%q, %v)", verdict, closed, tc.wantVerdict, tc.wantClosed)
			}
			wantState := tc.state
			if tc.wantClosed {
				wantState = npu.UBWindowIdle
			}
			if window.State != wantState {
				t.Errorf("state after expiry = %d, want %d", window.State, wantState)
			}
		})
	}
}

// TestUBFlushWindowPass drives the flusher's window step end to end: an
// occur batch opens the window, and the flusher only feeds the
// transitions — even an aged window stays open for the correlate's clock
// judgement to close.
func TestUBFlushWindowPass(t *testing.T) {
	dev := newDevice()
	ports := &fakeUBPortReader{down: map[string]int{}}
	window := NewUBCycleWindow()
	flusher := NewUBHyperPlaneFlush(testCfg(), ports, nil, window)
	ctx := context.Background()

	// the occur batch opens the occur window
	if err := flusher.Flush(ctx, devicesOf(dev), cycleOf(ubEvent(common.AssertionOccur, 1000))); err != nil {
		t.Fatalf("occur flush: %v", err)
	}
	if window.State != npu.UBWindowOccurring {
		t.Fatalf("window state = %d, want occurring", window.State)
	}

	// the aged window survives an eventless flush untouched — the
	// flusher never closes; the closure belongs to the correlate's
	// clock judgement
	window.Entered -= ubOccurWindow.Milliseconds() + 1
	if err := flusher.Flush(ctx, devicesOf(dev), cycleOf()); err != nil {
		t.Fatalf("aged flush: %v", err)
	}
	if window.State != npu.UBWindowOccurring {
		t.Fatalf("window state after the aged flush = %d, want still occurring", window.State)
	}
	if verdict, closed := window.Expired(window.Entered + ubOccurWindow.Milliseconds()); !closed ||
		verdict != UBVerdictOccurTimeout {
		t.Errorf("expired = (%q, %v), want (%q, true)", verdict, closed, UBVerdictOccurTimeout)
	}
	if window.State != npu.UBWindowIdle {
		t.Errorf("window state after the timeout = %d, want idle", window.State)
	}

	// a nil window drops the machine entirely
	bare := NewUBHyperPlaneFlush(testCfg(), ports, nil, nil)
	if err := bare.Flush(ctx, devicesOf(dev), cycleOf(ubEvent(common.AssertionOccur, 1000))); err != nil {
		t.Fatalf("bare flush: %v", err)
	}
}
