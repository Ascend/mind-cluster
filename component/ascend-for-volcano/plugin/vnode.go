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
Package plugin is using for HuaWei Ascend pin affinity schedule.
*/
package plugin

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

func (n *NPUNode) setNodeVNPUInfo(ni *api.NodeInfo, jobTemplate map[string]map[string]util.VResource) error {
	n.VNode = VNode{
		Chips:            make(map[int]*VChip, util.MapInitNum),
		UnhealthyChipIds: make(map[int]struct{}),
	}

	if !n.checkDyVNodeResourceInitialized() {
		return fmt.Errorf("setNodeVNPUInfo %s: DyVNode resource not initialized", n.Name)
	}

	// 1. get chipKind like Ascend910, chipLabel like Ascend310P-8
	if err := n.setChipPropertiesFromNPUNode(); err != nil {
		return fmt.Errorf("setNodeVNPUInfo %s: %v", n.Name, err)
	}

	// 2. get resource capacity, totalChipNum, freeChipNum
	if err := n.setTotalResAndChipNumByTemplates(); err != nil {
		return fmt.Errorf("setNodeVNPUInfo node %s: %v", n.Name, err)
	}

	// 3. create vChips on node and update vChip resource
	if err := n.initVChips(ni, jobTemplate); err != nil {
		return fmt.Errorf("setNodeVNPUInfo node %s: %v", n.Name, err)
	}

	n.ValidVNode = true
	klog.V(util.LogDebugLev).Infof("setNodeVNPUInfo %s initialisation success:<%#v>", n.Name, n.VNode)
	return nil
}

func initTemplate() []util.VTemplate {
	nodeTemplate := make([]util.VTemplate, util.NPUIndex10)
	nodeTemplate[0] = util.VTemplate{
		ChipKind: util.Ascend310P,
		AICore:   util.NPUIndex8,
		AICPU:    util.NPUIndex7,
	}
	nodeTemplate[util.NPUIndex1] = util.VTemplate{
		ChipKind: ChipTypeB1,
		AICore:   util.CoreNum25,
		AICPU:    util.CpuNum6,
	}
	nodeTemplate[util.NPUIndex2] = util.VTemplate{
		ChipKind: ChipTypeB2C,
		AICore:   util.CoreNum24,
		AICPU:    util.CpuNum6,
	}
	nodeTemplate[util.NPUIndex3] = util.VTemplate{
		ChipKind: ChipTypeB3,
		AICore:   util.CoreNum20,
		AICPU:    util.CpuNum6,
	}
	nodeTemplate[util.NPUIndex4] = util.VTemplate{
		ChipKind: ChipTypeB4,
		AICore:   util.CoreNum20,
		AICPU:    util.CpuNum6,
	}
	nodeTemplate[util.NPUIndex5] = util.VTemplate{
		ChipKind: ChipTypeB2,
		AICore:   util.CoreNum24,
		AICPU:    util.CpuNum6,
	}
	nodeTemplate[util.NPUIndex6] = util.VTemplate{
		ChipKind: util.Ascend310P,
		AICore:   util.CoreNum10,
		AICPU:    util.NPUIndex7,
	}
	nodeTemplate[util.NPUIndex7] = util.VTemplate{
		ChipKind: ChipTypeB41,
		AICore:   util.CoreNum20,
		AICPU:    util.CpuNum6,
	}
	nodeTemplate[util.NPUIndex8] = util.VTemplate{
		ChipKind: ServerTypeA3X20,
		AICore:   util.CoreNum20,
		AICPU:    util.CpuNum6,
	}
	nodeTemplate[util.NPUIndex9] = util.VTemplate{
		ChipKind: ServerTypeA3X24,
		AICore:   util.CoreNum24,
		AICPU:    util.CpuNum6,
	}
	return nodeTemplate
}

func (n *NPUNode) checkDyVNodeResourceInitialized() bool {
	return n.Capability[util.AscendNPUCore] > 0
}

