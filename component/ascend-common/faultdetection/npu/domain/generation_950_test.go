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

package domain

import (
	"errors"
	"strings"
	"testing"

	"ascend-common/devmanager"
)

type failingEnumeration struct {
	devmanager.DeviceManagerMock
	listErr error
	physErr error
}

func (m *failingEnumeration) GetDeviceList() (int32, []int32, error) {
	return 1, []int32{4}, m.listErr
}

func (m *failingEnumeration) GetPhysicIDFromLogicID(int32) (int32, error) {
	return 0, m.physErr
}

func TestAscend950EnumerationPropagatesHardwareErrors(t *testing.T) {
	failure := errors.New("manager error")
	tests := []struct {
		name string
		mgr  *failingEnumeration
		want string
	}{
		{"device list", &failingEnumeration{listErr: failure}, "enumerate npu devices"},
		{"physical id", &failingEnumeration{physErr: failure}, "device 4 physical id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generation := NewAscend950Generation()
			generation.SetDmgr(tt.mgr)
			devices, err := generation.EnumerateDevices()
			if devices != nil || !errors.Is(err, failure) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("EnumerateDevices() = (%v, %v), want wrapped error for %q", devices, err, tt.want)
			}
		})
	}
}
