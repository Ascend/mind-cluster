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

import "testing"

// TestNewInterface covers construction.
func TestNewInterface(t *testing.T) {
	i := NewInterface("ens1f0", "hinic0", "/sys/class/net/ens1f0")
	if i.EthName != "ens1f0" || i.HcaName != "hinic0" || i.SysfsPath != "/sys/class/net/ens1f0" {
		t.Errorf("NewInterface fields = %+v", i)
	}
}
