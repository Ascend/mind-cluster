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

package config

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/framework/flush"
	"ascend-common/faultdetection/npu"
)

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

// interface conformance: the config serves as both the config source and
// the snapshot it yields
var (
	_ common.ConfigSnapshot = (*Config)(nil)
	_ common.ConfigSource   = (*Config)(nil)
)

// testConfig is a small hand-built configuration over the static level
// vocabulary: two codes, one per extreme of the vocabulary.
func testConfig() *Config {
	return newConfig(&common.FaultCodeTable{Codes: map[string]string{
		"80e21007": "NotHandleFault",
		"80e3a201": "SeparateNPU",
	}}, staticLevelTable())
}

func TestLevelOfUnknownCode(t *testing.T) {
	cfg := &Config{StaticConfigSource: common.NewStaticConfigSource(nil, staticLevelTable(), "", nil)}
	for severity, want := range map[string]string{
		npu.SeveritySuggestion: npu.LevelNotHandleFault,
		npu.SeverityMinor:      npu.LevelNotHandleFault,
		"Major":                npu.UnknownCodeLevel,
		"":                     npu.UnknownCodeLevel,
	} {
		if level, ok := cfg.LevelOf("12345678", severity); ok || level != want {
			t.Errorf("unlisted fault with severity %q: got (%q, %v), want (%q, false)", severity, level, ok, want)
		}
	}
}

// TestCurrentSnapshotResolvesUnknownCodes pins the snapshot-level unknown
// routing: the view Current delivers resolves an unconfigured code to the
// UnknownCodeLevel fail-safe (the ok flag stays false — the miss stays
// visible), so the snapshot's consumers never branch on the miss.
func TestCurrentSnapshotResolvesUnknownCodes(t *testing.T) {
	snapshot := testConfig().Current()
	level, ok := snapshot.LevelOf("12345678", "")
	if ok {
		t.Fatal("the unconfigured code must stay a miss on the delivered snapshot")
	}
	if level != npu.UnknownCodeLevel {
		t.Errorf("unknown-code level = %q, want %q", level, npu.UnknownCodeLevel)
	}
}

func TestNPUSeverityFallbackOnLanding(t *testing.T) {
	loaded := NewConfig("data/faultCode.json").Current()
	empty := Empty().Current()
	tests := []struct {
		name     string
		config   common.ConfigSnapshot
		code     int64
		severity string
		want     string
	}{
		{"configured code wins", loaded, 0x110001024, npu.SeverityMinor, "PreSeparateNPU"},
		{"unlisted chip suggestion", loaded, 0x12345678, npu.SeveritySuggestion, npu.LevelNotHandleFault},
		{"network minor over empty table", empty, npu.UboePortDownCode, npu.SeverityMinor, npu.LevelNotHandleFault},
		{"network major over empty table", empty, npu.UboePortDownCode, "Major", npu.UnknownCodeLevel},
		{"chip critical over empty table", empty, 0x12345678, "Critical", npu.UnknownCodeLevel},
		{"synthetic network code", empty, 0x110001024, "", npu.UnknownCodeLevel},
		{"unrecognized severity", empty, npu.UBPortDownCode, "unknown", npu.UnknownCodeLevel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dev := &common.DeviceStatus{Faults: make(map[string][]common.FaultRecord)}
			event := common.FaultEvent{Code: npu.FormatFaultCode(tt.code), Severity: tt.severity}
			flush.Land(dev, event, tt.config)
			rec := dev.Faults[npu.FormatFaultCode(tt.code)][0]
			if rec.StaticLevel != tt.want || rec.RescheduleLevel != tt.want || rec.Severity != tt.severity {
				t.Fatalf("unexpected record: %+v, want level %q", rec, tt.want)
			}
		})
	}
}

