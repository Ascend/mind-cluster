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

package inprocess

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/smartystreets/goconvey/convey"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/reporter"
)

// devices builds a payload of one report per given device id.
func devices(ids ...string) []common.DeviceFaultReport {
	reports := make([]common.DeviceFaultReport, 0, len(ids))
	for _, id := range ids {
		reports = append(reports, common.DeviceFaultReport{
			Domain: "npu", DeviceID: id})
	}
	return reports
}

// appendN publishes n frames dev-0..dev-n-1.
func appendN(ring *reporter.FrameRing, n int) {
	for i := 0; i < n; i++ {
		ring.Append(devices(string(rune('0' + i%10))))
	}
}

// Each suite builds its own ring: goconvey sibling root suites share the
// outer setup state, so a shared ring would leak frames across suites.
func TestClientFreshWatchBaseline(t *testing.T) {
	convey.Convey("empty ring: first published frame is the baseline", t, func() {
		ring := testFrameRing(t, 4)
		svc := NewService(ring)
		stream, err := svc.Watch(context.Background(), nil)
		convey.So(err, convey.ShouldBeNil)

		go appendN(ring, 1)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		batch, err := stream.Next(ctx)
		convey.So(err, convey.ShouldBeNil)
		convey.So(len(batch.Frames), convey.ShouldEqual, 1)
		convey.So(batch.Frames[0].Version, convey.ShouldEqual, 1)
		convey.So(batch.Frames[0].Devices, convey.ShouldResemble, devices("0"))
		stream.Close()
	})

	convey.Convey("existing frames: latest is the baseline, no history", t, func() {
		ring := testFrameRing(t, 4)
		svc := NewService(ring)
		appendN(ring, 3)
		stream, err := svc.Watch(context.Background(), nil)
		convey.So(err, convey.ShouldBeNil)
		batch, err := stream.Next(context.Background())
		convey.So(err, convey.ShouldBeNil)
		convey.So(len(batch.Frames), convey.ShouldEqual, 1)
		convey.So(batch.Frames[0].Version, convey.ShouldEqual, 3)
		stream.Close()
	})
}

func TestClientWatchReplay(t *testing.T) {
	ring := testFrameRing(t, 8)
	svc := NewService(ring)
	appendN(ring, 4)

	convey.Convey("replay of (since, latest] arrives ordered as one batch", t, func() {
		stream, err := svc.Watch(context.Background(),
			&common.Cursor{Epoch: ring.Epoch(), Version: 2})
		convey.So(err, convey.ShouldBeNil)
		batch, err := stream.Next(context.Background())
		convey.So(err, convey.ShouldBeNil)
		convey.So(len(batch.Frames), convey.ShouldEqual, 2)
		convey.So(batch.Frames[0].Version, convey.ShouldEqual, 3)
		convey.So(batch.Frames[1].Version, convey.ShouldEqual, 4)

		// steady state: Next blocks until the next append, then a
		// single-frame batch
		go func() {
			time.Sleep(10 * time.Millisecond)
			ring.Append(devices("9"))
		}()
		batch, err = stream.Next(context.Background())
		convey.So(err, convey.ShouldBeNil)
		convey.So(len(batch.Frames), convey.ShouldEqual, 1)
		convey.So(batch.Frames[0].Version, convey.ShouldEqual, 5)
		stream.Close()
	})

	convey.Convey("stale cursor outside the window fails the Watch", t, func() {
		small := testFrameRing(t, 2)
		smallClient := NewService(small)
		appendN(small, 4)
		_, err := smallClient.Watch(context.Background(),
			&common.Cursor{Epoch: small.Epoch(), Version: 1})
		convey.So(err, convey.ShouldEqual, ErrCursorOverrun)
	})

	convey.Convey("a cursor from a previous ring fails the Watch", t, func() {
		replacement := NewService(testFrameRing(t, 8))
		_, err := replacement.Watch(context.Background(),
			&common.Cursor{Epoch: ring.Epoch(), Version: 2})
		convey.So(err, convey.ShouldEqual, ErrEpochMismatch)
	})
}

func TestClientWatchCursorOnEmptyRing(t *testing.T) {
	ring := testFrameRing(t, 2)
	client := NewService(ring)
	ctx := context.Background()
	if _, err := client.Watch(ctx, &common.Cursor{Epoch: ring.Epoch(), Version: 1}); !errors.Is(err, ErrCursorOverrun) {
		t.Fatalf("nonzero cursor on an empty ring returned %v", err)
	}
	stream, err := client.Watch(ctx, &common.Cursor{Epoch: ring.Epoch()})
	if err != nil {
		t.Fatalf("zero cursor on an empty ring: %v", err)
	}
	stream.Close()
}

func TestClientGetSnapshot(t *testing.T) {
	ring := testFrameRing(t, 2)
	svc := NewService(ring)

	convey.Convey("empty ring: ErrNoFrame", t, func() {
		_, err := svc.GetSnapshot(context.Background())
		convey.So(err, convey.ShouldEqual, ErrNoFrame)
	})

	convey.Convey("returns the latest frame", t, func() {
		appendN(ring, 3)
		frame, err := svc.GetSnapshot(context.Background())
		convey.So(err, convey.ShouldBeNil)
		convey.So(frame.Version, convey.ShouldEqual, 3)
	})
}

func testFrameRing(t *testing.T, capacity int) *reporter.FrameRing {
	t.Helper()
	ring, err := reporter.NewFrameRing(capacity)
	if err != nil {
		t.Fatal(err)
	}
	return ring
}
