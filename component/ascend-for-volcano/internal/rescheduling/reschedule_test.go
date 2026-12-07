/*
Copyright(C)2020-2026. Huawei Technologies Co.,Ltd. All rights reserved.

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

/*
Package rescheduling is using for HuaWei Ascend pin fault rescheduling.
*/
package rescheduling

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/cache"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/consts"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/test"
)

const (
	fakeTime        = 123455
	fakeTime2       = 11111
	createTime      = 10000
	graceDeleteTime = 900
	zero            = 0
	one             = 1
	two             = 2
	three           = 3
	mockJobName1    = "jobName1"
	mockJobName2    = "jobName2"
	mockJobName3    = "jobName3"
	minTestSliceLen = 0
	maxTestSliceLen = 1000
)

func fakeTestFaultCardUnhealthy(name string, nodeName string, faultType string) *FaultCard {
	return &FaultCard{
		IsFaultCard: true,
		NPUName:     name,
		FaultType:   faultType,
	}
}

func fakeTestFaultCardHealthy(name string, nodeName string) *FaultCard {
	return &FaultCard{
		IsFaultCard: false,
		NPUName:     name,
		FaultType:   CardHealthy,
	}
}

func fakeTestFaultCardsUnhealthy(nodeName string, isUnHealth bool) []FaultCard {
	var card0 *FaultCard
	if !isUnHealth {
		card0 = fakeTestFaultCardUnhealthy("Ascend910-0", nodeName, CardUnhealthy)
	} else {
		card0 = fakeTestFaultCardHealthy("Ascend910-0", nodeName)
	}
	cards := []FaultCard{
		*card0,
		*fakeTestFaultCardHealthy("Ascend910-1", nodeName),
		*fakeTestFaultCardHealthy("Ascend910-2", nodeName),
		*fakeTestFaultCardHealthy("Ascend910-3", nodeName),
		*fakeTestFaultCardHealthy("Ascend910-4", nodeName),
		*fakeTestFaultCardHealthy("Ascend910-5", nodeName),
		*fakeTestFaultCardHealthy("Ascend910-6", nodeName),
		*fakeTestFaultCardHealthy("Ascend910-7", nodeName),
	}
	return cards
}

func fakeTestFaultNodeCardUnhealthy(nodeName string, allCard []string) *FaultNode {
	updateTime := int64(fakeTime2)
	faultCards := fakeTestFaultCardsUnhealthy(nodeName, true)
	return &FaultNode{
		NodeName:            nodeName,
		UpdateTime:          updateTime,
		NPUName:             util.NPU910CardName,
		UnhealthyNPU:        []string{"Ascend910-0"},
		NetworkUnhealthyNPU: nil,
		IsFaultNode:         true,
		NodeHealthState:     NodeCardUnhealthy,
		FaultCards:          faultCards,
		IsNpuNode:           true,
	}
}

func fakeTestFaultNodeNodeUnhealthy(nodeName string) *FaultNode {
	updateTime := int64(fakeTime2)
	faultCards := fakeTestFaultCardsUnhealthy(nodeName, false)
	return &FaultNode{
		NodeName:            nodeName,
		NPUName:             util.NPU910CardName,
		UpdateTime:          updateTime,
		UnhealthyNPU:        nil,
		NetworkUnhealthyNPU: nil,
		IsFaultNode:         true,
		NodeHealthState:     NodeUnhealthy,
		FaultCards:          faultCards,
		IsNpuNode:           true,
	}
}

func fakeTestFaultNodeHasSubHealthyFault(nodeName string) *FaultNode {
	fNode := fakeTestFaultNodeNodeHealthy(nodeName)
	fNode.HasCardSubHealthFault = true
	fNode.HasSwitchSubHealthFault = true
	return fNode
}

func fakeTestFaultNodeLinkDown(nodeName string, linkDownTime int64) *FaultNode {
	fNode := fakeTestFaultNodeNodeHealthy(nodeName)
	fNode.LinkDownTime = linkDownTime
	fNode.FaultDeviceList = []k8s.FaultDeviceList{
		{
			NPUName:       "Ascend910-0",
			FaultCode:     linkDownFaultCode,
			FaultHandling: NotHandleFault,
		},
	}
	return fNode
}

func fakeTestFaultNodeNodeHealthy(nodeName string) *FaultNode {
	updateTime := int64(fakeTime2)
	faultCards := fakeTestFaultCardsUnhealthy(nodeName, false)
	return &FaultNode{
		NodeName:            nodeName,
		NPUName:             util.NPU910CardName,
		UpdateTime:          updateTime,
		UnhealthyNPU:        nil,
		NetworkUnhealthyNPU: nil,
		IsFaultNode:         false,
		NodeHealthState:     NodeHealthy,
		FaultCards:          faultCards,
		IsNpuNode:           true,
	}
}

func fakeTestFaultNodeNodeHealthyOneCard(nodeName string) *FaultNode {
	updateTime := int64(fakeTime2)
	faultCards := []FaultCard{*fakeTestFaultCardHealthy("Ascend910-0", nodeName)}
	return &FaultNode{
		NodeName:            nodeName,
		UpdateTime:          updateTime,
		NPUName:             util.NPU910CardName,
		UnhealthyNPU:        nil,
		NetworkUnhealthyNPU: nil,
		IsFaultNode:         false,
		NodeHealthState:     NodeHealthy,
		FaultCards:          faultCards,
		IsNpuNode:           true,
	}
}

func fakeTestFaultTaskFault(name string, namespace string,
	nodeName string, nodeRankIndex string, podUID types.UID) *FaultTask {
	return &FaultTask{
		IsFaultTask:   true,
		TaskName:      name,
		TaskNamespace: namespace,
		NodeName:      nodeName,
		NodeRankIndex: nodeRankIndex,
		UseCardName:   []string{"Ascend910-0", "Ascend910-1", "Ascend910-2", "Ascend910-3"},
		PodCreateTime: int64(createTime),
		IsNpuTask:     true,
	}
}

func fakeTestFaultTaskHealth(name string, namespace string, nodeName string,
	nodeRankIndex string, podUID types.UID) *FaultTask {
	return &FaultTask{
		IsFaultTask:   false,
		TaskName:      name,
		TaskNamespace: namespace,
		NodeName:      nodeName,
		NodeRankIndex: nodeRankIndex,
		UseCardName:   []string{"Ascend910-0", "Ascend910-1", "Ascend910-2", "Ascend910-3"},
		PodCreateTime: int64(createTime),
		IsNpuTask:     true,
	}
}

func fakeTestFaultJob(
	nodeNames []string, jobRankIds []string, faultTasks []FaultTask, jobName string, nameSpace string) *FaultJob {
	updateTime := int64(fakeTime2)
	return &FaultJob{
		ReScheduleKey: JobGraceRescheduleLabelValue,
		IsFaultJob:    true,
		JobName:       jobName,
		JobUID:        api.JobID(nameSpace + `/` + jobName),
		JobNamespace:  nameSpace,
		FaultTasks:    faultTasks,
		UpdateTime:    updateTime,
	}
}

func fakeReSchedulerCache() *DealReSchedulerCache {
	nodeNames := []string{"ubuntu1", "ubuntu2", "ubuntu3", "ubuntu4"}
	nodeRankIds := []string{"0", "1", "2", "3"}
	taskNames := []string{"task1", "task2", "task3", "task4"}
	jobRankIds := []string{"0", "10", "18", "27"}
	allCard := []string{"Ascend910-0", "Ascend910-1", "Ascend910-2", "Ascend910-3", "Ascend910-4",
		"Ascend910-5", "Ascend910-6", "Ascend910-7"}
	nameSpace := "vcjob"
	jobName := "job1"
	faultTasks := []FaultTask{
		*fakeTestFaultTaskHealth(taskNames[zero], nameSpace, nodeNames[zero], nodeRankIds[zero], "pod1"),
		*fakeTestFaultTaskFault(taskNames[one], nameSpace, nodeNames[one], nodeRankIds[one], "pod2"),
		*fakeTestFaultTaskHealth(taskNames[two], nameSpace, nodeNames[two], nodeRankIds[two], "pod3"),
		*fakeTestFaultTaskFault(taskNames[three], nameSpace, nodeNames[three], nodeRankIds[three], "pod4"),
	}
	return &DealReSchedulerCache{
		FaultNodes: map[string]*FaultNode{
			nodeNames[zero]:  fakeTestFaultNodeNodeHealthy(nodeNames[zero]),
			nodeNames[one]:   fakeTestFaultNodeCardUnhealthy(nodeNames[one], allCard),
			nodeNames[two]:   fakeTestFaultNodeNodeHealthy(nodeNames[two]),
			nodeNames[three]: fakeTestFaultNodeNodeUnhealthy(nodeNames[three]),
		},
		FaultJobs: map[api.JobID]*FaultJob{
			api.JobID(nameSpace + `/` + jobName): fakeTestFaultJob(nodeNames, jobRankIds, faultTasks, jobName,
				nameSpace),
		},
	}
}

func fakeNPUNodeNilDeviceInfo(name string) *plugin.NPUNode {
	nodeInfo := test.FakeNormalTestNode(name)
	return &plugin.NPUNode{
		CommonNode: plugin.CommonNode{
			Name:       name,
			Capability: nodeInfo.Capacity.ScalarResources,
			Allocate:   nodeInfo.Allocatable.ScalarResources,
			Idle:       nodeInfo.Idle.ScalarResources,
			Annotation: nodeInfo.Node.Annotations,
			Label:      nodeInfo.Node.Labels,
		},
	}
}

func fakeNPUNodeWithDeviceInfo(name string) *plugin.NPUNode {
	anno := map[string]string{
		util.NPU910CardName:                              "Ascend910-0,Ascend910-1,Ascend910-2",
		util.NPU910CardName + "-" + CardUnhealthy:        "Ascend910-1",
		util.NPU910CardName + "-" + CardNetworkUnhealthy: "Ascend910-2",
	}
	nodeInfo := test.FakeNormalTestNode(name)
	npuNode := &plugin.NPUNode{
		CommonNode: plugin.CommonNode{
			Name:       name,
			Capability: nodeInfo.Capacity.ScalarResources,
			Allocate:   nodeInfo.Allocatable.ScalarResources,
			Idle:       nodeInfo.Idle.ScalarResources,
			Annotation: anno,
			Label:      nodeInfo.Node.Labels,
		},
	}
	return npuNode
}

type ReSchedulerAddFaultJobWithSessionArgs struct {
	jobs        map[api.JobID]*api.JobInfo
	cardName    string
	cardPreName string
}

type ReSchedulerAddFaultJobWithSessionTests struct {
	fields  *ReScheduler
	name    string
	args    ReSchedulerAddFaultJobWithSessionArgs
	wantErr bool
}

func fakeCacheNoneFJobReSchedulerAddFaultJobWithSession() *DealReSchedulerCache {
	reCache := DealReSchedulerCache{
		FaultNodes: map[string]*FaultNode{
			"node0": {
				NodeName:            "node0",
				UpdateTime:          fakeTime,
				UnhealthyNPU:        []string{"Ascend910-0"},
				NetworkUnhealthyNPU: nil,
				IsFaultNode:         true,
				NodeHealthState:     NodeCardUnhealthy,
				FaultCards: []FaultCard{
					*fakeTestFaultCardUnhealthy("Ascend910-0", "node0", NodeCardUnhealthy),
					*fakeTestFaultCardHealthy("Ascend910-1", "node0"),
					*fakeTestFaultCardHealthy("Ascend910-2", "node0"),
					*fakeTestFaultCardHealthy("Ascend910-3", "node0"),
					*fakeTestFaultCardHealthy("Ascend910-4", "node0"),
					*fakeTestFaultCardHealthy("Ascend910-5", "node0"),
					*fakeTestFaultCardHealthy("Ascend910-6", "node0"),
					*fakeTestFaultCardHealthy("Ascend910-7", "node0"),
				},
				IsNpuNode: true,
			},
		},
		FaultJobs: map[api.JobID]*FaultJob{},
	}
	return &reCache
}

func fakeFaultTask2P(ns string, name string, node string, job string, index string) FaultTask {
	fTask := FaultTask{
		IsFaultTask:   true,
		TaskUID:       api.TaskID(`"` + ns + `"` + `"` + name + `"`),
		TaskName:      name,
		TaskNamespace: ns,
		NodeName:      node,
		NodeRankIndex: index,
		UseCardName:   []string{"Ascend910-0", "Ascend910-1"},
		PodCreateTime: fakeTime,
		IsNpuTask:     true,
	}
	return fTask
}

