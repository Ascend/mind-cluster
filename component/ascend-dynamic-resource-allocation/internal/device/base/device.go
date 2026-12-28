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

package base

import (
	"k8s.io/api/resource/v1"
)

// DeviceBase contains fields shared by all device types.
type DeviceBase struct {
	Name       string
	DriverName string
	PoolName   string
}

// DeviceName returns the driver-unique DRA device name.
func (d DeviceBase) DeviceName() string {
	return d.Name
}

// Device is the common DRA-facing device contract.
type Device interface {
	DeviceName() string
	ToResourceDevice() v1.Device
}
