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

// Package afterreport removes temporary NPU fault records after reporting.
package afterreport

import (
	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/flush"
	"ascend-common/faultdetection/npu/flusher"
)

// Revoker processes deferred recoveries or one-time faults from one pending store.
type Revoker struct {
	name     string
	pendings *flusher.PendingRevokes
}

// Compile-time check: the plugin satisfies the AfterReport-stage contract.
var _ interface {
	Name() string
	AfterReport(devs map[string]*common.DeviceStatus) error
} = (*Revoker)(nil)

// NewRevoker creates a revoker for the given pending store.
func NewRevoker(name string, pendings *flusher.PendingRevokes) *Revoker {
	return &Revoker{name: name, pendings: pendings}
}

// Name identifies the after-reporter in logs and validation.
func (r *Revoker) Name() string { return r.name }

// AfterReport removes the first matching record for each pending event and clears the store.
func (r *Revoker) AfterReport(devs map[string]*common.DeviceStatus) error {
	for _, event := range r.pendings.Events() {
		dev := common.DeviceOf(devs, event)
		if dev == nil {
			continue
		}
		if flush.Revoke(dev, event.Code) {
			hwlog.RunLog.Infof("%s: source=%s revoked device %s fault code %s", r.name, event.Source, dev.ID, event.Code)
		}
	}
	r.pendings.Clear()
	return nil
}
