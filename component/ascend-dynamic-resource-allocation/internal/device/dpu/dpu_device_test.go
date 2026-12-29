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

package dpu

import (
	"path/filepath"
	"strings"
	"testing"

	"tags.cncf.io/container-device-interface/pkg/parser"
)

func TestCDINameEncodesCompleteIdentity(t *testing.T) {
	cases := [][3]string{
		{"claim", "dpu/fast", "0000f"},
		{"claim", "dpu-fast", "0000f"},
		{"claim", "a-b", "c"},
		{"claim", "a", "b-c"},
		{"claim-a", "b", "c"},
		{"claim", strings.Repeat("a", 63) + "/" + strings.Repeat("b", 63), strings.Repeat("c", 63)},
	}
	seen := make(map[string]bool)
	for _, identity := range cases {
		name := cdiName(identity[0], identity[1], identity[2])
		if len(name) != 70 || !strings.HasPrefix(name, "claim-") ||
			filepath.Base(name) != name || strings.Contains(name, "..") {
			t.Fatalf("unsafe or unbounded artifact name %q", name)
		}
		if err := parser.ValidateDeviceName(name); err != nil {
			t.Fatal(err)
		}
		if seen[name] {
			t.Fatalf("distinct claim/request/device identities collided: %v", identity)
		}
		seen[name] = true
		if got := cdiName(identity[0], identity[1], identity[2]); got != name {
			t.Fatalf("artifact name is not stable: %q != %q", got, name)
		}
	}
}

func TestPreparedCDINamePreservesAndValidatesCheckpointIDs(t *testing.T) {
	for _, name := range []string{"claim-old-dpu-0000f", cdiName("claim", "dpu/fast", "0000f")} {
		got, err := preparedcdiName([]string{deviceKind + "=" + name})
		if err != nil || got != name {
			t.Fatalf("prepared identity changed: %q, %v", got, err)
		}
	}
	for _, ids := range [][]string{
		nil,
		{"other.example/nic=claim"},
		{deviceKind + "=bad/name"},
		{deviceKind + "=a..b"},
		{deviceKind + "="},
		{deviceKind + "=first", deviceKind + "=second"},
	} {
		if _, err := preparedcdiName(ids); err == nil {
			t.Fatalf("accepted invalid checkpoint CDI IDs: %v", ids)
		}
	}
}
