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

// Package inprocess exposes the fault frame ring through common.FaultDetectionClient.
package inprocess

import (
	"context"
	"errors"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/reporter"
)

var (
	// ErrEpochMismatch means the requested cursor belongs to a previous
	// detection instance (the library restarted since); the stream is
	// not opened at all
	ErrEpochMismatch = errors.New("cursor epoch mismatches the current detection instance")
	// ErrNoFrame means no frame has been published yet
	ErrNoFrame = errors.New("no frame published yet")
)

// Service serves snapshots and independent watch sessions from one frame ring.
type Service struct {
	ring     *reporter.FrameRing
	lifetime context.Context
}

// NewService builds the access service over the given frame ring.
func NewService(ring *reporter.FrameRing) *Service {
	return &Service{ring: ring, lifetime: context.Background()}
}

// Watch opens one frame-stream subscription as the port contract
// requires: since == nil starts a brand-new subscription whose first
// delivered frame is the current full baseline (the latest frame, no
// history); since != nil replays (since.Version, latest] — a cursor
// outside the retained window or with a mismatched epoch fails the call
// outright; the server never degrades on the consumer's behalf.
func (s *Service) Watch(ctx context.Context,
	since *common.Cursor) (common.FrameStream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.lifetime.Err(); err != nil {
		return nil, err
	}
	if since == nil {
		var cursor uint64
		if latest := s.ring.LatestVersion(); latest > 0 {
			cursor = latest - 1
		}
		return newWatchSession(s.ring, cursor, ctx.Done(), s.lifetime.Done()), nil
	}
	if since.Epoch != s.ring.Epoch() {
		if hwlog.RunLog != nil {
			hwlog.RunLog.Warnf("%sframe-service: watch cursor version=%d rejected due to epoch mismatch",
				common.SharedLogPrefix, since.Version)
		}
		return nil, ErrEpochMismatch
	}
	if oldest, ok := s.ring.Oldest(); ok {
		if since.Version < oldest-1 {
			return nil, ErrCursorOverrun
		}
	} else if since.Version != 0 {
		return nil, ErrCursorOverrun
	}
	return newWatchSession(s.ring, since.Version, ctx.Done(), s.lifetime.Done()), nil
}

// GetSnapshot returns the current latest frame; ErrNoFrame on an empty
// ring.
func (s *Service) GetSnapshot(ctx context.Context) (*common.Frame, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.lifetime.Err(); err != nil {
		return nil, err
	}
	latest, ok := s.ring.Latest()
	if !ok {
		return nil, ErrNoFrame
	}
	return &latest, nil
}
