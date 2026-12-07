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

// Package config is the NPU-domain fault code configuration: it loads the
// faultCode.json file (the DP-mirror format) against the fault level
// vocabulary built in code, validates it as one whole (any invalid file
// degrades to the empty configuration) and exposes the immutable
// ConfigSnapshot view — the generic code->level routing plus the
// NPU-specific plane routing and the UBoE precise-code mapping. It imports
// the common package and the shared npu vocabulary only.
package config

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
)

// paramLinkDownCode is the parameter-plane link-down fault code of the
// device hardware vocabulary: a plain link down, distinct from the UBoE
// port-down code.
const paramLinkDownCode int64 = 0x81078603

// uboeSubHealFaultCode is the UBoE sub-health precise code (one down port).
const uboeSubHealFaultCode int64 = 0x110000002

// uboePreSeparateFaultCode is the UBoE pre-separate precise code (two down
// ports).
const uboePreSeparateFaultCode int64 = 0x110001024

// parameterPlaneCodes is the fixed parameter-plane (network) code set: the
// codes the device hardware vocabulary pins to the parameter plane
// regardless of the configured level group. Mirrors the device-plugin
// NetworkFaultCodes.
var parameterPlaneCodes = map[int64]struct{}{
	paramLinkDownCode:        {}, // link down
	npu.UboePortDownCode:     {}, // UBoE port down
	uboeSubHealFaultCode:     {}, // UBoE sub-health precise code (1 down port)
	uboePreSeparateFaultCode: {}, // UBoE pre-separate precise code (2 down ports)
}

// hyperPlaneCodes is the fixed hyper-plane code set. Mirrors the
// device-plugin HyperPlaneFaultCodes.
var hyperPlaneCodes = map[int64]struct{}{
	npu.UBPortDownCode:      {}, // UB port down
	npu.UBSeparateFaultCode: {}, // UB separate
	npu.UBSubHealFaultCode:  {}, // UB sub-health
}

// uboePreciseCodes maps the UBoE down-port count to the precise fault code
// the Correlator derives: 1 down port -> sub-health, 2 down ports ->
// pre-separate. A count outside the map (0 or >2 down ports) has no
// precise code — the mapping returns 0 and the Correlator keeps the raw
// code. Mirrors the device-plugin A5 parameter-plane precise-code table.
const uboePreSeparateDownPorts = 2

var uboePreciseCodes = map[int]int64{
	1:                        uboeSubHealFaultCode,
	uboePreSeparateDownPorts: uboePreSeparateFaultCode,
}

const (
	levelSubHealth        = "SubHealthFault"
	levelRestartRequest   = "RestartRequest"
	levelRestartBusiness  = "RestartBusiness"
	levelFreeRestartNPU   = "FreeRestartNPU"
	levelRestartNPU       = "RestartNPU"
	levelManuallySeparate = "ManuallySeparateNPU"
	faultCodeGroupSuffix  = "Codes"
)

const (
	severityNotHandle = iota + 1
	severitySubHealth
	severityRestartRequest
	severityRestartBusiness
	severityFreeRestartNPU
	severityRestartNPU
	severityPreSeparate
	severitySeparate
	severityManuallySeparate
)

// restartGroupLevels is the NPU network-code guard policy: the grouped
// levels whose handling means a restart action. A parameter-plane (network)
// code configured into one of these groups is not processable as a restart
// and downgrades to the least serious level when the code table is loaded.
var restartGroupLevels = map[string]struct{}{
	levelRestartRequest:  {},
	levelRestartBusiness: {},
	levelFreeRestartNPU:  {},
	levelRestartNPU:      {},
}

// staticLevelTable builds the fault level vocabulary: the level names,
// their severity order, their health judgement and their on-disk code
// group keys, built in code. Every configuration degrades over this
// vocabulary, so the ranking queries work in every degrade state.
func staticLevelTable() *common.FaultLevelTable {
	return &common.FaultLevelTable{Levels: []common.FaultLevel{
		{Name: npu.LevelNotHandleFault, Severity: severityNotHandle, Healthy: true, Group: npu.LevelNotHandleFault + faultCodeGroupSuffix},
		{Name: levelSubHealth, Severity: severitySubHealth, Healthy: true, Group: levelSubHealth + faultCodeGroupSuffix},
		{Name: levelRestartRequest, Severity: severityRestartRequest, Group: levelRestartRequest + faultCodeGroupSuffix},
		{Name: levelRestartBusiness, Severity: severityRestartBusiness, Group: levelRestartBusiness + faultCodeGroupSuffix},
		{Name: levelFreeRestartNPU, Severity: severityFreeRestartNPU, Group: levelFreeRestartNPU + faultCodeGroupSuffix},
		{Name: levelRestartNPU, Severity: severityRestartNPU, Group: levelRestartNPU + faultCodeGroupSuffix},
		{Name: npu.LevelPreSeparateNPU, Severity: severityPreSeparate, Group: npu.LevelPreSeparateNPU + faultCodeGroupSuffix},
		{Name: npu.LevelSeparateNPU, Severity: severitySeparate, Group: npu.LevelSeparateNPU + faultCodeGroupSuffix},
		// the escalation-target level: defined for ranking completeness, no
		// code group routes to it on disk (Group stays empty)
		{Name: levelManuallySeparate, Severity: severityManuallySeparate},
	}}
}

