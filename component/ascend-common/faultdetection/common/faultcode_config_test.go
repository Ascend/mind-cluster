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

package common

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ascend-common/common-utils/hwlog"
)

func init() {
	hwLogConfig := hwlog.LogConfig{
		OnlyToStdout: true,
	}
	hwlog.InitRunLogger(&hwLogConfig, context.Background())
}

func TestStaticConfigSourceDefaultLevel(t *testing.T) {
	source := NewStaticConfigSource(&FaultCodeTable{Codes: map[string]string{"1": "Configured"}},
		&FaultLevelTable{}, "Fallback", nil)
	if level, ok := source.LevelOf("1", "Minor"); !ok || level != "Configured" {
		t.Fatalf("configured code: got (%q, %t)", level, ok)
	}
	if level, ok := source.LevelOf("2", "Minor"); ok || level != "Fallback" {
		t.Fatalf("unlisted code: got (%q, %t)", level, ok)
	}
}

func TestParseLevelTable(t *testing.T) {
	data := []byte(`[
		{"Name": "NotHandleFault", "Severity": 1, "Healthy": true, "Group": "NotHandleCodes"},
		{"Name": "SeparateNPU", "Severity": 2, "Healthy": false, "Group": "SeparateCodes"}
	]`)
	levels, err := ParseLevelTable(data)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(levels.Levels) != 2 {
		t.Fatalf("table holds %d levels, want 2", len(levels.Levels))
	}
	want := FaultLevel{Name: "NotHandleFault", Severity: 1, Healthy: true, Group: "NotHandleCodes"}
	if levels.Levels[0] != want {
		t.Errorf("entry 0 = %+v, want %+v", levels.Levels[0], want)
	}
	want = FaultLevel{Name: "SeparateNPU", Severity: 2, Healthy: false, Group: "SeparateCodes"}
	if levels.Levels[1] != want {
		t.Errorf("entry 1 = %+v, want %+v", levels.Levels[1], want)
	}
}

func TestParseLevelTableRejects(t *testing.T) {
	longValue := strings.Repeat("界", maxFaultLevelFieldLen+1)
	cases := []struct {
		name  string
		data  string
		error string
	}{
		{"not json", `[{`, "unmarshal fault level table"},
		{"not an array", `{"Name": "NotHandleFault"}`, "unmarshal fault level table"},
		{"empty table", `[]`, "fault level table is empty"},
		{"missing Name", `[{"Severity": 1, "Healthy": false, "Group": "Codes"}]`, "Name must be"},
		{"null Name", `[{"Name": null, "Severity": 1, "Healthy": false, "Group": "Codes"}]`, "Name must be"},
		{"blank Name", `[{"Name": "  ", "Severity": 1, "Healthy": false, "Group": "Codes"}]`, "Name must be"},
		{"long Name", fmt.Sprintf(`[{"Name": %q, "Severity": 1, "Healthy": false, "Group": "Codes"}]`, longValue), "Name exceeds"},
		{"missing Severity", `[{"Name": "Level", "Healthy": false, "Group": "Codes"}]`, "Severity is required"},
		{"null Severity", `[{"Name": "Level", "Severity": null, "Healthy": false, "Group": "Codes"}]`, "Severity is required"},
		{"zero Severity", `[{"Name": "Level", "Severity": 0, "Healthy": false, "Group": "Codes"}]`, "Severity must be a positive integer"},
		{"negative Severity", `[{"Name": "Level", "Severity": -1, "Healthy": false, "Group": "Codes"}]`, "Severity must be a positive integer"},
		{"missing Healthy", `[{"Name": "Level", "Severity": 1, "Group": "Codes"}]`, "Healthy is required"},
		{"null Healthy", `[{"Name": "Level", "Severity": 1, "Healthy": null, "Group": "Codes"}]`, "Healthy is required"},
		{"missing Group", `[{"Name": "Level", "Severity": 1, "Healthy": false}]`, "Group must be"},
		{"null Group", `[{"Name": "Level", "Severity": 1, "Healthy": false, "Group": null}]`, "Group must be"},
		{"blank Group", `[{"Name": "Level", "Severity": 1, "Healthy": false, "Group": "  "}]`, "Group must be"},
		{"long Group", fmt.Sprintf(`[{"Name": "Level", "Severity": 1, "Healthy": false, "Group": %q}]`, longValue), "Group exceeds"},
		{"duplicate name", `[
			{"Name": "NotHandleFault", "Severity": 1, "Healthy": true, "Group": "NotHandleCodes"},
			{"Name": "NotHandleFault", "Severity": 2, "Healthy": false, "Group": "SeparateCodes"}
		]`, "defined more than once"},
		{"duplicate severity", `[
			{"Name": "NotHandleFault", "Severity": 1, "Healthy": true, "Group": "NotHandleCodes"},
			{"Name": "SeparateNPU", "Severity": 1, "Healthy": false, "Group": "SeparateCodes"}
		]`, "reuses severity"},
		{"duplicate group key", `[
			{"Name": "NotHandleFault", "Severity": 1, "Healthy": true, "Group": "SeparateCodes"},
			{"Name": "SeparateNPU", "Severity": 2, "Healthy": false, "Group": "SeparateCodes"}
		]`, "shared by levels \"NotHandleFault\" and \"SeparateNPU\""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			table, err := ParseLevelTable([]byte(tc.data))
			if table != nil || err == nil || !strings.Contains(err.Error(), tc.error) {
				t.Errorf("ParseLevelTable = (%v, %v), want an error containing %q", table, err, tc.error)
			}
		})
	}
}

