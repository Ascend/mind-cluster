// Copyright 2024-2025 Huawei Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package recover a series of state machine rules test function
package recover

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/assert"
)

func TestGetRules(t *testing.T) {
	convey.Convey("Test getRules", t, func() {
		ctl := &EventController{}
		convey.Convey("01-test getPreRules, should return slice", func() {
			preRules := ctl.getPreRules()
			convey.So(len(preRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("02-test getFixRules, should return slice", func() {
			fixRules := ctl.getFixRules()
			convey.So(len(fixRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("03-test getAfterRules, should return slice", func() {
			afterRules := ctl.getAfterRules()
			convey.So(len(afterRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("04-test getBaseRules, should return slice", func() {
			baseRules := ctl.getBaseRules()
			convey.So(len(baseRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("05-test getExtendPreRules, should return slice", func() {
			baseRules := ctl.getExtendPreRules()
			convey.So(len(baseRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("06-test getOMRules, should return slice", func() {
			baseRules := ctl.getOMRules()
			convey.So(len(baseRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("06-test getSwitchNicRules, should return slice", func() {
			baseRules := ctl.getSwitchNicRules()
			convey.So(len(baseRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("07-test getStressTestRules, should return slice", func() {
			baseRules := ctl.getStressTestRules()
			convey.So(len(baseRules) > 0, convey.ShouldBeTrue)
		})
		convey.Convey("08-test getHotSwitchRules, should return slice", func() {
			baseRules := ctl.getHotSwitchRules()
			convey.So(len(baseRules) > 0, convey.ShouldBeTrue)
		})
	})
}

func TestEventControllerGetDPScaleStrategyRules(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{
			name: "get dp rules success",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctl := &EventController{}
			assert.Greaterf(t, len(ctl.getDPScaleStrategyRules()), 0, "getDPScaleStrategyRules()")
		})
	}
}
