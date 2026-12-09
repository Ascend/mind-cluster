// Copyright 2024-2026 Huawei Technologies Co., Ltd.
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

// Package main a series of main function
package main

import (
	"context"
	"flag"
	"fmt"
	"syscall"
	"time"

	"golang.org/x/time/rate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/api"
	"ascend-common/common-utils/agreement"
	"ascend-common/common-utils/healthz"
	"ascend-common/common-utils/hwlog"
	ver "ascend-common/common-utils/version"
	"clusterd/pkg/application/conf"
	"clusterd/pkg/application/faultmanager"
	"clusterd/pkg/application/fdapi"
	"clusterd/pkg/application/jobv2"
	"clusterd/pkg/application/manualfault"
	"clusterd/pkg/application/node"
	"clusterd/pkg/application/pingmesh"
	"clusterd/pkg/application/publicfault"
	"clusterd/pkg/application/resource"
	"clusterd/pkg/application/schedulingexception"
	"clusterd/pkg/application/silentfault"
	"clusterd/pkg/application/statistics"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/common/logs"
	"clusterd/pkg/common/util"
	"clusterd/pkg/domain/epranktable"
	"clusterd/pkg/domain/job"
	manualfault2 "clusterd/pkg/domain/manualfault"
	sv "clusterd/pkg/interface/grpc"
	"clusterd/pkg/interface/kube"
)

const (
	defaultLogFile        = "/var/log/mindx-dl/clusterd/clusterd.log"
	grpcKeepAliveTimeOut  = 5
	grpcKeepAliveInterval = 3
)

var (
	hwLogConfig = &hwlog.LogConfig{LogFileName: defaultLogFile, MaxLineLength: constant.MaxLogLineLength}
	// BuildVersion build version
	BuildVersion string
	// BuildName build name
	BuildName  string
	version    bool
	server     *sv.ClusterInfoMgrServer
	limiterMap = map[string]*rate.Limiter{
		constant.RecoverGrpcProbe: rate.NewLimiter(rate.Every(time.Second/constant.MaxServeJobs),
			constant.MaxServeJobs),
		constant.BusinessGrpcReq: rate.NewLimiter(rate.Every(time.Second/constant.QpsLimit), constant.QpsLimit),
	}
	useProxy bool
	hzFlags  = healthz.RegisterFlags()
)

func limitQPS(ctx context.Context, req interface{},
	info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	limiter, ok := limiterMap[info.FullMethod]
	if !ok {
		limiter = limiterMap[constant.BusinessGrpcReq]
	}
	if !limiter.Allow() {
		hwlog.RunLog.Errorf("qps exceeded, method=%s, limit=%.1f, burst=%d, tokens=%.2f", info.FullMethod,
			limiter.Limit(), limiter.Burst(), limiter.Tokens())
		return nil, fmt.Errorf("qps exceeded, method=%s", info.FullMethod)
	}
	return handler(ctx, req)
}

func startInformer(ctx context.Context) {
	// starting informer requires after adding processing functions
	addResourceFunc()
	addJobFunc()
	addEpRankTableFunc()
	addSilentFaultFunc()
	kube.AddNodeFunc(constant.PingMesh, pingmesh.NodeCollector)
	kube.InitCMInformer()
	kube.InitPubFaultCMInformer()
	kube.InitPodAndNodeInformer()
	kube.InitPodGroupInformer()
	go kube.InitACJobInformer()
	go kube.InitVCJobInformer()
	go pingmesh.TickerCheckSuperPodDevice(ctx)
	// specific functions requires after informer
	addFuncAfterInformer()

	// generate global ranktable message handler
	go epranktable.GetEpGlobalRankTableManager().ConsumerForQueue()
	go kube.StartFaultJobReleaseInfoConsumer(ctx)

	go jobv2.Handler(ctx)
	go jobv2.Checker(ctx)
	go resource.Report(ctx)
	go silentfault.ProcessSilentFault(ctx)
	go silentfault.StartFaultHardwareLogCleanup(ctx)
	dealPubFault(ctx)

	go startVersionSummaryTicker(ctx)
}

func startVersionSummaryTicker(ctx context.Context) {
	lastHash := make(map[string]string)
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	kube.UpdateVersionSummary(lastHash)
	for {
		select {
		case <-ticker.C:
			kube.UpdateVersionSummary(lastHash)
		case <-ctx.Done():
			return
		}
	}
}

func dealPubFault(ctx context.Context) {
	go publicfault.WatchPubFaultCustomFile(ctx)
	go publicfault.PubFaultNeedDelete.DealDelete(ctx)
}

