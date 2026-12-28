/*
 *  Copyright 2026 Huawei Technologies Co., Ltd.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

// Package devmanager for device driver manager
package devmanager

import (
	"errors"
	"testing"

	"github.com/smartystreets/goconvey/convey"

	"ascend-common/devmanager/dcmi"
)

type freqReducDcMgrStub struct {
	dcmi.DcV2DriverInterface
	cause      uint64
	err        error
	calls      int
	gotLogicID int32
}

func (f *freqReducDcMgrStub) DcGetAICoreFreqReducCause(logicID int32) (uint64, error) {
	f.calls++
	f.gotLogicID = logicID
	return f.cause, f.err
}

func TestDeviceManagerV2GetAICoreFreqReducCause(t *testing.T) {
	convey.Convey("TestDeviceManagerV2GetAICoreFreqReducCause", t, func() {
		convey.Convey("DcMgr returns raw cause", func() {
			stub := &freqReducDcMgrStub{cause: (uint64(1) << 40) + 4}
			dm := &DeviceManagerV2{DcMgr: stub}
			cause, err := dm.GetAICoreFreqReducCause(5)
			convey.So(err, convey.ShouldBeNil)
			convey.So(cause, convey.ShouldEqual, (uint64(1)<<40)+4)
			convey.So(stub.calls, convey.ShouldEqual, 1)
			convey.So(stub.gotLogicID, convey.ShouldEqual, int32(5))
		})

		convey.Convey("DcMgr error is passed through", func() {
			sentinel := errors.New("dcmi failed")
			stub := &freqReducDcMgrStub{err: sentinel}
			dm := &DeviceManagerV2{DcMgr: stub}
			cause, err := dm.GetAICoreFreqReducCause(7)
			convey.So(cause, convey.ShouldEqual, uint64(0))
			convey.So(errors.Is(err, sentinel), convey.ShouldBeTrue)
		})
	})
}
