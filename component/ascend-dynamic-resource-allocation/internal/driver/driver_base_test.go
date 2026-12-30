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

	"os"
	"path/filepath"
	"strconv"

	"sync/atomic"
	"testing"

	"time"

	"github.com/agiledragon/gomonkey/v2"
	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"

	"ascend-dynamic-resource-allocation/internal/device/base"
	"ascend-dynamic-resource-allocation/internal/device/dpu"
	draFlags "ascend-dynamic-resource-allocation/internal/flags"
	"ascend-dynamic-resource-allocation/internal/kubeclient"
)

const testDriverName = "dpu.example.com"

type testDeviceManager struct {
	devices         []base.Device
	discoveryErr    error
	discoveryCalls  atomic.Int32
	needFresh       bool
	preparedDevices []kubeletplugin.Device
	prepareErr      error
	unprepareErr    error
	prepareClaims   []types.UID
	unprepareCalls  int
}

func (m *testDeviceManager) Discovery(context.Context) ([]base.Device, error) {
	m.discoveryCalls.Add(1)
	return m.devices, m.discoveryErr
}

func (m *testDeviceManager) Prepare(
	_ context.Context, claim *resourceapi.ResourceClaim) ([]kubeletplugin.Device, error) {
	m.prepareClaims = append(m.prepareClaims, claim.UID)
	return m.preparedDevices, m.prepareErr
}

func (m *testDeviceManager) Unprepare(context.Context, kubeletplugin.NamespacedObject) error {
	m.unprepareCalls++
	return m.unprepareErr
}

func (m *testDeviceManager) NeedRefresh() bool {
	return m.needFresh
}

func validTestPluginConfig(t *testing.T) *draFlags.PluginConfig {
	t.Helper()
	root := t.TempDir()
	return &draFlags.PluginConfig{
		DriverName:                    testDriverName,
		NodeName:                      "node-a",
		KubeletRegistrarDirectoryPath: filepath.Join(root, "registrar"),
		KubeletPluginsDirectoryPath:   filepath.Join(root, "plugins"),
		ResourcePublishAttempts:       draFlags.DefaultResourcePublishAttempts,
		ResourcePublishJitterSeconds:  draFlags.DefaultResourcePublishJitterSeconds,
	}
}

func TestNewDriverBaseValidation(t *testing.T) {
	manager := &testDeviceManager{}

	if driver, err := NewDriverBase(nil, nil, manager); err == nil || driver != nil {
		t.Fatalf("nil config must fail, got driver=%v err=%v", driver, err)
	}
	if driver, err := NewDriverBase(
		&draFlags.PluginConfig{}, nil, manager,
	); err == nil || driver != nil {
		t.Fatalf("invalid config must fail, got driver=%v err=%v", driver, err)
	}

	config := validTestPluginConfig(t)
	config.ResourcePublishJitterSeconds = 7
	if driver, err := NewDriverBase(
		config, nil, nil,
	); err == nil || driver != nil {
		t.Fatalf("nil manager must fail, got driver=%v err=%v", driver, err)
	}

	brokenConfig := validTestPluginConfig(t)
	blockingFile := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blockingFile, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	brokenConfig.KubeletRegistrarDirectoryPath = blockingFile
	if driver, err := NewDriverBase(
		brokenConfig, nil, manager,
	); err == nil || driver != nil {
		t.Fatalf("directory preparation error must propagate, got driver=%v err=%v", driver, err)
	}

	client := fake.NewClientset()
	patches := gomonkey.ApplyFuncReturn(kubeclient.NewCoreClient, client, nil)
	defer patches.Reset()
	driver, err := NewDriverBase(config, nil, manager)
	if err != nil {
		t.Fatal(err)
	}
	if driver.config != config || driver.manager != manager || driver.kubeClient != client || driver.publishAttempts != config.ResourcePublishAttempts || driver.publishJitter != time.Duration(config.ResourcePublishJitterSeconds)*time.Second {
		t.Fatalf("constructor did not preserve dependencies: %+v", driver)
	}
	patches.Reset()
	clientErr := errors.New("cannot create Kubernetes client")
	patches.ApplyFuncReturn(kubeclient.NewCoreClient, nil, clientErr)
	if driver, err := NewDriverBase(config, nil, manager); driver != nil || !errors.Is(err, clientErr) {
		t.Fatalf("client creation error must propagate, got driver=%v err=%v", driver, err)
	}
}

