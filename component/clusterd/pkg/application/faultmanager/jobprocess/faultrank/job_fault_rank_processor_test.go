// Copyright 2024-2025 Huawei Technologies Co., Ltd.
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

// Package faultrank contain job fault rank process
package faultrank

import (
	"fmt"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	"k8s.io/api/core/v1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/application/faultmanager/cmprocess/recoverinplace"
	"clusterd/pkg/application/faultmanager/cmprocess/retry"
	"clusterd/pkg/application/faultmanager/jobprocess/relationfault"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/job"
	"clusterd/pkg/domain/pod"
	"clusterd/pkg/domain/podgroup"
	"clusterd/pkg/interface/kube"
)

const (
	// jobId job id
	jobId   = "Job"
	podUid  = "pod1"
	podRank = "0"
	// nodeName node name
	nodeName       = "Node"
	deviceNumOfPod = 8
	deviceId0      = "0"
	deviceId1      = "1"
	rankId0        = "0"
	rankId1        = "1"
	rankId8        = "8"
	deviceName0    = "Ascend910-0"
	deviceName1    = "Ascend910-1"
	deviceName2    = "Ascend910-2"
)

func TestMain(m *testing.M) {
	hwLogConfig := &hwlog.LogConfig{LogFileName: "testdata/clusterd.log"}
	hwLogConfig.MaxBackups = hwlog.DefaultMaxBackups
	hwLogConfig.MaxAge = hwlog.DefaultMinSaveAge
	hwLogConfig.LogLevel = constant.DefaultLogLevel
	if err := hwlog.InitRunLogger(hwLogConfig, nil); err != nil {
		fmt.Printf("hwlog init failed, error is %v\n", err)
		return
	}
	m.Run()
}

func getDemoJobServerMap() constant.JobServerInfoMap {
	return constant.JobServerInfoMap{
		InfoMap: map[string]map[string]constant.ServerHccl{
			jobId: {
				nodeName: constant.ServerHccl{
					DeviceList: []constant.Device{{
						DeviceID: "0",
						RankID:   "0",
					}, {
						DeviceID: "1",
						RankID:   "1",
					}},
				},
			},
		},
	}
}

func TestFaultProcessorImplProcess(t *testing.T) {
	t.Run("test node fail, job fault rank list should correct", func(t *testing.T) {
		jobServerMap := getDemoJobServerMap()
		mockKube := gomonkey.ApplyFunc(kube.GetNode, func(name string) *v1.Node {
			return nil
		})
		mockJob := gomonkey.ApplyFunc(job.GetJobServerInfoMap, func() constant.JobServerInfoMap {
			return jobServerMap
		})
		mockPod := gomonkey.ApplyFunc(pod.GetPodDeviceNumByJobId, func(jobId string) int {
			return deviceNumOfPod
		}).ApplyFunc(pod.GetSimplePodByJobId, func(jobId string) map[string]*constant.SimplePodInfo {
			return map[string]*constant.SimplePodInfo{
				podUid: {
					PodUid:  podUid,
					PodRank: podRank,
				},
			}
		})
		defer func() {
			mockKube.Reset()
			mockJob.Reset()
			mockPod.Reset()
		}()
		JobFaultRankProcessor.Process(constant.AllConfigmapContent{
			DeviceCm: make(map[string]*constant.AdvanceDeviceFaultCm),
			SwitchCm: make(map[string]*constant.SwitchInfo),
			NodeCm:   make(map[string]*constant.NodeInfo),
		})
		faultRankInfos := JobFaultRankProcessor.GetJobFaultRankInfos()
		if len(faultRankInfos[jobId].FaultList) != len(jobServerMap.InfoMap[jobId][nodeName].DeviceList) {
			t.Error("TestFaultProcessorImplProcess fail")
		}
	})
}

func TestJobRankFaultInfoProcessorCanDoStepRetry(t *testing.T) {
	t.Run("TestJobRankFaultInfoProcessorCanDoStepRetry", func(t *testing.T) {
		patches := gomonkey.ApplyPrivateMethod(retry.RetryProcessor, "GetRetryDeviceFromJob",
			func(jobId, nodeName, deviceName string) (constant.RetryDeviceInfo, bool) {
				return constant.RetryDeviceInfo{FaultDetail: constant.DeviceFaultDetail{FaultTime: 0, RecoverTime: 0, CompleteTime: 0}}, true
			})
		defer patches.Reset()
		retry := JobFaultRankProcessor.canDoStepRetry("jobId", "nodeName", "deviceName")
		if !retry {
			t.Error("TestJobRankFaultInfoProcessorCanDoStepRetry")
		}
	})
}

func TestUceInBusinessPlane(t *testing.T) {
	t.Run("TestUceInBusinessPlane", func(t *testing.T) {
		patches := gomonkey.ApplyPrivateMethod(retry.RetryProcessor, "GetRetryDeviceFromJob",
			func(jobId, nodeName, deviceName string) (constant.RetryDeviceInfo, bool) {
				return constant.RetryDeviceInfo{FaultDetail: constant.DeviceFaultDetail{
					FaultTime:    0,
					RecoverTime:  0,
					CompleteTime: 0,
					FaultType:    constant.UceFaultType,
				}}, true
			})
		defer patches.Reset()
		_, isUceInBusinessPlane := JobFaultRankProcessor.retryInBusinessPlane("jobId", "nodeName", "deviceName")
		if isUceInBusinessPlane {
			t.Error("TestUceInBusinessPlane")
		}
	})
}

