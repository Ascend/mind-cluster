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

// Package devmanager this for device driver manager error mock
package devmanager

import (
	"errors"
	"time"

	"ascend-common/devmanager/common"
	"ascend-common/devmanager/dcmi"
)

var errorMsg = "mock error"

var _ DeviceInterface = &DeviceManagerMockErr{}

// DeviceManagerMockErr common device manager mock error for Ascend910/310P/310
type DeviceManagerMockErr struct {
}

func (d *DeviceManagerMockErr) GetAffinityCpuInfo(logicID int32) (string, error) {
	return "", errors.New("get affinity cpu info failed")
}

// WaitDeviceOnline wait device online until reset timeout, retry per defaultRetryDelay
func (d *DeviceManagerMockErr) WaitDeviceOnline(resetTimeout int) {

}

// GetValidBoardInfo find a valid board info from all devices
func (d *DeviceManagerMockErr) GetValidBoardInfo() (common.BoardInfo, error) {
	return common.BoardInfo{}, errors.New("get valid board info failed")
}

// GetValidMainBoardInfo find a valid main board info from all devices
func (d *DeviceManagerMockErr) GetValidMainBoardInfo() (uint32, error) {
	return 0, errors.New("get valid main board info failed")
}

// StartHccsPingMesh start hccs ping mesh
func (d *DeviceManagerMockErr) StartHccsPingMesh(logicID int32, portID int, operate common.HccspingMeshOperate) error {
	return errors.New(errorMsg)
}

// StopHccsPingMesh stop hccs ping mesh
func (d *DeviceManagerMockErr) StopHccsPingMesh(logicID int32, portID int, taskID uint) error {
	return errors.New(errorMsg)
}

// GetHccsPingMeshInfo get hccs ping mesh info
func (d *DeviceManagerMockErr) GetHccsPingMeshInfo(logicID int32, portID int, taskID uint) (*common.HccspingMeshInfo,
	error) {
	return nil, errors.New(errorMsg)
}

// GetHccsPingMeshState get hccs ping mesh state
func (d *DeviceManagerMockErr) GetHccsPingMeshState(logicID int32, portID int, taskID uint) (int, error) {
	return 1, errors.New(errorMsg)
}

// Init load symbol and initialize dcmi
func (d *DeviceManagerMockErr) Init() error {
	return errors.New(errorMsg)
}

// ShutDown clean the dynamically loaded resource
func (d *DeviceManagerMockErr) ShutDown() error {
	return errors.New(errorMsg)
}

// GetDevType return mock type
func (d *DeviceManagerMockErr) GetDevType() string {
	return common.Ascend910
}

// GetDeviceCount get npu device count
func (d *DeviceManagerMockErr) GetAllDeviceCount() (int32, error) {
	return 1, errors.New(errorMsg)
}

// GetCardList  get all card list
func (d *DeviceManagerMockErr) GetCardList() (int32, []int32, error) {
	return 1, []int32{0}, errors.New(errorMsg)
}

// GetDeviceNumInCard  get all device list in one card
func (d *DeviceManagerMockErr) GetDeviceNumInCard(cardID int32) (int32, error) {
	return 1, errors.New(errorMsg)
}

// GetDeviceList get all device logicID list
func (d *DeviceManagerMockErr) GetDeviceList() (int32, []int32, error) {
	return 1, []int32{0}, errors.New(errorMsg)
}

// GetDeviceHealth query npu device health status
func (d *DeviceManagerMockErr) GetDeviceHealth(logicID int32) (uint32, error) {
	return 0, errors.New(errorMsg)
}

// GetDeviceNetWorkHealth query npu device network health status
func (d *DeviceManagerMockErr) GetDeviceNetWorkHealth(logicID int32) (uint32, error) {
	return 0, errors.New(errorMsg)
}

// GetDeviceUtilizationRate get npu device utilization
func (d *DeviceManagerMockErr) GetDeviceUtilizationRate(logicID int32, deviceType common.DeviceType) (uint32, error) {
	return 1, errors.New(errorMsg)
}

// GetDeviceUtilizationRateV2 get npu device utilization by v2 api
func (d *DeviceManagerMockErr) GetDeviceUtilizationRateV2(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	return dcmi.BuildErrNpuMultiUtilizationInfo(), errors.New(errorMsg)
}

