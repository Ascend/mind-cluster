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

package plugin

import (
	"encoding/json"
	"reflect"
	"testing"

	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/npu/affinity/chip/topo"
)

const dpuTestResName = "rdma-ub"

func dpuTestItem(hca, deviceID, eth string, affected ...int) k8s.DPUItem {
	return k8s.DPUItem{HcaName: hca, DeviceID: deviceID, EthName: eth, AffectedNPU: affected}
}

func dpuTestAnno(t *testing.T, items []k8s.DPUItem) map[string]string {
	t.Helper()
	raw, err := json.Marshal(k8s.DpuInfoCfg{DPUInfo: k8s.DPUInfoBody{DPUList: items}})
	if err != nil {
		t.Fatalf("marshal dpu info: %v", err)
	}
	return map[string]string{
		util.DpuResourceNameKey: dpuTestResName,
		util.DpuInfoAnnoKey:     string(raw),
	}
}

func newDpuTestNode(anno map[string]string, pods ...*v1.Pod) *NPUNode {
	tasks := make(map[api.TaskID]*api.TaskInfo, len(pods))
	for _, pod := range pods {
		tasks[api.TaskID(pod.UID)] = &api.TaskInfo{Pod: pod}
	}
	return &NPUNode{CommonNode: CommonNode{Name: "dpu-node", Annotation: anno, Tasks: tasks}}
}

func dpuTestPod(uid, dpuAnno string, phase v1.PodPhase) *v1.Pod {
	anno := map[string]string{}
	if dpuAnno != "" {
		anno[util.DPUDevicesAnnoKey] = dpuAnno
	}
	return &v1.Pod{ObjectMeta: metav1.ObjectMeta{UID: types.UID("pod-" + uid), Name: "pod-" + uid,
		Annotations: anno}, Status: v1.PodStatus{Phase: phase}}
}

func fitDpu(t *testing.T, node *NPUNode, num int) topo.FitClass {
	t.Helper()
	root := node.ChipTopos[dpuTestResName]
	if root == nil {
		t.Fatal("dpu tree missing")
	}
	if root.CountUsable(false) >= num {
		return topo.FitNormal
	}
	return topo.FitFailed
}

func assertFit(t *testing.T, node *NPUNode, num int, want topo.FitClass, msg string) {
	t.Helper()
	if got := fitDpu(t, node, num); got != want {
		t.Errorf("%s: fit num<%d> = %v, want %v", msg, num, got, want)
	}
}

func TestParseDpuTopologiesBuildTree(t *testing.T) {
	// feed unsorted: leaf id must follow the canonical sorted order
	items := []k8s.DPUItem{
		dpuTestItem("hca-3", "dev-3", "eth3", 6, 7),
		dpuTestItem("hca-1", "dev-1", "eth1", 2, 3),
		dpuTestItem("hca-2", "dev-2", "eth2", 4, 5),
		dpuTestItem("hca-0", "dev-0", "eth0", 0, 1),
	}
	node := newDpuTestNode(dpuTestAnno(t, items))
	node.ParseChipTopology(nil)

	root := node.ChipTopos[dpuTestResName]
	if root == nil {
		t.Fatal("dpu tree not built")
	}
	if root.Raw != topo.BuildFlatTopology(4) {
		t.Errorf("dpu tree raw = %q, want flat 4", root.Raw)
	}
	wantIDs := []string{"hca-0", "hca-1", "hca-2", "hca-3"}
	for i, want := range wantIDs {
		got, ok := node.LeafIdentity(dpuTestResName, i)
		if !ok || got != want {
			t.Errorf("LeafIdentity(%d) = %q,%v want %q", i, got, ok, want)
		}
	}
	if leaves := node.DpuLeafIDsForIdentities(dpuTestResName, []string{"hca-2", "hca-0", "hca-x"}); !reflect.DeepEqual(leaves, []int{2, 0}) {
		t.Errorf("DpuLeafIDsForIdentities = %v, want [2 0]", leaves)
	}
	cards := node.DpuCards[dpuTestResName]
	if len(cards) != 4 {
		t.Fatalf("dpu cards = %d entries, want 4", len(cards))
	}
	if cards[0].Identity != "hca-0" || cards[0].EthName != "eth0" ||
		!reflect.DeepEqual(cards[0].AffectedNPU, []int{0, 1}) {
		t.Errorf("cards[0] = %+v, want hca-0/eth0/[0 1]", cards[0])
	}
	if cards[3].LeafID != 3 || cards[3].Identity != "hca-3" {
		t.Errorf("cards[3] = %+v, want leaf 3 hca-3", cards[3])
	}
	assertFit(t, node, 4, topo.FitNormal, "healthy node")
	assertFit(t, node, 5, topo.FitFailed, "over-request")
}

