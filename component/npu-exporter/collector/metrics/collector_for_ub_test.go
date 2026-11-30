/* Copyright(C) 2026-2026. Huawei Technologies Co.,Ltd. All rights reserved.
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
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"

	colcommon "huawei.com/npu-exporter/v6/collector/common"
	"huawei.com/npu-exporter/v6/utils/logger"
)

func init() {
	logger.HwLogConfig = &hwlog.LogConfig{
		OnlyToStdout: true,
	}
	logger.InitLogger("Prometheus")

	colcommon.NpuDevPortInfos.SetPortMap(0, mockPorts)
	colcommon.NpuDevPortInfos.Init()
}

// TestInitDesc tests the initDesc function
func TestInitDesc(t *testing.T) {
	convey.Convey("Test initDesc function", t, func() {
		ch := make(chan *prometheus.Desc, 10)

		desc1 := prometheus.NewDesc("test_metric1", "Test metric 1", nil, nil)

		initDesc(ch, desc1)
		close(ch)

		var receivedDescs []*prometheus.Desc
		for desc := range ch {
			receivedDescs = append(receivedDescs, desc)
		}

		convey.So(len(receivedDescs), convey.ShouldEqual, 1)
		convey.So(receivedDescs[0], convey.ShouldEqual, desc1)
	})

	convey.Convey("Test initDesc with nil descriptor", t, func() {
		ch := make(chan *prometheus.Desc, 10)

		initDesc(ch, nil)
		close(ch)

		var receivedDescs []*prometheus.Desc
		for desc := range ch {
			receivedDescs = append(receivedDescs, desc)
		}

		convey.So(len(receivedDescs), convey.ShouldEqual, 0)
	})
}

// TestDescribeUB test Describe
func TestDescribeUB(t *testing.T) {
	convey.Convey("test prometheus desc ", t, func() {
		ch := make(chan *prometheus.Desc, maxMetricsCount)
		c := UbCollector{}
		initBuildDesc()
		c.Describe(ch)
		t.Logf("Describe len(ch):%v", len(ch))
		convey.So(ch, convey.ShouldNotBeEmpty)
	})
}

// TestGetUBStatInfo tests the getUBStatInfo function
func TestGetUBStatInfo(t *testing.T) {
	convey.Convey("Test getUBStatInfo function with success and is UBOE port", t, func() {
		// Create test parameters
		logicID := int32(0)
		dieID := 0
		portID := 0

		// Mock hccn.GetNPUUbStatInfo to return success with isUboePort=1
		mockUbInfo := map[string]string{
			isUboePort: "1", // is UBOE port
		}

		// Track function calls
		getNPUUbStatInfoCalled := false
		convertUboeExtensionsCalled := false
		convertUBCommonStatsCalled := false
		resetErrCntCalled := false

		// Use gomonkey to patch functions
		patches := gomonkey.ApplyFunc(hccn.GetNPUUbStatInfo, func(logicID int32, dieID, portID int32) (map[string]string, error) {
			getNPUUbStatInfoCalled = true
			return mockUbInfo, nil
		}).ApplyFunc(convertUboeExtensions, func(ubInfos *common.UBInfo, ubInfo map[string]string) {
			convertUboeExtensionsCalled = true
		}).ApplyFunc(convertUBCommonStats, func(ubInfos *common.UBInfo, ubInfo map[string]string) {
			convertUBCommonStatsCalled = true
		}).ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {
			resetErrCntCalled = true
		})
		defer patches.Reset()

		// Call the function to test
		result := getUBStatInfo(logicID, dieID, portID)

		// Verify all expected functions were called
		convey.So(getNPUUbStatInfoCalled, convey.ShouldBeTrue)
		convey.So(convertUboeExtensionsCalled, convey.ShouldBeTrue)
		convey.So(convertUBCommonStatsCalled, convey.ShouldBeTrue)
		convey.So(resetErrCntCalled, convey.ShouldBeTrue)

		// Verify the result is not nil and has the correct structure
		convey.So(result, convey.ShouldNotBeNil)
		convey.So(result.UBCommonStats, convey.ShouldNotBeNil)
		convey.So(result.UboeExtensions, convey.ShouldNotBeNil)
	})
	testGetUBStatCase2(t)
	testGetUBStatCase3(t)
}

func testGetUBStatCase2(t *testing.T) {
	convey.Convey("Test getUBStatInfo function with success but not UBOE port", t, func() {
		// Create test parameters
		logicID := int32(0)
		dieID := 0
		portID := 0

		// Mock hccn.GetNPUUbStatInfo to return success with isUboePort=0
		mockUbInfo := map[string]string{
			isUboePort: "0", // not UBOE port
		}

		// Track function calls
		getNPUUbStatInfoCalled := false
		convertUboeExtensionsCalled := false
		convertUBCommonStatsCalled := false
		resetErrCntCalled := false

		// Use gomonkey to patch functions
		patches := gomonkey.ApplyFunc(hccn.GetNPUUbStatInfo, func(logicID int32, dieID, portID int32) (map[string]string, error) {
			getNPUUbStatInfoCalled = true
			return mockUbInfo, nil
		}).ApplyFunc(convertUboeExtensions, func(ubInfos *common.UBInfo, ubInfo map[string]string) {
			convertUboeExtensionsCalled = true
		}).ApplyFunc(convertUBCommonStats, func(ubInfos *common.UBInfo, ubInfo map[string]string) {
			convertUBCommonStatsCalled = true
		}).ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {
			resetErrCntCalled = true
		})
		defer patches.Reset()

		// Call the function to test
		result := getUBStatInfo(logicID, dieID, portID)

		// Verify expected functions were called
		convey.So(getNPUUbStatInfoCalled, convey.ShouldBeTrue)
		convey.So(convertUboeExtensionsCalled, convey.ShouldBeFalse) // Should not be called
		convey.So(convertUBCommonStatsCalled, convey.ShouldBeTrue)
		convey.So(resetErrCntCalled, convey.ShouldBeTrue)

		// Verify the result is not nil and has the correct structure
		convey.So(result, convey.ShouldNotBeNil)
		convey.So(result.UBCommonStats, convey.ShouldNotBeNil)
		convey.So(result.UboeExtensions, convey.ShouldBeNil)
	})
}

func testGetUBStatCase3(t *testing.T) {
	convey.Convey("Test getUBStatInfo function with failure", t, func() {
		// Create test parameters
		logicID := int32(0)
		dieID := 0
		portID := 0

		// Create a test error
		testErr := fmt.Errorf("test error")

		// Track function calls
		getNPUUbStatInfoCalled := false
		logWarnMetricsWithLimitCalled := false

		// Use gomonkey to patch functions
		patches := gomonkey.ApplyFunc(hccn.GetNPUUbStatInfo, func(logicID int32, dieID, portID int32) (map[string]string, error) {
			getNPUUbStatInfoCalled = true
			return nil, testErr
		}).ApplyFunc(logWarnMetricsWithLimit, func(domain string, logicID int32, uDie, port int, err error) {
			logWarnMetricsWithLimitCalled = true
			convey.So(err, convey.ShouldEqual, testErr)
		})
		defer patches.Reset()

		// Call the function to test
		result := getUBStatInfo(logicID, dieID, portID)

		// Verify expected functions were called
		convey.So(getNPUUbStatInfoCalled, convey.ShouldBeTrue)
		convey.So(logWarnMetricsWithLimitCalled, convey.ShouldBeTrue)

		// Verify the result is not nil even on error (should return empty UBInfo)
		convey.So(result, convey.ShouldBeNil)
	})
}

// TestCollectUBInfo tests the collectUBInfo function
func TestCollectUBInfo(t *testing.T) {
	convey.Convey("Test collectUBInfo function", t, func() {
		// Track calls to getUBStatInfo
		callCount := 0
		expectedCalls := colcommon.NpuDevPortInfos.GetCount()

		// Mock getUBStatInfo function to match the new signature
		mockGetUBStatInfo := func(logicID int32, uDieID, portID int) *common.UBInfo {
			callCount++
			// Return a mock UBInfo
			return &common.UBInfo{
				UBCommonStats:  &common.UBCommonStats{},
				UboeExtensions: &common.UBOEExtensions{},
			}
		}
		// Use gomonkey to patch getUBStatInfo
		patch := gomonkey.ApplyFunc(getUBStatInfo, mockGetUBStatInfo)
		defer patch.Reset()

		// Call the function to test
		logicID := int32(0)
		result := collectUbInfo(logicID, nil, false)

		// Verify getUBStatInfo was called the expected number of times
		convey.So(callCount, convey.ShouldEqual, expectedCalls)

		// Verify the result contains the expected number of UBInfo objects
		convey.So(len(result), convey.ShouldEqual, expectedCalls)
	})
}

// TestIsSupportedUB tests the IsSupported method of UbCollector
func TestIsSupportedUB(t *testing.T) {
	n := mockNewNpuCollector()
	cases := []testCase{
		buildTestCase("UBCollector: testIsSupported on Ascend910A3", &UbCollector{}, api.Ascend910A3, false),
		buildTestCase("UBCollector: testIsSupported on Ascend910A5", &UbCollector{}, api.Ascend910A5, true),
	}

	for _, c := range cases {
		patches := gomonkey.NewPatches()
		convey.Convey(c.name, t, func() {
			defer patches.Reset()
			colcommon.DevType = c.deviceType
			patches.ApplyMethodReturn(n.Dmgr, "GetMainBoardId", uint32(api.Atlas9501DMainBoardID))
			isSupported := c.collectorType.IsSupported(n)
			convey.So(isSupported, convey.ShouldEqual, c.expectValue)
		})
	}
}

func TestUpdateTelegrafUB(t *testing.T) {
	n := mockNewNpuCollector()
	convey.Convey("TestUpdateTelegrafUB", t, func() {
		containerInfos := mockGetContainerNPUInfo()
		chips := mockGetNPUChipList()
		c := UbCollector{}
		mockUBCache(n, chips, colcommon.GetCacheKey(&c))
		received := drainUpdateTelegraf(&c, n, containerInfos, chips)
		convey.So(received, convey.ShouldNotBeEmpty)
	})
}

func mockUBCache(n *colcommon.NpuCollector, chips []colcommon.HuaWeiAIChip, cacheKey string) {
	localCache := sync.Map{}
	for _, chip := range chips {
		localCache.Store(chip.PhyId, ubCache{chip: chip, timestamp: time.Now(),
			ubInfo: mockUBInfo()})
	}
	colcommon.UpdateCache[ubCache](n, cacheKey, &localCache)
}

func mockUBInfo() []*common.UBInfo {
	var newUbInfos []*common.UBInfo
	// Use NpuDevPortInfos.GetCount() to match the port count configured in ubTestMockPorts
	for i := 0; i < colcommon.NpuDevPortInfos.GetCount(); i++ {
		ubInfos := common.UBInfo{
			UBCommonStats: initUBCommonStats(),
			UboeExtensions: &common.UBOEExtensions{
				CoreMibRxPausePkts: 1,
				CoreMibTxPausePkts: 1,
				CoreMibRxPfcPkts:   1,
				CoreMibTxPfcPkts:   1,
				CoreMibRxBadPkts:   1,
				CoreMibTxBadPkts:   1,
				CoreMibRxBadOctets: 1,
				CoreMibTxBadOctets: 1,
			},
		}
		newUbInfos = append(newUbInfos, &ubInfos)
	}
	return newUbInfos
}

func initUBCommonStats() *common.UBCommonStats {
	return &common.UBCommonStats{
		UbIpv4PktCntRx:    1,
		UbIpv6PktCntRx:    1,
		UnicIpv4PktCntRx:  1,
		UnicIpv6PktCntRx:  1,
		UbCompactPktCntRx: 1,
		UbUmocCtphCntRx:   1,
		UbUmocNtphCntRx:   1,
		UbMemPktCntRx:     1,
		UnknownPktCntRx:   1,
		DropIndCntRx:      1,
		ErrIndCntRx:       1,
		ToHostPktCntRx:    1,
		ToImpPktCntRx:     1,
		ToMarPktCntRx:     1,
		ToLinkPktCntRx:    1,
		ToNocPktCntRx:     1,
		RouteErrCntRx:     1,
		OutErrCntRx:       1,
		LengthErrCntRx:    1,
		RxBusiFlitNum:     1,
		RxSendAckFlit:     1,
		UbIpv4PktCntTx:    1,
		UbIpv6PktCntTx:    1,
		UnicIpv4PktCntTx:  1,
		UnicIpv6PktCntTx:  1,
		UbCompactPktCntTx: 1,
		UbUmocCtphCntTx:   1,
		UbUmocNtphCntTx:   1,
		UbMemPktCntTx:     1,
		UnknownPktCntTx:   1,
		DropIndCntTx:      1,
		ErrIndCntTx:       1,
		LpbkIndCntTx:      1,
		OutErrCntTx:       1,
		LengthErrCntTx:    1,
		TxBusiFlitNum:     1,
		TxRecvAckFlit:     1,
		RetryReqSum:       1,
		RetryAckSum:       1,
		CrcErrorSum:       1,
	}
}

// TestCollectToCacheUB test CollectToCache
func TestCollectToCacheUB(t *testing.T) {
	n := mockNewNpuCollector()

	convey.Convey("TestCollectToCacheUB", t, func() {

		patches := gomonkey.NewPatches()
		defer patches.Reset()
		mockUbDcmiProbe(patches, n, fmt.Errorf("error code: %s", common.NotSupportErrorCode))
		patches.ApplyFuncReturn(hccn.GetNPUUbStatInfo, mockUBStatInfo(), nil)
		patches.ApplyFunc(collectDecodedFailBlockNum, func(logicID int32) []ubDecodedFailBlockNumInfo {
			return nil
		})
		chips := mockGetNPUChipList()
		c := UbCollector{}
		c.PreCollect(n, chips)
		c.CollectToCache(n, chips)
		convey.So(colcommon.GetInfoFromCache[ubCache](n, colcommon.GetCacheKey(&UbCollector{})),
			convey.ShouldNotBeEmpty)
	})
}

func mockUBStatInfo() map[string]string {
	return map[string]string{
		isUboePort:        "0",
		ubIpv4PktCntRx:    "1",
		ubIpv6PktCntRx:    "1",
		unicIpv4PktCntRx:  "1",
		unicIpv6PktCntRx:  "1",
		ubCompactPktCntRx: "1",
		ubUmocCtphCntRx:   "1",
		ubUmocNtphCntRx:   "1",
		ubMemPktCntRx:     "1",
		unknownPktCntRx:   "1",
		dropIndCntRx:      "1",
		errIndCntRx:       "1",
		toHostPktCntRx:    "1",
		toImpPktCntRx:     "1",
		toMarPktCntRx:     "1",
		toLinkPktCntRx:    "1",
		toNocPktCntRx:     "1",
		routeErrCntRx:     "1",
		outErrCntRx:       "1",
		lengthErrCntRx:    "1",
		rxBusiFlitNum:     "1",
		rxSendAckFlit:     "1",
		ubIpv4PktCntTx:    "1",
		ubIpv6PktCntTx:    "1",
		unicIpv4PktCntTx:  "1",
		unicIpv6PktCntTx:  "1",
		ubCompactPktCntTx: "1",
		ubUmocCtphCntTx:   "1",
		ubUmocNtphCntTx:   "1",
		ubMemPktCntTx:     "1",
		unknownPktCntTx:   "1",
		dropIndCntTx:      "1",
		errIndCntTx:       "1",
		lpbkIndCntTx:      "1",
		outErrCntTx:       "1",
		lengthErrCntTx:    "1",
		txBusiFlitNum:     "1",
		txRecvAckFlit:     "1",
		retryReqSum:       "1",
		retryAckSum:       "1",
		crcErrorSum:       "1",
	}
}

// TestUpdatePrometheusUB test UpdatePrometheus
func TestUpdatePrometheusUB(t *testing.T) {
	n := mockNewNpuCollector()
	convey.Convey("TestUpdatePrometheusUB", t, func() {
		containerInfos := mockGetContainerNPUInfo()
		chips := mockGetNPUChipList()
		c := UbCollector{}
		ch := make(chan prometheus.Metric)

		// Mock promUpdateUbInfo to avoid blocking
		promUpdateUbInfoCalled := false
		patches := gomonkey.ApplyFunc(promUpdateUbInfo, func(ch chan<- prometheus.Metric, cache ubCache, timestamp time.Time, cardLabel []string) {
			promUpdateUbInfoCalled = true
		})
		defer patches.Reset()

		mockUBCache(n, chips, colcommon.GetCacheKey(&c))
		c.UpdatePrometheus(ch, n, containerInfos, chips)

		// Verify promUpdateUbInfo was called
		convey.So(promUpdateUbInfoCalled, convey.ShouldBeTrue)
	})
}

// mockUbDcmiProbe patches GetDeviceList and GetPortPktStatsInfo
func mockUbDcmiProbe(patches *gomonkey.Patches, n *colcommon.NpuCollector,
	portErr error) {
	patches.ApplyMethodReturn(n.Dmgr, "GetDeviceList", int32(1), []int32{0}, nil)
	patches.ApplyMethodReturn(n.Dmgr, "GetPortPktStatsInfo",
		(*common.PortPktStatsInfo)(nil), portErr)
}

// TestUbCollectorIsParallel tests UbCollector IsParallel probes dcmi and sets
// DcmiSupported, and always runs in parallel.
func TestUbCollectorIsParallel(t *testing.T) {
	n := mockNewNpuCollector()
	convey.Convey("dcmi supported, probe latency <= 10ms => parallel", t, func() {
		c := &UbCollector{}
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		mockUbDcmiProbe(patches, n, nil)
		convey.So(c.IsParallel(n), convey.ShouldBeTrue)
		convey.So(c.DcmiSupported, convey.ShouldBeTrue)
	})
	convey.Convey("not supported when GetPortPktStatsInfo fails => parallel", t, func() {
		c := &UbCollector{}
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		mockUbDcmiProbe(patches, n, fmt.Errorf("any error"))
		convey.So(c.IsParallel(n), convey.ShouldBeTrue)
		convey.So(c.DcmiSupported, convey.ShouldBeFalse)
	})
}

// TestUbCollectorIsParallelNoDevice tests when GetDeviceList fails
func TestUbCollectorIsParallelNoDevice(t *testing.T) {
	n := mockNewNpuCollector()
	convey.Convey("not supported when GetDeviceList fails => parallel", t, func() {
		c := &UbCollector{}
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethodReturn(n.Dmgr, "GetDeviceList",
			int32(0), []int32{}, fmt.Errorf("no device"))
		convey.So(c.IsParallel(n), convey.ShouldBeTrue)
		convey.So(c.DcmiSupported, convey.ShouldBeFalse)
	})
}

// mockPortPktStatsInfo builds a PortPktStatsInfo with the given portMode for testing.
func mockPortPktStatsInfo(portMode int) *common.PortPktStatsInfo {
	return &common.PortPktStatsInfo{
		PortMode:           portMode,
		UbGlbIpv4PktCntRx:  1,
		UbGlbIpv6PktCntRx:  2,
		UnicIpv4PktCntRx:   3,
		UnicIpv6PktCntRx:   4,
		UbClanPktCntRx:     5,
		UbUmocCtphCntRx:    6,
		UbUmocNtphCntRx:    7,
		UbMemPktCntRx:      8,
		UnknownPktCntRx:    9,
		DropIndCntRx:       10,
		ErrIndCntRx:        11,
		ToHostPktCntRx:     12,
		ToImpPktCntRx:      13,
		ToMarPktCntRx:      14,
		ToLinkPktCntRx:     15,
		ToNocPktCntRx:      16,
		RouteErrCntRx:      17,
		OutErrCntRx:        18,
		LengthErrCntRx:     19,
		RxBusiFlitNum:      20,
		RxSendAckFlit:      21,
		UbGlbIpv4PktCntTx:  22,
		UbGlbIpv6PktCntTx:  23,
		UnicIpv4PktCntTx:   24,
		UnicIpv6PktCntTx:   25,
		UbClanPktCntTx:     26,
		UbUmocCtphCntTx:    27,
		UbUmocNtphCntTx:    28,
		UbMemPktCntTx:      29,
		UnknownPktCntTx:    30,
		DropIndCntTx:       31,
		ErrIndCntTx:        32,
		LpbkIndCntTx:       33,
		OutErrCntTx:        34,
		LengthErrCntTx:     35,
		TxBusiFlitNum:      36,
		TxRecvAckFlit:      37,
		RetryReqSum:        38,
		RetryAckSum:        39,
		CrcErrorSum:        40,
		CoreMibRxPausePkts: 41,
		CoreMibTxPausePkts: 42,
		CoreMibRxPfcPkts:   43,
		CoreMibTxPfcPkts:   44,
		CoreMibRxBadPkts:   45,
		CoreMibTxBadPkts:   46,
		CoreMibRxBadOctets: 47,
		CoreMibTxBadOctets: 48,
	}
}

// TestGetUBStatInfoByDcmi tests the getUBStatInfoByDcmi function
func TestGetUBStatInfoByDcmi(t *testing.T) {
	n := mockNewNpuCollector()
	logicID := int32(0)
	uDieID := 0
	portID := 1

	convey.Convey("success and is UBOE port", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethodReturn(n.Dmgr, "GetPortPktStatsInfo", mockPortPktStatsInfo(isUboe), nil)
		patches.ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {})

		result := getUBStatInfoByDcmi(logicID, n, uDieID, portID)

		convey.So(result, convey.ShouldNotBeNil)
		convey.So(result.Udie, convey.ShouldEqual, uDieID)
		convey.So(result.Port, convey.ShouldEqual, portID)
		convey.So(result.UBCommonStats, convey.ShouldNotBeNil)
		convey.So(result.UboeExtensions, convey.ShouldNotBeNil)
		convey.So(result.UBCommonStats.UbIpv4PktCntRx, convey.ShouldEqual, 1)
		convey.So(result.UBCommonStats.CrcErrorSum, convey.ShouldEqual, 40)
		convey.So(result.UboeExtensions.CoreMibRxPausePkts, convey.ShouldEqual, 41)
		convey.So(result.UboeExtensions.CoreMibTxBadOctets, convey.ShouldEqual, 48)
	})

	convey.Convey("success but not UBOE port", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyMethodReturn(n.Dmgr, "GetPortPktStatsInfo", mockPortPktStatsInfo(0), nil)
		patches.ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {})

		result := getUBStatInfoByDcmi(logicID, n, uDieID, portID)

		convey.So(result, convey.ShouldNotBeNil)
		convey.So(result.UBCommonStats, convey.ShouldNotBeNil)
		convey.So(result.UboeExtensions, convey.ShouldBeNil)
		convey.So(result.UBCommonStats.UbIpv4PktCntTx, convey.ShouldEqual, 22)
	})

	convey.Convey("returns nil when GetPortPktStatsInfo fails", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		testErr := fmt.Errorf("dcmi error")
		patches.ApplyMethodReturn(n.Dmgr, "GetPortPktStatsInfo",
			(*common.PortPktStatsInfo)(nil), testErr)
		patches.ApplyFunc(logWarnMetricsWithLimit, func(domain string, lid int32, uDie, port int, err error) {})

		result := getUBStatInfoByDcmi(logicID, n, uDieID, portID)

		convey.So(result, convey.ShouldBeNil)
	})
}

// TestConvertDcmiUBCommonStats tests convertDcmiUBCommonStats field mapping
func TestConvertDcmiUBCommonStats(t *testing.T) {
	convey.Convey("all fields are mapped correctly", t, func() {
		p := mockPortPktStatsInfo(0)
		stats := &common.UBCommonStats{}

		convertDcmiUBCommonStats(stats, p)

		convey.So(stats.UbIpv4PktCntRx, convey.ShouldEqual, int(p.UbGlbIpv4PktCntRx))
		convey.So(stats.UbIpv6PktCntRx, convey.ShouldEqual, int(p.UbGlbIpv6PktCntRx))
		convey.So(stats.UnicIpv4PktCntRx, convey.ShouldEqual, int(p.UnicIpv4PktCntRx))
		convey.So(stats.UnicIpv6PktCntRx, convey.ShouldEqual, int(p.UnicIpv6PktCntRx))
		convey.So(stats.UbCompactPktCntRx, convey.ShouldEqual, int(p.UbClanPktCntRx))
		convey.So(stats.UbUmocCtphCntRx, convey.ShouldEqual, int(p.UbUmocCtphCntRx))
		convey.So(stats.UbUmocNtphCntRx, convey.ShouldEqual, int(p.UbUmocNtphCntRx))
		convey.So(stats.UbMemPktCntRx, convey.ShouldEqual, int(p.UbMemPktCntRx))
		convey.So(stats.UnknownPktCntRx, convey.ShouldEqual, int(p.UnknownPktCntRx))
		convey.So(stats.DropIndCntRx, convey.ShouldEqual, int(p.DropIndCntRx))
		convey.So(stats.ErrIndCntRx, convey.ShouldEqual, int(p.ErrIndCntRx))
		convey.So(stats.ToHostPktCntRx, convey.ShouldEqual, int(p.ToHostPktCntRx))
		convey.So(stats.ToImpPktCntRx, convey.ShouldEqual, int(p.ToImpPktCntRx))
		convey.So(stats.ToMarPktCntRx, convey.ShouldEqual, int(p.ToMarPktCntRx))
		convey.So(stats.ToLinkPktCntRx, convey.ShouldEqual, int(p.ToLinkPktCntRx))
		convey.So(stats.ToNocPktCntRx, convey.ShouldEqual, int(p.ToNocPktCntRx))
		convey.So(stats.RouteErrCntRx, convey.ShouldEqual, int(p.RouteErrCntRx))
		convey.So(stats.OutErrCntRx, convey.ShouldEqual, int(p.OutErrCntRx))
		convey.So(stats.LengthErrCntRx, convey.ShouldEqual, int(p.LengthErrCntRx))
		convey.So(stats.RxBusiFlitNum, convey.ShouldEqual, int(p.RxBusiFlitNum))
		convey.So(stats.RxSendAckFlit, convey.ShouldEqual, int(p.RxSendAckFlit))
		convey.So(stats.UbIpv4PktCntTx, convey.ShouldEqual, int(p.UbGlbIpv4PktCntTx))
		convey.So(stats.UbIpv6PktCntTx, convey.ShouldEqual, int(p.UbGlbIpv6PktCntTx))
		convey.So(stats.UnicIpv4PktCntTx, convey.ShouldEqual, int(p.UnicIpv4PktCntTx))
		convey.So(stats.UnicIpv6PktCntTx, convey.ShouldEqual, int(p.UnicIpv6PktCntTx))
		convey.So(stats.UbCompactPktCntTx, convey.ShouldEqual, int(p.UbClanPktCntTx))
		convey.So(stats.UbUmocCtphCntTx, convey.ShouldEqual, int(p.UbUmocCtphCntTx))
		convey.So(stats.UbUmocNtphCntTx, convey.ShouldEqual, int(p.UbUmocNtphCntTx))
		convey.So(stats.UbMemPktCntTx, convey.ShouldEqual, int(p.UbMemPktCntTx))
		convey.So(stats.UnknownPktCntTx, convey.ShouldEqual, int(p.UnknownPktCntTx))
		convey.So(stats.DropIndCntTx, convey.ShouldEqual, int(p.DropIndCntTx))
		convey.So(stats.ErrIndCntTx, convey.ShouldEqual, int(p.ErrIndCntTx))
		convey.So(stats.LpbkIndCntTx, convey.ShouldEqual, int(p.LpbkIndCntTx))
		convey.So(stats.OutErrCntTx, convey.ShouldEqual, int(p.OutErrCntTx))
		convey.So(stats.LengthErrCntTx, convey.ShouldEqual, int(p.LengthErrCntTx))
		convey.So(stats.TxBusiFlitNum, convey.ShouldEqual, int(p.TxBusiFlitNum))
		convey.So(stats.TxRecvAckFlit, convey.ShouldEqual, int(p.TxRecvAckFlit))
		convey.So(stats.RetryReqSum, convey.ShouldEqual, int(p.RetryReqSum))
		convey.So(stats.RetryAckSum, convey.ShouldEqual, int(p.RetryAckSum))
		convey.So(stats.CrcErrorSum, convey.ShouldEqual, int(p.CrcErrorSum))
	})
}

// TestConvertDcmiUboeExtensions tests convertDcmiUboeExtensions field mapping
func TestConvertDcmiUboeExtensions(t *testing.T) {
	convey.Convey("all fields are mapped correctly", t, func() {
		p := mockPortPktStatsInfo(isUboe)
		ext := &common.UBOEExtensions{}

		convertDcmiUboeExtensions(ext, p)

		convey.So(ext.CoreMibRxPausePkts, convey.ShouldEqual, int(p.CoreMibRxPausePkts))
		convey.So(ext.CoreMibTxPausePkts, convey.ShouldEqual, int(p.CoreMibTxPausePkts))
		convey.So(ext.CoreMibRxPfcPkts, convey.ShouldEqual, int(p.CoreMibRxPfcPkts))
		convey.So(ext.CoreMibTxPfcPkts, convey.ShouldEqual, int(p.CoreMibTxPfcPkts))
		convey.So(ext.CoreMibRxBadPkts, convey.ShouldEqual, int(p.CoreMibRxBadPkts))
		convey.So(ext.CoreMibTxBadPkts, convey.ShouldEqual, int(p.CoreMibTxBadPkts))
		convey.So(ext.CoreMibRxBadOctets, convey.ShouldEqual, int(p.CoreMibRxBadOctets))
		convey.So(ext.CoreMibTxBadOctets, convey.ShouldEqual, int(p.CoreMibTxBadOctets))
	})
}

// TestGetDecodedFailBlockNumRaw tests reading decoded_fail_block_num by hccn_tool port_info.
func TestGetDecodedFailBlockNumRaw(t *testing.T) {
	convey.Convey("success with 0x1a", t, func() {
		patches := gomonkey.ApplyFunc(hccn.GetUBPortInfo,
			func(logicID, udieID, portID int32) (map[string]string, error) {
				convey.So(logicID, convey.ShouldEqual, int32(1))
				convey.So(udieID, convey.ShouldEqual, int32(0))
				convey.So(portID, convey.ShouldEqual, int32(4))
				return map[string]string{decodedFailBlockNum: "0x1a"}, nil
			})
		defer patches.Reset()

		rawValue, err := getDecodedFailBlockNumRaw(1, 0, 4)
		convey.So(err, convey.ShouldBeNil)
		convey.So(rawValue, convey.ShouldEqual, "0x1a")
	})

	convey.Convey("command failure is returned", t, func() {
		patches := gomonkey.ApplyFuncReturn(hccn.GetUBPortInfo,
			map[string]string(nil), fmt.Errorf("command failed"))
		defer patches.Reset()

		_, err := getDecodedFailBlockNumRaw(0, 0, 0)
		convey.So(err, convey.ShouldNotBeNil)
	})

	convey.Convey("missing field is returned as error", t, func() {
		patches := gomonkey.ApplyFuncReturn(hccn.GetUBPortInfo,
			map[string]string{"other_field": "0x1"}, nil)
		defer patches.Reset()

		_, err := getDecodedFailBlockNumRaw(0, 0, 0)
		convey.So(err, convey.ShouldNotBeNil)
	})
}

// TestGetDecodedFailBlockNum tests hexadecimal parsing with and without the 0x prefix.
func TestGetDecodedFailBlockNum(t *testing.T) {
	testCases := []struct {
		name string
		raw  string
		want uint64
	}{
		{"0x prefix", "0x1a", 26},
		{"no prefix", "1a", 26},
		{"leading zero", "010", 16},
		{"max int32", "0x7fffffff", 2147483647},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			patches := gomonkey.NewPatches()
			defer patches.Reset()
			patches.ApplyFuncReturn(hccn.GetUBPortInfo,
				map[string]string{decodedFailBlockNum: tc.raw}, nil)
			patches.ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {})

			value, ok := getDecodedFailBlockNum(0, 0, 0)
			if !ok {
				t.Fatalf("getDecodedFailBlockNum returned false for %q", tc.raw)
			}
			if value != tc.want {
				t.Fatalf("getDecodedFailBlockNum(%q) = %d, want %d", tc.raw, value, tc.want)
			}
		})
	}
}

// TestCollectDecodedFailBlockNum tests the discovered topology traversal and failure handling.
func TestCollectDecodedFailBlockNum(t *testing.T) {
	convey.Convey("traverse discovered topology and skip the failed port", t, func() {
		callCounts := make(map[string]int)
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFunc(hccn.GetUBPortInfo,
			func(logicID, udieID, portID int32) (map[string]string, error) {
				callCounts[fmt.Sprintf("%d_%d_%d", logicID, udieID, portID)]++
				if udieID == 1 && portID == 3 {
					return nil, fmt.Errorf("command failed")
				}
				return map[string]string{decodedFailBlockNum: "0x1a"}, nil
			})
		patches.ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {})
		errorCount := 0
		patches.ApplyFunc(logErrMetricsWithLimit,
			func(domain string, logicID int32, err error) {
				errorCount++
				convey.So(logicID, convey.ShouldEqual, int32(0))
				convey.So(domain, convey.ShouldEqual, decodedFailBlockNumDomain(1, 3))
			})

		infos := collectDecodedFailBlockNum(0)

		wantCalls := len(mockPorts[0]) + len(mockPorts[1])
		convey.So(len(callCounts), convey.ShouldEqual, wantCalls)
		for udie, ports := range mockPorts {
			for _, port := range ports {
				convey.So(callCounts[fmt.Sprintf("0_%d_%d", udie, port.PortID)], convey.ShouldEqual, 1)
			}
		}
		convey.So(len(infos), convey.ShouldEqual, wantCalls-1)
		convey.So(errorCount, convey.ShouldEqual, 1)

		infoByPort := make(map[string]ubDecodedFailBlockNumInfo, len(infos))
		for _, info := range infos {
			infoByPort[fmt.Sprintf("%d_%d", info.Udie, info.Port)] = info
		}
		convey.So(infoByPort["0_1"], convey.ShouldResemble,
			ubDecodedFailBlockNumInfo{Udie: 0, Port: 1, Value: 26})
		_, failedPortFound := infoByPort["1_3"]
		convey.So(failedPortFound, convey.ShouldBeFalse)
	})

	convey.Convey("empty topology returns empty without hccn_tool calls", t, func() {
		const testLogicID = int32(101)
		callCount := 0
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFunc(hccn.GetUBPortInfo,
			func(logicID, udieID, portID int32) (map[string]string, error) {
				callCount++
				return map[string]string{decodedFailBlockNum: "0x1a"}, nil
			})

		infos := collectDecodedFailBlockNum(testLogicID)
		convey.So(callCount, convey.ShouldEqual, 0)
		convey.So(len(infos), convey.ShouldEqual, 0)
	})

	convey.Convey("use discovered topology when UDie port counts differ", t, func() {
		const testLogicID = int32(99)
		die0Ports := make([]common.NpuDevPortInfo, 0, maxUbPortID)
		for port := 0; port < maxUbPortID; port++ {
			die0Ports = append(die0Ports, common.NpuDevPortInfo{PortID: port})
		}
		die1Ports := make([]common.NpuDevPortInfo, 0, maxUbPortID-1)
		for port := 0; port < maxUbPortID-1; port++ {
			die1Ports = append(die1Ports, common.NpuDevPortInfo{PortID: port})
		}
		colcommon.NpuDevPortInfos.SetPortMap(testLogicID, map[int][]common.NpuDevPortInfo{
			0: die0Ports,
			1: die1Ports,
		})
		defer colcommon.NpuDevPortInfos.SetPortMap(testLogicID, nil)

		callCounts := make(map[string]int)
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFunc(hccn.GetUBPortInfo,
			func(logicID, udieID, portID int32) (map[string]string, error) {
				callCounts[fmt.Sprintf("%d_%d_%d", logicID, udieID, portID)]++
				return map[string]string{decodedFailBlockNum: "0x1a"}, nil
			})
		patches.ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {})
		errorCount := 0
		patches.ApplyFunc(logErrMetricsWithLimit,
			func(domain string, logicID int32, err error) { errorCount++ })

		infos := collectDecodedFailBlockNum(testLogicID)

		convey.So(len(callCounts), convey.ShouldEqual, maxUbPortID+maxUbPortID-1)
		convey.So(len(infos), convey.ShouldEqual, maxUbPortID+maxUbPortID-1)
		convey.So(errorCount, convey.ShouldEqual, 0)
		convey.So(callCounts["99_0_8"], convey.ShouldEqual, 1)
		convey.So(callCounts["99_1_8"], convey.ShouldEqual, 0)
		infoByPort := make(map[string]ubDecodedFailBlockNumInfo, len(infos))
		for _, info := range infos {
			infoByPort[fmt.Sprintf("%d_%d", info.Udie, info.Port)] = info
		}
		convey.So(infoByPort["1_7"], convey.ShouldResemble,
			ubDecodedFailBlockNumInfo{Udie: 1, Port: 7, Value: 26})
	})

	convey.Convey("use discovered topology when UDie1 has more ports", t, func() {
		const testLogicID = int32(100)
		die0Ports := make([]common.NpuDevPortInfo, 0, maxUbPortID-1)
		for port := 0; port < maxUbPortID-1; port++ {
			die0Ports = append(die0Ports, common.NpuDevPortInfo{PortID: port})
		}
		die1Ports := make([]common.NpuDevPortInfo, 0, maxUbPortID)
		for port := 0; port < maxUbPortID; port++ {
			die1Ports = append(die1Ports, common.NpuDevPortInfo{PortID: port})
		}
		colcommon.NpuDevPortInfos.SetPortMap(testLogicID, map[int][]common.NpuDevPortInfo{
			0: die0Ports,
			1: die1Ports,
		})
		defer colcommon.NpuDevPortInfos.SetPortMap(testLogicID, nil)

		callCounts := make(map[string]int)
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFunc(hccn.GetUBPortInfo,
			func(logicID, udieID, portID int32) (map[string]string, error) {
				callCounts[fmt.Sprintf("%d_%d_%d", logicID, udieID, portID)]++
				return map[string]string{decodedFailBlockNum: "0x1a"}, nil
			})
		patches.ApplyFunc(hwlog.ResetErrCnt, func(domain string, id interface{}) {})
		errorCount := 0
		patches.ApplyFunc(logErrMetricsWithLimit,
			func(domain string, logicID int32, err error) { errorCount++ })

		infos := collectDecodedFailBlockNum(testLogicID)

		convey.So(len(callCounts), convey.ShouldEqual, maxUbPortID+maxUbPortID-1)
		convey.So(len(infos), convey.ShouldEqual, maxUbPortID+maxUbPortID-1)
		convey.So(errorCount, convey.ShouldEqual, 0)
		convey.So(callCounts["100_0_8"], convey.ShouldEqual, 0)
		convey.So(callCounts["100_1_8"], convey.ShouldEqual, 1)
		infoByPort := make(map[string]ubDecodedFailBlockNumInfo, len(infos))
		for _, info := range infos {
			infoByPort[fmt.Sprintf("%d_%d", info.Udie, info.Port)] = info
		}
		convey.So(infoByPort["1_8"], convey.ShouldResemble,
			ubDecodedFailBlockNumInfo{Udie: 1, Port: 8, Value: 26})
	})

	convey.Convey("all ports fail and cache stays empty", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFuncReturn(hccn.GetUBPortInfo,
			map[string]string(nil), fmt.Errorf("command failed"))
		patches.ApplyFunc(logErrMetricsWithLimit,
			func(domain string, logicID int32, err error) {})

		infos := collectDecodedFailBlockNum(0)
		convey.So(len(infos), convey.ShouldEqual, 0)
	})

	convey.Convey("invalid hex value is skipped without error log", t, func() {
		patches := gomonkey.NewPatches()
		defer patches.Reset()
		patches.ApplyFuncReturn(hccn.GetUBPortInfo,
			map[string]string{decodedFailBlockNum: "not-hex"}, nil)
		errorCount := 0
		patches.ApplyFunc(logErrMetricsWithLimit,
			func(domain string, logicID int32, err error) { errorCount++ })

		infos := collectDecodedFailBlockNum(0)
		convey.So(len(infos), convey.ShouldEqual, 0)
		convey.So(errorCount, convey.ShouldEqual, 0)
	})
}

// TestPromUpdateUbDecodedFailBlockNum tests gauge emission, including the valid 0x7fffffff value.
func TestPromUpdateUbDecodedFailBlockNum(t *testing.T) {
	convey.Convey("emit values without failed sentinel conversion", t, func() {
		initBuildDesc()
		cardLabel := make([]string, len(colcommon.CardLabel))
		for i := range cardLabel {
			cardLabel[i] = fmt.Sprintf("label%d", i)
		}
		infos := []ubDecodedFailBlockNumInfo{
			{Udie: 0, Port: 4, Value: 2147483647},
			{Udie: 1, Port: 8, Value: 0},
		}
		ch := make(chan prometheus.Metric, len(infos))
		promUpdateUbDecodedFailBlockNum(ch, infos, time.Now(), cardLabel)

		metric := <-ch
		dtoMetric := &dto.Metric{}
		convey.So(metric.Write(dtoMetric), convey.ShouldBeNil)
		convey.So(dtoMetric.GetGauge().GetValue(), convey.ShouldEqual, float64(2147483647))
		labels := dtoMetric.GetLabel()
		convey.So(len(labels), convey.ShouldEqual, len(cardLabel)+2)
		labelValues := make(map[string]string, len(labels))
		for _, label := range labels {
			labelValues[label.GetName()] = label.GetValue()
		}
		convey.So(labelValues[ubDieIDLabel], convey.ShouldEqual, "0")
		convey.So(labelValues[ubPortIDLabel], convey.ShouldEqual, "4")

		metric = <-ch
		dtoMetric.Reset()
		convey.So(metric.Write(dtoMetric), convey.ShouldBeNil)
		convey.So(dtoMetric.GetGauge().GetValue(), convey.ShouldEqual, float64(0))
	})

	convey.Convey("decoded metric is emitted when ub stat info is nil", t, func() {
		initBuildDesc()
		cardLabel := make([]string, len(colcommon.CardLabel))
		cache := ubCache{
			ubInfo:              nil,
			decodedFailBlockNum: []ubDecodedFailBlockNumInfo{{Udie: 0, Port: 0, Value: 3}},
		}
		ch := make(chan prometheus.Metric, 1)
		promUpdateUbInfo(ch, cache, time.Now(), cardLabel)
		convey.So(len(ch), convey.ShouldEqual, 1)
	})
}

// TestTelegrafUbDecodedMetrics tests udie/port are exported as tags.
func TestTelegrafUbDecodedMetrics(t *testing.T) {
	convey.Convey("emit one metric per port with udie and port tags", t, func() {
		initBuildDesc()
		cache := ubCache{
			chip: colcommon.HuaWeiAIChip{PhyId: 3},
			decodedFailBlockNum: []ubDecodedFailBlockNumInfo{
				{Udie: 0, Port: 4, Value: 26},
				{Udie: 1, Port: 8, Value: 0},
			},
		}
		metrics := telegrafUbDecodedMetrics(cache)

		convey.So(len(metrics), convey.ShouldEqual, 2)
		convey.So(metrics[0].DeviceID, convey.ShouldEqual, int32(3))
		convey.So(metrics[0].ExtraLabels[ubDieIDLabel], convey.ShouldEqual, "0")
		convey.So(metrics[0].ExtraLabels[ubPortIDLabel], convey.ShouldEqual, "4")
		convey.So(metrics[0].Fields["npu_chip_info_decoded_fail_block_num"], convey.ShouldEqual, uint64(26))
		convey.So(metrics[1].ExtraLabels[ubDieIDLabel], convey.ShouldEqual, "1")
		convey.So(metrics[1].ExtraLabels[ubPortIDLabel], convey.ShouldEqual, "8")
		convey.So(metrics[1].Fields["npu_chip_info_decoded_fail_block_num"], convey.ShouldEqual, uint64(0))
	})
}
