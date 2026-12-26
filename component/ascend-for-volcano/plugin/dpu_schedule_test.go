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
	"fmt"
	"reflect"
	"strings"
	"testing"

	"k8s.io/api/core/v1"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/npu/affinity/chip/topo"
)

// dpuDefaultItems builds four cards, card i covering NPU leaf 2i and 2i+1: a
// uniform |AffectedNPU|=2 topology (paired1to1 shape) with hrn-indexed names.
func dpuDefaultItems() []k8s.DPUItem {
	items := make([]k8s.DPUItem, 0, 4)
	for i := 0; i < 4; i++ {
		// DeviceID is deliberately identical across cards: real reports carry
		// the same DeviceID on every DPU, only HcaName is unique
		items = append(items, dpuTestItem(fmt.Sprintf("hrn5_%d", i), "dev-common",
			fmt.Sprintf("eth%d", i), 2*i, 2*i+1))
	}
	return items
}

// dpuPodItems mirrors a real A5 POD report: 8 cards, every card covering all
// 8 NPUs (full mesh), hrn5_<i> names, identical DeviceID.
func dpuPodItems() []k8s.DPUItem {
	items := make([]k8s.DPUItem, 0, 8)
	for i := 0; i < 8; i++ {
		items = append(items, dpuTestItem(fmt.Sprintf("hrn5_%d", i), "dev-common",
			fmt.Sprintf("eth%d", i), 0, 1, 2, 3, 4, 5, 6, 7))
	}
	return items
}

// dpuServerItems mirrors the real A5 SERVER dpuinfo report: 8 cards in four
// AffectedNPU pairs, two cards per pair, and the HcaName index carries no
// relation to the served NPU ids (hrn5_2 and hrn5_7 both cover [0,1]).
func dpuServerItems() []k8s.DPUItem {
	pairs := [][]int{{4, 5}, {6, 7}, {0, 1}, {2, 3}, {2, 3}, {4, 5}, {6, 7}, {0, 1}}
	items := make([]k8s.DPUItem, 0, 8)
	for i, pair := range pairs {
		items = append(items, dpuTestItem(fmt.Sprintf("hrn5_%d", i), "dev-common",
			fmt.Sprintf("eth%d", i), pair...))
	}
	return items
}

func dpuCardsFrom(items []k8s.DPUItem) []DpuCard {
	cards := make([]DpuCard, 0, len(items))
	for i, it := range items {
		cards = append(cards, DpuCard{LeafID: i, Identity: it.HcaName, EthName: it.EthName, AffectedNPU: it.AffectedNPU})
	}
	return cards
}

// newMixedTestNode parses the DPU annotations into the DPU tree and attaches a
// flat NPU tree of npuChips chips, mirroring a real mixed node.
func newMixedTestNode(t *testing.T, items []k8s.DPUItem, npuChips int, pods ...*v1.Pod) *NPUNode {
	t.Helper()
	node := newDpuTestNode(dpuTestAnno(t, items), pods...)
	node.ParseChipTopology(nil)
	npuRoot := topo.ParseTopology(topo.BuildFlatTopology(npuChips))
	npuRoot.Init(nil, nil, nil)
	node.ChipTopos[util.NPUCardName] = npuRoot
	return node
}

func dpuTestReqs(npu, dpu int) util.ReqRequests {
	reqs := util.ReqRequests{}
	if npu > 0 {
		reqs[util.NPUCardName] = &util.Request{ReqNum: npu, Mode: util.SoftScheduleMode}
	}
	if dpu > 0 {
		reqs[dpuTestResName] = &util.Request{ReqNum: dpu, Mode: util.SoftScheduleMode}
	}
	return reqs
}

func dpuTestRequest(num int) *util.Request {
	return &util.Request{ReqNum: num, Mode: util.SoftScheduleMode}
}

func assertFitByReqs(t *testing.T, node *NPUNode, reqs util.ReqRequests,
	wantFit topo.FitClass, wantBinding string, msg string) {
	t.Helper()
	fit, binding := node.FitByReqs(reqs, nil)
	if fit != wantFit || binding != wantBinding {
		t.Errorf("%s: FitByReqs = <%v,%q>, want <%v,%q>", msg, fit, binding, wantFit, wantBinding)
	}
}

