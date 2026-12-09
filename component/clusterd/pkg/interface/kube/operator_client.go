// Copyright 2025 Huawei Technologies Co., Ltd.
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

// Package kube a series of kube function
package kube

import (
	"k8s.io/client-go/tools/clientcmd"

	"ascend-common/api/ascend-operator/client/clientset/versioned"
	"ascend-common/common-utils/hwlog"
)

var operatorClient *OperatorClient

// OperatorClient is the client of volcano
type OperatorClient struct {
	ClientSet *versioned.Clientset
}

// InitOperatorClient init operator client
func InitOperatorClient() (*OperatorClient, error) {
	var err error
	if operatorClient == nil || operatorClient.ClientSet == nil {
		operatorClient, err = newOperatorClient()
	}
	return operatorClient, err
}

// GetOperatorClient get operator client
func GetOperatorClient() *OperatorClient {
	return operatorClient
}

// newOperatorClient new operator client
func newOperatorClient() (*OperatorClient, error) {
	clientCfg, err := clientcmd.BuildConfigFromFlags("", "")
	if err != nil {
		hwlog.RunLog.Errorf("build  operator client config err: %v", err)
		return nil, err
	}
	client, err := versioned.NewForConfig(clientCfg)
	if err != nil {
		hwlog.RunLog.Errorf("get operator client err: %v", err)
		return nil, err
	}
	return &OperatorClient{
		ClientSet: client,
	}, nil
}
