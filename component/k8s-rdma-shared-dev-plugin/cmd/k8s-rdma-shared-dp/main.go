// Copyright 2025 NVIDIA CORPORATION & AFFILIATES
// Modified by Huawei Technologies Co.,Ltd in 2026
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

/*----------------------------------------------------

  2023 NVIDIA CORPORATION & AFFILIATES

  Licensed under the Apache License, Version 2.0 (the License);
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an AS IS BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.

----------------------------------------------------*/
// Package main
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/fault"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/resources"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/resources/common"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/resources/core"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/resources/ub_device"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/types"
	"github.com/Mellanox/k8s-rdma-shared-dev-plugin/pkg/utils"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	patchType "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"ascend-common/api"
	"ascend-common/common-utils/healthz"
	"ascend-common/common-utils/hwlog"
	ver "ascend-common/common-utils/version"
	"ascend-common/devmanager"
)

const (
	// Default log file path
	defaultLogFile = "/var/log/mindx-dl/k8s-rdma-shared-dp/k8s-rdma-shared-dp.log"

	// Max log line length
	maxLogLineLength = 1024

	// Default values for log parameters
	defaultLogLevel      = 0
	defaultLogMaxBackups = 3
	defaultLogMaxAge     = 7
	retryTime            = 3
)

var (
	// Single variable for both -version and -v flags
	versionOpt bool

	// Other flag variables
	configFilePath string
	useCdi         bool
	ubExclMode     bool
	logLevel       int
	logMaxBackups  int
	logMaxAge      int
	logFile        string
	// deviceResetTimeout is the timeout in seconds for the dcmi init used by the npu-nic query.
	deviceResetTimeout int

	// Build info
	version = "master@git"
	commit  = "unknown commit"
	date    = "unknown date"

	// Healthz config - will be initialized in initFlags() after FlagSet replacement
	hzFlags *healthz.Config
)

func printVersionString() string {
	return fmt.Sprintf("k8s-rdma-shared-dev-plugin version:%s, commit:%s, date:%s", version, commit, date)
}

func initFlags() {
	// Init command line flags to clear vendor packages' flags, especially in init()
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Register healthz flags after replacing FlagSet to avoid losing them
	hzFlags = healthz.RegisterFlags()

	// Bind both -version and -v to the same variable
	flag.BoolVar(&versionOpt, "version", false, "Show application version")
	flag.BoolVar(&versionOpt, "v", false, "Show application version")

	// Other command line flags using value variables
	flag.StringVar(&configFilePath, "config-file", common.DefaultConfigFilePath, "Path to device plugin config file")
	flag.BoolVar(&useCdi, "use-cdi", false, "Use Container Device Interface to expose devices in containers")
	flag.BoolVar(&ubExclMode, "ub-excl-mode", false, "Use exclusive mode for UB devices (default: shared mode)")

	// Log related flags
	flag.IntVar(&logLevel, "logLevel", defaultLogLevel, "Log level, -1-debug, 0-info, 1-warning, 2-error, 3-critical (default 0)")
	flag.IntVar(&logMaxBackups, "maxBackups", defaultLogMaxBackups, "Maximum number of backup log files, range is (0, 180]")
	flag.IntVar(&logMaxAge, "maxAge", defaultLogMaxAge, "Maximum number of days for backup log files, range [7, 700]")
	flag.StringVar(&logFile, "logFile", defaultLogFile, "The log file path, if the file size exceeds 20MB, will be rotate")

	// Device reset timeout used by the dcmi init of the npu-nic query
	flag.IntVar(&deviceResetTimeout, api.DeviceResetTimeout, api.DefaultDeviceResetTimeout,
		"Device reset timeout in seconds, range is [10, 600]")
}

func initLogModule(ctx context.Context) error {
	hwLogConfig := &hwlog.LogConfig{
		LogFileName:   logFile,
		LogLevel:      logLevel,
		MaxBackups:    logMaxBackups,
		MaxAge:        logMaxAge,
		MaxLineLength: maxLogLineLength,
	}

	if err := hwlog.InitRunLogger(hwLogConfig, ctx); err != nil {
		fmt.Printf("hwlog init failed, error is %v\n", err)
		return err
	}

	return nil
}

