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

// Package om a series of service function
package om

import (
	"strconv"
	"strings"
	"time"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/interface/grpc/recover"
	"taskd/common/constant"
	"taskd/common/utils"
	"taskd/framework_backend/manager/infrastructure"
	"taskd/framework_backend/manager/infrastructure/storage"
	"taskd/toolkit_backend/net/common"
)

// StressTestPlugin StressTest Plugin
type StressTestPlugin struct {
	pullMsg      []infrastructure.Msg
	workerStatus map[string]*pb.StressTestRankResult
	heartbeat    map[string]heartbeatInfo
	rankOpMap    map[string]*pb.StressOpList
	uuid         string
	jobID        string
	timer        *time.Timer
}

type heartbeatInfo struct {
	heartbeat int64
	dropTime  int64
}

const maxHeartbeatInterval = 30

// Name get pluginName
func (o *StressTestPlugin) Name() string {
	return constant.OMStressTestPluginName
}

// Predicate return the stream request
func (o *StressTestPlugin) Predicate(shot storage.SnapShot) (infrastructure.PredicateResult, error) {
	clusterInfo, ok := shot.ClusterInfos.Clusters[constant.ClusterDRank]
	if !ok {
		return infrastructure.PredicateResult{PluginName: o.Name(), CandidateStatus: constant.UnselectStatus, PredicateStream: nil}, nil
	}
	jobID := clusterInfo.Command[constant.StressTestJobID]
	rankOps := clusterInfo.Command[constant.StressTestRankOPStr]
	uuid := clusterInfo.Command[constant.StressTestUUID]
	if jobID == "" || rankOps == "" || uuid == "" {
		return infrastructure.PredicateResult{PluginName: o.Name(), CandidateStatus: constant.UnselectStatus, PredicateStream: nil}, nil
	}

	// stressing
	if uuid == o.uuid && len(o.workerStatus) != 0 {
		o.updateWorkerStatus(shot)
		return infrastructure.PredicateResult{
			PluginName: o.Name(), CandidateStatus: constant.CandidateStatus, PredicateStream: map[string]string{
				constant.OMStressTestStreamName: ""}}, nil
	}
	// accept new stress
	if uuid != o.uuid {
		o.initPluginStatus(shot)
		return infrastructure.PredicateResult{
			PluginName: o.Name(), CandidateStatus: constant.CandidateStatus, PredicateStream: map[string]string{
				constant.OMStressTestStreamName: ""}}, nil
	}
	// waiting new stress nic
	return infrastructure.PredicateResult{
		PluginName: o.Name(), CandidateStatus: constant.UnselectStatus, PredicateStream: nil}, nil
}

// Release give up token in a stream
func (o *StressTestPlugin) Release() error {
	return nil
}

// Handle business process
func (o *StressTestPlugin) Handle() (infrastructure.HandleResult, error) {
	if len(o.workerStatus) == 0 {
		hwlog.RunLog.Error("worker status is empty")
		o.replyToClusterDMsg(o.workerStatus)
		o.resetPluginStatus()
		return infrastructure.HandleResult{Stage: constant.HandleStageFinal}, nil
	}
	num := 0
	for workerName, result := range o.workerStatus {
		if result != nil && result.RankResult != nil && len(result.RankResult) != 0 {
			num += 1
			hwlog.RunLog.Debugf("rank %s stress test finish", workerName)
		}
	}
	if num == len(o.workerStatus) {
		hwlog.RunLog.Infof("all stress test finish: %v", o.workerStatus)
		o.replyToClusterDMsg(o.workerStatus)
		o.resetPluginStatus()
		return infrastructure.HandleResult{Stage: constant.HandleStageFinal}, nil
	}
	return infrastructure.HandleResult{Stage: constant.HandleStageProcess}, nil
}

func (o *StressTestPlugin) replyToClusterDMsg(result map[string]*pb.StressTestRankResult) {
	resStr := utils.ObjToString(&pb.StressTestResult{StressResult: result, JobId: o.jobID})
	o.pullMsg = append(o.pullMsg, infrastructure.Msg{
		Receiver: []string{common.MgrRole},
		Body: storage.MsgBody{
			MsgType: constant.Action,
			Code:    constant.ReplyToClusterDCode,
			Extension: map[string]string{
				constant.StressTestResultStr: resStr,
			},
		},
	})
}

// PullMsg return Msg
func (o *StressTestPlugin) PullMsg() ([]infrastructure.Msg, error) {
	res := o.pullMsg
	o.pullMsg = make([]infrastructure.Msg, 0)
	return res, nil
}

// NewOmStressTestPlugin return New stressTestPlugin
func NewOmStressTestPlugin() infrastructure.ManagerPlugin {
	plugin := &StressTestPlugin{
		pullMsg:      make([]infrastructure.Msg, 0),
		uuid:         "",
		jobID:        "",
		workerStatus: make(map[string]*pb.StressTestRankResult),
		heartbeat:    make(map[string]heartbeatInfo),
		rankOpMap:    make(map[string]*pb.StressOpList),
	}
	return plugin
}

func (o *StressTestPlugin) getWorkerName() []string {
	names := make([]string, 0, len(o.workerStatus))
	for name, _ := range o.workerStatus {
		names = append(names, common.WorkerRole+name)
	}
	return names
}

