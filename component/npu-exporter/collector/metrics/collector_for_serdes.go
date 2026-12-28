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
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager/hccn"

	colcommon "huawei.com/npu-exporter/v6/collector/common"
	"huawei.com/npu-exporter/v6/collector/container"
	"huawei.com/npu-exporter/v6/utils/logger"
)

const (
	serdesSnrMetric = "serdes_snr"
	serdesSnrDomain = "serdesSnr"
)

var (
	serdesSnrDesc  *prometheus.Desc
	serdesDescOnce sync.Once

	supportedSerdesDevices = map[string]bool{
		api.Ascend910A5: true,
	}
)

type serdesPortInfo struct {
	Udie      int
	Port      int
	SerdesSnr map[int]uint64
}

type serdesCache struct {
	chip      colcommon.HuaWeiAIChip
	timestamp time.Time
	ports     []serdesPortInfo
}

// SerdesCollector collects raw SerDes SNR for all cached NPU ports.
type SerdesCollector struct {
	colcommon.MetricsCollectorAdapter
}

func initSerdesDesc() {
	serdesDescOnce.Do(func() {
		initUBCardLabel()
		laneLabels := append(append([]string{}, ubCardLabel...), opticalLaneIDLabel)
		serdesSnrDesc = colcommon.BuildDescWithLabel(fmt.Sprint(api.MetricsPrefix, serdesSnrMetric),
			"serdes snr on ub port", laneLabels)
	})
}

// IsSupported judges whether the collector is supported.
func (c *SerdesCollector) IsSupported(n *colcommon.NpuCollector) bool {
	isSupport := supportedSerdesDevices[n.Dmgr.GetDevType()]
	logForUnSupportDevice(isSupport, n.Dmgr.GetDevType(), colcommon.GetCacheKey(c),
		"the current chip model is not supported")
	if !isSupport {
		return false
	}

	initSerdesDesc()
	return true
}

// IsParallel returns true so SerdesCollector runs in parallel goroutines.
func (c *SerdesCollector) IsParallel(n *colcommon.NpuCollector) bool {
	c.DcmiSupported = false
	logger.Infof("[SerdesCollector] isParallel: true")
	return true
}

// Describe describes the metric.
func (c *SerdesCollector) Describe(ch chan<- *prometheus.Desc) {
	initSerdesDesc()
	initDesc(ch, serdesSnrDesc)
}

// CollectToCache collects serdes snr information to cache.
func (c *SerdesCollector) CollectToCache(n *colcommon.NpuCollector, chipList []colcommon.HuaWeiAIChip) {
	for _, chip := range chipList {
		snapshot := serdesCache{chip: chip}
		portMap := colcommon.NpuDevPortInfos.GetPortMap(chip.LogicID)

		for udie, ports := range portMap {
			for _, port := range ports {
				serdesSnr, err := hccn.GetNpuSerdesSnrInfo(chip.LogicID, int32(udie), int32(port.PortID))
				domain := fmt.Sprintf("%s_%d_%d", serdesSnrDomain, udie, port.PortID)
				if err != nil {
					logWarnMetricsWithLimit(domain, chip.LogicID, udie, port.PortID, err)
					continue
				}
				hwlog.ResetErrCnt(domain, chip.LogicID)
				snapshot.ports = append(snapshot.ports, serdesPortInfo{
					Udie:      udie,
					Port:      port.PortID,
					SerdesSnr: serdesSnr,
				})
			}
		}

		snapshot.timestamp = time.Now()
		c.LocalCache.Store(chip.PhyId, snapshot)
	}
	colcommon.UpdateCache[serdesCache](n, colcommon.GetCacheKey(c), &c.LocalCache)
}

// UpdatePrometheus updates prometheus metrics.
func (c *SerdesCollector) UpdatePrometheus(ch chan<- prometheus.Metric, n *colcommon.NpuCollector,
	containerMap map[int32][]container.DevicesInfo, chips []colcommon.HuaWeiAIChip) {
	updateSingleChip := func(chipWithVnpu colcommon.HuaWeiAIChip, cache serdesCache, cardLabel []string) {
		promUpdateSerdesInfo(ch, cache.timestamp, cardLabel, cache)
	}
	updateFrame[serdesCache](colcommon.GetCacheKey(c), n, containerMap, chips, updateSingleChip)
}

func promUpdateSerdesInfo(ch chan<- prometheus.Metric, timestamp time.Time, cardLabel []string, cache serdesCache) {
	for _, info := range cache.ports {
		for lane, snr := range info.SerdesSnr {
			labels := make([]string, 0, len(cardLabel)+3)
			labels = append(labels, cardLabel...)
			labels = append(labels, strconv.Itoa(info.Udie), strconv.Itoa(info.Port), strconv.Itoa(lane))
			doUpdateMetric(ch, timestamp, snr, labels, serdesSnrDesc)
		}
	}
}

// UpdateTelegraf updates telegraf metrics.
func (c *SerdesCollector) UpdateTelegraf(ch chan<- colcommon.TelegrafMetric, n *colcommon.NpuCollector,
	containerMap map[int32][]container.DevicesInfo, chips []colcommon.HuaWeiAIChip) {
	caches := colcommon.GetInfoFromCache[serdesCache](n, colcommon.GetCacheKey(c))
	for _, chip := range chips {
		cache, ok := caches[chip.PhyId]
		if !ok {
			continue
		}
		for _, metric := range telegrafSerdesMetrics(cache) {
			ch <- metric
		}
	}
}

func telegrafSerdesMetrics(cache serdesCache) []colcommon.TelegrafMetric {
	metrics := make([]colcommon.TelegrafMetric, 0)
	for _, info := range cache.ports {
		for lane, snr := range info.SerdesSnr {
			metric := colcommon.NewDeviceMetric(cache.chip.LogicID)
			metric.ExtraLabels = map[string]string{
				ubDieIDLabel:       strconv.Itoa(info.Udie),
				ubPortIDLabel:      strconv.Itoa(info.Port),
				opticalLaneIDLabel: strconv.Itoa(lane),
			}
			doUpdateTelegraf(metric.Fields, serdesSnrDesc, snr, "")
			metrics = append(metrics, metric)
		}
	}
	return metrics
}