func dealManuallySeparateNPUFault(ctx context.Context) {
	// the cache initialization must be performed before the manual fault processing functions
	manualfault2.InitFaultCmInfo()

	manualfault.LoadManualCmInfo()
	go manualfault.ProcessManuSep(ctx)
}

func addJobFunc() {
	kube.AddPodGroupFunc(constant.Job, jobv2.PodGroupCollector)

	kube.AddPodFunc(constant.Job, jobv2.PodCollector)
	kube.AddACJobFunc(constant.Statistics, statistics.ACJobInfoCollector)
	kube.AddVCJobFunc(constant.Statistics, statistics.VCJobInfoCollector)
}

func addEpRankTableFunc() {
	kube.AddPodFunc(constant.EpRankTable, jobv2.EpGlobalRankTableMassageCollector)
	kube.AddCmRankTableFunc(constant.EpRankTable, epranktable.InformerHandler)
}

func addSilentFaultFunc() {
	kube.AddCmRescheduleReasonFunc(constant.SilentFaultResource, silentfault.CmHandler)
}

func addResourceFunc() {
	kube.AddCmSwitchFunc(constant.Resource, faultmanager.SwitchInfoCollector)
	kube.AddCmNodeFunc(constant.Resource, faultmanager.NodeCollector)
	kube.AddCmDeviceFunc(constant.Resource, faultmanager.DeviceInfoCollector)
	kube.AddCmDpuFunc(constant.Resource, faultmanager.DpuInfoCollector)
	// UpdateNodeInfoCache must be before pingmesh
	kube.AddNodeFunc(constant.Resource, node.UpdateNodeInfoCache)
	kube.AddCmConfigPingMeshFunc(constant.Resource, pingmesh.ConfigCollector)
}

func addFuncAfterInformer() {
	kube.AddCmPubFaultFunc(constant.Resource, faultmanager.PubFaultCollector)
}

