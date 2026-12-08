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

// Package api structs for public fault
package api

// PubFaultInfo struct for public fault input
type PubFaultInfo struct {
	Id        string  `json:"id"`
	TimeStamp int64   `json:"timestamp"`
	Version   string  `json:"version"`
	Resource  string  `json:"resource"`
	Faults    []Fault `json:"faults"`
}

// Fault public fault cm item Fault
type Fault struct {
	FaultId       string            `json:"faultId"`
	FaultType     string            `json:"faultType"`
	FaultCode     string            `json:"faultCode"`
	FaultTime     int64             `json:"faultTime"`
	Assertion     string            `json:"assertion"`
	FaultLocation map[string]string `json:"faultLocation"`
	Influence     []Influence       `json:"influence"`
	Description   string            `json:"description"`
}

// Influence public fault cm item Influence
type Influence struct {
	NodeName  string  `json:"nodeName"`
	NodeSN    string  `json:"nodeSN"`
	DeviceIds []int32 `json:"deviceIds"`
}
