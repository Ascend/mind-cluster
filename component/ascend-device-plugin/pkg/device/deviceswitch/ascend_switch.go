/* Copyright 2024 Huawei Technologies Co., Ltd.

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

// Package deviceswitch functions of getting switch faults code
package deviceswitch

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"time"
	"unsafe"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"

	"Ascend-device-plugin/pkg/common"
	devmanagercommon "ascend-common/devmanager/common"
)

/*
   #cgo LDFLAGS: -ldl
   #cgo CFLAGS: -I/usr/local/Ascend/driver

    #include <stddef.h>
    #include <dlfcn.h>
    #include <stdlib.h>
    #include <stdio.h>

    #include "library.h"

    static void *dcmiHandle;
    #define SO_NOT_FOUND  -99999
    #define FUNCTION_NOT_FOUND  -99998
    #define CALL_FUNC(name, ...) if (name##_func == NULL) { return FUNCTION_NOT_FOUND; } return name##_func(__VA_ARGS__);
    #define SUCCESS  0
    #define ERROR_UNKNOWN  -99997
    // dcmi
    static int (*lq_dcmi_init_func)();
    static int dcmi_init_lq(){
		CALL_FUNC(lq_dcmi_init)
	}

	static int (*lq_dcmi_get_fault_info_func)(unsigned int listLen, unsigned int *eventListLen, struct LqDcmiEvent *eventList);
	static int lq_dcmi_get_fault_info(unsigned int listLen, unsigned int *eventListLen, struct LqDcmiEvent *eventList){
		CALL_FUNC(lq_dcmi_get_fault_info, listLen, eventListLen, eventList)
	}

	void goFaultEventHandler(struct LqDcmiEvent *fault_event);
	static void event_handler(struct LqDcmiEvent *fault_event){
		goFaultEventHandler(fault_event);
	}

	static int (*lq_dcmi_subscribe_fault_event_func)(struct lq_dcmi_event_filter filter,LqDcmiFaultEventCallback handler);
	static int lq_dcmi_subscribe_fault_event(struct lq_dcmi_event_filter filter){
		CALL_FUNC(lq_dcmi_subscribe_fault_event, filter, event_handler)
	}

	 // load .so files and functions
	static int dcmiInit_lq(const char* dcmiLibPath){
		if (dcmiLibPath == NULL) {
			fprintf (stderr,"lib path is null\n");
			return SO_NOT_FOUND;
		}
		dcmiHandle = dlopen(dcmiLibPath,RTLD_LAZY | RTLD_GLOBAL);
		if (dcmiHandle == NULL){
			fprintf (stderr,"%s\n",dlerror());
			return SO_NOT_FOUND;
		}


		lq_dcmi_init_func = dlsym(dcmiHandle,"lq_dcmi_init");
		lq_dcmi_subscribe_fault_event_func = dlsym(dcmiHandle,"lq_dcmi_subscribe_fault_event");
		lq_dcmi_get_fault_info_func = dlsym(dcmiHandle,"lq_dcmi_get_fault_info");
		return SUCCESS;
	}

	static int lqDcmiShutDown(void){
		if (dcmiHandle == NULL) {
			return SUCCESS;
		}
		return (dlclose(dcmiHandle) ? ERROR_UNKNOWN : SUCCESS);
	}
*/
import "C"

const (
	maxFaultNum = 128
	invalidNum  = 0xFFFFFFFF
)

// SwitchLibName is the name of the switch library which provides fault interfaces
const SwitchLibName = "liblingqu-dcmi.so"

// Errors returned by InitSwitchDev, which allow callers to tell a missing library apart
// from a broken one
var (
	ErrSwitchLibNotFound   = errors.New("switch library not found")
	ErrSwitchLibLoadFailed = errors.New("switch library load failed")
	ErrSwitchLibInitFailed = errors.New("switch library init failed")
)

// SwitchDevManager is the manager for switch
type SwitchDevManager struct {
}

