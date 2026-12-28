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

// Package cdi wraps CDI cache and spec file operations shared by devices.
package cdi

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"
)

// Writer exposes generic CDI spec operations to device code.
type Writer interface {
	// WriteSpec writes a named CDI spec.
	WriteSpec(name string, spec specs.Spec) error
	// DeleteSpec removes a named CDI spec idempotently.
	DeleteSpec(name string) error
}

const specDirectoryMode = 0o750

// CDIFileManager implements CDI operations through the CNCF CDI cache.
type CDIFileManager struct {
	cache *cdi.Cache
}

var _ Writer = (*CDIFileManager)(nil)

var (
	// CDIManager is the process-wide CDI writer, initialized before serving DRA requests.
	CDIManager     Writer
	managerOnce    sync.Once
	managerInitErr error
)

// InitCDIManager initializes the process-wide CDI manager once and returns its initialization error.
func InitCDIManager(specDir string) error {
	managerOnce.Do(func() {
		manager, err := NewCDIFileManager(specDir)
		managerInitErr = err
		if err == nil {
			CDIManager = manager
		}
	})
	return managerInitErr
}

// NewCDIFileManager creates a CDI cache backed by the configured spec directory.
func NewCDIFileManager(specDir string) (*CDIFileManager, error) {
	if specDir == "" {
		return nil, errors.New("CDI directory is required")
	}
	if err := os.MkdirAll(specDir, specDirectoryMode); err != nil {
		return nil, fmt.Errorf("create CDI directory: %w", err)
	}
	cache, err := cdi.NewCache(cdi.WithSpecDirs(specDir))
	if err != nil {
		return nil, fmt.Errorf("create CDI cache: %w", err)
	}
	return &CDIFileManager{cache: cache}, nil
}

// WriteSpec writes one CDI spec through the external CDI library.
func (m *CDIFileManager) WriteSpec(name string, spec specs.Spec) error {
	if !validArtifactName(name) {
		return fmt.Errorf("invalid CDI spec name %q", name)
	}
	return m.cache.WriteSpec(&spec, name)
}

// DeleteSpec removes one CDI spec. Missing specs are valid.
func (m *CDIFileManager) DeleteSpec(name string) error {
	if !validArtifactName(name) {
		return fmt.Errorf("invalid CDI spec name %q", name)
	}
	return m.cache.RemoveSpec(name)
}

func validArtifactName(name string) bool {
	return name != "" && name != "." && filepath.Base(name) == name && !strings.Contains(name, "..")
}
