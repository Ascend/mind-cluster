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

// Package statistics a series of statistic function
package statistics

import (
	"context"
	"strconv"
	"time"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/common/util"
	"clusterd/pkg/domain/statistics"
	"clusterd/pkg/interface/kube"
)

// OutputMgr output cache to cm
type OutputMgr struct{}

var (
	// GlobalJobOutputMgr is a global instance of StatisticInfo output to cm.
	GlobalJobOutputMgr *OutputMgr
)

const (
	updateStatisticFrequency = 3
)

func init() {
	GlobalJobOutputMgr = &OutputMgr{}
}

// JobOutput output cache to cm
func (c *OutputMgr) JobOutput(ctx context.Context) {
	// Create a timer that fires every 3 seconds and updates cm if the data is updated
	var lastVersion int64 = statistics.InitVersion
	ticker := time.NewTicker(updateStatisticFrequency * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			hwlog.RunLog.Info("accept stop work signal")
			return
		case <-ticker.C:
			curJobStatistic, version := statistics.JobStcMgrInst.GetAllJobStatistic()
			if version == lastVersion {
				continue
			}
			cmData := c.buildCmData(curJobStatistic)
			err := kube.UpdateOrCreateConfigMap(statistics.JobStcCMName, api.DLNamespace, cmData, nil)
			if err != nil {
				hwlog.RunLog.Errorf("update or create cm err:%v", err)
				continue
			}
			lastVersion = version
		}
	}
}

// buildCmData build cm data
func (c *OutputMgr) buildCmData(curJobStatistic constant.CurrJobStatistic) map[string]string {
	tmpSlice := make([]constant.JobStatistic, 0, len(curJobStatistic.JobStatistic))
	cmData := make(map[string]string)
	for _, jobStcV2 := range curJobStatistic.JobStatistic {
		tmpSlice = append(tmpSlice, jobStcV2.JobStatistic)
	}
	cmData[statistics.JobDataCmKey] = util.ObjToString(tmpSlice)
	cmData[statistics.TotalJobsCmKey] = strconv.Itoa(len(tmpSlice))
	return cmData
}