func TestParseLevelTableAcceptsStringLengthLimit(t *testing.T) {
	value := strings.Repeat("界", maxFaultLevelFieldLen)
	data := fmt.Sprintf(`[{"Name": %q, "Severity": 1, "Healthy": false, "Group": %q}]`, value, value)
	if _, err := ParseLevelTable([]byte(data)); err != nil {
		t.Fatalf("strings at the character limit were rejected: %v", err)
	}
}

func TestFaultLevelTableAccessors(t *testing.T) {
	levels, err := ParseLevelTable([]byte(`[
		{"Name": "NotHandleFault", "Severity": 1, "Healthy": true, "Group": "NotHandleCodes"},
		{"Name": "SubHealthFault", "Severity": 2, "Healthy": true, "Group": "SubHealthCodes"},
		{"Name": "ManuallySeparateNPU", "Severity": 9, "Healthy": false, "Group": "ManuallySeparateCodes"}
	]`))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if level, ok := levels.Level("NotHandleFault"); !ok || level.Severity != 1 || !level.Healthy {
		t.Errorf("Level(NotHandleFault) = (%+v, %v), want severity 1 healthy", level, ok)
	}
	if _, ok := levels.Level("NoSuchLevel"); ok {
		t.Error("Level must miss unknown names")
	}
	if rank, ok := levels.Rank("ManuallySeparateNPU"); !ok || rank != 9 {
		t.Errorf("Rank(ManuallySeparateNPU) = (%d, %v), want (9, true)", rank, ok)
	}
	if _, ok := levels.Rank("NoSuchLevel"); ok {
		t.Error("Rank must miss unknown names")
	}
	if got := levels.MostSerious().Name; got != "ManuallySeparateNPU" {
		t.Errorf("MostSerious = %q, want ManuallySeparateNPU", got)
	}
	if got := levels.LeastSerious().Name; got != "NotHandleFault" {
		t.Errorf("LeastSerious = %q, want NotHandleFault", got)
	}
	if got, err := levels.MostSeriousOf([]string{"SubHealthFault", "NotHandleFault"}); err != nil || got != "SubHealthFault" {
		t.Errorf("MostSeriousOf = (%q, %v), want SubHealthFault", got, err)
	}
	if got, err := levels.MostSeriousOf([]string{"Unknown"}); err != nil || got != "ManuallySeparateNPU" {
		t.Errorf("MostSeriousOf unknown level = (%q, %v), want ManuallySeparateNPU", got, err)
	}
	if _, err := levels.MostSeriousOf(nil); err == nil {
		t.Error("MostSeriousOf accepted an empty input")
	}
}

