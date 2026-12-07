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

// Package correlate manages derived NPU fault records.
package correlate

import (
	"context"
	"fmt"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/framework/flush"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
	"ascend-common/faultdetection/npu/flusher"
)

// UBCorrelator closes UB observation windows and updates their derived faults.
type UBCorrelator struct {
	// window tracks UB occurrences and recoveries across cycles.
	window *flusher.UBCycleWindow
	cfg    *config.Config
}

// Compile-time check: the plugin satisfies the Correlate-stage contract.
var _ framework.Correlator = (*UBCorrelator)(nil)

// NewUBCorrelator builds the UB correlator over the shared window machine
// and the domain config (the derived codes resolve their static level
// through it).
func NewUBCorrelator(window *flusher.UBCycleWindow, cfg *config.Config) *UBCorrelator {
	return &UBCorrelator{window: window, cfg: cfg}
}

const (
	ubCorrelatorName  = "npu/ub-correlator"
	ubCodeTableFormat = "%09x"
)

// Name identifies the correlator in logs and validation.
func (c *UBCorrelator) Name() string { return ubCorrelatorName }

// Order pins the correlator position among the stage's plugins.
func (c *UBCorrelator) Order() int { return 1 }

// Correlate checks the node-wide outcome before the timeout. When all devices
// carry the raw fault, it derives sub-health for the node. When none carry it,
// it revokes the derived codes. Timeout classifies the active UB faults.
func (c *UBCorrelator) Correlate(_ context.Context,
	devices map[string]*common.DeviceStatus, cycle *common.CycleData) error {
	if c.window == nil {
		return nil
	}
	switch c.window.State {
	case npu.UBWindowOccurring:
		if allCarry(devices) {
			c.window.Close()
			hwlog.RunLog.Infof("%s: the occur batch converged, "+
				"swapping in the whole-node sub-health", c.Name())
			c.swapSubHealth(devices, cycle.Config)
			return nil
		}
	case npu.UBWindowRecovering:
		if noneCarries(devices) {
			c.window.Close()
			hwlog.RunLog.Infof("%s: the recover batch converged, "+
				"revoking the derived hyper-plane codes", c.Name())
			c.revokeAll(devices)
			return nil
		}
	}
	if verdict, closed := c.window.Expired(time.Now().UnixMilli()); closed {
		if allCarry(devices) {
			hwlog.RunLog.Infof("%s: the %s window timed out with all devices still carrying UB faults", c.Name(), verdict)
			c.swapSubHealth(devices, cycle.Config)
			return nil
		}
		hwlog.RunLog.Infof("%s: the %s window timed out, "+
			"swapping in the per-device isolation", c.Name(), verdict)
		c.swapIsolation(devices, cycle.Config)
	}
	return nil
}

// swapSubHealth executes the whole-node verdict (the DP
// a950HyperPlaneNewOverallFaultModify switch-fault epoch): the separate
// code revokes and the sub-health code derives on every device, anchored
// at the epoch (now) — the DP derives it the same moment.
func (c *UBCorrelator) swapSubHealth(devices map[string]*common.DeviceStatus,
	cfg common.ConfigSnapshot) {
	now := time.Now().UnixMilli()
	for _, dev := range devices {
		flush.Revoke(dev, npu.FormatFaultCode(npu.UBSeparateFaultCode))
		derive(dev, npu.UBSubHealFaultCode, now, cfg)
	}
}

// swapIsolation applies the timeout verdict for a partial fault: a device still carrying the
// UB-port-down code swaps in the separate code — anchored at the raw
// record's first occurrence (the DP FaultTimeMap anchor) — replacing a
// stale sub-health; a recovered device revokes its derived codes. The
// outward verdict becomes the stable partial fault.
func (c *UBCorrelator) swapIsolation(devices map[string]*common.DeviceStatus,
	cfg common.ConfigSnapshot) {
	for _, dev := range devices {
		if !carries(dev) {
			flush.Revoke(dev, npu.FormatFaultCode(npu.UBSeparateFaultCode))
			flush.Revoke(dev, npu.FormatFaultCode(npu.UBSubHealFaultCode))
			continue
		}
		flush.Revoke(dev, npu.FormatFaultCode(npu.UBSubHealFaultCode))
		derive(dev, npu.UBSeparateFaultCode, firstOccurOf(dev), cfg)
	}
}

// revokeAll executes the whole-node recovery verdict: every derived
// hyper-plane code of every device revokes (the outward healthy).
func (c *UBCorrelator) revokeAll(devices map[string]*common.DeviceStatus) {
	for _, dev := range devices {
		flush.Revoke(dev, npu.FormatFaultCode(npu.UBSeparateFaultCode))
		flush.Revoke(dev, npu.FormatFaultCode(npu.UBSubHealFaultCode))
	}
}

// allCarry judges the cluster-wide occurrence: every device of the table
// carries the UB-port-down record (an empty table never converges).
func allCarry(devices map[string]*common.DeviceStatus) bool {
	if len(devices) == 0 {
		return false
	}
	for _, dev := range devices {
		if !carries(dev) {
			return false
		}
	}
	return true
}

// noneCarries judges the cluster-wide recovery: no device of the table
// carries the UB-port-down record any more.
func noneCarries(devices map[string]*common.DeviceStatus) bool {
	for _, dev := range devices {
		if carries(dev) {
			return false
		}
	}
	return true
}

// carries tells whether the device holds a UB-port-down record.
func carries(dev *common.DeviceStatus) bool {
	return len(dev.Faults[npu.FormatFaultCode(npu.UBPortDownCode)]) > 0
}

// firstOccurOf takes the first occurrence of the device's UB-port-down
// record (the DP FaultTimeMap[UBPortDownCode] anchor).
func firstOccurOf(dev *common.DeviceStatus) int64 {
	if records := dev.Faults[npu.FormatFaultCode(npu.UBPortDownCode)]; len(records) > 0 {
		return records[0].FirstOccurTime
	}
	return time.Now().UnixMilli()
}

// derive lands one derived record of the code; an already present record
// keeps its original FirstOccurTime — the swap discipline of the derived
// codes (repeated swaps never reset the occurrence).
func derive(dev *common.DeviceStatus, code int64, occur int64,
	cfg common.ConfigSnapshot) {
	if dev.Faults == nil {
		dev.Faults = map[string][]common.FaultRecord{}
	}
	key := npu.FormatFaultCode(code)
	if len(dev.Faults[key]) > 0 {
		return
	}
	// The UB derived codes are written with nine hex digits in the code table.
	level, _ := cfg.LevelOf(fmt.Sprintf(ubCodeTableFormat, code), "")
	dev.Faults[key] = append(dev.Faults[key], common.FaultRecord{
		Code:            key,
		FirstOccurTime:  occur,
		Origin:          common.OriginDerived,
		StaticLevel:     level,
		RescheduleLevel: level,
	})
	// the state-change result line: the derived record actually landed (the
	// already-present case returned above and stays silent)
	hwlog.RunLog.Infof("%s: device %s derives code %x", ubCorrelatorName, dev.ID, code)
}
