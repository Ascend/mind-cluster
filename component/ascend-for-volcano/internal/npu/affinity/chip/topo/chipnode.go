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

package topo

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"k8s.io/klog/v2"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

const maxTopoDepth = 64

var errNotInSubtree = fmt.Errorf("chip not in subtree")

// ChipNode node of chips tree
type ChipNode struct {
	children     []*ChipNode
	chipID       int
	total        int
	Raw          string
	faulty       int
	netUnhealthy int
	silentFault  int
	podErrorTime int64
	subHealth    int
	allocated    int
	ownedBy      []string

	owners    map[string][]int
	leafIndex map[int]*ChipNode
}

func ParseTopology(raw string) *ChipNode {
	var data interface{}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil
	}
	root, ok := buildNode(data, 0, make(map[int]struct{}))
	if !ok {
		return nil
	}
	root.Raw = raw
	return root
}

func BuildFlatTopology(count int) string {
	if count < 1 {
		return ""
	}
	var b strings.Builder
	b.Grow(count*util.NPUIndex2 + 1)
	b.WriteByte('[')
	for i := 0; i < count; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(i))
	}
	b.WriteByte(']')
	return b.String()
}

func buildNode(data interface{}, depth int, seen map[int]struct{}) (*ChipNode, bool) {
	if depth > maxTopoDepth {
		return nil, false
	}
	switch v := data.(type) {
	case float64:
		id := int(v)
		if float64(id) != v || id < 0 {
			return nil, false
		}
		if _, dup := seen[id]; dup {
			return nil, false
		}
		seen[id] = struct{}{}
		return &ChipNode{chipID: id, total: 1}, true
	case []interface{}:
		if len(v) == 0 {
			return nil, false
		}
		allChips, allGroups := true, true
		for _, item := range v {
			switch item.(type) {
			case float64:
				allGroups = false
			case []interface{}:
				allChips = false
			default:
				return nil, false
			}
		}
		if !allChips && !allGroups {
			return nil, false
		}
		if allGroups {
			first, ok := v[0].([]interface{})
			if !ok {
				return nil, false
			}
			sz := len(first)
			for i := 1; i < len(v); i++ {
				group, ok := v[i].([]interface{})
				if !ok || len(group) != sz {
					return nil, false
				}
			}
		}
		group := &ChipNode{}
		for _, item := range v {
			child, ok := buildNode(item, depth+1, seen)
			if !ok {
				return nil, false
			}
			group.children = append(group.children, child)
			group.total += child.total
		}
		return group, true
	default:
		return nil, false
	}
}

func (n *ChipNode) collectLeaves(out map[int]*ChipNode) {
	if len(n.children) == 0 {
		out[n.chipID] = n
		return
	}
	for _, c := range n.children {
		c.collectLeaves(out)
	}
}

// NodeFaultChips groups the node-level static chip-id fault sets that seed a
// ChipNode topology: faulty, network-unhealthy, silent-fault and sub-healthy.
type NodeFaultChips struct {
	Faulty    map[int]struct{}
	NetUnh    map[int]struct{}
	Silent    map[int]struct{}
	SubHealth map[int]struct{}
}

func (n *ChipNode) Init(faults *NodeFaultChips, podError map[int]int64, owners map[string][]int) {
	if faults == nil {
		faults = &NodeFaultChips{}
	}
	n.owners = owners
	if n.owners == nil {
		n.owners = make(map[string][]int)
	}
	n.leafIndex = make(map[int]*ChipNode, n.total)
	n.collectLeaves(n.leafIndex)
	for _, leaf := range n.leafIndex {
		leaf.faulty, leaf.netUnhealthy, leaf.silentFault, leaf.podErrorTime = 0, 0, 0, 0
		leaf.subHealth, leaf.allocated, leaf.ownedBy = 0, 0, nil
		id := leaf.chipID
		switch {
		case has(faults.Faulty, id):
			leaf.faulty = 1
		case has(faults.NetUnh, id):
			leaf.netUnhealthy = 1
		}
		if has(faults.Silent, id) {
			leaf.silentFault = 1
		}
		if t, ok := podError[id]; ok {
			leaf.podErrorTime = t
		}
		if has(faults.SubHealth, id) {
			leaf.subHealth = 1
		}
	}
	keys := make([]string, 0, len(owners))
	for k := range owners {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, id := range owners[k] {
			if err := n.occupyRec(id, k); err != nil {
				klog.V(util.LogWarningLev).Infof("Init: task %s occupy chip %d: %v", k, id, err)
			}
		}
	}
}

