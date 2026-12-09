// Copyright 2024-2025 Huawei Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package cmprocess contain cm processor
package cmprocess

import (
	"fmt"
	"sync"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/faultdomain"
	"clusterd/pkg/domain/faultdomain/cmmanager"
)

type baseFaultCenter[T constant.ConfigMapInterface] struct {
	processorList        []constant.FaultProcessor
	subscribeChannelList []chan int
	mutex                sync.Mutex
	cmManager            *cmmanager.FaultCenterCmManager[T]
	centerType           int
}

func newBaseFaultCenter[T constant.ConfigMapInterface](cmManager *cmmanager.FaultCenterCmManager[T], centerType int) baseFaultCenter[T] {
	return baseFaultCenter[T]{
		processorList:        make([]constant.FaultProcessor, 0),
		subscribeChannelList: make([]chan int, 0),
		mutex:                sync.Mutex{},
		cmManager:            cmManager,
		centerType:           centerType,
	}
}

func (baseCenter *baseFaultCenter[T]) Process() {
	updateOriginalCm := baseCenter.updateOriginalCm()
	origCm := baseCenter.getOriginalCm()
	var processingCm map[string]T
	if baseCenter.centerType == constant.DeviceProcessType {
		processingCm = make(map[string]T)
		for cmName, deviceInfo := range origCm {
			processingCm[faultdomain.CmNameToNodeName(cmName)] = deviceInfo
		}
	} else {
		processingCm = origCm
	}
	for _, processor := range baseCenter.processorList {
		info := constant.OneConfigmapContent[T]{
			AllConfigmap:    processingCm,
			UpdateConfigmap: updateOriginalCm,
		}
		cmType, ok := processor.Process(info).(constant.OneConfigmapContent[T])
		if !ok {
			continue
		}
		processingCm = cmType.AllConfigmap
	}
	baseCenter.setProcessedCm(processingCm)
}

// NotifySubscriber notify subscriber
func (baseCenter *baseFaultCenter[T]) NotifySubscriber() {
	if baseCenter.cmManager.IsChanged() {
		baseCenter.notifySubscriber()
	}
}

func (baseCenter *baseFaultCenter[T]) notifySubscriber() {
	for _, ch := range baseCenter.subscribeChannelList {
		if ch != nil {
			select {
			case ch <- baseCenter.centerType:
			default:
				hwlog.RunLog.Warnf("send %d notify failed.", baseCenter.centerType)
			}
		}
	}
}

func (baseCenter *baseFaultCenter[T]) addProcessors(processors []constant.FaultProcessor) {
	baseCenter.processorList = append(baseCenter.processorList, processors...)
}

// Register notify chan
func (baseCenter *baseFaultCenter[T]) Register(ch chan int) error {
	baseCenter.mutex.Lock()
	defer baseCenter.mutex.Unlock()
	if baseCenter.subscribeChannelList == nil {
		baseCenter.subscribeChannelList = make([]chan int, 0)
	}
	length := len(baseCenter.subscribeChannelList)
	if length > constant.MaxFaultCenterSubscriber {
		return fmt.Errorf("the number of registrants is %d, cannot add any more", length)
	}
	baseCenter.subscribeChannelList = append(baseCenter.subscribeChannelList, ch)
	return nil
}

func (baseCenter *baseFaultCenter[T]) getOriginalCm() map[string]T {
	return baseCenter.cmManager.GetOriginalCm().Data
}

func (baseCenter *baseFaultCenter[T]) setProcessedCm(cm map[string]T) bool {
	return baseCenter.cmManager.SetProcessedCm(cmmanager.ConfigMap[T]{Data: cm})
}

func (baseCenter *baseFaultCenter[T]) GetProcessedCm() map[string]T {
	return baseCenter.cmManager.GetProcessedCm().Data
}

func (baseCenter *baseFaultCenter[T]) updateOriginalCm() []constant.InformerCmItem[T] {
	return baseCenter.cmManager.UpdateBatchOriginalCm()
}
