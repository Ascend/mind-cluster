/*
Copyright 2025 Huawei Technologies Co., Ltd.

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
Package chip8node8ra64sp is using for HuaWei Ascend pin affinity schedule.
*/
package chip8node8ra64sp

import (
	"errors"
	"fmt"

	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

// acquire usable node top
func (tp *chip8node8ra64sp) getUsableTopFromNode(node plugin.NPUNode) ([]int, error) {
	if tp == nil || len(node.Annotation) == 0 {
		return nil, errors.New(util.ArgumentError)
	}

	// Check if NPUJob is nil and set default reqNPUName
	reqNPUName := util.NPUCardName // Default value
	if tp.NPUJob != nil {
		reqNPUName = tp.NPUJob.ReqNPUName
	}

	topStr, ok := node.Annotation[tp.GetAnnoName(reqNPUName)]
	if !ok || len(topStr) == 0 {
		return nil, fmt.Errorf("getUsableTopFromNode %s don't have %s", node.Name, tp.GetAnnoName(reqNPUName))
	}

	nodeTop := util.ChangeTopToIntArray(topStr, tp.GetAnnoPreVal(reqNPUName))
	// the max card num of one node is 8
	if len(nodeTop) > npuNumber8 {
		err := fmt.Errorf("node npu num is invalid, and the npus index: %v", nodeTop)
		klog.V(util.LogErrorLev).Infof(getNPUFromPodFailedPattern, tp.GetPluginName(), err.Error())
		return nil, err
	}

	return nodeTop, nil
}

func (tp *chip8node8ra64sp) checkNodeStaticParams(_ *api.TaskInfo, node plugin.NPUNode) error {
	// node in super-pod has super-podID which is not less than 0
	if node.SuperPodID < 0 {
		klog.V(util.LogDebugLev).Infof("node super-pod-id is invalid for node=%s, id=%d", node.Name, node.SuperPodID)
		return fmt.Errorf("the super-pod-id of node is invalid for node=%s, id=%d",
			node.Name, node.SuperPodID)
	}

	if node.RackID < 0 {
		klog.V(util.LogDebugLev).Infof("node rack-id is invalid for node=%s, id=%d", node.Name, node.RackID)
		return fmt.Errorf("node rack-id is invalid for node=%s, id=%d", node.Name, node.RackID)
	}
	return nil
}

func (tp *chip8node8ra64sp) checkNodeNPUNums(task *api.TaskInfo, node plugin.NPUNode) error {
	taskNPUNum, err := tp.GetTaskReqNPUNum(task)
	if err != nil {
		klog.V(util.LogDebugLev).Infof("%s GetTaskReqNPUNum err: %s", tp.GetPluginName(), err.Error())
		return err
	}

	// Check if we need multi SuperPod strategy
	// Use the same logic as getStrategyNameByNPUTaskNum to determine multi-superpod scheduling
	isMultiSuperPod := false
	strategyName := tp.getStrategyNameByNPUTaskNum()
	if strategyName == MulSuperPodsSchedule {
		isMultiSuperPod = true
	}

	nodeTop, err := tp.getUsableTopFromNode(node)
	if err != nil {
		klog.V(util.LogDebugLev).Infof("%s getUsableTopFromNode err: %s", tp.GetPluginName(), err.Error())
		return err
	}

	// For multi SuperPod strategy, check and filter network unhealthy cards
	if isMultiSuperPod {
		networkUnhealthyTopStr, ok := node.Annotation[tp.netUnhealthyKey]
		if !ok {
			// For multi SuperPod strategy, node must have network unhealthy annotation
			return fmt.Errorf("node<%s> don't have resource<%s>", node.Name, tp.netUnhealthyKey)
		}

		if len(networkUnhealthyTopStr) > 0 {
			// Filter network unhealthy cards for multi SuperPod strategy
			networkUnhealthyTop := util.ChangeTopToIntArray(networkUnhealthyTopStr, tp.GetAnnoPreVal(tp.ReqNPUName))
			nodeTop = util.RemoveCommonElement(nodeTop, networkUnhealthyTop)
		}
	}

	if util.IsFullDpuCardTask(task, node.Annotation) {
		dpuAffectedNPU := k8s.GetDpuFaultAffectedNPU(node.Annotation)
		if len(dpuAffectedNPU) > 0 {
			nodeTop = util.RemoveCommonElement(nodeTop, dpuAffectedNPU)
			klog.V(util.LogInfoLev).Infof("task %s is rdma task, remove dpu affected npu %v from nodeTop, left %v",
				task.Name, dpuAffectedNPU, nodeTop)
		}
	}

	if err = tp.NPUHandler.JudgeNodeAndTaskNPU(taskNPUNum, nodeTop); err != nil {
		klog.V(util.LogDebugLev).Infof("%s JudgeNodeAndTaskNPU err: %s", task.Name, err.Error())
		return fmt.Errorf("checkNodeNPUByTask %s err: %s", util.NodeNotMeetTopologyWarning, err.Error())
	}
	return nil
}

// get the NPU topology of one rack, with up to nine eight-NPU nodes
func (tp *chip8node8ra64sp) getRackNPUTop(nodes []nodeBaseInfo) rackNpuTopType {
	var rackNPUTop rackNpuTopType
	if len(nodes) < 1 {
		return rackNPUTop
	}
	if len(nodes) > tp.rackNodeNum {
		klog.V(util.LogErrorLev).Infof("one rack<%d> max nodes num=%d,but recived nodes num=%d",
			nodes[0].rackID, tp.rackNodeNum, len(nodes))
		return rackNPUTop
	}
	for index, node := range nodes {
		nodeTop, err := tp.getUsableTopFromNode(tp.Nodes[node.name])
		if err != nil {
			klog.V(util.LogErrorLev).Infof("the node<%s> getUsableTopFromNode err: %s in getRackNPUTop",
				node.name, err.Error())
			return rackNPUTop
		}
		rackNPUTop[index] = getUsableNPUIndex(nodeTop, tp.rackNodeNum)
	}
	for i := len(nodes); i < tp.rackNodeNum; i++ {
		rackNPUTop[i] = [nodeNPUNum]bool{}
	}
	klog.V(util.LogInfoLev).Infof("the npu topo of rack<%d> is %v", nodes[0].rackID, rackNPUTop)
	return rackNPUTop
}
