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

// Package domain discovers NPU devices and selects their fault detection profile.
package domain

import (
	"fmt"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/devmgr"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
)

// DeviceDomain supplies NPU device discovery, configuration and profile selection.
type DeviceDomain struct {
	// generation is the chip-generation implementation picked at assembly
	generation Generation
	// cfg is the domain configuration, built once at assembly (the empty
	// path falls back to the domain default) and handed to the profile and
	// the framework config source alike
	cfg *config.Config
}

// Compile-time check: the capability layer satisfies the domain contract.
var _ framework.DeviceDomain = (*DeviceDomain)(nil)

// NewDeviceDomain assembles the NPU domain over the host-assembled start
// options: the domain picks its own device manager and fault code file
// path off the shared options, and the manager's device type picks the
// generation, which owns dmgr from then on. A missing manager or an
// unregistered device type is an assembly error and the host degrades to
// running without the fault feature; the manager type never crosses this
// constructor. The interface return keeps the concrete type out of the
// boundary (a typed-nil would smuggle past the nil checks of the start
// entry).
func NewDeviceDomain(opts *devmgr.StartOptions) (framework.DeviceDomain, error) {
	dmgr := opts.Managers.Npu
	if dmgr == nil {
		return nil, fmt.Errorf("npu fault detection: device manager is not set")
	}
	generation, err := GenerationFor(dmgr.GetDevType())
	if err != nil {
		return nil, err
	}
	generation.SetDmgr(dmgr)
	codePath := opts.CodePaths[npu.DomainName]
	if codePath == "" {
		codePath = npu.DefaultFaultCodePath
	}
	// the one-shot assembly line: the domain start result with the effective
	// fault code file path (the fallback included)
	hwlog.RunLog.Infof("npu/domain: fault detection domain assembled, deviceType=%s, faultCodePath=%s",
		dmgr.GetDevType(), codePath)
	return &DeviceDomain{generation: generation, cfg: config.NewConfig(codePath)}, nil
}

// EnumerateDevices enumerates the node devices per the generation's own
// scheme.
func (d *DeviceDomain) EnumerateDevices() ([]common.DeviceInfo, error) {
	return d.generation.EnumerateDevices()
}

// Profile returns the generation assembly point, wired with the domain
// config built at assembly; the generation was validated at assembly, so
// the routing cannot fail here.
func (d *DeviceDomain) Profile(reporters []framework.Reporter) (framework.DetectionProfile, error) {
	return d.generation.Profile(d.cfg, reporters), nil
}

// Config returns the domain configuration source built at assembly.
func (d *DeviceDomain) Config() common.ConfigSource {
	return d.cfg
}
