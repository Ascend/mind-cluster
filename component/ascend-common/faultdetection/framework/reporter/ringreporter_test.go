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

package reporter

import (
	"context"
	"os"
	"testing"

	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
)

// TestMain initializes the hwlog environment: the reporter logs the frame
// append result, the logger must exist before any test runs.
func TestMain(m *testing.M) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	os.Exit(m.Run())
}

// snapshot builds one device snapshot with the given records.
func snapshot(devID string, records ...common.FaultRecord) common.DeviceFaultSnapshot {
	faults := make([]common.FaultSnapshot, len(records))
	for i, record := range records {
		faults[i].FaultRecord = record
	}
	return common.DeviceFaultSnapshot{
		Domain:   "npu",
		DeviceID: devID,
		Health:   map[string]string{"chip": common.HealthHealthy},
		Faults: map[string][]common.FaultSnapshot{
			"100": faults,
		},
	}
}

func TestRingReporterChangeTriggeredAppend(t *testing.T) {
	ring := testFrameRing(t, 4)
	reporter := NewRingReporter(ring)
	ctx := context.Background()

	convey.Convey("first report always appends the baseline", t, func() {
		err := reporter.Report(ctx, []common.DeviceFaultSnapshot{snapshot("0")})
		convey.So(err, convey.ShouldBeNil)
		latest, ok := ring.Latest()
		convey.So(ok, convey.ShouldBeTrue)
		convey.So(latest.Version, convey.ShouldEqual, 1)
		convey.So(latest.Devices[0].Domain, convey.ShouldEqual, "npu")
	})

	convey.Convey("unchanged payload appends nothing", t, func() {
		err := reporter.Report(ctx, []common.DeviceFaultSnapshot{snapshot("0")})
		convey.So(err, convey.ShouldBeNil)
		latest, _ := ring.Latest()
		convey.So(latest.Version, convey.ShouldEqual, 1)
	})

	convey.Convey("changed payload appends the new full frame", t, func() {
		err := reporter.Report(ctx, []common.DeviceFaultSnapshot{
			snapshot("0"), snapshot("1")})
		convey.So(err, convey.ShouldBeNil)
		latest, _ := ring.Latest()
		convey.So(latest.Version, convey.ShouldEqual, 2)
		convey.So(len(latest.Devices), convey.ShouldEqual, 2)
	})
}

func TestRingReporterWithoutRing(t *testing.T) {
	reporter := NewRingReporter(nil)
	if err := reporter.Report(context.Background(), []common.DeviceFaultSnapshot{snapshot("0")}); err == nil {
		t.Fatal("report with no ring returned no error")
	}
}

func TestRingReporterFaultItemMapping(t *testing.T) {
	ring := testFrameRing(t, 4)
	reporter := NewRingReporter(ring)
	record := common.FaultRecord{
		Code:            "[0x00f10509,132333,cpu,na]",
		FirstOccurTime:  123,
		Severity:        "critical",
		RescheduleLevel: "SeparateNPU",
	}

	convey.Convey("item fields and ordering follow the published form", t, func() {
		device := snapshot("7", record)
		device.RescheduleLevels = map[string]string{"chip": "SeparateNPU"}
		err := reporter.Report(context.Background(),
			[]common.DeviceFaultSnapshot{device})
		convey.So(err, convey.ShouldBeNil)
		latest, _ := ring.Latest()
		convey.So(len(latest.Devices), convey.ShouldEqual, 1)
		convey.So(latest.Devices[0].DeviceID, convey.ShouldEqual, "7")
		convey.So(latest.Devices[0].RescheduleLevels, convey.ShouldResemble, device.RescheduleLevels)
		convey.So(latest.Devices[0].Health, convey.ShouldResemble,
			map[string]string{"chip": common.HealthHealthy})
		convey.So(latest.Devices[0].Faults, convey.ShouldResemble,
			[]common.FaultItem{{
				Code:            "[0x00f10509,132333,cpu,na]",
				Time:            123,
				Severity:        "critical",
				RescheduleLevel: "SeparateNPU",
			}})
	})
}
