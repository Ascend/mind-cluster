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
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	resourceapi "k8s.io/api/resource/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"
	"sigs.k8s.io/yaml"
	"tags.cncf.io/container-device-interface/specs-go"

	"ascend-dynamic-resource-allocation/internal/cdi"
	"ascend-dynamic-resource-allocation/internal/checkpoint"
	"ascend-dynamic-resource-allocation/internal/device/base"
	"ascend-dynamic-resource-allocation/internal/flags/dpu"
)

type fakeDiscovery struct {
	devices []*DPUDevice
	err     error
	calls   atomic.Int32
}

func (f *fakeDiscovery) Discover(_ context.Context) ([]base.Device, error) {
	f.calls.Add(1)
	devices := make([]base.Device, len(f.devices))
	for i, device := range f.devices {
		devices[i] = device
	}
	return devices, f.err
}

type fakeWriter struct {
	written     map[string]specs.Spec
	lastSpec    specs.Spec
	writeErr    error
	deleteErr   error
	writeCalls  int
	failWriteAt int
	deleteCalls []string
}

func (f *fakeWriter) WriteSpec(name string, spec specs.Spec) error {
	f.writeCalls++
	f.lastSpec = spec
	if f.writeErr != nil && (f.failWriteAt == 0 || f.writeCalls == f.failWriteAt) {
		return f.writeErr
	}
	if f.written == nil {
		f.written = make(map[string]specs.Spec)
	}
	f.written[name] = spec
	return nil
}

func (f *fakeWriter) DeleteSpec(name string) error {
	f.deleteCalls = append(f.deleteCalls, name)
	if f.deleteErr != nil {
		return f.deleteErr
	}
	delete(f.written, name)
	return nil
}

type failingStore struct {
	checkpoint.Store
	putErr, deleteErr error
	putCalls          int
}

func (s *failingStore) Put(state *checkpoint.ClaimState) error {
	s.putCalls++
	if s.putErr != nil && !errors.Is(s.putErr, checkpoint.ErrPersistence) {
		return s.putErr
	}
	if err := s.Store.Put(state); err != nil {
		return err
	}
	return s.putErr
}

func (s *failingStore) Delete(uid string) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	return s.Store.Delete(uid)
}

