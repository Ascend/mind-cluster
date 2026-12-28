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

package dpucollector

import (
	"sync"

	"huawei.com/dpu-exporter/pkg/collector/metricscollector"
	"huawei.com/dpu-exporter/pkg/device"
	"huawei.com/dpu-exporter/utils/logger"
)

// metricsMaxMissRounds is the number of consecutive failed collection rounds
// tolerated before cached card/interface metrics are evicted.
const metricsMaxMissRounds = 3

// DpuData holds the metrics for all DPU cards (global metrics from hinicadm5).
// Per the class diagram, DpuData has its own RWMutex for fine-grained locking.
type DpuData struct {
	Mu          sync.RWMutex
	CardMetrics map[string]map[string]float64 // keyed by card name → metric name → value
	// MissCounts tracks consecutive failed collection rounds per card,
	// used to evict stale metrics after metricsMaxMissRounds failures.
	MissCounts map[string]int
}

// IfaceData holds the metrics for all network interfaces (from sysfs).
// Per the class diagram, IfaceData has its own RWMutex for fine-grained locking.
type IfaceData struct {
	Mu           sync.RWMutex
	IfaceMetrics map[string]map[string]float64 // keyed by eth name → metric name → value
	// MissCounts tracks consecutive failed collection rounds per interface,
	// used to evict stale metrics after metricsMaxMissRounds failures.
	MissCounts map[string]int
}

// RdmaData holds RDMA device-level metrics.
type RdmaData struct {
	Mu          sync.RWMutex
	RdmaMetrics map[string]map[string]metricscollector.RdmaMetricValue // device → resource → value
}

// DpuCache is the central in-memory cache for dpu-exporter.
// Per the class diagram, it holds DpuData, IfaceData, RDMA data, and DPU list
// with a top-level RWMutex.
// It implements metricscollector.CacheAccessor interface.
type DpuCache struct {
	mu        sync.RWMutex
	dpuList   []device.DPU
	dpuData   *DpuData
	ifaceData *IfaceData
	rdmaData  *RdmaData
}

// NewDpuCache creates a new DpuCache instance
func NewDpuCache() *DpuCache {
	return &DpuCache{
		dpuData: &DpuData{
			CardMetrics: make(map[string]map[string]float64),
			MissCounts:  make(map[string]int),
		},
		ifaceData: &IfaceData{
			IfaceMetrics: make(map[string]map[string]float64),
			MissCounts:   make(map[string]int),
		},
		rdmaData: &RdmaData{
			RdmaMetrics: make(map[string]map[string]metricscollector.RdmaMetricValue),
		},
	}
}

// --- CacheAccessor interface implementation ---

// GetDpuList returns the DPU device list (read, called by Collect goroutine)
func (c *DpuCache) GetDpuList() []device.DPU {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.dpuList == nil {
		return make([]device.DPU, 0)
	}
	return c.dpuList
}

// SetDpuList replaces the DPU device list (write, called by InitDpuList goroutine).
func (c *DpuCache) SetDpuList(dpuList []device.DPU) {
	c.mu.Lock()
	c.dpuList = dpuList
	c.mu.Unlock()
	c.evictStaleMetrics(dpuList)
}

// evictStaleMetrics removes cached card/interface metrics whose device is absent
// from the given DPU list.
func (c *DpuCache) evictStaleMetrics(dpuList []device.DPU) {
	cards := make(map[string]struct{}, len(dpuList))
	ifaces := make(map[string]struct{})
	for i := range dpuList {
		cards[dpuList[i].CardName] = struct{}{}
		for j := range dpuList[i].Interfaces {
			ifaces[dpuList[i].Interfaces[j].EthName] = struct{}{}
		}
	}

	c.dpuData.Mu.Lock()
	for name := range c.dpuData.CardMetrics {
		if _, ok := cards[name]; !ok {
			delete(c.dpuData.CardMetrics, name)
			logger.Warnf("evict dpu metrics of removed card %s", name)
		}
	}
	for name := range c.dpuData.MissCounts {
		if _, ok := cards[name]; !ok {
			delete(c.dpuData.MissCounts, name)
		}
	}
	c.dpuData.Mu.Unlock()

	c.ifaceData.Mu.Lock()
	for name := range c.ifaceData.IfaceMetrics {
		if _, ok := ifaces[name]; !ok {
			delete(c.ifaceData.IfaceMetrics, name)
			logger.Warnf("evict iface metrics of removed interface %s", name)
		}
	}
	for name := range c.ifaceData.MissCounts {
		if _, ok := ifaces[name]; !ok {
			delete(c.ifaceData.MissCounts, name)
		}
	}
	c.ifaceData.Mu.Unlock()
}

// GetDpuMetrics returns global metrics for a DPU card (read)
func (c *DpuCache) GetDpuMetrics(cardName string) map[string]float64 {
	c.dpuData.Mu.RLock()
	defer c.dpuData.Mu.RUnlock()

	data, ok := c.dpuData.CardMetrics[cardName]
	if !ok {
		return make(map[string]float64)
	}
	result := make(map[string]float64, len(data))
	for k, v := range data {
		result[k] = v
	}
	return result
}