func TestParseDpuTopologiesFaults(t *testing.T) {
	items := []k8s.DPUItem{
		dpuTestItem("hca-0", "dev-0", "eth0", 0, 1),
		{HcaName: "hca-1", DeviceID: "dev-1", EthName: "eth1", AffectedNPU: []int{2, 3},
			FaultList: []k8s.DpuFaultDetail{{FaultLevel: separateDpuFaultLevel}}},
		dpuTestItem("hca-2", "dev-2", "eth2", 4, 5),
		dpuTestItem("hca-3", "dev-3", "eth3", 6, 7),
	}
	node := newDpuTestNode(dpuTestAnno(t, items))
	node.ParseChipTopology(nil)
	assertFit(t, node, 4, topo.FitFailed, "one isolated-faulty card")
	assertFit(t, node, 3, topo.FitNormal, "request below faulty card")

	subItems := []k8s.DPUItem{
		dpuTestItem("hca-0", "dev-0", "eth0", 0, 1),
		{HcaName: "hca-1", DeviceID: "dev-1", EthName: "eth1", AffectedNPU: []int{2, 3},
			FaultList: []k8s.DpuFaultDetail{{FaultLevel: util.SubHealthFault}}},
		dpuTestItem("hca-2", "dev-2", "eth2", 4, 5),
		dpuTestItem("hca-3", "dev-3", "eth3", 6, 7),
	}
	subNode := newDpuTestNode(dpuTestAnno(t, subItems))
	subNode.ParseChipTopology(nil)
	// raw Fit counts sub-healthy leaves usable; the strategy gating happens in
	// the excludedChipIDs backoff view, mirroring the NPU tree semantics
	assertFit(t, subNode, 4, topo.FitNormal, "sub-health usable by raw fit")
}

func TestParseDpuTopologiesOwners(t *testing.T) {
	// DeviceID identical across cards: real reports carry the same DeviceID on
	// every DPU, only the HcaName annotation ids below are unique
	items := []k8s.DPUItem{
		dpuTestItem("hca-0", "dev-common", "eth0", 0, 1),
		dpuTestItem("hca-1", "dev-common", "eth1", 2, 3),
		dpuTestItem("hca-2", "dev-common", "eth2", 4, 5),
		dpuTestItem("hca-3", "dev-common", "eth3", 6, 7),
	}
	anno := dpuTestAnno(t, items)
	pods := []*v1.Pod{
		dpuTestPod("a", "hca-1, hca-0", v1.PodRunning),
		dpuTestPod("b", "hca-x", v1.PodRunning), // unknown identity, fail-soft
		dpuTestPod("c", "hca-3", v1.PodFailed),  // failed pod ignored
		dpuTestPod("d", "", v1.PodRunning),      // no annotation
	}
	node := newDpuTestNode(anno, pods...)
	node.ParseChipTopology(nil)
	assertFit(t, node, 2, topo.FitNormal, "two occupied, two free")
	assertFit(t, node, 3, topo.FitFailed, "only two free")
}