func (n *ChipNode) TryAllocate(taskKey string, chips []int) error {
	if _, dup := n.owners[taskKey]; dup {
		return fmt.Errorf("task %s already allocated", taskKey)
	}
	occupied := make([]int, 0, len(chips))
	for _, id := range chips {
		if err := n.occupyRec(id, taskKey); err != nil {
			for _, oid := range occupied {
				if releaseErr := n.releaseRec(oid, taskKey); releaseErr != nil {
					klog.V(util.LogWarningLev).Infof("release chip %d failed, err: %v", oid, err)
				}
			}
			return err
		}
		occupied = append(occupied, id)
	}
	n.owners[taskKey] = chips
	return nil
}

func (n *ChipNode) Rollback(taskKey string) error {
	_, ok := n.owners[taskKey]
	if !ok {
		return fmt.Errorf("task %s not registered", taskKey)
	}
	n.rollbackAll(taskKey)
	delete(n.owners, taskKey)
	return nil
}

func (n *ChipNode) rollbackAll(taskKey string) {
	chips, ok := n.owners[taskKey]
	if !ok {
		return
	}
	for _, id := range chips {
		if err := n.releaseRec(id, taskKey); err != nil {
			klog.V(util.LogWarningLev).Infof("release chip %d failed, err: %v", id, err)
		}
	}
}

func (n *ChipNode) occupyRec(chipID int, taskKey string) error {
	if len(n.children) == 0 {
		if n.chipID != chipID {
			return errNotInSubtree
		}
		if n.faulty == 1 || len(n.ownedBy) > 0 {
			return fmt.Errorf("chip %d not free (faulty=%d)", chipID, n.faulty)
		}
		n.ownedBy = append(n.ownedBy, taskKey)
		n.allocated = 1
		return nil
	}
	for _, c := range n.children {
		if err := c.occupyRec(chipID, taskKey); err == nil {
			return nil
		} else if err != errNotInSubtree {
			return err
		}
	}
	return errNotInSubtree
}

func (n *ChipNode) releaseRec(chipID int, taskKey string) error {
	if len(n.children) == 0 {
		if n.chipID != chipID {
			return errNotInSubtree
		}
		for i, k := range n.ownedBy {
			if k == taskKey {
				n.ownedBy = append(n.ownedBy[:i], n.ownedBy[i+1:]...)
				break
			}
		}
		n.allocated = 0
		return nil
	}
	for _, c := range n.children {
		if err := c.releaseRec(chipID, taskKey); err == nil {
			return nil
		} else if err != errNotInSubtree {
			return err
		}
	}
	return errNotInSubtree
}

func (n *ChipNode) Clone() *ChipNode {
	if n == nil {
		return nil
	}
	c := n.cloneRec()
	c.owners = make(map[string][]int, len(n.owners))
	for k, v := range n.owners {
		c.owners[k] = append([]int(nil), v...)
	}
	c.leafIndex = make(map[int]*ChipNode, len(n.leafIndex))
	c.collectLeaves(c.leafIndex)
	return c
}

