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

// Package rackopt provides super pod rack and virtual rack collection.
package rackopt

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/sets"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/application/fault"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/faultdomain"
	"clusterd/pkg/domain/faultdomain/cmmanager"
	"clusterd/pkg/domain/job"
	"clusterd/pkg/domain/pod"
	"clusterd/pkg/domain/podgroup"
	"clusterd/pkg/domain/superpod"
)

const (
	superPodAffinityKey  = "super-pod-affinity"
	superPodAffinitySoft = "soft"
	defaultRaBlock       = 8
	maxRaBlock           = 64
)

// Collect aggregates the rack and virtual rack view for the given physical super pod,
// reading only ClusterD in-memory caches (no extra K8s API calls).
func Collect(superPodID string) (*SuperPodRackInfo, error) {
	sp := superpod.GetSuperPodDevice(superPodID)
	if sp == nil {
		return nil, fmt.Errorf("super pod %s not found", superPodID)
	}
	if len(sp.RackMap) == 0 {
		return nil, fmt.Errorf("super pod %s is not A5 or has empty rack map", superPodID)
	}

	nodeLoc, allocated := buildNodeLocationAndAllocated(sp)
	health := newHealthIndex()

	input := &SuperPodRackInfo{
		SuperPodId: superPodID,
		RackList:   buildRackList(sp, health, allocated),
		JobList:    buildJobList(sp, nodeLoc),
	}
	return input, nil
}

// buildNodeLocationAndAllocated builds the node→rack/server location index and the allocated NPU set in a single pass over RackMap.
func buildNodeLocationAndAllocated(sp *api.SuperPodDevice) (map[string]nodeLocation, sets.String) {
	loc := make(map[string]nodeLocation)
	allocated := sets.NewString()
	for rackID, rack := range sp.RackMap {
		for _, server := range rack.ServerMap {
			loc[server.NodeName] = nodeLocation{rackID: rackID, serverIndex: server.ServerIndex}
			pods, ok := pod.GetPodsByNodeName(server.NodeName)
			if !ok {
				continue
			}
			for _, p := range pods {
				addPodAllocated(p, server.NodeName, allocated)
			}
		}
	}
	return loc, allocated
}

// addPodAllocated merges a pod's AscendReal annotation occupancy into the allocated set.
func addPodAllocated(p v1.Pod, nodeName string, allocated sets.String) {
	if p.Annotations == nil {
		return
	}
	real, ok := p.Annotations[api.PodAnnotationAscendReal]
	if !ok || real == "" {
		return
	}
	for _, name := range strings.Split(real, constant.Comma) {
		id, err := faultdomain.GetDeviceIdByDeviceName(strings.TrimSpace(name))
		if err != nil {
			hwlog.RunLog.Debugf("parse ascend real device name %s of pod %s failed: %v", name, p.Name, err)
			continue
		}
		if id != "" {
			allocated.Insert(nodeName + "/" + id)
		}
	}
}

// parseServerId converts the node's server index into an int server id.
// The server index is already globally unique within the super pod, so no rackID offset is needed.
func parseServerId(serverIndex string) int {
	id, err := strconv.Atoi(serverIndex)
	if err != nil {
		hwlog.RunLog.Warnf("parse server index %s failed: %v", serverIndex, err)
		return -1
	}
	return id
}

// buildRackList outputs racks sorted by rackID, serverIndex and phyId for deterministic JSON.
func buildRackList(sp *api.SuperPodDevice, health *healthIndex, allocated sets.String) []Rack {
	rackList := make([]Rack, 0, len(sp.RackMap))
	for _, rackID := range sortedMapKeys(sp.RackMap) {
		rack := sp.RackMap[rackID]
		rackInput := Rack{RackId: rackID, ServerList: make([]Server, 0, len(rack.ServerMap))}
		for _, serverIndex := range sortedMapKeys(rack.ServerMap) {
			server := rack.ServerMap[serverIndex]
			srvHealthy := health.serverHealthy(server.NodeName)
			serverID := parseServerId(server.ServerIndex)
			serverInput := Server{
				ServerId: serverID,
				NodeName: server.NodeName,
				RackId:   rackID,
				Healthy:  srvHealthy,
				NpuList:  make([]Npu, 0, len(server.NpuMap)),
			}
			for _, phyID := range sortedMapKeys(server.NpuMap) {
				npuID, err := strconv.Atoi(phyID)
				if err != nil {
					hwlog.RunLog.Warnf("parse npu phyId %s of node %s failed: %v", phyID, server.NodeName, err)
					continue
				}
				serverInput.NpuList = append(serverInput.NpuList, Npu{
					NpuId:     npuID,
					GroupId:   serverID,
					Healthy:   health.npuHealthy(server.NodeName, phyID, srvHealthy),
					Allocated: allocated.Has(server.NodeName + "/" + phyID),
				})
			}
			rackInput.ServerList = append(rackInput.ServerList, serverInput)
		}
		rackList = append(rackList, rackInput)
	}
	return rackList
}

