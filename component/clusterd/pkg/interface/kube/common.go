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

// Package kube a series of kube function
package kube

import (
	"context"

	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/common-utils/hwlog"
)

var (
	annotationsFormat = `{"metadata":{"annotations":%s}}`
	labelsFormat      = `{"metadata":{"labels":%s}}`
)

// GetNode get node from cache or api-server
func GetNode(name string) *v1.Node {
	node, err := GetNodeFromIndexer(name)
	if err == nil {
		return node
	}
	hwlog.RunLog.Warnf("get node %s from cache failed, err: %v", name, err)

	node, err = k8sClient.ClientSet.CoreV1().Nodes().Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		hwlog.RunLog.Errorf("get node %s from client failed, err: %v", name, err)
		return nil
	}
	return node
}
