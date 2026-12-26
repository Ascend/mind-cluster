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
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/cache"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/npu/affinity/chip/topo"
)

// NPUNode the plugin define node info.
type NPUNode struct {
	CommonNode
	VNode
}

type softShareDevResourceQuota struct {
	aicoreQuota int
	hbmQuota    int
}

// CommonNode common npu node properties
type CommonNode struct {
	Name       string
	Capability map[v1.ResourceName]float64
	Allocate   map[v1.ResourceName]float64
	Idle       map[v1.ResourceName]float64
	Tasks      map[api.TaskID]*api.TaskInfo
	// ChipTopo is the legacy single NPU tree field, kept in sync with
	// ChipTopos[NPUCardName] while old readers still reference it.
	ChipTopo *topo.ChipNode
	// ChipTopos holds one chip availability tree per resource key: the NPU tree
	// keyed by util.NPUCardName plus one DPU tree per DPU resource.
	ChipTopos map[string]*topo.ChipNode
	// LeafIdentities maps res -> leaf id -> stable card identity (hrn name).
	// Only DPU trees populate it; deep-copied whenever the node is cloned.
	LeafIdentities map[string]map[int]string
	// DpuCards stores the sorted per-resource DPU card table resolved from
	// dpu.infos, parallel to the DPU tree leaves (leaf id == table index).
	DpuCards       map[string][]DpuCard
	ChipPods       map[int]map[string]*v1.Pod
	BaseDeviceInfo string
	// convert phy id to device id at ascend950
	PhyIDToDeviceIDMap map[int32]int32
	// node annotation and device info + switch info + node info
	Annotation map[string]string
	// node fault device list
	NodeFaultList []k8s.FaultDevList
	// switch fault code
	SwitchFaultCode []string
	// switch fault level
	SwitchFaultLevel  string
	Label             map[string]string
	Address           string
	SuperPodID        int32
	devInfoUpdateTime int64
	//  [Ascend950] rack id
	RackID int32
	// [Ascend950] server index
	ServerIndex string
}

// VNode vnpu node class
type VNode struct {
	// Chips map chipID to VChip class
	Chips map[int]*VChip
	// ChipKind Ascend910/310/310p
	ChipKind string
	// UnhealthyChipIds the card unhealthy chip ids in this node
	UnhealthyChipIds map[int]struct{}
	// ServerType Ascend310p-10-dual cardType-cardCoreNum-duo
	ServerType string
	// TotalChipNum num of total chips, get from capacity
	TotalChipNum int
	// AiCorePerChip num of aicore on each chip
	AiCorePerChip int
	// FreeChipNum num of free chips get from device-info
	FreeChipNum int
	// TotalRes total resource on node
	TotalRes util.VResource
	// ValidVNode node init success
	ValidVNode bool
	// Chip type 910B1/910B2C/910B3/910B4
	ChipType string
}

// NPUResKey returns the ChipTopos key of the NPU tree (a stable constant).
func (n *CommonNode) NPUResKey() string {
	return util.NPUCardName
}

// NPUChipTopo returns the node's NPU chip tree, or nil when absent (parse
// failure, pruned to nothing, or never built).
func (n *CommonNode) NPUChipTopo() *topo.ChipNode {
	if n == nil || n.ChipTopos == nil {
		return nil
	}
	return n.ChipTopos[n.NPUResKey()]
}

// CloneChipTopos deep-copies every resource tree so simulate/eviction views
// never mutate the session trees.
func (n *CommonNode) CloneChipTopos() map[string]*topo.ChipNode {
	if n == nil || len(n.ChipTopos) == 0 {
		return nil
	}
	cloned := make(map[string]*topo.ChipNode, len(n.ChipTopos))
	for res, root := range n.ChipTopos {
		cloned[res] = root.Clone()
	}
	return cloned
}

// CloneLeafIdentities deep-copies the identity sidecar: the outer map and the
// inner per-resource maps are both rebuilt so cloned nodes never alias them.
func (n *CommonNode) CloneLeafIdentities() map[string]map[int]string {
	if n == nil || len(n.LeafIdentities) == 0 {
		return nil
	}
	cloned := make(map[string]map[int]string, len(n.LeafIdentities))
	for res, ids := range n.LeafIdentities {
		inner := make(map[int]string, len(ids))
		for leaf, identity := range ids {
			inner[leaf] = identity
		}
		cloned[res] = inner
	}
	return cloned
}

// LeafIdentity resolves the stable card identity of a DPU-tree leaf.
func (n *CommonNode) LeafIdentity(res string, leafID int) (string, bool) {
	if n == nil || n.LeafIdentities == nil {
		return "", false
	}
	identity, ok := n.LeafIdentities[res][leafID]
	return identity, ok
}

// LeafIDByIdentity resolves the DPU-tree leaf id of a card identity.
func (n *CommonNode) LeafIDByIdentity(res string, identity string) (int, bool) {
	if n == nil || n.LeafIdentities == nil {
		return 0, false
	}
	for leaf, id := range n.LeafIdentities[res] {
		if id == identity {
			return leaf, true
		}
	}
	return 0, false
}

// DpuLeafIDsForIdentities maps card identities to DPU-tree leaf ids, skipping
// unknown ones (fail-soft: removed/replaced cards never break occupancy recovery).
func (n *CommonNode) DpuLeafIDsForIdentities(res string, hcaNames []string) []int {
	leaves := make([]int, 0, len(hcaNames))
	for _, hcaName := range hcaNames {
		if leaf, ok := n.LeafIDByIdentity(res, hcaName); ok {
			leaves = append(leaves, leaf)
		}
	}
	return leaves
}

// GetChipCount get chip count of npu node.
func (n *NPUNode) GetChipCount(npuResourceName v1.ResourceName) (free, total, occupied int) {
	total = int(n.Allocate[npuResourceName] / util.NPUHexKilo)
	free = int(n.Idle[npuResourceName] / util.NPUHexKilo)
	occupied = total - free
	return
}

// VChip vnpu chip class
type VChip struct {
	PodMap map[string]*v1.Pod
	ID     []string
	// Name Ascend910-0
	Name string
	// Kind Ascend910/Ascend310/Ascend310P
	Kind        string
	IsDual      bool
	Unstable    bool
	CoreNum     int
	SegmentFlag bool
	TotalRes    util.VResource
	UsedRes     util.VResource
	FreeRes     util.VResource
}

// InitNodesFromSsn init all nodes in ssn.
func (sHandle *ScheduleHandler) InitNodesFromSsn(ssn *framework.Session) {
	if sHandle == nil {
		return
	}
	// 1.obtain need init node info list
	nodeList := sHandle.getNeedInitNodeList(ssn)
	// 2.init NPU Nodes by enable node list
	sHandle.initNodesFromSsn(nodeList)
	return
}

// NodePredicate Predicate nodes.
func (sHandle *ScheduleHandler) NodePredicate(taskInfo *api.TaskInfo, nodeInfo *api.NodeInfo) error {
	if sHandle == nil || taskInfo == nil || nodeInfo == nil {
		klog.V(util.LogErrorLev).Infof("NodePredicate got null parameter(s), which is invalid.")
		return fmt.Errorf("got null parameter(s)")
	}

	vcNode, ok := sHandle.Nodes[nodeInfo.Name]
	if !ok {
		klog.V(util.LogDebugLev).Infof("NodePredicate %s not in.", nodeInfo.Name)
		return nil
	}

	return sHandle.NodePredicateOnVCNode(taskInfo, vcNode)
}

