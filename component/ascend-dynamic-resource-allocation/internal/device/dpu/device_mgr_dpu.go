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
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"

	"k8s.io/api/resource/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"
	"tags.cncf.io/container-device-interface/specs-go"

	"ascend-common/common-utils/hwlog"
	"ascend-dynamic-resource-allocation/internal/cdi"
	"ascend-dynamic-resource-allocation/internal/checkpoint"
	"ascend-dynamic-resource-allocation/internal/device/base"
	"ascend-dynamic-resource-allocation/internal/flags/dpu"
)

const deviceDataMode = "mode"

var errPreparedDPUNotPresent = errors.New("prepared DPU device is not present")

func sharedSlots(devices []*DPUDevice) []*DPUDevice {
	pool := make([]string, 0)
	for _, device := range devices {
		pool = append(pool, device.RDMACharDevices...)
	}
	sort.Strings(pool)
	pool = slices.Compact(pool)

	slots := make([]*DPUDevice, 0, len(devices))
	for _, device := range devices {
		slot := *device
		slot.RDMACharDevices = append([]string(nil), pool...)
		slots = append(slots, &slot)
	}
	return slots
}

// DPUDeviceMgr manages DPU discovery and allocation ownership.
type DPUDeviceMgr struct {
	mu        sync.Mutex
	devices   []*DPUDevice
	allocated map[string][]*DPUDevice
	discovery base.Discovery
	mode      string
}

var _ base.DeviceMgr = (*DPUDeviceMgr)(nil)

// NewDPUDeviceMgr discovers devices, removes claims with missing devices and restores the remaining CDI files.
func NewDPUDeviceMgr(ctx context.Context, config *dpu.DPUDriverConfig) (*DPUDeviceMgr, error) {
	if config.DriverName != DriverName {
		return nil, fmt.Errorf("unsupported DPU driver name %q: expected %q", config.DriverName, DriverName)
	}
	if checkpoint.GlobalStore == nil {
		return nil, errors.New("claim state store is required")
	}
	if cdi.CDIManager == nil {
		return nil, errors.New("CDI manager is required")
	}
	manager := &DPUDeviceMgr{
		allocated: make(map[string][]*DPUDevice),
		discovery: NewDPUDiscovery(config.DPUSysfsRoot, config.NodeName, config.BusType),
		mode:      config.Mode,
	}
	states := checkpoint.GlobalStore.List()
	if err := manager.validateCheckpointMode(states); err != nil {
		hwlog.RunLog.Errorf("DPU checkpoint mode validation failed: %v", err)
		return nil, err
	}
	if _, err := manager.Discovery(ctx); err != nil {
		return nil, fmt.Errorf("initialize DPU discovery: %w", err)
	}
	hwlog.RunLog.Infof("restoring DPU checkpoint state: devices=%d, mode=%s, claims=%d",
		len(manager.devices), manager.mode, len(states))
	if err := manager.rebuildCheckpointCDI(ctx, states); err != nil {
		return nil, fmt.Errorf("restore DPU checkpoint CDI: %w", err)
	}
	hwlog.RunLog.Infof("DPU CDI restoration completed: claims=%d", len(checkpoint.GlobalStore.List()))
	return manager, nil
}

func (m *DPUDeviceMgr) validateCheckpointMode(states []*checkpoint.ClaimState) error {
	for _, state := range states {
		for _, prepared := range state.Devices {
			raw := prepared.DeviceData[deviceDataMode]
			if len(raw) == 0 {
				return fmt.Errorf("DPU checkpoint claim %s device %s has no mode; startup mode=%q",
					state.ClaimUID, prepared.DeviceName, m.mode)
			}
			var mode string
			if err := json.Unmarshal(raw, &mode); err != nil {
				return fmt.Errorf("decode DPU checkpoint mode for claim %s device %s: %w",
					state.ClaimUID, prepared.DeviceName, err)
			}
			if mode != m.mode {
				return fmt.Errorf("DPU checkpoint mode mismatch: claim=%s, device=%s, checkpoint mode=%q, startup mode=%q",
					state.ClaimUID, prepared.DeviceName, mode, m.mode)
			}
		}
	}
	return nil
}