// UpdateSwitchFaultLevel update the map recording fault code and it's level, as long as deviceinfo changed
func UpdateSwitchFaultLevel() {
	// The data source define the mapping relationship between fault codes and levels (grouped by level)
	faultCodeGroups := []struct {
		codes []string
		level int
	}{
		{common.NotHandleFaultCodes, common.NotHandleFaultLevel},
		{common.SubHealthFaultCodes, common.SubHealthFaultLevel},
		{common.RestartRequestFaultCodes, common.RestartRequestFaultLevel},
		{common.PreSeparateFaultCodes, common.PreSeparateFaultLevel},
		{common.SeparateFaultCodes, common.SeparateFaultLevel},
	}

	common.SwitchFaultLevelMapLock.Lock()
	defer common.SwitchFaultLevelMapLock.Unlock()

	common.SwitchFaultLevelMap = make(map[string]int, common.GeneralMapSize)
	for _, group := range faultCodeGroups {
		for _, code := range group.codes {
			common.SwitchFaultLevelMap[code] = group.level
		}
	}
}

// NewSwitchDevManager create a new SwitchDevManager
func NewSwitchDevManager() *SwitchDevManager {
	return &SwitchDevManager{}
}

// InitSwitchDev try to call init func of driver, before call any other function
func (sdm *SwitchDevManager) InitSwitchDev() error {
	dcmiLibPath, err := utils.GetDriverLibPath(SwitchLibName)
	if err != nil {
		return fmt.Errorf("%w: %s: %w", ErrSwitchLibNotFound, SwitchLibName, err)
	}
	cDcmiTemplateName := C.CString(dcmiLibPath)
	defer C.free(unsafe.Pointer(cDcmiTemplateName))
	if retCode := C.dcmiInit_lq(cDcmiTemplateName); retCode != C.SUCCESS {
		return fmt.Errorf("%w: %s: return code %d", ErrSwitchLibLoadFailed, SwitchLibName, int32(retCode))
	}
	if retCode := C.dcmi_init_lq(); retCode != C.SUCCESS {
		return fmt.Errorf("%w: %s: return code %d", ErrSwitchLibInitFailed, SwitchLibName, int32(retCode))
	}
	return nil
}

// ShutDownSwitch need to be called before dp exit
func (sdm *SwitchDevManager) ShutDownSwitch() {
	if retCode := C.lqDcmiShutDown(); retCode != C.SUCCESS {
		hwlog.RunLog.Error("failed to shutdown switch library")
		return
	}
	hwlog.RunLog.Info("switch library has been shutdown")
}

//export goFaultEventHandler
func goFaultEventHandler(event *C.struct_LqDcmiEvent) {
	defer func() {
		common.TriggerUpdate("switch fault occur")
	}()
	// faultEventHandler callback function for subscribe mod, which will receive fault code when fault happens
	faultEvent := convertFaultEvent(event)
	hwlog.RunLog.Warnf("switch subscribe got fault:%s, faultCode:%v",
		fmt.Sprintf("AlarmId: 0x%08x, FaultID: %v, AssembledFaultCode: %v, PeerPortDevice: %v, PeerPortId: %v, "+
			"SwitchChipId: %v, SwitchPortId: %v, Assertion: %v, AlarmRaisedTime: %v",
			faultEvent.EventType, faultEvent.FaultID, faultEvent.AssembledFaultCode, faultEvent.PeerPortDevice,
			faultEvent.PeerPortId, faultEvent.SwitchChipId, faultEvent.SwitchPortId, faultEvent.Assertion,
			faultEvent.AlarmRaisedTime), faultEvent.AssembledFaultCode)
	// for recovered fault, delete them from current fault codes
	common.UpdateSwitchFaultCode(func(faults []common.SwitchFaultEvent) []common.SwitchFaultEvent {
		if int8(faultEvent.Assertion) == devmanagercommon.FaultRecover {
			newFaultCodes := make([]common.SwitchFaultEvent, 0)
			for _, errInfo := range faults {
				// only in faultEvent and recoverEvent major info is the same it will be thought as recover
				if !isFaultRecoveredEvent(errInfo, faultEvent) {
					newFaultCodes = append(newFaultCodes, errInfo)
				}
			}
			return newFaultCodes
		}
		return append(faults, faultEvent)
	})
}