// setChipPropertiesFromNPUNode returns chipKind, chipLabel, accType
func (n *NPUNode) setChipPropertiesFromNPUNode() error {
	chipKind, err := n.GetChipKindFromNpuNode() // 1. set ChipKind(Ascend910/Ascend310/Ascend310P)
	if err != nil {
		return fmt.Errorf("setNodeVNPUInfo node %s: %v", n.Name, err)
	}
	n.VNode.ChipKind = chipKind

	serverType, ok := util.GetLabelValue(n.Label, util.NPUServerTypeLabel, util.ServerTypeDeprecated)
	if !ok {
		return fmt.Errorf("setNodeVNPUInfo node %s no node label <%s>&<%s>", n.Name,
			util.NPUServerTypeLabel, util.ServerTypeDeprecated)
	}
	n.VNode.ServerType = serverType

	chipType, ok := util.GetLabelValue(n.Label, util.NPUChipNameLabel, util.ChipTypeKeyDeprecated)
	if !ok {
		return fmt.Errorf("setNodeVNPUInfo node %s no node label <%s>&<%s>", n.Name,
			util.NPUChipNameLabel, util.ChipTypeKeyDeprecated)
	}
	n.VNode.ChipType = chipType

	nodeFreeChips, ok := n.Annotation[util.HwPreName+n.VNode.ChipKind] // 3. set free chip num from device-info
	if !ok {
		return errors.New("getFreeChipNum failed")
	}

	nodeFreeChipsSplit := strings.Split(nodeFreeChips, ",")
	n.VNode.FreeChipNum = len(nodeFreeChipsSplit)

	return nil
}

// GetChipKindFromNpuNode derives chipKind from chip.name label first,
// falling back to old accelerator label. Returns Ascend910/Ascend310p/Ascend310.
func (n NPUNode) GetChipKindFromNpuNode() (string, error) {
	// 1. Try deriving from chip.name label (new approach)
	chipName, ok := util.GetLabelValue(n.Label, util.NPUChipNameLabel, util.ChipTypeKeyDeprecated)
	if ok {
		chipKind, success := deriveAcceleratorFromChipName(chipName)
		if success && chipKind != "" {
			return chipKind, nil
		}
	}
	// 2. Fallback: read old accelerator label
	tempVal, ok := util.GetLabelValue(n.Label, util.AcceleratorDeprecated)
	if !ok {
		return "", fmt.Errorf("getChipKindFromNpuNode: chip.name and accelerator label both absent")
	}
	chipKind := strings.Split(tempVal, "-")
	if len(chipKind) < util.NPUIndex2 {
		return "", fmt.Errorf("getChipKindFromNpuNode label %s value %s %s", util.AcceleratorDeprecated,
			chipKind, FormatIncorrectError)
	}
	return chipKind[1], nil
}

// deriveAcceleratorFromChipName derives accelerator from chipName, aligning with
// GetDevType + acceleratorLabelMap logic. 910A/910B/910A3 all map to Ascend910.
// Returns (result, derived). derived=false means unable to determine from chipName.
func deriveAcceleratorFromChipName(chipName string) (string, bool) {
	if chipName == "" {
		return "", false
	}
	// A5: Is910A5Chip checks prefix "Ascend950"
	if strings.HasPrefix(chipName, Ascend950Prefix) {
		return util.NPULowerCase, true
	}
	// Match GetDeviceTypeByChipName logic, map through acceleratorLabelMap
	if strings.Contains(chipName, chipNameAscend310P) { // 310P → Ascend310P → Accelerator310PLabel
		return util.Ascend310P, true
	}
	if strings.Contains(chipName, chipNameAscend310B) { // 310B → NOT in acceleratorLabelMap
		return "", true
	}
	if strings.Contains(chipName, chipNameAscend310) { // 310 → Accelerator310Label
		return util.Ascend310, true
	}
	if strings.Contains(chipName, chipNameAscend910) { // 910A/910B/910A3 → Accelerator910Label
		return util.Ascend910, true
	}
	return "", false
}

