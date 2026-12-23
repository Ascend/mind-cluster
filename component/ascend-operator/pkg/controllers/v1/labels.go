/*
Copyright 2023 Huawei Technologies Co., Ltd.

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
Package controllers is using for reconcile AscendJob.
*/

package v1

import (
	"strconv"
	"strings"

	commonv1 "github.com/kubeflow/common/pkg/apis/common/v1"
	"github.com/kubeflow/common/pkg/util/labels"
	corev1 "k8s.io/api/core/v1"

	mindxdlv1 "ascend-operator/pkg/api/v1"
)

func (r *ASJobReconciler) setPodLabels(job *mindxdlv1.AscendJob, podTemplate *corev1.PodTemplateSpec,
	rt commonv1.ReplicaType, index string) {
	// Set type and index for the worker.
	labelsMap := r.GenLabels(job.Name)

	rtypeStr := strings.ToLower(string(rt))
	labels.SetReplicaType(labelsMap, rtypeStr)
	labels.SetReplicaIndexStr(labelsMap, index)

	if podTemplate.Labels == nil {
		podTemplate.Labels = make(map[string]string)
	}

	if r.IsMasterRole(job.Spec.ReplicaSpecs, rt, 0) {
		podTemplate.Labels[commonv1.JobRoleLabel] = "master"
	}
	podTemplate.Labels[podVersionLabel] = strconv.FormatInt(int64(defaultPodVersion), decimal)
	if version, ok := r.getVersion(job.GetUID()); ok {
		podTemplate.Labels[podVersionLabel] = strconv.FormatInt(int64(version), decimal)
	}
	for key, value := range labelsMap {
		podTemplate.Labels[key] = value
	}
}
