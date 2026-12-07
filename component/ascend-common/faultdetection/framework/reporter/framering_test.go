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
	"strconv"
	"testing"

	"ascend-common/faultdetection/common"
)

func TestFrameRingReadsRetainedVersions(t *testing.T) {
	ring := testFrameRing(t, 3)
	epoch := ring.Epoch()
	if epoch == 0 {
		t.Fatal("new ring has a zero epoch")
	}
	if _, ok := ring.Oldest(); ok {
		t.Error("empty ring has an oldest version")
	}
	if _, ok := ring.Latest(); ok {
		t.Error("empty ring has a latest frame")
	}
	if frames, ok := ring.ReadSince(0); !ok || len(frames) != 0 {
		t.Errorf("empty ring replay = (%v, %t)", frames, ok)
	}

	for i := 1; i <= 5; i++ {
		ring.Append([]common.DeviceFaultReport{{DeviceID: strconv.Itoa(i)}})
	}
	if oldest, ok := ring.Oldest(); !ok || oldest != 3 {
		t.Errorf("oldest version = (%d, %t), want (3, true)", oldest, ok)
	}
	if latest, ok := ring.Latest(); !ok || latest.Version != 5 {
		t.Errorf("latest frame = (%+v, %t), want version 5", latest, ok)
	}
	if frames, ok := ring.ReadSince(0); ok || len(frames) != 0 {
		t.Errorf("evicted cursor replay = (%v, %t), want rejection", frames, ok)
	}
	if frames, ok := ring.ReadSince(5); !ok || len(frames) != 0 {
		t.Errorf("latest cursor replay = (%v, %t), want no newer frames", frames, ok)
	}

	frames, ok := ring.ReadSince(2)
	if !ok || len(frames) != 3 {
		t.Fatalf("retained replay = (%v, %t), want 3 frames", frames, ok)
	}
	for i, frame := range frames {
		version := i + 3
		if frame.Version != uint64(version) || frame.Epoch != epoch ||
			len(frame.Devices) != 1 || frame.Devices[0].DeviceID != strconv.Itoa(version) {
			t.Errorf("frame %d has incorrect version, epoch or payload: %+v", version, frame)
		}
	}
}

func TestFrameRingNotifiesRegisteredReaders(t *testing.T) {
	ring := testFrameRing(t, 4)
	active := ring.Register()
	unregistered := ring.Register()
	ring.Unregister(unregistered)

	ring.Append(nil)
	ring.Append(nil)
	select {
	case <-active:
	default:
		t.Error("registered reader was not notified")
	}
	select {
	case <-active:
		t.Error("pending notifications did not coalesce")
	case <-unregistered:
		t.Error("unregistered reader was notified")
	default:
	}
}

func TestFrameRingReadersCannotModifyRetainedPayload(t *testing.T) {
	ring := testFrameRing(t, 2)
	ring.Append([]common.DeviceFaultReport{{
		DeviceID: "0", Health: map[string]string{"chip": common.HealthHealthy},
		RescheduleLevels: map[string]string{"chip": "SeparateNPU"},
		Faults:           []common.FaultItem{{Code: "00000042", Extensions: map[string]string{"plane": "chip"}}},
	}})
	frames, ok := ring.ReadSince(0)
	if !ok || len(frames) != 1 {
		t.Fatalf("replay = %v, ok = %t", frames, ok)
	}
	device := &frames[0].Devices[0]
	device.DeviceID = "changed"
	device.Health["chip"] = common.HealthUnhealthy
	device.RescheduleLevels["chip"] = "changed"
	device.Faults[0].Code = "changed"
	device.Faults[0].Extensions["plane"] = "changed"
	latest, ok := ring.Latest()
	if !ok {
		t.Fatal("missing latest frame")
	}
	entry := latest.Devices[0]
	if entry.DeviceID != "0" || entry.Health["chip"] != common.HealthHealthy ||
		entry.RescheduleLevels["chip"] != "SeparateNPU" ||
		entry.Faults[0].Code != "00000042" || entry.Faults[0].Extensions["plane"] != "chip" {
		t.Fatalf("replay altered the retained frame: %+v", entry)
	}
	entry.Faults[0].Extensions["plane"] = "changed again"
	replayed, ok := ring.ReadSince(0)
	if !ok || len(replayed) != 1 || replayed[0].Devices[0].Faults[0].Extensions["plane"] != "chip" {
		t.Fatalf("latest read altered retained frame: %v", replayed)
	}
}

func TestFrameRingRejectsZeroCapacity(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		if ring, err := NewFrameRing(capacity); ring != nil || err == nil {
			t.Errorf("NewFrameRing(%d) = (%v, %v), want a nil ring and an error", capacity, ring, err)
		}
	}
}

func testFrameRing(t *testing.T, capacity int) *FrameRing {
	t.Helper()
	ring, err := NewFrameRing(capacity)
	if err != nil {
		t.Fatal(err)
	}
	return ring
}
