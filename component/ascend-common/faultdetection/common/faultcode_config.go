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
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"ascend-common/common-utils/hwlog"
)

// FaultLevel is one entry of the fault level table.
type FaultLevel struct {
	// Name is the level name, e.g. "SeparateNPU"
	Name string
	// Severity orders the levels: the larger the value, the more serious
	Severity int
	// Healthy tells whether a device at this level still accepts new claims
	Healthy bool
	// Group links the level to a fault code group in the JSON file.
	// A level defined in code can leave it empty when it has no group.
	Group string
}

// FaultCodeTable is the fault code table: the static level routing of the
// known fault codes. It is one section of the domain fault config: the
// domain config snapshot holds it next to the fault level table and
// answers all code- and level-ranking queries over both.
type FaultCodeTable struct {
	// Codes maps fault code strings to their static level names.
	Codes map[string]string
}

// FaultLevelTable is the fault level vocabulary of one domain: the level
// list plus the per-level severity order and health judgement. It is one
// section of the domain fault config: the domain config snapshot holds it
// next to the code table and answers all level-ranking queries over both.
type FaultLevelTable struct {
	// Levels lists all levels; the ordering derives from the Severity
	// field, the slice order carries no meaning
	Levels []FaultLevel
}

// Rank returns the seriousness rank of a level, the larger the more
// serious; ok is false when the level is absent from the table.
func (t *FaultLevelTable) Rank(level string) (rank int, ok bool) {
	for i := range t.Levels {
		if t.Levels[i].Name == level {
			return t.Levels[i].Severity, true
		}
	}
	return 0, false
}

// MostSerious returns the most serious level entry; entries with equal
// Severity keep the table's slice order. An empty table (the degraded
// no-vocabulary configuration) yields the zero entry — every query then
// fails safe (see MostSeriousOf).
func (t *FaultLevelTable) MostSerious() FaultLevel {
	if len(t.Levels) == 0 {
		return FaultLevel{}
	}
	worst := t.Levels[0]
	for i := 1; i < len(t.Levels); i++ {
		if t.Levels[i].Severity > worst.Severity {
			worst = t.Levels[i]
		}
	}
	return worst
}

// LeastSerious returns the least serious level entry; entries with equal
// Severity keep the table's slice order. An empty table yields the zero
// entry.
func (t *FaultLevelTable) LeastSerious() FaultLevel {
	if len(t.Levels) == 0 {
		return FaultLevel{}
	}
	mildest := t.Levels[0]
	for i := 1; i < len(t.Levels); i++ {
		if t.Levels[i].Severity < mildest.Severity {
			mildest = t.Levels[i]
		}
	}
	return mildest
}

// Level looks a level entry up by name.
func (t *FaultLevelTable) Level(name string) (FaultLevel, bool) {
	for i := range t.Levels {
		if t.Levels[i].Name == name {
			return t.Levels[i], true
		}
	}
	return FaultLevel{}, false
}

// GroupToLevel returns the level name for each configured code group.
func (t *FaultLevelTable) GroupToLevel() map[string]string {
	groups := make(map[string]string, len(t.Levels))
	for _, level := range t.Levels {
		if level.Group != "" {
			groups[level.Group] = level.Name
		}
	}
	return groups
}

// ParseLevelTable reads and validates a JSON array of fault levels.
func ParseLevelTable(data []byte) (*FaultLevelTable, error) {
	var entries []json.RawMessage
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("unmarshal fault level table: %w", err)
	}
	levels := make([]FaultLevel, len(entries))
	for i, raw := range entries {
		// Distinguish explicit values from missing or null fields.
		entry := struct {
			*FaultLevel
			Severity *int
			Healthy  *bool
		}{FaultLevel: &levels[i]}
		if err := json.Unmarshal(raw, &entry); err != nil {
			return nil, fmt.Errorf("unmarshal fault level table entry %d: %w", i+1, err)
		}
		if err := validateFaultLevel(levels[i], entry.Severity, entry.Healthy); err != nil {
			return nil, fmt.Errorf("fault level table entry %d: %w", i+1, err)
		}
		levels[i].Severity = *entry.Severity
		levels[i].Healthy = *entry.Healthy
	}
	if err := validateLevelTable(levels); err != nil {
		return nil, err
	}
	return &FaultLevelTable{Levels: levels}, nil
}

