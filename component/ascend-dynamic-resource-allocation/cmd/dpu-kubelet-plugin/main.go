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
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ascend-common/common-utils/version"
	"ascend-dynamic-resource-allocation/internal/cdi"
	"ascend-dynamic-resource-allocation/internal/checkpoint"
	"ascend-dynamic-resource-allocation/internal/device/dpu"
	"ascend-dynamic-resource-allocation/internal/driver"
	dpuFlags "ascend-dynamic-resource-allocation/internal/flags/dpu"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "dpu-kubelet-plugin: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	config := dpuFlags.NewDPUDriverConfig()
	config.RegisterFlags()
	flag.Parse()
	if config.Version {
		info := version.Get()
		fmt.Printf("version=%s commit=%s branch=%s os=%s arch=%s goVersion=%s\n",
			info.Version, info.GitCommit, info.GitBranch, info.BuildOS, info.BuildArch, info.GoVersion)
		return nil
	}
	if err := config.HWLogConfig.InitLogModule(ctx); err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}
	if err := config.Validate(); err != nil {
		return err
	}
	if err := checkpoint.InitStore(config.CheckpointPath(), "dpu-checkpoint.json"); err != nil {
		return fmt.Errorf("initialize DPU checkpoint store: %w", err)
	}
	if err := cdi.InitCDIManager(config.CDIRoot); err != nil {
		return fmt.Errorf("initialize DPU CDI manager: %w", err)
	}
	if err := config.HealthzConfig.Serve(ctx); err != nil {
		return fmt.Errorf("start DPU healthz server: %w", err)
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(context.Canceled)
	deviceMgr, err := dpu.NewDPUDeviceMgr(ctx, config)
	if err != nil {
		return fmt.Errorf("create DPU DeviceMgr: %w", err)
	}
	driverBase, err := driver.NewDriverBase(
		&config.PluginConfig,
		cancel,
		deviceMgr,
	)
	if err != nil {
		return fmt.Errorf("create DriverBase: %w", err)
	}
	defer driverBase.Stop()
	if err := driverBase.Start(ctx); err != nil {
		return fmt.Errorf("start DriverBase: %w", err)
	}

	<-ctx.Done()
	if err := context.Cause(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
