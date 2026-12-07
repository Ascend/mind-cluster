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

// Package access starts device fault detection and exposes its frame clients.
package access

import (
	"context"
	"fmt"
	"sync"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/faultdetection/access/inprocess"
	"ascend-common/faultdetection/common"
	"ascend-common/faultdetection/devmgr"
	"ascend-common/faultdetection/framework"
	npuconst "ascend-common/faultdetection/npu"
)

// DomainNpu is the vocabulary key of the NPU device domain.
const DomainNpu = npuconst.DomainName

// defaultFrameRingCapacity is the number of frames retained per detector.
const defaultFrameRingCapacity = 1024

type startOptions = devmgr.StartOptions

// Option customizes one start option.
type Option func(*startOptions)

// WithFaultCodePath sets the domain's fault code file path; a load failure
// degrades to the empty configuration and never aborts the start.
func WithFaultCodePath(domain, path string) Option {
	return func(o *startOptions) {
		if o.CodePaths == nil {
			o.CodePaths = make(map[string]string)
		}
		o.CodePaths[domain] = path
	}
}

// WithDetectPeriod sets the detection period shared by every domain; a
// non-positive value falls back to the default with a warning.
func WithDetectPeriod(period time.Duration) Option {
	return func(o *startOptions) { o.Period = period }
}

// Runtime owns one detection instance per requested domain.
type Runtime struct {
	ctx     context.Context
	options startOptions
	mu      sync.Mutex
	domains map[string]*domainStart
}

// domainStart publishes its result when ready is closed.
type domainStart struct {
	ready  chan struct{}
	client common.FaultDetectionClient
	err    error
}

// NewRuntime configures on-demand detection. Canceling ctx stops its detectors and subscriptions.
func NewRuntime(ctx context.Context, opts ...Option) (*Runtime, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is nil")
	}
	options := startOptions{Period: common.DefaultDetectPeriod}
	for _, opt := range opts {
		opt(&options)
	}
	return &Runtime{ctx: ctx, options: options, domains: make(map[string]*domainStart)}, nil
}

// StartFaultDetection eagerly starts one domain for callers that require startup errors immediately.
func StartFaultDetection(ctx context.Context, domain string,
	opts ...Option) (common.FaultDetectionClient, error) {
	runtime, err := NewRuntime(ctx, opts...)
	if err != nil {
		return nil, err
	}
	return runtime.Client(ctx, domain)
}

// Client returns the domain's frame client, starting detection if needed.
// Canceling ctx stops waiting for the client. The detector uses the runtime's lifetime.
func (r *Runtime) Client(ctx context.Context, domain string) (common.FaultDetectionClient, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	entry := r.domains[domain]
	if entry == nil {
		entry = &domainStart{ready: make(chan struct{})}
		r.domains[domain] = entry
		go r.startDomain(domain, entry)
	}
	r.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.ctx.Done():
		return nil, r.ctx.Err()
	case <-entry.ready:
		return entry.client, entry.err
	}
}

func (r *Runtime) startDomain(domain string, entry *domainStart) {
	entry.client, entry.err = r.buildDomain(domain)
	r.mu.Lock()
	defer r.mu.Unlock()
	if entry.err != nil {
		delete(r.domains, domain)
	}
	close(entry.ready)
}

func (r *Runtime) buildDomain(domain string) (common.FaultDetectionClient, error) {
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	constructor, ok := domainConstructors[domain]
	if !ok {
		return nil, fmt.Errorf("fault detection: device domain %q is not shipped with the library", domain)
	}

	d, err := constructor(&r.options)
	if err != nil {
		return nil, err
	}
	devices, err := d.EnumerateDevices()
	if err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return nil, fmt.Errorf("fault detection: device list of domain %q is empty", domain)
	}
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}

	frames, err := inprocess.NewFrameService(r.ctx, domain, defaultFrameRingCapacity)
	if err != nil {
		return nil, err
	}
	profile, err := d.Profile([]framework.Reporter{frames})
	if err != nil {
		return nil, err
	}

	// the config load degrades to the empty configuration on any failure
	// and never aborts the start
	cfg := d.Config()

	detector, err := framework.NewDetector(profile, cfg, devices, r.options.Period)
	if err != nil {
		return nil, err
	}

	if err := detector.Start(r.ctx); err != nil {
		return nil, err
	}
	hwlog.RunLog.Infof("%s/runtime: fault detection started, profile=%s, deviceCount=%d, epoch=%d",
		domain, profile.Name(), len(devices), frames.Epoch())
	return frames, nil
}