func buildJobList(sp *api.SuperPodDevice, nodeLoc map[string]nodeLocation) []Job {
	nodeNames := sets.NewString()
	for nodeName := range nodeLoc {
		nodeNames.Insert(nodeName)
	}

	jobKeys := sets.NewString()
	for nodeName := range nodeNames {
		pods, ok := pod.GetPodsByNodeName(nodeName)
		if !ok {
			continue
		}
		for _, p := range pods {
			if jobKey := pod.GetJobKeyByPod(&p); jobKey != "" {
				jobKeys.Insert(jobKey)
			}
		}
	}
	sortedJobKeys := jobKeys.List()
	sort.Strings(sortedJobKeys)

	jobs := make([]Job, 0, len(sortedJobKeys))
	for _, jobKey := range sortedJobKeys {
		if jobInput, ok := buildJob(jobKey, nodeNames, nodeLoc); ok {
			jobs = append(jobs, jobInput)
		}
	}
	return jobs
}

func buildJob(jobKey string, nodeNames sets.String, nodeLoc map[string]nodeLocation) (Job, bool) {
	jobInfo, ok := job.GetJobCacheDeepCopy(jobKey)
	if !ok {
		return Job{}, false
	}
	if jobInfo.ResourceType != api.NPULowerCase {
		return Job{}, false
	}
	if isSoftJob(jobKey) {
		return Job{}, false
	}
	if getAnnoValue(jobKey, api.SchedulePolicyAnnoKey) != api.Chip8Node8Ra64Sp {
		return Job{}, false
	}
	raBlock := getRaBlock(jobKey)
	if !validRaBlock(raBlock) {
		return Job{}, false
	}
	// tpBlock is the number of nodes a virtual rack occupies, i.e. ceil(ra-block/8).
	tpBlock := (raBlock + api.NpuCountPerNode - 1) / api.NpuCountPerNode

	vrackList := buildVirtualRacks(jobKey, tpBlock, nodeNames, nodeLoc)
	if len(vrackList) == 0 {
		return Job{}, false
	}

	return Job{
		JobId:           jobKey,
		JobName:         jobInfo.Name,
		Namespace:       jobInfo.NameSpace,
		RaBlock:         raBlock,
		VirtualRackList: vrackList,
	}, true
}

func buildVirtualRacks(jobKey string, tpBlock int, nodeNames sets.String,
	nodeLoc map[string]nodeLocation) []VirtualRack {
	vracks := make(map[int]*virtualRackBuilder)
	for _, p := range pod.GetPodByJobId(jobKey) {
		nodeName := p.Spec.NodeName
		if !nodeNames.Has(nodeName) || p.Annotations == nil {
			continue
		}
		real, ok := p.Annotations[api.PodAnnotationAscendReal]
		if !ok || real == "" {
			continue
		}
		rankIndex, err := strconv.Atoi(p.Annotations[api.PodRankIndexAnno])
		if err != nil {
			hwlog.RunLog.Debugf("parse rank index of pod %s failed: %v", p.Name, err)
			continue
		}
		loc, ok := nodeLoc[nodeName]
		if !ok {
			continue
		}
		phyIds := parsePhyIds(real, p.Name)
		if len(phyIds) == 0 {
			continue
		}
		vrackID := rankIndex / tpBlock
		builder, ok := vracks[vrackID]
		if !ok {
			builder = &virtualRackBuilder{virtualRackID: vrackID}
			vracks[vrackID] = builder
		}
		builder.addPod(rankIndex, nodeName, loc.serverIndex, loc.rackID, phyIds)
	}

	vrackList := make([]VirtualRack, 0, len(vracks))
	for _, vrackID := range sortedIntKeys(vracks) {
		vrack, ok := vracks[vrackID].build()
		if !ok {
			continue
		}
		vrackList = append(vrackList, vrack)
	}
	return vrackList
}