func (o *StressTestPlugin) handleWorkerHeartbeat(name string, info *storage.WorkerInfo) bool {
	hwlog.RunLog.Debugf("name: worker:%s  o.heartbeat[name]: %v, info:%v", name, o.heartbeat[name], info.HeartBeat)
	heartbeat := o.heartbeat[name]
	if info.HeartBeat.Unix() != heartbeat.heartbeat {
		heartbeat.heartbeat = info.HeartBeat.Unix()
		heartbeat.dropTime = 0
		o.heartbeat[name] = heartbeat
		return true
	}
	if info.Status[constant.StressTest] != "" {
		return true
	}
	heartbeat.dropTime += 1
	o.heartbeat[name] = heartbeat
	if heartbeat.dropTime+1 > maxHeartbeatInterval {
		hwlog.RunLog.Errorf("worker %s heartbeat timeout, last heartbeat time: %d", name, heartbeat)
		o.workerStatus[name] = &pb.StressTestRankResult{RankResult: map[string]*pb.StressTestOpResult{}}
		for _, op := range o.rankOpMap[name].Ops {
			o.workerStatus[name].RankResult[strconv.Itoa(int(op))] = &pb.StressTestOpResult{
				Code:   constant.StressTestTimeout,
				Result: "worker heartbeat timeout",
			}
		}
	}
	return false
}

func (o *StressTestPlugin) updateWorkerStatus(shot storage.SnapShot) {
	for name, info := range shot.WorkerInfos.Workers {
		name = strings.TrimPrefix(name, common.WorkerRole)
		if st, ok := o.workerStatus[name]; !ok || len(st.RankResult) != 0 {
			continue
		}
		if !o.handleWorkerHeartbeat(name, info) {
			continue
		}
		if info.Status[constant.StressTestUUID] != o.uuid {
			continue
		}
		rankResultStr := info.Status[constant.StressTest]
		if rankResultStr == "" {
			continue
		}
		rankResult, err := utils.StringToObj[*pb.StressTestRankResult](rankResultStr)
		if err != nil {
			hwlog.RunLog.Errorf("failed to unmarshal err: %v, rankResultStr: %s", err, rankResultStr)
			continue
		}
		o.workerStatus[name] = rankResult
	}
	hwlog.RunLog.Debugf("update worker status: %v, worker heartbeat: %v", o.workerStatus, o.heartbeat)
}

func (o *StressTestPlugin) resetPluginStatus() {
	o.workerStatus = make(map[string]*pb.StressTestRankResult)
	o.heartbeat = make(map[string]heartbeatInfo)
	o.rankOpMap = make(map[string]*pb.StressOpList)
	if o.timer != nil {
		o.timer.Stop()
	}
	o.timer = nil

}

func (o *StressTestPlugin) initPluginStatus(shot storage.SnapShot) {
	clusterInfo := shot.ClusterInfos.Clusters[constant.ClusterDRank]
	rankOps := clusterInfo.Command[constant.StressTestRankOPStr]
	rankOpMap, err := utils.StringToObj[map[string]*pb.StressOpList](rankOps)
	if err != nil {
		o.replyToClusterDMsg(o.workerStatus)
		hwlog.RunLog.Errorf("failed to unmarshal err: %v", err)
		return
	}
	o.rankOpMap = rankOpMap
	for rank, _ := range o.rankOpMap {
		o.workerStatus[rank] = &pb.StressTestRankResult{}
		o.heartbeat[rank] = heartbeatInfo{heartbeat: 0, dropTime: 0}
	}
	o.uuid = clusterInfo.Command[constant.StressTestUUID]
	o.jobID = clusterInfo.Command[constant.StressTestJobID]
	o.pullMsg = append(o.pullMsg, infrastructure.Msg{
		Receiver: o.getWorkerName(),
		Body: storage.MsgBody{
			MsgType: constant.Action,
			Code:    constant.StressTestCode,
			Extension: map[string]string{
				constant.StressTestRankOPStr: clusterInfo.Command[constant.StressTestRankOPStr],
				constant.StressTestUUID:      clusterInfo.Command[constant.StressTestUUID],
			},
		},
	})
	if o.timer != nil {
		o.timer.Stop()
	}
	o.timer = time.AfterFunc(stressTestTimeout*time.Minute, func() {
		hwlog.RunLog.Warn("wait stress test timeout, reset plugin status")
		for workerName, result := range o.workerStatus {
			if len(result.RankResult) != 0 {
				continue
			}
			for _, op := range o.rankOpMap[workerName].Ops {
				o.workerStatus[workerName].RankResult[strconv.Itoa(int(op))] = &pb.StressTestOpResult{
					Code:   constant.StressTestTimeout,
					Result: "worker heartbeat timeout",
				}
			}
		}
		o.replyToClusterDMsg(o.workerStatus)
		o.resetPluginStatus()
	})
	hwlog.RunLog.Infof("recv new option, workerstate: %v, jobID: %v, uuid:%v", o.workerStatus, o.jobID, o.uuid)
	hwlog.RunLog.Infof("Stress test PullMsg: %s", utils.ObjToString(o.pullMsg))
}