func TestGetHealthState(t *testing.T) {
	convey.Convey("getHealthState", t, func() {
		convey.Convey("01-FaultLevel has SeparateNPU, should return UnHealthyState", func() {
			faultLilst := []constant.FaultRank{
				{FaultLevel: constant.SeparateNPU},
				{FaultLevel: constant.SubHealthFault}}
			convey.So(getHealthState(faultLilst, []string{}, nil),
				convey.ShouldEqual, constant.UnHealthyState)
		})
		convey.Convey("02-nodeStatusList has unHealthy status, should return UnHealthyState",
			func() {
				nodeStatusList := []string{constant.UnHealthyState, constant.SubHealthyState}
				status := getHealthState(nil, nodeStatusList, nil)
				convey.So(status == constant.UnHealthyState, convey.ShouldBeTrue)
			})
		convey.Convey("03-PodStrategiesMaps has Separate strategy, should return UnHealthyState",
			func() {
				PodStrategiesMaps := map[string]string{
					"pod1": constant.SeparateFaultStrategy,
					"pod2": constant.SubHealthFaultStrategy,
				}
				status := getHealthState(nil, nil, PodStrategiesMaps)
				convey.So(status == constant.UnHealthyState, convey.ShouldBeTrue)
			})
		convey.Convey("04-SubHealthy status, should return SubHealthyState", func() {
			PodStrategiesMaps := map[string]string{
				"pod2": constant.SubHealthFaultStrategy,
			}
			nodeStatusList := []string{constant.SubHealthyState}
			faultLilst := []constant.FaultRank{{FaultLevel: constant.SubHealthFault}}
			status := getHealthState(faultLilst, nodeStatusList, PodStrategiesMaps)
			convey.So(status == constant.SubHealthyState, convey.ShouldBeTrue)
		})
		convey.Convey("05-Healthy status, should return HealthyState", func() {
			status := getHealthState(nil, nil, nil)
			convey.So(status == constant.HealthyState, convey.ShouldBeTrue)
		})
	})
}

func TestFindFaultRankForJob(t *testing.T) {
	convey.Convey("Test findFaultRankForJob", t, func() {
		processor := &jobRankFaultInfoProcessor{}
		testNoDevicesOnNode(processor)
		testUceInManagementPlane(processor)
		testUceInBusinessPlane(processor)
		testSilentFault(processor)
	})
}

func testSilentFault(processor *jobRankFaultInfoProcessor) {
	convey.Convey("When silent fault in device fault list", func() {
		nodeDeviceInfoMap := map[string]*constant.AdvanceDeviceFaultCm{
			"node1": {
				DeviceType: "server-type",
				FaultDeviceList: map[string][]constant.DeviceFault{
					"server-type-0": {
						{FaultCode: constant.SilentFaultCode, FaultLevel: constant.SilentFault},
					},
				},
			},
		}
		serverList := map[string]constant.ServerHccl{
			"node1": {
				DeviceList: []constant.Device{
					{DeviceID: "0", RankID: "0"},
				},
			},
		}

		patches := gomonkey.ApplyPrivateMethod(processor, "retryInBusinessPlane",
			func(_ *jobRankFaultInfoProcessor, jobId, nodeName, deviceName string) (constant.DeviceFaultDetail, bool) {
				return constant.DeviceFaultDetail{}, false
			})
		defer patches.Reset()

		faultRanks := processor.findFaultRankForJob(
			nodeDeviceInfoMap["node1"], "node1", serverList, &jobPodInfoMap{
				podOfRank: map[string]*constant.SimplePodInfo{
					podRank: {
						PodUid:  podUid,
						PodRank: podRank,
					},
				},
				deviceNumOfPod: deviceNumOfPod,
				jobId:          jobId,
			})
		convey.So(faultRanks, convey.ShouldBeEmpty)
	})
}

func testNoDevicesOnNode(processor *jobRankFaultInfoProcessor) {
	convey.Convey("When no devices on node", func() {
		nodeDeviceInfoMap := map[string]*constant.AdvanceDeviceFaultCm{
			"node1": {
				DeviceType:      "server-type",
				FaultDeviceList: map[string][]constant.DeviceFault{},
			},
		}
		serverList := map[string]constant.ServerHccl{
			"node1": {
				DeviceList: []constant.Device{},
			},
		}

		faultRanks := processor.findFaultRankForJob(
			nodeDeviceInfoMap["node1"], "node1", serverList, &jobPodInfoMap{
				podOfRank: map[string]*constant.SimplePodInfo{
					podRank: {
						PodUid:  podUid,
						PodRank: podRank,
					},
				},
				deviceNumOfPod: deviceNumOfPod,
				jobId:          jobId,
			})
		convey.So(faultRanks, convey.ShouldBeEmpty)
	})
}

