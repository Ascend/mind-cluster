/* Copyright 2026 Huawei Technologies Co., Ltd.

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

package driver

import (
	"context"
	"errors"
	"fmt"

	"sort"
	"sync"
	"time"

	"ascend-common/common-utils/hwlog"
	"k8s.io/api/resource/v1"

	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"
	"k8s.io/dynamic-resource-allocation/resourceslice"

	"ascend-dynamic-resource-allocation/internal/device/base"
	"ascend-dynamic-resource-allocation/internal/flags"
	"ascend-dynamic-resource-allocation/internal/kubeclient"
)

// DriverBase implements the kubelet DRA API using one device manager.
type DriverBase struct {
	config                 *flags.PluginConfig
	manager                base.DeviceMgr
	publishAttempts        int
	publishJitter          time.Duration
	kubeClient             kubernetes.Interface
	cancelCtx              context.CancelCauseFunc
	helper                 *kubeletplugin.Helper
	refreshCancel          context.CancelFunc
	refreshWG              sync.WaitGroup
	lastPublishedResources *resourceslice.DriverResources
	lastPublishedAt        time.Time
}

var _ kubeletplugin.DRAPlugin = (*DriverBase)(nil)

const (
	defaultResourceRefreshPeriod     = 60 * time.Second
	unchangedResourceRepublishPeriod = 3 * time.Hour
)

// NewDriverBase creates the generic DRA driver skeleton.
func NewDriverBase(
	config *flags.PluginConfig,
	cancelCtx context.CancelCauseFunc,
	mgr base.DeviceMgr) (*DriverBase, error) {
	if err := validateDriverBaseDependencies(config, mgr); err != nil {
		return nil, err
	}
	hwlog.RunLog.Infof("initializing DriverBase: driver=%s, node=%s", config.DriverName, config.NodeName)
	kubeClient, err := kubeclient.NewCoreClient(&config.KubeClient)
	if err != nil {
		return nil, fmt.Errorf("create Kubernetes client: %w", err)
	}
	return newDriverBase(config, kubeClient, cancelCtx, mgr), nil
}

func validateDriverBaseDependencies(
	config *flags.PluginConfig, mgr base.DeviceMgr) error {
	if config == nil {
		return errors.New("driver config is required")
	}
	if err := config.Validate(); err != nil {
		return err
	}
	if mgr == nil {
		return errors.New("DeviceMgr is required")
	}
	if err := config.PrepareDirectories(); err != nil {
		return err
	}
	return nil
}

func newDriverBase(
	config *flags.PluginConfig,
	kubeClient kubernetes.Interface,
	cancelCtx context.CancelCauseFunc,
	manager base.DeviceMgr) *DriverBase {
	hwlog.RunLog.Infof("DriverBase initialized: driver=%s, node=%s", config.DriverName, config.NodeName)
	return &DriverBase{
		config:          config,
		manager:         manager,
		publishAttempts: config.ResourcePublishAttempts,
		publishJitter:   time.Duration(config.ResourcePublishJitterSeconds) * time.Second,
		kubeClient:      kubeClient,
		cancelCtx:       cancelCtx,
	}
}

func (d *DriverBase) getresources(ctx context.Context) (resourceslice.DriverResources, error) {
	devices, err := d.manager.Discovery(ctx)
	if err != nil {
		return resourceslice.DriverResources{}, err
	}
	return BuildResourceSlice(d.config.NodeName, devices), nil
}

// Stop unregisters the kubelet DRA plugin.
func (d *DriverBase) Stop() {
	if d.refreshCancel != nil {
		d.refreshCancel()
		d.refreshCancel = nil
	}
	d.refreshWG.Wait()
	if d.helper != nil {
		d.helper.Stop()
		d.helper = nil
	}
}

// PrepareResourceClaims prepares this driver's allocations using its device manager.
func (d *DriverBase) PrepareResourceClaims(
	ctx context.Context, claims []*v1.ResourceClaim) (map[types.UID]kubeletplugin.PrepareResult, error) {
	return indexByClaimUID(
		claims,
		func(claim *v1.ResourceClaim) types.UID { return claim.UID },
		func(claim *v1.ResourceClaim) kubeletplugin.PrepareResult {
			devices, err := d.prepareClaim(ctx, claim)
			return kubeletplugin.PrepareResult{Devices: devices, Err: err}
		},
	), nil
}

// UnprepareResourceClaims releases each claim using this driver's device manager.
func (d *DriverBase) UnprepareResourceClaims(
	ctx context.Context, claims []kubeletplugin.NamespacedObject) (map[types.UID]error, error) {
	return indexByClaimUID(
		claims,
		func(claim kubeletplugin.NamespacedObject) types.UID { return claim.UID },
		func(claim kubeletplugin.NamespacedObject) error { return d.manager.Unprepare(ctx, claim) },
	), nil
}

// HandleError follows the kubeletplugin lifecycle contract.
func (d *DriverBase) HandleError(ctx context.Context, err error, msg string) {
	utilruntime.HandleErrorWithContext(ctx, err, msg)
	if !errors.Is(err, kubeletplugin.ErrRecoverable) {
		d.cancelOnFatal(err)
	}
}

func (d *DriverBase) cancelOnFatal(err error) {
	if d.cancelCtx == nil {
		return
	}
	d.cancelCtx(fmt.Errorf("fatal DRA background error: %w", err))
}

func indexByClaimUID[Claim any, Value any](
	claims []Claim,
	claimUID func(Claim) types.UID,
	claimValue func(Claim) Value) map[types.UID]Value {
	indexed := make(map[types.UID]Value, len(claims))
	for claimIndex := range claims {
		claim := claims[claimIndex]
		indexed[claimUID(claim)] = claimValue(claim)
	}
	return indexed
}

func (d *DriverBase) prepareClaim(
	ctx context.Context, claim *v1.ResourceClaim) ([]kubeletplugin.Device, error) {
	if claim == nil || claim.Status.Allocation == nil {
		return nil, errors.New("claim is not allocated")
	}
	allocationCount := 0
	for _, allocation := range claim.Status.Allocation.Devices.Results {
		if allocation.Driver == d.config.DriverName {
			allocationCount++
		}
	}
	if allocationCount == 0 {
		return nil, nil
	}
	devices, err := d.manager.Prepare(ctx, claim)
	if err != nil {
		return nil, fmt.Errorf("prepare claim %s with driver %s: %w", claim.UID, d.config.DriverName, err)
	}
	if len(devices) != allocationCount {
		return nil, fmt.Errorf("driver %s returned %d devices for %d allocations",
			d.config.DriverName, len(devices), allocationCount)
	}
	return devices, nil
}

// BuildResourceSlice converts generic devices into one complete resource slice.
func BuildResourceSlice(poolName string, devices []base.Device) resourceslice.DriverResources {
	resourceDevices := make([]v1.Device, 0, len(devices))
	for _, current := range devices {
		resourceDevices = append(resourceDevices, current.ToResourceDevice())
	}
	sort.Slice(resourceDevices, func(i, j int) bool { return resourceDevices[i].Name < resourceDevices[j].Name })
	return resourceslice.DriverResources{
		Pools: map[string]resourceslice.Pool{
			poolName: {
				Slices: []resourceslice.Slice{{Devices: resourceDevices}},
			},
		},
	}
}