func TestNPUSeverityRefreshesAnExistingUnknownFault(t *testing.T) {
	cfg := Empty().Current()
	dev := &common.DeviceStatus{Faults: make(map[string][]common.FaultRecord)}
	event := common.FaultEvent{Code: npu.FormatFaultCode(npu.UBPortDownCode), OccurTime: 100}
	flush.Land(dev, event, cfg)

	event.OccurTime = 200
	event.Severity = npu.SeverityMinor
	flush.Land(dev, event, cfg)
	if got := dev.Faults[event.Code][0].RescheduleLevel; got != npu.LevelNotHandleFault {
		t.Fatalf("minor fault level = %q, want %q", got, npu.LevelNotHandleFault)
	}
	event.Severity = ""
	flush.Land(dev, event, cfg)
	records := dev.Faults[event.Code]
	if len(records) != 1 || records[0].FirstOccurTime != 100 || records[0].Severity != "" ||
		records[0].StaticLevel != npu.UnknownCodeLevel || records[0].RescheduleLevel != npu.UnknownCodeLevel {
		t.Fatalf("unexpected records: %+v", records)
	}
	records[0].RescheduleLevel = "ManuallySeparateNPU"
	event.Severity = "Major"
	flush.Land(dev, event, cfg)
	if records[0].StaticLevel != npu.UnknownCodeLevel || records[0].RescheduleLevel != npu.UnknownCodeLevel {
		t.Fatalf("repeated occurrence did not replace both levels: %+v", records[0])
	}
}

func TestLevelVocabularyExposure(t *testing.T) {
	cfg := testConfig()
	// the vocabulary rides the config: ranking and health atoms for the
	// domain health rules, kept over the degrade states
	levels := cfg.Levels()
	if got, err := levels.MostSeriousOf([]string{"SubHealthFault", "NotHandleFault"}); err != nil || got != "SubHealthFault" {
		t.Errorf("MostSeriousOf = %q, want SubHealthFault", got)
	}
	if level, ok := levels.Level("NotHandleFault"); !ok || !level.Healthy {
		t.Errorf("Level(NotHandleFault) = (%v, %v), want healthy", level, ok)
	}
	if level, ok := levels.Level("SeparateNPU"); !ok || level.Healthy {
		t.Errorf("Level(SeparateNPU) = (%v, %v), want unhealthy", level, ok)
	}
}

func TestPlaneOf(t *testing.T) {
	cfg := testConfig()
	cases := map[int64]string{
		0x81078603:  npu.PlaneParameter, // link down
		0x81078607:  npu.PlaneParameter, // UBoE port down
		0x110000002: npu.PlaneParameter, // UBoE sub-health precise code
		0x110001024: npu.PlaneParameter, // UBoE pre-separate precise code
		0x81B18603:  npu.PlaneHyperPlane,
		0x020001002: npu.PlaneHyperPlane,
		0x020000002: npu.PlaneHyperPlane,
		0x80E21007:  npu.PlaneChip, // known chip code
		0x12345678:  npu.PlaneChip, // unknown code falls back to chip
	}
	for code, want := range cases {
		if got := cfg.PlaneOf(code); got != want {
			t.Errorf("PlaneOf(%08x) = %q, want %q", code, got, want)
		}
	}
}

func TestUBoEPreciseCode(t *testing.T) {
	cfg := testConfig()
	cases := map[int]int64{
		1: 0x110000002, // 1 down port -> sub-health
		2: 0x110001024, // 2 down ports -> pre-separate
		0: 0,           // no down port: no precise code
		3: 0,           // >2 down ports: no precise code, raw code kept
	}
	for downCnt, want := range cases {
		if got := cfg.UBoEPreciseCode(downCnt); got != want {
			t.Errorf("UBoEPreciseCode(%d) = %#x, want %#x", downCnt, got, want)
		}
	}
	if got := cfg.UBoEPreciseCodes(); !slices.Equal(got, []int64{0x110000002, 0x110001024}) {
		t.Errorf("UBoEPreciseCodes() = %x, want the derived codes in ascending order", got)
	}
}

func TestEmptyConfigRoutesAllCodesThroughUnknownPath(t *testing.T) {
	cfg := Empty()
	assertUnknownCodePath(t, cfg)
	// the empty config keeps the static level vocabulary: ranking still works
	if got, err := cfg.Levels().MostSeriousOf([]string{"SubHealthFault"}); err != nil || got != "SubHealthFault" {
		t.Errorf("empty config must keep the static vocabulary, ranking gave %q", got)
	}
}