func testUceInManagementPlane(processor *jobRankFaultInfoProcessor) {
	convey.Convey("When UCE fault in management plane", func() {
		nodeDeviceInfoMap := map[string]*constant.AdvanceDeviceFaultCm{
			"node1": {
				DeviceType: "server-type",
				FaultDeviceList: map[string][]constant.DeviceFault{
					"server-type-1": {
						{FaultCode: constant.UceFaultCode, FaultLevel: constant.RestartBusiness},
					},
				},
				CardUnHealthy: []string{"server-type-1"},
			},
		}
		serverList := map[string]constant.ServerHccl{
			"node1": {
				DeviceList: []constant.Device{
					{DeviceID: "1", RankID: "1"},
				},
			},
		}

		patches := gomonkey.ApplyPrivateMethod(processor, "canDoStepRetry",
			func(_ *jobRankFaultInfoProcessor, jobId, nodeName, deviceName string) bool {
				return true
			})
		defer patches.Reset()

		faultRanks := processor.findFaultRankForJob(
			nodeDeviceInfoMap["node1"], "node1", serverList, &jobPodInfoMap{
				podOfRank: map[string]*constant.SimplePodInfo{
					podRank: {
						PodUid:  podUid,
						PodRank: podRank,
					},
				},
				deviceNumOfPod: deviceNumOfPod,
				jobId:          jobId,
			})
		convey.So(faultRanks, convey.ShouldHaveLength, 1)
		convey.So(faultRanks[0].FaultCode, convey.ShouldEqual, constant.UceFaultCode)
		convey.So(faultRanks[0].DoStepRetry, convey.ShouldBeTrue)
	})
}

func testUceInBusinessPlane(processor *jobRankFaultInfoProcessor) {
	convey.Convey("When UCE fault in business plane", func() {
		nodeDeviceInfoMap := map[string]*constant.AdvanceDeviceFaultCm{
			"node1": {
				DeviceType:      "server-type",
				FaultDeviceList: map[string][]constant.DeviceFault{},
			},
		}
		serverList := map[string]constant.ServerHccl{
			"node1": {
				DeviceList: []constant.Device{
					{DeviceID: "1", RankID: "1"},
				},
			},
		}

		patches := gomonkey.ApplyPrivateMethod(processor, "canDoStepRetry",
			func(_ *jobRankFaultInfoProcessor, jobId, nodeName, deviceName string) bool {
				return true
			})
		defer patches.Reset()

		patches.ApplyPrivateMethod(processor, "retryInBusinessPlane",
			func(_ *jobRankFaultInfoProcessor, jobId, nodeName, deviceName string) (constant.DeviceFaultDetail, bool) {
				return constant.DeviceFaultDetail{
					FaultType: constant.UceFaultType,
				}, true
			})

		faultRanks := processor.findFaultRankForJob(
			nodeDeviceInfoMap["node1"], "node1", serverList, &jobPodInfoMap{
				podOfRank: map[string]*constant.SimplePodInfo{
					podRank: {
						PodUid:  podUid,
						PodRank: podRank,
					},
				},
				deviceNumOfPod: deviceNumOfPod,
				jobId:          jobId,
			})
		convey.So(faultRanks, convey.ShouldHaveLength, 1)
		convey.So(faultRanks[0].FaultCode, convey.ShouldEqual, constant.UceFaultCode)
		convey.So(faultRanks[0].DoStepRetry, convey.ShouldBeTrue)
	})
}

func TestGetJobFaultRankInfosFilterLevel(t *testing.T) {
	convey.Convey("Test GetJobFaultRankInfosFilterLevel", t, func() {
		processor := &jobRankFaultInfoProcessor{}

		testNilJobFaultRankInfos(processor)
		testFilterFaultLevel(processor)
	})
}

func testNilJobFaultRankInfos(processor *jobRankFaultInfoProcessor) {
	convey.Convey("When jobFaultRankInfos is nil", func() {
		patches := gomonkey.ApplyMethod(processor, "GetJobFaultRankInfos",
			func(_ *jobRankFaultInfoProcessor) map[string]constant.JobFaultInfo {
				return nil
			})
		defer patches.Reset()

		result := processor.GetJobFaultRankInfosFilterLevel([]string{"RestartBusiness"})
		convey.So(result, convey.ShouldBeNil)
	})
}

func testFilterFaultLevel(processor *jobRankFaultInfoProcessor) {
	convey.Convey("When filtering fault level", func() {
		jobFaultRankInfos := map[string]constant.JobFaultInfo{
			"job1": {
				FaultList: []constant.FaultRank{
					{FaultLevel: "RestartBusiness"},
					{FaultLevel: "NoRestart"},
				},
			},
		}

		patches := gomonkey.ApplyMethod(processor, "GetJobFaultRankInfos",
			func(_ *jobRankFaultInfoProcessor) map[string]constant.JobFaultInfo {
				return jobFaultRankInfos
			})
		defer patches.Reset()

		result := processor.GetJobFaultRankInfosFilterLevel([]string{"RestartBusiness"})
		convey.So(result, convey.ShouldNotBeNil)
		convey.So(result["job1"].FaultList, convey.ShouldHaveLength, 1)
		convey.So(result["job1"].FaultList[0].FaultLevel, convey.ShouldEqual, "NoRestart")
	})
}

func TestGetFaultDeviceInfo(t *testing.T) {
	const nodeSN = "fakeNodeSN"
	convey.Convey("Test GetFaultDeviceInfo by faultRank,nodeInfo and switchInfo", t, func() {
		server := &constant.ServerHccl{
			ServerName: nodeName,
			ServerSN:   nodeSN,
			ServerID:   "1",
		}
		testGetFautDeviceInfoByFaultRank(server, nodeSN)
		testGetFaultDeviceInfoByNodeInfo(server, nodeSN)
		testGetFaultDeviceInfoBySwitchInfo(server, nodeSN)
	})
}