func testCheckpointStore(t *testing.T, dir string) *checkpoint.CheckpointStore {
	t.Helper()
	store, err := checkpoint.NewCheckpointStore(dir, "dpu-checkpoint.json")
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func newDPUClaim(uid, deviceName string) *resourceapi.ResourceClaim {
	claim := &resourceapi.ResourceClaim{
		ObjectMeta: metav1.ObjectMeta{Name: uid, Namespace: "default"},
	}
	claim.UID = types.UID(uid)
	claim.Status.Allocation = &resourceapi.AllocationResult{
		Devices: resourceapi.DeviceAllocationResult{
			Results: []resourceapi.DeviceRequestAllocationResult{{
				Request: "dpu",
				Driver:  DriverName,
				Pool:    "node-1",
				Device:  deviceName,
			}},
		},
	}
	return claim
}

func newTestDeviceMgr(t *testing.T, discovery base.Discovery, store checkpoint.Store, writer cdi.Writer, mode ...string) *DPUDeviceMgr {
	t.Helper()
	manager, err := createTestDeviceMgr(t, discovery, store, writer, mode...)
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

func createTestDeviceMgr(t *testing.T, discovery base.Discovery, store checkpoint.Store, writer cdi.Writer, mode ...string) (*DPUDeviceMgr, error) {
	t.Helper()
	previousStore, previousCDI := checkpoint.GlobalStore, cdi.CDIManager
	t.Cleanup(func() { checkpoint.GlobalStore, cdi.CDIManager = previousStore, previousCDI })
	checkpoint.GlobalStore, cdi.CDIManager = store, writer
	config := dpu.NewDPUDriverConfig()
	config.NodeName = "node-1"
	if len(mode) != 0 {
		config.Mode = mode[0]
	}
	patches := gomonkey.ApplyMethod(&DPUDiscovery{}, "Discover",
		func(_ *DPUDiscovery, ctx context.Context) ([]base.Device, error) { return discovery.Discover(ctx) })
	defer patches.Reset()
	manager, err := NewDPUDeviceMgr(context.Background(), config)
	if manager != nil {
		manager.discovery = discovery
	}
	return manager, err
}

func testDPUManager(t *testing.T, names ...string) (*DPUDeviceMgr, *fakeDiscovery, *fakeWriter) {
	t.Helper()
	discovery, writer := &fakeDiscovery{}, &fakeWriter{}
	for _, name := range names {
		device := NewDPUDevice("node-1", name)
		device.RDMACharDevices = []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs" + name}
		discovery.devices = append(discovery.devices, device)
	}
	manager := newTestDeviceMgr(t, discovery, testCheckpointStore(t, t.TempDir()), writer)
	return manager, discovery, writer
}

func TestDPUDeviceMgrRejectsDriverNameMismatch(t *testing.T) {
	config := dpu.NewDPUDriverConfig()
	config.DriverName = "other.example.com"
	manager, err := NewDPUDeviceMgr(context.Background(), config)
	if err == nil || manager != nil || !strings.Contains(err.Error(), config.DriverName) || !strings.Contains(err.Error(), DriverName) {
		t.Fatalf("driver mismatch must fail explicitly before initialization: manager=%v, error=%v", manager, err)
	}
}

func TestDPUDeviceMgrDiscoveryRunsOnce(t *testing.T) {
	manager, discovery, _ := testDPUManager(t, "0")
	before := discovery.calls.Load()
	discovery.err = errors.New("sysfs read failed")
	if _, err := manager.Discovery(context.Background()); !errors.Is(err, discovery.err) {
		t.Fatalf("discovery error must propagate: %v", err)
	}
	if got := discovery.calls.Load() - before; got != 1 {
		t.Fatalf("discovery attempts = %d, want %d", got, 1)
	}
	if len(manager.devices) != 1 || manager.devices[0].DeviceName() != "0" {
		t.Fatal("failed discovery must preserve the previous snapshot")
	}
	if manager, err := createTestDeviceMgr(t, discovery, checkpoint.GlobalStore, &fakeWriter{}); manager != nil || !errors.Is(err, discovery.err) {
		t.Fatalf("initial discovery failure must reject manager construction: %v", err)
	}
}

func TestDPUDeviceGenerateCDIDeviceUsesCachedPaths(t *testing.T) {
	device := NewDPUDevice("node-1", "0")
	device.RDMACharDevices = []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/missing-uverbs"}
	entry, err := device.GenerateCDIDevice(deviceKind + "=" + cdiName("claim", "dpu", device.DeviceName()))
	if err != nil || len(entry.ContainerEdits.DeviceNodes) != len(device.RDMACharDevices) {
		t.Fatalf("cached paths must be forwarded without checking host nodes: %+v, %v", entry, err)
	}
	for i, node := range entry.ContainerEdits.DeviceNodes {
		if node.Path != device.RDMACharDevices[i] || node.HostPath != device.RDMACharDevices[i] {
			t.Fatalf("cached device path changed: %+v", node)
		}
	}
	for _, paths := range [][]string{nil, {"relative-device"}, {"/dev/../escape"}} {
		device.RDMACharDevices = paths
		if _, err := device.GenerateCDIDevice(deviceKind + "=" + cdiName("claim", "dpu", device.DeviceName())); err == nil {
			t.Fatalf("invalid device path syntax must be rejected: %v", paths)
		}
	}
}

func TestDPUDeviceMgrPrepareAndUnprepare(t *testing.T) {
	ctx := context.Background()
	manager, discovery, writer := testDPUManager(t, "0", "1")
	store := &failingStore{Store: checkpoint.GlobalStore}
	checkpoint.GlobalStore = store
	wrongPool := newDPUClaim("wrong-pool", "0")
	wrongPool.Status.Allocation.Devices.Results[0].Pool = "other-node"
	if devices, err := manager.Prepare(ctx, wrongPool); err == nil || len(devices) != 0 || len(writer.written) != 0 || store.putCalls != 0 {
		t.Fatalf("mismatched pool must be rejected without side effects: devices=%v, err=%v", devices, err)
	}
	claim := newDPUClaim("claim-1", "0")
	preparedDevices, err := manager.Prepare(ctx, claim)
	if err != nil || len(preparedDevices) != 1 || preparedDevices[0].CDIDeviceIDs[0] != deviceKind+"="+cdiName("claim-1", "dpu", "0") {
		t.Fatalf("unexpected preparation: %v, %v", preparedDevices, err)
	}
	beforeWrites := writer.writeCalls
	if again, err := manager.Prepare(ctx, claim); err != nil || !reflect.DeepEqual(again, preparedDevices) ||
		writer.writeCalls != beforeWrites || len(writer.written) != 1 || store.putCalls != 1 {
		t.Fatalf("repeated Prepare must return saved devices without writing CDI or checkpoint: %v, %v", again, err)
	}
	previous, err := store.Get(string(claim.UID))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"request", "pool", "device", "no DPU allocations"} {
		modified := claim.DeepCopy()
		allocation := &modified.Status.Allocation.Devices.Results[0]
		switch field {
		case "request":
			allocation.Request = "different"
		case "pool":
			allocation.Pool = "other-node"
		case "device":
			allocation.Device = "1"
		case "no DPU allocations":
			allocation.Driver = "npu.huawei.com"
		}
		beforeWrites := writer.writeCalls
		devices, prepareErr := manager.Prepare(ctx, modified)
		state, getErr := store.Get(string(claim.UID))
		if prepareErr == nil || len(devices) != 0 || getErr != nil || !reflect.DeepEqual(state, previous) ||
			writer.writeCalls != beforeWrites || store.putCalls != 1 || len(manager.allocated[string(claim.UID)]) != 1 {
			t.Fatalf("changed %s must fail without modifying prepared state: devices=%v, state=%+v, err=%v", field, devices, state, prepareErr)
		}
	}
	failure := errors.New("cleanup failed")
	for _, failCDI := range []bool{true, false} {
		writer.deleteErr, store.deleteErr = nil, nil
		if failCDI {
			writer.deleteErr = failure
		} else {
			store.deleteErr = failure
		}
		if err := manager.Unprepare(ctx, kubeletplugin.NamespacedObject{UID: claim.UID}); !errors.Is(err, failure) {
			t.Fatalf("Unprepare must report cleanup failure: %v", err)
		}
		if _, err := store.Get(string(claim.UID)); err != nil || !manager.isAllocated("0", "") {
			t.Fatalf("failed cleanup must retain checkpoint and slot: %v", err)
		}
		if failCDI && len(writer.written) != 1 {
			t.Fatal("failed CDI deletion must retain its file")
		}
	}
	store.deleteErr = nil
	discovery.devices = nil // Cleanup must also work after physical device removal.
	if _, err := manager.Discovery(ctx); err != nil {
		t.Fatal(err)
	}
	beforeWrites = writer.writeCalls
	if again, err := manager.Prepare(ctx, claim); err != nil || !reflect.DeepEqual(again, preparedDevices) ||
		writer.writeCalls != beforeWrites || store.putCalls != 1 {
		t.Fatalf("an existing claim must use its checkpoint even when the device or CDI is absent: %v, %v", again, err)
	}
	for i := 0; i < 2; i++ {
		if err := manager.Unprepare(ctx, kubeletplugin.NamespacedObject{UID: claim.UID}); err != nil {
			t.Fatal(err)
		}
	}
	if len(writer.written) != 0 || len(manager.allocated) != 0 {
		t.Fatal("Unprepare left CDI or slot ownership behind")
	}
	if _, err := store.Get(string(claim.UID)); !errors.Is(err, checkpoint.ErrNotFound) {
		t.Fatalf("checkpoint should be removed: %v", err)
	}
}

func TestDPUDeviceMgrSharedModeInjectsWholePool(t *testing.T) {
	manager, _, writer := testDPUManager(t, "0", "1")
	discovered, err := manager.Discovery(context.Background())
	if err != nil || len(discovered) != len(manager.devices) {
		t.Fatalf("unexpected discovery result: devices=%v, err=%v", discovered, err)
	}
	for i, slot := range manager.devices {
		if discovered[i] != slot || len(slot.RDMACharDevices) != 3 {
			t.Fatalf("discovery must return the shared slot with the whole RDMA pool: %v", discovered[i])
		}
		if _, err := manager.Prepare(context.Background(), newDPUClaim("claim-"+slot.DeviceName(), slot.DeviceName())); err != nil {
			t.Fatal(err)
		}
	}
	if len(writer.written) != 2 {
		t.Fatalf("expected one CDI file per claim: %+v", writer.written)
	}
	for _, spec := range writer.written {
		if len(spec.Devices) != 1 || len(spec.Devices[0].ContainerEdits.DeviceNodes) != 3 {
			t.Fatalf("CDI must expose the whole shared pool: %+v", spec)
		}
	}
}

func TestDPUDeviceMgrExclusiveModeInjectsAllocatedDevices(t *testing.T) {
	_, discovery, writer := testDPUManager(t, "0", "1")
	manager := newTestDeviceMgr(t, discovery, checkpoint.GlobalStore, writer, dpu.ModeExclusive)
	discovered, err := manager.Discovery(context.Background())
	if err != nil || len(discovered) != len(manager.devices) {
		t.Fatalf("unexpected discovery result: devices=%v, err=%v", discovered, err)
	}
	for i, device := range discovered {
		if device != manager.devices[i] || device != discovery.devices[i] {
			t.Fatal("exclusive discovery must return the original physical devices")
		}
	}
	for _, name := range []string{"0", "1"} {
		claim := newDPUClaim("exclusive-"+name, name)
		if _, err := manager.Prepare(context.Background(), claim); err != nil {
			t.Fatal(err)
		}
		nodes := writer.written[claimSpecName(string(claim.UID))].Devices[0].ContainerEdits.DeviceNodes
		if len(nodes) != 2 || nodes[0].Path != "/dev/infiniband/rdma_cm" || nodes[1].Path != "/dev/infiniband/uverbs"+name {
			t.Fatalf("exclusive claim must contain only its allocated physical device: %+v", nodes)
		}
	}
	if _, err := manager.Prepare(context.Background(), newDPUClaim("conflict", "0")); err == nil {
		t.Fatal("an exclusively allocated device must reject another claim")
	}
	// A driver restart must restore per-device CDI from the persisted claim state.
	beforeWrites := writer.writeCalls
	restarted := newTestDeviceMgr(t, discovery, checkpoint.GlobalStore, writer, dpu.ModeExclusive)
	if writer.writeCalls != beforeWrites+2 {
		t.Fatal("constructor must restore both exclusive claims")
	}
	for _, spec := range writer.written {
		if len(spec.Devices[0].ContainerEdits.DeviceNodes) != 2 {
			t.Fatal("exclusive CDI restoration must not expand to the shared pool")
		}
	}
	if err := restarted.Unprepare(context.Background(), kubeletplugin.NamespacedObject{UID: "exclusive-0"}); err != nil {
		t.Fatal(err)
	}
	if _, err := restarted.Prepare(context.Background(), newDPUClaim("replacement", "0")); err != nil {
		t.Fatalf("released exclusive device must be reusable: %v", err)
	}
}

func TestDPUDeviceMgrConstructorRebuildsCDIFromCheckpoint(t *testing.T) {
	ctx := context.Background()
	first, discovery, _ := testDPUManager(t, "0", "1")
	dir := t.TempDir()
	checkpoint.GlobalStore = testCheckpointStore(t, dir)
	claim := newDPUClaim("claim-rebuild", "0")
	if _, err := first.Prepare(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Prepare(ctx, newDPUClaim("claim-rebuild-other", "1")); err != nil {
		t.Fatal(err)
	}
	writer := &fakeWriter{writeErr: errors.New("CDI directory not ready"), failWriteAt: 2}
	store := testCheckpointStore(t, dir)
	devices := discovery.devices
	if manager, err := createTestDeviceMgr(t, discovery, store, writer); manager != nil || !errors.Is(err, writer.writeErr) ||
		writer.writeCalls != 2 || len(writer.written) != 1 || len(store.List()) != 2 {
		t.Fatalf("partial CDI restoration must fail startup and retain ownership: %v", err)
	}
	writer.writeErr = nil
	restarted := newTestDeviceMgr(t, discovery, store, writer)
	if len(writer.written) != 2 || writer.writeCalls != 4 || len(restarted.allocated) != 2 {
		t.Fatal("constructor must overwrite all claim CDI files and restore ownership")
	}
	completedWrites := writer.writeCalls
	discovery.devices = devices[:1]
	if _, err := restarted.Discovery(ctx); err != nil || writer.writeCalls != completedWrites {
		t.Fatalf("periodic discovery must not rebuild CDI or fail on missing prepared devices: %v", err)
	}
	discovery.devices = devices
	for _, raw := range []string{`[]`, `null`, `"invalid"`, ``} {
		state, err := checkpoint.GlobalStore.Get(string(claim.UID))
		if err != nil {
			t.Fatal(err)
		}
		if raw == "" {
			delete(state.Devices[0].DeviceData, deviceDataMode)
		} else {
			state.Devices[0].DeviceData[deviceDataMode] = []byte(raw)
		}
		if err := checkpoint.GlobalStore.Put(state); err != nil {
			t.Fatal(err)
		}
		invalidWriter := &fakeWriter{}
		if manager, err := createTestDeviceMgr(t, discovery, checkpoint.GlobalStore, invalidWriter); err == nil || manager != nil ||
			invalidWriter.writeCalls != 0 || len(invalidWriter.deleteCalls) != 0 || len(checkpoint.GlobalStore.List()) != 2 {
			t.Fatalf("invalid or missing mode must fail before CDI changes: mode=%s, err=%v", raw, err)
		}
	}
	for _, scenario := range []string{"existing CDI", "missing CDI", "CDI cleanup fails", "checkpoint cleanup fails"} {
		t.Run(scenario, func(t *testing.T) {
			initial, inventory, specs := testDPUManager(t, "0", "1", "2")
			dir := t.TempDir()
			store := testCheckpointStore(t, dir)
			checkpoint.GlobalStore = store
			missing := newDPUClaim("missing-device", "0")
			second := missing.Status.Allocation.Devices.Results[0]
			second.Device = "1"
			missing.Status.Allocation.Devices.Results = append(missing.Status.Allocation.Devices.Results, second)
			kept := newDPUClaim("kept-device", "2")
			for _, claim := range []*resourceapi.ResourceClaim{missing, kept} {
				if _, err := initial.Prepare(ctx, claim); err != nil {
					t.Fatal(err)
				}
			}
			name := claimSpecName(string(missing.UID))
			if scenario == "missing CDI" {
				delete(specs.written, name)
			}
			failure := errors.New("cleanup failed")
			failing := &failingStore{Store: store}
			if scenario == "CDI cleanup fails" {
				specs.deleteErr = failure
			} else if scenario == "checkpoint cleanup fails" {
				failing.deleteErr = failure
			}
			allDevices := inventory.devices
			inventory.devices = []*DPUDevice{allDevices[0], allDevices[2]}
			restarted, err := createTestDeviceMgr(t, inventory, failing, specs)
			if !reflect.DeepEqual(specs.deleteCalls, []string{name}) {
				t.Fatalf("missing-device claim CDI must be deleted once: %v", specs.deleteCalls)
			}
			if strings.HasSuffix(scenario, "fails") {
				if restarted != nil || !errors.Is(err, failure) {
					t.Fatalf("cleanup failure must prevent startup: %v", err)
				}
				if _, err := store.Get(string(missing.UID)); err != nil {
					t.Fatalf("cleanup failure must retain the checkpoint: %v", err)
				}
				return
			}
			if err != nil || restarted == nil {
				t.Fatalf("missing device must not prevent other claims from starting: %v", err)
			}
			if _, err := testCheckpointStore(t, dir).Get(string(missing.UID)); !errors.Is(err, checkpoint.ErrNotFound) {
				t.Fatalf("missing-device claim must be removed from disk: %v", err)
			}
			if _, exists := specs.written[name]; exists || len(restarted.allocated[string(missing.UID)]) != 0 ||
				len(restarted.allocated[string(kept.UID)]) != 1 || len(store.List()) != 1 {
				t.Fatal("cleanup must remove the entire affected claim and retain the other claim")
			}
			nodes := specs.written[claimSpecName(string(kept.UID))].Devices[0].ContainerEdits.DeviceNodes
			if len(nodes) != 3 || nodes[1].HostPath != "/dev/infiniband/uverbs0" || nodes[2].HostPath != "/dev/infiniband/uverbs2" {
				t.Fatalf("shared CDI must use the current pool without the missing device: %+v", nodes)
			}
			if devices, err := restarted.Prepare(ctx, missing); err == nil || len(devices) != 0 {
				t.Fatalf("stale allocation must fail Prepare: %v", err)
			}
			if _, err := restarted.Prepare(ctx, kept); err != nil {
				t.Fatalf("unaffected claim must still prepare: %v", err)
			}
			inventory.devices = allDevices
			if _, err := restarted.Discovery(ctx); err != nil {
				t.Fatal(err)
			}
			if devices, err := restarted.Prepare(ctx, missing); err != nil || len(devices) != 2 {
				t.Fatalf("rediscovered devices must allow the original claim to prepare again: %v", err)
			}
		})
	}
}

func TestPrepareHandlesCDIAndCheckpointFailures(t *testing.T) {
	for _, name := range []string{"second device missing", "CDI write", "checkpoint validation", "checkpoint persistence", "rollback delete"} {
		t.Run(name, func(t *testing.T) {
			manager, _, writer := testDPUManager(t, "0", "1")
			failure, rollbackErr := errors.New("prepare failed"), errors.New("rollback failed")
			store := &failingStore{Store: checkpoint.GlobalStore}
			checkpoint.GlobalStore = store
			claim := newDPUClaim("rollback-claim", "0")
			allocation := claim.Status.Allocation.Devices.Results[0]
			allocation.Device = "1"
			allocation.Request = "second"
			claim.Status.Allocation.Devices.Results = append(claim.Status.Allocation.Devices.Results, allocation)
			if name == "second device missing" {
				claim.Status.Allocation.Devices.Results[1].Device = "missing"
				devices, err := manager.Prepare(context.Background(), claim)
				if err == nil || len(devices) != 0 || writer.writeCalls != 0 || store.putCalls != 0 || len(manager.allocated) != 0 {
					t.Fatalf("failed second request must not commit the first request: %+v, %v", devices, err)
				}
				if _, err := store.Get(string(claim.UID)); !errors.Is(err, checkpoint.ErrNotFound) {
					t.Fatalf("failed claim left a checkpoint: %v", err)
				}
				claim.Status.Allocation.Devices.Results[1].Device = "1"
				if devices, err := manager.Prepare(context.Background(), claim); err != nil || len(devices) != 2 || writer.writeCalls != 1 || store.putCalls != 1 {
					t.Fatalf("retry must prepare the whole claim once: %+v, %v", devices, err)
				}
				return
			}
			if name == "CDI write" {
				writer.writeErr = failure
			} else if name == "checkpoint persistence" {
				store.putErr = errors.Join(checkpoint.ErrPersistence, failure)
			} else {
				store.putErr = failure
			}
			if name == "rollback delete" {
				writer.deleteErr = rollbackErr
			}
			preparedDevices, err := manager.Prepare(context.Background(), claim)
			if name == "checkpoint persistence" {
				state, getErr := store.Get(string(claim.UID))
				if err != nil || len(preparedDevices) != 2 || getErr != nil || len(state.Devices) != 2 ||
					len(manager.allocated[string(claim.UID)]) != 2 || len(writer.written) != 1 ||
					len(writer.lastSpec.Devices) != 2 || len(writer.deleteCalls) != 0 || store.putCalls != 1 {
					t.Fatalf("checkpoint failure must retain prepared CDI and ownership: %v, %v, %v", preparedDevices, err, getErr)
				}
				repeated, err := manager.Prepare(context.Background(), claim)
				if err != nil || len(repeated) != 2 || repeated[0].CDIDeviceIDs[0] != preparedDevices[0].CDIDeviceIDs[0] || repeated[1].CDIDeviceIDs[0] != preparedDevices[1].CDIDeviceIDs[0] || writer.writeCalls != 1 || store.putCalls != 1 {
					t.Fatalf("repeated preparation must reuse the memory state: %v, %v", repeated, err)
				}
				return
			}
			if !errors.Is(err, failure) || len(preparedDevices) != 0 || (name == "rollback delete" && !errors.Is(err, rollbackErr)) {
				t.Fatalf("preparation or rollback failure was lost: %v, %v", preparedDevices, err)
			}
			if writer.writeCalls != 1 || len(writer.lastSpec.Devices) != 2 ||
				len(writer.deleteCalls) != 1 || writer.deleteCalls[0] != claimSpecName(string(claim.UID)) {
				t.Fatal("two-device preparation must write one claim spec and attempt its rollback")
			}
			wantPutCalls := 1
			if name == "CDI write" {
				wantPutCalls = 0
			}
			if store.putCalls != wantPutCalls {
				t.Fatalf("checkpoint Put calls = %d, want %d", store.putCalls, wantPutCalls)
			}
			if _, err := store.Get(string(claim.UID)); !errors.Is(err, checkpoint.ErrNotFound) || len(manager.allocated) != 0 {
				t.Fatalf("failed preparation retained ownership: %v", err)
			}
			if name == "rollback delete" {
				if len(writer.written) != 1 {
					t.Fatal("failed rollback must leave its claim file for cleanup")
				}
				writer.deleteErr = nil
				if err := manager.Unprepare(context.Background(), kubeletplugin.NamespacedObject{UID: claim.UID}); err != nil {
					t.Fatal(err)
				}
			}
			if len(writer.written) != 0 {
				t.Fatal("failed preparation left CDI behind")
			}
		})
	}
}

func TestUnknownClaimCleanupPreservesOtherClaim(t *testing.T) {
	manager, _, writer := testDPUManager(t)
	writer.written = map[string]specs.Spec{claimSpecName("lost"): {}, claimSpecName("other"): {}}
	if err := manager.Unprepare(context.Background(), kubeletplugin.NamespacedObject{UID: "lost"}); err != nil {
		t.Fatal(err)
	}
	if _, exists := writer.written[claimSpecName("other")]; !exists || len(writer.written) != 1 {
		t.Fatalf("unknown claim cleanup changed another claim: %+v", writer.written)
	}
}

func TestSubrequestCDIIdentity(t *testing.T) {
	seen := make(map[string]bool)
	for _, tc := range []struct{ request, preparedID string }{
		{"dpu/fast", ""}, {"dpu-fast", ""}, {"dpu", deviceKind + "=saved-device"},
	} {
		t.Run(tc.request, func(t *testing.T) {
			manager, _, writer := testDPUManager(t, "0")
			claim := newDPUClaim("sub-claim", "0")
			claim.Status.Allocation.Devices.Results[0].Request = tc.request
			if tc.preparedID != "" {
				state := &checkpoint.ClaimState{ClaimUID: string(claim.UID), Devices: []checkpoint.ClaimDevice{{
					Request: tc.request, DriverName: DriverName, PoolName: "node-1", DeviceName: "0", CDIDeviceIDs: []string{tc.preparedID},
				}}}
				if err := checkpoint.GlobalStore.Put(state); err != nil {
					t.Fatal(err)
				}
			}
			preparedDevices, err := manager.Prepare(context.Background(), claim)
			if err != nil || len(preparedDevices) != 1 || seen[preparedDevices[0].CDIDeviceIDs[0]] || (tc.preparedID != "" && preparedDevices[0].CDIDeviceIDs[0] != tc.preparedID) {
				t.Fatalf("subrequest CDI identity collided or changed: %v, %v", preparedDevices, err)
			}
			seen[preparedDevices[0].CDIDeviceIDs[0]] = true
			spec := writer.written[claimSpecName(string(claim.UID))]
			if tc.preparedID != "" {
				if writer.writeCalls != 0 || len(writer.written) != 0 {
					t.Fatal("an existing claim must not rewrite its CDI")
				}
			} else if len(writer.written) != 1 || len(spec.Devices) != 1 || deviceKind+"="+spec.Devices[0].Name != preparedDevices[0].CDIDeviceIDs[0] {
				t.Fatalf("claim file was not consolidated: %+v", writer.written)
			}
			if state, err := checkpoint.GlobalStore.Get(string(claim.UID)); err != nil || state.Devices[0].Request != tc.request {
				t.Fatalf("original allocation request changed: %+v, %v", state, err)
			}
		})
	}
}

func TestClaimCDIContainsAllDevicesAndRequests(t *testing.T) {
	for _, scenario := range []string{"two devices in one request", "two requests", "partial checkpoint"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			manager, discovery, writer := testDPUManager(t, "0", "1")
			dir := t.TempDir()
			store := &failingStore{Store: testCheckpointStore(t, dir)}
			checkpoint.GlobalStore = store
			claim := newDPUClaim("multi-claim", "0")
			next := claim.Status.Allocation.Devices.Results[0]
			next.Device = "1"
			if scenario != "two devices in one request" {
				next.Request = "second"
			}
			claim.Status.Allocation.Devices.Results = append(claim.Status.Allocation.Devices.Results, next)
			other := next
			other.Driver = "npu.huawei.com"
			claim.Status.Allocation.Devices.Results = append(claim.Status.Allocation.Devices.Results, other)
			if scenario == "partial checkpoint" {
				previous := &checkpoint.ClaimState{ClaimUID: string(claim.UID), Devices: []checkpoint.ClaimDevice{{
					Request: "dpu", DriverName: DriverName, PoolName: "node-1", DeviceName: "0", CDIDeviceIDs: []string{deviceKind + "=legacy-device"},
				}}}
				if err := store.Store.Put(previous); err != nil {
					t.Fatal(err)
				}
				if _, err := manager.Discovery(ctx); err != nil {
					t.Fatal(err)
				}
				if err := manager.writeClaimCDI(previous); err != nil {
					t.Fatal(err)
				}
				beforeWrites := writer.writeCalls
				if devices, err := manager.Prepare(ctx, claim); err == nil || len(devices) != 0 {
					t.Fatalf("an existing claim must reject additional allocations: devices=%v, err=%v", devices, err)
				}
				spec := writer.written[claimSpecName(string(claim.UID))]
				state, err := store.Get(string(claim.UID))
				if err != nil || len(spec.Devices) != 1 || spec.Devices[0].Name != "legacy-device" || !reflect.DeepEqual(state, previous) ||
					writer.writeCalls != beforeWrites || store.putCalls != 0 || len(manager.allocated[string(claim.UID)]) != 1 {
					t.Fatalf("allocation mismatch changed the existing prepared state: %+v, %v", state, err)
				}
				return
			}
			beforeWrites := writer.writeCalls
			preparedDevices, err := manager.Prepare(ctx, claim)
			if err != nil {
				t.Fatal(err)
			}
			name := claimSpecName(string(claim.UID))
			if len(writer.written) != 1 || len(writer.written[name].Devices) != 2 || len(preparedDevices) != 2 ||
				writer.writeCalls != beforeWrites+1 || store.putCalls != 1 || len(manager.allocated[string(claim.UID)]) != 2 {
				t.Fatalf("whole claim must write CDI and checkpoint exactly once: %+v", writer.written)
			}
			for i, prepared := range preparedDevices {
				allocation := claim.Status.Allocation.Devices.Results[i]
				if len(prepared.Requests) != 1 || prepared.Requests[0] != allocation.Request || prepared.DeviceName != allocation.Device || prepared.PoolName != allocation.Pool {
					t.Fatalf("request-to-device association changed: %+v", prepared)
				}
			}
			reordered := claim.DeepCopy()
			results := reordered.Status.Allocation.Devices.Results
			results[0], results[1] = results[1], results[0]
			again, err := manager.Prepare(ctx, reordered)
			if err != nil || !reflect.DeepEqual(again, preparedDevices) || store.putCalls != 1 || writer.writeCalls != beforeWrites+1 {
				t.Fatalf("unchanged allocations must reuse checkpoint identities without persisting: devices=%v, err=%v", again, err)
			}
			duplicate := claim.DeepCopy()
			duplicate.Status.Allocation.Devices.Results[1] = duplicate.Status.Allocation.Devices.Results[0]
			if devices, err := manager.Prepare(ctx, duplicate); err == nil || len(devices) != 0 || store.putCalls != 1 || writer.writeCalls != beforeWrites+1 {
				t.Fatalf("duplicate allocations must not match two saved devices: devices=%v, err=%v", devices, err)
			}
			specDir := t.TempDir()
			realWriter, err := cdi.NewCDIFileManager(specDir)
			if err != nil {
				t.Fatal(err)
			}
			restarted := newTestDeviceMgr(t, discovery, testCheckpointStore(t, dir), realWriter)
			data, err := os.ReadFile(filepath.Join(specDir, name))
			var rebuilt specs.Spec
			if err != nil || yaml.Unmarshal(data, &rebuilt) != nil || !strings.HasSuffix(name, ".yaml") ||
				!strings.HasPrefix(string(data), "---\n") || len(rebuilt.Devices) != 2 || len(rebuilt.Annotations) != 0 {
				t.Fatalf("restart lost claim CDI entries: %s, %v", data, err)
			}
			for i, device := range preparedDevices {
				if device.CDIDeviceIDs[0] != deviceKind+"="+rebuilt.Devices[i].Name {
					t.Fatalf("restart changed CDI IDs: %v, %+v", preparedDevices, rebuilt)
				}
			}
			if entries, err := os.ReadDir(specDir); err != nil || len(entries) != 1 {
				t.Fatalf("expected exactly one real CDI file: %v, %v", entries, err)
			}
			if err := restarted.Unprepare(ctx, kubeletplugin.NamespacedObject{UID: claim.UID}); err != nil {
				t.Fatal(err)
			}
			if entries, err := os.ReadDir(specDir); err != nil || len(entries) != 0 {
				t.Fatalf("claim file was not deleted: %v, %v", entries, err)
			}
		})
	}
}

