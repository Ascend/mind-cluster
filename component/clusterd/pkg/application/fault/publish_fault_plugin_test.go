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

// Package fault a series of controller test function
package fault

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"

	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/custom"
	"clusterd/pkg/domain/job"
	"clusterd/pkg/interface/grpc/fault"
)

const (
	fakeJobID1 = "fakeJobId1"
	fakeJobID2 = "fakeJobId2"
	fakeJobID3 = "fakeJobId3"
	fakeJobID4 = "fakeJobId4"
	fakeRole1  = "fakeRole1"
)

func getMockFaultDeviceListForTest() []constant.FaultDevice {
	return []constant.FaultDevice{
		{ServerName: "node1", ServerId: "1", HostIp: "1", DeviceId: "0", FaultLevel: constant.SeparateNPU,
			DeviceType: constant.FaultTypeNPU},
		{ServerName: "node1", ServerId: "1", HostIp: "1", DeviceId: "1", FaultLevel: constant.RestartNPU,
			DeviceType: constant.FaultTypeNPU},
		{ServerName: "node1", ServerId: "1", HostIp: "1", DeviceId: "2", FaultLevel: constant.SubHealthFault,
			DeviceType: constant.FaultTypeNPU},
		{ServerName: "node1", ServerId: "1", HostIp: "1", DeviceId: "3", FaultLevel: constant.NotHandleFault,
			DeviceType: constant.FaultTypeNPU},
		{ServerName: "node0", ServerId: "0", HostIp: "0", DeviceId: "0", FaultLevel: constant.SeparateNPU,
			DeviceType: constant.FaultTypeSwitch},
		{ServerName: "node2", ServerId: "2", HostIp: "2", DeviceId: "0", FaultLevel: constant.SubHealthFault,
			DeviceType: constant.FaultTypeNPU},
		{ServerName: "node3", ServerId: "3", HostIp: "3", DeviceId: "0", FaultLevel: constant.NotHandleFault,
			DeviceType: constant.FaultTypeNPU},
	}
}

func getMockFaultMsgForTest() *fault.FaultMsgSignal {
	return &fault.FaultMsgSignal{
		JobId:      fakeJobID1,
		SignalType: constant.SignalTypeFault,
		NodeFaultInfo: []*fault.NodeFaultInfo{
			{
				NodeName:   "node0",
				NodeIP:     "0",
				FaultLevel: constant.UnHealthyState,
				FaultDevice: []*fault.DeviceFaultInfo{
					{DeviceId: "0", DeviceType: constant.FaultTypeSwitch, FaultLevel: constant.UnHealthyState},
				},
			},
			{
				NodeName:   "node1",
				NodeIP:     "1",
				FaultLevel: constant.UnHealthyState,
				FaultDevice: []*fault.DeviceFaultInfo{
					{DeviceId: "0", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.UnHealthyState},
					{DeviceId: "1", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.UnHealthyState},
					{DeviceId: "2", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.SubHealthyState},
					{DeviceId: "3", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.HealthyState},
				},
			},
			{
				NodeName:   "node2",
				NodeIP:     "2",
				FaultLevel: constant.SubHealthyState,
				FaultDevice: []*fault.DeviceFaultInfo{
					{DeviceId: "0", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.SubHealthyState},
				},
			},
			{
				NodeName:   "node3",
				NodeIP:     "3",
				FaultLevel: constant.HealthyState,
				FaultDevice: []*fault.DeviceFaultInfo{
					{DeviceId: "0", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.HealthyState},
				},
			},
		},
	}
}