func testGetFautDeviceInfoByFaultRank(server *constant.ServerHccl, nodeSN string) {
	convey.Convey("Test getFautDeviceInfoByFaultRank", func() {
		faultRankList := []constant.FaultRank{{
			FaultCode: "code1", FaultLevel: constant.RestartBusiness, DeviceId: "0"},
		}
		faultDeviceList := getFautDeviceInfoByFaultRank(server, faultRankList)
		convey.So(faultDeviceList, convey.ShouldHaveLength, 1)
		convey.So(faultDeviceList, convey.ShouldResemble, []constant.FaultDevice{
			{ServerName: nodeName, ServerSN: nodeSN, ServerId: "1", DeviceId: "0", FaultCode: "code1",
				FaultLevel: constant.RestartBusiness, DeviceType: constant.FaultTypeNPU},
		})
	})
}

func testGetFaultDeviceInfoByNodeInfo(server *constant.ServerHccl, nodeSN string) {
	fauleDeviceLen := 2
	convey.Convey("Test getFaultDeviceInfoByNodeInfo", func() {
		nodeInfo := &constant.NodeInfo{
			NodeInfoNoName: constant.NodeInfoNoName{FaultDevList: []*constant.FaultDev{
				{DeviceType: "CPU", DeviceId: 0, FaultCode: []string{"code1", "code2"},
					FaultLevel: constant.PreSeparateFault},
			}}}
		faultDeviceList := getFaultDeviceInfoByNodeInfo(server, nodeInfo)
		convey.So(faultDeviceList, convey.ShouldHaveLength, fauleDeviceLen)
		convey.So(faultDeviceList, convey.ShouldResemble, []constant.FaultDevice{
			{ServerName: nodeName, ServerSN: nodeSN, ServerId: "1", DeviceId: "0", FaultCode: "code1",
				FaultLevel: constant.PreSeparateFault, DeviceType: "CPU"},
			{ServerName: nodeName, ServerSN: nodeSN, ServerId: "1", DeviceId: "0", FaultCode: "code2",
				FaultLevel: constant.PreSeparateFault, DeviceType: "CPU"},
		})
	})
}

func testGetFaultDeviceInfoBySwitchInfo(server *constant.ServerHccl, nodeSN string) {
	convey.Convey("Test getFaultDeviceInfoBySwitchInfo", func() {
		switchInfo := &constant.SwitchInfo{
			SwitchFaultInfo: constant.SwitchFaultInfo{
				FaultInfo: []constant.SimpleSwitchFaultInfo{{AssembledFaultCode: "code1"},
					{AssembledFaultCode: "code2"}},
				FaultLevel: constant.PreSeparateFaultLevelStr,
			},
		}
		faultDeviceList := getFaultDeviceInfoBySwitchInfo(server, switchInfo)
		convey.So(faultDeviceList, convey.ShouldResemble, []constant.FaultDevice{
			{ServerName: nodeName, ServerSN: nodeSN, ServerId: "1", DeviceId: constant.EmptyDeviceId,
				FaultCode: "code1", SwitchChipId: "0", SwitchPortId: "0", SwitchFaultTime: "0",
				FaultLevel: constant.PreSeparateFaultLevelStr, DeviceType: constant.FaultTypeSwitch},
			{ServerName: nodeName, ServerSN: nodeSN, ServerId: "1", DeviceId: constant.EmptyDeviceId,
				FaultCode: "code2", SwitchChipId: "0", SwitchPortId: "0", SwitchFaultTime: "0",
				FaultLevel: constant.PreSeparateFaultLevelStr, DeviceType: constant.FaultTypeSwitch},
		})
	})
}

func TestGetFaultCodeByNodeInfo(t *testing.T) {
	convey.Convey("Test getFaultCodeByNodeInfo", t, func() {
		nodeInfo := &constant.NodeInfo{
			NodeInfoNoName: constant.NodeInfoNoName{FaultDevList: []*constant.FaultDev{
				{FaultCode: []string{"code1", "code2"}},
				{FaultCode: []string{"code2", "code3"}},
			}},
		}
		codeList := getFaultCodeByNodeInfo(nodeInfo)
		convey.So(codeList, convey.ShouldResemble, []string{"code1", "code2", "code3"})
	})
}

func TestGetFaultCodeBySwitchInfo(t *testing.T) {
	convey.Convey("Test getFaultCodeBySwitchInfo", t, func() {
		switchInfo := &constant.SwitchInfo{
			SwitchFaultInfo: constant.SwitchFaultInfo{FaultInfo: []constant.SimpleSwitchFaultInfo{
				{AssembledFaultCode: "code1"}, {AssembledFaultCode: "code2"},
			}},
		}
		codeList := getFaultCodeBySwitchInfo(switchInfo)
		convey.So(codeList, convey.ShouldResemble, []string{"code1", "code2"})
	})
}

func TestAppendFilterFaultCodeAndLevel(t *testing.T) {
	convey.Convey("Test appendFilterFaultCodeAndLevel", t, func() {
		filterFault := map[string]string{
			constant.UceFaultCode: "level1",
			"fakeCode1":           "level2",
			"fakeCode2":           "level3",
		}
		patches := gomonkey.ApplyPrivateMethod(recoverinplace.RecoverInplaceProcessor, "GetFilterFaultCodeAndLevel",
			func(jobId, nodeName, deviceName string) map[string]string {
				return filterFault
			}).ApplyFuncReturn(podgroup.JudgeRetryByJobKey, true)
		defer patches.Reset()
		faultList := []constant.DeviceFault{{FaultCode: "fakeCode1", FaultLevel: "level3"}}
		codeList := JobFaultRankProcessor.appendFilterFaultCodeAndLevel("", "", "", faultList)
		listLength := 2
		convey.So(len(codeList), convey.ShouldEqual, listLength)
		convey.So(codeList, convey.ShouldResemble, []constant.DeviceFault{
			{FaultCode: "fakeCode2", FaultLevel: "level3"},
			{FaultCode: "fakeCode1", FaultLevel: "level3"},
		})
	})
}