// Exclude returns a clone of the tree with the given chip ids marked unusable
// (hard-faulty) for the duration of one evaluation. Temporary backoffs — such
// as silent-fault cards within their tolerance window — are evaluated on the
// clone only, leaving the session tree untouched. An empty set returns the
// receiver unchanged.
func (n *ChipNode) Exclude(chips map[int]struct{}) *ChipNode {
	if n == nil || len(chips) == 0 {
		return n
	}
	c := n.Clone()
	for id := range chips {
		if leaf, ok := c.leafIndex[id]; ok {
			leaf.faulty = 1
		}
	}
	return c
}

// SilentFaultChips returns the chip ids of every leaf recorded as silently
// faulting. This is node-level static state (which cards are silently faulting),
// independent of any job's tolerance: whether to withhold them is decided by the
// consumer via its tolerance window.
func (n *ChipNode) SilentFaultChips() map[int]struct{} {
	out := make(map[int]struct{})
	if n == nil {
		return out
	}
	for id, leaf := range n.leafIndex {
		if leaf.silentFault == 1 {
			out[id] = struct{}{}
		}
	}
	return out
}

// FaultChips returns the chip ids of every leaf marked hard-faulty on the
// real tree (Init-time NodeFaultChips.Faulty, e.g. SeparateDPU DPU cards).
// Like the other chip accessors this is node-level static state, independent
// of any job's tolerance: isolation-level faults are never gated by tolerance
// windows. Note that Exclude-clone backoff views also mark leaves faulty, so
// callers must read the real session tree for the persistent fault set.
func (n *ChipNode) FaultChips() map[int]struct{} {
	out := make(map[int]struct{})
	if n == nil {
		return out
	}
	for id, leaf := range n.leafIndex {
		if leaf.faulty == 1 {
			out[id] = struct{}{}
		}
	}
	return out
}

// SubHealthChips returns the chip ids of every leaf recorded as sub-healthy
// (fault_handling SubHealthFault). This is node-level static state, independent
// of any job's tolerance: whether to withhold them is decided by the consumer
// via its tolerance window. nodeName (from the caller's plugin.NPUNode) is
// used for the backoff log only.
func (n *ChipNode) SubHealthChips(nodeName string) map[int]struct{} {
	out := make(map[int]struct{})
	if n == nil {
		return out
	}

	for id, leaf := range n.leafIndex {
		if leaf.subHealth == 1 {
			out[id] = struct{}{}
		}
	}
	if len(out) != 0 {
		klog.V(util.LogWarningLev).Infof("node<%s> has sub-healthy chips %v, they will be withheld by sub-healthy backoff",
			nodeName, out)
	}
	return out
}

// PodErrorChips returns the chip ids of every leaf with a pod-error record,
// mapped to its failure unix second. Like SilentFaultChips it is node-level
// static state; whether to withhold them is decided by the consumer via its
// tolerance window.
func (n *ChipNode) PodErrorChips() map[int]int64 {
	out := make(map[int]int64)
	if n == nil {
		return out
	}
	for id, leaf := range n.leafIndex {
		if leaf.podErrorTime > 0 {
			out[id] = leaf.podErrorTime
		}
	}
	return out
}

// SetPodErrorTimes refreshes the pod-error time of every leaf to the given
// chip-id -> failure-unix-second map, clearing any previously recorded value.
// It is used after the fault handler records the current session's pod-error
// cards, so the node's ChipTopo reflects the latest cache without a one-session
// delay. Only the pod-error state is touched; faulty/net/silent/allocated and
// owners are left unchanged.
func (n *ChipNode) SetPodErrorTimes(podError map[int]int64) {
	if n == nil {
		return
	}
	for _, leaf := range n.leafIndex {
		leaf.podErrorTime = 0
	}
	for id, t := range podError {
		if t <= 0 {
			continue
		}
		if leaf, ok := n.leafIndex[id]; ok {
			leaf.podErrorTime = t
		}
	}
}

