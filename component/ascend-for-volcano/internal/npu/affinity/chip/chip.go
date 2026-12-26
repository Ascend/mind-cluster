/*
Copyright 2026 Huawei Technologies Co., Ltd.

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

package chip

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/cache"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/npu/affinity/chip/topo"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/internal/npu/base"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

const PolicyName = "chip-affinity"

const maxNodeNPUNum = 64

type chipHandler struct {
	base.NPUHandler
}

func New() base.AscendHandler {
	h := &chipHandler{}
	h.SetPluginName(PolicyName)
	h.SetMaxNodeNPUNum(maxNodeNPUNum)
	h.SetMaxCardNPUNum(1)
	return h
}

func ShouldUseAffinity(annotation, selector map[string]string) bool {
	if _, ok := annotation[util.SchedulePolicyAnnoKey]; ok {
		return false
	}
	if _, ok := selector[util.AcceleratorTypeKeyDeprecated]; ok {
		return false
	}
	return true
}

func (tp *chipHandler) ValidNPUJob() *api.ValidateResult {
	if tp == nil {
		err := errors.New(util.ArgumentError)
		return &api.ValidateResult{Pass: false, Reason: err.Error(), Message: err.Error()}
	}
	return nil
}

func (tp *chipHandler) CheckNodeNPUByTask(task *api.TaskInfo, node plugin.NPUNode) error {
	if tp == nil || task == nil {
		return errors.New(util.ArgumentError)
	}
	reqs := util.GetTaskReqs(task, node.Annotation, tp.ScheduleMode, tp.ParameterPlaneUnhealthyTolerance)
	if len(reqs) == 0 {
		// not an NPU/DPU task of this node: abstain
		return nil
	}
	root := node.NPUChipTopo()
	_, hasNPU := reqs[node.NPUResKey()]
	// a node reporting no NPU topology is still a valid target for pure-DPU
	// tasks; only NPU requests require the NPU tree
	if hasNPU && root == nil {
		return fmt.Errorf("%s node<%s> has no topology tree", util.NPUResourceUnavailableError, node.Name)
	}
	// Per-resource backoff views: the NPU view withholds silent-fault cards
	// within their tolerance window (card-level backoff) so the predicate
	// rejects the node when the healthy chips left cannot satisfy the request;
	// DPU views withhold strategy-excluded sub-healthy cards.
	excluded := tp.perResourceExcludedChips(node, reqs)
	fit, binding := node.FitByReqs(reqs, excluded)
	rootState := ""
	if root != nil {
		rootState = root.State()
	}
	// mixed scheduling evaluates the NPU tree and every requested DPU tree, so
	// the log shows the availability state of each resource tree
	states := make([]string, 0, len(reqs))
	for res := range reqs {
		state := "no-tree"
		if tree := node.ChipTopos[res]; tree != nil {
			state = tree.State()
		}
		states = append(states, res+":"+state)
	}
	sort.Strings(states)
	klog.V(util.LogDebugLev).Infof("%s CheckNodeNPUByTask task<%s> node<%s> reqs<%v> mode<%v> "+
		"allowNetUnhealthy<%v> fit<%v> binding<%s> chips[%s]", tp.GetPluginName(), task.Name,
		node.Name, reqs, tp.ScheduleMode, tp.ParameterPlaneUnhealthyTolerance, fit, binding, strings.Join(states, ","))
	switch fit {
	case topo.FitNormal:
		return nil
	case topo.FitEvict:
		return fmt.Errorf("%s node<%s> chips<%s> don't have enough free npu, req<%v> binding<%s>, "+
			"can be satisfied by eviction", util.NPUResourceShortageError, node.Name, rootState, reqs, binding)
	default: // topo.FitFailed
		return fmt.Errorf("%s node<%s> chips<%s> cannot satisfy task req<%v> binding<%s> even with eviction",
			util.NPUResourceUnavailableError, node.Name, rootState, reqs, binding)
	}
}

func (tp *chipHandler) ScoreBestNPUNodes(task *api.TaskInfo, nodes []*api.NodeInfo, scoreMap map[string]float64) error {
	if tp == nil || task == nil || len(nodes) == 0 || len(scoreMap) == 0 {
		return errors.New(util.ArgumentError)
	}
	// job-level net-unhealthy tolerance
	allow := tp.ParameterPlaneUnhealthyTolerance
	klog.V(util.LogDebugLev).Infof("%s ScoreBestNPUNodes task<%s> nodes<%d>",
		tp.GetPluginName(), task.Name, len(nodes))
	for _, node := range nodes {
		if node == nil {
			continue
		}
		nNode, ok := tp.Nodes[node.Name]
		if !ok {
			continue
		}
		reqs := util.GetTaskReqs(task, nNode.Annotation, tp.ScheduleMode, allow)
		if len(reqs) == 0 {
			continue
		}
		dominant := nNode.EvalResources(reqs)
		if len(dominant) == 0 {
			continue
		}
		// score the dominant tree (mixed tasks: the NPU tree; requests without
		// an NPU tree are out of scope and score zero)
		key := dominant[0]
		root := nNode.ChipTopos[key]
		if root == nil {
			continue
		}
		view := root.Exclude(tp.perResourceExcludedChips(nNode, reqs)[key])
		klog.V(util.LogDebugLev).Infof("%s ScoreBestNPUNodes node<%s> key<%s> chips[%s]",
			tp.GetPluginName(), node.Name, key, view.State())
		scoreMap[node.Name] = view.Score(reqs[key].ReqNum, allow)
	}
	return nil
}

func (tp *chipHandler) UseAnnotation(task *api.TaskInfo, node plugin.NPUNode) *plugin.NPUNode {
	if tp == nil || task == nil || task.Pod == nil || task.Pod.Annotations == nil {
		klog.V(util.LogErrorLev).Infof("%s UseAnnotation err: %s.", tp.GetPluginName(), util.ArgumentError)
		return nil
	}
	reqs := util.GetTaskReqs(task, node.Annotation, tp.ScheduleMode, tp.ParameterPlaneUnhealthyTolerance)
	excluded := tp.perResourceExcludedChips(node, reqs)
	npuReq, hasNPU := reqs[node.NPUResKey()]
	if !hasNPU {
		// Pure-DPU tasks are out of scope: the predicate rejects them before
		// binding, so fail defensively here.
		klog.V(util.LogErrorLev).Infof("%s UseAnnotation task<%s> node<%s> pure-dpu bind is not supported",
			tp.GetPluginName(), task.Name, node.Name)
		return nil
	}
	root := node.NPUChipTopo()
	if root == nil {
		klog.V(util.LogErrorLev).Infof("%s UseAnnotation task<%s> node<%s> has no topology tree",
			tp.GetPluginName(), task.Name, node.Name)
		return nil
	}
	klog.V(util.LogDebugLev).Infof("%s UseAnnotation task<%s> node<%s> reqs<%v> mode<%v> chips[%s]",
		tp.GetPluginName(), task.Name, node.Name, reqs, tp.ScheduleMode, root.State())
	// Select on a backoff view (silent-fault cards withheld), but register the
	// selection on the real tree so this session's occupancy stays consistent.
	view := root.Exclude(excluded[node.NPUResKey()])
	selected := view.SelectChips(npuReq)
	if len(selected) < npuReq.ReqNum {
		klog.V(util.LogErrorLev).Infof("%s UseAnnotation task<%s> node<%s> cannot select %d chips",
			tp.GetPluginName(), task.Name, node.Name, npuReq.ReqNum)
		return nil
	}
	klog.V(util.LogDebugLev).Infof("%s UseAnnotation task<%s> select %v", tp.GetPluginName(), task.Name, selected)
	if err := root.TryAllocate(string(task.Pod.UID), selected); err != nil {
		klog.V(util.LogErrorLev).Infof("%s UseAnnotation task<%s> node<%s> register chips %v: %v",
			tp.GetPluginName(), task.Name, node.Name, selected, err)
		return nil
	}
	// Book the DPU cards for mixed tasks; any failure rolls the NPU
	// allocation back so the node never carries a half-bound task.
	if !tp.bookDpuCards(task, node, reqs, selected, excluded) {
		if err := root.Rollback(string(task.Pod.UID)); err != nil {
			klog.V(util.LogWarningLev).Infof("%s UseAnnotation task<%s> node<%s> rollback npu chips: %v",
				tp.GetPluginName(), task.Name, node.Name, err)
		}
		return nil
	}
	tp.SetNPUTopologyToPodFn(task, selected, node)
	return tp.UpdateNodeInfo(node, selected)
}

// dpuNetworksAnno builds the multus-style k8s.v1.cni.cncf.io/networks value:
// one "ethName@ethName" entry per card, missing eth names skipped.
func dpuNetworksAnno(ethNames []string) string {
	entries := make([]string, 0, len(ethNames))
	for _, eth := range ethNames {
		if eth == "" {
			continue
		}
		entries = append(entries, eth+"@"+eth)
	}
	return strings.Join(entries, ",")
}

// perResourceExcludedChips builds the backoff view of every requested resource:
// the NPU view withholds silent-fault/pod-error/sub-healthy cards per the job's
// tolerance windows plus NPU ids served by unavailable DPU cards (DPU-fault
// linkage); DPU views withhold sub-healthy cards within the tolerance window —
// strategy gating for occupying tasks lives in rescheduling.
func (tp *chipHandler) perResourceExcludedChips(node plugin.NPUNode,
	reqs util.ReqRequests) map[string]map[int]struct{} {
	excluded := make(map[string]map[int]struct{}, len(reqs))
	npuKey := node.NPUResKey()
	var npuView map[int]struct{}
	if _, hasNPU := reqs[npuKey]; hasNPU {
		npuView = tp.excludedChipIDs(node)
	}
	for res := range reqs {
		if res == npuKey {
			continue
		}
		set := make(map[int]struct{})
		if root := node.ChipTopos[res]; root != nil && !tp.subHealthyToleranceAllows() {
			for id := range root.SubHealthChips(node.Name) {
				set[id] = struct{}{}
			}
		}
		excluded[res] = set
		// DPU-fault linkage: the unavailable cards' served NPU ids join
		// the NPU backoff view (paired1to1 only inside the helper).
		for id := range node.FaultyDpuLinkedNPUs(res, set) {
			if npuView == nil {
				npuView = make(map[int]struct{})
			}
			npuView[id] = struct{}{}
		}
	}
	if npuView != nil {
		excluded[npuKey] = npuView
	}
	return excluded
}

// bookDpuCards books the DPU cards of a mixed task: per requested DPU resource
// the node picks and allocates cards by topology mode (fullMesh picks freely on
// the backoff view, paired1to1 binds the hrn-index cards of the selected NPU
// ids), then writes huawei.com/dpu and the networks annotation. Failures roll
// back every DPU allocation made here and return false.
func (tp *chipHandler) bookDpuCards(task *api.TaskInfo, node plugin.NPUNode,
	reqs util.ReqRequests, selectedNpu []int, excluded map[string]map[int]struct{}) bool {
	npuKey := node.NPUResKey()
	uid := string(task.Pod.UID)
	dpuKeys := make([]string, 0, len(reqs))
	for res := range reqs {
		if res != npuKey {
			dpuKeys = append(dpuKeys, res)
		}
	}
	if len(dpuKeys) == 0 {
		return true // pure NPU task, nothing to book
	}
	sort.Strings(dpuKeys)
	allocated := make(map[string][]int, len(dpuKeys))
	for _, res := range dpuKeys {
		picked, hcaNames, err := node.BookDpuCards(res, uid, selectedNpu, reqs[res], excluded)
		if err == nil {
			allocated[res] = picked
			task.Pod.Annotations[util.DPUDevicesAnnoKey] = strings.Join(hcaNames, ",")
			if networks := dpuNetworksAnno(node.DpuEthNames(res, picked)); networks != "" {
				task.Pod.Annotations[util.CNINetworksAnnoKey] = networks
			}
			continue
		}
		klog.V(util.LogErrorLev).Infof("%s UseAnnotation task<%s> node<%s> book dpu res<%s>: %v",
			tp.GetPluginName(), task.Name, node.Name, res, err)
		for resRolled := range allocated {
			if errRolled := node.ChipTopos[resRolled].Rollback(uid); errRolled != nil {
				klog.V(util.LogWarningLev).Infof("%s UseAnnotation task<%s> node<%s> rollback dpu res<%s>: %v",
					tp.GetPluginName(), task.Name, node.Name, resRolled, errRolled)
			}
		}
		return false
	}
	return true
}

// ReleaseAnnotation release annotation: undo the in-memory chip occupancy recorded
// by UseAnnotation so the chips are re-usable in the next scheduling round.
func (tp *chipHandler) ReleaseAnnotation(task *api.TaskInfo, node plugin.NPUNode) *plugin.NPUNode {
	if task == nil {
		klog.V(util.LogErrorLev).Infof("%s ReleaseAnnotation err: %s.", tp.GetPluginName(), util.ArgumentError)
		return nil
	}
	klog.V(util.LogDebugLev).Infof("%s ReleaseAnnotation task<%s> node<%s> chips[%s]",
		tp.GetPluginName(), task.Name, node.Name, node.NPUChipTopo().State())
	if node.NPUChipTopo() == nil {
		klog.V(util.LogWarningLev).Infof("%s ReleaseAnnotation task<%s> node<%s> has no topology tree",
			tp.GetPluginName(), task.Name, node.Name)
		return &node
	}
	if err := node.NPUChipTopo().Rollback(string(task.Pod.UID)); err != nil {
		klog.V(util.LogWarningLev).Infof("%s ReleaseAnnotation task<%s> node<%s> rollback: %v",
			tp.GetPluginName(), task.Name, node.Name, err)
	}
	node.ReleaseDpu(string(task.Pod.UID))
	return &node
}

// RestoreAnnotation re-asserts an already-Running task's allocation on the node
// without re-selecting chips (unevict rollback path), mirroring UseAnnotation:
// the pod's existing chips, read from its own annotation, are re-registered on
// the ChipTopo tree (TryAllocate) and re-subtracted from the node free-top
// (UpdateNodeInfo). The paired ReleaseAnnotation already Rollback()-ed the chips
// during the eviction, so they are free to be taken again.
func (tp *chipHandler) RestoreAnnotation(task *api.TaskInfo, node plugin.NPUNode) *plugin.NPUNode {
	if tp == nil || task == nil {
		klog.V(util.LogErrorLev).Infof("%s RestoreAnnotation err: %s.", tp.GetPluginName(), util.ArgumentError)
		return nil
	}
	root := node.NPUChipTopo()
	if root == nil {
		klog.V(util.LogErrorLev).Infof("%s RestoreAnnotation task<%s> node<%s> has no topology tree",
			tp.GetPluginName(), task.Name, node.Name)
		return nil
	}
	chipIDs := util.GetAllocatedChipIDsFromPod(task.Pod)
	if len(chipIDs) == 0 {
		klog.V(util.LogDebugLev).Infof("%s RestoreAnnotation task<%s> has no chip annotation, skip.",
			tp.GetPluginName(), task.Name)
		return nil
	}
	klog.V(util.LogDebugLev).Infof("%s RestoreAnnotation task<%s> node<%s> restore chips %v",
		tp.GetPluginName(), task.Name, node.Name, chipIDs)
	if err := root.TryAllocate(string(task.Pod.UID), chipIDs); err != nil {
		klog.V(util.LogWarningLev).Infof("%s RestoreAnnotation task<%s> node<%s> re-allocate chips %v: %v",
			tp.GetPluginName(), task.Name, node.Name, chipIDs, err)
		return nil
	}
	if !tp.restoreDpuOccupancy(task, node) {
		if err := root.Rollback(string(task.Pod.UID)); err != nil {
			klog.V(util.LogWarningLev).Infof("%s RestoreAnnotation task<%s> node<%s> rollback npu chips: %v",
				tp.GetPluginName(), task.Name, node.Name, err)
		}
		return nil
	}
	return tp.UpdateNodeInfo(node, chipIDs)
}

// restoreDpuOccupancy re-asserts a restored task's DPU occupancy from its
// huawei.com/dpu annotation: the persisted hrn (HcaName) identities are mapped
// back to DPU-tree leaf ids per resource and re-allocated on each tree. Unknown
// identities are skipped (fail-soft); a tree that refuses the re-allocation
// rolls every allocation made here back and fails the restore.
func (tp *chipHandler) restoreDpuOccupancy(task *api.TaskInfo, node plugin.NPUNode) bool {
	if task.Pod == nil || task.Pod.Annotations == nil {
		return true
	}
	raw, ok := task.Pod.Annotations[util.DPUDevicesAnnoKey]
	if !ok || raw == "" {
		return true
	}
	hcaNames := make([]string, 0)
	for _, hcaName := range strings.Split(raw, ",") {
		if hcaName = strings.TrimSpace(hcaName); hcaName != "" {
			hcaNames = append(hcaNames, hcaName)
		}
	}
	if len(hcaNames) == 0 {
		return true
	}
	npuKey := node.NPUResKey()
	dpuKeys := make([]string, 0, len(node.ChipTopos))
	for res := range node.ChipTopos {
		if res != npuKey {
			dpuKeys = append(dpuKeys, res)
		}
	}
	sort.Strings(dpuKeys)
	uid := string(task.Pod.UID)
	allocated := make([]string, 0, len(dpuKeys))
	for _, res := range dpuKeys {
		leaves := node.DpuLeafIDsForIdentities(res, hcaNames)
		if len(leaves) == 0 {
			continue
		}
		if err := node.ChipTopos[res].TryAllocate(uid, leaves); err != nil {
			klog.V(util.LogWarningLev).Infof("%s RestoreAnnotation task<%s> node<%s> re-allocate dpu res<%s> %v: %v",
				tp.GetPluginName(), task.Name, node.Name, res, leaves, err)
			for _, resRolled := range allocated {
				if errRolled := node.ChipTopos[resRolled].Rollback(uid); errRolled != nil {
					klog.V(util.LogWarningLev).Infof("%s RestoreAnnotation task<%s> node<%s> rollback dpu res<%s>: %v",
						tp.GetPluginName(), task.Name, node.Name, resRolled, errRolled)
				}
			}
			return false
		}
		allocated = append(allocated, res)
	}
	return true
}

// ScoreFrameworkAware label chip-affinity score nodes by score-framework
func (tp *chipHandler) ScoreFrameworkAware() bool { return true }

// excludedChipIDs returns the chip-id set the topology tree should withhold for
// the job this handler serves. Silent-fault, pod-error and sub-healthy cards are
// node-level static state recorded on the ChipTopo and gated by the job's
// silent-fault, pod-error and sub-healthy tolerance windows respectively. An
// empty set means no card is currently withheld.
func (tp *chipHandler) excludedChipIDs(node plugin.NPUNode) map[int]struct{} {
	set := make(map[int]struct{})
	if root := node.NPUChipTopo(); root != nil {
		if !tp.silentToleranceAllows() {
			for id := range root.SilentFaultChips() {
				set[id] = struct{}{}
			}
			if len(set) != 0 {
				klog.V(util.LogWarningLev).Infof("%s excluded SilentFaultChips %v", tp.GetPluginName(), set)
			}
		}
		if !tp.subHealthyToleranceAllows() {
			for id := range root.SubHealthChips(node.Name) {
				set[id] = struct{}{}
			}
		}
		if tp.NPUJob != nil {
			now := time.Now().Unix()
			for id, faultTime := range root.PodErrorChips() {
				if util.TimeGateAllows(tp.NPUJob.ToleranceConfig.PodErrorToleranceAfterTime, now-faultTime) {
					continue
				}
				set[id] = struct{}{}
			}
		}
	}
	if len(set) == 0 {
		return nil
	}
	klog.V(util.LogWarningLev).Infof("%s excluded FaultChips %v", tp.GetPluginName(), set)
	return set
}

// silentToleranceAllows reports whether the job's silent-fault tolerance has
// released the silent-fault cards (true) or they are still withheld (false).
func (tp *chipHandler) silentToleranceAllows() bool {
	if tp == nil || tp.NPUJob == nil {
		return true
	}
	elapsed, ok := cache.SessionElapsed(tp.Name)
	if !ok {
		klog.V(util.LogWarningLev).Infof("%s cannot get job %s elapsed time", tp.GetPluginName(), tp.Name)
		return true
	}
	return util.TimeGateAllows(tp.NPUJob.ToleranceConfig.SilentUnhealthyToleranceAfterTime, elapsed)
}

// subHealthyToleranceAllows reports whether the job's sub-healthy tolerance has
// released the sub-healthy resources (true) or they are still withheld (false).
func (tp *chipHandler) subHealthyToleranceAllows() bool {
	if tp == nil || tp.NPUJob == nil {
		return true
	}
	elapsed, ok := cache.SessionElapsed(tp.Name)
	if !ok {
		klog.V(util.LogWarningLev).Infof("%s cannot get job %s elapsed time", tp.GetPluginName(), tp.Name)
		return true
	}
	return util.TimeGateAllows(tp.NPUJob.ToleranceConfig.SubHealthyToleranceAfterTime, elapsed)
}