// TestFaultDeviceToSortedFaultMsgSignal for test faultDeviceToSortedFaultMsgSignal
func TestFaultDeviceToSortedFaultMsgSignal(t *testing.T) {
	normalMsg := &fault.FaultMsgSignal{
		JobId:      fakeJobID1,
		SignalType: constant.SignalTypeNormal,
	}
	faultMsgWithFaultInfo := &fault.FaultMsgSignal{
		JobId:      fakeJobID1,
		SignalType: constant.SignalTypeFault,
		NodeFaultInfo: []*fault.NodeFaultInfo{
			{
				NodeName:   "node3",
				NodeIP:     "3",
				FaultLevel: constant.HealthyState,
				FaultDevice: []*fault.DeviceFaultInfo{
					{DeviceId: "0", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.HealthyState},
				},
			},
		},
	}
	convey.Convey("faultList is empty, should convert to normal msg", t, func() {
		msg := faultDeviceToSortedFaultMsgSignal(fakeJobID1, nil)
		msg.Uuid = ""
		convey.So(msg, convey.ShouldResemble, normalMsg)
	})
	convey.Convey("faultList includes not only L1 faults , should convert to fault msg", t, func() {
		msg := faultDeviceToSortedFaultMsgSignal(fakeJobID1, getMockFaultDeviceListForTest())
		msg.Uuid = ""
		convey.So(msg, convey.ShouldResemble, getMockFaultMsgForTest())
	})
	convey.Convey("faultList includes only L1 faults, should convert to fault msg", t, func() {
		faultDevice := []constant.FaultDevice{{ServerName: "node3", ServerId: "3", HostIp: "3", DeviceId: "0",
			FaultLevel: constant.NotHandleFault, DeviceType: constant.FaultTypeNPU}}
		msg := faultDeviceToSortedFaultMsgSignal(fakeJobID1, faultDevice)
		msg.Uuid = ""
		convey.So(msg, convey.ShouldResemble, faultMsgWithFaultInfo)
	})
	convey.Convey("faultList includes only L1 faults, nodeInfo is nil,"+
		"should convert to normal msg", t, func() {
		patch := gomonkey.ApplyFuncReturn(getNodeFaultInfo, nil)
		defer patch.Reset()
		faultDevice := []constant.FaultDevice{{ServerName: "node3", ServerId: "3", HostIp: "3", DeviceId: "0",
			FaultLevel: constant.NotHandleFault, DeviceType: constant.FaultTypeNPU}}
		msg := faultDeviceToSortedFaultMsgSignal(fakeJobID1, faultDevice)
		msg.Uuid = ""
		convey.So(msg, convey.ShouldResemble, normalMsg)
	})
}

func getMockFaultDeviceListForTest1() []constant.FaultDevice {
	return []constant.FaultDevice{
		{ServerName: "node1", ServerId: "1", DeviceId: "0", FaultLevel: constant.SeparateNPU,
			DeviceType: constant.FaultTypeNPU},
	}
}

func getMockFaultDeviceListForTest2() []constant.FaultDevice {
	return []constant.FaultDevice{
		{ServerName: "node2", ServerId: "1", DeviceId: "0", FaultLevel: constant.SeparateNPU,
			DeviceType: constant.FaultTypeNPU},
	}
}

func getMockFaultMsgForTest1() *fault.FaultMsgSignal {
	return &fault.FaultMsgSignal{
		JobId:      fakeJobID1,
		SignalType: constant.SignalTypeFault,
		NodeFaultInfo: []*fault.NodeFaultInfo{{
			NodeName:   "node1",
			NodeIP:     "1",
			FaultLevel: constant.UnHealthyState,
			FaultDevice: []*fault.DeviceFaultInfo{
				{DeviceId: "0", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.UnHealthyState},
			}}}}
}

func getMockFaultMsgForTest2() *fault.FaultMsgSignal {
	return &fault.FaultMsgSignal{
		JobId:      fakeJobID1,
		SignalType: constant.SignalTypeFault,
		NodeFaultInfo: []*fault.NodeFaultInfo{
			{
				NodeName:   "node1",
				NodeIP:     "1",
				FaultLevel: constant.UnHealthyState,
				FaultDevice: []*fault.DeviceFaultInfo{
					{DeviceId: "0", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.UnHealthyState},
				},
			},
			{
				NodeName:   "node2",
				NodeIP:     "1",
				FaultLevel: constant.UnHealthyState,
				FaultDevice: []*fault.DeviceFaultInfo{
					{DeviceId: "0", DeviceType: constant.FaultTypeNPU, FaultLevel: constant.UnHealthyState},
				},
			},
		}}
}