func (n *ChipNode) cloneRec() *ChipNode {
	if n == nil {
		return nil
	}
	cl := &ChipNode{
		chipID: n.chipID, total: n.total, Raw: n.Raw,
		faulty: n.faulty, allocated: n.allocated, netUnhealthy: n.netUnhealthy,
		silentFault: n.silentFault, podErrorTime: n.podErrorTime, subHealth: n.subHealth,
		ownedBy: append([]string(nil), n.ownedBy...),
	}
	for _, c := range n.children {
		cl.children = append(cl.children, c.cloneRec())
	}
	return cl
}

func has(s map[int]struct{}, id int) bool {
	_, ok := s[id]
	return ok
}

type FitClass int

const (
	FitNormal FitClass = iota
	FitEvict
	FitFailed
)

// evictLeaf reports whether a leaf can ever be used (now or after eviction):
// it is not faulty and its parameter plane is healthy unless tolerated.
func (n *ChipNode) evictLeaf(allowNetUnh bool) bool {
	return n.faulty == 0 && (n.netUnhealthy == 0 || allowNetUnh)
}

// usableLeaf reports whether a leaf is free to allocate right now.
func (n *ChipNode) usableLeaf(allowNetUnh bool) bool {
	return n.allocated == 0 && n.evictLeaf(allowNetUnh)
}

func (n *ChipNode) CountUsable(allowNetUnh bool) int {
	if len(n.children) == 0 {
		if n.usableLeaf(allowNetUnh) {
			return 1
		}
		return 0
	}
	s := 0
	for _, c := range n.children {
		s += c.CountUsable(allowNetUnh)
	}
	return s
}

func (n *ChipNode) countEvict(allowNetUnh bool) int {
	if len(n.children) == 0 {
		if n.evictLeaf(allowNetUnh) {
			return 1
		}
		return 0
	}
	s := 0
	for _, c := range n.children {
		s += c.countEvict(allowNetUnh)
	}
	return s
}

func (n *ChipNode) CountEvictSet(allowNetUnh bool, reclaimable map[int]struct{}) int {
	if len(n.children) == 0 {
		if n.faulty == 1 {
			return 0
		}
		if n.allocated == 1 {
			if _, ok := reclaimable[n.chipID]; !ok {
				return 0
			}
		}
		if n.netUnhealthy == 0 || allowNetUnh {
			return 1
		}
		return 0
	}
	s := 0
	for _, c := range n.children {
		s += c.CountEvictSet(allowNetUnh, reclaimable)
	}
	return s
}

func (n *ChipNode) countAllocated() int {
	if len(n.children) == 0 {
		return n.allocated
	}
	s := 0
	for _, c := range n.children {
		s += c.countAllocated()
	}
	return s
}

// Prune rebuilds a tree containing only the leaves whose chip id is present in
// exist (the node's physically-existing cards reported by base-device-infos).
// The branch structure and the Raw field are preserved, so the Raw-equality
// caching in ParseChipTopology keeps working; returns nil when no leaf survives.
func (n *ChipNode) Prune(exist map[int]struct{}) *ChipNode {
	if n == nil {
		return nil
	}
	if len(n.children) == 0 {
		if _, ok := exist[n.chipID]; !ok {
			return nil
		}
		return &ChipNode{chipID: n.chipID, total: 1}
	}
	pruned := &ChipNode{Raw: n.Raw}
	for _, c := range n.children {
		if kept := c.Prune(exist); kept != nil {
			pruned.children = append(pruned.children, kept)
			pruned.total += kept.total
		}
	}
	if len(pruned.children) == 0 {
		return nil
	}
	return pruned
}

func (n *ChipNode) MaxChipID() int {
	if len(n.children) == 0 {
		return n.chipID
	}
	max := -1
	for _, c := range n.children {
		if v := c.MaxChipID(); v > max {
			max = v
		}
	}
	return max
}

