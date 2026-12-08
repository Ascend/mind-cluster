/* Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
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

// main_test.go
// k8s-rdma-shared-dev-plugin main package unit tests.
//
// Notes:
//  1. Same package as main.go to access unexported functions and package variables;
//  2. fault package and ub_device interface stubs follow the main.go call sites,
//     adjust mock/stub signatures if the real definitions change;
//  3. AddAnnotation tests use an httptest fake apiserver to cover the real
//     client-go serialization path.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/fault"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/resources/common"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/resources/ub_device"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/types"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/utils"
	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	patchType "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	ver "ascend-common/common-utils/version"
)

// TestMain initializes hwlog so hwlog.RunLog calls inside tested code never panic.
func TestMain(m *testing.M) {
	tempDir, err := os.MkdirTemp("", "rdma-shared-dp-test")
	if err == nil {
		_ = hwlog.InitRunLogger(&hwlog.LogConfig{
			LogFileName:   filepath.Join(tempDir, "ut.log"),
			LogLevel:      0,
			MaxBackups:    1,
			MaxAge:        7,
			MaxLineLength: 1024,
		}, context.Background())
	}
	code := m.Run()
	if tempDir != "" {
		_ = os.RemoveAll(tempDir)
	}
	os.Exit(code)
}

// captureStdout redirects os.Stdout into a pipe and returns reader/restore functions.
func captureStdout() (readFn func() string, restoreFn func(), err error) {
	r, w, e := os.Pipe()
	if e != nil {
		return nil, nil, e
	}
	orig := os.Stdout
	os.Stdout = w
	done := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(r)
		done <- string(data)
	}()
	readFn = func() string { return <-done }
	restoreFn = func() {
		os.Stdout = orig
		_ = w.Close()
	}
	return readFn, restoreFn, nil
}

// mockResourceManager stubs types.ResourceManager and records the call sequence
// of initAndStartDevices; unused methods are inherited via embedding.
type mockResourceManager struct {
	types.ResourceManager
	mu                  sync.Mutex
	calls               []string
	readConfigErr       error
	validateConfigsErr  error
	validateRdmaModeErr error
	discoverDevicesErr  error
	initServersErr      error
	startAllServersErr  error
}

var _ types.ResourceManager = (*mockResourceManager)(nil)

func (m *mockResourceManager) record(call string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, call)
}
func (m *mockResourceManager) getCalls() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.calls...)
}
func (m *mockResourceManager) ReadConfig() error { m.record("ReadConfig"); return m.readConfigErr }
func (m *mockResourceManager) ValidateConfigs() error {
	m.record("ValidateConfigs")
	return m.validateConfigsErr
}
func (m *mockResourceManager) ValidateRdmaSystemMode() error {
	m.record("ValidateRdmaSystemMode")
	return m.validateRdmaModeErr
}
func (m *mockResourceManager) DiscoverHostDevices() error {
	m.record("DiscoverHostDevices")
	return m.discoverDevicesErr
}
func (m *mockResourceManager) InitServers() error { m.record("InitServers"); return m.initServersErr }
func (m *mockResourceManager) StartAllServers() error {
	m.record("StartAllServers")
	return m.startAllServersErr
}
func (m *mockResourceManager) PeriodicUpdate() func() { m.record("PeriodicUpdate"); return func() {} }

// mockUbResourceManager stubs ub_device.UbResourceManager for startFaultDetection tests.
type mockUbResourceManager struct {
	ub_device.UbResourceManager
	mu             sync.Mutex
	hcaNames       []string
	unhealthyCalls [][]string
	configList     []*types.UserConfig
}

var _ ub_device.UbResourceManager = (*mockUbResourceManager)(nil)

func newMockUbResourceManager(hcaNames []string, configs ...*types.UserConfig) *mockUbResourceManager {
	return &mockUbResourceManager{hcaNames: hcaNames, configList: configs}
}
func (m *mockUbResourceManager) GetHcaNames() []string { return m.hcaNames }
func (m *mockUbResourceManager) GetHcaDiscoverChan() <-chan struct{} {
	return make(chan struct{}, 1)
}
func (m *mockUbResourceManager) GetConfigList() []*types.UserConfig { return m.configList }
func (m *mockUbResourceManager) MarkDevicesUnhealthy(hcaNames []string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unhealthyCalls = append(m.unhealthyCalls, hcaNames)
	return len(hcaNames)
}
func (m *mockUbResourceManager) getUnhealthyCalls() [][]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([][]string(nil), m.unhealthyCalls...)
}

// patchRecorder is an httptest handler mimicking the kube-apiserver Node PATCH endpoint:
// it records path/body/content-type and returns 500 for the first failTimes calls.
type patchRecorder struct {
	mu           sync.Mutex
	calls        int
	paths        []string
	bodies       []string
	contentTypes []string
	failTimes    int
}

func (p *patchRecorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(req.Body)
	p.mu.Lock()
	p.calls++
	p.paths = append(p.paths, req.URL.Path)
	p.bodies = append(p.bodies, string(body))
	p.contentTypes = append(p.contentTypes, req.Header.Get("Content-Type"))
	call, failTimes := p.calls, p.failTimes
	p.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if call <= failTimes {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"kind":"Status","apiVersion":"v1","status":"Failure","message":"mock error","code":500}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"kind":"Node","apiVersion":"v1","metadata":{"name":"mock-node"}}`))
}
func (p *patchRecorder) snapshot() (int, []string, []string, []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls,
		append([]string(nil), p.paths...),
		append([]string(nil), p.bodies...),
		append([]string(nil), p.contentTypes...)
}

// TestPrintVersionString verifies the version string format.
func TestPrintVersionString(t *testing.T) {
	convey.Convey("Given known version, commit and date", t, func() {
		origVersion, origCommit, origDate := version, commit, date
		convey.Reset(func() { version, commit, date = origVersion, origCommit, origDate })
		version, commit, date = "v9.9.9", "abcdef1", "2026-09-29"
		convey.Convey("Then printVersionString formats all fields", func() {
			convey.So(printVersionString(), convey.ShouldEqual,
				"k8s-rdma-shared-dev-plugin version:v9.9.9, commit:abcdef1, date:2026-09-29")
		})
	})
}

// TestCheckLogParams covers boundary validation of all log parameters.
func TestCheckLogParams(t *testing.T) {
	origLevel, origBackups, origAge := logLevel, logMaxBackups, logMaxAge
	convey.Convey("Given various log parameter combinations", t, func() {
		convey.Reset(func() { logLevel, logMaxBackups, logMaxAge = origLevel, origBackups, origAge })
		tests := []struct {
			name     string
			level    int
			backups  int
			age      int
			expected bool
		}{
			{"logLevel at lower bound", -1, 3, 7, true},
			{"logLevel at upper bound", 3, 3, 7, true},
			{"logLevel below lower bound", -2, 3, 7, false},
			{"logLevel above upper bound", 4, 3, 7, false},
			{"maxBackups at lower bound", 0, 1, 7, true},
			{"maxBackups at upper bound", 0, hwlog.DefaultMaxBackups, 7, true},
			{"maxBackups below lower bound", 0, 0, 7, false},
			{"maxBackups above upper bound", 0, hwlog.DefaultMaxBackups + 1, 7, false},
			{"maxAge at lower bound", 0, 3, 7, true},
			{"maxAge at upper bound", 0, 3, 700, true},
			{"maxAge below lower bound", 0, 3, 6, false},
			{"maxAge above upper bound", 0, 3, 701, false},
		}
		for _, tt := range tests {
			convey.Convey("When "+tt.name, func() {
				logLevel, logMaxBackups, logMaxAge = tt.level, tt.backups, tt.age
				convey.So(checkLogParams(), convey.ShouldEqual, tt.expected)
			})
		}
	})
}

// TestInitFlags verifies flag registration, default values and the -version/-v alias.
func TestInitFlags(t *testing.T) {
	convey.Convey("Given a fresh FlagSet from initFlags", t, func() {
		convey.Convey("When reading registered flags, then all defaults are correct", func() {
			initFlags()
			expectedDefaults := map[string]string{
				"version":      "false",
				"v":            "false",
				"config-file":  common.DefaultConfigFilePath,
				"use-cdi":      "false",
				"ub-excl-mode": "false",
				"logLevel":     fmt.Sprintf("%d", defaultLogLevel),
				"maxBackups":   fmt.Sprintf("%d", defaultLogMaxBackups),
				"maxAge":       fmt.Sprintf("%d", defaultLogMaxAge),
				"logFile":      defaultLogFile,
			}
			for name, want := range expectedDefaults {
				f := flag.Lookup(name)
				convey.So(f, convey.ShouldNotBeNil)
				if f != nil {
					convey.So(f.DefValue, convey.ShouldEqual, want)
				}
			}
			convey.So(hzFlags, convey.ShouldNotBeNil)
		})
		convey.Convey("When parsing -version or -v, then both set versionOpt", func() {
			initFlags()
			convey.So(flag.CommandLine.Parse([]string{"-version"}), convey.ShouldBeNil)
			convey.So(versionOpt, convey.ShouldBeTrue)
			versionOpt = false
			convey.So(flag.CommandLine.Parse([]string{"-v"}), convey.ShouldBeNil)
			convey.So(versionOpt, convey.ShouldBeTrue)
		})
	})
}

// TestInitLogModule covers the success and failure paths of log module initialization.
func TestInitLogModule(t *testing.T) {
	origLogFile := logFile
	convey.Convey("Given the log module input", t, func() {
		convey.Reset(func() { logFile = origLogFile })
		convey.Convey("When hwlog initialization succeeds, then the config is passed through", func() {
			var gotConfig *hwlog.LogConfig
			patches := gomonkey.ApplyFunc(hwlog.InitRunLogger,
				func(cfg *hwlog.LogConfig, ctx context.Context) error {
					gotConfig = cfg
					return nil
				})
			defer patches.Reset()
			logFile = filepath.Join(t.TempDir(), "success.log")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			convey.So(initLogModule(ctx), convey.ShouldBeNil)
			convey.So(gotConfig, convey.ShouldNotBeNil)
			if gotConfig != nil {
				convey.So(gotConfig.LogFileName, convey.ShouldEqual, logFile)
				convey.So(gotConfig.LogLevel, convey.ShouldEqual, logLevel)
				convey.So(gotConfig.MaxBackups, convey.ShouldEqual, logMaxBackups)
				convey.So(gotConfig.MaxAge, convey.ShouldEqual, logMaxAge)
				convey.So(gotConfig.MaxLineLength, convey.ShouldEqual, maxLogLineLength)
			}
		})
		convey.Convey("When hwlog initialization fails, then the error is returned as is", func() {
			wantErr := fmt.Errorf("hwlog init failed for ut")
			patches := gomonkey.ApplyFunc(hwlog.InitRunLogger,
				func(cfg *hwlog.LogConfig, ctx context.Context) error { return wantErr })
			defer patches.Reset()
			logFile = filepath.Join(t.TempDir(), "failure.log")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			convey.So(initLogModule(ctx), convey.ShouldEqual, wantErr)
		})
	})
}

// TestCreateK8sClient covers in-cluster client construction and request timeout setup.
func TestCreateK8sClient(t *testing.T) {
	convey.Convey("Given the in-cluster config loader", t, func() {
		convey.Convey("When InClusterConfig fails, then a wrapped error is returned", func() {
			patches := gomonkey.ApplyFunc(rest.InClusterConfig, func() (*rest.Config, error) {
				return nil, fmt.Errorf("unable to load in-cluster configuration")
			})
			defer patches.Reset()
			client, err := createK8sClient()
			convey.So(client, convey.ShouldBeNil)
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, "failed to get in-cluster config")
		})
		convey.Convey("When the config is valid, then a client is returned", func() {
			patches := gomonkey.ApplyFunc(rest.InClusterConfig, func() (*rest.Config, error) {
				return &rest.Config{Host: "http://127.0.0.1:1"}, nil
			})
			patches.ApplyFunc(kubernetes.NewForConfig, func(c *rest.Config) (*kubernetes.Clientset, error) {
				return &kubernetes.Clientset{}, nil
			})
			defer patches.Reset()
			client, err := createK8sClient()
			convey.So(err, convey.ShouldBeNil)
			convey.So(client, convey.ShouldNotBeNil)
		})
	})
}

// setNodeNameEnvForTest sets NODE_NAME to mock-node and restores the original value on cleanup.
func setNodeNameEnvForTest(t *testing.T) {
	t.Helper()
	origNodeName, hadNodeName := os.LookupEnv(api.NodeNameEnv)
	_ = os.Setenv(api.NodeNameEnv, "mock-node")
	t.Cleanup(func() {
		if hadNodeName {
			_ = os.Setenv(api.NodeNameEnv, origNodeName)
		} else {
			_ = os.Unsetenv(api.NodeNameEnv)
		}
	})
}

// newAnnotationTestClient starts a fake apiserver backed by recorder and registers its shutdown.
func newAnnotationTestClient(t *testing.T, recorder *patchRecorder) *kubernetes.Clientset {
	t.Helper()
	server := httptest.NewServer(recorder)
	client, err := kubernetes.NewForConfig(&rest.Config{Host: server.URL})
	if err != nil {
		server.Close()
		t.Fatalf("create fake clientset failed: %v", err)
	}
	t.Cleanup(server.Close)
	return client
}

// TestAddAnnotationEscaping covers tilde/slash escaping and the plain key path of AddAnnotation.
func TestAddAnnotationEscaping(t *testing.T) {
	convey.Convey("Given a fake apiserver and NODE_NAME env", t, func() {
		setNodeNameEnvForTest(t)
		convey.Convey("When the key contains ~ and /, then the patch escapes them", func() {
			recorder := &patchRecorder{}
			client := newAnnotationTestClient(t, recorder)
			err := AddAnnotation(client, "example.com/key~with/slash", "value-1")
			convey.So(err, convey.ShouldBeNil)
			calls, paths, bodies, contentTypes := recorder.snapshot()
			convey.So(calls, convey.ShouldEqual, 1)
			convey.So(paths[0], convey.ShouldEqual, "/api/v1/nodes/mock-node")
			convey.So(contentTypes[0], convey.ShouldEqual, string(patchType.JSONPatchType))
			want, _ := json.Marshal([]interface{}{map[string]string{
				"op":    "replace",
				"path":  "/metadata/annotations/example.com~1key~0with~1slash",
				"value": "value-1",
			}})
			convey.So(bodies[0], convey.ShouldEqual, string(want))
		})
		convey.Convey("When the key needs no escaping, then the path is plain", func() {
			recorder := &patchRecorder{}
			client := newAnnotationTestClient(t, recorder)
			convey.So(AddAnnotation(client, "plain-annotation", "v"), convey.ShouldBeNil)
			_, _, bodies, _ := recorder.snapshot()
			want, _ := json.Marshal([]interface{}{map[string]string{
				"op": "replace", "path": "/metadata/annotations/plain-annotation", "value": "v",
			}})
			convey.So(bodies[0], convey.ShouldEqual, string(want))
		})
	})
}

// TestAddAnnotationRetry covers the retry-until-success and retry-exhausted paths of AddAnnotation.
func TestAddAnnotationRetry(t *testing.T) {
	convey.Convey("Given a fake apiserver and NODE_NAME env", t, func() {
		setNodeNameEnvForTest(t)
		sleepPatch := gomonkey.ApplyFunc(time.Sleep, func(time.Duration) {})
		defer sleepPatch.Reset()
		convey.Convey("When the first 2 attempts fail with 500, then it retries until success", func() {
			recorder := &patchRecorder{failTimes: 2}
			client := newAnnotationTestClient(t, recorder)
			convey.So(AddAnnotation(client, "retry-key", "v"), convey.ShouldBeNil)
			calls, _, _, _ := recorder.snapshot()
			convey.So(calls, convey.ShouldEqual, retryTime)
		})
		convey.Convey("When every attempt fails with 500, then it stops after retryTime calls", func() {
			recorder := &patchRecorder{failTimes: retryTime}
			client := newAnnotationTestClient(t, recorder)
			convey.So(AddAnnotation(client, "always-fail", "v"), convey.ShouldNotBeNil)
			calls, _, _, _ := recorder.snapshot()
			convey.So(calls, convey.ShouldEqual, retryTime)
		})
	})
}

// TestAddAnnotationAdapter covers AddAnnotation delegation through clientsetAnnotationAdder.
func TestAddAnnotationAdapter(t *testing.T) {
	convey.Convey("Given a fake apiserver and NODE_NAME env", t, func() {
		setNodeNameEnvForTest(t)
		convey.Convey("When called via clientsetAnnotationAdder, then it delegates correctly", func() {
			recorder := &patchRecorder{}
			client := newAnnotationTestClient(t, recorder)
			adder := clientsetAnnotationAdder{clientset: client}
			convey.So(adder.AddAnnotation("adapter/key", "adapter-value"), convey.ShouldBeNil)
			_, _, bodies, _ := recorder.snapshot()
			want, _ := json.Marshal([]interface{}{map[string]string{
				"op": "replace", "path": "/metadata/annotations/adapter~1key", "value": "adapter-value",
			}})
			convey.So(bodies[0], convey.ShouldEqual, string(want))
		})
	})
}

// TestWriteDpuResourceAnnotation covers node name errors, value joining and update errors.
func TestWriteDpuResourceAnnotation(t *testing.T) {
	convey.Convey("Given the DPU resource annotation writer", t, func() {
		convey.Convey("When GetNodeName fails, then the error is passed through without patching", func() {
			updateCalled := false
			patches := gomonkey.
				ApplyFunc(utils.GetNodeName, func() (string, error) { return "", fmt.Errorf("no node name") }).
				ApplyFunc(utils.UpdateNodeAnnotation,
					func(kubernetes.Interface, string, string, string) error { updateCalled = true; return nil })
			defer patches.Reset()
			err := writeDpuResourceAnnotation(fake.NewSimpleClientset(), nil)
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldEqual, "no node name")
			convey.So(updateCalled, convey.ShouldBeFalse)
		})
		convey.Convey("When configs are given, then resources are joined in order", func() {
			var gotNode, gotKey, gotValue string
			patches := gomonkey.
				ApplyFunc(utils.GetNodeName, func() (string, error) { return "node-1", nil }).
				ApplyFunc(utils.UpdateNodeAnnotation,
					func(_ kubernetes.Interface, node, key, value string) error {
						gotNode, gotKey, gotValue = node, key, value
						return nil
					})
			defer patches.Reset()
			configs := []*types.UserConfig{
				{ResourcePrefix: "rdma", ResourceName: "hca_shared"},
				{ResourcePrefix: "rdma", ResourceName: "ub_dev"},
			}
			convey.So(writeDpuResourceAnnotation(fake.NewSimpleClientset(), configs), convey.ShouldBeNil)
			convey.So(gotNode, convey.ShouldEqual, "node-1")
			convey.So(gotKey, convey.ShouldEqual, common.DPUResourceAnnotationKey)
			convey.So(gotValue, convey.ShouldEqual, "rdma/hca_shared,rdma/ub_dev")
		})
		convey.Convey("When UpdateNodeAnnotation fails, then the error is passed through", func() {
			wantErr := fmt.Errorf("update annotation failed")
			patches := gomonkey.
				ApplyFunc(utils.GetNodeName, func() (string, error) { return "node-1", nil }).
				ApplyFunc(utils.UpdateNodeAnnotation,
					func(kubernetes.Interface, string, string, string) error { return wantErr })
			defer patches.Reset()
			convey.So(writeDpuResourceAnnotation(fake.NewSimpleClientset(), nil), convey.ShouldEqual, wantErr)
		})
	})
}

// TestStartFaultDetectionBelowMinPeriod verifies detection stays disabled when the period is too small.
func TestStartFaultDetectionBelowMinPeriod(t *testing.T) {
	detectCalled, reportCalled := false, false
	patches := gomonkey.
		ApplyFunc(fault.StartFaultDetection,
			func(context.Context, func() []string, <-chan struct{}, int, func([]string)) { detectCalled = true }).
		ApplyFunc(fault.StartFaultReporting,
			func(context.Context, *kubernetes.Clientset) { reportCalled = true })
	defer patches.Reset()
	convey.Convey("Given a period below the minimum", t, func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		startFaultDetection(ctx, newMockUbResourceManager([]string{"hca-0"}),
			common.MinFaultDetectionPeriod-1, nil)
		convey.Convey("Then detection and reporting are not started", func() {
			convey.So(detectCalled, convey.ShouldBeFalse)
			convey.So(reportCalled, convey.ShouldBeFalse)
		})
	})
}

// TestStartFaultDetectionNilClient verifies detection is skipped when the k8s client is nil.
func TestStartFaultDetectionNilClient(t *testing.T) {
	detectCalled, reportCalled := false, false
	patches := gomonkey.
		ApplyFunc(fault.StartFaultDetection,
			func(context.Context, func() []string, <-chan struct{}, int, func([]string)) { detectCalled = true }).
		ApplyFunc(fault.StartFaultReporting,
			func(context.Context, *kubernetes.Clientset) { reportCalled = true })
	defer patches.Reset()
	convey.Convey("Given a nil k8s client", t, func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		startFaultDetection(ctx, newMockUbResourceManager([]string{"hca-0"}),
			common.MinFaultDetectionPeriod, nil)
		convey.Convey("Then detection and reporting are not started", func() {
			convey.So(detectCalled, convey.ShouldBeFalse)
			convey.So(reportCalled, convey.ShouldBeFalse)
		})
	})
}

// TestStartFaultDetectionValid covers the async start and health callback wiring with valid inputs.
func TestStartFaultDetectionValid(t *testing.T) {
	started := make(chan struct{}, 2)
	var gotPeriod int
	var gotHcaNames []string
	var healthCb func([]string)
	patches := gomonkey.
		ApplyFunc(fault.StartFaultDetection,
			func(ctx context.Context, getHca func() []string, ch <-chan struct{}, period int, cb func([]string)) {
				gotPeriod = period
				gotHcaNames = getHca()
				healthCb = cb
				started <- struct{}{}
			}).
		ApplyFunc(fault.StartFaultReporting,
			func(ctx context.Context, client *kubernetes.Clientset) { started <- struct{}{} })
	defer patches.Reset()
	convey.Convey("Given valid inputs", t, func() {
		rm := newMockUbResourceManager([]string{"hca-0", "hca-1"})
		realClient, err := kubernetes.NewForConfig(&rest.Config{Host: "http://127.0.0.1:1"})
		convey.So(err, convey.ShouldBeNil)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		startFaultDetection(ctx, rm, common.MinFaultDetectionPeriod+10, realClient)
		<-started // detection goroutine
		<-started // reporting goroutine
		healthCb([]string{"hca-0"})
		convey.Convey("Then period, hca names and health callback are wired correctly", func() {
			convey.So(gotPeriod, convey.ShouldEqual, common.MinFaultDetectionPeriod+10)
			convey.So(gotHcaNames, convey.ShouldResemble, []string{"hca-0", "hca-1"})
			convey.So(rm.getUnhealthyCalls(), convey.ShouldResemble, [][]string{{"hca-0"}})
		})
	})
}

// TestInitAndStartDevices covers the full manager startup flow and its error tolerance.
func TestInitAndStartDevices(t *testing.T) {
	convey.Convey("Given a mocked resource manager factory", t, func() {
		convey.Convey("When deviceType is PCI, then every step runs including ValidateRdmaSystemMode", func() {
			rm := &mockResourceManager{}
			gotRm, stop, err := initAndStartDevices("PCI", func() types.ResourceManager { return rm })
			convey.So(err, convey.ShouldBeNil)
			convey.So(gotRm, convey.ShouldEqual, rm)
			convey.So(stop, convey.ShouldNotBeNil)
			calls := rm.getCalls()
			convey.So(calls, convey.ShouldContain, "ReadConfig")
			convey.So(calls, convey.ShouldContain, "ValidateConfigs")
			convey.So(calls, convey.ShouldContain, "ValidateRdmaSystemMode")
			convey.So(calls, convey.ShouldContain, "DiscoverHostDevices")
			convey.So(calls, convey.ShouldContain, "InitServers")
			convey.So(calls, convey.ShouldContain, "StartAllServers")
			convey.So(calls, convey.ShouldContain, "PeriodicUpdate")
		})
		convey.Convey("When deviceType is not PCI, then ValidateRdmaSystemMode is skipped", func() {
			rm := &mockResourceManager{}
			gotRm, stop, err := initAndStartDevices("UB", func() types.ResourceManager { return rm })
			convey.So(err, convey.ShouldBeNil)
			convey.So(gotRm, convey.ShouldNotBeNil)
			convey.So(stop, convey.ShouldNotBeNil)
			calls := rm.getCalls()
			convey.So(calls, convey.ShouldNotContain, "ValidateRdmaSystemMode")
			convey.So(calls, convey.ShouldContain, "StartAllServers")
		})
		convey.Convey("When non-fatal steps fail, then the flow still completes without panic", func() {
			rm := &mockResourceManager{
				readConfigErr:      fmt.Errorf("read config error"),
				discoverDevicesErr: fmt.Errorf("discover error"),
				initServersErr:     fmt.Errorf("init servers error"),
				startAllServersErr: fmt.Errorf("start servers error"),
			}
			gotRm, stop, err := initAndStartDevices("PCI", func() types.ResourceManager { return rm })
			convey.So(err, convey.ShouldBeNil)
			convey.So(gotRm, convey.ShouldNotBeNil)
			convey.So(stop, convey.ShouldNotBeNil)
			calls := rm.getCalls()
			convey.So(calls, convey.ShouldContain, "StartAllServers")
			convey.So(calls, convey.ShouldContain, "PeriodicUpdate")
		})
		convey.Convey("When ValidateConfigs fails, then the flow aborts with an error", func() {
			rm := &mockResourceManager{
				validateConfigsErr: fmt.Errorf("invalid config"),
			}
			gotRm, stop, err := initAndStartDevices("PCI", func() types.ResourceManager { return rm })
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(gotRm, convey.ShouldBeNil)
			convey.So(stop, convey.ShouldBeNil)
			calls := rm.getCalls()
			convey.So(calls, convey.ShouldContain, "ValidateConfigs")
			convey.So(calls, convey.ShouldNotContain, "ValidateRdmaSystemMode")
			convey.So(calls, convey.ShouldNotContain, "StartAllServers")
		})
	})
}

// TestAddVersionToNodeAnnotation covers version reporting success and failure paths.
func TestAddVersionToNodeAnnotation(t *testing.T) {
	info := ver.Info{
		Version:   "v1.2.3",
		GitCommit: "abcdef1",
		GitBranch: "master",
		BuildOS:   "linux",
		BuildArch: "amd64",
		GoVersion: "go1.21",
	}
	convey.Convey("Given the version reporter", t, func() {
		convey.Convey("When InClusterConfig fails, then it returns safely without reporting", func() {
			reportCalled := false
			patches := gomonkey.
				ApplyFunc(rest.InClusterConfig,
					func() (*rest.Config, error) { return nil, fmt.Errorf("no in-cluster config") }).
				ApplyFunc(ver.ReportVersionToNodeAnnotation,
					func(ver.AnnotationAdder, ver.Info, string) error { reportCalled = true; return nil })
			defer patches.Reset()
			convey.So(func() { addVersionToNodeAnnotation(info, "k8s-rdma-shared-dp") }, convey.ShouldNotPanic)
			convey.So(reportCalled, convey.ShouldBeFalse)
		})
		convey.Convey("When inputs are valid, then the version is reported with the component name", func() {
			var gotAdder ver.AnnotationAdder
			var gotInfo ver.Info
			var gotName string
			patches := gomonkey.
				ApplyFunc(rest.InClusterConfig,
					func() (*rest.Config, error) { return &rest.Config{Host: "http://127.0.0.1:1"}, nil }).
				ApplyFunc(ver.ReportVersionToNodeAnnotation,
					func(adder ver.AnnotationAdder, i ver.Info, name string) error {
						gotAdder, gotInfo, gotName = adder, i, name
						return nil
					})
			defer patches.Reset()
			addVersionToNodeAnnotation(info, "k8s-rdma-shared-dp")
			convey.So(gotName, convey.ShouldEqual, "k8s-rdma-shared-dp")
			convey.So(gotInfo.Version, convey.ShouldEqual, "v1.2.3")
			convey.So(gotAdder, convey.ShouldNotBeNil)
		})
		convey.Convey("When reporting fails, then the error is logged without panic", func() {
			patches := gomonkey.
				ApplyFunc(rest.InClusterConfig,
					func() (*rest.Config, error) { return &rest.Config{Host: "http://127.0.0.1:1"}, nil }).
				ApplyFunc(ver.ReportVersionToNodeAnnotation,
					func(ver.AnnotationAdder, ver.Info, string) error { return fmt.Errorf("report version error") })
			defer patches.Reset()
			convey.So(func() { addVersionToNodeAnnotation(info, "k8s-rdma-shared-dp") }, convey.ShouldNotPanic)
		})
	})
}

// TestMainVersionFlag verifies the version flag short-circuit of main.
func TestMainVersionFlag(t *testing.T) {
	convey.Convey("Given the version flags -v and -version", t, func() {
		for _, flagName := range []string{"-v", "-version"} {
			convey.Convey("When main runs with "+flagName, func() {
				patches := gomonkey.
					ApplyGlobalVar(&os.Args, []string{"k8s-rdma-shared-dp", flagName}).
					ApplyFunc(ver.Get, func() ver.Info {
						return ver.Info{Version: "ut-version", GitCommit: "ut-commit", GitBranch: "ut-branch",
							BuildOS: "linux", BuildArch: "amd64", GoVersion: "go-ut"}
					}).
					ApplyFunc(hwlog.InitRunLogger,
						func(*hwlog.LogConfig, context.Context) error { return fmt.Errorf("should not be called") })
				defer patches.Reset()
				readOut, restoreOut, err := captureStdout()
				convey.So(err, convey.ShouldBeNil)
				main() // must print the version and return early
				restoreOut()
				out := readOut()
				convey.So(out, convey.ShouldContainSubstring, "version=ut-version")
				convey.So(out, convey.ShouldContainSubstring, "commit=ut-commit")
				convey.So(out, convey.ShouldContainSubstring, "branch=ut-branch")
			})
		}
	})
}

// TestMainInvalidLogLevel verifies the invalid log level short-circuit of main.
func TestMainInvalidLogLevel(t *testing.T) {
	convey.Convey("Given an out-of-range logLevel argument", t, func() {
		initLogCalled := false
		patches := gomonkey.
			ApplyGlobalVar(&os.Args, []string{"k8s-rdma-shared-dp", "-logLevel", "99"}).
			ApplyFunc(hwlog.InitRunLogger,
				func(*hwlog.LogConfig, context.Context) error { initLogCalled = true; return nil })
		defer patches.Reset()
		readOut, restoreOut, err := captureStdout()
		convey.So(err, convey.ShouldBeNil)
		convey.Convey("Then main reports the invalid level without initializing logs", func() {
			convey.So(func() { main() }, convey.ShouldNotPanic)
			restoreOut()
			out := readOut()
			convey.So(out, convey.ShouldContainSubstring, "Invalid logLevel 99")
			convey.So(initLogCalled, convey.ShouldBeFalse)
		})
	})
}