func TestDPUDeviceMgrCheckpointModeAndCurrentDevices(t *testing.T) {
	ctx := context.Background()
	for _, mode := range []string{dpu.ModeShared, dpu.ModeExclusive} {
		t.Run(mode, func(t *testing.T) {
			discovery := &fakeDiscovery{}
			for _, name := range []string{"0", "1"} {
				device := NewDPUDevice("node-1", name)
				device.RDMACharDevices = []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs" + name}
				discovery.devices = append(discovery.devices, device)
			}
			dir := t.TempDir()
			initialWriter := &fakeWriter{}
			store := testCheckpointStore(t, dir)
			initial := newTestDeviceMgr(t, discovery, store, initialWriter, mode)
			oldClaim := newDPUClaim("old", "0")
			prepared, err := initial.Prepare(ctx, oldClaim)
			if err != nil {
				t.Fatal(err)
			}
			state, err := store.Get("old")
			if err != nil || len(state.Devices[0].DeviceData) != 1 || string(state.Devices[0].DeviceData[deviceDataMode]) != `"`+mode+`"` {
				t.Fatalf("checkpoint must save the allocation mode instead of RDMA paths: %+v, %v", state, err)
			}
			otherMode := dpu.ModeExclusive
			if mode == dpu.ModeExclusive {
				otherMode = dpu.ModeShared
			}
			discovery.devices = nil
			rejectedWriter := &fakeWriter{}
			if manager, err := createTestDeviceMgr(t, discovery, store, rejectedWriter, otherMode); manager != nil || err == nil ||
				!strings.Contains(err.Error(), "mode mismatch") || rejectedWriter.writeCalls != 0 || len(rejectedWriter.deleteCalls) != 0 {
				t.Fatalf("mode mismatch must fail before missing-device cleanup: %v", err)
			}
			current, added := NewDPUDevice("node-1", "0"), NewDPUDevice("node-1", "2")
			current.RDMACharDevices = []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs8"}
			added.RDMACharDevices = []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs2"}
			discovery.devices = []*DPUDevice{current, added}
			writer := &fakeWriter{}
			restarted := newTestDeviceMgr(t, discovery, testCheckpointStore(t, dir), writer, mode)
			wantPaths := []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs8"}
			if mode == dpu.ModeShared {
				wantPaths = []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs2", "/dev/infiniband/uverbs8"}
			}
			var gotPaths []string
			for _, node := range writer.written[claimSpecName("old")].Devices[0].ContainerEdits.DeviceNodes {
				gotPaths = append(gotPaths, node.HostPath)
			}
			if !reflect.DeepEqual(gotPaths, wantPaths) {
				t.Fatalf("restored CDI must use the current discovery snapshot: got=%v want=%v", gotPaths, wantPaths)
			}
			writes := writer.writeCalls
			if again, err := restarted.Prepare(ctx, oldClaim); err != nil || !reflect.DeepEqual(again, prepared) || writer.writeCalls != writes {
				t.Fatalf("repeated Prepare must reuse the saved identity without rewriting CDI: %v", err)
			}
			if _, err := restarted.Prepare(ctx, newDPUClaim("new", "2")); err != nil {
				t.Fatal(err)
			}
			wantNewPaths := []string{"/dev/infiniband/rdma_cm", "/dev/infiniband/uverbs2"}
			if mode == dpu.ModeShared {
				wantNewPaths = wantPaths
			}
			gotPaths = nil
			for _, node := range writer.written[claimSpecName("new")].Devices[0].ContainerEdits.DeviceNodes {
				gotPaths = append(gotPaths, node.HostPath)
			}
			if !reflect.DeepEqual(gotPaths, wantNewPaths) {
				t.Fatalf("new CDI must use the current mode: got=%v want=%v", gotPaths, wantNewPaths)
			}
			mixed, err := checkpoint.GlobalStore.Get("new")
			if err != nil {
				t.Fatal(err)
			}
			mixed.Devices[0].DeviceData[deviceDataMode] = []byte(`"` + otherMode + `"`)
			if err := checkpoint.GlobalStore.Put(mixed); err != nil {
				t.Fatal(err)
			}
			mixedWriter := &fakeWriter{}
			if manager, err := createTestDeviceMgr(t, discovery, checkpoint.GlobalStore, mixedWriter, mode); manager != nil || err == nil ||
				!strings.Contains(err.Error(), "mode mismatch") || mixedWriter.writeCalls != 0 || len(mixedWriter.deleteCalls) != 0 {
				t.Fatalf("mixed checkpoint modes must fail before any CDI changes: %v", err)
			}
		})
	}
}
