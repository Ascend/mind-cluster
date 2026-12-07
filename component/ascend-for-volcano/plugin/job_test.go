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
Package plugin is using for HuaWei Ascend pin affinity schedule frame.
*/
package plugin

import (
	"reflect"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"volcano.sh/apis/pkg/apis/scheduling"
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/test"
)

func TestGetJobLabelFromVcJob(t *testing.T) {
	tJob := test.FakeNormalTestJob("test1", 1)
	test.AddTestJobLabel(tJob, "haha", "who")
	type args struct {
		job *api.JobInfo
	}
	tests := []struct {
		name string
		args args
		want map[string]string
	}{
		{
			name: "01-getJobLabelFromVcJob get ok test",
			args: args{job: tJob},
			want: map[string]string{"fault-scheduling": "force", "haha": "who"},
		},
		{
			name: "02-getJobLabelFromVcJob return nil when job is nil",
			args: args{job: nil}, want: nil,
		},
		{
			name: "03-getJobLabelFromVcJob return nil when job tasks is empty",
			args: args{job: &api.JobInfo{}}, want: map[string]string{},
		},
		{
			name: "04-getJobLabelFromVcJob return selector when job tasks not empty",
			args: args{job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
				"task1": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{
					"a": "1"}}}}},
			}}, want: map[string]string{"a": "1"},
		},
		{
			name: "05-getJobLabelFromVcJob return selector when job tasks not empty",
			args: args{job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
				"task1": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{
					"a": "1", "b": "1"}}}},
				"task2": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{
					"a": "1"}}}}},
				PodGroup: &api.PodGroup{PodGroup: scheduling.PodGroup{
					ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"c": "0"}}}},
			}}, want: map[string]string{"a": "1", "b": "1", "c": "0"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getJobLabelFromVcJob(tt.args.job); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getJobLabelFromVcJob() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetJobAnnotationFromJobInfo(t *testing.T) {
	tJob := test.FakeNormalTestJob("test1", 1)
	test.AddTestJobAnnotations(tJob, "test-key", "test-value")
	type args struct {
		job *api.JobInfo
	}
	tests := []struct {
		name string
		args args
		want map[string]string
	}{
		{
			name: "01-getJobAnnotationFromJobInfo get ok test",
			args: args{job: tJob},
			want: map[string]string{"test-key": "test-value"},
		},
		{
			name: "02-getJobAnnotationFromJobInfo return nil when job is nil",
			args: args{job: nil}, want: map[string]string{},
		},
		{
			name: "03-getJobAnnotationFromJobInfo return nil when job tasks is empty",
			args: args{job: &api.JobInfo{}},
			want: map[string]string{},
		},
		{
			name: "04-getJobAnnotationFromJobInfo return nil when job tasks annotation mismatch key words",
			args: args{job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
				"task1": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{"a": "1"}}}}},
			}},
			want: map[string]string{},
		},
		{
			name: "05-getJobLabelFromVcJob return same when job tasks annotation match key words",
			args: args{job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
				"task1": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{"sp-block": "16"}}}}},
			}}, want: map[string]string{"sp-block": "16"},
		},
		{
			name: "06-getJobAnnotationFromJobInfo fallback schedule.mode from task pod annotation",
			args: args{job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
				"task1": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{util.ScheduleModeAnnoKey: "hard"}}}}},
			}}, want: map[string]string{util.ScheduleModeAnnoKey: "hard"},
		},
		{
			name: "07-getJobAnnotationFromJobInfo podgroup schedule.mode takes precedence over pod",
			args: args{job: &api.JobInfo{
				PodGroup: &api.PodGroup{PodGroup: scheduling.PodGroup{
					ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{util.ScheduleModeAnnoKey: "soft"}}}},
				Tasks: map[api.TaskID]*api.TaskInfo{
					"task1": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{util.ScheduleModeAnnoKey: "hard"}}}},
				},
			}}, want: map[string]string{util.ScheduleModeAnnoKey: "soft"},
		},
		{
			name: "08-getJobAnnotationFromJobInfo fallback reschedule grace over time from task pod annotation",
			args: args{job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
				"task1": {Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{util.RescheduleGraceOverTimeAnnoKey: "120"}}}}},
			}}, want: map[string]string{util.RescheduleGraceOverTimeAnnoKey: "120"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getJobAnnotationFromJobInfo(tt.args.job); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getJobAnnotationFromJobInfo() = %v, want %v", got, tt.want)
			}
		})
	}
}

type getJobNPUTasksArgs struct {
	vcJob *api.JobInfo
}

type getJobNPUTasksTest struct {
	name string
	args getJobNPUTasksArgs
	want map[api.TaskID]util.NPUTask
}

func buildGetJobNPUTasksTest() []getJobNPUTasksTest {
	tJob1 := test.FakeNormalTestJob("test1", 1)
	test.AddFakeTaskResReq(tJob1.Tasks[`"vcjob"-"pod"`], util.NPU910CardName, util.NPUIndex8)
	tJob2 := test.FakeNormalTestJob("test1", 0)
	tests := []getJobNPUTasksTest{
		{
			name: "01-InitJobNPUTasks return nil when job is nil",
			args: getJobNPUTasksArgs{vcJob: nil},
			want: nil,
		},
		{
			name: "02-InitJobNPUTasks return nil when job tasks is empty",
			args: getJobNPUTasksArgs{vcJob: tJob2},
			want: nil,
		},
	}
	return tests
}

func TestGetJobNPUTasks(t *testing.T) {
	tests := buildGetJobNPUTasksTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := InitJobNPUTasks(tt.args.vcJob); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("InitJobNPUTasks() =%+v, want %+v", got, tt.want)
			}
		})
	}
}

type getJobSelectorFromVcJobArgs struct {
	job *api.JobInfo
}

type getJobSelectorFromVcJobTest struct {
	name string
	args getJobSelectorFromVcJobArgs
	want map[string]string
}

func buildGetJobSelectorFromVcJobTest() []getJobSelectorFromVcJobTest {
	tJob1 := test.FakeNormalTestJob("test1", 1)
	test.AddTestJobLabel(tJob1, "haha", "heihei")
	tJob2 := test.FakeNormalTestJob("test1", 1)
	tests := []getJobSelectorFromVcJobTest{
		{
			name: "01-getJobSelectorFromVcJob nil job selector test",
			args: getJobSelectorFromVcJobArgs{job: tJob2},
			want: make(map[string]string, util.MapInitNum),
		},
		{
			name: "02-getJobSelectorFromVcJob nil job selector test",
			args: getJobSelectorFromVcJobArgs{job: tJob1},
			want: map[string]string{"haha": "heihei"},
		},
		{
			name: "03-getJobSelectorFromVcJob return nil when job is nil",
			args: getJobSelectorFromVcJobArgs{job: nil},
			want: nil,
		},
		{
			name: "04-getJobSelectorFromVcJob return nil when job tasks is empty",
			args: getJobSelectorFromVcJobArgs{job: &api.JobInfo{}},
			want: map[string]string{},
		},
		{
			name: "05-getJobSelectorFromVcJob return selector when job tasks not empty",
			args: getJobSelectorFromVcJobArgs{
				job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
					"task1": {Pod: &v1.Pod{Spec: v1.PodSpec{NodeSelector: map[string]string{"a": "1"}}}}}}},
			want: map[string]string{"a": "1"},
		},
		{
			name: "06-getJobSelectorFromVcJob return selector when job tasks not empty",
			args: getJobSelectorFromVcJobArgs{
				job: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
					"task1": {Pod: &v1.Pod{Spec: v1.PodSpec{NodeSelector: map[string]string{
						"a": "1", "b": "1"}}}},
					"task2": {Pod: &v1.Pod{Spec: v1.PodSpec{NodeSelector: map[string]string{
						"a": "1", "b": "1"}}}}}}},
			want: map[string]string{"a": "1", "b": "1"},
		},
	}
	return tests
}