// NodePredicateOnVCNode
func (sHandle *ScheduleHandler) NodePredicateOnVCNode(taskInfo *api.TaskInfo, vcNode NPUNode) error {
	if sHandle == nil || taskInfo == nil {
		return fmt.Errorf("got null parameter(s)")
	}

	// Bypass DRA tasks before fault check: DRA pods are allocated by the DRA
	// driver, they should never be rejected by NPU fault handling.
	if util.IsDRATask(taskInfo) {
		klog.V(util.LogInfoLev).Infof("NodePredicate bypass DRA task <%s> on node <%s>.",
			taskInfo.Name, vcNode.Name)
		return nil
	}

	// Pure-DPU tasks are out of the delivery scope: reject them explicitly
	// (distinct from abstain) so the unsupported request is visible in logs.
	if !util.IsNPUTask(taskInfo) && util.IsDpuTask(taskInfo, vcNode.Annotation) {
		klog.V(util.LogWarningLev).Infof("NodePredicate reject pure-dpu task <%s> on node <%s>: pure-dpu scheduling is not supported",
			taskInfo.Name, vcNode.Name)
		return fmt.Errorf("pure-dpu task is not supported")
	}

	if sHandle.FaultHandle != nil {
		if err := sHandle.FaultHandle.CheckNodeNPUByTask(taskInfo, &vcNode); err != nil {
			return err
		}
	}

	// Non NPU/DPU tasks abstain here; pure-DPU tasks were rejected above.
	if !util.IsNPUTask(taskInfo) && !util.IsDpuTask(taskInfo, vcNode.Annotation) {
		return nil
	}
	klog.V(util.LogDebugLev).Infof("enter node(%s) predicate", vcNode.Name)
	defer klog.V(util.LogDebugLev).Infof("leave node(%s) predicate", vcNode.Name)
	vcJob, ok := sHandle.Jobs[taskInfo.Job]
	if !ok {
		klog.V(util.LogDebugLev).Infof("NodePredicate not support job:%s.", util.SafePrint(taskInfo.Job))
		return nil
	}
	// check vcjob is npu job
	if !vcJob.isNPUJob() {
		klog.V(util.LogDebugLev).Infof("NodePredicate vc-job:%#v is not npu job.", vcJob)
		return nil
	}

	// Whole-node (super-pod) jobs occupy the entire node, so a single
	// sub-healthy, silent-fault or pod-error card still inside its tolerance
	// window invalidates the node up front.
	if err := vcJob.rejectSuperPodNodeWithBackoffCards(vcNode); err != nil {
		klog.V(util.LogDebugLev).Infof("NodePredicateOnVCNode err: %v", err)
		return err
	}

	// Reject whole-card tasks on chip soft-share nodes: chip soft-split
	// (VCANN-RT) virtualizes physical cards into soft-share slices that only
	// serve soft-share (chip1softsharedev) tasks.
	if err := vcJob.rejectWholeCardOnSoftShareNode(taskInfo, vcNode); err != nil {
		klog.V(util.LogDebugLev).Infof("NodePredicateOnVCNode err: %v", err)
		return err
	}

	if err := vcJob.preCheckNodePredicate(taskInfo, vcNode); err != nil {
		return err
	}

	if err := vcJob.policyHandler.CheckNodeNPUByTask(taskInfo, vcNode); err != nil {
		// node doesn't have enough npu for the task
		klog.V(util.LogDebugLev).Infof("checkNodeNPUByTask %s:%s ,cannot be selected.", vcNode.Name,
			util.SafePrint(err))
		return err
	}
	return nil
}

// build PhyIDToDeviceIDMap that convert phy id to device id
func (n *NPUNode) buildPhyIdToDeviceIdMap() error {
	deviceInfoMap := make(map[string]*util.NpuBaseInfo)
	err := json.Unmarshal([]byte(n.BaseDeviceInfo), &deviceInfoMap)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("buildPhyIdToDeviceIdMap unmarshal err, origin value: %v", n.BaseDeviceInfo)
		return fmt.Errorf("unmarshal annotation baseDeviceInfos failed")
	}
	n.PhyIDToDeviceIDMap = make(map[int32]int32)
	for device, deviceInfo := range deviceInfoMap {
		if deviceInfo.DeviceID == nil {
			return fmt.Errorf("lack device id in baseDeviceInfos at node %v", n.Name)
		}
		parts := strings.Split(device, "-")
		if len(parts) != SplitedLength {
			continue
		}
		phyID, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("parse phy id failed: %s", parts[1])
		}
		n.PhyIDToDeviceIDMap[int32(phyID)] = *deviceInfo.DeviceID
	}
	if len(n.PhyIDToDeviceIDMap) != len(deviceInfoMap) {
		// clear
		n.PhyIDToDeviceIDMap = make(map[int32]int32)
		return fmt.Errorf("phyIDToDeviceIDMap length not equal deviceInfoMap length")
	}
	return nil
}

// initNPUNodeByNodeInf init NPU node from node info and cm.
func (n *NPUNode) initNPUNodeByNodeInf(npuNode *api.NodeInfo, deviceInfo k8s.NodeDeviceInfoWithID,
	nodeInfoOfNodeD k8s.NodeDNodeInfo, switchInfo k8s.SwitchFaultInfo, dpuInfo k8s.DpuInfoWithNode,
	vJobTemplate map[string]map[string]util.VResource) error {
	if n == nil || npuNode == nil {
		klog.V(util.LogInfoLev).Infof("InitNPUNodeByNodeInf failed: %s.", util.ArgumentError)
		return errors.New(util.ArgumentError)
	}
	n.Name = npuNode.Name
	n.BaseDeviceInfo, _ = util.GetAnnotationValue(npuNode.Node.Annotations,
		util.NPUBaseDevInfosAnnotation, util.BaseDeviceInfoKeyDeprecated)
	n.Allocate = npuNode.Allocatable.ScalarResources
	n.Idle = npuNode.Idle.ScalarResources
	n.Label = npuNode.Node.Labels
	n.Address = getNPUNodeAddress(npuNode)
	n.Tasks = npuNode.Tasks
	n.syncAnnotation(npuNode, nodeInfoOfNodeD, switchInfo)
	capability := npuNode.Capacity.ScalarResources
	// serverIndex key of node annotations for A5
	// Prefer topotree.serverid label, fallback to serverIndex annotation
	var ok bool
	n.ServerIndex, ok = util.GetLabelValue(npuNode.Node.Labels, util.TopoLabelServerId)
	if !ok {
		n.ServerIndex, _ = util.GetNodeAnnotation(npuNode.Node, util.ServerIndexKeyDeprecated)
	}
	if capability == nil {
		return fmt.Errorf("node %s capability is invalid", npuNode.Name)
	}
	n.Capability = capability
	if !util.IsMapHasNPUResource(capability, util.HwPreName) {
		return fmt.Errorf("node %s npu resource is not enable", npuNode.Name)
	}
	chipName, ok := util.GetLabelValue(n.Label, util.NPUChipNameLabel, util.ChipTypeKeyDeprecated)
	// Build the physical ID to device ID map for chips using rack-wide physical IDs.
	if ok && (strings.HasPrefix(chipName, Ascend950Prefix) || strings.HasPrefix(chipName, Ascend960Prefix)) {
		if err := n.buildPhyIdToDeviceIdMap(); err != nil {
			return fmt.Errorf("build phyIdToDeviceIdMap failed: %s", err.Error())
		}
	}
	if deviceInfo.DeviceList == nil {
		return fmt.Errorf("node %s device info or clusterd info is not enable", npuNode.Name)
	}
	n.updateNPUNodeDeviceInfos(deviceInfo)
	n.updateNPUNodeDpuInfos(dpuInfo)

	if setVNPUErr := n.setNodeVNPUInfo(npuNode, vJobTemplate); setVNPUErr != nil {
		klog.V(util.LogDebugLev).Infof("setNodeVNPUInfo %s %s", npuNode.Name, setVNPUErr)
	}
	n.ParseChipTopology(npuNode)
	klog.V(util.LogDebugLev).Infof("initNPUNodeByNodeInf <%s> success %#v", npuNode.Name, n.CommonNode)
	return nil
}

func getNPUCapacity(node *api.NodeInfo) int {
	if node == nil {
		// no NodeInfo snapshot (e.g. re-parsing from cached annotations only)
		return 0
	}
	for name, res := range node.Capacity.ScalarResources {
		if name == util.HwPreName+util.Ascend910 || name == util.NPUCardName {
			return int(res / util.NPUHexKilo)
		}
	}
	return 0
}

// DpuCard is one DPU card resolved from dpu.infos, aligned with one DPU-tree
// leaf: LeafID equals the sorted position, Identity is the stable card identity
// (HcaName) — the only unique per-card key (real reports carry an identical
// DeviceID across cards) and the value written into the huawei.com/dpu pod
// annotation — and AffectedNPU lists the NPU card ids this card serves (its
// length is the sole input of the topology linkage-mode decision, its content
// is unused by the schedulers).
type DpuCard struct {
	LeafID      int
	Identity    string
	EthName     string
	AffectedNPU []int
}

// separateDpuFaultLevel marks the DPU isolated-level fault reported by dpu-dp;
// the sub-health level reuses util.SubHealthFault.
const separateDpuFaultLevel = "SeparateDPU"

// sortDpuItems orders dpu.infos cards canonically so the DPU-tree leaf id is a
// stable function of the reported card set: HcaName -> DeviceID -> EthName ->
// IpAddr. parseDpuTopologies, dpuTreeHealthSets and the mode-dispatched card
// pickers (BookDpuCards) share the "leaf id == sorted position" contract; any
// change here must sync all of them.
func sortDpuItems(items []k8s.DPUItem) []k8s.DPUItem {
	sorted := make([]k8s.DPUItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.HcaName != b.HcaName {
			return a.HcaName < b.HcaName
		}
		if a.DeviceID != b.DeviceID {
			return a.DeviceID < b.DeviceID
		}
		if a.EthName != b.EthName {
			return a.EthName < b.EthName
		}
		return a.IpAddr < b.IpAddr
	})
	return sorted
}

// dpuCardIdentity returns the stable card identity used by the huawei.com/dpu
// pod annotation (the I1 contract): the hrn name (HcaName) reported by rdma-dp,
// because docker-runtime consumes it as ASCEND_RDMA_DEVICES.
func dpuCardIdentity(item k8s.DPUItem) string {
	return item.HcaName
}

