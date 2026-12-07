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
	"sync"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/reporter"
)

var (
	// ErrCursorOverrun means the session's cursor left the retained
	// window (frames it has not consumed were evicted); the stream is
	// terminated and sealed
	ErrCursorOverrun = errors.New("cursor overran the retained frame window")
	// ErrStreamClosed means the stream is closed (by Close, ctx or a
	// previous terminal error) and delivers nothing anymore
	ErrStreamClosed = errors.New("frame stream is closed")
)

// watchSession is the in-process FrameStream: the consumer's own
// subscription over the shared ring, holding the private cursor and one
// registered notification signal. In the independent-service form it
// stays server-side as the stream the gRPC handler pumps frames from.
type watchSession struct {
	ring   *reporter.FrameRing
	signal chan struct{}
	cursor uint64
	// closeOnce makes Close idempotent and racesafe
	closeOnce sync.Once
	// closed is sealed by Close; a sealed stream stays sealed
	closed chan struct{}
}

func newWatchSession(ring *reporter.FrameRing, cursor uint64, requestDone, runtimeDone <-chan struct{}) *watchSession {
	session := &watchSession{
		ring:   ring,
		signal: ring.Register(),
		cursor: cursor,
		closed: make(chan struct{}),
	}
	if requestDone != nil || runtimeDone != nil {
		go func() {
			select {
			case <-requestDone:
				session.Close()
			case <-runtimeDone:
				session.Close()
			case <-session.closed:
			}
		}()
	}
	return session
}

// Next blocks until frames newer than the private cursor become
// deliverable and returns them as one batch, or until the stream or ctx
// ends. A cursor overrun seals the stream: the error terminates the
// stream and every later Next reports ErrStreamClosed.
func (s *watchSession) Next(ctx context.Context) (*common.FrameBatch, error) {
	for {
		// A sealed stream stays sealed: after Close or a terminal error
		// every later Next reports ErrStreamClosed, never re-reads.
		select {
		case <-s.closed:
			return nil, ErrStreamClosed
		default:
		}
		frames, ok := s.ring.ReadSince(s.cursor)
		if !ok {
			s.Close()
			return nil, ErrCursorOverrun
		}
		if len(frames) > 0 {
			s.cursor = frames[len(frames)-1].Version
			return &common.FrameBatch{Frames: frames}, nil
		}
		select {
		case <-s.signal:
		case <-s.closed:
			return nil, ErrStreamClosed
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// Close seals the stream and deregisters its signal; idempotent.
func (s *watchSession) Close() {
	s.closeOnce.Do(func() {
		s.ring.Unregister(s.signal)
		close(s.closed)
	})
}
