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
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"
	"k8s.io/dynamic-resource-allocation/resourceslice"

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

func TestDriverBasePublishStart(t *testing.T) {
	failure := errors.New("initial publication failed")
	for _, tc := range []struct {
		name             string
		discoveryErr     error
		publishFailures  int
		wantPublishCalls int
		staticResources  bool
		attempts         int
	}{
		{name: "discovery fails", discoveryErr: failure, attempts: 3},
		{name: "publication fails", publishFailures: 3, wantPublishCalls: 3, attempts: 3},
		{name: "configured attempts exhausted", publishFailures: 3, wantPublishCalls: 2, attempts: 2},
		{name: "single attempt", publishFailures: 1, wantPublishCalls: 1, attempts: 1},
		{name: "publication recovers", publishFailures: 2, wantPublishCalls: 3, attempts: 3},
		{name: "publication succeeds", wantPublishCalls: 1, attempts: 3},
		{name: "publication succeeds without refresh", wantPublishCalls: 1, staticResources: true, attempts: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			helper := &kubeletplugin.Helper{}
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyFuncReturn(startKubeletHelper, helper, nil)
			jitterCalls := 0
			patches.ApplyFunc(rand.Int63n, func(int64) int64 { jitterCalls++; return 0 })
			publishCalls, stopCalls := 0, 0
			patches.ApplyMethod(helper, "PublishResources", func(*kubeletplugin.Helper, context.Context, resourceslice.DriverResources) error {
				publishCalls++
				if publishCalls <= tc.publishFailures {
					return failure
				}
				return nil
			})
			patches.ApplyMethod(helper, "Stop", func(*kubeletplugin.Helper) { stopCalls++ })
			driver := &DriverBase{
				manager:         &testDeviceManager{discoveryErr: tc.discoveryErr, needFresh: !tc.staticResources},
				config:          &draFlags.PluginConfig{NodeName: "node-a"},
				publishAttempts: tc.attempts,
				publishJitter:   time.Duration(draFlags.DefaultResourcePublishJitterSeconds) * time.Second,
			}
			defer driver.Stop()
			err := driver.Start(context.Background())
			if publishCalls != tc.wantPublishCalls {
				t.Fatalf("publication calls = %d, want %d", publishCalls, tc.wantPublishCalls)
			}
			if jitterCalls != publishCalls {
				t.Fatalf("each publication must use one jitter wait: waits=%d calls=%d", jitterCalls, publishCalls)
			}
			if tc.discoveryErr != nil || tc.publishFailures >= tc.attempts {
				if !errors.Is(err, failure) || driver.helper != nil || driver.refreshCancel != nil || stopCalls != 1 {
					t.Fatalf("failed startup must stop helper without starting refresh: %v, stops=%d", err, stopCalls)
				}
				if tc.publishFailures >= tc.attempts && !strings.Contains(err.Error(), fmt.Sprintf("after %d attempts", tc.attempts)) {
					t.Fatalf("exhausted publication must report the configured attempts: %v", err)
				}
			} else if err != nil || driver.helper != helper ||
				(driver.refreshCancel != nil) != !tc.staticResources || stopCalls != 0 {
				t.Fatalf("successful startup must honor manager NeedRefresh: %v, stops=%d", err, stopCalls)
			}
		})
	}
}

func TestDriverBasePublishRetryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	failure := errors.New("publication failed")
	helper := &kubeletplugin.Helper{}
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyFuncReturn(rand.Int63n, int64(0))
	publishCalls := 0
	patches.ApplyMethod(helper, "PublishResources", func(*kubeletplugin.Helper, context.Context, resourceslice.DriverResources) error {
		publishCalls++
		cancel()
		return failure
	})
	driver := &DriverBase{
		manager:         &testDeviceManager{},
		config:          &draFlags.PluginConfig{NodeName: "node-a"},
		publishAttempts: draFlags.DefaultResourcePublishAttempts,
		publishJitter:   time.Duration(draFlags.DefaultResourcePublishJitterSeconds) * time.Second,
	}
	err := driver.publishResourcesWithRetry(ctx, helper)
	if publishCalls != 1 || !errors.Is(err, failure) || !errors.Is(err, context.Canceled) ||
		!strings.Contains(err.Error(), "after 1 attempts") {
		t.Fatalf("canceled retry must report one publication and both causes: calls=%d err=%v", publishCalls, err)
	}
}

