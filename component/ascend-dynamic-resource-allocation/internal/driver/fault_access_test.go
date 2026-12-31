/*
 * Copyright 2026 Huawei Technologies Co., Ltd.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package driver

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/smartystreets/goconvey/convey"
	"k8s.io/dynamic-resource-allocation/resourceslice"

	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/npu"
	"ascend-dynamic-resource-allocation/internal/device"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// fakeFaultStep is one scripted Next outcome: either a batch or an error.
type fakeFaultStep struct {
	batch *common.FrameBatch
	err   error
}

// fakeFaultStream is a scripted common.FrameStream: Next replays the
// canned steps in order, then blocks until ctx or Close.
type fakeFaultStream struct {
	steps     []fakeFaultStep
	idx       int
	closeOnce sync.Once
	closed    chan struct{}
}

func newFakeFaultStream(steps ...fakeFaultStep) *fakeFaultStream {
	return &fakeFaultStream{steps: steps, closed: make(chan struct{})}
}

func (s *fakeFaultStream) Next(ctx context.Context) (*common.FrameBatch, error) {
	if s.idx < len(s.steps) {
		step := s.steps[s.idx]
		s.idx++
		return step.batch, step.err
	}
	select {
	case <-s.closed:
		return nil, errors.New("fake stream closed")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *fakeFaultStream) Close() {
	s.closeOnce.Do(func() { close(s.closed) })
}

// fakeFaultClient hands out the scripted streams in order, one per Watch
// call; an empty script fails the Watch.
type fakeFaultClient struct {
	mu         sync.Mutex
	streams    []*fakeFaultStream
	watchCalls int
}

func (c *fakeFaultClient) Watch(context.Context,
	*common.Cursor) (common.FrameStream, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.watchCalls++
	if len(c.streams) == 0 {
		return nil, errors.New("no scripted stream")
	}
	stream := c.streams[0]
	c.streams = c.streams[1:]
	return stream, nil
}

func (c *fakeFaultClient) GetSnapshot(context.Context) (*common.Frame, error) {
	return nil, errors.New("not implemented")
}

func (c *fakeFaultClient) watchCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.watchCalls
}

// faultBatch builds a one-frame batch carrying the given device reports.
func faultBatch(epoch, version uint64,
	reports ...common.DeviceFaultReport) *common.FrameBatch {
	return &common.FrameBatch{Frames: []common.Frame{{
		Epoch: epoch, Version: version, Devices: reports,
	}}}
}

// devReport builds one device report with the given dimension health
// conclusions and active fault items.
func devReport(logicID string, health map[string]string,
	faults ...common.FaultItem) common.DeviceFaultReport {
	return common.DeviceFaultReport{
		Domain:   "npu",
		DeviceID: logicID,
		Health:   health,
		Faults:   faults,
	}
}

// waitUntil polls cond until it holds or the deadline passes; it fails
// the test on timeout.
func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("condition not met within deadline")
}

// publishRecorder collects the versions the publisher publishes;
// fail decides the error of the n-th call (nil = always succeed).
type publishRecorder struct {
	mu       sync.Mutex
	versions []uint64
	fail     func(n int) error
}

func (r *publishRecorder) publish(_ context.Context, view *FaultView) error {
	r.mu.Lock()
	n := len(r.versions)
	r.versions = append(r.versions, view.Version)
	r.mu.Unlock()
	if r.fail != nil {
		return r.fail(n)
	}
	return nil
}

func (r *publishRecorder) snapshot() []uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]uint64(nil), r.versions...)
}

func TestFaultAccessConsumesEveryFrameOfBatch(t *testing.T) {
	batch := &common.FrameBatch{Frames: []common.Frame{
		{Epoch: 1, Version: 1, Devices: []common.DeviceFaultReport{
			devReport("0", map[string]string{"chip": common.HealthHealthy})}},
		{Epoch: 1, Version: 2, Devices: []common.DeviceFaultReport{
			devReport("0", map[string]string{"chip": common.HealthHealthy}),
			devReport("7", map[string]string{"chip": common.HealthUnhealthy})}},
	}}
	client := &fakeFaultClient{streams: []*fakeFaultStream{
		newFakeFaultStream(fakeFaultStep{batch: batch})}}
	access := NewFaultAccess(client)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go access.Consume(ctx)

	waitUntil(t, func() bool {
		view := access.Latest()
		return view != nil && view.Version == 2
	})
	// Drain the queue to prove every frame was stored as its own version,
	// in batch order.
	head1 := access.Dequeue()
	head2 := access.Dequeue()
	convey.Convey("cache holds the newest frame, queue holds every frame in order", t, func() {
		convey.So(access.Latest().Epoch, convey.ShouldEqual, 1)
		convey.So(access.Latest().Unhealthy("7"), convey.ShouldBeTrue)
		convey.So(head1.Version, convey.ShouldEqual, 1)
		convey.So(head1.Unhealthy("7"), convey.ShouldBeFalse)
		convey.So(head2.Version, convey.ShouldEqual, 2)
		convey.So(head2.Unhealthy("7"), convey.ShouldBeTrue)
	})
}

func TestFaultAccessQueueDropsOldestWhenFull(t *testing.T) {
	access := NewFaultAccess(&fakeFaultClient{})
	for version := uint64(1); version <= FaultQueueCapacity+2; version++ {
		access.store(faultBatch(1, version,
			devReport("7", map[string]string{"chip": common.HealthUnhealthy})).Frames[0])
	}
	convey.Convey("full queue drops the oldest versions and counts them", t, func() {
		convey.So(access.Dropped(), convey.ShouldEqual, 2)
		// The two oldest versions were dropped, the head shifted to v3.
		convey.So(access.Dequeue().Version, convey.ShouldEqual, 3)
		convey.So(access.Latest().Version, convey.ShouldEqual, FaultQueueCapacity+2)
		drained := 1
		for access.Dequeue() != nil {
			drained++
		}
		convey.So(drained, convey.ShouldEqual, FaultQueueCapacity)
	})
}

func TestFaultAccessResubscribesOnStreamError(t *testing.T) {
	client := &fakeFaultClient{streams: []*fakeFaultStream{
		newFakeFaultStream(
			fakeFaultStep{batch: faultBatch(1, 1,
				devReport("7", map[string]string{"chip": common.HealthUnhealthy}))},
			fakeFaultStep{err: errors.New("cursor overran")},
		),
		newFakeFaultStream(
			fakeFaultStep{batch: faultBatch(1, 3,
				devReport("7", map[string]string{"chip": common.HealthHealthy}))},
		),
	}}
	access := NewFaultAccess(client)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go access.Consume(ctx)

	waitUntil(t, func() bool {
		view := access.Latest()
		return view != nil && view.Version == 3
	})
	convey.Convey("degradation re-opens a fresh Watch and the baseline replaces the cache", t, func() {
		convey.So(client.watchCount(), convey.ShouldEqual, 2)
		convey.So(access.Latest().Unhealthy("7"), convey.ShouldBeFalse)
		// Both the intermediate and the baseline version reached the
		// queue unmerged.
		head := access.Dequeue()
		convey.So(head.Version, convey.ShouldEqual, 1)
		convey.So(head.Unhealthy("7"), convey.ShouldBeTrue)
	})
}

func TestFaultAccessStopsOnContextCancel(t *testing.T) {
	// No scripted steps: Next blocks, so ctx cancel is the only exit.
	client := &fakeFaultClient{streams: []*fakeFaultStream{
		newFakeFaultStream()}}
	access := NewFaultAccess(client)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		access.Consume(ctx)
		close(done)
	}()
	// The subscription must be open before cancel, so the exit is
	// attributable to the ctx alone.
	waitUntil(t, func() bool { return client.watchCount() == 1 })
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("Consume did not stop on ctx cancel")
	}
	convey.Convey("ctx cancel exits the loop without resubscribing", t, func() {
		convey.So(client.watchCount(), convey.ShouldEqual, 1)
	})
}

func TestFaultAccessRetriesFailedWatch(t *testing.T) {
	// Empty script: every Watch fails; retries follow the base backoff.
	client := &fakeFaultClient{}
	access := NewFaultAccess(client)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go access.Consume(ctx)

	waitUntil(t, func() bool { return client.watchCount() >= 2 })
	convey.Convey("failed Watch attempts are retried with backoff", t, func() {
		convey.So(client.watchCount(), convey.ShouldBeGreaterThanOrEqualTo, 2)
	})
}

func TestFaultPublisherDrainsVersionsInOrder(t *testing.T) {
	access := NewFaultAccess(&fakeFaultClient{})
	for version := uint64(1); version <= 3; version++ {
		access.store(faultBatch(1, version,
			devReport("7", map[string]string{"chip": common.HealthUnhealthy})).Frames[0])
	}
	rec := &publishRecorder{}
	publisher := NewFaultPublisher(dequeueFaultView(access.Dequeue), rec.publish, 2*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go publisher.Run(ctx)

	waitUntil(t, func() bool { return len(rec.snapshot()) == 3 })
	// The queue is drained: further ticks idle away.
	time.Sleep(10 * time.Millisecond)
	convey.Convey("versions are published one per tick, in order, then the queue idles", t, func() {
		convey.So(rec.snapshot(), convey.ShouldResemble, []uint64{1, 2, 3})
		convey.So(access.Dequeue(), convey.ShouldBeNil)
		convey.So(access.Dropped(), convey.ShouldEqual, 0)
	})
}

func TestFaultPublisherDeliversEachVersionOnce(t *testing.T) {
	access := NewFaultAccess(&fakeFaultClient{})
	access.store(faultBatch(1, 1,
		devReport("7", map[string]string{"chip": common.HealthUnhealthy})).Frames[0])
	rec := &publishRecorder{fail: func(n int) error {
		if n == 0 {
			return errors.New("boom")
		}
		return nil
	}}
	publisher := NewFaultPublisher(dequeueFaultView(access.Dequeue), rec.publish, 2*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go publisher.Run(ctx)

	waitUntil(t, func() bool { return len(rec.snapshot()) == 1 })
	time.Sleep(10 * time.Millisecond)
	convey.Convey("a failed send is delivered once; the retry is the send side's concern", t, func() {
		// The queue delivered version 1 exactly once — the failure was
		// logged and the version was not kept for a queue-level retry.
		convey.So(rec.snapshot(), convey.ShouldResemble, []uint64{1})
		convey.So(access.Dequeue(), convey.ShouldBeNil)
	})
}

func TestNPUFaultPublishSourceRefreshesLastViewBeforeDequeuing(t *testing.T) {
	access := NewFaultAccess(&fakeFaultClient{})
	var prepared bool
	var dequeueCalls int
	source := &npuFaultPublishSource{
		dequeue: func() *FaultView {
			dequeueCalls++
			return access.Dequeue()
		},
		devices: []*device.NpuDevice{{DeviceName: "npu-7", LogicID: 7}},
		preparedDeviceNames: func(string) map[string]struct{} {
			if prepared {
				return map[string]struct{}{"npu-7": {}}
			}
			return nil
		},
	}
	if view := source.NextView(); view != nil {
		t.Fatal("source returned a view before the first frame")
	}
	report := devReport("7", map[string]string{consts.HealthDimensionChip: common.HealthHealthy})
	report.RescheduleLevels = map[string]string{consts.HealthDimensionChip: npu.LevelPreSeparateNPU}
	for version := uint64(1); version <= 2; version++ {
		access.store(faultBatch(1, version, report).Frames[0])
	}
	if view := source.NextView(); view == nil || view.Version != 1 || !view.Unhealthy("7") {
		t.Fatalf("initial view = %v, want unhealthy version 1", view)
	}

	prepared = true
	callsBefore := dequeueCalls
	if view := source.NextView(); view == nil || view.Version != 1 || view.Unhealthy("7") {
		t.Fatalf("refreshed view = %v, want healthy version 1", view)
	}
	if dequeueCalls != callsBefore {
		t.Fatal("refreshing the last view dequeued another frame")
	}
	lastReturned := source.NextView()
	if lastReturned == nil || lastReturned.Version != 2 || lastReturned.Unhealthy("7") {
		t.Fatalf("next view = %v, want healthy version 2", lastReturned)
	}
	if view := source.NextView(); view != nil {
		t.Fatal("idle source returned a view with unchanged chip health")
	}
	if source.lastReturnedView != lastReturned {
		t.Fatal("idle tick changed the last returned view")
	}

	prepared = false
	if view := source.NextView(); view == nil || view.Version != 2 || !view.Unhealthy("7") ||
		view.Health("7", consts.HealthDimensionChip) != common.HealthUnhealthy {
		t.Fatalf("released view = %v, want unhealthy version 2", view)
	}
	if lastReturned.Unhealthy("7") || access.Latest().Unhealthy("7") {
		t.Fatal("release changed a previously returned or queued view")
	}
}

func TestFaultModuleAnnotatesResources(t *testing.T) {
	gen := &fakeGeneration{}
	devs := []device.NpuDevice{
		{DevType: "Ascend910B", DeviceName: "npu-0", LogicID: 0, PhyID: 0},
		{DevType: "Ascend910B", DeviceName: "npu-7", LogicID: 7, PhyID: 7},
	}
	client := &fakeFaultClient{streams: []*fakeFaultStream{
		newFakeFaultStream(fakeFaultStep{batch: faultBatch(1, 1,
			devReport("0", map[string]string{"chip": common.HealthHealthy}),
			devReport("7", map[string]string{
				"chip":    common.HealthUnhealthy,
				"network": common.HealthUnhealthy},
				common.FaultItem{Code: "04d3e4c0", Time: 1730000000000,
					Severity: "紧急", RescheduleLevel: "SeparateNPU"}))}),
	}}
	d, _ := newDriverWithFake(gen)
	d.fault = newFaultModule(nil, d.publisher, gen, "test-node", false)
	d.allInfo = device.NpuAllInfo{AllDevs: []*device.NpuDevice{&devs[0], &devs[1]}}
	// Wire the access layer the way Start does, but keep the publisher
	// loop unlaunched — this test pins the build shapes only.
	d.fault.devices = d.allInfo.AllDevs
	access := NewFaultAccess(client)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go access.Consume(ctx)
	// The publish path builds from the newest delivered version's full
	// payload (the view instance is shared by the cache and the queue).
	waitUntil(t, func() bool { return access.Latest() != nil })

	convey.Convey("devices stay in the slice, annotated with per-dimension health", t, func() {
		view := access.Latest()
		resources, _ := buildPublishedDevices(d.fault.nodeName, d.fault.devices, d.fault.generation,
			!d.fault.presetVirtualDevice, view.getChipAndNetworkHealthByLogicID)
		slice := resources.Pools["test-node"].Slices[0]
		convey.So(len(slice.Devices), convey.ShouldEqual, 2)
		// Both devices stay: annotation, not eviction.
		convey.So(slice.Devices[0].Name, convey.ShouldEqual, "npu-0")
		convey.So(slice.Devices[1].Name, convey.ShouldEqual, "npu-7")
		// Device absent from the frame: healthy defaults both dimensions.
		healthy0 := slice.Devices[0].Attributes
		convey.So(*healthy0["chipHealth"].StringValue, convey.ShouldEqual, common.HealthHealthy)
		convey.So(*healthy0["networkHealth"].StringValue, convey.ShouldEqual, common.HealthHealthy)
		// faultInfo is not published (the JSON list exceeds the 64-byte
		// DeviceAttribute limit; verification logs the faults instead).
		convey.So(healthy0["faultInfo"].StringValue, convey.ShouldBeNil)
		// Unhealthy device: conclusions carried per dimension.
		annotated7 := slice.Devices[1].Attributes
		convey.So(*annotated7["chipHealth"].StringValue, convey.ShouldEqual, common.HealthUnhealthy)
		convey.So(*annotated7["networkHealth"].StringValue, convey.ShouldEqual, common.HealthUnhealthy)
		convey.So(annotated7["faultInfo"].StringValue, convey.ShouldBeNil)
	})
	convey.Convey("startup publish annotates default Healthy on both dimensions", t, func() {
		resources, _ := buildPublishedDevices(d.draConfig.DraOption.NodeName, d.allInfo.AllDevs, d.generation,
			!d.draConfig.DraOption.PresetVirtualDevice,
			func(int32) (string, string) { return common.HealthHealthy, common.HealthHealthy })
		slice := resources.Pools["test-node"].Slices[0]
		convey.So(len(slice.Devices), convey.ShouldEqual, 2)
		for _, dev := range slice.Devices {
			convey.So(*dev.Attributes["chipHealth"].StringValue,
				convey.ShouldEqual, common.HealthHealthy)
			convey.So(*dev.Attributes["networkHealth"].StringValue,
				convey.ShouldEqual, common.HealthHealthy)
		}
	})
}

func TestFaultPublisherAppliesPreparedHealthWithoutNewFrame(t *testing.T) {
	const pool = "test-node"
	chipPreSeparate := common.FaultItem{
		Code: "12345678", RescheduleLevel: npu.LevelPreSeparateNPU,
		Extensions: map[string]string{npu.FaultExtensionPlane: npu.PlaneChip},
	}
	networkSeparate := common.FaultItem{
		Code: "110001024", RescheduleLevel: "SeparateNPU",
		Extensions: map[string]string{npu.FaultExtensionPlane: npu.PlaneParameter},
	}
	ubSeparate := common.FaultItem{
		Code: "20001002", RescheduleLevel: "SeparateNPU",
		Extensions: map[string]string{npu.FaultExtensionPlane: npu.PlaneHyperPlane},
	}
	networkPreSeparate := networkSeparate
	networkPreSeparate.RescheduleLevel = npu.LevelPreSeparateNPU
	chipRestart := chipPreSeparate
	chipRestart.RescheduleLevel = "RestartNPU"
	unhealthy := map[string]string{
		consts.HealthDimensionChip: common.HealthUnhealthy, consts.HealthDimensionNetwork: common.HealthUnhealthy,
	}
	frame := faultBatch(1, 1,
		devReport("0", unhealthy, chipPreSeparate, networkSeparate),
		devReport("1", unhealthy, chipPreSeparate, ubSeparate),
		devReport("2", unhealthy, chipRestart, networkPreSeparate),
		devReport("3", unhealthy, chipPreSeparate)).Frames[0]
	frame.Devices[0].RescheduleLevels = map[string]string{
		consts.HealthDimensionChip: npu.LevelPreSeparateNPU, consts.HealthDimensionNetwork: "SeparateNPU",
	}
	frame.Devices[1].RescheduleLevels = map[string]string{consts.HealthDimensionChip: "SeparateNPU"}
	frame.Devices[2].RescheduleLevels = map[string]string{
		consts.HealthDimensionChip: "RestartNPU", consts.HealthDimensionNetwork: npu.LevelPreSeparateNPU,
	}
	access := NewFaultAccess(&fakeFaultClient{})
	access.store(frame)

	annotator := &fakeAnnotator{}
	slices := make(chan resourceslice.DriverResources, 3)
	sink := newResourcePublisher(func(_ context.Context, r resourceslice.DriverResources) error {
		slices <- r
		return nil
	}, annotator)
	m := newFaultModule(nil, sink, &fakeGeneration{}, pool, false)
	m.devices = []*device.NpuDevice{
		{DeviceName: "NPU-0", LogicID: 0}, {DeviceName: "NPU-1", LogicID: 1},
		{DeviceName: "NPU-2", LogicID: 2}, {DeviceName: "NPU-3", LogicID: 3},
	}
	var prepared atomic.Bool
	m.preparedDeviceNames = func(_ string) map[string]struct{} {
		if !prepared.Load() {
			return nil
		}
		return map[string]struct{}{"npu-0": {}, "npu-1": {}, "npu-2": {}, "npu-3": {}}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	source := &npuFaultPublishSource{
		dequeue:             access.Dequeue,
		devices:             m.devices,
		poolName:            pool,
		preparedDeviceNames: m.preparedDeviceNames,
	}
	go NewFaultPublisher(source, m.publish, 5*time.Millisecond).Run(ctx)

	expect := func(publishCount int, chipHealth, unhealthyNames string) {
		t.Helper()
		select {
		case r := <-slices:
			devices := r.Pools[pool].Slices[0].Devices
			for i, dev := range devices {
				want := common.HealthUnhealthy
				if i == 0 {
					want = chipHealth
				}
				if got := *dev.Attributes[consts.AttrChipHealth].StringValue; got != want {
					t.Errorf("%s chipHealth = %s, want %s", dev.Name, got, want)
				}
				if got := *dev.Attributes[consts.AttrNetworkHealth].StringValue; got != common.HealthUnhealthy {
					t.Errorf("%s networkHealth = %s, want Unhealthy", dev.Name, got)
				}
			}
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for ResourceSlice publication")
		}
		waitUntil(t, func() bool {
			annotator.mu.Lock()
			defer annotator.mu.Unlock()
			return len(annotator.keys) >= 2*publishCount
		})
		annotator.mu.Lock()
		defer annotator.mu.Unlock()
		if got := annotator.value[consts.AnnotationNpuUnhealthy]; got != unhealthyNames {
			t.Errorf("unhealthy annotation = %q, want %q", got, unhealthyNames)
		}
		var details []DeviceFault
		if err := json.Unmarshal([]byte(annotator.value[consts.AnnotationNpuFault]), &details); err != nil {
			t.Fatal(err)
		}
		var firstDevice []DeviceFault
		for _, detail := range details {
			if detail.DeviceName == "npu-0" {
				firstDevice = append(firstDevice, detail)
			}
		}
		if len(firstDevice) != 2 || firstDevice[0].FaultType != consts.FaultTypeNetwork ||
			firstDevice[0].FaultLevel != "SeparateNPU" || firstDevice[1].FaultType != consts.FaultTypeCard ||
			firstDevice[1].FaultLevel != npu.LevelPreSeparateNPU ||
			firstDevice[1].FaultTimeAndLevelMap[chipPreSeparate.Code].FaultLevel != npu.LevelPreSeparateNPU {
			t.Errorf("pre-separate fault detail changed: %+v", firstDevice)
		}
	}

	expect(1, common.HealthUnhealthy, "npu-0,npu-1,npu-2,npu-3")
	prepared.Store(true)
	expect(2, common.HealthHealthy, "npu-1,npu-2,npu-3")
	prepared.Store(false)
	expect(3, common.HealthUnhealthy, "npu-0,npu-1,npu-2,npu-3")
	if access.Latest().Version != 1 || !access.Latest().Unhealthy("0") {
		t.Fatal("publish projection changed the detector's source frame")
	}
}

// TestFaultModuleDefaultStartDegrades verifies that the module stays dormant
// when the device manager is missing.
func TestFaultModuleDefaultStartDegrades(t *testing.T) {
	m := newFaultModule(nil, newResourcePublisher(nil, nil), &fakeGeneration{}, "test-node", false)
	if client := m.startFault(context.Background()); client != nil {
		t.Fatalf("missing device manager returned client %v", client)
	}
}

func TestFaultModuleOpensWatchAfterClientAcquisition(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	module := newFaultModule(nil, newResourcePublisher(nil, nil), &fakeGeneration{}, "test-node", false)
	client := &fakeFaultClient{streams: []*fakeFaultStream{newFakeFaultStream()}}
	acquiring := make(chan struct{})
	ready := make(chan struct{})
	module.startFault = func(ctx context.Context) common.FaultDetectionClient {
		close(acquiring)
		select {
		case <-ready:
			return client
		case <-ctx.Done():
			return nil
		}
	}
	started := make(chan struct{})
	go func() {
		module.Start(ctx, nil)
		close(started)
	}()
	select {
	case <-acquiring:
	case <-ctx.Done():
		t.Fatal("module did not request a client")
	}
	if client.watchCount() != 0 {
		t.Fatal("watch opened before the client was acquired")
	}
	select {
	case <-started:
		t.Fatal("module startup returned before the client was acquired")
	default:
	}
	close(ready)
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("module startup blocked on the watch consumer")
	}
	waitUntil(t, func() bool { return client.watchCount() > 0 })
}

// fakeAnnotator records every AddOrPatch call; tests pin the annotation
// keys and values against it.
type fakeAnnotator struct {
	mu    sync.Mutex
	keys  []string
	value map[string]string
	err   error
}

func (f *fakeAnnotator) AddOrPatch(key, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.value == nil {
		f.value = map[string]string{}
	}
	f.keys = append(f.keys, key)
	f.value[key] = value
	return f.err
}

// TestPublishNodeFaults pins the node annotation sink: both keys written
// with the contracted payloads (comma list plus detail JSON), the empty
// state overwrites the stale values away, a write failure is logged and
// never fails the slice sink, and a nil annotator degrades to logging.
func TestPublishNodeFaults(t *testing.T) {
	convey.Convey("PublishNodeFaults writes both keys", t, func() {
		ann := &fakeAnnotator{}
		rp := newResourcePublisher(nil, ann)
		rp.PublishNodeFaults([]string{"npu-2", "npu-4"},
			`[{"device_name":"npu-2","fault_code":"04D3E4C0"}]`)
		convey.So(ann.value[consts.AnnotationNpuUnhealthy],
			convey.ShouldEqual, "npu-2,npu-4")
		convey.So(ann.value["huawei.com/npu.fault"],
			convey.ShouldEqual, `[{"device_name":"npu-2","fault_code":"04D3E4C0"}]`)
	})

	convey.Convey("empty state overwrites the stale values away", t, func() {
		ann := &fakeAnnotator{value: map[string]string{
			consts.AnnotationNpuUnhealthy: "npu-2",
			consts.AnnotationNpuFault:     `[{"device_name":"npu-2","fault_code":"04D3E4C0"}]`,
		}}
		rp := newResourcePublisher(nil, ann)
		rp.PublishNodeFaults(nil, "[]")
		convey.So(ann.value[consts.AnnotationNpuUnhealthy], convey.ShouldEqual, "")
		convey.So(ann.value[consts.AnnotationNpuFault], convey.ShouldEqual, "[]")
	})

	convey.Convey("an annotator failure is contained", t, func() {
		ann := &fakeAnnotator{err: errors.New("api server down")}
		rp := newResourcePublisher(nil, ann)
		convey.So(func() { rp.PublishNodeFaults([]string{"npu-2"}, "[]") },
			convey.ShouldNotPanic)
		convey.So(len(ann.keys), convey.ShouldEqual, 2)
	})

	convey.Convey("a nil annotator degrades to logging", t, func() {
		rp := newResourcePublisher(nil, nil)
		convey.So(func() { rp.PublishNodeFaults([]string{"npu-2"}, "[]") },
			convey.ShouldNotPanic)
	})
}

func TestBuildFaultDetailJSON(t *testing.T) {
	group := DeviceFault{
		FaultType:            consts.FaultTypeCard,
		DeviceName:           "npu-2",
		FaultLevel:           "SeparateNPU",
		FaultCode:            "04D3E4C0",
		FaultTimeAndLevelMap: map[string]FaultTimeAndLevel{"04D3E4C0": {1730000000000, "SeparateNPU"}},
	}
	payload := buildFaultDetailJSON([]DeviceFault{group})
	want := `[{"fault_type":"CardUnhealthy","device_name":"npu-2","fault_level":"SeparateNPU",` +
		`"fault_code":"04D3E4C0","fault_time_and_level_map":{"04D3E4C0":{"fault_time":1730000000000,` +
		`"fault_level":"SeparateNPU"}}}]`
	if payload != want {
		t.Errorf("fault annotation = %s, want %s", payload, want)
	}
	if payload := buildFaultDetailJSON(nil); payload != "[]" {
		t.Errorf("empty annotation = %s, want []", payload)
	}
}

func TestFaultModuleBuildFaultAnnotations(t *testing.T) {
	network := map[string]string{npu.FaultExtensionPlane: npu.PlaneParameter}
	chip := map[string]string{npu.FaultExtensionPlane: npu.PlaneChip}
	ub := map[string]string{npu.FaultExtensionPlane: npu.PlaneHyperPlane}
	first := devReport("0", map[string]string{consts.HealthDimensionChip: common.HealthUnhealthy},
		common.FaultItem{Code: "04d3e4c0", Time: 1, RescheduleLevel: "RestartNPU", Extensions: chip},
		common.FaultItem{Code: "20001002", Time: 2, RescheduleLevel: "SeparateNPU", Extensions: ub},
		common.FaultItem{Code: "81078607", Time: 3, RescheduleLevel: "NotHandleFault", Extensions: network},
		common.FaultItem{Code: "110001024", Time: 4, RescheduleLevel: npu.LevelPreSeparateNPU, Extensions: network},
		common.FaultItem{Code: "04D3E4C0", Time: 5, RescheduleLevel: "RestartNPU", Extensions: chip})
	first.RescheduleLevels = map[string]string{
		consts.HealthDimensionChip: "SeparateNPU", consts.HealthDimensionNetwork: npu.LevelPreSeparateNPU,
	}
	second := devReport("7", map[string]string{consts.HealthDimensionChip: common.HealthHealthy},
		common.FaultItem{Code: "81078607", Time: 6, RescheduleLevel: "NotHandleFault", Extensions: network})
	second.RescheduleLevels = map[string]string{consts.HealthDimensionNetwork: "NotHandleFault"}
	view := newFaultView(faultBatch(1, 1, first, second).Frames[0])
	m := &faultModule{devices: []*device.NpuDevice{
		{DeviceName: "NPU-3", LogicID: 0, PhyID: 3},
		{DeviceName: "npu-8", LogicID: 7, PhyID: 8},
	}}

	convey.Convey("groups faults by device name and plane using frame levels", t, func() {
		names, entries := m.buildFaultAnnotations(view, []string{"npu-3", "npu-8"})
		convey.So(names, convey.ShouldResemble, []string{"npu-3"})
		convey.So(entries, convey.ShouldResemble, []DeviceFault{
			{FaultType: consts.FaultTypeNetwork, DeviceName: "npu-3", FaultLevel: npu.LevelPreSeparateNPU,
				FaultCode: "81078607,110001024", FaultTimeAndLevelMap: map[string]FaultTimeAndLevel{
					"81078607": {3, "NotHandleFault"}, "110001024": {4, npu.LevelPreSeparateNPU},
				}},
			{FaultType: consts.FaultTypeCard, DeviceName: "npu-3", FaultLevel: "SeparateNPU",
				FaultCode: "04D3E4C0,20001002", FaultTimeAndLevelMap: map[string]FaultTimeAndLevel{
					"04D3E4C0": {1, "RestartNPU"}, "20001002": {2, "SeparateNPU"},
				}},
			{FaultType: consts.FaultTypeNetwork, DeviceName: "npu-8", FaultLevel: "NotHandleFault",
				FaultCode: "81078607", FaultTimeAndLevelMap: map[string]FaultTimeAndLevel{
					"81078607": {6, "NotHandleFault"},
				}},
		})
	})
}
