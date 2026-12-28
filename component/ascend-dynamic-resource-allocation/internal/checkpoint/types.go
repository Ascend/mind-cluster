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

// Package checkpoint persists prepared claim ownership.
package checkpoint

import (
	"encoding/json"
	"errors"
)

// ErrNotFound indicates that no prepared state exists for a claim.
var ErrNotFound = errors.New("prepared claim not found")

// ErrPersistence indicates that Put updated memory but failed to persist it.
var ErrPersistence = errors.New("persist prepared claim failed")

// ClaimDevice records one device prepared for a claim request.
type ClaimDevice struct {
	Request      string   `json:"request"`
	DriverName   string   `json:"driverName"`
	PoolName     string   `json:"poolName"`
	DeviceName   string   `json:"deviceName"`
	CDIDeviceIDs []string `json:"cdiDeviceIDs,omitempty"`
	// DeviceData holds driver-specific JSON interpreted by the device manager.
	DeviceData map[string]json.RawMessage `json:"deviceData,omitempty"`
}

// ClaimState is the durable state of one prepared claim.
type ClaimState struct {
	ClaimUID string        `json:"claimUID"`
	Devices  []ClaimDevice `json:"devices"`
}

// Store persists prepared claim state.
type Store interface {
	Get(claimUID string) (*ClaimState, error)
	List() []*ClaimState
	// Put wraps ErrPersistence on disk failure and retains the memory update.
	Put(state *ClaimState) error
	Delete(claimUID string) error
}

func cloneClaimState(in *ClaimState) *ClaimState {
	if in == nil {
		return nil
	}
	out := *in
	out.Devices = make([]ClaimDevice, len(in.Devices))
	for i := range in.Devices {
		out.Devices[i] = in.Devices[i]
		out.Devices[i].CDIDeviceIDs = append([]string(nil), in.Devices[i].CDIDeviceIDs...)
		if in.Devices[i].DeviceData != nil {
			out.Devices[i].DeviceData = make(map[string]json.RawMessage, len(in.Devices[i].DeviceData))
			for key, value := range in.Devices[i].DeviceData {
				out.Devices[i].DeviceData[key] = append(json.RawMessage(nil), value...)
			}
		}
	}
	return &out
}
