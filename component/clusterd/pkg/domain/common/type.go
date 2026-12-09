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

// Package common is grpc common types and functions
package common

import (
	"clusterd/pkg/interface/grpc/recover"
)

// SignalRetrySender have a method send
type SignalRetrySender interface {
	Send(signal *pb.ProcessManageSignal) error
}

// TaskResetInfo record task reset device information
type TaskResetInfo struct {
	RankList            []*TaskDevInfo
	UpdateTime          int64
	RetryTime           int
	FaultFlushing       bool
	GracefulExit        int
	RestartFaultProcess bool
}

// TaskDevInfo is the device info of a task
type TaskDevInfo struct {
	RankId int
	DevFaultInfo
}

// DevFaultInfo is the fault info of device
type DevFaultInfo struct {
	LogicId       int32
	Status        string
	Policy        string
	InitialPolicy string
	ErrorCode     []int64
	ErrorCodeHex  string
}

// RecoverConfig is config for recover service
type RecoverConfig struct {
	ProcessRecoverEnable  bool
	MindXConfigStrategies []string
	PlatFormMode          bool
	SubHealthyStrategy    string
	GraceExit             bool
	HotSwitch             bool
}

// JobBaseInfo job base info
type JobBaseInfo struct {
	JobId     string
	JobName   string
	PgName    string
	Namespace string
	Framework string
	RecoverConfig
}

// RecoverResult recover result
type RecoverResult struct {
	Strategy       string
	Code           RespCode
	RecoverSuccess bool
	IsolateRankIds []string
}

// StressTestParam node -> rank -> ops
type StressTestParam map[string]map[string][]int64