// Config holds the NPU code and level tables. Load replaces the source under
// the write lock and Current copies both tables under the read lock.
type Config struct {
	*common.StaticConfigSource

	rw sync.RWMutex
}

// newConfig builds the config over the two given table sections.
func newConfig(codes *common.FaultCodeTable,
	levels *common.FaultLevelTable) *Config {
	return &Config{StaticConfigSource: common.NewStaticConfigSource(codes, levels, npu.UnknownCodeLevel, postProcessFaultCodes)}
}

// NewConfig loads the NPU fault code file. Load failures keep the built-in level table.
func NewConfig(codePath string) *Config {
	cfg := &Config{}
	cfg.Load(codePath)
	return cfg
}

// Empty returns the built-in level table with no configured fault codes.
func Empty() *Config {
	return newConfig(nil, staticLevelTable())
}

// Load replaces the code and level tables together. Previously returned snapshots remain valid.
func (c *Config) Load(codePath string) {
	levels := staticLevelTable()
	source := common.NewStaticConfigSource(nil, levels, npu.UnknownCodeLevel, postProcessFaultCodes)
	err := source.LoadCodeTable(codePath, levels)
	if err == nil {
		err = source.PostProcessCodeTable(levels)
	}
	if err != nil {
		hwlog.RunLog.Errorf("npu/config: load fault code file failed, using an empty code table: %v", err)
	}
	c.rw.Lock()
	defer c.rw.Unlock()
	c.StaticConfigSource = source
}

// Current returns a detached config snapshot used for one detection cycle.
func (c *Config) Current() common.ConfigSnapshot {
	c.rw.RLock()
	defer c.rw.RUnlock()
	return &Config{StaticConfigSource: c.StaticConfigSource.Clone()}
}

// LevelOf resolves a code from the table or applies the NPU severity fallback.
// The boolean reports whether the code matched the table.
func (c *Config) LevelOf(code string, severity string) (string, bool) {
	c.rw.RLock()
	defer c.rw.RUnlock()
	if level, configured := c.StaticConfigSource.LevelOf(strings.ToLower(code), severity); configured {
		return level, true
	}
	if severity == npu.SeveritySuggestion || severity == npu.SeverityMinor {
		return npu.LevelNotHandleFault, false
	}
	return npu.UnknownCodeLevel, false
}

// PlaneOfCode returns the plane a fault code belongs to: the
// parameter-plane and hyper-plane fixed code sets take precedence, every
// other code — known or not — falls back to the chip plane. The plane
// routing is static (the code sets are built in), so callers that only
// need the routing — e.g. the health rule — take this function directly
// instead of holding a config instance.
func PlaneOfCode(code int64) string {
	if _, ok := parameterPlaneCodes[code]; ok {
		return npu.PlaneParameter
	}
	if _, ok := hyperPlaneCodes[code]; ok {
		return npu.PlaneHyperPlane
	}
	return npu.PlaneChip
}

// PlaneOf returns the plane a fault code belongs to; same static routing
// as PlaneOfCode.
func (c *Config) PlaneOf(code int64) string {
	return PlaneOfCode(code)
}

// UBoEPreciseCode maps a UBoE down-port count to the precise fault code;
// 0 when the count has no precise code (the caller keeps the raw code).
func (c *Config) UBoEPreciseCode(downCnt int) int64 {
	return uboePreciseCodes[downCnt]
}

// UBoEPreciseCodes returns the whole UBoE precise-code family — the raw
// code's derived targets — in ascending order: the Correlator's
// revoke-others vocabulary (each cycle every family code but the expected
// one is revoked, so a count change converges to the new precise code).
func (c *Config) UBoEPreciseCodes() []int64 {
	codes := make([]int64, 0, len(uboePreciseCodes))
	for _, code := range uboePreciseCodes {
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool { return codes[i] < codes[j] })
	return codes
}

// postProcessFaultCodes normalizes code casing and applies parameter-plane level restrictions.
func postProcessFaultCodes(table *common.FaultCodeTable, levels *common.FaultLevelTable) error {
	codes := make(map[string]string, len(table.Codes))
	for code, level := range table.Codes {
		key := strings.ToLower(code)
		if previous, ok := codes[key]; ok {
			return fmt.Errorf("fault code %q resolves to duplicate NPU code %q at levels %q and %q",
				code, key, previous, level)
		}
		codes[key] = level
	}

	// Parameter-plane faults mapped to restart levels use the lowest level.
	lowest := levels.LeastSerious().Name
	for code := range parameterPlaneCodes {
		key := npu.FormatFaultCode(code)
		level := codes[key]
		if _, isRestart := restartGroupLevels[level]; !isRestart {
			continue
		}
		hwlog.RunLog.Warnf("npu/config: fault code %08x is a network fault and cannot be configured "+
			"to a restart group, downgraded to %s", code, lowest)
		codes[key] = lowest
	}

	table.Codes = codes
	return nil
}