func TestGetJobSelectorFromVcJob(t *testing.T) {
	tests := buildGetJobSelectorFromVcJobTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getJobSelectorFromVcJob(tt.args.job); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getJobSelectorFromVcJob() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetTaskSelectors(t *testing.T) {
	tTasks := test.FakeNormalTestTasks(util.NPUIndex2)
	test.AddTestTaskLabel(tTasks[1], "haha", "who")
	type args struct {
		task *api.TaskInfo
	}
	tests := []struct {
		name string
		args args
		want map[string]string
	}{
		{
			name: "01-getTaskSelectors no selector test.",
			args: args{task: tTasks[0]},
			want: nil,
		},
		{
			name: "02-getTaskSelectors ok test.",
			args: args{task: tTasks[1]},
			want: map[string]string{"haha": "who"},
		},
		{
			name: "01-getTaskSelectors return nil when task is nil",
			args: args{task: nil},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getTaskSelectors(tt.args.task); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getTaskSelectors() = %v, want %v", got, tt.want)
			}
		})
	}
}

type getVCJobReqNPUTypeFromJobInfoArgs struct {
	vcJob *api.JobInfo
}

type getVCJobReqNPUTypeFromJobInfoTest struct {
	name    string
	args    getVCJobReqNPUTypeFromJobInfoArgs
	want    string
	want1   int
	wantErr bool
}

func buildGetVCJobReqNPUTypeFromJobInfoTest() []getVCJobReqNPUTypeFromJobInfoTest {
	tJob1 := test.FakeNormalTestJob("test1", 1)
	test.SetFakeJobRequestSource(tJob1, util.NPU910CardName, util.NPUIndex8)
	tJob := test.FakeNormalTestJob("test1", 1)
	tJob.PodGroup.Annotations = map[string]string{
		util.SchedulePluginAnno: util.Ascend910,
	}
	tJob310P := test.FakeNormalTestJob("test1", 1)
	tJob310P.PodGroup.Annotations = map[string]string{
		util.SchedulePluginAnno: util.Ascend310P,
	}
	tJobMinResWithAnno := test.FakeNormalTestJob("test1", 1)
	test.SetFakeJobRequestSource(tJobMinResWithAnno, util.NPU910CardName, util.NPUIndex4)
	tJobMinResWithAnno.PodGroup.Annotations = map[string]string{
		util.SchedulePluginAnno: util.Ascend310P,
	}
	tJobNoMinResNoAnno := test.FakeNormalTestJob("test1", 1)
	tJobNoMinResNoAnno.TotalRequest.ScalarResources = map[v1.ResourceName]float64{}
	tJobNoMinResNoAnno.PodGroup.Spec.MinResources = &v1.ResourceList{}
	tests := []getVCJobReqNPUTypeFromJobInfoTest{
		{
			name:    "01-GetVCJobReqNPUTypeFromJobInfo nil job test.",
			args:    getVCJobReqNPUTypeFromJobInfoArgs{vcJob: nil},
			want:    "",
			want1:   0.0,
			wantErr: true,
		},
		{
			name:    "02-GetVCJobReqNPUTypeFromJobInfo annotation Ascend910 test.",
			args:    getVCJobReqNPUTypeFromJobInfoArgs{vcJob: tJob},
			want:    util.NPU910CardName,
			want1:   0,
			wantErr: false,
		},
		{
			name:    "03-GetVCJobReqNPUTypeFromJobInfo ok test.",
			args:    getVCJobReqNPUTypeFromJobInfoArgs{vcJob: tJob1},
			want:    util.NPU910CardName,
			want1:   util.NPUIndex8,
			wantErr: false,
		},
		{
			name:    "04-GetVCJobReqNPUTypeFromJobInfo annotation Ascend310P test.",
			args:    getVCJobReqNPUTypeFromJobInfoArgs{vcJob: tJob310P},
			want:    util.NPU310PCardName,
			want1:   0,
			wantErr: false,
		},
		{
			name:    "05-GetVCJobReqNPUTypeFromJobInfo MinResource overrides annotation test.",
			args:    getVCJobReqNPUTypeFromJobInfoArgs{vcJob: tJobMinResWithAnno},
			want:    util.NPU910CardName,
			want1:   util.NPUIndex4,
			wantErr: false,
		},
		{
			name:    "06-GetVCJobReqNPUTypeFromJobInfo no NPU resource and no annotation test.",
			args:    getVCJobReqNPUTypeFromJobInfoArgs{vcJob: tJobNoMinResNoAnno},
			want:    "",
			want1:   0,
			wantErr: false,
		},
	}
	return tests
}

