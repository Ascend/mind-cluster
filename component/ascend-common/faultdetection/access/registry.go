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

package access

import (
	"ascend-common/devmanager"
	"ascend-common/faultdetection/devmgr"
	"ascend-common/faultdetection/framework"
	npu "ascend-common/faultdetection/npu/domain"
)

// domainConstructor creates the device domain from the start options.
type domainConstructor func(opts *devmgr.StartOptions) (framework.DeviceDomain, error)

// domainConstructors maps supported device domains to their constructors.
var domainConstructors = map[string]domainConstructor{
	DomainNpu: npu.NewDeviceDomain,
}

// WithNpuDeviceManager sets the NPU domain device manager.
func WithNpuDeviceManager(mgr devmanager.DeviceInterface) Option {
	return func(o *startOptions) { o.Managers.Npu = mgr }
}