func TestNewConfigDegradesOnUnreadableOrInvalidFile(t *testing.T) {
	dir := t.TempDir()
	invalid := filepath.Join(dir, "invalid.json")
	if err := os.WriteFile(invalid, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(dir, "missing.json"), invalid} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			cfg := NewConfig(path)
			assertUnknownCodePath(t, cfg)
			if got, ok := cfg.Levels().Level("NotHandleFault"); !ok || !got.Healthy {
				t.Errorf("degraded config lost the level vocabulary: %+v, %t", got, ok)
			}
		})
	}
}

func TestConfigLoadSwapsSnapshotAsWhole(t *testing.T) {
	cfg := NewConfig("data/faultCode.json")
	old := cfg.Current()

	// a degraded reload installs a new validated snapshot as one whole
	cfg.Load("data/no-such-codes.json")
	reloaded := cfg.Current()
	if reloaded == nil {
		t.Fatal("the degraded reload must still install a validated snapshot")
	}
	if _, ok := reloaded.LevelOf("80E21007", ""); ok {
		t.Error("the degraded reload must know no code")
	}
	// an already delivered snapshot is never mutated by a later load
	if level, ok := old.LevelOf("80E21007", ""); !ok || level != "NotHandleFault" {
		t.Errorf("delivered snapshot must stay immutable, LevelOf gave (%q, %v)", level, ok)
	}

	// a successful reload restores the full configuration
	cfg.Load("data/faultCode.json")
	restored := cfg.Current()
	if level, ok := restored.LevelOf("80E21007", ""); !ok || level != "NotHandleFault" {
		t.Errorf("LevelOf(80E21007) = (%q, %v), want (NotHandleFault, true)", level, ok)
	}
}

func TestCurrentReturnsImmutableSnapshot(t *testing.T) {
	cfg := testConfig()
	snapshot := cfg.Current()
	// queries through the returned snapshot equal direct queries
	if got, err := snapshot.Levels().MostSeriousOf([]string{"NotHandleFault"}); err != nil || got != "NotHandleFault" {
		t.Errorf("snapshot query = %q, want %q", got, "NotHandleFault")
	}
	// the delivered snapshot stays valid while the config reloads: a later
	// load never mutates an already delivered snapshot
	cfg.Load("data/no-such-codes.json")
	if got, err := snapshot.Levels().MostSeriousOf([]string{"NotHandleFault"}); err != nil || got != "NotHandleFault" {
		t.Errorf("delivered snapshot query after a reload = %q, want %q", got, "NotHandleFault")
	}
}

func TestCurrentDetachesBothConfigTables(t *testing.T) {
	codes := &common.FaultCodeTable{Codes: map[string]string{"80e21007": npu.LevelNotHandleFault}}
	cfg := newConfig(codes, staticLevelTable())
	snapshot := cfg.Current()

	codes.Codes["80e21007"] = npu.UnknownCodeLevel
	if level, ok := snapshot.LevelOf("80E21007", ""); !ok || level != npu.LevelNotHandleFault {
		t.Errorf("snapshot code level = (%q, %v), want (%q, true)", level, ok, npu.LevelNotHandleFault)
	}

	snapshot.Levels().Levels[0].Healthy = false
	if level, ok := cfg.Levels().Level(npu.LevelNotHandleFault); !ok || !level.Healthy {
		t.Errorf("source configuration level = (%+v, %v), want the original healthy level", level, ok)
	}
}

func TestLoadValidFile(t *testing.T) {
	cfg := NewConfig("data/faultCode.json")
	if cfg == nil {
		t.Fatal("Load returned nil")
	}
	// one representative code of each of the 8 groups
	cases := map[int64]string{
		0x80E21007:  "NotHandleFault",
		0x81A3880C:  "SubHealthFault",
		0x80C98008:  "RestartRequest",
		0x8C204E00:  "RestartBusiness",
		0xB4060011:  "RestartBusiness",
		0x8C0E4E00:  "FreeRestartNPU",
		0x8C03A000:  "RestartNPU",
		0x110001024: "PreSeparateNPU",
		0x80E3A201:  "SeparateNPU",
		0xA2301001:  "SeparateNPU",
	}
	for code, want := range cases {
		got, ok := cfg.LevelOf(strconv.FormatInt(code, 16), "")
		if !ok || got != want {
			t.Errorf("LevelOf(%08x) = (%q, %v), want (%q, true)", code, got, ok, want)
		}
	}
	for code, want := range map[string]string{"020001002": "SeparateNPU", "020000002": "SubHealthFault"} {
		if got, ok := cfg.LevelOf(code, ""); !ok || got != want {
			t.Errorf("LevelOf(%s) = (%q, %v), want (%q, true)", code, got, ok, want)
		}
	}
}