func checkLogParams() bool {
	// Check log level: -1 <= logLevel <= 3
	if logLevel < -1 || logLevel > 3 {
		fmt.Printf("Invalid logLevel %d, range should be [-1, 3]\n", logLevel)
		return false
	}

	// Check maxBackups: 0 < maxBackups <= 180
	if logMaxBackups <= 0 || logMaxBackups > hwlog.DefaultMaxBackups {
		fmt.Printf("Invalid maxBackups %d, range should be (0, 180]\n", logMaxBackups)
		return false
	}

	// Check maxAge: 7 <= maxAge <= 700
	if logMaxAge < 7 || logMaxAge > 700 {
		fmt.Printf("Invalid maxAge %d, range should be [7, 700]\n", logMaxAge)
		return false
	}

	return true
}

// checkDeviceResetTimeout checks the device reset timeout used by the dcmi init of the npu-nic query.
func checkDeviceResetTimeout() bool {
	if deviceResetTimeout < api.MinDeviceResetTimeout || deviceResetTimeout > api.MaxDeviceResetTimeout {
		fmt.Printf("Invalid deviceResetTimeout %d, range should be [%d, %d]\n", deviceResetTimeout,
			api.MinDeviceResetTimeout, api.MaxDeviceResetTimeout)
		return false
	}
	return true
}

// setUseAscendDocker records whether ascend-docker-runtime is used on the node,
// indicated by the ASCEND_DOCKER_RUNTIME environment variable set to "True".
func setUseAscendDocker() {
	common.UseAscendDocker = os.Getenv(api.AscendDockerRuntimeEnv) == "True"
	hwlog.RunLog.Infof("useAscendDocker: %v", common.UseAscendDocker)

}

