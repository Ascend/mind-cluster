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
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	"k8s.io/api/core/v1"

	_ "ascend-operator/pkg/testtool"
)

// TestGetVcRescheduleCM test getVcRescheduleCM
func TestGetVcRescheduleCM(t *testing.T) {
	convey.Convey("getVcRescheduleCM", t, func() {
		rc := &ASJobReconciler{}
		convey.Convey("01-get configmap with nil patch should return right result", func() {
			cm := &v1.ConfigMap{}
			patch := gomonkey.ApplyPrivateMethod(new(ASJobReconciler), "getConfigmapFromApiserver",
				func(_ *ASJobReconciler, _ string, _ string) (*v1.ConfigMap, error) {
					return cm, nil
				})
			defer patch.Reset()
			cm, err := rc.getVcRescheduleCM()
			convey.So(err, convey.ShouldBeNil)
		})
	})
}
