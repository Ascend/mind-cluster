// Copyright 2024-2026 Huawei Technologies Co., Ltd.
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

// Package jobprocess contain job fault process
package jobprocess

import (
	"fmt"
	"sync"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/application/faultmanager/cmprocess"
	"clusterd/pkg/application/faultmanager/jobprocess/faultcodeevent"
	"clusterd/pkg/application/faultmanager/jobprocess/faultrank"
	"clusterd/pkg/application/faultmanager/jobprocess/relationfault"
	"clusterd/pkg/common/constant"
)

type faultJobProcessCenter struct {
	processorList        []constant.FaultProcessor
	subscribeChannelList []*subscriber
	mutex                sync.Mutex
}

type subscriber struct {
	ch          chan map[string]constant.JobFaultInfo
	src         string
	filterLevel []string
}

// FaultJobCenter process fault about job
var FaultJobCenter *faultJobProcessCenter

func init() {
	FaultJobCenter = &faultJobProcessCenter{
		processorList: []constant.FaultProcessor{
			relationfault.RelationProcessor,
			faultrank.JobFaultRankProcessor,
			faultcodeevent.Processor,
		},
		mutex:                sync.Mutex{},
		subscribeChannelList: make([]*subscriber, 0),
	}
}

// Process processes all fault processors in order
func (fJobCenter *faultJobProcessCenter) Process() {
	content := constant.AllConfigmapContent{
		DeviceCm: cmprocess.DeviceCenter.GetProcessedCm(),
		SwitchCm: cmprocess.SwitchCenter.GetProcessedCm(),
		NodeCm:   cmprocess.NodeCenter.GetProcessedCm(),
		DpuCm:    cmprocess.DpuCenter.GetProcessedCm(),
	}
	for _, processor := range fJobCenter.processorList {
		processor.Process(content)
	}
}

// Register notify chan
func (fJobCenter *faultJobProcessCenter) Register(ch chan map[string]constant.JobFaultInfo, src string,
	filterLevel []string) error {
	if ch == nil {
		return fmt.Errorf("invalid chanel for send")
	}
	fJobCenter.mutex.Lock()
	defer fJobCenter.mutex.Unlock()
	length := len(fJobCenter.subscribeChannelList)
	if length > constant.MaxFaultCenterSubscriber {
		return fmt.Errorf("the number of registrants is %d, cannot add any more", length)
	}
	fJobCenter.subscribeChannelList = append(fJobCenter.subscribeChannelList, &subscriber{
		ch:          ch,
		src:         src,
		filterLevel: filterLevel,
	})
	return nil
}

// NotifySubscriber notifies all registered subscribers with filtered fault rank infos
func (fJobCenter *faultJobProcessCenter) NotifySubscriber() {
	for _, sub := range fJobCenter.subscribeChannelList {
		if sub.ch == nil {
			continue
		}
		faultRankInfos := faultrank.JobFaultRankProcessor.GetJobFaultRankInfosFilterLevel(
			sub.filterLevel)
		select {
		case sub.ch <- faultRankInfos:
		default:
			hwlog.RunLog.Warnf("notify %s fault rank failed.", sub.src)
		}
	}
}
