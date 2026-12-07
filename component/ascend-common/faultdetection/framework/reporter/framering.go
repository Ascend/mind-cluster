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

// Package reporter provides reusable reporting stages and frame storage.
package reporter

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
)

// minEpoch is used when the generated value is zero, which is reserved for an unset epoch.
const minEpoch = 1

// FrameRing retains consecutive versions within one detection epoch.
// It evicts the oldest frame at capacity and returns detached frames to readers.
type FrameRing struct {
	mu sync.RWMutex
	// epoch is the detection-instance identity of every frame in this ring
	epoch uint64
	// ring is the frame store; slot (v-1)%len(ring) holds version v
	ring []common.Frame
	// latest is the newest retained version; 0 means the ring is empty
	latest uint64
	// oldest is the oldest retained version; 0 means the ring is empty
	oldest uint64
	// notify holds the registered per-session notification signals
	notify map[chan struct{}]struct{}
}

// NewFrameRing creates an empty ring with a positive capacity and a new epoch.
func NewFrameRing(capacity int) (*FrameRing, error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("frame ring capacity must be positive, got %d", capacity)
	}
	return &FrameRing{
		epoch:  generateEpoch(),
		ring:   make([]common.Frame, capacity),
		notify: make(map[chan struct{}]struct{}),
	}, nil
}

// generateEpoch returns a non-zero frame stream identifier.
func generateEpoch() uint64 {
	const epochByteSize = 8
	var b [epochByteSize]byte
	if _, err := rand.Read(b[:]); err != nil {
		return uint64(time.Now().UnixNano())
	}
	epoch := binary.BigEndian.Uint64(b[:])
	if epoch == 0 {
		return minEpoch
	}
	return epoch
}

// Register returns a signal for new frames. Multiple appends can share one
// pending signal. The caller must unregister the signal when done.
func (r *FrameRing) Register() chan struct{} {
	ch := make(chan struct{}, 1)
	r.mu.Lock()
	r.notify[ch] = struct{}{}
	count := len(r.notify)
	r.mu.Unlock()
	if hwlog.RunLog != nil {
		hwlog.RunLog.Infof("%sframe-ring: watcher registered, watchers=%d", common.SharedLogPrefix, count)
	}
	return ch
}

// Unregister removes a signal returned by Register.
func (r *FrameRing) Unregister(ch chan struct{}) {
	r.mu.Lock()
	_, registered := r.notify[ch]
	delete(r.notify, ch)
	count := len(r.notify)
	r.mu.Unlock()
	if registered && hwlog.RunLog != nil {
		hwlog.RunLog.Infof("%sframe-ring: watcher unregistered, watchers=%d", common.SharedLogPrefix, count)
	}
}

// Append assigns the next version (latest+1: versions are gapless from
// 1) to a frame carrying the given payload, stores it in its version
// slot, advances oldest when a full ring evicts the oldest frame and
// wakes every registered signal. The caller transfers ownership of devices to the ring.
// Append returns the assigned version.
func (r *FrameRing) Append(devices []common.DeviceFaultReport) uint64 {
	r.mu.Lock()
	ver := r.latest + 1
	r.ring[(ver-1)%uint64(len(r.ring))] = common.Frame{
		Epoch: r.epoch, Version: ver, Devices: devices}
	if r.oldest == 0 {
		r.oldest = ver // first append
	} else if ver-r.oldest == uint64(len(r.ring)) {
		r.oldest++ // full ring: evict the oldest frame
	}
	r.latest = ver
	for ch := range r.notify {
		select {
		case ch <- struct{}{}:
		default: // a token is already pending: collapse
		}
	}
	r.mu.Unlock()
	return ver
}

// Epoch returns the detection-instance identity of every frame in the ring.
func (r *FrameRing) Epoch() uint64 { return r.epoch }

// LatestVersion returns the latest frame version, or zero when the ring is empty.
func (r *FrameRing) LatestVersion() uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.latest
}

// Latest returns the newest retained frame; ok is false on an empty ring.
func (r *FrameRing) Latest() (frame common.Frame, ok bool) {
	r.mu.RLock()
	if r.latest == 0 {
		r.mu.RUnlock()
		return common.Frame{}, false
	}
	frame = r.ring[(r.latest-1)%uint64(len(r.ring))]
	r.mu.RUnlock()
	return cloneFrame(frame), true
}

// Oldest returns the version of the oldest retained frame; ok is false on
// an empty ring.
func (r *FrameRing) Oldest() (version uint64, ok bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.latest == 0 {
		return 0, false
	}
	return r.oldest, true
}

// ReadSince returns the retained frames of the interval (since, latest]
// ordered by version ascending; ok is false when part of the interval was
// already evicted (the consumer's cursor overran the window).
func (r *FrameRing) ReadSince(since uint64) ([]common.Frame, bool) {
	r.mu.RLock()
	if r.latest == 0 {
		r.mu.RUnlock()
		return nil, true
	}
	if since < r.oldest-1 {
		r.mu.RUnlock()
		return nil, false // cursor overran: frames in (since, oldest) are gone
	}
	if since >= r.latest {
		r.mu.RUnlock()
		return nil, true // nothing new
	}
	frames := make([]common.Frame, r.latest-since)
	for i := range frames {
		// version since+1+i lives in slot (since+i)%capacity
		frames[i] = r.ring[(since+uint64(i))%uint64(len(r.ring))]
	}
	r.mu.RUnlock()
	for i := range frames {
		frames[i] = cloneFrame(frames[i])
	}
	return frames, true
}

func cloneFrame(frame common.Frame) common.Frame {
	frame.Devices = slices.Clone(frame.Devices)
	for i := range frame.Devices {
		device := &frame.Devices[i]
		device.Health = maps.Clone(device.Health)
		device.RescheduleLevels = maps.Clone(device.RescheduleLevels)
		device.Faults = slices.Clone(device.Faults)
		for j := range device.Faults {
			device.Faults[j].Extensions = maps.Clone(device.Faults[j].Extensions)
		}
	}
	return frame
}