// parseDpuTopologies builds the DPU trees from the node annotation
// huawei.com/dpu.infos. It MUST run at the top of ParseChipTopology so NPU-path
// early returns never skip it; absent, unparsable or empty dpu.infos clears all
// DPU trees (fail-safe: DPU requests stay unschedulable, never silently admitted).
func (n *NPUNode) parseDpuTopologies() {
	if n == nil {
		return
	}
	res, items, ok := n.dpuItemsFromAnnotation()
	if !ok {
		n.clearDpuTopologies()
		return
	}
	root, ok := n.ensureDpuFlatTree(res, items)
	if !ok {
		n.clearDpuTopologies()
		return
	}
	n.rebuildDpuCards(res, items, root)
	n.dropStaleDpuTopologies(res)
}

// dpuItemsFromAnnotation resolves the single dpu resource name and its sorted
// card list; false means the node reports no usable dpu topology.
func (n *NPUNode) dpuItemsFromAnnotation() (string, []k8s.DPUItem, bool) {
	names := util.DpuResourceNames(n.Annotation)
	if len(names) == 0 {
		return "", nil, false
	}
	if len(names) > 1 {
		// the dpu.infos card list cannot be split per resource name; more than
		// one name is a mis-report, refuse to guess which cards belong where
		klog.V(util.LogWarningLev).Infof("parseDpuTopologies node<%s> reports %d dpu resource names %v, skip dpu trees",
			n.Name, len(names), names)
		return "", nil, false
	}
	res := names[0]
	cfg, err := k8s.GetDpuInfoFromAnno(n.Annotation)
	if err != nil || len(cfg.DPUInfo.DPUList) == 0 {
		if err != nil {
			klog.V(util.LogWarningLev).Infof("parseDpuTopologies node<%s> unmarshal dpu.infos failed: %v", n.Name, err)
		}
		return "", nil, false
	}
	items := filterDpuItems(sortDpuItems(cfg.DPUInfo.DPUList), n.Name)
	if len(items) == 0 {
		return "", nil, false
	}
	return res, items, true
}

// ensureDpuFlatTree builds or reuses the flat dpu tree of the resource: it only
// depends on the card count, so an unchanged raw reuses it.
func (n *NPUNode) ensureDpuFlatTree(res string, items []k8s.DPUItem) (*topo.ChipNode, bool) {
	if n.ChipTopos == nil {
		n.ChipTopos = make(map[string]*topo.ChipNode, util.MapInitNum)
	}
	raw := topo.BuildFlatTopology(len(items))
	root := n.ChipTopos[res]
	if root == nil || root.Raw != raw {
		root = topo.ParseTopology(raw)
		n.ChipTopos[res] = root
	}
	if root == nil {
		klog.V(util.LogWarningLev).Infof("parseDpuTopologies node<%s> dpu tree build failed, count<%d>", n.Name, len(items))
		delete(n.ChipTopos, res)
		return nil, false
	}
	return root, true
}

// rebuildDpuCards refreshes the identity sidecar and card table, then re-inits
// tree health and owners (owners resolve pod ids through them).
func (n *NPUNode) rebuildDpuCards(res string, items []k8s.DPUItem, root *topo.ChipNode) {
	if n.LeafIdentities == nil {
		n.LeafIdentities = make(map[string]map[int]string, util.MapInitNum)
	}
	if n.DpuCards == nil {
		n.DpuCards = make(map[string][]DpuCard, util.MapInitNum)
	}
	identities := make(map[int]string, len(items))
	cards := make([]DpuCard, len(items))
	for i, item := range items {
		identities[i] = dpuCardIdentity(item)
		affected := make([]int, len(item.AffectedNPU))
		copy(affected, item.AffectedNPU)
		cards[i] = DpuCard{LeafID: i, Identity: dpuCardIdentity(item),
			EthName: item.EthName, AffectedNPU: affected}
	}
	n.LeafIdentities[res] = identities
	n.DpuCards[res] = cards
	root.Init(dpuTreeHealthSets(items), nil, n.buildDpuOwners(res))
}

// dropStaleDpuTopologies drops trees/identities/cards of resource names no
// longer reported.
func (n *NPUNode) dropStaleDpuTopologies(res string) {
	for stale := range n.ChipTopos {
		if stale != n.NPUResKey() && stale != res {
			delete(n.ChipTopos, stale)
			delete(n.LeafIdentities, stale)
			delete(n.DpuCards, stale)
		}
	}
}

// filterDpuItems drops cards without a hrn (HcaName) identity and duplicated
// ones, keeping the sorted order so the leaf id contract survives.
func filterDpuItems(items []k8s.DPUItem, nodeName string) []k8s.DPUItem {
	kept := make([]k8s.DPUItem, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		hcaName := dpuCardIdentity(item)
		if hcaName == "" {
			klog.V(util.LogWarningLev).Infof("filterDpuItems node<%s> dpu card device-id<%s> has empty hrn, skipped",
				nodeName, item.DeviceID)
			continue
		}
		if _, dup := seen[hcaName]; dup {
			klog.V(util.LogWarningLev).Infof("filterDpuItems node<%s> duplicated dpu hrn<%s>, skipped", nodeName, hcaName)
			continue
		}
		seen[hcaName] = struct{}{}
		kept = append(kept, item)
	}
	return kept
}

// dpuTreeHealthSets maps dpu.infos faults onto tree leaf states: isolated faults
// mark leaves faulty, sub-health faults mark them sub-healthy.
func dpuTreeHealthSets(items []k8s.DPUItem) *topo.NodeFaultChips {
	faults := &topo.NodeFaultChips{
		Faulty:    make(map[int]struct{}),
		SubHealth: make(map[int]struct{}),
	}
	for i, item := range items {
		for _, f := range item.FaultList {
			switch f.FaultLevel {
			case separateDpuFaultLevel:
				faults.Faulty[i] = struct{}{}
			case util.SubHealthFault:
				faults.SubHealth[i] = struct{}{}
			}
		}
	}
	return faults
}

// buildDpuOwners rebuilds DPU-tree occupancy from the huawei.com/dpu annotation
// (comma-separated hrn list written at bind) of the node's running tasks. The
// annotation is the SOLE occupancy signal; HcaName is the only unique per-card
// key, so ids resolve through the identity table, unknown ones skipped.
func (n *NPUNode) buildDpuOwners(res string) map[string][]int {
	owners := make(map[string][]int)
	for _, task := range n.Tasks {
		pod := task.Pod
		if pod == nil || pod.Status.Phase == v1.PodFailed || pod.Status.Phase == v1.PodSucceeded {
			continue
		}
		raw := pod.Annotations[util.DPUDevicesAnnoKey]
		if raw == "" {
			continue
		}
		for _, hcaName := range strings.Split(raw, ",") {
			if hcaName = strings.TrimSpace(hcaName); hcaName == "" {
				continue
			}
			leaf, ok := n.LeafIDByIdentity(res, hcaName)
			if !ok {
				klog.V(util.LogWarningLev).Infof("buildDpuOwners node<%s> pod<%s> dpu hca<%s> unknown, skipped",
					n.Name, pod.Name, hcaName)
				continue
			}
			owners[string(pod.UID)] = append(owners[string(pod.UID)], leaf)
		}
	}
	return owners
}

// clearDpuTopologies drops every DPU tree, identity entry and card table entry
// (anything that is not the NPU tree). Called when dpu.infos is absent,
// unparsable, empty or unusable, so a stale DPU tree can never survive across
// sessions.
func (n *NPUNode) clearDpuTopologies() {
	if n == nil {
		return
	}
	for res := range n.ChipTopos {
		if res != n.NPUResKey() {
			delete(n.ChipTopos, res)
		}
	}
	for res := range n.LeafIdentities {
		delete(n.LeafIdentities, res)
	}
	for res := range n.DpuCards {
		delete(n.DpuCards, res)
	}
}

// EvalResources returns the dominant resource keys of the task's requests,
// sorted deterministically: mixed requests keep only the NPU key, pure-DPU
// requests keep their DPU keys; tree-less keys are dropped.
func (n *NPUNode) EvalResources(reqs util.ReqRequests) []string {
	if n == nil || len(reqs) == 0 {
		return nil
	}
	npuKey := n.NPUResKey()
	_, hasNPU := reqs[npuKey]
	keys := make([]string, 0, len(reqs))
	for res := range reqs {
		if n.ChipTopos[res] == nil {
			continue
		}
		if hasNPU != (res == npuKey) {
			continue
		}
		keys = append(keys, res)
	}
	sort.Strings(keys)
	return keys
}

// Topology linkage modes, decided only by the per-card |AffectedNPU| count.
const (
	fullMeshAffectedNPUNum = 8
	pairedAffectedNPUNum   = 2
)

// pairedGroupCardNum is the card count of one paired1to1 group (two per pair).
const pairedGroupCardNum = 2

// The three linkage-mode states reported by dpuLinkageMode. Exported so
// packages outside plugin (e.g. the chip handler's preempt path) can decide
// per resource whether the DPU tree needs joint eviction verification:
// paired1to1 is implied by the NPU side, fullMesh and unknown are not.
const (
	LinkageFullMesh   = "fullMesh"
	LinkagePaired1to1 = "paired1to1"
	LinkageUnknown    = "unknown"
)

