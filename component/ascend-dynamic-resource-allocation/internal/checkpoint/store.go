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
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"

	"k8s.io/kubernetes/pkg/kubelet/checkpointmanager"
	"k8s.io/kubernetes/pkg/kubelet/checkpointmanager/checksum"
	"k8s.io/kubernetes/pkg/kubelet/checkpointmanager/errors"

	"ascend-common/common-utils/hwlog"
)

const (
	checkpointFileName = "checkpoint.json"
	// CheckpointVersion is the supported on-disk checkpoint data format version.
	CheckpointVersion = 1
)

type checkpointFile struct {
	Checksum checksum.Checksum     `json:"checksum"`
	Version  int                   `json:"version"`
	Claims   map[string]ClaimState `json:"claims,omitempty"`
}

// CheckpointStore persists all claims in one kubelet-compatible checkpoint.
type CheckpointStore struct {
	mu       sync.Mutex
	manager  checkpointmanager.CheckpointManager
	fileName string
	data     checkpointFile
	dirty    bool
}

var _ Store = (*CheckpointStore)(nil)

var (
	// GlobalStore is the process-wide prepared-claim store, initialized before serving DRA requests.
	GlobalStore  Store
	storeOnce    sync.Once
	storeInitErr error
)

// InitStore initializes the process-wide checkpoint store once and returns its initialization error.
func InitStore(dir, fileName string) error {
	storeOnce.Do(func() {
		store, err := NewCheckpointStore(dir, fileName)
		storeInitErr = err
		if err == nil {
			GlobalStore = store
		}
	})
	return storeInitErr
}

// NewCheckpointStore creates or loads the claim ownership checkpoint. An empty
// file name uses the original checkpoint.json default.
func NewCheckpointStore(dir, fileName string) (*CheckpointStore, error) {
	if fileName == "" {
		fileName = checkpointFileName
	}
	checkpointPath := filepath.Join(dir, fileName)
	hwlog.RunLog.Infof("loading checkpoint: file=%s", checkpointPath)
	manager, err := checkpointmanager.NewCheckpointManager(dir)
	if err != nil {
		return nil, fmt.Errorf("create checkpoint manager: %w", err)
	}
	store := &CheckpointStore{
		manager:  manager,
		fileName: fileName,
		data: checkpointFile{
			Version: CheckpointVersion,
			Claims:  make(map[string]ClaimState),
		},
	}
	var loaded checkpointFile
	err = manager.GetCheckpoint(fileName, &loaded)
	switch {
	case err == errors.ErrCheckpointNotFound:
		if err := manager.CreateCheckpoint(fileName, &store.data); err != nil {
			return nil, fmt.Errorf("create checkpoint: %w", err)
		}
		hwlog.RunLog.Infof("checkpoint not found, created empty checkpoint: file=%s", checkpointPath)
	case err != nil:
		return nil, fmt.Errorf("load checkpoint: %w", err)
	default:
		if loaded.Version != CheckpointVersion {
			return nil, fmt.Errorf("unsupported checkpoint version %d", loaded.Version)
		}
		if loaded.Claims == nil {
			loaded.Claims = make(map[string]ClaimState)
		}
		store.data = loaded
	}
	hwlog.RunLog.Infof("checkpoint ready: file=%s, version=%d, claims=%d",
		checkpointPath, store.data.Version, len(store.data.Claims))
	return store, nil
}

// Get returns a copy of one claim's in-memory prepared state.
func (s *CheckpointStore) Get(claimUID string) (*ClaimState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.data.Claims[claimUID]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneClaimState(&state), nil
}

// List returns copies of all in-memory prepared claims.
func (s *CheckpointStore) List() []*ClaimState {
	s.mu.Lock()
	defer s.mu.Unlock()
	states := make([]*ClaimState, 0, len(s.data.Claims))
	for _, state := range s.data.Claims {
		states = append(states, cloneClaimState(&state))
	}
	return states
}

// Put validates state, updates memory, then persists the complete checkpoint.
// Persistence failures wrap ErrPersistence and retain memory for later retries.
func (s *CheckpointStore) Put(state *ClaimState) error {
	if state == nil || state.ClaimUID == "" {
		return fmt.Errorf("claim state and claim UID are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := cloneCheckpoint(&s.data)
	next.Claims[state.ClaimUID] = *cloneClaimState(state)
	s.data = *next
	if err := s.persistLocked(&s.data); err != nil {
		return fmt.Errorf("%w: %w", ErrPersistence, err)
	}
	return nil
}

// Delete persists a claim's removal before committing the in-memory change.
func (s *CheckpointStore) Delete(claimUID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data.Claims[claimUID]; !exists {
		if !s.dirty {
			return nil
		}
		if err := s.persistLocked(&s.data); err != nil {
			return fmt.Errorf("write checkpoint: %w", err)
		}
		return nil
	}
	next := cloneCheckpoint(&s.data)
	delete(next.Claims, claimUID)
	if err := s.persistLocked(next); err != nil {
		return fmt.Errorf("write checkpoint: %w", err)
	}
	s.data = *next
	return nil
}

func (s *CheckpointStore) persistLocked(data *checkpointFile) error {
	fileName := s.fileName
	if fileName == "" {
		fileName = checkpointFileName
		s.fileName = fileName
	}
	err := s.manager.CreateCheckpoint(fileName, data)
	if err == nil {
		s.dirty = false
		return nil
	}
	s.dirty = true
	hwlog.RunLog.Errorf("write checkpoint failed, keep memory state and retry on next change: %v", err)
	return err
}

// MarshalCheckpoint encodes checkpoint data with its calculated checksum.
func (c *checkpointFile) MarshalCheckpoint() ([]byte, error) {
	c.Checksum = 0
	data, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	c.Checksum = checksum.New(data)
	return json.Marshal(c)
}

// UnmarshalCheckpoint decodes checkpoint JSON; checksum verification is separate.
func (c *checkpointFile) UnmarshalCheckpoint(data []byte) error {
	return json.Unmarshal(data, c)
}

// VerifyChecksum validates the payload while excluding the checksum field itself.
func (c *checkpointFile) VerifyChecksum() error {
	stored := c.Checksum
	c.Checksum = 0
	defer func() {
		c.Checksum = stored
	}()
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return stored.Verify(data)
}

func cloneCheckpoint(in *checkpointFile) *checkpointFile {
	out := &checkpointFile{
		Checksum: in.Checksum,
		Version:  in.Version,
		Claims:   make(map[string]ClaimState, len(in.Claims)),
	}
	for uid, state := range in.Claims {
		out.Claims[uid] = *cloneClaimState(&state)
	}
	return out
}
