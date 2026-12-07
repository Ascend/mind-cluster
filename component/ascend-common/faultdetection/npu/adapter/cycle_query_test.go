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

package adapter

import (
	"context"
	"errors"
	"slices"
	"testing"

	"ascend-common/faultdetection/common"
)

type cycleReader struct {
	codes     []int64
	ports     PortDownCounts
	portErr   error
	codeReads []string
	portReads []string
}

func (r *cycleReader) CurrentCodes(_ context.Context, id string) ([]int64, error) {
	r.codeReads = append(r.codeReads, id)
	return r.codes, nil
}

func (r *cycleReader) PortDownCounts(_ context.Context, id string) (PortDownCounts, error) {
	r.portReads = append(r.portReads, id)
	return r.ports, r.portErr
}

func TestCycleQueriesCacheByQueryAndDevice(t *testing.T) {
	ctx := context.Background()
	cycle := &common.CycleData{}
	down := PortDownCounts{UBDownCnt: 2, BondingDownCnt: 1}
	reader := &cycleReader{codes: []int64{10}, ports: down}

	for attempt := 0; attempt < 2; attempt++ {
		codes, err := QueryCurrentCodes(ctx, cycle, reader, "0")
		if err != nil || !slices.Equal(codes, []int64{10}) {
			t.Fatalf("cached current codes = %v, err = %v", codes, err)
		}
		ports, err := QueryPortDownCounts(ctx, cycle, reader, "0")
		if err != nil || ports != down {
			t.Fatalf("cached port counts = %+v, err = %v", ports, err)
		}
		reader.codes = []int64{20}
		reader.ports = PortDownCounts{}
	}

	codes, err := QueryCurrentCodes(ctx, cycle, reader, "1")
	if err != nil || !slices.Equal(codes, []int64{20}) {
		t.Errorf("other device codes = %v, err = %v", codes, err)
	}
	ports, err := QueryPortDownCounts(ctx, cycle, reader, "1")
	if err != nil || ports != (PortDownCounts{}) {
		t.Errorf("other device ports = %+v, err = %v", ports, err)
	}
	if !slices.Equal(reader.codeReads, []string{"0", "1"}) ||
		!slices.Equal(reader.portReads, []string{"0", "1"}) {
		t.Errorf("device reads = codes %v, ports %v", reader.codeReads, reader.portReads)
	}
}

func TestCycleQueryCachesErrorUntilNextCycle(t *testing.T) {
	ctx := context.Background()
	cycle := &common.CycleData{}
	failure := errors.New("port read failed")
	reader := &cycleReader{portErr: failure}

	if _, err := QueryPortDownCounts(ctx, cycle, reader, "0"); !errors.Is(err, failure) {
		t.Fatalf("first read error = %v, want %v", err, failure)
	}
	reader.portErr = nil
	if _, err := QueryPortDownCounts(ctx, cycle, reader, "0"); !errors.Is(err, failure) {
		t.Fatalf("cached error = %v, want %v", err, failure)
	}
	if got, err := QueryPortDownCounts(ctx, &common.CycleData{}, reader, "0"); err != nil ||
		got != (PortDownCounts{}) {
		t.Fatalf("next cycle port counts = %+v, err = %v", got, err)
	}
	if len(reader.portReads) != 2 {
		t.Errorf("port reads = %v, want one per cycle", reader.portReads)
	}
}

func TestCycleQueryAllowsUncachedReadsAndMissingReaders(t *testing.T) {
	ctx := context.Background()
	cycle := &common.CycleData{}
	if codes, err := QueryCurrentCodes(ctx, cycle, nil, "0"); err == nil || codes != nil {
		t.Errorf("missing reader returned codes %v, err = %v", codes, err)
	}
	if len(cycle.Scratch) != 0 {
		t.Errorf("missing reader left a cache entry: %v", cycle.Scratch)
	}
	reader := &cycleReader{}
	for _, code := range []int64{10, 20} {
		reader.codes = []int64{code}
		codes, err := QueryCurrentCodes(ctx, nil, reader, "0")
		if err != nil || !slices.Equal(codes, []int64{code}) {
			t.Errorf("uncached read = %v, err = %v, want code %d", codes, err, code)
		}
	}
}