// dpuCardTableOnly builds a node carrying just a card table (no trees): enough
// for the mode/gate unit tests.
func dpuCardTableOnly(items []k8s.DPUItem) *NPUNode {
	return &NPUNode{CommonNode: CommonNode{
		Name:      "mode-node",
		ChipTopos: map[string]*topo.ChipNode{},
		DpuCards:  map[string][]DpuCard{dpuTestResName: dpuCardsFrom(items)},
	}}
}

func TestEvalResources(t *testing.T) {
	node := newMixedTestNode(t, dpuPodItems(), 8)

	if got := node.EvalResources(dpuTestReqs(4, 2)); !reflect.DeepEqual(got, []string{util.NPUCardName}) {
		t.Errorf("mixed EvalResources = %v, want [npu]", got)
	}
	if got := node.EvalResources(dpuTestReqs(0, 2)); !reflect.DeepEqual(got, []string{dpuTestResName}) {
		t.Errorf("pure-dpu EvalResources = %v, want [dpu]", got)
	}
	if got := node.EvalResources(util.ReqRequests{"ghost": {ReqNum: 1}}); len(got) != 0 {
		t.Errorf("tree-less EvalResources = %v, want empty", got)
	}
	if got := (*NPUNode)(nil).EvalResources(dpuTestReqs(4, 2)); got != nil {
		t.Errorf("nil node EvalResources = %v, want nil", got)
	}
}

// TestDpuLinkageMode covers UT-Link-01/02/03: the mode is decided by the
// per-card |AffectedNPU| count alone — uniform 8 → fullMesh, uniform 2 →
// paired1to1, everything else unknown.
func TestDpuLinkageMode(t *testing.T) {
	cases := []struct {
		name  string
		items []k8s.DPUItem
		want  string
	}{
		{"pod full mesh", dpuPodItems(), LinkageFullMesh},                                          // UT-Link-01
		{"server paired", dpuServerItems(), LinkagePaired1to1},                                     // UT-Link-02
		{"uniform other count", dpuCards4OfLen4(), LinkageUnknown},                                 // UT-Link-03①
		{"non-uniform counts", append(dpuPodItems()[:1], dpuServerItems()[1:]...), LinkageUnknown}, // UT-Link-03②
		{"cards without affected npu", []k8s.DPUItem{
			dpuTestItem("hrn5_0", "dev-common", "eth0"),
			dpuTestItem("hrn5_1", "dev-common", "eth1"),
		}, LinkageUnknown},
		{"empty list", nil, LinkageUnknown}, // UT-Link-03③
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			node := dpuCardTableOnly(c.items)
			if got := node.dpuLinkageMode(dpuTestResName); got != c.want {
				t.Errorf("dpuLinkageMode = %q, want %q", got, c.want)
			}
		})
	}
}

// dpuCards4OfLen4 builds four cards with a uniform |AffectedNPU| of 4 — a
// consistent count that is neither 8 nor 2.
func dpuCards4OfLen4() []k8s.DPUItem {
	items := make([]k8s.DPUItem, 0, 4)
	for i := 0; i < 4; i++ {
		base := 2 * i
		items = append(items, dpuTestItem(fmt.Sprintf("hrn5_%d", i), "dev-common",
			fmt.Sprintf("eth%d", i), base, base+1, 8, 9))
	}
	return items
}

// TestDpuLinkageSatisfied covers the gate: paired1to1 enforces N == D,
// fullMesh imposes no ratio constraint, unknown refuses every mixed task, and
// pure requests never enter the gate.
func TestDpuLinkageSatisfied(t *testing.T) {
	server := dpuCardTableOnly(dpuServerItems())
	if ok, reason := server.dpuLinkageSatisfied(dpuTestReqs(2, 2)); !ok {
		t.Errorf("server N==D rejected: %s", reason)
	}
	if ok, reason := server.dpuLinkageSatisfied(dpuTestReqs(2, 1)); ok ||
		!strings.Contains(reason, "paired1to1 needs npu<2> == dpu<1>") {
		t.Errorf("server N>D accepted = <%v,%q>", ok, reason)
	}
	if ok, reason := server.dpuLinkageSatisfied(dpuTestReqs(2, 3)); ok {
		t.Errorf("server N<D accepted: %s", reason)
	}
	if ok, reason := server.dpuLinkageSatisfied(dpuTestReqs(4, 0)); !ok {
		t.Errorf("pure npu rejected: %s", reason)
	}
	if ok, reason := server.dpuLinkageSatisfied(dpuTestReqs(0, 4)); !ok {
		t.Errorf("pure dpu rejected: %s", reason)
	}

	pod := dpuCardTableOnly(dpuPodItems())
	if ok, reason := pod.dpuLinkageSatisfied(dpuTestReqs(2, 3)); !ok {
		t.Errorf("fullMesh independent counts rejected: %s", reason)
	}
	if ok, reason := pod.dpuLinkageSatisfied(dpuTestReqs(8, 1)); !ok {
		t.Errorf("fullMesh N==8 D==1 rejected: %s", reason)
	}

	unknown := dpuCardTableOnly(dpuCards4OfLen4())
	if ok, reason := unknown.dpuLinkageSatisfied(dpuTestReqs(2, 2)); ok ||
		!strings.Contains(reason, "unknown dpu topology") {
		t.Errorf("unknown mode accepted = <%v,%q>", ok, reason)
	}
}

