/*
Copyright 2023 Huawei Technologies Co., Ltd.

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
Package controllers is using for reconcile AscendJob.
*/

package v1

import (
	"math"
	"strconv"
	"testing"

	commonv1 "github.com/kubeflow/common/pkg/apis/common/v1"
	"github.com/smartystreets/goconvey/convey"
	corev1 "k8s.io/api/core/v1"

	"ascend-common/api"
	mindxdlv1 "ascend-operator/pkg/api/v1"
	_ "ascend-operator/pkg/testtool"
)

// TestSetPodAnnotation is test for setPodAnnotation
func TestSetPodAnnotation(t *testing.T) {
	convey.Convey("set pod Annotation", t, func() {
		rc := newCommonReconciler()
		job := newCommonAscendJob()
		podTemplate := &corev1.PodTemplateSpec{}
		convey.Convey("01-index is invalid, err is not nil", func() {
			err := rc.setPodAnnotation(job, podTemplate, "worker", "xxx")
			convey.So(err, convey.ShouldNotBeNil)
		})
		convey.Convey("02-job has no chief、 master or scheduler, or job has scheduler without npu, "+
			"hccl/rankIndex should equal index", func() {
			err := rc.setPodAnnotation(job, podTemplate, "worker", "0")
			convey.So(err, convey.ShouldBeNil)
			convey.So(podTemplate.Annotations[api.PodRankIndexAnno], convey.ShouldEqual, "0")
		})
		job.Spec.ReplicaSpecs = map[commonv1.ReplicaType]*commonv1.ReplicaSpec{mindxdlv1.ReplicaTypeWorker: nil}
		job.SetAnnotations(map[string]string{nonWorkerPodMountChipStatus: "true"})
		convey.Convey("03-job has chief or master, or job has scheduler with npu,"+
			" and rtype is master, hccl/rankIndex should equal index", func() {
			err := rc.setPodAnnotation(job, podTemplate, "master", "1")
			convey.So(err, convey.ShouldBeNil)
			convey.So(podTemplate.Annotations[api.PodRankIndexAnno], convey.ShouldEqual, "1")
		})
		convey.Convey("04-job has chief or master, or job has scheduler with npu, "+
			"and rtype is worker, hccl/rankIndex should equal index + 1",
			func() {
				err := rc.setPodAnnotation(job, podTemplate, "worker", "1")
				convey.So(err, convey.ShouldBeNil)
				convey.So(podTemplate.Annotations[api.PodRankIndexAnno], convey.ShouldEqual, "2")
			})
		convey.Convey("05-index is equal to MaxInt, err is not nil", func() {
			err := rc.setPodAnnotation(job, podTemplate, "worker", strconv.Itoa(math.MaxInt))
			convey.So(err, convey.ShouldNotBeNil)
		})
	})
}
