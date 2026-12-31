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

// Package hccn this for npu hccn info
package hccn

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager/common"
	"github.com/agiledragon/gomonkey/v2"
)

func init() {
	if err := hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background()); err != nil {
		fmt.Printf("init run logger failed: %v\n", err)
	}
}

// hccnToolSeparator is the table separator line of `hccn_tool -g -dev_info` output.
const hccnToolSeparator = "+--------+--------+--------+----------+-------------+------------+"

// hccnToolHeader is the table header line of `hccn_tool -g -dev_info` output.
const hccnToolHeader = "| UdieID | PortID | Speed  | PortType | Link Status | Media Type |"

// hccnToolTable builds a `hccn_tool -g -dev_info` output snippet from the given
// data rows. It always emits: separator, header, separator, <data rows>,
// separator — which mirrors the real command output and lets each test case
// only describe its own data rows with proper code indentation.
func hccnToolTable(dataRows ...string) string {
	lines := []string{
		hccnToolSeparator,
		hccnToolHeader,
		hccnToolSeparator,
	}
	lines = append(lines, dataRows...)
	lines = append(lines, hccnToolSeparator)
	return strings.Join(lines, "\n")
}

// sampleDevInfoOutput mimics the real output of `hccn_tool -g -dev_info -i 0`,
// including the header, separator lines and mixed port types / link statuses.
var sampleDevInfoOutput = hccnToolTable(
	"| 0      | 4      | 200    | ETH      | DOWN        | Electrical |",
	"| 0      | 5      | 200    | ETH      | UP          | Electrical |",
	"| 1      | 8      | 200    | UB       | DOWN        | Optical    |",
	"| 1      | 9      | 200    | UB       | UP          | Optical    |",
)

