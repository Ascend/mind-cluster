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

// Package node funcs about node
package node

import (
	"k8s.io/api/core/v1"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/node"
)

// UpdateNodeInfoCache update node info cache
func UpdateNodeInfoCache(_, newNodeInfo *v1.Node, operator string) {
	if newNodeInfo == nil {
		return
	}
	switch operator {
	case constant.AddOperator, constant.UpdateOperator:
		node.SaveNodeToCache(newNodeInfo)
	case constant.DeleteOperator:
		node.DeleteNodeFromCache(newNodeInfo)
	default:
		hwlog.RunLog.Error("invalid operator")
	}
}
