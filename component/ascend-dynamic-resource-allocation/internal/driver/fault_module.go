/*
 * Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at

 * http://www.apache.org/licenses/LICENSE-2.0

 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package driver

import (
	"context"
	"maps"
	"strconv"
	"strings"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/dynamic-resource-allocation/resourceslice"
	"k8s.io/utils/ptr"

	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	faultaccess "ascend-common/faultdetection/access"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
	"ascend-dynamic-resource-allocation/internal/device"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// faultCodePath is the fault code file the DRA image ships (the DP layout:
// /usr/local/faultCode.json, staged by build.sh). The fault module owns the
// library start details — domain, code path and the degraded start — so the
// manager wiring passes only the device manager.
const faultCodePath = "/usr/local/faultCode.json"

// FaultStartFunc obtains the frame client for the driver lifetime.
type FaultStartFunc func(ctx context.Context) common.FaultDetectionClient

// faultModule publishes fault-frame health in ResourceSlice and fault details in node annotations.
type faultModule struct {
	// dmgr is the device manager the fault-detection library runs over
	dmgr       devmanager.DeviceInterface
	startFault FaultStartFunc
	// publisherTransport is the shared DRA publish transport (slice sink
	// plus node annotation sink)
	publisherTransport *resourcePublisher
	// generation provides the per-device attributes and capacities of the
	// published devices
	generation DraGenerationInterface
	// nodeName is the pool name of the republished ResourceSlice
	nodeName string
	// presetVirtualDevice toggles dynamic-capacity publishing off
	presetVirtualDevice bool
	// devices is the discovered device list, handed over by the driver
	// when Start runs (discovery completes before Start)
	devices             []*device.NpuDevice
	preparedDeviceNames func(pool string) map[string]struct{}
}

func newFaultModule(
	dmgr devmanager.DeviceInterface,
	publisherTransport *resourcePublisher,
	generation DraGenerationInterface,
	nodeName string,
	presetVirtualDevice bool,
) *faultModule {
	return &faultModule{
		dmgr:                dmgr,
		startFault:          defaultFaultStart(dmgr),
		publisherTransport:  publisherTransport,
		generation:          generation,
		nodeName:            nodeName,
		presetVirtualDevice: presetVirtualDevice,
	}
}

// defaultFaultStart obtains the NPU client, returning nil on startup failure.
func defaultFaultStart(dmgr devmanager.DeviceInterface) FaultStartFunc {
	return func(ctx context.Context) common.FaultDetectionClient {
		if dmgr == nil {
			hwlog.RunLog.Errorf("fault detection unavailable: device manager is not set")
			return nil
		}
		runtime, err := faultaccess.NewRuntime(ctx,
			faultaccess.WithNpuDeviceManager(dmgr),
			faultaccess.WithFaultCodePath(faultaccess.DomainNpu, faultCodePath))
		if err != nil {
			hwlog.RunLog.Errorf("fault detection runtime unavailable: %v", err)
			return nil
		}
		client, err := runtime.Client(ctx, faultaccess.DomainNpu)
		if err != nil {
			hwlog.RunLog.Errorf("get fault detection client failed: %v", err)
			return nil
		}
		return client
	}
}

// Start launches the fault-frame consumer and publisher.
func (m *faultModule) Start(ctx context.Context, devices []*device.NpuDevice) {
	m.devices = devices
	client := m.startFault(ctx)
	if client == nil {
		if ctx.Err() == nil {
			hwlog.RunLog.Warn("fault detection client unavailable, keep one-shot publishing")
		}
		return
	}
	access := NewFaultAccess(client)
	source := &npuFaultPublishSource{
		dequeue:             access.Dequeue,
		devices:             devices,
		poolName:            m.nodeName,
		preparedDeviceNames: m.preparedDeviceNames,
	}
	publisher := NewFaultPublisher(source, m.publish, FaultRepublishPeriod)
	go access.Consume(ctx)
	go publisher.Run(ctx)
}

// npuFaultPublishSource reevaluates its last returned view before reading the next queued view.
// Only the publisher goroutine calls it.
type npuFaultPublishSource struct {
	dequeue             func() *FaultView
	devices             []*device.NpuDevice
	poolName            string
	preparedDeviceNames func(string) map[string]struct{}

	lastReturnedView *FaultView
}

// NextView returns an update when occupancy changes chip health in the last view.
// Otherwise it takes the oldest queued view, or returns nil when the queue is empty.
func (s *npuFaultPublishSource) NextView() *FaultView {
	var prepared map[string]struct{}
	checkedLast := hasPreSeparateChip(s.lastReturnedView)
	if checkedLast {
		prepared = s.preparedNames()
		view := s.evaluatePreparedHealth(s.lastReturnedView, prepared)
		if view != s.lastReturnedView {
			hwlog.RunLog.Infof("npu/fault-publish-source: republishing frame after occupancy change, epoch=%d version=%d",
				view.Epoch, view.Version)
			s.lastReturnedView = view
			return view
		}
	}

	queued := s.dequeue()
	if queued == nil {
		return nil
	}
	if hasPreSeparateChip(queued) {
		if !checkedLast {
			prepared = s.preparedNames()
		}
		queued = s.evaluatePreparedHealth(queued, prepared)
	}
	s.lastReturnedView = queued
	return queued
}

func hasPreSeparateChip(view *FaultView) bool {
	if view == nil {
		return false
	}
	for _, report := range view.Reports {
		if report.RescheduleLevels[consts.HealthDimensionChip] == npu.LevelPreSeparateNPU {
			return true
		}
	}
	return false
}

func (s *npuFaultPublishSource) preparedNames() map[string]struct{} {
	if s.preparedDeviceNames == nil {
		return nil
	}
	return s.preparedDeviceNames(s.poolName)
}

// evaluatePreparedHealth reports a chip at PreSeparateNPU as healthy while it is
// occupied by a prepared claim, and unhealthy otherwise. It copies the view only
// when chip health changes.
func (s *npuFaultPublishSource) evaluatePreparedHealth(view *FaultView, prepared map[string]struct{}) *FaultView {
	effective := view
	var exempted []string
	for _, dev := range s.devices {
		id := strconv.FormatInt(int64(dev.LogicID), 10)
		report := view.Reports[id]
		if report.RescheduleLevels[consts.HealthDimensionChip] != npu.LevelPreSeparateNPU {
			continue
		}
		name := strings.ToLower(dev.DeviceName)
		_, occupied := prepared[name]
		chipHealth := common.HealthUnhealthy
		if occupied {
			chipHealth = common.HealthHealthy
			if !s.wasPreSeparateHealthy(id) {
				exempted = append(exempted, name)
			}
		}
		if view.Health(id, consts.HealthDimensionChip) == chipHealth {
			continue
		}
		if effective == view {
			copy := *view
			copy.Reports = maps.Clone(view.Reports)
			copy.unhealthy = make(map[string]struct{}, len(view.unhealthy))
			maps.Copy(copy.unhealthy, view.unhealthy)
			effective = &copy
		}
		health := make(map[string]string, len(report.Health)+1)
		maps.Copy(health, report.Health)
		health[consts.HealthDimensionChip] = chipHealth
		report.Health = health
		effective.Reports[id] = report
		if occupied {
			delete(effective.unhealthy, id)
		} else {
			effective.unhealthy[id] = struct{}{}
		}
	}
	if len(exempted) > 0 {
		hwlog.RunLog.Infof("npu/fault-publish-source: occupied pre-separate devices report healthy, epoch=%d version=%d devices=%v",
			view.Epoch, view.Version, exempted)
	}
	return effective
}

func (s *npuFaultPublishSource) wasPreSeparateHealthy(id string) bool {
	if s.lastReturnedView == nil {
		return false
	}
	report := s.lastReturnedView.Reports[id]
	return report.RescheduleLevels[consts.HealthDimensionChip] == npu.LevelPreSeparateNPU &&
		report.Health[consts.HealthDimensionChip] == common.HealthHealthy
}

// publish updates the ResourceSlice before writing the node fault annotations.
// A failed ResourceSlice update skips the annotation writes.
func (m *faultModule) publish(ctx context.Context, view *FaultView) error {
	hwlog.RunLog.Infof("publishing ResourceSlice for fault epoch=%d version=%d",
		view.Epoch, view.Version)
	if err := m.publisherTransport.PublishSlice(ctx,
		m.buildAnnotatedResources(view)); err != nil {
		return err
	}
	unhealthyNames, detailEntries := m.buildFaultAnnotations(view)
	m.publisherTransport.PublishNodeFaults(unhealthyNames,
		buildFaultDetailJSON(detailEntries))
	return nil
}

// buildAnnotatedResources looks up health by logic ID and publishes device names
// and attributes from the discovered inventory. Unhealthy devices remain in the slice.
func (m *faultModule) buildAnnotatedResources(
	view *FaultView) resourceslice.DriverResources {
	devices := make([]resourceapi.Device, 0, len(m.devices))
	for _, dev := range m.devices {
		logicID := strconv.FormatInt(int64(dev.LogicID), 10)
		published := resourceapi.Device{
			Name:       strings.ToLower(dev.DeviceName),
			Attributes: m.generation.DeviceAttributes(*dev),
		}
		published.Attributes[resourceapi.QualifiedName(consts.AttrChipHealth)] =
			resourceapi.DeviceAttribute{StringValue: ptr.To(view.Health(logicID, consts.HealthDimensionChip))}
		published.Attributes[resourceapi.QualifiedName(consts.AttrNetworkHealth)] =
			resourceapi.DeviceAttribute{StringValue: ptr.To(view.Health(logicID, consts.HealthDimensionNetwork))}
		if !m.presetVirtualDevice {
			published.Capacity = m.generation.DeviceCapacity(*dev)
		}
		if len(published.Capacity) > 0 {
			published.AllowMultipleAllocations = ptr.To(true)
			published.Attributes["deviceKind"] = resourceapi.DeviceAttribute{
				StringValue: ptr.To(consts.DynamicVNPUDeviceKind),
			}
		}
		devices = append(devices, published)
	}
	return resourceslice.DriverResources{
		Pools: map[string]resourceslice.Pool{
			m.nodeName: {
				Slices: []resourceslice.Slice{
					{Devices: devices},
				},
			},
		},
	}
}

// buildFaultAnnotations publishes chip-unhealthy device names and fault groups
// from the same view used to build the ResourceSlice.
func (m *faultModule) buildFaultAnnotations(view *FaultView) ([]string, []DeviceFault) {
	unhealthyNames := make([]string, 0, len(view.Reports))
	var entries []DeviceFault
	for _, dev := range m.devices {
		logicID := strconv.FormatInt(int64(dev.LogicID), 10)
		name := strings.ToLower(dev.DeviceName)
		if view.Unhealthy(logicID) {
			unhealthyNames = append(unhealthyNames, name)
		}
		if report := view.Report(logicID); report != nil && len(report.Faults) > 0 {
			entries = appendDeviceFaults(entries, name, report)
		}
	}
	return unhealthyNames, entries
}

// appendDeviceFaults groups parameter-plane and chip-side faults by device.
// Each group uses the effective level already computed for its health dimension.
func appendDeviceFaults(entries []DeviceFault, name string, report *common.DeviceFaultReport) []DeviceFault {
	groups := [...]struct {
		faultType string
		dimension string
	}{
		{consts.FaultTypeNetwork, consts.HealthDimensionNetwork},
		{consts.FaultTypeCard, consts.HealthDimensionChip},
	}
	for _, group := range groups {
		var codes []string
		details := make(map[string]FaultTimeAndLevel)
		for _, fault := range report.Faults {
			if faultDetailType(fault) != group.faultType {
				continue
			}
			code := strings.ToUpper(fault.Code)
			if _, exists := details[code]; exists {
				continue
			}
			codes = append(codes, code)
			details[code] = FaultTimeAndLevel{FaultTime: fault.Time, FaultLevel: fault.RescheduleLevel}
		}
		if len(codes) != 0 {
			entries = append(entries, DeviceFault{
				FaultType:            group.faultType,
				DeviceName:           name,
				FaultLevel:           report.RescheduleLevels[group.dimension],
				FaultCode:            strings.Join(codes, ","),
				FaultTimeAndLevelMap: details,
			})
		}
	}
	return entries
}

func faultDetailType(fault common.FaultItem) string {
	if fault.Extensions[npu.FaultExtensionPlane] == npu.PlaneParameter {
		return consts.FaultTypeNetwork
	}
	return consts.FaultTypeCard
}
