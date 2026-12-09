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

// Package publicfault main test for public fault
package publicfault

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"ascend-common/common-utils/hwlog"
)

var (
	testErr = errors.New("test error")

	faultKey1 string
	faultKey2 string
	faultKey3 string
	faultKey4 string
)

const (
	testFilePath = "./testCfg.json"

	testId1         = "11937763019253715778"
	testId2         = "11937763019253715800"
	testTimeStamp   = 1739866717000
	testResource1   = "resource1"
	testResource2   = "resource2"
	testFaultCode   = "000000001"
	testNodeName1   = "node1"
	testNodeName2   = "node2"
	testNodeSN1     = "node1-sn"
	testNodeSN2     = "node2-sn"
	testDescription = "fault description"
)

func TestMain(m *testing.M) {
	if err := setup(); err != nil {
		return
	}
	faultKey1 = testResource1 + testId1
	faultKey2 = testResource2 + testId2
	faultKey3 = testResource1 + testId2
	faultKey4 = testResource2 + testId1
	code := m.Run()
	teardown()
	fmt.Printf("exit_code = %v\n", code)
}

func setup() error {
	return initLog()
}

func initLog() error {
	logConfig := &hwlog.LogConfig{
		OnlyToStdout: true,
	}
	if err := hwlog.InitRunLogger(logConfig, context.Background()); err != nil {
		fmt.Printf("init hwlog failed, %v\n", err)
		return errors.New("init hwlog failed")
	}
	return nil
}

func teardown() {
	err := os.Remove(testFilePath)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		fmt.Printf("remove file %s failed, %v\n", testFilePath, err)
	}
}
