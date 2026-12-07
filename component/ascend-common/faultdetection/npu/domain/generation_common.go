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

// generation_common.go — the common base every NPU generation embeds: it
// holds the device manager, so the embedding generations only fill the
// genuinely per-generation logic (the enumeration scheme and the profile
// assembly point).
package domain

import (
	"ascend-common/devmanager"
	"ascend-common/faultdetection/npu/adapter"
)

// CommonGeneration holds the device manager shared by every generation.
// Each concrete generation embeds this struct to obtain dmgr and SetDmgr
// without redeclaring them; only the genuinely per-generation logic lives
// in the embedding type.
type CommonGeneration struct {
	dmgr devmanager.DeviceInterface
}

// SetDmgr satisfies the Generation contract via embedding. The factory
// calls this once to hand the device manager to the generation.
func (c *CommonGeneration) SetDmgr(d devmanager.DeviceInterface) {
	c.dmgr = d
}

// NewReader is the custody hand-over inside the domain: the generation
// constructs the device-side adapter reader over its held dmgr, and dmgr
// never crosses a package boundary again afterwards. The reader satisfies
// the consumers' narrow ports structurally, checked for free at the
// assembly points where it is handed over as the interface-typed parameter.
func (c *CommonGeneration) NewReader() *adapter.DcmiReader {
	return adapter.NewDcmiReader(c.dmgr)
}
