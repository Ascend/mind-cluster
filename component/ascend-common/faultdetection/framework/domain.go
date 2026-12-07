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

package framework

import "ascend-common/faultdetection/common"

// DeviceDomain supplies device discovery, profile selection and fault configuration.
type DeviceDomain interface {
	// EnumerateDevices enumerates the node devices into the library's
	// device identity vocabulary; enumeration failure is a start failure
	// (the host degrades to running without the fault feature).
	EnumerateDevices() ([]common.DeviceInfo, error)
	// Profile assembles the generation profile with the runtime's reporters.
	Profile(reporters []Reporter) (DetectionProfile, error)
	// Config builds the domain configuration source; a load failure
	// degrades to the empty configuration and never aborts the start.
	Config() common.ConfigSource
}