func TestFitByReqsMixed(t *testing.T) {
	npuKey := util.NPUCardName

	// UT-Link-06 (gate level): POD full mesh takes any N/D combination
	pod := newMixedTestNode(t, dpuPodItems(), 8)
	assertFitByReqs(t, pod, dpuTestReqs(2, 3), topo.FitNormal, npuKey, "pod N=2 D=3")
	assertFitByReqs(t, pod, dpuTestReqs(8, 1), topo.FitNormal, npuKey, "pod N=8 D=1")

	// UT-Link-07: POD DPU shortage surfaces as FitEvict on the DPU tree (the
	// occupied-but-evictable cards keep the node a preemption candidate); the
	// preempt stage verifies the promise against the real preemptees
	busy := newMixedTestNode(t, dpuPodItems(), 8,
		dpuTestPod("a", "hrn5_0,hrn5_1,hrn5_2,hrn5_3,hrn5_4,hrn5_5", v1.PodRunning))
	assertFitByReqs(t, busy, dpuTestReqs(2, 3), topo.FitEvict, dpuTestResName, "pod dpu shortage")

	// UT-Link-05 (gate level): SERVER N != D is refused before any tree fit,
	// even when both trees alone could fit
	server := newMixedTestNode(t, dpuServerItems(), 8)
	fit, binding := server.FitByReqs(dpuTestReqs(2, 1), nil)
	if fit != topo.FitFailed || !strings.Contains(binding, "paired1to1 needs npu<2> == dpu<1>") {
		t.Errorf("server N!=D = <%v,%q>, want failed with paired1to1 reason", fit, binding)
	}
	assertFitByReqs(t, server, dpuTestReqs(2, 2), topo.FitNormal, npuKey, "server N==D")

	// a requested DPU key without any card table is an unknowable topology —
	// the unknown gate refuses the mixed task before any tree pairing
	ghost := dpuTestReqs(2, 0)
	ghost["ghost"] = &util.Request{ReqNum: 1, Mode: util.SoftScheduleMode}
	assertFitByReqs(t, pod, ghost, topo.FitFailed,
		util.NPUCardName+": res<ghost> unknown dpu topology, refusing mixed task", "ghost dpu key")

	// nil/empty requests fail closed with no binding
	assertFitByReqs(t, pod, nil, topo.FitFailed, "", "nil reqs")
}

// TestDpuHcaIndex checks the hrn index parser used by the paired1to1 picker.
func TestDpuHcaIndex(t *testing.T) {
	cases := []struct {
		hca  string
		want int
		ok   bool
	}{
		{"hrn5_0", 0, true},
		{"hrn5_7", 7, true},
		{"hrn5_12", 12, true},
		{"hrn5_003", 3, true},
		{"hca", 0, false},   // no _<idx> suffix
		{"hrn5_", 0, false}, // no digits at all
		{"", 0, false},      // empty name
	}
	for _, c := range cases {
		got, ok := dpuHcaIndex(c.hca)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("dpuHcaIndex(%q) = <%d,%v>, want <%d,%v>", c.hca, got, ok, c.want, c.ok)
		}
	}
}

