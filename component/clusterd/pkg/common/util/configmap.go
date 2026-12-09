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
	"strings"

	"k8s.io/api/core/v1"

	"ascend-common/common-utils/hwlog"
)

// IsNSAndNameMatched check whether its namespace and name match the configmap
func IsNSAndNameMatched(obj interface{}, namespace string, namePrefix string) bool {
	cm, ok := obj.(*v1.ConfigMap)
	if !ok {
		hwlog.RunLog.Error("cannot convert to ConfigMap")
		return false
	}
	return cm.Namespace == namespace && strings.HasPrefix(cm.Name, namePrefix)
}