// setTotalResAndChipNumByTemplates set totalRes, totalChipNum and serverType
func (n *NPUNode) setTotalResAndChipNumByTemplates() error {
	// 1. get and set total AiCore from capability like Capacity: huawei.com/npu-core: 56
	totalCore, ok := n.Capability[util.AscendNPUCore]
	if !ok {
		return fmt.Errorf("getTotalResFromNpuNode no resource <%s>", util.AscendNPUCore)
	}
	n.VNode.TotalRes.Aicore = int(totalCore / util.NPUHexKilo)

	numCorePerChip, err := n.getVChipCoreNum()
	if err != nil || numCorePerChip == 0 {
		return fmt.Errorf("getTotalChipNum error: %v or numCorePerChip zero number: %d",
			util.SafePrint(err), numCorePerChip)
	}
	n.AiCorePerChip = numCorePerChip

	// 2.2 get totalChipNum use totalChipNum = totalCoreNum / coreNumPerChip
	totalChipNum, err := n.getTotalChipNum()
	if err != nil {
		return fmt.Errorf("getTotalResFromNpuNode failed: %v", err)
	}
	n.VNode.TotalChipNum = totalChipNum

	// 2.2 get cpuNum per chip use totalAiCpuNum = aicpuNumPerChip * totalChipNum
	templates := initTemplate()
	cpuPerChip := n.getCpuNumPerChip(templates)
	if cpuPerChip == util.ErrorInt {
		return errors.New("getTotalResFromNpuNode get aicpu from template failed")
	}
	n.VNode.TotalRes.Aicpu = cpuPerChip * totalChipNum
	n.VNode.TotalRes.DVPP = AscendDVPPEnabledOff

	return nil
}

func (n NPUNode) getCpuNumPerChip(templates []util.VTemplate) int {
	cpuPerChip := util.ErrorInt
	for _, temp := range templates {
		if (temp.ChipKind != n.VNode.ChipKind && temp.ChipKind != n.VNode.ChipType &&
			temp.ChipKind != n.VNode.ServerType) ||
			temp.AICore*n.TotalChipNum != n.VNode.TotalRes.Aicore {
			continue
		}
		cpuPerChip = temp.AICPU
	}
	return cpuPerChip
}

func (n *NPUNode) initVChips(ni *api.NodeInfo, taskTemplate map[string]map[string]util.VResource) error {
	chipTotalRes := n.VNode.getVChipTotalRes()
	if err := n.createNodeNewVChips(chipTotalRes); err != nil {
		klog.V(util.LogDebugLev).Infof("vNode %s %s.", n.Name, util.SafePrint(err))
	} // 3. create new VChip by freeCardID whole card

	if err := n.setUnhealthyChipIds(); err != nil {
		klog.V(util.LogDebugLev).Infof("vNode %s %s.", n.Name, err)
	}
	for _, ti := range ni.Tasks {
		if !util.IsNPUTask(ti) {
			continue
		}
		n.VNode.addNPUResource(ti.Pod, chipTotalRes, taskTemplate)
	} // 4. update VChips and create VChips for chips being occupied

	return nil
}

func (n NPUNode) createNodeNewVChips(chipTotalRes util.VResource) error {
	healthyCardIDs, getErr := n.getCardIDsFromNodeAndDeviceInfo(cardHealthySuffix)
	if getErr != nil {
		return fmt.Errorf("getFreeCardIDsFromDeviceInfo %s", util.SafePrint(getErr))
	}
	klog.V(util.LogDebugLev).Infof("createNodeNewVChips healthy chips: %#v", healthyCardIDs)
	for _, freeCardID := range healthyCardIDs {
		n.VNode.Chips[freeCardID] = n.VNode.NewVChip(freeCardID, chipTotalRes)
	}
	return nil
}

func (n *NPUNode) setUnhealthyChipIds() error {
	unhealthyCardIDs, getErr := n.getCardIDsFromNodeAndDeviceInfo(util.NPUUnhealthySuffix)
	if getErr != nil {
		return fmt.Errorf("getFreeCardIDsFromDeviceInfo %s", getErr)
	}
	for _, unhealthyCardID := range unhealthyCardIDs {
		n.VNode.UnhealthyChipIds[unhealthyCardID] = struct{}{}
	}
	return nil
}

