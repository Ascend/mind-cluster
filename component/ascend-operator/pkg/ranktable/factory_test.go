/*
Copyright 2025 Huawei Technologies Co., Ltd.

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
Package ranktable is using for reconcile AscendJob.
*/
package ranktable

import (
	"testing"

	commonv1 "github.com/kubeflow/common/pkg/apis/common/v1"
	"github.com/smartystreets/goconvey/convey"
	corev1 "k8s.io/api/core/v1"

	"ascend-common/api"
	"ascend-common/api/label"
	mindxdlv1 "ascend-operator/pkg/api/v1"
	v1 "ascend-operator/pkg/ranktable/v1"
	"ascend-operator/pkg/ranktable/v1dot2"
	_ "ascend-operator/pkg/testtool"
	"ascend-operator/pkg/utils"
)

func TestNewGenerator(t *testing.T) {
	convey.Convey("TestNewGenerator", t, func() {
		job := &mindxdlv1.AscendJob{}
		convey.Convey("01-job without sp-block annotation should return v1 ranktable", func() {
			generator := NewGenerator(job)
			_, ok := generator.(*v1.RankTable)
			convey.So(ok, convey.ShouldEqual, true)
		})
		convey.Convey("02-job with sp-block annotation should return v1.2 ranktable", func() {
			job.Annotations = map[string]string{utils.AnnoKeyOfSuperPod: "16"}
			generator := NewGenerator(job)
			_, ok := generator.(*v1dot2.RankTable)
			convey.So(ok, convey.ShouldEqual, true)
		})
		convey.Convey("03-job without schedule policy annotation and with accelerator-type A3x16"+
			" should return v1.2 ranktable", func() {
			selector := map[string]string{label.AcceleratorTypeKeyDeprecated: label.AcceleratorTypeModule910A3x16SuperPod}
			rpls := map[commonv1.ReplicaType]*commonv1.ReplicaSpec{"": &commonv1.ReplicaSpec{
				Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{NodeSelector: selector}},
			}}
			job.Spec.ReplicaSpecs = rpls
			generator := NewGenerator(job)
			_, ok := generator.(*v1dot2.RankTable)
			convey.So(ok, convey.ShouldEqual, true)
		})
		convey.Convey("04-job without schedule policy annotation and with accelerator-type A3x8"+
			" should return v1.2 ranktable", func() {
			selector := map[string]string{label.AcceleratorTypeKeyDeprecated: label.AcceleratorTypeModule910A3x8SuperPod}
			rpls := map[commonv1.ReplicaType]*commonv1.ReplicaSpec{"": &commonv1.ReplicaSpec{
				Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{NodeSelector: selector}},
			}}
			job.Spec.ReplicaSpecs = rpls
			generator := NewGenerator(job)
			_, ok := generator.(*v1dot2.RankTable)
			convey.So(ok, convey.ShouldEqual, true)
		})
		convey.Convey("05-job with multilevel schedule policy annotation should return v1.2 ranktable", func() {
			job.Annotations = map[string]string{api.SchedulePolicyAnnoKey: utils.Multilevel}
			generator := NewGenerator(job)
			_, ok := generator.(*v1dot2.RankTable)
			convey.So(ok, convey.ShouldEqual, true)
		})
	})
}