func TestGetVCJobReqNPUTypeFromJobInfo(t *testing.T) {
	tests := buildGetVCJobReqNPUTypeFromJobInfoTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, err := GetVCJobReqNPUTypeFromJobInfo(tt.args.vcJob)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetVCJobReqNPUTypeFromJobInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetVCJobReqNPUTypeFromJobInfo() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("GetVCJobReqNPUTypeFromJobInfo() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

type getVCTaskReqNPUTypeFromTaskInfoArgs struct {
	vcTask *api.TaskInfo
}

type getVCTaskReqNPUTypeFromTaskInfoTest struct {
	name  string
	args  getVCTaskReqNPUTypeFromTaskInfoArgs
	want  string
	want1 int
}

func buildGetVCTaskReqNPUTypeFromTaskInfoTest() []getVCTaskReqNPUTypeFromTaskInfoTest {
	tTasks := test.FakeNormalTestTasks(1)
	tests := []getVCTaskReqNPUTypeFromTaskInfoTest{
		{
			name:  "01-getVCTaskReqNPUTypeFromTaskInfo nil test.",
			args:  getVCTaskReqNPUTypeFromTaskInfoArgs{vcTask: nil},
			want:  "",
			want1: 0,
		},
		{
			name:  "02-getVCTaskReqNPUTypeFromTaskInfo ok test.",
			args:  getVCTaskReqNPUTypeFromTaskInfoArgs{vcTask: tTasks[0]},
			want:  util.NPU910CardName,
			want1: util.NPUIndex8,
		},
		{
			name: "03-getVCTaskReqNPUTypeFromTaskInfo no res test.",
			args: getVCTaskReqNPUTypeFromTaskInfoArgs{vcTask: &api.TaskInfo{Resreq: &api.Resource{
				ScalarResources: map[v1.ResourceName]float64{v1.ResourceName("abc"): float64(util.NPUIndex8)},
			}}},
			want:  "",
			want1: 0,
		},
	}
	return tests
}

func TestGetVCTaskReqNPUTypeFromTaskInfo(t *testing.T) {
	tests := buildGetVCTaskReqNPUTypeFromTaskInfoTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := getVCTaskReqNPUTypeFromTaskInfo(tt.args.vcTask)
			if got != tt.want {
				t.Errorf("getVCTaskReqNPUTypeFromTaskInfo() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("getVCTaskReqNPUTypeFromTaskInfo() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

type isJobInitialArgs struct {
	job *api.JobInfo
}

type isJobInitialTest struct {
	name string
	args isJobInitialArgs
	want bool
}

func buildGIsJobInitialTest() []isJobInitialTest {
	tJob := test.FakeNormalTestJob("testJob", 1)
	tJob2 := test.FakeNormalTestJob("testJob2", 1)
	test.SetFakeNPUJobStatusPending(tJob2)
	tests := []isJobInitialTest{
		{
			name: "01-isJobInitial pending test",
			args: isJobInitialArgs{job: tJob2},
			want: true,
		},
		{
			name: "02-isJobInitial test ok",
			args: isJobInitialArgs{job: tJob},
			want: true,
		},
	}
	return tests
}

func TestIsJobInitial(t *testing.T) {
	tests := buildGIsJobInitialTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isJobInitial(tt.args.job); got != tt.want {
				t.Errorf("isJobInitial() = %v, want %v", got, tt.want)
			}
		})
	}
}

type jobValidArgs struct {
	obj interface{}
}

type jobValidTest struct {
	name   string
	fields fields
	args   jobValidArgs
	want   *api.ValidateResult
}

func buildJobValidTest() []jobValidTest {
	tJob := test.FakeNormalTestJob("testJob", 1)
	tJob2 := test.FakeNormalTestJob("testJob2", 1)
	test.SetFakeNPUJobStatusPending(tJob2)
	tJob3 := test.FakeNormalTestJob("testJob", 1)
	test.AddTestJobLabel(tJob3, "haha", "who")
	fakeRsNum := int32(util.NPUIndex1)
	tJobAnnoNPU := test.FakeNormalTestJob("testJob", 1)
	tJobAnnoNPU.PodGroup.Annotations = map[string]string{
		util.SchedulePluginAnno: util.Ascend910,
	}
	tJobAnnoNPU.TotalRequest.ScalarResources = map[v1.ResourceName]float64{}
	tJobAnnoNPU.PodGroup.Spec.MinResources = &v1.ResourceList{}
	var jobAnnoNPUFirstTaskID api.TaskID
	for tid := range tJobAnnoNPU.Tasks {
		jobAnnoNPUFirstTaskID = tid
		break
	}
	tJobAnnoInvalid := test.FakeNormalTestJob("testJob", 1)
	tJobAnnoInvalid.PodGroup.Annotations = map[string]string{
		util.SchedulePluginAnno: "InvalidType",
	}
	tJobAnnoInvalid.TotalRequest.ScalarResources = map[v1.ResourceName]float64{}
	tJobAnnoInvalid.PodGroup.Spec.MinResources = &v1.ResourceList{}
	tests := []jobValidTest{
		{
			name:   "01-JobValid not job test.",
			fields: fields{ScheduleEnv: ScheduleEnv{}},
			args:   jobValidArgs{obj: "haha"},
			want: &api.ValidateResult{Pass: false, Reason: "job convert failed",
				Message: `validJobFn ["haha"] failed:job convert failed`},
		},
		{
			name:   "02-JobValid job not initial test.",
			fields: fields{ScheduleEnv: ScheduleEnv{}},
			args:   jobValidArgs{obj: tJob2},
			want:   nil,
		},
		{
			name: "03-JobValid job not in jobs test.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{ClusterCache: NewClusterCache()}},
			args: jobValidArgs{obj: tJob},
			want: nil,
		},
		{
			name: "04-JobValid job is deployment job and task is not ready.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{ClusterCache: ClusterCache{
					Jobs: map[api.JobID]SchedulerJob{tJob.UID: {Owner: OwnerInfo{
						OwnerReference: metav1.OwnerReference{Kind: ReplicaSetType},
						Replicas:       &fakeRsNum},
						SchedulerJobAttr: util.SchedulerJobAttr{
							ComJob: util.ComJob{MinAvailable: 1},
							NPUJob: &util.NPUJob{Tasks: map[api.TaskID]util.NPUTask{}}}},
					}}}},
			args: jobValidArgs{obj: tJob},
			want: &api.ValidateResult{Pass: false, Reason: util.NotEnoughPodReason,
				Message: "job  task num 0 less than replicas 1"},
		},
		{
			name: "05-JobValid annotation-based NPU job passes validation.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{ClusterCache: ClusterCache{
					Jobs: map[api.JobID]SchedulerJob{tJobAnnoNPU.UID: {
						SchedulerJobAttr: util.SchedulerJobAttr{
							ComJob: util.ComJob{MinAvailable: 1},
							NPUJob: &util.NPUJob{
								ReqNPUName: util.NPU910CardName,
								ReqNPUNum:  0,
								Tasks:      map[api.TaskID]util.NPUTask{jobAnnoNPUFirstTaskID: {ReqNPUNum: 8}},
							},
						},
						policyHandler: New(util.NPU910CardName),
					}},
				}},
			},
			args: jobValidArgs{obj: tJobAnnoNPU},
			want: nil,
		},
		{
			name: "06-JobValid annotation-based NPU job with no policyHandler is rejected.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{ClusterCache: ClusterCache{
					Jobs: map[api.JobID]SchedulerJob{tJobAnnoNPU.UID: {
						SchedulerJobAttr: util.SchedulerJobAttr{
							ComJob: util.ComJob{MinAvailable: 1},
							NPUJob: &util.NPUJob{
								ReqNPUName: util.NPU910CardName,
								ReqNPUNum:  0,
								Tasks:      map[api.TaskID]util.NPUTask{},
							},
						},
					}},
				}},
			},
			args: jobValidArgs{obj: tJobAnnoNPU},
			want: &api.ValidateResult{Pass: false, Reason: util.NotEnoughPodReason,
				Message: "job  task num 0 less than replicas 1"},
		},
	}
	return tests
}

func TestJobValid(t *testing.T) {
	tests := buildJobValidTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sHandle := &ScheduleHandler{
				NPUPlugins:  tt.fields.NPUPlugins,
				ScheduleEnv: tt.fields.ScheduleEnv,
			}
			sHandle.ValidResult = make(map[api.JobID]*api.ValidateResult)
			sHandle.FrameAttr.IsFirstSession = util.PtrInit(false)
			if got := sHandle.JobValid(tt.args.obj); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("JobValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestJobValidBypassDRAJobInFirstSession ensures DRA jobs bypass Ascend validation even in first session.
func TestJobValidBypassDRAJobInFirstSession(t *testing.T) {
	job := test.FakeNormalTestJob("dra-job", 1)
	for _, task := range job.Tasks {
		task.Pod.Spec.ResourceClaims = []v1.PodResourceClaim{{Name: "npu-claim"}}
	}

	sHandle := &ScheduleHandler{
		ScheduleEnv: ScheduleEnv{
			FrameAttr: NewVolcanoFrame(),
		},
	}
	if got := sHandle.JobValid(job); got != nil {
		t.Errorf("JobValid() = %v, want nil for DRA job", got)
	}
}

// TestJobValidRejectNormalJobInFirstSession ensures normal jobs are still rejected in first session.
func TestJobValidRejectNormalJobInFirstSession(t *testing.T) {
	job := test.FakeNormalTestJob("normal-job", 1)
	sHandle := &ScheduleHandler{
		ScheduleEnv: ScheduleEnv{
			FrameAttr: NewVolcanoFrame(),
		},
	}
	if got := sHandle.JobValid(job); got == nil || got.Pass {
		t.Errorf("JobValid() = %v, want Pass=false for normal job in first session", got)
	}
}

type setJobPendReasonByNodesCaseArgs struct {
	job *api.JobInfo
}

type setJobPendReasonByNodesCaseTest struct {
	name   string
	fields fields
	args   setJobPendReasonByNodesCaseArgs
}

func buildSetJobPendReasonByNodesCaseTest() []setJobPendReasonByNodesCaseTest {
	tJob := test.FakeNormalTestJob("testJob", 1)
	tJob1 := test.FakeNormalTestJob("testJob1", 1)
	test.SetFakeNPUJobErrors(tJob1, "haha")
	tests := []setJobPendReasonByNodesCaseTest{
		{
			name: "01-SetJobPendReasonByNodesCase job no error test.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{
					ClusterCache: NewClusterCache(),
					FrameAttr:    VolcanoFrame{}}},
			args: setJobPendReasonByNodesCaseArgs{job: tJob},
		},
		{
			name: "02-SetJobPendReasonByNodesCase test ok.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{
					ClusterCache: NewClusterCache(),
					FrameAttr:    VolcanoFrame{}}},
			args: setJobPendReasonByNodesCaseArgs{job: tJob1},
		},
	}
	return tests
}