func (n *NPUNode) getCardIDsFromNodeAndDeviceInfo(cardHealthTypeSuffix string) ([]int, error) {
	// 1. get health chips
	ChipsStr, ok := n.Annotation[util.HwPreName+n.VNode.ChipKind+cardHealthTypeSuffix]
	if !ok {
		klog.V(util.LogDebugLev).Infof("%s get healthy card failed", n.Name)
		return nil, fmt.Errorf("no key: %s", util.HwPreName+n.VNode.ChipKind)
	}

	CardIDs := make([]int, 0)
	Chips := strings.Split(ChipsStr, ",")
	for _, chip := range Chips {
		if chip == "" {
			continue
		}
		strID := strings.TrimPrefix(chip, n.VNode.ChipKind+"-")
		chipID, aErr := strconv.Atoi(strID)
		if aErr != nil {
			klog.V(util.LogDebugLev).Infof("%s %s covert to int %s", chip, strID, util.SafePrint(aErr))
			continue
		}
		CardIDs = append(CardIDs, chipID)
	}

	if len(CardIDs) == 0 {
		return nil, fmt.Errorf("nil cards in %s", n.Name)
	}
	return CardIDs, nil
}

// getTotalChipNum used after aicorePerChip set
func (vNode *VNode) getTotalChipNum() (int, error) {
	totalChipNum := vNode.TotalRes.Aicore / vNode.AiCorePerChip
	if vNode.TotalRes.Aicore%vNode.AiCorePerChip != 0 {
		return 0, errors.New("getTotalChipNum error: total resource cannot be divided by coreNumPerChip")
	}
	if totalChipNum == 0 {
		return 0, errors.New("getTotalChipNum error: total chip number zero")
	}
	return totalChipNum, nil
}

// NewVChip create new vChip
func (vNode *VNode) NewVChip(id int, totalRes util.VResource) *VChip {
	if vNode == nil {
		klog.V(util.LogDebugLev).Infof("NewVChip failed: %s", util.ArgumentError)
		return nil
	}
	chipName := vNode.ChipKind + "-" + strconv.Itoa(id)
	vChip := VChip{
		PodMap:   make(map[string]*v1.Pod, util.MapInitNum),
		Name:     chipName,
		Kind:     vNode.ChipKind,
		CoreNum:  vNode.AiCorePerChip,
		TotalRes: totalRes,
		FreeRes:  totalRes,
	}
	vChip.TotalRes.DVPP = AscendDVPPEnabledOff
	vChip.UsedRes.DVPP = AscendDVPPEnabledOff
	vChip.FreeRes.DVPP = AscendDVPPEnabledOn

	if strings.HasPrefix(vNode.ServerType, util.ServerTypeDual) {
		vChip.setIsDual(true)
	}

	return &vChip
}

// addNPUResource update all pod resource to node
func (vNode *VNode) addNPUResource(pod *v1.Pod, chipTotalRes util.VResource,
	taskTemplate map[string]map[string]util.VResource) {
	coreNameStr, ok := pod.Annotations[util.AscendNPUCore]
	if !ok {
		klog.V(util.LogDebugLev).Infof("addNPUResource pod %s %s no value", pod.Name, util.AscendNPUCore)
		return
	}

	if isPodWholeCardFromAscendCore(coreNameStr) {
		vNode.addNPUResourceWholeCard(pod)
		return
	}
	vNode.addNPUResourceVNPUCard(pod, chipTotalRes, taskTemplate)
}

func (vNode *VNode) getVChipCoreNum() (int, error) {
	serverTypeSplit := strings.Split(vNode.ServerType, "-")
	if len(serverTypeSplit) < util.NPUIndex2 {
		return 0, fmt.Errorf("getVChipCoreNum serverType %s format error", vNode.ServerType)
	}
	coreNum, err := strconv.Atoi(serverTypeSplit[1])
	if err != nil {
		return 0, fmt.Errorf("getVChipCoreNum serverType %s split error", vNode.ServerType)
	}
	return coreNum, nil
}

