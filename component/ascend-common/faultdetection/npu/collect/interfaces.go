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

	"ascend-common/faultdetection/common"
)

// subscriptionState exposes the subscription setup result to proactive sources.
type subscriptionState interface {
	// SubscribeFailed reports the permanent subscription-failure latch
	SubscribeFailed() bool
}

// ChipHealthReader queries whether a device responds to a health check.
type ChipHealthReader interface {
	// ChipReady reports whether the chip answers the device health query
	ChipReady(ctx context.Context, deviceID string) (bool, error)
}

// planeRouter maps fault codes to NPU fault planes.
type planeRouter interface {
	// PlaneOf returns the plane a fault code belongs to
	PlaneOf(code int64) string
}

// DeviceTrigger decides whether a source should query one device.
// All device triggers are evaluated each cycle so each can update its state.
type DeviceTrigger interface {
	// Name identifies the trigger in logs and validation
	Name() string
	// Triggered maintains the trigger's state and reports whether the
	// source must run for the passed device
	Triggered(cycle *common.CycleData, dev *common.DeviceStatus) bool
}
