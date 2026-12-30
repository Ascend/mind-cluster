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
	"runtime"
	"testing"

	"ascend-common/common-utils/hwlog"
	"github.com/agiledragon/gomonkey/v2"

	"ascend-dynamic-resource-allocation/internal/device/base"
	dpuFlags "ascend-dynamic-resource-allocation/internal/flags/dpu"
)

func TestMain(m *testing.M) {
	if err := hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background()); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestDPUDiscoveryMatchesUBDeviceAttributes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("UB discovery fixture requires symlinks")
	}
	root := t.TempDir()
	ub := filepath.Join(root, "0000f")
	if err := os.MkdirAll(filepath.Join(ub, "infiniband", "ub0"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(ub, "net", "eth0"), 0o750); err != nil {
		t.Fatal(err)
	}
	driver := filepath.Join(root, "drivers", "hinic")
	if err := os.MkdirAll(driver, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(driver, filepath.Join(ub, "driver")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ub, "vendor"), []byte("0xcc08\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ub, "device"), []byte("0x8200\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	numaDir := filepath.Join(ub, "infiniband", "ub0", "device")
	if err := os.MkdirAll(numaDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(numaDir, "numa"), []byte("0x01\n"), 0o640); err != nil {
		t.Fatal(err)
	}

	discovery := NewDPUDiscovery(root, "node-1", dpuFlags.BusTypeUB)
	discovery.rdmaCharDevices = func(string) []string {
		return []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs7"}
	}
	discovery.linkEncapType = func(string) (string, error) { return "ether", nil }

	devices, err := discovery.Discover(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("expected one device, got %d", len(devices))
	}
	device := devices[0].(*DPUDevice)
	if device.DeviceName() != "0000f" ||
		device.IBDeviceName != "ub0" ||
		device.BusType != dpuFlags.BusTypeUB || device.BusID != "0000f" ||
		device.Vendor != "0xcc08" ||
		device.HardwareDeviceID != "0x8200" ||
		device.KernelDriverName != "hinic" ||
		device.IfName != "eth0" ||
		device.LinkType != "ether" ||
		device.NUMA != 1 {
		t.Fatalf("unexpected UB attributes: %+v", device)
	}
	if len(device.RDMACharDevices) != 2 {
		t.Fatalf("unexpected RDMA devices: %v", device.RDMACharDevices)
	}
	busType := device.ToResourceDevice().Attributes[attributeBusType].StringValue
	busID := device.ToResourceDevice().Attributes["busID"].StringValue
	if busType == nil || *busType != dpuFlags.BusTypeUB || busID == nil || *busID != "0000f" {
		t.Fatal("bus attributes were not published")
	}
	numa := device.ToResourceDevice().Attributes[attributeNUMA].IntValue
	if numa == nil || *numa != 1 {
		t.Fatalf("NUMA attribute was not published: %+v", device.ToResourceDevice().Attributes)
	}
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

func TestDPUDiscoverySkipsMissingRequiredRDMADevices(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("UB discovery fixture requires symlinks")
	}
	root := t.TempDir()
	ub := filepath.Join(root, "0000f")
	if err := os.MkdirAll(filepath.Join(ub, "infiniband", "ub0"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(ub, "net", "eth0"), 0o750); err != nil {
		t.Fatal(err)
	}
	driver := filepath.Join(root, "drivers", "hinic")
	if err := os.MkdirAll(driver, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(driver, filepath.Join(ub, "driver")); err != nil {
		t.Fatal(err)
	}
	discovery := NewDPUDiscovery(root, "node-1", dpuFlags.BusTypeUB)
	discovery.rdmaCharDevices = func(string) []string {
		return []string{"/dev/infiniband/uverbs7"}
	}
	discovery.linkEncapType = func(string) (string, error) { return "ether", nil }

	devices, err := discovery.Discover(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 0 {
		t.Fatalf("device without rdma_cm must be skipped: %+v", devices)
	}
}

func discoveryFixture(t *testing.T) (string, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "devices")
	device := filepath.Join(root, "0000f")
	if err := os.MkdirAll(filepath.Join(device, "infiniband", "ub0"), 0o750); err != nil {
		t.Fatal(err)
	}
	driver := t.TempDir()
	if err := os.Symlink(driver, filepath.Join(device, "driver")); err != nil {
		t.Fatal(err)
	}
	return root, device
}

func TestDiscoveryAllowsMissingOrEmptyNetDirectory(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing", true: "empty"}[empty], func(t *testing.T) {
			root, device := discoveryFixture(t)
			if empty {
				if err := os.Mkdir(filepath.Join(device, "net"), 0o750); err != nil {
					t.Fatal(err)
				}
			}
			discovery := NewDPUDiscovery(root, "node-a", dpuFlags.BusTypeUB)
			discovery.rdmaCharDevices = func(string) []string { return []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs0"} }
			discovery.linkEncapType = func(string) (string, error) { t.Fatal("link type lookup requires a net interface"); return "", nil }
			devices, err := discovery.Discover(context.Background())
			if err != nil || len(devices) != 1 {
				t.Fatalf("device was rejected: %+v, %v", devices, err)
			}
			discovered := devices[0].(*DPUDevice)
			if discovered.IfName != "" || discovered.LinkType != "" {
				t.Fatalf("unexpected network attributes: %+v", devices[0])
			}
		})
	}
}

func TestDiscoveryRecoversAfterRejectedDevice(t *testing.T) {
	root, device := discoveryFixture(t)
	driverLink := filepath.Join(device, "driver")
	target, err := os.Readlink(driverLink)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(driverLink); err != nil {
		t.Fatal(err)
	}
	discovery := NewDPUDiscovery(root, "node-a", dpuFlags.BusTypeUB)
	discovery.rdmaCharDevices = func(string) []string { return []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs0"} }
	for i := 0; i < 3; i++ {
		if devices, err := discovery.Discover(context.Background()); err != nil || len(devices) != 0 {
			t.Fatalf("device without driver must be skipped: %v, %v", devices, err)
		}
	}
	if err := os.Symlink(target, driverLink); err != nil {
		t.Fatal(err)
	}
	if devices, err := discovery.Discover(context.Background()); err != nil || len(devices) != 1 {
		t.Fatalf("recovery: %v, %v", devices, err)
	}
	if err := os.Remove(driverLink); err != nil {
		t.Fatal(err)
	}
	if devices, err := discovery.Discover(context.Background()); err != nil || len(devices) != 0 {
		t.Fatalf("device must be skipped again after driver removal: %v, %v", devices, err)
	}
}

func TestDPUDiscoverySelectsBusExplicitly(t *testing.T) {
	for _, tc := range []struct {
		bus, directory string
		wantUB         bool
	}{
		{dpuFlags.BusTypeUB, "custom-pcie-inventory", true},
		{dpuFlags.BusTypePCIe, "contains-ub", false},
		{"unknown", "ub", false},
	} {
		t.Run(tc.bus, func(t *testing.T) {
			calls := 0
			patches := gomonkey.ApplyFunc((*DPUDiscovery).discoverFromUB,
				func(*DPUDiscovery, context.Context) ([]base.Device, error) { calls++; return nil, nil })
			defer patches.Reset()
			discovery := NewDPUDiscovery(filepath.Join(t.TempDir(), tc.directory), "node-a", tc.bus)
			_, err := discovery.Discover(context.Background())
			if tc.wantUB {
				if err != nil || calls != 1 {
					t.Fatalf("UB selection must be independent of path text: calls=%d err=%v", calls, err)
				}
			} else if err == nil || calls != 0 {
				t.Fatalf("unsupported buses must fail without falling back to UB: calls=%d err=%v", calls, err)
			}
		})
	}
}