func TestDriverBasePublishJitter(t *testing.T) {
	for _, tc := range []struct {
		name               string
		seconds            int
		cancelDuringJitter bool
	}{
		{name: "disabled", seconds: 0},
		{name: "default", seconds: draFlags.DefaultResourcePublishJitterSeconds},
		{name: "maximum", seconds: draFlags.MaxResourcePublishJitterSeconds},
		{name: "canceled", seconds: draFlags.MaxResourcePublishJitterSeconds, cancelDuringJitter: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				helper := &kubeletplugin.Helper{}
				patches := gomonkey.NewPatches()
				defer patches.Reset()
				jitterLimit := time.Duration(tc.seconds) * time.Second
				jitterCalls := 0
				patches.ApplyFunc(rand.Int63n, func(limit int64) int64 {
					jitterCalls++
					if limit != int64(jitterLimit)+1 {
						t.Fatalf("unexpected jitter bound: %d", limit)
					}
					return limit - 1
				})
				calls := 0
				patches.ApplyMethod(helper, "PublishResources", func(*kubeletplugin.Helper, context.Context, resourceslice.DriverResources) error {
					calls++
					return nil
				})
				if tc.cancelDuringJitter {
					go func() { time.Sleep(time.Second); cancel() }()
				}
				driver := &DriverBase{manager: &testDeviceManager{}, publishAttempts: 1,
					publishJitter: jitterLimit, config: &draFlags.PluginConfig{NodeName: "node-a"}}
				start := time.Now()
				err := driver.publishResourcesWithRetry(ctx, helper)
				if jitterCalls != 1 {
					t.Fatalf("jitter calls = %d, want 1", jitterCalls)
				}
				if tc.cancelDuringJitter {
					if calls != 0 || !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "after 0 attempts") {
						t.Fatalf("canceling jitter must prevent publication: calls=%d err=%v", calls, err)
					}
				} else {
					if calls != 1 || err != nil || time.Since(start) != jitterLimit {
						t.Fatalf("publication must honor its jitter: calls=%d elapsed=%s err=%v", calls, time.Since(start), err)
					}
				}
			})
		})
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

func TestDriverBaseRefreshPublicationPolicy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first, second := dpu.NewDPUDevice("node-a", "dpu-0"), dpu.NewDPUDevice("node-a", "dpu-1")
		manager := &testDeviceManager{devices: []base.Device{first, second}}
		driver := &DriverBase{manager: manager, publishAttempts: 1, publishJitter: time.Duration(draFlags.DefaultResourcePublishJitterSeconds) * time.Second, config: &draFlags.PluginConfig{NodeName: "node-a"}}
		helper := &kubeletplugin.Helper{}
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		waits, calls, discoveries := 0, 0, int32(0)
		var publishErr error
		patches.ApplyFunc(rand.Int63n, func(int64) int64 { waits++; return 0 })
		patches.ApplyMethod(helper, "PublishResources", func(*kubeletplugin.Helper, context.Context, resourceslice.DriverResources) error {
			calls++
			return publishErr
		})
		publish := func(wantCalls int) {
			t.Helper()
			err := driver.publishResourcesWithRetry(context.Background(), helper)
			discoveries++
			if !errors.Is(err, publishErr) || calls != wantCalls || waits != calls || manager.discoveryCalls.Load() != discoveries {
				t.Fatalf("unexpected refresh: calls=%d want=%d waits=%d discoveries=%d err=%v", calls, wantCalls, waits, manager.discoveryCalls.Load(), err)
			}
		}
		publish(1)
		time.Sleep(time.Minute)
		publish(1) // Discovery still runs, but unchanged resources are not published.
		manager.devices = []base.Device{second, first}
		publish(1) // Device ordering is not a resource change.
		first.Vendor = "changed"
		publish(2)
		manager.devices = []base.Device{first}
		publish(3)
		manager.devices = []base.Device{first, second}
		publish(4)
		manager.devices = nil
		publish(5) // Removing the last device must also be published.
		time.Sleep(unchangedResourceRepublishPeriod - time.Minute)
		publish(5)
		time.Sleep(time.Minute)
		publish(6)
		time.Sleep(unchangedResourceRepublishPeriod)
		previousTime := driver.lastPublishedAt
		publishErr = errors.New("API unavailable")
		publish(7)
		if driver.lastPublishedAt != previousTime {
			t.Fatal("failed keepalive must not advance the publication time")
		}
		publishErr = nil
		publish(8)
		manager.devices = []base.Device{first}
		publishErr = errors.New("changed snapshot rejected")
		publish(9)
		if len(driver.lastPublishedResources.Pools["node-a"].Slices[0].Devices) != 0 {
			t.Fatal("failed publication must retain the previous accepted snapshot")
		}
		publishErr = nil
		publish(10)
		publish(10)
	})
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

func TestDriverBasePeriodicRefreshStops(t *testing.T) {
	manager := &testDeviceManager{discoveryErr: errors.New("temporary refresh failure")}
	driver := &DriverBase{
		manager:         manager,
		config:          &draFlags.PluginConfig{NodeName: "node-a"},
		publishAttempts: draFlags.DefaultResourcePublishAttempts,
		publishJitter:   time.Duration(draFlags.DefaultResourcePublishJitterSeconds) * time.Second,
		cancelCtx:       func(error) {},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	driver.startPeriodicRefresh(ctx, 5*time.Millisecond)
	deadline := time.Now().Add(time.Second)
	for manager.discoveryCalls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if manager.discoveryCalls.Load() == 0 {
		t.Fatal("periodic refresh did not run")
	}
	driver.Stop()
	stoppedAt := manager.discoveryCalls.Load()
	time.Sleep(20 * time.Millisecond)
	if manager.discoveryCalls.Load() != stoppedAt {
		t.Fatal("periodic refresh did not stop")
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
