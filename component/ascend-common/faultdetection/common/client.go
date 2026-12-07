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

package common

import "context"

// FaultDetectionClient provides read-only access to detection frames.
type FaultDetectionClient interface {
	// Watch opens one frame-stream subscription: the call itself is the
	// registration, ctx cancellation or FrameStream.Close is the
	// deregistration (no register/unregister/heartbeat). since == nil means
	// a brand-new subscription whose first frame is the current full
	// baseline; since != nil requests a replay of (since.Version, latest] —
	// a cursor outside the retained window or with a mismatched epoch
	// returns an error and terminates the stream; the server never degrades
	// on the consumer's behalf, the consumer catches the error and falls
	// back to a fresh no-coordinate Watch.
	Watch(ctx context.Context, since *Cursor) (FrameStream, error)

	// GetSnapshot is a one-shot query returning the current latest frame,
	// semantically equal to the Watch first baseline; it needs no
	// subscription (the exit for late joiners and low-frequency consumers).
	GetSnapshot(ctx context.Context) (*Frame, error)
}

// FrameStream is the frame stream in blocking-iterator form: one Next call
// returns one batch of frames, frames inside a batch stay individually
// distinguishable, ordered by version ascending and never merged.
type FrameStream interface {
	// Next blocks until a new frame batch is deliverable or ctx is
	// cancelled; cursor overrun or epoch mismatch is returned as an error
	// and terminates the stream.
	Next(ctx context.Context) (*FrameBatch, error)
	// Close closes the stream and deregisters the subscription; equivalent
	// to ctx cancellation, idempotent.
	Close()
}
