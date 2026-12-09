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

package publicfault

import (
	"context"
	"errors"
	"fmt"
	"nodeD/pkg/common"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/hwlog"
	"nodeD/pkg/grpcclient"
	"nodeD/pkg/grpcclient/pubfault"
)

func init() {
	config := hwlog.LogConfig{
		OnlyToStdout: true,
	}
	if err := hwlog.InitRunLogger(&config, context.Background()); err != nil {
		fmt.Printf("%v", err)
	}
}

func TestNewGrpcReporter(t *testing.T) {
	convey.Convey("Test NewGrpcReporter", t, func() {
		convey.Convey("test success case", func() {
			reporter := NewGrpcReporter()
			convey.So(reporter, convey.ShouldNotBeNil)
		})
	})
}

func TestReport(t *testing.T) {
	convey.Convey("Test Report", t, func() {
		convey.Convey("case fcInfo is nil", func() {
			reporter := &GrpcReporter{}
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			clientNewCalled := false
			patches.ApplyFunc(grpcclient.New, func(_ string) (*grpcclient.Client, error) {
				clientNewCalled = true
				return &grpcclient.Client{}, nil
			})
			reporter.Report(nil)
			convey.So(clientNewCalled, convey.ShouldBeFalse)
		})
		convey.Convey("case reporter client is nil", func() {
			reporter := &GrpcReporter{}
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			clientNewCalled := false
			patches.ApplyFunc(grpcclient.New, func(_ string) (*grpcclient.Client, error) {
				clientNewCalled = true
				return &grpcclient.Client{}, nil
			}).ApplyMethodReturn(&grpcclient.Client{}, "SendToPubFaultCenter",
				&pubfault.RespStatus{}, errors.New(""))
			reporter.Report(&common.FaultAndConfigInfo{
				PubFaultInfo: []*pubfault.PublicFaultRequest{{}},
			})
			convey.So(clientNewCalled, convey.ShouldBeTrue)
		})
	})
}

func TestGrpcReporter_Init(t *testing.T) {
	convey.Convey("Test Init", t, func() {
		reporter := &GrpcReporter{}
		err := reporter.Init()
		convey.So(err, convey.ShouldBeNil)
	})
}