// TestCheckPublishFault for test checkPublishFault
func TestCheckPublishFault(t *testing.T) {
	patch := gomonkey.ApplyFuncReturn(job.GetJobCache, constant.JobInfo{MultiInstanceJobId: fakeJobID1,
		AppType: "controller"}, true).ApplyFuncReturn(custom.FaultCache.GetDeletedJobFaultDeviceMap,
		map[string][]constant.FaultDevice{fakeJobID2: getMockFaultDeviceListForTest2()})
	defer patch.Reset()
	allJobFaultInfo := map[string]constant.JobFaultInfo{
		fakeJobID2: {FaultDevice: getMockFaultDeviceListForTest1()},
	}
	service := fakeFaultService()
	service.addPublisher(fakeJobID1, fakeRole1)
	faultPublisher, ok := service.getPublisher(fakeJobID1, fakeRole1)
	if !ok {
		t.Error("get faultPublisher fail")
		return
	}
	faultPublisher.SetSubscribe(true)
	go faultPublisher.ListenDataChange(&mockFaultSubscribeRankTableServer{})
	defer faultPublisher.Stop()

	convey.Convey("occur fault, should send fault msg", t, func() {
		service.checkPublishFault(allJobFaultInfo)
		time.Sleep(sleepTime)
		convey.ShouldBeTrue(compareFaultMsg(faultPublisher.GetSentData(fakeJobID1), getMockFaultMsgForTest2()))
	})
	convey.Convey("occur not change, should not send fault msg", t, func() {
		faultPublisher.SetSentData(fakeJobID1, faultPublisher.GetSentData(fakeJobID1))
		service.checkPublishFault(allJobFaultInfo)
		time.Sleep(sleepTime)
		convey.ShouldBeTrue(compareFaultMsg(faultPublisher.GetSentData(fakeJobID1), getMockFaultMsgForTest2()))
	})
	convey.Convey("fault recover, should send fault recover msg", t, func() {
		faultPublisher.SetSentData(fakeJobID1, faultPublisher.GetSentData(fakeJobID1))
		service.checkPublishFault(nil)
		time.Sleep(sleepTime)
		convey.So(compareFaultMsg(faultPublisher.GetSentData(fakeJobID1), &fault.FaultMsgSignal{
			JobId:      fakeJobID1,
			SignalType: constant.SignalTypeNormal,
		}), convey.ShouldBeTrue)
	})
	convey.Convey("fault recover and already sent to the client, should not send fault recover msg", t, func() {
		faultPublisher.SetSentData(fakeJobID1, faultPublisher.GetSentData(fakeJobID1))
		service.checkPublishFault(nil)
		time.Sleep(sleepTime)
		convey.So(compareFaultMsg(faultPublisher.GetSentData(fakeJobID1), &fault.FaultMsgSignal{
			JobId:      fakeJobID1,
			SignalType: constant.SignalTypeNormal,
		}), convey.ShouldBeTrue)
	})
}

// TestDealWithFaultInfoForClusterJob for test dealWithFaultInfoForClusterJob
func TestDealWithFaultInfoForClusterJob(t *testing.T) {
	patch := gomonkey.ApplyFunc(job.GetJobCache, func(jobKey string) (constant.JobInfo, bool) {
		if jobKey == fakeJobID1 || jobKey == fakeJobID2 {
			return constant.JobInfo{}, true
		}
		return constant.JobInfo{}, false
	})
	defer patch.Reset()
	service := fakeFaultService()
	convey.Convey("publisher is nil, do not sent fault info", t, func() {
		service.dealWithFaultInfoForClusterJob(nil)
		convey.ShouldBeNil(service.getPublisher(constant.DefaultJobId, fakeRole1))
	})
	service.addPublisher(constant.DefaultJobId, fakeRole1)
	publisher, ok := service.getPublisher(constant.DefaultJobId, fakeRole1)
	if !ok {
		t.Error("get faultPublisher fail")
		return
	}
	publisher.SetSubscribe(true)
	go publisher.ListenDataChange(&mockFaultSubscribeRankTableServer{})
	defer publisher.Stop()
	jobFaultDeviceMap := map[string][]constant.FaultDevice{
		fakeJobID1: getMockFaultDeviceListForTest1(),
		fakeJobID3: getMockFaultDeviceListForTest1(),
	}
	convey.Convey("job fault occur, only send msg to client", t, func() {
		service.dealWithFaultInfoForClusterJob(jobFaultDeviceMap)
		time.Sleep(sleepTime)
		convey.ShouldBeTrue(compareFaultMsg(publisher.GetSentData(fakeJobID1), getMockFaultMsgForTest1()))
		convey.ShouldBeNil(publisher.GetSentData(fakeJobID2))
	})
	jobFaultDeviceMap = map[string][]constant.FaultDevice{
		fakeJobID2: getMockFaultDeviceListForTest1(),
		fakeJobID3: getMockFaultDeviceListForTest1(),
	}
	convey.Convey("normal job has fault, fault job recover, should send msg", t, func() {
		publisher.SetSentData(fakeJobID3, &fault.FaultMsgSignal{})
		publisher.SetSentData(fakeJobID4, &fault.FaultMsgSignal{})
		service.dealWithFaultInfoForClusterJob(jobFaultDeviceMap)
		time.Sleep(sleepTime)
		convey.ShouldBeTrue(compareFaultMsg(publisher.GetSentData(fakeJobID1), &fault.FaultMsgSignal{
			JobId:      fakeJobID1,
			SignalType: constant.SignalTypeNormal,
		}))
		convey.ShouldBeTrue(compareFaultMsg(publisher.GetSentData(fakeJobID2), getMockFaultMsgForTest1()))
		convey.ShouldBeNil(publisher.GetSentData(fakeJobID3))
		convey.ShouldBeNil(publisher.GetSentData(fakeJobID4))
	})
}