func TestSetJobPendReasonByNodesCase(t *testing.T) {
	tests := buildSetJobPendReasonByNodesCaseTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sHandle := ScheduleHandler{
				NPUPlugins:  tt.fields.NPUPlugins,
				ScheduleEnv: tt.fields.ScheduleEnv,
			}
			sHandle.SetJobPendReasonByNodesCase(tt.args.job)
		})
	}
}

type setJobPendingReasonArgs struct {
	vcJob  *api.JobInfo
	reason interface{}
}

type setJobPendingReasonTest struct {
	name    string
	fields  fields
	args    setJobPendingReasonArgs
	wantErr bool
}

func buildSetJobPendingReasonTest() []setJobPendingReasonTest {
	tJob := test.FakeNormalTestJob("testJob", 1)
	tests := []setJobPendingReasonTest{
		{
			name: "01-SetJobPendingReason nil test.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{
					ClusterCache: NewClusterCache(),
					FrameAttr:    VolcanoFrame{}}},
			args:    setJobPendingReasonArgs{vcJob: nil},
			wantErr: true,
		},
		{
			name: "02-SetJobPendingReason not support type test.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{
					ClusterCache: NewClusterCache(),
					FrameAttr:    VolcanoFrame{}}},
			args:    setJobPendingReasonArgs{vcJob: tJob, reason: api.NodeInfo{}},
			wantErr: true,
		},
		{
			name: "03-SetJobPendingReason string type test.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{
					ClusterCache: NewClusterCache(),
					FrameAttr:    VolcanoFrame{}}},
			args:    setJobPendingReasonArgs{vcJob: tJob, reason: "haha"},
			wantErr: false,
		},
		{
			name: "04-SetJobPendingReason nodeErrors test.",
			fields: fields{NPUPlugins: make(sets.String),
				ScheduleEnv: ScheduleEnv{
					ClusterCache: NewClusterCache(),
					FrameAttr:    VolcanoFrame{}}},
			args:    setJobPendingReasonArgs{vcJob: tJob, reason: map[api.TaskID]*api.FitErrors{}},
			wantErr: false,
		},
	}
	return tests
}

func TestScheduleHandlerSetJobPendingReason(t *testing.T) {
	tests := buildSetJobPendingReasonTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sHandle := &ScheduleHandler{
				NPUPlugins:  tt.fields.NPUPlugins,
				ScheduleEnv: tt.fields.ScheduleEnv,
			}
			if err := sHandle.SetJobPendingReason(tt.args.vcJob, tt.args.reason); (err != nil) != tt.wantErr {
				t.Errorf("SetJobPendingReason() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type schedulerJobFields struct {
	SchedulerJobAttr util.SchedulerJobAttr
	handler          SchedulerPlugin
}

type CheckNodeNumArgs struct {
	taskInfo *api.TaskInfo
	vcNode   NPUNode
}

type CheckNodeNumTest struct {
	name    string
	fields  schedulerJobFields
	args    CheckNodeNumArgs
	wantErr bool
}

func buildCheckNodeNumTest() []CheckNodeNumTest {
	tTasks := test.FakeNormalTestTasks(1)
	tNode1 := NPUNode{CommonNode: CommonNode{
		Name: "testNode1", Idle: map[v1.ResourceName]float64{util.NPU910CardName: util.NPUIndex2}},
	}
	tNode2 := NPUNode{CommonNode: CommonNode{Name: "testNode2", Idle: map[v1.ResourceName]float64{
		util.NPU910CardName: util.NPUIndex8 * util.NPUHexKilo}}}
	tests := []CheckNodeNumTest{
		{
			name:    "01-checkNodeNum no task request test.",
			fields:  schedulerJobFields{SchedulerJobAttr: util.SchedulerJobAttr{}},
			args:    CheckNodeNumArgs{taskInfo: nil},
			wantErr: true,
		},
		{
			name: "02-checkNodeNum no task test.",
			fields: schedulerJobFields{SchedulerJobAttr: util.SchedulerJobAttr{
				NPUJob: &util.NPUJob{Tasks: map[api.TaskID]util.NPUTask{}}}},
			args: CheckNodeNumArgs{taskInfo: tTasks[0], vcNode: NPUNode{CommonNode{Name: "testNode1", Idle: nil},
				VNode{}}},
			wantErr: true,
		},
		{
			name: "03-checkNodeNum no node idle test.",
			fields: schedulerJobFields{SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{
				Tasks: map[api.TaskID]util.NPUTask{tTasks[0].UID: {Name: tTasks[0].Name,
					ReqNPUName: util.NPU910CardName, ReqNPUNum: util.NPUIndex8}}}}},
			args: CheckNodeNumArgs{taskInfo: tTasks[0], vcNode: NPUNode{CommonNode{Name: "testNode1", Idle: nil},
				VNode{}}},
			wantErr: true,
		},
		{
			name: "04-checkNodeNum not meet test.",
			fields: schedulerJobFields{SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{
				Tasks: map[api.TaskID]util.NPUTask{tTasks[0].UID: {Name: tTasks[0].Name,
					ReqNPUName: util.NPU910CardName, ReqNPUNum: util.NPUIndex8}}}}},
			args:    CheckNodeNumArgs{taskInfo: tTasks[0], vcNode: tNode1},
			wantErr: true,
		},
		{
			name: "05-checkNodeNum meet test.",
			fields: schedulerJobFields{SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{
				Tasks: map[api.TaskID]util.NPUTask{tTasks[0].UID: {Name: tTasks[0].Name,
					ReqNPUName: util.NPU910CardName, ReqNPUNum: util.NPUIndex8}}}}},
			args:    CheckNodeNumArgs{taskInfo: tTasks[0], vcNode: tNode2},
			wantErr: false,
		},
	}
	return tests
}