// TestDpuCardsForNPUByIndex covers the paired1to1 exact pairing on the real
// A5 SERVER report: within a pair the smaller DPU id serves the smaller NPU
// id (NPU 0 → hrn5_2, NPU 1 → hrn5_7);
// unparsable names, malformed groups and unmatched ids fail.
func TestDpuCardsForNPUByIndex(t *testing.T) {
	node := dpuCardTableOnly(dpuServerItems())

	// the full 1:1 mapping: within each AffectedNPU pair the cards sorted by
	// DPU id align with the pair's NPU ids in ascending order (small ↔ small)
	want := map[int]string{0: "hrn5_2", 1: "hrn5_7", 2: "hrn5_3", 3: "hrn5_4",
		4: "hrn5_0", 5: "hrn5_5", 6: "hrn5_1", 7: "hrn5_6"}
	for id, name := range want {
		cards, err := node.DpuCardsForNPUByIndex(dpuTestResName, []int{id})
		if err != nil || len(cards) != 1 || cards[0].Identity != name {
			t.Errorf("pair npu<%d> = <%+v,%v>, want %s", id, cards, err, name)
		}
	}

	cards, err := node.DpuCardsForNPUByIndex(dpuTestResName, []int{3, 0})
	if err != nil || len(cards) != 2 || cards[0].Identity != "hrn5_4" ||
		cards[1].Identity != "hrn5_2" {
		t.Errorf("group pick = <%+v,%v>, want hrn5_4 then hrn5_2", cards, err)
	}

	if _, err := node.DpuCardsForNPUByIndex(dpuTestResName, []int{1, 8}); err == nil ||
		!strings.Contains(err.Error(), "no dpu card pairs npu<8>") {
		t.Errorf("unmatched id err = %v, want no dpu card pairs npu<8>", err)
	}

	// a group holding fewer than two cards breaks the 1:1 pairing — hard failure
	lonesome := dpuCardTableOnly([]k8s.DPUItem{
		dpuTestItem("hrn5_2", "dev-common", "eth0", 0, 1),
	})
	if _, err := lonesome.DpuCardsForNPUByIndex(dpuTestResName, []int{0}); err == nil ||
		!strings.Contains(err.Error(), "exactly two cards per npu pair") {
		t.Errorf("lonesome group err = %v, want exactly two cards per npu pair", err)
	}

	// UT-Link-08: paired count shape but unparsable hca names — hard failure
	unparsable := dpuCardTableOnly([]k8s.DPUItem{
		dpuTestItem("card-x", "dev-common", "eth0", 0, 1),
		dpuTestItem("card-y", "dev-common", "eth1", 0, 1),
	})
	if _, err := unparsable.DpuCardsForNPUByIndex(dpuTestResName, []int{0}); err == nil ||
		!strings.Contains(err.Error(), "hca index unparsable") {
		t.Errorf("unparsable hca err = %v, want hca index unparsable", err)
	}

	if _, err := node.DpuCardsForNPUByIndex(dpuTestResName, nil); err == nil {
		t.Error("empty selection must be rejected")
	}
}

// TestBookDpuCardsFullMesh covers UT-Link-06/07: on a POD node the DPU pick is
// independent of the selected NPU cards, and a DPU shortage fails cleanly.
func TestBookDpuCardsFullMesh(t *testing.T) {
	node := newMixedTestNode(t, dpuPodItems(), 8)
	root := node.ChipTopos[dpuTestResName]

	picked, ids, err := node.BookDpuCards(dpuTestResName, "uid-1", []int{2, 3}, dpuTestRequest(3), nil)
	if err != nil || !reflect.DeepEqual(picked, []int{0, 1, 2}) ||
		!reflect.DeepEqual(ids, []string{"hrn5_0", "hrn5_1", "hrn5_2"}) {
		t.Fatalf("fullMesh book = <%v,%v,%v>, want [0 1 2]/[hrn5_0 hrn5_1 hrn5_2]/nil", picked, ids, err)
	}
	// a different NPU selection changes nothing about the DPU pick
	other := newMixedTestNode(t, dpuPodItems(), 8)
	picked2, ids2, err2 := other.BookDpuCards(dpuTestResName, "uid-1", []int{5, 6, 7}, dpuTestRequest(3), nil)
	if err2 != nil || !reflect.DeepEqual(picked2, picked) || !reflect.DeepEqual(ids2, ids) {
		t.Errorf("pick depends on selected npu: <%v,%v,%v>", picked2, ids2, err2)
	}

	// release semantics: only the owner frees the cards (the free-leaf count
	// ignores booked leaves, so the 3 booked cards stay invisible)
	node.ReleaseDpu("uid-2")
	if free := root.CountUsable(false); free >= 6 {
		t.Errorf("foreign release freed the booked cards: free cards %d >= 6", free)
	}
	node.ReleaseDpu("uid-1")
	if free := root.CountUsable(false); free < 8 {
		t.Errorf("release did not free the booked cards: free cards %d < 8", free)
	}

	// UT-Link-07: not enough free cards fails and leaves the tree unchanged
	// (SelectChips returns nil when usable < requested, hence "only 0")
	busy := newMixedTestNode(t, dpuPodItems(), 8,
		dpuTestPod("a", "hrn5_0,hrn5_1,hrn5_2,hrn5_3,hrn5_4,hrn5_5", v1.PodRunning))
	if _, _, err := busy.BookDpuCards(dpuTestResName, "uid-9", []int{2, 3}, dpuTestRequest(3), nil); err == nil ||
		!strings.Contains(err.Error(), "only 0 dpu cards selectable") {
		t.Fatalf("shortage book err = %v, want only 0 dpu cards selectable", err)
	}
	if free := busy.ChipTopos[dpuTestResName].CountUsable(false); free < 2 {
		t.Errorf("failed book changed occupancy: free cards %d < 2, want the 2 free cards", free)
	}
}

