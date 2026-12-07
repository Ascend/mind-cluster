/*
Copyright(C)2026. Huawei Technologies Co.,Ltd. All rights reserved.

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

/*
Package rescheduling is using for HuaWei Ascend pin fault rescheduling.
*/
package rescheduling

import (
	"testing"
	"time"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

func newGraceTestFaultJob(annotations map[string]string) *FaultJob {
	return &FaultJob{Annotations: annotations}
}

func TestGetGraceOverTime(t *testing.T) {
	key := util.RescheduleGraceOverTimeAnnoKey
	tests := []struct {
		name string
		fJob *FaultJob
		want int64
	}{
		{name: "01 nil job uses global value", fJob: nil, want: graceDeleteTime},
		{name: "02 job without annotations uses global value", fJob: &FaultJob{}, want: graceDeleteTime},
		{name: "03 annotation value is used",
			fJob: newGraceTestFaultJob(map[string]string{key: "120"}), want: 120},
		{name: "04 unparsable value falls back to global",
			fJob: newGraceTestFaultJob(map[string]string{key: "abc"}), want: graceDeleteTime},
		{name: "05 value below the range falls back to global",
			fJob: newGraceTestFaultJob(map[string]string{key: "1"}), want: graceDeleteTime},
		{name: "06 value above the range falls back to global",
			fJob: newGraceTestFaultJob(map[string]string{key: "4000"}), want: graceDeleteTime},
		{name: "07 lower bound is accepted",
			fJob: newGraceTestFaultJob(map[string]string{key: "2"}), want: 2},
		{name: "08 upper bound is accepted",
			fJob: newGraceTestFaultJob(map[string]string{key: "3600"}), want: 3600},
		{name: "09 empty value falls back to global",
			fJob: newGraceTestFaultJob(map[string]string{key: ""}), want: graceDeleteTime},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reScheduler := reNewReScheduler(graceDeleteTime)
			if got := reScheduler.getGraceOverTime(tt.fJob); got != tt.want {
				t.Errorf("getGraceOverTime() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestGetGraceOverTimeNilReScheduler(t *testing.T) {
	var reScheduler *ReScheduler
	if got := reScheduler.getGraceOverTime(nil); got != DefaultGraceOverTime {
		t.Errorf("getGraceOverTime() = %d, want %d", got, DefaultGraceOverTime)
	}
}

func TestIsFaultJobCacheExpired(t *testing.T) {
	reScheduler := reNewReScheduler(graceDeleteTime)
	now := time.Now().Unix()
	key := util.RescheduleGraceOverTimeAnnoKey
	tests := []struct {
		name        string
		updateTime  int64
		annotations map[string]string
		want        bool
	}{
		{name: "01 job with annotation grace is retained", updateTime: now - 1500,
			annotations: map[string]string{key: "3600"}, want: false},
		{name: "02 job with annotation grace is expired", updateTime: now - 4000,
			annotations: map[string]string{key: "3600"}, want: true},
		{name: "03 job with global grace is retained", updateTime: now - 1100,
			annotations: nil, want: false},
		{name: "04 job with global grace is expired", updateTime: now - 1300,
			annotations: nil, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fJob := newGraceTestFaultJob(tt.annotations)
			fJob.UpdateTime = tt.updateTime
			if got := reScheduler.isFaultJobCacheExpired(fJob, now); got != tt.want {
				t.Errorf("isFaultJobCacheExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}