func TestSchedulerJobCheckNodeNum(t *testing.T) {
	tests := buildCheckNodeNumTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sJob := &SchedulerJob{
				SchedulerJobAttr: tt.fields.SchedulerJobAttr,
				policyHandler:    tt.fields.handler,
			}
			if err := sJob.checkNodeNum(tt.args.taskInfo, tt.args.vcNode); (err != nil) != tt.wantErr {
				t.Errorf("checkNodeNum() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type initArgs struct {
	vcJob   *api.JobInfo
	sHandle *ScheduleHandler
}

type initTest struct {
	name    string
	fields  schedulerJobFields
	args    initArgs
	wantErr bool
}

func buildInitTest() []initTest {
	tJob := test.FakeNormalTestJob("haha", 1)
	handler := &ScheduleHandler{
		PolicyBuilder: func() SchedulerPluginNeed {
			return nil
		},
	}
	tests := []initTest{
		{
			name:    "01-init vcJob nil test.",
			fields:  schedulerJobFields{SchedulerJobAttr: util.SchedulerJobAttr{}},
			args:    initArgs{vcJob: nil, sHandle: handler},
			wantErr: true,
		},
		{
			name:    "02-init plugin not register test.",
			fields:  schedulerJobFields{SchedulerJobAttr: util.SchedulerJobAttr{}},
			args:    initArgs{vcJob: tJob, sHandle: handler},
			wantErr: false,
		},
	}
	return tests
}

func TestSchedulerJobInit(t *testing.T) {
	tests := buildInitTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sJob := &SchedulerJob{
				SchedulerJobAttr: tt.fields.SchedulerJobAttr,
				policyHandler:    tt.fields.handler,
			}
			if err := sJob.init(tt.args.vcJob, tt.args.sHandle); (err != nil) != tt.wantErr {
				t.Errorf("init() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type fieldsResetConfigMap struct {
	SchedulerJobAttr util.SchedulerJobAttr
	handler          SchedulerPlugin
	ServerList       []*Tor
	TorBlackMaps     map[string]struct{}
	JobReadyTag      bool
}

type argsResetConfigMap struct {
	sHandle *ScheduleHandler
}

type updateResetConfigMapTestCase struct {
	name   string
	fields fieldsResetConfigMap
	args   argsResetConfigMap
	wantCm *v1.ConfigMap
}

func buildUpdateResetConfigMapTestCase01() updateResetConfigMapTestCase {
	tmpTest := updateResetConfigMapTestCase{}
	tmpTest.name = "01-will return nil when client is nil"
	return tmpTest
}

func buildUpdateResetConfigMapTestCases() []updateResetConfigMapTestCase {
	return []updateResetConfigMapTestCase{
		buildUpdateResetConfigMapTestCase01(),
	}
}

func TestSchedulerJobUpdateResetConfigMap(t *testing.T) {
	tests := buildUpdateResetConfigMapTestCases()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sJob := &SchedulerJob{
				SchedulerJobAttr: tt.fields.SchedulerJobAttr,
				policyHandler:    tt.fields.handler,
				JobReadyTag:      &tt.fields.JobReadyTag,
			}
			sJob.updateResetConfigMap(tt.args.sHandle)
		})
	}
}

func TestIsSelectorContains(t *testing.T) {
	tests := []struct {
		name     string
		defValue string
		jobValue string
		want     bool
	}{
		{
			name:     "01-isSelectorContains return true when jobValue is empty",
			defValue: "",
			jobValue: "",
			want:     true,
		},
		{
			name:     "02-isSelectorContains return true when jobValue contains defValue",
			defValue: "0|1",
			jobValue: "1",
			want:     true,
		},
		{
			name:     "03-isSelectorContains return false when jobValue not contains defValue",
			defValue: "0|1",
			jobValue: "2",
			want:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSelectorContains(tt.defValue, tt.jobValue); got != tt.want {
				t.Errorf("isSelectorContains() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsEachStringContainsSameElement(t *testing.T) {
	tests := []struct {
		name   string
		first  string
		second string
		seq    string
		want   bool
	}{
		{
			name:   "01-isEachStringContainsSameElement return true when first equals second",
			first:  "x",
			second: "x",
			want:   true,
		},
		{
			name:   "02-isEachStringContainsSameElement return true when first contains second",
			first:  "x",
			second: "x,y,z",
			want:   true,
		},
		{
			name:   "03-isEachStringContainsSameElement return false when first not contains second",
			first:  "x,y,z",
			second: "a",
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isEachStringContainsSameElement(tt.first, tt.second, tt.seq); got != tt.want {
				t.Errorf("isEachStringContainsSameElement() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetTaskLabels(t *testing.T) {
	tests := []struct {
		name string
		task *api.TaskInfo
		want map[string]string
	}{
		{
			name: "01-getTaskLabels return nil when task is nil",
			task: nil,
			want: nil,
		},
		{
			name: "02-getTaskLabels return labels when task labels not nil",
			task: &api.TaskInfo{Pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"foo": "bar"}}}},
			want: map[string]string{"foo": "bar"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getTaskLabels(tt.task); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getTaskLabels() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInitVcJobHcclIndex(t *testing.T) {
	tests := []struct {
		name    string
		taskInf *api.TaskInfo
		want    map[string]string
	}{
		{
			name:    "01-InitVcJobHcclIndex do nothing when task not exist hccl/rankIndex annotation",
			taskInf: &api.TaskInfo{Pod: &v1.Pod{}},
			want:    map[string]string{},
		},

		{
			name: "02-InitVcJobHcclIndex do nothing when task not exist hccl/rankIndex annotation",
			taskInf: &api.TaskInfo{Pod: &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{PodRankIndexKey: "0"}}}},
			want: map[string]string{PodRankIndexKey: "0"},
		},
		{
			name: "03-InitVcJobHcclIndex set annotation when task exist hccl/rankIndex annotation",
			taskInf: &api.TaskInfo{Pod: &v1.Pod{
				Spec: v1.PodSpec{Containers: []v1.Container{{
					Name: "container1",
					Env:  []v1.EnvVar{{Name: vcTaskIndex, Value: "1"}},
				}}}}},
			want: map[string]string{PodRankIndexKey: "1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initNormalJobIndex(tt.taskInf, map[string]bool{})
			if !reflect.DeepEqual(tt.taskInf.Pod.Annotations, tt.want) {
				t.Errorf("InitVcJobHcclIndex() = %v, want %v", tt.taskInf.Pod.Annotations, tt.want)
			}
		})
	}
}

func TestGetJobInfoAllocatedTaskNum(t *testing.T) {
	tests := []struct {
		name    string
		jobInfo *api.JobInfo
		want    int32
	}{
		{
			name:    "01-GetJobInfoAllocatedTaskNum return 0 when jobInfo is nil",
			jobInfo: nil,
			want:    0,
		},
		{
			name:    "02-GetJobInfoAllocatedTaskNum return 0 when jobInfo not exist task",
			jobInfo: &api.JobInfo{},
			want:    0,
		},
		{
			name: "03-GetJobInfoAllocatedTaskNum return 1 when jobInfo exist one task",
			jobInfo: &api.JobInfo{Tasks: map[api.TaskID]*api.TaskInfo{
				"task1": {TransactionContext: api.TransactionContext{NodeName: "node1"}}}},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetJobInfoAllocatedTaskNum(tt.jobInfo); got != tt.want {
				t.Errorf("GetJobInfoAllocatedTaskNum() = %v, want %v", got, tt.want)
			}
		})
	}
}

type validJobFnTest struct {
	name    string
	sJob    SchedulerJob
	want    bool
	wantNil bool
}

func buildValidJobFnTestCases() []validJobFnTest {
	fakeTaskNum := int32(util.NPUIndex1)
	fakeTask := map[api.TaskID]util.NPUTask{"test-pod": {}}
	return []validJobFnTest{
		{
			name: "01 will return false when job is deployment and task is not ready",
			sJob: SchedulerJob{Owner: OwnerInfo{OwnerReference: metav1.OwnerReference{Kind: ReplicaSetType},
				Replicas: &fakeTaskNum}, SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{}}},
			want: false,
		},
		{
			name: "02 will return true when job is deployment and task is  ready",
			sJob: SchedulerJob{Owner: OwnerInfo{OwnerReference: metav1.OwnerReference{Kind: ReplicaSetType},
				Replicas: &fakeTaskNum}, SchedulerJobAttr: util.SchedulerJobAttr{
				NPUJob: &util.NPUJob{Tasks: fakeTask}},
			},
			want: false,
		},
		{
			name: "03 virtual device Ascend910-2c with policyHandler skips ValidNPUJob",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{MinAvailable: 1},
					NPUJob: &util.NPUJob{
						ReqNPUName: "huawei.com/Ascend910-2c",
						ReqNPUNum:  1,
						Tasks:      fakeTask,
					},
				},
				policyHandler: New(util.NPU910CardName),
			},
			wantNil: true,
		},
		{
			name: "04 virtual device Ascend310P-1c with policyHandler skips ValidNPUJob",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{MinAvailable: 1},
					NPUJob: &util.NPUJob{
						ReqNPUName: "huawei.com/Ascend310P-1c",
						ReqNPUNum:  1,
						Tasks:      fakeTask,
					},
				},
				policyHandler: New(util.NPU910CardName),
			},
			wantNil: true,
		},
		{
			name: "05 regular NPU with policyHandler calls ValidNPUJob and passes",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{MinAvailable: 1},
					NPUJob: &util.NPUJob{
						ReqNPUName: "huawei.com/Ascend910",
						ReqNPUNum:  1,
						Tasks:      fakeTask,
					},
				},
				policyHandler: New(util.NPU910CardName),
			},
			wantNil: true,
		},
	}
}

