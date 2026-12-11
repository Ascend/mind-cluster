/* Copyright(C) 2026. Huawei Technologies Co.,Ltd. All rights reserved.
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

package cmreporter

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"ascend-common/api"
	"nodeD/pkg/common"
	"nodeD/pkg/kubeclient"
)

func TestReportRetriesFailedWrite(t *testing.T) {
	clientset := fake.NewSimpleClientset()
	client := &kubeclient.ClientK8s{ClientSet: clientset, NodeInfoName: testNodeInfoName}
	reporter := NewConfigMapReporter(client)
	reporter.Report(fcNormalInfo)
	lastReport := reporter.reportTime
	fail := true
	clientset.PrependReactor("update", "configmaps", func(k8stesting.Action) (bool, runtime.Object, error) {
		if fail {
			return true, nil, errors.New("update failed")
		}
		return false, nil, nil
	})

	reporter.Report(fcFaultInfo)
	if !reporter.reportTime.Equal(lastReport) ||
		!common.DeepEqualFaultDevInfo(&reporter.nodeInfoCache.NodeInfo, testNormalDevInfo) {
		t.Fatal("failed write changed the last successful report")
	}
	fail = false
	reporter.Report(fcFaultInfo)
	cm, err := client.GetConfigMap(testNodeInfoName, api.DLNamespace)
	if err != nil {
		t.Fatalf("retry did not create the configmap: %v", err)
	}
	var actual common.NodeInfoCM
	if err := json.Unmarshal([]byte(cm.Data[api.NodeInfoCMDataKey]), &actual); err != nil {
		t.Fatalf("decode node info: %v", err)
	}
	if !common.DeepEqualFaultDevInfo(&actual.NodeInfo, testFaultDevInfo) ||
		!common.DeepEqualFaultDevInfo(&reporter.nodeInfoCache.NodeInfo, testFaultDevInfo) {
		t.Fatal("retry did not commit the reported fault state")
	}
}

func TestReportRetriesFailedDelete(t *testing.T) {
	clientset := fake.NewSimpleClientset()
	client := &kubeclient.ClientK8s{ClientSet: clientset, NodeInfoName: testNodeInfoName}
	reporter := NewConfigMapReporter(client)
	reporter.Report(fcFaultInfo)
	lastReport := reporter.reportTime
	fail := true
	clientset.PrependReactor("delete", "configmaps", func(k8stesting.Action) (bool, runtime.Object, error) {
		if fail {
			return true, nil, errors.New("delete failed")
		}
		return false, nil, nil
	})
	reporter.Report(fcNormalInfo)
	if !reporter.reportTime.Equal(lastReport) ||
		!common.DeepEqualFaultDevInfo(&reporter.nodeInfoCache.NodeInfo, testFaultDevInfo) {
		t.Fatal("failed deletion changed the last successful report")
	}
	fail = false
	reporter.Report(fcNormalInfo)
	if _, err := client.GetConfigMap(testNodeInfoName, api.DLNamespace); !apierrors.IsNotFound(err) {
		t.Fatalf("retry did not delete the configmap: %v", err)
	}
	if !common.DeepEqualFaultDevInfo(&reporter.nodeInfoCache.NodeInfo, testNormalDevInfo) {
		t.Fatal("retry did not commit the healthy state")
	}
}

func TestReportMissingConfigMapIsHealthy(t *testing.T) {
	clientset := fake.NewSimpleClientset()
	client := &kubeclient.ClientK8s{ClientSet: clientset, NodeInfoName: testNodeInfoName}
	reporter := NewConfigMapReporter(client)
	deletes := 0
	clientset.PrependReactor("delete", "configmaps", func(k8stesting.Action) (bool, runtime.Object, error) {
		deletes++
		return false, nil, nil
	})
	reporter.Report(fcNormalInfo)
	reporter.Report(fcNormalInfo)
	if deletes != 1 ||
		!common.DeepEqualFaultDevInfo(&reporter.nodeInfoCache.NodeInfo, testNormalDevInfo) {
		t.Fatal("missing configmap was not treated as a successful healthy report")
	}
}

func TestConcurrentReportsWaitForSuccessfulDelete(t *testing.T) {
	clientset := fake.NewSimpleClientset()
	client := &kubeclient.ClientK8s{ClientSet: clientset, NodeInfoName: testNodeInfoName}
	reporter := NewConfigMapReporter(client)
	reporter.Report(fcFaultInfo)

	firstDelete := make(chan struct{})
	allowDelete := make(chan struct{})
	deletes := 0
	clientset.PrependReactor("delete", "configmaps", func(k8stesting.Action) (bool, runtime.Object, error) {
		deletes++
		if deletes == 1 {
			close(firstDelete)
			<-allowDelete
		}
		return false, nil, nil
	})
	firstDone := make(chan struct{})
	go func() {
		defer close(firstDone)
		reporter.Report(fcNormalInfo)
	}()
	<-firstDelete
	secondStarted := make(chan struct{})
	secondDone := make(chan struct{})
	go func() {
		close(secondStarted)
		defer close(secondDone)
		reporter.Report(fcNormalInfo)
	}()
	<-secondStarted
	select {
	case <-secondDone:
		close(allowDelete)
		t.Fatal("second report finished while the first delete was blocked")
	case <-time.After(100 * time.Millisecond):
	}
	close(allowDelete)
	<-firstDone
	<-secondDone
	if deletes != 1 {
		t.Fatalf("expected one delete for the same healthy state, got %d", deletes)
	}
}
