/* Copyright 2026 Huawei Technologies Co., Ltd.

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

package devmanager

import (
	"ascend-common/api"
	"ascend-common/devmanager/dcmi"
)

// GetDieTypeByDevType returns the DCMI die type used to query the chip die ID
// for the given device type.
// Ascend 950DT and Ascend 960DT no longer support the VDIE interface,
// so DDIE is used instead; other device types use VDIE. devType accepts both the
// hardware type (api.Ascend910A5 / api.Ascend960) and the device-plugin resource
// name (api.NPULowerCase).
// Keep this mapping in sync across ascend-device-plugin and npu-exporter.
func GetDieTypeByDevType(devType string) dcmi.DieType {
	if api.IsNPUResourceDeviceType(devType) || devType == api.NPULowerCase {
		return dcmi.DDIE
	}
	return dcmi.VDIE
}
