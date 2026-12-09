/*
Copyright 2024 Huawei Technologies Co., Ltd.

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
Package v1 is using for v1 Ranktable.
*/
package v1

import (
    "ascend-operator/pkg/api/v1"
	"ascend-operator/pkg/ranktable/common"
)

// RankTable ranktable of v1
type RankTable struct {
	*common.BaseGenerator
}

// New create ranktable generator
func New(job *v1.AscendJob) *RankTable {
	r := &RankTable{}
	r.BaseGenerator = common.NewBaseGenerator(job, common.Version1, r)
	return r
}
