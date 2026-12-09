// Copyright 2024 Huawei Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package podgroup a series of pg util function
package podgroup

import (
	"errors"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/strings/slices"
	"volcano.sh/apis/pkg/apis/scheduling/v1beta1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/pod"
)

// GetJobKeyByPG get job unique key by podGroup
func GetJobKeyByPG(info *v1beta1.PodGroup) string {
	key, _, _ := GetJobInfoByPG(info)
	return key
}

// GetJobNameByPG get job name by podGroup
func GetJobNameByPG(info *v1beta1.PodGroup) string {
	_, name, _ := GetJobInfoByPG(info)
	return name
}

// GetJobInfoByPG get job unique key and name by podGroup
func GetJobInfoByPG(info *v1beta1.PodGroup) (key, name, kind string) {
	if info == nil {
		hwlog.RunLog.Error("get unique key failed, podGroup is nil")
		return "", "", ""
	}
	for _, owner := range info.GetOwnerReferences() {
		if owner.Controller != nil && *owner.Controller {
			return string(owner.UID), owner.Name, owner.Kind
		}
	}
	hwlog.RunLog.Errorf("get unique key failed, podGroup don't have controller %s/%s", info.Namespace, info.Name)
	return "", "", ""
}

// GetOwnerRefByPG get owner reference by pg
func GetOwnerRefByPG(info *v1beta1.PodGroup) (v1.OwnerReference, error) {
	if info == nil {
		hwlog.RunLog.Error("pg info is nil")
		return v1.OwnerReference{}, errors.New("pg info is nil")
	}
	for _, owner := range info.GetOwnerReferences() {
		if owner.Controller != nil && *owner.Controller {
			return owner, nil
		}
	}
	hwlog.RunLog.Errorf("pg[%s/%s] don't have controller", info.Namespace, info.Name)
	return v1.OwnerReference{}, errors.New("pg don't have controller")
}

// GetJobTypeByPG get job type by podGroup
func GetJobTypeByPG(podGroup *v1beta1.PodGroup) string {
	if podGroup == nil || len(podGroup.OwnerReferences) == 0 {
		return ""
	}
	for _, owner := range podGroup.GetOwnerReferences() {
		if owner.Controller != nil && *owner.Controller {
			return owner.Kind
		}
	}
	return ""
}

// GetModelFramework get model framework
func GetModelFramework(info *v1beta1.PodGroup) string {
	if info == nil {
		return ""
	}
	modelFramework := info.GetLabels()
	framework, ok := modelFramework[frameWorkKey]
	if ok {
		return framework
	}
	hwlog.RunLog.Warnf("get framework from podGroup failed, jobId: %v", info.UID)
	return ""
}

// JudgeRetryByJobKey judge uce label by jobKey
func JudgeRetryByJobKey(jobKey string) bool {
	return judgeTargetRecoverStrategyByJobKey(jobKey, constant.ProcessRetryStrategyName)
}

func judgeTargetRecoverStrategyByJobKey(jobKey string, strategy string) bool {
	podGroup := GetPodGroup(jobKey)
	flag, exit := podGroup.Labels[constant.ProcessRecoverEnableLabel]
	if !exit || flag != constant.ProcessRecoverEnable {
		hwlog.RunLog.Debugf("label isn't contains %s", constant.ProcessRecoverEnableLabel)
		return false
	}
	mindXConfig, exit := podGroup.Annotations[constant.RecoverStrategies]
	if !exit {
		hwlog.RunLog.Debugf("annotation isn't contains %s", constant.RecoverStrategies)
		return false
	}
	mindXConfig = strings.Replace(mindXConfig, " ", "", -1)
	strategyList := strings.Split(mindXConfig, ",")
	if slices.Contains(strategyList, strategy) {
		return true
	}
	hwlog.RunLog.Debugf("strategyList isn't contains %s", strategy)
	return false
}

// JudgeRestartProcessByJobKey judge recover restart-process label by jobKey
func JudgeRestartProcessByJobKey(jobKey string) bool {
	return judgeTargetRecoverStrategyByJobKey(jobKey, constant.ProcessRecoverInPlaceStrategyName)
}

// JudgeIsRunningByJobKey judge podGroup is running  by jobKey
func JudgeIsRunningByJobKey(jobKey string) bool {
	podGroup := GetPodGroup(jobKey)
	return podGroup.Status.Phase == v1beta1.PodGroupRunning
}

// GetPGFromCacheOrPod return job's name, podGroup name and namespace
func GetPGFromCacheOrPod(jobKey string) (jobName, pgName, namespace string) {
	pg := GetPodGroup(jobKey)
	if pg.Name == "" {
		return pod.GetPGByPod(jobKey)
	}
	return GetJobNameByPG(&pg), pg.GetName(), pg.Namespace
}

// GetResourceType get resource type
func GetResourceType(info *v1beta1.PodGroup) string {
	if info == nil || info.Spec.MinResources == nil {
		return ""
	}

	for key, _ := range info.Spec.MinResources.DeepCopy() {
		if key == api.HuaweiNPU {
			return api.NPULowerCase
		}
		if strings.Contains(string(key), api.Ascend910) {
			return api.Ascend910
		}
		if strings.Contains(string(key), api.Ascend310) {
			return api.Ascend310
		}
		if strings.Contains(string(key), api.Ascend310P) {
			return api.Ascend310P
		}
	}
	hwlog.RunLog.Warnf("GetResourceType failed for pg %s", info.GetName())
	return constant.UnknownResourceType
}

// GetSubHealthStrategyByJobKey get subHealthStrategy by jobKey
func GetSubHealthStrategyByJobKey(jobKey string) string {
	pg := GetPodGroup(jobKey)
	strategy, ok := pg.Labels[constant.SubHealthyStrategy]
	if !ok {
		hwlog.RunLog.Debugf("can not find subHealthyStrategy label")
		return constant.SubHealthyIngore
	}
	return strategy
}
