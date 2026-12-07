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

// generation.go — the intra-domain generation contract: everything that
// touches the device manager or varies by chip generation. Adding a
// generation means implementing this contract and registering it in the
// factory; the domain common base never branches on device type.
package domain

import (
	"fmt"

	"ascend-common/api"
	"ascend-common/devmanager"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/npu/config"
)

// Generation is the intra-domain generation contract: the enumeration
// scheme and the profile assembly point are the generation's own
// knowledge.
type Generation interface {
	// SetDmgr hands over the device manager; called once at assembly and
	// the generation owns dmgr from then on.
	SetDmgr(devmanager.DeviceInterface)
	// EnumerateDevices enumerates the node devices per the generation's
	// own scheme; each generation picks its own enumeration path.
	EnumerateDevices() ([]common.DeviceInfo, error)
	// Profile returns the generation assembly point, wired over the
	// reader derived from the held device manager and the handed-over
	// domain config.
	Profile(cfg *config.Config, reporters []framework.Reporter) framework.DetectionProfile
}

// GenerationFor routes the device-manager reported DevType to its
// generation; an unregistered type is an error so the host degrades to
// running without the fault feature.
func GenerationFor(devType string) (Generation, error) {
	switch devType {
	case api.Ascend910A5:
		return NewAscend950Generation(), nil
	default:
		return nil, fmt.Errorf("fault detection: device type %q has no registered generation", devType)
	}
}
