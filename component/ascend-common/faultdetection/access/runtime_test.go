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

package access

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager"
	devmgrCommon "ascend-common/devmanager/common"
	"ascend-common/faultdetection/access/inprocess"
	"ascend-common/faultdetection/common"
)

func init() {
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

type runtimeDeviceManager struct {
	devmanager.DeviceManagerMock
	ids                []int32
	enumerateErr       error
	enumerations       atomic.Int32
	enumerationStarted chan struct{}
	enumerationGate    <-chan struct{}
	onFault            func(devmgrCommon.DevFaultInfo)
}

func (m *runtimeDeviceManager) GetDeviceList() (int32, []int32, error) {
	if m.enumerations.Add(1) == 1 && m.enumerationStarted != nil {
		close(m.enumerationStarted)
	}
	if m.enumerationGate != nil {
		<-m.enumerationGate
	}
	return int32(len(m.ids)), m.ids, m.enumerateErr
}

func (m *runtimeDeviceManager) GetDeviceAllErrorCode(int32) (int32, []int64, error) {
	return 0, nil, errors.New("test has no hardware fault snapshot")
}

func (m *runtimeDeviceManager) SetFaultEventCallFunc(onFault func(devmgrCommon.DevFaultInfo)) error {
	m.onFault = onFault
	return nil
}

func newRuntimeManager(ids ...int32) *runtimeDeviceManager {
	return &runtimeDeviceManager{
		DeviceManagerMock: devmanager.DeviceManagerMock{DevType: api.Ascend910A5},
		ids:               ids,
	}
}

func TestStartFaultDetectionRejectsInvalidInputs(t *testing.T) {
	ctx := context.Background()
	enumerationFailure := newRuntimeManager()
	enumerationFailure.enumerateErr = errors.New("device listing failed")
	tests := []struct {
		name   string
		ctx    context.Context
		domain string
		opts   []Option
		want   string
	}{
		{name: "nil context", domain: DomainNpu, want: "context is nil"},
		{name: "missing manager", ctx: ctx, domain: DomainNpu, want: "device manager is not set"},
		{name: "unknown domain", ctx: ctx, domain: "unknown", want: "not shipped with the library"},
		{
			name: "enumeration error", ctx: ctx, domain: DomainNpu,
			opts: []Option{WithNpuDeviceManager(enumerationFailure)}, want: "device listing failed",
		},
		{
			name: "no devices", ctx: ctx, domain: DomainNpu,
			opts: []Option{WithNpuDeviceManager(newRuntimeManager())}, want: "device list of domain",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := StartFaultDetection(tt.ctx, tt.domain, tt.opts...)
			if client != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("StartFaultDetection() = (%v, %v), want nil client and error containing %q",
					client, err, tt.want)
			}
		})
	}
}

func TestStartFaultDetectionPublishesSubscribedFault(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	manager := newRuntimeManager(7)
	client, err := StartFaultDetection(ctx, DomainNpu,
		WithNpuDeviceManager(manager),
		WithFaultCodePath(DomainNpu, filepath.Join(t.TempDir(), "missing.json")),
		WithDetectPeriod(time.Minute))
	if err != nil {
		t.Fatalf("StartFaultDetection: %v", err)
	}
	stream, err := client.Watch(ctx, nil)
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	defer stream.Close()

	next := func() common.Frame {
		t.Helper()
		batch, err := stream.Next(ctx)
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		if len(batch.Frames) != 1 || len(batch.Frames[0].Devices) != 1 {
			t.Fatalf("unexpected frame batch: %+v", batch)
		}
		return batch.Frames[0]
	}

	baseline := next()
	if baseline.Epoch == 0 || baseline.Version != 1 {
		t.Fatalf("unexpected baseline coordinates: epoch=%d version=%d", baseline.Epoch, baseline.Version)
	}
	if device := baseline.Devices[0]; device.DeviceID != "7" || len(device.Faults) != 0 {
		t.Fatalf("unexpected baseline device: %+v", device)
	}
	if manager.onFault == nil {
		t.Fatal("driver fault callback was not registered")
	}
	manager.onFault(devmgrCommon.DevFaultInfo{
		EventID: 0x80E3A201, LogicID: 7, Assertion: devmgrCommon.FaultOccur, AlarmRaisedTime: 1234,
	})

	report := next()
	faults := report.Devices[0].Faults
	if report.Epoch != baseline.Epoch || report.Version != baseline.Version+1 ||
		len(faults) != 1 || faults[0].Code != "80e3a201" || faults[0].Time != 1234 {
		t.Fatalf("unexpected subscription report: %+v", report)
	}
}

