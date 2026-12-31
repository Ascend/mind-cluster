/* Copyright 2023-2024 Huawei Technologies Co., Ltd.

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

// Package common a series of common function
package common

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
	"k8s.io/apimachinery/pkg/util/sets"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
)

const (
	// NotHandleFault not handle fault
	NotHandleFault = "NotHandleFault"
	// RestartRequest restart request
	RestartRequest = "RestartRequest"
	// RestartBusiness restart business
	RestartBusiness = "RestartBusiness"
	// RestartNPU restart NPU
	RestartNPU = "RestartNPU"
	// FreeRestartNPU wait free and restart NPU
	FreeRestartNPU = "FreeRestartNPU"
	// SeparateNPU separate NPU
	SeparateNPU = "SeparateNPU"
	// NormalNPU normal NPU
	NormalNPU = "NormalNPU"
	// NormalNetwork normal network
	NormalNetwork = "NormalNetwork"
	// PreSeparateNPU pre separate NPU
	PreSeparateNPU = "PreSeparateNPU"
	// ManuallySeparateNPU Manually Separate NPU
	ManuallySeparateNPU = "ManuallySeparateNPU"
	// CardUnhealthy fault is caused by card unhealthy
	CardUnhealthy = "CardUnhealthy"
	// CardNetworkUnhealthy  fault is caused by card network unhealthy
	CardNetworkUnhealthy = "CardNetworkUnhealthy"
	// LinkDownFaultCode linkdown fault code
	LinkDownFaultCode int64 = 0x81078603
	// UBPortDownCode uboe port down fault code
	UBPortDownCode int64 = 0x81B18603
	// UBOEPortDownCode uboe port down fault code
	UBOEPortDownCode int64 = 0x81078607
	// UBSeparateFaultCode UBOE separate fault code
	UBSeparateFaultCode int64 = 0x020001002
	// UBSubHealFaultCode UB sub heal fault code
	UBSubHealFaultCode int64 = 0x020000002
	// UBOEPreSeparateFaultCode UBOE pre separate fault code
	UBOEPreSeparateFaultCode int64 = 0x110001024
	// UBOESubHealFaultCode UBOE sub heal fault code
	UBOESubHealFaultCode int64 = 0x110000002
	// UBGPreSeparateFaultCode is the precise fault code of the A960 series when every wired UBG port is
	// down. It has the same value as the UBOE code, and the value is also used by the fault code
	// configuration and the network fault code set, so it can only be changed together with them.
	UBGPreSeparateFaultCode int64 = 0x110001024
	// UBGSubHealFaultCode is the precise fault code of the A960 series when only some wired UBG ports
	// are down. It has the same value as the UBOE code, see UBGPreSeparateFaultCode.
	UBGSubHealFaultCode int64 = 0x110000002
	// ResetFinishFaultCode reset finish fault code
	ResetFinishFaultCode int64 = 0x8C2FA009
	// CardDropFaultCode card drop fault code
	CardDropFaultCode int64 = 0x40F84E00
	// faultCodeFilePath load the path for fault code
	faultCodeFilePath = "/usr/local/faultCode.json"
	// faultCustomizationFilePath load the path for fault customization
	faultCustomizationFilePath = "/usr/local/faultCustomization.json"
	// switchFaultCodeFilePath is the path for switch fault code file
	switchFaultCodeFilePath = "/usr/local/SwitchFaultCode.json"
	// halfDivisor is the number of 2
	halfDivisor = 2
	// WaitNpuReadyTime is the time used in waiting for npu ready
	WaitNpuReadyTime time.Duration = 30
	// WaitErrorCodeCleanTime is the time used in waiting for clean error code
	WaitErrorCodeCleanTime time.Duration = 30
	// WaitProcessesToZeroTime is the time used in waiting for process to zero
	WaitProcessesToZeroTime time.Duration = 60
	// ResetInterVal is the interval time used in waiting for reset
	ResetInterVal time.Duration = 5
	// PollingInterval is used to poll the dcmi interface interval time
	PollingInterval time.Duration = DefaultPollingInterval
	// SubHealthFault subHealth code
	SubHealthFault = "SubHealthFault"
	// NotHandleFaultCodesStr is the string for NotHandleFaultCodes
	NotHandleFaultCodesStr = "NotHandleFaultCodes"
	// SubHealthFaultCodesStr is the string for SubHealthFaultCodes
	SubHealthFaultCodesStr = "SubHealthFaultCodes"
	// RestartRequestFaultCodesStr is the string for RestartRequestCodes
	RestartRequestFaultCodesStr = "RestartRequestFaultCodes"
	// PreSeparateFaultCodesStr is the string for PreSeparateFaultCodes
	PreSeparateFaultCodesStr = "PreSeparateFaultCodes"
	// SeparateFaultCodesStr is the string for SeparateFaultCodes
	SeparateFaultCodesStr = "SeparateFaultCodes"
	// UBSeparateFaultReportWindow is the window (in seconds) during which the UB separate fault
	// is not reported after a hyper plane fault recovery. When the fault is recovering, the UB
	// ports may come up at different times, so the separate fault can only be reported after
	// this window expires
	UBSeparateFaultReportWindow int64 = 600
	// ModeCombined counts frequency only on duration timeout/recovery (legacy behavior).
	ModeCombined = "combined"
	// ModeIndependent counts frequency on every fault occur/recover; duration
	// timeout only triggers duration upgrade.
	ModeIndependent = "independent"
	// domainForEscalationModeCombinedFallback is the rate-limit domain of the warn
	// log for EscalationMode=combined without a duration config (fallback to independent).
	domainForEscalationModeCombinedFallback = "escalationModeCombinedFallback"
	// domainForEscalationModeInvalidFallback is the rate-limit domain of the warn
	// log for unrecognized EscalationMode values (fallback to default derivation).
	domainForEscalationModeInvalidFallback = "escalationModeInvalidFallback"
)

var (
	// faultTypeCode and its slices are immutable after publication.
	faultTypeCode     = FaultTypeCode{}
	faultTypeCodeLock sync.RWMutex
	// NotHandleFaultCodes contains all fault code that believed to be not handled
	NotHandleFaultCodes = make([]string, 0, GeneralMapSize)
	// SubHealthFaultCodes contains all fault code that believed to be SubHealth
	SubHealthFaultCodes = make([]string, 0, GeneralMapSize)
	// RestartRequestFaultCodes contains all fault code that believed to be RestartRequest
	RestartRequestFaultCodes = make([]string, 0, GeneralMapSize)
	// PreSeparateFaultCodes contains all fault code that believed to be PreSeparate
	PreSeparateFaultCodes = make([]string, 0, GeneralMapSize)
	// SeparateFaultCodes contains all fault code that believed to be Separate
	SeparateFaultCodes = make([]string, 0, GeneralMapSize)
	// initLogicIDs need init fault code device. add by train or inference
	initLogicIDs []int32
	// logicIDLock operate initLogicIDs lock
	logicIDLock sync.Mutex
	// recoverFaultMap recover fault event info cache
	recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
	// recoverNetworkFaultMap network recover fault event info cache
	recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
	// recoverFaultFrequencyMap frequency fault info cache
	recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
	// devFaultInfoMap save the subscribe interface return fault
	devFaultInfoMap = make(map[int32][]common.DevFaultInfo, GeneralMapSize)
	// devFaultInfoMapLock operate devFaultInfoMap lock
	devFaultInfoMapLock sync.Mutex
	// SubscribeFailed subscribe failed flag
	SubscribeFailed bool
	// SwitchSubscribeFailed indicate switch fault subscribe failed result, true is subscribe failed
	SwitchSubscribeFailed bool
	// Synchronize used for synchronizing the fault cache between the main process and the grace tolerance coroutines
	Synchronize bool
	// manuallySeparateNpuMapLock operate manuallySeparateNpuMap lock
	manuallySeparateNpuMapLock sync.Mutex
	// manuallySeparateNpuMap manually separate npu info cache
	manuallySeparateNpuMap = make(map[int32]ManuallyFaultInfo, GeneralMapSize)
	// FaultTypeSet is a set that contains all the fault level
	FaultTypeSet = sets.NewString(NotHandleFault, RestartRequest, RestartBusiness, FreeRestartNPU,
		RestartNPU, PreSeparateNPU, SeparateNPU, ManuallySeparateNPU, SubHealthFault)
	// FaultDurationTypeSet is a set that contains all the fault Duration level
	FaultDurationTypeSet = sets.NewString(NotHandleFault, RestartRequest, RestartBusiness, FreeRestartNPU,
		RestartNPU, PreSeparateNPU, SeparateNPU, SubHealthFault)
	// NetworkFaultCodes is a set that contains roce and uboe network fault codes
	NetworkFaultCodes = sets.NewInt64(LinkDownFaultCode, UBOEPortDownCode, UBOESubHealFaultCode, UBOEPreSeparateFaultCode)
	// HyperPlaneFaultCodes is a set that contains all the hyper plane fault codes
	HyperPlaneFaultCodes = sets.NewInt64(UBPortDownCode, UBSeparateFaultCode, UBSubHealFaultCode)
	limiter              = rate.NewLimiter(rate.Every(1*time.Minute/FaultCallBackRateLimit), FaultCallBackRateLimit)
)

// fault customization
var (
	// faultFrequencyMap is the cache saving to occur frequency of a fault, key is event id
	faultFrequencyMap = make(map[string]*FaultFrequencyCache, common.MaxErrorCodeCount)
	// faultFrequencyMapLock is the lock of faultFrequencyMap
	faultFrequencyMapLock sync.RWMutex
	// faultDurationMap is the cache saving to occur duration of a fault, key is event id
	faultDurationMap = make(map[string]*FaultDurationCache, common.MaxErrorCodeCount)
	// faultDurationMapLock is the lock of faultDurationMap
	faultDurationMapLock sync.RWMutex
	faultSeverityMap     = make(map[int64]int8, common.MaxErrorCodeCount)
	faultSeverityMapLock sync.RWMutex
	// faultCodeFormatMap caches the correct hex string format for each fault code, loaded from config
	faultCodeFormatMap             = make(map[int64]string, common.MaxErrorCodeCount)
	faultCodeFormatMapLock         sync.RWMutex
	parseHexFailedMsg              = "parse hex int failed and skip it, string: %s"
	networkFaultConfigureFailedMsg = "%x is a network fault and cannot be configured to %s now, " +
		"fault handling policy is set to NotHandleFault"
	hbmTool = NewHbmFaultManager()
	// autoFillReasonReleaseTimeWindow indicate that some reason is automatic fill should release in future
	autoFillReasonReleaseTimeWindow int64 = 0
	// UBOEPreciseFaultCodesMap record UBOE fault codes and its precise sub fault codes
	UBOEPreciseFaultCodesMap = map[int64]sets.Int64{
		UBOEPortDownCode: sets.NewInt64(UBOEPortDownCode, UBOEPreSeparateFaultCode, UBOESubHealFaultCode),
	}
	// UBPreciseFaultCodesMap record UB fault codes and its precise sub fault codes
	UBPreciseFaultCodesMap = map[int64]sets.Int64{
		UBPortDownCode: sets.NewInt64(UBPortDownCode, UBSeparateFaultCode, UBSubHealFaultCode),
	}
	// ubPortDownConfirmedMap records the devices whose UB port down fault was already seen
	// in a previous processing cycle
	ubPortDownConfirmedMap = make(map[int32]bool, GeneralMapSize)
	// ubFaultRecoverTime records the time when a hyper plane fault recovery was first observed
	// while some UB ports were still down. The UB separate fault is reported only
	// after UBSeparateFaultReportWindow counted from this time. The window covers the recovery
	// of all cards and all ports on the node
	ubFaultRecoverTime int64 = 0
	// a960LastPortDownCounts records the last queried port down count of each plane of a device,
	// the event split uses it to decide which plane a recover event belongs to
	a960LastPortDownCounts = make(map[int32]a960PortDownCounts, GeneralMapSize)
)

// FormatFaultCodeHex formats fault code as hex string with correct leading zeros based on config
func FormatFaultCodeHex(eventId int64) string {
	faultCodeFormatMapLock.RLock()
	if format, ok := faultCodeFormatMap[eventId]; ok {
		faultCodeFormatMapLock.RUnlock()
		return format
	}
	faultCodeFormatMapLock.RUnlock()
	return fmt.Sprintf("%x", eventId)
}

// copyFaultFrequencyConfig creates a copy of fault frequency configuration
// to avoid concurrent map access issues
func copyFaultFrequencyConfig() map[string]FaultFrequency {
	faultFrequencyMapLock.RLock()
	defer faultFrequencyMapLock.RUnlock()

	result := make(map[string]FaultFrequency, len(faultFrequencyMap))
	for k, v := range faultFrequencyMap {
		result[k] = v.FaultFrequency
	}
	return result
}

// copyFaultDurationConfig creates a copy of fault duration configuration
// to avoid concurrent map access issues
func copyFaultDurationConfig() map[string]FaultDuration {
	faultDurationMapLock.RLock()
	defer faultDurationMapLock.RUnlock()

	result := make(map[string]FaultDuration, len(faultDurationMap))
	for k, v := range faultDurationMap {
		result[k] = v.FaultDuration
	}
	return result
}

// ManuallyFaultInfo save the info of ManuallySeparateNPU
type ManuallyFaultInfo struct {
	LogicID     int32
	FirstHandle bool
	RecordTime  int64
}

// FaultTypeCode group code by type
type FaultTypeCode struct {
	NotHandleFaultCodes        []int64
	RestartRequestCodes        []int64
	RestartBusinessCodes       []int64
	RestartNPUCodes            []int64
	FreeRestartNPUCodes        []int64
	PreSeparateNPUCodes        []int64
	SeparateNPUCodes           []int64
	NotHandleFaultNetworkCodes []int64
	PreSeparateNPUNetworkCodes []int64
	SeparateNPUNetworkCodes    []int64
	SubHealthFaultCodes        []int64
	SubHealthFaultNetworkCodes []int64
}

// faultFileInfo fault code file data
type faultFileInfo struct {
	NotHandleFaultCodes        []string
	RestartRequestCodes        []string
	RestartBusinessCodes       []string
	RestartNPUCodes            []string
	FreeRestartNPUCodes        []string
	SeparateNPUCodes           []string
	PreSeparateNPUCodes        []string
	NotHandleFaultNetworkCodes []string
	PreSeparateNPUNetworkCodes []string
	SeparateNPUNetworkCodes    []string
	SubHealthFaultCodes        []string
	SubHealthFaultNetworkCodes []string
}

// SwitchFaultFileInfo contains all fault code loading from faultconfig configmap or switchfaultconfig.json
type SwitchFaultFileInfo struct {
	NotHandleFaultCodes      []string
	SubHealthFaultCodes      []string
	RestartRequestFaultCodes []string
	PreSeparateFaultCodes    []string
	ResetFaultCodes          []string
	SeparateFaultCodes       []string
}

// FaultCustomization is the customization info of fault
type FaultCustomization struct {
	FaultFrequency []FaultFrequencyCustomization
	FaultDuration  []FaultDurationCustomization
}

// FaultFrequencyCustomization is the customization info of fault frequency
type FaultFrequencyCustomization struct {
	EventId []string
	FaultFrequency
}

// FaultFrequencyCache is the cache saving the FaultFrequency
type FaultFrequencyCache struct {
	// key: logicID, value: fault occurrence time (unix time)
	Frequency            map[int32][]int64
	LastFaultTime        map[int32]int64
	LastFaultRecoverTime map[int32]int64
	FaultFrequency
}

// FaultFrequency is the base info of fault frequency
type FaultFrequency struct {
	TimeWindow        int64
	Times             int64
	FaultHandling     string
	ReleaseTimeWindow int64
	// EscalationMode is "combined" or "independent"; empty means auto-derived during
	// config loading (has duration config -> combined, otherwise -> independent).
	EscalationMode string `json:"EscalationMode,omitempty"`
}

// FaultDurationCustomization is the customization info of fault duration
type FaultDurationCustomization struct {
	EventId []string
	FaultDuration
}

// FaultDurationCache is the cache saving the FaultDuration
type FaultDurationCache struct {
	// key: logicID, value: fault duration data
	Duration map[int32]FaultDurationData
	FaultDuration
}

// FaultDurationData saved data during fault duration statistics
type FaultDurationData struct {
	TimeoutStatus            bool
	FaultEventQueue          []common.DevFaultInfo
	FaultDurationTime        int64
	FaultRecoverDurationTime int64
	FaultAlarmTime           int64
}

// FaultDuration is the base info of fault duration
type FaultDuration struct {
	FaultTimeout   int64
	RecoverTimeout int64
	FaultHandling  string
}

type handleDurationInputPara struct {
	logicID        int32
	eventId        string
	index          int
	timeoutStatus  bool
	duration       int64
	faultAlarmTime int64
}

// isA950CardType checks if the current card type is a950 series.
func isA950CardType() bool {
	return ParamOption.RealCardType == Ascend910A5
}

// isA960CardType checks if the current card type is a960 series (Ascend960).
func isA960CardType() bool {
	return ParamOption.RealCardType == Ascend960
}

// IsA960UBGScenario reports whether the A960 card runs UBG networking, where the parameter plane
// ports report the UB port down fault code the same as the hyper plane ports.
func IsA960UBGScenario() bool {
	return isA960CardType() && isUBGScenario()
}

// a960PortDownCounts holds the down port count of each plane of a device in UBG networking.
type a960PortDownCounts struct {
	ubDownCnt  int
	ubgDownCnt int
}

// FaultHandlingStep is a named no-argument function executed as part of a fault handling chain.
type FaultHandlingStep struct {
	Name string
	Do   func()
}

// faultCategoryFilter defines a filter predicate and the fault category name for classification.
type faultCategoryFilter struct {
	name    string
	matches func(eventID int64) bool
}

// faultCategoryFilters is the ordered list of fault category filters.
// Each faultInfo is matched against these filters in order; the first match wins.
// Unmatched faultInfos fall through to chip fault handling.
var faultCategoryFilters = []faultCategoryFilter{
	{name: ParameterPlaneFaultKey, matches: func(eventID int64) bool { return NetworkFaultCodes.Has(eventID) }},
	{name: HyperPlaneFaultKey, matches: func(eventID int64) bool { return HyperPlaneFaultCodes.Has(eventID) }},
	// any eventID not matched above
	{name: ChipFaultKey, matches: func(eventID int64) bool { return true }},
}

// ClassifyFaultInfos splits faultInfos into categorized groups based on faultCategoryFilters.
// Returns a map from category name to the matching faultInfos, plus a "chip" category for unmatched.
func ClassifyFaultInfos(faultInfos []common.DevFaultInfo) map[string][]common.DevFaultInfo {
	result := map[string][]common.DevFaultInfo{}
	for _, f := range faultCategoryFilters {
		result[f.name] = make([]common.DevFaultInfo, 0)
	}
	for _, fi := range faultInfos {
		for _, f := range faultCategoryFilters {
			if f.matches(fi.EventID) {
				result[f.name] = append(result[f.name], fi)
				break
			}
		}
	}
	return result
}

// getChipFaultPreSteps returns chip fault pre handling steps commonly.
func getChipFaultPreSteps(logicID int32, chipFaultInfos []common.DevFaultInfo) []FaultHandlingStep {
	return []FaultHandlingStep{}
}

// getBaseChipFaultSteps returns chip fault handling steps for base series cards.
func getBaseChipFaultSteps(logicID int32, chipFaultInfos []common.DevFaultInfo,
	curFaultCodesMap sets.Int64, device *NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "baseChipFaultRecover", Do: func() { baseChipFaultRecover(logicID, chipFaultInfos, curFaultCodesMap, device) }},
		{Name: "baseChipFaultOccur", Do: func() { baseChipFaultOccur(chipFaultInfos, device) }},
	}
}

// getA950ChipFaultSteps returns chip fault handling steps for a950 series cards.
func getA950ChipFaultSteps(logicID int32, chipFaultInfos []common.DevFaultInfo,
	curFaultCodesMap sets.Int64, device *NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "a950ChipFaultRecover", Do: func() { a950ChipFaultRecover(logicID, chipFaultInfos, curFaultCodesMap, device) }},
		{Name: "a950ChipFaultOccur", Do: func() { a950ChipFaultOccur(chipFaultInfos, device) }},
	}
}

// getChipFaultPostSteps returns chip fault post handling steps commonly.
func getChipFaultPostSteps(device *NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "updateAlarmTime", Do: func() { setAlarmRaisedTime(device) }},
	}
}

// getParameterPlaneFaultPreSteps returns parameter plane fault pre handling steps commonly.
func getParameterPlaneFaultPreSteps(logicID int32, chipFaultInfos []common.DevFaultInfo) []FaultHandlingStep {
	return []FaultHandlingStep{}
}

// getBaseParameterPlaneFaultSteps returns network fault handling steps for base series cards.
func getBaseParameterPlaneFaultSteps(logicID int32, networkFaultInfos []common.DevFaultInfo,
	device *NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "baseParameterPlaneFaultRecover", Do: func() {
			baseParameterPlaneFaultRecover(logicID, networkFaultInfos, device)
		}},
		{Name: "baseParameterPlaneFaultOccur", Do: func() {
			baseParameterPlaneFaultOccur(networkFaultInfos, device)
		}},
	}
}

// getUBOEParameterPlaneFaultSteps builds the UBOE steps shared by A5 and A960.
func getUBOEParameterPlaneFaultSteps(logicID int32, networkFaultInfos []common.DevFaultInfo,
	device *NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "uboeParameterPlaneFaultRecover", Do: func() {
			uboeParameterPlaneFaultRecover(logicID, networkFaultInfos, device)
		}},
		{Name: "uboeParameterPlaneFaultOccur", Do: func() {
			uboeParameterPlaneFaultOccur(logicID, networkFaultInfos, device)
		}},
	}
}

// getChipFaultPostSteps returns chip fault post handling steps commonly.
func getParameterPlaneFaultPostSteps(device *NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "updateNetworkAlarmTime", Do: func() { setNetworkAlarmRaisedTime(device) }},
	}
}

// getHyperPlaneOverallFaultPreSteps returns hyper plane fault pre handling steps commonly.
func getHyperPlaneFaultPreSteps(logicID int32, hyperPlaneFaultInfos []common.DevFaultInfo) []FaultHandlingStep {
	return []FaultHandlingStep{}
}

// getA950HyperPlaneFaultSteps returns hyper plane fault handling steps for a950 series cards.
func getA950HyperPlaneFaultSteps(logicID int32, hyperPlaneFaultInfos []common.DevFaultInfo,
	device *NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "a950HyperPlaneFaultRecover", Do: func() {
			a950HyperPlaneFaultRecover(logicID, hyperPlaneFaultInfos, device)
		}},
		{Name: "a950HyperPlaneFaultOccur", Do: func() {
			a950HyperPlaneFaultOccur(hyperPlaneFaultInfos, device)
		}},
	}
}

// getHyperPlaneOverallFaultPreSteps returns hyper plane overall fault pre handling steps commonly.
func getHyperPlaneOverallFaultPreSteps(devices []*NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{}
}

func getA950HyperPlaneNewOverallFaultSteps(devices []*NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "a950HyperPlaneNewOverallFaultModify", Do: func() {
			a950HyperPlaneNewOverallFaultModify(devices)
		}},
	}
}

// getA960ParameterPlaneFaultSteps selects the parameter plane steps by networking type.
func getA960ParameterPlaneFaultSteps(logicID int32, parameterPlaneFaultInfos []common.DevFaultInfo,
	device *NpuDevice) []FaultHandlingStep {
	if IsUBOENetworking() {
		return getUBOEParameterPlaneFaultSteps(logicID, parameterPlaneFaultInfos, device)
	}
	return []FaultHandlingStep{
		{Name: "a960UBGParameterPlaneFaultRecover", Do: func() {
			a960UBGParameterPlaneFaultRecover(logicID, parameterPlaneFaultInfos, device)
		}},
		{Name: "a960UBGParameterPlaneFaultOccur", Do: func() {
			a960UBGParameterPlaneFaultOccur(logicID, parameterPlaneFaultInfos, device)
		}},
	}
}

// getA960HyperPlaneFaultSteps selects the hyper plane steps by networking type.
func getA960HyperPlaneFaultSteps(logicID int32, hyperPlaneFaultInfos []common.DevFaultInfo,
	device *NpuDevice) []FaultHandlingStep {
	if !isUBGScenario() {
		return getA950HyperPlaneFaultSteps(logicID, hyperPlaneFaultInfos, device)
	}
	// In UBG networking, only non-UBG ports belong to the hyper plane.
	return []FaultHandlingStep{
		{Name: "a960HyperPlaneFaultRecover", Do: func() {
			a960HyperPlaneFaultRecover(logicID, hyperPlaneFaultInfos, device)
		}},
		{Name: "a960HyperPlaneFaultOccur", Do: func() {
			a960HyperPlaneFaultOccur(hyperPlaneFaultInfos, device)
		}},
	}
}

// getA960HyperPlaneNewOverallFaultSteps returns hyper plane overall fault handling steps for a960 series cards.
func getA960HyperPlaneNewOverallFaultSteps(devices []*NpuDevice) []FaultHandlingStep {
	return []FaultHandlingStep{
		{Name: "a960HyperPlaneNewOverallFaultModify", Do: func() {
			a960HyperPlaneNewOverallFaultModify(devices)
		}},
	}
}

// DevFaultInfoBasedTimeAscend sort fault queue based on alarmRaisedTime in ascending order
type DevFaultInfoBasedTimeAscend []common.DevFaultInfo

// Len is a fixed usage to find the length of type
func (devFault DevFaultInfoBasedTimeAscend) Len() int {
	return len(devFault)
}

// Swap is a fixed usage to switch the index of type
func (devFault DevFaultInfoBasedTimeAscend) Swap(i, j int) {
	if i >= len(devFault) || j >= len(devFault) {
		hwlog.RunLog.Errorf("index out of range, i: %d, j: %d, length: %d", i, j, len(devFault))
		return
	}
	devFault[i], devFault[j] = devFault[j], devFault[i]
}

// Less is fixed usage to check if one is less than the other one of type
func (devFault DevFaultInfoBasedTimeAscend) Less(i, j int) bool {
	if i >= len(devFault) || j >= len(devFault) {
		hwlog.RunLog.Errorf("index out of range, i: %d, j: %d, length: %d", i, j, len(devFault))
		return false
	}
	return devFault[i].AlarmRaisedTime < devFault[j].AlarmRaisedTime
}

// HbmFaultManager manage the accompanying faults of aic error and hbm error
type HbmFaultManager struct {
	HbmOccurTimeCache map[int32]int64
	AicFaultEventQue  map[int32][]common.DevFaultInfo
}

// NewHbmFaultManager return a hbm fault manager
func NewHbmFaultManager() *HbmFaultManager {
	return &HbmFaultManager{
		HbmOccurTimeCache: make(map[int32]int64, GeneralMapSize),
		AicFaultEventQue:  make(map[int32][]common.DevFaultInfo, GeneralMapSize),
	}
}

func (h *HbmFaultManager) updateHbmOccurTime(faultInfo common.DevFaultInfo) {
	h.HbmOccurTimeCache[faultInfo.LogicID] = faultInfo.AlarmRaisedTime
	hwlog.RunLog.Debugf("npu memory fault occur, device %d update occur time: %d",
		faultInfo.LogicID, h.HbmOccurTimeCache[faultInfo.LogicID])
}

func (h *HbmFaultManager) aicFaultEventInQue(faultInfo common.DevFaultInfo) {
	_, ok := h.AicFaultEventQue[faultInfo.LogicID]
	if !ok {
		h.AicFaultEventQue[faultInfo.LogicID] = []common.DevFaultInfo{}
	}
	h.AicFaultEventQue[faultInfo.LogicID] = append(h.AicFaultEventQue[faultInfo.LogicID], faultInfo)
	sort.Sort(DevFaultInfoBasedTimeAscend(h.AicFaultEventQue[faultInfo.LogicID]))
	hwlog.RunLog.Debugf("aic/aiv fault event %d in que, device %d new event que:%#v",
		faultInfo.EventID, faultInfo.LogicID, h.AicFaultEventQue[faultInfo.LogicID])
}

func (h *HbmFaultManager) aicFaultEventOutQue(logicId int32) []common.DevFaultInfo {
	faultInfoList := make([]common.DevFaultInfo, 0)
	faultEventQue, ok := h.AicFaultEventQue[logicId]
	if !ok {
		return faultInfoList
	}
	if _, ok := h.HbmOccurTimeCache[logicId]; !ok {
		h.HbmOccurTimeCache[logicId] = 0
	}
	newFaultEventQue := make([]common.DevFaultInfo, 0)
	nowTime := time.Now().UnixMilli()
	for i := 0; i < len(faultEventQue); i++ {
		// The fault aic error occurring ten seconds before and after the occurrence of hbm error should be deleted,
		if Int64Tool.Abs(h.HbmOccurTimeCache[logicId], faultEventQue[i].AlarmRaisedTime) <
			AssociatedFaultDiagnosisTime*TimeMilliseconds {
			hwlog.RunLog.Infof("device %d delete event in fault event que, aic event time %d ,"+
				"npu memory event time %d", logicId, faultEventQue[i].AlarmRaisedTime, h.HbmOccurTimeCache[logicId])
			continue
		}
		// aic error should report if hbm error does not occur within ten seconds,
		// and the event in this outbound queue should also be deleted
		if nowTime-faultEventQue[i].AlarmRaisedTime > AssociatedFaultDiagnosisTime*TimeMilliseconds {
			hwlog.RunLog.Infof("device % delete event in fault event que, aic event time %d now time %d",
				logicId, faultEventQue[i].AlarmRaisedTime, nowTime)
			faultInfoList = append(faultInfoList, faultEventQue[i])
			continue
		}
		newFaultEventQue = append(newFaultEventQue, faultEventQue[i])
	}
	h.AicFaultEventQue[logicId] = newFaultEventQue
	return faultInfoList
}

// LoadFaultCodeFromFile load fault code and fault type from faultCode.json
func LoadFaultCodeFromFile() error {
	faultCodeBytes, err := utils.LoadFile(faultCodeFilePath)
	if err != nil {
		return fmt.Errorf("load fault code json failed: %v", err)
	}
	return LoadFaultCode(faultCodeBytes)
}

// LoadSwitchFaultCodeFromFile load fault code from SwitchFaultCode.json
func LoadSwitchFaultCodeFromFile() error {
	switchFaultsBytes, err := utils.LoadFile(switchFaultCodeFilePath)
	if err != nil {
		return fmt.Errorf("load switch fault code failed: %v", err)
	}
	return LoadSwitchFaultCode(switchFaultsBytes)
}

// LoadFaultCustomizationFromFile load fault customization from faultCustomization.json
func LoadFaultCustomizationFromFile() error {
	faultCodeBytes, err := utils.LoadFile(faultCustomizationFilePath)
	if err != nil {
		return fmt.Errorf("load fault customization json failed: %v", err)
	}
	if err = LoadFaultCustomization(faultCodeBytes); err != nil {
		return err
	}
	return nil
}

// ResetFaultCustomizationCache reset fault customization cache
func ResetFaultCustomizationCache() {
	hwlog.RunLog.Debug("reset fault customization, fault customization cache will be cleared")
	faultFrequencyMapLock.Lock()
	faultFrequencyMap = make(map[string]*FaultFrequencyCache, common.MaxErrorCodeCount)
	faultFrequencyMapLock.Unlock()
	faultDurationMapLock.Lock()
	faultDurationMap = make(map[string]*FaultDurationCache, common.MaxErrorCodeCount)
	faultDurationMapLock.Unlock()
}

// LoadFaultCode loads the fault codes
func LoadFaultCode(faultCodeBytes []byte) error {
	var fileInfo faultFileInfo
	if err := json.Unmarshal(faultCodeBytes, &fileInfo); err != nil {
		return fmt.Errorf("unmarshal fault code byte failed: %v", err)
	}

	// register all fault code hex string formats from faultCode.json to preserve leading zeros
	registerFaultCodeFormats(fileInfo.NotHandleFaultCodes)
	registerFaultCodeFormats(fileInfo.RestartRequestCodes)
	registerFaultCodeFormats(fileInfo.RestartBusinessCodes)
	registerFaultCodeFormats(fileInfo.RestartNPUCodes)
	registerFaultCodeFormats(fileInfo.FreeRestartNPUCodes)
	registerFaultCodeFormats(fileInfo.PreSeparateNPUCodes)
	registerFaultCodeFormats(fileInfo.SeparateNPUCodes)
	registerFaultCodeFormats(fileInfo.NotHandleFaultNetworkCodes)
	registerFaultCodeFormats(fileInfo.PreSeparateNPUNetworkCodes)
	registerFaultCodeFormats(fileInfo.SeparateNPUNetworkCodes)
	registerFaultCodeFormats(fileInfo.SubHealthFaultCodes)
	registerFaultCodeFormats(fileInfo.SubHealthFaultNetworkCodes)

	newFaultTypeCode := FaultTypeCode{
		NotHandleFaultCodes:        StringTool.HexStringToInt(fileInfo.NotHandleFaultCodes),
		RestartRequestCodes:        StringTool.HexStringToInt(fileInfo.RestartRequestCodes),
		RestartBusinessCodes:       StringTool.HexStringToInt(fileInfo.RestartBusinessCodes),
		RestartNPUCodes:            StringTool.HexStringToInt(fileInfo.RestartNPUCodes),
		FreeRestartNPUCodes:        StringTool.HexStringToInt(fileInfo.FreeRestartNPUCodes),
		PreSeparateNPUCodes:        StringTool.HexStringToInt(fileInfo.PreSeparateNPUCodes),
		SeparateNPUCodes:           StringTool.HexStringToInt(fileInfo.SeparateNPUCodes),
		NotHandleFaultNetworkCodes: StringTool.HexStringToInt(fileInfo.NotHandleFaultNetworkCodes),
		PreSeparateNPUNetworkCodes: StringTool.HexStringToInt(fileInfo.PreSeparateNPUNetworkCodes),
		SeparateNPUNetworkCodes:    StringTool.HexStringToInt(fileInfo.SeparateNPUNetworkCodes),
		SubHealthFaultCodes:        StringTool.HexStringToInt(fileInfo.SubHealthFaultCodes),
		SubHealthFaultNetworkCodes: StringTool.HexStringToInt(fileInfo.SubHealthFaultNetworkCodes),
	}

	// It is not clear whether the current network fault is separated from the chip fault. The network fault configured
	// in chip fault is temporarily mapped to network processing policy for processing.
	mappingChipFaultToNetworkFaultCodesSupport(&newFaultTypeCode)
	mappingChipFaultToNetworkFaultCodesNotSupport(&newFaultTypeCode)

	faultTypeCodeLock.Lock()
	faultTypeCode = newFaultTypeCode
	faultTypeCodeLock.Unlock()
	return nil
}

func mappingChipFaultToNetworkFaultCodesSupport(faultTypeCode *FaultTypeCode) {
	for _, faultCode := range faultTypeCode.NotHandleFaultCodes {
		if NetworkFaultCodes.Has(faultCode) {
			faultTypeCode.NotHandleFaultNetworkCodes = append(faultTypeCode.NotHandleFaultNetworkCodes, faultCode)
		}
	}

	for _, faultCode := range faultTypeCode.PreSeparateNPUCodes {
		if NetworkFaultCodes.Has(faultCode) {
			faultTypeCode.PreSeparateNPUNetworkCodes = append(faultTypeCode.PreSeparateNPUNetworkCodes, faultCode)
		}
	}

	for _, faultCode := range faultTypeCode.SeparateNPUCodes {
		if NetworkFaultCodes.Has(faultCode) {
			faultTypeCode.SeparateNPUNetworkCodes = append(faultTypeCode.SeparateNPUNetworkCodes, faultCode)
		}
	}

	for _, faultCode := range faultTypeCode.SubHealthFaultCodes {
		if NetworkFaultCodes.Has(faultCode) {
			faultTypeCode.SubHealthFaultNetworkCodes = append(faultTypeCode.SubHealthFaultNetworkCodes, faultCode)
		}
	}
}

func mappingChipFaultToNetworkFaultCodesNotSupport(faultTypeCode *FaultTypeCode) {
	for _, faultCode := range faultTypeCode.RestartRequestCodes {
		if NetworkFaultCodes.Has(faultCode) {
			hwlog.RunLog.Warnf(networkFaultConfigureFailedMsg, faultCode, RestartRequest)
			faultTypeCode.NotHandleFaultNetworkCodes = append(faultTypeCode.NotHandleFaultNetworkCodes, faultCode)
		}
	}

	for _, faultCode := range faultTypeCode.RestartBusinessCodes {
		if NetworkFaultCodes.Has(faultCode) {
			hwlog.RunLog.Warnf(networkFaultConfigureFailedMsg, faultCode, RestartBusiness)
			faultTypeCode.NotHandleFaultNetworkCodes = append(faultTypeCode.NotHandleFaultNetworkCodes, faultCode)
		}
	}

	for _, faultCode := range faultTypeCode.RestartNPUCodes {
		if NetworkFaultCodes.Has(faultCode) {
			hwlog.RunLog.Warnf(networkFaultConfigureFailedMsg, faultCode, RestartNPU)
			faultTypeCode.NotHandleFaultNetworkCodes = append(faultTypeCode.NotHandleFaultNetworkCodes, faultCode)
		}
	}

	for _, faultCode := range faultTypeCode.FreeRestartNPUCodes {
		if NetworkFaultCodes.Has(faultCode) {
			hwlog.RunLog.Warnf(networkFaultConfigureFailedMsg, faultCode, FreeRestartNPU)
			faultTypeCode.NotHandleFaultNetworkCodes = append(faultTypeCode.NotHandleFaultNetworkCodes, faultCode)
		}
	}
}

// LoadFaultCustomization loads fault customization
func LoadFaultCustomization(faultCustomizationByte []byte) error {
	var faultCustomization FaultCustomization
	if err := json.Unmarshal(faultCustomizationByte, &faultCustomization); err != nil {
		hwlog.RunLog.Errorf("load fault customization failed, unmarshal err: %v", err)
		return err
	}
	// Build both maps off to the side and swap them in under one exclusive lock
	// hold, using a fixed lock order (duration -> frequency). This keeps the
	// published pair atomic: concurrent fault handling never sees a duration
	// config and its derived EscalationMode disagree, and no fault event can
	// land in a map that is about to be replaced.
	faultDurationMapLock.Lock()
	faultFrequencyMapLock.Lock()
	newDurationMap := buildFaultDurationCustomization(faultCustomization.FaultDuration, faultDurationMap)
	durationConfiguredIds := durationMapEventIds(newDurationMap)
	newFrequencyMap := buildFaultFrequencyCustomization(faultCustomization.FaultFrequency,
		durationConfiguredIds, faultFrequencyMap)
	faultDurationMap = newDurationMap
	faultFrequencyMap = newFrequencyMap
	faultFrequencyMapLock.Unlock()
	faultDurationMapLock.Unlock()
	setAutofillReasonReleaseTime()

	// Check and update existing upgrade faults when config changes
	// Only copy FaultFrequency and FaultDuration fields to avoid concurrent map access issues
	frequencyConfig := copyFaultFrequencyConfig()
	durationConfig := copyFaultDurationConfig()
	checkAndUpdateExistingUpgradeFaults(frequencyConfig, durationConfig)
	return nil
}

func loadValidSwitchFaultCode(codes []string, target *[]string, codeType string) {
	for _, code := range codes {
		if !isValidSwitchFaultCode(code) {
			hwlog.RunLog.Warnf("failed to parse %s faultCode:%v, will ignore it,"+
				" please check if its format, such as: [0x00f1ff09,155914,cpu,na]", codeType, code)
			continue
		}
		*target = append(*target, code)
	}
}

// LoadSwitchFaultCode Load SwitchFault Code from bytes of config file or configmap
func LoadSwitchFaultCode(switchFaultCodeByte []byte) error {
	var switchFileInfo SwitchFaultFileInfo
	if err := json.Unmarshal(switchFaultCodeByte, &switchFileInfo); err != nil {
		return fmt.Errorf("failed to unmarshal switch fault code, err: %s", err.Error())
	}
	NotHandleFaultCodes = make([]string, 0, GeneralMapSize)
	SubHealthFaultCodes = make([]string, 0, GeneralMapSize)
	RestartRequestFaultCodes = make([]string, 0, GeneralMapSize)
	PreSeparateFaultCodes = make([]string, 0, GeneralMapSize)
	SeparateFaultCodes = make([]string, 0, GeneralMapSize)
	switchFileInfo.SeparateFaultCodes = append(switchFileInfo.SeparateFaultCodes, switchFileInfo.ResetFaultCodes...)
	faultGroups := []struct {
		source []string
		target *[]string
		name   string
	}{
		{switchFileInfo.NotHandleFaultCodes, &NotHandleFaultCodes, NotHandleFaultCodesStr},
		{switchFileInfo.SubHealthFaultCodes, &SubHealthFaultCodes, SubHealthFaultCodesStr},
		{switchFileInfo.RestartRequestFaultCodes, &RestartRequestFaultCodes, RestartRequestFaultCodesStr},
		{switchFileInfo.PreSeparateFaultCodes, &PreSeparateFaultCodes, PreSeparateFaultCodesStr},
		{switchFileInfo.SeparateFaultCodes, &SeparateFaultCodes, SeparateFaultCodesStr},
	}
	for _, group := range faultGroups {
		loadValidSwitchFaultCode(group.source, group.target, group.name)
	}

	return nil
}

// isValidSwitchFaultCode to judge is a fault code is valid format as [0x00f1ff09,155914,cpu,na]
func isValidSwitchFaultCode(code string) bool {
	if len(code) > MaxLengthOfFaultCode {
		return false
	}
	if !strings.HasPrefix(code, "[") || !strings.HasSuffix(code, "]") {
		return false
	}
	parts := strings.Split(code, CommaSepDev)
	return len(parts) == PartNumOfFaultCode
}

// registerFaultCodeFormat parses the config EventId string and caches its format for later use
func registerFaultCodeFormat(eventIdStr string) {
	eventId, err := strconv.ParseInt(eventIdStr, Hex, 0)
	if err != nil {
		hwlog.RunLog.Warnf("failed to parse event id %s to int64, skip format cache: %v", eventIdStr, err)
		return
	}
	faultCodeFormatMapLock.Lock()
	if _, exists := faultCodeFormatMap[eventId]; !exists {
		faultCodeFormatMap[eventId] = strings.ToLower(eventIdStr)
	}
	faultCodeFormatMapLock.Unlock()
}

// registerFaultCodeFormats registers hex string formats for a batch of fault codes
func registerFaultCodeFormats(eventIdStrs []string) {
	for _, eventIdStr := range eventIdStrs {
		registerFaultCodeFormat(eventIdStr)
	}
}

// buildFaultDurationCustomization builds a new faultDurationMap, carrying over the
// runtime per-logic Duration state of event ids that still exist (by sharing the
// map reference, no deep copy). It takes no lock; the caller publishes the result.
func buildFaultDurationCustomization(customization []FaultDurationCustomization,
	oldMap map[string]*FaultDurationCache) map[string]*FaultDurationCache {
	newMap := make(map[string]*FaultDurationCache, len(oldMap))
	handledEventId := make(sets.String, common.MaxErrorCodeCount)
	for _, cus := range customization {
		if !validateFaultDurationCustomization(cus) {
			continue
		}
		for _, id := range cus.EventId {
			id = strings.ToLower(id)
			if handledEventId.Has(id) {
				hwlog.RunLog.Warnf("duplicated event id detected when handling FaultDuration, skip, "+
					"event id: %s", id)
				continue
			}
			handledEventId.Insert(id)
			registerFaultCodeFormat(id)
			newCache := &FaultDurationCache{
				FaultDuration: FaultDuration{
					FaultTimeout:   cus.FaultTimeout,
					RecoverTimeout: cus.RecoverTimeout,
					FaultHandling:  cus.FaultHandling,
				},
			}
			if old, ok := oldMap[id]; ok {
				// carry over the runtime duration state by sharing the map reference
				newCache.Duration = old.Duration
				hwlog.RunLog.Debugf("update FaultDuration for event id %s success, FaultTimeout: %d, "+
					"RecoverTimeout: %d, FaultHandling: %s", id, cus.FaultTimeout, cus.RecoverTimeout,
					cus.FaultHandling)
			} else {
				newCache.Duration = make(map[int32]FaultDurationData, GeneralMapSize)
				hwlog.RunLog.Debugf("insert FaultDuration for event id %s success, FaultTimeout: %d, "+
					"RecoverTimeout: %d, FaultHandling: %s", id, cus.FaultTimeout, cus.RecoverTimeout,
					cus.FaultHandling)
			}
			newMap[id] = newCache
		}
	}
	// event ids missing from the new config are simply not carried into newMap,
	// which replaces the previous "delete stale entries" loop.
	return newMap
}

// loadFaultDurationCustomization replaces the global faultDurationMap. Kept as a
// thin wrapper for unit tests; LoadFaultCustomization publishes atomically.
func loadFaultDurationCustomization(customization []FaultDurationCustomization) {
	faultDurationMap = buildFaultDurationCustomization(customization, faultDurationMap)
}

func setAutofillReasonReleaseTime() {
	faultFrequencyMapLock.Lock()
	defer faultFrequencyMapLock.Unlock()
	if autoFillReasonReleaseTimeWindow != 0 {
		hwlog.RunLog.Warnf("AutoFillReasonReleaseTimeWindow has been set, "+
			"current value is %v", autoFillReasonReleaseTimeWindow)
		return
	}
	autoFillReasonReleaseTimeWindow = 0
	// check all ReleaseTimeWindow, set the max ReleaseTimeWindow into AutoFillReasonReleaseTimeWindow
	for _, cache := range faultFrequencyMap {
		if cache.ReleaseTimeWindow == MaxReleaseTimeWindow {
			continue
		}
		if autoFillReasonReleaseTimeWindow < cache.ReleaseTimeWindow {
			autoFillReasonReleaseTimeWindow = cache.ReleaseTimeWindow
		}
	}
	// if all fault code are not configured ReleaseTimeWindow then do not release autofill reason
	if autoFillReasonReleaseTimeWindow == 0 {
		autoFillReasonReleaseTimeWindow = MaxReleaseTimeWindow
	}
	hwlog.RunLog.Infof("AutoFillReasonReleaseTimeWindow is %v", autoFillReasonReleaseTimeWindow)
}

func GetAutofillReasonReleaseTime() int64 {
	faultFrequencyMapLock.Lock()
	defer faultFrequencyMapLock.Unlock()
	return autoFillReasonReleaseTimeWindow
}

// buildFaultFrequencyCustomization builds a new faultFrequencyMap, storing the
// derived EscalationMode in each entry. durationConfiguredIds is the set of event
// ids having a duration config in the same config snapshot, used to derive the
// default mode; the caller holds both map locks across both builds, so the
// derivation is consistent. Existing runtime frequency state is
// carried over by sharing map references. The caller swaps in the result.
func buildFaultFrequencyCustomization(customizations []FaultFrequencyCustomization,
	durationConfiguredIds sets.String,
	oldMap map[string]*FaultFrequencyCache) map[string]*FaultFrequencyCache {
	newMap := make(map[string]*FaultFrequencyCache, len(oldMap))
	handledEventId := make(sets.String, GeneralMapSize)
	for _, cus := range customizations {
		if !validateFaultFrequencyCustomization(&cus) {
			continue
		}
		for _, id := range cus.EventId {
			id = strings.ToLower(id)
			if handledEventId.Has(id) {
				hwlog.RunLog.Warnf("duplicated event id detected when handling FaultFrequency, "+
					"skip, event id: %s", id)
				continue
			}
			handledEventId.Insert(id)
			registerFaultCodeFormat(id)
			escalationMode := deriveEscalationMode(cus.EscalationMode, id, durationConfiguredIds)
			newCache := &FaultFrequencyCache{
				FaultFrequency: FaultFrequency{
					TimeWindow:        cus.TimeWindow,
					Times:             cus.Times,
					FaultHandling:     cus.FaultHandling,
					ReleaseTimeWindow: cus.ReleaseTimeWindow,
					EscalationMode:    escalationMode,
				},
			}
			if old, ok := oldMap[id]; ok {
				// carry over the runtime frequency state by sharing the map references
				newCache.Frequency = old.Frequency
				newCache.LastFaultTime = old.LastFaultTime
				newCache.LastFaultRecoverTime = old.LastFaultRecoverTime
				hwlog.RunLog.Debugf("update FaultFrequency for event id %s success, TimeWindow: %d, "+
					"Times: %d, FaultHandling: %s", id, cus.TimeWindow, cus.Times, cus.FaultHandling)
			} else {
				newCache.Frequency = make(map[int32][]int64, common.MaxErrorCodeCount)
				newCache.LastFaultTime = make(map[int32]int64)
				newCache.LastFaultRecoverTime = make(map[int32]int64)
				hwlog.RunLog.Debugf("insert FaultFrequency for event id %s success: %v", id, cus)
			}
			newMap[id] = newCache
		}
	}
	// event ids missing from the new config are simply not carried into newMap,
	// which replaces the previous "delete stale entries" loop.
	return newMap
}

// loadFaultFrequencyCustomization replaces the global faultFrequencyMap. Kept as
// a thin wrapper for unit tests; LoadFaultCustomization publishes atomically.
func loadFaultFrequencyCustomization(customizations []FaultFrequencyCustomization,
	durationConfiguredIds sets.String) {
	faultFrequencyMap = buildFaultFrequencyCustomization(customizations, durationConfiguredIds, faultFrequencyMap)
}

// durationMapEventIds returns the event ids present in the given duration map.
func durationMapEventIds(durationMap map[string]*FaultDurationCache) sets.String {
	ids := make(sets.String, len(durationMap))
	for id := range durationMap {
		ids.Insert(id)
	}
	return ids
}

// deriveEscalationMode resolves the escalation mode from the configured value:
// empty or invalid values fall back to the default derivation (has duration
// config -> combined), and "combined" without a duration config falls back to
// independent with a warning.
func deriveEscalationMode(configuredMode, eventId string, durationConfiguredIds sets.String) string {
	hasDuration := durationConfiguredIds.Has(eventId)
	switch configuredMode {
	case ModeCombined:
		if !hasDuration {
			hwlog.RunLog.WarnfWithLimit(domainForEscalationModeCombinedFallback, eventId,
				"EscalationMode=combined but no duration config for event id %s, "+
					"fallback to independent", eventId)
			return ModeIndependent
		}
		return ModeCombined
	case ModeIndependent:
		return ModeIndependent
	default:
		// empty or invalid configured mode: fall back to default derivation
		if hasDuration {
			return ModeCombined
		}
		return ModeIndependent
	}
}

// insertFrequencyFaultOccur inserts a frequency occurrence count when the cached
// EscalationMode matches expectedMode. The mode check and write share one lock so
// a concurrent config reload cannot make them observe different map versions.
func insertFrequencyFaultOccur(logicId int32, eventId int64, faultTime int64, expectedMode string) {
	faultFrequencyMapLock.Lock()
	defer faultFrequencyMapLock.Unlock()
	eventIdStr := FormatFaultCodeHex(eventId)
	frequencyCache, ok := faultFrequencyMap[eventIdStr]
	if !ok {
		hwlog.RunLog.Debugf("skip inserting event id %s to fault frequency cache, no config found", eventIdStr)
		return
	}
	if frequencyCache.EscalationMode != expectedMode {
		hwlog.RunLog.Debugf("skip inserting event id %s to fault frequency cache, "+
			"escalation mode is %s, expected %s", eventIdStr, frequencyCache.EscalationMode, expectedMode)
		return
	}
	_, ok = frequencyCache.Frequency[logicId]
	if !ok {
		frequencyCache.Frequency[logicId] = make([]int64, 0, frequencyCache.Times)
	}
	if faultTime == 0 {
		faultTime = time.Now().UnixMilli()
	}
	frequencyCache.Frequency[logicId] = append(frequencyCache.Frequency[logicId], faultTime)
	frequencyCache.LastFaultTime[logicId] = faultTime
	hwlog.RunLog.Infof("insert fault frequency success, event id: %s, logic id: %d, fault time: %d, "+
		"occurrence times: %d, upgrade times: %d", eventIdStr, logicId, faultTime,
		len(frequencyCache.Frequency[logicId]), frequencyCache.Times)
}

// insertFrequencyFaultRecover inserts a frequency recover count when the cached
// EscalationMode matches expectedMode (same locking rationale as insertFrequencyFaultOccur).
func insertFrequencyFaultRecover(logicId int32, eventId int64, faultRecoverTime int64, expectedMode string) {
	faultFrequencyMapLock.Lock()
	defer faultFrequencyMapLock.Unlock()
	eventIdStr := FormatFaultCodeHex(eventId)
	frequencyCache, ok := faultFrequencyMap[eventIdStr]
	if !ok {
		hwlog.RunLog.Debugf("skip inserting event id %s to fault frequency cache, no config found", eventIdStr)
		return
	}
	if frequencyCache.EscalationMode != expectedMode {
		hwlog.RunLog.Debugf("skip inserting event id %s to fault frequency cache, "+
			"escalation mode is %s, expected %s", eventIdStr, frequencyCache.EscalationMode, expectedMode)
		return
	}
	if faultRecoverTime == 0 {
		faultRecoverTime = time.Now().UnixMilli()
	}
	frequencyCache.LastFaultRecoverTime[logicId] = faultRecoverTime
	hwlog.RunLog.Infof("insert fault frequency success, event id: %s, logic id: %d, fault recover time: %d, "+
		"occurrence times :%d", eventIdStr, logicId, faultRecoverTime, len(frequencyCache.Frequency[logicId]))
}

func validateFaultFrequencyCustomization(customization *FaultFrequencyCustomization) bool {
	if len(customization.EventId) == 0 {
		hwlog.RunLog.Warnf("empty event id in this FaultFrequency, skip")
		return false
	}
	invalidMsg := "FaultFrequency configuration of this part will be invalid"
	if customization.TimeWindow > MaxFaultFrequencyTimeWindow || customization.TimeWindow < MinFaultFrequencyTimeWindow {
		hwlog.RunLog.Warnf("EventIDs: %v, TimeWindow(%d) in this FaultFrequency exceeds limit(%d~%d). %s",
			customization.EventId, customization.TimeWindow, MinFaultFrequencyTimeWindow, MaxFaultFrequencyTimeWindow,
			invalidMsg)
		return false
	}
	// the default ReleaseTimeWindow is max value of int64, means fault do not release
	if customization.ReleaseTimeWindow == 0 {
		customization.ReleaseTimeWindow = MaxReleaseTimeWindow
	}
	if customization.ReleaseTimeWindow > MaxReleaseTimeWindow || customization.ReleaseTimeWindow < MinReleaseTimeWindow {
		hwlog.RunLog.Warnf("EventIDs: %v, ReleaseTimeWindow(%d) in this FaultFrequency exceeds limit(%d~%d). %s",
			customization.EventId, customization.ReleaseTimeWindow, MinReleaseTimeWindow, MaxReleaseTimeWindow,
			invalidMsg)
		return false
	}
	if customization.Times > MaxFaultFrequencyTimes || customization.Times < MinFaultFrequencyTimes {
		hwlog.RunLog.Warnf("EventIDs: %v, Times(%d) in this FaultFrequency exceeds limit(%d~%d). %s",
			customization.EventId, customization.Times, MinFaultFrequencyTimes, MaxFaultFrequencyTimes, invalidMsg)
		return false
	}
	if customization.FaultHandling != ManuallySeparateNPU && customization.ReleaseTimeWindow == MaxReleaseTimeWindow {
		hwlog.RunLog.Warnf(
			"EventIDs: %v, FaultHandling(%s) in this FaultFrequency without ReleaseTimeWindow is not support. %s",
			customization.EventId, customization.FaultHandling, invalidMsg)
		return false
	}
	if !FaultTypeSet.Has(customization.FaultHandling) {
		hwlog.RunLog.Warnf("EventIDs: %v, FaultHandling(%s) in this FaultFrequency is unrecognized. "+
			"The supported range of FaultHandling in this FaultFrequency is %v. %s",
			customization.EventId, customization.FaultHandling, FaultTypeSet.List(), invalidMsg)
		return false
	}
	// EscalationMode is an optional field. Invalid value does not discard the
	// whole entry, it will fallback to default derivation in load phase.
	if customization.EscalationMode != "" &&
		customization.EscalationMode != ModeCombined && customization.EscalationMode != ModeIndependent {
		hwlog.RunLog.WarnfWithLimit(domainForEscalationModeInvalidFallback,
			strings.Join(customization.EventId, ","),
			"EventIDs: %v, EscalationMode(%s) is unrecognized, "+
				"will fallback to default derivation. %s",
			customization.EventId, customization.EscalationMode, invalidMsg)
	}
	return true
}

func validateFaultDurationCustomization(faultDurationCustomization FaultDurationCustomization) bool {
	if len(faultDurationCustomization.EventId) == 0 {
		hwlog.RunLog.Warnf("empty event id in this FaultDuration, skip")
		return false
	}
	invalidMsg := "FaultDuration configuration of this part will be invalid"
	if faultDurationCustomization.FaultTimeout > MaxFaultTimeout ||
		faultDurationCustomization.FaultTimeout < MinFaultTimeout {
		hwlog.RunLog.Warnf("EventIDs: %v, FaultTimeout(%d) in this FaultDuration exceeds limit(%d~%d). %s",
			faultDurationCustomization.EventId, faultDurationCustomization.FaultTimeout,
			MinFaultTimeout, MaxFaultTimeout, invalidMsg)
		return false
	}
	if faultDurationCustomization.RecoverTimeout > MaxRecoverTimeout ||
		faultDurationCustomization.RecoverTimeout < MinRecoverTimeout {
		hwlog.RunLog.Warnf("EventIDs: %v, RecoverTimeout(%d) in this FaultDuration exceeds limit(%d~%d). %s",
			faultDurationCustomization.EventId, faultDurationCustomization.RecoverTimeout,
			MinRecoverTimeout, MaxRecoverTimeout, invalidMsg)
		return false
	}
	if !FaultDurationTypeSet.Has(faultDurationCustomization.FaultHandling) {
		hwlog.RunLog.Warnf("EventIDs: %v, FaultHandling(%s) in this FaultDuration is unrecognized. "+
			"The supported range of FaultHandling in this FaultDuration is %v. %s", faultDurationCustomization.EventId,
			faultDurationCustomization.FaultHandling, FaultDurationTypeSet.List(), invalidMsg)
		return false
	}
	return true
}

// GetNetworkFaultTypeByCode get network fault type by fault code. if code not record, default PreSeparateNPU
func GetNetworkFaultTypeByCode(faultCodes []int64) string {
	if len(faultCodes) == 0 {
		return NormalNetwork
	}
	faultTypeCodeLock.RLock()
	currentFaultTypeCode := faultTypeCode
	faultTypeCodeLock.RUnlock()
	switch {
	case Int64Tool.SameElement(currentFaultTypeCode.SeparateNPUNetworkCodes, faultCodes):
		return SeparateNPU
	case Int64Tool.SameElement(currentFaultTypeCode.PreSeparateNPUNetworkCodes, faultCodes):
		return PreSeparateNPU
	case Int64Tool.SameElement(currentFaultTypeCode.SubHealthFaultNetworkCodes, faultCodes):
		return SubHealthFault
	case Int64Tool.SameElement(currentFaultTypeCode.NotHandleFaultNetworkCodes, faultCodes):
		return NotHandleFault
	default:
		hwlog.RunLog.Debugf("not record fault code : %x, use default type PreSeparateNPU", faultCodes)
		return PreSeparateNPU
	}
}

// GetFaultType will return the fault type from fault codes,
// fault frequency, fault duration and ManuallySeparateNPU cache
func GetFaultType(faultCodes []int64, logicId int32) string {
	newFaultCodes := make([]int64, 0)
	for _, faultCode := range faultCodes {
		if !NetworkFaultCodes.Has(faultCode) {
			newFaultCodes = append(newFaultCodes, faultCode)
		}
	}

	faultTypes := make([]string, 0, len(FaultTypeSet))
	faultTypes = append(faultTypes, GetFaultTypeByCode(newFaultCodes))
	faultTypes = append(faultTypes, GetFaultTypeFromFaultFrequency(logicId, ChipFaultMode))
	faultTypes = append(faultTypes, GetFaultTypeFromFaultDuration(logicId, ChipFaultMode))
	faultLevelAndTime := GetUpgradeFaultLevelAndTime(logicId, ChipFaultMode)
	for _, levelAndTime := range faultLevelAndTime {
		faultTypes = append(faultTypes, levelAndTime.FaultLevel)
	}
	return getMostSeriousFaultType(faultTypes)
}

// GetNetworkFaultType will return the fault type from network fault codes, fault duration
func GetNetworkFaultType(faultCodes []int64, logicId int32) string {
	newNetworkFaultCodes := make([]int64, 0)
	for _, faultCode := range faultCodes {
		if NetworkFaultCodes.Has(faultCode) {
			newNetworkFaultCodes = append(newNetworkFaultCodes, faultCode)
		}
	}

	faultTypes := make([]string, 0, len(FaultTypeSet))
	faultTypes = append(faultTypes, GetNetworkFaultTypeByCode(newNetworkFaultCodes))
	faultTypes = append(faultTypes, GetFaultTypeFromFaultFrequency(logicId, NetworkFaultMode))
	faultTypes = append(faultTypes, GetFaultTypeFromFaultDuration(logicId, NetworkFaultMode))
	faultLevelAndTime := GetUpgradeFaultLevelAndTime(logicId, NetworkFaultMode)
	for _, levelAndTime := range faultLevelAndTime {
		faultTypes = append(faultTypes, levelAndTime.FaultLevel)
	}
	return getMostSeriousFaultType(faultTypes)
}

// GetFaultTypeByCode get fault type by fault code. if code not record, default SeparateNPU0
func GetFaultTypeByCode(faultCodes []int64) string {
	if len(faultCodes) == 0 {
		return NormalNPU
	}
	faultTypeCodeLock.RLock()
	currentFaultTypeCode := faultTypeCode
	faultTypeCodeLock.RUnlock()
	switch {
	case Int64Tool.SameElement(currentFaultTypeCode.SeparateNPUCodes, faultCodes):
		return SeparateNPU
	case Int64Tool.SameElement(currentFaultTypeCode.PreSeparateNPUCodes, faultCodes):
		return PreSeparateNPU
	case Int64Tool.SameElement(currentFaultTypeCode.RestartNPUCodes, faultCodes):
		return RestartNPU
	case Int64Tool.SameElement(currentFaultTypeCode.FreeRestartNPUCodes, faultCodes):
		return FreeRestartNPU
	case Int64Tool.SameElement(currentFaultTypeCode.RestartBusinessCodes, faultCodes):
		return RestartBusiness
	case Int64Tool.SameElement(currentFaultTypeCode.RestartRequestCodes, faultCodes):
		return RestartRequest
	case Int64Tool.SameElement(currentFaultTypeCode.SubHealthFaultCodes, faultCodes):
		return SubHealthFault
	case Int64Tool.SameElement(currentFaultTypeCode.NotHandleFaultCodes, faultCodes):
		return NotHandleFault
	default:
		faultType := getFaultTypeBySeverity(faultCodes)
		hwlog.RunLog.Debugf("not record fault code: %v, get fault type by severity: %s", faultCodes, faultType)
		return faultType
	}
}

// GetFaultTypeFromFaultFrequency refreshes the cache of FaultFrequency, delete the faults those not in time window,
// and return the fault level if the occurrence times of fault >= the set value
func GetFaultTypeFromFaultFrequency(logicId int32, mode string) string {
	if mode != ChipFaultMode && mode != NetworkFaultMode {
		return NormalNPU
	}
	faultFrequencyMapLock.Lock()
	defer faultFrequencyMapLock.Unlock()
	faultTypes := make([]string, 0, len(faultFrequencyMap))
	for eventId, frequencyCache := range faultFrequencyMap {
		num, err := strconv.ParseInt(eventId, Hex, 0)
		if err != nil {
			hwlog.RunLog.Errorf(parseHexFailedMsg, eventId)
			continue
		}

		if (mode == ChipFaultMode && NetworkFaultCodes.Has(num)) ||
			(mode == NetworkFaultMode && !NetworkFaultCodes.Has(num)) {
			continue
		}

		_, ok := frequencyCache.Frequency[logicId]
		if !ok {
			continue
		}
		faultTypes = append(faultTypes, handleFrequencyFault(logicId, frequencyCache, eventId)...)
	}
	return getMostSeriousFaultType(faultTypes)
}

func handleFrequencyFault(logicId int32, frequencyCache *FaultFrequencyCache, eventId string) []string {
	faultTypes := make([]string, 0)
	timeWindowStart := time.Now().Unix() - frequencyCache.TimeWindow
	// delete the occurrence times those less than the start of time window
	index := 0
	for _, occurrenceTime := range frequencyCache.Frequency[logicId] {
		if occurrenceTime < timeWindowStart*SecondMagnification {
			hwlog.RunLog.Infof("delete the expired fault occurrence, event id: %s, logic id: %d, "+
				"time window start: %d, occurrence time: %d", eventId, logicId, timeWindowStart, occurrenceTime)
			index++
		} else {
			break
		}
	}
	lastFaultTime := frequencyCache.LastFaultTime[logicId]
	lastRecoverTime := frequencyCache.LastFaultRecoverTime[logicId]
	frequencyCache.Frequency[logicId] = frequencyCache.Frequency[logicId][index:]
	lenFrequencyCache := len(frequencyCache.Frequency[logicId])
	if int64(lenFrequencyCache) >= frequencyCache.Times {
		hwlog.RunLog.Infof("FaultFrequency detected, event id: %s, logic id: %d, fault occurred times: %d, "+
			"fault level: %s, faultTimes: %v", eventId, logicId, lenFrequencyCache, frequencyCache.FaultHandling,
			frequencyCache.Frequency[logicId])
		if frequencyCache.FaultHandling == ManuallySeparateNPU {
			hwlog.RunLog.Infof("detect ManuallySeparateNPU, logic id: %d", logicId)
			SaveManuallyFaultInfo(logicId)
		}
		faultTypes = append(faultTypes, frequencyCache.FaultHandling)
		if recoverFaultFrequencyMap[logicId] == nil {
			recoverFaultFrequencyMap[logicId] = sets.NewString()
		}
		recoverFaultFrequencyMap[logicId].Insert(eventId)
		InsertUpgradeFaultCache(LogicId(logicId), lastFaultTime, eventId,
			frequencyCache.FaultHandling, FrequencyUpgradeType)
	} else {
		if lastRecoverTime >= lastFaultTime &&
			time.Now().UnixMilli()-lastRecoverTime > frequencyCache.ReleaseTimeWindow*SecondMagnification {
			RemoveTimeoutReasonCache(LogicId(logicId), CodeMatcher(eventId), TypeMatcher(FrequencyUpgradeType))
		} else {
			// if fault has in upgrade reason then update the fault time
			// and because the fault has been upgraded, so don't count the fault times
			if CheckUpgradeFaultCache(LogicId(logicId), eventId, frequencyCache.FaultHandling, FrequencyUpgradeType) {
				InsertUpgradeFaultCache(LogicId(logicId), lastFaultTime, eventId,
					frequencyCache.FaultHandling, FrequencyUpgradeType)
				if recoverFaultFrequencyMap[logicId] == nil {
					recoverFaultFrequencyMap[logicId] = sets.NewString()
				}
				recoverFaultFrequencyMap[logicId].Insert(eventId)
			}
		}
	}
	return faultTypes
}

// GetFaultTypeFromFaultDuration get fault type from fault duration cache
func GetFaultTypeFromFaultDuration(logicId int32, mode string) string {
	if mode != ChipFaultMode && mode != NetworkFaultMode {
		return NormalNPU
	}
	faultDurationMapLock.Lock()
	defer faultDurationMapLock.Unlock()

	faultTypes := make([]string, 0, len(faultDurationMap))
	for eventId, faultDurationCache := range faultDurationMap {
		num, err := strconv.ParseInt(eventId, Hex, 0)
		if err != nil {
			hwlog.RunLog.Errorf(parseHexFailedMsg, eventId)
			continue
		}

		if (mode == ChipFaultMode && NetworkFaultCodes.Has(num)) ||
			(mode == NetworkFaultMode && !NetworkFaultCodes.Has(num)) {
			continue
		}

		faultDurationData, ok := faultDurationCache.Duration[logicId]
		if !ok {
			continue
		}

		if faultDurationData.TimeoutStatus {
			hwlog.RunLog.Debugf("FaultDuration detected, event id: %s, logic id: %d, "+
				"fault duration time: %.2f seconds, "+
				"fault level: %s", eventId, logicId,
				float64(faultDurationData.FaultDurationTime)/SecondMagnificationFloat,
				faultDurationCache.FaultHandling)
			faultTypes = append(faultTypes, faultDurationCache.FaultHandling)
			// if duration fault configured and not configure frequency then insert fault upgrade
			InsertUpgradeFaultCache(LogicId(logicId), faultDurationData.FaultAlarmTime, eventId,
				faultDurationCache.FaultHandling, DurationUpgradeType)
		} else {
			// if not configure frequency and recover time is timeout then remove upgrade reason
			if faultDurationData.FaultRecoverDurationTime > faultDurationCache.RecoverTimeout*SecondMagnification {
				RemoveTimeoutReasonCache(LogicId(logicId), CodeMatcher(eventId), TypeMatcher(DurationUpgradeType))
			}
		}
	}
	return getMostSeriousFaultType(faultTypes)
}

func getFaultTypeBySeverity(faultCodes []int64) string {
	for _, code := range faultCodes {
		faultSeverityMapLock.RLock()
		severity, ok := faultSeverityMap[code]
		faultSeverityMapLock.RUnlock()
		if !ok {
			hwlog.RunLog.Warnf("detect unknown fault code and no match severity: %d", code)
			return SeparateNPU
		}
		if severity > FaultSeverityMinor {
			return SeparateNPU
		}
	}
	return NotHandleFault
}

func getMostSeriousFaultType(fautTypes []string) string {
	faultTypeSet := sets.NewString(fautTypes...)
	if faultTypeSet.Has(ManuallySeparateNPU) {
		return ManuallySeparateNPU
	} else if faultTypeSet.Has(SeparateNPU) {
		return SeparateNPU
	} else if faultTypeSet.Has(PreSeparateNPU) {
		return PreSeparateNPU
	} else if faultTypeSet.Has(RestartNPU) {
		return RestartNPU
	} else if faultTypeSet.Has(FreeRestartNPU) {
		return FreeRestartNPU
	} else if faultTypeSet.Has(RestartBusiness) {
		return RestartBusiness
	} else if faultTypeSet.Has(RestartRequest) {
		return RestartRequest
	} else if faultTypeSet.Has(SubHealthFault) {
		return SubHealthFault
	} else if faultTypeSet.Has(NotHandleFault) {
		return NotHandleFault
	}
	return NormalNPU
}

// SetDeviceInit set should init device's logicID
func SetDeviceInit(logicID int32) {
	logicIDLock.Lock()
	defer logicIDLock.Unlock()
	if Int32Tool.Contains(initLogicIDs, logicID) {
		return
	}
	initLogicIDs = append(initLogicIDs, logicID)
}

// GetAndCleanLogicID get should init device's logicID and clean cache
func GetAndCleanLogicID() []int32 {
	if len(initLogicIDs) == 0 {
		return nil
	}
	logicIDLock.Lock()
	oldInitLogicIDs := initLogicIDs
	initLogicIDs = []int32{}
	logicIDLock.Unlock()
	return oldInitLogicIDs
}

// setAlarmRaisedTime set `AlarmRaisedTime` by device fault code length
func setAlarmRaisedTime(device *NpuDevice) {
	if len(device.FaultCodes) == 0 {
		device.AlarmRaisedTime = 0
	} else if device.AlarmRaisedTime == 0 {
		device.AlarmRaisedTime = time.Now().UnixMilli()
	}
}

// setNetworkAlarmRaisedTime set `NetworkAlarmRaisedTime` by device network fault code length
func setNetworkAlarmRaisedTime(device *NpuDevice) {
	if len(device.NetworkFaultCodes) == 0 {
		device.NetworkAlarmRaisedTime = 0
	} else if device.NetworkAlarmRaisedTime == 0 {
		device.NetworkAlarmRaisedTime = time.Now().UnixMilli()
	}
}

// SetNewFaultAndCacheOnceRecoverFault set new fault code and cache once recover fault
func SetNewFaultAndCacheOnceRecoverFault(logicID int32, chipFaultInfos []common.DevFaultInfo, device *NpuDevice,
	getCurFaultCodes func(logicID int32) sets.Int64) {
	if device == nil {
		hwlog.RunLog.Error("param device is nil in SetNewFaultAndCacheOnceRecoverFault")
		return
	}
	curFaultCodesMap := sets.Int64{}
	for _, faultInfo := range chipFaultInfos {
		if faultInfo.Assertion == common.FaultRecover && getCurFaultCodes != nil {
			curFaultCodesMap = getCurFaultCodes(logicID)
			break
		}
	}
	newChipFaultInfos := chipFaultInfos
	if _, ok := faultDurationMap[HbmDoubleBitFaultCodeStr]; ok {
		newChipFaultInfos = newFaultInfosForHBMErr(logicID, newChipFaultInfos)
	}
	steps := getChipFaultPreSteps(logicID, newChipFaultInfos)
	if isA950CardType() {
		steps = append(steps, getA950ChipFaultSteps(logicID, newChipFaultInfos, curFaultCodesMap, device)...)
	} else {
		steps = append(steps, getBaseChipFaultSteps(logicID, newChipFaultInfos, curFaultCodesMap, device)...)
	}
	steps = append(steps, getChipFaultPostSteps(device)...)
	for _, step := range steps {
		step.Do()
	}
}

// SetNetworkNewFaultAndCacheOnceRecoverFault set new network fault code and cache once recover network fault
func SetNetworkNewFaultAndCacheOnceRecoverFault(logicID int32, networkFaultInfos []common.DevFaultInfo, device *NpuDevice) {
	if device == nil {
		hwlog.RunLog.Error("param device is nil in SetNetworkNewFaultAndCacheOnceRecoverFault")
		return
	}
	steps := getParameterPlaneFaultPreSteps(logicID, networkFaultInfos)
	if isA950CardType() {
		steps = append(steps, getUBOEParameterPlaneFaultSteps(logicID, networkFaultInfos, device)...)
	} else if isA960CardType() {
		steps = append(steps, getA960ParameterPlaneFaultSteps(logicID, networkFaultInfos, device)...)
	} else {
		steps = append(steps, getBaseParameterPlaneFaultSteps(logicID, networkFaultInfos, device)...)
	}
	steps = append(steps, getParameterPlaneFaultPostSteps(device)...)
	for _, step := range steps {
		step.Do()
	}
}

// SetHyperPlaneNewFaultAndCacheOnceRecoverFault set new hyper plane fault code and cache once recover hyper plane fault
func SetHyperPlaneNewFaultAndCacheOnceRecoverFault(logicID int32, hyperPlaneFaultInfos []common.DevFaultInfo, device *NpuDevice) {
	if device == nil {
		hwlog.RunLog.Error("param device is nil in SetHyperPlaneNewFaultAndCacheOnceRecoverFault")
		return
	}
	steps := getHyperPlaneFaultPreSteps(logicID, hyperPlaneFaultInfos)
	if isA950CardType() {
		steps = append(steps, getA950HyperPlaneFaultSteps(logicID, hyperPlaneFaultInfos, device)...)
	} else if isA960CardType() {
		steps = append(steps, getA960HyperPlaneFaultSteps(logicID, hyperPlaneFaultInfos, device)...)
	}
	for _, step := range steps {
		step.Do()
	}
}

// SetHyperPlaneNewOverallFault set new hyper plane overall fault code and cache once recover hyper plane overall fault
func SetHyperPlaneNewOverallFault(devices []*NpuDevice) {
	for _, device := range devices {
		if device == nil {
			hwlog.RunLog.Error("param device is nil in SetHyperPlaneNewOverallFault")
			return
		}
	}
	steps := getHyperPlaneOverallFaultPreSteps(devices)
	if isA950CardType() {
		steps = append(steps, getA950HyperPlaneNewOverallFaultSteps(devices)...)
	} else if isA960CardType() {
		steps = append(steps, getA960HyperPlaneNewOverallFaultSteps(devices)...)
	}
	for _, step := range steps {
		step.Do()
	}
}

func baseChipFaultOccur(newFaultInfos []common.DevFaultInfo, device *NpuDevice) {
	for _, faultInfo := range newFaultInfos {
		if faultInfo.Assertion == common.FaultOccur || faultInfo.Assertion == common.FaultOnce {
			device.FaultCodes = append(device.FaultCodes, faultInfo.EventID)
			updateDeviceFaultTimeMap(device, faultInfo, true)
			insertFrequencyFaultOccur(device.LogicID, faultInfo.EventID, faultInfo.AlarmRaisedTime, ModeIndependent)
		}
	}
}

func baseChipFaultRecover(
	logicID int32,
	newFaultInfos []common.DevFaultInfo,
	curFaultCodesMap sets.Int64,
	device *NpuDevice) {
	for _, faultInfo := range newFaultInfos {
		if faultInfo.Assertion == common.FaultRecover {
			if curFaultCodesMap.Has(faultInfo.EventID) {
				hwlog.RunLog.Infof("logicID(%d) curFaultCodesMap:%v contains fault code:%v, skip recover",
					logicID, curFaultCodesMap, faultInfo.EventID)
				continue
			}
			handleNpuFaultRecover(logicID, device, faultInfo)
		}
		if faultInfo.Assertion == common.FaultOnce {
			recoverFaultMap[logicID] = append(recoverFaultMap[logicID], faultInfo.EventID)
		}
	}
}

func a950ChipFaultOccur(newFaultInfos []common.DevFaultInfo, device *NpuDevice) {
	// same as baseChipFaultOccur
	baseChipFaultOccur(newFaultInfos, device)
}

func a950ChipFaultRecover(
	logicID int32,
	newFaultInfos []common.DevFaultInfo,
	curFaultCodesMap sets.Int64,
	device *NpuDevice) {
	// same as baseChipFaultRecover
	baseChipFaultRecover(logicID, newFaultInfos, curFaultCodesMap, device)
}

func handleNpuFaultRecover(logicID int32, device *NpuDevice, faultInfo common.DevFaultInfo) {
	if Int64Tool.Index(device.FaultCodes, faultInfo.EventID) == -1 {
		recoverFaultMap[logicID] = append(recoverFaultMap[logicID], faultInfo.EventID)
	} else {
		device.FaultCodes = Int64Tool.Remove(device.FaultCodes, faultInfo.EventID)
		updateDeviceFaultTimeMap(device, faultInfo, false)
		insertFrequencyFaultRecover(device.LogicID, faultInfo.EventID, faultInfo.AlarmRaisedTime, ModeIndependent)
	}
}

func updateDeviceFaultTimeMap(device *NpuDevice, faultInfo common.DevFaultInfo, isAdd bool) {
	if device.FaultTimeMap == nil {
		device.FaultTimeMap = make(map[int64]int64)
	}
	if isAdd {
		faultTime := faultInfo.AlarmRaisedTime
		if faultTime == 0 {
			faultTime = time.Now().UnixMilli()
		}
		existingFaultTime, found := device.FaultTimeMap[faultInfo.EventID]
		if !found || existingFaultTime > faultTime {
			device.FaultTimeMap[faultInfo.EventID] = faultTime
		}
		hwlog.RunLog.Debugf("add logicId %d event %x fault time: %d",
			device.LogicID, faultInfo.EventID, device.FaultTimeMap[faultInfo.EventID])
	} else {
		hwlog.RunLog.Debugf("del logicId %d event %x fault time: %d",
			device.LogicID, faultInfo.EventID, device.FaultTimeMap[faultInfo.EventID])
		delete(device.FaultTimeMap, faultInfo.EventID)
	}
}

func newFaultInfosForHBMErr(logicID int32, faultInfos []common.DevFaultInfo) []common.DevFaultInfo {
	var newFaultInfos []common.DevFaultInfo
	// dealing with Hbm and Aic/Aiv associated faults
	for i := 0; i < len(faultInfos); i++ {
		if faultInfos[i].EventID == HbmDoubleBitFaultCode && faultInfos[i].Assertion != common.FaultRecover {
			hbmTool.updateHbmOccurTime(faultInfos[i])
		}
		if faultInfos[i].EventID == AicBusFaultCode || faultInfos[i].EventID == AivBusFaultCode {
			hbmTool.aicFaultEventInQue(faultInfos[i])
			continue
		}
		newFaultInfos = append(newFaultInfos, faultInfos[i])
	}
	return append(newFaultInfos, hbmTool.aicFaultEventOutQue(logicID)...)
}

func baseParameterPlaneFaultRecover(logicID int32, faultInfos []common.DevFaultInfo, device *NpuDevice) {
	for _, faultInfo := range faultInfos {
		if faultInfo.Assertion == common.FaultRecover {
			if Int64Tool.Index(device.NetworkFaultCodes, faultInfo.EventID) == -1 {
				recoverNetworkFaultMap[logicID] = append(recoverNetworkFaultMap[logicID], faultInfo.EventID)
			} else {
				handleNetworkFaultRecover(device, faultInfo)
			}
		}
		if faultInfo.Assertion == common.FaultOnce {
			recoverNetworkFaultMap[logicID] = append(recoverNetworkFaultMap[logicID], faultInfo.EventID)
		}
	}
}

func handleNetworkFaultRecover(device *NpuDevice, faultInfo common.DevFaultInfo) {
	device.NetworkFaultCodes = Int64Tool.Remove(device.NetworkFaultCodes, faultInfo.EventID)
	updateDeviceFaultTimeMap(device, faultInfo, false)
	insertFrequencyFaultRecover(device.LogicID, faultInfo.EventID, faultInfo.AlarmRaisedTime, ModeIndependent)
}

func uboeParameterPlaneFaultRecover(logicID int32, faultInfos []common.DevFaultInfo, device *NpuDevice) {
	for _, faultInfo := range faultInfos {
		if faultInfo.Assertion == common.FaultRecover {
			snapshot, err := hccn.GetUBPortsDownSnapshot(logicID)
			if err != nil {
				hwlog.RunLog.Errorf("logicID(%d) GetUBPortsDownSnapshot failed, err: %v", logicID, err)
				continue
			}
			handleUBOENetworkFaultRecover(logicID, device, faultInfo)
			if snapshot.BondingDownCnt != common.PortNoDownCount {
				tmpFaultInfo := faultInfo
				tmpFaultInfo.Assertion = common.FaultOccur
				uboeParameterPlaneFaultOccur(logicID, []common.DevFaultInfo{tmpFaultInfo}, device)
			}
		}
		if faultInfo.Assertion == common.FaultOnce {
			recoverNetworkFaultMap[logicID] = append(recoverNetworkFaultMap[logicID], faultInfo.EventID)
		}
	}
}

func handleUBOENetworkFaultRecover(logicID int32, device *NpuDevice, faultInfo common.DevFaultInfo) {
	if Int64Tool.Index(device.NetworkFaultCodes, faultInfo.EventID) == -1 {
		recoverNetworkFaultMap[logicID] = append(recoverNetworkFaultMap[logicID], faultInfo.EventID)
	} else {
		preciseFaultCodesSet, ok := UBOEPreciseFaultCodesMap[faultInfo.EventID]
		if !ok {
			hwlog.RunLog.Errorf("logicID(%d) UBOEPreciseFaultCodesMap not found preciseFaultCode(%x)",
				logicID, faultInfo.EventID)
			return
		}
		for preciseFaultCode := range preciseFaultCodesSet {
			tmpFaultInfo := faultInfo
			tmpFaultInfo.EventID = preciseFaultCode
			updateDeviceFaultTimeMap(device, tmpFaultInfo, false)
			if Int64Tool.Contains(device.NetworkFaultCodes, preciseFaultCode) {
				device.NetworkFaultCodes = Int64Tool.Remove(device.NetworkFaultCodes, preciseFaultCode)
				hwlog.RunLog.Infof("parameter plane fault code recover, logicID: %d, hex code: %v, "+
					"assertion: %d, alarmRaisedTime: %d", logicID, FormatFaultCodeHex(preciseFaultCode),
					faultInfo.Assertion, faultInfo.AlarmRaisedTime)
			}
		}
	}
}

func baseParameterPlaneFaultOccur(faultInfos []common.DevFaultInfo, device *NpuDevice) {
	for _, faultInfo := range faultInfos {
		if faultInfo.Assertion == common.FaultOccur || faultInfo.Assertion == common.FaultOnce {
			device.NetworkFaultCodes = append(device.NetworkFaultCodes, faultInfo.EventID)
			updateDeviceFaultTimeMap(device, faultInfo, true)
			insertFrequencyFaultOccur(device.LogicID, faultInfo.EventID, faultInfo.AlarmRaisedTime, ModeIndependent)
		}
	}
}

func uboeParameterPlaneFaultOccur(logicID int32, faultInfos []common.DevFaultInfo, device *NpuDevice) {
	for _, faultInfo := range faultInfos {
		if faultInfo.Assertion == common.FaultOccur || faultInfo.Assertion == common.FaultOnce {
			snapshot, err := hccn.GetUBPortsDownSnapshot(logicID)
			if err != nil {
				hwlog.RunLog.Errorf("logicID(%d) GetUBPortsDownSnapshot failed, err: %v", logicID, err)
				continue
			}
			if snapshot.BondingDownCnt == common.PortNoDownCount {
				return
			}
			preciseFaultMap, ok := common.ParameterPlaneDownProtsNumToPreciseFaultCodeMap[ParamOption.RealCardType]
			if !ok {
				hwlog.RunLog.Errorf("not found preciseFaultMap for device type: %s", ParamOption.RealCardType)
				continue
			}
			preciseFaultCode, ok := preciseFaultMap[snapshot.BondingDownCnt]
			if !ok {
				hwlog.RunLog.Errorf("not found preciseFaultCode for bondingDownCnt: %d", snapshot.BondingDownCnt)
				continue
			}
			tmpFaultInfo := faultInfo
			tmpFaultInfo.EventID = preciseFaultCode
			updateDeviceFaultTimeMap(device, tmpFaultInfo, true)
			device.NetworkFaultCodes = append(device.NetworkFaultCodes, preciseFaultCode)
			hwlog.RunLog.Infof("parameter plane fault code occur, logicID: %d, hex code: %v, "+
				"assertion: %d, alarmRaisedTime: %d", logicID, FormatFaultCodeHex(preciseFaultCode),
				faultInfo.Assertion, faultInfo.AlarmRaisedTime)
			updateDeviceFaultTimeMap(device, faultInfo, true)
			device.NetworkFaultCodes = append(device.NetworkFaultCodes, faultInfo.EventID)
		}
	}
}

func a950HyperPlaneFaultRecover(logicID int32, hyperPlaneFaultInfos []common.DevFaultInfo, device *NpuDevice) {
	hyperPlaneFaultRecover(logicID, hyperPlaneFaultInfos, device, func(id int32) (int, error) {
		snapshot, err := hccn.GetUBPortsDownSnapshot(id)
		if err != nil {
			hwlog.RunLog.Errorf("logicID(%d) GetUBPortsDownSnapshot failed, err: %v", id, err)
			return 0, err
		}
		return snapshot.UBDownCnt, nil
	})
}

// hyperPlaneFaultRecover handles the hyper plane fault recover and once events using the given
// device-specific down-port counter. A5 and A6 share the same logic, only the port counter differs.
func hyperPlaneFaultRecover(logicID int32, hyperPlaneFaultInfos []common.DevFaultInfo,
	device *NpuDevice, getDownPortCnt func(int32) (int, error)) {
	for _, faultInfo := range hyperPlaneFaultInfos {
		if faultInfo.Assertion == common.FaultOnce {
			recoverFaultMap[logicID] = append(recoverFaultMap[logicID], faultInfo.EventID)
			continue
		}
		if faultInfo.Assertion != common.FaultRecover {
			continue
		}
		downCnt, err := getDownPortCnt(logicID)
		if err != nil {
			continue
		}
		handleHyperPlaneFaultRecover(logicID, device, faultInfo)
		if downCnt != common.PortNoDownCount {
			// During fault recovery the UB ports may come up at different times. Anchor the
			// report window at the first recovery and only re-occur the original fault code
			// here, the UB separate fault is reported after UBSeparateFaultReportWindow expires.
			if ubFaultRecoverTime == 0 {
				ubFaultRecoverTime = time.Now().Unix()
				hwlog.RunLog.Infof("UB ports still down after hyper plane fault recover, device: %d, "+
					"UB separate fault report is delayed for %d seconds", logicID,
					UBSeparateFaultReportWindow)
			}
			updateDeviceFaultTimeMap(device, faultInfo, true)
			device.FaultCodes = append(device.FaultCodes, faultInfo.EventID)
		}
	}
}

// handleHyperPlaneFaultRecover caches a recover event when the original fault code has not yet been
// recorded, or clears the corresponding precise fault codes for the A950 and A960 hyper plane.
func handleHyperPlaneFaultRecover(logicID int32, device *NpuDevice, faultInfo common.DevFaultInfo) {
	if Int64Tool.Index(device.FaultCodes, faultInfo.EventID) == -1 {
		recoverFaultMap[logicID] = append(recoverFaultMap[logicID], faultInfo.EventID)
	} else {
		preciseFaultCodesSet, ok := UBPreciseFaultCodesMap[faultInfo.EventID]
		if !ok {
			hwlog.RunLog.Errorf("logicID(%d) UBPreciseFaultCodesMap not found preciseFaultCode(%x)",
				logicID, faultInfo.EventID)
			return
		}
		for preciseFaultCode := range preciseFaultCodesSet {
			if Int64Tool.Contains(device.FaultCodes, preciseFaultCode) {
				tmpFaultInfo := faultInfo
				tmpFaultInfo.EventID = preciseFaultCode
				updateDeviceFaultTimeMap(device, tmpFaultInfo, false)
				device.FaultCodes = Int64Tool.Remove(device.FaultCodes, preciseFaultCode)
			}
		}
	}
}

func a950HyperPlaneFaultOccur(hyperPlaneFaultInfos []common.DevFaultInfo, device *NpuDevice) {
	for _, faultInfo := range hyperPlaneFaultInfos {
		if faultInfo.Assertion == common.FaultOccur || faultInfo.Assertion == common.FaultOnce {
			updateDeviceFaultTimeMap(device, faultInfo, true)
			device.FaultCodes = append(device.FaultCodes, faultInfo.EventID)
		}
	}
}

// isCardDrop reports whether the device is in the card drop state, in which its UB (hyper plane)
// port status can not be queried. The drop card fault code is kept in the fault code list until the
// fault recovers, while the CardDrop flag is rebuilt every cycle, so both of them are checked here.
func isCardDrop(device *NpuDevice) bool {
	return device.CardDrop || Int64Tool.Contains(device.FaultCodes, CardDropFaultCode)
}

// hyperPlaneFaultChecks provides additional checks for card types that need port confirmation.
var hyperPlaneFaultChecks = map[string]func(*NpuDevice) bool{
	Ascend960: hasHyperPlanePortDown,
}

// hasHyperPlanePortDown confirms a hyper plane port is down because UBG ports share the fault code.
func hasHyperPlanePortDown(device *NpuDevice) bool {
	ubDownCnt, _, err := getUBPortDownCounts(device.LogicID)
	return err == nil && ubDownCnt != common.PortNoDownCount
}

// isHyperPlaneOverallFault requires at least one reportable device and the UB port down code
// on every reportable device. Dropped devices cannot report their port status.
func isHyperPlaneOverallFault(devices []*NpuDevice) bool {
	reportable := false
	check := hyperPlaneFaultChecks[ParamOption.RealCardType]
	for _, device := range devices {
		if device == nil {
			continue
		}
		if isCardDrop(device) {
			hwlog.RunLog.Infof("device %d is dropped or resetting, excluded from the overall judgment",
				device.LogicID)
			continue
		}
		if !Int64Tool.Contains(device.FaultCodes, UBPortDownCode) {
			return false
		}
		if check != nil && !check(device) {
			return false
		}
		reportable = true
	}
	return reportable
}

// downgradeUBSeparateFaultToSubHealth downgrades the UB separate fault of all devices to the sub
// heal fault when the switch side is broken. It is shared by the A5 and A960 overall judgements.
func downgradeUBSeparateFaultToSubHealth(devices []*NpuDevice) {
	// all ports down on all devices means a switch fault, which starts a new fault episode,
	// reset the recover window here
	ubFaultRecoverTime = 0
	hwlog.RunLog.Debug("all devices have UB ports down, reset recover window")
	curTime := time.Now().Unix()
	for _, device := range devices {
		if Int64Tool.Contains(device.FaultCodes, UBSeparateFaultCode) {
			device.FaultCodes = Int64Tool.Remove(device.FaultCodes, UBSeparateFaultCode)
			tmpFaultInfo := common.DevFaultInfo{
				EventID:         UBSeparateFaultCode,
				LogicID:         device.LogicID,
				Assertion:       common.FaultRecover,
				AlarmRaisedTime: curTime,
			}
			updateDeviceFaultTimeMap(device, tmpFaultInfo, false)
		}
		// the sub heal fault code is written only to the devices that are in the UB port down
		// state: its only recovery path is the recover event of the UB port down fault code, so
		// a device without it would keep the sub heal fault code forever and could never be
		// promoted to the separate fault later
		if !Int64Tool.Contains(device.FaultCodes, UBPortDownCode) {
			continue
		}
		if !Int64Tool.Contains(device.FaultCodes, UBSubHealFaultCode) {
			tmpFaultInfo := common.DevFaultInfo{
				EventID:         UBSubHealFaultCode,
				LogicID:         device.LogicID,
				Assertion:       common.FaultOccur,
				AlarmRaisedTime: curTime,
			}
			updateDeviceFaultTimeMap(device, tmpFaultInfo, true)
			hwlog.RunLog.Infof("generate UB sub heal fault, devFaultInfo: %#v, hex code: %v",
				tmpFaultInfo, FormatFaultCodeHex(tmpFaultInfo.EventID))
			device.FaultCodes = append(device.FaultCodes, UBSubHealFaultCode)
		}
	}
}

func a950HyperPlaneNewOverallFaultModify(devices []*NpuDevice) {
	// a device in card drop state can not report its UB port status, it must not deny the overall
	// judgment, otherwise the other devices would be separated on a single device reset
	if isHyperPlaneOverallFault(devices) {
		downgradeUBSeparateFaultToSubHealth(devices)
		return
	}
	delayReportUBSeparateFault(devices)
}

// delayReportUBSeparateFault promotes the confirmed UB port down fault (8603) to the UB
// separate fault (1002), delayed by one cycle per device and blocked while the node is
// still in the fault recover window. Clears the window when no port down fault remains.
func delayReportUBSeparateFault(devices []*NpuDevice) {
	anyPortDown := false
	for _, device := range devices {
		if !Int64Tool.Contains(device.FaultCodes, UBPortDownCode) {
			// clear the confirm flag when the fault is recovered,
			// so a re-occurred fault is also delayed by one cycle before promotion
			if _, ok := ubPortDownConfirmedMap[device.LogicID]; ok {
				delete(ubPortDownConfirmedMap, device.LogicID)
			}
			continue
		}
		anyPortDown = true
		if Int64Tool.Contains(device.FaultCodes, UBSeparateFaultCode) ||
			Int64Tool.Contains(device.FaultCodes, UBSubHealFaultCode) {
			continue
		}
		if !ubPortDownConfirmedMap[device.LogicID] {
			ubPortDownConfirmedMap[device.LogicID] = true
			hwlog.RunLog.Infof("delay UB separate fault for device: %d", device.LogicID)
			continue
		}
		if inUBSeparateFaultReportWindow() {
			hwlog.RunLog.Infof("trigger recover window for device: %d, suppress %d",
				device.LogicID, UBSeparateFaultCode)
			continue
		}
		faultTime := device.FaultTimeMap[UBPortDownCode]
		tmpFaultInfo := common.DevFaultInfo{
			EventID:         UBSeparateFaultCode,
			LogicID:         device.LogicID,
			Assertion:       common.FaultOccur,
			AlarmRaisedTime: faultTime,
		}
		updateDeviceFaultTimeMap(device, tmpFaultInfo, true)
		hwlog.RunLog.Infof("generate UB separate fault, devFaultInfo: %#v, hex code: %v",
			tmpFaultInfo, FormatFaultCodeHex(tmpFaultInfo.EventID))
		device.FaultCodes = append(device.FaultCodes, UBSeparateFaultCode)
	}
	// the fault recover window covers the recovery of all cards and all ports,
	// clear it only when no UB port down fault remains on any device
	if !anyPortDown {
		ubFaultRecoverTime = 0
		hwlog.RunLog.Debug("all devices recover, reset recover window")
	}
}

// inUBSeparateFaultReportWindow checks whether the node is still in the report window started
// at the hyper plane fault recovery. When the fault is recovering, the UB ports may come up at
// different times, so the separate fault is reported only after the window expires. The window
// is shared by all devices because it covers the recovery of all cards and all ports.
func inUBSeparateFaultReportWindow() bool {
	if ubFaultRecoverTime == 0 {
		return false
	}
	if time.Now().Unix()-ubFaultRecoverTime < UBSeparateFaultReportWindow {
		hwlog.RunLog.Debugf("node is in the UB separate fault report window after fault "+
			"recovery, recover time: %d", ubFaultRecoverTime)
		return true
	}
	return false
}

// appendNetworkPreciseFaultCode adds a precise fault code into NetworkFaultCodes and records its occur time.
//
// UBG faults belong to the parameter plane, the same plane as the A5 UBOE faults, so both card
// types report them through NetworkFaultCodes. Keeping the write position identical to A5
// makes the level mapping and the CM output consistent.
func appendNetworkPreciseFaultCode(device *NpuDevice, faultInfo common.DevFaultInfo, faultCode int64) {
	tmpFaultInfo := faultInfo
	tmpFaultInfo.EventID = faultCode
	updateDeviceFaultTimeMap(device, tmpFaultInfo, true)
	device.NetworkFaultCodes = append(device.NetworkFaultCodes, faultCode)
}

// clearA960ParameterPlanePreciseFaultCodes removes the UBG precise codes from NetworkFaultCodes,
// the original code stays in place.
func clearA960ParameterPlanePreciseFaultCodes(device *NpuDevice) {
	for _, code := range []int64{UBGPreSeparateFaultCode, UBGSubHealFaultCode} {
		if !Int64Tool.Contains(device.NetworkFaultCodes, code) {
			continue
		}
		device.NetworkFaultCodes = Int64Tool.Remove(device.NetworkFaultCodes, code)
		tmpFaultInfo := common.DevFaultInfo{EventID: code, LogicID: device.LogicID}
		updateDeviceFaultTimeMap(device, tmpFaultInfo, false)
	}
}

// clearA960ParameterPlaneFaultCodes removes the UBG precise codes and the original code from
// NetworkFaultCodes.
func clearA960ParameterPlaneFaultCodes(device *NpuDevice, eventID int64) {
	for _, code := range []int64{UBGPreSeparateFaultCode, UBGSubHealFaultCode, eventID} {
		if !Int64Tool.Contains(device.NetworkFaultCodes, code) {
			continue
		}
		device.NetworkFaultCodes = Int64Tool.Remove(device.NetworkFaultCodes, code)
		tmpFaultInfo := common.DevFaultInfo{EventID: code, LogicID: device.LogicID}
		updateDeviceFaultTimeMap(device, tmpFaultInfo, false)
	}
}

// a960HyperPlaneFaultOccur records the UB port down fault code in the chip field for the hyper plane.
// The UBG ports report the same code, but they are split away before the event reaches here.
func a960HyperPlaneFaultOccur(hyperPlaneFaultInfos []common.DevFaultInfo, device *NpuDevice) {
	for _, faultInfo := range hyperPlaneFaultInfos {
		if faultInfo.Assertion != common.FaultOccur && faultInfo.Assertion != common.FaultOnce {
			continue
		}
		updateDeviceFaultTimeMap(device, faultInfo, true)
		if !Int64Tool.Contains(device.FaultCodes, faultInfo.EventID) {
			device.FaultCodes = append(device.FaultCodes, faultInfo.EventID)
		}
	}
}

// a960HyperPlaneFaultRecover handles the recover event of the hyper plane ports of the A960 series
// in UBG networking. Only the non-UBG ports are counted, so the UBG ports do not keep the hyper
// plane fault or open the recover window.
func a960HyperPlaneFaultRecover(logicID int32, hyperPlaneFaultInfos []common.DevFaultInfo,
	device *NpuDevice) {
	hyperPlaneFaultRecover(logicID, hyperPlaneFaultInfos, device, func(id int32) (int, error) {
		ubDownCnt, _, err := getUBPortDownCounts(id)
		if err != nil {
			SetDeviceInit(id)
		}
		return ubDownCnt, err
	})
}

// a960UBGParameterPlaneFaultOccur handles the UB port down fault of the UBG parameter plane. The
// precise code is reported immediately on occur, the same as the UBOE parameter plane of the A5
// and A960 series, and the original code is stored in the network field. The level follows the
// UBG ports that are down: the pre separate code when every configured UBG port is down, or the
// sub healthy code when only some of them are down. A failed port query skips the reporting and
// marks the device for re-synchronisation, so that the mending generates the event again later.
func a960UBGParameterPlaneFaultOccur(logicID int32, parameterPlaneFaultInfos []common.DevFaultInfo,
	device *NpuDevice) {
	for _, faultInfo := range parameterPlaneFaultInfos {
		if faultInfo.Assertion != common.FaultOccur && faultInfo.Assertion != common.FaultOnce {
			continue
		}
		if faultInfo.EventID != UBPortDownCode {
			continue
		}
		_, ubgDownCnt, err := getUBPortDownCounts(logicID)
		if err != nil {
			SetDeviceInit(logicID)
			continue
		}
		if ubgDownCnt == common.PortNoDownCount {
			continue
		}
		updateDeviceFaultTimeMap(device, faultInfo, true)
		if !Int64Tool.Contains(device.NetworkFaultCodes, faultInfo.EventID) {
			device.NetworkFaultCodes = append(device.NetworkFaultCodes, faultInfo.EventID)
		}
		reportA960ParameterPlanePreciseFault(device, faultInfo, ubgDownCnt)
	}
}

// a960UBGParameterPlaneFaultRecover handles the recover event of the UBG ports. The ports may come up
// at different times, so the ports are queried first: the UBG codes are cleared only when every UBG
// port is up, otherwise the level follows the ports that are still down. A failed query keeps the
// codes and schedules a retry. There is no recover window for UBG ports. The last down counts of both
// planes have already been recorded by the event split before dispatch, so only the UBG count is
// needed here.
func a960UBGParameterPlaneFaultRecover(logicID int32, parameterPlaneFaultInfos []common.DevFaultInfo,
	device *NpuDevice) {
	for _, faultInfo := range parameterPlaneFaultInfos {
		if faultInfo.Assertion == common.FaultOnce && faultInfo.EventID == UBPortDownCode {
			recoverNetworkFaultMap[logicID] = append(recoverNetworkFaultMap[logicID], faultInfo.EventID)
			continue
		}
		// the UBG ports report the UB port down fault code, the other codes delivered to the
		// parameter plane entry are not related to them
		if faultInfo.Assertion != common.FaultRecover || faultInfo.EventID != UBPortDownCode {
			continue
		}
		_, ubgDownCnt, err := getUBPortDownCounts(logicID)
		if err != nil {
			SetDeviceInit(logicID)
			continue
		}
		reportA960ParameterPlanePreciseFault(device, faultInfo, ubgDownCnt)
	}
}

// hasA960HyperPlaneFault reports whether the device holds a hyper plane fault state.
func hasA960HyperPlaneFault(device *NpuDevice) bool {
	return Int64Tool.Contains(device.FaultCodes, UBPortDownCode) ||
		Int64Tool.Contains(device.FaultCodes, UBSeparateFaultCode) ||
		Int64Tool.Contains(device.FaultCodes, UBSubHealFaultCode)
}

// hasA960ParameterPlaneFault reports whether the device holds a UBG fault state.
func hasA960ParameterPlaneFault(device *NpuDevice) bool {
	return Int64Tool.Contains(device.NetworkFaultCodes, UBPortDownCode) ||
		hasUBGParameterPlaneCode(device)
}

// hasUBGParameterPlaneCode reports whether the device holds a UBG precise code.
func hasUBGParameterPlaneCode(device *NpuDevice) bool {
	return Int64Tool.Contains(device.NetworkFaultCodes, UBGPreSeparateFaultCode) ||
		Int64Tool.Contains(device.NetworkFaultCodes, UBGSubHealFaultCode)
}

// HandleA960UBPortFaultEvents splits the UB port down fault events of the A960 series in UBG
// networking by the port position: the events of the non-UBG ports are delivered to the hyper plane
// entry and the events of the UBG ports are delivered to the parameter plane entry, so each plane
// maintains its own original code and state. The other fault events are returned unchanged for the
// normal classification.
func HandleA960UBPortFaultEvents(logicID int32, faultInfos []common.DevFaultInfo,
	device *NpuDevice) []common.DevFaultInfo {
	if device == nil || !IsA960UBGScenario() {
		return faultInfos
	}
	remaining := make([]common.DevFaultInfo, 0, len(faultInfos))
	ubPortEvents := make([]common.DevFaultInfo, 0, len(faultInfos))
	for _, faultInfo := range faultInfos {
		if faultInfo.EventID == UBPortDownCode {
			ubPortEvents = append(ubPortEvents, faultInfo)
			continue
		}
		remaining = append(remaining, faultInfo)
	}
	if len(ubPortEvents) == 0 {
		return faultInfos
	}
	ubEvents, ubgEvents := classifyA960UBPortFaultEvents(logicID, ubPortEvents, device)
	if len(ubEvents) > 0 {
		SetHyperPlaneNewFaultAndCacheOnceRecoverFault(logicID, ubEvents, device)
	}
	if len(ubgEvents) > 0 {
		SetNetworkNewFaultAndCacheOnceRecoverFault(logicID, ubgEvents, device)
	}
	return remaining
}

func classifyA960UBPortFaultEvents(logicID int32, ubPortEvents []common.DevFaultInfo,
	device *NpuDevice) ([]common.DevFaultInfo, []common.DevFaultInfo) {
	ubDownCnt, ubgDownCnt, err := getUBPortDownCounts(logicID)
	if err != nil {
		// Retry through fault reconciliation when the ports cannot be classified.
		SetDeviceInit(logicID)
		return nil, nil
	}
	current := a960PortDownCounts{
		ubDownCnt:  ubDownCnt,
		ubgDownCnt: ubgDownCnt,
	}
	ubRecover, ubgRecover := getA960PortRecoverFlags(logicID, device, current)
	ubEvents := make([]common.DevFaultInfo, 0, len(ubPortEvents))
	ubgEvents := make([]common.DevFaultInfo, 0, len(ubPortEvents))
	for _, faultInfo := range ubPortEvents {
		switch faultInfo.Assertion {
		case common.FaultOccur, common.FaultOnce:
			if ubDownCnt != common.PortNoDownCount {
				ubEvents = append(ubEvents, faultInfo)
			}
			if ubgDownCnt != common.PortNoDownCount {
				ubgEvents = append(ubgEvents, faultInfo)
			}
		case common.FaultRecover:
			if ubRecover {
				ubEvents = append(ubEvents, faultInfo)
			}
			if ubgRecover {
				ubgEvents = append(ubgEvents, faultInfo)
			}
		}
	}
	a960LastPortDownCounts[logicID] = current
	return ubEvents, ubgEvents
}

// getA960PortRecoverFlags determines which planes should receive recovery events in this batch.
func getA960PortRecoverFlags(logicID int32, device *NpuDevice, current a960PortDownCounts) (bool, bool) {
	last, hasLast := a960LastPortDownCounts[logicID]
	// Clear a remaining fault even if an earlier event already recorded zero down ports.
	ubRecover := current.ubDownCnt == common.PortNoDownCount && hasA960HyperPlaneFault(device)
	ubgRecover := current.ubgDownCnt == common.PortNoDownCount && hasA960ParameterPlaneFault(device)
	if hasLast {
		ubRecover = ubRecover || current.ubDownCnt < last.ubDownCnt
		ubgRecover = ubgRecover || current.ubgDownCnt < last.ubgDownCnt
	}
	return ubRecover, ubgRecover
}

// MendA960HyperPlaneFaultEvents generates the UB port down fault events of the hyper plane by
// comparing the original code stored in the chip field with the hyper plane port state. In UBG
// networking the UBG ports report the same fault code as the hyper plane ports, so only the non-UBG
// ports are counted here. The UBG plane is mended by MendA960UBGParamPlaneFaultEvents.
func MendA960HyperPlaneFaultEvents(device *NpuDevice) {
	if device == nil || !IsA960UBGScenario() || isCardDrop(device) {
		return
	}
	ubDownCnt, _, err := getUBPortDownCounts(device.LogicID)
	if err != nil {
		return
	}
	raw := Int64Tool.Contains(device.FaultCodes, UBPortDownCode)
	saveChangedUBPortDownEvent(device, ubDownCnt, raw, "hyper plane")
}

// MendA960UBGParamPlaneFaultEvents mends the UBG parameter plane by comparing the original code stored
// in the network field and the precise code with the UBG port state. In UBG networking the UBG
// ports report the same fault code as the hyper plane ports, so only the UBG ports are counted
// here. The hyper plane is mended by MendA960HyperPlaneFaultEvents.
func MendA960UBGParamPlaneFaultEvents(device *NpuDevice) {
	if device == nil || isCardDrop(device) {
		return
	}
	_, ubgDownCnt, err := getUBPortDownCounts(device.LogicID)
	if err != nil {
		return
	}
	raw := Int64Tool.Contains(device.NetworkFaultCodes, UBPortDownCode)
	hasDownPort := ubgDownCnt != common.PortNoDownCount
	if raw != hasDownPort {
		saveChangedUBPortDownEvent(device, ubgDownCnt, raw, "UBG parameter plane")
		return
	}
	if !hasDownPort {
		// A FaultOnce event may leave a precise code after its original code is removed.
		if hasUBGParameterPlaneCode(device) {
			clearA960ParameterPlaneFaultCodes(device, UBPortDownCode)
		}
		return
	}
	// Correct the precise fault level if a recover event was lost.
	faultInfo := common.DevFaultInfo{
		EventID: UBPortDownCode,
		LogicID: device.LogicID,
	}
	reportA960ParameterPlanePreciseFault(device, faultInfo, ubgDownCnt)
}

// saveChangedUBPortDownEvent generates the UB port down fault occur or recover event of one plane when
// the stored original code does not match the current port state.
func saveChangedUBPortDownEvent(device *NpuDevice, downCnt int, raw bool, plane string) {
	oldCodes := make([]int64, 0, 1)
	newCodes := make([]int64, 0, 1)
	if raw {
		oldCodes = append(oldCodes, UBPortDownCode)
	}
	if downCnt != common.PortNoDownCount {
		newCodes = append(newCodes, UBPortDownCode)
	}
	events := GetChangedDevFaultInfo(device, oldCodes, newCodes)
	for _, event := range events {
		hwlog.RunLog.Infof("device %d generate UB port down fault event %v based on the %s port state",
			device.PhyID, event, plane)
		DoSaveDevFaultInfo(event, false)
	}
}

// a960HyperPlaneNewOverallFaultModify handles the whole node re-judgement of A960 series.
func a960HyperPlaneNewOverallFaultModify(devices []*NpuDevice) {
	if isHyperPlaneOverallFault(devices) {
		downgradeUBSeparateFaultToSubHealth(devices)
	}
	// the hyper plane delay is shared with the A5 series: the UBG parameter plane reports its
	// precise code on occur and is corrected by the mending, independently of this judgement
	delayReportUBSeparateFault(devices)
}

// reportA960ParameterPlanePreciseFault makes the UBG precise code of the device match the number
// of the UBG ports that are down: the pre separate code when every configured UBG port is down, or
// the sub healthy code when only some of them are down. The level follows the ports that are still
// down, so the outdated code is replaced when the level changed, and nothing is written when the
// code already matches. The judgement does not depend on the switch fault.
func reportA960ParameterPlanePreciseFault(device *NpuDevice, faultInfo common.DevFaultInfo,
	ubgDownCnt int) {
	if ubgDownCnt == common.PortNoDownCount {
		// the UBG ports are all up, the codes and the original code are dropped here as well in
		// case the recover event was lost or the recover step failed to query the ports
		clearA960ParameterPlaneFaultCodes(device, UBPortDownCode)
		return
	}
	// the precise code keeps the occur time of the original fault
	faultInfo.AlarmRaisedTime = device.FaultTimeMap[UBPortDownCode]
	preciseFaultCode := UBGSubHealFaultCode
	if ubgDownCnt == getTotalUBGPortCount() {
		preciseFaultCode = UBGPreSeparateFaultCode
	}
	if Int64Tool.Contains(device.NetworkFaultCodes, preciseFaultCode) {
		return
	}
	// the level changed, the outdated precise code is dropped before the new one is written, the
	// original code stays in place
	clearA960ParameterPlanePreciseFaultCodes(device)
	appendNetworkPreciseFaultCode(device, faultInfo, preciseFaultCode)
	hwlog.RunLog.Infof("generate UBG precise fault, device: %d, hex code: %v", device.LogicID,
		FormatFaultCodeHex(preciseFaultCode))
}

// DelOnceRecoverFault delete func 'cacheAfterDelFaultCode' record fault code and network fault code in the end of cycle
func DelOnceRecoverFault(groupDevice map[string][]*NpuDevice) {
	for _, devices := range groupDevice {
		for _, device := range devices {
			recoverFaults := recoverFaultMap[device.LogicID]
			for _, recoverFault := range recoverFaults {
				device.FaultCodes = Int64Tool.Remove(device.FaultCodes, recoverFault)
				delOnceRecoverFaultTime(device, recoverFault)
			}
			setAlarmRaisedTime(device)

			recoverNetworkFaults := recoverNetworkFaultMap[device.LogicID]
			for _, recoverNetworkFault := range recoverNetworkFaults {
				device.NetworkFaultCodes = Int64Tool.Remove(device.NetworkFaultCodes, recoverNetworkFault)
				delOnceRecoverFaultTime(device, recoverNetworkFault)
			}
			setNetworkAlarmRaisedTime(device)
		}
	}
	recoverFaultMap = make(map[int32][]int64, GeneralMapSize)
	recoverNetworkFaultMap = make(map[int32][]int64, GeneralMapSize)
}

func delOnceRecoverFaultTime(device *NpuDevice, eventId int64) {
	hexFaultCode := strings.ToUpper(FormatFaultCodeHex(eventId))
	hwlog.RunLog.Debugf("delete fault %s with time: %d", hexFaultCode, device.FaultTimeMap[eventId])
	delete(device.FaultTimeMap, eventId)
}

// DelOnceFrequencyFault clear all the fault occurrence time in cache when frequency
// fault detected at the end of each cycle
func DelOnceFrequencyFault() {
	type clearResult struct {
		logicId int32
		eventId string
		cleared bool
	}
	var results []clearResult

	func() {
		faultFrequencyMapLock.Lock()
		defer faultFrequencyMapLock.Unlock()
		for logicId, eventIds := range recoverFaultFrequencyMap {
			for eventId := range eventIds {
				frequencyCache, ok := faultFrequencyMap[eventId]
				if !ok {
					results = append(results, clearResult{eventId: eventId})
					continue
				}
				frequencyCache.Frequency[logicId] = make([]int64, 0, frequencyCache.Times)
				results = append(results, clearResult{logicId: logicId, cleared: true})
			}
		}
		recoverFaultFrequencyMap = make(map[int32]sets.String, GeneralMapSize)
	}()

	for _, result := range results {
		if !result.cleared {
			hwlog.RunLog.Warnf("eventId %v is not exist in faultFrequencyMap", result.eventId)
			continue
		}
		hwlog.RunLog.Infof("logic id %v frequency cache is successfully cleared", result.logicId)
	}
}

// DoSaveDevFaultInfo according to assertion whether delay 1s to save dev fault info
func DoSaveDevFaultInfo(devFaultInfo common.DevFaultInfo, enableDelay bool) {
	if !limiter.Allow() {
		hwlog.RunLog.Warnf("fault callback rate limit overflowed, current fault: %#v will be discard", devFaultInfo)
		hwlog.RunLog.Warnf("will set current device: %v into init status", devFaultInfo.LogicID)
		SetDeviceInit(devFaultInfo.LogicID)
		return
	}
	defer func() {
		TriggerUpdate("A fault has occurred")
	}()
	hwlog.RunLog.Infof("receive devFaultInfo: %#v, hex code: %v", devFaultInfo,
		FormatFaultCodeHex(devFaultInfo.EventID))
	if devFaultInfo.EventID == 0 {
		return
	}
	if devFaultInfo.EventID == ResetFinishFaultCode {
		SetDeviceInit(devFaultInfo.LogicID)
		return
	}
	faultSeverityMapLock.Lock()
	faultSeverityMap[devFaultInfo.EventID] = devFaultInfo.Severity
	faultSeverityMapLock.Unlock()
	if devFaultInfo.Assertion == common.FaultRecover && enableDelay {
		hwlog.RunLog.Debugf("save recover fault info should delay 1s")
		time.Sleep(time.Second)
	}
	devFaultInfoMapLock.Lock()
	devFaultInfoMap[devFaultInfo.LogicID] = append(devFaultInfoMap[devFaultInfo.LogicID], devFaultInfo)
	devFaultInfoMapLock.Unlock()
}

// SaveDevFaultInfo save device fault info , subscribe interface call back function
func SaveDevFaultInfo(devFaultInfo common.DevFaultInfo) {
	// dcmi subscribe fault recover msg  is not synchronized with the fault code query result from dcmi
	go DoSaveDevFaultInfo(devFaultInfo, true)
}

// GetAndCleanFaultInfo get device fault info and clean cache
func GetAndCleanFaultInfo() map[int32][]common.DevFaultInfo {
	if len(devFaultInfoMap) == 0 {
		return map[int32][]common.DevFaultInfo{}
	}
	devFaultInfoMapLock.Lock()
	oldDevFaultInfoMap := devFaultInfoMap
	devFaultInfoMap = make(map[int32][]common.DevFaultInfo, GeneralMapSize)
	devFaultInfoMapLock.Unlock()
	return oldDevFaultInfoMap
}

// SaveManuallyFaultInfo save manually fault info into manuallySeparateNpuMap
func SaveManuallyFaultInfo(logicID int32) {
	if logicID < MinLogicID || logicID > MaxLogicID {
		hwlog.RunLog.Warnf("logic id %d is not valid, logic id must be in [0, 15]", logicID)
		return
	}
	manFaultInfo := ManuallyFaultInfo{
		LogicID:     logicID,
		FirstHandle: true,
		RecordTime:  time.Now().UnixMilli(),
	}
	manuallySeparateNpuMapLock.Lock()
	defer manuallySeparateNpuMapLock.Unlock()
	manuallySeparateNpuMap[logicID] = manFaultInfo
	hwlog.RunLog.Debugf("received manually fault info, manually separate npu logic id: %d, first handle: %v, "+
		"manually separate device cache is: %v", manFaultInfo.LogicID, manFaultInfo.FirstHandle, manuallySeparateNpuMap)
}

// QueryManuallyFaultInfoByLogicID query manually fault info based on logic id from manuallySeparateNpuMap
func QueryManuallyFaultInfoByLogicID(logicID int32) bool {
	if logicID < MinLogicID || logicID > MaxLogicID {
		hwlog.RunLog.Warnf("logic id %d is invalid, logic id must be in [0, 15]", logicID)
		return false
	}

	manuallySeparateNpuMapLock.Lock()
	_, ok := manuallySeparateNpuMap[logicID]
	manuallySeparateNpuMapLock.Unlock()
	return ok
}

// QueryManuallyFaultNPULogicIDsByHandleStatus query manually fault npu logic ids
// based on handle status from manuallySeparateNpuMap
func QueryManuallyFaultNPULogicIDsByHandleStatus(handleStatus string) []int32 {
	logicIDs := make([]int32, 0, GeneralMapSize)
	if handleStatus != ManuallySeparateNpuFirstHandle && handleStatus != ManuallySeparateNpuHandled &&
		handleStatus != ManuallySeparateNpuAll {
		hwlog.RunLog.Warnf("manually fault npu handle status %v is invalid, it must be in [%v,%v,%v]", handleStatus,
			ManuallySeparateNpuFirstHandle, ManuallySeparateNpuHandled, ManuallySeparateNpuAll)
		return logicIDs
	}

	manuallySeparateNpuMapLock.Lock()
	defer manuallySeparateNpuMapLock.Unlock()

	switch {
	case handleStatus == ManuallySeparateNpuFirstHandle:
		for _, manuallySeparateNpu := range manuallySeparateNpuMap {
			if manuallySeparateNpu.FirstHandle {
				logicIDs = append(logicIDs, manuallySeparateNpu.LogicID)
			}
		}
		break
	case handleStatus == ManuallySeparateNpuHandled:
		for _, manuallySeparateNpu := range manuallySeparateNpuMap {
			if !manuallySeparateNpu.FirstHandle {
				logicIDs = append(logicIDs, manuallySeparateNpu.LogicID)
			}
		}
		break
	default:
		for _, manuallySeparateNpu := range manuallySeparateNpuMap {
			logicIDs = append(logicIDs, manuallySeparateNpu.LogicID)
		}
	}

	return logicIDs
}

// SetManuallyFaultNPUHandled set manually fault NPU handled
func SetManuallyFaultNPUHandled() {
	manuallySeparateNpuMapLock.Lock()
	defer manuallySeparateNpuMapLock.Unlock()

	for logicId, manuallyFaultInfo := range manuallySeparateNpuMap {
		manuallyFaultInfo.FirstHandle = false
		manuallySeparateNpuMap[logicId] = manuallyFaultInfo
	}
}

// DeleteManuallyFaultInfo delete manually fault info from manuallySeparateNpuMap
func DeleteManuallyFaultInfo(logicID int32) {
	if logicID < MinLogicID || logicID > MaxLogicID {
		hwlog.RunLog.Warnf("logic id %d not valid, must be in [0, 15]", logicID)
		return
	}

	manuallySeparateNpuMapLock.Lock()
	defer manuallySeparateNpuMapLock.Unlock()

	if deleteManuallySeparateFaultInfo, ok := manuallySeparateNpuMap[logicID]; ok {
		delete(manuallySeparateNpuMap, logicID)
		hwlog.RunLog.Infof("device logic id %v, manually fault info %v has been removed, manually separate device "+
			"cache: %v", logicID, deleteManuallySeparateFaultInfo, manuallySeparateNpuMap)
	} else {
		hwlog.RunLog.Debugf("device logic id %v manually fault info not exist, no need to remove", logicID)
	}
}

// CountFaultDuration used to calculate each fault duration
func CountFaultDuration(device *NpuDevice, devFaultInfoMap map[int32][]common.DevFaultInfo) {
	if device == nil {
		return
	}
	faultDurationMapLock.Lock()
	defer faultDurationMapLock.Unlock()
	// Collect fault events from fault event queue cache to form the fault queue for duration statistics
	collectEachFaultEvent(device.LogicID, devFaultInfoMap[device.LogicID])

	for eventId, _ := range faultDurationMap {
		// Sort fault events in the fault queue in ascending order based on fault event AlarmRaisedTime
		sortFaultEventsInAscendingOrder(device.LogicID, eventId)

		// Merge consecutive fault events by fault event assertion in the fault queue
		// and clear first event according to the fault status of the current fault code
		cleanFaultQueue(device.LogicID, eventId)

		// update the fault code timeout status, fault duration time, fault recover duration time
		// and clear fault queue cache through timeout judgment and recovery judgment algorithm
		handleFaultQueue(device.LogicID, eventId)
	}
}

func collectEachFaultEvent(logicId int32, faultInfos []common.DevFaultInfo) {
	for _, faultInfo := range faultInfos {
		eventIdStr := FormatFaultCodeHex(faultInfo.EventID)
		if _, ok := faultDurationMap[eventIdStr]; !ok {
			continue
		}

		if faultDurationMap[eventIdStr].Duration == nil {
			faultDurationMap[eventIdStr].Duration = make(map[int32]FaultDurationData, GeneralMapSize)
		}

		if _, ok := faultDurationMap[eventIdStr].Duration[logicId]; !ok {
			faultDurationMap[eventIdStr].Duration[logicId] = FaultDurationData{
				FaultEventQueue: []common.DevFaultInfo{}, // Initializing the slice
			}
		}
		faultDurationData := faultDurationMap[eventIdStr].Duration[logicId]
		faultDurationData.FaultEventQueue = append(faultDurationData.FaultEventQueue, faultInfo)
		faultDurationMap[eventIdStr].Duration[logicId] = faultDurationData
	}
}

func sortFaultEventsInAscendingOrder(logicID int32, eventId string) {
	if _, ok := faultDurationMap[eventId]; !ok {
		return
	}
	if _, ok := faultDurationMap[eventId].Duration[logicID]; !ok {
		return
	}

	faultQueue := faultDurationMap[eventId].Duration[logicID].FaultEventQueue
	sort.Sort(DevFaultInfoBasedTimeAscend(faultQueue))
}

func cleanFaultQueue(logicID int32, eventId string) {
	if _, ok := faultDurationMap[eventId]; !ok {
		return
	}
	if _, ok := faultDurationMap[eventId].Duration[logicID]; !ok {
		return
	}

	faultDurationData := faultDurationMap[eventId].Duration[logicID]
	mergeContinuousElementBasedAssertion(&faultDurationData.FaultEventQueue)
	clearFirstEventBasedOnFaultStatus(&faultDurationData)
	faultDurationMap[eventId].Duration[logicID] = faultDurationData
	hwlog.RunLog.Debugf("NPU logic id: %d, %s fault timeout status: %v, fault queue after sort and merge: %v",
		logicID, eventId, faultDurationMap[eventId].Duration[logicID].TimeoutStatus,
		faultDurationMap[eventId].Duration[logicID].FaultEventQueue)
}

// mergeContinuousElementBasedAssertion merge continuous element based on assertion
func mergeContinuousElementBasedAssertion(devFaultInfo *[]common.DevFaultInfo) {
	if devFaultInfo == nil || len(*devFaultInfo) == 0 {
		return
	}

	previousEvent := (*devFaultInfo)[0]
	newDevFaultInfo := []common.DevFaultInfo{previousEvent}
	for i := 1; i < len(*devFaultInfo); i++ {
		currentEvent := (*devFaultInfo)[i]
		if currentEvent.Assertion == previousEvent.Assertion {
			continue
		}
		previousEvent = currentEvent
		newDevFaultInfo = append(newDevFaultInfo, currentEvent)
	}
	*devFaultInfo = newDevFaultInfo
}

func clearFirstEventBasedOnFaultStatus(faultDurationData *FaultDurationData) {
	// If the first fault event assertion is fault recover in fault queue when the fault status is healthy,
	// clear the first fault event
	if !faultDurationData.TimeoutStatus && len(faultDurationData.FaultEventQueue) > 0 &&
		faultDurationData.FaultEventQueue[0].Assertion == common.FaultRecover {
		faultDurationData.FaultEventQueue = faultDurationData.FaultEventQueue[1:]
	}

	// If the first fault event assertion is fault occur in fault queue when the fault status is unhealthy,
	// clear the first fault event
	if faultDurationData.TimeoutStatus && len(faultDurationData.FaultEventQueue) > 0 &&
		faultDurationData.FaultEventQueue[0].Assertion == common.FaultOccur {
		faultDurationData.FaultEventQueue = faultDurationData.FaultEventQueue[1:]
	}
}

func handleFaultQueue(logicID int32, eventId string) {
	if _, ok := faultDurationMap[eventId]; !ok {
		return
	}
	if _, ok := faultDurationMap[eventId].Duration[logicID]; !ok {
		return
	}
	faultDurationData := faultDurationMap[eventId].Duration[logicID]
	if len(faultDurationData.FaultEventQueue) == 0 {
		hwlog.RunLog.Debugf("NPU logic id: %v, %v fault queue is empty, no need to handle fault queue",
			logicID, eventId)
		return
	}

	initTimeoutStatus := faultDurationData.TimeoutStatus
	exitTag := false
	for !exitTag {
		faultDurationData = faultDurationMap[eventId].Duration[logicID]
		exitTag = timeoutOrRecoveryAlgorithm(logicID, eventId, !faultDurationData.TimeoutStatus)
	}
	faultDurationData = faultDurationMap[eventId].Duration[logicID]
	hwlog.RunLog.Debugf("NPU logic id: %v, after timeout or recovery algorithm handling, %v fault timeout "+
		"status is %v, fault duration time is %.2f seconds, fault recover duration time is %.2f seconds, "+
		"fault queue is %v", logicID, eventId, faultDurationData.TimeoutStatus,
		float64(faultDurationData.FaultDurationTime)/SecondMagnificationFloat,
		float64(faultDurationData.FaultRecoverDurationTime)/SecondMagnificationFloat,
		faultDurationData.FaultEventQueue)

	num, err := strconv.ParseInt(eventId, Hex, 0)
	if err != nil {
		hwlog.RunLog.Errorf(parseHexFailedMsg, eventId)
		return
	}
	if initTimeoutStatus == false && faultDurationData.TimeoutStatus == true {
		insertFrequencyFaultOccur(logicID, num, faultDurationData.FaultAlarmTime, ModeCombined)
	}
	if initTimeoutStatus == true && faultDurationData.TimeoutStatus == false {
		insertFrequencyFaultRecover(logicID, num, faultDurationData.FaultAlarmTime, ModeCombined)
	}

	var duration int64
	if faultDurationData.TimeoutStatus {
		duration = faultDurationData.FaultDurationTime
	} else {
		duration = faultDurationData.FaultRecoverDurationTime
	}
	if initTimeoutStatus != faultDurationData.TimeoutStatus {
		hwlog.RunLog.Infof("NPU logic id: %v, after timeout or recovery algorithm handling, %v fault timeout "+
			"status change, now fault timeout status set %v, duration time is %.2f seconds",
			logicID, eventId, faultDurationData.TimeoutStatus, float64(duration)/SecondMagnificationFloat)
	}
}

func timeoutOrRecoveryAlgorithm(logicID int32, eventId string, timeoutStatus bool) bool {
	process := getProcessInFaultDuration(timeoutStatus)
	faultQueueLen := len(faultDurationMap[eventId].Duration[logicID].FaultEventQueue)
	if faultQueueLen == 0 {
		hwlog.RunLog.Debugf("NPU logic id: %v, %v fault queue is empty, no need to do %v judgment", logicID,
			eventId, process)
		return true
	}
	var i int
	var duration int64
	timeoutThreshold := getTimeoutThreshold(eventId, timeoutStatus)
	faultTimeoutMsg := "NPU logic id: %v, in %v judgment, %v duration is %.2f seconds > %v seconds, %v fault " +
		"timeout status set %v"
	faultNotTimeoutMsg := "NPU logic id: %v, in %v judgment, %v duration is %.2f seconds <= %v seconds, %v " +
		"fault timeout status %v doesn't need to change, continue to perform %v judgment"
	for i = 0; i < faultQueueLen/halfDivisor; i++ {
		faultDurationData := faultDurationMap[eventId].Duration[logicID]
		preAlarmTime := faultDurationData.FaultEventQueue[i*halfDivisor].AlarmRaisedTime
		nextAlarmTime := faultDurationData.FaultEventQueue[i*halfDivisor+1].AlarmRaisedTime
		duration = nextAlarmTime - preAlarmTime
		if duration <= timeoutThreshold*SecondMagnification {
			continue
		}
		hwlog.RunLog.Debugf(faultTimeoutMsg, logicID, process, process, float64(duration)/SecondMagnificationFloat,
			timeoutThreshold, eventId, timeoutStatus)
		return handleTimeoutCondition(handleDurationInputPara{logicID: logicID, eventId: eventId, index: i,
			timeoutStatus: timeoutStatus, duration: duration, faultAlarmTime: preAlarmTime + timeoutThreshold*SecondMagnification})
	}
	if i*halfDivisor+1 == faultQueueLen {
		faultDurationData := faultDurationMap[eventId].Duration[logicID]
		currentHostTime := time.Now().UnixMilli()
		lastAlarmTime := faultDurationData.FaultEventQueue[i*halfDivisor].AlarmRaisedTime
		duration = currentHostTime - lastAlarmTime
		if duration <= timeoutThreshold*SecondMagnification {
			hwlog.RunLog.Debugf(faultNotTimeoutMsg, logicID, process, process, float64(duration)/
				SecondMagnificationFloat, timeoutThreshold, eventId, faultDurationData.TimeoutStatus, process)
			return handleNotTimeoutCondition(handleDurationInputPara{logicID: logicID, eventId: eventId, index: i,
				timeoutStatus: timeoutStatus, duration: duration})
		}
		hwlog.RunLog.Debugf(faultTimeoutMsg, logicID, process, process, float64(duration)/SecondMagnificationFloat,
			timeoutThreshold, eventId, timeoutStatus)
		return handleTimeoutCondition(handleDurationInputPara{logicID: logicID, eventId: eventId, index: i,
			timeoutStatus: timeoutStatus, duration: duration, faultAlarmTime: lastAlarmTime + timeoutThreshold*SecondMagnification})
	}
	if halfDivisor*i == faultQueueLen {
		hwlog.RunLog.Debugf(faultNotTimeoutMsg, logicID, process, process, float64(duration)/SecondMagnificationFloat,
			timeoutThreshold, eventId, faultDurationMap[eventId].Duration[logicID].TimeoutStatus, process)
		return handleNotTimeoutCondition(handleDurationInputPara{logicID: logicID, eventId: eventId, index: i,
			timeoutStatus: timeoutStatus, duration: duration})
	}
	return true
}

func getProcessInFaultDuration(timeoutStatus bool) string {
	if timeoutStatus {
		return TimeoutProcess
	}
	return TimeoutRecoverProcess
}

func getTimeoutThreshold(eventId string, timeoutStatus bool) int64 {
	if _, ok := faultDurationMap[eventId]; !ok {
		return MinFaultTimeout
	}

	if timeoutStatus {
		return faultDurationMap[eventId].FaultDuration.FaultTimeout
	}
	return faultDurationMap[eventId].FaultDuration.RecoverTimeout
}

func handleTimeoutCondition(inputPara handleDurationInputPara) bool {
	faultDurationData := faultDurationMap[inputPara.eventId].Duration[inputPara.logicID]
	faultDurationData.TimeoutStatus = inputPara.timeoutStatus
	faultQueueMsg := "NPU logic id: %v, %v fault queue: %v"
	if inputPara.timeoutStatus {
		faultDurationData.FaultDurationTime = inputPara.duration
		faultDurationData.FaultAlarmTime = inputPara.faultAlarmTime
		faultDurationMap[inputPara.eventId].Duration[inputPara.logicID] = faultDurationData
		hwlog.RunLog.Infof(faultQueueMsg, inputPara.logicID, inputPara.eventId, faultDurationData.FaultEventQueue)
		return true
	}
	faultDurationData.FaultRecoverDurationTime = inputPara.duration
	faultDurationData.FaultAlarmTime = inputPara.faultAlarmTime
	faultDurationData.FaultEventQueue = faultDurationData.FaultEventQueue[halfDivisor*inputPara.index+1:]
	faultDurationMap[inputPara.eventId].Duration[inputPara.logicID] = faultDurationData
	hwlog.RunLog.Infof(faultQueueMsg, inputPara.logicID, inputPara.eventId, faultDurationData.FaultEventQueue)
	return false
}

func handleNotTimeoutCondition(inputPara handleDurationInputPara) bool {
	faultDurationData := faultDurationMap[inputPara.eventId].Duration[inputPara.logicID]
	if inputPara.timeoutStatus {
		faultDurationData.FaultDurationTime = inputPara.duration
	} else {
		faultDurationData.FaultRecoverDurationTime = inputPara.duration
	}

	faultDurationData.FaultEventQueue = faultDurationData.FaultEventQueue[halfDivisor*inputPara.index:]
	faultDurationMap[inputPara.eventId].Duration[inputPara.logicID] = faultDurationData
	hwlog.RunLog.Debugf("NPU logic id: %v, %v fault queue: %v", inputPara.logicID, inputPara.eventId,
		faultDurationData.FaultEventQueue)
	return true
}

// GetFaultAssertionName get assertion name of fault code
func GetFaultAssertionName(assertion int8) string {
	switch assertion {
	case common.FaultRecover:
		return AssertionRecovery
	case common.FaultOccur:
		return AssertionOccur
	case common.FaultOnce:
		return AssertionNotice
	default:
		return ""
	}
}

// GetChangedDevFaultInfo get device changed fault info
func GetChangedDevFaultInfo(device *NpuDevice, oldErrCodes []int64, newErrCodes []int64) []common.DevFaultInfo {
	devFaultInfo := make([]common.DevFaultInfo, 0, len(newErrCodes))
	if device == nil {
		return devFaultInfo
	}
	for _, newCode := range newErrCodes {
		if Int64Tool.Index(oldErrCodes, newCode) == -1 {
			faultInfo := common.DevFaultInfo{
				EventID:         newCode,
				LogicID:         device.LogicID,
				Assertion:       common.FaultOccur,
				AlarmRaisedTime: time.Now().UnixMilli(),
			}
			devFaultInfo = append(devFaultInfo, faultInfo)
		}
	}
	for _, oldCode := range oldErrCodes {
		if Int64Tool.Index(newErrCodes, oldCode) == -1 {
			faultInfo := common.DevFaultInfo{
				EventID:         oldCode,
				LogicID:         device.LogicID,
				Assertion:       common.FaultRecover,
				AlarmRaisedTime: time.Now().UnixMilli(),
			}
			devFaultInfo = append(devFaultInfo, faultInfo)
		}
	}
	return devFaultInfo
}

// CheckErrorMessage check whether the error message contains a specific string
func CheckErrorMessage(err error, target string) bool {
	return err != nil && strings.Contains(err.Error(), target)
}

// GetTimeoutFaultLevelAndCodes get timeout fault codes with level and set fault time equal current time.
func GetTimeoutFaultLevelAndCodes(mode string, logicId int32) map[int64]FaultTimeAndLevel {
	result := make(map[int64]FaultTimeAndLevel)
	if mode != ChipFaultMode && mode != NetworkFaultMode {
		return result
	}

	faultDurationMapLock.Lock()
	defer faultDurationMapLock.Unlock()

	for eventId, faultDurationCache := range faultDurationMap {
		num, err := strconv.ParseInt(eventId, Hex, 0)
		if err != nil {
			hwlog.RunLog.Errorf(parseHexFailedMsg, eventId)
			continue
		}
		if (mode == ChipFaultMode && NetworkFaultCodes.Has(num)) ||
			(mode == NetworkFaultMode && !NetworkFaultCodes.Has(num)) {
			continue
		}

		if faultDurationCache.Duration[logicId].TimeoutStatus {
			result[num] = FaultTimeAndLevel{
				FaultTime:  faultDurationCache.Duration[logicId].FaultAlarmTime,
				FaultLevel: faultDurationCache.FaultHandling,
			}
		}
	}
	return result
}

// GetFrequencyFaultLevelAndCodes get frequency fault codes with level and set fault occurrence time (unix time).
func GetFrequencyFaultLevelAndCodes(mode string, logicId int32) map[int64]FaultTimeAndLevel {
	result := make(map[int64]FaultTimeAndLevel)
	if mode != ChipFaultMode && mode != NetworkFaultMode {
		return result
	}

	faultFrequencyMapLock.Lock()
	defer faultFrequencyMapLock.Unlock()

	for eventId, faultFrequencyCache := range faultFrequencyMap {
		num, err := strconv.ParseInt(eventId, Hex, 0)
		if err != nil {
			hwlog.RunLog.Errorf(parseHexFailedMsg, eventId)
			continue
		}
		if (mode == ChipFaultMode && NetworkFaultCodes.Has(num)) ||
			(mode == NetworkFaultMode && !NetworkFaultCodes.Has(num)) {
			continue
		}

		faultOccurLen := len(faultFrequencyCache.Frequency[logicId])
		if int64(faultOccurLen) >= faultFrequencyCache.Times && faultOccurLen > 0 {
			result[num] = FaultTimeAndLevel{
				FaultTime:  faultFrequencyCache.Frequency[logicId][faultOccurLen-1],
				FaultLevel: faultFrequencyCache.FaultHandling,
			}
		}
	}
	return result
}

func GetUpgradeFaultLevelAndTime(logicId int32, mode string) map[int64]FaultTimeAndLevel {
	upgradeReasonSet := copyUpgradeFaultCacheFromLogic(LogicId(logicId))
	result := make(map[int64]FaultTimeAndLevel)
	if mode != ChipFaultMode && mode != NetworkFaultMode && mode != AllFaultMode {
		return result
	}
	for _, value := range upgradeReasonSet {
		num, err := strconv.ParseInt(value.FaultCode, Hex, 0)
		if err != nil {
			hwlog.RunLog.Errorf(parseHexFailedMsg, value.FaultCode)
			continue
		}
		if mode == NetworkFaultMode && !NetworkFaultCodes.Has(num) {
			continue
		}
		if mode == ChipFaultMode && NetworkFaultCodes.Has(num) {
			continue
		}
		result[num] = FaultTimeAndLevel{
			FaultTime:  value.UpgradeTime,
			FaultLevel: value.FaultLevel,
		}
	}
	return result
}
