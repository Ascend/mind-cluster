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

package flags

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"ascend-common/common-utils/healthz"
	"ascend-common/common-utils/hwlog"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

const (
	// DefaultResourcePublishAttempts includes the initial ResourceSlice publication attempt.
	DefaultResourcePublishAttempts = 3
	// DefaultResourcePublishJitterSeconds is the default upper bound of the publication delay.
	DefaultResourcePublishJitterSeconds = 3
	// MaxResourcePublishJitterSeconds limits the configured publication delay to 30 seconds.
	MaxResourcePublishJitterSeconds = 30
)

// PluginConfig contains settings shared by DRA driver implementations.
type PluginConfig struct {
	DriverName                    string
	NodeName                      string
	KubeletRegistrarDirectoryPath string
	KubeletPluginsDirectoryPath   string
	ResourcePublishAttempts       int
	ResourcePublishJitterSeconds  int
	KubeClient                    KubeClientConfig
	HealthzConfig                 *healthz.Config
}

// RegisterFlags registers common DRA plugin settings.
func (c *PluginConfig) RegisterFlags() {
	flag.StringVar(&c.KubeletRegistrarDirectoryPath, "kubelet-registrar-directory-path",
		c.KubeletRegistrarDirectoryPath, "kubelet plugin registration directory")
	flag.StringVar(&c.KubeletPluginsDirectoryPath, "kubelet-plugins-directory-path",
		c.KubeletPluginsDirectoryPath, "kubelet plugin data directory")
	flag.IntVar(&c.ResourcePublishAttempts, "resource-publish-attempts", DefaultResourcePublishAttempts,
		"maximum ResourceSlice publication attempts, including the initial attempt (must be positive)")
	flag.IntVar(&c.ResourcePublishJitterSeconds, "resource-publish-jitter-seconds", DefaultResourcePublishJitterSeconds,
		"maximum random delay before each ResourceSlice publication attempt, in seconds (0-30; 0 disables jitter)")
	c.KubeClient.RegisterFlags()
	c.HealthzConfig = healthz.RegisterFlags()
}

// Validate checks common DRA plugin settings.
func (c *PluginConfig) Validate() error {
	if c.DriverName == "" {
		return fmt.Errorf("driver name is required")
	}
	if c.NodeName == "" {
		return fmt.Errorf("NODE_NAME is required")
	}
	if c.KubeletRegistrarDirectoryPath == "" {
		return fmt.Errorf("kubelet registrar directory is required")
	}
	if c.KubeletPluginsDirectoryPath == "" {
		return fmt.Errorf("kubelet plugins directory is required")
	}
	if c.ResourcePublishAttempts < 1 {
		return fmt.Errorf("resource-publish-attempts must be positive")
	}
	if c.ResourcePublishJitterSeconds < 0 || c.ResourcePublishJitterSeconds > MaxResourcePublishJitterSeconds {
		hwlog.RunLog.Warnf("invalid resource-publish-jitter-seconds=%d: must be between 0 and %d seconds; using default %d seconds",
			c.ResourcePublishJitterSeconds, MaxResourcePublishJitterSeconds, DefaultResourcePublishJitterSeconds)
		c.ResourcePublishJitterSeconds = DefaultResourcePublishJitterSeconds
	}
	return nil
}

// PrepareDirectories creates common kubelet plugin directories.
func (c *PluginConfig) PrepareDirectories() error {
	for _, dir := range []string{
		c.KubeletRegistrarDirectoryPath,
		c.KubeletPluginsDirectoryPath,
		c.DriverPluginPath(),
		c.CheckpointPath(),
	} {
		if err := os.MkdirAll(dir, consts.DefaultDirMode); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}
	return nil
}

// DriverPluginPath returns the per-driver kubelet plugin directory.
func (c *PluginConfig) DriverPluginPath() string {
	return filepath.Join(c.KubeletPluginsDirectoryPath, c.DriverName)
}

// CheckpointPath returns the per-driver checkpoint directory.
func (c *PluginConfig) CheckpointPath() string {
	return filepath.Join(c.DriverPluginPath(), "checkpoint")
}