func fakeFaultJob(jobUID string, jobName string, elasticScheduling string) FaultJob {
	return FaultJob{
		ReScheduleKey:     "grace",
		ElasticScheduling: elasticScheduling,
		IsFaultJob:        true,
		JobName:           "job0",
		JobUID:            "vcjob/job0",
		JobNamespace:      "test",
		FaultTasks: []FaultTask{
			fakeFaultTask2P("vcjob", "pod0", "node0", "job0", "0"),
			fakeFaultTask2P("vcjob", "pod1", "node1", "job0", "1"),
		},
		UpdateTime: test.FakeUpdateTime,
	}
}

func fakeCacheWithFJobReSchedulerAddFaultJobWithSession() *DealReSchedulerCache {
	reCache := fakeCacheNoneFJobReSchedulerAddFaultJobWithSession()
	fakeJob := fakeFaultJob("vcjob/job0", "job0", "")
	reCache.FaultJobs = map[api.JobID]*FaultJob{fakeJob.JobUID: &fakeJob}
	return reCache
}

func reAddFaultJobWithSessionModifyJobInfo(jobInfos map[api.JobID]*api.JobInfo) map[api.JobID]*api.JobInfo {
	jobInfos["vcjob/job0"].PodGroup.Labels = map[string]string{JobRescheduleLabelKey: "grace"}
	jobInfos["vcjob/job1"].PodGroup.Labels = map[string]string{JobRescheduleLabelKey: "grace"}
	jobInfos["vcjob/job0"].Tasks[test.FakeTaskName1].Pod.Annotations =
		map[string]string{plugin.PodRankIndexKey: "0", util.NPU910CardName: "Ascend910-0,Ascend910-1"}
	jobInfos["vcjob/job0"].Tasks[test.FakeTaskName1].Pod.Annotations =
		map[string]string{plugin.PodRankIndexKey: "1", util.NPU910CardName: "Ascend910-0,Ascend910-1"}
	jobInfos["vcjob/job1"].Tasks[test.FakeTaskName1].Pod.Annotations =
		map[string]string{plugin.PodRankIndexKey: "2", util.NPU910CardName: "Ascend910-0,Ascend910-1"}
	jobInfos["vcjob/job1"].Tasks[test.FakeTaskName1].Pod.Annotations =
		map[string]string{plugin.PodRankIndexKey: "3", util.NPU910CardName: "Ascend910-0,Ascend910-1"}
	jobInfos["vcjob/job1"].Tasks[test.FakeTaskName0].NodeName = "node3"
	jobInfos["vcjob/job1"].Tasks[test.FakeTaskName1].NodeName = "node4"
	return jobInfos
}

func reCreateNPUTask910(name, namespace string, reqResourceNum int) util.NPUTask {
	return util.NPUTask{
		Name:       namespace + "/" + name,
		ReqNPUName: "huawei.com/Ascend910",
		ReqNPUNum:  reqResourceNum,
	}
}

func addNPUTaskToNPUJob(npuJob plugin.SchedulerJob, taskName, taskNamespace string, reqNPUNum int) plugin.SchedulerJob {
	task := reCreateNPUTask910(taskName, taskNamespace, reqNPUNum)
	npuJob.Tasks[api.TaskID(taskName)] = task
	npuJob.ReqNPUNum += reqNPUNum
	return npuJob
}

func reCreateSchedulerJob910(namespace string, UID api.JobID) plugin.SchedulerJob {
	sJob := plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{
				Name:      UID,
				NameSpace: namespace,
				Selector:  nil,
				Label:     nil,
			},
			NPUJob: &util.NPUJob{
				ReqNPUName: "huawei.com/Ascend910",
				ReqNPUNum:  zero,
				Tasks:      make(map[api.TaskID]util.NPUTask, util.MapInitNum),
			},
		},
	}
	return sJob
}

func reNewReScheduler(graceTime int64) *ReScheduler {
	fakeReScheduler := ReScheduler{
		GraceDeleteTime:      graceTime,
		Jobs:                 nil,
		Nodes:                nil,
		DealReSchedulerCache: nil,
	}
	return &fakeReScheduler
}

func addReCacheToReScheduler(reScheduler *ReScheduler, reCache *DealReSchedulerCache) {
	reScheduler.DealReSchedulerCache = reCache
}

func addSchedulerJobToReScheduler(reScheduler *ReScheduler, sJob map[api.JobID]plugin.SchedulerJob) {
	reScheduler.Jobs = sJob
}

func buildReSchedulerAddFaultJobWithSession() []ReSchedulerAddFaultJobWithSessionTests {
	jobInfos1 := map[api.JobID]*api.JobInfo{
		"vcjob/job0": test.FakeNormalTestJob("job0", util.NPUIndex2),
		"vcjob/job1": test.FakeNormalTestJob("job1", util.NPUIndex2),
	}
	jobInfos1 = reAddFaultJobWithSessionModifyJobInfo(jobInfos1)
	jobs11 := reCreateSchedulerJob910("vcjob", "job0")
	jobs11 = addNPUTaskToNPUJob(jobs11, "task0", "vcjob", util.NPUIndex4)
	jobs11 = addNPUTaskToNPUJob(jobs11, "task1", "vcjob", util.NPUIndex4)
	jobs12 := reCreateSchedulerJob910("vcjob", "job1")
	jobs12 = addNPUTaskToNPUJob(jobs12, "task3", "vcjob", util.NPUIndex4)
	jobs12 = addNPUTaskToNPUJob(jobs12, "task4", "vcjob", util.NPUIndex4)
	jobs1 := map[api.JobID]plugin.SchedulerJob{"vcjob/job0": jobs11, "vcjob/job1": jobs12}

	reCache1 := fakeCacheNoneFJobReSchedulerAddFaultJobWithSession()
	reScheduler1 := reNewReScheduler(0)
	addSchedulerJobToReScheduler(reScheduler1, jobs1)
	addReCacheToReScheduler(reScheduler1, reCache1)

	reCache2 := fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
	reScheduler2 := reNewReScheduler(DefaultGraceOverTime)
	addSchedulerJobToReScheduler(reScheduler2, jobs1)
	addReCacheToReScheduler(reScheduler2, reCache2)
	tests := buildReSchedulerAddFaultJobWithSessionTests(reScheduler1, jobInfos1, reScheduler2)
	return tests
}

func buildReSchedulerAddFaultJobWithSessionTests(reScheduler1 *ReScheduler, jobInfos1 map[api.JobID]*api.JobInfo,
	reScheduler2 *ReScheduler) []ReSchedulerAddFaultJobWithSessionTests {
	test1 := ReSchedulerAddFaultJobWithSessionTests{
		name:   "01-AddFaultJobWithSession()-GraceDeleteTime 0",
		fields: reScheduler1,
		args: ReSchedulerAddFaultJobWithSessionArgs{
			jobs:        jobInfos1,
			cardName:    "huawei.com/Ascend910",
			cardPreName: "Ascend910-",
		},
		wantErr: false,
	}
	test2 := ReSchedulerAddFaultJobWithSessionTests{
		name:   "02-AddFaultJobWithSession()-GraceDeleteTime 900",
		fields: reScheduler2,
		args: ReSchedulerAddFaultJobWithSessionArgs{
			jobs:        jobInfos1,
			cardName:    "",
			cardPreName: "",
		},
		wantErr: false,
	}
	test3 := ReSchedulerAddFaultJobWithSessionTests{
		name:   "03-AddFaultJobWithSession()-ReScheduler is nil",
		fields: nil,
		args: ReSchedulerAddFaultJobWithSessionArgs{
			jobs:        jobInfos1,
			cardName:    "",
			cardPreName: "",
		},
		wantErr: true,
	}
	test4 := ReSchedulerAddFaultJobWithSessionTests{
		name:   "04-AddFaultJobWithSession()-ReScheduler FaultJobs is not empty",
		fields: reScheduler2,
		args: ReSchedulerAddFaultJobWithSessionArgs{
			jobs:        jobInfos1,
			cardName:    "",
			cardPreName: "",
		},
		wantErr: false,
	}
	tests := []ReSchedulerAddFaultJobWithSessionTests{test1, test2, test3, test4}
	return tests
}

// TestReSchedulerAddFaultJobWithSession test for add fault job
func TestReSchedulerAddFaultJobWithSession(t *testing.T) {
	env := plugin.ScheduleEnv{}
	env.SuperPodInfo = fillEnvSuperPodInfo()
	plugin.NewSuperPodInfo()
	tests := buildReSchedulerAddFaultJobWithSession()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reScheduler := tt.fields
			if err := reScheduler.AddFaultJobWithSession(tt.args.jobs, env); (err != nil) != tt.wantErr {
				t.Errorf("AddFaultJobWithSession() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func fillEnvSuperPodInfo() *plugin.SuperPodInfo {
	superPodInfo := plugin.NewSuperPodInfo()
	superPodInfo.SuperPodReschdInfo["vcjob/job0"] = make(map[string][]plugin.SuperNode)
	superPodInfo.SuperPodFaultTaskNodes["vcjob/job1"] = make([]string, 0)
	superPodInfo.SuperPodMapFaultTaskNodes["vcjob/job1"] = make(map[string]string)
	return superPodInfo
}

type FaultNodeGetUnhealthyCardsFromDeviceInfoArgs struct {
	node     *plugin.NPUNode
	cardName string
}

type FaultNodeGetUnhealthyCardsFromDeviceInfoTests struct {
	fields  *FaultNode
	name    string
	args    FaultNodeGetUnhealthyCardsFromDeviceInfoArgs
	want    []string
	wantErr bool
}

func buildFaultNodeGetUnhealthyCardsFromDeviceInfoTests() []FaultNodeGetUnhealthyCardsFromDeviceInfoTests {
	node2 := fakeNPUNodeWithDeviceInfo("node0")
	test1 := FaultNodeGetUnhealthyCardsFromDeviceInfoTests{
		name:   "01-FaultNodeGetUnhealthyCardsFromDeviceInfoTests() nil device info",
		fields: fakeTestFaultNodeNodeHealthy("node0"),
		args: FaultNodeGetUnhealthyCardsFromDeviceInfoArgs{
			node:     fakeNPUNodeNilDeviceInfo("node0"),
			cardName: util.NPU910CardName,
		},
		want:    nil,
		wantErr: true,
	}
	test2 := FaultNodeGetUnhealthyCardsFromDeviceInfoTests{
		name:   "02-FaultNodeGetUnhealthyCardsFromDeviceInfoTests() succeed",
		fields: fakeTestFaultNodeNodeHealthy("node0"),
		args: FaultNodeGetUnhealthyCardsFromDeviceInfoArgs{
			node:     node2,
			cardName: util.NPU910CardName,
		},
		want:    []string{"Ascend910-1"},
		wantErr: false,
	}
	tests := []FaultNodeGetUnhealthyCardsFromDeviceInfoTests{
		test1,
		test2,
	}
	return tests
}

// TestFaultNodeGetUnhealthyCardsFromDeviceInfo test for get unhealthy card
func TestFaultNodeGetUnhealthyCardsFromDeviceInfo(t *testing.T) {
	tests := buildFaultNodeGetUnhealthyCardsFromDeviceInfoTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fNode := tt.fields
			got, err := fNode.getUnhealthyCardsFromDeviceInfo(tt.args.node)
			if (err != nil) != tt.wantErr {
				t.Errorf("getUnhealthyCardsFromDeviceInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getUnhealthyCardsFromDeviceInfo() got = %v, want %v", got, tt.want)
			}
		})
	}
}

type FaultNodeGetNetworkUnhealthyCardsFromDeviceInfoArgs struct {
	node     *plugin.NPUNode
	cardName string
}

type GetNetworkUnhealthyCardsFromDeviceInfoTests struct {
	fields  *FaultNode
	name    string
	args    FaultNodeGetNetworkUnhealthyCardsFromDeviceInfoArgs
	want    []string
	wantErr bool
}

func buildFaultNodeGetNetworkUnhealthyCardsFromDeviceInfoTests() []GetNetworkUnhealthyCardsFromDeviceInfoTests {
	node2 := fakeNPUNodeWithDeviceInfo("node0")
	test1 := GetNetworkUnhealthyCardsFromDeviceInfoTests{
		name:   "01-FaultNodeGetNetworkUnhealthyCardsFromDeviceInfoTests() nil device info",
		fields: fakeTestFaultNodeNodeHealthy("node0"),
		args: FaultNodeGetNetworkUnhealthyCardsFromDeviceInfoArgs{
			node:     fakeNPUNodeNilDeviceInfo("node0"),
			cardName: util.NPU910CardName,
		},
		want:    nil,
		wantErr: true,
	}
	test2 := GetNetworkUnhealthyCardsFromDeviceInfoTests{
		name:   "02-FaultNodeGetNetworkUnhealthyCardsFromDeviceInfoTests() succeed",
		fields: fakeTestFaultNodeNodeHealthy("node0"),
		args: FaultNodeGetNetworkUnhealthyCardsFromDeviceInfoArgs{
			node:     node2,
			cardName: util.NPU910CardName,
		},
		want:    []string{"Ascend910-2"},
		wantErr: false,
	}
	tests := []GetNetworkUnhealthyCardsFromDeviceInfoTests{
		test1,
		test2,
	}
	return tests
}

