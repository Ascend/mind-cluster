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
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/api"
	"ascend-common/devmanager"
	"ascend-common/devmanager/common"
	colcommon "huawei.com/npu-exporter/v6/collector/common"
)

type freqReducProviderStub struct {
	devmanager.DeviceInterface
	devType    string
	cause      uint64
	err        error
	calls      int
	gotLogicID int32
}

func (f *freqReducProviderStub) GetDevType() string {
	return f.devType
}

func (f *freqReducProviderStub) GetAICoreFreqReducCause(logicID int32) (uint64, error) {
	f.calls++
	f.gotLogicID = logicID
	return f.cause, f.err
}

func TestCollectFrequencyReductionCause(t *testing.T) {
	convey.Convey("TestCollectFrequencyReductionCause", t, func() {
		convey.Convey("nil dmgr should mark cause as failed without panic", func() {
			cache := &chipCache{FrequencyReductionCause: 260}
			collectFrequencyReductionCause(nil, 0, cache)
			convey.So(cache.FrequencyReductionCause, convey.ShouldEqual, float64(common.RetError))
		})

		convey.Convey("non-A5 device should not query", func() {
			dmgr := &freqReducProviderStub{devType: api.Ascend910A3, cause: 260}
			cache := &chipCache{}
			collectFrequencyReductionCause(dmgr, 0, cache)
			convey.So(dmgr.calls, convey.ShouldEqual, 0)
			convey.So(cache.FrequencyReductionCause, convey.ShouldEqual, float64(common.RetError))
		})

		cases := []struct {
			name  string
			cause uint64
		}{
			{"zero cause is valid", 0},
			{"single bit cause", 4},
			{"multiple bit cause", 260},
			{"high bit cause is not truncated to 32 bits", (uint64(1) << 40) + 4},
		}
		for _, tc := range cases {
			convey.Convey(tc.name, func() {
				dmgr := &freqReducProviderStub{devType: api.Ascend910A5, cause: tc.cause}
				cache := &chipCache{}
				collectFrequencyReductionCause(dmgr, 3, cache)
				convey.So(dmgr.calls, convey.ShouldEqual, 1)
				convey.So(dmgr.gotLogicID, convey.ShouldEqual, int32(3))
				convey.So(cache.FrequencyReductionCause, convey.ShouldEqual, float64(tc.cause))
			})
		}

		convey.Convey("query error should overwrite stale value with failed sentinel", func() {
			dmgr := &freqReducProviderStub{devType: api.Ascend910A5, err: errors.New("query failed")}
			cache := &chipCache{FrequencyReductionCause: 260}
			collectFrequencyReductionCause(dmgr, 1, cache)
			convey.So(dmgr.calls, convey.ShouldEqual, 1)
			convey.So(cache.FrequencyReductionCause, convey.ShouldEqual, float64(common.RetError))
		})
	})
}

