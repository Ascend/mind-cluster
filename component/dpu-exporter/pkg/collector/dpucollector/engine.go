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
	"context"
	"sync"
	"time"

	"huawei.com/dpu-exporter/pkg/collector/metricscollector"
	"huawei.com/dpu-exporter/pkg/configmanager"
	"huawei.com/dpu-exporter/pkg/device"
	"huawei.com/dpu-exporter/utils/logger"
)

const (
	// defaultDpuListRefreshInterval is the default interval for refreshing DPU device list
	defaultDpuListRefreshInterval = 60 * time.Second
)

var (
	// chainsMu protects the collector chains from concurrent access during hot-reload
	chainsMu sync.RWMutex

	// ChainForDpuMetrics collectors for global DPU-level metrics (single goroutine, serial per card)
	ChainForDpuMetrics []metricscollector.MetricsCollector
	// ChainForInterfaceMetrics collectors for interface-level metrics (single goroutine)
	ChainForInterfaceMetrics []metricscollector.MetricsCollector
	// ChainForHostMetrics collectors for host-level command metrics (single goroutine)
	ChainForHostMetrics []metricscollector.MetricsCollector

	// dpuListInitOnce ensures DPU list is initialized at least once before collecting
	dpuListInitOnce sync.Once

	// Collector is the global DpuCollector instance
	Collector *DpuCollector
)

// DpuCollector is the central collection engine for dpu-exporter.
// Per the class diagram, it holds cache, device manager, and orchestrates collection goroutines.
// It implements metricscollector.CollectorContext interface.
type DpuCollector struct {
	cache *DpuCache
	dmgr  device.DeviceManager
}

// NewDpuCollector creates and initializes a DpuCollector instance
func NewDpuCollector(dmgr device.DeviceManager) *DpuCollector {
	c := &DpuCollector{
		cache: NewDpuCache(),
		dmgr:  dmgr,
	}
	Collector = c
	return c
}

// GetDmgr returns the device manager (implements CollectorContext)
func (n *DpuCollector) GetDmgr() device.DeviceManager {
	return n.dmgr
}

// GetCache returns the cache instance (implements CollectorContext)
func (n *DpuCollector) GetCache() metricscollector.CacheAccessor {
	return n.cache
}

// GetDpuList returns the DPU list from cache
func (n *DpuCollector) GetDpuList() []device.DPU {
	return n.cache.GetDpuList()
}

// GetDpuMetrics returns global metrics for a DPU card
func (n *DpuCollector) GetDpuMetrics(cardName string) map[string]float64 {
	return n.cache.GetDpuMetrics(cardName)
}

// GetIfaceMetrics returns metrics for a network interface
func (n *DpuCollector) GetIfaceMetrics(ethName string) map[string]float64 {
	return n.cache.GetIfaceMetrics(ethName)
}

// SetChains atomically replaces the collector chains (called during startup and config reload)
func SetChains(dpuMetrics, ifaceMetrics, hostMetrics []metricscollector.MetricsCollector) {
	chainsMu.Lock()
	defer chainsMu.Unlock()
	ChainForDpuMetrics = dpuMetrics
	ChainForInterfaceMetrics = ifaceMetrics
	ChainForHostMetrics = hostMetrics
}

// GetChainsSnapshot returns a shallow copy of the current collector chains
func GetChainsSnapshot() (dpuMetrics, ifaceMetrics, hostMetrics []metricscollector.MetricsCollector) {
	chainsMu.RLock()
	defer chainsMu.RUnlock()
	dpuMetrics = append([]metricscollector.MetricsCollector(nil), ChainForDpuMetrics...)
	ifaceMetrics = append([]metricscollector.MetricsCollector(nil), ChainForInterfaceMetrics...)
	hostMetrics = append([]metricscollector.MetricsCollector(nil), ChainForHostMetrics...)
	return dpuMetrics, ifaceMetrics, hostMetrics
}

// InitDpuList starts a background goroutine that periodically refreshes the DPU device list.
// The refresh interval can be hot-reloaded via config change.
func InitDpuList(group *sync.WaitGroup, ctx context.Context, n *DpuCollector) {
	group.Add(1)
	go func() {
		defer group.Done()

		interval := configmanager.GetDpuListRefreshInterval(defaultDpuListRefreshInterval)
		// A nil channel disables the periodic case below: receiving from a nil
		// channel blocks forever, implementing the "-1 = refresh once at
		// startup, never again" semantics (time.NewTicker panics on
		// non-positive periods). The ticker pointer is kept only for Stop();
		// the select must read the tickerC channel variable, not ticker.C,
		// since dereferencing a nil *time.Ticker panics.
		var ticker *time.Ticker
		var tickerC <-chan time.Time
		if interval == configmanager.CollectOnceInterval {
			logger.Info("dpu list refresh interval is -1, list will only be refreshed once at startup")
		} else {
			ticker = time.NewTicker(interval)
			tickerC = ticker.C
		}
		defer func() {
			if ticker != nil {
				ticker.Stop()
			}
		}()

		reloadCh := configmanager.SubscribeReload()
		defer configmanager.UnsubscribeReload(reloadCh)

		// Initial refresh
		refreshDpuList(n)

		for {
			select {
			case <-ctx.Done():
				logger.Info("received stop signal, stop dpu list collect")
				return
			case <-reloadCh:
				configmanager.DrainReloadSignal(reloadCh)
				newInterval := configmanager.GetDpuListRefreshInterval(defaultDpuListRefreshInterval)
				if newInterval != interval {
					interval = newInterval
					if ticker != nil {
						ticker.Stop()
						ticker = nil
					}
					tickerC = nil
					if newInterval == configmanager.CollectOnceInterval {
						logger.Info("dpu list refresh interval updated to -1, periodic refresh disabled")
					} else {
						ticker = time.NewTicker(newInterval)
						tickerC = ticker.C
						logger.Infof("dpu list refresh interval updated to %v", newInterval)
					}
				}
			case <-tickerC:
				refreshDpuList(n)
			}
		}
	}()
}