func validateFaultLevel(level FaultLevel, severity *int, healthy *bool) error {
	for _, field := range []struct{ name, value string }{
		{name: "Name", value: level.Name},
		{name: "Group", value: level.Group},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%s must be a non-empty string", field.name)
		}
		if utf8.RuneCountInString(field.value) > maxFaultLevelFieldLen {
			return fmt.Errorf("%s exceeds %d characters", field.name, maxFaultLevelFieldLen)
		}
	}
	if severity == nil {
		return fmt.Errorf("Severity is required")
	}
	if *severity <= 0 {
		return fmt.Errorf("Severity must be a positive integer")
	}
	if healthy == nil {
		return fmt.Errorf("Healthy is required")
	}
	return nil
}

func validateLevelTable(levels []FaultLevel) error {
	if len(levels) == 0 {
		return fmt.Errorf("fault level table is empty")
	}
	names := make(map[string]struct{}, len(levels))
	severities := make(map[int]struct{}, len(levels))
	groups := make(map[string]string, len(levels))
	for _, level := range levels {
		if _, ok := names[level.Name]; ok {
			return fmt.Errorf("fault level %q defined more than once", level.Name)
		}
		if _, ok := severities[level.Severity]; ok {
			return fmt.Errorf("fault level %q reuses severity %d", level.Name, level.Severity)
		}
		if previous, ok := groups[level.Group]; ok {
			return fmt.Errorf("fault code group key %q is shared by levels %q and %q",
				level.Group, previous, level.Name)
		}
		names[level.Name] = struct{}{}
		severities[level.Severity] = struct{}{}
		groups[level.Group] = level.Name
	}
	return nil
}

// MostSeriousOf returns the highest-ranked input level. An unknown name
// falls back to the highest level in the table. Empty inputs or tables return an error.
func (t *FaultLevelTable) MostSeriousOf(names []string) (string, error) {
	if len(names) == 0 {
		return "", errors.New("no fault levels to rank")
	}
	if len(t.Levels) == 0 {
		return "", errors.New("fault level table is empty")
	}
	worstName, worstSeverity := "", 0
	for i, name := range names {
		severity, ok := t.Rank(name)
		if !ok {
			return t.MostSerious().Name, nil
		}
		if i == 0 || severity > worstSeverity {
			worstName, worstSeverity = name, severity
		}
	}
	return worstName, nil
}

// ConfigSnapshot is the read-only query view of the per-cycle fault
// config, carried by CycleData and consumed by the pipeline stages and
// the framework health judgement. One snapshot carries BOTH config
// sections of a domain — the fault code table (code -> level routing)
// and the fault level table (severity order and health) — so the domain
// health rules judge self-contained over the exposed vocabulary atoms. A
// snapshot is an immutable value: it is delivered as a whole and never
// mutated afterwards.
type ConfigSnapshot interface {
	// LevelOf returns the configured level and true, or the domain's
	// fallback level and false. An empty severity means it was unavailable.
	LevelOf(code string, severity string) (level string, ok bool)
	// Levels exposes the level vocabulary: the ranking and health atoms
	// (Level / MostSerious / MostSeriousOf) the domain health rules judge
	// with
	Levels() *FaultLevelTable
}

// ConfigSource yields the current config snapshot. The detector resolves
// the snapshot once at each cycle start, so one cycle always runs on
// exactly one config version; a hot reload swaps the snapshot as one
// whole reference and never mutates an already delivered snapshot.
type ConfigSource interface {
	// Current returns the currently effective snapshot; implementations
	// must always return a validated snapshot
	Current() ConfigSnapshot
}

// FaultCodePostProcessor adjusts the code table before the configuration is published.
// The level table is available for lookups.
type FaultCodePostProcessor func(codes *FaultCodeTable, levels *FaultLevelTable) error

// StaticConfigSource holds the code and level tables loaded before detection starts.
type StaticConfigSource struct {
	codes                  *FaultCodeTable
	levels                 *FaultLevelTable
	defaultLevel           string
	faultCodePostProcessor FaultCodePostProcessor
}

// NewStaticConfigSource builds a source with a default for unlisted codes and an optional post-processor.
func NewStaticConfigSource(codes *FaultCodeTable,
	levels *FaultLevelTable, defaultLevel string, postProcess FaultCodePostProcessor) *StaticConfigSource {
	if codes == nil {
		codes = &FaultCodeTable{}
	}
	return &StaticConfigSource{
		codes:                  codes,
		levels:                 levels,
		defaultLevel:           defaultLevel,
		faultCodePostProcessor: postProcess,
	}
}

// LevelOf looks up the code and returns the default if the code is absent.
func (s *StaticConfigSource) LevelOf(code string, _ string) (string, bool) {
	level, ok := s.codes.Codes[code]
	if !ok {
		return s.defaultLevel, false
	}
	return level, ok
}

