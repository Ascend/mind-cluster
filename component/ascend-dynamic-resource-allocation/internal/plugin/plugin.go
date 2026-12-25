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

package plugin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	resourceapi "k8s.io/api/resource/v1"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	coreclientset "k8s.io/client-go/kubernetes"
	"k8s.io/dynamic-resource-allocation/kubeletplugin"

	"ascend-common/common-utils/hwlog"
	draFlags "ascend-dynamic-resource-allocation/internal/flags"
	"ascend-dynamic-resource-allocation/pkg/consts"
)

// AscendDraPlugin implements the kubelet DRA plugin interface for Ascend devices.
type AscendDraPlugin struct {
	client coreclientset.Interface
	*ResourcePublisher
	state *DeviceState
	*DraHealthManager
	cancelCtx func(error)
}

// PreparedDeviceNames returns the devices with a persisted claim in the pool.
func (adp *AscendDraPlugin) PreparedDeviceNames(pool string) map[string]struct{} {
	if adp.state == nil {
		return nil
	}
	return adp.state.preparedDeviceNames(pool)
}

// SetDynamicVNPUManager enables claim-scoped hard slicing on supported hardware.
func (adp *AscendDraPlugin) SetDynamicVNPUManager(manager DynamicVNPUInterface) {
	if adp.state != nil {
		adp.state.dynamicVNPUManager = manager
	}
}

// NewAscendDraPlugin creates a plugin instance with kube client, state.
func NewAscendDraPlugin(
	draConfig *draFlags.DRAConfig,
	cancelCtx context.CancelCauseFunc,
	specs CdiSpecInterface) (*AscendDraPlugin, error) {
	clientSets, err := draConfig.KubeClientConfig.NewClientSets()
	if err != nil {
		return nil, fmt.Errorf("create client: %v", err)
	}
	draPlugin := &AscendDraPlugin{
		client:            clientSets.Core,
		cancelCtx:         cancelCtx,
		ResourcePublisher: &ResourcePublisher{},
		DraHealthManager:  NewDraHealthChecker(draConfig.DraHealthzConfig),
	}

	state, err := NewDeviceState(draConfig.DraOption, specs)
	if err != nil {
		return nil, err
	}
	draPlugin.state = state
	hwlog.RunLog.Info("dra plugin instance created")
	return draPlugin, nil
}

// RegisterService registers the plugin with kubelet.
func (adp *AscendDraPlugin) RegisterService(ctx context.Context, draConfig *draFlags.DRAConfig) error {
	helper, err := kubeletplugin.Start(
		ctx,
		adp,
		kubeletplugin.KubeClient(adp.client),
		kubeletplugin.NodeName(draConfig.DraOption.NodeName),
		kubeletplugin.DriverName(consts.DriverName),
		kubeletplugin.RegistrarDirectoryPath(draConfig.DraOption.KubeletRegistrarDirectoryPath),
		kubeletplugin.PluginDataDirectoryPath(draConfig.DraOption.DriverPluginPath()),
	)
	if err != nil {
		return err
	}
	adp.ResourcePublisher.Helper = helper
	hwlog.RunLog.Infof("kubelet plugin registered, node=%s, driver=%s",
		draConfig.DraOption.NodeName, consts.DriverName)
	return nil
}

// ValidateMode ensures the checkpoint is compatible with the configured mode.
func (adp *AscendDraPlugin) ValidateMode(preset bool) error {
	return adp.state.ValidateMode(preset)
}

// PrepareResourceClaims is the kubelet DRA callback for allocating devices
// for one or more claims. It is idempotent: a previously prepared claim
// returns the same prepared devices from the checkpoint.
func (adp *AscendDraPlugin) PrepareResourceClaims(ctx context.Context, claims []*resourceapi.ResourceClaim) (map[types.UID]kubeletplugin.PrepareResult, error) {
	if len(claims) > 0 {
		hwlog.RunLog.Infof("PrepareResourceClaims is called, number of claims: %d", len(claims))
	}
	result := make(map[types.UID]kubeletplugin.PrepareResult)
	for _, claim := range claims {
		result[claim.UID] = adp.prepareResourceClaim(ctx, claim)
	}

	return result, nil
}