func TestGetFaultDeviceInfoByRelationFault(t *testing.T) {
	server := &constant.ServerHccl{ServerName: "nodeName", ServerSN: "nodeSN", ServerID: "nodeID"}
	convey.Convey("Test GetJobFaultRankInfosFilterLevel", t, func() {
		testGetFaultDeviceInfoByRelationFault1(server)
		testGetFaultDeviceInfoByRelationFault2(server)
		testGetFaultDeviceInfoByRelationFault3(server)
	})
}

func testGetFaultDeviceInfoByRelationFault1(server *constant.ServerHccl) {
	convey.Convey("switch type relation fault, should add to fault list", func() {
		relationFault := []*constant.FaultInfo{
			{FaultType: constant.SwitchFaultType, NPUName: constant.AllCardId,
				FaultCode: "[0x08520003,na,L2,na]", ExecutedStrategy: constant.SeparateFaultStrategy},
		}
		wantFaultList := []constant.FaultDevice{
			{ServerName: "nodeName", ServerSN: "nodeSN", ServerId: "nodeID", DeviceId: constant.EmptyDeviceId,
				FaultCode: "[0x08520003,na,L2,na]", FaultLevel: constant.SeparateFaultStrategy,
				DeviceType: constant.FaultTypeSwitch, SwitchChipId: "0", SwitchPortId: "0", SwitchFaultTime: "0"},
		}
		patches := gomonkey.ApplyPrivateMethod(relationfault.RelationProcessor, "GetRelationFaultInfo",
			func(jobId, nodeName string) []*constant.FaultInfo {
				return relationFault
			})
		defer patches.Reset()
		faultList := getFaultDeviceInfoByRelationFault("", "", server)
		convey.So(faultList, convey.ShouldResemble, wantFaultList)
	})
}

func testGetFaultDeviceInfoByRelationFault2(server *constant.ServerHccl) {
	convey.Convey("device type relation fault,should add to fault list", func() {
		relationFault := []*constant.FaultInfo{
			{FaultType: constant.DeviceFaultType, NPUName: api.Ascend910MinuxPrefix + "1",
				FaultCode: "81078603", ExecutedStrategy: constant.SubHealthFaultStrategy},
		}
		wantFaultList := []constant.FaultDevice{
			{ServerName: "nodeName", ServerSN: "nodeSN", ServerId: "nodeID", DeviceId: "1",
				FaultCode: "81078603", FaultLevel: constant.SubHealthFaultStrategy,
				DeviceType: constant.FaultTypeNPU},
		}
		patches := gomonkey.ApplyPrivateMethod(relationfault.RelationProcessor, "GetRelationFaultInfo",
			func(jobId, nodeName string) []*constant.FaultInfo {
				return relationFault
			})
		defer patches.Reset()
		faultList := getFaultDeviceInfoByRelationFault("", "", server)
		convey.So(faultList, convey.ShouldResemble, wantFaultList)
	})
}

func testGetFaultDeviceInfoByRelationFault3(server *constant.ServerHccl) {
	convey.Convey("invalid fault type, should not add to fault list", func() {
		relationFault := []*constant.FaultInfo{
			{FaultType: "", NPUName: api.Ascend910MinuxPrefix + "1",
				FaultCode: "81078603", ExecutedStrategy: constant.SubHealthFaultStrategy},
		}
		wantFaultList := make([]constant.FaultDevice, 0)
		patches := gomonkey.ApplyPrivateMethod(relationfault.RelationProcessor, "GetRelationFaultInfo",
			func(jobId, nodeName string) []*constant.FaultInfo {
				return relationFault
			})
		defer patches.Reset()
		faultList := getFaultDeviceInfoByRelationFault("", "", server)
		convey.So(faultList, convey.ShouldResemble, wantFaultList)
	})
}

func TestFindFaultDeviceListForEmptyServerList(t *testing.T) {
	convey.Convey("Test findFaultDeviceListForEmptyServerList", t, func() {
		severs := map[string]constant.ServerHccl{
			"nodeName": {ServerName: "nodeName", ServerSN: "nodeSN", ServerID: "nodeID"},
		}
		patch := gomonkey.ApplyFuncReturn(pod.ConstructServersByJobKey, severs).
			ApplyFuncReturn(kube.GetNode, &v1.Node{Status: v1.NodeStatus{
				Conditions: []v1.NodeCondition{{Type: v1.NodeReady, Status: v1.ConditionFalse}}}})
		defer patch.Reset()
		processor := &jobRankFaultInfoProcessor{}
		nodeInfo := &constant.NodeInfo{
			NodeInfoNoName: constant.NodeInfoNoName{FaultDevList: []*constant.FaultDev{
				{DeviceType: "CPU", DeviceId: 0, FaultCode: []string{"code1", "code2"},
					FaultLevel: constant.PreSeparateFault},
			}}}
		ret := processor.findFaultDeviceListForEmptyServerList("job1",
			map[string]*constant.NodeInfo{"nodeName": nodeInfo})
		convey.ShouldResemble(ret, []constant.FaultDevice{
			{ServerName: "nodeName", ServerSN: "nodeSN", ServerId: "nodeID", DeviceId: "0",
				FaultCode: "code1,code2", FaultLevel: constant.PreSeparateFault, DeviceType: "CPU"},
			{ServerName: "nodeName", ServerSN: "nodeSN", ServerId: "nodeID", DeviceId: constant.EmptyDeviceId,
				FaultCode: "", FaultLevel: constant.SeparateNPU, DeviceType: constant.FaultTypeNode},
		})
	})
}

