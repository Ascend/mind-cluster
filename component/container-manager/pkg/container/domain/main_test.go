/* Copyright 2025 Huawei Technologies Co., Ltd.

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

package domain

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"ascend-common/common-utils/hwlog"
)

const (
	len0 = 0
	len1 = 1
	len2 = 2
	len3 = 3
	len4 = 4

	devId0   = 0
	devId1   = 1
	devId2   = 2
	devId3   = 3
	eventId0 = 0x123
	eventId1 = 0x456

	ctrId0 = "ctr0"
	ctrId1 = "ctr1"
	ctrId2 = "ctr2"
	ctrId3 = "ctr3"
	ctrId4 = "ctr4" // not exist

	jobId0 = "job0"
	jobId1 = "job1"
	jobId2 = "job2"
	jobId4 = "job4" // not exist

	peerNode1 = "peer1"
	peerNode2 = "peer2"

	testCtrNs = "moby"
)

var testErr = errors.New("test error")

func TestMain(m *testing.M) {
	if err := setup(); err != nil {
		return
	}
	code := m.Run()
	fmt.Printf("exit_code = %v\n", code)
}

func setup() error {
	if err := initLog(); err != nil {
		return err
	}
	NewDevCache([]int32{devId0, devId1, devId2, devId3})
	GetCtrInfo()
	return nil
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
