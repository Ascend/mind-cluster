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

// state name of state MachineState
const (
	// InitState init state
	InitState = "INIT"

	// NotifyWaitFaultFlushingState wait notify agent wait fault flushing
	NotifyWaitFaultFlushingState = "NotifyWaitFaultFlushingState"

	// NotifyStopTrainState notify process controller stop train
	NotifyStopTrainState = "NotifyStopTrainState"

	// WaitReportStopCompleteState wait report stop complete
	WaitReportStopCompleteState = "WaitReportStopCompleteState"

	// WaitFaultFlushFinishedState wait fault flush finished
	WaitFaultFlushFinishedState = "WaitFaultFlushFinishedState"

	// NotifyGlobalFaultState notify fault flush finished
	NotifyGlobalFaultState = "NotifyGlobalFaultState"

	// WaitReportRecoverStrategyState wait agent report supported recover strategies
	WaitReportRecoverStrategyState = "WaitReportRecoverStrategyState"

	// NotifyDecidedStrategyState notify process controller use decided strategy recover training
	NotifyDecidedStrategyState = "NotifyDecidedStrategyState"

	// WaitReportStepRetryStatusState wait report step retry recover result
	WaitReportStepRetryStatusState = "WaitReportStepRetryStatusState"

	// WaitReportProcessRecoverStatusState wait report online process recover result
	WaitReportProcessRecoverStatusState = "WaitReportProcessRecoverStatusState"

	// WaitReportDumpStatusState wait report check point save status
	WaitReportDumpStatusState = "WaitReportDumpStatusState"

	// WaitProcessRestartResultState wait process restart result
	WaitProcessRestartResultState = "WaitProcessRestartResultState"

	// FaultClearState clear reset configmap fault list
	FaultClearState = "FaultClearState"

	// FaultRetryState fault retry for volcano
	FaultRetryState = "FaultRetryState"

	// CheckRecoverResultState write recover result
	CheckRecoverResultState = "CheckRecoverResultState"

	// ListenScheduleResultState check schedule result
	ListenScheduleResultState = "ListenScheduleResultState"

	// NotifyRestartAllProcessState notify restart all process
	NotifyRestartAllProcessState = "NotifyRestartAllProcessState"

	// WaitRestartAllProcessState notify restart all process
	WaitRestartAllProcessState = "WaitRestartAllProcessState"

	// NotifyKillJobState send kill job signal to agent for job reschedule
	NotifyKillJobState = "NotifyKillJobState"

	// KillPodForUnrecoverableRetryState KillPodForUnrecoverableRetryError kill pod for unrecoverable retry error
	KillPodForUnrecoverableRetryState = "KillPodForUnrecoverableRetryState"

	// KillPodForChooseStrategyAgainState kill pod for choose strategy again
	KillPodForChooseStrategyAgainState = "KillPodForChooseStrategyAgainState"

	// NotifyDumpState notify dump
	NotifyDumpState = "NotifyDumpState"

	// WaitContinueTrainState wait report continue train state
	WaitContinueTrainState = "WaitContinueTrainState"

	// NotifySwitchNicState notify switch nic
	NotifySwitchNicState = "NotifySwitchNicState"

	// NotifyStressTestState notify stress test
	NotifyStressTestState = "NotifyStressTestState"

	// WaitSwitchNicFinishedState wait switch nic finished
	WaitSwitchNicFinishedState = "WaitSwitchNicFinishedState"

	// WaitStressTestFinishedState wait stress test finished
	WaitStressTestFinishedState = "WaitStressTestFinishedState"

	// NotifyPauseTrainState notify process controller stop train
	NotifyPauseTrainState = "NotifyPauseTrainState"

	// WaitReportPauseCompleteState wait report stop complete
	WaitReportPauseCompleteState = "WaitReportPauseCompleteState"

	// NotifyContinueTrainState notify process continue train
	NotifyContinueTrainState = "NotifyContinueTrainState"

	// NotifyScaleInStrategyState notify scale-in strategy
	NotifyScaleInStrategyState = "NotifyScaleInStrategyState"

	// WaitReportScaleInIsolateRanksState wait report scale-in isolate ranks status
	WaitReportScaleInIsolateRanksState = "WaitReportScaleInIsolateRanksState"
	// CheckReportScaleInIsolateRanksState check report scale-in isolate ranks status
	CheckReportScaleInIsolateRanksState = "CheckReportScaleInIsolateRanksState"
	// WaitReportScaleInStatusState wait report scale-in strategy status
	WaitReportScaleInStatusState = "WaitReportScaleInStatusState"
	// WaitReportScaleOutStatusState wait report scale-out strategy status
	WaitReportScaleOutStatusState = "WaitReportScaleOutStatusState"

	// ScaleInRunningState scale-in running state
	ScaleInRunningState = "ScaleRunningState"

	// NotifyPrepareHotSwitchState notify process controller prepare hot switch
	NotifyPrepareHotSwitchState = "notifyPrepareHotSwitchState"
	// WaitNewPodState wait new pod ready
	WaitNewPodState = "WaitNewPodState"
	// WaitNotifyPodFailedResultState wait notify pod failed result
	WaitNotifyPodFailedResultState = "WaitNotifyPodFailedResultState"
	// WaitNotifyPodRunningResultState wait notify pod running result
	WaitNotifyPodRunningResultState = "WaitNotifyPodRunningResultState"
	// WaitReportPauseResultState waits for the pause operation result report
	WaitReportPauseResultState = "WaitReportPauseResultState"
	// WaitOldPodDeletedState waits for the old Pod to be deleted
	WaitOldPodDeletedState = "WaitOldPodDeletedState"
	// WaitNotifyRestartTrainResultState waits for restart training notification result
	WaitNotifyRestartTrainResultState = "WaitNotifyRestartTrainResultState"
	// NotifyStopJobState notifies to stop the job
	NotifyStopJobState = "NotifyStopJobState"
	// WaitReportRestartTrainResultState waits for restart training result report
	WaitReportRestartTrainResultState = "WaitReportRestartTrainResultState"
)