func TestFrequencyReductionCauseMetricOutput(t *testing.T) {
	convey.Convey("TestFrequencyReductionCauseMetricOutput", t, func() {
		cardLabel := []string{"0", "npu", "die", "pcie", "vdie", "ns", "pod", "ctr"}

		convey.Convey("Prometheus output keeps card labels and numeric value", func() {
			cache := chipCache{FrequencyReductionCause: 260}
			ch := make(chan prometheus.Metric, 1)
			doUpdateMetricWithValidateNum(ch, time.Now(), cache.FrequencyReductionCause,
				cardLabel, descAICoreFreqReductionCause)
			metric := &dto.Metric{}
			convey.So((<-ch).Write(metric), convey.ShouldBeNil)
			convey.So(metric.GetGauge().GetValue(), convey.ShouldEqual, float64(260))
			convey.So(len(metric.GetLabel()), convey.ShouldEqual, len(colcommon.CardLabel))
			for _, label := range metric.GetLabel() {
				convey.So(label.GetName(), convey.ShouldNotEqual, "reason_code")
				convey.So(label.GetName(), convey.ShouldNotEqual, "reason_description")
			}
		})

		convey.Convey("Prometheus output keeps legal zero and filters failed sentinel", func() {
			ch := make(chan prometheus.Metric, 2)
			doUpdateMetricWithValidateNum(ch, time.Now(), 0, cardLabel, descAICoreFreqReductionCause)
			doUpdateMetricWithValidateNum(ch, time.Now(), float64(common.RetError), cardLabel,
				descAICoreFreqReductionCause)
			convey.So(len(ch), convey.ShouldEqual, 1)
			metric := &dto.Metric{}
			convey.So((<-ch).Write(metric), convey.ShouldBeNil)
			convey.So(metric.GetGauge().GetValue(), convey.ShouldEqual, float64(0))
		})

		convey.Convey("Prometheus output keeps high bit value", func() {
			cause := float64((uint64(1) << 40) + 4)
			ch := make(chan prometheus.Metric, 1)
			doUpdateMetricWithValidateNum(ch, time.Now(), cause, cardLabel, descAICoreFreqReductionCause)
			metric := &dto.Metric{}
			convey.So((<-ch).Write(metric), convey.ShouldBeNil)
			convey.So(metric.GetGauge().GetValue(), convey.ShouldEqual, cause)
		})

		convey.Convey("Telegraf output keeps field without extra labels and filters failed sentinel", func() {
			cache := chipCache{FrequencyReductionCause: float64((uint64(1) << 40) + 4)}
			fields := map[string]interface{}{}
			doUpdateTelegrafWithValidateNum(fields, descAICoreFreqReductionCause,
				cache.FrequencyReductionCause, "")
			value, ok := fields[aiCoreFreqReductionCauseMetric]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(value, convey.ShouldEqual, float64((uint64(1)<<40)+4))
			convey.So(len(fields), convey.ShouldEqual, 1)

			failedFields := map[string]interface{}{}
			doUpdateTelegrafWithValidateNum(failedFields, descAICoreFreqReductionCause,
				float64(common.RetError), "")
			convey.So(failedFields, convey.ShouldBeEmpty)
		})

		convey.Convey("Telegraf output keeps legal zero", func() {
			fields := map[string]interface{}{}
			doUpdateTelegrafWithValidateNum(fields, descAICoreFreqReductionCause, 0, "")
			value, ok := fields[aiCoreFreqReductionCauseMetric]
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(value, convey.ShouldEqual, float64(0))
		})
	})
}

func TestBaseInfoCollectorFrequencyReductionCauseOutput(t *testing.T) {
	convey.Convey("TestBaseInfoCollectorFrequencyReductionCauseOutput", t, func() {
		n := mockNewNpuCollector()
		c := &BaseInfoCollector{}
		chips := mockGetNPUChipList()[:1]
		cacheKey := colcommon.GetCacheKey(c)
		mockChipCache(n, chips, cacheKey)

		collect := func() []prometheus.Metric {
			ch := make(chan prometheus.Metric, maxMetricsCount)
			go func() {
				defer close(ch)
				c.UpdatePrometheus(ch, n, mockGetContainerNPUInfo(), chips)
			}()
			metrics := make([]prometheus.Metric, 0)
			for metric := range ch {
				if metric.Desc() == descAICoreFreqReductionCause {
					metrics = append(metrics, metric)
				}
			}
			return metrics
		}

		convey.Convey("failed sentinel in cache should emit no sample", func() {
			convey.So(collect(), convey.ShouldBeEmpty)
		})

		convey.Convey("legal zero in cache should emit zero sample", func() {
			caches := colcommon.GetInfoFromCache[chipCache](n, cacheKey)
			cache := caches[chips[0].PhyId]
			cache.FrequencyReductionCause = 0
			caches[chips[0].PhyId] = cache

			metrics := collect()
			convey.So(metrics, convey.ShouldHaveLength, 1)
			pb := &dto.Metric{}
			convey.So(metrics[0].Write(pb), convey.ShouldBeNil)
			convey.So(pb.GetGauge().GetValue(), convey.ShouldEqual, float64(0))
		})
	})
}