func TestLoadUsesConfiguredGroup(t *testing.T) {
	levels := &common.FaultLevelTable{Levels: []common.FaultLevel{
		{Name: "SeparateNPU", Severity: 8, Group: "Isolation"},
	}}
	cfg := newConfig(nil, levels)
	codePath := writeFaultCodeFile(t, `{"Isolation":["80E3A201"],"Unknown":["80E21007"]}`)
	if err := cfg.LoadCodeTable(codePath, levels); err != nil {
		t.Fatal(err)
	}
	if got, ok := cfg.StaticConfigSource.LevelOf("80E3A201", ""); !ok || got != "SeparateNPU" {
		t.Errorf("raw code level = (%q, %v), want (SeparateNPU, true)", got, ok)
	}
	if err := cfg.PostProcessCodeTable(levels); err != nil {
		t.Fatal(err)
	}
	if got, ok := cfg.LevelOf("80e3a201", ""); !ok || got != "SeparateNPU" {
		t.Errorf("configured code level = (%q, %v), want (SeparateNPU, true)", got, ok)
	}
	if _, ok := cfg.LevelOf("80e21007", ""); ok {
		t.Error("loaded a code from an undefined group")
	}
}

func TestLoadRejectsDuplicateCodes(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"same group", `{"NotHandleFaultCodes":["80E21007","80E21007"]}`},
		{"across groups", `{"NotHandleFaultCodes":["80E21007"],"RestartNPUCodes":["80E21007"]}`},
		{"different case", `{"NotHandleFaultCodes":["80E21007"],"RestartNPUCodes":["80e21007"]}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := NewConfig("data/faultCode.json")
			cfg.Load(writeFaultCodeFile(t, test.data))
			assertUnknownCodePath(t, cfg)
			if _, ok := cfg.Levels().Level(npu.LevelNotHandleFault); !ok {
				t.Fatal("duplicate codes must retain the built-in level table")
			}
		})
	}
}

func TestFaultCodeLookupPreservesLeadingZeros(t *testing.T) {
	codePath := writeFaultCodeFile(t, `{"SubHealthFaultCodes":["020001002"],"SeparateNPUCodes":["20001002"]}`)
	cfg := NewConfig(codePath)
	for code, want := range map[string]string{"020001002": "SubHealthFault", "20001002": "SeparateNPU"} {
		if got, ok := cfg.LevelOf(code, ""); !ok || got != want {
			t.Errorf("LevelOf(%q) = (%q, %v), want (%q, true)", code, got, ok, want)
		}
	}
}

func TestLoadAppliesParameterPlaneLevels(t *testing.T) {
	codePath := writeFaultCodeFile(t, `{
		"RestartNPUCodes":["81078603"],
		"SubHealthFaultCodes":["110000002"],
		"PreSeparateNPUCodes":["110001024"]
	}`)
	cfg := NewConfig(codePath)
	for code, want := range map[string]string{
		"81078603":  "NotHandleFault",
		"110000002": "SubHealthFault",
		"110001024": "PreSeparateNPU",
	} {
		if got, ok := cfg.LevelOf(code, ""); !ok || got != want {
			t.Errorf("LevelOf(%s) = (%q, %v), want (%q, true)", code, got, ok, want)
		}
	}
}

func writeFaultCodeFile(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "faultCode.json")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// assertUnknownCodePath asserts the degrade semantics: the degraded
// configuration knows no code, so every LevelOf caller routes through
// npu.UnknownCodeLevel.
func assertUnknownCodePath(t *testing.T, cfg *Config) {
	t.Helper()
	if level, ok := cfg.LevelOf("80E21007", ""); ok {
		t.Errorf("degraded config must know no code, LevelOf gave (%q, %v)", level, ok)
	}
}
