/* Copyright 2025 Huawei Technologies Co., Ltd.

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

// Package application for taskd manager application
package application

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/hwlog"
	"taskd/common/constant"
	taskdutils "taskd/common/utils"
	"taskd/framework_backend/manager/infrastructure/storage"
	"taskd/framework_backend/manager/service"
	"taskd/toolkit_backend/net"
	"taskd/toolkit_backend/net/common"
)

const fiveHundred = 500
const hundred = 100
const thousand = 1000
const twoThousand = 2000

// TestMain test main
func TestMain(m *testing.M) {
	if err := setup(); err != nil {
		return
	}
	code := m.Run()
	fmt.Printf("exit_code = %v\n", code)
}

func setup() error {
	return initLog()
}

func initLog() error {
	logConfig := &hwlog.LogConfig{
		OnlyToStdout: true,
	}
	if err := hwlog.InitRunLogger(logConfig, context.Background()); err != nil {
		fmt.Printf("init hwlog failed, %v\n", err)
		return err
	}
	return nil
}

func capturePanic(f func()) error {
	var err error
	defer func() {
		err = nil
		if recovered := recover(); recovered != nil {
			err = errors.New("panic error")
		}
	}()
	f()
	return err
}

// TestNewMsgHandler test new message handler
func TestNewMsgHandler(t *testing.T) {
	convey.Convey("TestNewMsgHandler new msg handler return struct", t, func() {
		mhd := NewMsgHandler(0)
		convey.So(mhd, convey.ShouldResemble, &MsgHandler{
			Sender: &service.MsgSender{
				RequestChan: mhd.Sender.RequestChan,
			},
			Receiver:  &service.MsgReceiver{},
			Processor: &service.MsgProcessor{},
			DataPool: &storage.DataPool{
				Snapshot: &storage.SnapShot{
					AgentInfos: &storage.AgentInfos{
						Agents:    map[string]*storage.AgentInfo{},
						AllStatus: map[string]string{},
						RWMutex:   sync.RWMutex{},
					},
					WorkerInfos: &storage.WorkerInfos{
						Workers:   map[string]*storage.WorkerInfo{},
						AllStatus: map[string]string{},
						RWMutex:   sync.RWMutex{},
					},
					ClusterInfos: &storage.ClusterInfos{
						Clusters:  map[string]*storage.ClusterInfo{},
						AllStatus: map[string]string{},
						RWMutex:   sync.RWMutex{},
					},
					MgrInfos: &storage.MgrInfo{
						Status:  map[string]string{},
						RWMutex: sync.RWMutex{},
					},
				},
				RWMutex: sync.RWMutex{},
			},
			MsgQueue: &storage.MsgQueue{},
		})
	})
}

// TestStartAndInit test msg handler start and grpc init
func TestStartAndInit(t *testing.T) {
	mhd := NewMsgHandler(0)
	convey.Convey("Test Start and init manager grpc success", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), fiveHundred*time.Millisecond)
		defer cancel()
		convey.So(capturePanic(func() { mhd.Start(ctx) }), convey.ShouldBeNil)
	})
	convey.Convey("Test Start and init manager grpc error", t, func() {
		patch := gomonkey.ApplyFuncReturn(net.InitNetwork, &net.NetInstance{}, fmt.Errorf("test error"))
		defer patch.Reset()
		ctx, cancel := context.WithTimeout(context.Background(), fiveHundred*time.Millisecond)
		defer cancel()
		convey.So(capturePanic(func() { mhd.Start(ctx) }), convey.ShouldBeNil)
	})
}

// TestInitManagerGrpc test init manager grpc
func TestInitManagerGrpc(t *testing.T) {
	mhd := NewMsgHandler(0)
	patch := gomonkey.ApplyFuncReturn(os.Getenv, nil)
	defer patch.Reset()
	convey.Convey("Test init manager grpc success", t, func() {
		customLogger := hwlog.SetCustomLogger(hwlog.RunLog)
		mockTool, _ := net.InitNetwork(&common.TaskNetConfig{
			Pos: common.Position{
				Role:        common.MgrRole,
				ServerRank:  "0",
				ProcessRank: "-1",
			},
			ListenAddr: constant.DefaultIP + constant.MgrPort,
		}, customLogger)
		err, tool := mhd.initManagerGrpc()
		convey.So(err, convey.ShouldNotBeNil)
		convey.So(tool, convey.ShouldEqual, mockTool)
	})
	convey.Convey("Test init manager grpc check ip valid failed return error", t, func() {
		patch := gomonkey.ApplyFuncReturn(os.Getenv, constant.LocalProxyEnableOn)
		defer patch.Reset()
		err, tool := mhd.initManagerGrpc()
		convey.So(err, convey.ShouldEqual, errors.New("domain does not match allowed regex"))
		convey.So(tool, convey.ShouldBeNil)
	})
	convey.Convey("Test init manager grpc set custom logger failed return error", t, func() {
		patch := gomonkey.ApplyFuncReturn(os.Getenv, constant.DefaultIP)
		defer patch.Reset()
		mockFunc := gomonkey.ApplyFuncReturn(hwlog.SetCustomLogger, nil)
		defer mockFunc.Reset()
		err, tool := mhd.initManagerGrpc()
		convey.So(err, convey.ShouldEqual, errors.New("manager SetCustomLogger failed"))
		convey.So(tool, convey.ShouldBeNil)
	})
	convey.Convey("Test init manager grpc init net work failed return error", t, func() {
		mockFunc := gomonkey.ApplyFuncReturn(net.InitNetwork, nil, errors.New("init net work failed"))
		defer mockFunc.Reset()
		err, tool := mhd.initManagerGrpc()
		convey.So(err, convey.ShouldEqual, errors.New("init net work failed"))
		convey.So(tool, convey.ShouldBeNil)
	})
}

// TestSendMsgUseGrpc test send grpc msg
func TestSendMsgUseGrpc(t *testing.T) {
	mhd := NewMsgHandler(0)
	testDst := &common.Position{Role: common.WorkerRole}
	convey.Convey("TestSendMsgUseGrpc send grpc msg success", t, func() {
		mhd.SendMsgUseGrpc("test-type", "test-body", testDst)
		req := <-mhd.Sender.RequestChan
		convey.So(req.Uuid, convey.ShouldNotBeNil)
		convey.So(req.MsgType, convey.ShouldEqual, "test-type")
		convey.So(req.MsgBody, convey.ShouldEqual, "test-body")
		convey.So(req.Dst, convey.ShouldEqual, testDst)
	})
}

// TestSendMsgToMgr test manager send msg enqueue
func TestSendMsgToMgr(t *testing.T) {
	convey.Convey("TestSendMsgToMgr manager send msg enqueue success", t, func() {
		mhd := NewMsgHandler(0)
		testSrc := &common.Position{Role: common.WorkerRole}
		oldLength := len(mhd.MsgQueue.Queue)
		mhd.SendMsgToMgr("test-uuid", "test-type", testSrc, storage.MsgBody{})
		convey.So(oldLength+1, convey.ShouldEqual, len(mhd.MsgQueue.Queue))
	})
	convey.Convey("TestSendMsgToMgr manager send msg enqueue fail", t, func() {
		mhd := &MsgHandler{
			Sender: &service.MsgSender{RequestChan: make(chan service.SendGrpcMsg, constant.RequestChanNum)},
			MsgQueue: &storage.MsgQueue{Queue: make([]storage.BaseMessage, constant.MaxMsgQueueLength),
				Mutex: sync.Mutex{}},
		}
		testSrc := &common.Position{Role: common.WorkerRole}
		mhd.SendMsgToMgr("test-uuid", "test-type", testSrc, storage.MsgBody{})
		convey.So(len(mhd.MsgQueue.Queue), convey.ShouldEqual, constant.MaxMsgQueueLength)
	})
}

// TestShardIndexOf test the shard index mapping of message source key
func TestShardIndexOf(t *testing.T) {
	convey.Convey("TestShardIndexOf same key maps to same shard", t, func() {
		key := common.AgentRole + "1"
		expected := shardIndexOf(key, constant.ProcessShardNum)
		for i := 0; i < hundred; i++ {
			convey.So(shardIndexOf(key, constant.ProcessShardNum), convey.ShouldEqual, expected)
		}
	})
	convey.Convey("TestShardIndexOf shard index is within bounds", t, func() {
		for i := 0; i < thousand; i++ {
			idx := shardIndexOf(fmt.Sprintf("Agent%v", i), constant.ProcessShardNum)
			convey.So(idx, convey.ShouldBeGreaterThanOrEqualTo, 0)
			convey.So(idx, convey.ShouldBeLessThan, constant.ProcessShardNum)
		}
	})
	convey.Convey("TestShardIndexOf different keys spread over shards", t, func() {
		distinct := map[int]bool{}
		for i := 0; i < thousand; i++ {
			distinct[shardIndexOf(fmt.Sprintf("Agent%v", i), constant.ProcessShardNum)] = true
		}
		convey.So(len(distinct), convey.ShouldBeGreaterThan, 10)
	})
}

// TestProcessOrderPreserved test messages from the same agent are routed to one shard
// and processed in order, REGISTER must be handled before the agent's following messages,
// otherwise the status message is dropped and the restart time is never reported
func TestProcessOrderPreserved(t *testing.T) {
	convey.Convey("TestProcessOrderPreserved register handled before restart times for each agent", t, func() {
		mhd := NewMsgHandler(0)
		agentPos1 := &common.Position{Role: common.AgentRole, ServerRank: "1", ProcessRank: "-1"}
		agentPos2 := &common.Position{Role: common.AgentRole, ServerRank: "2", ProcessRank: "-1"}
		msgs := []storage.BaseMessage{
			mhd.MsgQueue.NewMsg("uuid-register-1", "DEFAULT", agentPos1, storage.MsgBody{MsgType: constant.REGISTER}),
			mhd.MsgQueue.NewMsg("uuid-status-1", "DEFAULT", agentPos1,
				storage.MsgBody{MsgType: constant.STATUS, Code: constant.RestartTimeCode, Message: "3"}),
			mhd.MsgQueue.NewMsg("uuid-register-2", "DEFAULT", agentPos2, storage.MsgBody{MsgType: constant.REGISTER}),
			mhd.MsgQueue.NewMsg("uuid-status-2", "DEFAULT", agentPos2,
				storage.MsgBody{MsgType: constant.STATUS, Code: constant.RestartTimeCode, Message: "4"}),
		}
		for _, msg := range msgs {
			convey.So(mhd.MsgQueue.Enqueue(msg), convey.ShouldBeNil)
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go mhd.process(ctx)

		waitReport := func(agentName string, expected string) bool {
			deadline := time.Now().Add(time.Second)
			for time.Now().Before(deadline) {
				agentInfo, err := mhd.DataPool.GetAgent(agentName)
				if err == nil {
					if val, ok := agentInfo.GetStatusVal(constant.ReportRestartTime); ok && val == expected {
						return true
					}
				}
				time.Sleep(10 * time.Millisecond)
			}
			return false
		}

		convey.So(waitReport(common.AgentRole+"1", "3"), convey.ShouldBeTrue)
		convey.So(waitReport(common.AgentRole+"2", "4"), convey.ShouldBeTrue)
	})
}

// TestReceiveOrderPreserved test the single receive goroutine keeps the enqueue order
// of messages from the same agent, REGISTER must be processed before its following
// STATUS message, covering the receive path which TestProcessOrderPreserved does not
func TestReceiveOrderPreserved(t *testing.T) {
	convey.Convey("TestReceiveOrderPreserved register handled before restart times via receive path", t, func() {
		mhd := NewMsgHandler(0)
		agentPos := &common.Position{Role: common.AgentRole, ServerRank: "7", ProcessRank: "-1"}
		script := make(chan *common.Message, 2)
		script <- &common.Message{
			Uuid:    "uuid-register-7",
			BizType: "DEFAULT",
			Src:     agentPos,
			Body:    taskdutils.ObjToString(storage.MsgBody{MsgType: constant.REGISTER}),
		}
		script <- &common.Message{
			Uuid:    "uuid-status-7",
			BizType: "DEFAULT",
			Src:     agentPos,
			Body:    taskdutils.ObjToString(storage.MsgBody{MsgType: constant.STATUS, Code: constant.RestartTimeCode, Message: "5"}),
		}
		quit := make(chan struct{})
		patch := gomonkey.ApplyMethod(reflect.TypeOf(&net.NetInstance{}), "ReceiveMessage",
			func(_ *net.NetInstance) *common.Message {
				select {
				case msg := <-script:
					return msg
				case <-quit:
					return nil
				}
			})
		defer patch.Reset()
		defer close(quit)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go mhd.receiver(&net.NetInstance{}, ctx)
		go mhd.process(ctx)

		deadline := time.Now().Add(time.Second)
		reported := false
		for time.Now().Before(deadline) {
			agentInfo, err := mhd.DataPool.GetAgent(common.AgentRole + "7")
			if err == nil {
				if val, ok := agentInfo.GetStatusVal(constant.ReportRestartTime); ok && val == "5" {
					reported = true
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
		}
		convey.So(reported, convey.ShouldBeTrue)
	})
}

// TestProcessShardNoDrop test burst messages are not dropped: the global message queue
// keeps its own backpressure capacity, a burst from one source must not prevent the
// messages of other sources from being enqueued and processed
func TestProcessShardNoDrop(t *testing.T) {
	convey.Convey("TestProcessShardNoDrop burst messages from different sources are all processed", t, func() {
		mhd := NewMsgHandler(0)
		agentPos1 := &common.Position{Role: common.AgentRole, ServerRank: "1", ProcessRank: "-1"}
		agentPos2 := &common.Position{Role: common.AgentRole, ServerRank: "2", ProcessRank: "-1"}
		convey.So(mhd.MsgQueue.Enqueue(mhd.MsgQueue.NewMsg("uuid-register-1", "DEFAULT", agentPos1,
			storage.MsgBody{MsgType: constant.REGISTER})), convey.ShouldBeNil)
		// burst filler messages, unknown status code so that no grpc response is triggered
		for i := 0; i < twoThousand; i++ {
			convey.So(mhd.MsgQueue.Enqueue(mhd.MsgQueue.NewMsg(fmt.Sprintf("uuid-burst-%v", i), "DEFAULT", agentPos1,
				storage.MsgBody{MsgType: constant.STATUS, Code: constant.RestartTimeCode + thousand})), convey.ShouldBeNil)
		}
		convey.So(mhd.MsgQueue.Enqueue(mhd.MsgQueue.NewMsg("uuid-register-2", "DEFAULT", agentPos2,
			storage.MsgBody{MsgType: constant.REGISTER})), convey.ShouldBeNil)
		convey.So(mhd.MsgQueue.Enqueue(mhd.MsgQueue.NewMsg("uuid-status-2", "DEFAULT", agentPos2,
			storage.MsgBody{MsgType: constant.STATUS, Code: constant.RestartTimeCode, Message: "6"})), convey.ShouldBeNil)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go mhd.process(ctx)

		deadline := time.Now().Add(3 * time.Second)
		registered1 := false
		reported2 := false
		for time.Now().Before(deadline) {
			if _, err := mhd.DataPool.GetAgent(common.AgentRole + "1"); err == nil {
				registered1 = true
			}
			if agentInfo2, err := mhd.DataPool.GetAgent(common.AgentRole + "2"); err == nil {
				if val, ok := agentInfo2.GetStatusVal(constant.ReportRestartTime); ok && val == "6" {
					reported2 = true
				}
			}
			if registered1 && reported2 {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		convey.So(registered1, convey.ShouldBeTrue)
		convey.So(reported2, convey.ShouldBeTrue)
	})
}