// Fit reports how well the tree can satisfy the request. Strict topology locality
// (req.Mode == hard) and parameter-plane unhealthy tolerance
// (req.AllowNetUnhealthy) are taken from the request.
func (n *ChipNode) Fit(req *util.Request) FitClass {
	if n == nil || req == nil {
		return FitFailed
	}
	reqNum := req.ReqNum
	allowNetUnh := req.AllowNetUnhealthy
	if req.Mode == util.SoftScheduleMode {
		if n.CountUsable(allowNetUnh) >= reqNum {
			return FitNormal
		}
		if n.countEvict(allowNetUnh) >= reqNum {
			return FitEvict
		}
		return FitFailed
	}
	return n.canFitHardCheck(reqNum, allowNetUnh, nil)
}

func (n *ChipNode) canFitHard(req int, allowNetUnh bool) bool {
	return n.canFitHardCheck(req, allowNetUnh, nil) == FitNormal
}

func (n *ChipNode) canFitHardCheck(req int, allowNetUnh bool, reclaimable map[int]struct{}) FitClass {
	if n == nil || req <= 0 {
		return FitFailed
	}
	evict := func(x *ChipNode) int {
		if reclaimable == nil {
			return x.countEvict(allowNetUnh)
		}
		return x.CountEvictSet(allowNetUnh, reclaimable)
	}
	usable := n.CountUsable(allowNetUnh)
	// A leaf, or a group whose direct children are leaves, is a single
	// allocation domain: decide from its usable / evictable totals.
	if len(n.children) == 0 || len(n.children[0].children) == 0 {
		if usable >= req {
			return FitNormal
		}
		if evict(n) >= req {
			return FitEvict
		}
		return FitFailed
	}
	best := FitFailed
	for _, c := range n.children {
		switch c.canFitHardCheck(req, allowNetUnh, reclaimable) {
		case FitNormal:
			return FitNormal
		case FitEvict:
			best = FitEvict
		default:
		}
	}
	if req == n.total {
		if usable == n.total {
			return FitNormal
		}
		if evict(n) == n.total {
			return FitEvict
		}
	}
	if g := n.children[0].total; req%g == 0 {
		if k := req / g; k >= util.NPUIndex2 && k < len(n.children) {
			usableG, evictG := 0, 0
			for _, c := range n.children {
				if c.CountUsable(allowNetUnh) == g {
					usableG++
				}
				if evict(c) == g {
					evictG++
				}
			}
			if usableG >= k {
				return FitNormal
			}
			if evictG >= k {
				best = FitEvict
			}
		}
	}
	return best
}

// CanFitHardFor reports hard-fit feasibility after evicting the chips held by
// tenants in the reclaimable set
func (n *ChipNode) CanFitHardFor(req int, allowNetUnh bool, reclaimable map[int]struct{}) FitClass {
	return n.canFitHardCheck(req, allowNetUnh, reclaimable)
}

// Total returns the total number of leaf chips in the node (group/tree), i.e.
// its capacity. Eviction selection uses per-group capacity to decide whether a
// single group can host req.
func (n *ChipNode) Total() int {
	if n == nil {
		return 0
	}
	return n.total
}

// LeafGroups
func (n *ChipNode) LeafGroups(allowNetUnh bool) []*ChipNode {
	if n == nil {
		return []*ChipNode{}
	}
	return n.sortedLeafGroups(allowNetUnh)
}

// Children returns the direct child nodes (leaf chips or sub-groups).
func (n *ChipNode) Children() []*ChipNode {
	if n == nil {
		return nil
	}
	return n.children
}

// CollectNodes appends every node of the subtree to out in pre-order. Used by
// eviction selection to walk the intermediate groups that canFitHardCheck
// considers for whole-subtree fill / whole-group composition.
func (n *ChipNode) CollectNodes(out *[]*ChipNode) {
	if n == nil {
		return
	}
	*out = append(*out, n)
	for _, c := range n.children {
		c.CollectNodes(out)
	}
}