// TestFaultNodeGetNetworkUnhealthyCardsFromDeviceInfo test for get network unhealthy card
func TestFaultNodeGetNetworkUnhealthyCardsFromDeviceInfo(t *testing.T) {
	tests := buildFaultNodeGetNetworkUnhealthyCardsFromDeviceInfoTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fNode := tt.fields
			got, err := fNode.getNetworkUnhealthyCardsFromDeviceInfo(tt.args.node)
			if (err != nil) != tt.wantErr {
				t.Errorf("getNetworkUnhealthyCardsFromDeviceInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getNetworkUnhealthyCardsFromDeviceInfo() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func fakeTestFaultNodeCardNetworkUnhealthyOneCard(nodeName string) *FaultNode {
	updateTime := test.FakeUpdateTime + 1
	faultCards := fakeTestFaultCardsUnhealthy(nodeName, true)
	return &FaultNode{
		NodeName:            nodeName,
		NPUName:             util.NPU910CardName,
		UpdateTime:          updateTime,
		UnhealthyNPU:        nil,
		NetworkUnhealthyNPU: []string{"Ascend910-0"},
		IsFaultNode:         true,
		NodeHealthState:     NodeCardNetworkUnhealthy,
		FaultCards:          faultCards,
		IsNpuNode:           true,
	}
}

func fakeTestFaultNodeIsNotNpuNode(nodeName string) *FaultNode {
	updateTime := test.FakeUpdateTime + 1
	return &FaultNode{
		NodeName:            nodeName,
		NPUName:             "",
		UpdateTime:          updateTime,
		UnhealthyNPU:        nil,
		NetworkUnhealthyNPU: nil,
		IsFaultNode:         true,
		FaultCards:          nil,
		IsNpuNode:           false,
	}
}

type FaultNodeNewFaultCardHandlersArgs struct {
	node     *plugin.NPUNode
	cardName string
}

type FaultNodeNewFaultCardHandlersTests struct {
	fields *FaultNode
	name   string
	args   FaultNodeNewFaultCardHandlersArgs
	want   []FaultCard
}

func faultNodeNewFaultCardHandlersFaultCard(isFault bool, name, nodeName, faultType string) FaultCard {
	return FaultCard{
		IsFaultCard: isFault,
		NPUName:     name,
		FaultType:   faultType,
	}
}

func buildFaultNodeNewFaultCardHandlers() []FaultNodeNewFaultCardHandlersTests {
	test1 := FaultNodeNewFaultCardHandlersTests{
		name:   "01-newFaultCardHandlers()-NodeUnhealthy",
		fields: fakeTestFaultNodeNodeHealthyOneCard("node0"),
		args: FaultNodeNewFaultCardHandlersArgs{
			node: fakeNPUNodeWithDeviceInfo("node0"),
		},
		want: []FaultCard{
			faultNodeNewFaultCardHandlersFaultCard(false, "Ascend910-0", "node0", "Healthy"),
			faultNodeNewFaultCardHandlersFaultCard(false, "Ascend910-1", "node0", "Healthy"),
			faultNodeNewFaultCardHandlersFaultCard(false, "Ascend910-2", "node0", "Healthy"),
		},
	}
	test2 := FaultNodeNewFaultCardHandlersTests{
		name:   "02-newFaultCardHandlers()-CardUnhealthy",
		fields: fakeTestFaultNodeCardUnhealthy("node0", []string{"Ascend910-0"}),
		args: FaultNodeNewFaultCardHandlersArgs{
			node: fakeNPUNodeWithDeviceInfo("node0"),
		},
		want: []FaultCard{
			faultNodeNewFaultCardHandlersFaultCard(true, "Ascend910-0", "node0", "Unhealthy"),
			faultNodeNewFaultCardHandlersFaultCard(false, "Ascend910-1", "node0", "Healthy"),
			faultNodeNewFaultCardHandlersFaultCard(false, "Ascend910-2", "node0", "Healthy"),
		},
	}
	test3 := FaultNodeNewFaultCardHandlersTests{
		name:   "03-newFaultCardHandlers()-CardNetworkUnhealthy",
		fields: fakeTestFaultNodeCardNetworkUnhealthyOneCard("node0"),
		args: FaultNodeNewFaultCardHandlersArgs{
			node: fakeNPUNodeWithDeviceInfo("node0"),
		},
		want: []FaultCard{
			faultNodeNewFaultCardHandlersFaultCard(true, "Ascend910-0", "node0", "NetworkUnhealthy"),
			faultNodeNewFaultCardHandlersFaultCard(false, "Ascend910-1", "node0", "Healthy"),
			faultNodeNewFaultCardHandlersFaultCard(false, "Ascend910-2", "node0", "Healthy"),
		},
	}
	test4 := FaultNodeNewFaultCardHandlersTests{
		name:   "04-newFaultCardHandlers()-Not NPU Node",
		fields: fakeTestFaultNodeIsNotNpuNode("node0"),
		args: FaultNodeNewFaultCardHandlersArgs{
			node: fakeNPUNodeWithDeviceInfo("node0"),
		},
		want: []FaultCard{},
	}
	return []FaultNodeNewFaultCardHandlersTests{test1, test2, test3, test4}
}

// TestFaultNodeNewFaultCardHandlers test for new fault card handlers
func TestFaultNodeNewFaultCardHandlers(t *testing.T) {
	tests := buildFaultNodeNewFaultCardHandlers()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fNode := tt.fields
			got := fNode.createFaultCardHandlers(tt.args.node)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("newFaultCardHandlers() got = %v, want %v", got, tt.want)
			}
		})
	}
}

type FaultNodeUpdateFaultNodesAttrArgs struct {
	node *plugin.NPUNode
}

type FaultNodeUpdateFaultNodesAttrTests struct {
	name   string
	fields FaultNode
	args   FaultNodeUpdateFaultNodesAttrArgs
	want   bool
}

func buildFaultNodeUpdateFaultNodesAttrTestCases() []FaultNodeUpdateFaultNodesAttrTests {
	allCard := []string{"Ascend910-0", "Ascend910-1", "Ascend910-2", "Ascend910-3", "Ascend910-4",
		"Ascend910-5", "Ascend910-6", "Ascend910-7"}
	test1 := FaultNodeUpdateFaultNodesAttrTests{
		name:   "node0",
		fields: *fakeTestFaultNodeNodeHealthy("node0"),
		args: FaultNodeUpdateFaultNodesAttrArgs{
			fakeNPUNodeNilDeviceInfo("node0"),
		},
	}
	test2 := FaultNodeUpdateFaultNodesAttrTests{
		name:   "node1",
		fields: *fakeTestFaultNodeNodeUnhealthy("node1"),
		args: FaultNodeUpdateFaultNodesAttrArgs{
			fakeNPUNodeNilDeviceInfo("node1"),
		},
		want: false,
	}
	test3 := FaultNodeUpdateFaultNodesAttrTests{
		name:   "node2",
		fields: *fakeTestFaultNodeCardUnhealthy("node2", allCard),
		args: FaultNodeUpdateFaultNodesAttrArgs{
			fakeNPUNodeNilDeviceInfo("node2"),
		},
		want: false,
	}
	test4 := FaultNodeUpdateFaultNodesAttrTests{
		name:   "node3",
		fields: *fakeTestFaultNodeNodeUnhealthy("node3"),
		args: FaultNodeUpdateFaultNodesAttrArgs{
			fakeNPUNodeNilDeviceInfo("node3"),
		},
		want: false,
	}
	tests := []FaultNodeUpdateFaultNodesAttrTests{
		test1,
		test2,
		test3,
		test4,
	}
	return tests
}

// TestFaultNodeUpdateFaultNodesAttr test fault node attribute
func TestFaultNodeUpdateFaultNodesAttr(t *testing.T) {
	tests := buildFaultNodeUpdateFaultNodesAttrTestCases()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fNode := *fakeTestFaultNodeNodeHealthy("node0")
			fNode.updateFaultNodesAttr(tt.args.node)
			if fNode.IsFaultNode != tt.want {
				t.Errorf("updateFaultNodesAttr() error = %v, wantErr %v", fNode.IsFaultNode, tt.want)
			}
		})
	}
}

type TestReScheduler struct {
	DealReSchedulerCache *DealReSchedulerCache
	GraceDeleteTime      int64
	Level                string
	Jobs                 map[api.JobID]plugin.SchedulerJob
	Nodes                map[string]plugin.NPUNode
	kubeClient           kubernetes.Interface
}

type ReSchedulerCheckNodeNPUByTaskArgs struct {
	task   *api.TaskInfo
	vcNode plugin.NPUNode
}

type ReSchedulerCheckNodeNPUByTaskTests struct {
	name    string
	npuName string
	fields  TestReScheduler
	args    ReSchedulerCheckNodeNPUByTaskArgs
	wantErr error
}

func buildReSchedulerCheckNodeNPUByTaskTests() []ReSchedulerCheckNodeNPUByTaskTests {
	faultNode := fakeTestFaultNodeNodeUnhealthy("node0")
	faultTask00 := fakeTestFaultTaskFault("pod0", "vcjob", "node0", "0", "pppp")
	faultTask01 := fakeTestFaultTaskHealth("pod1", "vcjob", "node1", "1", "oooo")
	faultJob0 := fakeTestFaultJob([]string{"node0", "node1"}, []string{"0", "1"}, []FaultTask{*faultTask00,
		*faultTask01}, "job0", "vcjob")
	field1 := TestReScheduler{
		DealReSchedulerCache: &DealReSchedulerCache{
			FaultNodes: map[string]*FaultNode{faultNode.NodeName: faultNode},
			FaultJobs:  map[api.JobID]*FaultJob{faultJob0.JobUID: faultJob0},
		},
		GraceDeleteTime: 0,
		Level:           "",
		Jobs:            nil,
		Nodes:           nil,
		kubeClient:      nil,
	}
	arg1 := ReSchedulerCheckNodeNPUByTaskArgs{
		task: test.FakeNormalTestTask("pod1", "node1", "job0"),
		vcNode: plugin.NPUNode{
			CommonNode: plugin.CommonNode{
				Name: "node2",
			},
		},
	}
	test1 := ReSchedulerCheckNodeNPUByTaskTests{
		name:    "01-CheckNodeNPUByTaskTests()-old task bind to new pod should be abandoned",
		npuName: util.NPU910CardName,
		fields:  field1,
		args:    arg1,
		wantErr: errors.New("task corresponding job not in session"),
	}
	tests := []ReSchedulerCheckNodeNPUByTaskTests{
		test1,
	}
	return tests
}

// TestReSchedulerCheckNodeNPUByTask test for re-scheduler check node NPU
func TestReSchedulerCheckNodeNPUByTask(t *testing.T) {
	tests := buildReSchedulerCheckNodeNPUByTaskTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reScheduler := fakeTestTTReScheduler(tt.fields)
			if err := reScheduler.CheckNodeNPUByTask(tt.args.task, &tt.args.vcNode); !reflect.DeepEqual(err,
				tt.wantErr) {
				t.Errorf("CheckNodeNPUByTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type ReSchedulerCheckNodeCurNodeIsFaultArgs struct {
	curFJob *FaultJob
	task    *api.TaskInfo
	vcNode  plugin.NPUNode
}

type ReSchedulerCheckNodeCurNodeIsFaultTests struct {
	name    string
	fields  TestReScheduler
	args    ReSchedulerCheckNodeCurNodeIsFaultArgs
	wantErr bool
}

func fakeNodeWithAnnotation(nodeName string, annotation map[string]string) *plugin.NPUNode {
	return &plugin.NPUNode{
		CommonNode: plugin.CommonNode{
			Name:       nodeName,
			Annotation: annotation,
		},
	}
}

func buildReSchedulerCheckNodeCurNodeIsFaultTests() []ReSchedulerCheckNodeCurNodeIsFaultTests {
	var tests []ReSchedulerCheckNodeCurNodeIsFaultTests
	tests = append(tests, buildReSchedulerCheckNodeCurNodeIsFaultCase1()...)
	tests = append(tests, buildReSchedulerCheckNodeCurNodeIsFaultCase2()...)
	tests = append(tests, buildReSchedulerCheckNodeCurNodeIsFaultCase3()...)
	tests = append(tests, buildReSchedulerCheckNodeCurNodeIsFaultCase4()...)
	tests = append(tests, buildReSchedulerCheckNodeCurNodeIsFaultCase5()...)

	return tests
}

func buildReSchedulerCheckNodeCurNodeIsFaultCase1() []ReSchedulerCheckNodeCurNodeIsFaultTests {
	test1 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name:   "01-checkNodeCurNodeIsFault()-job not in session",
		fields: TestReScheduler{},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			task: test.FakeTaskWithResReq("pod0", util.NPU910CardName, 1),
		},
		wantErr: true,
	}
	test2 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name: "02-checkNodeCurNodeIsFault()-node not in session",
		fields: TestReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{},
			},
			Jobs: map[api.JobID]plugin.SchedulerJob{test.FakeJobName: {}},
		},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			vcNode: *fakeNodeWithAnnotation("node0", map[string]string{}),
			task:   &api.TaskInfo{Job: test.FakeJobName},
		},
		wantErr: true,
	}
	return []ReSchedulerCheckNodeCurNodeIsFaultTests{test1, test2}
}

