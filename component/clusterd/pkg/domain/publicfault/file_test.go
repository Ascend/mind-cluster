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

// Package publicfault test for public fault file util
package publicfault

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/utils"
)

var (
	testFaultCfg = `
{
  "publicFaultCode": {
    "NotHandleFaultCodes":[
      "code1"
    ],
    "SubHealthFaultCodes":[
      "code2"
    ],
    "SeparateNPUCodes":[
      "code3"
    ]
  },
  "publicFaultResource": [
    "CCAE", "fd-online", "pingmesh"
  ]
}
`
)

func TestLoadPubFaultCfgFromFile(t *testing.T) {
	prepareFaultCfg(t)
	convey.Convey("test func LoadPubFaultCfgFromFile success", t, testLoadConfig)
	convey.Convey("test func LoadPubFaultCfgFromFile failed, load file error", t, testLoadConfigErrLoadFile)
	convey.Convey("test func LoadPubFaultCfgFromFile failed, unmarshal error", t, testLoadConfigErrUnmarshal)
}

func prepareFaultCfg(t *testing.T) {
	const mode644 = 0644
	err := os.WriteFile(testFilePath, []byte(testFaultCfg), mode644)
	if err != nil {
		t.Error(err)
	}
}

func testLoadConfig() {
	err := LoadPubFaultCfgFromFile(testFilePath)
	convey.So(err, convey.ShouldBeNil)
}

func testLoadConfigErrLoadFile() {
	p1 := gomonkey.ApplyFuncReturn(utils.LoadFile, nil, testErr)
	defer p1.Reset()
	err := LoadPubFaultCfgFromFile(testFilePath)
	convey.So(err, convey.ShouldResemble, fmt.Errorf("load fault config from <%s> failed", testFilePath))
}

func testLoadConfigErrUnmarshal() {
	p1 := gomonkey.ApplyFuncReturn(json.Unmarshal, testErr)
	defer p1.Reset()
	err := LoadPubFaultCfgFromFile(testFilePath)
	convey.So(err, convey.ShouldResemble, fmt.Errorf("unmarshal from <%s> failed", path.Base(testFilePath)))
}
