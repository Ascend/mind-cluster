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

package common

// FaultEvent represents an occurrence, recovery or one-time fault for a device.
type FaultEvent struct {
	// Domain is the device domain the event belongs to, e.g. "npu"; same
	// vocabulary as DeviceStatus.Domain
	Domain string
	// ID is the device unique identity (e.g. the NPU chip logic ID as a
	// string); the ownership key of the event, same source as
	// DeviceStatus.ID and the frame payload identity
	ID string
	// Code is the fault event code
	Code string
	// OccurTime is the fault occurrence time in milliseconds; for recover
	// events without an original time it is the receive time
	OccurTime int64
	// ReceiveTime is the time the library received the event, in
	// milliseconds; the time basis of duration/frequency escalation rules
	ReceiveTime int64
	// Assertion is the event type: AssertionOccur / AssertionRecover /
	// AssertionOnce
	Assertion string
	// Source identifies the event origin, e.g. "dcmi-subscription", "drop-card"; the
	// vocabulary is defined by each detection domain
	Source string
	// Severity is the original severity reported by the fault source; it is
	// independent of the config-judged static level
	Severity string
	// Extensions carries source-specific fields with extensible keys (e.g.
	// module type/ID for chip faults, switch chip and port info)
	Extensions map[string]any
}

// CycleData holds the config, events and shared scratch data for one detection cycle.
type CycleData struct {
	// Config is the read-only config snapshot reference for this cycle
	Config ConfigSnapshot
	// EventStream is this cycle's event stream; events carry their own
	// device identity
	EventStream []FaultEvent
	// Scratch lets domain plugins share data such as on-demand query results
	// across stages. Writers initialize the map; its lifetime is this cycle.
	Scratch map[string]any
}

// DeviceStatus holds the active faults and domain state for one device.
// The detection loop owns and updates it across cycles.
type DeviceStatus struct {
	// Domain is the device domain, e.g. "npu"
	Domain string
	// ID is the device unique identity, same source as FaultEvent.ID and
	// the frame payload identity
	ID string
	// Faults groups active records by fault code.
	Faults map[string][]FaultRecord
	// LastHealth holds the previous cycle's snapshot health by dimension.
	LastHealth map[string]string
	// Extensions holds device attributes and domain state shared across cycles.
	Extensions map[string]any
}

// FaultRecord is the persistent state of one fault code's record.
type FaultRecord struct {
	// Code is the fault code, same format as the event code
	Code string
	// FirstOccurTime is the occurrence time in milliseconds; repeated
	// occurs of the same code never reset it
	FirstOccurTime int64
	// Origin tells how the record came into existence: OriginRaw (landed
	// from an event) or OriginDerived (produced by a Correlator)
	Origin string
	// Severity is the original severity reported by the fault source; the
	// published "fault original level" takes this field
	Severity string
	// StaticLevel is the baseline fault level from the code configuration or its fallback.
	StaticLevel string
	// RescheduleLevel is the effective fault level used by health rules and reports.
	// It starts at StaticLevel and may change during fault handling.
	RescheduleLevel string
	// Extensions holds domain-specific metadata for this record.
	Extensions map[string]any
}

// FaultSnapshot contains a copied fault record and its published domain fields.
type FaultSnapshot struct {
	FaultRecord
	PublishedExtensions map[string]string
}

// DeviceFaultSnapshot contains the active faults and health results for one device.
// Record values are copied. Record extension maps are shared and read-only here.
type DeviceFaultSnapshot struct {
	// Domain is the device domain, e.g. "npu"
	Domain string
	// DeviceID is the device unique identity
	DeviceID string
	// Health maps health dimension -> conclusion (e.g. "chip" ->
	// "Unhealthy"), produced during Snapshot; empty when the domain
	// assembled no health rules
	Health map[string]string
	// RescheduleLevels maps health dimensions to their effective levels.
	// Dimensions with no effective level are omitted.
	RescheduleLevels map[string]string `json:",omitempty"`
	// Faults is the full view of the device's active fault records,
	// including records stashed by OnceFlusher that are still visible this
	// cycle
	Faults map[string][]FaultSnapshot
}

// DeviceFaultReport is the per-device fault report carried in a frame
// payload: the frame-facing projection of a DeviceFaultSnapshot.
type DeviceFaultReport struct {
	// Domain is the device domain, e.g. "npu"
	Domain string
	// DeviceID is the device unique identity
	DeviceID string
	// Health maps health dimension -> conclusion; empty when the domain
	// assembled no health rules (consumers derive from the fault list)
	Health map[string]string
	// RescheduleLevels is copied from the device fault snapshot.
	RescheduleLevels map[string]string `json:",omitempty"`
	// Faults is the active fault item list; may be empty, meaning no
	// active fault
	Faults []FaultItem
}

// FaultItem is the published form of a single active fault.
type FaultItem struct {
	// Code is the fault code in the device domain's published format.
	Code string
	// Time is the first occurrence time in milliseconds
	Time int64
	// Severity is the original severity reported by the fault source
	Severity string
	// RescheduleLevel is the effective scheduling level after judgement; a
	// level name from the fault level table
	RescheduleLevel string
	// Extensions carries optional per-fault fields defined by the device domain.
	Extensions map[string]string `json:",omitempty"`
}

// Frame is the immutable full-payload data unit of one detection domain:
// it carries the current fault snapshot of all devices of the domain plus
// its delivery coordinates. The frame ring retains immutable payloads and
// returns copies to readers.
type Frame struct {
	// Epoch identifies the detection instance: constant within one
	// lifecycle, replaced on restart; coordinates across epochs are never
	// compared
	Epoch uint64
	// Version is the frame sequence number, assigned inside the frame
	// log's append lock: strictly increasing and gapless within one epoch
	Version uint64
	// Devices is the full payload: the current fault report of every
	// device of the domain (health conclusions + fault lists)
	Devices []DeviceFaultReport
}

// FrameBatch is the delivery unit of one FrameStream.Next call: frames in
// a batch stay individually distinguishable, ordered by version ascending
// and never merged; consumers that do not need intermediate states may
// keep only the last frame of a batch.
type FrameBatch struct {
	// Frames holds the frames of this batch, ordered by version ascending
	Frames []Frame
}

// Cursor is the resumption coordinate held by a consumer: the coordinates
// of the last frame it received. Passing it to Watch requests a replay of
// (since.Version, latest]; a cursor outside the retained window or with a
// mismatched epoch is an explicit error and the consumer degrades to a
// fresh subscription.
type Cursor struct {
	// Epoch is the epoch part of the coordinate
	Epoch uint64
	// Version is the version part of the coordinate
	Version uint64
}

// DeviceInfo describes a device discovered at startup. Its identity is fixed for the detector.
type DeviceInfo struct {
	// Domain is the fault source the device belongs to, e.g. "npu"
	Domain string
	// DeviceID is the device unique identity, unique within the domain
	// (the NPU chip logic ID as a string); the same source as
	// FaultEvent.ID, DeviceStatus.ID and the frame payload identity
	DeviceID string
	// Name is the display name of the device, e.g. "npu-3"
	Name string
	// Type is the device model, e.g. "Ascend950"
	Type string
	// Attributes carries source-specific identity properties (e.g. the
	// NPU logic ID and physical ID); keys and value types are defined by
	// each domain
	Attributes map[string]any
}