func buildReSchedulerCheckNodeCurNodeIsFaultCase2() []ReSchedulerCheckNodeCurNodeIsFaultTests {
	test1 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name: "01-checkNodeCurNodeIsFault()-node health state is unhealthy",
		fields: TestReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{"node0": fakeTestFaultNodeNodeUnhealthy("node0")},
			},
			Jobs: map[api.JobID]plugin.SchedulerJob{test.FakeJobName: {}},
		},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			vcNode: *fakeNodeWithAnnotation("node0", map[string]string{}),
			task:   test.FakeTaskWithResReq("pod0", util.NPU910CardName, 1),
		},
		wantErr: true,
	}
	return []ReSchedulerCheckNodeCurNodeIsFaultTests{test1}
}

func buildReSchedulerCheckNodeCurNodeIsFaultCase3() []ReSchedulerCheckNodeCurNodeIsFaultTests {
	test6 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name: "01-checkNodeCurNodeIsFault()-has subHealthy fault and strategy is not ignore",
		fields: TestReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{"node0": fakeTestFaultNodeHasSubHealthyFault("node0")},
			},
			Jobs: map[api.JobID]plugin.SchedulerJob{test.FakeJobName: {
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{SubHealthyStrategy: util.SubHealthyForceExit}}}},
		},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			vcNode: *fakeNodeWithAnnotation("node0", map[string]string{}),
			task:   test.FakeTaskWithResReq("pod0", util.NPU910CardName, 1),
		},
		wantErr: true,
	}
	return []ReSchedulerCheckNodeCurNodeIsFaultTests{test6}
}

func buildReSchedulerCheckNodeCurNodeIsFaultCase4() []ReSchedulerCheckNodeCurNodeIsFaultTests {
	scheJobAttr := util.SchedulerJobAttr{NPUJob: &util.NPUJob{SubHealthyStrategy: util.SubHealthyForceExit}}
	test1 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name: "01-checkNodeCurNodeIsFault()-link down time is 0",
		fields: TestReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{"node0": fakeTestFaultNodeLinkDown("node0", 0)},
			},
			Jobs: map[api.JobID]plugin.SchedulerJob{
				test.FakeJobName: {SchedulerJobAttr: scheJobAttr}},
		},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			vcNode: *fakeNodeWithAnnotation("node0", map[string]string{}),
			task:   test.FakeTaskWithResReq("pod0", util.NPU910CardName, 1),
		},
		wantErr: false,
	}
	test2 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name: "02-checkNodeCurNodeIsFault()-node annotation has no NetworkUnhealthy devices",
		fields: TestReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{"node0": fakeTestFaultNodeLinkDown("node0", time.Now().Unix())},
			},
			Jobs: map[api.JobID]plugin.SchedulerJob{
				test.FakeJobName: {SchedulerJobAttr: scheJobAttr}},
		},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			vcNode: *fakeNodeWithAnnotation("node0", map[string]string{}),
			task:   test.FakeTaskWithResReq("pod0", util.NPU910CardName, 1),
		},
		wantErr: false,
	}
	test3 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name: "03-checkNodeCurNodeIsFault()-node annotation has NetworkUnhealthy devices",
		fields: TestReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{"node0": fakeTestFaultNodeLinkDown("node0", time.Now().Unix())},
			},
			Jobs: map[api.JobID]plugin.SchedulerJob{
				test.FakeJobName: {SchedulerJobAttr: scheJobAttr}},
		},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			vcNode: *fakeNodeWithAnnotation("node0",
				map[string]string{util.NPU910CardName + "-" + CardNetworkUnhealthy: "Ascend910-1"}),
			task: test.FakeTaskWithResReq("pod0", util.NPU910CardName, 1),
		},
		wantErr: false,
	}
	return []ReSchedulerCheckNodeCurNodeIsFaultTests{test1, test2, test3}
}

func buildReSchedulerCheckNodeCurNodeIsFaultCase5() []ReSchedulerCheckNodeCurNodeIsFaultTests {
	test6 := ReSchedulerCheckNodeCurNodeIsFaultTests{
		name: "01-checkNodeCurNodeIsFault()-node status is PreSeparateFault",
		fields: TestReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{"node0": fakeTestFaultNodeHasSubHealthyFault("node0")},
			},
			Jobs: map[api.JobID]plugin.SchedulerJob{test.FakeJobName: {}},
		},
		args: ReSchedulerCheckNodeCurNodeIsFaultArgs{
			vcNode: *fakeNodeWithAnnotation("node0",
				map[string]string{util.NodeHealthyStatusKey: util.PreSeparateFaultCode}),
			task: &api.TaskInfo{Job: test.FakeJobName},
		},
		wantErr: true,
	}
	return []ReSchedulerCheckNodeCurNodeIsFaultTests{test6}
}

// TestReSchedulerCheckNodeCurNodeIsFault test for check current node is fault node
func TestReSchedulerCheckNodeCurNodeIsFault(t *testing.T) {
	var reScheduler *ReScheduler
	if err := reScheduler.checkNodeCurNodeIsFault(nil, nil); err != nil {
		t.Errorf("checkNodeCurNodeIsFault() error = %v, wantErr %v", err, nil)
	}
	tests := buildReSchedulerCheckNodeCurNodeIsFaultTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reScheduler = fakeTestTTReScheduler(tt.fields)
			if err := reScheduler.checkNodeCurNodeIsFault(&tt.args.vcNode, tt.args.task); (err != nil) != tt.wantErr {
				t.Errorf("checkNodeCurNodeIsFault() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func fakeTestTTReScheduler(fields TestReScheduler) *ReScheduler {
	return &ReScheduler{
		DealReSchedulerCache: fields.DealReSchedulerCache,
		GraceDeleteTime:      fields.GraceDeleteTime,
		Jobs:                 fields.Jobs,
		Nodes:                fields.Nodes,
	}
}

func mockJobInfo(jobName string, taskNum int) *api.JobInfo {
	jobInfo := test.FakeNormalTestJob(jobName, taskNum)
	if taskNum < minTestSliceLen || taskNum > maxTestSliceLen {
		return jobInfo
	}
	var minRes = make(v1.ResourceList, taskNum)
	for _, task := range jobInfo.Tasks {
		for k, v := range task.Resreq.ScalarResources {
			minRes[k] = resource.MustParse(fmt.Sprintf("%f", v))
		}
	}
	jobInfo.PodGroup.Spec.MinResources = &minRes
	return jobInfo
}

func TestGetRunningJobs(t *testing.T) {
	reScheduler := fakeTestTTReScheduler(TestReScheduler{})
	ssn := test.FakeNormalSSN(nil)
	jobInfo1 := mockJobInfo(mockJobName1, test.NPUIndex4)
	jobInfo1.PodGroup.Status.Phase = util.PodGroupPending
	ssn.Jobs[jobInfo1.UID] = jobInfo1
	jobInfo2 := mockJobInfo(mockJobName2, test.NPUIndex4)
	ssn.Jobs[jobInfo2.UID] = jobInfo2
	jobInfo3 := mockJobInfo(mockJobName3, test.NPUIndex4)
	ssn.Jobs[jobInfo3.UID] = jobInfo3
	reScheduler.Jobs = map[api.JobID]plugin.SchedulerJob{
		jobInfo2.UID: {SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{}}},
		jobInfo3.UID: {SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{ReqNPUNum: 8}}},
	}
	runningJobLen := 2
	t.Run("01-GetRunningJobs() return nil when no running jobs", func(t *testing.T) {
		if jobs := reScheduler.GetRunningJobs(ssn); len(jobs) != runningJobLen {
			t.Errorf("GetRunningJobs() len error = %v， wantErr is %d", len(jobs), runningJobLen)
		}
	})
}

func TestGetTaskRestartReason(t *testing.T) {
	t.Run("01-GetTaskRestartReason() return non-empty string when json marshal success",
		func(t *testing.T) {
			if res := GetTaskRestartReason([]FaultReasonList{}); res == "" {
				t.Errorf("GetTaskRestartReason() res = %v, wantRes is non-empty string", res)
			}
		})
	t.Run("02-GetTaskRestartReason() return empty string when json marshal failed",
		func(t *testing.T) {
			patch := gomonkey.ApplyFunc(json.Marshal, func(_ interface{}) ([]byte, error) {
				return nil, errors.New("json marshal failed")
			})
			defer patch.Reset()
			if res := GetTaskRestartReason(nil); res != "" {
				t.Errorf("GetTaskRestartReason() res = %v, wantRes is empty string", res)
			}
		})
}

func TestGetGraceDeleteFaultJobs(t *testing.T) {
	t.Run("01-getGraceDeleteFaultJobs() return not nil when fault jobs with grace label",
		func(t *testing.T) {
			reScheduler := fakeTestTTReScheduler(TestReScheduler{})
			reScheduler.DealReSchedulerCache = fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
			if res := reScheduler.getGraceDeleteFaultJobs(); res == nil {
				t.Errorf("getGraceDeleteFaultJobs() res = %v, wantRes is not nil", res)
			}
		})
}

func TestGetNeedForceDeleteDelayingNPUJobs(t *testing.T) {
	t.Run("01-GetNeedForceDeleteDelayingNPUJobs() return error when schedulerJobs or ssn is nil", func(t *testing.T) {
		reScheduler := fakeTestTTReScheduler(TestReScheduler{})
		_, err := reScheduler.GetNeedForceDeleteDelayingNPUJobs(nil, nil)
		if err == nil {
			t.Errorf("GetNeedForceDeleteDelayingNPUJobs() err = %v, wantErr is not nil", err)
		}
	})
	t.Run("02-GetNeedForceDeleteDelayingNPUJobs() return error when get none jobs", func(t *testing.T) {
		reScheduler := fakeTestTTReScheduler(TestReScheduler{})
		reScheduler.DealReSchedulerCache = fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
		ssn := test.FakeNormalSSN(nil)
		jobInfo := mockJobInfo("job0", test.NPUIndex4)
		ssn.Jobs[jobInfo.UID] = jobInfo
		schedulerJobs := map[api.JobID]plugin.SchedulerJob{
			jobInfo.UID: {SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{}}},
		}
		_, err := reScheduler.GetNeedForceDeleteDelayingNPUJobs(schedulerJobs, ssn)
		if err == nil {
			t.Errorf("GetNeedForceDeleteDelayingNPUJobs() err = %v, wantErr is not nil", err)
		}
	})
	t.Run("03-GetNeedForceDeleteDelayingNPUJobs() return error when get none jobs", func(t *testing.T) {
		reScheduler := fakeTestTTReScheduler(TestReScheduler{})
		reScheduler.DealReSchedulerCache = fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
		faultJob := fakeFaultJob("vcjob/job1", "job1", "on")
		reScheduler.FaultJobs[faultJob.JobUID] = &faultJob
		ssn := test.FakeNormalSSN(nil)
		jobInfo := mockJobInfo("job0", test.NPUIndex4)
		ssn.Jobs[jobInfo.UID] = jobInfo
		jobInfo1 := mockJobInfo("job2", test.NPUIndex4)
		ssn.Jobs[jobInfo1.UID] = jobInfo1
		schedulerJobs := map[api.JobID]plugin.SchedulerJob{
			jobInfo.UID: {SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{}}},
		}
		_, err := reScheduler.GetNeedForceDeleteDelayingNPUJobs(schedulerJobs, ssn)
		if err == nil {
			t.Errorf("GetNeedForceDeleteDelayingNPUJobs() err = %v, wantErr is not nil", err)
		}
	})
}

