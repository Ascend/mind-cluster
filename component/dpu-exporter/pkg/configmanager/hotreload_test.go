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

package configmanager

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"huawei.com/dpu-exporter/utils/logger"
)

func init() {
	// Initialize logger to prevent nil pointer in logger.Infof during tests
	_ = logger.InitLogger()
}

func TestLoadConfigFromBytes(t *testing.T) {
	cfg := &Config{
		IntervalConfig: IntervalConfig{
			Hinicadm5CollectorInterval: 30,
			SysfsCollectorInterval:     25,
			DpuListRefreshInterval:     60,
		},
		MetricWhiteList: []string{"roce_err_ctr_*"},
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Ensure whitelist singleton is fresh for test
	whitelistOnce = sync.Once{}
	whitelistInstance = nil

	if err := LoadConfigFromBytes(data); err != nil {
		t.Fatal(err)
	}
	got := GetConfig()
	if got.Hinicadm5CollectorInterval != 30 {
		t.Errorf("interval = %d, want 30", got.Hinicadm5CollectorInterval)
	}
	if got.MetricWhiteList[0] != "roce_err_ctr_*" {
		t.Errorf("whitelist = %v, want [roce_err_ctr_*]", got.MetricWhiteList)
	}
}

func TestLoadConfigFromBytes_InvalidJSON(t *testing.T) {
	if err := LoadConfigFromBytes([]byte("not json")); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestShouldReload(t *testing.T) {
	configFilePath = filepath.Join(os.TempDir(), "test_config.json")
	defer func() { configFilePath = "" }()

	tests := []struct {
		name  string
		event fsnotify.Event
		want  bool
	}{
		{"write to config", fsnotify.Event{Name: configFilePath, Op: fsnotify.Write}, true},
		{"create config", fsnotify.Event{Name: configFilePath, Op: fsnotify.Create}, true},
		{"remove config", fsnotify.Event{Name: configFilePath, Op: fsnotify.Remove}, true},
		{"rename config", fsnotify.Event{Name: configFilePath, Op: fsnotify.Rename}, true},
		{"chmod config", fsnotify.Event{Name: configFilePath, Op: fsnotify.Chmod}, false},
		{"write other file", fsnotify.Event{Name: filepath.Join(os.TempDir(), "other.json"), Op: fsnotify.Write}, false},
	}
	for _, tt := range tests {
		if got := shouldReload(tt.event); got != tt.want {
			t.Errorf("shouldReload(%s) = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestDoReloadConfig covers the hot-reload flow: successful reload with hook
// invocation and subscriber notification, hash-based skip, file removal and
// invalid JSON handling.
func TestDoReloadConfig(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "config.json")

	configFilePath = fp
	defer func() { configFilePath = "" }()

	whitelistOnce = sync.Once{}
	whitelistInstance = nil

	writeCfg := func(interval int) {
		cfg := &Config{IntervalConfig: IntervalConfig{
			Hinicadm5CollectorInterval: interval,
			SysfsCollectorInterval:     25,
			DpuListRefreshInterval:     60,
		}}
		data, err := json.Marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fp, data, 0644); err != nil {
			t.Fatal(err)
		}
	}

	writeCfg(30)
	if err := LoadConfig(); err != nil {
		t.Fatalf("initial LoadConfig failed: %v", err)
	}

	hookCalls := 0
	RegisterReloadHook(func() { hookCalls++ })

	ch := SubscribeReload()
	defer UnsubscribeReload(ch)

	// 1. change file content → reload succeeds, hook + notification fire
	writeCfg(35)
	doReloadConfig()
	if got := GetConfig().Hinicadm5CollectorInterval; got != 35 {
		t.Errorf("interval after reload = %d, want 35", got)
	}
	if hookCalls != 1 {
		t.Errorf("reload hook called %d times, want 1", hookCalls)
	}
	select {
	case <-ch:
	default:
		t.Error("reload notification not sent to subscriber")
	}

	// 2. unchanged content → hash equal, reload skipped
	doReloadConfig()
	if hookCalls != 1 {
		t.Errorf("reload hook called %d times after no-op reload, want 1", hookCalls)
	}

	// 3. file removed → current config retained
	if err := os.Remove(fp); err != nil {
		t.Fatal(err)
	}
	doReloadConfig()
	if got := GetConfig().Hinicadm5CollectorInterval; got != 35 {
		t.Errorf("interval after file removal = %d, want 35 (config retained)", got)
	}

	// 4. invalid JSON → reload fails, current config retained
	if err := os.WriteFile(fp, []byte("not json"), 0644); err != nil {
		t.Fatal(err)
	}
	doReloadConfig()
	if got := GetConfig().Hinicadm5CollectorInterval; got != 35 {
		t.Errorf("interval after invalid JSON = %d, want 35 (config retained)", got)
	}
}

// TestDoReloadConfig_RetrySameBrokenContent verifies that a failed reload
// does not record the content hash, so rewriting the same broken content is
// retried instead of being skipped, and a later good config is applied.
func TestDoReloadConfig_RetrySameBrokenContent(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "config.json")

	configFilePath = fp
	defer func() { configFilePath = "" }()

	whitelistOnce = sync.Once{}
	whitelistInstance = nil

	hashContent := func(data []byte) string {
		h := sha256.Sum256(data)
		return fmt.Sprintf("%x", h[:])
	}

	// Load a good config first.
	good := []byte(`{"hinicadm5CollectorInterval":35,"sysfsCollectorInterval":25,"dpuListRefreshInterval":60}`)
	if err := os.WriteFile(fp, good, 0644); err != nil {
		t.Fatal(err)
	}
	if err := LoadConfig(); err != nil {
		t.Fatalf("initial LoadConfig failed: %v", err)
	}

	// Broken JSON: reload fails, config retained, hash NOT recorded.
	broken := []byte(`not json`)
	if err := os.WriteFile(fp, broken, 0644); err != nil {
		t.Fatal(err)
	}
	doReloadConfig()
	if lastConfigHash == hashContent(broken) {
		t.Fatal("failed reload recorded the content hash; rewriting the same broken content would be skipped")
	}
	if got := GetConfig().Hinicadm5CollectorInterval; got != 35 {
		t.Errorf("interval after failed reload = %d, want 35 (config retained)", got)
	}

	// Rewriting the same broken content must be retried, not skipped: with the
	// hash-until-success fix the hash still must not match afterwards.
	if err := os.WriteFile(fp, broken, 0644); err != nil {
		t.Fatal(err)
	}
	doReloadConfig()
	if lastConfigHash == hashContent(broken) {
		t.Fatal("second failed reload recorded the content hash; the retry was skipped")
	}

	// Fixing the content reloads successfully and records the hash.
	fixed := []byte(`{"hinicadm5CollectorInterval":42,"sysfsCollectorInterval":25,"dpuListRefreshInterval":60}`)
	if err := os.WriteFile(fp, fixed, 0644); err != nil {
		t.Fatal(err)
	}
	doReloadConfig()
	if got := GetConfig().Hinicadm5CollectorInterval; got != 42 {
		t.Fatalf("interval after good reload = %d, want 42", got)
	}
	if lastConfigHash != hashContent(fixed) {
		t.Error("successful reload did not record the content hash")
	}
}

// TestResolveConfigPath covers default path resolution and explicit override.
func TestResolveConfigPath(t *testing.T) {
	configFilePath = ""
	if got := resolveConfigPath(); got != defaultConfigFile {
		t.Errorf("resolveConfigPath() = %q, want %q", got, defaultConfigFile)
	}

	configFilePath = "/custom/config.json"
	defer func() { configFilePath = "" }()
	if got := resolveConfigPath(); got != "/custom/config.json" {
		t.Errorf("resolveConfigPath() = %q, want /custom/config.json", got)
	}
}

// TestNotifyConfigReload_ChannelFull verifies a full subscriber channel does
// not block notification (signal is dropped instead).
func TestNotifyConfigReload_ChannelFull(t *testing.T) {
	ch := SubscribeReload()
	defer UnsubscribeReload(ch)

	NotifyConfigReload() // fills the channel buffer
	NotifyConfigReload() // dropped, must not block

	select {
	case <-ch:
	default:
		t.Fatal("first reload signal missing")
	}
	select {
	case <-ch:
		t.Error("second reload signal should have been dropped")
	default:
		// ok
	}
}

func TestSubscribeAndNotifyReload(t *testing.T) {
	ch := SubscribeReload()
	defer UnsubscribeReload(ch)

	NotifyConfigReload()

	select {
	case <-ch:
		// ok
	case <-time.After(time.Second):
		t.Error("reload signal not received")
	}
}

func TestDrainReloadSignal(t *testing.T) {
	ch := make(chan struct{}, 2)
	ch <- struct{}{}
	ch <- struct{}{}
	DrainReloadSignal(ch) // should not block
}

func TestRegisterReloadHook(t *testing.T) {
	called := false
	RegisterReloadHook(func() { called = true })

	reloadHooksMu.Lock()
	hooks := make([]func(), len(reloadHooks))
	copy(hooks, reloadHooks)
	reloadHooksMu.Unlock()

	if len(hooks) == 0 {
		t.Error("expected at least one hook")
	}
	// Call the last registered hook
	hooks[len(hooks)-1]()
	if !called {
		t.Error("hook was not called")
	}
}

func TestStartHotReload_InvalidDir(t *testing.T) {
	configFilePath = "/nonexistent_dir/config.json"
	defer func() { configFilePath = "" }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	err := StartHotReload(ctx, &wg)
	if err == nil {
		t.Error("expected error for invalid directory")
	}
}

func TestLoadConfig_FileNotExist(t *testing.T) {
	configFilePath = filepath.Join(os.TempDir(), "nonexistent_dpu_config.json")
	defer func() { configFilePath = "" }()
	os.Remove(configFilePath)

	// Reset singleton state
	whitelistOnce = sync.Once{}
	whitelistInstance = nil

	// A missing config file is not fatal: LoadConfig detects it via os.Stat
	// and falls back to the built-in default configuration.
	if err := LoadConfig(); err != nil {
		t.Fatalf("LoadConfig should fall back to defaults for missing file: %v", err)
	}
	if GetConfig() == nil {
		t.Error("default config should be applied when config file is missing")
	}
}

func TestLoadConfig_ValidFile(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "config.json")
	cfgData, _ := json.Marshal(defaultConfig())
	if err := os.WriteFile(fp, cfgData, 0644); err != nil {
		t.Fatal(err)
	}

	configFilePath = fp
	defer func() { configFilePath = "" }()

	whitelistOnce = sync.Once{}
	whitelistInstance = nil

	if err := LoadConfig(); err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	cfg := GetConfig()
	if cfg == nil {
		t.Error("config should not be nil")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()
	if cfg.Hinicadm5CollectorInterval != DefaultHinicadm5IntervalSeconds {
		t.Errorf("default hinicadm5 interval = %d, want %d",
			cfg.Hinicadm5CollectorInterval, DefaultHinicadm5IntervalSeconds)
	}
}

func TestRdmaConfigDefaults(t *testing.T) {
	original := GetConfig()
	if original == nil {
		original = defaultConfig()
	}
	t.Cleanup(func() {
		configMu.Lock()
		currentConfig = original
		configMu.Unlock()
		original.IntervalConfig.Apply()
		GetWhitelist().LoadCustom(original.MetricWhiteList)
	})

	if cfg := defaultConfig(); cfg.RdmaCollectorInterval != DefaultRdmaIntervalSeconds {
		t.Errorf("default rdma interval = %d", cfg.RdmaCollectorInterval)
	}
	oldJSON := []byte(`{"hinicadm5CollectorInterval":30,"sysfsCollectorInterval":25,"dpuListRefreshInterval":60}`)
	if err := LoadConfigFromBytes(oldJSON); err != nil {
		t.Fatal(err)
	}
	if got := GetConfig().RdmaCollectorInterval; got != DefaultRdmaIntervalSeconds {
		t.Errorf("old config rdma interval = %d", got)
	}
	cfg := &Config{IntervalConfig: IntervalConfig{RdmaCollectorInterval: 35}}
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := LoadConfigFromBytes(data); err != nil {
		t.Fatal(err)
	}
	if got := GetConfig().RdmaCollectorInterval; got != 35 {
		t.Errorf("rdma interval = %d, want 35", got)
	}
}

func TestSetConfigFilePath(t *testing.T) {
	SetConfigFilePath("/custom/path")
	if configFilePath != "/custom/path" {
		t.Errorf("path = %q, want /custom/path", configFilePath)
	}
	configFilePath = ""
}

func TestValidateConfigPath_BoundaryEnforcement(t *testing.T) {
	// Set config file to /etc/dpu-exporter/config.json so configDir = /etc/dpu-exporter
	configFilePath = "/etc/dpu-exporter/config.json"
	defer func() { configFilePath = "" }()

	tests := []struct {
		path   string
		expect bool
	}{
		// Exact config dir
		{"/etc/dpu-exporter", true},
		// File inside config dir
		{"/etc/dpu-exporter/config.json", true},
		// Subdirectory inside config dir
		{"/etc/dpu-exporter/sub/config.json", true},
		// Sibling directory with shared prefix — must be rejected
		{"/etc/dpu-exporter-evil/config.json", false},
		{"/etc/dpu-exporter_backup/secret", false},
		// Completely different path
		{"/var/lib/other/config.json", false},
	}
	for _, tt := range tests {
		got := validateConfigPath(tt.path)
		if got != tt.expect {
			t.Errorf("validateConfigPath(%q) = %v, want %v", tt.path, got, tt.expect)
		}
	}
}
