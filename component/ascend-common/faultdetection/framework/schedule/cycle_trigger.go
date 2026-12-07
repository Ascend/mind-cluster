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

package schedule

// CycleTrigger coalesces concurrent wakeup requests for one detector.
type CycleTrigger struct {
	wakeups chan struct{}
}

// NewCycleTrigger creates a trigger that retains one pending wakeup.
func NewCycleTrigger() *CycleTrigger {
	return &CycleTrigger{wakeups: make(chan struct{}, 1)}
}

// Notify requests a cycle without blocking. The events that prompted the
// request remain in their source's queue.
func (t *CycleTrigger) Notify() {
	select {
	case t.wakeups <- struct{}{}:
	default:
	}
}

// Wakeups returns the receive-only channel for the detector.
func (t *CycleTrigger) Wakeups() <-chan struct{} {
	return t.wakeups
}