func TestEmptyLevelTableQueriesFailSafe(t *testing.T) {
	// the degraded no-vocabulary table: every query fails safe, none panics
	levels := &FaultLevelTable{}
	if got := levels.MostSerious(); got != (FaultLevel{}) {
		t.Errorf("MostSerious over an empty table = %+v, want the zero entry", got)
	}
	if got := levels.LeastSerious(); got != (FaultLevel{}) {
		t.Errorf("LeastSerious over an empty table = %+v, want the zero entry", got)
	}
	if _, ok := levels.Rank("NotHandleFault"); ok {
		t.Error("Rank over an empty table must miss every name")
	}
	if _, ok := levels.Level("NotHandleFault"); ok {
		t.Error("Level over an empty table must miss every name")
	}
	if got, err := levels.MostSeriousOf([]string{"NotHandleFault"}); got != "" || err == nil {
		t.Errorf("MostSeriousOf over an empty table = (%q, %v), want an error", got, err)
	}
}

// TestLoadTranslates and the tests below pin the generic load pipeline
// (StaticConfigSource.Load).

// testLevelTableJSON is the level table file content of the loading tests:
// the two-entry vocabulary, every level carrying its on-disk group key —
// the group translation of the pipeline.
const testLevelTableJSON = `[
	{"Name": "NotHandleFault", "Severity": 1, "Healthy": true, "Group": "NotHandleCodes"},
	{"Name": "SeparateNPU", "Severity": 2, "Healthy": false, "Group": "SeparateCodes"}
]`