func (vNode *VNode) getVChipTotalRes() util.VResource {
	AiCore := vNode.TotalRes.Aicore / vNode.TotalChipNum
	AiCpu := vNode.TotalRes.Aicpu / vNode.TotalChipNum
	return util.VResource{
		Aicore: AiCore,
		Aicpu:  AiCpu,
		DVPP:   AscendDVPPEnabledOff,
	}
}

func (vNode *VNode) getPodUsedRes(pod *v1.Pod, taskTemplate map[string]map[string]util.VResource) *util.VResource {
	realStr, ok := pod.Annotations[util.AscendNPUCore]
	if !ok {
		klog.V(util.LogErrorLev).Infof("getPodUsedRes get pod<%s> %s value failed", pod.Name,
			util.AscendNPUCore)
		return nil
	}
	ascendRealSplit := strings.Split(realStr, "-")
	if len(ascendRealSplit) != util.NPUIndex2 {
		klog.V(util.LogErrorLev).Infof("getPodUsedRes get pod<%s> %s format error", pod.Name, realStr)
		return nil
	}
	var key string
	if vNode.ChipKind == util.Ascend310P {
		key = vNode.ChipKind
	} else if strings.HasPrefix(vNode.ServerType, ServerTypeA3Prefix) {
		key = vNode.ServerType
	} else {
		key = vNode.ChipType
	}
	return getResourceFromTemplate(key, ascendRealSplit[1], taskTemplate)
}

// addNPUResourceWholeCard Ascend910-0,Ascend910-1
func (vNode *VNode) addNPUResourceWholeCard(pod *v1.Pod) {
	physicsID, err := getCardPhysicsIDFromAscendCore(pod, true)
	if err != nil || len(physicsID) == 0 {
		return
	}
	for _, id := range physicsID {
		_, isCardunhealthy := vNode.UnhealthyChipIds[id]
		if isCardunhealthy {
			continue
		}
		// 1. get resource of pod, which is chip total resource
		podVResource := vNode.getVChipTotalRes()

		// 2. get chip id
		curVChip, ok := vNode.Chips[id]
		if !ok {
			curVChip = vNode.NewVChip(id, podVResource)
			vNode.Chips[id] = curVChip
		}

		// 3. update node
		curVChip.Unstable = curVChip.isPodResUnstable(pod) || curVChip.Unstable
		curVChip.addRealCardID(strconv.Itoa(id))
		curVChip.addPodToPodMap(pod)
		curVChip.UsedRes.Add(podVResource)
		curVChip.FreeRes.Sub(podVResource)
	}
}

// addNPUResourceVNPUCard ascendStr Ascend310P-4c.3cpu.ndvpp-100(VNPUID)-1(physic ID)_1（vgroupID）
func (vNode *VNode) addNPUResourceVNPUCard(pod *v1.Pod, chipTotalRes util.VResource,
	taskTemplate map[string]map[string]util.VResource) {
	// 1. get physics id
	physicsID, err := getCardPhysicsIDFromAscendCore(pod, false)
	if err != nil || len(physicsID) != util.NPUIndex1 {
		klog.V(util.LogErrorLev).Infof("addNPUResourceVNPUCard get pod<%s> card physics id failed", pod.Name)
		return
	}
	_, isCardunhealthy := vNode.UnhealthyChipIds[physicsID[0]]
	if isCardunhealthy {
		klog.V(util.LogErrorLev).Infof("addNPUResourceVNPUCard get pod<%s> card is unhealthy", pod.Name)
		return
	}
	// 2. add chip to node
	curVChip, ok := vNode.Chips[physicsID[0]]
	if !ok {
		curVChip = vNode.NewVChip(physicsID[0], chipTotalRes)
		vNode.Chips[physicsID[0]] = curVChip
	}
	curVChip.Unstable = curVChip.isPodResUnstable(pod) || curVChip.Unstable
	curVChip.addRealCardID(pod.Annotations[util.AscendNPUPodRealUse])
	curVChip.addPodToPodMap(pod)
	curVChip.setSegmentFlag(true)

	// 3. get resource of pod
	podVResource := vNode.getPodUsedRes(pod, taskTemplate)
	if podVResource == nil {
		klog.V(util.LogErrorLev).Infof("addNPUResource resolving pod<%s> resource failed", pod.Name)
		return
	}
	// 4. update node properties
	curVChip.UsedRes.Add(*podVResource)
	curVChip.FreeRes.Sub(*podVResource)
	curVChip.UpdateDVPP(podVResource.DVPP)
}