// TestBookDpuCardsPaired covers UT-Link-04/08/09: on a SERVER node the exact
// pair-position cards of the selected NPUs are booked, occupied/unparsable
// targets fail with a full rollback (no phantom occupancy).
func TestBookDpuCardsPaired(t *testing.T) {
	// UT-Link-04: NPU selection {1,4} books hrn5_7 (pair [0,1], position 1)
	// and hrn5_0 (pair [4,5], position 0)
	node := newMixedTestNode(t, dpuServerItems(), 8)
	root := node.ChipTopos[dpuTestResName]
	picked, ids, err := node.BookDpuCards(dpuTestResName, "uid-1", []int{1, 4}, dpuTestRequest(2), nil)
	if err != nil || !reflect.DeepEqual(picked, []int{7, 0}) ||
		!reflect.DeepEqual(ids, []string{"hrn5_7", "hrn5_0"}) {
		t.Fatalf("paired book = <%v,%v,%v>, want [7 0]/[hrn5_7 hrn5_0]/nil", picked, ids, err)
	}
	if fit := root.Fit(dpuTestRequest(6)); fit != topo.FitNormal {
		t.Errorf("after booking 2 of 8, fit 6 = %v, want normal", fit)
	}
	if fit := root.Fit(dpuTestRequest(7)); fit == topo.FitNormal {
		t.Error("booked cards are still free")
	}

	// UT-Link-09: the target card is occupied — the atomic TryAllocate fails,
	// its own rollback frees the already-taken hrn5_7 (a follow-up booking of
	// {1} succeeds)
	occupied := newMixedTestNode(t, dpuServerItems(), 8,
		dpuTestPod("a", "hrn5_0", v1.PodRunning))
	occRoot := occupied.ChipTopos[dpuTestResName]
	if _, _, err := occupied.BookDpuCards(dpuTestResName, "uid-3", []int{1, 4}, dpuTestRequest(2), nil); err == nil ||
		!strings.Contains(err.Error(), "paired1to1 dpu cards unavailable") {
		t.Fatalf("occupied book err = %v, want paired1to1 dpu cards unavailable", err)
	}
	if free := occRoot.CountUsable(false); free < 7 {
		t.Errorf("failed book left occupancy: free cards %d < 7, want the 7 free cards", free)
	}
	if _, ids, err := occupied.BookDpuCards(dpuTestResName, "uid-4", []int{1}, dpuTestRequest(1), nil); err != nil ||
		!reflect.DeepEqual(ids, []string{"hrn5_7"}) {
		t.Errorf("retry after rollback = <%v,%v>, want hrn5_7 bookable", ids, err)
	}

	// UT-Link-08: paired count shape with unparsable hca names refuses
	unparsable := newMixedTestNode(t, []k8s.DPUItem{
		dpuTestItem("card-x", "dev-common", "eth0", 0, 1),
		dpuTestItem("card-y", "dev-common", "eth1", 0, 1),
	}, 8)
	if _, _, err := unparsable.BookDpuCards(dpuTestResName, "uid-5", []int{0, 1}, dpuTestRequest(2), nil); err == nil ||
		!strings.Contains(err.Error(), "hca index unparsable") {
		t.Fatalf("unparsable book err = %v, want hca index unparsable", err)
	}
	if fit := unparsable.ChipTopos[dpuTestResName].Fit(dpuTestRequest(2)); fit != topo.FitNormal {
		t.Errorf("unparsable book left occupancy: fit 2 = %v, want normal", fit)
	}

	// defense in depth: an unknown topology never books mixed cards
	unknown := newMixedTestNode(t, dpuCards4OfLen4(), 8)
	if _, _, err := unknown.BookDpuCards(dpuTestResName, "uid-6", []int{0, 1}, dpuTestRequest(2), nil); err == nil ||
		!strings.Contains(err.Error(), "unknown dpu topology") {
		t.Errorf("unknown book err = %v, want unknown dpu topology", err)
	}
}

