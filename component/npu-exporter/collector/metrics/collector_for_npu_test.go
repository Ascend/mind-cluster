/* Copyright 2026 Huawei Technologies Co., Ltd.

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
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/api"
	"ascend-common/devmanager"
	"ascend-common/devmanager/common"
	colcommon "huawei.com/npu-exporter/v6/collector/common"
	"huawei.com/npu-exporter/v6/collector/container"
)

const (
	testLogicID0     = int32(0)
	defaultUtilValue = -1
	testAicUtil      = uint32(50)
	testAivUtil      = uint32(60)
	testAicoreUtil   = uint32(70)
	testNpuUtil      = uint32(80)
	testAICoreUtil   = uint32(75)
	testVectorUtil   = uint32(65)
	testOverallUtil  = uint32(85)
	apiCallFailedMsg = "api call failed"
)

// TestIsSupportNetworkHealthDevices
func TestIsSupportNetworkHealthDevices(t *testing.T) {
	cases := []struct {
		name        string
		devType     string
		mainBoardId uint32
		expected    bool
	}{
		{"Ascend910A3, 0 => true", api.Ascend910A3, 0, true},
		{"Ascend910A5, Atlas9501DMainBoardID => true", api.Ascend910A5, api.Atlas9501DMainBoardID, true},
		{"Ascend910A5, Atlas3504PMainBoardID => false", api.Ascend910A5, api.Atlas3504PMainBoardID, false},
		{"Ascend910A5, daYuMainBoardId => true", api.Ascend910A5, daYuMainBoardId, true},
		{"Ascend910A5, yinHeMainBoardId => true", api.Ascend910A5, yinHeMainBoardId, true},
		{"Ascend910A5, ubxMainBoardId => true", api.Ascend910A5, ubxMainBoardId, true},
	}
	for _, c := range cases {
		convey.Convey(c.name, t, func() {
			result := isSupportNetworkHealthDevices(c.devType, c.mainBoardId)
			convey.So(result, convey.ShouldEqual, c.expected)
		})
	}
}

const (
	testCardNum        = int32(4)
	testUnsupportedDev = "UnsupportedDevType"
	testSupportedDev   = api.Ascend910A
)

type collectCardNumTestCase struct {
	name        string
	devType     string
	cardNum     int32
	cardListErr error
	expectCache bool
	expectValue int32
}

func buildCollectCardNumTestCases() []collectCardNumTestCase {
	return []collectCardNumTestCase{
		{
			name:        "should return early when device type is not supported",
			devType:     testUnsupportedDev,
			cardNum:     0,
			cardListErr: nil,
			expectCache: false,
			expectValue: 0,
		},
		{
			name:        "should log error and return when GetCardList fails",
			devType:     testSupportedDev,
			cardNum:     0,
			cardListErr: errors.New(apiCallFailedMsg),
			expectCache: false,
			expectValue: 0,
		},
		{
			name:        "should store card number to cache when GetCardList succeeds",
			devType:     testSupportedDev,
			cardNum:     testCardNum,
			cardListErr: nil,
			expectCache: true,
			expectValue: testCardNum,
		},
	}
}

func TestCollectCardNum(t *testing.T) {
	for _, tt := range buildCollectCardNumTestCases() {
		convey.Convey(tt.name, t, func() {
			dmgr := &devmanager.DeviceManager{}
			patches := gomonkey.NewPatches()
			patches.ApplyMethodReturn(dmgr, "GetDevType", tt.devType)
			patches.ApplyMethodReturn(dmgr, "GetCardList", tt.cardNum, []int32{}, tt.cardListErr)
			defer patches.Reset()

			n := &colcommon.NpuCollector{Dmgr: dmgr}
			c := &BaseInfoCollector{}

			collectCardNum(n, c)

			cacheVal, ok := c.LocalCache.Load(colcommon.MachineInfoCardDescKey)
			convey.So(ok, convey.ShouldEqual, tt.expectCache)
			if tt.expectCache {
				convey.So(cacheVal, convey.ShouldEqual, tt.expectValue)
			}
		})
	}
}

type updateMachineInfoCardMetricTestCase struct {
	name         string
	setupCache   func(*sync.Map)
	expectMetric bool
}

func buildUpdateMachineInfoCardMetricTestCases() []updateMachineInfoCardMetricTestCase {
	return []updateMachineInfoCardMetricTestCase{
		{
			name: "should not send metric when cache key not found",
			setupCache: func(localCache *sync.Map) {
			},
			expectMetric: false,
		},
		{
			name: "should not send metric when cache value type is wrong",
			setupCache: func(localCache *sync.Map) {
				localCache.Store(colcommon.MachineInfoCardDescKey, "invalid_type")
			},
			expectMetric: false,
		},
		{
			name: "should send metric when cache value is valid int32",
			setupCache: func(localCache *sync.Map) {
				localCache.Store(colcommon.MachineInfoCardDescKey, int32(testCardNum))
			},
			expectMetric: true,
		},
	}
}

func TestUpdateMachineInfoCardMetric(t *testing.T) {
	for _, tt := range buildUpdateMachineInfoCardMetricTestCases() {
		convey.Convey(tt.name, t, func() {
			localCache := &sync.Map{}
			tt.setupCache(localCache)

			ch := make(chan prometheus.Metric, 1)
			go func() {
				updateMachineInfoCardMetric(ch, localCache)
				close(ch)
			}()

			var metric prometheus.Metric
			var received bool
			for m := range ch {
				metric = m
				received = true
			}

			convey.So(received, convey.ShouldEqual, tt.expectMetric)
			if tt.expectMetric {
				convey.So(metric, convey.ShouldNotBeNil)
			}
		})
	}
}

const (
	testLogicID           = int32(0)
	testHealthCode        = 0
	testNetworkHealthCode = 0
)

type getNetworkHealthyTestCase struct {
	name         string
	logicID      int32
	netCode      uint32
	getNetErr    error
	expectStatus string
}

func buildGetNetworkHealthyTestCases() []getNetworkHealthyTestCase {
	return []getNetworkHealthyTestCase{
		{
			name:         "should return Unknown when GetDeviceNetWorkHealth fails",
			logicID:      testLogicID,
			netCode:      0,
			getNetErr:    errors.New(apiCallFailedMsg),
			expectStatus: colcommon.Unknown,
		},
		{
			name:         "should return Healthy when netCode is NetworkInit",
			logicID:      testLogicID,
			netCode:      common.NetworkInit,
			getNetErr:    nil,
			expectStatus: colcommon.Healthy,
		},
		{
			name:         "should return Healthy when netCode is NetworkSuccess",
			logicID:      testLogicID,
			netCode:      common.NetworkSuccess,
			getNetErr:    nil,
			expectStatus: colcommon.Healthy,
		},
		{
			name:         "should return UnHealthy when netCode is other value",
			logicID:      testLogicID,
			netCode:      1,
			getNetErr:    nil,
			expectStatus: colcommon.UnHealthy,
		},
	}
}

func TestGetNetworkHealthy(t *testing.T) {
	for _, tt := range buildGetNetworkHealthyTestCases() {
		convey.Convey(tt.name, t, func() {
			dmgr := &devmanager.DeviceManager{}
			patches := gomonkey.ApplyMethodReturn(dmgr, "GetDeviceNetWorkHealth", tt.netCode, tt.getNetErr)
			defer patches.Reset()

			result := getNetworkHealthy(tt.logicID, dmgr)
			convey.So(result, convey.ShouldEqual, tt.expectStatus)
		})
	}
}

type getHealthTestCase struct {
	name         string
	logicID      int32
	healthCode   uint32
	getHealthErr error
	expectStatus string
	expectLabel  string
}

func buildGetHealthTestCases() []getHealthTestCase {
	return []getHealthTestCase{
		{
			name:         "should return Unknown/Unknown when GetDeviceHealth fails",
			logicID:      testLogicID,
			healthCode:   0,
			getHealthErr: errors.New(apiCallFailedMsg),
			expectStatus: colcommon.Unknown,
			expectLabel:  colcommon.Unknown,
		},
		{
			name:         "should return Healthy/Healthy when health is 0",
			logicID:      testLogicID,
			healthCode:   healthCodeHealthy,
			getHealthErr: nil,
			expectStatus: colcommon.Healthy,
			expectLabel:  colcommon.Healthy,
		},
		{
			name:         "should return UnHealthy/Warning when health is 1",
			logicID:      testLogicID,
			healthCode:   healthCodeWarning,
			getHealthErr: nil,
			expectStatus: colcommon.UnHealthy,
			expectLabel:  colcommon.Warning,
		},
		{
			name:         "should return UnHealthy/Alarm when health is 2",
			logicID:      testLogicID,
			healthCode:   healthCodeAlarm,
			getHealthErr: nil,
			expectStatus: colcommon.UnHealthy,
			expectLabel:  colcommon.Alarm,
		},
		{
			name:         "should return UnHealthy/Critical when health is 3",
			logicID:      testLogicID,
			healthCode:   healthCodeCritical,
			getHealthErr: nil,
			expectStatus: colcommon.UnHealthy,
			expectLabel:  colcommon.Critical,
		},
		{
			name:         "should return Unknown/Unknown when health code is undefined",
			logicID:      testLogicID,
			healthCode:   4,
			getHealthErr: nil,
			expectStatus: colcommon.Unknown,
			expectLabel:  colcommon.Unknown,
		},
	}
}

func TestGetHealth(t *testing.T) {
	for _, tt := range buildGetHealthTestCases() {
		convey.Convey(tt.name, t, func() {
			dmgr := &devmanager.DeviceManager{}
			patches := gomonkey.ApplyMethodReturn(dmgr, "GetDeviceHealth", tt.healthCode, tt.getHealthErr)
			defer patches.Reset()

			status, label := getHealth(tt.logicID, dmgr)
			convey.So(status, convey.ShouldEqual, tt.expectStatus)
			convey.So(label, convey.ShouldEqual, tt.expectLabel)
		})
	}
}

func TestGetHealthTimeout(t *testing.T) {
	convey.Convey("should return Unknown/Unknown without blocking when GetDeviceHealth times out", t, func() {
		dmgr := &devmanager.DeviceManager{}
		released := make(chan struct{})
		patches := gomonkey.ApplyMethod(&devmanager.DeviceManager{}, "GetDeviceHealth",
			func(_ *devmanager.DeviceManager, _ int32) (uint32, error) {
				<-released
				return healthCodeHealthy, nil
			})
		defer patches.Reset()
		defer close(released)

		origTimeout := getHealthTimeout
		getHealthTimeout = 20 * time.Millisecond
		defer func() { getHealthTimeout = origTimeout }()

		begin := time.Now()
		status, label := getHealth(testLogicID, dmgr)
		convey.So(status, convey.ShouldEqual, colcommon.Unknown)
		convey.So(label, convey.ShouldEqual, colcommon.Unknown)
		convey.So(time.Since(begin) < time.Second, convey.ShouldBeTrue)
	})
}

type healthResp struct {
	healthClass string
	statusLabel string
}

func TestGetHealthWithRetry(t *testing.T) {
	cases := []struct {
		name        string
		responses   []healthResp
		expectClass string
		expectLabel string
		expectCalls int
	}{
		{
			name:        "should not retry when first attempt succeeds",
			responses:   []healthResp{{colcommon.UnHealthy, colcommon.Warning}},
			expectClass: colcommon.UnHealthy,
			expectLabel: colcommon.Warning,
			expectCalls: 1,
		},
		{
			name: "should retry once and return result when retry succeeds",
			responses: []healthResp{
				{colcommon.Unknown, colcommon.Unknown},
				{colcommon.Healthy, colcommon.Healthy},
			},
			expectClass: colcommon.Healthy,
			expectLabel: colcommon.Healthy,
			expectCalls: 2,
		},
		{
			name: "should return unknown when both attempts return unknown",
			responses: []healthResp{
				{colcommon.Unknown, colcommon.Unknown},
				{colcommon.Unknown, colcommon.Unknown},
			},
			expectClass: colcommon.Unknown,
			expectLabel: colcommon.Unknown,
			expectCalls: 2,
		},
	}
	for _, tc := range cases {
		convey.Convey(tc.name, t, func() {
			dmgr := &devmanager.DeviceManager{}
			calls := 0
			patches := gomonkey.ApplyFunc(getHealth,
				func(_ int32, _ devmanager.DeviceInterface) (string, string) {
					resp := tc.responses[calls]
					calls++
					return resp.healthClass, resp.statusLabel
				})
			defer patches.Reset()

			healthClass, statusLabel := getHealthWithRetry(testLogicID, dmgr)
			convey.So(calls, convey.ShouldEqual, tc.expectCalls)
			convey.So(healthClass, convey.ShouldEqual, tc.expectClass)
			convey.So(statusLabel, convey.ShouldEqual, tc.expectLabel)
		})
	}
}

type getHealthCodeTestCase struct {
	name         string
	healthStatus string
	expectCode   int
}

func buildGetHealthCodeTestCases() []getHealthCodeTestCase {
	return []getHealthCodeTestCase{
		{
			name:         "should return UnRetError when health is NotReport",
			healthStatus: colcommon.NotReport,
			expectCode:   common.UnRetError,
		},
		{
			name:         "should return FailedValue when health is Unknown",
			healthStatus: colcommon.Unknown,
			expectCode:   common.FailedValue,
		},
		{
			name:         "should return HealthyCode when health is Healthy",
			healthStatus: colcommon.Healthy,
			expectCode:   colcommon.HealthyCode,
		},
		{
			name:         "should return UnhealthyCode when health is UnHealthy",
			healthStatus: colcommon.UnHealthy,
			expectCode:   colcommon.UnhealthyCode,
		},
		{
			name:         "should return UnhealthyCode when health is Warning",
			healthStatus: colcommon.Warning,
			expectCode:   colcommon.UnhealthyCode,
		},
		{
			name:         "should return UnhealthyCode when health is Alarm",
			healthStatus: colcommon.Alarm,
			expectCode:   colcommon.UnhealthyCode,
		},
		{
			name:         "should return UnhealthyCode when health is Critical",
			healthStatus: colcommon.Critical,
			expectCode:   colcommon.UnhealthyCode,
		},
	}
}

func TestGetHealthCode(t *testing.T) {
	for _, tt := range buildGetHealthCodeTestCases() {
		convey.Convey(tt.name, t, func() {
			result := getHealthCode(tt.healthStatus)
			convey.So(result, convey.ShouldEqual, tt.expectCode)
		})
	}
}

type countHealthStatusTestCase struct {
	name            string
	chips           []colcommon.HuaWeiAIChip
	caches          map[int32]chipCache
	expectHealthy   int32
	expectUnhealthy int32
	expectUnknown   int32
}

func buildCountHealthStatusTestCases() []countHealthStatusTestCase {
	return []countHealthStatusTestCase{
		{
			name:  "should count all healthy chips",
			chips: []colcommon.HuaWeiAIChip{{PhyId: 0}, {PhyId: 1}},
			caches: map[int32]chipCache{
				0: {HealthStatus: colcommon.Healthy},
				1: {HealthStatus: colcommon.Healthy},
			},
			expectHealthy:   2,
			expectUnhealthy: 0,
			expectUnknown:   0,
		},
		{
			name:  "should count mixed health statuses",
			chips: []colcommon.HuaWeiAIChip{{PhyId: 0}, {PhyId: 1}, {PhyId: 2}, {PhyId: 3}},
			caches: map[int32]chipCache{
				0: {HealthStatus: colcommon.Healthy},
				1: {HealthStatus: colcommon.UnHealthy},
				2: {HealthStatus: colcommon.Unknown},
				3: {HealthStatus: colcommon.UnHealthy},
			},
			expectHealthy:   1,
			expectUnhealthy: 2,
			expectUnknown:   1,
		},
		{
			name:  "should count chips missing from cache as unknown",
			chips: []colcommon.HuaWeiAIChip{{PhyId: 0}, {PhyId: 1}},
			caches: map[int32]chipCache{
				0: {HealthStatus: colcommon.Healthy},
			},
			expectHealthy:   1,
			expectUnhealthy: 0,
			expectUnknown:   1,
		},
		{
			name:  "should treat unsupported health status as unknown",
			chips: []colcommon.HuaWeiAIChip{{PhyId: 0}, {PhyId: 1}},
			caches: map[int32]chipCache{
				0: {HealthStatus: colcommon.Healthy},
				1: {HealthStatus: ""},
			},
			expectHealthy:   1,
			expectUnhealthy: 0,
			expectUnknown:   1,
		},
		{
			name:            "should return zero when no chips",
			chips:           []colcommon.HuaWeiAIChip{},
			caches:          map[int32]chipCache{0: {HealthStatus: colcommon.Healthy}},
			expectHealthy:   0,
			expectUnhealthy: 0,
			expectUnknown:   0,
		},
	}
}

func TestCountHealthStatus(t *testing.T) {
	for _, tt := range buildCountHealthStatusTestCases() {
		convey.Convey(tt.name, t, func() {
			healthy, unhealthy, unknown := countHealthStatus(tt.chips, tt.caches)
			convey.So(healthy, convey.ShouldEqual, tt.expectHealthy)
			convey.So(unhealthy, convey.ShouldEqual, tt.expectUnhealthy)
			convey.So(unknown, convey.ShouldEqual, tt.expectUnknown)
		})
	}
}

// replayCollector re-emits pre-built metrics into a registry so they can be gathered by name.
type replayCollector struct {
	metrics []prometheus.Metric
}

func (c *replayCollector) Describe(_ chan<- *prometheus.Desc) {}

func (c *replayCollector) Collect(out chan<- prometheus.Metric) {
	for _, m := range c.metrics {
		out <- m
	}
}

// gatherGaugeValues drains ch and returns gauge values keyed by metric name.
func gatherGaugeValues(ch chan prometheus.Metric) map[string]float64 {
	metrics := make([]prometheus.Metric, 0)
	for m := range ch {
		metrics = append(metrics, m)
	}
	registry := prometheus.NewRegistry()
	registry.MustRegister(&replayCollector{metrics: metrics})
	families, err := registry.Gather()
	if err != nil {
		return map[string]float64{}
	}
	values := make(map[string]float64)
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			if gauge := metric.GetGauge(); gauge != nil {
				values[family.GetName()] = gauge.GetValue()
			}
		}
	}
	return values
}

func defaultHealthLabel(status string) string {
	switch status {
	case colcommon.UnHealthy:
		return colcommon.Warning
	case colcommon.Unknown:
		return colcommon.Unknown
	default:
		return colcommon.Healthy
	}
}

func mockChipCacheWithHealth(n *colcommon.NpuCollector, c *BaseInfoCollector, chips []colcommon.HuaWeiAIChip,
	healthByPhyID map[int32]string, labelByPhyID map[int32]string) {
	localCache := sync.Map{}
	for _, chip := range chips {
		status := healthByPhyID[chip.PhyId]
		if status == "" {
			status = colcommon.Healthy
		}
		label := labelByPhyID[chip.PhyId]
		if label == "" {
			label = defaultHealthLabel(status)
		}
		localCache.Store(chip.PhyId, chipCache{chip: chip, timestamp: time.Now(), HealthStatus: status,
			HealthStatusLabel: label,
			ErrorCodes:        []int64{0}, Temperature: 0, Power: 0, Voltage: 0, AICoreCurrentFreq: 0,
			NetHealthStatus: colcommon.Healthy, DevProcessInfo: mockProcessInfo(),
			FrequencyReductionCause: common.RetError})
	}
	colcommon.UpdateCache[chipCache](n, colcommon.GetCacheKey(c), &localCache)
}

func TestUpdatePrometheusMachineHealthMetrics(t *testing.T) {
	for _, tt := range []struct {
		name            string
		healthByPhyID   map[int32]string
		expectHealthy   float64
		expectUnhealthy float64
		expectUnknown   float64
	}{
		{
			name:            "should report all healthy chips",
			healthByPhyID:   map[int32]string{},
			expectHealthy:   float64(maxChipNum),
			expectUnhealthy: 0,
			expectUnknown:   0,
		},
		{
			name: "should report mixed health statuses",
			healthByPhyID: map[int32]string{
				0: colcommon.Healthy,
				1: colcommon.UnHealthy,
				2: colcommon.UnHealthy,
				3: colcommon.Unknown,
			},
			expectHealthy:   5,
			expectUnhealthy: 2,
			expectUnknown:   1,
		},
	} {
		convey.Convey(tt.name, t, func() {
			n := mockNewNpuCollector()
			c := &BaseInfoCollector{}
			chips := mockGetNPUChipList()
			mockChipCacheWithHealth(n, c, chips, tt.healthByPhyID, nil)

			ch := make(chan prometheus.Metric, maxMetricsCount)
			go func() {
				defer close(ch)
				c.UpdatePrometheus(ch, n, mockGetContainerNPUInfo(), chips)
			}()

			values := gatherGaugeValues(ch)
			convey.So(values["machine_npu_nums"], convey.ShouldEqual, float64(len(chips)))
			convey.So(values["machine_healthy_npu_nums"], convey.ShouldEqual, tt.expectHealthy)
			convey.So(values["machine_unhealthy_npu_nums"], convey.ShouldEqual, tt.expectUnhealthy)
			convey.So(values["machine_unknown_npu_nums"], convey.ShouldEqual, tt.expectUnknown)
		})
	}
}

func TestUpdatePrometheusHealthStatusMetric(t *testing.T) {
	type healthSample struct {
		labels map[string]string
		value  float64
	}
	chips := mockGetNPUChipList()[:5]
	healthByPhyID := map[int32]string{
		0: colcommon.Healthy,
		1: colcommon.UnHealthy,
		2: colcommon.UnHealthy,
		3: colcommon.UnHealthy,
		4: colcommon.Unknown,
	}
	labelByPhyID := map[int32]string{
		0: colcommon.Healthy,
		1: colcommon.Warning,
		2: colcommon.Alarm,
		3: colcommon.Critical,
		4: colcommon.Unknown,
	}
	expect := map[string]healthSample{
		"0": {labels: map[string]string{"status": colcommon.Healthy}, value: 1},
		"1": {labels: map[string]string{"status": colcommon.Warning}, value: 0},
		"2": {labels: map[string]string{"status": colcommon.Alarm}, value: 0},
		"3": {labels: map[string]string{"status": colcommon.Critical}, value: 0},
		// getHealthCode(Unknown) returns common.FailedValue (math.MaxInt32); doUpdateMetric converts it to -1.
		"4": {labels: map[string]string{"status": colcommon.Unknown}, value: -1},
	}

	convey.Convey("should expose status label and sample value for all health levels", t, func() {
		n := mockNewNpuCollector()
		c := &BaseInfoCollector{}
		mockChipCacheWithHealth(n, c, chips, healthByPhyID, labelByPhyID)

		ch := make(chan prometheus.Metric, maxMetricsCount)
		go func() {
			defer close(ch)
			c.UpdatePrometheus(ch, n, mockGetContainerNPUInfo(), chips)
		}()

		samples := make(map[string]healthSample)
		for m := range ch {
			if m.Desc() != descHealthStatus {
				continue
			}
			labels, value := readMetricLabelsAndValue(m)
			samples[labels["id"]] = healthSample{labels: labels, value: value}
		}

		convey.So(samples, convey.ShouldHaveLength, len(chips))
		for id, want := range expect {
			got, ok := samples[id]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(got.labels["status"], convey.ShouldEqual, want.labels["status"])
			convey.So(got.value, convey.ShouldEqual, want.value)
			convey.So(got.labels, convey.ShouldHaveLength, len(colcommon.CardLabel)+1)
		}
	})
}

func readMetricLabelsAndValue(m prometheus.Metric) (labels map[string]string, value float64) {
	pb := &dto.Metric{}
	if err := m.Write(pb); err != nil {
		return nil, 0
	}
	labels = make(map[string]string, len(pb.GetLabel()))
	for _, pair := range pb.GetLabel() {
		labels[pair.GetName()] = pair.GetValue()
	}
	if gauge := pb.GetGauge(); gauge != nil {
		value = gauge.GetValue()
	}
	return labels, value
}

func TestGetDefaultProcessLabel(t *testing.T) {
	cardLabel := []string{"0", "npu", "die", "pcie", "ns", "pod", "container"}

	convey.Convey("TestGetDefaultProcessLabel", t, func() {
		convey.Convey("should fill joined container name and container ID", func() {
			info := container.DevicesInfo{ID: "c1", Name: "ns1_pod1_container1"}
			labels, id := getDefaultProcessLabel(cardLabel, info)
			convey.So(id, convey.ShouldEqual, "c1")
			convey.So(labels[:4], convey.ShouldResemble, []string{"0", "npu", "die", "pcie"})
			convey.So(labels[4:], convey.ShouldResemble, []string{"ns", "pod", "ns1_pod1_container1"})
		})

		convey.Convey("should keep empty name and ID when name does not split into 3 parts", func() {
			info := container.DevicesInfo{ID: "c1", Name: "short"}
			labels, id := getDefaultProcessLabel(cardLabel, info)
			convey.So(id, convey.ShouldEqual, "")
			convey.So(labels[6], convey.ShouldEqual, "")
		})

		convey.Convey("should keep empty name and ID for zero-value container info", func() {
			labels, id := getDefaultProcessLabel(cardLabel, container.DevicesInfo{})
			convey.So(id, convey.ShouldEqual, "")
			convey.So(labels[6], convey.ShouldEqual, "")
		})
	})
}

func TestBuildProcessCardLabel(t *testing.T) {
	cardLabel := []string{"0", "npu", "die", "pcie", "ns", "pod", "container"}

	convey.Convey("TestBuildProcessCardLabel", t, func() {
		convey.Convey("should fill real namespace/pod/container values without mutating the input", func() {
			info := container.DevicesInfo{ID: "c1", Name: "ns1_pod1_container1"}
			labels, id := buildProcessCardLabel(cardLabel, info)
			convey.So(id, convey.ShouldEqual, "c1")
			convey.So(labels[:4], convey.ShouldResemble, []string{"0", "npu", "die", "pcie"})
			convey.So(labels[4:], convey.ShouldResemble, []string{"ns1", "pod1", "ns1_pod1_container1"})
			// the original cardLabel should stay unchanged
			convey.So(cardLabel, convey.ShouldResemble, []string{"0", "npu", "die", "pcie", "ns", "pod", "container"})
		})

		convey.Convey("should return an untouched copy with the container ID when name does not split into 3 parts", func() {
			info := container.DevicesInfo{ID: "c1", Name: "short"}
			labels, id := buildProcessCardLabel(cardLabel, info)
			convey.So(id, convey.ShouldEqual, "c1")
			convey.So(labels, convey.ShouldResemble, cardLabel)
			convey.So(cardLabel, convey.ShouldResemble, []string{"0", "npu", "die", "pcie", "ns", "pod", "container"})
		})
	})
}

func TestUpdateProcessInfoForPrometheusNoProcess(t *testing.T) {
	cardLabel := []string{"0", "npu", "die", "pcie", "uuid", "ns", "pod", "container"}

	convey.Convey("TestUpdateProcessInfoForPrometheusNoProcess", t, func() {
		convey.Convey("should report zero process info with the default container ID", func() {
			chip := &chipCache{DevProcessInfo: &common.DevProcessInfo{ProcNum: 0}}
			containerInfos := []container.DevicesInfo{{ID: "c1", Name: "ns1_pod1_container1"}}

			ch := make(chan prometheus.Metric, 4)
			go func() {
				defer close(ch)
				updateProcessInfoForPrometheus(ch, chip, containerInfos, time.Now(), cardLabel)
			}()

			var labels map[string]string
			var value float64
			for m := range ch {
				if m.Desc() == descDevProcessInfo {
					labels, value = readMetricLabelsAndValue(m)
				}
			}

			convey.So(labels, convey.ShouldHaveLength, 10)
			convey.So(labels["id"], convey.ShouldEqual, "0")
			convey.So(labels["model_name"], convey.ShouldEqual, "npu")
			convey.So(labels["vdie_id"], convey.ShouldEqual, "die")
			convey.So(labels["pcie_bus_info"], convey.ShouldEqual, "pcie")
			convey.So(labels["uuid"], convey.ShouldEqual, "uuid")
			convey.So(labels["namespace"], convey.ShouldEqual, "ns")
			convey.So(labels["pod_name"], convey.ShouldEqual, "pod")
			convey.So(labels["container_name"], convey.ShouldEqual, "ns1_pod1_container1")
			convey.So(labels["process_id"], convey.ShouldEqual, "")
			convey.So(labels["container_id"], convey.ShouldEqual, "c1")
			convey.So(value, convey.ShouldEqual, float64(0))
		})

		convey.Convey("should report zero process info without container ID when no container", func() {
			chip := &chipCache{DevProcessInfo: &common.DevProcessInfo{ProcNum: 0}}

			ch := make(chan prometheus.Metric, 4)
			go func() {
				defer close(ch)
				updateProcessInfoForPrometheus(ch, chip, nil, time.Now(), cardLabel)
			}()

			var labels map[string]string
			var value float64
			for m := range ch {
				if m.Desc() == descDevProcessInfo {
					labels, value = readMetricLabelsAndValue(m)
				}
			}

			convey.So(labels, convey.ShouldHaveLength, 10)
			convey.So(labels["id"], convey.ShouldEqual, "0")
			convey.So(labels["model_name"], convey.ShouldEqual, "npu")
			convey.So(labels["vdie_id"], convey.ShouldEqual, "die")
			convey.So(labels["pcie_bus_info"], convey.ShouldEqual, "pcie")
			convey.So(labels["uuid"], convey.ShouldEqual, "uuid")
			convey.So(labels["namespace"], convey.ShouldEqual, "ns")
			convey.So(labels["pod_name"], convey.ShouldEqual, "pod")
			convey.So(labels["container_name"], convey.ShouldEqual, "")
			convey.So(labels["process_id"], convey.ShouldEqual, "")
			convey.So(labels["container_id"], convey.ShouldEqual, "")
			convey.So(value, convey.ShouldEqual, float64(0))
		})
	})
}

func TestUpdateContainerInfo(t *testing.T) {
	cardLabel := []string{"0", "npu", "die", "pcie", "uuid", "ns", "pod", "container"}

	convey.Convey("TestUpdateContainerInfo", t, func() {
		convey.Convey("should report a single metric for one container", func() {
			chip := &chipCache{timestamp: time.Now()}
			containerInfos := []container.DevicesInfo{{ID: "c1", Name: "ns1_pod1_container1"}}

			metrics := collectContainerInfoMetrics(chip, containerInfos, cardLabel)

			convey.So(metrics, convey.ShouldHaveLength, 1)
			labels, value := readMetricLabelsAndValue(metrics[0])
			convey.So(labels["containerID"], convey.ShouldEqual, "c1")
			convey.So(labels["containerName"], convey.ShouldEqual, "ns1_pod1_container1")
			convey.So(labels["namespace"], convey.ShouldEqual, "ns1")
			convey.So(labels["pod_name"], convey.ShouldEqual, "pod1")
			convey.So(labels["container_name"], convey.ShouldEqual, "container1")
			convey.So(value, convey.ShouldEqual, float64(1))
		})

		convey.Convey("should report real namespace/pod_name/container_name per container in the "+
			"soft-share multi-container scenario", func() {
			chip := &chipCache{timestamp: time.Now()}
			containerInfos := []container.DevicesInfo{
				{ID: "c1", Name: "ns1_pod1_container1"},
				{ID: "c2", Name: "ns2_pod2_container2"},
			}

			metrics := collectContainerInfoMetrics(chip, containerInfos, cardLabel)

			convey.So(metrics, convey.ShouldHaveLength, 2)
			gotByID := make(map[string]map[string]string)
			for _, m := range metrics {
				labels, value := readMetricLabelsAndValue(m)
				convey.So(value, convey.ShouldEqual, float64(1))
				gotByID[labels["containerID"]] = labels
			}
			convey.So(gotByID["c1"], convey.ShouldNotBeNil)
			convey.So(gotByID["c1"]["namespace"], convey.ShouldEqual, "ns1")
			convey.So(gotByID["c1"]["pod_name"], convey.ShouldEqual, "pod1")
			convey.So(gotByID["c1"]["container_name"], convey.ShouldEqual, "container1")
			convey.So(gotByID["c2"], convey.ShouldNotBeNil)
			convey.So(gotByID["c2"]["namespace"], convey.ShouldEqual, "ns2")
			convey.So(gotByID["c2"]["pod_name"], convey.ShouldEqual, "pod2")
			convey.So(gotByID["c2"]["container_name"], convey.ShouldEqual, "container2")
		})

		convey.Convey("should skip containers whose name does not split into 3 parts", func() {
			chip := &chipCache{timestamp: time.Now()}
			containerInfos := []container.DevicesInfo{
				{ID: "bad1", Name: "short"},
				{ID: "bad2", Name: ""},
				{ID: "c3", Name: "ns3_pod3_container3"},
			}

			metrics := collectContainerInfoMetrics(chip, containerInfos, cardLabel)

			convey.So(metrics, convey.ShouldHaveLength, 1)
			labels, value := readMetricLabelsAndValue(metrics[0])
			convey.So(labels["containerID"], convey.ShouldEqual, "c3")
			convey.So(value, convey.ShouldEqual, float64(1))
		})
	})
}

func collectContainerInfoMetrics(chip *chipCache, containerInfos []container.DevicesInfo,
	cardLabel []string) []prometheus.Metric {
	ch := make(chan prometheus.Metric, len(containerInfos)+1)
	go func() {
		defer close(ch)
		updateContainerInfo(ch, containerInfos, cardLabel, chip, colcommon.HuaWeiAIChip{})
	}()
	metrics := make([]prometheus.Metric, 0, len(containerInfos))
	for m := range ch {
		if m.Desc() == npuCtrInfo {
			metrics = append(metrics, m)
		}
	}
	return metrics
}

// TestContainerTotalMemoryMetricName verifies the corrected public metric name for issue #1001.
func TestContainerTotalMemoryMetricName(t *testing.T) {
	desc := npuCtrTotalMemory.String()
	if !strings.Contains(desc, `fqName: "container_npu_total_memory"`) {
		t.Fatalf("unexpected container memory metric descriptor: %s", desc)
	}
	if strings.Contains(desc, `fqName: "container_npu_totol_memory"`) {
		t.Fatalf("misspelled container memory metric name is still exported: %s", desc)
	}
}