// dpuLinkageMode classifies the DPU topology by the per-card |AffectedNPU|
// count only: uniform 8 → fullMesh, uniform 2 → paired1to1, anything else →
// unknown. hrn index parsing never takes part in mode detection.
func (n *NPUNode) dpuLinkageMode(res string) string {
	cards := n.DpuCards[res]
	if len(cards) == 0 {
		return LinkageUnknown
	}
	num := len(cards[0].AffectedNPU)
	for _, card := range cards[1:] {
		if len(card.AffectedNPU) != num {
			return LinkageUnknown
		}
	}
	switch num {
	case fullMeshAffectedNPUNum:
		return LinkageFullMesh
	case pairedAffectedNPUNum:
		return LinkagePaired1to1
	default:
		return LinkageUnknown
	}
}

// dpuLinkageSatisfied gates mixed tasks on the topology mode: fullMesh has no
// ratio constraint, paired1to1 requires N == D, unknown refuses outright (no
// fail-open fallback). Pure-NPU and pure-DPU requests never pass through this
// gate.
func (n *NPUNode) dpuLinkageSatisfied(reqs util.ReqRequests) (bool, string) {
	npuKey := n.NPUResKey()
	npuReq, hasNPU := reqs[npuKey]
	if !hasNPU {
		return true, ""
	}
	dpuKeys := make([]string, 0, len(reqs))
	for res := range reqs {
		if res != npuKey {
			dpuKeys = append(dpuKeys, res)
		}
	}
	if len(dpuKeys) == 0 {
		return true, ""
	}
	sort.Strings(dpuKeys)
	for _, res := range dpuKeys {
		switch mode := n.dpuLinkageMode(res); mode {
		case LinkageFullMesh:
			// no ratio constraint: NPU and DPU fits stand on their own
		case LinkagePaired1to1:
			if npuReq.ReqNum != reqs[res].ReqNum {
				return false, fmt.Sprintf("paired1to1 needs npu<%d> == dpu<%d>",
					npuReq.ReqNum, reqs[res].ReqNum)
			}
		default:
			klog.V(util.LogWarningLev).Infof("dpuLinkageSatisfied node<%s> res<%s> unknown topology, refusing mixed task",
				n.Name, res)
			return false, fmt.Sprintf("res<%s> unknown dpu topology, refusing mixed task", res)
		}
	}
	return true, ""
}

// DpuLinkageSatisfied exposes the mixed-task linkage gate to other packages
// (the chip handler's preempt path) without duplicating the rule.
func (n *NPUNode) DpuLinkageSatisfied(reqs util.ReqRequests) (bool, string) {
	return n.dpuLinkageSatisfied(reqs)
}

// FitByReqs evaluates the requests against the node's trees: mixed requests
// pass the linkage gate then fit the DPU and NPU trees. excluded carries the
// per-resource backoff views. Returns the worst fit class and the binding
// resource key ("" when nothing paired). Pure-DPU requests are out of scope
// (rejected by the predicate) and fail closed here.
func (n *NPUNode) FitByReqs(reqs util.ReqRequests, excluded map[string]map[int]struct{}) (topo.FitClass, string) {
	if n == nil || len(reqs) == 0 {
		return topo.FitFailed, ""
	}
	npuKey := n.NPUResKey()
	if _, hasNPU := reqs[npuKey]; hasNPU {
		return n.fitMixedReqs(reqs, excluded, npuKey)
	}
	return topo.FitFailed, ""
}

// fitMixedReqs fits a mixed task: the dpu linkage must be satisfied first,
// then every dpu tree fits with evictable cards surfaced as FitEvict and the
// npu tree fits last. A DPU tree that cannot satisfy the
// demand even after evicting all of its occupied leaves still returns FitFailed
// and blocks the node; the actual preempt stage (mixedJointEvict) verifies the
// eviction promise against the real preemptees before any eviction starts.
func (n *NPUNode) fitMixedReqs(reqs util.ReqRequests, excluded map[string]map[int]struct{},
	npuKey string) (topo.FitClass, string) {
	if ok, reason := n.dpuLinkageSatisfied(reqs); !ok {
		return topo.FitFailed, npuKey + ": " + reason
	}
	dpuKeys := make([]string, 0, len(reqs))
	for res := range reqs {
		if res != npuKey {
			dpuKeys = append(dpuKeys, res)
		}
	}
	sort.Strings(dpuKeys)
	for _, res := range dpuKeys {
		root := n.ChipTopos[res]
		req := reqs[res]
		if root == nil || req == nil {
			return topo.FitFailed, res
		}
		if fit := root.Exclude(excluded[res]).Fit(req); fit != topo.FitNormal {
			return fit, res
		}
	}
	root := n.ChipTopos[npuKey]
	if root == nil {
		return topo.FitFailed, npuKey
	}
	return root.Exclude(excluded[npuKey]).Fit(reqs[npuKey]), npuKey
}

// dpuHcaIndex parses the numeric suffix of a card's HcaName, reported as
// <hca-name>_<idx> (e.g. hrn5_0 → 0).
func dpuHcaIndex(hca string) (int, bool) {
	sep := strings.LastIndex(hca, "_")
	if sep < 0 {
		return 0, false
	}
	idx, err := strconv.Atoi(hca[sep+1:])
	if err != nil {
		return 0, false
	}
	return idx, true
}

// dpuGroup is one paired1to1 pair of the SERVER topology: pairedGroupCardNum
// cards sharing one AffectedNPU. The pair's NPU ids are ascending and its
// cards ascending by DPU id (HcaName suffix), so the smaller DPU id serves
// the smaller NPU id and the larger DPU id the larger NPU id — the pairing
// contract shared by the forward picker and the inverse fault linkage.
type dpuGroup struct {
	npus  []int     // the pair's NPU ids, ascending
	cards []DpuCard // the pair's cards, ascending by DPU id
}

// groupDpuCardsByAffectedNPU groups the resource's card table into paired1to1
// pairs: every pairedGroupCardNum cards share the same AffectedNPU (a slice
// of pairedAffectedNPUNum NPU ids). A card's DPU id is the number after the
// last underscore of its HcaName; within a pair the smaller DPU id serves the
// smaller NPU id and the larger DPU id the larger NPU id. Shared by the
// forward picker (DpuCardsForNPUByIndex) and the inverse fault linkage
// (FaultyDpuLinkedNPUs). A card without AffectedNPU or with an unparsable
// HcaName is a grouping error.
func (n *NPUNode) groupDpuCardsByAffectedNPU(res string) (map[string]dpuGroup, error) {
	// the pair is keyed by its AffectedNPU; the ids are sorted so the CM
	// report order cannot split one pair into two different keys. Each member
	// carries the DPU id parsed once during validation, so the ordering below
	// never re-parses (or discards) a parse result.
	type pairedCard struct {
		card DpuCard
		id   int
	}
	pairs := make(map[string][]pairedCard, len(n.DpuCards[res])/pairedGroupCardNum)
	npusByKey := make(map[string][]int, len(n.DpuCards[res])/pairedGroupCardNum)
	for _, card := range n.DpuCards[res] {
		// a card without AffectedNPU or an unparsable DPU id cannot enter any
		// pair; skipping it would silently shift the pairing — fail instead
		if len(card.AffectedNPU) == 0 {
			return nil, fmt.Errorf("dpu card<%s> has no affected npu", card.Identity)
		}
		id, ok := dpuHcaIndex(card.Identity)
		if !ok {
			return nil, fmt.Errorf("dpu card<%s> hca index unparsable", card.Identity)
		}
		pairNpus := append([]int(nil), card.AffectedNPU...)
		sort.Ints(pairNpus)
		key := fmt.Sprintf("%v", pairNpus)
		pairs[key] = append(pairs[key], pairedCard{card: card, id: id})
		if _, seen := npusByKey[key]; !seen {
			npusByKey[key] = pairNpus
		}
	}
	groups := make(map[string]dpuGroup, len(pairs))
	for key, members := range pairs {
		// sort the pair's cards by ascending DPU id: combined with the pair's
		// ascending NPU ids this fixes the pairing — smaller DPU id serves the
		// smaller NPU id, larger DPU id the larger NPU id
		sort.Slice(members, func(i, j int) bool { return members[i].id < members[j].id })
		cards := make([]DpuCard, len(members))
		for i, member := range members {
			cards[i] = member.card
		}
		groups[key] = dpuGroup{npus: npusByKey[key], cards: cards}
	}
	return groups, nil
}