// refreshDpuList re-scans the hardware via the device manager and updates the cache
func refreshDpuList(n *DpuCollector) {
	begin := time.Now()
	n.dmgr.RefreshDpuList()
	dpuList := n.dmgr.GetDpuList()
	n.cache.SetDpuList(dpuList)
	logger.Infof("refresh dpu list, count: %d, time cost: %v", len(dpuList), time.Since(begin))
}

// dpuListInitAtFirstTime ensures the DPU list is populated before collecting starts
func dpuListInitAtFirstTime(n *DpuCollector) {
	dpuListInitOnce.Do(func() {
		dpuList := n.cache.GetDpuList()
		if len(dpuList) == 0 {
			logger.Debug("no dpu list in cache, start to refresh")
			refreshDpuList(n)
		}
	})
}

// StartCollect starts all collection goroutines.
// It launches three types of collectors:
//  1. DPU metrics collectors — single goroutine, cards collected serially
//     (hinicadm5 does not support concurrent execution)
//  2. Interface metrics collectors — single goroutine (reads are very fast)
//  3. Host metrics collectors — single goroutine (host-level commands)
func StartCollect(group *sync.WaitGroup, ctx context.Context, n *DpuCollector) {
	dpuListInitAtFirstTime(n)
	startCollectDpuMetrics(group, ctx, n)
	startCollectInterfaceMetrics(group, ctx, n)
	startCollectHostMetrics(group, ctx, n)
}

// filterSupported returns only collectors that support the current card type
func filterSupported(collectors []metricscollector.MetricsCollector, ctx metricscollector.CollectorContext) []metricscollector.MetricsCollector {
	supported := make([]metricscollector.MetricsCollector, 0, len(collectors))
	for _, c := range collectors {
		if c != nil && c.IsSupported(ctx) {
			supported = append(supported, c)
		}
	}
	return supported
}

// startCollectDpuMetrics starts a single goroutine for global DPU metrics collectors.
// hinicadm5 does not support concurrent execution, so all cards are collected
// serially inside this one goroutine (each collector iterates the full card list).
// Only collectors whose IsSupported() returns true for the current card type will run.
func startCollectDpuMetrics(group *sync.WaitGroup, ctx context.Context, n *DpuCollector) {
	group.Add(1)
	go func() {
		defer group.Done()
		runCollectorLoop(ctx, n, collectorLoopOptions{
			loadChain: func() []metricscollector.MetricsCollector {
				dpuMetricsChain, _, _ := GetChainsSnapshot()
				return filterSupported(dpuMetricsChain, n)
			},
			onStop: func() {
				logger.Info("received stop signal, stop dpu metrics collect")
			},
			runDueCollectors: func(dueCollectors []metricscollector.MetricsCollector) {
				logger.Debugf("start dpu metrics collect, collectors: %v", getCollectorNames(dueCollectors))
				begin := time.Now()
				for _, c := range dueCollectors {
					c.CollectToCache(n)
				}
				logger.Debugf("end dpu metrics collect, time cost: %v", time.Since(begin))
			},
		})
	}()
}

// startCollectInterfaceMetrics starts a single goroutine for interface-level metrics collectors.
// Only collectors whose IsSupported() returns true for the current card type will run.
func startCollectInterfaceMetrics(group *sync.WaitGroup, ctx context.Context, n *DpuCollector) {
	group.Add(1)
	go func() {
		defer group.Done()
		runCollectorLoop(ctx, n, collectorLoopOptions{
			loadChain: func() []metricscollector.MetricsCollector {
				_, ifaceMetricsChain, _ := GetChainsSnapshot()
				return filterSupported(ifaceMetricsChain, n)
			},
			onStop: func() {
				logger.Info("received stop signal, stop interface metrics collect")
			},
			runDueCollectors: func(dueCollectors []metricscollector.MetricsCollector) {
				logger.Debugf("start interface metrics collect, collectors: %v", getCollectorNames(dueCollectors))
				begin := time.Now()
				for _, c := range dueCollectors {
					c.CollectToCache(n)
				}
				logger.Debugf("end interface metrics collect, time cost: %v", time.Since(begin))
			},
		})
	}()
}

// startCollectHostMetrics starts a single goroutine for host-level command collectors.
func startCollectHostMetrics(group *sync.WaitGroup, ctx context.Context, n *DpuCollector) {
	group.Add(1)
	go func() {
		defer group.Done()
		runCollectorLoop(ctx, n, collectorLoopOptions{
			loadChain: func() []metricscollector.MetricsCollector {
				_, _, hostMetricsChain := GetChainsSnapshot()
				return filterSupported(hostMetricsChain, n)
			},
			onStop: func() {
				logger.Info("received stop signal, stop host metrics collect")
			},
			runDueCollectors: func(dueCollectors []metricscollector.MetricsCollector) {
				logger.Debugf("start host metrics collect, collectors: %v", getCollectorNames(dueCollectors))
				begin := time.Now()
				for _, c := range dueCollectors {
					c.CollectToCache(n)
				}
				logger.Debugf("end host metrics collect, time cost: %v", time.Since(begin))
			},
		})
	}()
}

// ReloadConfig triggers a config reload notification to all collector goroutines
func ReloadConfig() {
	configmanager.NotifyConfigReload()
}
