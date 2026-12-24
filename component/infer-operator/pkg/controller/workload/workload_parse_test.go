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

package workload

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"
	"k8s.io/apimachinery/pkg/runtime"

	"infer-operator/pkg/common"
)

func TestParseWorkLoadDefaultsNilReplicas(t *testing.T) {
	convey.Convey("Test parse work load defaults nil replicas", t, func() {
		raw := runtime.RawExtension{Raw: []byte(`{}`)}
		deploySpec, err := (&DeploymentHandler{}).parseDeploymentWithScheme(raw)
		convey.So(err, convey.ShouldBeNil)
		convey.So(deploySpec.Replicas, convey.ShouldNotBeNil)
		convey.So(*deploySpec.Replicas, convey.ShouldEqual, common.DefaultReplicas)

		stsSpec, err := (&StatefulSetHandler{}).parseStatefulSetWithScheme(raw)
		convey.So(err, convey.ShouldBeNil)
		convey.So(stsSpec.Replicas, convey.ShouldNotBeNil)
		convey.So(*stsSpec.Replicas, convey.ShouldEqual, common.DefaultReplicas)
	})
}
