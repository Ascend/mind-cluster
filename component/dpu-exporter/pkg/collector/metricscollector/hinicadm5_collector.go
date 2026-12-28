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

package metricscollector

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"ascend-common/common-utils/hwlog"

	"huawei.com/dpu-exporter/pkg/configmanager"
	"huawei.com/dpu-exporter/pkg/device"
	"huawei.com/dpu-exporter/utils/logger"
)

// hinicadm5 counter command constants
const (
	counterType    = "-t"
	counterTypeVal = "1"
	cardFlag       = "-i"
	featureFlag    = "-f"
	featureRoce    = "feature:ROCE"
)

// Rate-limited logging domains for periodic failures (hwlog).
const (
	hinicadm5LogID          = 0
	hinicadm5ExecFailDomain = "hinicadm5_exec_fail"
	hinicadm5NoDpuDomain    = "hinicadm5_no_dpu"
	hinicadm5NoParsedDomain = "hinicadm5_no_parsed"
)

// Hinicadm5Collector collects global DPU metrics via the hinicadm5 CLI tool.
// Each invocation of `hinicadm5 counter -t 1 -i <card> -f feature:ROCE` takes ~1.5s
// and returns 300+ metric items. A whitelist is used to filter down to the desired metrics.
type Hinicadm5Collector struct {
	MetricsCollectorAdapter
}

// Describe reports the metric description to Prometheus
func (c *Hinicadm5Collector) Describe(ch chan<- *prometheus.Desc) {
	desc := BuildDesc(
		"dpu_hinicadm5_metric",
		"Global DPU metric collected via hinicadm5 counter command",
	)
	ch <- desc
}

// CollectToCache executes hinicadm5 counter for each DPU card and stores results in cache.
func (c *Hinicadm5Collector) CollectToCache(ctx CollectorContext) {
	dpuList := ctx.GetCache().GetDpuList()
	if len(dpuList) == 0 {
		hwlog.RunLog.WarnfWithLimit(hinicadm5NoDpuDomain, hinicadm5LogID,
			"no dpu found, skip hinicadm5 collect")
		return
	}
	hwlog.ResetErrCnt(hinicadm5NoDpuDomain, hinicadm5LogID)

	dmgr := ctx.GetDmgr()
	whitelist := configmanager.GetWhitelist()

	allOK := true
	for i := range dpuList {
		if !c.collectForCard(dmgr, dpuList[i].CardName, whitelist, ctx) {
			allOK = false
		}
	}
	if allOK {
		hwlog.ResetErrCnt(hinicadm5ExecFailDomain, hinicadm5LogID)
		hwlog.ResetErrCnt(hinicadm5NoParsedDomain, hinicadm5LogID)
	}
}

// errEmptyCounterOutput marks that the counter command succeeded but no metric
// was parsed from its output; it is judged with Warn severity instead of Error.
var errEmptyCounterOutput = errors.New("no metrics parsed from hinicadm5 output")

// collectCounterMetrics executes the hinicadm5 counter command for a card and
// parses the raw output into a metric map. Pure data processing: any failure is
// reported as a non-nil error, with the command output embedded so callers can
// log it.
func (c *Hinicadm5Collector) collectCounterMetrics(dmgr device.DeviceManager, cardName string) (map[string]float64, error) {
	args := []string{
		"counter",
		counterType, counterTypeVal,
		cardFlag, cardName,
		featureFlag, featureRoce,
	}

	output, err := dmgr.ExecCommand(args...)
	if err != nil {
		return nil, fmt.Errorf("%w, output: %s", err, output)
	}

	metrics := parseHinicadm5CounterOutput(output)
	if len(metrics) == 0 {
		return nil, errEmptyCounterOutput
	}
	return metrics, nil
}

// collectForCard judges the collection outcome of one card: on failure it logs
// with the matching severity and rate-limit domain, marks a metrics miss and
// reports failure; on success it applies the whitelist filter and writes the
// metrics to cache. It reports whether this card's collection round succeeded.
func (c *Hinicadm5Collector) collectForCard(
	dmgr device.DeviceManager,
	cardName string,
	whitelist *configmanager.WhitelistManager,
	ctx CollectorContext,
) bool {
	metrics, err := c.collectCounterMetrics(dmgr, cardName)
	if err != nil {
		if errors.Is(err, errEmptyCounterOutput) {
			hwlog.RunLog.WarnfWithLimit(hinicadm5NoParsedDomain, hinicadm5LogID,
				"no metrics parsed from hinicadm5 output for card %s", cardName)
		} else {
			hwlog.RunLog.ErrorfWithLimit(hinicadm5ExecFailDomain, hinicadm5LogID,
				"hinicadm5 counter failed for card %s: %v", cardName, err)
		}
		ctx.GetCache().MarkDpuMetricsMiss(cardName)
		return false
	}

	// Apply whitelist filter
	if whitelist != nil {
		metrics = whitelist.Filter(metrics)
	}

	logger.Debugf("hinicadm5 collected %d metrics for card %s", len(metrics), cardName)

	// Write to DpuCache
	ctx.GetCache().SetDpuMetrics(cardName, metrics)
	return true
}

