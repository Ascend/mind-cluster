/* Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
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
	"os"
	"testing"

	"github.com/smartystreets/goconvey/convey"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	"ascend-common/faultdetection/access/inprocess"
	"ascend-common/faultdetection/devmgr"
	"ascend-common/faultdetection/framework"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/config"
)

// TestMain initializes hwlog so the config degrade path can log.
func TestMain(m *testing.M) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	os.Exit(m.Run())
}

// TestGenerationForRoutesDevType pins the generation factory: the 950
// DevType hits the Ascend950 generation, an unregistered type errors.
func TestGenerationForRoutesDevType(t *testing.T) {
	convey.Convey("generation factory", t, func() {
		convey.Convey("the 950 DevType hits the Ascend950 generation", func() {
			generation, err := GenerationFor(api.Ascend910A5)
			convey.So(err, convey.ShouldBeNil)
			// the profile assembles the collector over the reader, so the
			// dmgr custody must be in place first
			generation.SetDmgr(&devmanager.DeviceManagerMock{DevType: api.Ascend910A5})
			frames := testFrameService(t, npu.DomainName)
			convey.So(generation.Profile(config.Empty(), []framework.Reporter{frames}).Name(), convey.ShouldEqual, "Ascend950")
		})
		convey.Convey("an unregistered type errors", func() {
			_, err := GenerationFor("unknown")
			convey.So(err, convey.ShouldNotBeNil)
		})
	})
}

// TestDeviceDomain verifies the NPU capability layer common base over the
// device manager mock: assembly picks the generation by the manager device
// type, enumeration runs through the generation, the profile comes from
// the generation, and the config source is always available.
func TestDeviceDomain(t *testing.T) {
	convey.Convey("npu device domain", t, func() {
		mgr := &devmanager.DeviceManagerMock{DevType: api.Ascend910A5}
		// the start entry hands the domain the whole assembled options; the
		// domain picks its own manager and code path off them
		opts := &devmgr.StartOptions{Managers: devmgr.Managers{Npu: mgr}}

		convey.Convey("assembly picks the generation and enumerates via it", func() {
			domain, err := NewDeviceDomain(opts)
			convey.So(err, convey.ShouldBeNil)

			devices, enumErr := domain.EnumerateDevices()
			convey.So(enumErr, convey.ShouldBeNil)
			convey.So(devices, convey.ShouldHaveLength, 1)
			convey.So(devices[0].DeviceID, convey.ShouldEqual, "0")
			convey.So(devices[0].Name, convey.ShouldEqual, "npu-1")
			convey.So(devices[0].Type, convey.ShouldEqual, api.Ascend910A5)
			convey.So(devices[0].Attributes["logicID"], convey.ShouldEqual, int64(0))
			convey.So(devices[0].Attributes["phyID"], convey.ShouldEqual, int64(1))
		})
		convey.Convey("profile comes from the generation", func() {
			domain, err := NewDeviceDomain(opts)
			convey.So(err, convey.ShouldBeNil)
			frames := testFrameService(t, npu.DomainName)
			profile, profileErr := domain.Profile([]framework.Reporter{frames})
			convey.So(profileErr, convey.ShouldBeNil)
			convey.So(profile.Name(), convey.ShouldEqual, "Ascend950")
		})
		convey.Convey("an unregistered device type fails the assembly", func() {
			mgr.DevType = "unknown"
			domain, err := NewDeviceDomain(opts)
			convey.So(domain, convey.ShouldBeNil)
			convey.So(err, convey.ShouldNotBeNil)
		})
		convey.Convey("config falls back to the domain default", func() {
			domain, err := NewDeviceDomain(opts)
			convey.So(err, convey.ShouldBeNil)
			convey.So(domain.Config(), convey.ShouldNotBeNil)
		})
		convey.Convey("a missing manager fails the assembly", func() {
			domain, err := NewDeviceDomain(&devmgr.StartOptions{})
			convey.So(domain, convey.ShouldBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, "device manager is not set")
		})
	})
}

func testFrameService(t *testing.T, domain string) *inprocess.FrameService {
	t.Helper()
	frames, err := inprocess.NewFrameService(context.Background(), domain, 4)
	if err != nil {
		t.Fatal(err)
	}
	return frames
}