func updateSwitchFaultCode(isInit bool) {
	if !isInit {
		switchFaultCodes := common.GetSwitchFaultCode()
		if len(switchFaultCodes) == 0 {
			hwlog.RunLog.Info("no switch fault codes to query, skip this cycle")
			return
		}
	}

	hwlog.RunLog.Info("start querying switch fault codes")
	errCodes, err := GetSwitchFaults()
	if err != nil {
		hwlog.RunLog.Errorf("failed to query switch fault codes: %v", err)
		return
	}

	common.SetSwitchFaultCode(errCodes)
	hwlog.RunLog.Infof("successfully updated switch fault codes (count: %d)", len(errCodes))
}

// GetSwitchFaultCodeByInterval start a none stop loop to query and update switch fault code
func (sdm *SwitchDevManager) GetSwitchFaultCodeByInterval(ctx context.Context, interval time.Duration) {
	hwlog.RunLog.Info("performing initial query of switch fault codes")
	runtime.LockOSThread()
	updateSwitchFaultCode(true)

	ticker := time.NewTicker(interval)
	defer func() {
		ticker.Stop()
		hwlog.RunLog.Info("query switch fault by interval stopped")
	}()

	hwlog.RunLog.Infof("started periodic query (interval: %v)", interval)
	for {
		select {
		case _, ok := <-ctx.Done():
			if !ok {
				hwlog.RunLog.Info("catch stop signal channel closed")
			}
			hwlog.RunLog.Infof("received stop signal: %v", ctx.Err())
			return
		case <-ticker.C:
			updateSwitchFaultCode(false)
		}
	}
}

// SubscribeSwitchFaults will start to subscribe fault from switch,
// and the callback function is faultEventHandler(event *C.struct_fault_event)
func (sdm *SwitchDevManager) SubscribeSwitchFaults() error {
	var filter C.struct_lq_dcmi_event_filter
	if retCode := C.lq_dcmi_subscribe_fault_event(filter); int32(retCode) != 0 {
		hwlog.RunLog.Errorf("failed to subscribe switch fault, errCode: %v", retCode)
		return fmt.Errorf("failed to subscribe switch fault, errCode: %v", retCode)
	}
	hwlog.RunLog.Info("succeed to subscribe switch fault")
	return nil
}

// GetSwitchFaults will try to get all fault
func GetSwitchFaults() ([]common.SwitchFaultEvent, error) {
	var errCount C.uint
	var errInfoArray [maxFaultNum]C.struct_LqDcmiEvent
	if retCode := C.lq_dcmi_get_fault_info(C.uint(maxFaultNum), &errCount,
		&errInfoArray[0]); int32(retCode) != devmanagercommon.Success {
		return []common.SwitchFaultEvent{}, fmt.Errorf("failed to get switch device errorcodes, "+
			"errCode:%v", retCode)
	}
	if int32(errCount) < 0 || int32(errCount) > maxFaultNum {
		return []common.SwitchFaultEvent{}, fmt.Errorf("failed to get switch device errcodes, "+
			"cause errcodes nums %v is illegal", errCount)
	}

	errorCodes := make([]string, 0)
	retErrorInfo := make([]common.SwitchFaultEvent, 0)
	for i := 0; i < int(errCount); i++ {
		faultEvent := convertFaultEvent(&errInfoArray[i])
		if int8(faultEvent.Assertion) == devmanagercommon.FaultRecover {
			continue
		}
		errorCodes = append(errorCodes, faultEvent.AssembledFaultCode)
		retErrorInfo = append(retErrorInfo, faultEvent)
	}
	if len(errorCodes) > 0 {
		// DO NOT edit this log, if necessary DO inform fault dialog
		hwlog.RunLog.Warnf("switch of 910A3 get fault codes: %#v", errorCodes)
	}
	return retErrorInfo, nil
}