func main() {
	// Initialize flags first - this must be done before flag.Parse()
	initFlags()

	// Parse command line arguments
	flag.Parse()
	info := ver.Get()
	// Show version information (single variable for both -version and -v)
	if versionOpt {
		fmt.Printf("version=%s commit=%s branch=%s os=%s arch=%s goVersion=%s\n",
			info.Version, info.GitCommit, info.GitBranch, info.BuildOS, info.BuildArch, info.GoVersion)
		return
	}

	// Check log parameters
	if !checkLogParams() {
		return
	}
	if !checkDeviceResetTimeout() {
		return
	}

	// Initialize log module
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := initLogModule(ctx); err != nil {
		return
	}

	if err := hzFlags.Serve(ctx); err != nil {
		hwlog.RunLog.Errorf("failed to start healthz server: %v", err)
		return
	}

	hwlog.RunLog.Infof("Starting K8s RDMA Shared Device Plugin version=%s", version)

	// Check whether ascend-docker-runtime is used on the node
	setUseAscendDocker()

	// First, read the config file to determine which device types to enable
	hwlog.RunLog.Info("Reading configuration to determine device types")
	var enablePci, enableUb bool

	// Create a temporary core manager to read the config
	tempCoreManager := core.NewCoreResourceManager(configFilePath, "rdma", "sock", useCdi)
	if err := tempCoreManager.ReadConfig(); err != nil {
		hwlog.RunLog.Errorf("%s", err.Error())
	}

	// Check each config to determine device type
	configList := tempCoreManager.GetConfigList()
	for _, config := range configList {
		buses := config.Selectors.Buses
		hwlog.RunLog.Infof("Found buses: %v", buses)
		// Check if it's a UB device config
		if len(buses) > 0 && strings.Contains(strings.ToLower(buses[0]), "ub") {
			hwlog.RunLog.Info("Only enable UB devices")
			enableUb = true
		} else {
			// Default to PCI device
			hwlog.RunLog.Info("Only enable PCI devices")
			enablePci = true
		}
	}

	if useCdi {
		hwlog.RunLog.Info("CDI enabled")
		if enableUb {
			useCdi = false
			hwlog.RunLog.Info("UB devices not supported CDI, will not enable")
		}
	}

	// Initialize resource manager and stop function
	var rm types.ResourceManager
	var stopPeriodicUpdate func()

	// Initialize and start PCI device manager if enabled
	if enablePci {
		var err error
		rm, stopPeriodicUpdate, err = initAndStartDevices("PCI", func() types.ResourceManager {
			return resources.NewResourceManager(configFilePath, useCdi)
		})
		if err != nil {
			os.Exit(1)
		}
	}

	// Initialize and start UB device manager if enabled
	if enableUb {
		hwlog.RunLog.Infof("UB device mode: excl=%v", ubExclMode)

		// Create k8s client for DPU resource annotation and fault reporting
		k8sClient, err := createK8sClient()
		if err != nil {
			hwlog.RunLog.Errorf("Failed to create k8s client: %v", err)
		}

		// Load the npu-nic mapping at startup and poll the nic count to refresh it.
		dcMgr, dcMgrErr := devmanager.AutoInit("", deviceResetTimeout)
		if dcMgrErr != nil {
			hwlog.RunLog.Warnf("init device manager failed: %v, npu-nic mapping falls back to the config file",
				dcMgrErr)
			dcMgr = nil
		}
		utils.InitNpuNicMapping(ctx, dcMgr)

		rm, stopPeriodicUpdate, err = initAndStartDevices("UB", func() types.ResourceManager {
			return ub_device.NewUbResourceManager(configFilePath, useCdi, ubExclMode)
		})
		if err != nil {
			os.Exit(1)
		}

		if ubRm, ok := rm.(ub_device.UbResourceManager); ok {
			if k8sClient != nil {
				if err := writeDpuResourceAnnotation(k8sClient, ubRm.GetConfigList()); err != nil {
					hwlog.RunLog.Errorf("write dpu resource annotation failed: %v", err)
				}
			}
			startFaultDetection(ctx, ubRm, tempCoreManager.GetFaultDetectPeriod(), k8sClient)
		} else {
			hwlog.RunLog.Error("Resource manager is not of type UbResourceManager, skipping fault detection")
		}
	}

	hwlog.RunLog.Info("Enabled servers started.")
	addVersionToNodeAnnotation(info, "k8s-rdma-shared-dp")
	hwlog.RunLog.Info("Listening for term signals")
	hwlog.RunLog.Info("Starting OS watcher.")
	signalsNotifier := resources.NewSignalNotifier(syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	sigs := signalsNotifier.Notify()

	for {
		s := <-sigs
		switch s {
		case syscall.SIGHUP:
			hwlog.RunLog.Info("Received SIGHUP, restarting servers.")
			if err := rm.RestartAllServers(); err != nil {
				hwlog.RunLog.Errorf("Unable to restart servers %v", err)
			}
		default:
			hwlog.RunLog.Infof("Received signal \"%v\", shutting down.", s)
			cancel() // Cancel ctx to stop all goroutines
			if stopPeriodicUpdate != nil {
				stopPeriodicUpdate()
			}
			_ = rm.StopAllServers()
			return
		}
	}
}

func initAndStartDevices(deviceType string, createRm func() types.ResourceManager) (types.ResourceManager,
	func(), error) {
	hwlog.RunLog.Infof("Initializing %s device resource manager", deviceType)
	rm := createRm()

	if err := rm.ReadConfig(); err != nil {
		hwlog.RunLog.Errorf("%s", err.Error())
	}

	if err := rm.ValidateConfigs(); err != nil {
		hwlog.RunLog.Errorf("Exiting.. one or more invalid %s configuration(s) given: %v", deviceType, err)
		return nil, nil, err
	}

	if deviceType == "PCI" {
		if err := rm.ValidateRdmaSystemMode(); err != nil {
			hwlog.RunLog.Errorf("Exiting.. can not change RDMA system mode: %v", err)
			return nil, nil, err
		}
	}

	if err := rm.DiscoverHostDevices(); err != nil {
		hwlog.RunLog.Errorf("Error: error discovering %s host devices %v \n", deviceType, err)
	}

	if err := rm.InitServers(); err != nil {
		hwlog.RunLog.Errorf("Error: initializing %s resource servers %v \n", deviceType, err)
	}

	if err := rm.StartAllServers(); err != nil {
		hwlog.RunLog.Errorf("Error: starting %s resource servers %v\n", deviceType, err.Error())
	}

	return rm, rm.PeriodicUpdate(), nil
}

func createK8sClient() (*kubernetes.Clientset, error) {
	k8sConfig, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to get in-cluster config: %v", err)
	}
	return kubernetes.NewForConfig(k8sConfig)
}

