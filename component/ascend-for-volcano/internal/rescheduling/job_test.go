/*
Copyright(C)2020-2022. Huawei Technologies Co.,Ltd. All rights reserved.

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
	"reflect"
	"strconv"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	v1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/consts"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/test"
)

type FaultJobTestField struct {
	ReScheduleKey       string
	IsFaultJob          bool
	IsInSession         bool
	JobName             string
	JobUID              api.JobID
	JobNamespace        string
	JobRankIds          []string
	NodeNames           []string
	FaultTasks          []FaultTask
	UpdateTime          int64
	JobRankIdCreateTime int64
	FaultTypes          []string
	DeleteExecutedFlag  bool
	ElasticScheduling   string
}

type FaultJobForceDeleteJobArgs struct {
	schedulerJob    *plugin.SchedulerJob
	cacheFuncBefore func()
	cacheFuncAfter  func()
}

type FaultJobForceDeleteJobTests struct {
	name    string
	fields  FaultJobTestField
	args    FaultJobForceDeleteJobArgs
	wantErr bool
}

func buildFaultJobForceDeleteJobTests() []FaultJobForceDeleteJobTests {
	var tmpPatch *gomonkey.Patches = nil
	faultTask1 := fakeReSchedulerFaultTask(true, []string{"pod0", "vcjob", "node0", "job0", "0"}, 0)
	faultTask2 := fakeReSchedulerFaultTask(false, []string{"pod1", "vcjob", "node1", "job0", "1"}, 0)
	schedulerJob := fakeSchedulerJobEmptyTask("job0", "vcjob")
	test1 := FaultJobForceDeleteJobTests{
		name: "01-FaultJobForceDeleteJob()-delete success",
		fields: FaultJobTestField{
			JobName:             "job0",
			JobUID:              "vcjob/job0",
			JobNamespace:        "vcjob",
			JobRankIds:          nil,
			NodeNames:           nil,
			FaultTasks:          []FaultTask{faultTask1, faultTask2},
			UpdateTime:          0,
			JobRankIdCreateTime: 0,
			FaultTypes:          nil,
			DeleteExecutedFlag:  false,
		},
		args: FaultJobForceDeleteJobArgs{
			schedulerJob: &schedulerJob,
			cacheFuncBefore: func() {
				tmpPatch = gomonkey.ApplyMethod(reflect.TypeOf(&FaultTask{}), "DeleteRealPodByTask",
					func(_ *FaultTask, _ kubernetes.Interface, _ int64) error { return nil })
			},
			cacheFuncAfter: func() {
				if tmpPatch != nil {
					tmpPatch.Reset()
				}
			},
		},
		wantErr: false,
	}
	tests := []FaultJobForceDeleteJobTests{
		test1,
	}
	return tests
}

// TestFaultJobForceDeleteJob test for force delete function
func TestFaultJobForceDeleteJob(t *testing.T) {
	env := plugin.ScheduleEnv{}
	env.SuperPodInfo = plugin.NewSuperPodInfo()
	tests := buildFaultJobForceDeleteJobTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.args.cacheFuncBefore()
			fJob := &FaultJob{
				ReScheduleKey:      tt.fields.ReScheduleKey,
				IsFaultJob:         tt.fields.IsFaultJob,
				JobName:            tt.fields.JobName,
				JobUID:             tt.fields.JobUID,
				JobNamespace:       tt.fields.JobNamespace,
				FaultTasks:         tt.fields.FaultTasks,
				UpdateTime:         tt.fields.UpdateTime,
				FaultTypes:         tt.fields.FaultTypes,
				DeleteExecutedFlag: tt.fields.DeleteExecutedFlag,
				ElasticScheduling:  tt.fields.ElasticScheduling,
			}
			if err := fJob.ForceDeleteJob(tt.args.schedulerJob, env); (err != nil) != tt.wantErr {
				t.Errorf("ForceDeleteJob() error = %v, wantErr %v", err, tt.wantErr)
			}
			tt.args.cacheFuncAfter()
		})
	}
}

// TestGetVirSupPodId test getVirSupPodId
func TestGetVirSupPodId(t *testing.T) {
	env := plugin.ScheduleEnv{}
	env.SuperPodInfo = plugin.NewSuperPodInfo()
	fJob := &FaultJob{
		JobUID: "test",
	}
	t.Run("getVirSupPodId", func(t *testing.T) {
		if result := fJob.getVirSupPodId("node", env); result != "" {
			t.Errorf("return empty when SuperPodReschdInfo "+
				"doesn't have job test result = %v, want %v", result, "")
		}
		env.SuperPodInfo.SuperPodReschdInfo["test"] = map[string][]plugin.SuperNode{
			"0": {
				plugin.SuperNode{
					SuperPodID: 1,
					Name:       "node1",
				},
			},
		}
		if result := fJob.getVirSupPodId("node", env); result != "" {
			t.Errorf("return empty when name != node1 result = %v, want %v", result, "")
		}
		if result := fJob.getVirSupPodId("node1", env); result != "0" {
			t.Errorf("return 0 when name == node1 result = %v, want %v", result, "0")
		}
	})
}

// TestIsContainTask test isContainTask
func TestIsContainTask(t *testing.T) {
	env := plugin.ScheduleEnv{}
	env.SuperPodInfo = plugin.NewSuperPodInfo()

	fJob := &FaultJob{
		JobUID: "test",
	}
	t.Run("isContainTask", func(t *testing.T) {
		if result := fJob.isContainTask([]string{"0"}, "node", env); result != false {
			t.Errorf("return false when SuperPodReschdInfo doesn't have job test "+
				"result = %v, want %v", result, false)
		}
		env.SuperPodInfo.SuperPodReschdInfo["test"] = map[string][]plugin.SuperNode{
			"0": {
				plugin.SuperNode{
					SuperPodID: 1,
					Name:       "node1",
				},
			},
		}
		if result := fJob.isContainTask([]string{"0"}, "node", env); result != false {
			t.Errorf("return false when name != node1 result = %v, want %v", result, false)
		}
		if result := fJob.isContainTask([]string{"0"}, "node1", env); result != true {
			t.Errorf("return true when name == node1 result = %v, want %v", result, true)
		}
	})
}

// testGetRestartInfosTestCase defines the test case structure for getRestartInfos
type testGetRestartInfosTestCase struct {
	name       string
	isNpuJob   bool
	faultTasks []FaultTask
	wantReason []FaultReasonList
}

// buildBasicRestartInfosTests builds basic test cases for getRestartInfos
func buildBasicRestartInfosTests() []testGetRestartInfosTestCase {
	return []testGetRestartInfosTestCase{
		{
			name:     "fault task with null reason return nil",
			isNpuJob: false,
			faultTasks: []FaultTask{{
				IsFaultTask:   true,
				NodeRankIndex: util.Rank0,
				Labels:        map[string]string{},
			}},
			wantReason: nil,
		},
		{
			name:     "fault task with normal reason",
			isNpuJob: true,
			faultTasks: []FaultTask{{
				IsFaultTask:   true,
				NodeRankIndex: util.Rank0,
				Labels:        map[string]string{},
				Reason:        []FaultReasonList{{}},
			}},
			wantReason: []FaultReasonList{{}},
		},
	}
}

// TestGetRestartInfos tests the getRestartInfos function, focusing on isMasterFault value
func TestGetRestartInfos(t *testing.T) {
	tests := buildBasicRestartInfosTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fJob := &FaultJob{FaultTasks: tt.faultTasks}

			gotReason := fJob.getRestartInfos()
			if gotReason != GetTaskRestartReason(tt.wantReason) {
				t.Errorf("getRestartInfos() gotReason = %v, want %v", gotReason, GetTaskRestartReason(tt.wantReason))
			}
		})
	}
}

func TestGetJobFaultRescheduleLabel(t *testing.T) {
	t.Run("01-GetJobFaultRescheduleLabel return error when job is nil", func(t *testing.T) {
		fJob := &FaultJob{JobUID: "test"}
		res := fJob.GetJobFaultRescheduleLabel()
		if res != JobOffRescheduleLabelValue {
			t.Errorf("GetJobFaultRescheduleLabel() res = %v, wantRes is %v", res, JobOffRescheduleLabelValue)
		}
	})
}

type isNormalJobNeedRestartTestCase struct {
	name    string
	fJob    *FaultJob
	wantRes bool
}

func buildIsNormalJobNeedRestartTestCases() []isNormalJobNeedRestartTestCase {
	return []isNormalJobNeedRestartTestCase{
		{
			name:    "01-IsNormalJobNeedRestart return false when fJob is nil",
			fJob:    nil,
			wantRes: false,
		},
		{
			name:    "02-IsNormalJobNeedRestart return true when IsSoftwareFault is true",
			fJob:    &FaultJob{FaultTasks: []FaultTask{{IsSoftwareFault: true}}},
			wantRes: true,
		},
		{
			name: "03-IsNormalJobNeedRestart return true when FaultHandling is PreSeparateNPU",
			fJob: &FaultJob{FaultTasks: []FaultTask{{
				Reason: []FaultReasonList{
					{FaultDeviceList: k8s.FaultDeviceList{FaultHandling: PreSeparateNPU}},
				},
			}}},
			wantRes: true,
		},
	}
}

func TestIsNormalJobNeedRestart(t *testing.T) {
	testCases := buildIsNormalJobNeedRestartTestCases()
	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			if res := tt.fJob.IsNormalJobNeedRestart(); res != tt.wantRes {
				t.Errorf("IsNormalJobNeedRestart() res = %v, wantRes is %v", res, tt.wantRes)
			}
		})
	}
}

const (
	mockJobName   = "job0"
	mockTaskUID   = "task01"
	mockCardName1 = "npu1"
	mockCardName2 = "npu2"
	mockJobUID    = "vcjob/job0"
	mockNumFive   = 5
)

func TestIsJobGraceDeleteSuccess(t *testing.T) {
	fJob := &FaultJob{FaultTasks: []FaultTask{{
		IsFaultTask: true,
		TaskUID:     mockTaskUID,
		UseCardName: []string{mockCardName1, mockCardName2},
	}}}
	jobInfo := test.FakeNormalTestJob(mockJobName, util.NPUIndex2)
	t.Run("01-isJobGraceDeleteSuccess return true when jobInfo.Tasks is nil", func(t *testing.T) {
		if res := fJob.isJobGraceDeleteSuccess(jobInfo, false); res != true {
			t.Errorf("isJobGraceDeleteSuccess() res = %v, want true", res)
		}
	})
	t.Run("02-isJobGraceDeleteSuccess return true when jobInfo.PodGroup.Labels is not nil",
		func(t *testing.T) {
			fJob.PendingSessionNum = util.SpPendingTimes
			jobInfo.Tasks = map[api.TaskID]*api.TaskInfo{
				mockTaskUID: {Pod: &v1.Pod{}},
			}
			jobInfo.PodGroup.Labels = map[string]string{
				util.SinglePodTag: util.EnableFunc,
			}
			if res := fJob.isJobGraceDeleteSuccess(jobInfo, false); res != true {
				t.Errorf("isJobGraceDeleteSuccess() res = %v, want true", res)
			}
		})
}

func TestDeleteJobWithLabels(t *testing.T) {
	ssn := test.FakeNormalSSN(nil)
	t.Run("01-deleteJobWithLabels return error when isFaultJobCanRestarted failed", func(t *testing.T) {
		fJob := &FaultJob{JobUID: mockJobUID}
		err := fJob.deleteJobWithLabels(ssn, &ReScheduler{}, &plugin.SchedulerJob{}, plugin.ScheduleEnv{})
		if err == nil {
			t.Errorf("deleteJobWithLabels() err = %v, wantErr is nil", err)
		}
	})
	t.Run("02-deleteJobWithLabels return error when deleteJobWithSubHealthyLabels success", func(t *testing.T) {
		fJob := &FaultJob{JobUID: mockJobUID, SubHealthyStrategy: util.SubHealthyForceExit, IsSubHealthFault: true,
			IsFaultJob: true, faultReason: PodHealthy}
		env := plugin.ScheduleEnv{
			FrameAttr: plugin.VolcanoFrame{
				KubeClient: fake.NewSimpleClientset(),
			},
			ClusterCache: plugin.ClusterCache{
				SuperPodInfo: &plugin.SuperPodInfo{
					SuperPodFaultTaskNodes: map[api.JobID][]string{mockJobUID: {}},
				},
			},
		}
		if err := fJob.deleteJobWithLabels(ssn, &ReScheduler{}, &plugin.SchedulerJob{}, env); err != nil {
			t.Errorf("deleteJobWithLabels() err = %v, wantErr is nil", err)
		}
	})
}

type isFaultJobCanRestartedTestCase struct {
	name       string
	fJob       *FaultJob
	reschedule *ReScheduler
	wantRes    bool
}

func buildIsFaultJobCanRestartedTestCases() []isFaultJobCanRestartedTestCase {
	return []isFaultJobCanRestartedTestCase{
		{
			name:       "01-isFaultJobCanRestarted returns false when fJob.IsFaultJob is false",
			fJob:       &FaultJob{JobUID: mockJobUID},
			reschedule: &ReScheduler{},
			wantRes:    false,
		},
		{
			name:       "02-isFaultJobCanRestarted returns true when fJob.faultReason is PodHealthy",
			fJob:       &FaultJob{JobUID: mockJobUID, IsFaultJob: true, faultReason: PodHealthy},
			reschedule: &ReScheduler{},
			wantRes:    true,
		},
		{
			name:       "03-isFaultJobCanRestarted returns false when fJob.faultReason is PodFailed",
			fJob:       &FaultJob{JobUID: mockJobUID, IsFaultJob: true, faultReason: PodFailed},
			reschedule: &ReScheduler{},
			wantRes:    false,
		},
		{
			name: "04-isFaultJobCanRestarted returns false when JobRemainRetryTimes not found key",
			fJob: &FaultJob{JobUID: mockJobUID, IsFaultJob: true, faultReason: PodFailed, FaultRetryTimes: 1},
			reschedule: &ReScheduler{
				DealReSchedulerCache: &DealReSchedulerCache{
					JobRemainRetryTimes: map[api.JobID]*RemainRetryTimes{mockJobUID: nil},
				},
			},
			wantRes: false,
		},
		{
			name: "05-isFaultJobCanRestarted returns false when remain.Times is 0",
			fJob: &FaultJob{JobUID: mockJobUID, IsFaultJob: true, faultReason: PodFailed, FaultRetryTimes: 1},
			reschedule: &ReScheduler{
				DealReSchedulerCache: &DealReSchedulerCache{
					JobRemainRetryTimes: map[api.JobID]*RemainRetryTimes{
						mockJobUID: {UUID: mockJobUID, Times: 0},
					},
				},
			},
			wantRes: false,
		},
	}
}

func TestIsFaultJobCanRestarted(t *testing.T) {
	testCases := buildIsFaultJobCanRestartedTestCases()
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := tc.fJob.isFaultJobCanRestarted(tc.reschedule)
			if res != tc.wantRes {
				t.Errorf("isFaultJobCanRestarted() res = %v, wantRes %v", res, tc.wantRes)
			}
		})
	}
}

func TestDeleteJobWithSubHealthyLabels(t *testing.T) {
	fJob := &FaultJob{JobUID: mockJobUID}
	t.Run("01-deleteJobWithSubHealthyLabels return nil when fJob.IsFaultJob is false", func(t *testing.T) {
		ssn := test.FakeNormalSSN(nil)
		env := plugin.ScheduleEnv{
			FrameAttr: plugin.VolcanoFrame{
				KubeClient: fake.NewSimpleClientset(),
			},
			ClusterCache: plugin.ClusterCache{
				SuperPodInfo: &plugin.SuperPodInfo{
					SuperPodFaultTaskNodes: map[api.JobID][]string{mockJobUID: {}},
				},
			},
		}
		schedulerJob := &plugin.SchedulerJob{
			SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{ReqNPUName: ""}},
		}
		err := fJob.deleteJobWithSubHealthyLabels(ssn, schedulerJob, env)
		if err != nil {
			t.Errorf("deleteJobWithSubHealthyLabels() err = %v, wantErr is nil", err)
		}
	})
	t.Run("02-deleteJobWithSubHealthyLabels return error when ssn is nil", func(t *testing.T) {
		fJob.SubHealthyStrategy = util.SubHealthyForceExit
		err := fJob.deleteJobWithSubHealthyLabels(nil, nil, plugin.ScheduleEnv{})
		if err == nil {
			t.Errorf("deleteJobWithSubHealthyLabels() err = %v, wantErr is not nil", err)
		}
	})
}

func TestDeleteJobWithFaultLabels(t *testing.T) {
	t.Run("01-deleteJobWithFaultLabels return error when ssn is nil", func(t *testing.T) {
		fJob := &FaultJob{JobUID: mockJobUID, SubHealthyStrategy: util.SubHealthyForceExit}
		err := fJob.deleteJobWithFaultLabels(nil, nil, nil, plugin.ScheduleEnv{})
		if err == nil {
			t.Errorf("deleteJobWithFaultLabels() err = %v, wantErr is not nil", err)
		}
	})
	t.Run("02-deleteJobWithFaultLabels return error when ssn is nil", func(t *testing.T) {
		fJob := &FaultJob{JobUID: mockJobUID, ReScheduleKey: JobForceRescheduleLabelValue}
		err := fJob.deleteJobWithFaultLabels(nil, nil, nil, plugin.ScheduleEnv{})
		if err == nil {
			t.Errorf("deleteJobWithFaultLabels() err = %v, wantErr is not nil", err)
		}
	})
}

func TestIsJobSingleRescheduling(t *testing.T) {
	t.Run("01-IsJobSingleRescheduling return true when pod-rescheduling label is on", func(t *testing.T) {
		fJob := &FaultJob{JobUID: mockJobUID, SubHealthyStrategy: util.SubHealthyForceExit}
		sJob := &plugin.SchedulerJob{}
		sJob.Label = map[string]string{util.SinglePodTag: util.EnableFunc}
		if res := fJob.IsJobSingleRescheduling(sJob); !res {
			t.Errorf("IsJobSingleRescheduling() res = %v, wantRes is true", res)
		}
	})
}

func TestIsProcessReschedulingJob(t *testing.T) {
	t.Run("01-IsProcessReschedulingJob return true when process-recover-enable label is on", func(t *testing.T) {
		fJob := &FaultJob{JobUID: mockJobUID, SubHealthyStrategy: util.SubHealthyForceExit}
		sJob := &plugin.SchedulerJob{}
		sJob.Label = map[string]string{util.ProcessRecoverEnable: util.EnableFunc}
		if res := fJob.IsProcessReschedulingJob(sJob); !res {
			t.Errorf("IsProcessReschedulingJob() res = %v, wantRes is true", res)
		}
	})
	t.Run("02-IsProcessReschedulingJob return false when rocess-recover-enable label is not on", func(t *testing.T) {
		fJob := &FaultJob{JobUID: mockJobUID, SubHealthyStrategy: util.SubHealthyForceExit}
		sJob := &plugin.SchedulerJob{}
		sJob.Label = map[string]string{util.ProcessRecoverEnable: ""}
		if res := fJob.IsProcessReschedulingJob(sJob); res {
			t.Errorf("IsProcessReschedulingJob() res = %v, wantRes is false", res)
		}
	})
}

type isNormalTaskCanBeDeleteArgs struct {
	faultJob      *FaultJob
	deletePodInfo *deletePodInfo
	schedulerJob  *plugin.SchedulerJob
	env           plugin.ScheduleEnv
}

func initIsNormalTaskCanBeDeleteArgs() isNormalTaskCanBeDeleteArgs {
	fJob := &FaultJob{
		JobUID:             mockJobUID,
		SubHealthyStrategy: util.SubHealthyForceExit,
		PendingSessionNum:  util.SpPendingTimes,
	}
	dpi := &deletePodInfo{
		isMasterFault: false,
		isSuperPod:    false,
		ids:           nil,
		reason:        "",
	}
	schedulerJob := &plugin.SchedulerJob{}
	schedulerJob.Label = map[string]string{util.SinglePodTag: util.EnableFunc}
	env := plugin.ScheduleEnv{}
	env.SuperPodInfo = plugin.NewSuperPodInfo()
	return isNormalTaskCanBeDeleteArgs{
		faultJob:      fJob,
		deletePodInfo: dpi,
		schedulerJob:  schedulerJob,
		env:           env,
	}
}
func TestIsNormalTaskCanBeDelete(t *testing.T) {
	args := initIsNormalTaskCanBeDeleteArgs()
	t.Run("01-isNormalTaskCanBeDelete return false when fTask.IsFaultTask and dpi.superPod are false",
		func(t *testing.T) {
			res := args.faultJob.isNormalTaskCanBeDelete(FaultTask{}, args.schedulerJob,
				plugin.ScheduleEnv{}, args.deletePodInfo)
			if res {
				t.Errorf("isNormalTaskCanBeDelete() res = %v, wantRes is false", res)
			}
		})
	args.deletePodInfo.isSuperPod = true
	t.Run("02-isNormalTaskCanBeDelete return false when fJob.PendingSessionNum less than 6",
		func(t *testing.T) {
			args.faultJob.PendingSessionNum = mockNumFive
			res := args.faultJob.isNormalTaskCanBeDelete(FaultTask{}, args.schedulerJob,
				plugin.ScheduleEnv{}, args.deletePodInfo)
			if res {
				t.Errorf("isNormalTaskCanBeDelete() res = %v, wantRes is false", res)
			}
		})
	args.env.SuperPodInfo.SuperPodReschdInfo["test"] = map[string][]plugin.SuperNode{
		"0": {plugin.SuperNode{SuperPodID: 1, Name: "node1"}},
	}
	t.Run("03-isNormalTaskCanBeDelete return false when isContainTask function return false",
		func(t *testing.T) {
			res := args.faultJob.isNormalTaskCanBeDelete(FaultTask{}, args.schedulerJob, args.env, args.deletePodInfo)
			if res {
				t.Errorf("isNormalTaskCanBeDelete() res = %v, wantRes is false", res)
			}
		})

	t.Run("04-isNormalTaskCanBeDelete return false when IsProcessReschedulingJob function return true "+
		"and fTask.IsFaultTask is false",
		func(t *testing.T) {
			args.schedulerJob.Label = map[string]string{util.ProcessRecoverEnable: util.EnableFunc}
			res := args.faultJob.isNormalTaskCanBeDelete(FaultTask{}, args.schedulerJob, args.env, args.deletePodInfo)
			if res {
				t.Errorf("isNormalTaskCanBeDelete() res = %v, wantRes is false", res)
			}
		})

	t.Run("05-isNormalTaskCanBeDelete return true when IsProcessReschedulingJob function return false ",
		func(t *testing.T) {
			args.schedulerJob.Label = map[string]string{}
			res := args.faultJob.isNormalTaskCanBeDelete(FaultTask{}, args.schedulerJob, args.env, args.deletePodInfo)
			if !res {
				t.Errorf("isNormalTaskCanBeDelete() res = %v, wantRes is true", res)
			}
		})
}

func TestGetTaskPodUidByTaskName(t *testing.T) {
	jobInfo := test.FakeNormalTestJob(mockJobName, util.NPUIndex2)
	t.Run("01-getTaskPodUidByTaskName return empty string when taskName is empty", func(t *testing.T) {
		if res := getTaskPodUidByTaskName("", jobInfo); res != "" {
			t.Errorf("getTaskPodUidByTaskName() res = %v, wantRes is empty string", res)
		}
	})
	t.Run("02-getTaskPodUidByTaskName return non-empty string when taskName is not empty", func(t *testing.T) {
		if res := getTaskPodUidByTaskName("pod0", jobInfo); res == "" {
			t.Errorf("getTaskPodUidByTaskName() res = %v, wantRes is non-empty string", res)
		}
	})
}

func TestGraceDeleteJob(t *testing.T) {
	fJob := &FaultJob{JobUID: mockJobUID}
	env := plugin.ScheduleEnv{}
	env.SuperPodInfo = plugin.NewSuperPodInfo()
	npuJob := &plugin.SchedulerJob{}
	t.Run("01-GraceDeleteJob return error when ssn is nil", func(t *testing.T) {
		err := fJob.GraceDeleteJob(nil, &plugin.SchedulerJob{}, env)
		if err == nil {
			t.Errorf("GraceDeleteJob() err = %v, wantErr is not nil", err)
		}
	})
	t.Run("02-GraceDeleteJob return error when npuJob is nil", func(t *testing.T) {
		err := fJob.GraceDeleteJob(&framework.Session{}, nil, env)
		if err == nil {
			t.Errorf("GraceDeleteJob() err = %v, wantErr is not nil", err)
		}
	})
	t.Run("03-GraceDeleteJob return nil when ssn and npuJob are not nil", func(t *testing.T) {
		npuJob.Annotation = map[string]string{util.SuperPodAnnoKey: ""}
		err := fJob.GraceDeleteJob(&framework.Session{}, npuJob, env)
		if err != nil {
			t.Errorf("GraceDeleteJob() err = %v, wantErr is nil", err)
		}
	})
}

func mockFaultJobWithTasks() *FaultJob {
	return &FaultJob{
		JobUID: mockJobUID,
		FaultTasks: []FaultTask{
			{
				IsFaultTask: true,
				TaskUID:     mockTaskUID,
				UseCardName: []string{mockCardName1, mockCardName2},
			},
		}}
}

func TestGraceDeletePods(t *testing.T) {
	fJob := mockFaultJobWithTasks()
	ssn := test.FakeNormalSSN(nil)
	npuJob := &plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			NPUJob: &util.NPUJob{
				Tasks: map[api.TaskID]util.NPUTask{},
			},
		},
	}
	env := plugin.ScheduleEnv{}
	env.SuperPodInfo = plugin.NewSuperPodInfo()
	t.Run("01-graceDeletePods do not change IsBeingGracefulDeleted when npuTask not in session",
		func(t *testing.T) {
			var tmpPatch *gomonkey.Patches = nil
			tmpPatch = gomonkey.ApplyPrivateMethod(reflect.TypeOf(&util.NPUTask{}), "ForceDeletePodByTaskInf",
				func(ssn *framework.Session, reason string, nodeName string) error { return nil })
			fJob.graceDeletePods(ssn, npuJob, env, &deletePodInfo{})
			tmpPatch.Reset()
			for id := range fJob.FaultTasks {
				if fJob.FaultTasks[id].IsBeingGracefulDeleted == true {
					t.Error("graceDeletePods() return true, want false")
				}
			}
		})
	t.Run("02-graceDeletePods change IsBeingGracefulDeleted when npuTask in session", func(t *testing.T) {
		npuJob.Label = map[string]string{}
		npuJob.Tasks = map[api.TaskID]util.NPUTask{mockTaskUID: {
			VTask: &util.VTask{Allocated: util.TaskAllocated{}}}}
		var tmpPatch *gomonkey.Patches = nil
		tmpPatch = gomonkey.ApplyPrivateMethod(reflect.TypeOf(&util.NPUTask{}), "ForceDeletePodByTaskInf",
			func(ssn *framework.Session, reason string, nodeName string) error { return nil })
		fJob.graceDeletePods(ssn, npuJob, env, &deletePodInfo{})
		tmpPatch.Reset()
		for id := range fJob.FaultTasks {
			if fJob.FaultTasks[id].IsBeingGracefulDeleted == false {
				t.Error("graceDeletePods() return false, want true")
			}
		}
	})
}

func TestRestartSingleFaultJob(t *testing.T) {
	fJob := &FaultJob{JobUID: mockJobUID}
	t.Run("01-restartSingleFaultJob return error when fJob.ReScheduleKey is off",
		func(t *testing.T) {
			fJob.ReScheduleKey = JobOffRescheduleLabelValue
			err := fJob.restartSingleFaultJob(nil, nil, nil, plugin.ScheduleEnv{})
			if err == nil {
				t.Errorf("restartSingleFaultJob() err = %v, wantErr is not nil", err)
			}
		})
	t.Run("02-restartSingleFaultJob return error when fJob.ReScheduleKey is fault-scheduling",
		func(t *testing.T) {
			fJob.ReScheduleKey = JobRescheduleLabelKey
			err := fJob.restartSingleFaultJob(nil, nil, nil, plugin.ScheduleEnv{})
			if err == nil {
				t.Errorf("restartSingleFaultJob() err = %v, wantErr is not nil", err)
			}
		})
}

func TestJobInfoInSession(t *testing.T) {
	fJob := &FaultJob{JobUID: mockJobUID, ElasticScheduling: JobOnElasticScheduling}
	jobs := map[api.JobID]*api.JobInfo{
		mockJobUID: {
			UID: mockJobUID,
		},
	}
	t.Run("01-jobInfoInSession return nil when fJob.ElasticScheduling is on and jobs is nil",
		func(t *testing.T) {
			if res := fJob.jobInfoInSession(nil); res != nil {
				t.Errorf("jobInfoInSession() res = %v, wantRes is nil", res)
			}
		})
	t.Run("02-jobInfoInSession return nil when fJob.ElasticScheduling is on and jobs is not nil",
		func(t *testing.T) {
			if res := fJob.jobInfoInSession(jobs); res == nil {
				t.Errorf("jobInfoInSession() res = %v, wantRes is not nil", res)
			}
		})
	fJob.ElasticScheduling = JobOffElasticScheduling
	t.Run("03-jobInfoInSession return nil when fJob.ElasticScheduling is off and jobs is nil",
		func(t *testing.T) {

			if res := fJob.jobInfoInSession(nil); res != nil {
				t.Errorf("jobInfoInSession() res = %v, wantRes is nil", res)
			}
		})
	t.Run("04-jobInfoInSession return nil when fJob.ElasticScheduling is off and jobs is not nil",
		func(t *testing.T) {
			if res := fJob.jobInfoInSession(jobs); res == nil {
				t.Errorf("jobInfoInSession() res = %v, wantRes is not nil", res)
			}
		})
}

func TestDeletingTasksConcurrently(t *testing.T) {
	waitDeleteTaskCountList := []int{201, 256, 1000, 1280, 1999, 4000}
	for _, waitDeleteTaskCount := range waitDeleteTaskCountList {
		t.Run("TestDeletingTasksConcurrently taskCount="+strconv.Itoa(waitDeleteTaskCount),
			func(t *testing.T) {
				faultJob := &FaultJob{}
				kubeClient := fake.NewSimpleClientset()

				actualDeleteTaskNameMap := map[string]string{}
				listMutex := sync.Mutex{}

				mockFunc := gomonkey.ApplyPrivateMethod(faultJob, "forceDeleteTasksConcurrently",
					func(_ *FaultJob, waitDeleteTask []FaultTask, _ kubernetes.Interface,
						deleteJobSync *sync.WaitGroup) {
						listMutex.Lock()
						defer listMutex.Unlock()

						for _, faultTask := range waitDeleteTask {
							actualDeleteTaskNameMap[faultTask.TaskName] = faultTask.TaskName
						}
						deleteJobSync.Done()
					})
				defer mockFunc.Reset()
				var waitDeleteTaskList []FaultTask
				for i := 0; i < waitDeleteTaskCount; i++ {
					waitDeleteTaskList = append(waitDeleteTaskList, FaultTask{TaskName: strconv.Itoa(i)})
				}
				faultJob.deletingTasksConcurrently(waitDeleteTaskList, kubeClient)

				if len(actualDeleteTaskNameMap) != len(waitDeleteTaskList) {
					t.Errorf("actualDeleteTaskNameMap size(%v) != waitDeleteTaskList size(%v)",
						len(actualDeleteTaskNameMap), len(waitDeleteTaskList))
				}
				for _, taskName := range actualDeleteTaskNameMap {
					found := false
					for _, faultTask := range waitDeleteTaskList {
						if taskName == faultTask.TaskName {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("actualDeleteTaskNameMap elements != waitDeleteTaskList elements")
					}
				}
			})
	}
}

func TestIsFailedTask(t *testing.T) {
	const exitCode127 = 127
	terminatedErrorState := v1.ContainerState{
		Terminated: &v1.ContainerStateTerminated{ExitCode: exitCode127},
	}
	terminatedNormalState := v1.ContainerState{
		Terminated: &v1.ContainerStateTerminated{ExitCode: 0},
	}
	normalStatus := v1.ContainerStatus{
		State:                terminatedNormalState,
		LastTerminationState: v1.ContainerState{},
		RestartCount:         0,
	}
	backoffStatus := v1.ContainerStatus{
		State:                v1.ContainerState{},
		LastTerminationState: terminatedErrorState,
		RestartCount:         0,
	}
	containerSnapshotStatus := v1.ContainerStatus{
		State:                terminatedErrorState,
		LastTerminationState: v1.ContainerState{},
		RestartCount:         1,
	}
	task := test.FakeNormalTestTask("pod1", "node1", "pg1")
	t.Run("01-isFailedTask return false when task status normal", func(t *testing.T) {
		task.Pod.Status = v1.PodStatus{ContainerStatuses: []v1.ContainerStatus{normalStatus}}
		if isFailedTask(task) {
			t.Errorf("isFailedTask() error, want false, return true")
		}
	})
	t.Run("02-isFailedTask return true when task container terminated with none-zero", func(t *testing.T) {
		task.Pod.Status = v1.PodStatus{ContainerStatuses: []v1.ContainerStatus{backoffStatus}}
		if !isFailedTask(task) {
			t.Errorf("isFailedTask() error, want true, return false")
		}
	})
	t.Run("03-isFailedTask return true when task phase failed", func(t *testing.T) {
		task.Pod.Status = v1.PodStatus{Phase: v1.PodFailed}
		if !isFailedTask(task) {
			t.Errorf("isFailedTask() error, want true, return false")
		}
	})
	t.Run("04-isFailedTask return false when task or pod are nil", func(t *testing.T) {
		if isFailedTask(nil) || isFailedTask(&api.TaskInfo{}) {
			t.Errorf("isFailedTask() error, want false, return true")
		}
	})
	t.Run("05-isFailedTask return true when task container restart once from snapshot", func(t *testing.T) {
		task.Pod.Status = v1.PodStatus{ContainerStatuses: []v1.ContainerStatus{containerSnapshotStatus}}
		if !isFailedTask(task) {
			t.Errorf("isFailedTask() error, want true, return false")
		}
	})
}

func TestUpdateFaultJobWhenNewPodError(t *testing.T) {
	t.Run("01-updateFaultJobWhenNewPodError return when labels not meet", func(t *testing.T) {
		fJob := &FaultJob{
			Labels:     map[string]string{},
			FaultTasks: []FaultTask{{IsSoftwareFault: true}},
		}
		jobInfo := &api.JobInfo{}
		fJob.updateFaultJobWhenNewPodError(jobInfo)
		if fJob.FaultTasks[0].IsFaultTask {
			t.Errorf("updateFaultJobWhenNewPodError() should return early, IsFaultTask should be false")
		}
	})

	t.Run("02-updateFaultJobWhenNewPodError skip when IsFaultTask already true", func(t *testing.T) {
		fJob := &FaultJob{
			Labels: map[string]string{util.ProcessRecoverEnable: util.EnableFunc},
			FaultTasks: []FaultTask{
				{IsFaultTask: true, IsSoftwareFault: true},
			},
		}
		jobInfo := &api.JobInfo{}
		fJob.updateFaultJobWhenNewPodError(jobInfo)
		if !fJob.FaultTasks[0].IsFaultTask {
			t.Errorf("updateFaultJobWhenNewPodError() IsFaultTask should remain true")
		}
	})
}

type setFaultRetryTimeOfJobCase struct {
	name           string
	fJob           *FaultJob
	wantRetryTimes int
}

func buildSetFaultRetryTimeOfJobCases() []setFaultRetryTimeOfJobCase {
	return []setFaultRetryTimeOfJobCase{
		{
			name:           "01-setFaultRetryTimeOfJob with no fault-retry-times label",
			fJob:           &FaultJob{JobUID: "test-job-1", Labels: map[string]string{}},
			wantRetryTimes: 0,
		},
		{
			name: "02-setFaultRetryTimeOfJob with invalid fault-retry-times label",
			fJob: &FaultJob{JobUID: "test-job-2", Labels: map[string]string{
				FaultRetryTimesKey: "invalid-value",
			}},
			wantRetryTimes: 0,
		},
		{
			name: "03-setFaultRetryTimeOfJob with valid fault-retry-times label",
			fJob: &FaultJob{JobUID: "test-job-3", Labels: map[string]string{
				FaultRetryTimesKey: "3",
			}},
			wantRetryTimes: 3,
		},
		{
			name: "04-setFaultRetryTimeOfJob with zero fault-retry-times label",
			fJob: &FaultJob{JobUID: "test-job-4", Labels: map[string]string{
				FaultRetryTimesKey: "0",
			}},
			wantRetryTimes: 0,
		},
	}
}

// TestSetFaultRetryTimeOfJob tests the setFaultRetryTimeOfJob function
func TestSetFaultRetryTimeOfJob(t *testing.T) {
	for _, tt := range buildSetFaultRetryTimeOfJobCases() {
		t.Run(tt.name, func(t *testing.T) {
			tt.fJob.setFaultRetryTimeOfJob()
			if tt.fJob.FaultRetryTimes != tt.wantRetryTimes {
				t.Errorf("setFaultRetryTimeOfJob() FaultRetryTimes = %v, want %v",
					tt.fJob.FaultRetryTimes, tt.wantRetryTimes)
			}
		})
	}
}

// testIsMasterRankTestCase defines the test case structure for isMasterRank
type testIsMasterRankTestCase struct {
	name      string
	isNpuJob  bool
	faultTask FaultTask
	want      bool
}

// buildIsMasterRankTests builds basic test cases for isMasterRank
func buildIsMasterRankTests() []testIsMasterRankTestCase {
	return []testIsMasterRankTestCase{
		{
			name:     "Non-NPU job with Rank0 fault task",
			isNpuJob: false,
			faultTask: FaultTask{
				IsFaultTask:   true,
				NodeRankIndex: util.Rank0,
				Labels:        map[string]string{},
			},
			want: false,
		},
		{
			name:     "NPU job with Rank0 fault task, no replica-type label",
			isNpuJob: true,
			faultTask: FaultTask{
				IsFaultTask:   true,
				NodeRankIndex: util.Rank0,
				Labels:        map[string]string{},
			},
			want: true,
		},
		{
			name:     "NPU job with Rank0 fault task, replica-type not worker",
			isNpuJob: true,
			faultTask: FaultTask{
				IsFaultTask:   true,
				NodeRankIndex: util.Rank0,
				Labels: map[string]string{
					util.ReplicaTypeKey: "master"},
			},
			want: true,
		},
		{
			name:     "NPU job with Rank0 fault task, replica-type is worker",
			isNpuJob: true,
			faultTask: FaultTask{
				IsFaultTask:   true,
				NodeRankIndex: util.Rank0,
				Labels: map[string]string{
					util.ReplicaTypeKey: util.ReplicaTypeValueWorker},
			},
			want: false,
		},
	}
}

// TestIsMaterRank tests the isMasterRank function
func TestIsMaterRank(t *testing.T) {
	tests := buildIsMasterRankTests()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIsMasterRank := isMasterRank(tt.faultTask, tt.isNpuJob)
			if gotIsMasterRank != tt.want {
				t.Errorf("isMasterRank() gotIsMasterRank = %v, want %v", gotIsMasterRank, tt.want)
			}
		})
	}
}

// testIsMasterFault defines the test case structure for isMasterFault
type testIsMasterFault struct {
	name string
	fJob FaultJob
	dpi  *deletePodInfo
	want bool
}

// buildIsMasterFaultWithMultiLevelJob builds basic test cases for isMasterFaultWithMultiLevelJob
func buildIsMasterFaultWithMultiLevelJob() []testIsMasterFault {
	return []testIsMasterFault{
		{
			name: "master rank in needRescheduleNodes map return true",
			dpi:  &deletePodInfo{needRescheduleNodes: map[string]struct{}{fakeNodeName: {}}},
			fJob: FaultJob{FaultTasks: []FaultTask{{NodeName: fakeNodeName, NodeRankIndex: util.Rank0, IsNpuTask: true}}},
			want: true,
		},
		{
			name: "master rank not in needRescheduleNodes map return false",
			dpi:  &deletePodInfo{needRescheduleNodes: map[string]struct{}{}},
			fJob: FaultJob{FaultTasks: []FaultTask{{NodeName: fakeNodeName, NodeRankIndex: util.Rank0, IsNpuTask: true}}},
			want: false,
		},
		{
			name: "fault node is not master rank return false",
			dpi:  &deletePodInfo{needRescheduleNodes: map[string]struct{}{fakeNodeName: {}}},
			fJob: FaultJob{FaultTasks: []FaultTask{{NodeName: fakeNodeName, IsNpuTask: true}}},
			want: false,
		},
	}
}

// TestIsMasterFaultWithMultiLevelJob tests  the isMasterFaultWithMultiLevelJob function
func TestIsMasterFaultWithMultiLevelJob(t *testing.T) {
	tests := buildIsMasterFaultWithMultiLevelJob()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIsMasterFault := tt.fJob.isMasterFaultWithMultiLevelJob(tt.dpi, true)
			if gotIsMasterFault != tt.want {
				t.Errorf("isMasterFaultWithMultiLevelJob() gotIsMasterFault = %v, want %v", gotIsMasterFault, tt.want)
			}
		})
	}
}

// buildIsMasterFaultWithSuperPodJob builds basic test cases for isMasterFaultWithSuperPodJob
func buildIsMasterFaultWithSuperPodJob() []testIsMasterFault {
	const testMockSpId = "0"
	fakeSuperPod := map[string][]plugin.SuperNode{testMockSpId: {{Name: fakeNodeName}}}
	return []testIsMasterFault{
		{
			name: "master rank in logic super pod after 6 sessions return true",
			dpi:  &deletePodInfo{isSuperPod: true, ids: []string{testMockSpId}},
			fJob: FaultJob{
				PendingSessionNum: util.SpPendingTimes,
				FaultTasks:        []FaultTask{{NodeName: fakeNodeName, NodeRankIndex: util.Rank0}},
				SuperPods:         fakeSuperPod,
			},
			want: true,
		},
		{
			name: "master rank in logic super pod before 6 sessions return false",
			dpi:  &deletePodInfo{isSuperPod: true},
			fJob: FaultJob{
				PendingSessionNum: 0,
				FaultTasks:        []FaultTask{{NodeName: fakeNodeName, NodeRankIndex: util.Rank0}},
				SuperPods:         fakeSuperPod,
			},
			want: false,
		},
		{
			name: "non-master rank after 6 sessions return false",
			dpi:  &deletePodInfo{isSuperPod: true},
			fJob: FaultJob{
				PendingSessionNum: util.SpPendingTimes,
				FaultTasks:        []FaultTask{{NodeName: fakeNodeName}},
				SuperPods:         fakeSuperPod,
			},
			want: false,
		},
	}
}

// TestIsMasterFaultWithSuperPodJob tests  the isMasterFaultWithSuperPodJob function
func TestIsMasterFaultWithSuperPodJob(t *testing.T) {
	tests := buildIsMasterFaultWithSuperPodJob()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIsMasterFault := tt.fJob.isMasterFaultWithSuperPodJob(tt.dpi, true)
			if gotIsMasterFault != tt.want {
				t.Errorf("isMasterFaultWithSuperPodJob() gotIsMasterFault = %v, want %v", gotIsMasterFault, tt.want)
			}
		})
	}

}

type deletePodInfoCase struct {
	name         string
	fJob         *FaultJob
	schedulerJob *plugin.SchedulerJob
	env          plugin.ScheduleEnv
	wantErr      bool
	wantSuperPod bool
	wantIdsLen   int
}

func buildDeletePodInfoCases() []deletePodInfoCase {
	return []deletePodInfoCase{
		{
			name: "01-normal job",
			fJob: &FaultJob{JobUID: mockJobUID},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{}},
					NPUJob: &util.NPUJob{},
				},
			},
			wantErr:      false,
			wantSuperPod: false,
		},
		{
			name: "02-super pod job",
			fJob: &FaultJob{
				JobUID:     mockJobUID,
				FaultTasks: []FaultTask{{IsFaultTask: true, NodeName: "node0"}},
				SuperPods:  map[string][]plugin.SuperNode{"0": {{Name: "node0"}}},
			},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{util.SuperPodAnnoKey: "16"}},
					NPUJob: &util.NPUJob{},
				},
			},
			wantErr:      false,
			wantSuperPod: true,
			wantIdsLen:   1,
		},
		{
			name: "03-multi level job empty super pods",
			fJob: &FaultJob{JobUID: mockJobUID, SuperPods: map[string][]plugin.SuperNode{}},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{util.SchedulePolicyAnnoKey: util.MultiLevel}},
					NPUJob: &util.NPUJob{},
				},
			},
			wantErr: true,
		},
	}
}

func TestGetDeletePodInfo(t *testing.T) {
	for _, tt := range buildDeletePodInfoCases() {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fJob.getDeletePodInfo(tt.schedulerJob, tt.env)
			if (err != nil) != tt.wantErr {
				t.Errorf("getDeletePodInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != nil && got.isSuperPod != tt.wantSuperPod {
				t.Errorf("getDeletePodInfo() isSuperPod = %v, want %v", got.isSuperPod, tt.wantSuperPod)
			}
		})
	}
}

func TestGetNormalJobDeletePodInfo(t *testing.T) {
	fJob := &FaultJob{
		JobUID:     mockJobUID,
		FaultTasks: []FaultTask{{IsFaultTask: true, NodeName: "node0"}},
		SuperPods:  map[string][]plugin.SuperNode{"0": {{Name: "node0"}}},
	}
	schedulerJob := &plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{Annotation: map[string]string{util.SuperPodAnnoKey: "16"}},
			NPUJob: &util.NPUJob{},
		},
	}
	got, err := fJob.getNormalJobDeletePodInfo(schedulerJob)
	if err != nil {
		t.Errorf("getNormalJobDeletePodInfo() error = %v", err)
	}
	if !got.isSuperPod || len(got.ids) != 1 {
		t.Errorf("getNormalJobDeletePodInfo() isSuperPod = %v, ids len = %v", got.isSuperPod, len(got.ids))
	}
}

type resourceLevelsCase struct {
	name    string
	fJob    *FaultJob
	env     plugin.ScheduleEnv
	wantErr bool
	wantLen int
}

func buildResourceLevelsCases() []resourceLevelsCase {
	return []resourceLevelsCase{
		{name: "01-empty super pods", fJob: &FaultJob{SuperPods: map[string][]plugin.SuperNode{}}, wantErr: true},
		{
			name: "02-no match levels",
			fJob: &FaultJob{SuperPods: map[string][]plugin.SuperNode{"0": {{TopoTreeName: "tree1"}}}},
			env: plugin.ScheduleEnv{FrameAttr: plugin.VolcanoFrame{
				ConfigParameters: plugin.ConfigParameters{DynamicParameters: plugin.DynamicParameters{
					ResourceLevelsInfo: map[string][]util.ResourceTreeLevel{},
				}}}},
			wantErr: true,
		},
		{
			name: "03-found levels",
			fJob: &FaultJob{SuperPods: map[string][]plugin.SuperNode{"0": {{TopoTreeName: "tree1"}}}},
			env: plugin.ScheduleEnv{FrameAttr: plugin.VolcanoFrame{
				ConfigParameters: plugin.ConfigParameters{DynamicParameters: plugin.DynamicParameters{
					ResourceLevelsInfo: map[string][]util.ResourceTreeLevel{"tree1": {{Label: "l0"}, {Label: "l1"}}},
				}}}},
			wantErr: false, wantLen: 2,
		},
	}
}

func TestGetResourceLevels(t *testing.T) {
	for _, tt := range buildResourceLevelsCases() {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fJob.getResourceLevels(tt.fJob.SuperPods, tt.env)
			if (err != nil) != tt.wantErr {
				t.Errorf("getResourceLevels() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && len(got) != tt.wantLen {
				t.Errorf("getResourceLevels() len = %v, want %v", len(got), tt.wantLen)
			}
		})
	}
}

type isMasterFaultCase struct {
	name     string
	fJob     *FaultJob
	dpi      *deletePodInfo
	isNpuJob bool
	want     bool
}

func buildIsMasterFaultCases() []isMasterFaultCase {
	return []isMasterFaultCase{
		{name: "01-nil dpi", fJob: &FaultJob{}, dpi: nil, isNpuJob: true, want: false},
		{
			name: "02-master rank fault",
			fJob: &FaultJob{FaultTasks: []FaultTask{{IsFaultTask: true, NodeRankIndex: util.Rank0, Labels: map[string]string{}}}},
			dpi:  &deletePodInfo{}, isNpuJob: true, want: true,
		},
		{
			name: "03-non-master fault",
			fJob: &FaultJob{FaultTasks: []FaultTask{{IsFaultTask: true, NodeRankIndex: "1", Labels: map[string]string{}}}},
			dpi:  &deletePodInfo{}, isNpuJob: true, want: false,
		},
		{
			name: "04-master in needRescheduleNodes",
			fJob: &FaultJob{FaultTasks: []FaultTask{{IsFaultTask: true, NodeName: fakeNodeName, NodeRankIndex: util.Rank0, IsNpuTask: true, Labels: map[string]string{}}}},
			dpi:  &deletePodInfo{needRescheduleNodes: map[string]struct{}{fakeNodeName: {}}}, isNpuJob: true, want: true,
		},
		{
			name: "05-super pod master fault",
			fJob: &FaultJob{PendingSessionNum: util.SpPendingTimes, FaultTasks: []FaultTask{{NodeName: fakeNodeName, NodeRankIndex: util.Rank0, Labels: map[string]string{}}},
				SuperPods: map[string][]plugin.SuperNode{"0": {{Name: fakeNodeName}}}},
			dpi: &deletePodInfo{isSuperPod: true, ids: []string{"0"}}, isNpuJob: true, want: true,
		},
	}
}

func TestIsMasterFault(t *testing.T) {
	for _, tt := range buildIsMasterFaultCases() {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fJob.isMasterFault(tt.dpi, tt.isNpuJob); got != tt.want {
				t.Errorf("isMasterFault() = %v, want %v", got, tt.want)
			}
		})
	}
}

type multiLevelCase struct {
	name         string
	fJob         *FaultJob
	schedulerJob *plugin.SchedulerJob
	env          plugin.ScheduleEnv
	wantErr      bool
	wantLen      int
}

func buildMultiLevelEnv() plugin.ScheduleEnv {
	return plugin.ScheduleEnv{
		ClusterCache: plugin.ClusterCache{
			Nodes: map[string]plugin.NPUNode{
				"node0": {CommonNode: plugin.CommonNode{
					Name:  "node0",
					Label: map[string]string{util.TopoTreeLabel: "tree1", "level1": "rack0"},
				}},
			},
		},
		FrameAttr: plugin.VolcanoFrame{
			ConfigParameters: plugin.ConfigParameters{
				DynamicParameters: plugin.DynamicParameters{
					ResourceLevelsInfo: map[string][]util.ResourceTreeLevel{
						"tree1": {
							{Label: util.TopoTreeLabel, Type: util.LevelTypeTree},
							{Label: "level1", Type: util.LevelTypeMiddle},
							{Label: "node", Type: util.LevelTypeNode},
						},
					},
				},
			},
		},
	}
}

func buildMultiLevelCases() []multiLevelCase {
	return []multiLevelCase{
		{
			name: "01-empty super pods",
			fJob: &FaultJob{SuperPods: map[string][]plugin.SuperNode{}},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{}},
					NPUJob: &util.NPUJob{NPUTaskNum: 8},
				},
			},
			wantErr: true,
		},
		{
			name: "02-success",
			fJob: &FaultJob{
				PendingSessionNum: 0,
				FaultTasks:        []FaultTask{{IsFaultTask: true, NodeName: "node0"}},
				SuperPods:         map[string][]plugin.SuperNode{"0": {{Name: "node0", TopoTreeName: "tree1"}}},
			},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{}},
					NPUJob: &util.NPUJob{NPUTaskNum: 2, AffinityBlocks: map[string]int{"level1": 2}},
				},
			},
			env:     buildMultiLevelEnv(),
			wantErr: false,
		},
	}
}

func TestGetMultiLevelJobDeletePodInfo(t *testing.T) {
	for _, tt := range buildMultiLevelCases() {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fJob.getMultiLevelJobDeletePodInfo(tt.schedulerJob, tt.env)
			if (err != nil) != tt.wantErr {
				t.Errorf("getMultiLevelJobDeletePodInfo() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got == nil {
				t.Error("getMultiLevelJobDeletePodInfo() got nil")
			}
		})
	}
}

func buildNeedRescheduleBasicCases() []multiLevelCase {
	return []multiLevelCase{
		{
			name: "01-empty super pods",
			fJob: &FaultJob{SuperPods: map[string][]plugin.SuperNode{}},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{}},
					NPUJob: &util.NPUJob{NPUTaskNum: 8},
				},
			},
			wantErr: true,
		},
		{
			name: "02-success",
			fJob: &FaultJob{
				PendingSessionNum: 0,
				FaultTasks:        []FaultTask{{IsFaultTask: true, NodeName: "node0"}},
				SuperPods:         map[string][]plugin.SuperNode{"0": {{Name: "node0", TopoTreeName: "tree1"}}},
			},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{}},
					NPUJob: &util.NPUJob{NPUTaskNum: 2, AffinityBlocks: map[string]int{"level1": 2}},
				},
			},
			env:     buildMultiLevelEnv(),
			wantErr: false,
			wantLen: 1,
		},
	}
}

func buildNeedRescheduleAdvCases() []multiLevelCase {
	return []multiLevelCase{
		{
			name: "04-hot-switch backup pod excluded from tree level check",
			fJob: &FaultJob{
				PendingSessionNum: 0,
				FaultTasks:        []FaultTask{{IsFaultTask: true, NodeName: "node0"}},
				SuperPods:         map[string][]plugin.SuperNode{"0": {{Name: "node0", TopoTreeName: "tree1"}}},
			},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{}},
					NPUJob: &util.NPUJob{
						NPUTaskNum:     3,
						AffinityBlocks: map[string]int{"level1": 2},
						Tasks: map[api.TaskID]util.NPUTask{
							"t0":       {Annotation: map[string]string{}},
							"t1":       {Annotation: map[string]string{}},
							"t_backup": {Annotation: map[string]string{util.PodTypeKey: util.PodTypeBackup}},
						},
					},
				},
			},
			env:     buildMultiLevelEnv(),
			wantErr: false,
			wantLen: 1,
		},
		{
			name: "03-resource levels failed",
			fJob: &FaultJob{
				FaultTasks: []FaultTask{{IsFaultTask: true, NodeName: "node0"}},
				SuperPods:  map[string][]plugin.SuperNode{"0": {{Name: "node0", TopoTreeName: "tree1"}}},
			},
			schedulerJob: &plugin.SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: map[string]string{}},
					NPUJob: &util.NPUJob{NPUTaskNum: 2, AffinityBlocks: map[string]int{"level1": 2}},
				},
			},
			env:     plugin.ScheduleEnv{FrameAttr: plugin.VolcanoFrame{ConfigParameters: plugin.ConfigParameters{DynamicParameters: plugin.DynamicParameters{ResourceLevelsInfo: map[string][]util.ResourceTreeLevel{}}}}},
			wantErr: true,
		},
	}
}

func TestGetNeedReschedulePods(t *testing.T) {
	cases := append(buildNeedRescheduleBasicCases(), buildNeedRescheduleAdvCases()...)
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fJob.getNeedReschedulePods(tt.schedulerJob, tt.env)
			if (err != nil) != tt.wantErr {
				t.Errorf("getNeedReschedulePods() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && len(got) != tt.wantLen {
				t.Errorf("getNeedReschedulePods() len = %v, want %v", len(got), tt.wantLen)
			}
		})
	}
}

func TestReBuildMultiLevelSchedulingCache_HotSwitchOriginPodIncluded(t *testing.T) {
	sJob := plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{Annotation: map[string]string{util.AffinityConfig: "level1=2", util.SchedulePolicyAnnoKey: util.MultiLevel}},
			NPUJob: &util.NPUJob{
				NPUTaskNum: 4,
				Tasks: map[api.TaskID]util.NPUTask{
					"t0": {Name: "pod0", NodeName: "node0", Annotation: map[string]string{plugin.PodRankIndexKey: "0"}},
					"t1": {Name: "pod1", NodeName: "node1", Annotation: map[string]string{plugin.PodRankIndexKey: "1"}},
					"t2": {Name: "backup-pod", NodeName: "", Annotation: map[string]string{
						plugin.PodRankIndexKey: "2", consts.BackupSourcePodNameKey: "pod2"}},
					"t3": {Name: "pod2", NodeName: "node2", Annotation: map[string]string{plugin.PodRankIndexKey: "2"}},
					"t4": {Name: "pod3", NodeName: "node3", Annotation: map[string]string{plugin.PodRankIndexKey: "3"}},
				},
			},
		},
	}
	env := plugin.ScheduleEnv{
		ClusterCache: plugin.ClusterCache{
			Nodes: map[string]plugin.NPUNode{
				"node0": {CommonNode: plugin.CommonNode{Name: "node0", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
				"node1": {CommonNode: plugin.CommonNode{Name: "node1", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
				"node2": {CommonNode: plugin.CommonNode{Name: "node2", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
				"node3": {CommonNode: plugin.CommonNode{Name: "node3", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
			},
		},
	}
	superPods := reBuildMultiLevelSchedulingCache(sJob, env)
	if len(superPods) == 0 {
		t.Error("reBuildMultiLevelSchedulingCache() should return non-empty superPods")
	}
	if _, ok := superPods["0"]; !ok {
		t.Error("reBuildMultiLevelSchedulingCache() should have L1 group 0")
	}
	if _, ok := superPods["1"]; !ok {
		t.Error("reBuildMultiLevelSchedulingCache() should have L1 group 1")
	}
}

func TestReNormalJobSchedulingCacheRackID(t *testing.T) {
	sJob := plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			NPUJob: &util.NPUJob{
				Tasks: map[api.TaskID]util.NPUTask{
					"t0": {Name: "pod0", NodeName: "node0", Annotation: map[string]string{
						util.SuperPodRankKey: "0", util.SuperPodIdKey: "1"}},
					"t1": {Name: "pod1", NodeName: "node1", Annotation: map[string]string{
						util.SuperPodRankKey: "0", util.SuperPodIdKey: "1"}},
				},
			},
		},
	}
	env := plugin.ScheduleEnv{
		ClusterCache: plugin.ClusterCache{
			Nodes: map[string]plugin.NPUNode{
				"node0": {CommonNode: plugin.CommonNode{Name: "node0", RackID: 1}},
				"node1": {CommonNode: plugin.CommonNode{Name: "node1", RackID: 1}},
			},
		},
	}

	superPods := reNormalJobSchedulingCache(sJob, env)
	nodes, ok := superPods["0"]
	if !ok || len(nodes) != 2 {
		t.Fatalf("reNormalJobSchedulingCache() should return 2 nodes in group 0, got %v", superPods)
	}
	for _, node := range nodes {
		if node.RackID != 1 {
			t.Errorf("reNormalJobSchedulingCache() node %s RackID = %d, want 1", node.Name, node.RackID)
		}
	}
}

func TestIsDealFaultByExternal(t *testing.T) {
	t.Run("01-return true when ProcessRecoverExternalModeKey exists", func(t *testing.T) {
		fJob := &FaultJob{
			Annotations: map[string]string{util.ProcessRecoverExternalModeKey: "true"},
		}
		if !fJob.isDealFaultByExternal() {
			t.Errorf("isDealFaultByExternal() should return true when ProcessRecoverExternalModeKey exists")
		}
	})

	t.Run("02-return false when ProcessRecoverExternalModeKey does not exist", func(t *testing.T) {
		fJob := &FaultJob{
			Annotations: map[string]string{"other-key": "value"},
		}
		if fJob.isDealFaultByExternal() {
			t.Errorf("isDealFaultByExternal() should return false when ProcessRecoverExternalModeKey does not exist")
		}
	})

	t.Run("03-return false when Annotations is nil", func(t *testing.T) {
		fJob := &FaultJob{}
		if fJob.isDealFaultByExternal() {
			t.Errorf("isDealFaultByExternal() should return false when Annotations is nil")
		}
	})
}

func TestReBuildMultiLevelSchedulingCache_BackupPodPendingSkipped(t *testing.T) {
	sJob := plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{Annotation: map[string]string{util.AffinityConfig: "level1=2", util.SchedulePolicyAnnoKey: util.MultiLevel}},
			NPUJob: &util.NPUJob{
				NPUTaskNum: 2,
				Tasks: map[api.TaskID]util.NPUTask{
					"t0": {Name: "pod0", NodeName: "node0", Annotation: map[string]string{plugin.PodRankIndexKey: "0"}},
					"t1": {Name: "backup-pod", NodeName: "", Annotation: map[string]string{
						plugin.PodRankIndexKey: "1", consts.BackupSourcePodNameKey: "pod1"}},
				},
			},
		},
	}
	env := plugin.ScheduleEnv{
		ClusterCache: plugin.ClusterCache{
			Nodes: map[string]plugin.NPUNode{
				"node0": {CommonNode: plugin.CommonNode{Name: "node0", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
			},
		},
	}
	superPods := reBuildMultiLevelSchedulingCache(sJob, env)
	if len(superPods) == 0 {
		t.Error("reBuildMultiLevelSchedulingCache() should return non-empty superPods")
	}
	if _, ok := superPods["0"]; !ok {
		t.Error("reBuildMultiLevelSchedulingCache() should have L1 group 0 from pod0")
	}
}

func TestReBuildMultiLevelSchedulingCache_BackupPodScheduledIncluded(t *testing.T) {
	sJob := plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{Annotation: map[string]string{util.AffinityConfig: "level1=2", util.SchedulePolicyAnnoKey: util.MultiLevel}},
			NPUJob: &util.NPUJob{
				NPUTaskNum: 2,
				Tasks: map[api.TaskID]util.NPUTask{
					"t0": {Name: "pod0", NodeName: "node0", Annotation: map[string]string{plugin.PodRankIndexKey: "0"}},
					"t1": {Name: "backup-pod", NodeName: "node2", Annotation: map[string]string{
						plugin.PodRankIndexKey: "1", consts.BackupSourcePodNameKey: "pod1"}},
				},
			},
		},
	}
	env := plugin.ScheduleEnv{
		ClusterCache: plugin.ClusterCache{
			Nodes: map[string]plugin.NPUNode{
				"node0": {CommonNode: plugin.CommonNode{Name: "node0", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
				"node2": {CommonNode: plugin.CommonNode{Name: "node2", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
			},
		},
	}
	superPods := reBuildMultiLevelSchedulingCache(sJob, env)
	if len(superPods) == 0 {
		t.Error("reBuildMultiLevelSchedulingCache() should return non-empty superPods")
	}
	if superPods["0"][1].Name != "node2" {
		t.Errorf("reBuildMultiLevelSchedulingCache() should include backup pod's node, got %s",
			superPods["0"][1].Name)
	}
}

func TestReBuildMultiLevelSchedulingCache_NilAnnotationSkipped(t *testing.T) {
	sJob := plugin.SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{Annotation: map[string]string{util.AffinityConfig: "level1=2", util.SchedulePolicyAnnoKey: util.MultiLevel}},
			NPUJob: &util.NPUJob{
				NPUTaskNum: 2,
				Tasks: map[api.TaskID]util.NPUTask{
					"t0": {Name: "pod0", NodeName: "node0", Annotation: nil},
					"t1": {Name: "pod1", NodeName: "node1", Annotation: map[string]string{plugin.PodRankIndexKey: "1"}},
				},
			},
		},
	}
	env := plugin.ScheduleEnv{
		ClusterCache: plugin.ClusterCache{
			Nodes: map[string]plugin.NPUNode{
				"node0": {CommonNode: plugin.CommonNode{Name: "node0", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
				"node1": {CommonNode: plugin.CommonNode{Name: "node1", Label: map[string]string{util.TopoTreeLabel: "topoA"}}},
			},
		},
	}
	superPods := reBuildMultiLevelSchedulingCache(sJob, env)
	if len(superPods) == 0 {
		t.Error("reBuildMultiLevelSchedulingCache() should return non-empty superPods from pod1")
	}
}