func TestIsDelayingJobTimeout(t *testing.T) {
	reScheduler := fakeTestTTReScheduler(TestReScheduler{})
	reScheduler.GraceDeleteTime = graceDeleteTime
	t.Run("01-isDelayingJobTimeout() return true when job is timeout", func(t *testing.T) {
		fJob := &FaultJob{UpdateTime: test.FakeUpdateTime}
		if res := reScheduler.isDelayingJobTimeout(fJob); !res {
			t.Errorf("isDelayingJobTimeout() res = %v, wantRes is true", res)
		}
	})
	t.Run("02-isDelayingJobTimeout() return true when job is not timeout", func(t *testing.T) {
		fJob := &FaultJob{UpdateTime: time.Now().Unix()}
		if res := reScheduler.isDelayingJobTimeout(fJob); res {
			t.Errorf("isDelayingJobTimeout() res = %v, wantRes is false", res)
		}
	})
	t.Run("03-isDelayingJobTimeout() job annotation shortens the grace time", func(t *testing.T) {
		fJob := &FaultJob{UpdateTime: time.Now().Unix() - 10,
			Annotations: map[string]string{util.RescheduleGraceOverTimeAnnoKey: "2"}}
		if res := reScheduler.isDelayingJobTimeout(fJob); !res {
			t.Errorf("isDelayingJobTimeout() res = %v, wantRes is true", res)
		}
	})
	t.Run("04-isDelayingJobTimeout() job annotation overrides a short global grace time", func(t *testing.T) {
		shortGlobalReScheduler := fakeTestTTReScheduler(TestReScheduler{})
		shortGlobalReScheduler.GraceDeleteTime = 5
		fJob := &FaultJob{UpdateTime: time.Now().Unix() - 10,
			Annotations: map[string]string{util.RescheduleGraceOverTimeAnnoKey: "900"}}
		if res := shortGlobalReScheduler.isDelayingJobTimeout(fJob); res {
			t.Errorf("isDelayingJobTimeout() res = %v, wantRes is false", res)
		}
	})
}

func TestRestartNeedForceDeleteJobs(t *testing.T) {
	reScheduler := fakeTestTTReScheduler(TestReScheduler{})
	ssn := test.FakeNormalSSN(nil)
	t.Run("01-RestartNeedForceDeleteJobs() return error when ssn is nil",
		func(t *testing.T) {
			err := reScheduler.RestartNeedForceDeleteJobs(nil, plugin.ScheduleEnv{})
			if err == nil {
				t.Errorf("RestartNeedForceDeleteJobs() err = %v, wantErr is not nil", err)
			}
		})
	t.Run("02-RestartNeedForceDeleteJobs() return error when get none jobs", func(t *testing.T) {
		err := reScheduler.RestartNeedForceDeleteJobs(ssn, plugin.ScheduleEnv{})
		if err == nil {
			t.Errorf("RestartNeedForceDeleteJobs() err = %v, wantErr is not nil", err)
		}
	})
	t.Run("03-RestartNeedForceDeleteJobs() return nil when jobs restart success", func(t *testing.T) {
		patch1 := gomonkey.ApplyMethod(reflect.TypeOf(reScheduler), "GetNeedForceDeleteDelayingNPUJobs",
			func(_ *ReScheduler, _ map[api.JobID]plugin.SchedulerJob,
				_ *framework.Session) ([]plugin.SchedulerJob, error) {
				jobs := reCreateSchedulerJob910("", mockJobUID)
				return []plugin.SchedulerJob{jobs}, nil
			})
		defer patch1.Reset()
		patch2 := gomonkey.ApplyMethod(reflect.TypeOf(&FaultJob{}), "ForceDeleteJob",
			func(_ *FaultJob, _ *plugin.SchedulerJob, _ plugin.ScheduleEnv) error {
				return errors.New("force delete job failed")
			})
		defer patch2.Reset()
		reScheduler.DealReSchedulerCache = fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
		reScheduler.FaultJobs = map[api.JobID]*FaultJob{"test-job": {FaultTasks: []FaultTask{}}}
		err := reScheduler.RestartNeedForceDeleteJobs(ssn, plugin.ScheduleEnv{})
		if err != nil {
			t.Errorf("RestartNeedForceDeleteJobs() err = %v, wantErr is not nil", err)
		}
	})
}

func TestRestartFaultJobs(t *testing.T) {
	reScheduler := fakeTestTTReScheduler(TestReScheduler{})
	ssn := test.FakeNormalSSN(nil)
	t.Run("01-RestartFaultJobs() return error when ssn is nil",
		func(t *testing.T) {
			err := reScheduler.RestartFaultJobs(nil, plugin.ScheduleEnv{})
			if err == nil {
				t.Errorf("RestartFaultJobs() err = %v, wantErr is not nil", err)
			}
		})
	t.Run("02-RestartFaultJobs() return nil when ssn is not nil and fault jobs restart success",
		func(t *testing.T) {
			reScheduler.DealReSchedulerCache = fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
			err := reScheduler.RestartFaultJobs(ssn, plugin.ScheduleEnv{})
			if err != nil {
				t.Errorf("RestartFaultJobs() err = %v, wantErr is nil", err)
			}
		})
}

func TestDoRestartJobSkipRescheduleReason(t *testing.T) {
	// mock restartSingleFaultJob to run doRestartJob success branch
	patch := gomonkey.ApplyPrivateMethod(reflect.TypeOf(&FaultJob{}), "restartSingleFaultJob",
		func(_ *FaultJob, _ *framework.Session, _ *ReScheduler, _ *plugin.SchedulerJob, _ plugin.ScheduleEnv) error {
			return nil
		})
	defer patch.Reset()

	ssn := test.FakeNormalSSN(nil)
	env := plugin.ScheduleEnv{}

	fakeJob := fakeFaultJob(string(mockJobUID), mockJobName1, "")
	fakeJob.PendingSessionNum = 0
	fakeJob.ReScheduleKey = JobExternalForcePodFailedReschedulingPrefix
	fakeJob.UUID = types.UID("test-job-real-uid")

	t.Run("01-doRestartJob() skip recording reschedule reason when fault-scheduling is "+
		"external-force-pod-failed", func(t *testing.T) {
		reScheduler := &ReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				JobRecentRescheduleRecords: make(map[api.JobID]*RescheduleReason),
			},
		}
		schedulerJob := plugin.SchedulerJob{}
		schedulerJob.Label = map[string]string{util.SinglePodTag: util.EnableFunc}
		reScheduler.doRestartJob(ssn, env, &fakeJob, schedulerJob)
		if _, recorded := reScheduler.JobRecentRescheduleRecords[mockJobUID]; recorded {
			t.Errorf("doRestartJob() should skip recording for external-force-pod-failed, but recorded")
		}
	})

	t.Run("02-doRestartJob() record reschedule reason when fault-scheduling is not "+
		"external-force-pod-failed", func(t *testing.T) {
		reScheduler := &ReScheduler{
			DealReSchedulerCache: &DealReSchedulerCache{
				JobRecentRescheduleRecords: make(map[api.JobID]*RescheduleReason),
			},
		}
		job := fakeJob
		job.ReScheduleKey = "grace"
		schedulerJob := plugin.SchedulerJob{}
		schedulerJob.Label = map[string]string{util.SinglePodTag: util.EnableFunc}
		reScheduler.doRestartJob(ssn, env, &job, schedulerJob)
		reason, recorded := reScheduler.JobRecentRescheduleRecords[mockJobUID]
		if !recorded {
			t.Errorf("doRestartJob() should record for non-external-force-pod-failed rescheduling")
			return
		}
		if reason.JobID != job.JobUID {
			t.Errorf("doRestartJob() recorded JobID = %v, want %v", reason.JobID, job.JobUID)
		}
		if reason.JobUID != api.JobID(job.UUID) {
			t.Errorf("doRestartJob() recorded JobUID = %v, want %v", reason.JobUID, api.JobID(job.UUID))
		}
	})

	t.Run("03-doRestartJob() skip recording reschedule reason even when pod-rescheduling is not enabled",
		func(t *testing.T) {
			reScheduler := &ReScheduler{
				DealReSchedulerCache: &DealReSchedulerCache{
					JobRecentRescheduleRecords: make(map[api.JobID]*RescheduleReason),
				},
			}
			schedulerJob := plugin.SchedulerJob{}
			reScheduler.doRestartJob(ssn, env, &fakeJob, schedulerJob)
			if _, recorded := reScheduler.JobRecentRescheduleRecords[mockJobUID]; recorded {
				t.Errorf("doRestartJob() should skip recording for external-force-pod-failed, but recorded")
			}
		})

	t.Run("04-doRestartJob() skip recording reschedule reason even after upgrading to job-level rescheduling",
		func(t *testing.T) {
			reScheduler := &ReScheduler{
				DealReSchedulerCache: &DealReSchedulerCache{
					JobRecentRescheduleRecords: make(map[api.JobID]*RescheduleReason),
				},
			}
			job := fakeJob
			job.PendingSessionNum = util.PendingTimes
			schedulerJob := plugin.SchedulerJob{}
			schedulerJob.Label = map[string]string{util.SinglePodTag: util.EnableFunc}
			reScheduler.doRestartJob(ssn, env, &job, schedulerJob)
			if _, recorded := reScheduler.JobRecentRescheduleRecords[mockJobUID]; recorded {
				t.Errorf("doRestartJob() should skip recording for external-force-pod-failed, but recorded")
			}
		})
}

func TestUpdateRescheduleReason(t *testing.T) {
	t.Run("01-updateRescheduleReason() return nil when fJob is nil",
		func(t *testing.T) {
			res := updateRescheduleReason(nil, nil)
			if res != nil {
				t.Errorf("updateRescheduleReason() res = %v, wantRes is nil", res)
			}
		})
	t.Run("02-updateRescheduleReason() set JobUID to job UID when Reasons is nil",
		func(t *testing.T) {
			jobUID := types.UID("test-job-real-uid")
			fJob := &FaultJob{UpdateTime: test.FakeUpdateTime, UUID: jobUID}
			res := updateRescheduleReason(nil, fJob)
			if res == nil {
				t.Errorf("updateRescheduleReason() res = %v, wantRes is not nil", res)
				return
			}
			if res.JobUID != api.JobID(jobUID) {
				t.Errorf("updateRescheduleReason() JobUID = %v, want %v", res.JobUID, api.JobID(jobUID))
			}
		})
}

func createFaultTasks(count int) []FaultTask {
	if count < minTestSliceLen || count > maxTestSliceLen {
		return []FaultTask{}
	}
	faultTasks := make([]FaultTask, count)
	for i := range faultTasks {
		faultTasks[i].IsFaultTask = true
	}
	return faultTasks
}

func TestConvertFaultTaskToRecords(t *testing.T) {
	const numberOfFaultTasks = 10
	t.Run("01-convertFaultTaskToRecords() return empty slice when fJob is nil",
		func(t *testing.T) {
			res := convertFaultTaskToRecords(nil)
			if len(res) != 0 {
				t.Errorf("convertFaultTaskToRecords() res = %v, wantRes is empty slice", res)
			}
		})
	t.Run("02-convertFaultTaskToRecords() return slice when fJob is not nil",
		func(t *testing.T) {
			fJob := fakeFaultJob("vcjob/job0", "job0", "")
			fJob.FaultTasks = append(fJob.FaultTasks, FaultTask{})
			fJob.FaultTasks = append(fJob.FaultTasks, createFaultTasks(numberOfFaultTasks)...)
			res := convertFaultTaskToRecords(&fJob)
			if len(res) == 0 {
				t.Errorf("convertFaultTaskToRecords() res = %v, wantRes is non-empty slice", res)
			}
		})
	t.Run("04-convertFaultTaskToRecords() keep pod-failed when process-recover-enable is not on",
		func(t *testing.T) {
			fJob := FaultJob{
				Labels:     map[string]string{},
				FaultTasks: []FaultTask{{IsFaultTask: true, faultType: PodFailed, TaskName: "pod0"}},
			}
			res := convertFaultTaskToRecords(&fJob)
			if len(res) != 1 {
				t.Fatalf("convertFaultTaskToRecords() len = %d, want 1", len(res))
			}
			if res[0].RescheduleReason != PodFailed {
				t.Errorf("convertFaultTaskToRecords() RescheduleReason = %v, want %v",
					res[0].RescheduleReason, PodFailed)
			}
		})
	t.Run("05-convertFaultTaskToRecords() keep non-pod-failed reason when process-recover-enable is on",
		func(t *testing.T) {
			fJob := FaultJob{
				Labels:     map[string]string{util.ProcessRecoverEnable: util.EnableFunc},
				FaultTasks: []FaultTask{{IsFaultTask: true, faultType: ProcessException, TaskName: "pod0"}},
			}
			res := convertFaultTaskToRecords(&fJob)
			if len(res) != 1 {
				t.Fatalf("convertFaultTaskToRecords() len = %d, want 1", len(res))
			}
			if res[0].RescheduleReason != ProcessException {
				t.Errorf("convertFaultTaskToRecords() RescheduleReason = %v, want %v",
					res[0].RescheduleReason, ProcessException)
			}
		})
}

