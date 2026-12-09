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

// Package custom cache utils for fault filtered by custom_filter_fault_processor
package custom

import (
	"sync"

	"clusterd/pkg/common/constant"
)

type faultCache struct {
	deletedDevFaultCm        map[string]*constant.AdvanceDeviceFaultCm
	deletedSwitchFaultCm     map[string]*constant.SwitchInfo
	deletedJobFaultDeviceMap map[string][]constant.FaultDevice
	rwMutex                  sync.RWMutex
}

// FaultCache custom fault cache
var FaultCache *faultCache

func init() {
	FaultCache = &faultCache{
		deletedDevFaultCm:        make(map[string]*constant.AdvanceDeviceFaultCm),
		deletedSwitchFaultCm:     make(map[string]*constant.SwitchInfo),
		deletedJobFaultDeviceMap: make(map[string][]constant.FaultDevice),
		rwMutex:                  sync.RWMutex{},
	}
}

// GetDeletedDevFaultCmForNodeMap get deleted dev fault cm for node map
func (cache *faultCache) GetDeletedDevFaultCmForNodeMap() map[string]*constant.AdvanceDeviceFaultCm {
	cache.rwMutex.RLock()
	defer cache.rwMutex.RUnlock()
	return cache.deletedDevFaultCm
}

// GetDeletedSwitchFaultCmForNodeMap get deleted switch fault cm for node map
func (cache *faultCache) GetDeletedSwitchFaultCmForNodeMap() map[string]*constant.SwitchInfo {
	cache.rwMutex.RLock()
	defer cache.rwMutex.RUnlock()
	return cache.deletedSwitchFaultCm
}

// GetDeletedJobFaultDeviceMap get deleted job fault device map
func (cache *faultCache) GetDeletedJobFaultDeviceMap() map[string][]constant.FaultDevice {
	cache.rwMutex.RLock()
	defer cache.rwMutex.RUnlock()
	return cache.deletedJobFaultDeviceMap
}

// SetDeletedDevFaultCmForNodeMap set deleted dev fault cm for node map
func (cache *faultCache) SetDeletedDevFaultCmForNodeMap(
	deletedDeviceFaultCmMap map[string]*constant.AdvanceDeviceFaultCm) {
	cache.rwMutex.Lock()
	defer cache.rwMutex.Unlock()
	cache.deletedDevFaultCm = deletedDeviceFaultCmMap
}

// SetDeletedSwitchFaultCmForNodeMap set deleted switch fault cm for node map
func (cache *faultCache) SetDeletedSwitchFaultCmForNodeMap(
	deletedSwitchFaultCmMap map[string]*constant.SwitchInfo) {
	cache.rwMutex.Lock()
	defer cache.rwMutex.Unlock()
	cache.deletedSwitchFaultCm = deletedSwitchFaultCmMap
}

// SetDeletedJobFaultDeviceMap set deleted job fault device map
func (cache *faultCache) SetDeletedJobFaultDeviceMap(deletedJobFaultDeviceMap map[string][]constant.FaultDevice) {
	cache.rwMutex.Lock()
	defer cache.rwMutex.Unlock()
	cache.deletedJobFaultDeviceMap = deletedJobFaultDeviceMap
}
