// Copyright 2025 Huawei Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package api common brand moniker
package api

// common 910 A5
const (
	// Ascend910A5 ascend Ascend910A5 chip
	Ascend910A5 = "Ascend910A5"
	// Ascend960 is the normalized name of the Ascend 960 device type
	Ascend960 = "Ascend960"
	// Ascend910A5Prefix: This uses HasPrefix because A5 chips have specific prefix pattern: Ascend950XX
	Ascend910A5Prefix = "Ascend950"
)

// IsNPUResourceDeviceType reports whether the DevType uses "npu" as its external
// resource device type, which is the case for the Ascend950/960 generations
// (as opposed to "Ascend910"/"Ascend310"). These generations share the same
// containerization policy: hisi_hdc only, no dvpp_cmdlist / devmm_svm, no
// virtual device.
func IsNPUResourceDeviceType(devType string) bool {
	return devType == Ascend910A5 || devType == Ascend960
}
