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

// Package constant a series of para
package constant

const (
	// DeviceInfoPrefix is prefix of device info name, which is reported by device-plugin
	DeviceInfoPrefix = "mindx-dl-deviceinfo-"
	// NodeInfoPrefix is prefix of node info name, which is reported by nodeD
	NodeInfoPrefix = "mindx-dl-nodeinfo-"
	// SwitchInfoPrefix is prefix of switch info name, which is reported by device-plugin
	SwitchInfoPrefix = "mindx-dl-switchinfo-"
	// MindIeRanktablePrefix is prefix of mindie ranktable cm name
	MindIeRanktablePrefix = "rings-config-"
	// StatisticFaultCMName statistic fault configmap name
	StatisticFaultCMName = "statistic-fault-info"
	// StatisticPubFaultKey configmap statistic-fault-info key Fault
	StatisticPubFaultKey = "PublicFaults"
	// StatisticFaultNumKey configmap statistic-fault-info key FaultNum
	StatisticFaultNumKey = "FaultNum"
	// StatisticFaultDescKey configmap statistic-fault-info key Description
	StatisticFaultDescKey = "Description"
	// ClusterDeviceInfo the name of cluster device info config map
	ClusterDeviceInfo = "cluster-info-device-"
	// ClusterNodeInfo the name of cluster node info config map
	ClusterNodeInfo = "cluster-info-node-cm"
	// ClusterSwitchInfo the name of cluster switchinfo 1520 info config map
	ClusterSwitchInfo = "cluster-info-switch-"
	// DpuInfoPrefix is prefix of dpu info name, which is reported by dpu-dp
	DpuInfoPrefix = "dpuinfo-"
	// ClusterDpuInfo the name of cluster dpu info config map
	ClusterDpuInfo = "cluster-info-dpu-"
	// DpuResourceNameKey node annotation key for DPU resource name, written by dpu-dp.
	DpuResourceNameKey = "huawei.com/dpu.resource.name"
	// DpuFullCardNum indicates the number of DPU cards on a full-card node.
	DpuFullCardNum = 8
)

const (
	// CmStatisticFault cm label for fault statistic
	CmStatisticFault = "mc-statistic-fault"
	// CmConsumer who uses these configmap
	CmConsumer = "mx-consumer-volcano"
	// CmConsumerValue the value only for true
	CmConsumerValue = "true"
)