func TestGetDeviceId(t *testing.T) {
	convey.Convey("When fault type is SwitchFaultType", t, func() {
		fault := &constant.FaultInfo{
			FaultType: constant.SwitchFaultType,
		}
		result, err := getDeviceId(fault)
		convey.So(err, convey.ShouldBeNil)
		convey.So(result, convey.ShouldEqual, constant.EmptyDeviceId)
	})
	convey.Convey("When fault type is DeviceFaultType with valid NPUName", t, func() {
		fault := &constant.FaultInfo{
			FaultType: constant.DeviceFaultType,
			NPUName:   "npu-123",
		}
		result, err := getDeviceId(fault)
		convey.So(err, convey.ShouldBeNil)
		convey.So(result, convey.ShouldEqual, "123")
	})
	convey.Convey("When fault type is DeviceFaultType with invalid NPUName", t, func() {
		fault := &constant.FaultInfo{
			FaultType: constant.DeviceFaultType,
			NPUName:   "invalid-npu-name",
		}
		result, err := getDeviceId(fault)
		convey.So(err, convey.ShouldNotBeNil)
		convey.So(result, convey.ShouldEqual, "")
	})

	convey.Convey("When fault type is unknown", t, func() {
		fault := &constant.FaultInfo{
			FaultType: "unknown",
		}
		result, err := getDeviceId(fault)
		convey.So(err, convey.ShouldNotBeNil)
		convey.So(result, convey.ShouldEqual, "")
	})
}

func TestConvertRelationFaultLevel(t *testing.T) {
	convey.Convey("Test convertRelationFaultLevel function with gomonkey", t, func() {
		patches := gomonkey.ApplyGlobalVar(&relationFaultLevelMap, map[string]string{
			"testLevel1": "convertedLevel1",
			"testLevel2": "convertedLevel2",
		})
		defer patches.Reset()
		convey.Convey("When level exists in map, should return converted level", func() {
			result := convertRelationFaultLevel("testLevel1")
			convey.So(result, convey.ShouldEqual, "convertedLevel1")
		})
		convey.Convey("When level does not exist in map, should return original level", func() {
			result := convertRelationFaultLevel("nonExistentLevel")
			convey.So(result, convey.ShouldEqual, "nonExistentLevel")
		})
	})
}

func TestBuildFaultRankCache(t *testing.T) {
	convey.Convey("Test buildFaultRankCache function", t, func() {
		testCases := buildTestCases()

		for _, tc := range testCases {
			convey.Convey(tc.name, func() {
				result := buildFaultRankCache(tc.server, tc.podInfos)
				convey.So(result, convey.ShouldResemble, tc.expectedResult)
			})
		}
	})
}

type testCase struct {
	name           string
	server         *constant.ServerHccl
	podInfos       *jobPodInfoMap
	expectedResult map[string]constant.FaultRank
	expectError    bool
}

func buildTestCases() []testCase {
	return []testCase{
		{
			name: "Normal case with multiple devices",
			server: &constant.ServerHccl{
				DeviceList: []constant.Device{
					{DeviceID: deviceId0, RankID: rankId0},
					{DeviceID: deviceId1, RankID: rankId8},
				},
			},
			podInfos: &jobPodInfoMap{
				podOfRank: map[string]*constant.SimplePodInfo{
					deviceId0: {PodUid: "pod-0", PodRank: rankId0},
					deviceId1: {PodUid: "pod-1", PodRank: rankId1},
				},
				deviceNumOfPod: deviceNumOfPod,
			},
			expectedResult: map[string]constant.FaultRank{
				deviceId0: {
					RankId:   rankId0,
					PodUid:   "pod-0",
					PodRank:  rankId0,
					DeviceId: deviceId0,
				},
				deviceId1: {
					RankId:   rankId8,
					PodUid:   "pod-1",
					PodRank:  rankId1,
					DeviceId: deviceId1,
				},
			},
			expectError: false,
		},
		{
			name: "Empty device list",
			server: &constant.ServerHccl{
				DeviceList: []constant.Device{},
			},
			podInfos: &jobPodInfoMap{
				podOfRank:      map[string]*constant.SimplePodInfo{},
				deviceNumOfPod: deviceNumOfPod,
			},
			expectedResult: map[string]constant.FaultRank{},
			expectError:    false,
		},
	}
}

func TestGetUnhealthyDevicesSet(t *testing.T) {
	convey.Convey("Test getUnhealthyDevicesSet", t, func() {
		convey.Convey("test getUnhealthyDevicesSet", func() {
			advDevInfo := &constant.AdvanceDeviceFaultCm{
				CardUnHealthy:    []string{deviceName0},
				NetworkUnhealthy: []string{deviceName1},
			}
			result := getUnhealthyDevicesSet(advDevInfo)
			convey.So(result.Has(deviceName0), convey.ShouldBeTrue)
			convey.So(result.Has(deviceName1), convey.ShouldBeTrue)
			convey.So(result.Has(deviceName2), convey.ShouldBeFalse)
		})
	})
}