// writeConfig writes content to a temp file of the given name and returns
// its path.
func writeConfig(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

// testFiles writes the valid level table and returns both file paths: the
// level table path and the code file path built over the given code content.
func testFiles(t *testing.T, codeContent string) (levelTablePath, codePath string) {
	t.Helper()
	levelTablePath = writeConfig(t, "faultLevelTable.json", testLevelTableJSON)
	codePath = writeConfig(t, "faultCode.json", codeContent)
	return levelTablePath, codePath
}

// Test level vocabulary of the loading tests: one level name.
const testLevelNotHandle = "NotHandleFault"

// loadInto builds a fresh unpublished source and runs the generic load
// pipeline on it — the holder side of the Load contract.
func loadInto(levelTablePath, codePath string) *StaticConfigSource {
	source := &StaticConfigSource{}
	source.Load(levelTablePath, codePath)
	return source
}

// assertDegraded pins the code-file degrade shape: no known code, level
// vocabulary intact, a validated snapshot delivered.
func assertDegraded(t *testing.T, source *StaticConfigSource) {
	t.Helper()
	if _, ok := source.LevelOf("80E3A201", ""); ok {
		t.Fatal("degraded source knows a code, want the empty code table")
	}
	if got, err := source.Levels().MostSeriousOf([]string{testLevelNotHandle}); err != nil || got != testLevelNotHandle {
		t.Fatalf("degraded vocabulary MostSeriousOf = (%q, %v), want %q", got, err, testLevelNotHandle)
	}
	if source.Current() == nil {
		t.Fatal("degraded Current() = nil, want a validated snapshot")
	}
}

// assertNoVocabulary pins the level-table degrade shape: no known code,
// the empty level table (every level query fails safe), a validated
// snapshot delivered.
func assertNoVocabulary(t *testing.T, source *StaticConfigSource) {
	t.Helper()
	if _, ok := source.LevelOf("80E3A201", ""); ok {
		t.Fatal("no-vocabulary source knows a code, want the empty code table")
	}
	if got, err := source.Levels().MostSeriousOf(nil); got != "" || err == nil {
		t.Fatalf("no-vocabulary MostSeriousOf(nil) = (%q, %v), want an error", got, err)
	}
	if source.Current() == nil {
		t.Fatal("no-vocabulary Current() = nil, want a validated snapshot")
	}
}

func TestConfigSnapshotIsDetached(t *testing.T) {
	levelsPath, codesPath := testFiles(t, `{"SeparateCodes":["80E3A201", "80E2100780E210071"]}`)
	source := loadInto(levelsPath, codesPath)
	snapshot := source.Current().(*StaticConfigSource)
	snapshot.Levels().Levels[0].Name = "changed"
	snapshot.codes.Codes["80E3A201"] = "changed"
	if got := source.Levels().Levels[0].Name; got != testLevelNotHandle {
		t.Errorf("source level name = %q, want %q", got, testLevelNotHandle)
	}
	if got, ok := source.LevelOf("80E3A201", ""); !ok || got != "SeparateNPU" {
		t.Errorf("source LevelOf = (%q, %v), want SeparateNPU", got, ok)
	}
}

func TestLoadPostProcessesCodeTable(t *testing.T) {
	levelPath, codePath := testFiles(t, `{"SeparateCodes":["80E3A201"]}`)
	calls := 0
	source := NewStaticConfigSource(nil, nil, "", func(codes *FaultCodeTable, levels *FaultLevelTable) error {
		calls++
		if got := codes.Codes["80E3A201"]; got != "SeparateNPU" {
			t.Fatalf("post-processor received code level %q, want SeparateNPU", got)
		}
		codes.Codes["80E3A201"] = levels.LeastSerious().Name
		return nil
	})
	source.Load(levelPath, codePath)
	if got, ok := source.LevelOf("80E3A201", ""); calls != 1 || !ok || got != testLevelNotHandle {
		t.Fatalf("Load called the post-processor %d times and resolved (%q, %v), want one call and %q",
			calls, got, ok, testLevelNotHandle)
	}
	source.Load(levelPath, "")
	if calls != 1 {
		t.Fatal("Load ran the post-processor after code file loading failed")
	}
}

func TestLoadPreservesFaultCodeStrings(t *testing.T) {
	levelTablePath, codePath := testFiles(t, `{
		"NotHandleCodes": ["[0x00f10509,132333,cpu,na]", "80E21007", "020001002"],
		"SeparateCodes":   ["80e21007", "20001002", "80E2100780E210071"],
		"WhateverCodes":   ["80E21001"]
	}`)
	snapshot := loadInto(levelTablePath, codePath).Current()
	for code, want := range map[string]string{
		"[0x00f10509,132333,cpu,na]": testLevelNotHandle,
		"80E21007":                   testLevelNotHandle,
		"020001002":                  testLevelNotHandle,
		"80e21007":                   "SeparateNPU",
		"20001002":                   "SeparateNPU",
		"80E2100780E210071":          "SeparateNPU",
	} {
		if got, ok := snapshot.LevelOf(code, ""); !ok || got != want {
			t.Errorf("LevelOf(%q) = (%q, %v), want (%q, true)", code, got, ok, want)
		}
	}

	if _, ok := snapshot.LevelOf("80E21001", ""); ok {
		t.Fatal("LevelOf(80E21001) hit, want the unknown group ignored")
	}
}

// TestLoadDegrades pins the whole degrade contract (ET-01): every illegal
// file input rejects the file pair as one unit and installs the usable
// degraded source; loading never panics on operational failures. A code
// file failure over a validated vocabulary keeps the vocabulary (empty code
// table, full level table); a level table failure degrades further to the
// no-vocabulary empty configuration.
func TestLoadDegrades(t *testing.T) {
	tests := []struct {
		name           string // the degrade case name
		levelTableJSON string // the level table file content; empty = no file
		noLevelTable   bool   // the level table path itself does not exist
		codeContent    string // the code file content; empty = no file
		noCodeFile     bool   // the code path itself does not exist
		noVocabulary   bool   // pin the no-vocabulary degrade shape
	}{{
		name:         "level table file missing",
		noLevelTable: true,
		codeContent:  `{"SeparateCodes":["80E3A201"]}`,
		noVocabulary: true,
	}, {
		name:           "level table json truncated",
		levelTableJSON: `[{"Name": "NotHandleFault", "Severity": 1`,
		codeContent:    `{"SeparateCodes":["80E3A201"]}`,
		noVocabulary:   true,
	}, {
		name:           "level table not an array",
		levelTableJSON: `{"Name": "NotHandleFault"}`,
		codeContent:    `{"SeparateCodes":["80E3A201"]}`,
		noVocabulary:   true,
	}, {
		name:           "level table empty",
		levelTableJSON: `[]`,
		codeContent:    `{"SeparateCodes":["80E3A201"]}`,
		noVocabulary:   true,
	}, {
		name:           "level entry without a name",
		levelTableJSON: `[{"Severity": 1, "Healthy": true}]`,
		codeContent:    `{"SeparateCodes":["80E3A201"]}`,
		noVocabulary:   true,
	}, {
		name: "duplicate group key",
		levelTableJSON: `[
			{"Name": "NotHandleFault", "Severity": 1, "Healthy": true, "Group": "SeparateCodes"},
			{"Name": "SeparateNPU", "Severity": 1, "Healthy": false, "Group": "SeparateCodes"}
		]`,
		codeContent:  `{"SeparateCodes":["80E3A201"]}`,
		noVocabulary: true,
	}, {
		name:        "code file missing",
		codeContent: "",
		noCodeFile:  true,
	}, {
		name:        "empty code path",
		codeContent: "",
		noCodeFile:  true,
	}, {
		name:        "json truncated",
		codeContent: `{"SeparateCodes":["80E3A201"`,
	}, {
		name:        "cross-group duplicate",
		codeContent: `{"NotHandleCodes":["80E21007"],"SeparateCodes":["80E21007"]}`,
	}, {
		name:        "within-group duplicate",
		codeContent: `{"SeparateCodes":["80E3A201","80E3A201"]}`,
	}, {
		name:        "empty object",
		codeContent: `{}`,
	}, {
		name:        "all groups empty",
		codeContent: `{"SeparateCodes":[],"NotHandleCodes":[]}`,
	}, {
		name:        "unknown keys only",
		codeContent: `{"WhateverCodes":["80E21007"]}`,
	}, {
		name: "level entry without a group",
		levelTableJSON: `[
			{"Name": "NotHandleFault", "Severity": 1, "Healthy": true}
		]`,
		codeContent:  `{"SeparateCodes":["80E3A201"]}`,
		noVocabulary: true,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// "empty code path" passes "" on purpose; every other missing
			// case points at a path that does not exist.
			levelTablePath := writeConfig(t, "faultLevelTable.json", testLevelTableJSON)
			switch {
			case tt.noLevelTable:
				levelTablePath = filepath.Join(t.TempDir(), "missing-level-table.json")
			case tt.levelTableJSON != "":
				levelTablePath = writeConfig(t, "faultLevelTable.json", tt.levelTableJSON)
			}
			codePath := ""
			switch {
			case tt.noCodeFile && tt.name == "empty code path":
				// keep the empty path
			case tt.noCodeFile:
				codePath = filepath.Join(t.TempDir(), "missing-codes.json")
			default:
				codePath = writeConfig(t, "faultCode.json", tt.codeContent)
			}
			source := loadInto(levelTablePath, codePath)
			if tt.noVocabulary {
				assertNoVocabulary(t, source)
			} else {
				assertDegraded(t, source)
			}
		})
	}
}
