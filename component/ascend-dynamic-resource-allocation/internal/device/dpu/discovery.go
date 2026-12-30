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
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/Mellanox/rdmamap"
	"github.com/vishvananda/netlink"

	"ascend-common/common-utils/hwlog"
	"ascend-dynamic-resource-allocation/internal/device/base"
	dpuFlags "ascend-dynamic-resource-allocation/internal/flags/dpu"
)

const (
	requiredRDMADeviceCm     = "rdma_cm"
	requiredRDMADeviceUverbs = "uverbs"
)

// DPUDiscovery dispatches device discovery by the configured bus type.
type DPUDiscovery struct {
	mu              sync.Mutex
	rejected        map[string]string
	Root            string
	PoolName        string
	BusType         string
	rdmaCharDevices func(string) []string
	linkEncapType   func(string) (string, error)
	numaNode        func(string, string) (int, error)
}

var _ base.Discovery = (*DPUDiscovery)(nil)

// NewDPUDiscovery binds the inventory path and bus-specific discovery selector.
func NewDPUDiscovery(root, poolName, busType string) *DPUDiscovery {
	return &DPUDiscovery{
		Root:            root,
		PoolName:        poolName,
		BusType:         busType,
		rdmaCharDevices: rdmamap.GetRdmaCharDevices,
		linkEncapType:   linkEncapType,
		numaNode:        readNUMANode,
	}
}

// Discover uses an explicit bus selector instead of guessing from the inventory path.
func (d *DPUDiscovery) Discover(ctx context.Context) ([]base.Device, error) {
	if !filepath.IsAbs(d.Root) || d.PoolName == "" {
		return nil, fmt.Errorf("DPU discovery requires an absolute sysfs path and pool name")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	switch d.BusType {
	case dpuFlags.BusTypeUB:
		return d.discoverFromUB(ctx)
	case dpuFlags.BusTypePCIe:
		return nil, fmt.Errorf("PCIe DPU discovery is not implemented")
	default:
		return nil, fmt.Errorf("unsupported DPU discovery bus type %q", d.BusType)
	}
}

// discoverFromUB mirrors the UB inventory used by k8s-rdma-shared-dev-plugin.
// Entries without the required driver, InfiniBand or RDMA nodes are skipped.
func (d *DPUDiscovery) discoverFromUB(_ context.Context) ([]base.Device, error) {
	entries, err := os.ReadDir(d.Root)
	if os.IsNotExist(err) {
		d.rejected = nil
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read UB devices directory %s: %w", d.Root, err)
	}
	devices := make([]base.Device, 0, len(entries))
	rejected := make(map[string]string)
	for _, entry := range entries {
		info, err := d.readUBDeviceInfo(filepath.Join(d.Root, entry.Name()), entry.Name())
		if err != nil {
			d.reportRejection(rejected, entry.Name(), err.Error())
			continue
		}
		rdmaDevices := d.rdmaCharDevices(info.IBDeviceName)
		if !hasRequiredRDMADevices(rdmaDevices) {
			paths := append([]string(nil), rdmaDevices...)
			sort.Strings(paths)
			d.reportRejection(rejected, info.UBID, fmt.Sprintf("missing required RDMA character devices: %v", paths))
			continue
		}
		device := NewDPUDevice(d.PoolName, info.UBID)
		device.BusType = dpuFlags.BusTypeUB
		device.BusID = info.UBID
		device.IBDeviceName = info.IBDeviceName
		device.Vendor = info.Vendor
		device.HardwareDeviceID = info.HardwareDeviceID
		device.KernelDriverName = info.KernelDriverName
		device.IfName = info.IfName
		device.LinkType = info.LinkType
		device.RDMACharDevices = rdmaDevices
		deviceDir := filepath.Join(d.Root, entry.Name())
		device.NUMA, err = d.numaNode(deviceDir, info.IBDeviceName)
		if err != nil {
			device.NUMA = -1
			hwlog.RunLog.Warnf("read DPU NUMA failed: UBID=%s, path=%s, error=%v", info.UBID, deviceDir, err)
		}
		devices = append(devices, device)
	}
	d.rejected = rejected
	return devices, nil
}

func (d *DPUDiscovery) reportRejection(current map[string]string, id, reason string) {
	current[id] = reason
	if d.rejected[id] == reason {
		return
	}
	hwlog.RunLog.Warnf("skip ub device %s: %s", id, reason)
}

type ubDeviceInfo struct {
	UBID             string
	IBDeviceName     string
	Vendor           string
	HardwareDeviceID string
	KernelDriverName string
	IfName           string
	LinkType         string
}

func (d *DPUDiscovery) readUBDeviceInfo(deviceDir, ubID string) (ubDeviceInfo, error) {
	info := ubDeviceInfo{UBID: ubID}
	info.Vendor = readTrimmed(filepath.Join(deviceDir, "vendor"), ubID)
	info.HardwareDeviceID = readTrimmed(filepath.Join(deviceDir, "device"), ubID)

	driverPath, err := os.Readlink(filepath.Join(deviceDir, "driver"))
	if err != nil {
		return ubDeviceInfo{}, fmt.Errorf("read UB driver: %w", err)
	}
	info.KernelDriverName = filepath.Base(driverPath)

	info.IBDeviceName, err = firstDirEntry(filepath.Join(deviceDir, "infiniband"))
	if err != nil {
		return ubDeviceInfo{}, err
	}
	info.IfName, err = firstDirEntry(filepath.Join(deviceDir, "net"))
	if err != nil {
		hwlog.RunLog.Warnf("read DPU network interface failed: UBID=%s, path=%s, error=%v",
			ubID, filepath.Join(deviceDir, "net"), err)
		return info, nil
	}
	if info.IfName != "" {
		info.LinkType, err = d.linkEncapType(info.IfName)
		if err != nil {
			hwlog.RunLog.Warnf("read DPU link type failed: UBID=%s, interface=%s, path=%s, error=%v",
				ubID, info.IfName, filepath.Join(deviceDir, "net", info.IfName), err)
		}
	}
	return info, nil
}

func firstDirEntry(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", dir, err)
	}
	if len(entries) == 0 {
		return "", fmt.Errorf("no entries found in %s", dir)
	}
	return entries[0].Name(), nil
}

