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

package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"

	"ascend-dynamic-resource-allocation/internal/flags"
)

func TestVersionReportsBuildMetadataWithoutDeviceConfiguration(t *testing.T) {
	withFreshFlagSet(t)
	args, stdout := os.Args, os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Args = args; os.Stdout = stdout; reader.Close(); writer.Close() })
	os.Args = []string{"dpu-kubelet-plugin", "--version"}
	os.Stdout = writer
	if err := run(context.Background()); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	os.Stdout = stdout
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"version=", "commit=", "branch=", "os=", "arch=", "goVersion="} {
		if !strings.Contains(string(output), key) {
			t.Fatalf("missing %s in %q", key, output)
		}
	}
}

func TestRunStopsOnLoggerInitializationFailure(t *testing.T) {
	withFreshFlagSet(t)
	args := os.Args
	os.Args = []string{"dpu-kubelet-plugin"}
	t.Cleanup(func() { os.Args = args })
	failure := errors.New("logger initialization failed")
	patches := gomonkey.ApplyFuncReturn((*flags.HWLoggingConfig).InitLogModule, failure)
	defer patches.Reset()
	if err := run(context.Background()); !errors.Is(err, failure) {
		t.Fatalf("startup must stop on logger initialization failure: %v", err)
	}
}

func withFreshFlagSet(t *testing.T) {
	t.Helper()
	original := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet(t.Name(), flag.ContinueOnError)
	t.Cleanup(func() { flag.CommandLine = original })
}
