/* Copyright 2024 Huawei Technologies Co., Ltd.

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

// Package containerruntime is the client for interacting with docker and containerd runtime
package containerruntime

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/containerd/containerd"
	apievents "github.com/containerd/containerd/api/events"
	"github.com/containerd/containerd/events"
	"github.com/containerd/containerd/namespaces"
	"github.com/containerd/typeurl/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"Ascend-device-plugin/pkg/duplicatedetector/types"
	"ascend-common/common-utils/hwlog"
)

type containerdClient struct {
	*ociClient
}

// NewContainerdClient creates a new containerd client
func NewContainerdClient(criEndpoint string, ociEndpoint string) (Client, error) {
	if err := checkSockFile(ociEndpoint); err != nil {
		return nil, err
	}
	if criEndpoint == "" {
		criEndpoint = ociEndpoint
	} else {
		if err := checkSockFile(criEndpoint); err != nil {
			return nil, err
		}
	}

	cli, err := containerd.New(criEndpoint)
	if err != nil {
		return nil, err
	}
	return &containerdClient{
		ociClient: &ociClient{client: cli},
	}, nil
}

// ParseAllContainers returns all containers in the system
func (c *containerdClient) ParseAllContainers(ctx context.Context) (map[string]*types.ContainerNPUInfo, error) {
	nss, err := c.client.NamespaceService().List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}
	containerInfos := make(map[string]*types.ContainerNPUInfo)
	skipped := 0
	for _, ns := range nss {
		nsCtx := namespaces.WithNamespace(ctx, ns)
		containers, err := c.client.Containers(nsCtx)
		if err != nil {
			hwlog.RunLog.Warnf("failed to list containers in namespace %s: %v", ns, err)
			continue
		}
		for _, ctr := range containers {
			info, err := c.ociClient.ParseSingleContainer(nsCtx, ctr.ID())
			if err != nil {
				if isScanCanceled(ctx, err) {
					hwlog.RunLog.Debugf("stop scanning containers in namespace %s: %v", ns, err)
					return nil, fmt.Errorf("container scan interrupted: %w", err)
				}
				if IsNotFound(err) {
					// a container stays in the metadata store after its task exits, this is expected
					skipped++
					hwlog.RunLog.Debugf("skip non-running container in namespace %s: %v", ns, err)
					continue
				}
				hwlog.RunLog.Warnf("failed to parse container %s in namespace %s: %v", ctr.ID(), ns, err)
				continue
			}
			info.Namespace = ns
			containerInfos[ctr.ID()] = info
		}
	}
	if skipped > 0 {
		hwlog.RunLog.Infof("skipped %d containers that have no running task", skipped)
	}
	return containerInfos, nil
}

// isScanCanceled reports whether the scan was interrupted by ctx cancellation or timeout.
// grpc turns ctx.Err() into a status error, and errors.Is(statusErr, context.Canceled) is always
// false because *status.Error only compares with another status error, so the context itself and
// the grpc status code are checked as well.
func isScanCanceled(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return true
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	code := status.Code(err)
	return code == codes.Canceled || code == codes.DeadlineExceeded
}

// WatchContainerEvents watches for container events and re-subscribes when the stream ends.
func (c *containerdClient) WatchContainerEvents(ctx context.Context, handler types.EventHandler) {
	delay := initialResubscribeDelay
	for {
		eventChan, errChan := c.client.EventService().Subscribe(ctx,
			`topic~="/tasks/start"`,
			`topic~="/tasks/exit"`,
		)
		if eventChan == nil || errChan == nil {
			hwlog.RunLog.Errorf("failed to subscribe events")
			return
		}
		err := c.watchEvents(ctx, eventChan, errChan, handler)
		if ctx.Err() != nil {
			return
		}
		hwlog.RunLog.Warnf("containerd event stream is terminated: %v, retry in %s", err, delay)
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, maxResubscribeDelay)
	}
}

// watchEvents dispatches events until the subscription ends or the context is cancelled. containerd
// reports the end of a subscription by sending the last error and closing the error channel, so the
// error channel has to be read with the ok flag to stop instead of spinning on nil values.
func (c *containerdClient) watchEvents(ctx context.Context, eventChan <-chan *events.Envelope,
	errChan <-chan error, handler types.EventHandler) error {
	for {
		select {
		case <-ctx.Done():
			if err := c.client.Close(); err != nil {
				hwlog.RunLog.Errorf("failed to close containerd client: %v", err)
			}
			return nil
		case envelope, ok := <-eventChan:
			if !ok {
				return errors.New("containerd event channel is closed")
			}
			c.handleEvent(envelope, handler)
		case err, ok := <-errChan:
			if !ok || err == nil {
				return errors.New("containerd event subscription is terminated")
			}
			return fmt.Errorf("containerd event subscription is terminated: %w", err)
		}
	}
}

func (c *containerdClient) handleEvent(envelope *events.Envelope, handler types.EventHandler) {
	if envelope.Event == nil {
		return
	}
	v, err := typeurl.UnmarshalAny(envelope.Event)
	if err != nil {
		hwlog.RunLog.Warnf("failed to unmarshal event: %v", err)
		return
	}
	switch event := v.(type) {
	case *apievents.TaskStart:
		handler(types.ContainerEvent{
			Type:        types.ContainerEventCreate,
			ContainerID: event.ContainerID,
			Namespace:   envelope.Namespace,
			Timestamp:   time.Now(),
		})
	case *apievents.TaskExit:
		// when task truly exited, event.ID is equal to event.ContainerID
		if event.ContainerID != event.ID {
			return
		}
		handler(types.ContainerEvent{
			Type:        types.ContainerEventDestroy,
			ContainerID: event.ContainerID,
			Namespace:   envelope.Namespace,
			Timestamp:   time.Now(),
		})
	default:
		hwlog.RunLog.Warnf("unknown event type: %T", event)
	}
}
