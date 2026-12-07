/*
Copyright(C)2026. Huawei Technologies Co.,Ltd. All rights reserved.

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

/*
Package rescheduling is using for HuaWei Ascend pin fault rescheduling.
*/
package rescheduling

import (
	"strconv"

	"k8s.io/klog/v2"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
)

// getGraceOverTime returns the effective grace delete timeout of a job:
//  1. the huawei.com/recover.grace-over-time value on the job annotations.
//     Like other job-level annotations it is merged by
//     getJobAnnotationFromJobInfo: the PodGroup annotation wins and the pod
//     annotation is the fallback.
//  2. the plugin-level grace-over-time from the volcano-scheduler-configmap,
//     stored in ReScheduler.GraceDeleteTime (default 900 seconds).
func (reScheduler *ReScheduler) getGraceOverTime(fJob *FaultJob) int64 {
	if fJob != nil {
		if value, ok := parseGraceOverTime(fJob.Annotations[util.RescheduleGraceOverTimeAnnoKey]); ok {
			return value
		}
	}
	if reScheduler == nil {
		return DefaultGraceOverTime
	}
	return reScheduler.GraceDeleteTime
}

// parseGraceOverTime parses and validates a grace over time annotation value.
// Invalid or out-of-range values are treated as not configured so that the
// caller can fall back to the plugin-level grace-over-time value.
func parseGraceOverTime(raw string) (int64, bool) {
	if raw == "" {
		return 0, false
	}
	value, err := strconv.ParseInt(raw, util.Base10, util.BitSize64)
	if err != nil {
		klog.V(util.LogWarningLev).Infof("invalid %s value [%s], use the next grace time source",
			util.RescheduleGraceOverTimeAnnoKey, util.SafePrint(raw))
		return 0, false
	}
	if value < minGraceOverTime || value > maxGraceOverTime {
		klog.V(util.LogWarningLev).Infof("%s value [%d] should be in range [%d, %d], use the next grace time source",
			util.RescheduleGraceOverTimeAnnoKey, value, minGraceOverTime, maxGraceOverTime)
		return 0, false
	}
	return value, true
}
