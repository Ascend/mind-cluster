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
)

func TestSessionOverrunTerminatesStream(t *testing.T) {
	convey.Convey("cursor overran at Next: error, then stream is sealed", t, func() {
		ring := testFrameRing(t, 2)
		svc := NewService(ring)
		appendN(ring, 2)
		stream, err := svc.Watch(context.Background(),
			&common.Cursor{Epoch: ring.Epoch(), Version: 1})
		convey.So(err, convey.ShouldBeNil)
		appendN(ring, 2) // evicts frames 1 and 2

		_, err = stream.Next(context.Background())
		convey.So(err, convey.ShouldEqual, ErrCursorOverrun)
		_, err = stream.Next(context.Background())
		convey.So(err, convey.ShouldEqual, ErrStreamClosed)
	})

	convey.Convey("Close is idempotent and cancels a blocked Next", t, func() {
		// An empty ring keeps Next blocked (no baseline to deliver), so the
		// goroutine Close is the only unblock possible.
		svc := NewService(testFrameRing(t, 2))
		stream, err := svc.Watch(context.Background(), nil)
		convey.So(err, convey.ShouldBeNil)
		go func() {
			time.Sleep(10 * time.Millisecond)
			stream.Close()
		}()
		_, err = stream.Next(context.Background())
		convey.So(err, convey.ShouldEqual, ErrStreamClosed)
		stream.Close()
	})
}

func TestSessionContextCancel(t *testing.T) {
	ring := testFrameRing(t, 2)
	svc := NewService(ring)
	appendN(ring, 2)
	stream, _ := svc.Watch(context.Background(),
		&common.Cursor{Epoch: ring.Epoch(), Version: 2})

	convey.Convey("ctx cancellation unblocks Next", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, err := stream.Next(ctx)
		// ShouldEqual rejects struct-kind values (the context sentinel is
		// an empty struct), so identity is asserted via errors.Is.
		convey.So(errors.Is(err, context.DeadlineExceeded), convey.ShouldBeTrue)
		stream.Close()
	})
}
