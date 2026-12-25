/*
Copyright(C)2026. Huawei Technologies Co.,Ltd. All rights reserved.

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

package defragmentation

import (
	"fmt"
	"strings"
	"testing"

	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

const mockChipKind = "Ascend910"

func fakeHealthyNPUNode(name string) plugin.NPUNode {
	return plugin.NPUNode{
		CommonNode: plugin.CommonNode{
			Name:       name,
			Annotation: map[string]string{},
			Label:      map[string]string{util.AcceleratorDeprecated: "huawei-Ascend910"},
		},
	}
}

// fakeNPUNodeWithFreeCards advertises the given number of free healthy cards the
// way the device plugin does.
func fakeNPUNodeWithFreeCards(name string, free int) plugin.NPUNode {
	node := fakeHealthyNPUNode(name)
	cards := make([]string, 0, free)
	for i := 0; i < free; i++ {
		cards = append(cards, fmt.Sprintf("%s-%d", mockChipKind, i))
	}
	node.Annotation[util.HwPreName+mockChipKind] = strings.Join(cards, ",")
	return node
}

func fakeScheduleEnvWithNodes(nodes ...plugin.NPUNode) *plugin.ScheduleEnv {
	env := &plugin.ScheduleEnv{
		ClusterCache: plugin.ClusterCache{Nodes: make(map[string]plugin.NPUNode)},
	}
	for _, node := range nodes {
		env.Nodes[node.Name] = node
	}
	return env
}

func nodeWith(name, key, value string) plugin.NPUNode {
	node := fakeHealthyNPUNode(name)
	node.Annotation[key] = value
	return node
}

// tooManyRaBlocks builds count single-pod blocks for limit tests.
func tooManyRaBlocks(count int) []*RaBlockMigration {
	blocks := make([]*RaBlockMigration, 0, count)
	for i := 0; i < count; i++ {
		blocks = append(blocks, fakeRaBlockMigration(
			mockSourceNode, mockTargetNode, fmt.Sprintf("pod-%d", i)))
	}
	return blocks
}

func TestValidateMigrationRequest(t *testing.T) {
	valid := func() *MigrationJob {
		return fakeMigrationJob(fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))
	}
	block := func(source, target *RaBlockInfo) *RaBlockMigration {
		return &RaBlockMigration{Source: []*RaBlockInfo{source}, Target: []*RaBlockInfo{target}}
	}
	job := func(blocks ...*RaBlockMigration) *MigrationJob {
		return &MigrationJob{JobID: mockDefragJobID, RaBlockSet: blocks}
	}

	tests := []struct {
		name    string
		job     *MigrationJob
		wantErr bool
	}{
		{"nil migration", nil, true},
		{"empty raBlockSet", &MigrationJob{JobID: mockDefragJobID}, true},
		{"job id without namespace", &MigrationJob{JobID: "job", RaBlockSet: valid().RaBlockSet}, true},
		{"count mismatch", job(&RaBlockMigration{
			Source: []*RaBlockInfo{{NodeName: mockSourceNode, PodName: mockPodName1}},
			Target: []*RaBlockInfo{{NodeName: mockTargetNode}, {NodeName: mockNode2}},
		}), true},
		{"nil source element", job(block(nil, &RaBlockInfo{NodeName: mockTargetNode})), true},
		{"same source and target", job(block(
			&RaBlockInfo{NodeName: mockSourceNode, PodName: mockPodName1},
			&RaBlockInfo{NodeName: mockSourceNode})), true},
		{"duplicate pod across blocks", job(
			fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1),
			fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1)), true},
		{"too many migration pods", job(tooManyRaBlocks(maxMigrationPodsPerJob + 1)...), true},
		{"valid request", valid(), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateMigrationRequest(tt.job); (err != nil) != tt.wantErr {
				t.Fatalf("validateMigrationRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// fakeRunJob builds one in-flight job of a round.
func fakeRunJob(jobID, srcNode, tgtNode, podName string) *jobContext {
	return fakeJobContext(fakeMigrationJobFor(jobID, fakeRaBlockMigration(srcNode, tgtNode, podName)))
}

func TestValidateRunJobLimit(t *testing.T) {
	run := make([]*jobContext, 0, maxMigrationJobs+1)
	for i := 0; i <= maxMigrationJobs; i++ {
		run = append(run, &jobContext{migration: &MigrationJob{
			JobID: fmt.Sprintf("ns1/job%d", i),
		}})
	}
	err := validateRun(nil, nil, run)
	if err == nil || !strings.Contains(err.Error(), "exceeds maximum") {
		t.Fatalf("validateRun() error = %v, want a job count limit error", err)
	}
}

func TestValidateRunPlacement(t *testing.T) {
	single := func() []*jobContext {
		return []*jobContext{fakeRunJob(mockDefragJobID, mockSourceNode, mockTargetNode, mockPodName1)}
	}
	if err := validateRunPlacement(fakeScheduleEnvWithNodes(
		fakeHealthyNPUNode(mockSourceNode), fakeHealthyNPUNode(mockTargetNode)), single()); err != nil {
		t.Fatalf("validateRunPlacement() error = %v, want nil", err)
	}
	// Capacity is no longer checked strictly: a full target node is accepted.
	if err := validateRunPlacement(fakeScheduleEnvWithNodes(
		fakeHealthyNPUNode(mockSourceNode), fakeNPUNodeWithFreeCards(mockTargetNode, 0)), single()); err != nil {
		t.Fatalf("validateRunPlacement() error = %v for a full target node", err)
	}
	if err := validateRunPlacement(fakeScheduleEnvWithNodes(
		fakeHealthyNPUNode(mockSourceNode),
		nodeWith(mockTargetNode, util.NodeHealthyStatusKey, util.NodeUnHealthy)), single()); err == nil {
		t.Fatalf("validateRunPlacement() accepted an unhealthy target node")
	}
	if err := validateRunPlacement(fakeScheduleEnvWithNodes(fakeHealthyNPUNode(mockSourceNode)), single()); err == nil {
		t.Fatalf("validateRunPlacement() accepted a missing target node")
	}
	swap := []*jobContext{
		fakeRunJob(mockDefragJobID, mockNode1, mockNode2, mockPodName1),
		fakeRunJob(mockJobID2, mockNode2, mockNode1, mockPodName2),
	}
	if err := validateRunPlacement(fakeScheduleEnvWithNodes(
		fakeHealthyNPUNode(mockNode1), fakeHealthyNPUNode(mockNode2)), swap); err != nil {
		t.Fatalf("validateRunPlacement() error = %v for a swap between full nodes", err)
	}
}

func TestValidateNodeSet(t *testing.T) {
	jc := fakeRunJob(mockDefragJobID, mockSourceNode, mockTargetNode, mockPodName1)
	unhealthyTarget := fakeScheduleEnvWithNodes(
		fakeHealthyNPUNode(mockSourceNode),
		nodeWith(mockTargetNode, util.NodeHealthyStatusKey, util.NodeUnHealthy))
	if err := validateNodeSet(unhealthyTarget, jc.targetNodes); err == nil {
		t.Fatalf("validateNodeSet() accepted an unhealthy target node")
	}
	healthyTarget := fakeScheduleEnvWithNodes(
		nodeWith(mockSourceNode, util.NodeHealthyStatusKey, util.NodeUnHealthy),
		fakeHealthyNPUNode(mockTargetNode))
	if err := validateNodeSet(healthyTarget, jc.targetNodes); err != nil {
		t.Fatalf("validateNodeSet() error = %v for a healthy target set", err)
	}
}

func TestValidateMigrationTasks(t *testing.T) {
	job := fakeMigrationJob(fakeRaBlockMigration(mockSourceNode, mockTargetNode, mockPodName1))
	tests := []struct {
		name    string
		tasks   []*api.TaskInfo
		wantErr bool
	}{
		{"missing source pod", []*api.TaskInfo{fakeTaskInfo(mockPodName2, mockSourceNode, api.Running)}, true},
		{"source pod on another node", []*api.TaskInfo{fakeTaskInfo(mockPodName1, mockTargetNode, api.Running)}, true},
		{"source pod on requested node", []*api.TaskInfo{fakeTaskInfo(mockPodName1, mockSourceNode, api.Running)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ssn := &framework.Session{Jobs: map[api.JobID]*api.JobInfo{
				api.JobID(mockDefragJobID): fakeJobInfo(tt.tasks...),
			}}
			if err := validateMigrationTasks(ssn, job); (err != nil) != tt.wantErr {
				t.Fatalf("validateMigrationTasks() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
