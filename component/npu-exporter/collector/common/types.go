/* Copyright 2021-2023 Huawei Technologies Co., Ltd.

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

// Package common for collector
package common

import (
	"time"

	"ascend-common/devmanager/common"
)

// HuaWeiAIChip chip info
type HuaWeiAIChip struct {

	// CardId npu card id
	CardId int32 `json:"card_id"`
	// PhyId npu chip phy id
	PhyId int32 `json:"phy_id"`
	// DeviceID the chip physic ID
	DeviceID int32 `json:"device_id"`
	// the chip logic ID
	LogicID int32 `json:"logic_id"`
	// VDieID the vdie id, deprecated on A5 (left empty), will be removed in a later version
	VDieID string `json:"vdie_id"`
	// UUID the unique identifier of the chip, can be used as the NPU UUID.
	// A2/A3 generations fill it with the VDie ID, A5 generation fills it with the DDie ID.
	UUID string `json:"uuid"`
	// MainBoardId main board id , used to distinguish between A900A3SuperPod and A9000A3SuperPod
	MainBoardId uint32
	// ChipInfo the chip info
	ChipInfo *common.ChipInfo `json:"chip_info"`
	// BoardInfo board info of device, but not display
	BoardInfo *common.BoardInfo
	// ProductType product type info
	ProductType string

	// VDevActivityInfo the activity virtual device info
	VDevActivityInfo *common.VDevActivityInfo `json:"v_dev_activity_info"`
	// VDevInfos the virtual device info
	VDevInfos *common.VirtualDevInfo `json:"v_dev_infos"`
	// PCIeBusInfo bus info
	PCIeBusInfo string
	// ElabelInfo elabel info including SN
	ElabelInfo *common.ElabelInfo `json:"elabel_info"`
}

// NoDeviceID is the sentinel value for node-level metric or non-vnpu metric
const NoDeviceID int32 = -1

// TelegrafMetric represents the data structure for metrics collection and export, compatible with Telegraf format.'
type TelegrafMetric struct {
	Measurement string
	Labels      map[string]string
	Fields      map[string]interface{}
	Timestamp   time.Time
	// DeviceID device logic id used to build the default device tag; less than 0 means a node-level metric
	DeviceID int32
	// VDevID virtual device id; less than 0 means not a virtual device
	VDevID int32
	// ExtraLabels are additional tags merged with the default device tags.
	ExtraLabels map[string]string
}

// NewDeviceMetric build a TelegrafMetric for a physical device metric
func NewDeviceMetric(logicID int32) TelegrafMetric {
	return TelegrafMetric{
		Fields:   make(map[string]interface{}),
		DeviceID: logicID,
		VDevID:   NoDeviceID,
	}
}

// NewVDevMetric build a TelegrafMetric for a virtual device metric
func NewVDevMetric(logicID, vDevID int32) TelegrafMetric {
	return TelegrafMetric{
		Fields:   make(map[string]interface{}),
		DeviceID: logicID,
		VDevID:   vDevID,
	}
}

// NewGeneralMetric build a TelegrafMetric for a node-level metric
func NewGeneralMetric() TelegrafMetric {
	return TelegrafMetric{
		Fields:   make(map[string]interface{}),
		DeviceID: NoDeviceID,
		VDevID:   NoDeviceID,
	}
}

// NpuDevPortsInfo npu ports info data structure
type NpuDevPortsInfo struct {
	devPortMap   map[int32]map[int][]common.NpuDevPortInfo // logicID -> dieID -> ports
	opticalPorts map[int32]map[int]map[int]bool            // logicID -> dieID -> portID -> is optical
	totalPort    int
}