// DpuCardsForNPUByIndex resolves the paired1to1 exact pairing: within each
// AffectedNPU pair the smaller DPU id serves the smaller NPU id and the
// larger DPU id the larger one (e.g. hrn5_2/hrn5_7 over [0,1] → NPU 0→hrn5_2,
// NPU 1→hrn5_7). Malformed groups, duplicate/unparsable indexes and unmatched
// ids are errors — the pick is exact, never a guess. Cards return in
// selectedNpu order.
func (n *NPUNode) DpuCardsForNPUByIndex(res string, selectedNpu []int) ([]DpuCard, error) {
	if n == nil || len(selectedNpu) == 0 {
		return nil, errors.New(util.ArgumentError)
	}
	groups, err := n.groupDpuCardsByAffectedNPU(res)
	if err != nil {
		return nil, err
	}
	for key, g := range groups {
		if len(g.npus) != pairedAffectedNPUNum || len(g.cards) != pairedGroupCardNum {
			return nil, fmt.Errorf("dpu group<%s> npus<%v> cards<%d>: paired1to1 needs exactly two cards per npu pair",
				key, g.npus, len(g.cards))
		}
		first, okFirst := dpuHcaIndex(g.cards[0].Identity)
		if !okFirst {
			return nil, fmt.Errorf("dpu group<%s> hca index unparsable: %s", key, g.cards[0].Identity)
		}
		second, okSecond := dpuHcaIndex(g.cards[1].Identity)
		if !okSecond {
			return nil, fmt.Errorf("dpu group<%s> hca index unparsable: %s", key, g.cards[1].Identity)
		}
		if first == second {
			return nil, fmt.Errorf("dpu group<%s> has duplicate hca index <%d>", key, first)
		}
	}
	picked := make([]DpuCard, 0, len(selectedNpu))
	for _, id := range selectedNpu {
		var hit *DpuCard
		for _, g := range groups {
			if pos := sort.SearchInts(g.npus, id); pos < len(g.npus) && g.npus[pos] == id {
				hit = &g.cards[pos]
				break
			}
		}
		if hit == nil {
			return nil, fmt.Errorf("no dpu card pairs npu<%d> by affected npu group", id)
		}
		picked = append(picked, *hit)
	}
	return picked, nil
}

// FaultyDpuLinkedNPUs maps the unavailable DPU leaves of a resource back to the
// NPU ids they take down (paired1to1 only). Unavailable = isolation-faulty on
// the real tree ∪ the caller's strategy-excluded leaves; a blank EthName is
// never unavailability. Invalid groups fail soft (skipped) — the bind-time
// exact pairing stays the hard backstop.
func (n *NPUNode) FaultyDpuLinkedNPUs(res string, excluded map[int]struct{}) map[int]struct{} {
	linked := make(map[int]struct{})
	if n == nil || n.dpuLinkageMode(res) != LinkagePaired1to1 {
		return linked
	}
	groups, err := n.groupDpuCardsByAffectedNPU(res)
	if err != nil {
		return linked
	}
	unavailable := make(map[int]struct{}, len(excluded))
	if root := n.ChipTopos[res]; root != nil {
		for leaf := range root.FaultChips() {
			unavailable[leaf] = struct{}{}
		}
	}
	for leaf := range excluded {
		unavailable[leaf] = struct{}{}
	}
	for leaf := range unavailable {
		for _, g := range groups {
			for i := range g.cards {
				if g.cards[i].LeafID != leaf {
					continue
				}
				if i < len(g.npus) {
					linked[g.npus[i]] = struct{}{}
				}
				break
			}
		}
	}
	return linked
}

// BookDpuCards picks and allocates the DPU leaves of a mixed task by topology
// mode: fullMesh selects freely on the backoff view, paired1to1 books the exact
// group-position cards of the selected NPU ids, unknown refuses. Selection runs
// on the view (Exclude clones when non-empty) but booking replays TryAllocate
// on the real tree, so the occupancy survives the discarded clone and later
// tasks cannot double-book. Any failure rolls back every allocation made here.
// Returns the picked leaf ids and their HcaName identities in pick order.
func (n *NPUNode) BookDpuCards(res string, uid string, selectedNpu []int,
	req *util.Request, excluded map[string]map[int]struct{}) ([]int, []string, error) {
	if n == nil || req == nil || req.ReqNum <= 0 {
		return nil, nil, errors.New(util.ArgumentError)
	}
	root := n.ChipTopos[res]
	if root == nil {
		return nil, nil, fmt.Errorf("no dpu tree for res<%s>", res)
	}
	view := root.Exclude(excluded[res])
	mode := n.dpuLinkageMode(res)
	picked, err := n.pickDpuCards(res, req, view, mode, selectedNpu, excluded)
	if err != nil {
		return nil, nil, err
	}
	// booking replays on the real tree: the view clone would discard the
	// allocation, and the real tree rejects faulty/occupied leaves; TryAllocate
	// rolls back what it already took, so a failed book leaves no occupancy.
	if err := root.TryAllocate(uid, picked); err != nil {
		if mode == LinkagePaired1to1 {
			return nil, nil, fmt.Errorf("paired1to1 dpu cards unavailable for npu<%v>: %v", selectedNpu, err)
		}
		return nil, nil, err
	}
	hcaNames, err := n.dpuCardIdentities(res, picked)
	if err != nil {
		return nil, nil, err
	}
	return picked, hcaNames, nil
}

// pickDpuCards dispatches the card selection by topology mode: fullMesh picks
// freely on the backoff view, paired1to1 binds the exact hrn-index cards of
// the selected NPU ids, unknown refuses.
func (n *NPUNode) pickDpuCards(res string, req *util.Request, view *topo.ChipNode,
	mode string, selectedNpu []int, excluded map[string]map[int]struct{}) ([]int, error) {
	switch mode {
	case LinkageFullMesh:
		picked := view.SelectChips(req)
		if len(picked) < req.ReqNum {
			return nil, fmt.Errorf("only %d dpu cards selectable on res<%s>, want %d",
				len(picked), res, req.ReqNum)
		}
		return picked, nil
	case LinkagePaired1to1:
		cards, err := n.DpuCardsForNPUByIndex(res, selectedNpu)
		if err != nil {
			return nil, err
		}
		if len(cards) != req.ReqNum {
			return nil, fmt.Errorf("paired1to1 resolved %d dpu cards for %d selected npu, want %d",
				len(cards), len(selectedNpu), req.ReqNum)
		}
		picked := make([]int, 0, len(cards))
		for _, card := range cards {
			// policy-withheld targets must fail here: the real-tree replay
			// checks occupancy/faults only, so the view exclusion is explicit
			if _, blocked := excluded[res][card.LeafID]; blocked {
				return nil, fmt.Errorf("paired1to1 dpu cards unavailable for npu<%v>: leaf<%d> withheld by backoff policy",
					selectedNpu, card.LeafID)
			}
			picked = append(picked, card.LeafID)
		}
		return picked, nil
	default:
		return nil, fmt.Errorf("res<%s> unknown dpu topology, refusing mixed task", res)
	}
}

// dpuCardIdentities resolves the HcaName identity of every picked leaf.
func (n *NPUNode) dpuCardIdentities(res string, picked []int) ([]string, error) {
	hcaNames := make([]string, 0, len(picked))
	for _, leaf := range picked {
		hcaName, ok := n.LeafIdentity(res, leaf)
		if !ok {
			return nil, fmt.Errorf("dpu leaf<%d> has no identity", leaf)
		}
		hcaNames = append(hcaNames, hcaName)
	}
	return hcaNames, nil
}

// DpuEthNames returns the eth names of the given DPU leaves in order (the leaf
// id == sorted-position contract). A leaf without a card yields an empty
// entry; callers decide the fail-soft behavior.
func (n *NPUNode) DpuEthNames(res string, leaves []int) []string {
	if n == nil {
		return nil
	}
	cards := n.DpuCards[res]
	names := make([]string, 0, len(leaves))
	for _, leaf := range leaves {
		if leaf < 0 || leaf >= len(cards) {
			names = append(names, "")
			continue
		}
		names = append(names, cards[leaf].EthName)
	}
	return names
}

// ReleaseDpu rolls back the task's DPU occupancy on every DPU tree; trees the
// task never owned are a no-op (debug-logged only).
func (n *NPUNode) ReleaseDpu(uid string) {
	if n == nil {
		return
	}
	npuKey := n.NPUResKey()
	for res, root := range n.ChipTopos {
		if res == npuKey {
			continue
		}
		if err := root.Rollback(uid); err != nil {
			klog.V(util.LogDebugLev).Infof("ReleaseDpu node<%s> res<%s> uid<%s>: %v", n.Name, res, uid, err)
		}
	}
}

