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

package correlate

import (
	"context"
	"errors"
	"testing"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
	"ascend-common/faultdetection/npu/adapter"
	"ascend-common/faultdetection/npu/config"
)

// Test vocabulary: the raw code and the two precise codes of the family,
// with their level names in the sample code file.
const (
	testRawCode     = npu.UboePortDownCode
	testSubHealth   = int64(0x110000002)
	testPreSeparate = int64(0x110001024)
	testSubLevel    = "SubHealthFault"
	testPreLevel    = "PreSeparateNPU"
)

// testCfg builds the domain config over the sample code file, so the
// precise codes resolve to their real levels.
func testCfg() *config.Config {
	return config.NewConfig("../config/data/faultCode.json")
}

// newUboeDev builds one empty device state.
func newUboeDev() *common.DeviceStatus {
	return &common.DeviceStatus{Domain: "npu", ID: "0",
		Faults: map[string][]common.FaultRecord{}}
}

func landUboeRaw(dev *common.DeviceStatus) {
	record := common.FaultRecord{Code: npu.FormatFaultCode(testRawCode), Origin: common.OriginRaw,
		FirstOccurTime: 1000, StaticLevel: "NotHandleFault",
		RescheduleLevel: "NotHandleFault"}
	dev.Faults[npu.FormatFaultCode(testRawCode)] = append(
		dev.Faults[npu.FormatFaultCode(testRawCode)], record)
}

type uboePortReader struct {
	down  int
	err   error
	reads int
}

func (r *uboePortReader) PortDownCounts(context.Context, string) (adapter.PortDownCounts, error) {
	r.reads++
	return adapter.PortDownCounts{BondingDownCnt: r.down}, r.err
}

// dropRaw removes the raw record — the flusher's recover.
func dropRaw(dev *common.DeviceStatus) {
	delete(dev.Faults, npu.FormatFaultCode(testRawCode))
}

// drive runs the correlator over the device table the way the framework
// does: once per cycle, the cycle carrying the config snapshot.
func drive(c *UboeCorrelator, cfg *config.Config,
	dev *common.DeviceStatus) error {
	cycle := &common.CycleData{Config: cfg.Current()}
	return c.Correlate(context.Background(),
		map[string]*common.DeviceStatus{dev.ID: dev}, cycle)
}

// derived returns the derived-origin record of the code, nil when absent.
func derived(dev *common.DeviceStatus, code int64) *common.FaultRecord {
	for i, rec := range dev.Faults[npu.FormatFaultCode(code)] {
		if rec.Origin == common.OriginDerived {
			return &dev.Faults[npu.FormatFaultCode(code)][i]
		}
	}
	return nil
}

// TestUboeCorrelatorContractPins pins the plugin identity.
func TestUboeCorrelatorContractPins(t *testing.T) {
	c := NewUboeCorrelator(testCfg(), nil)
	if c.Name() != "npu/uboe-correlator" {
		t.Errorf("name = %q, want npu/uboe-correlator", c.Name())
	}
	if c.Order() != 100 {
		t.Errorf("order = %d, want 100", c.Order())
	}
}

// TestUboeCorrelatorDerivesSubHealth pins the count routing: one down port
// derives the sub-health precise code with the origin mark,
// while the pre-separate code stays absent.
func TestUboeCorrelatorDerivesSubHealth(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	cfg := testCfg()
	c := NewUboeCorrelator(cfg, &uboePortReader{down: 1})
	dev := newUboeDev()
	landUboeRaw(dev)

	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	sub := derived(dev, testSubHealth)
	if sub == nil {
		t.Fatalf("sub-health precise code not derived")
	}
	if sub.StaticLevel != testSubLevel || sub.RescheduleLevel != testSubLevel {
		t.Errorf("sub-health levels = %q/%q, want %q/%q", sub.StaticLevel,
			sub.RescheduleLevel, testSubLevel, testSubLevel)
	}
	if sub.Extensions[originCodeKey] != testRawCode {
		t.Errorf("origin mark = %v, want %#x", sub.Extensions[originCodeKey], testRawCode)
	}
	if derived(dev, testPreSeparate) != nil {
		t.Error("pre-separate precise code derived although only one port is down")
	}
}

