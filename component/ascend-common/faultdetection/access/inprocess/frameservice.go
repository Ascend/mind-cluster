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

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/framework/reporter"
)

// FrameService receives detector snapshots and serves the resulting frames.
type FrameService struct {
	reader   *Service
	reporter *reporter.RingReporter
}

var (
	_ framework.Reporter          = (*FrameService)(nil)
	_ common.FaultDetectionClient = (*FrameService)(nil)
)

// NewFrameService builds the writer and reader over one frame ring for the given lifetime.
func NewFrameService(ctx context.Context, domain string, capacity int) (*FrameService, error) {
	ring, err := reporter.NewFrameRing(capacity)
	if err != nil {
		return nil, err
	}
	return &FrameService{
		reader:   &Service{ring: ring, lifetime: ctx},
		reporter: reporter.NewRingReporter(ring, domain),
	}, nil
}

// Name returns the reporter name used in the detection pipeline.
func (s *FrameService) Name() string { return s.reporter.Name() }

// Epoch identifies the frame stream served by this instance.
func (s *FrameService) Epoch() uint64 { return s.reader.ring.Epoch() }

// Report publishes the detector's snapshots.
func (s *FrameService) Report(ctx context.Context, snapshots []common.DeviceFaultSnapshot) error {
	return s.reporter.Report(ctx, snapshots)
}

// GetSnapshot returns the latest published frame.
func (s *FrameService) GetSnapshot(ctx context.Context) (*common.Frame, error) {
	return s.reader.GetSnapshot(ctx)
}

// Watch opens a subscription to published frames.
func (s *FrameService) Watch(ctx context.Context, since *common.Cursor) (common.FrameStream, error) {
	return s.reader.Watch(ctx, since)
}
