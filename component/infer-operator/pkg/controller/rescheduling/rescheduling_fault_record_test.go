/*
Copyright 2026 Huawei Technologies Co., Ltd.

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

package rescheduling

import (
	"testing"
	"time"

	"github.com/smartystreets/goconvey/convey"

	"infer-operator/pkg/common"
)

func TestReschedulerClearFaultRecordOnFailure(t *testing.T) {
	convey.Convey("Test Rescheduler clears fault record on failure", t, func() {
		pod := createTestPod("test-pod", "default", map[string]string{
			common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
		}, map[string]string{
			common.InferServiceNameLabelKey: "test-service",
			common.InstanceSetNameLabelKey:  "test-role",
			common.InstanceIndexLabelKey:    "0",
		})
		rescheduler := NewRescheduler(newFakeClient(), time.Hour)
		convey.So(rescheduler.processFaultEvent(pod), convey.ShouldNotBeNil)
		rescheduler.Lock()
		defer rescheduler.Unlock()
		convey.So(len(rescheduler.faultWorkLoadMap), convey.ShouldEqual, 0)
	})
}
