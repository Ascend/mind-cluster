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

package checkpoint

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"ascend-common/common-utils/hwlog"
	"k8s.io/kubernetes/pkg/kubelet/checkpointmanager"
)

const testDPUCheckpointFile = "dpu-checkpoint.json"

func TestMain(m *testing.M) {
	if err := hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background()); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestCheckpointStoreSingleton(t *testing.T) {
	t.Cleanup(func() { GlobalStore = nil; storeOnce = sync.Once{}; storeInitErr = nil })
	if err := InitStore(t.TempDir(), testDPUCheckpointFile); err != nil {
		t.Fatal(err)
	}
	first := GlobalStore
	if err := InitStore("", ""); err != nil || GlobalStore != first {
		t.Fatalf("checkpoint store must be initialized only once: %v", err)
	}
}

type failingCheckpointManager struct {
	writeErr error
	writes   int
}

func (m *failingCheckpointManager) CreateCheckpoint(string, checkpointmanager.Checkpoint) error {
	m.writes++
	return m.writeErr
}

func (*failingCheckpointManager) GetCheckpoint(string, checkpointmanager.Checkpoint) error {
	return errors.New("not implemented")
}

func (*failingCheckpointManager) RemoveCheckpoint(string) error {
	return nil
}

func (*failingCheckpointManager) ListCheckpoints() ([]string, error) {
	return nil, nil
}

func TestCheckpointStoreSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	store, err := NewCheckpointStore(dir, testDPUCheckpointFile)
	if err != nil {
		t.Fatal(err)
	}
	expected := &ClaimState{
		ClaimUID: "claim-1",
		Devices: []ClaimDevice{{
			Request:      "device",
			DriverName:   "example.com/device",
			PoolName:     "node-1",
			DeviceName:   "device-0",
			CDIDeviceIDs: []string{"example.com/device=claim-1"},
			DeviceData: map[string]json.RawMessage{
				"dynamicVNPU": json.RawMessage("true"),
				"logicID":     json.RawMessage("1"),
				"vDevID":      json.RawMessage("7"),
			},
		}},
	}
	if err := store.Put(expected); err != nil {
		t.Fatal(err)
	}
	expected.Devices[0].DeviceData["logicID"][0] = '9'
	cached, err := store.Get(expected.ClaimUID)
	if err != nil {
		t.Fatal(err)
	}
	cached.Devices[0].DeviceData["logicID"][0] = '9'
	delete(cached.Devices[0].DeviceData, "logicID")
	states := store.List()
	if len(states) != 1 || string(states[0].Devices[0].DeviceData["logicID"]) != "1" {
		t.Fatalf("device data must be copied independently: %+v", states)
	}

	reloaded, err := NewCheckpointStore(dir, testDPUCheckpointFile)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := reloaded.Get(expected.ClaimUID)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Devices[0].DeviceName != expected.Devices[0].DeviceName ||
		string(actual.Devices[0].DeviceData["dynamicVNPU"]) != "true" ||
		string(actual.Devices[0].DeviceData["logicID"]) != "1" ||
		string(actual.Devices[0].DeviceData["vDevID"]) != "7" {
		t.Fatalf("unexpected reloaded state: %+v", actual)
	}
	if err := reloaded.Delete(expected.ClaimUID); err != nil {
		t.Fatal(err)
	}
	if _, err := reloaded.Get(expected.ClaimUID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCheckpointStoreValidationAndList(t *testing.T) {
	store, err := NewCheckpointStore(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(nil); err == nil || errors.Is(err, ErrPersistence) {
		t.Fatal("nil state must return a validation error")
	}
	if err := store.Put(&ClaimState{}); err == nil || errors.Is(err, ErrPersistence) {
		t.Fatal("empty claim UID must return a validation error")
	}
	if states := store.List(); len(states) != 0 {
		t.Fatalf("empty store must list no states: states=%v", states)
	}
	if err := store.Delete("missing"); err != nil {
		t.Fatalf("deleting a missing claim must be a no-op: %v", err)
	}

	first := &ClaimState{
		ClaimUID: "claim-1",
		Devices:  []ClaimDevice{{DeviceName: "device-0"}},
	}
	second := &ClaimState{
		ClaimUID: "claim-2",
		Devices:  []ClaimDevice{{DeviceName: "device-1"}},
	}
	if err := store.Put(first); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(second); err != nil {
		t.Fatal(err)
	}
	states := store.List()
	if len(states) != 2 {
		t.Fatalf("unexpected stored states: states=%v", states)
	}
	for _, state := range states {
		state.Devices[0].DeviceName = "mutated"
	}
	states = store.List()
	for _, state := range states {
		if state.Devices[0].DeviceName == "mutated" {
			t.Fatal("List must return cloned states")
		}
	}
}

func TestNewCheckpointStoreRejectsInvalidCheckpoint(t *testing.T) {
	unsupportedDir := t.TempDir()
	manager, err := checkpointmanager.NewCheckpointManager(unsupportedDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.CreateCheckpoint(testDPUCheckpointFile, &checkpointFile{
		Version: CheckpointVersion + 1,
		Claims:  map[string]ClaimState{},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCheckpointStore(unsupportedDir, testDPUCheckpointFile); err == nil {
		t.Fatal("unsupported checkpoint version must fail")
	}

	corruptDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(corruptDir, testDPUCheckpointFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCheckpointStore(corruptDir, testDPUCheckpointFile); err == nil {
		t.Fatal("corrupt checkpoint must fail")
	}
}

func TestCheckpointChecksum(t *testing.T) {
	original := &checkpointFile{
		Version: CheckpointVersion,
		Claims: map[string]ClaimState{
			"claim-1": {ClaimUID: "claim-1"},
		},
	}
	raw, err := original.MarshalCheckpoint()
	if err != nil {
		t.Fatal(err)
	}
	var decoded checkpointFile
	if err := decoded.UnmarshalCheckpoint(raw); err != nil {
		t.Fatal(err)
	}
	if err := decoded.VerifyChecksum(); err != nil {
		t.Fatal(err)
	}
	decoded.Version++
	if err := decoded.VerifyChecksum(); err == nil {
		t.Fatal("modified checkpoint must fail checksum verification")
	}
}

func TestCheckpointStoreKeepsMemoryStateOnWriteFailure(t *testing.T) {
	manager := &failingCheckpointManager{writeErr: errors.New("disk full")}
	store := &CheckpointStore{
		manager:  manager,
		fileName: checkpointFileName,
		data: checkpointFile{
			Version: CheckpointVersion,
			Claims:  map[string]ClaimState{},
		},
	}
	if err := store.Put(&ClaimState{ClaimUID: "claim-1"}); !errors.Is(err, ErrPersistence) || !errors.Is(err, manager.writeErr) || !store.dirty {
		t.Fatalf("write failure must be returned and retained for retry: %v", err)
	}
	if _, err := store.Get("claim-1"); err != nil {
		t.Fatalf("failed persistence should remain visible in memory: %v", err)
	}

	manager.writeErr = nil
	if err := store.Put(&ClaimState{ClaimUID: "claim-2"}); err != nil {
		t.Fatal(err)
	}
	if manager.writes != 2 || store.dirty {
		t.Fatalf("next mutation should retry persistence and clear dirty state, writes=%d", manager.writes)
	}

	manager.writeErr = errors.New("disk full again")
	if err := store.Delete("claim-1"); err == nil {
		t.Fatal("Unprepare checkpoint cleanup failure must be returned for retry")
	}
	if _, err := store.Get("claim-1"); err != nil {
		t.Fatalf("failed delete must retain the claim in memory, got %v", err)
	}
	manager.writeErr = nil
	if err := store.Delete("claim-1"); err != nil {
		t.Fatalf("repeated delete should persist the removal: %v", err)
	}
	if _, err := store.Get("claim-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("successful delete must remove the claim from memory, got %v", err)
	}
}
