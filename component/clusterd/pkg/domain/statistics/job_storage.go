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

// Package statistics a series of pg storage function
package statistics

import (
	"sync"

	"k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/common-utils/hwlog"
)

// Manager is statistics manager for job
type Manager struct {
	jobMap      map[string]v1.Object
	jobMapMutex sync.RWMutex
	maxCapacity int
}

const (
	initJobNum = 100
)

var (
	jobManager *Manager
)

func init() {
	jobManager = &Manager{
		jobMap:      make(map[string]v1.Object, initJobNum),
		maxCapacity: maxCMJobStatisticNum,
	}
}

// SaveJob save Job with lock, Please do not add time-consuming code
func SaveJob(job v1.Object) {
	if job == nil {
		hwlog.RunLog.Error("jobInfo is nil")
		return
	}
	jobManager.jobMapMutex.Lock()
	defer jobManager.jobMapMutex.Unlock()
	if len(jobManager.jobMap) >= jobManager.maxCapacity {
		hwlog.RunLog.Warnf(
			"jobMap length will exceed %d, namespace=%s, name=%s save failed",
			jobManager.maxCapacity,
			job.GetNamespace(),
			job.GetName(),
		)
		return
	}
	key := string(job.GetUID())
	jobManager.jobMap[key] = job
}

// DeleteJob delete Job with lock, Please do not add time-consuming code
func DeleteJob(job v1.Object) {
	if job == nil {
		hwlog.RunLog.Error("jobInfo is nil")
		return
	}
	jobManager.jobMapMutex.Lock()
	defer jobManager.jobMapMutex.Unlock()
	key := string(job.GetUID())
	delete(jobManager.jobMap, key)
}

// GetJob get Job with lock, Please do not add time-consuming code
func GetJob(key string) v1.Object {
	jobManager.jobMapMutex.RLock()
	defer jobManager.jobMapMutex.RUnlock()
	return jobManager.jobMap[key]
}