func TestGetFaultListInfoByRelationFault(t *testing.T) {
	convey.Convey("Test getFaultListInfoByRelationFault", t, func() {
		convey.Convey("test getFaultListInfoByRelationFault", func() {
			server := &constant.ServerHccl{
				DeviceList: []constant.Device{
					{RankID: rankId0, DeviceID: deviceId0, DeviceIP: ""},
					{RankID: rankId1, DeviceID: deviceId1, DeviceIP: ""},
				},
			}
			podInfos := &jobPodInfoMap{
				deviceNumOfPod: deviceNumOfPod,
				podOfRank: map[string]*constant.SimplePodInfo{
					rankId0: {PodUid: "pod-0", PodRank: rankId0},
				},
			}
			relationFault := []*constant.FaultInfo{
				{FaultType: constant.DeviceFaultType, NPUName: "invalid-npu-name",
					FaultCode: "81078601", ExecutedStrategy: constant.SeparateFaultStrategy},
				{FaultType: constant.DeviceFaultType, NPUName: deviceName2,
					FaultCode: "81078602", ExecutedStrategy: constant.SeparateFaultStrategy},
				{FaultType: constant.DeviceFaultType, NPUName: deviceName0,
					FaultCode: "81078603", ExecutedStrategy: constant.SeparateFaultStrategy},
				{FaultType: constant.SwitchFaultType, NPUName: "",
					FaultCode: "[0x08520003,na,L2,na]", ExecutedStrategy: constant.SeparateFaultStrategy},
			}
			patches := gomonkey.ApplyPrivateMethod(relationfault.RelationProcessor, "GetRelationFaultInfo",
				func(jobId, nodeName string) []*constant.FaultInfo {
					return relationFault
				})
			defer patches.Reset()
			ret := getFaultListInfoByRelationFault("", "", server, podInfos)
			wantRet := []constant.FaultRank{
				{RankId: rankId0, PodUid: "pod-0", PodRank: rankId0, FaultCode: "81078603",
					FaultLevel: constant.SeparateFault, DeviceId: deviceId0},
				{RankId: rankId0, PodUid: "pod-0", PodRank: rankId0, FaultCode: "[0x08520003,na,L2,na]",
					FaultLevel: constant.SeparateFault, DeviceId: deviceId0},
				{RankId: rankId1, PodUid: "pod-0", PodRank: rankId0, FaultCode: "[0x08520003,na,L2,na]",
					FaultLevel: constant.SeparateFault, DeviceId: deviceId1},
			}
			convey.So(ret, convey.ShouldResemble, wantRet)
		})
	})
}

func TestMatchNpu(t *testing.T) {
	convey.Convey("Test matchNpu compares device DeviceID with affected NPU index", t, func() {
		convey.Convey("empty device id returns false", func() {
			convey.So(matchNpu(constant.Device{DeviceID: ""}, 0), convey.ShouldBeFalse)
		})
		convey.Convey("matched id returns true, unmatched returns false", func() {
			convey.So(matchNpu(constant.Device{DeviceID: "1"}, 1), convey.ShouldBeTrue)
			convey.So(matchNpu(constant.Device{DeviceID: "1"}, 2), convey.ShouldBeFalse)
		})
	})
}

func TestMapDpuFaultLevel(t *testing.T) {
	convey.Convey("Test mapDpuFaultLevel maps DPU fault level to clusterd level", t, func() {
		convey.Convey("SubHealthFault and NotHandleFault pass through", func() {
			convey.So(mapDpuFaultLevel(constant.SubHealthFault), convey.ShouldEqual, constant.SubHealthFault)
			convey.So(mapDpuFaultLevel(constant.NotHandleFault), convey.ShouldEqual, constant.NotHandleFault)
		})
		convey.Convey("SeparateDPU maps to SeparateNPU, unknown level maps to NotHandleFault", func() {
			convey.So(mapDpuFaultLevel(constant.SeparateDPU), convey.ShouldEqual, constant.SeparateNPU)
			convey.So(mapDpuFaultLevel("UnknownLevel"), convey.ShouldEqual, constant.NotHandleFault)
		})
	})
}