func TestRuntimeSharesDomainClientAcrossRequests(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	manager := newRuntimeManager(7)
	started := make(chan struct{})
	gate := make(chan struct{})
	manager.enumerationStarted = started
	manager.enumerationGate = gate
	release := sync.OnceFunc(func() { close(gate) })
	defer release()
	runtime, err := NewRuntime(ctx, WithNpuDeviceManager(manager), WithDetectPeriod(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if count := manager.enumerations.Load(); count != 0 {
		t.Fatalf("device discovery ran %d times before a client request", count)
	}

	request, cancelRequest := context.WithCancel(ctx)
	defer cancelRequest()
	firstErr := make(chan error, 1)
	go func() {
		_, err := runtime.Client(request, DomainNpu)
		firstErr <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("client request did not start device discovery")
	}
	cancelRequest()
	select {
	case err := <-firstErr:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled client request returned %v", err)
		}
	case <-ctx.Done():
		t.Fatal("canceled client request kept waiting for device discovery")
	}

	type clientResult struct {
		client common.FaultDetectionClient
		err    error
	}
	results := make(chan clientResult, 2)
	for i := 0; i < 2; i++ {
		go func() {
			client, err := runtime.Client(ctx, DomainNpu)
			results <- clientResult{client: client, err: err}
		}()
	}
	release()

	var client common.FaultDetectionClient
	for i := 0; i < 2; i++ {
		select {
		case result := <-results:
			if result.err != nil {
				t.Fatal(result.err)
			}
			if i == 1 && client != result.client {
				t.Fatal("requests received different domain clients")
			}
			client = result.client
		case <-ctx.Done():
			t.Fatal("client request did not receive the domain start result")
		}
	}
	stream, err := client.Watch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	batch, err := stream.Next(ctx)
	if err != nil || len(batch.Frames) != 1 || batch.Frames[0].Version != 1 {
		t.Fatalf("watch baseline = %v, err = %v", batch, err)
	}
	frame, err := client.GetSnapshot(ctx)
	if err != nil || frame.Epoch != batch.Frames[0].Epoch || manager.enumerations.Load() != 1 {
		t.Fatalf("snapshot = %v, err = %v, enumerations = %d", frame, err, manager.enumerations.Load())
	}
	cancel()
	wait, stopWait := context.WithTimeout(context.Background(), time.Second)
	defer stopWait()
	if _, err := stream.Next(wait); !errors.Is(err, inprocess.ErrStreamClosed) {
		t.Fatalf("watch after runtime shutdown returned %v", err)
	}
}

func TestRuntimeRetriesFailedDomainStart(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	manager := newRuntimeManager(7)
	manager.enumerateErr = errors.New("device listing failed")
	runtime, err := NewRuntime(ctx, WithNpuDeviceManager(manager))
	if err != nil {
		t.Fatal(err)
	}
	if client, err := runtime.Client(ctx, DomainNpu); client != nil || !errors.Is(err, manager.enumerateErr) {
		t.Fatalf("first client request returned (%v, %v)", client, err)
	}
	manager.enumerateErr = nil
	client, err := runtime.Client(ctx, DomainNpu)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := client.Watch(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if _, err := stream.Next(ctx); err != nil || manager.enumerations.Load() != 2 {
		t.Fatalf("retry read error = %v, enumerations = %d", err, manager.enumerations.Load())
	}
}
