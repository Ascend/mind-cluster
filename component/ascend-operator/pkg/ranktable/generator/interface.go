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
Package generator is interface of Ranktable generator.
*/
package generator

import (
	"k8s.io/api/core/v1"

	"ascend-operator/pkg/ranktable/utils"
)

// FileManager is used to write ranktable to file and delete.
type FileManager interface {
	WriteToFile() error
	DeleteFile() error
}

// RankTableGenerator is used to generate ranktable.
type RankTableGenerator interface {
	FileManager
	GetNeedGenerate() bool
	SetStatus(utils.RankTableStatus)
	GetStatus() utils.RankTableStatus
	AddPod(*v1.Pod) error
	DeletePod()
	PodSetChanged(pods []*v1.Pod) bool
	GatherServerList()
	ToString() (string, error)
	GetConfigmapExist() utils.ConfigmapCheck
	SetConfigmapExist(utils.ConfigmapCheck)
	GetTimeStamp() uint64
	SetTimeStamp(uint64)
	GetConfigmapStatus() utils.RankTableStatus
	SetConfigmapStatus(utils.RankTableStatus)
	GetFileStatus() utils.RankTableStatus
	SetFileStatus(utils.RankTableStatus)
	Lock()
	Unlock()
	GetSpBlockNum() int
	SetSpBlockNum(int)
}
