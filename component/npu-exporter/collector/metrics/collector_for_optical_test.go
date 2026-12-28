/* Copyright 2025-2026 Huawei Technologies Co., Ltd.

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

// Package metrics for general collector
package metrics

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"

	colcommon "huawei.com/npu-exporter/v6/collector/common"
	"huawei.com/npu-exporter/v6/utils/logger"
)

const (
	opticalMetricsNum = 9
)

func newOpticalTestCase(name string, devType string, mainBoardId uint32, expected bool) isSupportedTestCase {
	return isSupportedTestCase{
		name:           name,
		collectorType:  &OpticalCollector{},
		devType:        devType,
		mainBoardId:    mainBoardId,
		isTrainingCard: true,
		expectedResult: expected,
	}
}

func init() {
	logger.HwLogConfig = &hwlog.LogConfig{
		OnlyToStdout: true,
	}
	logger.InitLogger("Prometheus")

	colcommon.NpuDevPortInfos.SetPortMap(0, mockPorts)
	colcommon.NpuDevPortInfos.SetOpticalPorts(0, map[int]map[int]string{
		0: {1: "Optical", 2: "Optical", 3: "Optical"},
		1: {1: "Optical", 2: "Optical", 3: "Optical"},
	})
	colcommon.NpuDevPortInfos.Init()
}

// TestOpticalCollectorIsSupported
func TestOpticalCollectorIsSupported(t *testing.T) {
	npuCollector := mockNewNpuCollector()
	testCases := []isSupportedTestCase{
		newOpticalTestCase("Ascend910A3, training card => true", api.Ascend910A3, 0, true),
		newOpticalTestCase("Ascend910A5, Atlas950MainBoardID => false", api.Ascend910A5, api.Atlas950MainBoardID, false),
		newOpticalTestCase("Ascend910A5, daYuMainBoardId => true", api.Ascend910A5, daYuMainBoardId, true),
		newOpticalTestCase("Ascend910A5, yinHeMainBoardId => true", api.Ascend910A5, yinHeMainBoardId, true),
		newOpticalTestCase("Ascend910A5, ubxMainBoardId => true", api.Ascend910A5, ubxMainBoardId, true),
	}

	for _, testCase := range testCases {
		patches := gomonkey.NewPatches()
		convey.Convey(testCase.name, t, func() {
			defer patches.Reset()
			colcommon.DevType = testCase.devType
			patches.ApplyMethodReturn(npuCollector.Dmgr, "IsTrainingCard", testCase.isTrainingCard)
			patches.ApplyMethodReturn(npuCollector.Dmgr, "GetMainBoardId", testCase.mainBoardId)
			isSupported := testCase.collectorType.IsSupported(npuCollector)
			convey.So(isSupported, convey.ShouldEqual, testCase.expectedResult)
		})
		colcommon.DevType = ""
	}
}

func mockOpticalInfoNpu() []*opticalNpuPortInfo {
	var newOpticalInfos []*opticalNpuPortInfo
	for i := 0; i < colcommon.NpuDevPortInfos.GetCount(); i++ {
		opticalInfos := common.OpticalNpuInfo{
			OpticalIndex:    num2,
			OpticalTxPower0: 1.0,
			OpticalTxPower1: 1.0,
			OpticalTxPower2: 1.0,
			OpticalTxPower3: 1.0,
			OpticalRxPower0: 1.0,
			OpticalRxPower1: 1.0,
			OpticalRxPower2: 1.0,
			OpticalRxPower3: 1.0,
		}
		newOpticalInfos = append(newOpticalInfos, &opticalNpuPortInfo{OpticalNpuInfo: &opticalInfos})
	}
	return newOpticalInfos
}

func mockOpticalNpuCache(n *colcommon.NpuCollector, chips []colcommon.HuaWeiAIChip, cacheKey string) {
	localCache := sync.Map{}
	for _, chip := range chips {
		localCache.Store(chip.PhyId, opticalNpuCache{chip: chip, timestamp: time.Now(),
			extInfo: mockOpticalInfoNpu()})
	}
	colcommon.UpdateCache[opticalNpuCache](n, cacheKey, &localCache)
}

// TestUpdateTelegrafOpticalNpu test update telegraf info
func TestUpdateTelegrafOpticalNpu(t *testing.T) {
	n := mockNewNpuCollector()
	convey.Convey("TestUpdateTelegrafOpticalNpu", t, func() {
		colcommon.DevType = api.Ascend910A5
		initNpuOpticalDesc()
		containerInfos := mockGetContainerNPUInfo()
		chips := mockGetNPUChipList()
		c := OpticalCollector{}
		mockOpticalNpuCache(n, chips, colcommon.GetCacheKey(&c))
		received := drainUpdateTelegraf(&c, n, containerInfos, chips)
		convey.So(received, convey.ShouldNotBeEmpty)
	})
}

// TestCollectToCacheOpticalNpu test CollectToCache
func TestCollectToCacheOpticalNpu(t *testing.T) {
	n := mockNewNpuCollector()
	convey.Convey("TestCollectToCacheOpticalNpu", t, func() {
		colcommon.DevType = api.Ascend910A5
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFuncReturn(collectOpticalNpuInfo, mockOpticalInfoNpu())
		chips := mockGetNPUChipList()
		c := OpticalCollector{}
		c.CollectToCache(n, chips)
		convey.So(colcommon.GetInfoFromCache[opticalNpuCache](n, colcommon.GetCacheKey(&c)),
			convey.ShouldNotBeEmpty)
	})
}

// TestCollectOpticalNpuInfo test collectOpticalNpuInfo function
func TestCollectOpticalNpuInfo(t *testing.T) {
	convey.Convey("TestCollectOpticalNpuInfo", t, func() {
		// Mock the dependencies
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		// Mock GetNpuOpticalInfoNpu to return success
		testOpticalInfo := map[string]string{
			txNpuPower0:  "1.0",
			rxNpuPower0:  "5.0",
			opticalIndex: "1",
		}
		patches.ApplyFuncReturn(hccn.GetNpuOpticalInfoNpu, testOpticalInfo, nil)

		// Mock storeOpticalNpuInfos to return a valid OpticalNpuInfo
		testOpticalNpuInfo := &common.OpticalNpuInfo{
			OpticalIndex:    1,
			OpticalTxPower0: 1.0,
			OpticalRxPower0: 5.0,
		}
		patches.ApplyFuncReturn(storeOpticalNpuInfos, testOpticalNpuInfo)

		// Call the function under test
		result := collectOpticalNpuInfo(0)

		// Basic verification
		convey.So(result, convey.ShouldNotBeEmpty)
		convey.So(len(result), convey.ShouldEqual, colcommon.NpuDevPortInfos.GetCount())
		convey.So(result[0], convey.ShouldNotBeNil)
		convey.So(result[0].OpticalIndex, convey.ShouldEqual, 1)
	})
}

func TestCollectOpticalNpuInfoLegacyDescIndex(t *testing.T) {
	allOptical := map[int]map[int]string{0: {1: "Optical", 2: "Optical", 3: "Optical"}, 1: {1: "Optical", 2: "Optical", 3: "Optical"}}
	colcommon.NpuDevPortInfos.SetOpticalPorts(0, map[int]map[int]string{0: {1: "Electrical", 2: "Optical", 3: "Optical"}, 1: allOptical[1]})
	defer colcommon.NpuDevPortInfos.SetOpticalPorts(0, allOptical)
	patches := gomonkey.NewPatches()
	defer patches.Reset()
	patches.ApplyFuncReturn(hccn.GetNpuOpticalInfoNpu, map[string]string{txNpuPower0: "1.0"}, nil)
	patches.ApplyFuncReturn(storeOpticalNpuInfos, &common.OpticalNpuInfo{OpticalIndex: 1})
	result := collectOpticalNpuInfo(0)
	want := []int{1, 2, 3, 4, 5}
	if len(result) != len(want) {
		t.Fatalf("legacy results len=%d want=%d", len(result), len(want))
	}
	for i, info := range result {
		if info == nil || info.legacyDescIndex != want[i] {
			t.Errorf("result[%d]=%+v want legacyDescIndex=%d", i, info, want[i])
		}
	}
}
func TestParseOpticalModuleInfo(t *testing.T) {
	odsp := parseOpticalModuleInfo(map[string]string{hccn.OpticalTypeKey: hccn.OpticalTypeODSP, "HostSNR Lane0(dB)": "21.7",
		"HostSNR Lane1(dB)": "-", "HostSNR Lane3(dB)": "22.0", "MediaSNR Lane2(dB)": "0.00", "TxVPP Lane0(mV)": "600.0"}, 0, 1, 0)
	if odsp.opticalType != hccn.OpticalTypeODSP || !reflect.DeepEqual(odsp.hostSnr, map[int]float64{0: 21.7, 3: 22.0}) ||
		!reflect.DeepEqual(odsp.mediaSnr, map[int]float64{2: 0}) || len(odsp.txVpp) != 0 || len(odsp.rxVpp) != 0 {
		t.Fatalf("unexpected ODSP parse: %+v", odsp)
	}
	lpo := parseOpticalModuleInfo(map[string]string{hccn.OpticalTypeKey: hccn.OpticalTypeLPO, "HostSNR Lane0(dB)": "21.7",
		"TxVPP Lane0(mV)": "600.0", "TxVPP Lane1(mV)": "249.9", "TxVPP Lane2(mV)": "1200.1", "TxVPP Lane3(mV)": "NaN",
		"TxVPP Lane4(mV)": "+Inf", "TxVPP Lane5(mV)": "abc", "TxVPP LaneX(mV)": "1.0", "TxVPP Lane-1(mV)": "1.0",
		"RxVPP Lane0(mV)": "250.0", "RxVPP Lane1(mV)": "-10.5", "RxVPP Lane2(mV)": "0", "RxVPP Lane3(mV)": "800.1"}, 0, 0, 0)
	if lpo.opticalType != hccn.OpticalTypeLPO || len(lpo.hostSnr) != 0 || len(lpo.mediaSnr) != 0 ||
		!reflect.DeepEqual(lpo.txVpp, map[int]float64{0: 600.0, 1: 249.9, 2: 1200.1}) ||
		!reflect.DeepEqual(lpo.rxVpp, map[int]float64{0: 250.0, 1: -10.5, 2: 0, 3: 800.1}) {
		t.Fatalf("unexpected LPO parse: %+v", lpo)
	}
}
func TestPromUpdateOpticalModuleInfo(t *testing.T) {
	initNpuOpticalDesc()
	cardLabel := []string{"card0", "Ascend950", "uuid", "pcie", "vdie", "ns", "pod", "ctr"}
	var got []string
	patches := gomonkey.ApplyFunc(doUpdateMetric, func(_ chan<- prometheus.Metric, _ time.Time, _ interface{}, labels []string, _ *prometheus.Desc) {
		got = append(got, strings.Join(labels[len(labels)-2:], "|"))
	})
	defer patches.Reset()
	ch := make(chan prometheus.Metric, 4)
	odsp := &opticalNpuPortInfo{OpticalNpuInfo: &common.OpticalNpuInfo{Udie: 1, Port: 0}, moduleInfo: opticalModuleInfo{
		opticalType: hccn.OpticalTypeODSP, hostSnr: map[int]float64{0: 21.7}, mediaSnr: map[int]float64{0: 23.7}}}
	promUpdateOpticalModuleInfo(ch, time.Now(), append(cardLabel, "1", "0"), odsp)
	if !reflect.DeepEqual(got, []string{"0|ODSP", "0|ODSP"}) {
		t.Fatalf("ODSP labels=%v", got)
	}
	got = nil
	lpo := &opticalNpuPortInfo{OpticalNpuInfo: &common.OpticalNpuInfo{Udie: 0, Port: 3}, moduleInfo: opticalModuleInfo{
		opticalType: hccn.OpticalTypeLPO, txVpp: map[int]float64{1: 600}, rxVpp: map[int]float64{2: 500}}}
	promUpdateOpticalModuleInfo(ch, time.Now(), append(cardLabel, "0", "3"), lpo)
	if !reflect.DeepEqual(got, []string{"1|LPO", "2|LPO"}) {
		t.Fatalf("LPO labels=%v", got)
	}
}
func TestTelegrafOpticalModuleMetrics(t *testing.T) {
	initNpuOpticalDesc()
	cache := opticalNpuCache{chip: colcommon.HuaWeiAIChip{LogicID: 3}, extInfo: []*opticalNpuPortInfo{nil,
		{OpticalNpuInfo: &common.OpticalNpuInfo{Udie: 1, Port: 0}, moduleInfo: opticalModuleInfo{
			opticalType: hccn.OpticalTypeODSP, hostSnr: map[int]float64{0: 21.7}, mediaSnr: map[int]float64{0: 23.7}}},
		{OpticalNpuInfo: &common.OpticalNpuInfo{Udie: 0, Port: 3}, moduleInfo: opticalModuleInfo{
			opticalType: hccn.OpticalTypeLPO, txVpp: map[int]float64{0: 600}, rxVpp: map[int]float64{0: 500}}},
	}}
	metrics := telegrafOpticalModuleMetrics(cache)
	if len(metrics) != 4 {
		t.Fatalf("telegraf metrics len=%d want=4", len(metrics))
	}
	fields := map[string]float64{}
	for _, m := range metrics {
		if m.ExtraLabels[ubDieIDLabel] == "" || m.ExtraLabels[ubPortIDLabel] == "" ||
			m.ExtraLabels[opticalLaneIDLabel] != "0" || m.ExtraLabels[hccn.OpticalTypeKey] == "" {
			t.Errorf("unexpected labels: %v", m.ExtraLabels)
		}
		for k, v := range m.Fields {
			fields[k] = v.(float64)
		}
	}
	want := map[string]float64{"npu_chip_info_optical_host_snr": 21.7, "npu_chip_info_optical_media_snr": 23.7,
		"npu_chip_info_optical_tx_vpp": 600, "npu_chip_info_optical_rx_vpp": 500}
	if !reflect.DeepEqual(fields, want) {
		t.Fatalf("fields=%v want=%v", fields, want)
	}
}
func TestSerdesCollectorIsSupported(t *testing.T) {
	for _, tc := range []struct {
		devType string
		want    bool
	}{{api.Ascend910A3, false}, {api.Ascend910A5, true}} {
		n := mockNewNpuCollector()
		patches := gomonkey.NewPatches()
		patches.ApplyMethodReturn(n.Dmgr, "GetDevType", tc.devType)
		if got := (&SerdesCollector{}).IsSupported(n); got != tc.want {
			t.Errorf("devType=%s IsSupported=%v want=%v", tc.devType, got, tc.want)
		}
		patches.Reset()
	}
}
func setSerdesTestPorts(t *testing.T) {
	t.Helper()
	old := colcommon.NpuDevPortInfos.GetPortMap(0)
	colcommon.NpuDevPortInfos.SetPortMap(0, map[int][]common.NpuDevPortInfo{
		0: {{PortID: 1, PortType: "UB", LinkStatus: "UP"}, {PortID: 2, PortType: "UB", LinkStatus: "UP"}},
	})
	colcommon.NpuDevPortInfos.Init()
	t.Cleanup(func() {
		colcommon.NpuDevPortInfos.SetPortMap(0, old)
		colcommon.NpuDevPortInfos.Init()
	})
}
func TestSerdesCollectToCache(t *testing.T) {
	setSerdesTestPorts(t)
	n := mockNewNpuCollector()
	chips := []colcommon.HuaWeiAIChip{{CardId: 0, PhyId: 0, LogicID: 0}}
	c := &SerdesCollector{}
	fail := false
	targets := map[int32]bool{}
	patches := gomonkey.ApplyFunc(hccn.GetNpuSerdesSnrInfo, func(logicID, udieID, portID int32) (map[int]uint64, error) {
		if fail {
			return nil, errors.New("serdes failed")
		}
		if logicID != 0 || udieID != 0 {
			t.Errorf("unexpected target logic=%d udie=%d port=%d", logicID, udieID, portID)
		}
		targets[portID] = true
		return map[int]uint64{0: uint64(459340 + portID)}, nil
	})
	defer patches.Reset()
	c.CollectToCache(n, chips)
	if len(targets) != 2 || !targets[1] || !targets[2] {
		t.Fatalf("all ports should be queried, targets=%v", targets)
	}
	caches := colcommon.GetInfoFromCache[serdesCache](n, colcommon.GetCacheKey(c))
	cache, ok := caches[0]
	if !ok || len(cache.ports) != 2 {
		t.Fatalf("unexpected cache ok=%v cache=%+v", ok, cache)
	}
	got := map[int]uint64{}
	for _, port := range cache.ports {
		got[port.Port] = port.SerdesSnr[0]
	}
	if !reflect.DeepEqual(got, map[int]uint64{1: 459341, 2: 459342}) {
		t.Errorf("serdes values=%v", got)
	}
	fail = true
	c.CollectToCache(n, chips)
	caches = colcommon.GetInfoFromCache[serdesCache](n, colcommon.GetCacheKey(c))
	if len(caches[0].ports) != 0 {
		t.Errorf("failed source should clear stale samples: %+v", caches[0].ports)
	}
}
func TestPromUpdateSerdesInfo(t *testing.T) {
	initSerdesDesc()
	type metricCall struct {
		desc   *prometheus.Desc
		value  interface{}
		labels []string
	}
	var calls []metricCall
	patches := gomonkey.ApplyFunc(doUpdateMetric, func(_ chan<- prometheus.Metric, _ time.Time,
		value interface{}, labels []string, desc *prometheus.Desc) {
		calls = append(calls, metricCall{desc, value, append([]string{}, labels...)})
	})
	defer patches.Reset()
	cardLabel := []string{"card0", "Ascend950", "uuid", "pcie", "vdie", "ns", "pod", "ctr"}
	cache := serdesCache{ports: []serdesPortInfo{{Udie: 0, Port: 4, SerdesSnr: map[int]uint64{0: 459340}}}}
	promUpdateSerdesInfo(make(chan prometheus.Metric, 2), time.Now(), cardLabel, cache)
	if len(calls) != 1 || calls[0].desc != serdesSnrDesc || calls[0].value != uint64(459340) ||
		!reflect.DeepEqual(calls[0].labels[len(cardLabel):], []string{"0", "4", "0"}) {
		t.Fatalf("unexpected prometheus calls: %+v", calls)
	}
}
func TestTelegrafSerdesMetrics(t *testing.T) {
	initSerdesDesc()
	metrics := telegrafSerdesMetrics(serdesCache{
		chip:  colcommon.HuaWeiAIChip{LogicID: 3},
		ports: []serdesPortInfo{{Udie: 1, Port: 4, SerdesSnr: map[int]uint64{0: 459340}}},
	})
	if len(metrics) != 1 {
		t.Fatalf("telegraf metrics len=%d want=1", len(metrics))
	}
	m := metrics[0]
	if m.ExtraLabels[ubDieIDLabel] != "1" || m.ExtraLabels[ubPortIDLabel] != "4" ||
		m.ExtraLabels[opticalLaneIDLabel] != "0" {
		t.Errorf("unexpected labels: %v", m.ExtraLabels)
	}
	if _, hasType := m.ExtraLabels[hccn.OpticalTypeKey]; hasType || m.Fields["npu_chip_info_serdes_snr"] != uint64(459340) {
		t.Errorf("unexpected fields or labels: fields=%v labels=%v", m.Fields, m.ExtraLabels)
	}
}

// TestPromUpdateOpticalInfo test update prometheus update inf
func TestPromUpdateOpticalInfo(t *testing.T) {
	convey.Convey("TestPromUpdateOpticalInfo", t, func() {
		ch := make(chan prometheus.Metric, 100)
		timestamp := time.Now()
		cardLabel := []string{"card0"}
		patches := gomonkey.ApplyFunc(validateNotNilForEveryElement, func(objs ...interface{}) bool {
			return objs != nil
		})
		defer patches.Reset()

		convey.Convey("When cache extInfo is nil", func() {
			cache := opticalNpuCache{extInfo: nil}
			promUpdateOpticalInfo(ch, cache, timestamp, cardLabel)
			convey.So(len(ch), convey.ShouldEqual, 0)
		})

		convey.Convey("When cache has valid data", func() {
			cache := opticalNpuCache{extInfo: mockOpticalInfoNpu()}
			callCount := 0
			callTelCount := 0
			colcommon.EnableLegacyMetrics = false
			mockFiledMap := make(map[string]interface{})
			patches.ApplyFunc(doUpdateMetric, func(ch chan<- prometheus.Metric, timestamp time.Time, value interface{}, cardLabel []string, desc *prometheus.Desc) {
				callCount++
			})
			patches.ApplyFunc(doUpdateMetricWithValidateNum, func(ch chan<- prometheus.Metric, ts time.Time, val float64, labels []string, desc *prometheus.Desc) {
				callCount++
			})
			patches.ApplyFunc(doUpdateTelegrafWithValidateNum, func(fieldMap map[string]interface{}, desc *prometheus.Desc, value float64, extInfo string) {
				callTelCount++
			})
			patches.ApplyFunc(doUpdateTelegraf, func(fieldMap map[string]interface{}, desc *prometheus.Desc, value interface{}, extInfo string) {
				callTelCount++
			})

			promUpdateOpticalInfo(ch, cache, timestamp, cardLabel)
			telegrafUpdateOpticalInfo(cache, mockFiledMap)
			expectedCalls := colcommon.NpuDevPortInfos.GetCount() * opticalMetricsNum
			convey.So(callCount, convey.ShouldEqual, expectedCalls)
			convey.So(callTelCount, convey.ShouldEqual, expectedCalls)
		})
	})
}

// TestPromUpdateOpticalInfoNew tests new format emission for optical metrics (always emits)
func TestPromUpdateOpticalInfoNew(t *testing.T) {
	convey.Convey("TestPromUpdateOpticalInfoNew", t, func() {
		ch := make(chan prometheus.Metric, 100)
		timestamp := time.Now()
		extendedLabel := []string{"card0", "0", "1"}

		info := &opticalNpuPortInfo{OpticalNpuInfo: &common.OpticalNpuInfo{
			OpticalIndex:    2,
			OpticalTxPower0: 1.0,
			OpticalTxPower1: 1.0,
			OpticalTxPower2: 1.0,
			OpticalTxPower3: 1.0,
			OpticalRxPower0: 1.0,
			OpticalRxPower1: 1.0,
			OpticalRxPower2: 1.0,
			OpticalRxPower3: 1.0,
		}}

		initNpuOpticalDesc()

		convey.Convey("Always emits new format metrics regardless of EnableLegacyMetrics", func() {
			for _, enableLegacy := range []bool{false, true} {
				colcommon.EnableLegacyMetrics = enableLegacy
				func() {
					callCount := 0
					lastLabels := []string{}
					patches := gomonkey.NewPatches()
					patches.ApplyFunc(doUpdateMetric, func(ch chan<- prometheus.Metric,
						ts time.Time, val interface{}, labels []string, desc *prometheus.Desc) {
						callCount++
						lastLabels = labels
					})
					patches.ApplyFunc(doUpdateMetricWithValidateNum, func(ch chan<- prometheus.Metric,
						ts time.Time, val float64, labels []string, desc *prometheus.Desc) {
						callCount++
						lastLabels = labels
					})
					defer patches.Reset()

					promUpdateOpticalInfoNew(ch, timestamp, info, extendedLabel)
					convey.So(callCount, convey.ShouldEqual, opticalMetricsNum)
					// new format should include udie/port labels
					convey.So(len(lastLabels), convey.ShouldEqual, len(extendedLabel))
				}()
			}
		})
	})
}

// TestStoreOpticalNpuInfos test storeOpticalNpuInfos function
func TestStoreOpticalNpuInfos(t *testing.T) {
	convey.Convey("TestStoreOpticalNpuInfos", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()

		// Test data
		testInfoMap := map[string]string{
			txNpuPower0:  "10.0",
			txNpuPower1:  "20.0",
			rxNpuPower0:  "50.0",
			opticalIndex: "5",
		}

		// Simple mock that returns expected values
		patches.ApplyFunc(storeSingleOpticalNpuInfo, func(str string, logicID int32, uDie, port int, convertType string) interface{} {
			if convertType == "int" {
				return 5
			}
			return 10.0 + float64(uDie*10+port*5)
		})

		// Call and verify
		result := storeOpticalNpuInfos(testInfoMap, 0, 0, 0)
		convey.So(result, convey.ShouldNotBeNil)
		convey.So(result.OpticalIndex, convey.ShouldEqual, 5)
		convey.So(result.OpticalTxPower0, convey.ShouldNotEqual, 0)
		convey.So(result.OpticalRxPower0, convey.ShouldNotEqual, 0)
	})
}

// TestStoreSingleOpticalNpuInfo test storeSingleOpticalNpuInfo function
func TestStoreSingleOpticalNpuInfo(t *testing.T) {
	convey.Convey("TestStoreSingleOpticalNpuInfo", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()

		// Mock logging
		patches.ApplyFunc(hwlog.RunLog.Errorf, func(format string, args ...interface{}) {})

		convey.Convey("Test int conversion success", func() {
			patches.ApplyFuncReturn(hccn.GetIntDataFromStrNpu, 10, nil)
			result := storeSingleOpticalNpuInfo("10", 0, 0, 0, "int")
			convey.So(result, convey.ShouldEqual, 10)
		})

		convey.Convey("Test float conversion success", func() {
			patches.ApplyFuncReturn(hccn.GetFloatDataFromStrNpu, 10.5, nil)
			result := storeSingleOpticalNpuInfo("10.5", 0, 0, 0, "float")
			convey.So(result, convey.ShouldEqual, 10.5)
		})

		convey.Convey("Test int conversion failure", func() {
			patches.ApplyFuncReturn(hccn.GetIntDataFromStrNpu, 0, fmt.Errorf("parse error"))
			result := storeSingleOpticalNpuInfo("invalid", 0, 0, 0, "int")
			convey.So(result, convey.ShouldEqual, 0)
		})

		convey.Convey("Test float conversion failure", func() {
			patches.ApplyFuncReturn(hccn.GetFloatDataFromStrNpu, 0.0, fmt.Errorf("parse error"))
			result := storeSingleOpticalNpuInfo("invalid", 0, 0, 0, "float")
			convey.So(result, convey.ShouldEqual, 0.0)
		})

		convey.Convey("Test invalid convert type", func() {
			result := storeSingleOpticalNpuInfo("10", 0, 0, 0, "invalid")
			convey.So(result, convey.ShouldEqual, common.RetError)
		})
	})
}

// TestOpticalCollectorIsParallel tests OpticalCollector IsParallel
func TestOpticalCollectorIsParallel(t *testing.T) {
	n := mockNewNpuCollector()
	convey.Convey("isParallel returns true", t, func() {
		c := &OpticalCollector{}
		convey.So(c.IsParallel(n), convey.ShouldBeTrue)
		convey.So(c.DcmiSupported, convey.ShouldBeFalse)
	})
}
