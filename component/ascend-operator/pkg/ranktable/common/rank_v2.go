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

// Package common is common function or object of ranktable. The latest ranktable format of 910A5
package common

import "ascend-common/api"

// Rank for the rank info in rank table
type Rank struct {
	RankID    int                `json:"rank_id"`   // generate by operator
	LocalID   int                `json:"local_id"`  // from annotation, relying on devices.device_id field
	DeviceID  int                `json:"device_id"` // from annotation, relying on devices.device_id field
	LevelList []api.LevelElement `json:"level_list,omitempty"`
	Device    Dev                `json:"-"`
	// DpuAllocated records whether the pod owning this rank requested the dpu resource.
	// It is internal filtering state and is not serialized into the rank table.
	DpuAllocated bool `json:"-"`
}
