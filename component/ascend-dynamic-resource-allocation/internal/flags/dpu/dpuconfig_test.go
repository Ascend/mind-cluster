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
	"flag"
	"testing"

	"ascend-common/common-utils/hwlog"
	"ascend-dynamic-resource-allocation/internal/flags"
)

func TestDPUDriverConfigHealthzDefaults(t *testing.T) {
	t.Setenv("NODE_NAME", "node-a")
	config := NewDPUDriverConfig()
	if config.HealthzConfig == nil {
		t.Fatal("healthz config must not be nil")
	}
	if config.HealthzConfig.EnableHealthz {
		t.Fatal("healthz must be disabled by default")
	}
	if config.HealthzConfig.HealthzAddress != "11251" {
		t.Fatalf("unexpected default healthz address: %s", config.HealthzConfig.HealthzAddress)
	}
	if config.Mode != ModeShared {
		t.Fatalf("DPU mode must default to shared: %s", config.Mode)
	}
	if config.BusType != BusTypeUB {
		t.Fatalf("DPU discovery must default to UB: %s", config.BusType)
	}
}

func TestDPUDriverConfigExclusiveMode(t *testing.T) {
	t.Setenv("NODE_NAME", "node-a")
	withFreshFlagSet(t)
	config := NewDPUDriverConfig()
	config.RegisterFlags()
	if err := flag.CommandLine.Parse([]string{"--" + DPUModeFlag + "=" + ModeExclusive, "--" + DPUBusTypeFlag + "=" + BusTypeUB}); err != nil {
		t.Fatal(err)
	}
	if config.Mode != ModeExclusive {
		t.Fatal("exclusive mode flag was not applied")
	}
	if err := config.Validate(); err != nil {
		t.Fatal(err)
	}
	config.Mode = "invalid"
	if err := config.Validate(); err == nil {
		t.Fatal("unknown DPU mode must be rejected")
	}
	config.Mode = ModeShared
	for _, bus := range []string{BusTypePCIe, "unknown"} {
		config.BusType = bus
		if err := config.Validate(); err == nil {
			t.Fatalf("unimplemented discovery bus must be rejected before startup: %s", bus)
		}
	}
}

func TestDPUDriverConfigHealthzFlags(t *testing.T) {
	t.Setenv("NODE_NAME", "node-a")
	withFreshFlagSet(t)
	config := NewDPUDriverConfig()
	config.RegisterFlags()
	if err := flag.CommandLine.Parse([]string{
		"--enable-healthz=true",
		"--healthz-address=11259",
		"--tls-cert-file=/tmp/cert.pem",
		"--tls-private-key-file=/tmp/key.pem",
	}); err != nil {
		t.Fatal(err)
	}
	if !config.HealthzConfig.EnableHealthz ||
		config.HealthzConfig.HealthzAddress != "11259" ||
		config.HealthzConfig.TLSCertFile != "/tmp/cert.pem" ||
		config.HealthzConfig.TLSPrivateKeyFile != "/tmp/key.pem" {
		t.Fatalf("healthz flags were not applied: %+v", config.HealthzConfig)
	}
}

func TestDPUDriverConfigKeepsSysfsDefaultAndLoggingFlags(t *testing.T) {
	if err := hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NODE_NAME", "node-a")
	withFreshFlagSet(t)
	config := NewDPUDriverConfig()
	config.ResourcePublishJitterSeconds = 0
	config.RegisterFlags()
	if err := flag.CommandLine.Parse(nil); err != nil {
		t.Fatal(err)
	}
	if config.DPUSysfsRoot != "/sys/bus/ub/devices" {
		t.Fatalf("lost default: %s", config.DPUSysfsRoot)
	}
	if config.ResourcePublishAttempts != flags.DefaultResourcePublishAttempts {
		t.Fatalf("unexpected publication attempts default: %d", config.ResourcePublishAttempts)
	}
	if config.ResourcePublishJitterSeconds != flags.DefaultResourcePublishJitterSeconds {
		t.Fatalf("unexpected publication jitter default: %d", config.ResourcePublishJitterSeconds)
	}
	if err := config.Validate(); err != nil {
		t.Fatal(err)
	}
	if flag.Lookup("logFile").Value.String() != defaultLogFile {
		t.Fatal("DPU log file default not registered")
	}
	if flag.Lookup("logLevel").Value.String() != "0" {
		t.Fatal("log level default not registered")
	}
	config = NewDPUDriverConfig()
	config.DPUSysfsRoot = "/custom/ub"
	withFreshFlagSet(t)
	config.RegisterFlags()
	if err := flag.CommandLine.Parse([]string{"--logFile=/tmp/dpu.log", "--logLevel=1", "--resource-publish-attempts=5", "--resource-publish-jitter-seconds=30"}); err != nil {
		t.Fatal(err)
	}
	if config.DPUSysfsRoot != "/custom/ub" {
		t.Fatal("configured root overwritten")
	}
	if flag.Lookup("logFile").Value.String() != "/tmp/dpu.log" {
		t.Fatal("log file override ignored")
	}
	if flag.Lookup("logLevel").Value.String() != "1" {
		t.Fatal("log level override ignored")
	}
	if config.ResourcePublishAttempts != 5 {
		t.Fatal("publication attempts override ignored")
	}
	if config.ResourcePublishJitterSeconds != 30 {
		t.Fatal("publication jitter override ignored")
	}
	if err := flag.CommandLine.Parse([]string{"--resource-publish-jitter-seconds=0"}); err != nil {
		t.Fatal(err)
	}
	if config.ResourcePublishJitterSeconds != 0 {
		t.Fatal("explicit zero must disable publication jitter")
	}
	config.ResourcePublishAttempts = 0
	if err := config.Validate(); err == nil {
		t.Fatal("zero publication attempts must be rejected")
	}
	config.ResourcePublishAttempts = flags.DefaultResourcePublishAttempts
	for _, seconds := range []int{-1, 0, 30, 31} {
		config.ResourcePublishJitterSeconds = seconds
		err := config.Validate()
		invalid := seconds < 0 || seconds > flags.MaxResourcePublishJitterSeconds
		want := seconds
		if invalid {
			want = flags.DefaultResourcePublishJitterSeconds
		}
		if err != nil || config.ResourcePublishJitterSeconds != want {
			t.Fatalf("unexpected jitter validation for %d seconds: %v", seconds, err)
		}
	}
}

func withFreshFlagSet(t *testing.T) {
	t.Helper()
	original := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet(t.Name(), flag.ContinueOnError)
	t.Cleanup(func() {
		flag.CommandLine = original
	})
}