func writeDpuResourceAnnotation(clientset kubernetes.Interface, configList []*types.UserConfig) error {
	nodeName, err := utils.GetNodeName()
	if err != nil {
		return err
	}

	var resourceNames []string
	for _, config := range configList {
		fullName := fmt.Sprintf("%s/%s", config.ResourcePrefix, config.ResourceName)
		resourceNames = append(resourceNames, fullName)
	}

	annotationValue := strings.Join(resourceNames, ",")
	hwlog.RunLog.Infof("Writing DPU resource annotation to node %s: %s=%s",
		nodeName, common.DPUResourceAnnotationKey, annotationValue)
	return utils.UpdateNodeAnnotation(clientset, nodeName, common.DPUResourceAnnotationKey, annotationValue)
}

func startFaultDetection(ctx context.Context, ubRm ub_device.UbResourceManager, faultDetectPeriod int,
	k8sClient *kubernetes.Clientset) {
	hwlog.RunLog.Infof("Fault detection HCA list from UB devices: %v", ubRm.GetHcaNames())

	if faultDetectPeriod < common.MinFaultDetectionPeriod {
		hwlog.RunLog.Warnf("Fault detection disabled, period %d below min %d",
			faultDetectPeriod, common.MinFaultDetectionPeriod)
		return
	}

	hwlog.RunLog.Infof("Fault detection period: %d seconds, starting...", faultDetectPeriod)

	if k8sClient == nil {
		hwlog.RunLog.Errorf("k8s client is nil, skip starting fault detection")
		return
	}

	healthCallback := func(hcaNames []string) {
		ubRm.MarkDevicesUnhealthy(hcaNames)
	}

	go fault.StartFaultDetection(ctx, func() []string {
		return ubRm.GetHcaNames()
	}, ubRm.GetHcaDiscoverChan(), faultDetectPeriod, healthCallback)
	go fault.StartFaultReporting(ctx, k8sClient)
}

func addVersionToNodeAnnotation(info ver.Info, componentName string) {
	k8sConfig, err := rest.InClusterConfig()
	if err != nil {
		hwlog.RunLog.Errorf("Failed to get in-cluster config for fault reporting: %v", err)
		return
	}
	k8sClient, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		hwlog.RunLog.Errorf("Failed to create k8s client for fault reporting: %v", err)
		return
	}
	if err := ver.ReportVersionToNodeAnnotation(clientsetAnnotationAdder{k8sClient}, info, componentName); err != nil {
		hwlog.RunLog.Error(err)
	}
}

// clientsetAnnotationAdder adapts *kubernetes.Clientset to the
// ver.AnnotationAdder interface so the shared version reporter can be used with a raw clientset.
type clientsetAnnotationAdder struct{ clientset *kubernetes.Clientset }

// AddAnnotation add annotation with clientset
func (a clientsetAnnotationAdder) AddAnnotation(key, value string) error {
	return AddAnnotation(a.clientset, key, value)
}

// AddAnnotation add annotation
func AddAnnotation(clientset *kubernetes.Clientset, key, value string) error {
	escapedKey := strings.ReplaceAll(key, "~", "~0")
	escapedKey = strings.ReplaceAll(escapedKey, "/", "~1")
	patchMap := map[string]string{
		"op":    "replace",
		"path":  "/metadata/annotations/" + escapedKey,
		"value": value,
	}
	patchMapByte, err := json.Marshal([]interface{}{patchMap})
	if err != nil {
		hwlog.RunLog.Errorf("marshal patchMap failed, err is %v", err)
		return err
	}
	for i := 0; i < retryTime; i++ {
		_, err = clientset.CoreV1().Nodes().Patch(context.TODO(), os.Getenv(api.NodeNameEnv),
			patchType.JSONPatchType, patchMapByte, metav1.PatchOptions{})
		if err != nil {
			hwlog.RunLog.Errorf("patch node annotation failed, err is %v", err)
			time.Sleep(time.Second)
			continue
		}
		break
	}
	return err
}