func (adp *AscendDraPlugin) prepareResourceClaim(_ context.Context, claim *resourceapi.ResourceClaim) kubeletplugin.PrepareResult {
	preparedDevices, err := adp.state.Prepare(claim)
	if err != nil {
		hwlog.RunLog.Errorf("prepare devices for claim %v failed: %v", claim.UID, err)
		return kubeletplugin.PrepareResult{
			Err: fmt.Errorf("error preparing devices for claim %v: %w", claim.UID, err),
		}
	}
	var prepared []kubeletplugin.Device
	for _, preparedDevice := range preparedDevices {
		var shareID *types.UID
		if preparedDevice.ShareID != "" {
			value := types.UID(preparedDevice.ShareID)
			shareID = &value
		}
		prepared = append(prepared, kubeletplugin.Device{
			Requests:     preparedDevice.GetRequestNames(),
			PoolName:     preparedDevice.GetPoolName(),
			DeviceName:   preparedDevice.GetDeviceName(),
			ShareID:      shareID,
			CDIDeviceIDs: preparedDevice.GetCdiDeviceIds(),
		})
	}
	hwlog.RunLog.Infof("Returning newly prepared devices for claim '%v', count=%d", claim.UID, len(prepared))
	for i, dev := range prepared {
		shareID := ""
		if dev.ShareID != nil {
			shareID = string(*dev.ShareID)
		}
		hwlog.RunLog.Infof("prepared[%d]: request=%v pool=%s device=%s shareID=%s cdi=%v",
			i, dev.Requests, dev.PoolName, dev.DeviceName, shareID, dev.CDIDeviceIDs)
	}
	return kubeletplugin.PrepareResult{Devices: prepared}
}

// UnprepareResourceClaims is the kubelet DRA callback for releasing the
// devices previously allocated to one or more claims. It is idempotent: a
// missing claim is a no-op.
func (adp *AscendDraPlugin) UnprepareResourceClaims(ctx context.Context, claims []kubeletplugin.NamespacedObject) (map[types.UID]error, error) {
	if len(claims) > 0 {
		hwlog.RunLog.Infof("UnprepareResourceClaims is called, number of claims: %d", len(claims))
	}
	result := make(map[types.UID]error)

	for _, claim := range claims {
		result[claim.UID] = adp.unprepareResourceClaim(ctx, claim)
	}

	return result, nil
}

func (adp *AscendDraPlugin) unprepareResourceClaim(_ context.Context, claim kubeletplugin.NamespacedObject) error {
	if err := adp.state.Unprepare(string(claim.UID)); err != nil {
		return fmt.Errorf("error unpreparing devices for claim %v: %w", claim.UID, err)
	}
	hwlog.RunLog.Infof("devices unprepared for claim %v", claim.UID)
	return nil
}

// HandleError reports a background error to the kubelet runtime handler.
// Recoverable errors (ErrRecoverable) are logged at warning level;
// otherwise the error is fatal, the plugin context is cancelled to shut
// the driver down.
func (adp *AscendDraPlugin) HandleError(ctx context.Context, err error, msg string) {
	utilruntime.HandleErrorWithContext(ctx, err, msg)
	if errors.Is(err, kubeletplugin.ErrRecoverable) {
		hwlog.RunLog.Warnf("recoverable background error: %s, err: %v", msg, err)
		return
	}
	hwlog.RunLog.Errorf("fatal background error: %s, err: %v", msg, err)
	if adp.cancelCtx != nil {
		adp.cancelCtx(fmt.Errorf("fatal background error: %w", err))
	}
}

// ReconcileStartup completes recovery before kubelet can call Prepare.
// It rebuilds CDI specs for checkpointed physical devices after a node reboot.
// Device names are the physical IDs discovered by the generation.
func (adp *AscendDraPlugin) ReconcileStartup(deviceNames map[string]struct{}) error {
	data, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	bootID := strings.TrimSpace(string(data))
	if err != nil {
		hwlog.RunLog.Warnf("read node boot ID failed; reconciling checkpoint: %v", err)
		bootID = ""
	}
	return adp.state.ReconcileStartup(deviceNames, bootID)
}
