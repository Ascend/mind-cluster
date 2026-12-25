/*
 * Copyright 2026 Huawei Technologies Co., Ltd.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package driver

import (
	"context"
	"fmt"
	"strings"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/dynamic-resource-allocation/resourceslice"
	"k8s.io/utils/ptr"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	ver "ascend-common/common-utils/version"
	"ascend-common/devmanager"
	"ascend-common/faultdetection/common"
	"ascend-dynamic-resource-allocation/internal/device"
	draFlags "ascend-dynamic-resource-allocation/internal/flags"
	"ascend-dynamic-resource-allocation/internal/kubeclient"
	"ascend-dynamic-resource-allocation/internal/plugin"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// DraGenerationInterface provides device discovery, ResourceSlice attributes and mount IDs.
type DraGenerationInterface interface {
	// SetDmgr hands the device manager to the generation. Called once by the
	// factory; the generation owns dmgr from then on.
	SetDmgr(devmanager.DeviceInterface)
	// ListNpuDevices returns the generation-specific devices discovered on the node.
	ListNpuDevices() ([]device.NpuDevice, error)
	// DeviceAttributes returns the device attributes to publish in ResourceSlice.
	DeviceAttributes(dev device.NpuDevice) map[resourceapi.QualifiedName]resourceapi.DeviceAttribute
	// DeviceCapacity returns consumable capacity for devices which support dynamic slicing.
	DeviceCapacity(dev device.NpuDevice) map[resourceapi.QualifiedName]resourceapi.DeviceCapacity
	GetDevType() string
	GetProductTypes() []string
	// PhyIDToMountID converts the physical device ID (parsed from the device
	// name suffix) to the ID used by the actual /dev device node that CDI
	// must expose to the container. Each generation decides whether a
	// conversion is needed (e.g. A5 and Ascend960 mount by logicID while others mount by
	// phyID) so the common base never branches on chip type.
	PhyIDToMountID(phyID int32) (int32, error)
}

// DraDriverInterface provides the driver lifecycle and version reporting.
type DraDriverInterface interface {
	Start(ctx context.Context) error
	Stop()
	ReportVersion()
}

// AscendDraDriver coordinates device discovery, plugin registration and resource publication.
type AscendDraDriver struct {
	generation      DraGenerationInterface
	ascendDraPlugin *plugin.AscendDraPlugin
	draConfig       *draFlags.DRAConfig
	kubeClient      *kubeclient.ClientK8s
	groupDevice     map[string][]*device.NpuDevice
	allInfo         device.NpuAllInfo
	// publisher is the shared DRA publish transport: the startup publish
	// and the fault module both send through it
	publisher *resourcePublisher
	// fault is the fault feature module when a device manager is wired;
	// nil means publishing stays one-shot with the default Healthy
	// attributes
	fault *faultModule
}

// NewAscendDraDriver creates the driver. A nil device manager disables fault detection.
func NewAscendDraDriver(
	draConfig *draFlags.DRAConfig,
	generation DraGenerationInterface,
	ascendDraPlugin *plugin.AscendDraPlugin,
	kubeClient *kubeclient.ClientK8s,
	dmgr devmanager.DeviceInterface,
) *AscendDraDriver {
	d := &AscendDraDriver{
		draConfig:       draConfig,
		generation:      generation,
		ascendDraPlugin: ascendDraPlugin,
		kubeClient:      kubeClient,
		publisher:       newResourcePublisher(ascendDraPlugin.PublishResources, kubeClient),
	}
	if dmgr != nil {
		d.fault = newFaultModule(dmgr, d.publisher, generation,
			draConfig.DraOption.NodeName,
			draConfig.DraOption.PresetVirtualDevice)
		d.fault.preparedDeviceNames = ascendDraPlugin.PreparedDeviceNames
	}
	return d
}

func (d *AscendDraDriver) startService(ctx context.Context) error {
	hwlog.RunLog.Info("registering kubelet plugin service")
	return d.ascendDraPlugin.RegisterService(ctx, d.draConfig)
}

func (d *AscendDraDriver) publishResources(ctx context.Context) error {
	hwlog.RunLog.Info("publishing ResourceSlice")
	resources := d.buildDriverResources()
	if err := d.publisher.PublishSlice(ctx, resources); err != nil {
		return err
	}
	hwlog.RunLog.Infof("ResourceSlice publication requested, pool=%s, deviceCount=%d",
		d.draConfig.DraOption.NodeName, len(d.allInfo.AllDevs))
	return nil
}

// buildDriverResources builds the startup ResourceSlice with both health dimensions set to Healthy.
func (d *AscendDraDriver) buildDriverResources() resourceslice.DriverResources {
	devices := make([]resourceapi.Device, 0, len(d.allInfo.AllDevs))
	for _, dev := range d.allInfo.AllDevs {
		var capacity map[resourceapi.QualifiedName]resourceapi.DeviceCapacity
		if !d.draConfig.DraOption.PresetVirtualDevice {
			capacity = d.generation.DeviceCapacity(*dev)
		}
		published := resourceapi.Device{
			Name:       strings.ToLower(dev.DeviceName),
			Attributes: d.generation.DeviceAttributes(*dev),
			Capacity:   capacity,
		}
		published.Attributes[resourceapi.QualifiedName(consts.AttrChipHealth)] =
			resourceapi.DeviceAttribute{StringValue: ptr.To(common.HealthHealthy)}
		published.Attributes[resourceapi.QualifiedName(consts.AttrNetworkHealth)] =
			resourceapi.DeviceAttribute{StringValue: ptr.To(common.HealthHealthy)}
		if len(capacity) > 0 {
			published.AllowMultipleAllocations = ptr.To(true)
			if published.Attributes == nil {
				published.Attributes = make(map[resourceapi.QualifiedName]resourceapi.DeviceAttribute)
			}
			published.Attributes["deviceKind"] = resourceapi.DeviceAttribute{
				StringValue: ptr.To(consts.DynamicVNPUDeviceKind),
			}
		}
		devices = append(devices, published)
	}
	return resourceslice.DriverResources{
		Pools: map[string]resourceslice.Pool{
			d.draConfig.DraOption.NodeName: {
				Slices: []resourceslice.Slice{
					{Devices: devices},
				},
			},
		},
	}
}

// Start discovers devices, registers the kubelet plugin and publishes the initial
// ResourceSlice before starting fault detection.
func (d *AscendDraDriver) Start(ctx context.Context) error {
	hwlog.RunLog.Info("starting ascend dra driver")
	// The plugin constructor loaded durable ownership before startup.
	if err := d.ascendDraPlugin.ValidateMode(d.draConfig.DraOption.PresetVirtualDevice); err != nil {
		return fmt.Errorf("validate vNPU mode: %w", err)
	}

	if err := d.pullNPUInfo(); err != nil {
		return err
	}
	currentDevices := make(map[string]struct{}, len(d.allInfo.AllDevs))
	for _, dev := range d.allInfo.AllDevs {
		currentDevices[strings.ToLower(dev.DeviceName)] = struct{}{}
	}
	if err := d.ascendDraPlugin.ReconcileStartup(currentDevices); err != nil {
		return fmt.Errorf("reconcile DRA checkpoint at startup: %w", err)
	}
	// Start serving only after checkpoint and hardware reconciliation.
	if err := d.startService(ctx); err != nil {
		return err
	}
	// Publish the reconciled resourceslice.
	if err := d.publishResources(ctx); err != nil {
		return err
	}
	// Start consuming fault frames after the initial ResourceSlice is published.
	if d.fault != nil {
		d.fault.Start(ctx, d.allInfo.AllDevs)
	}
	hwlog.RunLog.Info("ascend dra driver started")
	return nil
}

// Stop tears down the driver by stopping the underlying kubelet plugin.
func (d *AscendDraDriver) Stop() {
	hwlog.RunLog.Info("stopping ascend dra driver")
	d.ascendDraPlugin.Stop()
}

// ReportVersion reports the component version to the node annotation through
// the kubeclient package. Failures are logged and never fail the driver.
func (d *AscendDraDriver) ReportVersion() {
	if d.kubeClient == nil {
		hwlog.RunLog.Error("kube client is nil, skip version reporting")
		return
	}
	if err := d.kubeClient.ReportVersion(ver.Get(), "ascend-dra"); err != nil {
		hwlog.RunLog.Error(err)
	}
}

// pullNPUInfo discovers devices and builds the driver inventory.
func (d *AscendDraDriver) pullNPUInfo() error {
	hwlog.RunLog.Info("pulling NPU info from generation")
	devs, err := d.generation.ListNpuDevices()
	if err != nil {
		return err
	}
	allDevices := make([]*device.NpuDevice, 0, len(devs))
	allDeviceTypes := make([]string, 0, len(devs))
	for i := range devs {
		allDevices = append(allDevices, &devs[i])
		allDeviceTypes = append(allDeviceTypes, devs[i].DevType)
	}
	allDeviceTypes = removeDuplicate(&allDeviceTypes)
	d.groupDevice = device.ClassifyDevices(allDevices, allDeviceTypes)
	d.allInfo = device.NpuAllInfo{AllDevs: allDevices, AllDevTypes: allDeviceTypes}
	hwlog.RunLog.Infof("NPU info pulled, deviceCount=%d, devTypes=%v",
		len(d.allInfo.AllDevs), d.allInfo.AllDevTypes)
	if len(d.groupDevice) == 0 {
		return fmt.Errorf("no devices type found")
	}
	if len(d.allInfo.AllDevs) == 0 {
		return fmt.Errorf("no devices found")
	}
	return nil
}

func removeDuplicate(allDeviceTypes *[]string) []string {
	deviceTypesMap := make(map[string]string, len(*allDeviceTypes))
	var rmDupDeviceTypes []string
	for _, deviType := range *allDeviceTypes {
		deviceTypesMap[deviType] = deviType
	}
	for _, deviType := range deviceTypesMap {
		rmDupDeviceTypes = append(rmDupDeviceTypes, deviType)
	}
	return rmDupDeviceTypes
}

// AscendDraManager is the top-level driver manager. It owns a DraDriverInterface
// and wires a concrete generation to it at construction time.
type AscendDraManager struct {
	draDriver DraDriverInterface
}

// NewAscendDraManager creates a manager and auto-selects the driver generation.
func NewAscendDraManager(
	cancel context.CancelCauseFunc,
	dmgr devmanager.DeviceInterface,
	draConfig *draFlags.DRAConfig) (*AscendDraManager, error) {
	var adm AscendDraManager
	if err := adm.autoSetDraDriver(cancel, dmgr, draConfig); err != nil {
		return nil, fmt.Errorf("auto set dra driver failed, err: %v", err)
	}
	return &adm, nil
}

// autoSetDraDriver selects and initializes the device generation and driver.
func (adm *AscendDraManager) autoSetDraDriver(
	cancel context.CancelCauseFunc,
	dmgr devmanager.DeviceInterface,
	draConfig *draFlags.DRAConfig) error {
	devType := dmgr.GetDevType()
	var generation DraGenerationInterface
	switch devType {
	case api.Ascend910A, api.Ascend910B, api.Ascend910A3:
		gen910 := device.NewAscend910Generation()
		gen910.PresetVirtualDevice = draConfig.DraOption.PresetVirtualDevice
		generation = gen910
	case api.Ascend910A5:
		generation = device.NewAscend950Generation()
	case api.Ascend960:
		generation = device.NewAscend960Generation()
	default:
		hwlog.RunLog.Errorf("found an unsupported draGen type: %v", devType)
		return fmt.Errorf("an unsupported draGen type: %v", devType)
	}
	if !draConfig.DraOption.PresetVirtualDevice &&
		devType != api.Ascend910B && devType != api.Ascend910A3 {
		return fmt.Errorf("dynamic hard slicing is unsupported on %s", devType)
	}
	hwlog.RunLog.Infof("dra generation selected, devType=%s", devType)
	generation.SetDmgr(dmgr)

	specMgr := plugin.NewCDISpecManager(
		generation.GetDevType(),
		generation.GetProductTypes(),
		draConfig.DraOption.CdiRoot,
		generation.PhyIDToMountID,
	)

	ascendDraPlugin, err := plugin.NewAscendDraPlugin(draConfig, cancel, specMgr)
	if err != nil {
		return fmt.Errorf("new dra plugin err:%v", err)
	}
	ascendDraPlugin.SetDynamicVNPUManager(device.NewDynamicVNPUManager(dmgr))

	// The node-level k8s client is built here once and owned by the driver.
	// A kubeconfig problem is logged and never blocks startup.
	kubeClient, err := kubeclient.NewClientK8s(draConfig.KubeClientConfig, draConfig.DraOption.NodeName)
	if err != nil {
		hwlog.RunLog.Errorf("create k8s client for node operations failed: %v", err)
	}
	// The fault feature is wired by handing the device manager to the
	// fault module, which owns the whole fault-detection library start
	// (domain, code path, degraded start) inside; nil dmgr keeps the
	// publishing one-shot with default Healthy attributes.
	adm.draDriver = NewAscendDraDriver(draConfig, generation, ascendDraPlugin,
		kubeClient, dmgr)
	return nil
}

// Start starts the underlying driver.
func (adm *AscendDraManager) Start(ctx context.Context) error {
	return adm.draDriver.Start(ctx)
}

// Stop stops the underlying driver.
func (adm *AscendDraManager) Stop() {
	adm.draDriver.Stop()
}

// ReportVersion reports the component version through the underlying driver.
func (adm *AscendDraManager) ReportVersion() {
	adm.draDriver.ReportVersion()
}