// SetDpuMetrics stores global metrics for a DPU card (write, called by hinicadm5 collector).
// A successful collection resets the card's miss counter.
func (c *DpuCache) SetDpuMetrics(cardName string, metrics map[string]float64) {
	c.dpuData.Mu.Lock()
	defer c.dpuData.Mu.Unlock()

	if c.dpuData.MissCounts[cardName] > 0 {
		logger.Infof("dpu metrics for card %s recovered", cardName)
	}
	delete(c.dpuData.MissCounts, cardName)

	existing, ok := c.dpuData.CardMetrics[cardName]
	if !ok {
		existing = make(map[string]float64)
		c.dpuData.CardMetrics[cardName] = existing
	}
	for k, v := range metrics {
		existing[k] = v
	}
}

// MarkDpuMetricsMiss records a failed collection round for the card. After
// metricsMaxMissRounds consecutive failures the cached metrics are evicted and
// stop being reported; a later successful collection re-writes them.
func (c *DpuCache) MarkDpuMetricsMiss(cardName string) {
	c.dpuData.Mu.Lock()
	defer c.dpuData.Mu.Unlock()

	if _, ok := c.dpuData.CardMetrics[cardName]; !ok {
		delete(c.dpuData.MissCounts, cardName)
		return
	}
	missCount := c.dpuData.MissCounts[cardName] + 1
	if missCount >= metricsMaxMissRounds {
		delete(c.dpuData.CardMetrics, cardName)
		delete(c.dpuData.MissCounts, cardName)
		logger.Warnf("remove dpu metrics for card %s after %d consecutive failed collection rounds",
			cardName, missCount)
		return
	}
	c.dpuData.MissCounts[cardName] = missCount
}

// GetIfaceMetrics returns metrics for a network interface (read)
func (c *DpuCache) GetIfaceMetrics(ethName string) map[string]float64 {
	c.ifaceData.Mu.RLock()
	defer c.ifaceData.Mu.RUnlock()

	data, ok := c.ifaceData.IfaceMetrics[ethName]
	if !ok {
		return make(map[string]float64)
	}
	result := make(map[string]float64, len(data))
	for k, v := range data {
		result[k] = v
	}
	return result
}

// SetIfaceMetrics stores metrics for a network interface (write, called by sysfs collector).
// A successful collection resets the interface's miss counter.
func (c *DpuCache) SetIfaceMetrics(ethName string, metrics map[string]float64) {
	c.ifaceData.Mu.Lock()
	defer c.ifaceData.Mu.Unlock()

	if c.ifaceData.MissCounts[ethName] > 0 {
		logger.Infof("iface metrics for %s recovered", ethName)
	}
	delete(c.ifaceData.MissCounts, ethName)

	existing, ok := c.ifaceData.IfaceMetrics[ethName]
	if !ok {
		existing = make(map[string]float64)
		c.ifaceData.IfaceMetrics[ethName] = existing
	}
	for k, v := range metrics {
		existing[k] = v
	}
}

// MarkIfaceMetricsMiss records a failed collection round for the interface. After
// metricsMaxMissRounds consecutive failures the cached metrics are evicted and
// stop being reported; a later successful collection re-writes them.
func (c *DpuCache) MarkIfaceMetricsMiss(ethName string) {
	c.ifaceData.Mu.Lock()
	defer c.ifaceData.Mu.Unlock()

	if _, ok := c.ifaceData.IfaceMetrics[ethName]; !ok {
		delete(c.ifaceData.MissCounts, ethName)
		return
	}
	missCount := c.ifaceData.MissCounts[ethName] + 1
	if missCount >= metricsMaxMissRounds {
		delete(c.ifaceData.IfaceMetrics, ethName)
		delete(c.ifaceData.MissCounts, ethName)
		logger.Warnf("remove iface metrics for %s after %d consecutive failed collection rounds",
			ethName, missCount)
		return
	}
	c.ifaceData.MissCounts[ethName] = missCount
}

// SetAllRdmaMetrics atomically replaces the complete RDMA snapshot.
func (c *DpuCache) SetAllRdmaMetrics(all map[string]map[string]metricscollector.RdmaMetricValue) {
	c.rdmaData.Mu.Lock()
	defer c.rdmaData.Mu.Unlock()
	c.rdmaData.RdmaMetrics = all
}

// GetAllRdmaMetrics returns the current read-only RDMA snapshot.
// Callers must not modify the returned map.
func (c *DpuCache) GetAllRdmaMetrics() map[string]map[string]metricscollector.RdmaMetricValue {
	c.rdmaData.Mu.RLock()
	defer c.rdmaData.Mu.RUnlock()
	return c.rdmaData.RdmaMetrics
}
