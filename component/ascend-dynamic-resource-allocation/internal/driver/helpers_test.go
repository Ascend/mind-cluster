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

package driver

import (
	"context"
	"errors"
	"reflect"

	"github.com/agiledragon/gomonkey/v2"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"
	"k8s.io/dynamic-resource-allocation/resourceslice"
	"k8s.io/utils/ptr"

	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	"ascend-dynamic-resource-allocation/internal/device"
	draFlags "ascend-dynamic-resource-allocation/internal/flags"
	"ascend-dynamic-resource-allocation/internal/plugin"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// initLog initialises hwlog so driver code that logs does not panic on a nil
// logger during tests.
func initLog() {
	hwLogConfig := hwlog.LogConfig{OnlyToStdout: true}
	if err := hwlog.InitRunLogger(&hwLogConfig, context.Background()); err != nil {
		panic(err)
	}
}

func init() { initLog() }

// errSentinel is a stable sentinel error reused by gomonkey stubs.
var errSentinel = errors.New("test sentinel error")

// fakeGeneration is a DraGenerationInterface stub whose behaviour is fully
// controlled by the test case fields. It lets the driver exercise every
// branch of pullNPUInfo, buildPublishedDevices and Start without touching
// hardware or the device package internals.
type fakeGeneration struct {
	devices      []device.NpuDevice
	listErr      error
	devType      string
	productTypes []string
	capacity     map[resourceapi.QualifiedName]resourceapi.DeviceCapacity
	// onAttributes, when set, runs every time the driver reads a device's
	// attributes, i.e. while the ResourceSlice snapshot is being built. Tests
	// use it to timestamp the build step of the Start sequence.
	onAttributes func()
}

func (f *fakeGeneration) SetDmgr(devmanager.DeviceInterface) {}

func (f *fakeGeneration) ListNpuDevices() ([]device.NpuDevice, error) {
	return f.devices, f.listErr
}

func (f *fakeGeneration) DeviceAttributes(dev device.NpuDevice) map[resourceapi.QualifiedName]resourceapi.DeviceAttribute {
	if f.onAttributes != nil {
		f.onAttributes()
	}
	return map[resourceapi.QualifiedName]resourceapi.DeviceAttribute{
		"type":     {StringValue: ptr.To(consts.NPUNamePrefix)},
		"physicId": {IntValue: ptr.To(int64(dev.PhyID))},
	}
}

func (f *fakeGeneration) DeviceCapacity(device.NpuDevice) map[resourceapi.QualifiedName]resourceapi.DeviceCapacity {
	return f.capacity
}

func (f *fakeGeneration) GetDevType() string        { return f.devType }
func (f *fakeGeneration) GetProductTypes() []string { return f.productTypes }

// PhyIDToMountID is a passthrough stub: tests cover non-A5 flows where the
// mount ID equals the phyID.
func (f *fakeGeneration) PhyIDToMountID(phyID int32) (int32, error) {
	return phyID, nil
}

// newDriverWithFake builds an AscendDraDriver wired to a fakeGeneration and a
// minimal, non-nil plugin so promoted methods can dispatch. The returned
// plugin pointer is patched by the caller as needed.
func newDriverWithFake(gen *fakeGeneration) (*AscendDraDriver, *plugin.AscendDraPlugin) {
	cfg := &draFlags.DRAConfig{
		DraOption: &draFlags.DRAOption{NodeName: "test-node"},
	}
	adp := &plugin.AscendDraPlugin{
		ResourcePublisher: &plugin.ResourcePublisher{Helper: &kubeletplugin.Helper{}},
	}
	return NewAscendDraDriver(cfg, gen, adp, nil, nil), adp
}

// pluginMethodPatches holds the boundary-method patches the driver tests
// reuse. Each field may be nil when the test does not need to stub that method.
type pluginMethodPatches struct {
	mode             *gomonkey.Patches
	registerService  *gomonkey.Patches
	publishResources *gomonkey.Patches
	reconcileStartup *gomonkey.Patches
	stop             *gomonkey.Patches
}

func (p *pluginMethodPatches) Reset() {
	if p.mode != nil {
		p.mode.Reset()
	}
	if p.registerService != nil {
		p.registerService.Reset()
	}
	if p.publishResources != nil {
		p.publishResources.Reset()
	}
	if p.reconcileStartup != nil {
		p.reconcileStartup.Reset()
	}
	if p.stop != nil {
		p.stop.Reset()
	}
}

// startObservation records the observable Start steps so a test can prove both
// the order they happened in and that the ResourceSlice snapshot already existed
// when the plugin started serving.
type startObservation struct {
	events              []string
	snapshotBuilt       bool
	registerSawSnapshot bool
	published           resourceslice.DriverResources
}

func (o *startObservation) record(event string) { o.events = append(o.events, event) }

func patchPluginMethods(p *pluginMethodPatches, modeErr, registerErr, publishErr error,
	stopCalled *bool, obs *startObservation) {
	p.mode = gomonkey.ApplyMethod(reflect.TypeOf(&plugin.AscendDraPlugin{}), "ValidateMode",
		func(_ *plugin.AscendDraPlugin, _ bool) error { return modeErr })
	p.registerService = gomonkey.ApplyMethod(
		reflect.TypeOf(&plugin.AscendDraPlugin{}), "RegisterService",
		func(_ *plugin.AscendDraPlugin, _ context.Context, _ *draFlags.DRAConfig) error {
			if obs != nil {
				obs.record("register")
				// Registration exposes the driver to kubelet, so the snapshot
				// must already be built at this point.
				obs.registerSawSnapshot = obs.snapshotBuilt
			}
			return registerErr
		})
	p.publishResources = gomonkey.ApplyMethod(
		reflect.TypeOf(&plugin.ResourcePublisher{}), "PublishResources",
		func(_ *plugin.ResourcePublisher, _ context.Context, resources resourceslice.DriverResources) error {
			if obs != nil {
				obs.record("publish")
				obs.published = resources
			}
			return publishErr
		})
	p.reconcileStartup = gomonkey.ApplyMethod(
		reflect.TypeOf(&plugin.AscendDraPlugin{}), "ReconcileStartup",
		func(_ *plugin.AscendDraPlugin, _ map[string]struct{}) error { return nil })
	p.stop = gomonkey.ApplyMethod(
		reflect.TypeOf(&kubeletplugin.Helper{}), "Stop",
		func(_ *kubeletplugin.Helper) {
			if stopCalled != nil {
				*stopCalled = true
			}
		})
}