// convertFaultEvent convert event getting from driver to go struct
func convertFaultEvent(event *C.struct_LqDcmiEvent) common.SwitchFaultEvent {
	fault := common.SwitchFaultEvent{
		EventType:       uint(event.eventType),
		SubType:         uint(event.subType),
		PeerPortDevice:  uint(event.peerportDevice),
		PeerPortId:      uint(event.peerportId),
		SwitchChipId:    uint(event.switchChipid),
		SwitchPortId:    uint(event.switchPortid),
		Severity:        uint(event.severity),
		Assertion:       uint(event.assertion),
		EventSerialNum:  int(event.eventSerialNum),
		NotifySerialNum: int(event.notifySerialNum),
		AlarmRaisedTime: int64(event.alarmRaisedTime),
	}
	setExtraFaultInfo(&fault)
	hwlog.RunLog.Debugf("convert switch fault finish, AlarmId:%v, FaultID:%v,"+
		"AssembledFaultCode:%v, PeerPortDevice:%v, AlarmRaisedTime:%v",
		fault.EventType, fault.FaultID, fault.AssembledFaultCode,
		fault.PeerPortDevice, fault.AlarmRaisedTime)
	return fault
}

// setExtraFaultInfo to convert fault event struct to a standard fault code as [0x00f1ff09,155912,cpu,na]
func setExtraFaultInfo(event *common.SwitchFaultEvent) {
	// to get peer device type, if switch port id is 0xFFFFFFFF, then it is not port level fault
	PeerDeviceType, PeerDeviceName := int(event.PeerPortDevice), ""
	if isPortLevelFault(int(event.SwitchPortId)) {
		PeerDeviceName = getPeerDeviceName(PeerDeviceType)
	} else {
		PeerDeviceName = common.PeerDeviceNAPortName
	}
	alarmID, faultID := event.EventType, event.SubType
	// for linkdown fault event, the faultID will be na, received 0xFFFFFFFF from driver
	if faultID == invalidNum {
		event.FaultID = common.PeerDeviceNAPortName
		event.AssembledFaultCode = fmt.Sprintf("[0x%08x,na,%s,na]", alarmID, PeerDeviceName)
	} else {
		event.FaultID = strconv.Itoa(int(faultID))
		event.AssembledFaultCode = fmt.Sprintf("[0x%08x,%d,%s,na]", alarmID, faultID, PeerDeviceName)
	}
	if event.AlarmRaisedTime == int64(0) {
		event.AlarmRaisedTime = time.Now().UnixMilli()
	}
}

func getPeerDeviceName(PeerDeviceType int) string {
	switch PeerDeviceType {
	case common.PeerDeviceChipOrCpuPort:
		return common.PeerDeviceChipOrCpuPortName
	case common.PeerDeviceNpuPort:
		return common.PeerDeviceNpuPortName
	case common.PeerDeviceL2Port:
		return common.PeerDeviceL2PortName
	default:
		return common.PeerDeviceNAPortName
	}
}

// isPortLevelFault to judge if a fault is related to whole chip or any of its ports
// if it is whole chip peer deviceType will be "na" while peerdeivce==0
// else it is for its chip, peer deviceType will be "cpu" while peerdeivce==0,
// only when the switchPortId value is not 0xFFFFFFFF, it is port level fault
func isPortLevelFault(switchPortId int) bool {
	return switchPortId != invalidNum
}

// isFaultRecoveredEvent to judge if recoverEvent is the recover event for faultEvent
func isFaultRecoveredEvent(faultEvent, recoverEvent common.SwitchFaultEvent) bool {
	if int8(recoverEvent.Assertion) != devmanagercommon.FaultRecover || recoverEvent.Assertion == faultEvent.Assertion {
		return false
	}
	faultEventInfo := fmt.Sprintf("EventType:%v,FaultID:%v,AssembledFaultCode:%v,"+
		"PeerPortDevice:%v,PeerPortId:%v,SwitchChipId:%v,SwitchPortId:%v", faultEvent.EventType, faultEvent.SubType,
		faultEvent.AssembledFaultCode, faultEvent.PeerPortDevice, faultEvent.PeerPortId,
		faultEvent.SwitchChipId, faultEvent.SwitchPortId)
	recoveredEventInfo := fmt.Sprintf("EventType:%v,FaultID:%v,AssembledFaultCode:%v,"+
		"PeerPortDevice:%v,PeerPortId:%v,SwitchChipId:%v,SwitchPortId:%v", recoverEvent.EventType, recoverEvent.SubType,
		recoverEvent.AssembledFaultCode, recoverEvent.PeerPortDevice, recoverEvent.PeerPortId,
		recoverEvent.SwitchChipId, recoverEvent.SwitchPortId)
	return faultEventInfo == recoveredEventInfo
}