// parseHinicadm5CounterOutput parses the text output of `hinicadm5 counter` command.
//
// The hinicadm5 output has two line types per metric:
//
//  1. Header line:  ROCE_ERR_CTR_SQA_NAK_PSN_ERR(ROCE|ERR|ERR):
//     → metric exists, value defaults to 0
//
//  2. Value line:   ID-0x1926::0000:ROCE_CMDQ_CTR_ROCE_UPDATE_GID: 2
//     → updates the metric value to 2
//
// A metric may have only the header line (value stays 0) or both lines
// (header sets 0, then value line overwrites with the actual number).
// We extract the metric name, lowercase it for Prometheus compatibility.
func parseHinicadm5CounterOutput(output string) map[string]float64 {
	metrics := make(map[string]float64)
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, "Card num") || strings.Contains(line, "Device Information") ||
			strings.Contains(line, "NPU Statistics") {
			continue
		}

		// Header line: METRIC_NAME(CATEGORY): → register metric with value 0
		if strings.Contains(line, "(") && strings.Contains(line, ")") {
			metricName := extractMetricNameFromHeader(line)
			if metricName != "" {
				metrics[metricName] = 0
			}
			continue
		}

		// Value line: ID-0x1902::0000:ROCE_CMDQ_CTR_EXT_CMD: 2
		parts := strings.Fields(line)
		if len(parts) < 2 {
			logger.Debugf("skip malformed hinicadm5 output line: %q", line)
			continue
		}

		valueStr := parts[len(parts)-1]
		val, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			logger.Debugf("skip unparseable hinicadm5 value line: %q", line)
			continue
		}

		idField := parts[0]
		metricName := extractMetricName(idField)
		if metricName == "" {
			logger.Debugf("skip hinicadm5 line without metric name: %q", line)
			continue
		}

		// Overwrite the 0 from header line with the actual value
		metrics[metricName] = val
	}
	return metrics
}

// extractMetricNameFromHeader extracts the metric name from a header line.
// Input:  "ROCE_ERR_CTR_SQA_NAK_PSN_ERR(ROCE|ERR|ERR):"
// Output: "roce_err_ctr_sqa_nak_psn_err" (lowercased, parentheses and category stripped)
func extractMetricNameFromHeader(line string) string {
	// Find the opening parenthesis and take everything before it
	idx := strings.Index(line, "(")
	if idx <= 0 {
		return ""
	}
	name := strings.TrimSpace(line[:idx])
	// Strip trailing colon if present
	name = strings.TrimSuffix(name, ":")
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	return strings.ToLower(name)
}

// extractMetricName extracts the clean metric name from an ID field.
// Input:  "ID-0x1902::0000:ROCE_CMDQ_CTR_EXT_CMD:"
// Output: "roce_cmdq_ctr_ext_cmd" (lowercased, colons and ID prefix stripped)
func extractMetricName(idField string) string {
	// Strip "ID-" prefix
	s := idField
	if idx := strings.Index(s, ":"); idx != -1 {
		// Find the metric name part after the last colon-separated segment
		// Split by ":" and take the last non-empty segment before the trailing ":"
		segments := strings.Split(s, ":")
		// segments for "ID-0x1902::0000:ROCE_CMDQ_CTR_EXT_CMD:" =
		//   ["ID-0x1902", "", "0000", "ROCE_CMDQ_CTR_EXT_CMD", ""]
		for i := len(segments) - 1; i >= 0; i-- {
			seg := strings.TrimSpace(segments[i])
			if seg != "" && !strings.HasPrefix(seg, "ID-") && !strings.HasPrefix(seg, "0x") {
				return strings.ToLower(seg)
			}
		}
	}
	return ""
}

// UpdatePrometheus reads cached hinicadm5 metrics and outputs them as Prometheus metrics.
func (c *Hinicadm5Collector) UpdatePrometheus(ch chan<- prometheus.Metric, ctx CollectorContext) {
	dpuList := ctx.GetCache().GetDpuList()
	for i := range dpuList {
		metrics := ctx.GetCache().GetDpuMetrics(dpuList[i].CardName)
		for name, val := range metrics {
			desc := prometheus.NewDesc(
				fmt.Sprintf("dpu_%s", name),
				fmt.Sprintf("hinicadm5 metric: %s", name),
				DpuCardLabels, nil,
			)
			ch <- prometheus.MustNewConstMetric(desc, prometheus.CounterValue, val,
				dpuList[i].CardName, dpuList[i].CardType)
		}
	}
}

// IsSupported returns true if the device manager is Huawei
func (c *Hinicadm5Collector) IsSupported(ctx CollectorContext) bool {
	return ctx.GetDmgr().GetCardType() == device.CardTypeHuawei
}

// GetInterval returns the configured interval for this collector
func (c *Hinicadm5Collector) GetInterval() time.Duration {
	return configmanager.GetCollectorInterval(configmanager.CacheKeyHinicadm5, configmanager.DefaultGroupInterval)
}