func TestValidJobFn(t *testing.T) {
	for _, tt := range buildValidJobFnTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.sJob.validJobFn()
			if tt.wantNil {
				if result != nil {
					t.Errorf("validJobFn() = %v, want nil", result)
				}
				return
			}
			if result != nil && !reflect.DeepEqual(result.Pass, tt.want) {
				t.Errorf("validJobFn() = %v, want %v", result.Pass, tt.want)
			}
		})
	}
}

func TestValidVirtualDevJob(t *testing.T) {
	task := test.BuildTestTaskWithAnnotation("huawei.com/Ascend910-2c", "2", "Ascend910-2c-2000-1")
	job := &api.JobInfo{
		Tasks: map[api.TaskID]*api.TaskInfo{
			"task1": task,
		},
	}
	t.Run("01 no pass by job request is 2", func(t *testing.T) {
		if got := validVirtualDevJob(job); !reflect.DeepEqual(got.Pass, false) {
			t.Errorf("validVirtualDevJob() = %v, want %v", got.Pass, false)
		}
	})
}

func TestIsJobSupportByPlugin(t *testing.T) {
	tests := []struct {
		name string
		sJob SchedulerJob
		want bool
	}{
		{
			name: "01-ReqNPUNum is zero returns true.",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{ReqNPUNum: 0, ReqNPUName: util.NPU910CardName},
				},
			},
			want: true,
		},
		{
			name: "02-ReqNPUNum > 0 with valid plugin name returns true.",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{ReqNPUNum: util.NPUIndex8, ReqNPUName: util.NPU910CardName},
				},
			},
			want: true,
		},
		{
			name: "03-ReqNPUNum > 0 with empty plugin name returns false.",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{ReqNPUNum: util.NPUIndex8, ReqNPUName: ""},
				},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.sJob.isJobSupportByPlugin(); got != tt.want {
				t.Errorf("isJobSupportByPlugin() = %v, want %v", got, tt.want)
			}
		})
	}
}

type initSelfPluginByJobInfoTest struct {
	name       string
	sJob       SchedulerJob
	hasBuilder bool
	wantNil    bool
}

func buildInitSelfPluginByJobInfoTestCases() []initSelfPluginByJobInfoTest {
	return []initSelfPluginByJobInfoTest{
		{
			name: "01-NPU job with ReqNPUNum=0 gets policyHandler.",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{ReqNPUName: util.NPU910CardName, ReqNPUNum: 0},
				},
			},
			hasBuilder: true,
			wantNil:    false,
		},
		{
			name: "02-NPU job with ReqNPUNum>0 gets policyHandler.",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{ReqNPUName: util.NPU910CardName, ReqNPUNum: util.NPUIndex8},
				},
			},
			hasBuilder: true,
			wantNil:    false,
		},
		{
			name: "03-Non-NPU job gets no policyHandler.",
			sJob: SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{ReqNPUName: "", ReqNPUNum: 0},
				},
			},
			hasBuilder: true,
			wantNil:    true,
		},
		{
			name:    "04-nil SchedulerJob is safe.",
			sJob:    SchedulerJob{},
			wantNil: true,
		},
	}
}

func TestInitSelfPluginByJobInfo(t *testing.T) {
	for _, tt := range buildInitSelfPluginByJobInfoTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			var builder PolicyBuilder
			if tt.hasBuilder {
				builder = func() SchedulerPluginNeed {
					return New(util.NPU910CardName)
				}
			}
			handler := &ScheduleHandler{PolicyBuilder: builder}
			tt.sJob.initSelfPluginByJobInfo(handler)
			if tt.wantNil && tt.sJob.policyHandler != nil {
				t.Errorf("initSelfPluginByJobInfo() policyHandler = %v, want nil", tt.sJob.policyHandler)
			}
			if !tt.wantNil && tt.sJob.policyHandler == nil {
				t.Errorf("initSelfPluginByJobInfo() policyHandler = nil, want non-nil")
			}
		})
	}
}

func TestGetTaskID(t *testing.T) {
	tests := []struct {
		name string
		pod  *v1.Pod
		want api.TaskID
	}{
		{
			name: "01-nil pod returns empty",
			pod:  nil,
			want: "",
		},
		{
			name: "02-pod without annotations returns empty",
			pod:  &v1.Pod{},
			want: "",
		},
		{
			name: "03-pod without TaskSpecAnno returns empty",
			pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{
				"other-key": "other-value",
			}}},
			want: "",
		},
		{
			name: "04-TaskSpecAnno with empty value returns empty",
			pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{
				util.TaskSpecAnno: "",
			}}},
			want: "",
		},
		{
			name: "05-TaskSpecAnno with valid value returns TaskID",
			pod: &v1.Pod{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{
				util.TaskSpecAnno: "task-spec-1",
			}}},
			want: "task-spec-1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getTaskID(tt.pod); got != tt.want {
				t.Errorf("getTaskID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRecordJobPendingMessage(t *testing.T) {
	sjob := ScheduleHandler{
		ScheduleEnv: ScheduleEnv{
			JobScheduleInfoRecorder: JobScheduleInfoRecorder{
				PendingMessage: map[api.JobID]PendingReason{
					"123": map[string]sets.String{
						"1": sets.NewString("npu fault"),
					},
				},
			},
		},
	}
	vcJob := SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{
				Name: "123",
			},
		},
		UnscheduledReason: newUnscheduledReason(),
	}
	vcJob.Reason["2"] = sets.NewString("npu fault")
	t.Run("test RecordJobPendingMessage", func(t *testing.T) {
		sjob.recordJobPendingMessage(&vcJob)
		if !reflect.DeepEqual(sjob.PendingMessage[vcJob.Name], vcJob.Reason) {
			t.Errorf("test RecordJobPendingMessage failed , expected: %v, result: %v", vcJob.Reason, sjob.PendingMessage[vcJob.Name])
		}
	})
}

type updateTaskNotUsedHcclRankIndexTest struct {
	name        string
	resultMap   map[api.TaskID]util.NPUTask
	usedRanks   map[string]bool
	want        map[api.TaskID]util.NPUTask
	wantUpdated bool
}