// Discovery returns all discovered DPU devices.
func (m *DPUDeviceMgr) Discovery(ctx context.Context) ([]base.Device, error) {
	discovered, err := m.discovery.Discover(ctx)
	if err != nil {
		return nil, fmt.Errorf("discover DPU devices: %w", err)
	}
	devices := make([]*DPUDevice, 0, len(discovered))
	for _, device := range discovered {
		DPUDevice, ok := device.(*DPUDevice)
		if !ok || DPUDevice == nil {
			return nil, fmt.Errorf("DPU discovery returned unsupported device %T", device)
		}
		devices = append(devices, DPUDevice)
	}
	if m.mode == dpu.ModeShared {
		devices = sharedSlots(devices)
		for i, device := range devices {
			discovered[i] = device
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.devices = devices
	m.allocated = make(map[string][]*DPUDevice)
	states := checkpoint.GlobalStore.List()
	for _, state := range states {
		for _, claimDevice := range state.Devices {
			device := m.findDevice(claimDevice.DeviceName)
			if device == nil {
				hwlog.RunLog.Errorf("prepared claim %s references missing DPU %s",
					state.ClaimUID, claimDevice.DeviceName)
				continue
			}
			m.addAllocated(state.ClaimUID, device)
		}
	}
	return discovered, nil
}

// NeedRefresh reports that published DPU resources must be refreshed
// periodically because DPU devices can appear or disappear at runtime.
func (m *DPUDeviceMgr) NeedRefresh() bool {
	return true
}

func (m *DPUDeviceMgr) rebuildCheckpointCDI(ctx context.Context, states []*checkpoint.ClaimState) error {
	var restoreErr error
	for _, state := range states {
		if len(state.Devices) == 0 {
			continue
		}
		if err := m.writeClaimCDI(state); err != nil {
			if errors.Is(err, errPreparedDPUNotPresent) {
				if cleanupErr := m.Unprepare(ctx, kubeletplugin.NamespacedObject{UID: types.UID(state.ClaimUID)}); cleanupErr != nil {
					hwlog.RunLog.Errorf("remove missing-device claim %s failed: %v", state.ClaimUID, cleanupErr)
					restoreErr = errors.Join(restoreErr, fmt.Errorf("remove missing-device claim %s: %w", state.ClaimUID, cleanupErr))
				} else {
					hwlog.RunLog.Warnf("removed prepared DPU claim %s and its CDI spec: %v", state.ClaimUID, err)
				}
				continue
			}
			hwlog.RunLog.Errorf("rebuild CDI for claim %s failed: %v", state.ClaimUID, err)
			restoreErr = errors.Join(restoreErr, fmt.Errorf("claim %s: %w", state.ClaimUID, err))
		}
	}
	return restoreErr
}

// writeClaimCDI validates every entry before replacing the complete claim file.
func (m *DPUDeviceMgr) writeClaimCDI(state *checkpoint.ClaimState) error {
	spec := specs.Spec{
		Version: specs.CurrentVersion,
		Kind:    deviceKind,
	}
	for _, prepared := range state.Devices {
		device := m.findDevice(prepared.DeviceName)
		if device == nil {
			return fmt.Errorf("%w: %s", errPreparedDPUNotPresent, prepared.DeviceName)
		}
		entry, err := device.GenerateCDIDevice(prepared.CDIDeviceIDs...)
		if err != nil {
			return err
		}
		spec.Devices = append(spec.Devices, entry)
	}
	return cdi.CDIManager.WriteSpec(claimSpecName(state.ClaimUID), spec)
}

// Prepare returns saved devices for an existing claim or prepares all DPU allocations for a new claim.
func (m *DPUDeviceMgr) Prepare(
	_ context.Context, claim *v1.ResourceClaim) ([]kubeletplugin.Device, error) {
	if claim == nil || claim.UID == "" {
		return nil, errors.New("claim and claim UID are required")
	}
	if claim.Status.Allocation == nil {
		return nil, errors.New("claim is not allocated")
	}
	allocations := allocationsForClaim(claim)

	m.mu.Lock()
	defer m.mu.Unlock()

	claimUID := string(claim.UID)
	previous, err := checkpoint.GlobalStore.Get(claimUID)
	if err != nil && !errors.Is(err, checkpoint.ErrNotFound) {
		return nil, fmt.Errorf("read prepared claim: %w", err)
	}
	if previous != nil {
		matched := make(map[string]bool, len(allocations))
		for _, allocation := range allocations {
			for _, saved := range previous.Devices {
				if saved.Request == allocation.Request && saved.DriverName == allocation.Driver &&
					saved.PoolName == allocation.Pool && saved.DeviceName == allocation.Device {
					matched[allocation.Device] = true
					break
				}
			}
		}
		if len(previous.Devices) != len(allocations) || len(matched) != len(allocations) {
			return nil, fmt.Errorf("checkpoint devices differ from allocations for claim %s", claimUID)
		}
		return preparedDevicesForClaim(previous), nil
	}
	if len(allocations) == 0 {
		return nil, nil
	}
	state, err := m.prepareClaimDevices(claimUID, allocations)
	if err != nil {
		return nil, err
	}
	if err := m.writeClaimCDI(state); err != nil {
		return nil, errors.Join(fmt.Errorf("write DPU claim CDI: %w", err), cdi.CDIManager.DeleteSpec(claimSpecName(claimUID)))
	}
	if err := checkpoint.GlobalStore.Put(state); err != nil {
		if !errors.Is(err, checkpoint.ErrPersistence) {
			return nil, errors.Join(fmt.Errorf("save prepared claim: %w", err), cdi.CDIManager.DeleteSpec(claimSpecName(claimUID)))
		}
		hwlog.RunLog.Errorf("persist prepared DPU claim %s failed; continue preparation with in-memory state: %v", claimUID, err)
	}
	m.markAllocated(claimUID, state)
	return preparedDevicesForClaim(state), nil
}

// prepareClaimDevices validates a new claim and builds its state without changing CDI, ownership or checkpoint.
func (m *DPUDeviceMgr) prepareClaimDevices(claimUID string,
	allocations []v1.DeviceRequestAllocationResult) (*checkpoint.ClaimState, error) {
	state := &checkpoint.ClaimState{ClaimUID: claimUID}
	mode, err := json.Marshal(m.mode)
	if err != nil {
		return nil, fmt.Errorf("encode DPU mode: %w", err)
	}
	seen := make(map[string]bool)
	for _, allocation := range allocations {
		device := m.findDevice(allocation.Device)
		if device == nil {
			return nil, fmt.Errorf("DPU device %s is unavailable", allocation.Device)
		}
		if allocation.Pool != device.PoolName {
			return nil, fmt.Errorf("DPU device %s pool mismatch: got %q, want %q",
				allocation.Device, allocation.Pool, device.PoolName)
		}
		if m.isAllocated(allocation.Device, claimUID) {
			return nil, fmt.Errorf("DPU device %s is unavailable", allocation.Device)
		}
		if allocation.Request == "" || seen[allocation.Device] {
			return nil, fmt.Errorf("invalid or duplicate DPU allocation for device %s", allocation.Device)
		}
		seen[allocation.Device] = true
		prepared := checkpoint.ClaimDevice{
			Request: allocation.Request, DriverName: allocation.Driver, PoolName: allocation.Pool,
			DeviceName:   allocation.Device,
			CDIDeviceIDs: []string{deviceKind + "=" + cdiName(claimUID, allocation.Request, allocation.Device)},
			DeviceData:   map[string]json.RawMessage{deviceDataMode: mode},
		}
		state.Devices = append(state.Devices, prepared)
	}
	return state, nil
}

// Unprepare releases all requests owned by one claim.
func (m *DPUDeviceMgr) Unprepare(
	_ context.Context, claim kubeletplugin.NamespacedObject) error {
	if claim.UID == "" {
		return errors.New("claim UID is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	claimUID := string(claim.UID)
	_, err := checkpoint.GlobalStore.Get(claimUID)
	if err != nil && !errors.Is(err, checkpoint.ErrNotFound) {
		return fmt.Errorf("read prepared claim: %w", err)
	}
	if err := cdi.CDIManager.DeleteSpec(claimSpecName(claimUID)); err != nil {
		return fmt.Errorf("delete DPU claim CDI: %w", err)
	}
	if errors.Is(err, checkpoint.ErrNotFound) {
		return nil
	}
	if err := checkpoint.GlobalStore.Delete(claimUID); err != nil {
		return fmt.Errorf("delete prepared claim: %w", err)
	}
	delete(m.allocated, claimUID)
	return nil
}

func (m *DPUDeviceMgr) findDevice(name string) *DPUDevice {
	for _, device := range m.devices {
		if device.DeviceName() == name {
			return device
		}
	}
	return nil
}

func (m *DPUDeviceMgr) markAllocated(claimUID string, state *checkpoint.ClaimState) {
	for _, claimDevice := range state.Devices {
		if device := m.findDevice(claimDevice.DeviceName); device != nil {
			m.addAllocated(claimUID, device)
		}
	}
}

func (m *DPUDeviceMgr) addAllocated(claimUID string, device *DPUDevice) {
	if !containsDevice(m.allocated[claimUID], device) {
		m.allocated[claimUID] = append(m.allocated[claimUID], device)
	}
}

func (m *DPUDeviceMgr) isAllocated(name, exceptClaim string) bool {
	for claimUID, devices := range m.allocated {
		if claimUID == exceptClaim {
			continue
		}
		for _, device := range devices {
			if device.DeviceName() == name {
				return true
			}
		}
	}
	return false
}

func containsDevice(devices []*DPUDevice, target *DPUDevice) bool {
	for _, current := range devices {
		if current == target {
			return true
		}
	}
	return false
}

func allocationsForClaim(claim *v1.ResourceClaim) []v1.DeviceRequestAllocationResult {
	if claim.Status.Allocation == nil {
		return nil
	}
	var result []v1.DeviceRequestAllocationResult
	for _, allocation := range claim.Status.Allocation.Devices.Results {
		if allocation.Driver == DriverName {
			result = append(result, allocation)
		}
	}
	return result
}

// preparedDevicesForClaim preserves the request and CDI IDs of every prepared allocation.
func preparedDevicesForClaim(state *checkpoint.ClaimState) []kubeletplugin.Device {
	devices := make([]kubeletplugin.Device, 0, len(state.Devices))
	for _, claimDevice := range state.Devices {
		devices = append(devices, kubeletplugin.Device{
			Requests: []string{claimDevice.Request}, PoolName: claimDevice.PoolName,
			DeviceName: claimDevice.DeviceName, CDIDeviceIDs: append([]string(nil), claimDevice.CDIDeviceIDs...),
		})
	}
	return devices
}