// TestBookDpuCardsArguments covers the argument guards.
func TestBookDpuCardsArguments(t *testing.T) {
	node := newMixedTestNode(t, dpuPodItems(), 8)
	if _, _, err := node.BookDpuCards(dpuTestResName, "uid-1", []int{0}, nil, nil); err == nil {
		t.Error("nil request must be rejected")
	}
	if _, _, err := node.BookDpuCards(dpuTestResName, "uid-1", []int{0}, dpuTestRequest(0), nil); err == nil {
		t.Error("zero-card request must be rejected")
	}
	if _, _, err := node.BookDpuCards("ghost", "uid-1", []int{0}, dpuTestRequest(1), nil); err == nil ||
		!strings.Contains(err.Error(), "no dpu tree") {
		t.Errorf("tree-less book err = %v, want no dpu tree", err)
	}
}

// TestBookDpuCardsNoDoubleBooking is the regression test for the known
// double-booking defect: with a non-empty excluded set the
// backoff view is a cloned tree, and an allocation recorded on the clone is
// lost with it — a later task in the same session could book the same cards
// again. Booking now replays TryAllocate on the real tree, so the first
// task's occupancy is visible to every later evaluation and the second task
// can never take the same cards.
func TestBookDpuCardsNoDoubleBooking(t *testing.T) {
	// fullMesh: leaf 3 (hrn5_3) withheld by the backoff policy → the excluded
	// set is non-empty, so the selection view is a cloned tree
	node := newMixedTestNode(t, dpuPodItems(), 8)
	excluded := map[string]map[int]struct{}{dpuTestResName: {3: {}}}

	picked1, ids1, err := node.BookDpuCards(dpuTestResName, "uid-1", []int{2}, dpuTestRequest(2), excluded)
	if err != nil || !reflect.DeepEqual(ids1, []string{"hrn5_0", "hrn5_1"}) {
		t.Fatalf("first book = <%v,%v,%v>, want [0 1]/[hrn5_0 hrn5_1]/nil", picked1, ids1, err)
	}
	// the occupancy must live on the REAL tree (exactly what the old
	// clone-booking lost): 2 booked leaves → free-leaf count must fall below 7
	if free := node.ChipTopos[dpuTestResName].CountUsable(false); free >= 7 {
		t.Fatalf("real-tree occupancy missing after booking: free cards %d >= 7", free)
	}
	// a second task in the same session must not take the same cards: the
	// fresh clone now carries the real occupancy, so the pick skips hrn5_0/1
	picked2, ids2, err2 := node.BookDpuCards(dpuTestResName, "uid-2", []int{2}, dpuTestRequest(2), excluded)
	if err2 != nil || reflect.DeepEqual(picked2, picked1) {
		t.Fatalf("double booking: second book = <%v,%v>, want a disjoint pick", picked2, err2)
	}
	if !reflect.DeepEqual(ids2, []string{"hrn5_2", "hrn5_4"}) {
		t.Errorf("second book ids = %v, want [hrn5_2 hrn5_4]", ids2)
	}
	// combined occupancy: 4 booked leaves → only 4 cards remain free
	if free := node.ChipTopos[dpuTestResName].CountUsable(false); free >= 5 {
		t.Errorf("free cards %d after two bookings >= 5, want failed", free)
	}
	if free := node.ChipTopos[dpuTestResName].CountUsable(false); free < 4 {
		t.Errorf("free cards %d after two bookings < 4, want normal", free)
	}

	// paired1to1: pair cards are resolved exactly from the NPU selection —
	// the second task asking for the same NPU ids must fail on the occupied
	// card (the clone-booking bug let it succeed)
	server := newMixedTestNode(t, dpuServerItems(), 8)
	serverExcluded := map[string]map[int]struct{}{dpuTestResName: {5: {}}}
	if _, _, err := server.BookDpuCards(dpuTestResName, "uid-3", []int{4}, dpuTestRequest(1), serverExcluded); err != nil {
		t.Fatalf("paired first book err = %v, want nil", err)
	}
	if _, _, err := server.BookDpuCards(dpuTestResName, "uid-4", []int{4}, dpuTestRequest(1), serverExcluded); err == nil ||
		!strings.Contains(err.Error(), "paired1to1 dpu cards unavailable") {
		t.Errorf("paired double book err = %v, want paired1to1 dpu cards unavailable", err)
	}
}