// ParseChipTopology parses the node huawei.com/npu.topology annotation into
// the chip tree: the physically-existing cards from base-device-infos size the
// flat fallback when the annotation is missing, the tree is then pruned to
// those cards, and finally initialized with owners and states. Card ids
// referenced outside the built tree (health annotations, allocated chips) are
// ignored by Init instead of invalidating the whole tree.
func (n *NPUNode) ParseChipTopology(node *api.NodeInfo) {
	// DPU trees are built first on purpose: the NPU path below has early
	// returns and none of them may skip DPU tree building or leave a stale
	// DPU tree behind across sessions.
	n.parseDpuTopologies()
	n.buildChipPods(node)
	faults := n.parseDeviceHealthAnnotations()
	exist := n.realChipIDsFromBaseDeviceInfo()
	raw := n.topologyRaw(node, highestCardID(exist))
	key := n.NPUResKey()
	if n.ChipTopos == nil {
		n.ChipTopos = make(map[string]*topo.ChipNode, 1)
	}
	root := n.ChipTopos[key]
	if root == nil || root.Raw != raw {
		root = topo.ParseTopology(raw)
		n.ChipTopos[key] = root
		// keep the legacy ChipTopo field in sync while old readers still use it
		n.ChipTopo = root
	}
	if root == nil {
		klog.V(util.LogWarningLev).Infof("ParseChipTopology node<%s> topology parse failed, raw: %s", n.Name, raw)
		return
	}
	if !n.pruneChipTopology(raw, exist) {
		return
	}
	root = n.ChipTopos[key]
	root.Init(&faults, n.podErrorChipTimes(), n.buildOwners())
}

// topologyRaw returns the raw chip topology value, falling back to a flat
// topology when the annotation is absent. The fallback covers the greater of
// the node's npu capacity and maxCardID+1 for the physically-existing cards;
// maxCardID is -1 when base-device-infos is absent or empty, which falls back
// to capacity alone, so an entirely empty node still parses to nil.
func (n *NPUNode) topologyRaw(node *api.NodeInfo, maxCardID int) string {
	raw, exist := n.Annotation[util.TopologyAnnoKey]
	if !exist {
		count := getNPUCapacity(node)
		if maxCardID+1 > count {
			count = maxCardID + 1
		}
		raw = topo.BuildFlatTopology(count)
	}
	return raw
}

// pruneChipTopology rebuilds the tree with only the leaves that match the
// physically-existing cards, so a stale topology declaring more chips than the
// node actually owns can never over-admit jobs. Returns false and clears the
// NPU tree when no leaf survives; skipped when exist is empty (base-device-info
// absent or unparsable).
func (n *NPUNode) pruneChipTopology(raw string, exist map[int]struct{}) bool {
	if len(exist) == 0 {
		return true
	}
	pruned := n.ChipTopos[n.NPUResKey()].Prune(exist)
	if pruned == nil {
		klog.V(util.LogErrorLev).Infof("ParseChipTopology node<%s> topology has no surviving chip, raw: %s", n.Name, raw)
		delete(n.ChipTopos, n.NPUResKey())
		n.ChipTopo = nil
		return false
	}
	n.ChipTopos[n.NPUResKey()] = pruned
	n.ChipTopo = pruned
	return true
}

// buildChipPods indexes the node's npu tasks by their allocated chip ids.
func (n *NPUNode) buildChipPods(node *api.NodeInfo) {
	n.ChipPods = make(map[int]map[string]*v1.Pod)
	if node == nil {
		// no NodeInfo snapshot: nothing to index, the tree still parses
		return
	}
	for _, ti := range node.Tasks {
		if !util.IsNPUTask(ti) || ti.Pod == nil {
			continue
		}
		for _, chipID := range util.GetAllocatedChipIDsFromPod(ti.Pod) {
			if n.ChipPods[chipID] == nil {
				n.ChipPods[chipID] = make(map[string]*v1.Pod, util.MapInitNum)
			}
			n.ChipPods[chipID][string(ti.Pod.UID)] = ti.Pod
		}
	}
}

// parseDeviceHealthAnnotations collects the node's card-health state from its
// card annotations into the node-level chip-fault sets. Silent-fault and
// sub-healthy cards are recorded on the ChipNode as node-level static state;
// whether they are withheld is decided later per job via its tolerance.
func (n *NPUNode) parseDeviceHealthAnnotations() topo.NodeFaultChips {
	var faults topo.NodeFaultChips
	for key, val := range n.Annotation {
		pre, ok := cardAnnoNpuPre(key)
		if !ok {
			continue
		}
		if strings.HasSuffix(key, util.DeviceFaultCmKeySuffix) {
			silent, subHealth := faultCardsFromAnno(val, pre)
			for id := range silent {
				if faults.Silent == nil {
					faults.Silent = make(map[int]struct{})
				}
				faults.Silent[id] = struct{}{}
			}
			for id := range subHealth {
				if faults.SubHealth == nil {
					faults.SubHealth = make(map[int]struct{})
				}
				faults.SubHealth[id] = struct{}{}
			}
			continue
		}
		for id := range util.ParseDevList(val, pre) {
			switch {
			case strings.HasSuffix(key, util.NPUUnhealthySuffix):
				if faults.Faulty == nil {
					faults.Faulty = make(map[int]struct{})
				}
				faults.Faulty[id] = struct{}{}
			case strings.HasSuffix(key, util.NPUNetworkUnhealthy):
				if faults.NetUnh == nil {
					faults.NetUnh = make(map[int]struct{})
				}
				faults.NetUnh[id] = struct{}{}
			}
		}
	}
	return faults
}

// faultCardsFromAnno parses the -Fault annotation (a JSON array of device
// faults) once and returns the chip-id sets of the cards whose fault handling
// is SilentFault and SubHealthFault respectively. Per the ClusterD interface
// the fault_level and fault_handling fields are functionally identical, so a
// single FaultHandling comparison covers both the silent-fault and the
// sub-healthy entries.
func faultCardsFromAnno(val, pre string) (silent, subHealth map[int]struct{}) {
	silent = make(map[int]struct{})
	subHealth = make(map[int]struct{})
	var faults []k8s.FaultDeviceList
	if err := json.Unmarshal([]byte(val), &faults); err != nil {
		return silent, subHealth
	}
	for _, fault := range faults {
		if fault.NPUName == "" {
			continue
		}
		var target map[int]struct{}
		switch fault.FaultHandling {
		case util.SilentFault:
			target = silent
		case util.SubHealthFault:
			target = subHealth
		default:
			continue
		}
		for id := range util.ParseDevList(fault.NPUName, pre) {
			target[id] = struct{}{}
		}
	}
	return silent, subHealth
}

// buildOwners maps each running pod's uid to its allocated chip ids; failed and
// succeeded pods keep no ownership so their chips can be reclaimed.
func (n *NPUNode) buildOwners() map[string][]int {
	owners := make(map[string][]int)
	for id, pods := range n.ChipPods {
		for uid, pod := range pods {
			if pod != nil && pod.Status.Phase != v1.PodFailed && pod.Status.Phase != v1.PodSucceeded {
				owners[uid] = append(owners[uid], id)
			}
		}
	}
	return owners
}

// ChipIDsFromCardNames converts physical card names (e.g. "Ascend910-0") into
// chip ids using the node's chip-kind prefix, skipping names that do not match.
func (n NPUNode) ChipIDsFromCardNames(cards []string) map[int]struct{} {
	res := make(map[int]struct{})
	chipKind, err := n.GetChipKindFromNpuNode()
	if err != nil {
		return res
	}
	pre, ok := cardAnnoNpuPre(util.HwPreName + chipKind)
	if !ok {
		return res
	}
	for _, card := range cards {
		for id := range util.ParseDevList(card, pre) {
			res[id] = struct{}{}
		}
	}
	return res
}

// podErrorChipTimes converts the node's pod-error card records (card name ->
// failure unix second) into chip-id -> failure unix second, resolving card
// names to chip ids the same way ChipIDsFromCardNames does. A later failure
// time wins when several cards map to the same chip id.
func (n *NPUNode) podErrorChipTimes() map[int]int64 {
	res := make(map[int]int64)
	for card, faultTime := range cache.PodErrorCards(n.Name) {
		for id := range n.ChipIDsFromCardNames([]string{card}) {
			if existing, ok := res[id]; !ok || faultTime > existing {
				res[id] = faultTime
			}
		}
	}
	return res
}

// RefreshPodErrorTime re-reads the pod-error cache and writes the latest
// chip-id -> failure time onto the node's NPU chip tree. It is called after the
// fault handler records the current session's pod-error cards, so the pod-error
// backoff reflects this session's failures instead of the previous session's.
func (n *NPUNode) RefreshPodErrorTime() {
	if n == nil || n.NPUChipTopo() == nil {
		return
	}
	n.NPUChipTopo().SetPodErrorTimes(n.podErrorChipTimes())
}

// cardAnnoNpuPre
func cardAnnoNpuPre(key string) (string, bool) {
	family := strings.TrimPrefix(key, util.HwPreName)
	family = strings.TrimSuffix(family, util.NPUUnhealthySuffix)
	family = strings.TrimSuffix(family, util.NPUNetworkUnhealthy)
	family = strings.TrimSuffix(family, util.DeviceFaultCmKeySuffix)
	switch family {
	case "Ascend910", "Ascend910b":
		return util.NPU910CardNamePre, true
	case "Ascend310P":
		return util.NPU310PCardNamePre, true
	case "Ascend310":
		return util.NPU310CardNamePre, true
	case "npu":
		return util.NPUCardNamePre, true
	}
	return "", false
}

