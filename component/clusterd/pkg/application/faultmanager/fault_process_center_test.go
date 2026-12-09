// Copyright 2024-2025 Huawei Technologies Co., Ltd.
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

// Package faultmanager contain fault process
package faultmanager

import (
	"testing"
	"time"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/application/faultmanager/cmprocess/stresstest"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/faultdomain/collector"
)

func TestMain(m *testing.M) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, nil)
	m.Run()
}

func TestCallbackForReportUceInfo(t *testing.T) {
	t.Run("TestCallbackForReportUceInfo", func(t *testing.T) {
		infos := make([]constant.ReportRecoverInfo, 0)
		infos = append(infos, constant.ReportRecoverInfo{})
		CallbackForReportRetryInfo(infos)
	})
}

func TestCallbackForReportNoRetryInfo(t *testing.T) {
	t.Run("CallbackForReportNoRetryInfo", func(t *testing.T) {
		currentTime := time.Now().UnixMilli()
		CallbackForReportNoRetryInfo("job1", []string{"pod1"}, currentTime)
		reportTime := collector.ReportInfoCollector.GetSingleProcessFaultReportTime("job1", "pod1")
		if reportTime != currentTime {
			t.Error("report no retry info failed")
		}
	})
}

func TestRegister(t *testing.T) {
	t.Run("TestRegister", func(t *testing.T) {
		GlobalFaultProcessCenter.Register(make(chan int, 1), constant.AllProcessType)
		GlobalFaultProcessCenter.Register(make(chan int, 1), constant.DeviceProcessType)
		GlobalFaultProcessCenter.Register(make(chan int, 1), constant.NodeProcessType)
		GlobalFaultProcessCenter.Register(make(chan int, 1), constant.SwitchProcessType)
		GlobalFaultProcessCenter.Register(make(chan int, 1), constant.DpuProcessType)
	})
}

func TestFilterStressTestFault(t *testing.T) {
	t.Run("TestFilterStressTestFault, set filter ok", func(t *testing.T) {
		FilterStressTestFault("job", []string{"node"}, true)
		defer FilterStressTestFault("job", []string{"node"}, false)
		if stresstest.StressTestProcessor == nil {
			t.Error("TestFilterStressTestFault fail")
		}
	})
}