func TestGetNewCacheJobs(t *testing.T) {
	t.Run("01-getNewCacheJobs() return slice when reScheduler.DealReSchedulerCache is not nil",
		func(t *testing.T) {
			reScheduler := fakeTestTTReScheduler(TestReScheduler{})
			reScheduler.DealReSchedulerCache = fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
			if res := reScheduler.getNewCacheJobs(map[api.JobID]*FaultJob{}); res == nil {
				t.Errorf("getNewCacheJobs() res = %v, wantRes is non-empty slice", res)
			}
		})
}

// TestReduceForSubHealthyNodes sub-health soft-downgrade: nodes with any sub-health kind are
// uniformly docked util.AffScore1(=1), truncated at 0; unregistered nodes / nodes with no
// sub-health kind are untouched.
func TestReduceForSubHealthyNodes(t *testing.T) {
	reScheduler := &ReScheduler{DealReSchedulerCache: &DealReSchedulerCache{
		FaultNodes: map[string]*FaultNode{
			"card":    {NodeName: "card", HasCardSubHealthFault: true},
			"switch":  {NodeName: "switch", HasSwitchSubHealthFault: true},
			"both":    {NodeName: "both", HasCardSubHealthFault: true, HasSwitchSubHealthFault: true},
			"floor":   {NodeName: "floor", HasCardSubHealthFault: true},
			"healthy": {NodeName: "healthy"},
		},
	}}
	smp := map[string]float64{
		"card":    100.0,
		"switch":  100.0,
		"both":    100.0,
		"floor":   0.0,   // 0-score sub-health → max(0, -1) stays 0 (truncate branch)
		"cardLow": 30.0,  // not in FaultNodes → untouched (missing-node branch)
		"healthy": 100.0, // registered but no sub-health kind → untouched
	}
	want := map[string]float64{
		"card":    99.0,
		"switch":  99.0,
		"both":    99.0,
		"floor":   0.0,
		"cardLow": 30.0,
		"healthy": 100.0,
	}
	reScheduler.reduceForSubHealthyNodes(smp)
	if !reflect.DeepEqual(smp, want) {
		t.Errorf("reduceForSubHealthyNodes() = %v, want %v", smp, want)
	}
}

// TestScoreSubHealthGradeEntries subHealth dimension entry (plugin.FaultHandler contract):
// ScoreSubHealthGrade writes the binary segment value 0 for any sub-healthy FaultNode (switch
// or card, either alone or coexisting); healthy nodes are not written (caller's predate default
// 1 kept). It is separate from the legacy reduceForSubHealthyNodes; a nil scoreMap returns
// directly.
func TestScoreSubHealthGradeEntries(t *testing.T) {
	reScheduler := &ReScheduler{DealReSchedulerCache: &DealReSchedulerCache{
		FaultNodes: map[string]*FaultNode{
			"card":   {NodeName: "card", HasCardSubHealthFault: true},
			"switch": {NodeName: "switch", HasSwitchSubHealthFault: true},
			"both":   {NodeName: "both", HasCardSubHealthFault: true, HasSwitchSubHealthFault: true},
		},
	}}
	reScheduler.ScoreSubHealthGrade(nil) // nil guard: does not panic
	smp := map[string]float64{"card": 1.0, "switch": 1.0, "both": 1.0, "ok": 1.0}
	reScheduler.ScoreSubHealthGrade(smp)
	for name, w := range map[string]float64{"card": 0.0, "switch": 0.0, "both": 0.0, "ok": 1.0} {
		if smp[name] != w {
			t.Errorf("ScoreSubHealthGrade() %s = %v, want %v (any sub-health → 0, healthy kept)", name, smp[name], w)
		}
	}
}

// TestScorePreviousFaultNodes previousNode dimension off-branch entry
// (plugin.FaultHandler contract): ScorePreviousFaultNodes writes 0 in place for
// the nodes where this job's fault tasks previously landed; non-fault tasks of
// the job are not treated as landings; a missing job or nil scoreMap returns
// directly. Used by the rescheduler-only scenario (prefer-previous-node off),
// modeling the snapshot read of ScoreBestNPUNodes.
func TestScorePreviousFaultNodes(t *testing.T) {
	reScheduler := &ReScheduler{DealReSchedulerCache: &DealReSchedulerCache{
		FaultJobs: map[api.JobID]*FaultJob{
			"job1": {JobUID: "job1", JobName: "j1", IsFaultJob: true, FaultTasks: []FaultTask{
				{IsFaultTask: true, NodeName: "node1"},
				{IsFaultTask: true, NodeName: "node2"},
				{IsFaultTask: false, NodeName: "node3"},
			}},
			"job2": {JobUID: "job2", JobName: "j2", IsFaultJob: false, FaultTasks: []FaultTask{
				{IsFaultTask: true, NodeName: "node5"},
			}},
		},
	}}
	taskMissing := &api.TaskInfo{Job: "missing"}
	reScheduler.ScorePreviousFaultNodes(taskMissing, nil) // nil guards: must not panic
	smp := map[string]float64{"node1": 1, "node2": 1, "node3": 1, "node9": 1}
	reScheduler.ScorePreviousFaultNodes(taskMissing, smp)
	want := map[string]float64{"node1": 1, "node2": 1, "node3": 1, "node9": 1}
	if !reflect.DeepEqual(smp, want) {
		t.Errorf("ScorePreviousFaultNodes() missing job = %v, want %v (untouched)", smp, want)
	}
	smp = map[string]float64{"node1": 1, "node2": 1, "node3": 1, "node9": 1}
	reScheduler.ScorePreviousFaultNodes(&api.TaskInfo{Job: "job1"}, smp)
	want = map[string]float64{"node1": 0, "node2": 0, "node3": 1, "node9": 1}
	if !reflect.DeepEqual(smp, want) {
		t.Errorf("ScorePreviousFaultNodes() fault job = %v, want %v (fault landings → 0, others kept)", smp, want)
	}
	reScheduler.ScorePreviousFaultNodes(&api.TaskInfo{Job: "job2"}, smp)
	want = map[string]float64{"node1": 0, "node2": 0, "node3": 1, "node9": 1}
	if !reflect.DeepEqual(smp, want) {
		t.Errorf("ScorePreviousFaultNodes() non-fault job = %v, want %v (untouched)", smp, want)
	}
}

func TestScoreBestNPUNodes(t *testing.T) {
	reScheduler := fakeTestTTReScheduler(TestReScheduler{})
	reScheduler.DealReSchedulerCache = fakeCacheWithFJobReSchedulerAddFaultJobWithSession()
	taskInfo := &api.TaskInfo{}
	scoreMap := map[string]float64{"test": 1}
	wantScore := map[string]float64{"test": 1}
	t.Run("01-ScoreBestNPUNodes() scoreMap not change when task is nil",
		func(t *testing.T) {
			reScheduler.ScoreBestNPUNodes(nil, scoreMap)
			if !reflect.DeepEqual(scoreMap, wantScore) {
				t.Errorf("ScoreBestNPUNodes() scoreMap = %v, wantScore is %v", scoreMap, wantScore)
			}
		})
	t.Run("02-ScoreBestNPUNodes() scoreMap not change when fJob is nil",
		func(t *testing.T) {
			reScheduler.ScoreBestNPUNodes(taskInfo, scoreMap)
			if !reflect.DeepEqual(scoreMap, wantScore) {
				t.Errorf("ScoreBestNPUNodes() scoreMap = %v, wantScore is %v", scoreMap, wantScore)
			}
		})
	taskInfo.Job = mockJobUID
	t.Run("03-ScoreBestNPUNodes() scoreMap not change when add scores on scoreMap success",
		func(t *testing.T) {
			reScheduler.ScoreBestNPUNodes(taskInfo, scoreMap)
			if !reflect.DeepEqual(scoreMap, wantScore) {
				t.Errorf("ScoreBestNPUNodes() scoreMap = %v, wantScore is %v", scoreMap, wantScore)
			}

		})
	t.Run("04-ScoreBestNPUNodes() scoreMap not change when fJob.IsFaultJob is false",
		func(t *testing.T) {
			reScheduler.DealReSchedulerCache.FaultJobs = map[api.JobID]*FaultJob{
				mockJobUID: {JobUID: mockJobUID, IsFaultJob: false},
			}
			reScheduler.ScoreBestNPUNodes(taskInfo, scoreMap)
			if !reflect.DeepEqual(scoreMap, wantScore) {
				t.Errorf("ScoreBestNPUNodes() scoreMap = %v, wantScore is %v", scoreMap, wantScore)
			}
		})
}

func TestIsJobCanAssignToSubHealthNode(t *testing.T) {
	type args struct {
		nodeSubHealth        bool
		jobSubHealthStrategy string
	}
	testCases := []struct {
		name       string
		args       args
		wantResult bool
	}{
		{"01-isJobCanAssignToSubHealthNode return false when nodeSubHealth is true and" +
			" jobSubHealthStrategy is not ignore",
			args{true, util.SubHealthyGraceExit}, false},
		{"02-isJobCanAssignToSubHealthNode return true when nodeSubHealth is true and " +
			"jobSubHealthStrategy is ignore",
			args{true, util.SubHealthyIgnore}, true},
		{"03-isJobCanAssignToSubHealthNode return true when nodeSubHealth is false",
			args{false, ""}, true},
	}
	reScheduler := fakeTestTTReScheduler(TestReScheduler{})
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := reScheduler.isJobCanAssignToSubHealthNode(testCase.args.jobSubHealthStrategy,
				testCase.args.nodeSubHealth)
			if result != testCase.wantResult {
				t.Errorf("isJobCanAssignToSubHealthNode() result = %v, want %v", result, testCase.wantResult)
			}
		})
	}
}

func mockFaultDeviceList(index string, faultHandling string) k8s.FaultDeviceList {
	return k8s.FaultDeviceList{
		NPUName:       "npuName" + index,
		FaultHandling: faultHandling,
	}
}

func TestSetTaskFaultReasonByFaultNode(t *testing.T) {
	ftask := &FaultTask{UseCardName: []string{"npuName0"}, IsNpuTask: true}
	testCases := []struct {
		name       string
		fTask      *FaultTask
		fNode      *FaultNode
		wantResult bool
	}{
		{
			name: "01-setTaskFaultReasonByFaultNode return non-empty slice " +
				"when card name match and faulthandling is not NotHandleFault",
			fTask: ftask,
			fNode: &FaultNode{
				FaultDeviceList: []k8s.FaultDeviceList{
					mockFaultDeviceList("0", SubHealthFault),
				},
				IsNpuNode: true},
			wantResult: true,
		},
		{
			name: "02-setTaskFaultReasonByFaultNode return empty slice " +
				"when card name not match or faulthandling is NotHandleFault",
			fTask: ftask,
			fNode: &FaultNode{
				FaultDeviceList: []k8s.FaultDeviceList{
					mockFaultDeviceList("0", NotHandleFault),
				},
				IsNpuNode: true},
			wantResult: false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := setTaskFaultReasonByFaultNode(testCase.fTask, testCase.fNode)
			if (len(result) != 0) != testCase.wantResult {
				t.Errorf("setTaskFaultReasonByFaultNode() result = %v, want is empty slice", result)
			}
		})
	}
}

