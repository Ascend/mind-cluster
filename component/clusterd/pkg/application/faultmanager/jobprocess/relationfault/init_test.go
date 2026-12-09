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

// Package relationfault contain relation fault process
package relationfault

import (
	"testing"

	"ascend-common/common-utils/hwlog"
)

func TestMain(m *testing.M) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, nil)
	initConfig()
	m.Run()
}

func initConfig() {
	relationFilePath := "../../../../../build/relationFaultCustomization.json"
	if fileBytes := LoadConfigFromFile(relationFilePath); fileBytes != nil {
		initRelationFaultStrategies(fileBytes)
		initRelationFaultCodesMap()
	}
	durationFilePath := "../../../../../build/faultDuration.json"
	if fileBytes := LoadConfigFromFile(durationFilePath); fileBytes != nil {
		initFaultDuration(fileBytes)
		initFaultCodeTimeOutMap()
	}
}