func TestParseDpuTopologiesClearsStale(t *testing.T) {
	items := []k8s.DPUItem{dpuTestItem("hca-0", "dev-0", "eth0", 0), dpuTestItem("hca-1", "dev-1", "eth1", 1)}

	t.Run("dpu infos absent clears stale and keeps npu tree", func(t *testing.T) {
		node := &NPUNode{CommonNode: CommonNode{Name: "dpu-node", Annotation: map[string]string{}}}
		node.ChipTopos = map[string]*topo.ChipNode{
			util.NPUCardName: topo.ParseTopology(topo.BuildFlatTopology(8)),
			"rdma-ub-old":    topo.ParseTopology(topo.BuildFlatTopology(2)),
		}
		node.LeafIdentities = map[string]map[int]string{"rdma-ub-old": {0: "stale"}}
		node.DpuCards = map[string][]DpuCard{"rdma-ub-old": {{LeafID: 0, Identity: "stale"}}}
		node.ParseChipTopology(nil)
		if _, ok := node.ChipTopos["rdma-ub-old"]; ok {
			t.Error("stale dpu tree survived")
		}
		if _, ok := node.ChipTopos[util.NPUCardName]; !ok {
			t.Error("npu tree was cleared by dpu cleanup")
		}
		if len(node.LeafIdentities) != 0 || len(node.DpuCards) != 0 {
			t.Error("stale identities/cards survived")
		}
	})

	t.Run("unparsable dpu infos clears stale", func(t *testing.T) {
		node := &NPUNode{CommonNode: CommonNode{Name: "dpu-node", Annotation: map[string]string{
			util.DpuResourceNameKey: dpuTestResName,
			util.DpuInfoAnnoKey:     "not-json",
		}}}
		node.ChipTopos = map[string]*topo.ChipNode{"rdma-ub-old": topo.ParseTopology(topo.BuildFlatTopology(2))}
		node.ParseChipTopology(nil)
		if _, ok := node.ChipTopos["rdma-ub-old"]; ok {
			t.Error("stale dpu tree survived unparsable dpu.infos")
		}
	})

	t.Run("empty list and multiple names clear stale", func(t *testing.T) {
		node := newDpuTestNode(dpuTestAnno(t, nil))
		node.ChipTopos = map[string]*topo.ChipNode{"rdma-ub-old": topo.ParseTopology(topo.BuildFlatTopology(2))}
		node.ParseChipTopology(nil)
		if _, ok := node.ChipTopos["rdma-ub-old"]; ok {
			t.Error("stale dpu tree survived empty dpu list")
		}

		multi := dpuTestAnno(t, items)
		multi[util.DpuResourceNameKey] = "rdma-ub,other-dpu"
		multiNode := newDpuTestNode(multi)
		multiNode.ChipTopos = map[string]*topo.ChipNode{"rdma-ub-old": topo.ParseTopology(topo.BuildFlatTopology(2))}
		multiNode.ParseChipTopology(nil)
		if _, ok := multiNode.ChipTopos["rdma-ub-old"]; ok {
			t.Error("stale dpu tree survived multi resource names")
		}
		if _, ok := multiNode.ChipTopos[dpuTestResName]; ok {
			t.Error("dpu tree built from ambiguous resource names")
		}
	})

	t.Run("duplicated and empty hrn identities are filtered", func(t *testing.T) {
		noisy := []k8s.DPUItem{
			dpuTestItem("", "dev-0", "eth0", 0), // empty hrn skipped
			dpuTestItem("hca-1", "dev-1", "eth1", 1),
			dpuTestItem("hca-1", "dev-2", "eth2", 2), // duplicated hrn skipped
			dpuTestItem("hca-3", "dev-3", "eth3", 3),
		}
		node := newDpuTestNode(dpuTestAnno(t, noisy))
		node.ParseChipTopology(nil)
		root := node.ChipTopos[dpuTestResName]
		if root == nil {
			t.Fatal("dpu tree not built")
		}
		if root.Raw != topo.BuildFlatTopology(2) {
			t.Errorf("tree raw = %q, want flat 2 after filtering", root.Raw)
		}
		if len(node.DpuCards[dpuTestResName]) != 2 {
			t.Errorf("cards = %d entries, want 2", len(node.DpuCards[dpuTestResName]))
		}
	})
}

func TestSortDpuItems(t *testing.T) {
	in := []k8s.DPUItem{
		dpuTestItem("hca-b", "dev-1", "eth9"),
		dpuTestItem("hca-a", "dev-9", "eth0"),
		dpuTestItem("hca-a", "dev-1", "eth5", 7),
	}
	want := []k8s.DPUItem{
		dpuTestItem("hca-a", "dev-1", "eth5", 7),
		dpuTestItem("hca-a", "dev-9", "eth0"),
		dpuTestItem("hca-b", "dev-1", "eth9"),
	}
	got := sortDpuItems(in)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sortDpuItems = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(in, []k8s.DPUItem{
		dpuTestItem("hca-b", "dev-1", "eth9"),
		dpuTestItem("hca-a", "dev-9", "eth0"),
		dpuTestItem("hca-a", "dev-1", "eth5", 7),
	}) {
		t.Error("sortDpuItems mutated its input")
	}
}

func TestCloneLeafIdentities(t *testing.T) {
	node := &NPUNode{CommonNode: CommonNode{
		LeafIdentities: map[string]map[int]string{dpuTestResName: {0: "dev-0", 1: "dev-1"}},
	}}
	cloned := node.CloneLeafIdentities()
	if !reflect.DeepEqual(cloned, node.LeafIdentities) {
		t.Fatal("clone differs from source")
	}
	cloned[dpuTestResName][0] = "mutated"
	if node.LeafIdentities[dpuTestResName][0] != "dev-0" {
		t.Error("inner map aliased between clone and source")
	}
	// method promotion cannot be invoked on a nil *NPUNode (the embedded
	// receiver dereference panics at the call site), so exercise the nil guard
	// on *CommonNode directly
	var nilCommon *CommonNode
	if empty := nilCommon.CloneLeafIdentities(); empty != nil {
		t.Error("nil clone should be nil")
	}
}