func TestSetTaskFaultReasonByDpu(t *testing.T) {
	fTask := &FaultTask{UseCardName: []string{"Ascend910-0"}, IsUseRdmaTask: true}
	testCases := []struct {
		name       string
		fTask      *FaultTask
		fNode      *FaultNode
		wantResult bool
	}{
		{
			name:  "01-setTaskFaultReasonByDpu return empty when task is not rdma",
			fTask: &FaultTask{UseCardName: []string{"Ascend910-0"}, IsUseRdmaTask: false},
			fNode: &FaultNode{
				FaultDpuList: []k8s.DPUItem{
					{AffectedNPU: []int{0}, FaultList: []k8s.DpuFaultDetail{{FaultLevel: SeparateDPU}}},
				},
			},
			wantResult: false,
		},
		{
			name:  "02-setTaskFaultReasonByDpu return non-empty when task uses affected NPU",
			fTask: fTask,
			fNode: &FaultNode{
				FaultDpuList: []k8s.DPUItem{
					{AffectedNPU: []int{0}, FaultList: []k8s.DpuFaultDetail{{FaultLevel: SeparateDPU}}},
				},
			},
			wantResult: true,
		},
		{
			name:  "03-setTaskFaultReasonByDpu return empty when task does not use affected NPU",
			fTask: &FaultTask{UseCardName: []string{"Ascend910-7"}, IsUseRdmaTask: true},
			fNode: &FaultNode{
				FaultDpuList: []k8s.DPUItem{
					{AffectedNPU: []int{0}, FaultList: []k8s.DpuFaultDetail{{FaultLevel: SeparateDPU}}},
				},
			},
			wantResult: false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := setTaskFaultReasonByDpu(testCase.fTask, testCase.fNode)
			if (len(result) != 0) != testCase.wantResult {
				t.Errorf("setTaskFaultReasonByDpu() result = %v, want is empty slice", result)
			}
		})
	}
}

func TestSetTaskCardHealthCode(t *testing.T) {
	testCases := []struct {
		name        string
		reScheduler *ReScheduler
		fTask       *FaultTask
		wantError   bool
	}{
		{
			name:        "01-setTaskCardHealthCode return error when task used node is nil",
			reScheduler: &ReScheduler{DealReSchedulerCache: &DealReSchedulerCache{}},
			fTask: &FaultTask{
				IsSoftwareFault: true,
				NodeName:        "",
				IsNpuTask:       true,
			},
			wantError: true,
		},
		{
			name: "02-setTaskCardHealthCode return nil when get match node and node is unhealthy",
			reScheduler: &ReScheduler{DealReSchedulerCache: &DealReSchedulerCache{
				FaultNodes: map[string]*FaultNode{
					"nodeName0": {
						NodeName:        "nodeName0",
						NodeHealthState: NodeUnhealthy,
						FaultDeviceList: []k8s.FaultDeviceList{
							mockFaultDeviceList("0", NotHandleFault),
						},
						IsNpuNode: true},
				},
			}},
			fTask: &FaultTask{
				IsSoftwareFault: true,
				NodeName:        "nodeName0",
				IsNpuTask:       true,
			},
			wantError: false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.reScheduler.setTaskCardHealthCode(testCase.fTask)
			if (err != nil) != testCase.wantError {
				t.Errorf("setTaskCardHealthCode() err = %v, want is nil", err)
			}
		})
	}
}

func TestReSchedulerUseAnnotation01(t *testing.T) {
	t.Run("01-UseAnnotation does nothing when reScheduler is nil", func(t *testing.T) {
		var reScheduler *ReScheduler = nil
		task := &api.TaskInfo{}
		reScheduler.UseAnnotation(task)
	})

	t.Run("02-UseAnnotation does nothing when task is nil", func(t *testing.T) {
		reScheduler := &ReScheduler{}
		var task *api.TaskInfo = nil
		reScheduler.UseAnnotation(task)
	})

	t.Run("03-UseAnnotation does nothing when task.Job not in reScheduler.Jobs", func(t *testing.T) {
		reScheduler := &ReScheduler{Jobs: make(map[api.JobID]plugin.SchedulerJob),
			DealReSchedulerCache: &DealReSchedulerCache{}}
		reScheduler.FaultJobs = make(map[api.JobID]*FaultJob)
		task := &api.TaskInfo{Job: "non-existent-job"}
		reScheduler.UseAnnotation(task)
	})

	t.Run("04-UseAnnotation does nothing when task.Job not in reScheduler.FaultJobs", func(t *testing.T) {
		jobID := api.JobID("test-job")
		reScheduler := &ReScheduler{Jobs: map[api.JobID]plugin.SchedulerJob{jobID: {}},
			DealReSchedulerCache: &DealReSchedulerCache{}}

		reScheduler.FaultJobs = make(map[api.JobID]*FaultJob)
		task := &api.TaskInfo{Job: jobID}
		reScheduler.UseAnnotation(task)
	})
}

func TestReSchedulerUseAnnotation02(t *testing.T) {
	t.Run("05-UseAnnotation does nothing when IsJobSingleRescheduling returns false", func(t *testing.T) {
		jobID := api.JobID("test-job")
		vcJob := plugin.SchedulerJob{}
		vcJob.NPUJob = &util.NPUJob{}
		fJob := &FaultJob{
			PendingSessionNum: util.PendingTimes,
		}
		reScheduler := &ReScheduler{Jobs: map[api.JobID]plugin.SchedulerJob{jobID: vcJob},
			DealReSchedulerCache: &DealReSchedulerCache{}}
		reScheduler.FaultJobs = map[api.JobID]*FaultJob{jobID: fJob}
		task := &api.TaskInfo{
			Job: jobID,
		}
		reScheduler.UseAnnotation(task)
	})

	t.Run("06-UseAnnotation does nothing when no matching FaultTask", func(t *testing.T) {
		jobID := api.JobID("test-job")
		vcJob := plugin.SchedulerJob{}
		vcJob.NPUJob = &util.NPUJob{}
		vcJob.Label = map[string]string{util.SinglePodTag: util.EnableFunc}
		fJob := &FaultJob{
			PendingSessionNum: 0,
			FaultTasks:        []FaultTask{{TaskName: "other-task", TaskNamespace: "default", NodeName: "node1"}},
		}
		reScheduler := &ReScheduler{Jobs: map[api.JobID]plugin.SchedulerJob{jobID: vcJob},
			DealReSchedulerCache: &DealReSchedulerCache{}}
		reScheduler.FaultJobs = map[api.JobID]*FaultJob{jobID: fJob}
		task := &api.TaskInfo{
			Name:      "test-task",
			Namespace: "default",
			Job:       jobID,
		}
		task.NodeName = "node2"
		reScheduler.UseAnnotation(task)
	})
}

func TestSetFaultTaskUseNodeLinkDownTime(t *testing.T) {
	t.Run("setFaultTaskUseNodeLinkDownTime faultType is RelationFaultSeparate", func(t *testing.T) {
		reScheduler := &ReScheduler{DealReSchedulerCache: &DealReSchedulerCache{
			FaultNodes: map[string]*FaultNode{
				"node0": {
					FaultDeviceList: []k8s.FaultDeviceList{
						{
							FaultLevel: NotHandleFault,
							FaultCode:  linkDownFaultCode,
						},
					},
				},
			},
		},
		}
		faultJob := fakeFaultJob("vcjob/job1", "job1", "on")
		faultJob.FaultTasks[0].faultType = util.RelationFault
		reScheduler.setFaultTaskUseNodeLinkDownTime(&faultJob)
		faultNode := reScheduler.FaultNodes["node0"]
		if faultNode == nil {
			t.Errorf("setFaultTaskUseNodeLinkDownTime() data wrong.")
		}
	})
	t.Run("setFaultTaskUseNodeLinkDownTime deviceFault is NotHandleFault", func(t *testing.T) {
		reScheduler := &ReScheduler{DealReSchedulerCache: &DealReSchedulerCache{
			FaultNodes: map[string]*FaultNode{
				"node0": {
					FaultDeviceList: []k8s.FaultDeviceList{
						{
							FaultLevel: NotHandleFault,
						},
					},
				},
			},
		},
		}
		faultJob := fakeFaultJob("vcjob/job1", "job1", "on")
		faultJob.FaultTasks[1].faultType = util.RelationFault
		reScheduler.setFaultTaskUseNodeLinkDownTime(&faultJob)
		faultNode := reScheduler.FaultNodes["node0"]
		if faultNode == nil {
			t.Errorf("setFaultTaskUseNodeLinkDownTime() data wrong.")
		}
	})
}

func TestUpdateFaultJobInfo_HotSwitchBackupPodScheduled(t *testing.T) {
	npuJob := plugin.SchedulerJob{
		SuperPods: map[string][]plugin.SuperNode{
			"0": {{Name: "node0", TopoTreeName: "topoA"}, {Name: "node1", TopoTreeName: "topoA"}},
		},
	}
	reScheduler := &ReScheduler{
		DealReSchedulerCache: &DealReSchedulerCache{},
		Jobs:                 map[api.JobID]plugin.SchedulerJob{},
	}
	fJob := &FaultJob{
		IsFaultJob: true,
		JobUID:     "vcjob/job1",
		FaultTasks: []FaultTask{
			{
				IsFaultTask:       true,
				TaskName:          "origin-pod",
				NodeName:          "node0",
				IsHotSwitchDelete: true,
				Annotations: map[string]string{
					consts.BackupNewPodNameKey: "backup-pod",
					util.SuperPodRankKey:       "0",
				},
			},
			{
				IsFaultTask: false,
				TaskName:    "backup-pod",
				NodeName:    "node2",
				Annotations: map[string]string{
					consts.BackupSourcePodNameKey: "origin-pod",
				},
			},
		},
	}
	patch := gomonkey.ApplyFunc(rebuildScheduledSuperPods,
		func(plugin.SchedulerJob, plugin.ScheduleEnv) map[string][]plugin.SuperNode {
			return npuJob.SuperPods
		})
	defer patch.Reset()
	fJob.updateFaultJobInfo(npuJob, reScheduler, plugin.ScheduleEnv{})
	updatedJob := reScheduler.Jobs["vcjob/job1"]
	if updatedJob.SuperPods["0"][0].Name != "node2" {
		t.Errorf("updateFaultJobInfo() should replace node0 with node2, got %s",
			updatedJob.SuperPods["0"][0].Name)
	}
}

func TestUpdateFaultJobInfo_HotSwitchBackupPodPending(t *testing.T) {
	npuJob := plugin.SchedulerJob{
		SuperPods: map[string][]plugin.SuperNode{
			"0": {{Name: "node0", TopoTreeName: "topoA"}, {Name: "node1", TopoTreeName: "topoA"}},
		},
	}
	reScheduler := &ReScheduler{
		DealReSchedulerCache: &DealReSchedulerCache{},
		Jobs:                 map[api.JobID]plugin.SchedulerJob{},
	}
	fJob := &FaultJob{
		IsFaultJob: true,
		JobUID:     "vcjob/job1",
		FaultTasks: []FaultTask{
			{
				IsFaultTask:       true,
				TaskName:          "origin-pod",
				NodeName:          "node0",
				IsHotSwitchDelete: true,
				Annotations: map[string]string{
					consts.BackupNewPodNameKey: "backup-pod",
					util.SuperPodRankKey:       "0",
				},
			},
			{
				IsFaultTask: false,
				TaskName:    "backup-pod",
				NodeName:    "",
				Annotations: map[string]string{
					consts.BackupSourcePodNameKey: "origin-pod",
				},
			},
		},
	}
	patch := gomonkey.ApplyFunc(rebuildScheduledSuperPods,
		func(plugin.SchedulerJob, plugin.ScheduleEnv) map[string][]plugin.SuperNode {
			return npuJob.SuperPods
		})
	defer patch.Reset()
	fJob.updateFaultJobInfo(npuJob, reScheduler, plugin.ScheduleEnv{})
	updatedJob := reScheduler.Jobs["vcjob/job1"]
	if updatedJob.SuperPods["0"][0].Name != "node0" {
		t.Errorf("updateFaultJobInfo() should keep node0 when backup pod is pending, got %s",
			updatedJob.SuperPods["0"][0].Name)
	}
}