// GetDeviceUtilizationRateV2Period get npu device utilization by v2 api
func (d *DeviceManagerMockErr) GetDeviceUtilizationRateV2Period(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	return dcmi.BuildErrNpuMultiUtilizationInfo(), errors.New(errorMsg)
}

// GetDeviceUtilizationRateCommon get npu device utilization by common api
func (d *DeviceManagerMockErr) GetDeviceUtilizationRateCommon(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	return dcmi.BuildErrNpuMultiUtilizationInfo(), errors.New(errorMsg)
}

// GetDeviceTemperature get npu device temperature
func (d *DeviceManagerMockErr) GetDeviceTemperature(logicID int32) (int32, error) {
	return 1, errors.New(errorMsg)
}

// GetDeviceVoltage get npu device voltage
func (d *DeviceManagerMockErr) GetDeviceVoltage(logicID int32) (float32, error) {
	return 1, errors.New(errorMsg)
}

// GetDevicePowerInfo get npu device power info
func (d *DeviceManagerMockErr) GetDevicePowerInfo(logicID int32) (float32, error) {
	return 1, errors.New(errorMsg)
}

// GetDeviceFrequency get npu device work frequency
func (d *DeviceManagerMockErr) GetDeviceFrequency(logicID int32, deviceType common.DeviceType) (uint32, error) {
	return 1, errors.New(errorMsg)
}

// GetDeviceMemoryInfo get npu memory information
func (d *DeviceManagerMockErr) GetDeviceMemoryInfo(logicID int32) (*common.MemoryInfo, error) {
	return &common.MemoryInfo{
		MemorySize:      1,
		MemoryAvailable: 1,
		Frequency:       1,
		Utilization:     1,
	}, errors.New(errorMsg)
}

// GetDeviceHbmInfo get npu HBM module memory and frequency information
func (d *DeviceManagerMockErr) GetDeviceHbmInfo(logicID int32) (*common.HbmInfo, error) {
	return &common.HbmInfo{
		MemorySize:        1,
		Frequency:         1,
		Usage:             1,
		Temp:              1,
		BandWidthUtilRate: 1,
	}, errors.New(errorMsg)
}

// GetDeviceErrorCode get npu device error code
func (d *DeviceManagerMockErr) GetDeviceErrorCode(logicID int32) (int32, int64, error) {
	return int32(0), int64(0), errors.New(errorMsg)
}

// GetChipInfo get npu device error code
func (d *DeviceManagerMockErr) GetChipInfo(logicID int32) (*common.ChipInfo, error) {
	chip := &common.ChipInfo{
		Type:    "ascend",
		Name:    common.Chip910,
		Version: "v1",
	}
	return chip, errors.New(errorMsg)
}

// GetPhysicIDFromLogicID get device physic id from logic id
func (d *DeviceManagerMockErr) GetPhysicIDFromLogicID(logicID int32) (int32, error) {
	return 1, errors.New(errorMsg)
}

// GetLogicIDFromPhysicID get device logic id from physic id
func (d *DeviceManagerMockErr) GetLogicIDFromPhysicID(physicID int32) (int32, error) {
	return 1, errors.New(errorMsg)
}

// GetDeviceLogicID get device logic id from card id and device id
func (d *DeviceManagerMockErr) GetDeviceLogicID(cardID, deviceID int32) (int32, error) {
	return 1, errors.New(errorMsg)
}

// GetDeviceIPAddress get device ip address
func (d *DeviceManagerMockErr) GetDeviceIPAddress(logicID, ipType int32) (string, error) {
	return "127.0.0.1", errors.New(errorMsg)
}

// CreateVirtualDevice create virtual device
func (d *DeviceManagerMockErr) CreateVirtualDevice(logicID int32,
	vDevInfo common.CgoCreateVDevRes) (common.CgoCreateVDevOut, error) {
	return common.CgoCreateVDevOut{}, errors.New(errorMsg)
}

// GetVirtualDeviceInfo get virtual device info
func (d *DeviceManagerMockErr) GetVirtualDeviceInfo(logicID int32) (common.VirtualDevInfo, error) {
	return common.VirtualDevInfo{}, errors.New(errorMsg)
}

// DestroyVirtualDevice destroy virtual device
func (d *DeviceManagerMockErr) DestroyVirtualDevice(logicID int32, vDevID uint32) error {
	return errors.New(errorMsg)
}

