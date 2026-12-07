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

// Package devmgr defines the device manager inputs for fault detection.
package devmgr

import (
	"time"

	"ascend-common/devmanager"
)

// Managers holds the device managers by domain.
type Managers struct {
	// Npu is the NPU domain device manager
	Npu devmanager.DeviceInterface
}

// StartOptions holds device managers, fault code paths and the detection period.
type StartOptions struct {
	// Managers is the per-domain device manager aggregate
	Managers Managers
	// CodePaths maps a domain name to its fault code file path
	CodePaths map[string]string
	// Period is the detection period shared by every domain
	Period time.Duration
}
