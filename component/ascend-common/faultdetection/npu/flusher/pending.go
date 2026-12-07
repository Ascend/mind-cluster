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
	"ascend-common/faultdetection/common"
)

// PendingRevokes holds device events used to revoke records after reporting.
type PendingRevokes struct {
	events []common.FaultEvent
}

// NewPendingRevokes builds an empty pending store.
func NewPendingRevokes() *PendingRevokes {
	return &PendingRevokes{}
}

// Add stores an event for post-report revocation. A nil store discards it.
func (p *PendingRevokes) Add(event common.FaultEvent) {
	if p == nil {
		return
	}
	p.events = append(p.events, event)
}

// Events returns the pending events in cache order.
func (p *PendingRevokes) Events() []common.FaultEvent {
	if p == nil {
		return nil
	}
	return p.events
}

// Clear empties the store after revocation.
func (p *PendingRevokes) Clear() {
	if p == nil {
		return
	}
	p.events = nil
}