// ChipIDs returns all leaf chipIDs covered by the node (subtree). Used to map a
// preemptee's chips back into their leaf groups, so in-group eviction can pass
// the reclaimed chip set as the reclaimable argument to CountEvictSet.
func (n *ChipNode) ChipIDs() map[int]struct{} {
	if n == nil {
		return map[int]struct{}{}
	}
	leaves := make(map[int]*ChipNode, n.total)
	n.collectLeaves(leaves)
	res := make(map[int]struct{}, len(leaves))
	for id := range leaves {
		res[id] = struct{}{}
	}
	return res
}

// SelectChips picks req.ReqNum chips for the request. Strict topology locality
// (req.Mode == hard) and parameter-plane unhealthy tolerance are taken from the
// request; soft mode prefers strict locality and falls back to relaxed spreading.
func (n *ChipNode) SelectChips(req *util.Request) []int {
	if n == nil || req == nil || req.ReqNum <= 0 {
		return nil
	}
	num := req.ReqNum
	hard := req.Mode == util.HardScheduleMode
	allowNetUnh := req.AllowNetUnhealthy
	if n.CountUsable(allowNetUnh) < num {
		return nil
	}
	if num == n.total && n.CountUsable(allowNetUnh) == n.total {
		return n.allUsableChips(allowNetUnh)
	}
	if hard {
		if !n.canFitHard(num, allowNetUnh) {
			return nil
		}
		return n.allocHard(num, allowNetUnh)
	}
	return n.allocSoft(num, allowNetUnh)
}

func (n *ChipNode) allUsableChips(allowNetUnh bool) []int {
	res := make([]int, 0, n.CountUsable(allowNetUnh))
	n.collectUsable(&res, allowNetUnh)
	return res
}

func (n *ChipNode) collectUsable(out *[]int, allowNetUnh bool) {
	if len(n.children) == 0 {
		if n.usableLeaf(allowNetUnh) {
			*out = append(*out, n.chipID)
		}
		return
	}
	for _, c := range n.children {
		c.collectUsable(out, allowNetUnh)
	}
}

// allocSoft prefers strict topology locality: allocHard already covers any
// placement that fits densely inside one leaf domain (plus whole-group
// composition across domains), so a soft request only relaxes to cross-group
// spreading when strict placement is infeasible.
func (n *ChipNode) allocSoft(req int, allowNetUnh bool) []int {
	if got := n.allocHard(req, allowNetUnh); got != nil {
		return got
	}
	leaves := n.sortedLeafGroups(allowNetUnh)
	var res []int
	for _, leaf := range leaves {
		if len(res) >= req {
			break
		}
		res = append(res, leaf.usableChipsAsc(allowNetUnh)...)
	}
	if len(res) < req {
		return nil
	}
	return res[:req]
}

func (n *ChipNode) allocHard(req int, allowNetUnh bool) []int {
	if len(n.children[0].children) == 0 {
		us := n.usableChipsAsc(allowNetUnh)
		if len(us) < req {
			return nil
		}
		return us[:req]
	}
	cands := make([]*ChipNode, 0, len(n.children))
	for _, c := range n.children {
		if c.canFitHard(req, allowNetUnh) {
			cands = append(cands, c)
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		return n.groupLess(cands[i], cands[j], allowNetUnh)
	})
	for _, c := range cands {
		if req == c.total && c.CountUsable(allowNetUnh) == c.total {
			return c.allUsableChips(allowNetUnh)
		}
		if got := c.allocHard(req, allowNetUnh); got != nil {
			return got
		}
	}
	if g := n.children[0].total; req%g == 0 {
		if k := req / g; k >= util.NPUIndex2 && k < len(n.children) {
			whole := make([]*ChipNode, 0, len(n.children))
			for _, c := range n.children {
				if c.CountUsable(allowNetUnh) == g {
					whole = append(whole, c)
				}
			}
			sort.Slice(whole, func(i, j int) bool {
				return n.groupLess(whole[i], whole[j], allowNetUnh)
			})
			if len(whole) >= k {
				res := make([]int, 0, req)
				for _, c := range whole[:k] {
					res = append(res, c.allUsableChips(allowNetUnh)...)
				}
				return res
			}
		}
	}
	return nil
}