func TestDriverBasePrepareAndUnprepareClaims(t *testing.T) {
	manager := &testDeviceManager{
		preparedDevices: []kubeletplugin.Device{
			{Requests: []string{"nic"}, PoolName: "node-a", DeviceName: "dpu-0", CDIDeviceIDs: []string{"vendor.example/device=0"}},
			{Requests: []string{"second"}, PoolName: "node-a", DeviceName: "dpu-1", CDIDeviceIDs: []string{"vendor.example/device=1"}},
		},
	}
	driver := &DriverBase{config: &draFlags.PluginConfig{DriverName: testDriverName}, manager: manager}
	claim := testAllocatedClaim("claim-a", testDriverName, "nic", 2)
	claim.Status.Allocation.Devices.Results[1].Request = "second"
	other := claim.Status.Allocation.Devices.Results[0]
	other.Driver = "npu.huawei.com"
	claim.Status.Allocation.Devices.Results = append(claim.Status.Allocation.Devices.Results, other)

	prepared, err := driver.PrepareResourceClaims(context.Background(), []*resourceapi.ResourceClaim{claim})
	if err != nil {
		t.Fatal(err)
	}
	result := prepared[claim.UID]
	if result.Err != nil {
		t.Fatal(result.Err)
	}
	if len(result.Devices) != 2 {
		t.Fatalf("expected two prepared devices, got %d", len(result.Devices))
	}
	if len(manager.prepareClaims) != 1 || manager.prepareClaims[0] != claim.UID ||
		result.Devices[0].Requests[0] != "nic" || result.Devices[1].Requests[0] != "second" {
		t.Fatalf("all driver requests must use one Prepare call: %+v, %v", result.Devices, manager.prepareClaims)
	}

	unprepared, err := driver.UnprepareResourceClaims(
		context.Background(),
		[]kubeletplugin.NamespacedObject{{UID: claim.UID}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if unprepared[claim.UID] != nil {
		t.Fatalf("unexpected unprepare error: %v", unprepared[claim.UID])
	}
	if manager.unprepareCalls != 1 {
		t.Fatalf("expected one unprepare call, got %d", manager.unprepareCalls)
	}
}

func TestDriverBasePrepareClaimErrors(t *testing.T) {
	manager := &testDeviceManager{}
	driver := &DriverBase{config: &draFlags.PluginConfig{DriverName: testDriverName}, manager: manager}
	ctx := context.Background()

	if _, err := driver.prepareClaim(ctx, nil); err == nil {
		t.Fatal("nil claim must fail")
	}
	if _, err := driver.prepareClaim(ctx, &resourceapi.ResourceClaim{}); err == nil {
		t.Fatal("unallocated claim must fail")
	}

	unknown := testAllocatedClaim("claim-unknown", "other.example.com", "nic", 1)
	devices, err := driver.prepareClaim(ctx, unknown)
	if err != nil || len(devices) != 0 || len(manager.prepareClaims) != 0 {
		t.Fatalf("unknown driver must be ignored, got devices=%v err=%v", devices, err)
	}

	prepareErr := errors.New("prepare failed")
	driver.manager = &testDeviceManager{prepareErr: prepareErr}
	if _, err := driver.prepareClaim(
		ctx, testAllocatedClaim("claim-error", testDriverName, "nic", 1),
	); !errors.Is(err, prepareErr) {
		t.Fatalf("prepare error must be wrapped, got %v", err)
	}

	driver.manager = &testDeviceManager{preparedDevices: []kubeletplugin.Device{{}}}
	if _, err := driver.prepareClaim(
		ctx, testAllocatedClaim("claim-mismatch", testDriverName, "nic", 2),
	); err == nil {
		t.Fatal("prepared device count mismatch must fail")
	}
}

func TestDriverBaseUnprepareClaimError(t *testing.T) {
	failure := errors.New("unprepare failed")
	manager := &testDeviceManager{unprepareErr: failure}
	driver := &DriverBase{manager: manager}
	results, err := driver.UnprepareResourceClaims(context.Background(),
		[]kubeletplugin.NamespacedObject{{UID: "claim-a"}})
	if err != nil || !errors.Is(results["claim-a"], failure) || manager.unprepareCalls != 1 {
		t.Fatalf("manager error must be returned for the claim: results=%v err=%v calls=%d",
			results, err, manager.unprepareCalls)
	}
}

func TestBuildResourceSlice(t *testing.T) {
	resources := BuildResourceSlice("node-a", []base.Device{
		dpu.NewDPUDevice("node-a", "dpu-0"),
		dpu.NewDPUDevice("node-a", "dpu-1"),
	})
	pool, ok := resources.Pools["node-a"]
	if !ok || len(pool.Slices) != 1 || len(pool.Slices[0].Devices) != 2 {
		t.Fatalf("unexpected resource slice: %+v", resources)
	}
	if pool.Slices[0].Devices[0].Name != "dpu-0" || pool.Slices[0].Devices[1].Name != "dpu-1" {
		t.Fatalf("device names were not converted: %+v", pool.Slices[0].Devices)
	}
}

func TestDriverBaseHandleError(t *testing.T) {
	var cancelled error
	driver := &DriverBase{cancelCtx: func(err error) { cancelled = err }}
	driver.HandleError(context.Background(), kubeletplugin.ErrRecoverable, "recoverable")
	if cancelled != nil {
		t.Fatalf("recoverable error must not cancel: %v", cancelled)
	}

	fatalErr := errors.New("fatal")
	driver.HandleError(context.Background(), fatalErr, "fatal")
	if !errors.Is(cancelled, fatalErr) {
		t.Fatalf("fatal error must cancel with cause, got %v", cancelled)
	}
	driver.cancelCtx = nil
	driver.HandleError(context.Background(), fatalErr, "fatal")
}

func TestDriverBaseStopWithoutHelper(t *testing.T) {
	driver := &DriverBase{}
	driver.Stop()
	if driver.helper != nil {
		t.Fatal("stop must leave a nil helper unchanged")
	}
}

func testAllocatedClaim(
	uid types.UID, driverName, request string, allocations int) *resourceapi.ResourceClaim {
	results := make([]resourceapi.DeviceRequestAllocationResult, allocations)
	for index := range results {
		results[index] = resourceapi.DeviceRequestAllocationResult{
			Driver:  driverName,
			Pool:    "node-a",
			Device:  "dpu-" + strconv.Itoa(index),
			Request: request,
		}
	}
	claim := &resourceapi.ResourceClaim{}
	claim.UID = uid
	claim.Status.Allocation = &resourceapi.AllocationResult{
		Devices: resourceapi.DeviceAllocationResult{Results: results},
	}
	return claim
}

var _ base.DeviceMgr = (*testDeviceManager)(nil)