// TestUboeCorrelatorSwapsOnCountChange pins the family convergence: a moved
// count re-routes the precise code — the old one is revoked, the new one
// produced.
func TestUboeCorrelatorSwapsOnCountChange(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	cfg := testCfg()
	ports := &uboePortReader{down: 1}
	c := NewUboeCorrelator(cfg, ports)
	dev := newUboeDev()
	landUboeRaw(dev)
	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	ports.down = 2
	ctx := context.Background()
	cycle := &common.CycleData{Config: cfg.Current()}
	if _, err := adapter.QueryPortDownCounts(ctx, cycle, ports, dev.ID); err != nil {
		t.Fatalf("cache the cycle's port snapshot: %v", err)
	}
	ports.down = 0
	if err := c.Correlate(ctx, map[string]*common.DeviceStatus{dev.ID: dev}, cycle); err != nil {
		t.Fatalf("re-correlate: %v", err)
	}
	if ports.reads != 2 {
		t.Errorf("port reads = %d, want one per cycle", ports.reads)
	}

	if derived(dev, testSubHealth) != nil {
		t.Error("the outdated sub-health precise code survived the count change")
	}
	pre := derived(dev, testPreSeparate)
	if pre == nil {
		t.Fatalf("pre-separate precise code not derived after the count change")
	}
	if pre.StaticLevel != testPreLevel {
		t.Errorf("pre-separate level = %q, want %q", pre.StaticLevel, testPreLevel)
	}
	if pre.FirstOccurTime != 1000 {
		t.Errorf("pre-separate first occur time = %d, want the raw record's 1000 "+
			"(the re-route is the same fault, not a new one)", pre.FirstOccurTime)
	}
}

func TestUboeCorrelatorPreservesDerivedFaultOnQueryFailure(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	cfg := testCfg()
	ports := &uboePortReader{down: 2, err: errors.New("port query failed")}
	c := NewUboeCorrelator(cfg, ports)
	dev := newUboeDev()
	landUboeRaw(dev)

	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate: %v", err)
	}

	if derived(dev, testSubHealth) != nil || derived(dev, testPreSeparate) != nil {
		t.Fatal("failed query derived a precise code")
	}

	ports.err = nil
	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate after successful query: %v", err)
	}
	pre := derived(dev, testPreSeparate)
	if pre == nil {
		t.Fatal("successful query did not derive pre-separation")
	}

	ports.down = 0
	ports.err = errors.New("port query failed again")
	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate after failed query: %v", err)
	}
	if derived(dev, testPreSeparate) != pre {
		t.Fatal("failed query changed the existing derived fault")
	}

	ports.err = nil
	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate after ports recovered: %v", err)
	}
	if derived(dev, testSubHealth) != nil || derived(dev, testPreSeparate) != nil {
		t.Error("derived fault survived a successful query with zero ports down")
	}
	records := dev.Faults[npu.FormatFaultCode(testRawCode)]
	if len(records) != 1 || records[0].Origin != common.OriginRaw {
		t.Errorf("raw record = %v, want untouched", records)
	}
}

// TestUboeCorrelatorRawGoneRevokesFamily pins the whole-family cleanup (the
// DP recover semantics): the raw record gone, every derived precise code
// goes with it.
func TestUboeCorrelatorRawGoneRevokesFamily(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	cfg := testCfg()
	ports := &uboePortReader{down: 2}
	c := NewUboeCorrelator(cfg, ports)
	dev := newUboeDev()
	landUboeRaw(dev)
	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate: %v", err)
	}
	if derived(dev, testPreSeparate) == nil {
		t.Fatalf("pre-separate precise code not derived")
	}

	dropRaw(dev)
	landRaw(dev, testSubHealth, 1000)
	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("re-correlate: %v", err)
	}

	if len(dev.Faults[npu.FormatFaultCode(testSubHealth)]) != 0 || len(dev.Faults[npu.FormatFaultCode(testPreSeparate)]) != 0 {
		t.Error("the derived family survived the raw record's recovery")
	}
	if ports.reads != 1 {
		t.Errorf("port reads = %d, want one while the raw fault was active", ports.reads)
	}
}

// TestUboeCorrelatorIdempotent pins the convergence stability: re-running a
// cycle neither duplicates the derived record nor resets its first
// occurrence time, and never touches the raw record (the stage contract).
func TestUboeCorrelatorIdempotent(t *testing.T) {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
	cfg := testCfg()
	c := NewUboeCorrelator(cfg, &uboePortReader{down: 1})
	dev := newUboeDev()
	landUboeRaw(dev)

	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("correlate: %v", err)
	}
	first := derived(dev, testSubHealth)
	if first == nil {
		t.Fatalf("sub-health precise code not derived")
	}

	if err := drive(c, cfg, dev); err != nil {
		t.Fatalf("re-correlate: %v", err)
	}
	records := dev.Faults[npu.FormatFaultCode(testSubHealth)]
	if len(records) != 1 {
		t.Fatalf("derived records = %d, want 1", len(records))
	}
	if records[0].FirstOccurTime != first.FirstOccurTime {
		t.Errorf("first occur time = %d, want the original %d",
			records[0].FirstOccurTime, first.FirstOccurTime)
	}

	// the raw record stays untouched (the Correlate-stage contract)
	raw := dev.Faults[npu.FormatFaultCode(testRawCode)]
	if len(raw) != 1 || raw[0].Origin != common.OriginRaw ||
		raw[0].FirstOccurTime != 1000 {
		t.Errorf("raw record = %v, want untouched", raw)
	}
}
