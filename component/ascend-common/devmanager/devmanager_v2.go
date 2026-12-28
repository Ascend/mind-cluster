/* Copyright 2026 Huawei Technologies Co., Ltd.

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

// Package devmanager for device info manager
package devmanager

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"ascend-common/devmanager/common"
	"ascend-common/devmanager/dcmi"
)

// check if the struct DeviceManagerV2 implements the DeviceInterface interface not not in build stage
var _ DeviceInterface = &DeviceManagerV2{}

const (
	// DcmiApiV1 for the dcmi_xxx api
	errNotSupportedInDcmiV2 = "is not supported in dcmiv2"
)

var (
	// isContainAtlas300IDuo for reset scene
	isContainAtlas300IDuo = false
	devManagerV2Once      sync.Once
)

// DeviceManagerV2 common device manager by dcmiv2 api
type DeviceManagerV2 struct {
	// DcMgr for common dev manager
	DcMgr dcmi.DcV2DriverInterface
	// DevType the value is the same as the device type corresponding to the DcMgr variable.
	DevType string
	// ProductTypes product type in server
	ProductTypes []string
	// isTrainingCard whether the device is used for training
	isTrainingCard bool
	// dcmiVersion for dcmi driver product version
	dcmiVersion string
	// driverVersion for dcmi driver version
	driverVersion string
	// dcmiApiVersion dcmi interface api version, v1 or empty for dcmi_xxx, v2 for dcmiv2_xxx api
	dcmiApiVersion string
	// mainBoardId used to distinguish different products
	mainBoardId uint32
	// boardId identifies the model for A2 (910B), where dcmi provides no usable mainBoardId
	boardId uint32
	// utilizationFuncCache manages utilization function cache
	utilizationFuncCache utilizationFuncCache
	// unsupportedDeviceTypeCache manages unsupported device types
	unsupportedDeviceTypeCache unsupportedDeviceTypeCache
}

type deviceCommonInitManagerV2 struct {
	DeviceManagerV2
}

// SetDcmiVersion set dcmi version
func (d *deviceCommonInitManagerV2) SetDcmiVersion() {
	dcmiVersion, err := d.DcMgr.DcGetDcmiVersion()
	if err != nil {
		hwlog.RunLog.Warnf("deviceManagerV2 get dcmi version failed, err: %v", err)
	}
	d.dcmiVersion = dcmiVersion
}

// SetDriverVersion set driver version
func (d *deviceCommonInitManagerV2) SetDriverVersion() {
	driverVersion, err := d.DcMgr.DcGetDriverVersion()
	if err != nil {
		hwlog.RunLog.Warnf("deviceManagerV2 get driver version failed, err: %v", err)
	}
	d.driverVersion = driverVersion
}

func (d *deviceCommonInitManagerV2) GetDcmiApiVersion() string {
	return d.dcmiApiVersion
}

// SetValidMainBoardInfo get valid main board info
func (d *deviceCommonInitManagerV2) SetValidMainBoardInfo() error {
	// get device list
	deviceNum, deviceList, err := d.DcMgr.DcGetDeviceList()
	if err != nil {
		hwlog.RunLog.Error(err)
		return fmt.Errorf(common.ErrMsgInitCardListFailed)
	}
	if deviceNum == 0 {
		return fmt.Errorf(common.ErrMsgGetBoardInfoFailed)
	}
	for _, deviceID := range deviceList {
		mainBoardId, err := d.DcMgr.DcGetDeviceMainBoardInfo(deviceID)
		if err != nil {
			hwlog.RunLog.Debug(err)
			continue
		}
		if !common.IsValidMainBoardInfo(mainBoardId) {
			hwlog.RunLog.Warnf("invalid mainBoardId info by deviceID(%d), error: %v", deviceID, err)
			continue
		}
		d.mainBoardId = mainBoardId
		return nil
	}
	return errors.New("cannot get main board id")
}

// SetValidBoardTopo records the boardId used for the A2 (910B) npu.topology lookup.
// A2 has no usable mainBoardId; boardId is obtained once via GetValidBoardInfo in
// AutoInit and passed in to avoid an extra dcmi call. A table miss leaves GetNodeTopo
// empty, and the annotation is skipped (best-effort, never blocks init).
func (d *deviceCommonInitManagerV2) SetValidBoardTopo(boardId uint32) {
	d.boardId = boardId
}

// SetDcManger set DcManager
func (d *deviceCommonInitManagerV2) SetDcManger(dcMgr interface{}) error {
	dcMgrV2, ok := dcMgr.(dcmi.DcV2DriverInterface)
	if !ok {
		return errors.New(fmt.Sprintf("DcManger type is %T, need dcmi.DcV2DriverInterface", dcMgr))
	}
	d.DcMgr = dcMgrV2
	return nil
}

// SetDevType set device type
func (d *deviceCommonInitManagerV2) SetDevType(devType string) {
	d.DevType = devType
}

// getDcManager get DcManager
func (d *deviceCommonInitManagerV2) GetDcManager() DeviceInterface {
	return &d.DeviceManagerV2
}

// SetAllProductType get all product type
func (d *deviceCommonInitManagerV2) SetAllProductType() error {
	hwlog.RunLog.Debugf("SetAllProductType %s", errNotSupportedInDcmiV2)
	d.ProductTypes = []string{}
	return nil
}

// Init load symbol and initialize dcmi
func (d *DeviceManagerV2) Init() error {
	return d.DcMgr.DcInit()
}

// ShutDown clean the dynamically loaded resource
func (d *DeviceManagerV2) ShutDown() error {
	return d.DcMgr.DcShutDown()
}

// GetDcmiVersion  get dcmi version
func (d *DeviceManagerV2) GetDcmiVersion() string {
	return d.dcmiVersion
}

// GetDriverVersion get driver version
func (d *DeviceManagerV2) GetDriverVersion() string {
	return d.driverVersion
}

// GetDeviceCount get npu device count
func (d *DeviceManagerV2) GetAllDeviceCount() (int32, error) {
	return d.DcMgr.DcGetAllDeviceCount()
}

// GetBrotherCardID get brother card id
func (d *DeviceManagerV2) GetBrotherCardID(logicID int32) (int32, error) {
	err := fmt.Errorf("get brother card id by logicID(%d) %s", logicID, errNotSupportedInDcmiV2)
	hwlog.RunLog.Error(err)
	return common.RetError, err
}

// WaitDeviceOnline wait device online until reset timeout, retry per defaultRetryDelay
func (d *DeviceManagerV2) WaitDeviceOnline(resetTimeout int) {
	if d == nil {
		hwlog.RunLog.Error("wait device online failed, mgrV2 is empty")
		return
	}
	devManagerV2Once.Do(func() {
		var retryDelay = defaultRetryDelay
		hwlog.RunLog.Infof("get device list from dcmiv2 reset timeout is %d", resetTimeout)
		for currentTime, retryCount := 0, 0; currentTime <= resetTimeout; currentTime += retryDelay {
			if err := d.Init(); err != nil {
				hwlog.RunLog.Errorf("DeviceManagerV2 init failed, prepare dcmi failed, err: %v", err)
				return
			}
			dNum, devList, err1 := d.GetDeviceList()
			devNum, err2 := d.GetAllDeviceCount()
			if err1 == nil && err2 == nil && int(devNum) == len(devList) {
				hwlog.RunLog.Infof("DeviceManagerV2 get devList is %v, dNum: %v, devList length equal to devNum: %v", devList, dNum, devNum)
				break
			}
			if diffTime := float64(resetTimeout - currentTime); diffTime > 0 {
				retryDelay = int(math.Min(float64(defaultRetryDelay), diffTime))
			}
			retryCount++
			hwlog.RunLog.Warnf("get devNum = %d, devList = %v at %d times, and wait to try again", devNum, devList, retryCount)
			if err1 != nil {
				hwlog.RunLog.Warnf("get device list failed at %d times, err: %v", retryCount, err1)
			}
			if err2 != nil {
				hwlog.RunLog.Warnf("get all device count failed at %d times, err: %v", retryCount, err2)
			}
			if currentTime+retryDelay <= resetTimeout {
				if err := d.ShutDown(); err != nil {
					hwlog.RunLog.Errorf("DeviceManagerV2 shut down failed, err: %v", err)
					return
				}
				time.Sleep(time.Second * time.Duration(retryDelay))
				continue
			}
			if int(devNum) != len(devList) {
				hwlog.RunLog.Warnf("DeviceManagerV2 get devList is %v, but devNum is %d, "+
					"please check whether the real number of npu matches the devList", devList, devNum)
			}
		}
	})
}

// PreResetSoc pre reset soc
func (d *DeviceManagerV2) PreResetSoc(logicID int32) error {
	return d.DcMgr.DcPreResetSoc(logicID)
}

// GetOutBandChannelState get out band channel state
func (d *DeviceManagerV2) GetOutBandChannelState(logicID int32) error {
	return d.DcMgr.DcGetOutBandChannelState(logicID)
}

// SetDeviceResetOutBand set device reset out band
func (d *DeviceManagerV2) SetDeviceResetOutBand(logicID int32) error {
	return d.DcMgr.DcSetDeviceResetOutBand(logicID)
}

// GetHccsStatisticInfoInU64 get hccs statistic info in u64
func (d *DeviceManagerV2) GetHccsStatisticInfoInU64(logicID int32) (*common.HccsStatisticInfo, error) {
	return nil, fmt.Errorf("getHccsStatisticInfoInU64 by logicID(%d) %s", logicID, errNotSupportedInDcmiV2)
}

// GetCardList get npu card list, is not supported in dcmiv2
func (d *DeviceManagerV2) GetCardList() (int32, []int32, error) {
	return common.RetError, nil, fmt.Errorf("getCardList %s", errNotSupportedInDcmiV2)
}

// GetDeviceNumInCard get npu device number by card, is not supported in dcmiv2
func (d *DeviceManagerV2) GetDeviceNumInCard(cardID int32) (int32, error) {
	return -1, fmt.Errorf("getDeviceNumInCard by cardID(%d) %s", cardID, errNotSupportedInDcmiV2)
}

// GetProductTypeArray get npu device product types array
func (d *DeviceManagerV2) GetProductTypeArray() []string {
	return d.ProductTypes
}

// GetDeviceBootStatus get device boot status
func (d *DeviceManagerV2) GetDeviceBootStatus(logicID int32) (int, error) {
	return d.DcMgr.DcGetDeviceBootStatus(logicID)
}

// SetFaultEventCallFunc set fault event callback function
func (d *DeviceManagerV2) SetFaultEventCallFunc(businessFunc func(common.DevFaultInfo)) error {
	if businessFunc == nil {
		return errors.New("business func can't be nil")
	}
	d.DcMgr.DcSetFaultEventCallFunc(businessFunc)
	return nil
}

// IsTrainingCard check the device is training card
func (d *DeviceManagerV2) IsTrainingCard() bool {
	return d.isTrainingCard
}

// GetMainBoardId get main board id
func (d *DeviceManagerV2) GetMainBoardId() uint32 {
	return d.mainBoardId
}

// GetNodeTopo returns the npu.topology for this device by device type: A2 (910B) reads the
// boardId table, all other models read the mainBoardId table; "" when not found.
func (d *DeviceManagerV2) GetNodeTopo() string {
	if d.DevType == api.Ascend910B {
		return common.GetBoardTopo(d.boardId)
	}
	return common.GetMainBoardTopo(d.mainBoardId)
}

// GetAffinityCpuInfo get affinity cpu info for npu by logicID
func (d *DeviceManagerV2) GetAffinityCpuInfo(logicID int32) (string, error) {
	return d.DcMgr.DcGetAffinityCpuInfo(logicID)
}

// GetValidChipInfo get valid chip info
func (d *DeviceManagerV2) GetValidChipInfo() (common.ChipInfo, error) {
	devNum, devList, err := d.DcMgr.DcGetDeviceList()
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.ChipInfo{}, fmt.Errorf(common.ErrMsgInitDeviceListFailed)
	}
	if devNum == 0 {
		return common.ChipInfo{}, fmt.Errorf("get chip info failed, no device found")
	}
	for _, devId := range devList {
		chipInfo, err := d.DcMgr.DcGetChipInfo(devId)
		if err != nil {
			hwlog.RunLog.Debugf("get chip info failed by deviceId(%d), error: %v", devId, err)
			continue
		}
		if !common.IsValidChipInfo(chipInfo) {
			hwlog.RunLog.Debugf("invalid chip info by deviceID(%d), error: %v", devId, err)
			continue
		}
		return *chipInfo, nil
	}

	return common.ChipInfo{}, errors.New("cannot get valid chip info")
}

// GetValidMainBoardInfo get valid main board info
func (d *DeviceManagerV2) GetValidMainBoardInfo() (uint32, error) {
	// get device list
	deviceNum, deviceList, err := d.DcMgr.DcGetDeviceList()
	if err != nil {
		hwlog.RunLog.Error(err)
		return 0, fmt.Errorf(common.ErrMsgInitCardListFailed)
	}
	if deviceNum == 0 {
		return 0, fmt.Errorf(common.ErrMsgGetBoardInfoFailed)
	}
	for _, deviceID := range deviceList {
		mainBoardId, err := d.DcMgr.DcGetDeviceMainBoardInfo(deviceID)
		if err != nil {
			hwlog.RunLog.Debug(err)
			continue
		}
		if !common.IsValidMainBoardInfo(mainBoardId) {
			hwlog.RunLog.Warnf("invalid mainBoardId info by deviceID(%d), error: %v", deviceID, err)
			continue
		}
		d.mainBoardId = mainBoardId
		return mainBoardId, nil
	}
	return 0, errors.New("cannot get main board id")
}

// GetValidBoardInfo get valid board info
func (d *DeviceManagerV2) GetValidBoardInfo() (common.BoardInfo, error) {
	// get device list
	devNum, devList, err := d.DcMgr.DcGetDeviceList()
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.BoardInfo{}, fmt.Errorf(common.ErrMsgInitCardListFailed)
	}
	if devNum == 0 {
		return common.BoardInfo{}, fmt.Errorf(common.ErrMsgGetBoardInfoFailed)
	}
	for _, devId := range devList {
		boardInfo, err := d.DcMgr.DcGetDeviceBoardInfo(devId)
		if err != nil {
			hwlog.RunLog.Debugf("get board info failed by deviceID(%d), error: %v", devId, err)
			continue
		}
		if !common.IsValidBoardInfo(&boardInfo) {
			hwlog.RunLog.Debugf("invalid board info by deviceID(%d), error: %v", devId, err)
			continue
		}
		return boardInfo, nil
	}
	return common.BoardInfo{}, errors.New("cannot get valid board info")
}

// GetDevType return dev type
func (d *DeviceManagerV2) GetDevType() string {
	return d.DevType
}

// GetDeviceHealth query npu device health status
func (d *DeviceManagerV2) GetDeviceHealth(logicID int32) (uint32, error) {
	healthCode, err := d.DcMgr.DcGetDeviceHealth(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.UnRetError, err
	}

	return uint32(healthCode), nil
}

// GetDeviceNetWorkHealth query npu device network health status
func (d *DeviceManagerV2) GetDeviceNetWorkHealth(logicID int32) (uint32, error) {
	healthCode, err := d.DcMgr.DcGetDeviceNetWorkHealth(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.UnRetError, err
	}

	return healthCode, nil
}

// GetDeviceUtilizationRate get npu device utilization
func (d *DeviceManagerV2) GetDeviceUtilizationRate(logicID int32, deviceType common.DeviceType) (uint32, error) {
	// Check if device type is already known to be unsupported
	if d.unsupportedDeviceTypeCache.isUnsupported(deviceType.Code) {
		return common.UnRetError, dcmi.Errorf(dcmi.NotSupportErrorCodeInt,
			"device type %s is not supported (cached)", deviceType.Name)
	}

	rate, err := d.DcMgr.DcGetDeviceUtilizationRate(logicID, deviceType)
	if err != nil {
		// Check if error indicates device type is unsupported (-8255)
		if IsNotSupported(err) {
			d.unsupportedDeviceTypeCache.markAsUnsupported(deviceType.Code)
		}
		return common.UnRetError, err
	}

	return uint32(rate), nil
}

// GetDeviceUtilizationRateV2 get npu device utilization v2
func (d *DeviceManagerV2) GetDeviceUtilizationRateV2(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	res, err := d.DcMgr.DcGetDeviceUtilizationRateV2(logicID)
	if err != nil {
		return dcmi.BuildErrNpuMultiUtilizationInfo(), err
	}

	return res, nil
}

// GetDeviceUtilizationRateV2Period get npu device utilization v2 period
func (d *DeviceManagerV2) GetDeviceUtilizationRateV2Period(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	res, err := d.DcMgr.DcGetDeviceUtilizationRateV2Period(logicID)
	if err != nil {
		return dcmi.BuildErrNpuMultiUtilizationInfo(), err
	}

	return res, nil
}

// GetDeviceUtilizationRateCommon get npu device utilization common
func (d *DeviceManagerV2) GetDeviceUtilizationRateCommon(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	if fn := d.utilizationFuncCache.get(); fn != nil {
		return fn(logicID)
	}
	return d.determineAndCacheUtilizationFunc(logicID)
}

// determineAndCacheUtilizationFunc determines the best utilization function and caches it
func (d *DeviceManagerV2) determineAndCacheUtilizationFunc(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	fn, res, err := determineUtilizationFunc(logicID, []utilizationCandidate{
		{fn: d.GetDeviceUtilizationRateV2Period, dcmiApiName: "dcmiv2_get_device_multi_utilization_rate_period"},
		{fn: d.GetDeviceUtilizationRateV2, dcmiApiName: "dcmiv2_get_device_multi_utilization_rate"},
		{fn: d.getDeviceUtilizationRateV1, dcmiApiName: "dcmiv2_get_device_utilization_rate"},
	})
	d.utilizationFuncCache.set(fn)
	return res, err
}

// getDeviceUtilizationRateV1 gets utilization by calling GetDeviceUtilizationRate 4 times
func (d *DeviceManagerV2) getDeviceUtilizationRateV1(logicID int32) (common.DcmiMultiUtilizationInfo, error) {
	return getDeviceUtilizationRateV1Common(logicID, d.GetDeviceUtilizationRate)
}

// GetDeviceTemperature get npu device temperature
func (d *DeviceManagerV2) GetDeviceTemperature(logicID int32) (int32, error) {
	temp, err := d.DcMgr.DcGetDeviceTemperature(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.RetError, fmt.Errorf("failed to get temperature by logicID(%d): %w", logicID, err)
	}

	return temp, nil
}

// GetDeviceVoltage get npu device voltage
func (d *DeviceManagerV2) GetDeviceVoltage(logicID int32) (float32, error) {
	voltage, err := d.DcMgr.DcGetDeviceVoltage(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.UnRetError, fmt.Errorf("failed to get voltage by logicID(%d): %w", logicID, err)
	}

	return voltage, nil
}

// GetDevicePowerInfo get npu device power info
func (d *DeviceManagerV2) GetDevicePowerInfo(logicID int32) (float32, error) {
	power, err := d.DcMgr.DcGetDevicePowerInfo(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.UnRetError, fmt.Errorf("failed to get power by logicID(%d): %w", logicID, err)
	}

	return power, nil
}

// GetDeviceFrequency get npu device work frequency
func (d *DeviceManagerV2) GetDeviceFrequency(logicID int32, deviceType common.DeviceType) (uint32, error) {
	frequency, err := d.DcMgr.DcGetDeviceFrequency(logicID, deviceType)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.UnRetError, fmt.Errorf("failed to get frequency by logicID(%d): %w", logicID, err)
	}

	return frequency, nil
}

// GetDeviceMemoryInfo get npu memory information
func (d *DeviceManagerV2) GetDeviceMemoryInfo(logicID int32) (*common.MemoryInfo, error) {
	hwlog.RunLog.Infof("getDeviceMemoryInfo by logicID %d not support in dcmiv2 api", logicID)
	return nil, fmt.Errorf("not support in dcmiv2 api")
}

// GetDeviceHbmInfo get npu HBM module memory and frequency information
func (d *DeviceManagerV2) GetDeviceHbmInfo(logicID int32) (*common.HbmInfo, error) {
	hbmInfo, err := d.DcMgr.DcGetHbmInfo(logicID)
	if err != nil {
		return nil, err
	}

	return hbmInfo, nil
}

// GetPortPktStatsInfo get UB port packet statistics
func (d *DeviceManagerV2) GetPortPktStatsInfo(logicID int32, udieID, portID int32) (*common.PortPktStatsInfo, error) {
	return d.DcMgr.DcGetPortPktStatsInfo(logicID, udieID, portID)
}

// GetTopoInfoByDeviceIDAndNicName get the topology type between the NPU and the NIC,
// only supported on the npu generation (Ascend950/960)
func (d *DeviceManagerV2) GetTopoInfoByDeviceIDAndNicName(logicID int32, nicName string) (common.TopoType,
	error) {
	return d.DcMgr.DcGetTopoInfoByDeviceIDAndNicName(logicID, nicName)
}

// GetDeviceErrorCode get npu device error code
func (d *DeviceManagerV2) GetDeviceErrorCode(logicID int32) (int32, int64, error) {
	errCount, errCode, err := d.DcMgr.DcGetDeviceErrorCode(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.RetError, common.RetError, fmt.Errorf("failed to get device error code by logicID(%d): %w",
			logicID, err)
	}

	return errCount, errCode, nil
}

// GetChipInfo get npu chip info
func (d *DeviceManagerV2) GetChipInfo(logicID int32) (*common.ChipInfo, error) {
	chipInfo, err := d.DcMgr.DcGetChipInfo(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return nil, fmt.Errorf("failed to get chip info code by logicID(%d): %w", logicID, err)
	}

	return chipInfo, nil
}

// GetPhysicIDFromLogicID get device physic id from logic id
func (d *DeviceManagerV2) GetPhysicIDFromLogicID(logicID int32) (int32, error) {
	physicID, err := d.DcMgr.DcGetPhysicIDFromLogicID(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.RetError, fmt.Errorf("failed to get physicID by logicID(%d): %w", logicID, err)
	}

	return physicID, nil
}

// GetLogicIDFromPhysicID get device logic id from physic id
func (d *DeviceManagerV2) GetLogicIDFromPhysicID(physicID int32) (int32, error) {
	logicID, err := d.DcMgr.DcGetLogicIDFromPhysicID(physicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.RetError, fmt.Errorf("failed to get logicID by physicID(%d): %w", physicID, err)
	}

	return logicID, nil
}

// GetDeviceLogicID get device logic id from card id and device id
func (d *DeviceManagerV2) GetDeviceLogicID(cardID, deviceID int32) (int32, error) {
	return common.RetError, fmt.Errorf("getDeviceLogicID by cardID(%d) deviceID(%d) %s",
		cardID, deviceID, errNotSupportedInDcmiV2)
}

// GetDeviceIPAddress get device ip address
func (d *DeviceManagerV2) GetDeviceIPAddress(logicID, ipType int32) (string, error) {
	return d.DcMgr.DcGetDeviceIPAddress(logicID, ipType)
}

// CreateVirtualDevice create virtual device
func (d *DeviceManagerV2) CreateVirtualDevice(
	logicID int32, vDevInfo common.CgoCreateVDevRes) (common.CgoCreateVDevOut, error) {
	return common.CgoCreateVDevOut{}, fmt.Errorf("createVirtualDevice by logicID(%d) %s",
		logicID, errNotSupportedInDcmiV2)
}

// GetVirtualDeviceInfo get virtual device info
func (d *DeviceManagerV2) GetVirtualDeviceInfo(logicID int32) (common.VirtualDevInfo, error) {
	cgoVDevInfo, err := d.DcMgr.DcGetVDeviceInfo(logicID)
	if err != nil {
		hwlog.RunLog.Debug(err)
		return common.VirtualDevInfo{}, fmt.Errorf("get virtual device info failed, error is: %w ", err)
	}
	for _, vDevInfo := range cgoVDevInfo.VDevInfo {
		if !common.IsValidTemplateName(d.DevType, vDevInfo.QueryInfo.Name) {
			return common.VirtualDevInfo{}, fmt.Errorf("vdevice id %d, it's template name is invalid: %s",
				vDevInfo.VDevID, vDevInfo.QueryInfo.Name)
		}
	}
	return cgoVDevInfo, nil
}

// DestroyVirtualDevice destroy virtual device
func (d *DeviceManagerV2) DestroyVirtualDevice(logicID int32, vDevID uint32) error {
	return fmt.Errorf("destroyVirtualDevice by logicID(%d) %s", logicID, errNotSupportedInDcmiV2)
}

// GetMcuPowerInfo get mcu power info for cardID
func (d *DeviceManagerV2) GetMcuPowerInfo(cardID int32) (float32, error) {
	return 0, fmt.Errorf("getMcuPowerInfo by cardID(%d) %s", cardID, errNotSupportedInDcmiV2)
}

// GetCardIDDeviceID get cardID and deviceID by logicID
func (d *DeviceManagerV2) GetCardIDDeviceID(logicID int32) (int32, int32, error) {
	return -1, -1, fmt.Errorf("getCardIDDeviceID by logicID(%d) %s", logicID, errNotSupportedInDcmiV2)
}

// GetProductType get product type by cardID and deviceID
func (d *DeviceManagerV2) GetProductType(logicID int32) (string, error) {
	return "", fmt.Errorf("getProductType by logicID(%d) %s", logicID, errNotSupportedInDcmiV2)
}

// GetDeviceList get all device logicID list
func (d *DeviceManagerV2) GetDeviceList() (int32, []int32, error) {
	return d.DcMgr.DcGetDeviceList()
}

// GetAllProductType get all product type
func (d *DeviceManagerV2) GetAllProductType() ([]string, error) {
	hwlog.RunLog.Debugf("getAllProductType %s", errNotSupportedInDcmiV2)
	return []string{}, nil
}

// GetNpuWorkMode get work mode of NPU
func (d *DeviceManagerV2) GetNpuWorkMode() string {
	hwlog.RunLog.Warnf("only AMP mode is available on %s", utils.MaskDevType(d.DevType))
	return common.AMPMode
}

// SetDeviceReset reset spec device
func (d *DeviceManagerV2) SetDeviceReset(logicID int32) error {
	return d.DcMgr.DcSetDeviceReset(logicID)
}

// GetOutBandChannelStateV2 get out band channel state
func (d *DeviceManagerV2) GetOutBandChannelStateV2(logicID int32) error {
	return d.DcMgr.DcGetOutBandChannelState(logicID)
}

// PreResetSocV2 pre reset soc, used before reset out band
func (d *DeviceManagerV2) PreResetSocV2(logicID int32) error {
	return d.DcMgr.DcPreResetSoc(logicID)
}

// SetDeviceResetOutBandV2 reset spec device out band
func (d *DeviceManagerV2) SetDeviceResetOutBandV2(logicID int32) error {
	return d.DcMgr.DcSetDeviceResetOutBand(logicID)
}

// RescanSoc trigger soc rescan, non-blocking
func (d *DeviceManagerV2) RescanSoc(logicID int32) error {
	return d.DcMgr.DcRescanSoc(logicID)
}

// GetDeviceAllErrorCode get npu device all error code
func (d *DeviceManagerV2) GetDeviceAllErrorCode(logicID int32) (int32, []int64, error) {
	errCount, errCodes, err := d.DcMgr.DcGetDeviceAllErrorCode(logicID)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.RetError, nil, fmt.Errorf("failed to get device error code by logicID(%d): %w", logicID, err)
	}
	return errCount, errCodes, nil
}

// GetDeviceAllErrorCodeWithTimeOut get npu device all error code with timeout
func (d *DeviceManagerV2) GetDeviceAllErrorCodeWithTimeOut(logicID int32, timeout time.Duration) (int32, []int64, error) {
	errCount, errCodes, err := d.DcMgr.DcGetDeviceAllErrorCodeWithTimeout(logicID, timeout)
	if err != nil {
		hwlog.RunLog.Error(err)
		return common.RetError, nil, fmt.Errorf("failed to get device all error code by logicID(%d): %w", logicID, err)
	}
	return errCount, errCodes, nil
}

// SubscribeDeviceFaultEvent get npu device error code by subscribe
func (d *DeviceManagerV2) SubscribeDeviceFaultEvent(logicID int32) error {
	if err := d.DcMgr.DcSubscribeDeviceFaultEvent(logicID); err != nil {
		hwlog.RunLog.Error(err)
		return fmt.Errorf("failed to subscribe device error code by logicID(%d): %w", logicID, err)
	}
	return nil
}

// GetDieID return die id by dcmi die type, vdie id or ndie id
func (d *DeviceManagerV2) GetDieID(logicID int32, dcmiDieType dcmi.DieType) (string, error) {
	return d.DcMgr.DcGetDieID(logicID, dcmiDieType)
}

// GetDevProcessInfo get process and process memory in device side
func (d *DeviceManagerV2) GetDevProcessInfo(logicID int32) (*common.DevProcessInfo, error) {
	return d.DcMgr.DcGetDevProcessInfo(logicID)
}

// GetPCIeBusInfo pcie bus info
func (d *DeviceManagerV2) GetPCIeBusInfo(logicID int32) (string, error) {
	return d.DcMgr.DcGetPCIeBusInfo(logicID)
}

// GetBoardInfo return board info of device
func (d *DeviceManagerV2) GetBoardInfo(logicID int32) (common.BoardInfo, error) {
	return d.DcMgr.DcGetDeviceBoardInfo(logicID)
}

// GetCardElabelV2 get card elabel information
func (d *DeviceManagerV2) GetCardElabelV2(logicID int32) (common.ElabelInfo, error) {
	return d.DcMgr.DcGetCardElabel(logicID)
}

// GetPCIEBandwidth get pcie bandwidth
func (d *DeviceManagerV2) GetPCIEBandwidth(logicID int32, profilingTime int) (common.PCIEBwStat, error) {
	pciePCIEBw, err := d.DcMgr.DcGetPCIEBandwidth(logicID, profilingTime)
	if err != nil {
		return common.PCIEBwStat{}, err
	}
	return pciePCIEBw, nil
}

// SetIsTrainingCard identifies whether it is a training card according to the usage of card
func (d *DeviceManagerV2) SetIsTrainingCard() error {
	devType := d.GetDevType()
	if strings.HasPrefix(devType, api.Ascend310) {
		d.isTrainingCard = false
		return nil
	}

	boardInfo := common.BoardInfo{}
	devNum, devList, err := d.GetDeviceList()
	if err != nil || devNum == 0 {
		hwlog.RunLog.Errorf("failed to get device list when set 'IsTrainingCard' err: %v", err)
		return err
	}
	for _, deviceID := range devList {
		boardInfo, err = d.DcMgr.DcGetDeviceBoardInfo(deviceID)
		if err != nil {
			hwlog.RunLog.Warnf("get board info by deviceID %d failed, err: %v", deviceID, err)
			continue
		}
		break
	}

	if devType == api.Ascend910B &&
		(boardInfo.BoardId == common.A300IA2BoardId || boardInfo.BoardId == common.A300IA2GB64BoardId) {
		d.isTrainingCard = false
		return nil
	}

	d.isTrainingCard = true
	return nil
}

// GetDeviceEccInfo query device ECC info
func (d *DeviceManagerV2) GetDeviceEccInfo(logicID int32, dcmiDeviceType common.DcmiDeviceType) (*common.ECCInfo, error) {
	return d.DcMgr.DcGetDeviceEccInfo(logicID, dcmiDeviceType)
}

// GetSuperPodInfo get super pod info
func (d *DeviceManagerV2) GetSuperPodInfo(logicID int32) (common.CgoSuperPodInfo, error) {
	if !common.IsValidLogicIDOrPhyID(logicID) {
		return common.CgoSuperPodInfo{}, fmt.Errorf("input invalid logicID: %d", logicID)
	}

	cgoSuperPodInfo, err := d.DcMgr.DcGetSuperPodInfo(logicID)
	if err != nil {
		return common.CgoSuperPodInfo{}, fmt.Errorf("failed to get super pod info by logicID(%d), error: %w",
			logicID, err)
	}

	return cgoSuperPodInfo, nil
}

// GetSioInfo get SIO info
func (d *DeviceManagerV2) GetSioInfo(logicID int32) (*common.SioCrcErrStatisticInfo, error) {
	if !common.IsValidLogicIDOrPhyID(logicID) {
		return nil, fmt.Errorf("input invalid logicID when get sio info: %d", logicID)
	}

	cgoSPodSioInfo, err := d.DcMgr.DcGetSioInfo(logicID)
	if err != nil {
		return nil, err
	}

	return &cgoSPodSioInfo, nil
}

// GetHccsStatisticInfo get HCCS statistic info
func (d *DeviceManagerV2) GetHccsStatisticInfo(logicID int32) (*common.HccsStatisticInfo, error) {
	if !common.IsValidLogicIDOrPhyID(logicID) {
		return buildFailedHccsInfo(), fmt.Errorf("input invalid logicID when get hccs statistic info: %d", logicID)
	}
	return buildFailedHccsInfo(), fmt.Errorf("getHccsStatisticInfo by deviceID(%d) %s",
		logicID, errNotSupportedInDcmiV2)
}

// GetHccsBandwidthInfo get hccs bandwidth info
func (d *DeviceManagerV2) GetHccsBandwidthInfo(logicID int32) (*common.HccsBandwidthInfo, error) {
	if !common.IsValidLogicIDOrPhyID(logicID) {
		return buildFailedHccsBWInfo(), fmt.Errorf("input invalid logicID when get hccs bandwidth info: %d", logicID)
	}
	return buildFailedHccsBWInfo(), fmt.Errorf("getHccsBandwidthInfo by logicID(%d) %s",
		logicID, errNotSupportedInDcmiV2)
}

// GetChipBaseInfos get chip base info
func (d *DeviceManagerV2) GetChipBaseInfos() ([]*common.ChipBaseInfo, error) {
	_, devList, err := d.DcMgr.DcGetDeviceList()
	if err != nil {
		return nil, fmt.Errorf("get device list failed, error: %w", err)
	}
	var chips []*common.ChipBaseInfo
	for _, logicID := range devList {
		physicID, err := d.DcMgr.DcGetPhysicIDFromLogicID(logicID)
		if err != nil {
			return nil, fmt.Errorf("get device (logicID: %d) physic id failed, error: %w", logicID, err)
		}
		hwlog.RunLog.Infof("get chip base info, logicID: %d, physicID: %d", logicID, physicID)
		chips = append(chips, &common.ChipBaseInfo{
			PhysicID: physicID,
			LogicID:  logicID,
			CardID:   -1,
			DeviceID: -1,
		})
	}
	return chips, nil
}

// StartHccsPingMesh or UB PingMesh depending on device type
func (d *DeviceManagerV2) StartHccsPingMesh(logicID int32, portID int, operate common.HccspingMeshOperate) error {
	devType := d.GetDevType()
	if api.IsNPUResourceDeviceType(devType) {
		return d.DcMgr.DcStartUbPingMesh(logicID, operate)
	}
	hwlog.RunLog.Errorf("devType: %v, StartHccsPingMesh is not support", devType)
	return fmt.Errorf("devType: %v, StartHccsPingMesh is not support", devType)
}

// DcStartHccsPingMesh or UB PingMesh depending on device type
func (d *DeviceManagerV2) DcStartHccsPingMesh(logicID int32, portID int,
	operate common.HccspingMeshOperate) error {
	devType := d.GetDevType()
	if api.IsNPUResourceDeviceType(devType) {
		return d.DcMgr.DcStartUbPingMesh(logicID, operate)
	}
	hwlog.RunLog.Errorf("devType: %v, DcStartHccsPingMesh is not support", devType)
	return fmt.Errorf("devType: %v, DcStartHccsPingMesh is not support", devType)
}

// StopHccsPingMesh or UB PingMesh depending on device type
func (d *DeviceManagerV2) StopHccsPingMesh(logicID int32, portID int, taskID uint) error {
	devType := d.GetDevType()
	if api.IsNPUResourceDeviceType(devType) {
		return d.DcMgr.DcStopUbPingMesh(logicID, taskID)
	}
	hwlog.RunLog.Errorf("devType: %v, StopHccsPingMesh is not support", devType)
	return fmt.Errorf("devType: %v, StopHccsPingMesh is not support", devType)
}

// GetHccsPingMeshInfo or UB PingMesh depending on device type
func (d *DeviceManagerV2) GetHccsPingMeshInfo(logicID int32, portID int, taskID uint) (*common.HccspingMeshInfo, error) {
	devType := d.GetDevType()
	if api.IsNPUResourceDeviceType(devType) {
		return d.DcMgr.DcGetUbPingMeshInfo(logicID, taskID, common.UbPingMeshMaxNum)
	}
	hwlog.RunLog.Errorf("devType: %v, GetHccsPingMeshInfo is not support", devType)
	return nil, fmt.Errorf("devType: %v, GetHccsPingMeshInfo is not support", devType)
}

// GetHccsPingMeshState or UB PingMesh depending on device type
func (d *DeviceManagerV2) GetHccsPingMeshState(logicID int32, portID int, taskID uint) (int, error) {
	devType := d.GetDevType()
	if api.IsNPUResourceDeviceType(devType) {
		return d.DcMgr.DcGetUbPingMeshState(logicID, taskID)
	}
	hwlog.RunLog.Errorf("devType: %v, GetHccsPingMeshState is not support", devType)
	return common.RetError, fmt.Errorf("devType: %v, GetHccsPingMeshState is not support", devType)
}

// GetSuperPodStatus get super pod status
func (d *DeviceManagerV2) GetSuperPodStatus(logicID int32, sdid uint32) (int, error) {
	hwlog.RunLog.Errorf("get super pod status failed, logicID: %d, sdid: %d, error: %v",
		logicID, sdid, errNotSupportedInDcmiV2)
	return -1, fmt.Errorf("set super pod status failed, logicID: %d, sdid: %d, error: %v",
		logicID, sdid, errNotSupportedInDcmiV2)
}

// SetSuperPodStatus set super pod status
func (d *DeviceManagerV2) SetSuperPodStatus(logicID int32, sdid, status uint32) error {
	hwlog.RunLog.Errorf("set super pod status failed, logicID: %d, sdid: %d, status: %d, error: %v",
		logicID, sdid, status, errNotSupportedInDcmiV2)
	return fmt.Errorf("set super pod status failed, logicID: %d, sdid: %d, status: %d, error: %v",
		logicID, sdid, status, errNotSupportedInDcmiV2)
}

// GetUrmaDeviceCount get urma device count by dcmiv2
func (d *DeviceManagerV2) GetUrmaDeviceCount(logicID int32) (int32, error) {
	return d.DcMgr.DcGetUrmaDeviceCount(logicID)
}

// GetUrmaDevEidList get urma device eid list with index by dcmiv2
func (d *DeviceManagerV2) GetUrmaDevEidList(logicID int32, index int32) (*common.UrmaDeviceInfo, error) {
	return d.DcMgr.DcGetUrmaDevEidList(logicID, index)
}

// GetUrmaDevEidListAll get urma device eid list all by dcmiv2
func (d *DeviceManagerV2) GetUrmaDevEidListAll(logicID int32) ([]common.UrmaDeviceInfo, error) {
	return d.DcMgr.DcGetUrmaDevEidListAll(logicID)
}

// GetMultiDiePolicy get multi die policy
func (d *DeviceManagerV2) GetMultiDiePolicy() (dcmi.DiePolicyType, error) {
	hwlog.RunLog.Errorf("get multi die policy failed, error: %v", errNotSupportedInDcmiV2)
	return 0, fmt.Errorf("get multi die policy failed, error: %v", errNotSupportedInDcmiV2)
}

// SetMultiDiePolicy set multi die policy
func (d *DeviceManagerV2) SetMultiDiePolicy(policy dcmi.DiePolicyType) error {
	hwlog.RunLog.Errorf("set multi die policy failed, error: %v", errNotSupportedInDcmiV2)
	return fmt.Errorf("set multi die policy failed, error: %v", errNotSupportedInDcmiV2)
}

// GetAICoreFreqReducCause gets the raw AI Core frequency reduction cause bitmask by DCMI v2.
func (d *DeviceManagerV2) GetAICoreFreqReducCause(logicID int32) (uint64, error) {
	return d.DcMgr.DcGetAICoreFreqReducCause(logicID)
}