// Levels exposes the level vocabulary of this configuration.
func (s *StaticConfigSource) Levels() *FaultLevelTable {
	return s.levels
}

// Current returns a detached copy of both configuration tables.
func (s *StaticConfigSource) Current() ConfigSnapshot {
	return s.Clone()
}

// Clone returns a configuration source with independent code and level tables.
func (s *StaticConfigSource) Clone() *StaticConfigSource {
	snapshot := *s
	if s.codes != nil {
		snapshot.codes = &FaultCodeTable{Codes: maps.Clone(s.codes.Codes)}
	}
	if s.levels != nil {
		snapshot.levels = &FaultLevelTable{Levels: slices.Clone(s.levels.Levels)}
	}
	return &snapshot
}

// Load reads the level table and fault code file into an unpublished source.
// A level-table error clears both tables. A code-file error clears only the code table.
// Unknown level groups in the code file are ignored and logged.
func (s *StaticConfigSource) Load(levelTablePath, codePath string) {
	if err := s.LoadLevelTable(levelTablePath); err != nil {
		hwlog.RunLog.Errorf("shared/config: load fault level table failed, using empty tables: %v", err)
		return
	}
	if err := s.LoadCodeTable(codePath, s.levels); err != nil {
		hwlog.RunLog.Errorf("shared/config: load fault code config failed, using an empty code table: %v", err)
		return
	}
	if err := s.PostProcessCodeTable(s.levels); err != nil {
		hwlog.RunLog.Errorf("shared/config: post-process fault code config failed, using an empty code table: %v", err)
	}
}

// LoadLevelTable installs the vocabulary on an unpublished source and clears its code table.
func (s *StaticConfigSource) LoadLevelTable(path string) error {
	s.codes = &FaultCodeTable{}
	s.levels = &FaultLevelTable{}
	data, err := readConfigFile(path)
	if err != nil {
		return fmt.Errorf("read fault level table file: %w", err)
	}
	levels, err := ParseLevelTable(data)
	if err != nil {
		return err
	}
	s.levels = levels
	return nil
}

// LoadCodeTable replaces the code table on an unpublished source. The caller
// supplies its level table. On error the code table is empty.
func (s *StaticConfigSource) LoadCodeTable(codePath string, levels *FaultLevelTable) error {
	s.codes = &FaultCodeTable{}
	if codePath == "" {
		return fmt.Errorf("fault code path is empty")
	}
	if levels == nil {
		return errors.New("fault level table is required")
	}
	data, err := readConfigFile(codePath)
	if err != nil {
		return fmt.Errorf("read fault code file: %w", err)
	}
	table, err := parseFaultCodeTable(data, levels)
	if err != nil {
		return err
	}
	s.codes = table
	return nil
}

// PostProcessCodeTable runs the registered post-processor after a successful
// LoadCodeTable, using the same level table. On error the code table is empty.
func (s *StaticConfigSource) PostProcessCodeTable(levels *FaultLevelTable) error {
	if s.faultCodePostProcessor == nil {
		return nil
	}
	if err := s.faultCodePostProcessor(s.codes, levels); err != nil {
		s.codes = &FaultCodeTable{}
		return fmt.Errorf("post-process fault code table: %w", err)
	}
	return nil
}

// readConfigFile removes the file path from errors passed to the logger.
func readConfigFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return nil, pathErr.Err
	}
	return data, err
}

// parseFaultCodeTable builds a code-to-level table from JSON groups declared in levels.
func parseFaultCodeTable(data []byte, levels *FaultLevelTable) (*FaultCodeTable, error) {
	var groups map[string][]string
	if err := json.Unmarshal(data, &groups); err != nil {
		return nil, fmt.Errorf("parse fault code file: %w", err)
	}
	groupToLevel := levels.GroupToLevel()
	for group := range groups {
		if _, ok := groupToLevel[group]; !ok {
			hwlog.RunLog.Warnf("shared/config: ignoring unknown fault code group %q", group)
		}
	}
	codes := make(map[string]string)
	for group, level := range groupToLevel {
		for _, code := range groups[group] {
			if existing, ok := codes[code]; ok {
				return nil, fmt.Errorf("fault code %q is configured more than once: levels %q and %q",
					code, existing, level)
			}
			codes[code] = level
		}
	}
	if len(codes) == 0 {
		return nil, fmt.Errorf("fault code table is empty")
	}
	return &FaultCodeTable{Codes: codes}, nil
}