func hasRequiredRDMADevices(paths []string) bool {
	found := map[string]bool{}
	for _, current := range paths {
		name := filepath.Base(current)
		for _, required := range []string{requiredRDMADeviceCm, requiredRDMADeviceUverbs} {
			if strings.Contains(name, required) {
				found[required] = true
			}
		}
	}
	return found[requiredRDMADeviceCm] && found[requiredRDMADeviceUverbs]
}

func linkEncapType(ifName string) (string, error) {
	link, err := netlink.LinkByName(ifName)
	if err != nil {
		return "", err
	}
	return link.Attrs().EncapType, nil
}

func readNUMANode(deviceDir, ibDeviceName string) (int, error) {
	candidates := []string{
		filepath.Join(deviceDir, "infiniband", ibDeviceName, "device", "numa"),
		filepath.Join("/sys/class/infiniband", ibDeviceName, "device", "numa"),
	}
	for _, path := range candidates {
		node, found, err := readNUMAValue(path)
		if err != nil {
			return -1, fmt.Errorf("read NUMA node from %s: %w", path, err)
		}
		if found {
			return node, nil
		}
	}
	hwlog.RunLog.Warnf("DPU NUMA node not reported: UBID=%s, paths=%v", filepath.Base(deviceDir), candidates)
	return -1, nil
}

func readNUMAValue(path string) (int, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	node, err := strconv.ParseInt(strings.TrimSpace(string(data)), 0, 32)
	if err != nil {
		return 0, false, fmt.Errorf("parse NUMA node from %s: %w", path, err)
	}
	if node < 0 {
		return 0, false, nil
	}
	return int(node), true, nil
}

func readTrimmed(path, ubID string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		hwlog.RunLog.Warnf("read DPU attribute failed: UBID=%s, path=%s, error=%v", ubID, path, err)
		return ""
	}
	return strings.TrimSpace(string(data))
}
