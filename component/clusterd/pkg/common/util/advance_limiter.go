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

// Package util a series of util function
package util

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"ascend-common/common-utils/hwlog"
)

// AdvancedRateLimiter limiter with queue
type AdvancedRateLimiter struct {
	limiter      *rate.Limiter
	maxWaitQueue int
	waitQueue    int
	mu           sync.Mutex
}

// NewAdvancedRateLimiter create a new limiter, rate.limiter with upper waiting queue
func NewAdvancedRateLimiter(r, burst, maxWaitQueue int) *AdvancedRateLimiter {
	return &AdvancedRateLimiter{
		limiter:      rate.NewLimiter(rate.Limit(r), burst),
		maxWaitQueue: maxWaitQueue,
	}
}

// Allow to check whether requeset is allow
func (arl *AdvancedRateLimiter) Allow(ctx context.Context) bool {
	if arl.limiter.Allow() {
		return true
	}

	arl.mu.Lock()
	if arl.waitQueue >= arl.maxWaitQueue {
		arl.mu.Unlock()
		return false
	}
	arl.waitQueue++
	arl.mu.Unlock()

	defer func() {
		arl.mu.Lock()
		arl.waitQueue--
		arl.mu.Unlock()
	}()
	upperWait := time.Duration(arl.maxWaitQueue / arl.limiter.Burst())
	ctx, cancel := context.WithTimeout(ctx, upperWait*time.Second)
	defer cancel()

	if err := arl.limiter.Wait(ctx); err != nil {
		hwlog.RunLog.Errorf("failed to wait for token, err: %v", err)
		return false
	}
	return true
}
