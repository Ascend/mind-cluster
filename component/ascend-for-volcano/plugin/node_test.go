/*
Copyright 2020-2022 Huawei Technologies Co., Ltd.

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
	"strings"
	"testing"
	"time"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/npu/affinity/chip/topo"

	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes/fake"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/test"
)

type nodeFields struct {
	Name       string
	Capability map[v1.ResourceName]float64
	Allocate   map[v1.ResourceName]float64
	Idle       map[v1.ResourceName]float64
	Annotation map[string]string
	Label      map[string]string
}

type checkNPUResourceStableArgs struct {
	vcJob SchedulerJob
}

type checkNPUResourceStableTest struct {
	name    string
	fields  nodeFields
	args    checkNPUResourceStableArgs
	wantErr bool
}

func buildVCheckNPUResourceStableTest() []checkNPUResourceStableTest {
	tJob := SchedulerJob{policyHandler: New(testPluginName),
		SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{ReqNPUName: util.NPU310PCardName}}}
	vJob := SchedulerJob{policyHandler: New(testPluginName),
		SchedulerJobAttr: util.SchedulerJobAttr{NPUJob: &util.NPUJob{ReqNPUName: util.AscendNPUCore}}}
	tests := []checkNPUResourceStableTest{
		{
			name:    "01-checkNPUResourceStable no annotation test",
			fields:  nodeFields{Name: "haha", Idle: map[v1.ResourceName]float64{testCardName: 1}, Annotation: nil},
			args:    checkNPUResourceStableArgs{vcJob: tJob},
			wantErr: true,
		},
		{
			name: "02-checkNPUResourceStable ok test.",
			fields: nodeFields{Name: "haha", Idle: map[v1.ResourceName]float64{util.NPU310PCardName: util.NPUHexKilo},
				Annotation: map[string]string{util.NPU310PCardName: "Ascend310P-0"},
				Capability: map[v1.ResourceName]float64{util.NPU310PCardName: util.NPUHexKilo},
			},
			args:    checkNPUResourceStableArgs{vcJob: tJob},
			wantErr: false,
		},
		{
			name: "03-checkNPUResourceStable vNPU ok test.",
			fields: nodeFields{Name: "haha", Idle: map[v1.ResourceName]float64{testCardName: 1},
				Annotation: map[string]string{testCardName: "haha"}},
			args:    checkNPUResourceStableArgs{vcJob: vJob},
			wantErr: false,
		},
	}
	return tests
}

func TestCheckNPUResourceStable(t *testing.T) {
	tests := buildVCheckNPUResourceStableTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := NPUNode{
				CommonNode: CommonNode{
					Name:       tt.fields.Name,
					Capability: tt.fields.Capability,
					Allocate:   tt.fields.Allocate,
					Idle:       tt.fields.Idle,
					Annotation: tt.fields.Annotation,
					Label:      tt.fields.Label,
				},
			}
			if err := n.checkNPUResourceStable(tt.args.vcJob); (err != nil) != tt.wantErr {
				t.Errorf("checkNPUResourceStable() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type nodePredicateArgs struct {
	taskInfo *api.TaskInfo
	nodeInfo *api.NodeInfo
}

type nodePredicateTest struct {
	name    string
	fields  fields
	args    nodePredicateArgs
	wantErr bool
}

func buildNodePredicateTest() []nodePredicateTest {
	tTasks := test.FakeNormalTestTasks(1)
	tNode := test.FakeNormalTestNode("haha")
	tests := []nodePredicateTest{
		{
			name:    "01-NodePredicate nil test.",
			fields:  fields{},
			args:    nodePredicateArgs{taskInfo: &api.TaskInfo{}, nodeInfo: nil},
			wantErr: true,
		},
		{
			name: "02-NodePredicate job not in test.",
			fields: fields{ScheduleEnv: ScheduleEnv{
				ClusterCache: ClusterCache{
					Jobs: map[api.JobID]SchedulerJob{"haha": {}},
				}}},
			args:    nodePredicateArgs{taskInfo: tTasks[0], nodeInfo: tNode},
			wantErr: false,
		},
		{
			name: "03-NodePredicate node not in test.",
			fields: fields{ScheduleEnv: ScheduleEnv{
				ClusterCache: ClusterCache{
					Jobs:  map[api.JobID]SchedulerJob{tTasks[0].Job: {policyHandler: New(PluginName)}},
					Nodes: map[string]NPUNode{"lala": {}}}}},
			args:    nodePredicateArgs{taskInfo: tTasks[0], nodeInfo: tNode},
			wantErr: false,
		},
		{
			name: "04-NodePredicate node not in test.",
			fields: fields{ScheduleEnv: ScheduleEnv{
				ClusterCache: ClusterCache{
					Jobs:  map[api.JobID]SchedulerJob{tTasks[0].Job: {policyHandler: New(PluginName)}},
					Nodes: map[string]NPUNode{"haha": {}}}}},
			args:    nodePredicateArgs{taskInfo: tTasks[0], nodeInfo: tNode},
			wantErr: true,
		},
		{
			name: "05-NodePredicate ok test.",
			fields: fields{ScheduleEnv: ScheduleEnv{
				ClusterCache: ClusterCache{
					Jobs:  map[api.JobID]SchedulerJob{tTasks[0].Job: {policyHandler: New(PluginName)}},
					Nodes: map[string]NPUNode{"haha": {}}}}},
			args:    nodePredicateArgs{taskInfo: tTasks[0], nodeInfo: tNode},
			wantErr: true,
		},
		{
			name: "06-NodePredicate UnHealthy Node test.",
			fields: fields{ScheduleEnv: ScheduleEnv{
				ClusterCache: ClusterCache{
					Jobs: map[api.JobID]SchedulerJob{tTasks[0].Job: {policyHandler: New(PluginName)}},
					Nodes: map[string]NPUNode{"haha": {
						CommonNode: CommonNode{
							Label:      map[string]string{util.NodeHealthyStatusKey: util.PreSeparateFaultCode},
							Annotation: map[string]string{util.NodeHealthyStatusKey: util.PreSeparateFaultCode},
						}}}}}},
			args:    nodePredicateArgs{taskInfo: tTasks[0], nodeInfo: tNode},
			wantErr: true,
		},
	}
	return tests
}

func TestSNodePredicate(t *testing.T) {
	tests := buildNodePredicateTest()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sHandle := &ScheduleHandler{
				NPUPlugins:  tt.fields.NPUPlugins,
				ScheduleEnv: tt.fields.ScheduleEnv,
			}
			tmpJob := sHandle.ScheduleEnv.Jobs["vcjob/pg0"]
			tmpJob.NPUJob = &util.NPUJob{}
			tmpJob.ReqNPUName = util.NPU910CardName
			if len(sHandle.ScheduleEnv.Jobs) != 0 {
				sHandle.ScheduleEnv.Jobs["vcjob/pg0"] = tmpJob
			}
			tt.args.taskInfo.Resreq = &api.Resource{}
			tt.args.taskInfo.Resreq.ScalarResources = make(map[v1.ResourceName]float64)
			tt.args.taskInfo.Resreq.ScalarResources[util.NPU910CardName] = util.NPUIndex10
			if err := sHandle.NodePredicate(tt.args.taskInfo, tt.args.nodeInfo); (err != nil) != tt.wantErr {
				t.Errorf("NodePredicate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRejectWholeCardOnSoftShareNode(t *testing.T) {
	task := test.FakeTaskWithResReq("task1", util.NPU910CardName, util.NPUIndex1)
	softShareJob := SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{
				Label:      map[string]string{util.SchedulerSoftShareDevPolicyKey: util.SoftShareDevPolicyFixedShare},
				Annotation: map[string]string{util.SchedulePolicyAnnoKey: util.Chip1ShareShareDev},
			},
		},
	}
	wholeCardJob := SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{Annotation: map[string]string{util.SchedulePolicyAnnoKey: "whole-card-policy"}},
		},
	}
	// annotation chip1-softShareDev but missing the soft-share policy label is
	// still treated as a whole-card task.
	annotationOnlyJob := SchedulerJob{
		SchedulerJobAttr: util.SchedulerJobAttr{
			ComJob: util.ComJob{Annotation: map[string]string{util.SchedulePolicyAnnoKey: util.Chip1ShareShareDev}},
		},
	}
	noAnnotationJob := SchedulerJob{}

	tests := []struct {
		name    string
		job     SchedulerJob
		task    *api.TaskInfo
		node    NPUNode
		wantErr bool
	}{
		{
			name: "01-node without soft share label is allowed",
			job:  wholeCardJob, task: task,
			node:    NPUNode{CommonNode: CommonNode{Name: "node1", Label: map[string]string{}}},
			wantErr: false,
		},
		{
			name: "02-node with soft share label false is allowed",
			job:  wholeCardJob, task: task,
			node: NPUNode{CommonNode: CommonNode{
				Name:  "node1",
				Label: map[string]string{util.SchedulerSoftShareDevEnableNodeLabel: "false"},
			}},
			wantErr: false,
		},
		{
			name: "03-soft share node allows soft share task",
			job:  softShareJob, task: task,
			node: NPUNode{CommonNode: CommonNode{
				Name:  "node1",
				Label: map[string]string{util.SchedulerSoftShareDevEnableNodeLabel: "true"},
			}},
			wantErr: false,
		},
		{
			name: "04-soft share node rejects whole-card task",
			job:  wholeCardJob, task: task,
			node: NPUNode{CommonNode: CommonNode{
				Name:  "node1",
				Label: map[string]string{util.SchedulerSoftShareDevEnableNodeLabel: "true"},
			}},
			wantErr: true,
		},
		{
			name: "05-soft share node rejects task without schedule policy",
			job:  noAnnotationJob, task: task,
			node: NPUNode{CommonNode: CommonNode{
				Name:  "node1",
				Label: map[string]string{util.SchedulerSoftShareDevEnableNodeLabel: "true"},
			}},
			wantErr: true,
		},
		{
			name: "06-soft share node rejects task missing policy label",
			job:  annotationOnlyJob, task: task,
			node: NPUNode{CommonNode: CommonNode{
				Name:  "node1",
				Label: map[string]string{util.SchedulerSoftShareDevEnableNodeLabel: "true"},
			}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.job.rejectWholeCardOnSoftShareNode(tt.task, tt.node)
			if (err != nil) != tt.wantErr {
				t.Errorf("rejectWholeCardOnSoftShareNode() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type nPUNodeGetNewNPUNodeAnnotationTest struct {
	name            string
	usedTop         []int
	resourceName    string
	resourceNamePre string
	npuNode         *NPUNode
	want            string
	wantErr         bool
}

func buildNPUNodeGetNewNPUNodeAnnotationTest() []nPUNodeGetNewNPUNodeAnnotationTest {
	return []nPUNodeGetNewNPUNodeAnnotationTest{
		{
			name:    "01-GetNewNPUNodeAnnotation return error when npuNode is nil",
			npuNode: nil,
			wantErr: true,
		},
		{
			name:            "02-GetNewNPUNodeAnnotation return error when npuNode annotation is empty",
			npuNode:         &NPUNode{},
			usedTop:         []int{0},
			resourceName:    util.Ascend910,
			resourceNamePre: util.NPU910CardNamePre,
			wantErr:         true,
		},
		{
			name: "03-GetNewNPUNodeAnnotation return empty when npuNode annotation is empty",
			npuNode: &NPUNode{CommonNode: CommonNode{
				Annotation: map[string]string{util.Ascend910: ""}}},
			usedTop:         []int{0},
			resourceName:    util.Ascend910,
			resourceNamePre: util.NPU910CardNamePre,
			want:            "",
			wantErr:         false,
		},
		{
			name: "04-GetNewNPUNodeAnnotation return error when string to int error",
			npuNode: &NPUNode{CommonNode: CommonNode{
				Annotation: map[string]string{util.Ascend910: "Ascend910-s"}}},
			usedTop:         []int{0},
			resourceName:    util.Ascend910,
			resourceNamePre: util.NPU910CardNamePre,
			want:            "",
			wantErr:         true,
		},
		{
			name: "05-GetNewNPUNodeAnnotation return Ascend910-1 when get npu node annotation",
			npuNode: &NPUNode{CommonNode: CommonNode{
				Annotation: map[string]string{util.Ascend910: "Ascend910-0,Ascend910-1"}}},
			usedTop:         []int{0},
			resourceName:    util.Ascend910,
			resourceNamePre: util.NPU910CardNamePre,
			want:            "Ascend910-1",
			wantErr:         false,
		},
	}
}

type updateNPUNodeDeviceInfosTest struct {
	name string
	node NPUNode
	data k8s.NodeDeviceInfoWithID
}

func buildUpdateNPUNodeDeviceInfosTest() []updateNPUNodeDeviceInfosTest {
	return []updateNPUNodeDeviceInfosTest{
		{
			name: "01 force update by device info cm",
			node: NPUNode{CommonNode: CommonNode{devInfoUpdateTime: 0, Annotation: map[string]string{}}},
			data: k8s.NodeDeviceInfoWithID{NodeDeviceInfo: k8s.NodeDeviceInfo{UpdateTime: time.Now().Unix(),
				DeviceList: k8s.FakeDeviceList(),
			}},
		},
		{
			name: "02 update by device info cm and volcano cache",
			node: NPUNode{CommonNode: CommonNode{
				Idle:              map[v1.ResourceName]float64{util.NPU910CardName: util.NPUHexKilo},
				devInfoUpdateTime: time.Now().Unix(),
				Annotation:        map[string]string{util.NPU910CardName: "Ascend910-0"}}},
			data: k8s.NodeDeviceInfoWithID{NodeDeviceInfo: k8s.NodeDeviceInfo{UpdateTime: time.Now().Unix() +
				util.NPUIndex3, DeviceList: k8s.FakeDeviceList(),
			}},
		},
	}
}

func TestSyncAnnotation(t *testing.T) {
	t.Run("test syncAnnotation, node unhealth", func(t *testing.T) {
		cNode := NPUNode{CommonNode: CommonNode{}}
		nodeNew := &api.NodeInfo{
			Node: &v1.Node{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						util.NodeHealthyStatusKey: util.NodeUnHealthy,
					},
				},
			},
		}
		nodeInfo := k8s.NodeDNodeInfo{
			FaultDevList: []k8s.FaultDevList{
				{
					FaultCode:  []string{"test_code"},
					FaultLevel: "test_level",
				},
			},
		}
		switchInfo := k8s.SwitchFaultInfo{
			FaultCode:  []string{"test_code"},
			FaultLevel: "test_level",
		}
		cNode.syncAnnotation(nodeNew, nodeInfo, switchInfo)
		if len(nodeNew.Node.Annotations)+1 != len(cNode.Annotation) {
			t.Errorf("syncAnnotation is not equal")
		}
		if len(cNode.SwitchFaultCode) != len(switchInfo.FaultCode) || cNode.SwitchFaultLevel != switchInfo.FaultLevel {
			t.Errorf("syncswitchInfo is not equal")
		}
		if len(cNode.NodeFaultList) != len(nodeInfo.FaultDevList) {
			t.Errorf("syncnodeInfo is not equal")
		}
	})
	t.Run("test syncAnnotation, stale topology not carried from last session", func(t *testing.T) {
		cNode := NPUNode{CommonNode: CommonNode{Annotation: map[string]string{
			util.TopologyAnnoKey: "last-session-topology",
			util.NPU910CardName:  "Ascend910-0",
			"volcano-npu-cache":  "some-cache",
		}}}
		nodeNew := &api.NodeInfo{
			Node: &v1.Node{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{}}},
		}
		cNode.syncAnnotation(nodeNew, k8s.NodeDNodeInfo{}, k8s.SwitchFaultInfo{})
		if _, exist := cNode.Annotation[util.TopologyAnnoKey]; exist {
			t.Errorf("stale topology annotation %q should not be carried from last session, "+
				"got %q", util.TopologyAnnoKey, cNode.Annotation[util.TopologyAnnoKey])
		}
		if _, exist := cNode.Annotation[util.NPU910CardName]; !exist {
			t.Errorf("device annotation %q should be carried from last session, got %#v",
				util.NPU910CardName, cNode.Annotation)
		}
		if _, exist := cNode.Annotation["volcano-npu-cache"]; exist {
			t.Errorf("non-huawei cache annotation should be dropped, got %#v", cNode.Annotation)
		}
	})
	t.Run("test syncAnnotation, topology from node annotations", func(t *testing.T) {
		cNode := NPUNode{CommonNode: CommonNode{Annotation: map[string]string{}}}
		nodeNew := &api.NodeInfo{
			Node: &v1.Node{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{
				util.TopologyAnnoKey: "topology-from-node",
			}}},
		}
		cNode.syncAnnotation(nodeNew, k8s.NodeDNodeInfo{}, k8s.SwitchFaultInfo{})
		if got := cNode.Annotation[util.TopologyAnnoKey]; got != "topology-from-node" {
			t.Errorf("topology annotation should come from node annotations, got %q", got)
		}
	})
	t.Run("test syncAnnotation, node healthy by noded", func(t *testing.T) {
		cNode := NPUNode{CommonNode: CommonNode{Annotation: map[string]string{}}}
		nodeNew := &api.NodeInfo{
			Node: &v1.Node{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{}}},
		}
		cNode.syncAnnotation(nodeNew, k8s.NodeDNodeInfo{}, k8s.SwitchFaultInfo{})
		if got := cNode.Annotation[util.NodeHealthyStatusKey]; got != util.NodeHealthyByNodeD {
			t.Errorf("node healthy status should default to %q, got %q", util.NodeHealthyByNodeD, got)
		}
	})
	t.Run("test syncAnnotation, last session keeps only exact npu card keys", func(t *testing.T) {
		cNode := NPUNode{CommonNode: CommonNode{Annotation: map[string]string{
			util.NPU910CardName:       "Ascend910-0",
			util.NPU310CardName:       "Ascend310-0",
			util.NPU310PCardName:      "Ascend310P-0",
			util.NPUCardName:          "Ascend-0",
			util.Ascend910bName:       "Ascend910b-0", // not in the 4-card list -> dropped
			util.TopologyAnnoKey:      "last-session-topology",
			"huawei.com/Ascend910-2c": "virtual-device", // prefix matches but not exact -> dropped
			"volcano-npu-cache":       "some-cache",
		}}}
		nodeNew := &api.NodeInfo{
			Node: &v1.Node{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{}}},
		}
		cNode.syncAnnotation(nodeNew, k8s.NodeDNodeInfo{}, k8s.SwitchFaultInfo{})
		for _, keep := range []string{util.NPU910CardName, util.NPU310CardName, util.NPU310PCardName, util.NPUCardName} {
			if _, exist := cNode.Annotation[keep]; !exist {
				t.Errorf("card annotation %q should be carried from last session, got %#v", keep, cNode.Annotation)
			}
		}
		for _, drop := range []string{util.Ascend910bName, util.TopologyAnnoKey, "huawei.com/Ascend910-2c", "volcano-npu-cache"} {
			if _, exist := cNode.Annotation[drop]; exist {
				t.Errorf("annotation %q should be dropped, got %#v", drop, cNode.Annotation)
			}
		}
	})
	t.Run("test syncAnnotation, device info health annotations carried from last session", func(t *testing.T) {
		// The device info CM is merged into the annotation map only when its
		// UpdateTime advances; the health lists must therefore survive the
		// per-session reset, otherwise a stable node (for example all cards
		// network-unhealthy and nothing newly scheduled) loses them and
		// distributed jobs fail with "don't have resource<...>".
		cNode := NPUNode{CommonNode: CommonNode{Annotation: map[string]string{
			util.NPU910CardName:                               "Ascend910-0",
			util.NPU910CardName + util.NPUUnhealthySuffix:     "Ascend910-1",
			util.NPU910CardName + util.NPUNetworkUnhealthy:    "Ascend910-2",
			util.NPU910CardName + util.DeviceFaultCmKeySuffix: "[]",
			util.NPU910CardName + util.RecoveringSuffix:       "Ascend910-3",
			util.TopologyAnnoKey:                              "last-session-topology",
		}}}
		nodeNew := &api.NodeInfo{
			Node: &v1.Node{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{}}},
		}
		cNode.syncAnnotation(nodeNew, k8s.NodeDNodeInfo{}, k8s.SwitchFaultInfo{})
		for _, keep := range []string{
			util.NPU910CardName,
			util.NPU910CardName + util.NPUUnhealthySuffix,
			util.NPU910CardName + util.NPUNetworkUnhealthy,
			util.NPU910CardName + util.DeviceFaultCmKeySuffix,
			util.NPU910CardName + util.RecoveringSuffix,
		} {
			if _, exist := cNode.Annotation[keep]; !exist {
				t.Errorf("device info annotation %q should be carried from last session, got %#v",
					keep, cNode.Annotation)
			}
		}
		if _, exist := cNode.Annotation[util.TopologyAnnoKey]; exist {
			t.Errorf("stale topology annotation should still be dropped, got %#v", cNode.Annotation)
		}
	})
}

func TestUpdateNPUNodeDeviceInfos(t *testing.T) {
	for _, tt := range buildUpdateNPUNodeDeviceInfosTest() {
		t.Run(tt.name, func(t *testing.T) {
			tt.node.updateNPUNodeDeviceInfos(tt.data)
		})
	}
}

func TestDeviceInfoHealthAnnotationsSurviveUnchangedCm(t *testing.T) {
	// Regression: on a stable node the device info CM keeps the same UpdateTime,
	// so updateNPUNodeDeviceInfos skips the merge. The health lists must still be
	// visible after the per-session annotation rebuild, otherwise distributed
	// jobs fail with "don't have resource<huawei.com/Ascend910-NetworkUnhealthy>".
	const updateTime = int64(100)
	cNode := NPUNode{CommonNode: CommonNode{
		devInfoUpdateTime: updateTime,
		Annotation: map[string]string{
			util.NPU910CardName:                            "Ascend910-0",
			util.NPU910CardName + util.NPUNetworkUnhealthy: "Ascend910-0",
		},
	}}
	cNode.syncAnnotation(&api.NodeInfo{
		Node: &v1.Node{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{}}},
	}, k8s.NodeDNodeInfo{}, k8s.SwitchFaultInfo{})
	cNode.updateNPUNodeDeviceInfos(k8s.NodeDeviceInfoWithID{
		NodeDeviceInfo: k8s.NodeDeviceInfo{UpdateTime: updateTime, DeviceList: map[string]string{}},
	})
	got, exist := cNode.Annotation[util.NPU910CardName+util.NPUNetworkUnhealthy]
	if !exist || got != "Ascend910-0" {
		t.Fatalf("network-unhealthy annotation lost after an unchanged device info CM: %#v", cNode.Annotation)
	}
}

type getNeedInitNodeListTest struct {
	name    string
	ssn     *framework.Session
	sHandle *ScheduleHandler
	want    []*api.NodeInfo
}

func buildGetNeedInitNodeListTest() []getNeedInitNodeListTest {
	// Prepare v1.Node objects for testing
	readyNode := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "node-ready"},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{Type: v1.NodeReady, Status: v1.ConditionTrue},
			},
		},
	}
	notReadyNode := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "node-notready"},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{Type: v1.NodeReady, Status: v1.ConditionFalse},
			},
		},
	}
	readyNode2 := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "node-ready2"},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{Type: v1.NodeReady, Status: v1.ConditionTrue},
			},
		},
	}

	// Build informer with pre-populated indexer for tests that need kubeClient
	fakeClient := fake.NewSimpleClientset()
	informerFactory := informers.NewSharedInformerFactory(fakeClient, 0)
	indexer := informerFactory.Core().V1().Nodes().Informer().GetIndexer()
	indexer.Add(readyNode)
	indexer.Add(notReadyNode)
	// node-ready2 is deliberately NOT added to the indexer (simulates deleted node)

	readyNodeForSsn := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "node-both"},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{Type: v1.NodeReady, Status: v1.ConditionTrue},
			},
		},
	}
	notReadyNodeForSsn := &v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "node-ssn-notready"},
		Status: v1.NodeStatus{
			Conditions: []v1.NodeCondition{
				{Type: v1.NodeReady, Status: v1.ConditionFalse},
			},
		},
	}

	// Session with mixed nodes (for mixed scenario test)
	ssnWithMixed := &framework.Session{
		NodeList: []*api.NodeInfo{
			api.NewNodeInfo(readyNodeForSsn),    // ready → included
			api.NewNodeInfo(notReadyNodeForSsn), // not ready → skipped
		},
		Nodes: map[string]*api.NodeInfo{
			"node-both":         api.NewNodeInfo(readyNodeForSsn),
			"node-ssn-notready": api.NewNodeInfo(notReadyNodeForSsn),
		},
	}

	return []getNeedInitNodeListTest{
		{
			name:    "01-sHandle is nil, return ssn.NodeList(nil)",
			ssn:     &framework.Session{},
			sHandle: nil,
			want:    nil,
		},
		{
			name: "02-KubeClient is nil, return ssn.NodeList directly",
			ssn: &framework.Session{
				NodeList: []*api.NodeInfo{api.NewNodeInfo(readyNode)},
			},
			sHandle: &ScheduleHandler{},
			want:    []*api.NodeInfo{api.NewNodeInfo(readyNode)},
		},
		{
			name: "03-KubeClient set, empty Nodes and empty NodeList, return empty",
			ssn:  &framework.Session{},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{}
				return sh
			}(),
			want: []*api.NodeInfo{},
		},
		{
			name: "04-node deleted from cluster, not in informer indexer, skipped",
			ssn:  &framework.Session{},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{"node-deleted": {}}
				return sh
			}(),
			want: []*api.NodeInfo{},
		},
		{
			name: "05-node not in ssn, found in informer and ready, recovered from informer",
			ssn:  &framework.Session{},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{"node-ready": {}}
				return sh
			}(),
			want: []*api.NodeInfo{api.NewNodeInfo(readyNode)},
		},
		{
			name: "06-node not in ssn, found in informer but NotReady, skipped",
			ssn:  &framework.Session{},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{"node-notready": {}}
				return sh
			}(),
			want: []*api.NodeInfo{},
		},
		{
			name: "07-node not in ssn and not in informer, skipped as deleted",
			ssn:  &framework.Session{},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{"node-deleted": {}}
				return sh
			}(),
			want: []*api.NodeInfo{},
		},
		{
			name: "08-node in ssn.NodeList and ready, included",
			ssn: &framework.Session{
				NodeList: []*api.NodeInfo{api.NewNodeInfo(readyNode2)},
			},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{}
				return sh
			}(),
			want: []*api.NodeInfo{api.NewNodeInfo(readyNode2)},
		},
		{
			name: "09-node in ssn.NodeList but NotReady, skipped",
			ssn: &framework.Session{
				NodeList: []*api.NodeInfo{api.NewNodeInfo(notReadyNodeForSsn)},
			},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{}
				return sh
			}(),
			want: []*api.NodeInfo{},
		},
		{
			name: "10-node in both sHandle.Nodes and ssn, present in ssn.NodeList and ready, included by second loop",
			ssn: &framework.Session{
				NodeList: []*api.NodeInfo{api.NewNodeInfo(readyNodeForSsn)},
				Nodes:    map[string]*api.NodeInfo{"node-both": api.NewNodeInfo(readyNodeForSsn)},
			},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{"node-both": {}}
				return sh
			}(),
			want: []*api.NodeInfo{api.NewNodeInfo(readyNodeForSsn)},
		},
		{
			name: "11-mixed: nodes recovered from informer + ready nodes from ssn.NodeList",
			ssn:  ssnWithMixed,
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{
					"node-ready":    {}, // ready, in informer, NOT in ssn → recovered
					"node-notready": {}, // not ready → skipped
					"node-deleted":  {}, // not in informer → skipped
					"node-both":     {}, // in ssn → handled by second loop
				}
				return sh
			}(),
			want: []*api.NodeInfo{
				api.NewNodeInfo(readyNode),       // node-ready from informer
				api.NewNodeInfo(readyNodeForSsn), // node-both from ssn.NodeList
			},
		},
		{
			name: "12-node in ssn.Nodes but NOT in ssn.NodeList, skipped by both loops",
			ssn: &framework.Session{
				NodeList: nil,
				Nodes:    map[string]*api.NodeInfo{"node-both": api.NewNodeInfo(readyNodeForSsn)},
			},
			sHandle: func() *ScheduleHandler {
				sh := &ScheduleHandler{}
				sh.FrameAttr.KubeClient = fakeClient
				sh.FrameAttr.informerFactory = informerFactory
				sh.Nodes = map[string]NPUNode{"node-both": {}}
				return sh
			}(),
			want: []*api.NodeInfo{},
		},
	}
}

func TestGetNeedInitNodeList(t *testing.T) {
	for _, tt := range buildGetNeedInitNodeListTest() {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.sHandle.getNeedInitNodeList(tt.ssn); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getNeedInitNodeList() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateNPUNodeDpuInfos(t *testing.T) {
	t.Run("01-skip when dpu info update time is zero", func(t *testing.T) {
		node := &NPUNode{CommonNode: CommonNode{Annotation: map[string]string{}}}
		node.updateNPUNodeDpuInfos(k8s.DpuInfoWithNode{})
		if _, ok := node.Annotation[util.DpuInfoAnnoKey]; ok {
			t.Errorf("updateNPUNodeDpuInfos() should not set annotation when update time is zero")
		}
	})

	t.Run("02-set dpu info annotation when update time is valid", func(t *testing.T) {
		node := &NPUNode{CommonNode: CommonNode{Annotation: map[string]string{}}}
		dpuInfo := k8s.DpuInfoWithNode{
			DpuInfoCfg: k8s.DpuInfoCfg{
				DPUInfo: k8s.DPUInfoBody{
					DPUList: []k8s.DPUItem{{HcaName: "mlx5_0"}},
				},
				UpdateTime: 1234567890,
			},
		}
		node.updateNPUNodeDpuInfos(dpuInfo)
		dpuData, ok := node.Annotation[util.DpuInfoAnnoKey]
		if !ok {
			t.Errorf("updateNPUNodeDpuInfos() should set dpu info annotation")
		}
		if len(dpuData) == 0 {
			t.Errorf("updateNPUNodeDpuInfos() annotation should not be empty")
		}
	})

	t.Run("03-init annotation map when nil", func(t *testing.T) {
		node := &NPUNode{CommonNode: CommonNode{Annotation: nil}}
		node.updateNPUNodeDpuInfos(k8s.DpuInfoWithNode{
			DpuInfoCfg: k8s.DpuInfoCfg{UpdateTime: 100},
		})
		if node.Annotation == nil {
			t.Errorf("updateNPUNodeDpuInfos() should init annotation map")
		}
		if _, ok := node.Annotation[util.DpuInfoAnnoKey]; !ok {
			t.Errorf("updateNPUNodeDpuInfos() should set dpu info key")
		}
	})

	t.Run("04-rewrite even when the update time repeats or regresses", func(t *testing.T) {
		node := &NPUNode{CommonNode: CommonNode{Annotation: map[string]string{
			util.DpuInfoAnnoKey: "stale"}}}
		node.updateNPUNodeDpuInfos(k8s.DpuInfoWithNode{
			DpuInfoCfg: k8s.DpuInfoCfg{UpdateTime: 200}})
		if got := node.Annotation[util.DpuInfoAnnoKey]; got == "stale" || got == "" {
			t.Errorf("updateNPUNodeDpuInfos() skipped rewrite on repeated update time: %q", got)
		}
		node.updateNPUNodeDpuInfos(k8s.DpuInfoWithNode{
			DpuInfoCfg: k8s.DpuInfoCfg{UpdateTime: 100}})
		if got := node.Annotation[util.DpuInfoAnnoKey]; got == "stale" || got == "" {
			t.Errorf("updateNPUNodeDpuInfos() skipped rewrite on regressed update time: %q", got)
		}
	})

	t.Run("05-refresh annotation when the update time advances", func(t *testing.T) {
		node := &NPUNode{CommonNode: CommonNode{Annotation: map[string]string{
			util.DpuInfoAnnoKey: "old"}}}
		node.updateNPUNodeDpuInfos(k8s.DpuInfoWithNode{
			DpuInfoCfg: k8s.DpuInfoCfg{UpdateTime: 200}})
		if got := node.Annotation[util.DpuInfoAnnoKey]; got == "old" || got == "" {
			t.Errorf("annotation not refreshed on newer update: %q", got)
		}
	})
}

const nested16TopoAnno = "[[[0,1],[2,3],[4,5],[6,7]],[[8,9],[10,11],[12,13],[14,15]]]"

func TestGetNPUCapacity(t *testing.T) {
	node910 := &api.NodeInfo{
		Capacity: &api.Resource{ScalarResources: map[v1.ResourceName]float64{
			v1.ResourceName(util.HwPreName + util.Ascend910): 8000,
		}},
	}
	if got := getNPUCapacity(node910); got != 8 {
		t.Errorf("getNPUCapacity(910) = %d, want 8", got)
	}

	nodeElastic := &api.NodeInfo{
		Capacity: &api.Resource{ScalarResources: map[v1.ResourceName]float64{
			v1.ResourceName(util.NPUCardName): 4000,
		}},
	}
	if got := getNPUCapacity(nodeElastic); got != 4 {
		t.Errorf("getNPUCapacity(elastic) = %d, want 4", got)
	}

	nodeEmpty := &api.NodeInfo{Capacity: &api.Resource{}}
	if got := getNPUCapacity(nodeEmpty); got != 0 {
		t.Errorf("getNPUCapacity(empty) = %d, want 0", got)
	}
}

func TestCardAnnoNpuPre(t *testing.T) {
	tests := []struct {
		key     string
		wantPre string
		wantOK  bool
	}{
		{"huawei.com/Ascend910-Unhealthy", util.NPU910CardNamePre, true},
		{"huawei.com/Ascend910b-NetworkUnhealthy", util.NPU910CardNamePre, true},
		{"huawei.com/Ascend310P-Unhealthy", util.NPU310PCardNamePre, true},
		{"huawei.com/Ascend310-NetworkUnhealthy", util.NPU310CardNamePre, true},
		{"huawei.com/npu-Unhealthy", util.NPUCardNamePre, true},
		{"huawei.com/unknown-key", "", false},
		{"totally-unrelated", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			pre, ok := cardAnnoNpuPre(tt.key)
			if pre != tt.wantPre || ok != tt.wantOK {
				t.Errorf("cardAnnoNpuPre(%q) = (%q, %v), want (%q, %v)", tt.key, pre, ok, tt.wantPre, tt.wantOK)
			}
		})
	}
}

func TestParseChipTopology(t *testing.T) {
	// no topology annotation and no capacity -> BuildFlatTopology(0)="" ->
	// ParseTopology returns nil -> ChipTopo stays nil, method must not panic.
	n := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{}}}
	n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
	if n.NPUChipTopo() != nil {
		t.Errorf("no-annotation ParseChipTopology should leave ChipTopo nil, got %v", n.NPUChipTopo())
	}

	// explicit topo annotation -> real tree built, Raw preserved
	n2 := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{
		util.TopologyAnnoKey: nested16TopoAnno,
	}}}
	n2.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
	if n2.NPUChipTopo() == nil {
		t.Fatal("explicit topo annotation should build a tree")
	}
	if n2.NPUChipTopo().Raw != nested16TopoAnno {
		t.Errorf("Raw = %q, want %q", n2.NPUChipTopo().Raw, nested16TopoAnno)
	}
	if got := n2.NPUChipTopo().MaxChipID(); got != 15 {
		t.Errorf("MaxChipID = %d, want 15", got)
	}
}

func TestParseChipTopologyKeepsTreeForOutOfTreeCards(t *testing.T) {
	// A stale annotation or pod referencing a card id outside the built tree
	// must not invalidate the tree: out-of-tree ids are ignored by Init.
	t.Run("annotation-declared-topology", func(t *testing.T) {
		n := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{
			util.TopologyAnnoKey: "[0,1,2,3]",
			util.HwPreName + util.Ascend910 + util.NPUUnhealthySuffix: "Ascend910-9",
		}}}
		n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
		if n.NPUChipTopo() == nil {
			t.Fatal("out-of-tree referenced card must not clear the tree")
		}
		if got := n.NPUChipTopo().MaxChipID(); got != 3 {
			t.Errorf("MaxChipID = %d, want 3", got)
		}
		if got := n.NPUChipTopo().CountUsable(false); got != 4 {
			t.Errorf("CountUsable(false) = %d, want 4 (card 9 is outside the tree)", got)
		}
	})

	t.Run("pruned-topology", func(t *testing.T) {
		// topology declares 16 chips, base-device-infos keeps 0..7, and a stale
		// annotation references card 9: the pruned tree must survive.
		n := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{
			util.TopologyAnnoKey: nested16TopoAnno,
			util.HwPreName + util.Ascend910 + util.NPUUnhealthySuffix: "Ascend910-9",
		}}}
		n.BaseDeviceInfo = `{"Ascend910-0":{},"Ascend910-1":{},"Ascend910-2":{},"Ascend910-3":{},` +
			`"Ascend910-4":{},"Ascend910-5":{},"Ascend910-6":{},"Ascend910-7":{}}`
		n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
		if n.NPUChipTopo() == nil {
			t.Fatal("referenced card outside the pruned tree must not clear the tree")
		}
		if got := n.NPUChipTopo().MaxChipID(); got != 7 {
			t.Errorf("MaxChipID = %d, want 7", got)
		}
		if got := n.NPUChipTopo().CountUsable(false); got != 8 {
			t.Errorf("CountUsable(false) = %d, want 8", got)
		}
	})
}

func TestParseChipTopologyFallbackCount(t *testing.T) {
	// Flat fallback without a topology annotation is sized to the greater of
	// the node's npu capacity and highest physically-existing card id + 1 from
	// base-device-infos, so the built tree covers every physical card.

	t.Run("capacity-alone-no-annotation", func(t *testing.T) {
		// no base-device-info -> count follows capacity only
		n := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{}}}
		n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{ScalarResources: map[v1.ResourceName]float64{
			v1.ResourceName(util.HwPreName + util.Ascend910): 8000,
		}}})
		if n.NPUChipTopo() == nil {
			t.Fatal("capacity-only fallback should build a tree")
		}
		if got := n.NPUChipTopo().MaxChipID(); got != 7 {
			t.Errorf("MaxChipID = %d, want 7", got)
		}
	})

	t.Run("base-device-info-covers-beyond-capacity", func(t *testing.T) {
		// physical card 9 exists while capacity says 8 cards -> fallback grows
		// to cover 0..9 and the stale unhealthy mark on card 9 is carved out
		n := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{
			util.HwPreName + util.Ascend910 + util.NPUUnhealthySuffix: "Ascend910-9",
		}}}
		n.BaseDeviceInfo = `{"Ascend910-0":{},"Ascend910-1":{},"Ascend910-2":{},"Ascend910-3":{},` +
			`"Ascend910-4":{},"Ascend910-5":{},"Ascend910-6":{},"Ascend910-7":{},` +
			`"Ascend910-8":{},"Ascend910-9":{}}`
		n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{ScalarResources: map[v1.ResourceName]float64{
			v1.ResourceName(util.HwPreName + util.Ascend910): 8000,
		}}})
		if n.NPUChipTopo() == nil {
			t.Fatal("base-device-info-covered fallback should build a tree")
		}
		if got := n.NPUChipTopo().MaxChipID(); got != 9 {
			t.Errorf("MaxChipID = %d, want 9", got)
		}
		if got := n.NPUChipTopo().CountUsable(false); got != 9 {
			t.Errorf("CountUsable(false) = %d, want 9 (card 9 is unhealthy)", got)
		}
	})

	t.Run("base-device-info-only-no-capacity", func(t *testing.T) {
		// no capacity at all but physical card 5 exists -> still a tree
		n := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{
			util.HwPreName + util.Ascend910 + util.NPUNetworkUnhealthy: "Ascend910-5",
		}}}
		n.BaseDeviceInfo = `{"Ascend910-5":{}}`
		n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
		if n.NPUChipTopo() == nil {
			t.Fatal("base-device-info-only fallback should build a tree")
		}
		if got := n.NPUChipTopo().MaxChipID(); got != 5 {
			t.Errorf("MaxChipID = %d, want 5", got)
		}
	})

	t.Run("card-zero-in-base-device-info-builds-one-card", func(t *testing.T) {
		// physical card 0 with no capacity -> count = max(0, 0+1) = 1
		n := &NPUNode{CommonNode: CommonNode{Name: "n", Annotation: map[string]string{
			util.HwPreName + util.Ascend910 + util.NPUUnhealthySuffix: "Ascend910-0",
		}}}
		n.BaseDeviceInfo = `{"Ascend910-0":{}}`
		n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
		if n.NPUChipTopo() == nil {
			t.Fatal("card-0 base-device-info should build a one-card tree")
		}
		if got := n.NPUChipTopo().MaxChipID(); got != 0 {
			t.Errorf("MaxChipID = %d, want 0", got)
		}
		if got := n.NPUChipTopo().CountUsable(false); got != 0 {
			t.Errorf("CountUsable(false) = %d, want 0 (only card is unhealthy)", got)
		}
	})
}

func TestParseChipTopologyCarvesFaults(t *testing.T) {
	// faulty-annotation cards (0,1) are excluded from the built tree's usable
	// pool, which the subsequent scheduling reads through SelectChips.
	n := &NPUNode{CommonNode: CommonNode{
		Name: "n",
		Annotation: map[string]string{
			util.TopologyAnnoKey: topo.BuildFlatTopology(8),
			util.HwPreName + util.Ascend910 + util.NPUUnhealthySuffix: "Ascend910-0,Ascend910-1",
		},
	}}
	n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
	if n.NPUChipTopo() == nil {
		t.Fatal("ParseChipTopology should build a tree")
	}
	got := n.NPUChipTopo().SelectChips(&util.Request{ReqNum: 6, Mode: util.SoftScheduleMode})
	want := []int{2, 3, 4, 5, 6, 7}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("selection with faulty 0,1 = %v, want %v", got, want)
	}
}

func TestParseChipTopologyPrunesGhostChips(t *testing.T) {
	// The topology declares 16 chips but the node physically owns only cards
	// 0..7 (base-device-infos): the extra leaves must be pruned so ghosts can
	// never be selected or written back into pod annotations.
	n := &NPUNode{CommonNode: CommonNode{
		Name: "n",
		Annotation: map[string]string{
			util.TopologyAnnoKey: nested16TopoAnno,
		},
	}}
	n.BaseDeviceInfo = `{"Ascend910-0":{},"Ascend910-1":{},"Ascend910-2":{},"Ascend910-3":{},` +
		`"Ascend910-4":{},"Ascend910-5":{},"Ascend910-6":{},"Ascend910-7":{}}`
	n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
	if n.NPUChipTopo() == nil {
		t.Fatal("ParseChipTopology with existing cards should build a pruned tree")
	}
	if n.NPUChipTopo().Raw != nested16TopoAnno {
		t.Errorf("Raw = %q, want %q", n.NPUChipTopo().Raw, nested16TopoAnno)
	}
	if got := n.NPUChipTopo().MaxChipID(); got != 7 {
		t.Errorf("MaxChipID = %d, want 7 (ghost chips 8..15 pruned)", got)
	}
	got := n.NPUChipTopo().SelectChips(&util.Request{ReqNum: 8, Mode: util.SoftScheduleMode})
	if len(got) != 8 {
		t.Fatalf("SelectChips(8) = %v, want 8 ids", got)
	}
	for _, id := range got {
		if id > 7 {
			t.Errorf("SelectChips(8) returned ghost chip %d", id)
		}
	}
}

func TestParseChipTopologyPrunesAllGhosts(t *testing.T) {
	// No announced card survives the base-device-info filter: the node must be
	// marked with a nil ChipTopo (unschedulable on the chip-affinity path).
	n := &NPUNode{CommonNode: CommonNode{
		Name: "n",
		Annotation: map[string]string{
			util.TopologyAnnoKey: "[0,1,2,3]",
		},
	}}
	n.BaseDeviceInfo = `{"Ascend910-8":{},"Ascend910-9":{}}`
	n.ParseChipTopology(&api.NodeInfo{Capacity: &api.Resource{}})
	if n.NPUChipTopo() != nil {
		t.Errorf("ChipTopo = %v, want nil", n.NPUChipTopo())
	}
}

func TestRackPhysicalIDMapInitialization(t *testing.T) {
	for _, chip := range []string{"Ascend950PR", "Ascend960PR", "Ascend960DT", "Ascend910B"} {
		for _, labelKey := range []string{util.NPUChipNameLabel, util.ChipTypeKeyDeprecated} {
			t.Run(chip+labelKey, func(t *testing.T) {
				node := api.NewNodeInfo(&v1.Node{
					ObjectMeta: metav1.ObjectMeta{Name: "rack-node", Labels: map[string]string{labelKey: chip},
						Annotations: map[string]string{util.NPUBaseDevInfosAnnotation: `{"npu-64":{"DeviceID":0},"npu-71":{"DeviceID":7}}`}},
				})
				node.Capacity.ScalarResources = map[v1.ResourceName]float64{util.NPUCardName: 8000}
				n := &NPUNode{}
				info := k8s.NodeDeviceInfoWithID{NodeDeviceInfo: k8s.NodeDeviceInfo{DeviceList: map[string]string{}}}
				if err := n.initNPUNodeByNodeInf(node, info, k8s.NodeDNodeInfo{}, k8s.SwitchFaultInfo{},
					k8s.DpuInfoWithNode{}, nil); err != nil {
					t.Fatalf("initialize chip %s: %v", chip, err)
				}
				if chip == "Ascend910B" {
					if len(n.PhyIDToDeviceIDMap) != 0 {
						t.Fatal("older chip unexpectedly created a rack ID map")
					}
				} else if !reflect.DeepEqual(n.PhyIDToDeviceIDMap, map[int32]int32{64: 0, 71: 7}) {
					t.Fatalf("physical ID map=%v, want 64->0 and 71->7", n.PhyIDToDeviceIDMap)
				}
			})
		}
	}
}

// TestNodePredicateOnVCNodeRejectsPureDpu guards the scope gate: pure-DPU tasks
// are rejected explicitly (not silently abstained) while NPU tasks pass it.
func TestNodePredicateOnVCNodeRejectsPureDpu(t *testing.T) {
	sHandle := &ScheduleHandler{}
	node := NPUNode{CommonNode: CommonNode{Name: "n1",
		Annotation: map[string]string{util.DpuResourceNameKey: "rdma-ub"}}}

	pureDpu := &api.TaskInfo{Name: "pure-dpu", Resreq: &api.Resource{
		ScalarResources: map[v1.ResourceName]float64{"rdma-ub": 2000}}}
	err := sHandle.NodePredicateOnVCNode(pureDpu, node)
	if err == nil || !strings.Contains(err.Error(), "pure-dpu task is not supported") {
		t.Errorf("pure-dpu predicate err = %v, want not supported", err)
	}

	// control: an NPU task is not rejected by the pure-dpu gate
	npu := &api.TaskInfo{Name: "npu-task", Resreq: &api.Resource{
		ScalarResources: map[v1.ResourceName]float64{util.NPUCardName: 4000}}}
	if err := sHandle.NodePredicateOnVCNode(npu, node); err != nil {
		t.Errorf("npu task must not be rejected by the pure-dpu gate, got %v", err)
	}
}