// realChipIDsFromBaseDeviceInfo returns the set of physically-existing card ids
// recorded in the huawei.com/npu.base-device-infos annotation. Device names are
// "<cardType>-<id>" (e.g. "Ascend910-0", "Ascend950-<phyID>"); the id is the
// last non-empty dash segment, mirroring buildPhyIdToDeviceIdMap. The set sizes
// the flat fallback and prunes the parsed tree; an empty map is returned when
// the annotation is absent or unparsable, so callers fall back to capacity
// sizing and skip pruning.
func (n *NPUNode) realChipIDsFromBaseDeviceInfo() map[int]struct{} {
	ids := make(map[int]struct{})
	if n == nil || len(n.BaseDeviceInfo) == 0 {
		return ids
	}
	devInfoMap := make(map[string]util.NpuBaseInfo)
	if err := json.Unmarshal([]byte(n.BaseDeviceInfo), &devInfoMap); err != nil {
		klog.V(util.LogErrorLev).Infof("realChipIDsFromBaseDeviceInfo node<%s> unmarshal base device info failed: %v", n.Name, err)
		return ids
	}
	for dev := range devInfoMap {
		parts := strings.Split(dev, "-")
		if len(parts) != SplitedLength {
			klog.V(util.LogWarningLev).Infof("Node %s device <%s> is invalid because it is not composed of two"+
				" parts separated by a hyphen (-)", n.Name, dev)
			continue
		}
		id, err := strconv.Atoi(parts[1])
		if err != nil {
			klog.V(util.LogErrorLev).Infof("realChipIDsFromBaseDeviceInfo node<%s> parse device name %s failed: %v", n.Name, dev, err)
			continue
		}
		ids[id] = struct{}{}
	}
	return ids
}

// highestCardID returns the highest card id in the set, or -1 when it is empty.
func highestCardID(ids map[int]struct{}) int {
	maxID := -1
	for id := range ids {
		if id > maxID {
			maxID = id
		}
	}
	return maxID
}

// getNPUNodeAddress get npu node address
func getNPUNodeAddress(npuNode *api.NodeInfo) string {
	for _, addr := range npuNode.Node.Status.Addresses {
		if addr.Type == v1.NodeInternalIP {
			return addr.Address
		}
	}
	return ""
}

func (n *NPUNode) getUsedResourceQuotaMap(topStrArray []string) map[string]softShareDevResourceQuota {
	topUsedResourceQuotaMap := make(map[string]softShareDevResourceQuota)
	for _, cardStr := range topStrArray {
		topUsedResourceQuotaMap[cardStr] = softShareDevResourceQuota{aicoreQuota: 0, hbmQuota: 0}
	}
	for _, taskInfo := range n.Tasks {
		aicoreQuotaAnno, existAicoreQuotaAnno := taskInfo.Pod.Annotations[util.SchedulerSoftShareDevAicoreQuotaKey]
		hbmQuotaAnno, existHbmQuotaAnno := taskInfo.Pod.Annotations[util.SchedulerSoftShareDevHbmQuotaKey]
		ascendReal, existAscendReal := taskInfo.Pod.Annotations[util.AscendNPUPodRealUse]
		if !existAicoreQuotaAnno || !existHbmQuotaAnno || !existAscendReal {
			continue
		}
		aicoreQuota, err := strconv.Atoi(aicoreQuotaAnno)
		if err != nil {
			klog.V(util.LogErrorLev).Infof("GetNewNPUNodeAnnotation err: %s.", err.Error())
			continue
		}
		hbmQuota, err := strconv.Atoi(hbmQuotaAnno)
		if err != nil {
			klog.V(util.LogErrorLev).Infof("GetNewNPUNodeAnnotation err: %s.", err.Error())
			continue
		}
		tmpUsedResourceQuota := topUsedResourceQuotaMap[ascendReal]
		topUsedResourceQuotaMap[ascendReal] = softShareDevResourceQuota{
			aicoreQuota: tmpUsedResourceQuota.aicoreQuota + aicoreQuota,
			hbmQuota:    tmpUsedResourceQuota.hbmQuota + hbmQuota}
	}
	return topUsedResourceQuotaMap
}

func (n *NPUNode) getChipMemoryFromNodeLabel() int {
	chipMemory, ok := util.GetLabelValue(n.Label, util.NPUChipMemoryLabelKey, util.NPUChipMemoryLabelKeyDeprecated)
	if !ok {
		return 0
	}
	npuChipMemoryLabel := strings.Replace(chipMemory, "G", "", -1)
	npuChipMemory, err := strconv.Atoi(npuChipMemoryLabel)
	if err != nil {
		klog.V(util.LogErrorLev).Infof("GetNewNPUNodeAnnotation err: %s.", err.Error())
		return 0
	}
	return npuChipMemory
}

// GetNewNPUNodeAnnotation get new annotation after allocate
func (n *NPUNode) GetNewNPUNodeAnnotation(usedTop []int, resourceName, resourceNamePre string) (string, error) {
	if n == nil || len(usedTop) == 0 || resourceName == "" || resourceNamePre == "" {
		klog.V(util.LogInfoLev).Infof("GetNewNPUNodeAnnotation failed: %s.", util.ArgumentError)
		return "", errors.New(util.ArgumentError)
	}
	annotation, ok := n.Annotation[resourceName]
	if !ok {
		err := fmt.Errorf("node<%s> not have resource<%s>", n.Name, resourceName)
		klog.V(util.LogErrorLev).Infof("GetNewNPUNodeAnnotation err: %s.", err.Error())
		return "", err
	}
	if annotation == "" {
		return "", nil
	}
	usedSet := sets.NewInt(usedTop...)
	topStrArray := strings.Split(annotation, ",")
	topUsedResourceQuotaMap := n.getUsedResourceQuotaMap(topStrArray)
	npuChipMemory := n.getChipMemoryFromNodeLabel()
	var newTopStrArray []string
	for _, cardStr := range topStrArray {
		v := strings.TrimPrefix(cardStr, resourceNamePre)
		cardInt, err := strconv.Atoi(v)
		if err != nil {
			klog.V(util.LogErrorLev).Infof("ChangeTopToIntArray conv failed %v.", err)
			return "", err
		}
		if !usedSet.Has(cardInt) {
			newTopStrArray = append(newTopStrArray, cardStr)
		} else {
			softShareDevEnable, ok := n.Label[util.SchedulerSoftShareDevEnableNodeLabel]
			if !ok || softShareDevEnable != "true" {
				continue
			}
			if topUsedResourceQuota, exists := topUsedResourceQuotaMap[cardStr]; exists &&
				(topUsedResourceQuota.aicoreQuota >= util.MaxAicoreQuota ||
					topUsedResourceQuota.hbmQuota >= npuChipMemory*util.MBPerGB) {
				continue
			}
			newTopStrArray = append(newTopStrArray, cardStr)
		}
	}
	newTopStr := strings.Join(newTopStrArray, ",")
	return newTopStr, nil
}

// checkNPUResourceStable check resource stabilize.
func (n NPUNode) checkNPUResourceStable(vcJob SchedulerJob) error {
	if vcJob.IsVJob() {
		klog.V(util.LogDebugLev).Infof("%s is vNPU job no need check %s stable in frame.", vcJob.Name, n.Name)
		return nil
	}

	k := vcJob.ReqNPUName
	iNum, iOK := n.Idle[v1.ResourceName(k)]
	cNum, cOK := n.Capability[v1.ResourceName(k)]
	nodeA, aOK := n.Annotation[k]
	if iOK != true || aOK != true || cOK != true {
		return fmt.Errorf("not has(or not same) %s", k)
	}

	sSlice := strings.Split(nodeA, ",")
	length := len(sSlice)
	if length == 1 && sSlice[0] == "" {
		length = 0
	}
	// public fault occurred, device info <= k8s
	if length > int(iNum/util.NPUHexKilo) || length > int(cNum/util.NPUHexKilo) {
		return fmt.Errorf("%s not stable:device-info is <%d> but k8s is <%d>", k, length, int(iNum/util.NPUHexKilo))
	}
	if int(iNum/util.NPUHexKilo) > int(cNum/util.NPUHexKilo) {
		return fmt.Errorf("%s is not stable because of capability=%d < allocatable=%d", n.Name,
			int(cNum/util.NPUHexKilo), int(iNum/util.NPUHexKilo))
	}
	return nil
}

// updateNPUNodeDeviceInfos return true if device info was updated, else return false
func (n *NPUNode) updateNPUNodeDpuInfos(dpuInfo k8s.DpuInfoWithNode) {
	if dpuInfo.UpdateTime == 0 {
		klog.V(util.LogDebugLev).Infof("node %s dpu info is empty, skip", n.Name)
		return
	}
	dpuData, err := json.Marshal(dpuInfo.DpuInfoCfg)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("marshal dpu info for node %s failed: %s", n.Name, err)
		return
	}
	if n.Annotation == nil {
		n.Annotation = make(map[string]string)
	}
	n.Annotation[util.DpuInfoAnnoKey] = string(dpuData)
	klog.V(util.LogDebugLev).Infof("update dpu info for node<%s>, updateTime: %d", n.Name, dpuInfo.UpdateTime)
}