func isSoftJob(jobKey string) bool {
	if pg := podgroup.GetPodGroup(jobKey); pg.Labels != nil {
		if pg.Labels[superPodAffinityKey] == superPodAffinitySoft {
			return true
		}
	}
	for _, p := range pod.GetPodByJobId(jobKey) {
		if p.Labels != nil && p.Labels[superPodAffinityKey] == superPodAffinitySoft {
			return true
		}
	}
	return false
}

func getAnnoValue(jobKey, key string) string {
	if pg := podgroup.GetPodGroup(jobKey); pg.Annotations != nil {
		if v, ok := pg.Annotations[key]; ok && v != "" {
			return v
		}
	}
	for _, p := range pod.GetPodByJobId(jobKey) {
		if p.Annotations == nil {
			continue
		}
		if v, ok := p.Annotations[key]; ok && v != "" {
			return v
		}
	}
	return ""
}

func getRaBlock(jobKey string) int {
	raBlockStr := getAnnoValue(jobKey, constant.TpBlock)
	if raBlockStr == "" {
		return defaultRaBlock
	}
	raBlock, err := strconv.Atoi(raBlockStr)
	if err != nil {
		hwlog.RunLog.Warnf("parse ra-block annotation %s of job %s failed: %v", raBlockStr, jobKey, err)
		return defaultRaBlock
	}
	return raBlock
}

// validRaBlock checks whether ra-block is within [1,64] and is a power of two.
// raBlock&(raBlock-1) == 0 is the bitwise trick for a power of two: a power of two has exactly
// one set bit; subtracting one turns that bit to 0 and all lower bits to 1, so the AND is 0;
// a non-power-of-two keeps at least one set bit.
func validRaBlock(raBlock int) bool {
	if raBlock < 1 || raBlock > maxRaBlock {
		return false
	}
	return raBlock&(raBlock-1) == 0
}

func parsePhyIds(real, podName string) []int {
	ids := make([]int, 0)
	for _, name := range strings.Split(real, constant.Comma) {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		id, err := faultdomain.GetDeviceIdByDeviceName(name)
		if err != nil {
			hwlog.RunLog.Debugf("parse device name %s of pod %s failed: %v", name, podName, err)
			continue
		}
		n, err := strconv.Atoi(id)
		if err != nil {
			hwlog.RunLog.Warnf("parse device id %s of pod %s failed: %v", id, podName, err)
			continue
		}
		ids = append(ids, n)
	}
	return ids
}

func newHealthIndex() *healthIndex {
	h := &healthIndex{
		nodeByNode:      make(map[string]*constant.NodeInfo),
		switchByNode:    make(map[string]*constant.SwitchInfo),
		unhealthyByNode: make(map[string]sets.String),
	}
	h.loadNodeCm()
	h.loadSwitchCm()
	h.loadDeviceCm()
	return h
}

func (h *healthIndex) loadNodeCm() {
	data := cmmanager.NodeCenterCmManager.GetProcessedCm().Data
	for cmName, info := range data {
		if info == nil {
			continue
		}
		h.nodeByNode[strings.TrimPrefix(cmName, constant.NodeInfoPrefix)] = info
	}
}

func (h *healthIndex) loadSwitchCm() {
	data := cmmanager.SwitchCenterCmManager.GetProcessedCm().Data
	for cmName, info := range data {
		if info == nil {
			continue
		}
		h.switchByNode[strings.TrimPrefix(cmName, constant.SwitchInfoPrefix)] = info
	}
}

func (h *healthIndex) loadDeviceCm() {
	data := cmmanager.DeviceCenterCmManager.GetProcessedCm().Data
	for cmName, dev := range data {
		if dev == nil {
			continue
		}
		nodeName := strings.TrimPrefix(cmName, constant.DeviceInfoPrefix)
		h.unhealthyByNode[nodeName] = unhealthyPhyIds(dev)
	}
}