func TestSetSwitchAndNodeFaultReason(t *testing.T) {
	testCases := []struct {
		name      string
		fNode     *FaultNode
		wantLen   int
		wantCodes []string
	}{
		{
			name: "01-setSwitchAndNodeFaultReason return empty slice when switch fault level is empty " +
				"and node fault list is empty",
			fNode: &FaultNode{
				NodeName:    "node0",
				SwitchFault: FaultDetail{},
				NodeFault:   nil,
			},
			wantLen:   0,
			wantCodes: nil,
		},
		{
			name: "02-setSwitchAndNodeFaultReason return one reason when only switch fault is set",
			fNode: &FaultNode{
				NodeName: "node1",
				SwitchFault: FaultDetail{
					FaultCode:  []string{"codeA", "codeB"},
					FaultLevel: PreSeparateNPU,
				},
			},
			wantLen:   1,
			wantCodes: []string{"codeA,codeB"},
		},
		{
			name: "03-setSwitchAndNodeFaultReason return reasons for both switch and node faults",
			fNode: &FaultNode{
				NodeName: "node2",
				SwitchFault: FaultDetail{
					FaultCode:  []string{"swCode"},
					FaultLevel: PreSeparateNPU,
				},
				NodeFault: []FaultDetail{
					{FaultCode: []string{"nodeCode1"}, FaultLevel: PreSeparateNPU},
					{FaultCode: []string{"nodeCode2"}, FaultLevel: PreSeparateNPU},
				},
			},
			wantLen:   3,
			wantCodes: []string{"swCode", "nodeCode1", "nodeCode2"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := setSwitchAndNodeFaultReason(testCase.fNode)
			if len(result) != testCase.wantLen {
				t.Errorf("setSwitchAndNodeFaultReason() len = %d, want %d", len(result), testCase.wantLen)
			}
			for i, reason := range result {
				if reason.NodeName != testCase.fNode.NodeName {
					t.Errorf("setSwitchAndNodeFaultReason() reason[%d].NodeName = %s, want %s",
						i, reason.NodeName, testCase.fNode.NodeName)
				}
				if testCase.wantCodes != nil && i < len(testCase.wantCodes) {
					if reason.FaultCode != testCase.wantCodes[i] {
						t.Errorf("setSwitchAndNodeFaultReason() reason[%d].FaultCode = %s, want %s",
							i, reason.FaultCode, testCase.wantCodes[i])
					}
				}
			}
		})
	}
}

func TestUpdateFaultJobInfo_HotSwitchNonFaultTaskSkip(t *testing.T) {
	npuJob := plugin.SchedulerJob{
		SuperPods: map[string][]plugin.SuperNode{
			"0": {{Name: "node0", TopoTreeName: "topoA"}, {Name: "node1", TopoTreeName: "topoA"}},
		},
	}
	reScheduler := &ReScheduler{
		DealReSchedulerCache: &DealReSchedulerCache{},
		Jobs:                 map[api.JobID]plugin.SchedulerJob{},
	}
	fJob := &FaultJob{
		IsFaultJob: true,
		JobUID:     "vcjob/job1",
		FaultTasks: []FaultTask{
			{
				IsFaultTask:       true,
				TaskName:          "fault-pod",
				NodeName:          "node0",
				IsHotSwitchDelete: false,
				Annotations:       map[string]string{},
			},
		},
	}
	patch := gomonkey.ApplyFunc(rebuildScheduledSuperPods,
		func(plugin.SchedulerJob, plugin.ScheduleEnv) map[string][]plugin.SuperNode {
			return npuJob.SuperPods
		})
	defer patch.Reset()
	fJob.updateFaultJobInfo(npuJob, reScheduler, plugin.ScheduleEnv{})
	updatedJob := reScheduler.Jobs["vcjob/job1"]
	if updatedJob.SuperPods != nil {
		t.Errorf("updateFaultJobInfo() should nil SuperPods for non-hot-switch fault task, got %v",
			updatedJob.SuperPods)
	}
}

func TestUpdateFaultJobInfo_HotSwitchNoSuperPodRankKey(t *testing.T) {
	npuJob := plugin.SchedulerJob{
		SuperPods: map[string][]plugin.SuperNode{
			"0": {{Name: "node0", TopoTreeName: "topoA"}, {Name: "node1", TopoTreeName: "topoA"}},
		},
	}
	reScheduler := &ReScheduler{
		DealReSchedulerCache: &DealReSchedulerCache{},
		Jobs:                 map[api.JobID]plugin.SchedulerJob{},
	}
	fJob := &FaultJob{
		IsFaultJob: true,
		JobUID:     "vcjob/job1",
		FaultTasks: []FaultTask{
			{
				IsFaultTask:       true,
				TaskName:          "origin-pod",
				NodeName:          "node0",
				IsHotSwitchDelete: true,
				Annotations: map[string]string{
					consts.BackupNewPodNameKey: "backup-pod",
				},
			},
			{
				IsFaultTask: false,
				TaskName:    "backup-pod",
				NodeName:    "node2",
				Annotations: map[string]string{
					consts.BackupSourcePodNameKey: "origin-pod",
				},
			},
		},
	}
	patch := gomonkey.ApplyFunc(rebuildScheduledSuperPods,
		func(plugin.SchedulerJob, plugin.ScheduleEnv) map[string][]plugin.SuperNode {
			return npuJob.SuperPods
		})
	defer patch.Reset()
	fJob.updateFaultJobInfo(npuJob, reScheduler, plugin.ScheduleEnv{})
	updatedJob := reScheduler.Jobs["vcjob/job1"]
	if updatedJob.SuperPods["0"][0].Name != "node0" {
		t.Errorf("updateFaultJobInfo() should not replace when superPodRankKey is missing, got %s",
			updatedJob.SuperPods["0"][0].Name)
	}
}

func TestUpdateFaultJobInfo_NotFaultJob(t *testing.T) {
	npuJob := plugin.SchedulerJob{
		SuperPods: map[string][]plugin.SuperNode{
			"0": {{Name: "node0"}, {Name: "node1"}},
		},
	}
	reScheduler := &ReScheduler{
		DealReSchedulerCache: &DealReSchedulerCache{},
		Jobs:                 map[api.JobID]plugin.SchedulerJob{},
	}
	fJob := &FaultJob{
		IsFaultJob: false,
		JobUID:     "vcjob/job1",
		FaultTasks: []FaultTask{},
	}
	patch := gomonkey.ApplyFunc(rebuildScheduledSuperPods,
		func(plugin.SchedulerJob, plugin.ScheduleEnv) map[string][]plugin.SuperNode {
			return npuJob.SuperPods
		})
	defer patch.Reset()
	fJob.updateFaultJobInfo(npuJob, reScheduler, plugin.ScheduleEnv{})
	if fJob.SuperPods == nil {
		t.Error("updateFaultJobInfo() should set fJob.SuperPods even for non-fault job")
	}
}

// cnfFaultNodeName is the node checked by the check*Fault tests below
const cnfFaultNodeName = "cnf-node"

// cnfDpuSeparateLevel makes hasDpuNodeSeparateFault return true
const cnfDpuSeparateLevel = "SeparateFault"

// cnfLinkDownCardName is the l1 link-down card recorded into the node annotation
const cnfLinkDownCardName = "Ascend910-0"

// cnfLinkDownExpiredSeconds pushes the link-down time beyond linkDownFaultTimeout
const cnfLinkDownExpiredSeconds = 1

// cnfWithholdSeconds is a tolerance window longer than shElapsedSeconds (5),
// so the job is still withheld inside the window
const cnfWithholdSeconds = 10

// cnfCheckNode builds a plain node and its healthy fault-node counterpart
func cnfCheckNode() (*plugin.NPUNode, *FaultNode) {
	node := &plugin.NPUNode{CommonNode: plugin.CommonNode{Name: cnfFaultNodeName,
		Annotation: map[string]string{}}}
	return node, fakeTestFaultNodeNodeHealthy(cnfFaultNodeName)
}

func TestCheckHardFault(t *testing.T) {
	cases := []struct {
		name         string
		healthState  string
		preSeparate  bool
		rdma         bool
		dpuDropFault bool
		wantErr      string
	}{
		{"should pass when the node is healthy", "", false, false, false, ""},
		{"should reject when the node state is node unhealthy",
			NodeUnhealthy, false, false, false, "node is unhealthy"},
		{"should reject when the node is in pre-separate state",
			"", true, false, false, util.PreSeparateFaultCode},
		{"should reject an rdma task when the dpu has card drop fault",
			"", false, true, true, "dpu card drop fault"},
		{"should pass a non-rdma task when the dpu has card drop fault",
			"", false, false, true, ""},
	}
	for _, c := range cases {
		convey.Convey(c.name, t, func() {
			patches := gomonkey.ApplyFuncReturn(util.IsRdmaTask, c.rdma)
			defer patches.Reset()
			node, fNode := cnfCheckNode()
			if c.preSeparate {
				node.Annotation[util.NodeHealthyStatusKey] = util.PreSeparateFaultCode
			}
			fNode.NodeHealthState = c.healthState
			if c.dpuDropFault {
				fNode.DpuNodeEvent = &k8s.DpuNodeEvent{
					FaultList: []k8s.DpuFaultDetail{{FaultLevel: cnfDpuSeparateLevel}}}
			}
			err := (&ReScheduler{}).checkHardFault(node, &api.TaskInfo{}, fNode)
			if c.wantErr == "" {
				convey.So(err, convey.ShouldBeNil)
				return
			}
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, c.wantErr)
		})
	}
}

func TestCheckSubHealthyFault(t *testing.T) {
	patches := gomonkey.ApplyFuncReturn(cache.SessionElapsed, int64(shElapsedSeconds), true)
	defer patches.Reset()
	cases := []struct {
		name      string
		strategy  string
		cardSub   bool
		switchSub bool
		rdma      bool
		dpuSub    bool
		afterTime int64
		wantErr   string
	}{
		{"should reject when the strategy is not ignore and the node has card sub-healthy fault",
			util.SubHealthyForceExit, true, false, false, false, cnfWithholdSeconds,
			"NodePredicate failed"},
		{"should reject a switch sub-healthy node within the window",
			util.SubHealthyIgnore, false, true, false, false, cnfWithholdSeconds, "switch sub-healthy"},
		{"should release a switch sub-healthy node after the window",
			util.SubHealthyIgnore, false, true, false, false, shElapsedSeconds, ""},
		{"should reject an rdma task on a dpu sub-healthy node by the non-ignore strategy",
			util.SubHealthyForceExit, false, false, true, true, cnfWithholdSeconds,
			"not suitable for rdma full card task"},
		{"should reject an rdma task on a dpu sub-healthy node within the window",
			util.SubHealthyIgnore, false, false, true, true, cnfWithholdSeconds, "dpu subhealth fault"},
		{"should release an rdma task on a dpu sub-healthy node after the window",
			util.SubHealthyIgnore, false, false, true, true, shElapsedSeconds, ""},
		{"should release a healthy node within the window",
			util.SubHealthyIgnore, false, false, false, false, cnfWithholdSeconds, ""},
	}
	for _, c := range cases {
		convey.Convey(c.name, t, func() {
			rdma := gomonkey.ApplyFuncReturn(util.IsRdmaTask, c.rdma)
			defer rdma.Reset()
			node, fNode := cnfCheckNode()
			fNode.HasCardSubHealthFault = c.cardSub
			fNode.HasSwitchSubHealthFault = c.switchSub
			if c.dpuSub {
				fNode.FaultDpuList = []k8s.DPUItem{{FaultList: []k8s.DpuFaultDetail{
					{FaultLevel: SubHealthFault}}}}
			}
			job := shSchedulerJob(c.strategy, c.afterTime)
			err := (&ReScheduler{}).checkSubHealthyFault(node, &api.TaskInfo{}, job, fNode)
			if c.wantErr == "" {
				convey.So(err, convey.ShouldBeNil)
				return
			}
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, c.wantErr)
		})
	}
}

func TestCheckLinkDownFault(t *testing.T) {
	cases := []struct {
		name        string
		linkDown    bool
		expired     bool
		haveCards   bool
		wantWritten bool
	}{
		{"should pass when the link down time is zero", false, false, false, false},
		{"should pass when the link down fault timed out", false, true, true, false},
		{"should record the l1 link down cards within the timeout", true, false, true, true},
		{"should not record when there is no l1 link down card within the timeout",
			true, false, false, false},
	}
	for _, c := range cases {
		convey.Convey(c.name, t, func() {
			node, fNode := cnfCheckNode()
			if c.linkDown {
				fNode.LinkDownTime = time.Now().Unix()
			}
			if c.expired {
				fNode.LinkDownTime = time.Now().Unix() - linkDownFaultTimeout - cnfLinkDownExpiredSeconds
			}
			if c.haveCards {
				fNode.FaultDeviceList = []k8s.FaultDeviceList{{
					NPUName: cnfLinkDownCardName, FaultCode: linkDownFaultCode,
					FaultHandling: NotHandleFault}}
			}
			err := (&ReScheduler{}).checkLinkDownFault(node, fNode)
			convey.So(err, convey.ShouldBeNil)
			key := fmt.Sprintf("%s-%s", fNode.NPUName, CardNetworkUnhealthy)
			if c.wantWritten {
				convey.So(node.Annotation[key], convey.ShouldEqual, cnfLinkDownCardName)
				return
			}
			convey.So(node.Annotation[key], convey.ShouldBeEmpty)
		})
	}
}
