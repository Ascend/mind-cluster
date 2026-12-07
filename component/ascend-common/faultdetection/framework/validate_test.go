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

package framework

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"

	"ascend-common/faultdetection/framework/snapshot"
)

type validateProfileTestCase struct {
	name    string
	profile func() DetectionProfile
	wantErr string
}

type validationCorrelator struct {
	Correlator
	name string
}

func (c validationCorrelator) Name() string { return c.name }

type validationEscalator struct {
	Escalator
	name string
}

func (e validationEscalator) Name() string { return e.name }

type validationSnapshotProfile struct {
	DetectionProfile
	snapshotters []Snapshotter
}

func (p validationSnapshotProfile) Snapshotters() []Snapshotter { return p.snapshotters }

func buildValidateProfileTestCases() []validateProfileTestCase {
	log := &callLog{}
	validFull := func() DetectionProfile {
		return &fakeProfile{
			name:       "npu-a5",
			domain:     "npu",
			collectors: []Collector{&fakeCollector{log: log}},
			flushers:   []Flusher{&fakeFlusher{log: log}},
			reporters:  []Reporter{newFakeReporter(log)},
			correlators: []Correlator{
				&fakeCorrelator{order: 1, log: log}, &fakeCorrelator{order: 2, log: log}},
			escalators: []Escalator{
				&fakeEscalatorA{log: log}, &fakeEscalatorB{log: log}},
			healthRules: []snapshot.HealthRule{
				&fakeHealthRule{dimension: dimChip, codes: []int64{100},
					levels: testLevelTable(), healthyLevel: levelSubHealth},
				&fakeHealthRule{dimension: dimNet, codes: []int64{200},
					levels: testLevelTable(), healthyLevel: levelSubHealth}},
			afterReporters: []AfterReporter{&fakeAfterReporter{log: log}},
		}
	}
	return []validateProfileTestCase{
		{
			name:    "should pass when full profile is legal",
			profile: validFull,
		},
		{
			name: "should pass when optional stage lists are all empty",
			profile: func() DetectionProfile {
				return &fakeProfile{
					name:       "switch",
					domain:     "switch",
					collectors: []Collector{&fakeCollector{log: log}},
					flushers:   []Flusher{&fakeFlusher{log: log}},
					reporters:  []Reporter{newFakeReporter(log)},
				}
			},
		},
		{
			name:    "should fail when profile is nil",
			profile: func() DetectionProfile { return nil },
			wantErr: "detection profile is nil",
		},
		{
			name: "should fail when name is empty",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.name = ""
				return p
			},
			wantErr: "detection profile name is empty",
		},
		{
			name: "should fail when domain is empty",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.domain = ""
				return p
			},
			wantErr: "detection profile domain is empty",
		},
		{
			name: "should fail when no collector assembled",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.collectors = nil
				return p
			},
			wantErr: "profile npu-a5 assembles no collector",
		},
		{
			name: "should fail when no flusher assembled",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.flushers = nil
				return p
			},
			wantErr: "profile npu-a5 assembles no flusher",
		},
		{
			name: "should fail when reporter is nil",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.reporters = nil
				return p
			},
			wantErr: "profile npu-a5 assembles no reporter",
		},
		{
			name: "should fail when two collectors share one name",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.collectors = []Collector{
					&fakeCollector{log: log}, &fakeCollector{log: log}}
				return p
			},
			wantErr: "duplicated collector plugin name: collectorA",
		},
		{
			name: "should fail when correlator orders duplicated",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.correlators = []Correlator{
					&fakeCorrelator{order: 1, log: log},
					validationCorrelator{Correlator: &fakeCorrelator{order: 1, log: log}, name: "another-correlator"},
				}
				return p
			},
			wantErr: "duplicated correlator order: 1",
		},
		{
			name: "should fail when correlator names match at distinct orders",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.correlators[1] = validationCorrelator{Correlator: p.correlators[1], name: p.correlators[0].Name()}
				return p
			},
			wantErr: "duplicated correlator plugin name: correlator-1",
		},
		{
			name: "should pass when correlators of one type have distinct orders",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.correlators = []Correlator{
					&fakeCorrelator{order: 1, log: log}, &fakeCorrelator{order: 3, log: log}}
				return p
			},
		},
		{
			name: "should fail when escalator orders duplicated",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.escalators = []Escalator{
					&fakeEscalatorA{log: log},
					validationEscalator{Escalator: &fakeEscalatorA{log: log}, name: "another-escalator"},
				}
				return p
			},
			wantErr: "duplicated escalator order: 1",
		},
		{
			name: "should fail when a plugin shares the base snapshotter name",
			profile: func() DetectionProfile {
				return validationSnapshotProfile{DetectionProfile: validFull(),
					snapshotters: []Snapshotter{snapshot.BaseSnapshotter{}}}
			},
			wantErr: "duplicated snapshotter plugin name: shared/base-snapshotter",
		},
		{
			name: "should fail when health dimensions duplicated",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.healthRules = []snapshot.HealthRule{
					&fakeHealthRule{dimension: dimChip, codes: []int64{100},
						levels: testLevelTable(), healthyLevel: levelSubHealth},
					&fakeHealthRule{dimension: dimChip, codes: []int64{200},
						levels: testLevelTable(), healthyLevel: levelSubHealth}}
				return p
			},
			wantErr: "duplicated health dimension: " + dimChip,
		},
		{
			name: "should fail when health dimension is empty",
			profile: func() DetectionProfile {
				p := validFull().(*fakeProfile)
				p.healthRules = []snapshot.HealthRule{
					&fakeHealthRule{dimension: "", codes: []int64{100},
						levels: testLevelTable(), healthyLevel: levelSubHealth}}
				return p
			},
			wantErr: "health rule dimension is empty",
		},
	}
}

func TestValidateProfile(t *testing.T) {
	for _, tt := range buildValidateProfileTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateProfile(tt.profile())
			convey.Convey(tt.name, t, func() {
				if tt.wantErr != "" {
					convey.So(err, convey.ShouldBeError, tt.wantErr)
				} else {
					convey.So(err, convey.ShouldBeNil)
				}
			})
		})
	}
}

func TestCheckUniqueNamesRequiresNameMethod(t *testing.T) {
	convey.Convey("should reject a plugin without Name()", t, func() {
		convey.So(checkUniqueNames(stageKindCollector, []any{struct{}{}}), convey.ShouldBeError,
			"collector plugin struct {} carries no name")
	})
}
