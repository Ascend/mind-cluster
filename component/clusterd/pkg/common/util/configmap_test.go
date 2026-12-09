// Copyright 2024 Huawei Technologies Co., Ltd.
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

// Package util a series of util function
package util

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func initFakeCMByDataMap(m map[string]string) *v1.ConfigMap {
	return &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-cm",
			Namespace: "test-ns",
		},
		Data: m,
	}
}

func TestIsNSAndNameMatched(t *testing.T) {
	convey.Convey("Test IsNSAndNameMatched", t, func() {
		convey.Convey("case type is configmap", func() {
			cm := initFakeCMByDataMap(map[string]string{"key": "value"})
			result := IsNSAndNameMatched(cm, cm.Namespace, cm.Name)
			convey.So(result, convey.ShouldBeTrue)
		})
		convey.Convey("case type is not configmap", func() {
			strTypeVal := ""
			result := IsNSAndNameMatched(strTypeVal, "", "")
			convey.So(result, convey.ShouldBeFalse)
		})
	})
}