func (n *ChipNode) sortedLeafGroups(allowNetUnh bool) []*ChipNode {
	var leaves []*ChipNode
	n.collectLeafGroups(&leaves)
	sort.Slice(leaves, func(i, j int) bool {
		return n.groupLess(leaves[i], leaves[j], allowNetUnh)
	})
	return leaves
}

// collectLeafGroups appends the nodes whose direct children are leaves
// (the groups a soft request spreads across). Tolerance does not affect the
// group set, so it is applied only when ranking the groups.
func (n *ChipNode) collectLeafGroups(out *[]*ChipNode) {
	if len(n.children) == 0 {
		return
	}
	if n.children[0].children == nil {
		*out = append(*out, n)
		return
	}
	for _, c := range n.children {
		c.collectLeafGroups(out)
	}
}

func (n *ChipNode) groupLess(a, b *ChipNode, allowNetUnh bool) bool {
	ha, hb := a.CountUsable(false), b.CountUsable(false)
	if ha != hb {
		return ha < hb
	}
	if allowNetUnh {
		na, nb := a.CountUsable(true)-ha, b.CountUsable(true)-hb
		if na != nb {
			return na > nb
		}
	}
	return a.children[0].chipID < b.children[0].chipID
}

func (n *ChipNode) collectUsableN(nh, h *[]int, allowNetUnh bool) {
	if len(n.children) == 0 {
		if !n.usableLeaf(allowNetUnh) {
			return
		}
		if n.netUnhealthy == 1 {
			*nh = append(*nh, n.chipID)
		} else {
			*h = append(*h, n.chipID)
		}
		return
	}
	for _, c := range n.children {
		c.collectUsableN(nh, h, allowNetUnh)
	}
}

func (n *ChipNode) usableChipsAsc(allowNetUnh bool) []int {
	var nh, h []int
	n.collectUsableN(&nh, &h, allowNetUnh)
	sort.Ints(nh)
	sort.Ints(h)
	return append(nh, h...)
}

// Score returns the topo-segment value for the scoring framework: 1 for FitNormal,
// 0 otherwise (see common/util/score_weights.go).
func (n *ChipNode) Score(req int, allowNetUnh bool) float64 {
	if n == nil || req <= 0 {
		return 0
	}
	if n.Fit(&util.Request{
		ReqNum:            req,
		Mode:              util.HardScheduleMode,
		AllowNetUnhealthy: allowNetUnh,
	}) == FitNormal {
		return 1
	}
	return 0
}

// State returns a compact per-chip snapshot of the topology for logging, one
// entry per leaf ordered by ascending chip id: "id:free" (free healthy),
// "id:F" (faulty), "id:n" (net-unhealthy), "id:s" (sub-healthy) or "id:a(owner)" (allocated).
// A nil tree prints "<nil>", an uninitialized tree prints "".
func (n *ChipNode) State() string {
	if n == nil {
		return "<nil>"
	}
	leaves := make(map[int]*ChipNode)
	n.collectLeaves(leaves)
	if len(leaves) == 0 {
		return ""
	}
	ids := make([]int, 0, len(leaves))
	for id := range leaves {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		leaf := leaves[id]
		switch {
		case leaf.faulty > 0:
			parts = append(parts, fmt.Sprintf("%d:F", id))
		case leaf.netUnhealthy > 0:
			parts = append(parts, fmt.Sprintf("%d:n", id))
		case leaf.subHealth > 0:
			parts = append(parts, fmt.Sprintf("%d:s", id))
		case len(leaf.ownedBy) > 0:
			parts = append(parts, fmt.Sprintf("%d:a(%s)", id, leaf.ownedBy[0]))
		default:
			parts = append(parts, fmt.Sprintf("%d:free", id))
		}
	}
	return strings.Join(parts, " ")
}
