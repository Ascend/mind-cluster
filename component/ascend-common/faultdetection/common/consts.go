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

// consts.go — the shared vocabulary constants of the common package: the
// health conclusions, the event assertions, the record origins and the
// framework's fallback cycle period.

package common

import "time"

// SharedLogPrefix prefixes log names for components shared by device domains.
const SharedLogPrefix = "shared/"

// DecimalRadix is the base used for decimal device identifiers.
const DecimalRadix = 10

// maxFaultLevelFieldLen caps the character count of Name and Group in the level file.
const maxFaultLevelFieldLen = 128

// Health status values: the value range of health rule evaluation results
// and of the health conclusions carried in the frame payload.
const (
	// HealthHealthy means the subject can be scheduled for new claims in
	// this health dimension
	HealthHealthy = "Healthy"
	// HealthUnhealthy means the subject cannot be scheduled for new claims
	// in this health dimension
	HealthUnhealthy = "Unhealthy"
)

// Event assertion types carried by FaultEvent.Assertion.
const (
	// AssertionOccur marks a fault-occurrence event
	AssertionOccur = "occur"
	// AssertionRecover marks a fault-recovery event
	AssertionRecover = "recover"
	// AssertionOnce marks a fault that occurs and recovers within one
	// detection cycle; it stays visible in this cycle's snapshot and is
	// removed after report
	AssertionOnce = "once"
)

// FaultRecord origin values: how the record came into existence.
const (
	// OriginRaw marks a record landed directly from a fault event
	OriginRaw = "raw"
	// OriginDerived marks a record produced by a Correlator judgement;
	// derived records are created and revoked in pairs with a source mark
	OriginDerived = "derived"
)

// DefaultDetectPeriod is the fallback cycle period used when a non-positive
// period is injected (out-of-range values fall back with a warning log,
// mirroring the start-entry option semantics).
const DefaultDetectPeriod = 5 * time.Second