// GetMcuPowerInfo get mcu power info for cardID
func (d *DeviceManagerMockErr) GetMcuPowerInfo(cardID int32) (float32, error) {
	return 1, errors.New(errorMsg)
}

// GetCardIDDeviceID get cardID and deviceID by logicID
func (d *DeviceManagerMockErr) GetCardIDDeviceID(logicID int32) (int32, int32, error) {
	return 0, 0, errors.New(errorMsg)
}

// GetProductType get product type failed
func (d *DeviceManagerMockErr) GetProductType(logicID int32) (string, error) {
	return "", errors.New("not found product type name")
}

// GetAllProductType get all product type failed
func (d *DeviceManagerMockErr) GetAllProductType() ([]string, error) {
	return []string{}, errors.New("not found product type name")
}

// GetNpuWorkMode get npu work mode failed
func (d *DeviceManagerMockErr) GetNpuWorkMode() string {
	return ""
}

// SetDeviceReset set device reset failed
func (d *DeviceManagerMockErr) SetDeviceReset(logicID int32) error {
	return errors.New(errorMsg)
}

// GetDeviceBootStatus get device boot status failed
func (d *DeviceManagerMockErr) GetDeviceBootStatus(logicID int32) (int, error) {
	return common.RetError, errors.New(errorMsg)
}

// GetDeviceAllErrorCode get device all error code failed
func (d *DeviceManagerMockErr) GetDeviceAllErrorCode(logicID int32) (int32, []int64, error) {
	return common.RetError, nil, errors.New(errorMsg)
}

// GetDeviceAllErrorCodeWithTimeOut get device all error code with timeout success
func (d *DeviceManagerMockErr) GetDeviceAllErrorCodeWithTimeOut(
	logicID int32, timeout time.Duration) (int32, []int64, error) {
	return common.RetError, nil, errors.New(errorMsg)
}

// SubscribeDeviceFaultEvent subscribe device fault event failed
func (d *DeviceManagerMockErr) SubscribeDeviceFaultEvent(logicID int32) error {
	return errors.New(errorMsg)
}

// SetFaultEventCallFunc set fault event call func failed
func (d *DeviceManagerMockErr) SetFaultEventCallFunc(businessFunc func(common.DevFaultInfo)) error {
	return errors.New(errorMsg)
}

// GetDieID get die id failed
func (d *DeviceManagerMockErr) GetDieID(logicID int32, dcmiDieType dcmi.DieType) (string, error) {
	return "", errors.New(errorMsg)
}

// GetDevProcessInfo get process info
func (d *DeviceManagerMockErr) GetDevProcessInfo(logicID int32) (*common.DevProcessInfo, error) {
	return nil, errors.New(errorMsg)
}

// GetPCIeBusInfo get PCIe bus info
func (d *DeviceManagerMockErr) GetPCIeBusInfo(logicID int32) (string, error) {
	return "", errors.New(errorMsg)
}

// GetBoardInfo get board info
func (d *DeviceManagerMockErr) GetBoardInfo(logicID int32) (common.BoardInfo, error) {
	return common.BoardInfo{}, errors.New(errorMsg)
}

// GetProductTypeArray test for get empty product type array
func (d *DeviceManagerMockErr) GetProductTypeArray() []string {
	return nil
}

// GetPCIEBandwidth get pcie bandwidth
func (d *DeviceManagerMockErr) GetPCIEBandwidth(logicID int32, _ int) (common.PCIEBwStat, error) {
	return common.PCIEBwStat{}, errors.New(errorMsg)
}

// SetIsTrainingCard set IsTrainingCard
func (d *DeviceManagerMockErr) SetIsTrainingCard() error {
	return errors.New(errorMsg)
}

// IsTrainingCard get IsTrainingCard
func (d *DeviceManagerMockErr) IsTrainingCard() bool {
	return false
}

// GetDcmiVersion get dcmi version failed
func (d *DeviceManagerMockErr) GetDcmiVersion() string {
	return ""
}

// GetDriverVersion get driver version failed
func (d *DeviceManagerMockErr) GetDriverVersion() string {
	return ""
}

// GetValidChipInfo get valid chip info from all npu
func (d *DeviceManagerMockErr) GetValidChipInfo() (common.ChipInfo, error) {
	return common.ChipInfo{}, errors.New("failed to find chip info")
}

