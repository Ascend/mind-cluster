// Copyright 2024 Huawei Technologies Co., Ltd.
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

// Package resource a series of resource function
package resource

import (
	"context"
	"strconv"
	"sync"
	"time"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/application/faultmanager"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/device"
	"clusterd/pkg/domain/dpu"
	"clusterd/pkg/domain/faultdomain"
	"clusterd/pkg/domain/node"
	"clusterd/pkg/domain/switchinfo"
	"clusterd/pkg/interface/kube"
)

var (
	processCount              = 0
	maxTimePerSecond          = 5
	atLeastReportCycle        = int64(5)
	currentClusterDeviceCmNum = 0
	currentClusterSwitchCmNum = 0
	currentClusterDpuCmNum    = 0
	initTime                  int64
	updateChan                = make(chan int, 5)
	reportTime                int64
	cycleTicker               *time.Ticker
)

// AddNewMessageTotal when receive new device info or receive new node info or event 5s,add message to chan
func AddNewMessageTotal() {
	select {
	case updateChan <- constant.AllProcessType:
	default:
		hwlog.RunLog.Warnf("AddNewMessageTotal failed")
	}
}

// Report new message report to configmaps, the number of configmap is determined by the number of messages
func Report(ctx context.Context) {
	initTime = time.Now().UnixMilli()
	reportTime = time.Now().UnixMilli()
	timeSleepInitOnce := sync.Once{}
	faultmanager.GlobalFaultProcessCenter.Register(updateChan, constant.AllProcessType)
	go cycleReport(ctx)
	for {
		select {
		case whichToReport, ok := <-updateChan:
			if !ok {
				hwlog.RunLog.Errorf("catch invalid update signal")
				return
			}
			timeSleepInitOnce.Do(func() {
				// when informer begin, frequent add messages
				time.Sleep(time.Second)
			})
			switch whichToReport {
			case constant.DeviceProcessType:
				deviceArr := device.GetSafeData(faultdomain.AdvanceFaultMapToOriginalFaultMap[*constant.DeviceInfo](
					faultmanager.QueryDeviceInfoToReport()))
				updateDeviceInfoCm(deviceArr)
			case constant.NodeProcessType:
				nodeArr := node.GetData(faultmanager.QueryNodeInfoToReport())
				updateNodeInfoCm(nodeArr)
			case constant.SwitchProcessType:
				switchArr := switchinfo.GetSafeData(faultmanager.QuerySwitchInfoToReport())
				updateSwitchInfoCm(switchArr)
			case constant.DpuProcessType:
				dpuArr := dpu.GetSafeData(faultmanager.QueryDpuInfoToReport())
				updateDpuInfoCm(dpuArr)
			case constant.AllProcessType:
				deviceArr := device.GetSafeData(faultdomain.AdvanceFaultMapToOriginalFaultMap[*constant.DeviceInfo](
					faultmanager.QueryDeviceInfoToReport()))
				nodeArr := node.GetData(faultmanager.QueryNodeInfoToReport())
				switchArr := switchinfo.GetSafeData(faultmanager.QuerySwitchInfoToReport())
				dpuArr := dpu.GetSafeData(faultmanager.QueryDpuInfoToReport())
				updateAllCm(deviceArr, nodeArr, switchArr, dpuArr)
			default:
				hwlog.RunLog.Errorf("unhandled type %d", whichToReport)
			}
			reportTime = time.Now().UnixMilli()
			processCount++
			limitRate()
		case <-ctx.Done():
			hwlog.RunLog.Info("reporter stop work")
			return
		}
	}
}

func limitRate() {
	if processCount < maxTimePerSecond {
		return
	}
	processCount = 0
	if time.Now().UnixMilli()-initTime < time.Second.Milliseconds() {
		time.Sleep(time.Second)
	}
	initTime = time.Now().UnixMilli()
}

func cycleReport(ctx context.Context) {
	cycleTicker = time.NewTicker(1 * time.Second)
	defer cycleTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			hwlog.RunLog.Infof("reporter cycle task stop work")
			return
		case _, ok := <-cycleTicker.C:
			if !ok {
				hwlog.RunLog.Errorf("catch invalid signal")
				return
			}
			if time.Now().UnixMilli()-reportTime > atLeastReportCycle*time.Second.Milliseconds() {
				reportTime = time.Now().UnixMilli()
				AddNewMessageTotal()
			}
		}
	}
}

// StopReport when leader is lost, close update chan and stop cycle task
func StopReport() {
	close(updateChan)
	if cycleTicker != nil {
		cycleTicker.Stop()
	}
}

func updateAllCm(deviceArr, nodeArr, switchArr, dpuArr []string) {
	updateSwitchInfoCm(switchArr)
	updateNodeInfoCm(nodeArr)
	updateDeviceInfoCm(deviceArr)
	updateDpuInfoCm(dpuArr)
}

func updateSwitchInfoCm(switchArr []string) {
	if currentClusterSwitchCmNum < len(switchArr) {
		currentClusterSwitchCmNum = len(switchArr)
	}
	for i := 0; i < currentClusterSwitchCmNum; i++ {
		cmName := constant.ClusterSwitchInfo + strconv.Itoa(i)
		cmContent := ""
		if i < len(switchArr) {
			cmContent = switchArr[i]
		}
		updateConfig(cmName, cmContent)
	}
}

func updateNodeInfoCm(nodeArr []string) {
	switch len(nodeArr) {
	case 0:
		// no fault, update empty str to cm
		updateConfig(constant.ClusterNodeInfo, "")
	case 1:
		// node-info-cm is not divided, there is only one cm
		updateConfig(constant.ClusterNodeInfo, nodeArr[0])
	default:
		return
	}
}

func updateDeviceInfoCm(deviceArr []string) {
	if currentClusterDeviceCmNum < len(deviceArr) {
		currentClusterDeviceCmNum = len(deviceArr)
	}
	for i := 0; i < len(deviceArr) || i < currentClusterDeviceCmNum; i++ {
		cmName := constant.ClusterDeviceInfo + strconv.Itoa(i)
		cmContent := ""
		if i < len(deviceArr) {
			cmContent = deviceArr[i]
		}
		updateConfig(cmName, cmContent)
	}
}

func updateDpuInfoCm(dpuArr []string) {
	if currentClusterDpuCmNum < len(dpuArr) {
		currentClusterDpuCmNum = len(dpuArr)
	}
	for i := 0; i < len(dpuArr) || i < currentClusterDpuCmNum; i++ {
		cmName := constant.ClusterDpuInfo + strconv.Itoa(i)
		cmContent := ""
		if i < len(dpuArr) {
			cmContent = dpuArr[i]
		}
		updateConfig(cmName, cmContent)
	}
}

func updateConfig(cmName, data string) {
	newClusterCM := &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cmName,
			Namespace: api.DLNamespace,
			Labels:    map[string]string{constant.CmConsumer: constant.CmConsumerValue},
		},
		Data: map[string]string{cmName: data},
	}
	if _, err := kube.UpdateConfigMap(newClusterCM); err != nil {
		if !errors.IsNotFound(err) {
			hwlog.RunLog.Errorf("update cm failed, err is %v", err)
			return
		}
		if _, err = kube.CreateConfigMap(newClusterCM); err != nil {
			hwlog.RunLog.Errorf("cm is not fount, add cm failed, err is %v", err)
		}
	}
}
