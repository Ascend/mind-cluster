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

package collect

import (
	"context"
	"reflect"
	"testing"

	"ascend-common/faultdetection/common"
)

type fakeEventSource struct {
	batches [][]common.FaultEvent
	drains  int
}

func (f *fakeEventSource) Name() string { return "fake" }

func (f *fakeEventSource) DrainFaultEvents(_ *common.CycleData,
	_ map[string]*common.DeviceStatus) []common.FaultEvent {
	batch := f.drains
	f.drains++
	if batch >= len(f.batches) {
		return nil
	}
	return f.batches[batch]
}

func TestSourceCollectorDrainsOncePerCycleAndAppendsInOrder(t *testing.T) {
	source := &fakeEventSource{batches: [][]common.FaultEvent{
		{{ID: "0", Code: "20"}, {ID: "1", Code: "30"}},
		{{ID: "0", Code: "40"}},
	}}
	collector := NewSourceCollector(source)
	if collector.Name() != "fake-collector" {
		t.Errorf("collector name = %q", collector.Name())
	}
	devices := map[string]*common.DeviceStatus{"0": {ID: "0"}, "1": {ID: "1"}}
	alreadyCollected := common.FaultEvent{ID: "1", Code: "10"}
	wantStreams := [][]common.FaultEvent{
		{alreadyCollected, {ID: "0", Code: "20"}, {ID: "1", Code: "30"}},
		{alreadyCollected, {ID: "0", Code: "40"}},
		{alreadyCollected},
	}
	for i, want := range wantStreams {
		cycle := &common.CycleData{EventStream: []common.FaultEvent{alreadyCollected}}
		if err := collector.Collect(context.Background(), cycle, devices); err != nil {
			t.Fatalf("cycle %d: Collect: %v", i+1, err)
		}
		if source.drains != i+1 || !reflect.DeepEqual(cycle.EventStream, want) {
			t.Errorf("cycle %d: drains = %d, event stream = %+v, want %+v",
				i+1, source.drains, cycle.EventStream, want)
		}
	}
}
