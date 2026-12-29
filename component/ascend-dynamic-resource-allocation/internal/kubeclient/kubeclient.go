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

// Package kubeclient provides the k8s client used by the DRA driver for node
// operations, such as writing the component version annotation.
package kubeclient

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	coreclientset "k8s.io/client-go/kubernetes"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	patchType "k8s.io/apimachinery/pkg/types"

	"ascend-common/common-utils/hwlog"
	ver "ascend-common/common-utils/version"
	"ascend-common/devmanager/common"
	draFlags "ascend-dynamic-resource-allocation/internal/flags"
)

// retryTime is the retry count for patching annotations onto the node.
const retryTime = 3

// ClientK8s wraps the core k8s clientset with the node name and implements
// the ver.AnnotationAdder interface for node annotation operations.
type ClientK8s struct {
	ClientSet coreclientset.Interface
	NodeName  string
}

// NewCoreClient creates a core Kubernetes client from the shared configuration.
func NewCoreClient(config *draFlags.KubeClientConfig) (coreclientset.Interface, error) {
	if config == nil {
		return nil, errors.New("Kubernetes client config is required")
	}
	clientSets, err := config.NewClientSets()
	if err != nil {
		return nil, err
	}
	return clientSets.Core, nil
}

// NewClientK8s builds a ClientK8s from the kube client config and node name.
func NewClientK8s(config *draFlags.KubeClientConfig, nodeName string) (*ClientK8s, error) {
	clientSets, err := config.NewClientSets()
	if err != nil {
		return nil, err
	}
	return &ClientK8s{ClientSet: clientSets.Core, NodeName: nodeName}, nil
}

// annotationPatch builds one RFC 6902 JSON Patch operation for the given
// annotation key and value; the '/' inside the key is escaped per the JSON
// Pointer syntax.
func annotationPatch(key, value string) ([]byte, error) {
	escapedKey := strings.ReplaceAll(key, "~", "~0")
	escapedKey = strings.ReplaceAll(escapedKey, "/", "~1")
	patchMap := map[string]string{
		"op":    common.AddOP,
		"path":  common.PathForAnnotations + escapedKey,
		"value": value,
	}
	data, err := json.Marshal([]interface{}{patchMap})
	if err != nil {
		hwlog.RunLog.Errorf("marshal annotation patch failed, err is %v", err)
		return nil, err
	}
	return data, nil
}

// AddOrPatch adds or replaces the annotation on the node with retries.
// The JSON Patch "add" operation is add-or-replace for an object member:
// a missing annotation key is created, an existing key is overwritten.
func (c *ClientK8s) AddOrPatch(key, value string) error {
	data, err := annotationPatch(key, value)
	if err != nil {
		return err
	}
	for i := 0; i < retryTime; i++ {
		_, err = c.ClientSet.CoreV1().Nodes().Patch(context.TODO(), c.NodeName,
			patchType.JSONPatchType, data, metav1.PatchOptions{})
		if err != nil {
			hwlog.RunLog.Errorf("patch node annotation %s failed, err is %v", key, err)
			time.Sleep(time.Second)
			continue
		}
		break
	}
	return err
}

// AddAnnotation adds the annotation onto the node; the version reporter
// (ver.AnnotationAdder) writes through this method.
func (c *ClientK8s) AddAnnotation(key, value string) error {
	return c.AddOrPatch(key, value)
}

// ReportVersion reports the component version to the node annotation
// (huawei.com/<componentName>.version) for version query and ClusterD aggregation.
func (c *ClientK8s) ReportVersion(info ver.Info, componentName string) error {
	return ver.ReportVersionToNodeAnnotation(c, info, componentName)
}
