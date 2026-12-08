/*
Copyright 2024 Huawei Technologies Co., Ltd.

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
Package ranktable is using for reconcile AscendJob.
*/
package ranktable

import (
	corev1 "k8s.io/api/core/v1"

	"ascend-common/api"
	"ascend-common/api/label"
	"ascend-common/common-utils/hwlog"
	mindxdlv1 "ascend-operator/pkg/api/v1"
	"ascend-operator/pkg/ranktable/generator"
	ranktablev1 "ascend-operator/pkg/ranktable/v1"
	"ascend-operator/pkg/ranktable/v1dot2"
	"ascend-operator/pkg/ranktable/v2dot0"
	"ascend-operator/pkg/utils"
)

// NewGenerator create ranktable generator
func NewGenerator(job *mindxdlv1.AscendJob) generator.RankTableGenerator {
	if job == nil {
		return ranktablev1.New(job)
	}
	// for A5 ranktable
	if useV2dot0(job) {
		hwlog.RunLog.Info("use ranktable generator v2.0")
		return v2dot0.New(job)
	}
	if useV1dot2(job) {
		hwlog.RunLog.Info("A3 super pod job, use ranktable v1_2")
		return v1dot2.New(job)
	}
	return ranktablev1.New(job)
}

func useV2dot0(job *mindxdlv1.AscendJob) bool {
	for _, replicaSpec := range job.Spec.ReplicaSpecs {
		if containsNPURequest(replicaSpec.Template.Spec.Containers) {
			return true
		}
	}
	return false
}

func containsNPURequest(containers []corev1.Container) bool {
	for _, container := range containers {
		if _, ok := container.Resources.Requests[api.HuaweiNPU]; ok {
			return true
		}
	}
	return false
}

func useV1dot2(job *mindxdlv1.AscendJob) bool {
	if policy, schedulePolicyExist := job.Annotations[api.SchedulePolicyAnnoKey]; schedulePolicyExist {
		return policy == api.Chip2Node16Sp || policy == api.Chip2Node8Sp ||
			(policy == utils.Multilevel && !useV2dot0(job))
	}
	if _, spBlockExit := job.Annotations[utils.AnnoKeyOfSuperPod]; spBlockExit {
		return true
	}
	for _, replicaSpec := range job.Spec.ReplicaSpecs {
		if replicaSpec.Template.Spec.NodeSelector == nil {
			continue
		}
		value, ok := replicaSpec.Template.Spec.NodeSelector[label.AcceleratorTypeKeyDeprecated]
		if ok && (value == label.AcceleratorTypeModule910A3x16SuperPod ||
			value == label.AcceleratorTypeModule910A3x8SuperPod) {
			return true
		}
	}
	return false
}
