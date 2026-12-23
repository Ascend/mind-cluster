/*
Copyright 2023 Huawei Technologies Co., Ltd.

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
	"flag"
	"fmt"

	appv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes/scheme"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"volcano.sh/apis/pkg/apis/batch/v1alpha1"
	"volcano.sh/apis/pkg/apis/scheduling/v1beta1"

	"ascend-common/api"
	"ascend-common/common-utils/agreement"
	"ascend-common/common-utils/healthz"
	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/report"
	ver "ascend-common/common-utils/version"
	mindxdlv1 "ascend-operator/pkg/api/v1"
	v1 "ascend-operator/pkg/controllers/v1"
)

const (
	defaultQPS   = 50.0
	defaultBurst = 100
	maxQPS       = 10000.0
	maxBurst     = 10000
)

var (
	runtimeScheme        = runtime.NewScheme()
	hwLogConfig          = &hwlog.LogConfig{LogFileName: api.OperatorLogFilePath}
	version              bool
	enableGangScheduling bool
	jobScanInterval      int
	// BuildVersion is the version of build package
	BuildVersion string
	// QPS to use while talking with kubernetes api-server
	QPS float64
	// Burst to use while talking with kubernetes api-server
	Burst   int
	hzFlags = healthz.RegisterFlags()
)

func init() {
	agreement.PrintAgreement()
	utilruntime.Must(scheme.AddToScheme(runtimeScheme))
	utilruntime.Must(v1beta1.AddToScheme(runtimeScheme))
	utilruntime.Must(mindxdlv1.AddToScheme(runtimeScheme))
	utilruntime.Must(v1alpha1.AddToScheme(runtimeScheme))
	utilruntime.Must(appv1.AddToScheme(runtimeScheme))
	// +kubebuilder:scaffold:scheme
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	flag.IntVar(&hwLogConfig.LogLevel, "logLevel", 0,
		"Log level, -1-debug, 0-info, 1-warning, 2-error, 3-critical(default 0)")
	flag.IntVar(&hwLogConfig.MaxAge, "maxAge", hwlog.DefaultMinSaveAge,
		"Maximum number of days for backup log files")
	flag.BoolVar(&hwLogConfig.IsCompress, "isCompress", false,
		"Whether backup files need to be compressed (default false)")
	flag.StringVar(&hwLogConfig.LogFileName, "logFile", api.OperatorLogFilePath, "Log file path")
	flag.IntVar(&hwLogConfig.MaxBackups, "maxBackups", hwlog.DefaultBackups,
		"Maximum number of backup log files")
	flag.BoolVar(&enableGangScheduling, "enableGangScheduling", true,
		"Set true to enable gang scheduling")
	flag.IntVar(&jobScanInterval, "jobScanInterval", v1.DefaultAcjobScanInterval,
		"Scan interval for cleaning completed acjob")
	flag.Float64Var(&QPS, "kubeApiQps", defaultQPS, "QPS to use while talking with kubernetes api-server")
	flag.IntVar(&Burst, "kubeApiBurst", defaultBurst, "Burst to use while talking with kubernetes api-server")
	flag.BoolVar(&version, "version", false,
		"Query the verison of the program")

	flag.Parse()
	info := ver.Get()
	if version {
		fmt.Printf("version=%s commit=%s branch=%s os=%s arch=%s goVersion= %s\n",
			info.Version, info.GitCommit, info.GitBranch, info.BuildOS, info.BuildArch, info.GoVersion)
		return
	}

	if err := hwlog.InitRunLogger(hwLogConfig, ctx); err != nil {
		fmt.Printf("%s init failed, error is %v\n", api.LogModuleName, err)
		return
	}

	if err := hzFlags.Serve(ctx); err != nil {
		hwlog.RunLog.Errorf("failed to start healthz server: %v", err)
		return
	}

	hwlog.RunLog.Infof("operator starting and the version is %s", BuildVersion)
	mgr, err := ctrl.NewManager(initKubeConfig(), ctrl.Options{
		Scheme: runtimeScheme,
		Metrics: metricsserver.Options{
			BindAddress: "0",
		},
	})

	if err != nil {
		hwlog.RunLog.Errorf("unable to start manager: %s", err)
		return
	}

	if err = v1.NewReconciler(mgr, enableGangScheduling, jobScanInterval).SetupWithManager(mgr); err != nil {
		hwlog.RunLog.Errorf("unable to create operator-controller err: %s", err)
		return
	}
	report.ReportVersionToConfigMap(mgr.GetClient(), ctx, info, "ascend-operator")
	logEffectiveConfig()
	hwlog.RunLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		hwlog.RunLog.Errorf("problem running manager, err: %s", err)
		return
	}
}

// logEffectiveConfig prints the effective configuration once, after out-of-range values fall back to defaults.
func logEffectiveConfig() {
	hwlog.RunLog.Infof("effective config: logLevel=%d, logFile=%s, maxAge=%d, maxBackups=%d, isCompress=%t, "+
		"kubeApiQps=%g, kubeApiBurst=%d, enableGangScheduling=%t, jobScanInterval=%d, "+
		"enableHealthz=%t, healthzAddress=%s",
		hwLogConfig.LogLevel, hwLogConfig.LogFileName, hwLogConfig.MaxAge, hwLogConfig.MaxBackups,
		hwLogConfig.IsCompress, QPS, Burst, enableGangScheduling, jobScanInterval,
		hzFlags.EnableHealthz, hzFlags.HealthzAddress)
}

func initKubeConfig() *rest.Config {
	kubeConfig := ctrl.GetConfigOrDie()

	if QPS <= 0 || QPS > maxQPS {
		hwlog.RunLog.Warnf("kubeApiQps %f is invalid, require (0, %f) use default value %f", QPS, maxQPS, defaultQPS)
		QPS = defaultQPS
	}
	if Burst <= 0 || Burst > maxBurst {
		hwlog.RunLog.Warnf("kubeApiBurst %d is invalid, require (0, %d) use default value %d", Burst, maxBurst, defaultBurst)
		Burst = defaultBurst
	}

	kubeConfig.QPS = float32(QPS)
	kubeConfig.Burst = Burst
	return kubeConfig
}
