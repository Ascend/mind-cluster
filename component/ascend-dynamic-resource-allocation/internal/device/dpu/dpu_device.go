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
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"

	"k8s.io/api/resource/v1"
	"k8s.io/utils/ptr"
	"tags.cncf.io/container-device-interface/pkg/parser"
	"tags.cncf.io/container-device-interface/specs-go"

	"ascend-dynamic-resource-allocation/internal/device/base"
	"ascend-dynamic-resource-allocation/internal/flags/dpu"
)

const (
	// DriverName is the kubelet DRA driver name for DPU devices.
	DriverName = dpu.DefaultDriverName
	deviceKind = DriverName + "/hca"
)

const (
	attributeBusType    = "busType"
	attributeBusID      = "busID"
	attributeDeviceName = "deviceName"
	attributeVendor     = "vendor"
	attributeDeviceID   = "deviceID"
	attributeDriver     = "driver"
	attributeIfName     = "ifName"
	attributeLinkType   = "linkType"
	attributeNUMA       = "numa"
)

// DPUDevice is the DPU resource published by the DRA driver.
type DPUDevice struct {
	base.DeviceBase
	BusType          string // Bus used to discover the device, currently UB.
	BusID            string // UBID on UB; a PCI address can be used by future PCI discovery.
	IBDeviceName     string
	Vendor           string
	HardwareDeviceID string
	KernelDriverName string // Basename of the sysfs driver symlink target.
	IfName           string
	LinkType         string
	RDMACharDevices  []string
	NUMA             int
}

var _ base.Device = (*DPUDevice)(nil)

// NewDPUDevice initializes the DRA identity; discovery fills bus-specific attributes.
func NewDPUDevice(poolName, deviceName string) *DPUDevice {
	return &DPUDevice{
		DeviceBase: base.DeviceBase{
			Name:       deviceName,
			DriverName: DriverName,
			PoolName:   poolName,
		},
		NUMA: -1,
	}
}

// ToResourceDevice builds the device name and discovery attributes published in a ResourceSlice.
func (d DPUDevice) ToResourceDevice() v1.Device {
	attributes := make(map[v1.QualifiedName]v1.DeviceAttribute)
	setStringAttribute(attributes, attributeBusType, d.BusType)
	setStringAttribute(attributes, attributeBusID, d.BusID)
	setStringAttribute(attributes, attributeDeviceName, d.IBDeviceName)
	setStringAttribute(attributes, attributeVendor, d.Vendor)
	setStringAttribute(attributes, attributeDeviceID, d.HardwareDeviceID)
	setStringAttribute(attributes, attributeDriver, d.KernelDriverName)
	setStringAttribute(attributes, attributeIfName, d.IfName)
	setStringAttribute(attributes, attributeLinkType, d.LinkType)
	if d.NUMA >= 0 {
		attributes[v1.QualifiedName(attributeNUMA)] = v1.DeviceAttribute{
			IntValue: ptr.To(int64(d.NUMA)),
		}
	}
	return v1.Device{Name: d.DeviceName(), Attributes: attributes}
}

// GenerateCDIDevice builds one entry from its prepared CDI ID and cached RDMA paths.
// It does not probe host device nodes. The CDI ID is deviceKind + "=" + the returned Name.
func (d *DPUDevice) GenerateCDIDevice(preparedIDs ...string) (specs.Device, error) {
	if len(d.RDMACharDevices) == 0 {
		return specs.Device{}, fmt.Errorf("DPU %s has no RDMA character devices", d.DeviceName())
	}
	for _, containerPath := range d.RDMACharDevices {
		relativePath, found := strings.CutPrefix(containerPath, "/dev/")
		if !found || relativePath == "" {
			return specs.Device{}, fmt.Errorf("DPU %s has invalid device path %q",
				d.DeviceName(), containerPath)
		}
		cleanPath := filepath.Clean(relativePath)
		if filepath.IsAbs(cleanPath) || cleanPath == "." || cleanPath == ".." ||
			strings.HasPrefix(cleanPath, ".."+string(filepath.Separator)) {
			return specs.Device{}, fmt.Errorf("DPU %s has invalid device path %q",
				d.DeviceName(), containerPath)
		}
	}
	name, err := preparedcdiName(preparedIDs)
	if err != nil {
		return specs.Device{}, err
	}
	return specs.Device{
		Name:           name,
		ContainerEdits: specs.ContainerEdits{DeviceNodes: deviceNodes(d.RDMACharDevices)},
	}, nil
}

func setStringAttribute(
	attributes map[v1.QualifiedName]v1.DeviceAttribute,
	key string,
	value string) {
	if value != "" {
		attributes[v1.QualifiedName(key)] = v1.DeviceAttribute{
			StringValue: ptr.To(value),
		}
	}
}

// claimSpecName returns the YAML filename determined only by the claim UID.
func claimSpecName(claimUID string) string {
	digest := sha256.Sum256([]byte(claimUID))
	return fmt.Sprintf("%s-claim_%x.yaml", strings.ReplaceAll(deviceKind, "/", "-"), digest)
}

func cdiName(claimUID, request, deviceName string) string {
	// Length prefixes make the identity unambiguous even when a request contains
	// '/' or a component contains '-'. The digest keeps the filename bounded.
	identity := fmt.Sprintf("%d:%s%d:%s%d:%s", len(claimUID), claimUID, len(request), request, len(deviceName), deviceName)
	digest := sha256.Sum256([]byte(identity))
	return fmt.Sprintf("claim-%x", digest)
}

// Preserve the CDI identity already returned to kubelet, including pre-upgrade
// checkpoints. New allocations always use the encoded name above.
func preparedcdiName(ids []string) (string, error) {
	if len(ids) != 1 {
		return "", fmt.Errorf("expected one prepared DPU CDI ID, got %d", len(ids))
	}
	name, ok := strings.CutPrefix(ids[0], deviceKind+"=")
	if !ok || parser.ValidateDeviceName(name) != nil || strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid prepared DPU CDI ID %q", ids[0])
	}
	return name, nil
}

func deviceNodes(paths []string) []*specs.DeviceNode {
	nodes := make([]*specs.DeviceNode, 0, len(paths))
	for _, path := range paths {
		nodes = append(nodes, &specs.DeviceNode{
			Path:        path,
			HostPath:    path,
			Permissions: "rwm",
		})
	}
	return nodes
}