// isPodResUnstable return true if chip stable
func (vChip *VChip) isPodResUnstable(pod *v1.Pod) bool {
	realStr, ok := pod.Annotations[util.AscendNPUPodRealUse]
	return !ok || realStr == ""
}

func (vChip *VChip) setIsDual(value bool) {
	vChip.IsDual = value
}

func (vChip *VChip) setSegmentFlag(value bool) {
	vChip.SegmentFlag = value
}

func (vChip *VChip) addRealCardID(id string) {
	if id == "" {
		return
	}
	vChip.ID = append(vChip.ID, id)
}

func (vChip *VChip) addPodToPodMap(pod *v1.Pod) {
	vChip.PodMap[string(pod.UID)] = pod
}

// UpdateDVPP update dvpp according to pod resource
func (vChip *VChip) UpdateDVPP(podResDVPP string) {
	if vChip == nil {
		klog.V(util.LogDebugLev).Infof("UpdateDVPP failed: %s", util.ArgumentError)
		return
	}
	if podResDVPP == AscendDVPPEnabledOn {
		vChip.UsedRes.DVPP = AscendDVPPEnabledOn
		vChip.FreeRes.DVPP = AscendDVPPEnabledOff
	}
	if podResDVPP == AscendDVPPEnabledOff && vChip.UsedRes.DVPP == AscendDVPPEnabledOff {
		vChip.UsedRes.DVPP = AscendDVPPEnabledOff
		vChip.FreeRes.DVPP = AscendDVPPEnabledOn
	}
	if podResDVPP == AscendDVPPEnabledNull && vChip.UsedRes.DVPP != AscendDVPPEnabledOn {
		vChip.UsedRes.DVPP = AscendDVPPEnabledNull
		vChip.FreeRes.DVPP = AscendDVPPEnabledNull
	}
}

// IsNodeNotMeetRes judge the node meet resource or not.
func (n NPUNode) IsNodeNotMeetRes(taskResReq util.VResource) bool {
	return !n.isNodeTotalResEnough(taskResReq) || !n.isNodeChipResEnough(taskResReq)
}

// isNodeTotalResEnough judge node total resource enough
func (n NPUNode) isNodeTotalResEnough(vRes util.VResource) bool {
	var nodeResFree util.VResource
	for _, chip := range n.VNode.Chips {
		if chip.Unstable {
			klog.V(util.LogDebugLev).Infof("chip <%s> unstable, resource exempted", chip.Name)
		}
		nodeResFree.Add(chip.FreeRes)
	}
	return nodeResFree.BeGreater(vRes)
}

// isNodeChipResEnough judge if chip on node can be allocated to job
func (n NPUNode) isNodeChipResEnough(vRes util.VResource) bool {
	if n.IsResourceWholeCard(vRes.Aicore) {
		return n.VNode.isNodeChipResEnoughWholeCard(vRes)
	}
	for _, vChip := range n.Chips {
		if !vChip.isChipMeetResReq(vRes) || vChip.Unstable {
			klog.V(util.LogDebugLev).Infof("vChip %s does not meet resource requirements", vChip.Name)
			continue
		}
		return true
	}
	return false
}

func (vNode VNode) isNodeChipResEnoughWholeCard(vRes util.VResource) bool {
	freeWholeCard := 0
	for _, vChip := range vNode.Chips {
		if vChip.SegmentFlag || vChip.FreeRes.Aicore == 0 {
			continue
		}
		freeWholeCard += 1
	}
	return vRes.Aicore/vNode.AiCorePerChip <= freeWholeCard
}

