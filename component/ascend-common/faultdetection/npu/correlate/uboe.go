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

package correlate

import (
	"context"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/framework/flush"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/config"
)

// originCodeKey is the extension key marking the raw code a derived record
// was produced from.
const originCodeKey = "origin_code"

// UboeCorrelator derives precise UBoE faults for active port-down records using the cycle's port snapshot.
type UboeCorrelator struct {
	cfg   *config.Config
	ports adapter.PortDownReader
}

// Compile-time check: the plugin satisfies the Correlate-stage contract.
var _ framework.Correlator = (*UboeCorrelator)(nil)

// NewUboeCorrelator binds the precise-code configuration and port reader.
func NewUboeCorrelator(cfg *config.Config, ports adapter.PortDownReader) *UboeCorrelator {
	return &UboeCorrelator{cfg: cfg, ports: ports}
}

const (
	uboeCorrelatorName  = "npu/uboe-correlator"
	uboeCorrelatorOrder = 100
)

// Name identifies the correlator in logs and validation.
func (c *UboeCorrelator) Name() string { return uboeCorrelatorName }

// Order places this correlator after the UB correlator.
func (c *UboeCorrelator) Order() int { return uboeCorrelatorOrder }

// Correlate runs the family convergence over every device of the table.
func (c *UboeCorrelator) Correlate(ctx context.Context,
	devs map[string]*common.DeviceStatus, cycle *common.CycleData) error {
	for _, dev := range devs {
		c.converge(ctx, dev, cycle)
	}
	return nil
}

// converge updates the precise code after a successful query. A failed query
// preserves existing derived faults. A missing raw record clears them.
func (c *UboeCorrelator) converge(ctx context.Context, dev *common.DeviceStatus, cycle *common.CycleData) {
	raw := rawUboeRecord(dev)
	if raw == nil {
		for _, code := range c.cfg.UBoEPreciseCodes() {
			flush.Revoke(dev, npu.FormatFaultCode(code))
		}
		return
	}

	ports, err := adapter.QueryPortDownCounts(ctx, cycle, c.ports, dev.ID)
	if err != nil {
		return
	}
	preciseCode := c.cfg.UBoEPreciseCode(ports.BondingDownCnt)
	for _, code := range c.cfg.UBoEPreciseCodes() {
		if code != preciseCode {
			flush.Revoke(dev, npu.FormatFaultCode(code))
		}
	}
	if preciseCode != 0 && len(dev.Faults[npu.FormatFaultCode(preciseCode)]) == 0 {
		produceUboe(dev, preciseCode, raw.FirstOccurTime, cycle.Config)
	}
}

// rawUboeRecord returns the device's raw UBoE port-down record — the
// correlation input; a derived record never satisfies it.
func rawUboeRecord(dev *common.DeviceStatus) *common.FaultRecord {
	records := dev.Faults[npu.FormatFaultCode(npu.UboePortDownCode)]
	for i := range records {
		if records[i].Origin == common.OriginRaw {
			return &records[i]
		}
	}
	return nil
}

// produceUboe lands a precise code with the raw fault's occurrence time.
func produceUboe(dev *common.DeviceStatus, code, firstOccur int64, cfg common.ConfigSnapshot) {
	key := npu.FormatFaultCode(code)
	level, _ := cfg.LevelOf(key, "")
	dev.Faults[key] = append(dev.Faults[key],
		common.FaultRecord{
			Code:            key,
			FirstOccurTime:  firstOccur,
			Origin:          common.OriginDerived,
			StaticLevel:     level,
			RescheduleLevel: level,
			Extensions:      map[string]any{originCodeKey: npu.UboePortDownCode},
		})
	hwlog.RunLog.Infof("%s: device %s derives precise code %x "+
		"from the raw port-down record", uboeCorrelatorName, dev.ID, code)
}
