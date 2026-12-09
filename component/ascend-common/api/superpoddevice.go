// Copyright 2025 Huawei Technologies Co., Ltd.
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

// Package api structs for SuperPodDevice
package api

import "k8s.io/apimachinery/pkg/util/sets"

// NpuBaseInfo is the base info of npu
type NpuBaseInfo struct {
	IP            string
	SuperDeviceID uint32
	// LevelList info for A5
	LevelList []RankLevel `json:"levelList,omitempty"`
}

// NodeDevice node device info
type NodeDevice struct {
	NodeName   string
	ServerID   string
	ServerType string            `json:"-"`
	DeviceMap  map[string]string // key: dev phyID, value: superPod device id
	// RackID for A5 ras netfault
	RackID string `json:"RackID,omitempty"`
	// NpuInfoMap for A5 ras netfault
	NpuInfoMap map[string]*NpuInfo `json:"NpuInfoMap,omitempty"`
	// AcceleratorType for A5 ras netfault
	AcceleratorType string `json:"AcceleratorType,omitempty"`
}

// SuperPodDevice super node device info, key is superPodID, value is NodeDevice
type SuperPodDevice struct {
	Version       string
	SuperPodID    string
	NodeDeviceMap map[string]*NodeDevice
	// RackMap  for A5 ras
	RackMap map[string]*RackInfo `json:"RackMap,omitempty"`
	// AcceleratorType for A5 ras
	AcceleratorType string `json:"AcceleratorType,omitempty"`
}

// SuperPodFaultInfos super pod fault info
type SuperPodFaultInfos struct {
	SdIds      []string
	FaultNodes sets.String
	NodeNames  []string
	FaultTimes int64
	JobId      string `json:"JobId,omitempty"`
}
