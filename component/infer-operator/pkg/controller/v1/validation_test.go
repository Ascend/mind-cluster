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

package v1

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "infer-operator/pkg/api/v1"
	"infer-operator/pkg/common"
)

func TestValidateRolesPriorityLimit(t *testing.T) {
	convey.Convey("Test validateRoles priority limit", t, func() {
		reconciler := &InferServiceReconciler{}
		bigPriority := int32(common.MaxRoleTypeCount + 1)
		priorityOverLimit := &v1.InferService{
			ObjectMeta: metav1.ObjectMeta{Name: "svc"},
			Spec: v1.InferServiceSpec{
				SchedulingStrategy: &v1.SchedulingStrategy{Type: common.SchedulingStrategyPriority},
				Roles:              []v1.InstanceSetSpec{{Name: "role", Priority: &bigPriority}},
			},
		}
		convey.So(reconciler.validateRoles(priorityOverLimit), convey.ShouldNotBeNil)
	})
}