func buildUpdateTaskNotUsedHcclRankIndexTestCases() []updateTaskNotUsedHcclRankIndexTest {
	return []updateTaskNotUsedHcclRankIndexTest{
		{
			name: "01-multiple tasks need update",
			resultMap: map[api.TaskID]util.NPUTask{
				"task1": {Name: "task1", Annotation: map[string]string{}},
				"task2": {Name: "task2", Annotation: map[string]string{}},
			},
			usedRanks: map[string]bool{},
			want: map[api.TaskID]util.NPUTask{
				"task1": {Name: "task1", Annotation: map[string]string{PodRankIndexKey: "0"}, Index: 0},
				"task2": {Name: "task2", Annotation: map[string]string{PodRankIndexKey: "1"}, Index: 1},
			},
			wantUpdated: true,
		},
		{
			name: "02-all ranks used",
			resultMap: map[api.TaskID]util.NPUTask{
				"task1": {Name: "task1", Annotation: map[string]string{}},
			},
			usedRanks: map[string]bool{"0": true},
			want: map[api.TaskID]util.NPUTask{
				"task1": {Name: "task1", Annotation: map[string]string{}},
			},
			wantUpdated: false,
		},
		{
			name: "03-mixed tasks with and without rank index",
			resultMap: map[api.TaskID]util.NPUTask{
				"task1": {Name: "task1", Annotation: map[string]string{PodRankIndexKey: "0"}, Index: 0},
				"task2": {Name: "task2", Annotation: map[string]string{}},
				"task3": {Name: "task3", Annotation: map[string]string{}},
			},
			usedRanks: map[string]bool{"0": true},
			want: map[api.TaskID]util.NPUTask{
				"task1": {Name: "task1", Annotation: map[string]string{PodRankIndexKey: "0"}, Index: 0},
				"task2": {Name: "task2", Annotation: map[string]string{PodRankIndexKey: "1"}, Index: util.NPUIndex1},
				"task3": {Name: "task3", Annotation: map[string]string{PodRankIndexKey: "2"}, Index: util.NPUIndex2},
			},
			wantUpdated: true,
		},
	}
}

func TestUpdateTaskNotUsedHcclRankIndex(t *testing.T) {
	for _, tt := range buildUpdateTaskNotUsedHcclRankIndexTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			originalMap := make(map[api.TaskID]util.NPUTask)
			for k, v := range tt.resultMap {
				annotationCopy := make(map[string]string)
				for ak, av := range v.Annotation {
					annotationCopy[ak] = av
				}
				originalMap[k] = util.NPUTask{
					Name:       v.Name,
					Annotation: annotationCopy,
					Index:      v.Index,
				}
			}
			got := updateTaskNotUsedHcclRankIndex(tt.resultMap, tt.usedRanks)
			if len(got) != len(tt.want) {
				t.Errorf("updateTaskNotUsedHcclRankIndex() length = %v, want %v", len(got), len(tt.want))
				return
			}
		})
	}
}

func TestVerifyCachedSuperPods(t *testing.T) {
	trueVal := true
	falseVal := false

	tests := []struct {
		name               string
		sJob               *SchedulerJob
		nodes              []*api.NodeInfo
		preferPreviousNode bool
		want               bool
		wantVerified       bool
	}{
		{
			name: "01-JobReadyTag is false, return false",
			sJob: &SchedulerJob{
				JobReadyTag: &falseVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node1"}},
			preferPreviousNode: true,
			want:               false,
			wantVerified:       false,
		},
		{
			name: "02-SuperPods is empty, return false",
			sJob: &SchedulerJob{
				JobReadyTag:       &trueVal,
				SuperPods:         map[string][]SuperNode{},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node1"}},
			preferPreviousNode: true,
			want:               false,
			wantVerified:       false,
		},
		{
			name: "03-SuperPodsVerified already true, return true (early return)",
			sJob: &SchedulerJob{
				JobReadyTag: &trueVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
				SuperPodsVerified: true,
			},
			nodes:              []*api.NodeInfo{},
			preferPreviousNode: true,
			want:               true,
			wantVerified:       true,
		},
		{
			name: "04-cache valid and preferPreviousNode true, return true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				JobReadyTag: &trueVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node1"}},
			preferPreviousNode: true,
			want:               true,
			wantVerified:       true,
		},
		{
			name: "05-cache valid but preferPreviousNode is false, return false",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				JobReadyTag: &trueVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node1"}},
			preferPreviousNode: false,
			want:               false,
			wantVerified:       true,
		},
		{
			name: "06-cache invalid, node not in candidate set, return false",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				JobReadyTag: &trueVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node2"}},
			preferPreviousNode: true,
			want:               false,
			wantVerified:       true,
		},
		{
			name: "07-SuperPod node is running (task has NodeName), skip check, return true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{
							"task1": {NodeName: "node1"},
						},
					},
				},
				JobReadyTag: &trueVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node2"}},
			preferPreviousNode: true,
			want:               true,
			wantVerified:       true,
		},
		{
			name: "08-multiple SuperPods with mixed running and new nodes, all candidates exist",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{
							"task1": {NodeName: "node1"},
						},
					},
				},
				JobReadyTag: &trueVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
					"sp2": {{Name: "node2", SuperPodID: 1}},
				},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node2"}, {Name: "node3"}},
			preferPreviousNode: true,
			want:               true,
			wantVerified:       true,
		},
		{
			name: "09-multiple SuperPods, one node missing from candidates, return false",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{
							"task1": {NodeName: "node1"},
						},
					},
				},
				JobReadyTag: &trueVal,
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
					"sp2": {{Name: "node2", SuperPodID: 1}},
				},
				SuperPodsVerified: false,
			},
			nodes:              []*api.NodeInfo{{Name: "node3"}},
			preferPreviousNode: true,
			want:               false,
			wantVerified:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.sJob.VerifyCachedSuperPods(tt.nodes, tt.preferPreviousNode)
			if got != tt.want {
				t.Errorf("VerifyCachedSuperPods() = %v, want %v", got, tt.want)
			}
			if tt.sJob.SuperPodsVerified != tt.wantVerified {
				t.Errorf("SuperPodsVerified = %v, want %v", tt.sJob.SuperPodsVerified, tt.wantVerified)
			}
		})
	}
}

