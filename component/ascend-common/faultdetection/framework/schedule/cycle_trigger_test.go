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

import (
	"sync"
	"testing"
	"time"
)

func TestCycleTriggerCoalescesConcurrentNotifications(t *testing.T) {
	trigger := NewCycleTrigger()
	var workers sync.WaitGroup
	for i := 0; i < 16; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			trigger.Notify()
		}()
	}
	done := make(chan struct{})
	go func() {
		workers.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Notify blocked while a wakeup was pending")
	}

	takeWakeup := func() {
		t.Helper()
		select {
		case <-trigger.Wakeups():
		default:
			t.Fatal("expected a pending wakeup")
		}
		select {
		case <-trigger.Wakeups():
			t.Fatal("more than one wakeup was pending")
		default:
		}
	}
	takeWakeup()
	trigger.Notify()
	takeWakeup()
}