// GetNodeTopForWholeCard get node top for whole card
func (vNode VNode) GetNodeTopForWholeCard() []int {
	var nodeTop []int
	for chipId, vChip := range vNode.Chips {
		if vChip.SegmentFlag || vChip.FreeRes.Aicore == 0 {
			continue
		}
		nodeTop = append(nodeTop, chipId)
	}
	return nodeTop
}

// isChipMeetResReq check chip resource can be allocated as the task requires
func (vChip *VChip) isChipMeetResReq(vRes util.VResource) bool {
	if vChip == nil {
		klog.V(util.LogDebugLev).Infof("isChipMeetResReq failed: %s", util.ArgumentError)
		return false
	}
	if !vChip.isChipResourceEnough(vRes) {
		klog.V(util.LogDebugLev).Infof("vChip %s resource <%#v> not enough", vChip.Name, vChip.FreeRes)
		return false
	}
	if !vChip.isChipVGroupValid(vRes) {
		klog.V(util.LogDebugLev).Infof("vChip %s vGroup not enough", vChip.Name)
		return false
	}
	if !vChip.isChipDVPPValid(vRes) {
		klog.V(util.LogDebugLev).Infof("vChip %s DVPP not enough", vChip.Name)
		return false
	}
	return true
}

// isChipResourceEnough check if core is enough for task
func (vChip *VChip) isChipResourceEnough(vRes util.VResource) bool {
	return vChip.FreeRes.BeGreater(vRes)
}

// isChipVGroupValid check if vGroup is valid
func (vChip *VChip) isChipVGroupValid(vRes util.VResource) bool {
	if vChip.Kind != util.Ascend310P {
		klog.V(util.LogDebugLev).Infof("not %s task, no need to check vGroup", util.Ascend310P)
		return true
	}

	if !vChip.SegmentFlag {
		klog.V(util.LogDebugLev).Info("whole card, no need to check vGroup")
		return true
	}

	vGroups := vChip.getVGroups()

	if len(vGroups) == util.NPUIndex3 && vRes.Aicore >= util.NPUIndex4 {
		klog.V(util.LogDebugLev).Infof("%d vGroups, only support 1,2 core", len(vGroups))
		return false
	}

	if len(vGroups) == util.NPUIndex4 && vRes.Aicore >= util.NPUIndex2 {
		klog.V(util.LogDebugLev).Infof("%d vGroups, only support 1 core", len(vGroups))
		return false
	}

	return true
}

// realChip like:Ascend310P-2c.1cpu-105-0_3.
func (vChip *VChip) getVGroups() []int {
	vGroups := make([]int, 0)
	for _, realChip := range vChip.ID {
		realChipSplit := strings.Split(realChip, "_")
		if len(realChipSplit) < util.NPUIndex2 {
			continue
		}
		vGroupStr := realChipSplit[len(realChipSplit)-1]
		vGroup, err := strconv.Atoi(vGroupStr)
		if err != nil {
			continue
		}
		var existFlag bool
		for _, v := range vGroups {
			if vGroup == v {
				existFlag = true
				break
			}
		}
		if !existFlag {
			vGroups = append(vGroups, vGroup)
		}
	}

	return vGroups
}

func (vChip *VChip) isChipDVPPValid(vRes util.VResource) bool {
	// 1. if task dvpp on, the node's free resource must support dvpp
	if vRes.DVPP == AscendDVPPEnabledOn && vChip.FreeRes.DVPP != AscendDVPPEnabledOn {
		return false
	}
	// 2. if task dvpp null, the node's free resource cannot be off
	if vRes.DVPP == AscendDVPPEnabledNull && vChip.FreeRes.DVPP == AscendDVPPEnabledOff {
		return false
	}
	// 3. if task dvpp no, the node's free resource can be any
	return true
}

