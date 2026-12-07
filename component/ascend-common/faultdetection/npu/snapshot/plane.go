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

package snapshot

import (
	"context"
	"fmt"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
)

// PlaneSnapshotter assigns the NPU plane to each copied fault.
type PlaneSnapshotter struct{}

const (
	planeSnapshotterName     = "npu/plane-snapshotter"
	publishedFaultCodeFormat = "%08x"
)

func (PlaneSnapshotter) Name() string { return planeSnapshotterName }

func (PlaneSnapshotter) Snapshot(_ context.Context, dst *common.DeviceFaultSnapshot,
	_ *common.DeviceStatus, cycle *common.CycleData) error {
	planeOf := config.PlaneOfCode
	if cfg, ok := cycle.Config.(interface{ PlaneOf(int64) string }); ok {
		planeOf = cfg.PlaneOf
	}
	for _, faults := range dst.Faults {
		for i := range faults {
			fault := &faults[i]
			if fault.PublishedExtensions == nil {
				fault.PublishedExtensions = make(map[string]string, 1)
			}
			plane := npu.PlaneChip
			if code, err := npu.ParseFaultCode(fault.Code); err == nil {
				plane = planeOf(code)
				fault.Code = fmt.Sprintf(publishedFaultCodeFormat, code)
			}
			fault.PublishedExtensions[npu.FaultExtensionPlane] = plane
		}
	}
	return nil
}
