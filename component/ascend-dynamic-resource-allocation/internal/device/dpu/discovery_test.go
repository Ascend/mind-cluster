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
	"context"
	"os"
	"path/filepath"

	"testing"

	"ascend-common/common-utils/hwlog"
	"github.com/agiledragon/gomonkey/v2"
)

func TestMain(m *testing.M) {
	if err := hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background()); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestReadNUMANodeVendorPath(t *testing.T) {
	deviceDir := t.TempDir()
	numaDir := filepath.Join(deviceDir, "infiniband", "hrn5_5", "device")
	if err := os.MkdirAll(numaDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(numaDir, "numa"), []byte("0x02\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	node, err := readNUMANode(deviceDir, "hrn5_5")
	if err != nil {
		t.Fatal(err)
	}
	if node != 2 {
		t.Fatalf("NUMA node = %d, want 2", node)
	}
}

func TestReadNUMANodeFallbackAndMissing(t *testing.T) {
	for _, fallbackExists := range []bool{true, false} {
		t.Run(map[bool]string{true: "class path fallback", false: "both paths missing"}[fallbackExists], func(t *testing.T) {
			deviceDir := t.TempDir()
			paths := []string{
				filepath.Join(deviceDir, "infiniband", "hrn5_4", "device", "numa"),
				filepath.Join("/sys/class/infiniband", "hrn5_4", "device", "numa"),
			}
			calls := 0
			patches := gomonkey.ApplyFunc(readNUMAValue, func(path string) (int, bool, error) {
				if calls >= len(paths) || path != paths[calls] {
					t.Fatalf("unexpected NUMA candidate: %s", path)
				}
				calls++
				return 3, calls == 2 && fallbackExists, nil
			})
			defer patches.Reset()
			node, err := readNUMANode(deviceDir, "hrn5_4")
			if err != nil || calls != 2 {
				t.Fatalf("NUMA fallback did not check both paths: node=%d, calls=%d, error=%v", node, calls, err)
			}
			device := NewDPUDevice("node-1", "0")
			device.NUMA = node
			attribute, published := device.ToResourceDevice().Attributes[attributeNUMA]
			if fallbackExists {
				if node != 3 || !published || attribute.IntValue == nil || *attribute.IntValue != 3 {
					t.Fatalf("fallback NUMA value not published: node=%d, attribute=%+v", node, attribute)
				}
			} else if node != -1 || published {
				t.Fatalf("unknown NUMA must remain -1 without a ResourceSlice attribute: node=%d, published=%v", node, published)
			}
		})
	}
}