func TestIsCachedSuperPodsValid(t *testing.T) {
	tests := []struct {
		name  string
		sJob  *SchedulerJob
		nodes []*api.NodeInfo
		want  bool
	}{
		{
			name: "01-empty nodes and empty SuperPods returns true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				SuperPods: map[string][]SuperNode{},
			},
			nodes: []*api.NodeInfo{},
			want:  true,
		},
		{
			name: "02-empty nodes but all SuperPod nodes are running, return true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{
							"task1": {NodeName: "node1"},
						},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
			},
			nodes: []*api.NodeInfo{},
			want:  true,
		},
		{
			name: "03-empty nodes with non-running SuperPod node, return false",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
			},
			nodes: []*api.NodeInfo{},
			want:  false,
		},
		{
			name: "04-all SuperPod nodes in candidate set, return true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
			},
			nodes: []*api.NodeInfo{{Name: "node1"}, {Name: "node2"}},
			want:  true,
		},
		{
			name: "05-SuperPod node not in candidate set, return false",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
				},
			},
			nodes: []*api.NodeInfo{{Name: "node2"}},
			want:  false,
		},
		{
			name: "06-mixed running and candidate nodes, all covered, return true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{
							"task1": {NodeName: "node1"},
						},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
					"sp2": {{Name: "node2", SuperPodID: 1}},
				},
			},
			nodes: []*api.NodeInfo{{Name: "node2"}},
			want:  true,
		},
		{
			name: "07-mixed running and missing node, return false",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{
							"task1": {NodeName: "node1"},
						},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
					"sp2": {{Name: "node2", SuperPodID: 1}},
				},
			},
			nodes: []*api.NodeInfo{{Name: "node3"}},
			want:  false,
		},
		{
			name: "08-multiple SuperNodes in one SuperPod, all valid, return true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {
						{Name: "node1", SuperPodID: 0},
						{Name: "node2", SuperPodID: 0},
					},
				},
			},
			nodes: []*api.NodeInfo{{Name: "node1"}, {Name: "node2"}},
			want:  true,
		},
		{
			name: "09-multiple SuperNodes in one SuperPod, one missing, return false",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {
						{Name: "node1", SuperPodID: 0},
						{Name: "node2", SuperPodID: 0},
					},
				},
			},
			nodes: []*api.NodeInfo{{Name: "node1"}},
			want:  false,
		},
		{
			name: "10-all SuperPod nodes running on different nodes, empty candidate set, return true",
			sJob: &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{
							"task1": {NodeName: "node1"},
							"task2": {NodeName: "node2"},
						},
					},
				},
				SuperPods: map[string][]SuperNode{
					"sp1": {{Name: "node1", SuperPodID: 0}},
					"sp2": {{Name: "node2", SuperPodID: 1}},
				},
			},
			nodes: []*api.NodeInfo{},
			want:  true,
		},
		{
			name: "11-nil Tasks field is safe, returns true with empty SuperPods",
			sJob: &SchedulerJob{
				SuperPods: map[string][]SuperNode{},
				SchedulerJobAttr: util.SchedulerJobAttr{
					NPUJob: &util.NPUJob{
						Tasks: map[api.TaskID]util.NPUTask{},
					},
				},
			},
			nodes: []*api.NodeInfo{},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.sJob.IsCachedSuperPodsValid(tt.nodes)
			if got != tt.want {
				t.Errorf("IsCachedSuperPodsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSetParameterPlaneUnhealthyTolerance tests that setParameterPlaneUnhealthyTolerance correctly
// populates NPUJob.ParameterPlaneUnhealthyTolerance from annotation, or unconditionally for
// zero/single-task jobs (NPUTaskNum <= 1).
// Effective for huawei.com/Ascend910 and huawei.com/npu resource types.
func TestSetParameterPlaneUnhealthyTolerance(t *testing.T) {
	tests := []struct {
		name        string
		reqNPUName  string
		annotation  map[string]string
		npuTaskNum  int
		npuJobNil   bool
		wantIgnored bool
	}{
		{
			name:        "01-Ascend910 multi-task annotation=ignore should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: util.ParameterPlaneUnhealthyToleranceIgnoreValue},
			npuTaskNum:  2,
			wantIgnored: true,
		},
		{
			name:        "02-Ascend910 multi-task annotation=no should set false",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: "no"},
			npuTaskNum:  2,
			wantIgnored: false,
		},
		{
			name:        "03-Ascend910 multi-task annotation missing should set false",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{},
			npuTaskNum:  2,
			wantIgnored: false,
		},
		{
			name:        "04-Ascend910 multi-task annotation nil should set false",
			reqNPUName:  util.NPU910CardName,
			annotation:  nil,
			npuTaskNum:  2,
			wantIgnored: false,
		},
		{
			name:        "05-Ascend910 multi-task invalid annotation should set false",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: "yes"},
			npuTaskNum:  2,
			wantIgnored: false,
		},
		{
			name:        "06-Ascend910 multi-task case-sensitive True should set false",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: "True"},
			npuTaskNum:  2,
			wantIgnored: false,
		},
		{
			name:        "07-huawei.com/npu multi-task annotation=ignore should set true",
			reqNPUName:  util.NPUCardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: util.ParameterPlaneUnhealthyToleranceIgnoreValue},
			npuTaskNum:  2,
			wantIgnored: true,
		},
		{
			name:        "08-huawei.com/npu multi-task annotation=no should set false",
			reqNPUName:  util.NPUCardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: "no"},
			npuTaskNum:  2,
			wantIgnored: false,
		},
		{
			name:        "09-Ascend310P multi-task annotation=ignore should keep false (not supported)",
			reqNPUName:  util.NPU310PCardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: util.ParameterPlaneUnhealthyToleranceIgnoreValue},
			npuTaskNum:  2,
			wantIgnored: false,
		},
		{
			name:        "10-NPUJob nil should not panic and keep false",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: util.ParameterPlaneUnhealthyToleranceIgnoreValue},
			npuTaskNum:  2,
			npuJobNil:   true,
			wantIgnored: false,
		},
		{
			name:        "11-Ascend910 multi-task annotation=ignore and other keys should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: util.ParameterPlaneUnhealthyToleranceIgnoreValue, "other-key": "val"},
			npuTaskNum:  2,
			wantIgnored: true,
		},
		{
			// NPUTaskNum <= 1 (无任务/单任务，无参数面) tolerates parameter plane unhealthy regardless of annotation.
			name:        "12-Ascend910 single-task (1) no annotation should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{},
			npuTaskNum:  1,
			wantIgnored: true,
		},
		{
			name:        "13-Ascend910 single-task (1) nil annotation should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  nil,
			npuTaskNum:  1,
			wantIgnored: true,
		},
		{
			name:        "14-Ascend910 single-task (1) annotation=no should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: "no"},
			npuTaskNum:  1,
			wantIgnored: true,
		},
		{
			name:        "15-Ascend910 single-task (1) invalid annotation should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: "yes"},
			npuTaskNum:  1,
			wantIgnored: true,
		},
		{
			name:        "16-Ascend910 single-task (1) annotation=ignore should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: util.ParameterPlaneUnhealthyToleranceIgnoreValue},
			npuTaskNum:  1,
			wantIgnored: true,
		},
		{
			name:        "17-huawei.com/npu single-task (1) no annotation should set true",
			reqNPUName:  util.NPUCardName,
			annotation:  map[string]string{},
			npuTaskNum:  1,
			wantIgnored: true,
		},
		{
			name:        "18-Ascend910 zero-task (0) no annotation should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{},
			npuTaskNum:  0,
			wantIgnored: true,
		},
		{
			name:        "19-Ascend910 zero-task (0) annotation=no should set true",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{util.ParameterPlaneUnhealthyToleranceAnnoKey: "no"},
			npuTaskNum:  0,
			wantIgnored: true,
		},
		{
			name:        "20-Ascend310P single-task (1) no annotation should keep false",
			reqNPUName:  util.NPU310PCardName,
			annotation:  map[string]string{},
			npuTaskNum:  1,
			wantIgnored: false,
		},
		{
			name:        "21-Ascend910 single-task (1) nil NPUJob should not panic",
			reqNPUName:  util.NPU910CardName,
			annotation:  map[string]string{},
			npuTaskNum:  1,
			npuJobNil:   true,
			wantIgnored: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sJob := &SchedulerJob{
				SchedulerJobAttr: util.SchedulerJobAttr{
					ComJob: util.ComJob{Annotation: tt.annotation},
				},
			}
			if !tt.npuJobNil {
				sJob.NPUJob = &util.NPUJob{ReqNPUName: tt.reqNPUName, NPUTaskNum: tt.npuTaskNum}
			}
			sJob.setParameterPlaneUnhealthyTolerance()
			got := false
			if sJob.NPUJob != nil {
				got = sJob.NPUJob.ParameterPlaneUnhealthyTolerance
			}
			if got != tt.wantIgnored {
				t.Errorf("setParameterPlaneUnhealthyTolerance() got=%v, want=%v", got, tt.wantIgnored)
			}
		})
	}
}

func TestSetScheduleMode(t *testing.T) {
	tests := []struct {
		name string
		ann  map[string]string
		want util.ScheduleMode
	}{
		{"absent annotation defaults soft", map[string]string{}, util.SoftScheduleMode},
		{"hard", map[string]string{util.ScheduleModeAnnoKey: "hard"}, util.HardScheduleMode},
		{"soft explicit", map[string]string{util.ScheduleModeAnnoKey: "soft"}, util.SoftScheduleMode},
		{"invalid value defaults soft", map[string]string{util.ScheduleModeAnnoKey: "weird"}, util.SoftScheduleMode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := &SchedulerJob{SchedulerJobAttr: util.SchedulerJobAttr{
				NPUJob: &util.NPUJob{},
				ComJob: util.ComJob{Annotation: tt.ann},
			}}
			job.setScheduleMode()
			if job.ScheduleMode != tt.want {
				t.Errorf("setScheduleMode() = %q, want %q", job.ScheduleMode, tt.want)
			}
		})
	}
}
