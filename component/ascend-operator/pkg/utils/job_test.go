// Copyright 2025 Huawei Technologies Co., Ltd.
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

// Package utils is common utils
package utils

import (
	"fmt"
	"testing"

	"github.com/smartystreets/goconvey/convey"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/api"
	"ascend-operator/pkg/api/v1"
)

func newCommonAscendJob() *v1.AscendJob {
	return &v1.AscendJob{
		TypeMeta: metav1.TypeMeta{
			Kind: "AscendJob",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        "ascendjob-test",
			UID:         "1111",
			Annotations: map[string]string{},
		},
		Spec: v1.AscendJobSpec{},
	}
}

// TestIsMindIEEPJob test IsMindIEEPJob
func TestIsMindIEEPJob(t *testing.T) {
	convey.Convey("isMindIEEPJob", t, func() {
		job := newCommonAscendJob()
		convey.Convey("01-job nil will return false", func() {
			res := IsMindIEEPJob(nil)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("02-label nil will return false", func() {
			res := IsMindIEEPJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey(fmt.Sprintf("03-label %s not exist will return false", v1.JobIdLabelKey), func() {
			job.SetLabels(map[string]string{v1.AppLabelKey: ""})
			res := IsMindIEEPJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey(fmt.Sprintf("04-label %s not exist will return false", v1.AppLabelKey), func() {
			job.SetLabels(map[string]string{v1.JobIdLabelKey: ""})
			res := IsMindIEEPJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey(
			fmt.Sprintf("05-label %s and %s exist will return true", v1.JobIdLabelKey, v1.AppLabelKey),
			func() {
				job.SetLabels(map[string]string{v1.JobIdLabelKey: "", v1.AppLabelKey: ""})
				res := IsMindIEEPJob(job)
				convey.So(res, convey.ShouldBeTrue)
			})
	})
}

// TestIsSoftStrategyJob test IsSoftStrategyJob
func TestIsSoftStrategyJob(t *testing.T) {
	convey.Convey("isSoftStrategyJob", t, func() {
		job := newCommonAscendJob()
		convey.Convey("01-job nil will return false", func() {
			res := IsSoftStrategyJob(nil)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("02-label nil will return false", func() {
			res := IsSoftStrategyJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("03-label SuperPodAffinity not exist will return false", func() {
			job.SetLabels(map[string]string{"otherLabel": ""})
			res := IsSoftStrategyJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("04-label SuperPodAffinity not equal SoftStrategy will return false", func() {
			job.SetLabels(map[string]string{SuperPodAffinity: "otherValue"})
			res := IsSoftStrategyJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("05-label SuperPodAffinity equal SoftStrategy will return true", func() {
			job.SetLabels(map[string]string{SuperPodAffinity: SoftStrategy})
			res := IsSoftStrategyJob(job)
			convey.So(res, convey.ShouldBeTrue)
		})
	})
}

// TestIsMultiLevelJob test IsMultiLevelJob
func TestIsMultiLevelJob(t *testing.T) {
	convey.Convey("IsMultiLevelJob", t, func() {
		job := newCommonAscendJob()
		convey.Convey("01-nil job will return false", func() {
			res := IsMultiLevelJob(nil)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("02-job with empty annotation will return false", func() {
			job.SetAnnotations(map[string]string{})
			res := IsMultiLevelJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
		convey.Convey("03-job with huawei.com/schedule_policy:multilevel will return true", func() {
			job.SetAnnotations(map[string]string{api.SchedulePolicyAnnoKey: Multilevel})
			res := IsMultiLevelJob(job)
			convey.So(res, convey.ShouldBeTrue)
		})
		convey.Convey("04-job with huawei.com/schedule_policy:chip2-node16-sp will return false", func() {
			job.SetAnnotations(map[string]string{api.SchedulePolicyAnnoKey: api.Chip2Node16Sp})
			res := IsMultiLevelJob(job)
			convey.So(res, convey.ShouldBeFalse)
		})
	})
}
