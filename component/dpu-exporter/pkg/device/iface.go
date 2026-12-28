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

package device

// Interface represents a network interface belonging to a DPU.
// Collected metrics are stored in the central DpuCache, not on the struct.
type Interface struct {
	// EthName e.g. "ens1f0"
	EthName string
	// HcaName the HCA name associated with this interface
	HcaName string
	// SysfsPath e.g. "/sys/class/net/ens1f0"
	SysfsPath string
	// MacAddr MAC address (optional, may be empty)
	MacAddr string
}

// NewInterface creates an Interface
func NewInterface(ethName, hcaName, sysfsPath string) Interface {
	return Interface{
		EthName:   ethName,
		HcaName:   hcaName,
		SysfsPath: sysfsPath,
	}
}