// TestCheckFaultFromFaultCenter for test checkFaultFromFaultCenter
func TestCheckFaultFromFaultCenter(t *testing.T) {
	convey.Convey("occur fault, should send fault msg", t, func() {
		service := fakeFaultService()
		ctx, cancel := context.WithCancel(context.Background())
		service.serviceCtx = ctx
		success := atomic.Bool{}
		go func() {
			service.checkFaultFromFaultCenter()
			success.Store(true)
		}()
		cancel()
		time.Sleep(sleepTime)
		convey.So(success.Load(), convey.ShouldBeTrue)
	})
}

// Helper function to create a FaultMsgSignal with given fields
func newFaultMsg(signalType string, jobId string, nodeFaultInfo []*fault.NodeFaultInfo) *fault.FaultMsgSignal {
	return &fault.FaultMsgSignal{
		SignalType:    signalType,
		JobId:         jobId,
		NodeFaultInfo: nodeFaultInfo,
	}
}

// Helper function to create a NodeFault for testing
func newNodeFault(nodeName string) *fault.NodeFaultInfo {
	return &fault.NodeFaultInfo{
		NodeName: nodeName,
	}
}

type FaultMsgTestCase struct {
	name     string
	this     *fault.FaultMsgSignal
	other    *fault.FaultMsgSignal
	expected bool
}

func buildFaultMsgTestCases1() []FaultMsgTestCase {
	return []FaultMsgTestCase{
		{
			name:     "TC01 - Both nil",
			this:     nil,
			other:    nil,
			expected: true,
		},
		{
			name:     "TC02 - This nil, Other is Normal",
			this:     nil,
			other:    newFaultMsg(constant.SignalTypeNormal, "", nil),
			expected: false,
		},
		{
			name:     "TC03 - This is Normal, Other nil",
			this:     newFaultMsg(constant.SignalTypeNormal, "", nil),
			other:    nil,
			expected: false,
		},
		{
			name:     "TC04 - Both are Normal",
			this:     newFaultMsg(constant.SignalTypeNormal, "", nil),
			other:    newFaultMsg(constant.SignalTypeNormal, "", nil),
			expected: true,
		},
	}
}

func buildFaultMsgTestCases2() []FaultMsgTestCase {
	return []FaultMsgTestCase{
		{
			name:     "TC05 - SignalType mismatch",
			this:     newFaultMsg("Fault", "1", nil),
			other:    newFaultMsg(constant.SignalTypeNormal, "1", nil),
			expected: false,
		},
		{
			name:     "TC06 - JobId mismatch",
			this:     newFaultMsg("Fault", "1", nil),
			other:    newFaultMsg("Fault", "2", nil),
			expected: false,
		},
		{
			name: "TC07 - NodeFaultInfo content different",
			this: newFaultMsg("Fault", "1", []*fault.NodeFaultInfo{
				newNodeFault("node1"),
			}),
			other: newFaultMsg("Fault", "1", []*fault.NodeFaultInfo{
				newNodeFault("node2"),
			}),
			expected: false,
		},
		{
			name: "TC08 - All fields match",
			this: newFaultMsg("Fault", "1", []*fault.NodeFaultInfo{
				newNodeFault("node1"),
			}),
			other: newFaultMsg("Fault", "1", []*fault.NodeFaultInfo{
				newNodeFault("node1"),
			}),
			expected: true,
		},
	}
}

func TestCompareFaultMsg(t *testing.T) {
	tests := buildFaultMsgTestCases1()
	tests = append(tests, buildFaultMsgTestCases2()...)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := compareFaultMsg(tt.this, tt.other)
			assert.Equal(t, tt.expected, result)
		})
	}
}

type mockFaultSubscribeRankTableServer struct {
	grpc.ServerStream
}

func (x *mockFaultSubscribeRankTableServer) Send(m *fault.FaultMsgSignal) error {
	return nil
}

func (x *mockFaultSubscribeRankTableServer) Context() context.Context {
	return context.Background()
}