// dpuPodItemsWithEth clones the POD report blanking EthName on the given card
// indexes, mirroring the real runtime behavior: a NIC moved into a container
// netns disappears from the host, so rdma-dp reports an empty EthName.
func dpuPodItemsWithEth(blank map[int]bool) []k8s.DPUItem {
	items := dpuPodItems()
	for i := range items {
		if blank[i] {
			items[i].EthName = ""
		}
	}
	return items
}

// TestDpuEthBlankNotOccupied covers the single-signal occupancy contract:
// available DPU cards equal the dpu.infos report minus the pod-annotation
// holders — a blank EthName is a rdma-dp reporting detail, never an
// occupancy, so the card stays schedulable and its paired NPU unaffected.
func TestDpuEthBlankNotOccupied(t *testing.T) {
	res := dpuTestResName

	// blank EthName does not reduce usable capacity: 8 of 8 cards are free
	// and the blank card is bookable like any other
	t.Run("blank card stays schedulable", func(t *testing.T) {
		node := newMixedTestNode(t, dpuPodItemsWithEth(map[int]bool{3: true}), 8)
		root := node.ChipTopos[res]
		if free := root.CountUsable(false); free < 8 {
			t.Fatalf("8 free of 8 (blank eth is not occupancy): free cards %d < 8", free)
		}
		picked, ids, err := node.BookDpuCards(res, "uid-1", nil, dpuTestRequest(8), nil)
		if err != nil || len(picked) != 8 {
			t.Fatalf("book 8 of 8 = <%v,%v>, want 8 cards", picked, err)
		}
		found := false
		for _, id := range ids {
			if id == "hrn5_3" {
				found = true
			}
		}
		if !found {
			t.Error("blank-eth card hrn5_3 missing from the booking")
		}
	})

	// the pod annotation remains the SOLE occupancy signal — whether or not
	// the held card's EthName is blank changes nothing
	t.Run("annotation still occupies", func(t *testing.T) {
		for _, blank := range []bool{false, true} {
			items := dpuPodItems()
			if blank {
				items = dpuPodItemsWithEth(map[int]bool{0: true})
			}
			node := newMixedTestNode(t, items, 8, dpuTestPod("a", "hrn5_0", v1.PodRunning))
			root := node.ChipTopos[res]
			if free := root.CountUsable(false); free < 7 {
				t.Errorf("blank=%v: 7 free of 8 (hrn5_0 held): free cards %d < 7", blank, free)
			}
			if free := root.CountUsable(false); free >= 8 {
				t.Errorf("blank=%v: free cards %d >= 8, want failed", blank, free)
			}
		}
	})

	// blank EthName sorts first in string order and the hrn-indexed
	// HcaName keeps the leaf-id contract stable across reports
	t.Run("stable leaf order with blank eth", func(t *testing.T) {
		node := newMixedTestNode(t, dpuPodItemsWithEth(map[int]bool{3: true}), 8)
		cards := node.DpuCards[res]
		if cards[3].Identity != "hrn5_3" || cards[0].Identity != "hrn5_0" {
			t.Fatalf("leaf order drifted: [0]=%s [3]=%s, want hrn5_0/hrn5_3", cards[0].Identity, cards[3].Identity)
		}
		if cards[3].EthName != "" {
			t.Fatalf("card 3 eth = %q, want empty", cards[3].EthName)
		}
		// a second identical report keeps the very same leaf positions
		node.ParseChipTopology(nil)
		cards = node.DpuCards[res]
		if cards[3].Identity != "hrn5_3" || cards[3].LeafID != 3 {
			t.Fatalf("second report moved card 3: <%d,%s>, want leaf 3 hrn5_3", cards[3].LeafID, cards[3].Identity)
		}
	})
}