func TestGetDpuFaultRankAndDevice0(t *testing.T) {
	convey.Convey("Test getDpuFaultRankAndDevice filters by RDMA and nil dpuInfos", t, func() {
		server := constant.ServerHccl{
			ServerName: nodeName,
			ServerSN:   "nodeSN",
			ServerID:   "nodeID",
			DeviceList: []constant.Device{
				{DeviceID: "0", RankID: "0"},
				{DeviceID: "1", RankID: "1"},
			},
		}
		info := &jobPodInfoMap{
			podOfRank:      map[string]*constant.SimplePodInfo{"0": {PodUid: podUid, PodRank: "0"}},
			deviceNumOfPod: deviceNumOfPod,
			jobId:          jobId,
		}
		dpuInfos := map[string]*constant.DpuInfo{
			constant.DpuInfoPrefix + nodeName: {
				DpuInfoCfg: constant.DpuInfoCfg{
					DPUInfo: constant.DpuInfoBody{
						DPUList: []constant.DpuItem{
							{DeviceID: "0x8200", AffectedNPU: []int{0, 1},
								FaultList: []constant.DpuFaultDetail{
									{FaultCode: "21000023", FaultLevel: constant.SubHealthFault},
								}},
						},
					},
				},
			},
		}

		convey.Convey("job not using RDMA returns empty", func() {
			patches := gomonkey.ApplyFunc(isJobUseRdmaOnNode, func(n string, node *v1.Node, i *jobPodInfoMap) bool { return false })
			defer patches.Reset()
			ranks, devices := getDpuFaultRankAndDevice(jobId, nodeName, nil, server, info, dpuInfos)
			convey.So(ranks, convey.ShouldBeEmpty)
			convey.So(devices, convey.ShouldBeEmpty)
		})

		convey.Convey("dpuInfos nil returns empty even if job uses RDMA", func() {
			patches := gomonkey.ApplyFunc(isJobUseRdmaOnNode, func(n string, node *v1.Node, i *jobPodInfoMap) bool { return true })
			defer patches.Reset()
			ranks, devices := getDpuFaultRankAndDevice(jobId, nodeName, nil, server, info, nil)
			convey.So(ranks, convey.ShouldBeEmpty)
			convey.So(devices, convey.ShouldBeEmpty)
		})
	})
}

func TestGetDpuFaultRankAndDevice01(t *testing.T) {
	convey.Convey("Test getDpuFaultRankAndDevice maps DPU faults to affected NPUs", t, func() {
		server := constant.ServerHccl{
			ServerName: nodeName,
			ServerSN:   "nodeSN",
			ServerID:   "nodeID",
			DeviceList: []constant.Device{
				{DeviceID: "0", RankID: "0"},
				{DeviceID: "1", RankID: "1"},
			},
		}
		info := &jobPodInfoMap{
			podOfRank:      map[string]*constant.SimplePodInfo{"0": {PodUid: podUid, PodRank: "0"}},
			deviceNumOfPod: deviceNumOfPod,
			jobId:          jobId,
		}
		dpuInfos := map[string]*constant.DpuInfo{
			constant.DpuInfoPrefix + nodeName: {
				DpuInfoCfg: constant.DpuInfoCfg{
					DPUInfo: constant.DpuInfoBody{
						DPUList: []constant.DpuItem{
							{DeviceID: "0x8200", AffectedNPU: []int{0, 1},
								FaultList: []constant.DpuFaultDetail{
									{FaultCode: "21000023", FaultLevel: constant.SubHealthFault},
									{FaultCode: "21000024", FaultLevel: constant.SeparateDPU},
								}},
						},
					},
				},
			},
		}
		patches := gomonkey.ApplyFunc(isJobUseRdmaOnNode, func(n string, node *v1.Node, i *jobPodInfoMap) bool { return true })
		defer patches.Reset()

		ranks, devices := getDpuFaultRankAndDevice(jobId, nodeName, nil, server, info, dpuInfos)
		// 2 NPUs * 2 faults = 4 FaultRank entries
		convey.So(ranks, convey.ShouldHaveLength, 4)
		convey.So(devices, convey.ShouldHaveLength, 4)
		// verify sub-health mapped to SubHealthFault, separate mapped to SeparateNPU
		levelSet := map[string]bool{}
		for _, r := range ranks {
			levelSet[r.FaultLevel] = true
		}
		convey.So(levelSet[constant.SubHealthFault], convey.ShouldBeTrue)
		convey.So(levelSet[constant.SeparateNPU], convey.ShouldBeTrue)
	})
}

func TestIsJobUseRdmaOnNode(t *testing.T) {
	convey.Convey("Test isJobUseRdmaOnNode checks node annotation and pod resource requests", t, func() {
		// node with rdma resource annotation
		rdmaNode := &v1.Node{}
		rdmaNode.Name = nodeName
		rdmaNode.Annotations = map[string]string{constant.DpuResourceNameKey: "huawei.com/ub_rdma"}
		// helper to build jobPodInfoMap with given resource requests
		buildInfo := func(requests map[string]int64) *jobPodInfoMap {
			return &jobPodInfoMap{
				podOfRank: map[string]*constant.SimplePodInfo{
					"0": {NodeName: nodeName, ResourceRequests: requests},
				},
				jobId: jobId,
			}
		}

		convey.Convey("node is nil returns false", func() {
			convey.So(isJobUseRdmaOnNode(nodeName, nil, buildInfo(nil)), convey.ShouldBeFalse)
		})

		convey.Convey("node without rdma annotation returns false", func() {
			noAnnoNode := &v1.Node{}
			noAnnoNode.Name = nodeName
			convey.So(isJobUseRdmaOnNode(nodeName, noAnnoNode,
				buildInfo(map[string]int64{"huawei.com/ub_rdma": int64(constant.DpuFullCardNum)})),
				convey.ShouldBeFalse)
		})

		convey.Convey("pod requests less than full cards returns false, full cards returns true", func() {
			// less than full cards
			convey.So(isJobUseRdmaOnNode(nodeName, rdmaNode,
				buildInfo(map[string]int64{"huawei.com/ub_rdma": int64(constant.DpuFullCardNum - 1)})),
				convey.ShouldBeFalse)
			// full cards
			convey.So(isJobUseRdmaOnNode(nodeName, rdmaNode,
				buildInfo(map[string]int64{"huawei.com/ub_rdma": int64(constant.DpuFullCardNum)})),
				convey.ShouldBeTrue)
		})
	})
}