// SelectChipFromNode get chip with least resource that meets vRes requirements
func (vNode *VNode) SelectChipFromNode(vRes util.VResource) (string, error) {
	if vNode == nil {
		klog.V(util.LogDebugLev).Infof("SelectChipFromNode failed: %s", util.ArgumentError)
		return "", errors.New(util.ArgumentError)
	}
	var vChipSlice []*VChip
	for _, Chip := range vNode.Chips {
		vChipSlice = append(vChipSlice, Chip)
	}

	tempVChips := vChipsList(vChipSlice)
	sort.Sort(tempVChips)
	if len(tempVChips) == 0 {
		return "", fmt.Errorf("selectChipFromNode sorted chips len 0")
	}

	if vNode.IsResourceWholeCard(vRes.Aicore) {
		return vNode.selectChipFromNodeWhole(tempVChips, vRes)
	}
	return vNode.selectChipFromNodeSegment(tempVChips, vRes)
}

func (vNode *VNode) selectChipFromNodeSegment(vChip []*VChip, vRes util.VResource) (string, error) {
	sort.Sort(vChipsList(vChip))
	for _, chip := range vChip {
		if !chip.isChipMeetResReq(vRes) || chip.Unstable {
			klog.V(util.LogDebugLev).Infof("chip %s does not meet resource requirements", chip.Name)
			continue
		}
		chipID, err := getWholeCardIDFromAscendReal(chip.Name)
		if err != nil {
			return "", fmt.Errorf("selectChipFromNodeSegment chip name <%s> err: %s", chip.Name,
				util.SafePrint(err))
		}
		return strconv.Itoa(chipID), nil
	}

	return "", fmt.Errorf("selectChipFromNodeSegment available chip not found for req <%d>", vRes.Aicore)
}

func (vNode *VNode) selectChipFromNodeWhole(vChips []*VChip, vRes util.VResource) (string, error) {
	reqCardNum := vRes.Aicore / vNode.AiCorePerChip
	allocCardNum := 0
	if reqCardNum == 0 {
		klog.V(util.LogDebugLev).Infof("selectChipFromNodeWhole aiCore:%d perCard:%d", vRes.Aicore,
			vNode.AiCorePerChip)
		return "", errors.New("task require card number 0")
	}
	vResChip := util.VResource{
		Aicore: vRes.Aicore / reqCardNum,
		Aicpu:  vRes.Aicpu / reqCardNum,
		DVPP:   AscendDVPPEnabledNull,
	}
	cardNames := make([]string, 0)
	for _, chip := range vChips {
		if !chip.isChipMeetResReq(vResChip) || chip.SegmentFlag {
			klog.V(util.LogDebugLev).Infof("chip %s does not meet whole card resource requirements", chip.Name)
			continue
		}
		chipID, err := getWholeCardIDFromAscendReal(chip.Name)
		if err != nil {
			return "", fmt.Errorf("selectChipFromNodeWhole chip name <%s> err: %s", chip.Name,
				util.SafePrint(err))
		}
		cardNames = append(cardNames, strconv.Itoa(chipID))
		allocCardNum += 1
		if allocCardNum == reqCardNum {
			return strings.Join(cardNames, ","), nil
		}
	}
	return "", fmt.Errorf("selectChipFromNodeWhole free whole chip <%d> not enough for req <%d>", allocCardNum,
		reqCardNum)
}

// IsResourceWholeCard judge if resource is whole card by node total resource
func (vNode *VNode) IsResourceWholeCard(aiCore int) bool {
	if vNode == nil {
		klog.V(util.LogDebugLev).Infof("IsResourceWholeCard failed: %s", util.ArgumentError)
		return false
	}
	chipCoreNum, err := vNode.getVChipCoreNum()
	if err != nil || chipCoreNum == 0 {
		klog.V(util.LogWarningLev).Infof("IsResourceWholeCard get chipCoreNum failed or zero number")
		return false
	}
	return aiCore%chipCoreNum == 0
}

type vChipsList []*VChip

// Len for order.
func (vChips vChipsList) Len() int {
	return len(vChips)
}

// Less for order.
func (vChips vChipsList) Less(i, j int) bool {
	if i >= vChips.Len() || j >= vChips.Len() {
		return false
	}
	return !vChips[i].FreeRes.BeGreater(vChips[j].FreeRes)
}

// Swap for order.
func (vChips vChipsList) Swap(i, j int) {
	if i >= vChips.Len() || j >= vChips.Len() {
		return
	}
	vChips[i], vChips[j] = vChips[j], vChips[i]
}
