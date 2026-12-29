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
	"flag"
	"fmt"
	"os"

	"ascend-common/common-utils/healthz"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"

	"ascend-dynamic-resource-allocation/internal/flags"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

const (
	// DefaultDriverName is the supported DPU driver name shared by configuration and devices.
	DefaultDriverName = "dpu.huawei.com"
	defaultLogFile    = "/var/log/mindx-dl/ascend-dra/dpu-kubelet-plugin.log"
	ubPath            = "/sys/bus/ub/devices"
	// CDIPath is the default directory for generated DPU CDI specifications.
	CDIPath = consts.DefaultCDIRoot
	// DPUSysfsRootFlag names the DPU inventory path option.
	DPUSysfsRootFlag = "dpu-sysfs-root"
	// CDIRootFlag names the CDI spec directory option.
	CDIRootFlag = "cdi-root"
	// DPUModeFlag selects shared-pool or per-device CDI injection.
	DPUModeFlag = "dpu-mode"
	// DPUBusTypeFlag selects the discovery implementation explicitly.
	DPUBusTypeFlag = "dpu-bus-type"
	// BusTypeUB identifies the currently supported UB discovery implementation.
	BusTypeUB = "ub"
	// BusTypePCIe reserves the PCIe discovery selector for a future implementation.
	BusTypePCIe = "pcie"
	// ModeShared injects the complete discovered RDMA pool into each claim.
	ModeShared = "shared"
	// ModeExclusive injects only the RDMA nodes of allocated physical devices.
	ModeExclusive = "exclusive"
)

// DPUDriverConfig configures the DPU DRA driver and its device manager.
type DPUDriverConfig struct {
	flags.PluginConfig
	HWLogConfig  flags.HWLoggingConfig
	DPUSysfsRoot string
	CDIRoot      string
	Mode         string
	BusType      string
	Version      bool
}

// NewDPUDriverConfig returns kubelet-aligned defaults.
func NewDPUDriverConfig() *DPUDriverConfig {
	healthzConfig := healthz.NewConfig()
	healthzConfig.EnableHealthz = false
	return &DPUDriverConfig{
		PluginConfig: flags.PluginConfig{
			DriverName:                    DefaultDriverName,
			NodeName:                      os.Getenv("NODE_NAME"),
			KubeletRegistrarDirectoryPath: kubeletplugin.KubeletRegistryDir,
			KubeletPluginsDirectoryPath:   kubeletplugin.KubeletPluginsDir,
			ResourcePublishAttempts:       flags.DefaultResourcePublishAttempts,
			ResourcePublishJitterSeconds:  flags.DefaultResourcePublishJitterSeconds,
			KubeClient: flags.KubeClientConfig{
				KubeAPIQPS:   5,
				KubeAPIBurst: 10,
			},
			HealthzConfig: healthzConfig,
		},
		DPUSysfsRoot: ubPath,
		CDIRoot:      CDIPath,
		Mode:         ModeShared,
		BusType:      BusTypeUB,
	}
}

// RegisterFlags binds DPU driver flags.
func (c *DPUDriverConfig) RegisterFlags() {
	flag.BoolVar(&c.Version, "version", false, "show application version")
	flag.StringVar(&c.DPUSysfsRoot, DPUSysfsRootFlag, c.DPUSysfsRoot, "host sysfs inventory path for the selected DPU bus")
	flag.StringVar(&c.CDIRoot, CDIRootFlag, c.CDIRoot, "CDI spec directory")
	flag.StringVar(&c.Mode, DPUModeFlag, c.Mode, "DPU allocation mode: shared or exclusive")
	flag.StringVar(&c.BusType, DPUBusTypeFlag, c.BusType, "DPU discovery bus: ub; pcie is reserved and not implemented")
	c.PluginConfig.RegisterFlags()
	c.HWLogConfig.RegisterFlags(defaultLogFile)
}

// Validate checks required settings.
func (c *DPUDriverConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("DPU driver config is required")
	}
	if err := c.PluginConfig.Validate(); err != nil {
		return err
	}
	if c.DPUSysfsRoot == "" {
		return fmt.Errorf("--%s is required", DPUSysfsRootFlag)
	}
	if c.CDIRoot == "" {
		return fmt.Errorf("--%s is required", CDIRootFlag)
	}
	if c.Mode != ModeShared && c.Mode != ModeExclusive {
		return fmt.Errorf("--%s must be %q or %q", DPUModeFlag, ModeShared, ModeExclusive)
	}
	if c.BusType != BusTypeUB {
		return fmt.Errorf("--%s=%q is not supported: only %q discovery is implemented", DPUBusTypeFlag, c.BusType, BusTypeUB)
	}
	return nil
}
