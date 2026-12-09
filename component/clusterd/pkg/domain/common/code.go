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

// RespCode response code for grpc fault service
type RespCode int32

const (
	// OK is success
	OK RespCode = 0
	// SuccessCode when query is fine
	SuccessCode RespCode = 200
	// ExitIsolateRanksCode stands need to notify isolate ranks to exit
	ExitIsolateRanksCode RespCode = 201

	/*
		4xx is client error which is not retryable
	*/

	// UnRegistry jobId unregistered
	UnRegistry RespCode = 400
	// OrderMix state machine rules not support
	OrderMix RespCode = 401
	// JobNotExist jobId not exist
	JobNotExist RespCode = 402
	// ProcessRecoverEnableOff not open the switch of process-recover-enable
	ProcessRecoverEnableOff RespCode = 403
	// ProcessNotReady process not ready
	ProcessNotReady = 404
	// RecoverableRetryError error can up to recover strategy
	RecoverableRetryError = 405
	// UnRecoverableRetryError error can not up to recover strategy
	UnRecoverableRetryError = 406
	// DumpError dump error
	DumpError = 407
	// UnInit not init
	UnInit = 408
	// InvalidReqParam invalid request parameters
	InvalidReqParam = 409
	// InvalidReqRate invalid request rate
	InvalidReqRate = 410
	// OMIsRunning om is running
	OMIsRunning RespCode = 411
	// OMParamInvalid param is invalid
	OMParamInvalid RespCode = 413
	// UnRecoverTrainError unrecoverable training errors
	UnRecoverTrainError = 499
	// RateLimitedCode limit rate
	RateLimitedCode = 429
	// ClientError common client error
	ClientError RespCode = 499

	/*
		5xx is server inner error which is retryable
	*/

	// OutOfMaxServeJobs out of max serve jobs number
	OutOfMaxServeJobs RespCode = 500
	// OperateConfigMapError operate config map error
	OperateConfigMapError RespCode = 501
	// OperatePodGroupError opearate pod group error
	OperatePodGroupError RespCode = 502
	// ScheduleTimeout job/pod schedule timeout
	ScheduleTimeout RespCode = 503
	// SignalQueueBusy signal queue busy
	SignalQueueBusy RespCode = 504
	// EventQueueBusy event queue busy
	EventQueueBusy RespCode = 505
	// ControllerEventCancel controller event cancel
	ControllerEventCancel RespCode = 506
	// WaitReportTimeout wait client report timeout
	WaitReportTimeout RespCode = 507
	// WaitPlatStrategyTimeout wait plat strategy error
	WaitPlatStrategyTimeout RespCode = 508
	// WriteConfirmFaultOrWaitPlatResultFault write confirm fault and wait result fault
	WriteConfirmFaultOrWaitPlatResultFault RespCode = 509
	// HCCLRoutingConvergenceFail wait client report timeout
	HCCLRoutingConvergenceFail RespCode = 510
	// ServerInnerError server common error
	ServerInnerError RespCode = 599
)