type testCase struct {
	name       string
	faultInfo  *fault.DeviceFaultInfo
	wantCodes  []string
	wantLevels []string
	wantErr    bool
	errMsg     string
}

func buildProcessFaultSlicesTestCases1() []testCase {
	return []testCase{
		{
			name: "empty slices (valid case)",
			faultInfo: &fault.DeviceFaultInfo{
				FaultCodes: []string{}, FaultLevels: []string{}, DeviceType: constant.FaultTypeNPU},
			wantCodes:  []string{},
			wantLevels: []string{},
			wantErr:    false,
		},
		{
			name: "single element (no duplicate)",
			faultInfo: &fault.DeviceFaultInfo{
				FaultCodes:  []string{"E001"},
				FaultLevels: []string{constant.NotHandleFault},
				DeviceType:  constant.FaultTypeNPU,
			},
			wantCodes:  []string{"E001"},
			wantLevels: []string{constant.NotHandleFault},
			wantErr:    false,
		},
		{
			name: "codes and levels length not equal",
			faultInfo: &fault.DeviceFaultInfo{
				FaultCodes:  []string{"A001", "B002"},
				FaultLevels: []string{constant.NotHandleFault},
				DeviceType:  constant.FaultTypeNPU,
			},
			wantCodes:  []string{"A001", "B002"},
			wantLevels: []string{constant.NotHandleFault},
			wantErr:    true,
			errMsg:     "the length of faultCodes and faultLevels is not equal",
		}}
}

func buildProcessFaultSlicesTestCases2() []testCase {
	return []testCase{
		{
			name: "duplicate fault codes (keep first occurrence)",
			faultInfo: &fault.DeviceFaultInfo{
				FaultCodes: []string{"B002", "A001", "B002", "C003"},
				FaultLevels: []string{constant.SubHealthFault, constant.SeparateNPU, constant.NotHandleFault,
					constant.ManuallySeparateNPU},
				DeviceType: constant.FaultTypeNPU,
			},
			wantCodes:  []string{"A001", "B002", "C003"},
			wantLevels: []string{constant.SeparateNPU, constant.SubHealthFault, constant.ManuallySeparateNPU},
			wantErr:    false,
		},
		{
			name: "normal case with sorted codes",
			faultInfo: &fault.DeviceFaultInfo{
				FaultCodes:  []string{"C003", "A001", "B002"},
				FaultLevels: []string{constant.NotHandleFault, constant.SubHealthFault, constant.SeparateNPU},
				DeviceType:  constant.FaultTypeNPU,
			},
			wantCodes:  []string{"A001", "B002", "C003"},
			wantLevels: []string{constant.SubHealthFault, constant.SeparateNPU, constant.NotHandleFault},
			wantErr:    false,
		},
		{
			name: "duplicate codes at start and end",
			faultInfo: &fault.DeviceFaultInfo{
				FaultCodes:  []string{"D004", "A001", "D004"},
				FaultLevels: []string{constant.SubHealthFault, constant.NotHandleFault, constant.SeparateNPU},
				DeviceType:  constant.FaultTypeNPU,
			},
			wantCodes:  []string{"A001", "D004"},
			wantLevels: []string{constant.NotHandleFault, constant.SeparateNPU},
			wantErr:    false,
		}}
}

// TestProcessFaultSlices for test processFaultSlices
func TestProcessFaultSlices(t *testing.T) {
	tests := buildProcessFaultSlicesTestCases1()
	tests = append(tests, buildProcessFaultSlicesTestCases2()...)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotErr := processFaultSlices(tc.faultInfo)
			if (gotErr != nil) != tc.wantErr {
				t.Fatalf("error check failed: wantErr=%v, gotErr=%v (msg: %s)",
					tc.wantErr, gotErr != nil, gotErr)
			}
			if tc.wantErr {
				if gotErr.Error() != tc.errMsg {
					t.Errorf("error message mismatch: want=%q, got=%q", tc.errMsg, gotErr.Error())
				}
				return
			}
			if !reflect.DeepEqual(tc.faultInfo.FaultCodes, tc.wantCodes) {
				t.Errorf("codes mismatch: want=%v, got=%v", tc.wantCodes, tc.faultInfo.FaultCodes)
			}
			if !reflect.DeepEqual(tc.faultInfo.FaultLevels, tc.wantLevels) {
				t.Errorf("levels mismatch: want=%v, got=%v", tc.wantLevels, tc.faultInfo.FaultLevels)
			}
		})
	}
}