// GetDeviceEccInfo get device ECC info
func (d *DeviceManagerMockErr) GetDeviceEccInfo(logicID int32,
	dcmiDeviceType common.DcmiDeviceType) (*common.ECCInfo, error) {
	return nil, errors.New("failed to get device ECC info")
}

// GetSuperPodInfo get super pod info
func (d *DeviceManagerMockErr) GetSuperPodInfo(logicID int32) (common.CgoSuperPodInfo, error) {
	return common.CgoSuperPodInfo{}, nil
}

// GetSioInfo get sio info
func (d *DeviceManagerMockErr) GetSioInfo(logicID int32) (*common.SioCrcErrStatisticInfo, error) {
	return nil, errors.New(errorMsg)
}

// GetHccsStatisticInfo get hccs statistic info
func (d *DeviceManagerMockErr) GetHccsStatisticInfo(logicID int32) (*common.HccsStatisticInfo, error) {
	return nil, errors.New(errorMsg)
}

// GetHccsStatisticInfoInU64 get hccs statistic info in u64
func (d *DeviceManagerMockErr) GetHccsStatisticInfoInU64(logicID int32) (*common.HccsStatisticInfo, error) {
	return nil, errors.New(errorMsg)
}

// GetMainBoardId get main board id
func (d *DeviceManagerMockErr) GetMainBoardId() uint32 {
	return 0
}

// GetNodeTopo get node topo
func (d *DeviceManagerMockErr) GetNodeTopo() string {
	return ""
}

// GetHccsBandwidthInfo get hccs statistic info
func (d *DeviceManagerMockErr) GetHccsBandwidthInfo(logicID int32) (*common.HccsBandwidthInfo, error) {
	return nil, errors.New(errorMsg)
}

// GetBrotherCardID get brother card id
func (d *DeviceManagerMockErr) GetBrotherCardID(logicID int32) (int32, error) {
	return -1, nil
}

// GetOutBandChannelState get out band channel state
func (d *DeviceManagerMockErr) GetOutBandChannelState(logicID int32) error {
	return nil
}

// PreResetSoc pre reset soc, used before reset out band
func (d *DeviceManagerMockErr) PreResetSoc(logicID int32) error {
	return nil
}

// SetDeviceResetOutBand reset spec device out band
func (d *DeviceManagerMockErr) SetDeviceResetOutBand(logicID int32) error {
	return nil
}

// RescanSoc trigger soc rescan, non-blocking
func (d *DeviceManagerMockErr) RescanSoc(logicID int32) error {
	return nil
}

// GetChipBaseInfos get chip base info
func (d *DeviceManagerMockErr) GetChipBaseInfos() ([]*common.ChipBaseInfo, error) {
	return nil, errors.New(errorMsg)
}

// GetSuperPodStatus get super pod status
func (d *DeviceManagerMockErr) GetSuperPodStatus(int32, uint32) (int, error) { return 0, nil }

// SetSuperPodStatus set super pod status
func (d *DeviceManagerMockErr) SetSuperPodStatus(int32, uint32, uint32) error { return nil }

// GetCardElabelV2 get card elabel information
func (d *DeviceManagerMockErr) GetCardElabelV2(cardID int32) (common.ElabelInfo, error) {
	return common.ElabelInfo{}, nil
}

// GetMultiDiePolicy get multi die policy
func (d *DeviceManagerMockErr) GetMultiDiePolicy() (dcmi.DiePolicyType, error) {
	return 0, errors.New(errorMsg)
}

// SetMultiDiePolicy set multi die policy
func (d *DeviceManagerMockErr) SetMultiDiePolicy(policy dcmi.DiePolicyType) error {
	return errors.New(errorMsg)
}

// GetPortPktStatsInfo get UB port packet statistics
func (d *DeviceManagerMockErr) GetPortPktStatsInfo(logicID int32, udieID, portID int32) (*common.PortPktStatsInfo, error) {
	return nil, errors.New(errorMsg)
}

// GetAICoreFreqReducCause get AI Core frequency reduction cause bitmask
func (d *DeviceManagerMockErr) GetAICoreFreqReducCause(logicID int32) (uint64, error) {
	return 0, errors.New(errorMsg)
}

// GetTopoInfoByDeviceIDAndNicName get the topology type between the NPU and the NIC
func (d *DeviceManagerMockErr) GetTopoInfoByDeviceIDAndNicName(logicID int32, nicName string) (common.TopoType,
	error) {
	return common.TopoTypeMax, errors.New(errorMsg)
}