func main() {
	flag.Parse()
	info := ver.Get()
	if version {
		fmt.Printf("version=%s commit=%s branch=%s os=%s arch=%s goVersion= %s\n",
			info.Version, info.GitCommit, info.GitBranch, info.BuildOS, info.BuildArch, info.GoVersion)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := initLogger(ctx); err != nil {
		fmt.Printf("logger init failed: %v\n", err)
		return
	}
	if err := hzFlags.Serve(ctx); err != nil {
		hwlog.RunLog.Errorf("failed to start healthz server: %v", err)
		return
	}
	if !checkParameters() {
		return
	}
	hwlog.RunLog.Infof("clusterd starting and the version is %s", BuildVersion)
	if err := initK8sServer(); err != nil {
		hwlog.RunLog.Errorf("init k8s servers failed, error: %v", err)
		return
	}
	conf.TryLoadGlobalConfig()
	go conf.WatchGlobalConfig(ctx)
	// load the public fault config once before grpc/fault processing starts, so the
	// code-level check inside silent fault detection sees a populated cache
	publicfault.InitPubFaultCfg()
	// deal manually separate npu fault must before fault processor center
	dealManuallySeparateNPUFault(ctx)
	initGrpcServer(ctx)
	fdapi.StartFdOL()
	faultmanager.GlobalFaultProcessCenter.Work(ctx)
	startInformer(ctx)
	initStatisticModule(ctx)
	go job.RefreshFaultJobInfo(ctx)
	reportVersionToConfigMap(info, "clusterd")
	hwlog.RunLog.Info("clusterd starts to serve")
	signalCatch(cancel)
}

func initStatisticModule(ctx context.Context) {
	go statistics.GlobalJobCollectMgr.JobCollector(ctx)
	go statistics.GlobalJobOutputMgr.JobOutput(ctx)

	// fault relation
	go statistics.StatisticFault.UpdateFault(ctx)
	statistics.StatisticFault.LoadFaultData()
	silentfault.LoadSilentFaultCmInfo()
	schedulingexception.CheckSchedulingException(ctx, &schedulingexception.Config{})
}

func initGrpcServer(ctx context.Context) {
	keepAlive := keepalive.ServerParameters{
		Time:    time.Minute,
		Timeout: grpcKeepAliveTimeOut * time.Second,
	}
	keepAlivePolicy := keepalive.EnforcementPolicy{
		MinTime:             grpcKeepAliveInterval * time.Second,
		PermitWithoutStream: true,
	}
	server = sv.NewClusterInfoMgrServer([]grpc.ServerOption{
		grpc.MaxRecvMsgSize(constant.MaxGRPCRecvMsgSize),
		grpc.MaxSendMsgSize(constant.MaxGRPCSendMsgSize),
		grpc.MaxConcurrentStreams(constant.MaxGRPCConcurrentStreams),
		grpc.UnaryInterceptor(limitQPS),
		grpc.KeepaliveParams(keepAlive),
		grpc.KeepaliveEnforcementPolicy(keepAlivePolicy),
	})
	if err := server.Start(ctx, useProxy); err != nil {
		hwlog.RunLog.Errorf("clusterd grpc server start failed, error: %v", err)
	}
}

func initK8sServer() error {
	if err := kube.InitClientK8s(); err != nil {
		return fmt.Errorf("new client config err: %v", err)
	}
	vcK8sClient, err := kube.InitClientVolcano()
	if err != nil {
		return fmt.Errorf("new volcano client config err: %v", err)
	}
	if !kube.CheckVolcanoExist(vcK8sClient.ClientSet) {
		return fmt.Errorf("volcano not exist, please deploy volcano")
	}
	if _, err := kube.InitOperatorClient(); err != nil {
		return fmt.Errorf("new operator client config err: %v", err)
	}
	return nil
}

func init() {
	agreement.PrintAgreement()
	flag.BoolVar(&version, "version", false, "the version of the program")
	// hwlog configuration
	flag.IntVar(&hwLogConfig.LogLevel, "logLevel", 0,
		"Log level, -1-debug, 0-info, 1-warning, 2-error, 3-critical(default 0)")
	flag.IntVar(&hwLogConfig.MaxAge, "maxAge", hwlog.DefaultMinSaveAge,
		"Maximum number of days for backup run log files, range [7, 700] days")
	flag.StringVar(&hwLogConfig.LogFileName, "logFile", defaultLogFile,
		"Run log file path. if the file size exceeds 20MB, will be rotated")
	flag.IntVar(&hwLogConfig.MaxBackups, "maxBackups", hwlog.DefaultBackups,
		"Maximum number of backup operator logs, range is (0, 180]")
	flag.BoolVar(&useProxy, "useProxy", false, "use local grpc proxy")
}

func checkParameters() bool {
	return true
}

func signalCatch(cancel context.CancelFunc) {
	osSignalChan := util.NewSignalWatcher(syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL)
	if osSignalChan == nil {
		hwlog.RunLog.Error("create stop signal channel failed")
		return
	}
	select {
	case sig, sigEnd := <-osSignalChan:
		if !sigEnd {
			hwlog.RunLog.Info("catch system stop signal channel is closed")
			return
		}
		hwlog.RunLog.Infof("receive system signal: %s, ClusterD shutting down", sig.String())
		if server != nil {
			server.Stop(false)
		}
		cancel()
	}
}

func initLogger(ctx context.Context) error {
	// init hwlog
	if err := hwlog.InitRunLogger(hwLogConfig, ctx); err != nil {
		return fmt.Errorf("log init failed, error is %v", err)
	}
	if err := logs.InitJobEventLogger(ctx); err != nil {
		hwlog.RunLog.Errorf("JobEventLog init failed, error is %v", err)
		return fmt.Errorf("job event log init failed, error is %v", err)
	}
	if err := logs.InitGrpcEventLogger(ctx); err != nil {
		hwlog.RunLog.Errorf("GrpcEventLog init failed, error is %v", err)
		return fmt.Errorf("grpc event log init failed, error is %v", err)
	}
	return nil
}

func reportVersionToConfigMap(info ver.Info, componentName string) {
	cmData := map[string]string{componentName: ver.ToJSON(info)}
	newCM := &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      api.VersionName,
			Namespace: api.DLNamespace,
		},
		Data: cmData,
	}

	backoff := 1 * time.Second
	for attempt := 0; attempt < 3; attempt++ {
		_, err := kube.CreateConfigMap(newCM)
		if err == nil {
			return
		}
		if !errors.IsAlreadyExists(err) {
			hwlog.RunLog.Errorf("create cm failed, err is %v", err)
			break
		}

		_, err = kube.PatchCMData(api.VersionName, api.DLNamespace, cmData)
		if err == nil {
			return
		}
		hwlog.RunLog.Errorf("patch cm data failed, err is %v", err)
		time.Sleep(backoff)
		backoff *= 2
	}
	hwlog.RunLog.Errorf("failed to report %s version to configmap after 3 attempts", componentName)
}
