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

// Package npu holds the NPU-domain shared constants: the vocabulary values
// and fault codes the domain packages (config, collect, flusher, correlate,
// health, adapter, domain) agree on. It imports nothing but time, so every
// domain package may import it without closing an import cycle.
package npu

import (
	"strconv"
	"time"
)

// DomainName is the NPU-domain vocabulary key, shared by the profiles and
// the per-domain start options. It is also the vocabulary of
// DeviceStatus.Domain and FaultEvent.Domain, so the reader and the collectors
// seed their events with it through dev.Domain or directly.
const DomainName = "npu"

// DcmiSubscriptionSource identifies events received through DCMI subscription.
const DcmiSubscriptionSource = "dcmi-subscription"

// DcmiSubscriptionLogName identifies the NPU DCMI subscription in logs.
const DcmiSubscriptionLogName = DomainName + "/" + DcmiSubscriptionSource

// ResetFinishFaultCode identifies a hot-reset completion notification.
const ResetFinishFaultCode int64 = 0x8C2FA009

const (
	faultCodeRadix   = 16
	faultCodeBitSize = 64
)

const (
	// DropCardSource identifies events from the card readiness probe.
	DropCardSource = "drop-card"
	// ChipDiffSource identifies events from chip fault reconciliation.
	ChipDiffSource = "chip-diff"
	// UBDiffSource identifies events from UB fault reconciliation.
	UBDiffSource = "ub-diff"
	// UboeDiffSource identifies events from UBoE fault reconciliation.
	UboeDiffSource = "uboe-diff"
)

// The NPU plane vocabulary: which hardware plane a fault code belongs to.
// The plane decides which health dimension a record participates in (the
// chip dimension covers chip+hyperplane records, the network dimension the
// parameter plane). The plane vocabulary is distinct from the health
// dimension vocabulary (the health.DimensionChip / DimensionNetwork keys):
// the two vocabularies happen to share the "chip" value, but they answer
// different questions — which hardware plane a code belongs to vs. which
// health dimension a record participates in.
const (
	// PlaneChip is the chip hardware plane
	PlaneChip = "chip"
	// PlaneParameter is the parameter (network) hardware plane
	PlaneParameter = "parameter"
	// PlaneHyperPlane is the hyper (UB) hardware plane
	PlaneHyperPlane = "hyperplane"
	// FaultExtensionPlane is the published NPU fault item's plane key.
	FaultExtensionPlane = "plane"
)

// LevelNotHandleFault is the least serious level of the NPU fault level
// vocabulary: a fault needing no handling. It is also the only level the
// network health dimension exempts — the network plane stays healthy while
// its most serious active level is this one.
const LevelNotHandleFault = "NotHandleFault"

// LevelPreSeparateNPU denotes an NPU awaiting isolation.
const LevelPreSeparateNPU = "PreSeparateNPU"

// UnknownCodeLevel is the fallback for an unlisted NPU fault without a recognized low severity.
const UnknownCodeLevel = LevelSeparateNPU

// LevelSeparateNPU isolates the device from subsequent allocations.
const LevelSeparateNPU = "SeparateNPU"

const (
	// SeveritySuggestion is the driver's lowest reported fault severity.
	SeveritySuggestion = "Suggestion"
	// SeverityMinor is the highest reported severity that permits ignoring an unlisted fault.
	SeverityMinor = "Minor"
)

// UboePortDownCode is the raw UBoE parameter-plane fault code: the bonding
// port-down fault the driver reports through the subscription; the precise
// codes the Correlator derives from its down-port count are routed by the
// domain config's precise-code table. Mirrors the device-plugin
// UBOEPortDownCode.
const UboePortDownCode int64 = 0x81078607

// UBPortDownCode is the synthetic hyper-plane fault code of a down UB port
// set: the hardware may surface the fault only as the port state, so the
// UB diff source synthesizes the code from the down-port count. Mirrors
// the device-plugin 0x81B18603, the head of the hyper-plane code set.
const UBPortDownCode int64 = 0x81B18603

// The derived hyper-plane codes (the DP UBPreciseFaultCodesMap members):
// each window verdict leaves exactly one of them per device — a device
// never carries both, so the swapped-in state always names one verdict.
const (
	// UBSeparateFaultCode is the per-device isolation verdict: the device
	// still carries the UB-port-down code after its window has closed
	UBSeparateFaultCode int64 = 0x020001002
	// UBSubHealFaultCode is the whole-node sub-health verdict: every device
	// carries the UB-port-down code — a switch-level fault
	UBSubHealFaultCode int64 = 0x020000002
)

// DefaultFaultCodePath is the default on-disk path of the NPU fault code
// file (the DP-mirror format), relative to the config package directory.
const DefaultFaultCodePath = "data/faultCode.json"

// The observation-window states. A cycle outside a window is idle: the
// published derived codes stay as they are until an event reopens one.
const (
	UBWindowIdle = iota
	UBWindowOccurring
	UBWindowRecovering
)

// DiffStaleAfter is the unhealthy-over cadence opening the proactive
// sources' periodic re-diff, mirroring the DP five-minute
// subscribeToPollingTime. It is also the minimum interval between two
// proactive UBoE port probes of one device.
const DiffStaleAfter = 5 * time.Minute

// FormatFaultCode converts a numeric NPU fault code to its lowercase hexadecimal key.
func FormatFaultCode(code int64) string { return strconv.FormatInt(code, faultCodeRadix) }

// ParseFaultCode converts an NPU hexadecimal fault code to its numeric form.
func ParseFaultCode(code string) (int64, error) {
	return strconv.ParseInt(code, faultCodeRadix, faultCodeBitSize)
}
