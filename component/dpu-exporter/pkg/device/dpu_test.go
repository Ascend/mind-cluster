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

// TestNewDPU covers construction.
func TestNewDPU(t *testing.T) {
	d := NewDPU("hinic0", "CAL_2X400G_UB_EXP", "hinic0")
	if d.CardName != "hinic0" || d.CardType != "CAL_2X400G_UB_EXP" || d.HcaName != "hinic0" {
		t.Errorf("NewDPU fields = %+v", d)
	}
	if got := d.GetEthList(); len(got) != 0 {
		t.Errorf("GetEthList() = %v, want empty", got)
	}
}

// TestDPUGetEthList covers GetEthList ordering.
func TestDPUGetEthList(t *testing.T) {
	d := NewDPU("hinic0", "CAL_2X400G_UB_EXP", "hinic0")
	d.Interfaces = []Interface{
		NewInterface("ens1f0", "hinic0", "/sys/class/net/ens1f0"),
		NewInterface("ens1p1", "hinic0", "/sys/class/net/ens1p1"),
	}
	eth := d.GetEthList()
	if len(eth) != 2 || eth[0] != "ens1f0" || eth[1] != "ens1p1" {
		t.Errorf("GetEthList() = %v, want [ens1f0 ens1p1]", eth)
	}
}