// updateNPUNodeDeviceInfos return true if device info was updated, else return false
func (n *NPUNode) updateNPUNodeDeviceInfos(data k8s.NodeDeviceInfoWithID) {
	if n.devInfoUpdateTime >= data.UpdateTime {
		klog.V(util.LogDebugLev).Infof("device info is not update, skip refresh cache")
		return
	}
	n.SuperPodID = data.SuperPodID
	n.RackID = data.RackID
	n.updateNPUNodeDeviceInfosWithVolcanoCache(data, data.UpdateTime)

	n.devInfoUpdateTime = data.UpdateTime
	klog.V(util.LogDebugLev).Infof("update device info for node<%s> annotations: %v", n.Name, n.Annotation)
	return
}

func (n *NPUNode) updateNPUNodeDeviceInfosWithVolcanoCache(data k8s.NodeDeviceInfoWithID, updateTime int64) {
	unhealthyCard := ""
	for k, v := range n.Annotation {
		if strings.HasSuffix(k, util.NPUUnhealthySuffix) {
			unhealthyCard = v
			break
		}
	}
	for k, v := range data.DeviceList {
		// if k does not represent huawei.com/Ascend910/310/310P continue
		if len(strings.Split(k, "-")) > 1 {
			n.Annotation[k] = v
			continue
		}
		// if time interval over 10s continue
		if updateTime-n.devInfoUpdateTime > deviceInfoForceUpdateInterval {
			n.Annotation[k] = v
			continue
		}
		n.Annotation[k] = n.getRealHealthyDeviceList(k, n.Annotation[k], v, unhealthyCard)
	}
}

func (n *NPUNode) getRealHealthyDeviceList(deviceKey, oldList, newList, oldUnhealthyCard string) string {
	// if cache card list is empty or device info is empty. update by device info
	if len(oldList) == 0 || len(newList) == 0 {
		return newList
	}
	newDeviceList := strings.Split(newList, ",")
	oldDeviceList := strings.Split(oldList, ",")
	oldUnhealthyList := strings.Split(oldUnhealthyCard, ",")

	// if cache is not equal k8s or device info is equal k8s. update by device info
	if int(n.Idle[v1.ResourceName(deviceKey)]/util.NPUHexKilo) != len(oldDeviceList) ||
		int(n.Idle[v1.ResourceName(deviceKey)]/util.NPUHexKilo) == len(newDeviceList) {
		return newList
	}
	oldDevices := make(map[string]struct{})
	for _, device := range oldDeviceList {
		oldDevices[device] = struct{}{}
	}
	oldUnhealthyDevices := make(map[string]struct{})
	for _, device := range oldUnhealthyList {
		oldUnhealthyDevices[device] = struct{}{}
	}

	var deviceListCache []string
	for _, newDevice := range newDeviceList {
		_, existInOld := oldDevices[newDevice]
		_, existInUnhealthy := oldUnhealthyDevices[newDevice]
		if !existInOld && !existInUnhealthy {
			continue
		}
		deviceListCache = append(deviceListCache, newDevice)
	}
	klog.V(util.LogWarningLev).Infof("update device info for node<%s> annotations: %#v", n.Name, deviceListCache)
	return strings.Join(deviceListCache, ",")
}

// syncAnnotation 4 parts, 1 v1.node annotations, 2 last session device infos, 3 switch info, 4 noded info
func (n *NPUNode) syncAnnotation(npuNode *api.NodeInfo, nodeInfoOfNodeD k8s.NodeDNodeInfo,
	switchInfo k8s.SwitchFaultInfo) {
	klog.V(util.LogDebugLev).Infof("nodeInfoOfNodeD: %v, switchInfo: %v", nodeInfoOfNodeD, switchInfo)
	existAnno := make(map[string]string)
	// 1. sync v1.node annotations
	for k, v := range npuNode.Node.Annotations {
		existAnno[k] = v
	}
	// 2. last session device infos
	for annoKey, annoValue := range n.Annotation {
		if util.IsNPUDeviceInfoAnnotation(annoKey) {
			existAnno[annoKey] = annoValue
			continue
		}
	}
	// 3. switch info
	existAnno[util.SwitchNodeHealtyStatuskey] = switchInfo.NodeStatus
	n.SwitchFaultCode = switchInfo.FaultCode
	n.SwitchFaultLevel = switchInfo.FaultLevel
	// 4. noded info. adding noded reported info into NPUNode.Annotation including node healthy status
	// when there are no faults on the node, node info cm does not exist
	n.NodeFaultList = make([]k8s.FaultDevList, 0, len(nodeInfoOfNodeD.FaultDevList))
	for _, faultDev := range nodeInfoOfNodeD.FaultDevList {
		var tmpList k8s.FaultDevList
		tmpList.FaultLevel = faultDev.FaultLevel
		tmpList.FaultCode = faultDev.FaultCode
		tmpList.DeviceType = faultDev.DeviceType
		tmpList.DeviceId = faultDev.DeviceId
		n.NodeFaultList = append(n.NodeFaultList, tmpList)
	}
	if existAnno[util.NodeHealthyStatusKey] == util.NodeUnHealthy {
		n.Annotation = existAnno
		return
	}
	if nodeInfoOfNodeD.NodeStatus != "" {
		existAnno[util.NodeHealthyStatusKey] = nodeInfoOfNodeD.NodeStatus
	} else {
		existAnno[util.NodeHealthyStatusKey] = util.NodeHealthyByNodeD
	}
	n.Annotation = existAnno
}

// getNeedInitNodeList init all nodes in ssn.
func (sHandle *ScheduleHandler) getNeedInitNodeList(ssn *framework.Session) []*api.NodeInfo {
	if sHandle == nil || sHandle.FrameAttr.KubeClient == nil {
		return ssn.NodeList
	}
	nodeList := make([]*api.NodeInfo, 0)
	indexer := sHandle.FrameAttr.informerFactory.Core().V1().Nodes().Informer().GetIndexer()
	for nodeName := range sHandle.Nodes {
		if _, exist := ssn.Nodes[nodeName]; exist {
			continue
		}
		klog.V(util.LogWarningLev).Infof("node <%s> is not in session when initializing,"+
			"maybe node is deleted or not ready", nodeName)
		obj, exist, err := indexer.GetByKey(nodeName)
		if err != nil || !exist {
			klog.V(util.LogWarningLev).Infof("node <%s> is not in informer indexer, maybe is deleted", nodeName)
			continue
		}
		// nNode: type is NPUNode; vNode: type is *v1.Node
		vNode, ok := obj.(*v1.Node)
		if !ok || !util.IsNodeReady(vNode) {
			klog.V(util.LogWarningLev).Infof("node <%s> is real notready", nodeName)
			continue
		}
		nodeList = append(nodeList, api.NewNodeInfo(vNode))
	}

	for _, node := range ssn.NodeList {
		if !util.IsNodeReady(node.Node) {
			klog.V(util.LogWarningLev).Infof("node <%s> is real notready", node.Name)
			continue
		}
		nodeList = append(nodeList, node)
	}

	return nodeList
}

func (sHandle *ScheduleHandler) initNodesFromSsn(nodeList []*api.NodeInfo) {
	// 1.obtain device infos, and if node not in session, its device info should not keep in cache
	deviceInfos := k8s.GetDeviceInfosAndSetInformerStart(nodeList, sHandle.FrameAttr.UseClusterD,
		sHandle.FrameAttr.SelfMaintainAvailCard)
	// 2. obtain node infos of noded configmap
	nodeInfosOfNodeD := k8s.GetNodeDInfos(nodeList)
	// 3. obtain switch infos of switch configmap
	switchInfos := k8s.GetSwitchInfos(nodeList)
	// 4. obtain dpu infos of dpu-dp or clusterd configmap
	dpuInfos := k8s.GetDpuInfos(nodeList)

	newNodes := make(map[string]NPUNode)
	// apiNode: type is *api.NodeInfo
	// init node by node list and config infos
	for _, apiNode := range nodeList {
		// get npu node in map sHandle.Nodes, if exist get old node, if not exist get NPUNode{} for new node init
		node := sHandle.Nodes[apiNode.Name]
		if err := node.initNPUNodeByNodeInf(apiNode, deviceInfos[apiNode.Name], nodeInfosOfNodeD[apiNode.Name],
			switchInfos[apiNode.Name], dpuInfos[apiNode.Name], sHandle.FrameAttr.VJobTemplate); err != nil &&
			!strings.Contains(err.Error(), noneResourceErr) {
			klog.V(util.LogErrorLev).Infof("InitNodesFromSsn %s %s, not put in nodes.", apiNode.Name, err)
			continue
		}
		newNodes[apiNode.Name] = node
	}
	sHandle.Nodes = newNodes
}

func initScoreMap(nodes []*api.NodeInfo) map[string]float64 {
	scoreMap := make(map[string]float64, len(nodes))
	for _, node := range nodes {
		if reflect.ValueOf(node).IsNil() {
			continue
		}
		scoreMap[node.Name] = 0.0
	}
	return scoreMap
}
