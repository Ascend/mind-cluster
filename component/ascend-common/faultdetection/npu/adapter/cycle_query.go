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
	"fmt"

	"ascend-common/common-utils/hwlog"
	devmgrCommon "ascend-common/devmanager/common"
	"ascend-common/faultdetection/common"
)

const (
	currentCodesKey = "npu/current-codes"
	portCountsKey   = "npu/port-down-counts"
)

// CurrentCodeReader reads all current hardware fault codes for one device.
type CurrentCodeReader interface {
	CurrentCodes(context.Context, string) ([]int64, error)
}

// PortDownCounts contains UB and UBoE counts from the same hardware query.
type PortDownCounts = devmgrCommon.UBPortsDownSnapshot

// PortDownReader reads the combined UB and UBoE counts for one device.
type PortDownReader interface {
	PortDownCounts(context.Context, string) (PortDownCounts, error)
}

// QueryCurrentCodes reuses the first result for the device in this cycle.
// Callers treat the returned code slice as read-only.
func QueryCurrentCodes(ctx context.Context, cycle *common.CycleData,
	reader CurrentCodeReader, deviceID string) ([]int64, error) {
	var read func(context.Context, string) ([]int64, error)
	if reader != nil {
		read = reader.CurrentCodes
	}
	return queryCycle(ctx, cycle, currentCodesKey, deviceID, read)
}

// QueryPortDownCounts uses a single result for both planes per device and cycle.
func QueryPortDownCounts(ctx context.Context, cycle *common.CycleData,
	reader PortDownReader, deviceID string) (PortDownCounts, error) {
	var read func(context.Context, string) (PortDownCounts, error)
	if reader != nil {
		read = reader.PortDownCounts
	}
	return queryCycle(ctx, cycle, portCountsKey, deviceID, read)
}

type queryResult[T any] struct {
	value T
	err   error
}

// queryCycle runs on the serial detection loop. It retains errors alongside
// successful results so other stages do not retry failed reads this cycle.
func queryCycle[T any](ctx context.Context, cycle *common.CycleData, key, id string,
	read func(context.Context, string) (T, error)) (T, error) {
	var results map[string]queryResult[T]
	if cycle != nil {
		results, _ = cycle.Scratch[key].(map[string]queryResult[T])
		if result, ok := results[id]; ok {
			return result.value, result.err
		}
	}
	if read == nil {
		var zero T
		return zero, fmt.Errorf("%s reader is unavailable", key)
	}

	value, err := read(ctx, id)
	if err != nil && hwlog.RunLog != nil {
		hwlog.RunLog.Errorf("npu/cycle-query: %s query failed for device %s: %v", key, id, err)
	}
	if cycle != nil {
		if results == nil {
			if cycle.Scratch == nil {
				cycle.Scratch = make(map[string]any)
			}
			results = make(map[string]queryResult[T])
			cycle.Scratch[key] = results
		}
		results[id] = queryResult[T]{value: value, err: err}
	}
	return value, err
}
