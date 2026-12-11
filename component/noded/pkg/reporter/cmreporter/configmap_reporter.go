/* Copyright 2024 Huawei Technologies Co., Ltd.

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

// Package cmreporter for fault device info by configmap
package cmreporter

import (
	"encoding/json"
	"sync"
	"time"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"nodeD/pkg/common"
	"nodeD/pkg/kubeclient"
)

const (
	defaultReportInterval = 30 * time.Minute
	retryTime             = 3
)

// ConfigMapReporter report fault device info by config map
type ConfigMapReporter struct {
	mu            sync.Mutex
	client        *kubeclient.ClientK8s
	nodeInfoCache common.NodeInfoCM
	reportTime    time.Time
}

// NewConfigMapReporter create a config map reporter
func NewConfigMapReporter(client *kubeclient.ClientK8s) *ConfigMapReporter {
	return &ConfigMapReporter{
		client:        client,
		nodeInfoCache: common.NodeInfoCM{},
		reportTime:    time.Now(),
	}
}

// Report send fault device info by config map
func (c *ConfigMapReporter) Report(fcInfo *common.FaultAndConfigInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()

	faultDevInfo := fcInfo.FaultDevInfo
	hwlog.RunLog.Debugf("old fault info: %+v, new fault info: %+v", c.nodeInfoCache.NodeInfo, faultDevInfo)
	hwlog.RunLog.Debugf("last report time: %s", c.reportTime.Format(time.RFC3339))
	if common.DeepEqualFaultDevInfo(faultDevInfo, &c.nodeInfoCache.NodeInfo) &&
		time.Since(c.reportTime) < defaultReportInterval {
		hwlog.RunLog.Debugf("node fault info is not changed and report time is not reached, no need to report")
		return
	}
	nodeInfo := common.NodeInfoCM{
		NodeInfo:  *faultDevInfo,
		CheckCode: common.MakeDataHash(faultDevInfo),
	}

	if len(faultDevInfo.FaultDevList) == 0 && faultDevInfo.NodeStatus == common.NodeHealthy {
		hwlog.RunLog.Info("node has no fault and its status is healthy. If node info cm exists, it will be deleted")
		if err := c.deleteHealthyCM(); err != nil {
			return
		}
		c.nodeInfoCache = nodeInfo
		c.reportTime = time.Now()
		return
	}

	nodeInfoCM := c.constructNodeInfoCM(nodeInfo)
	if nodeInfoCM == nil {
		return
	}

	var initSuc bool
	for i := 0; i < retryTime; i++ {
		if err := c.client.CreateOrUpdateConfigMap(nodeInfoCM); err != nil {
			hwlog.RunLog.Errorf("report node fault info to k8s by configmap failed, error: %v, "+
				"retry count: %d", err, i+1)
			time.Sleep(time.Second)
			continue
		}
		initSuc = true
		break
	}
	if !initSuc {
		hwlog.RunLog.Errorf("report node fault info to k8s by configmap failed, "+
			"the maximum number of retries (%d) has been reached", retryTime)
		return
	}
	c.nodeInfoCache = nodeInfo
	c.reportTime = time.Now()
	hwlog.RunLog.Infof("report node fault info to k8s by configmap success, time is %s",
		c.reportTime.Format(time.RFC3339))
	return
}

func (c *ConfigMapReporter) constructNodeInfoCM(nodeInfo common.NodeInfoCM) *v1.ConfigMap {
	data, err := json.Marshal(nodeInfo)
	if err != nil {
		hwlog.RunLog.Errorf("marshal node info cache failed, error: %v", err)
		return nil
	}
	cm := &v1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      c.client.NodeInfoName,
			Namespace: api.DLNamespace,
			Labels:    map[string]string{api.CIMCMLabelKey: common.CmConsumerValue},
		},
		Data: map[string]string{
			api.NodeInfoCMDataKey: string(data),
			"updateTime":          time.Now().Format(time.RFC3339),
		},
	}
	c.setOwnerReference(cm)
	return cm
}

func (c *ConfigMapReporter) setOwnerReference(cm *v1.ConfigMap) {
	if cm == nil {
		return
	}
	ds, err := c.client.GetDaemonSet(common.NodeDDaemonSetName, api.DLNamespace)
	if err != nil {
		hwlog.RunLog.Warnf("get noded daemonset failed, skip setting owner reference, err: %v", err)
		return
	}
	cm.ObjectMeta.OwnerReferences = []metav1.OwnerReference{
		{
			APIVersion: "apps/v1",
			Kind:       "DaemonSet",
			Name:       ds.Name,
			UID:        ds.UID,
		},
	}
}

func (c *ConfigMapReporter) deleteHealthyCM() error {
	if err := c.client.DeleteConfigMap(api.DLNamespace, c.client.NodeInfoName); err != nil {
		// delete non-existent cm will be failed, need filter
		if !errors.IsNotFound(err) {
			hwlog.RunLog.Errorf("report node fault info to k8s by configmap failed, delete configmap error,"+
				"specific err: %v", err)
			return err
		}
		hwlog.RunLog.Debugf("cm[%s] not found, ignore", c.client.NodeInfoName)
	}
	return nil
}

// Init initialize node info config map
func (c *ConfigMapReporter) Init() error {
	return nil
}
