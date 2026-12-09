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

// Package publicfault utils about limiter
package publicfault

import (
	"fmt"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"clusterd/pkg/domain/publicfault"
)

// map key: resource; value: limiter
var limiterMap sync.Map

// UpdateLimiter update limiterMap
func UpdateLimiter() {
	// map initialize
	limiterMap.Range(func(key, value interface{}) bool {
		limiterMap.Delete(key)
		return true
	})

	const qpsLim = 100
	for _, resource := range publicfault.PubFaultResource {
		limiterMap.Store(resource, rate.NewLimiter(rate.Every(time.Second), qpsLim))
	}
}

// LimitByResource limiter work by resource
func LimitByResource(resource string) error {
	limiter, ok := getLimiterByResource(resource)
	if !ok {
		return fmt.Errorf("resource <%s> limiter does not exist", resource)
	}
	if !limiter.Allow() {
		return fmt.Errorf("request exceeds the upper limit, resource: <%s>", resource)
	}
	return nil
}

func getLimiterByResource(resource string) (*rate.Limiter, bool) {
	limiter, ok := limiterMap.Load(resource)
	if !ok {
		return &rate.Limiter{}, false
	}
	return limiter.(*rate.Limiter), true
}
