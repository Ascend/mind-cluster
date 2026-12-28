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

package cdi

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"tags.cncf.io/container-device-interface/specs-go"
)

func TestCDIManagerSingleton(t *testing.T) {
	t.Cleanup(func() { CDIManager = nil; managerOnce = sync.Once{}; managerInitErr = nil })
	if err := InitCDIManager(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	first := CDIManager
	if err := InitCDIManager(""); err != nil || CDIManager != first {
		t.Fatalf("CDI manager must be initialized only once: %v", err)
	}
}

func TestCDIFileManagerWrapsCDISpec(t *testing.T) {
	root := t.TempDir()
	manager, err := NewCDIFileManager(filepath.Join(root, "cdi"))
	if err != nil {
		t.Fatal(err)
	}
	spec := specs.Spec{
		Version: specs.CurrentVersion,
		Kind:    "dpu.huawei.com/hca",
		Devices: []specs.Device{{
			Name: "dpu-0",
			ContainerEdits: specs.ContainerEdits{
				DeviceNodes: []*specs.DeviceNode{{
					Path:        "/dev/infiniband/uverbs7",
					HostPath:    "/dev/infiniband/uverbs7",
					Permissions: "rwm",
				}},
			},
		}},
	}
	if err := manager.WriteSpec("dpu-test.yaml", spec); err != nil {
		t.Fatal(err)
	}
	sibling, err := os.Create(filepath.Join(root, "cdi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sibling.Close(); err != nil {
		t.Fatal(err)
	}
	for _, operation := range []struct {
		name string
		run  func() error
	}{
		{"write", func() error { return manager.WriteSpec(".", spec) }},
		{"delete", func() error { return manager.DeleteSpec(".") }},
	} {
		if err := operation.run(); err == nil {
			t.Errorf("%s must reject a dot artifact name", operation.name)
		}
		if info, err := os.Stat(sibling.Name()); err != nil || info.Size() != 0 {
			t.Errorf("%s changed the sibling file outside the CDI directory: %v", operation.name, err)
		}
	}
	if err := manager.DeleteSpec("dpu-test.yaml"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "cdi", "dpu-test.yaml")); !os.IsNotExist(err) {
		t.Fatalf("CDI spec must be absent after deletion: %v", err)
	}
	if err := manager.DeleteSpec("dpu-test.yaml"); err != nil {
		t.Fatalf("deleting an absent CDI spec must succeed: %v", err)
	}
}

func TestCDIFileManagerValidation(t *testing.T) {
	root := t.TempDir()
	if _, err := NewCDIFileManager(""); err == nil {
		t.Fatal("empty CDI root must fail")
	}

	blockingFile, err := os.CreateTemp(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := blockingFile.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCDIFileManager(blockingFile.Name()); err == nil {
		t.Fatal("non-directory CDI root must fail")
	}

	manager, err := NewCDIFileManager(filepath.Join(root, "cdi"))
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.WriteSpec("../escape.json", specs.Spec{}); err == nil {
		t.Fatal("path traversal in spec name must fail")
	}
	if err := manager.DeleteSpec(""); err == nil {
		t.Fatal("empty spec name must fail")
	}
}
