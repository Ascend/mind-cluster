// Copyright 2024-2025 Huawei Technologies Co., Ltd.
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

// Package profile provides utils for profile
package profile

import (
	"encoding/json"
	"errors"
	"fmt"

	"k8s.io/api/core/v1"
	k8serr "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/domain/job"
	"clusterd/pkg/domain/pod"
	"clusterd/pkg/interface/grpc/profiling"
	"clusterd/pkg/interface/kube"
)

// DataTraceController data trace controller is used to manage datatrace
type DataTraceController struct {
	JobNamespace string
	JobName      string // join jobNamespace and jobName with splash, such as default/test-pytorch
}

// NewDataTraceController creates a new DataTraceController
func NewDataTraceController(jobNs, jobName string) *DataTraceController {
	return &DataTraceController{
		JobNamespace: jobNs,
		JobName:      jobName,
	}
}

// IsDataTraceCmExist return whether the cm exist
func (dtc *DataTraceController) IsDataTraceCmExist() (*v1.ConfigMap, error) {
	if dtc == nil {
		return nil, errors.New("data trace controller is nil")
	}
	cm, err := kube.GetConfigMap(DataTraceCmPrefix+dtc.JobName, dtc.JobNamespace)
	if k8serr.IsNotFound(err) {
		hwlog.RunLog.Warnf("configmap [%s/%s] is not in this cluster", dtc.JobNamespace, dtc.JobName)
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get configmap [%s/%s]", dtc.JobNamespace, dtc.JobName)
	}
	return cm, nil
}

// UpdateDataTraceCm to update the datatrace configmap with in parameters
func (dtc *DataTraceController) UpdateDataTraceCm(switchParam *profiling.ProfilingSwitch,
	owner metav1.OwnerReference) error {
	if switchParam == nil {
		return errors.New("the incoming param is nil")
	}
	dataTraceCm, err := kube.GetConfigMap(DataTraceCmPrefix+dtc.JobName, dtc.JobNamespace)
	if err != nil {
		return fmt.Errorf(" failed to get cm,%v", err)
	}
	dataTraceCm.OwnerReferences = []metav1.OwnerReference{owner}

	data := dataTraceCm.Data[DataTraceCmProfilingSwitchKey]
	var dataTraceParam SwitchStruct
	if err := json.Unmarshal([]byte(data), &dataTraceParam); err != nil {
		hwlog.RunLog.Error("the content of current data-trace cm is not serialize legally, will cover with new")
	}
	dtc.setDataTraceData(&dataTraceParam, switchParam)
	newProParam, err := json.Marshal(dataTraceParam)
	if err != nil {
		return fmt.Errorf("failed to marshal content, err: %v", err)
	}
	if dataTraceCm.Data == nil {
		dataTraceCm.Data = make(map[string]string)
	}
	dataTraceCm.Data[DataTraceCmProfilingSwitchKey] = string(newProParam)
	if _, err := kube.UpdateConfigMap(dataTraceCm); err != nil {
		return fmt.Errorf("failed to update configmap [%s/%s], err: %v", dtc.JobNamespace, dtc.JobName, err)
	}
	return nil
}

// IsPodsMountProfilingCmPath check pods mount profiling cm pat
func (dtc *DataTraceController) IsPodsMountProfilingCmPath() (bool, error) {
	jobInfo := job.GetJobByNameSpaceAndName(dtc.JobName, dtc.JobNamespace)
	pods := pod.GetPodByJobId(jobInfo.Key)
	if len(pods) == 0 {
		return false, fmt.Errorf("no pods found for job %s/%s (job ID: %s)",
			dtc.JobNamespace, dtc.JobName, jobInfo.Key)
	}
	if err := dtc.checkAllPodsMountPath(pods); err != nil {
		return false, err
	}
	return true, nil
}

func (dtc *DataTraceController) checkAllPodsMountPath(pods map[string]v1.Pod) error {
	for podKey, podInfo := range pods {
		if !dtc.isPodMountTargetPath(podInfo) {
			return fmt.Errorf("pod %s/%s (key: %s) does not mount profiling path %s",
				podInfo.Namespace, podInfo.Name, podKey, DataTraceConfigPath)
		}
	}
	return nil
}

func (dtc *DataTraceController) isPodMountTargetPath(pod v1.Pod) bool {
	for _, container := range pod.Spec.Containers {
		if len(container.VolumeMounts) == 0 {
			continue
		}
		for _, volumeMount := range container.VolumeMounts {
			if volumeMount.MountPath == DataTraceConfigPath {
				return true
			}
		}
	}
	return false
}

// CreateDataTraceCm creates a new data trace for the given profile
func (dtc *DataTraceController) CreateDataTraceCm(switchParam *profiling.ProfilingSwitch,
	owner metav1.OwnerReference) error {
	if switchParam == nil {
		return errors.New("the incoming param is nil")
	}

	cm := &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:            DataTraceCmPrefix + dtc.JobName,
			Namespace:       dtc.JobNamespace,
			Labels:          map[string]string{"reset": "true"},
			OwnerReferences: []metav1.OwnerReference{owner},
		},
	}
	var dataTraceParam SwitchStruct
	dtc.setDataTraceData(&dataTraceParam, switchParam)
	newProParam, err := json.Marshal(dataTraceParam)
	if err != nil {
		return fmt.Errorf("failed to marshal content, err: %v", err)
	}
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	cm.Data[DataTraceCmProfilingSwitchKey] = string(newProParam)
	if _, err := kube.CreateConfigMap(cm); err != nil {
		return fmt.Errorf("failed to create configmap [%s/%s], err: %v", dtc.JobNamespace, dtc.JobName, err)
	}
	hwlog.RunLog.Infof("configmap [%s/%s] has been created", dtc.JobNamespace, dtc.JobName)
	return nil
}

func (dtc *DataTraceController) setDataTraceData(dataTraceParam *SwitchStruct,
	inParam *profiling.ProfilingSwitch) {
	dataTraceParam.CommunicationOperator = inParam.CommunicationOperator
	dataTraceParam.FP = inParam.FP
	dataTraceParam.Step = inParam.Step
	dataTraceParam.SaveCheckpoint = inParam.SaveCheckpoint
	dataTraceParam.DataLoader = inParam.DataLoader
}