// TestGetAllUBPortsFromHccnLines verifies that GetAllUBports can correctly parse
// the output of `hccn_tool -g -dev_info -i 0`.
func TestGetAllUBPortsFromHccnLines(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		want    []common.UBPort
		wantErr bool
	}{
		{
			name:   "01-parse mixed ETH and UB ports with up/down status",
			output: sampleDevInfoOutput,
			want: []common.UBPort{
				{UDieId: 0, PortID: 4, PortType: BondingPortName, LinkStatus: LinkDown, MediaType: "Electrical"},
				{UDieId: 0, PortID: 5, PortType: BondingPortName, LinkStatus: LinkUp, MediaType: "Electrical"},
				{UDieId: 1, PortID: 8, PortType: UBPortName, LinkStatus: LinkDown, MediaType: "Optical"},
				{UDieId: 1, PortID: 9, PortType: UBPortName, LinkStatus: LinkUp, MediaType: "Optical"},
			},
			wantErr: false,
		},
		{
			name:    "02-only header and separators, no data rows",
			output:  hccnToolTable(),
			want:    []common.UBPort{},
			wantErr: false,
		},
		{
			name: "03-data row with too few columns should return error",
			output: hccnToolTable(
				"| 0      | 4      | ETH      | DOWN        |"),
			want:    nil,
			wantErr: true,
		},
		{
			name: "04-data row with non-integer UdieID should return error",
			output: hccnToolTable(
				"| ab     | 4      | 200    | ETH      | DOWN        | Electrical |"),
			want:    nil,
			wantErr: true,
		},
		{
			name:    "05-empty output should return empty ports without error",
			output:  "",
			want:    []common.UBPort{},
			wantErr: false,
		},
		{
			name: "06-stop parsing at the third separator and ignore trailing data",
			output: hccnToolTable(
				"| 0      | 4      | 200    | ETH      | DOWN        | Electrical |",
			) + "\n" +
				"| 1      | 8      | 200    | UB       | DOWN        | Optical    |",
			want: []common.UBPort{
				{UDieId: 0, PortID: 4, PortType: BondingPortName, LinkStatus: LinkDown, MediaType: "Electrical"},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := strings.Split(tt.output, "\n")
			got, err := getAllUBPortsFromHccnLines(lines)
			if (err != nil) != tt.wantErr {
				t.Errorf("getAllUBPortsFromHccnLines() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getAllUBPortsFromHccnLines() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestParseDeviceTable tests the parseDeviceTable function.
func TestParseDeviceTable(t *testing.T) {
	const num1 = 1
	const num4 = 4
	const num5 = 5
	const num8 = 8
	const num9 = 9
	tests := []struct {
		name    string
		lines   []string
		want    map[int][]common.NpuDevPortInfo
		wantErr bool
	}{
		{
			name:  "parse mixed ETH and UB ports",
			lines: strings.Split(sampleDevInfoOutput, "\n"),
			want: map[int][]common.NpuDevPortInfo{
				0:    {{PortID: num4, PortType: "ETH", LinkStatus: "DOWN"}, {PortID: num5, PortType: "ETH", LinkStatus: "UP"}},
				num1: {{PortID: num8, PortType: "UB", LinkStatus: "DOWN"}, {PortID: num9, PortType: "UB", LinkStatus: "UP"}},
			},
		},
		{
			name:  "stop at third separator",
			lines: strings.Split(hccnToolTable("| 0 | 4 | 200 | ETH | DOWN | Electrical |"), "\n"),
			want: map[int][]common.NpuDevPortInfo{
				0: {{PortID: num4, PortType: "ETH", LinkStatus: "DOWN"}},
			},
			wantErr: false,
		},
		{
			name:    "empty lines",
			lines:   []string{},
			wantErr: true,
		},
		{
			name:    "only header no data",
			lines:   strings.Split(hccnToolTable(), "\n"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := parseDeviceTable(tt.lines)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseDeviceTable() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseDeviceTable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetUBPortsDownSnapshot(t *testing.T) {
	t.Run("01-mix bonding down, ub down and up ports, snapshot should aggregate down count by type",
		func(t *testing.T) {
			ubPortEnabledCache = make(map[int32]map[string]bool)
			mockGetAllUBPorts := gomonkey.ApplyFuncReturn(GetAllUBports, []common.UBPort{
				{UDieId: 0, PortID: 4, PortType: BondingPortName, LinkStatus: LinkDown},
				{UDieId: 0, PortID: 5, PortType: BondingPortName, LinkStatus: LinkUp},
				{UDieId: 1, PortID: 8, PortType: UBPortName, LinkStatus: LinkDown},
				{UDieId: 1, PortID: 9, PortType: UBPortName, LinkStatus: LinkDown},
				{UDieId: 1, PortID: 10, PortType: UBPortName, LinkStatus: LinkUp},
			}, nil)
			defer mockGetAllUBPorts.Reset()
			mockIsEnabled := gomonkey.ApplyFuncReturn(GetUBPortInfo,
				map[string]string{portEnableKey: portEnableOn}, nil)
			defer mockIsEnabled.Reset()
			snapshot, err := GetUBPortsDownSnapshot(0)
			if err != nil {
				t.Errorf("GetUBPortsDownSnapshot() error = %v", err)
			}
			if snapshot.BondingDownCnt != 1 {
				t.Errorf("BondingDownCount = %d, want 1", snapshot.BondingDownCnt)
			}
			if snapshot.UBDownCnt != 2 {
				t.Errorf("UBDownCnt = %d, want 2", snapshot.UBDownCnt)
			}
		})

	t.Run("02-all ports up, snapshot should be zero",
		func(t *testing.T) {
			ubPortEnabledCache = make(map[int32]map[string]bool)
			mockGetAllUBPorts := gomonkey.ApplyFuncReturn(GetAllUBports, []common.UBPort{
				{UDieId: 0, PortID: 4, PortType: BondingPortName, LinkStatus: LinkUp},
				{UDieId: 1, PortID: 8, PortType: UBPortName, LinkStatus: LinkUp},
			}, nil)
			defer mockGetAllUBPorts.Reset()
			snapshot, err := GetUBPortsDownSnapshot(0)
			if err != nil {
				t.Errorf("GetUBPortsDownSnapshot() error = %v", err)
			}
			if snapshot.BondingDownCnt != 0 {
				t.Errorf("BondingDownCount = %d, want 0", snapshot.BondingDownCnt)
			}
			if snapshot.UBDownCnt != 0 {
				t.Errorf("UBDownCnt = %d, want 0", snapshot.UBDownCnt)
			}
		})
	t.Run("03-get all ub ports failed. should return error",
		func(t *testing.T) {
			ubPortEnabledCache = make(map[int32]map[string]bool)
			mockGetAllUBPorts := gomonkey.ApplyFuncReturn(GetAllUBports, []common.UBPort{},
				errors.New("hccn_tool exec failed"))
			defer mockGetAllUBPorts.Reset()
			snapshot, err := GetUBPortsDownSnapshot(0)
			if err == nil {
				t.Errorf("expected error, got nil")
			}
			if snapshot.BondingDownCnt != 0 {
				t.Errorf("BondingDownCount = %d, want 0", snapshot.BondingDownCnt)
			}
			if snapshot.UBDownCnt != 0 {
				t.Errorf("UBDownCnt = %d, want 0", snapshot.UBDownCnt)
			}
		})

	t.Run("04-empty ports list, snapshot down count should be zero",
		func(t *testing.T) {
			ubPortEnabledCache = make(map[int32]map[string]bool)
			mockGetAllUBPorts := gomonkey.ApplyFuncReturn(GetAllUBports, []common.UBPort{}, nil)
			defer mockGetAllUBPorts.Reset()
			snapshot, err := GetUBPortsDownSnapshot(0)
			if err != nil {
				t.Errorf("GetUBPortsDownSnapshot() error = %v", err)
			}
			if snapshot.BondingDownCnt != 0 {
				t.Errorf("BondingDownCount = %d, want 0", snapshot.BondingDownCnt)
			}
			if snapshot.UBDownCnt != 0 {
				t.Errorf("UBDownCnt = %d, want 0", snapshot.UBDownCnt)
			}
		})

	t.Run("05-unenabled down ports are excluded from the down count",
		func(t *testing.T) {
			ubPortEnabledCache = make(map[int32]map[string]bool)
			mockGetAllUBPorts := gomonkey.ApplyFuncReturn(GetAllUBports, []common.UBPort{
				{UDieId: 0, PortID: 4, PortType: BondingPortName, LinkStatus: LinkDown},
				{UDieId: 1, PortID: 8, PortType: UBPortName, LinkStatus: LinkDown},
				{UDieId: 1, PortID: 9, PortType: UBPortName, LinkStatus: LinkDown},
			}, nil)
			defer mockGetAllUBPorts.Reset()
			mockIsEnabled := gomonkey.ApplyFunc(GetUBPortInfo,
				func(_, udieId, portId int32) (map[string]string, error) {
					if udieId == 1 && portId == 8 {
						return map[string]string{portEnableKey: portEnableOn}, nil
					}
					return map[string]string{portEnableKey: "off"}, nil
				})
			defer mockIsEnabled.Reset()
			snapshot, err := GetUBPortsDownSnapshot(0)
			if err != nil {
				t.Errorf("GetUBPortsDownSnapshot() error = %v", err)
			}
			if snapshot.BondingDownCnt != 1 {
				t.Errorf("BondingDownCount = %d, want 1", snapshot.BondingDownCnt)
			}
			if snapshot.UBDownCnt != 1 {
				t.Errorf("UBDownCnt = %d, want 1", snapshot.UBDownCnt)
			}
		})

	t.Run("06-port_info query failed, down ports are still counted as enabled",
		func(t *testing.T) {
			ubPortEnabledCache = make(map[int32]map[string]bool)
			mockGetAllUBPorts := gomonkey.ApplyFuncReturn(GetAllUBports, []common.UBPort{
				{UDieId: 1, PortID: 8, PortType: UBPortName, LinkStatus: LinkDown},
			}, nil)
			defer mockGetAllUBPorts.Reset()
			mockIsEnabled := gomonkey.ApplyFuncReturn(GetUBPortInfo, nil,
				errors.New("port_info exec failed"))
			defer mockIsEnabled.Reset()
			snapshot, err := GetUBPortsDownSnapshot(0)
			if err != nil {
				t.Errorf("GetUBPortsDownSnapshot() error = %v", err)
			}
			if snapshot.UBDownCnt != 1 {
				t.Errorf("UBDownCnt = %d, want 1", snapshot.UBDownCnt)
			}
		})
}
func tableWithSeparators(count int, rows ...string) string {
	const sep = "+-----+\n"
	return strings.Repeat(sep, count) + strings.Join(rows, "\n") + "\n" + sep
}
func realDevInfoLines() string {
	rows := make([]string, 0, 17)
	for p := 0; p < 8; p++ {
		rows = append(rows, fmt.Sprintf("| 1 | %d | 400 | UB | UP | Optical |", p))
	}
	for p := 0; p < 8; p++ {
		rows = append(rows, fmt.Sprintf("| 0 | %d | 400 | UB | UP | Electrical |", p))
	}
	rows = append(rows, "| 0 | 8 | 400 | UB | UP | Optical |")
	return hccnToolTable(rows...)
}
func TestParseSecondTableColumnsModules(t *testing.T) {
	odsp, err := parseSecondTableColumns(strings.Split(tableWithSeparators(5,
		"| 0 | 0 | 7 | HostSNR Lane0(dB) | 21.7070 | Normal |",
		"| 0 | 0 | 7 | MediaSNR Lane0(dB) | 23.7188 | Normal |",
		"| 0 | 0 | 7 | MediaSNR Lane1(dB) | - | - |",
		"| 0 | 0 | 7 | MediaSNR Lane2(dB) | 0.00 | Normal |",
		"| 0 | 0 | 7 | MediaSNR Lane3(dB) | -1.20 | Normal |",
		"| 0 | 0 | 7 | TxPower Lane0(dBm) | 2.1453 | Normal | optical_11_lane_1 |",
		"| short |",
	), "\n"))
	if err != nil || odsp[OpticalTypeKey] != OpticalTypeODSP || odsp["HostSNR Lane0(dB)"] != "21.7070" ||
		odsp["MediaSNR Lane0(dB)"] != "23.7188" || odsp["MediaSNR Lane2(dB)"] != "0.00" ||
		odsp["MediaSNR Lane3(dB)"] != "-1.20" || odsp["TxPower Lane0(dBm)"] != "2.1453" {
		t.Fatalf("ODSP parse failed: err=%v, got=%v", err, odsp)
	}
	if _, ok := odsp["MediaSNR Lane1(dB)"]; ok {
		t.Errorf("placeholder snr row should be skipped: %v", odsp)
	}
	lpo, err := parseSecondTableColumns(strings.Split(tableWithSeparators(5,
		"| 0 | 0 | 7 | TxVPP Lane0(mV) | 640.0000 | Normal |",
		"| 0 | 0 | 7 | RxVPP Lane3(mV) | 481.0000 | Normal |",
		"| 0 | 0 | 7 | TxVPP Lane1(mV) |  |  |",
		"| 0 | 0 | 7 | HostSNR Lane0(dB) | - | - |",
		"| 0 | 0 | 7 | - | 123.0000 | - |",
	), "\n"))
	if err != nil || lpo[OpticalTypeKey] != OpticalTypeLPO || lpo["TxVPP Lane0(mV)"] != "640.0000" ||
		lpo["RxVPP Lane3(mV)"] != "481.0000" {
		t.Fatalf("LPO parse failed: err=%v, got=%v", err, lpo)
	}
	if _, ok := lpo["HostSNR Lane0(dB)"]; ok {
		t.Error("LPO placeholder snr row should be skipped")
	}
}
func TestGetNpuOpticalInfoNpuModuleType(t *testing.T) {
	odsp := tableWithSeparators(5, "| 0 | 0 | 7 | HostSNR Lane0(dB) | 21.7070 | Normal |",
		"| 0 | 0 | 7 | TxPower Lane0(dBm) | 2.1453 | Normal |")
	lpo := tableWithSeparators(5, "| 0 | 0 | 7 | TxVPP Lane0(mV) | 640.0000 | Normal |",
		"| 0 | 0 | 7 | RxPower Lane0(dBm) | 2.3457 | Normal |")
	for _, tc := range []struct{ name, sample, want string }{
		{"ODSP", odsp, OpticalTypeODSP},
		{"LPO", lpo, OpticalTypeLPO},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotArgs []string
			patches := gomonkey.ApplyFunc(getInfoFromHccnTool, func(args ...string) (string, error) {
				gotArgs = append([]string{}, args...)
				return tc.sample, nil
			})
			defer patches.Reset()
			got, err := GetNpuOpticalInfoNpu(3, 1, 0)
			wantArgs := []string{"-g", "-optical", "-i", "3", "-u", "1", "-p", "0"}
			if err != nil || got[OpticalTypeKey] != tc.want || !reflect.DeepEqual(gotArgs, wantArgs) {
				t.Errorf("got=%v err=%v args=%v", got, err, gotArgs)
			}
		})
	}
}
func TestParseNpuSerdesSnrInfo(t *testing.T) {
	sample := tableWithSeparators(2,
		"| 0 | 0 | 4 | 0 | 459340 | 1 | -10 |",
		"| 0 | 0 | 4 | 1 | 421056 | 2 | -8 | 7 |",
		"| 0 | 0 | 4 | -1 | 123 |",
		"| 0 | 0 | 4 | x | 123 |",
		"| 0 | 0 | 4 | 2 | - |",
		"| 0 | 0 | 4 | 3 | bad |",
		"| short |",
	)
	got, err := parseNpuSerdesSnrInfo(sample)
	want := map[int]uint64{0: 459340, 1: 421056}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("serdes snr=%v want=%v err=%v", got, want, err)
	}
	if _, err := parseNpuSerdesSnrInfo("not a hccn table"); err == nil {
		t.Error("want error for missing SerDes table")
	}
}
func TestGetNpuSerdesSnrInfo(t *testing.T) {
	sample := tableWithSeparators(2, "| 0 | 0 | 4 | 0 | 459340 |")
	var gotArgs []string
	patches := gomonkey.ApplyFunc(getInfoFromHccnTool, func(args ...string) (string, error) {
		gotArgs = append([]string{}, args...)
		return sample, nil
	})
	defer patches.Reset()
	got, err := GetNpuSerdesSnrInfo(3, 1, 4)
	wantArgs := []string{"-g", "-serdes", "-i", "3", "-u", "1", "-p", "4"}
	if err != nil || got[0] != 459340 || !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("got=%v err=%v args=%v", got, err, gotArgs)
	}
}
func TestGetNpuSerdesSnrInfoErrors(t *testing.T) {
	for _, tc := range []struct {
		name, out string
		execErr   error
	}{
		{"exec", "", errors.New("exec failed")},
		{"parse", "invalid", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			patches := gomonkey.ApplyFuncReturn(getInfoFromHccnTool, tc.out, tc.execErr)
			defer patches.Reset()
			if _, err := GetNpuSerdesSnrInfo(0, 0, 4); err == nil {
				t.Error("GetNpuSerdesSnrInfo() error = nil, want error")
			}
		})
	}
}
func TestGetNpuDevNetPortInfoMediaTypes(t *testing.T) {
	patches := gomonkey.ApplyFuncReturn(getInfoFromHccnTool, sampleDevInfoOutput, nil)
	defer patches.Reset()
	resetMediaCache := func() {
		npuDevPortMediaMu.Lock()
		npuDevPortMediaCache = make(map[int32]map[int]map[int]string)
		npuDevPortMediaMu.Unlock()
	}
	resetMediaCache()
	defer resetMediaCache()
	ports, err := GetNpuDevNetPortInfo(0)
	if err != nil || len(ports[0]) != 2 || len(ports[1]) != 2 {
		t.Fatalf("ports=%v err=%v", ports, err)
	}
	media := GetNpuDevNetPortMediaTypes(0)
	if media[0][4] != "Electrical" || media[1][8] != "Optical" || GetNpuDevNetPortMediaTypes(1) != nil {
		t.Fatalf("unexpected media types: %v", media)
	}
}
func TestParseDeviceTableMediaTypes(t *testing.T) {
	ports, mediaTypes, err := parseDeviceTable(strings.Split(realDevInfoLines(), "\n"))
	if err != nil || len(ports[0]) != 9 || len(ports[1]) != 8 ||
		len(mediaTypes[0]) != 9 || len(mediaTypes[1]) != 8 {
		t.Fatalf("ports=%v media=%v err=%v", ports, mediaTypes, err)
	}
	optical := 0
	for die, portMedia := range mediaTypes {
		for port, mediaType := range portMedia {
			if mediaType == "Optical" {
				optical++
			}
			want := "Electrical"
			if die == 1 || port == 8 {
				want = "Optical"
			}
			if mediaType != want {
				t.Errorf("die=%d port=%d mediaType=%q want=%q", die, port, mediaType, want)
			}
		}
	}
	if optical != 9 || ports[0][8].PortType != "UB" || ports[0][8].LinkStatus != "UP" {
		t.Errorf("optical=%d port8=%+v", optical, ports[0][8])
	}
	legacy, media, err := parseDeviceTable(strings.Split(hccnToolTable("|0|4|200|ETH|DOWN|"), "\n"))
	if err != nil || len(legacy[0]) != 1 || len(media[0]) != 0 {
		t.Fatalf("legacy ports=%v media=%v err=%v", legacy, media, err)
	}
}
