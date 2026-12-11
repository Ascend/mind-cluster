//go:build !race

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

package pingmesh

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"k8s.io/client-go/kubernetes/fake"

	"nodeD/pkg/kubeclient"
	"nodeD/pkg/pingmesh/executor"
	_ "nodeD/pkg/testtool"
)

func TestRunWithRetryRecovers(t *testing.T) {
	var attempts atomic.Int32
	var runs atomic.Int32
	started := make(chan struct{}, 1)
	patch := gomonkey.ApplyFunc(executor.New, func() (*executor.DevManager, error) {
		if attempts.Add(1) == 1 {
			return nil, executor.ErrDeviceInfoUnavailable
		}
		return &executor.DevManager{SuperPodId: 1}, nil
	}).ApplyMethod(&Manager{}, "Run", func(_ *Manager, _ context.Context) {
		runs.Add(1)
		started <- struct{}{}
	})
	defer patch.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	config := &Config{KubeClient: &kubeclient.ClientK8s{ClientSet: fake.NewSimpleClientset(), NodeName: fakeNode}}
	go func() {
		RunWithRetry(ctx, config)
		close(done)
	}()
	select {
	case <-started:
	case <-time.After(30 * time.Second):
		t.Fatal("manager did not start after device information recovered")
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("retry loop did not return after starting the manager")
	}
	if attempts.Load() != 2 || runs.Load() != 1 {
		t.Fatalf("got %d initialization attempts and %d starts, want 2 and 1", attempts.Load(), runs.Load())
	}
}

func TestRunWithRetryStopsWhenCancelled(t *testing.T) {
	var attempts atomic.Int32
	var runs atomic.Int32
	firstAttempt := make(chan struct{}, 1)
	patch := gomonkey.ApplyFunc(executor.New, func() (*executor.DevManager, error) {
		if attempts.Add(1) == 1 {
			firstAttempt <- struct{}{}
		}
		return nil, executor.ErrDeviceInfoUnavailable
	}).ApplyMethod(&Manager{}, "Run", func(_ *Manager, _ context.Context) {
		runs.Add(1)
	})
	defer patch.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		RunWithRetry(ctx, &Config{KubeClient: &kubeclient.ClientK8s{ClientSet: fake.NewSimpleClientset()}})
		close(done)
	}()
	select {
	case <-firstAttempt:
	case <-time.After(5 * time.Second):
		t.Fatal("initialization did not start")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("retry wait did not stop after cancellation")
	}
	if attempts.Load() != 1 || runs.Load() != 0 {
		t.Fatalf("got %d initialization attempts and %d starts, want 1 and 0", attempts.Load(), runs.Load())
	}
}

func TestRunWithRetryDoesNotRetryOtherErrors(t *testing.T) {
	var attempts atomic.Int32
	var runs atomic.Int32
	patch := gomonkey.ApplyFunc(executor.New, func() (*executor.DevManager, error) {
		attempts.Add(1)
		return nil, errors.New("unsupported device")
	}).ApplyMethod(&Manager{}, "Run", func(_ *Manager, _ context.Context) {
		runs.Add(1)
	})
	defer patch.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		RunWithRetry(ctx, &Config{KubeClient: &kubeclient.ClientK8s{ClientSet: fake.NewSimpleClientset()}})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("retry loop did not stop on an unrelated initialization error")
	}
	if attempts.Load() != 1 || runs.Load() != 0 {
		t.Fatalf("got %d initialization attempts and %d starts, want 1 and 0", attempts.Load(), runs.Load())
	}
}

func TestRunWithRetryDoesNotInitializeWhenAlreadyCancelled(t *testing.T) {
	var attempts atomic.Int32
	var runs atomic.Int32
	patch := gomonkey.ApplyFunc(executor.New, func() (*executor.DevManager, error) {
		attempts.Add(1)
		return nil, executor.ErrDeviceInfoUnavailable
	}).ApplyMethod(&Manager{}, "Run", func(_ *Manager, _ context.Context) {
		runs.Add(1)
	})
	defer patch.Reset()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		RunWithRetry(ctx, &Config{KubeClient: &kubeclient.ClientK8s{ClientSet: fake.NewSimpleClientset()}})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("retry loop did not stop for an already cancelled context")
	}
	if attempts.Load() != 0 || runs.Load() != 0 {
		t.Fatalf("got %d initialization attempts and %d starts, want 0 and 0", attempts.Load(), runs.Load())
	}
}

func TestRunWithRetryDoesNotStartAfterCancellationDuringInitialization(t *testing.T) {
	var attempts atomic.Int32
	var runs atomic.Int32
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	patch := gomonkey.ApplyFunc(executor.New, func() (*executor.DevManager, error) {
		attempts.Add(1)
		entered <- struct{}{}
		<-release
		return &executor.DevManager{SuperPodId: 1}, nil
	}).ApplyMethod(&Manager{}, "Run", func(_ *Manager, _ context.Context) {
		runs.Add(1)
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	defer func() {
		cancel()
		select {
		case <-release:
		default:
			close(release)
		}
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		patch.Reset()
	}()
	config := &Config{KubeClient: &kubeclient.ClientK8s{ClientSet: fake.NewSimpleClientset(), NodeName: fakeNode}}
	go func() {
		RunWithRetry(ctx, config)
		close(done)
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("initialization did not start")
	}
	cancel()
	close(release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("retry loop did not stop after initialization returned")
	}
	if attempts.Load() != 1 || runs.Load() != 0 {
		t.Fatalf("got %d initialization attempts and %d starts, want 1 and 0", attempts.Load(), runs.Load())
	}
}
