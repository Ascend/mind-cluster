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

// Package statistics main test for om
package om

import (
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/stretchr/testify/assert"

	"taskd/common/constant"
	"taskd/common/utils"
	"taskd/framework_backend/manager/infrastructure/storage"
	"taskd/toolkit_backend/net/common"
)

func TestSwitchNicProcessMsg(t *testing.T) {
	patches := gomonkey.NewPatches()
	t.Run("get msg is nil", func(t *testing.T) {
		called := false
		patches.ApplyFunc(doSwitchNic, func(ranks []int, ops []bool) (string, error) {
			called = true
			return "", nil
		})
		defer patches.Reset()
		SwitchNicProcessMsg(nil)
		assert.False(t, called)
	})
	t.Run("get msg is ok", func(t *testing.T) {
		defer patches.Reset()
		called := false
		patches.ApplyFunc(doSwitchNic, func(ranks []int, ops []bool) (string, error) {
			called = true
			return "", nil
		}).ApplyFunc(notifySwitchNicResult, func(result, uid string) {})
		msgBody := &storage.MsgBody{
			Extension: map[string]string{
				constant.SwitchNicUUID: "123",
				constant.GlobalRankKey: utils.ObjToString([]string{"0", "1"}),
				constant.GlobalOpKey:   utils.ObjToString([]bool{true, true}),
			},
		}
		msg := &common.Message{
			Body: utils.ObjToString(msgBody),
		}
		SwitchNicProcessMsg(msg)
		assert.True(t, called)
	})
}