func unhealthyPhyIds(dev *constant.AdvanceDeviceFaultCm) sets.String {
	unhealthy := sets.NewString()
	for _, name := range dev.CardUnHealthy {
		if id, err := faultdomain.GetDeviceIdByDeviceName(name); err == nil {
			unhealthy.Insert(id)
		}
	}
	for _, name := range dev.NetworkUnhealthy {
		if id, err := faultdomain.GetDeviceIdByDeviceName(name); err == nil {
			unhealthy.Insert(id)
		}
	}
	for deviceName, faults := range dev.FaultDeviceList {
		for _, deviceFault := range faults {
			if state, _ := fault.GetStateLevelByFaultLevel(deviceFault.FaultLevel); state == constant.HealthyState {
				continue
			}
			if id, err := faultdomain.GetDeviceIdByDeviceName(deviceName); err == nil {
				unhealthy.Insert(id)
				break
			}
		}
	}
	return unhealthy
}

func (h *healthIndex) serverHealthy(nodeName string) bool {
	if n, ok := h.nodeByNode[nodeName]; ok && n.NodeStatus != constant.HealthyState {
		return false
	}
	if s, ok := h.switchByNode[nodeName]; ok && s.NodeStatus != constant.HealthyState {
		return false
	}
	return true
}

func (h *healthIndex) npuHealthy(nodeName, phyID string, srvHealthy bool) bool {
	if !srvHealthy {
		return false
	}
	return !h.unhealthyByNode[nodeName].Has(phyID)
}

func (b *virtualRackBuilder) addPod(rankIndex int, nodeName, serverIndex, rackID string, phyIds []int) {
	b.pods = append(b.pods, virtualRackPod{
		rankIndex:   rankIndex,
		nodeName:    nodeName,
		serverIndex: serverIndex,
		rackID:      rackID,
		phyIds:      phyIds,
	})
}

func (b *virtualRackBuilder) build() (VirtualRack, bool) {
	if len(b.pods) == 0 {
		return VirtualRack{}, false
	}
	// original_servers are deduplicated and ordered by rankIndex (design doc 4.3 contract).
	sort.Slice(b.pods, func(i, j int) bool { return b.pods[i].rankIndex < b.pods[j].rankIndex })

	rackID := b.pods[0].rackID
	serverPos := make(map[string]int)
	servers := make([]ServerRef, 0)
	mapping := make(map[string][]int)
	for _, p := range b.pods {
		if p.rackID != rackID {
			hwlog.RunLog.Warnf("virtual rack %d spans multiple racks, skip it", b.virtualRackID)
			return VirtualRack{}, false
		}
		pos, ok := serverPos[p.serverIndex]
		if !ok {
			pos = len(servers)
			serverPos[p.serverIndex] = pos
			servers = append(servers, ServerRef{ServerId: parseServerId(p.serverIndex), NodeName: p.nodeName})
		}
		mapping[strconv.Itoa(pos)] = append(mapping[strconv.Itoa(pos)], p.phyIds...)
	}
	return VirtualRack{
		VirtualRackId:      b.virtualRackID,
		Size:               countAllocatedNpu(mapping),
		OriginalRackId:     rackID,
		OriginalServers:    servers,
		OriginalNpuMapping: mapping,
	}, true
}

// countAllocatedNpu counts the NPUs actually occupied by a virtual rack.
// size means the number of NPUs actually occupied by the virtual rack, not ra-block;
// it is correct for both fully-allocated and single-node (fewer than 8 cards) cases.
func countAllocatedNpu(mapping map[string][]int) int {
	total := 0
	for _, npuIds := range mapping {
		total += len(npuIds)
	}
	return total
}

// sortedMapKeys returns map keys in numeric order (lexicographic when non-numeric) for deterministic iteration.
func sortedMapKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return lessNumericString(keys[i], keys[j]) })
	return keys
}

// sortedIntKeys returns int map keys in ascending order so virtual racks are emitted by increasing virtualRackId.
func sortedIntKeys(m map[int]*virtualRackBuilder) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func lessNumericString(a, b string) bool {
	an, aerr := strconv.Atoi(a)
	bn, berr := strconv.Atoi(b)
	if aerr == nil && berr == nil {
		return an < bn
	}
	return a < b
}
