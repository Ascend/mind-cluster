/* Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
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

// Package adapter reads NPU device state and subscribes to DCMI fault events.
package adapter

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	devmgrCommon "ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
)

// The event-extension keys carrying the module coordinates the hardware
// reports with each fault (the chip fault's locating module type/ID and
// sub-module type/ID).
const (
	// extKeyModuleType is the module type extension key
	extKeyModuleType = "module_type"
	// extKeyModuleID is the module id extension key
	extKeyModuleID = "module_id"
	// extKeySubModuleType is the sub-module type extension key
	extKeySubModuleType = "sub_module_type"
	// extKeySubModuleID is the sub-module id extension key
	extKeySubModuleID = "sub_module_id"
)

const (
	logicIDBitSize   = 32
	currentCodesCall = "GetDeviceAllErrorCode"
	chipHealthCall   = "GetDeviceHealth"
	portSnapshotCall = "GetUBPortsDownSnapshot"
	severityMajor    = "Major"
	severityCritical = "Critical"
)

// DcmiReader wraps the device manager for fault detection.
type DcmiReader struct {
	dmgr devmanager.DeviceInterface
}

// NewDcmiReader creates the reader over the handed-over device manager.
func NewDcmiReader(dmgr devmanager.DeviceInterface) *DcmiReader {
	return &DcmiReader{dmgr: dmgr}
}

// SubscribeFaultEvents dispatches driver events through per-event goroutines.
// onEvent must be safe for concurrent use and must return without blocking.
func (r *DcmiReader) SubscribeFaultEvents(onEvent func(common.FaultEvent)) error {
	if err := r.dmgr.SetFaultEventCallFunc(func(info devmgrCommon.DevFaultInfo) {
		go r.deliver(info, onEvent)
	}); err != nil {
		return err
	}
	return r.dmgr.SubscribeDeviceFaultEvent(devmgrCommon.SubscribeAllDevice)
}

// CurrentCodes queries the full raw fault code list using the NPU logic ID.
func (r *DcmiReader) CurrentCodes(_ context.Context, deviceID string) ([]int64, error) {
	logicID, err := strconv.ParseInt(deviceID, common.DecimalRadix, logicIDBitSize)
	if err != nil {
		return nil, fmt.Errorf("fault detection: npu device id %q is not a logic id: %w",
			deviceID, err)
	}
	logDcmiQuery(currentCodesCall, logicID)
	_, codes, err := r.dmgr.GetDeviceAllErrorCode(int32(logicID))
	if err != nil {
		return nil, fmt.Errorf("fault detection: npu device %d all error codes: %w", logicID, err)
	}
	return codes, nil
}

// ChipReady queries liveness using the NPU logic ID. The device-not-ready
// response returns false without an error.
func (r *DcmiReader) ChipReady(ctx context.Context, deviceID string) (bool, error) {
	logicID, err := strconv.ParseInt(deviceID, common.DecimalRadix, logicIDBitSize)
	if err != nil {
		return false, fmt.Errorf("chip health of device %q: not a chip logic id: %w",
			deviceID, err)
	}
	logDcmiQuery(chipHealthCall, logicID)
	if _, err := r.dmgr.GetDeviceHealth(int32(logicID)); err != nil {
		if isDeviceNotReady(err) {
			return false, nil
		}
		return false, fmt.Errorf("chip health of device %s: %w", deviceID, err)
	}
	return true, nil
}

// isDeviceNotReady tells the "device not ready" hardware answer (-8012)
// from a real read failure: only the former means the card is dropped.
func isDeviceNotReady(err error) bool {
	return err != nil && strings.Contains(err.Error(), devmgrCommon.DeviceNotReadyErrCodeStr)
}

// PortDownCounts maps the logic ID to a physical ID and reads UB and UBoE
// counts in one HCCN port snapshot.
func (r *DcmiReader) PortDownCounts(_ context.Context, deviceID string) (PortDownCounts, error) {
	logicID, err := strconv.ParseInt(deviceID, common.DecimalRadix, logicIDBitSize)
	if err != nil {
		return PortDownCounts{}, fmt.Errorf("port down counts of device %q: not a chip logic id: %w",
			deviceID, err)
	}
	phyID, err := r.dmgr.GetPhysicIDFromLogicID(int32(logicID))
	if err != nil {
		return PortDownCounts{}, fmt.Errorf("port down counts of device %s: logic-to-physical mapping failed: %w",
			deviceID, err)
	}
	logDcmiQuery(portSnapshotCall, logicID)
	counts, err := hccn.GetUBPortsDownSnapshot(phyID)
	if err != nil {
		return PortDownCounts{}, fmt.Errorf("port down counts of device %s: %w", deviceID, err)
	}
	return counts, nil
}

func logDcmiQuery(query string, logicID int64) {
	hwlog.RunLog.Debugf("npu/dcmi-reader: querying %s for device %d", query, logicID)
}

// deliver maps and forwards supported driver events on the event goroutine.
func (r *DcmiReader) deliver(info devmgrCommon.DevFaultInfo, onEvent func(common.FaultEvent)) {
	ev, ok := mapEvent(info)
	if !ok {
		return
	}
	if ev.Assertion == common.AssertionRecover && info.EventID != npu.ResetFinishFaultCode {
		// Give DCMI time to refresh the current codes before delivering recovery.
		time.Sleep(time.Second)
	}
	onEvent(ev)
}

// severityNames maps driver severity values to event level names.
var severityNames = [...]string{npu.SeveritySuggestion, npu.SeverityMinor, severityMajor, severityCritical}

// mapEvent converts driver fault data and rejects zero codes and unknown assertions.
// An unknown driver severity leaves the event severity empty.
func mapEvent(info devmgrCommon.DevFaultInfo) (common.FaultEvent, bool) {
	if info.EventID == 0 {
		return common.FaultEvent{}, false
	}
	var assertion string
	switch info.Assertion {
	case devmgrCommon.FaultOccur:
		assertion = common.AssertionOccur
	case devmgrCommon.FaultRecover:
		assertion = common.AssertionRecover
	case devmgrCommon.FaultOnce:
		assertion = common.AssertionOnce
	default:
		hwlog.RunLog.Errorf("npu/dcmi-reader: fault event %x of device %d has unknown assertion %d, dropped",
			info.EventID, info.LogicID, info.Assertion)
		return common.FaultEvent{}, false
	}
	var severity string
	if info.Severity >= 0 && int(info.Severity) < len(severityNames) {
		severity = severityNames[info.Severity]
	}
	return common.FaultEvent{
		// the cgo boundary already records the receive moment as the
		// occurrence time (the driver carries no original time, the
		// recovery event cannot be traced back) — keep it verbatim
		Domain:      npu.DomainName,
		ID:          strconv.Itoa(int(info.LogicID)),
		Code:        npu.FormatFaultCode(info.EventID),
		OccurTime:   info.AlarmRaisedTime,
		ReceiveTime: time.Now().UnixMilli(),
		Assertion:   assertion,
		Source:      npu.DcmiSubscriptionSource,
		Severity:    severity,
		Extensions: map[string]any{
			extKeyModuleType:    info.ModuleType,
			extKeyModuleID:      info.ModuleID,
			extKeySubModuleType: info.SubModuleType,
			extKeySubModuleID:   info.SubModuleID,
		},
	}, true
}
