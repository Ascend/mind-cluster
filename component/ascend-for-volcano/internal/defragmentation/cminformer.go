/*
Copyright(C)2026. Huawei Technologies Co.,Ltd. All rights reserved.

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

package defragmentation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	v1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
	"k8s.io/klog/v2"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/k8s"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

type cmCacheEntry struct {
	client kubernetes.Interface
	cm     *v1.ConfigMap
	err    error
}

var (
	cmCacheMu         sync.RWMutex
	cmCache           *cmCacheEntry
	cmInformerOnce    sync.Once
	cmInformerEnabled = true
)

func defragNotFoundError() error {
	return apierrors.NewNotFound(schema.GroupResource{Resource: "configmaps"}, pinnedScheduleCMName)
}

func safeSetDefragNotFoundError(client kubernetes.Interface, force bool) {
	cmCacheMu.Lock()
	defer cmCacheMu.Unlock()
	if !force && cmCache != nil && cmCache.client == client {
		return
	}
	cmCache = &cmCacheEntry{client: client, err: defragNotFoundError()}
}

func startCMInformer(client kubernetes.Interface) {
	if !cmInformerEnabled {
		return
	}
	if client == nil {
		klog.V(util.LogErrorLev).Infof("defrag: start configmap informer failed: kube client is nil")
		return
	}
	cmInformerOnce.Do(func() {
		factory := informers.NewSharedInformerFactoryWithOptions(client, 0,
			informers.WithNamespace(pinnedScheduleCMNamespace),
			informers.WithTweakListOptions(func(options *metav1.ListOptions) {
				options.FieldSelector = fields.OneTermEqualSelector("metadata.name",
					pinnedScheduleCMName).String()
			}))
		informer := factory.Core().V1().ConfigMaps().Informer()
		informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
			AddFunc: func(obj interface{}) {
				storeDefragCM(client, obj)
			},
			UpdateFunc: func(_, newObj interface{}) {
				storeDefragCM(client, newObj)
			},
			DeleteFunc: func(_ interface{}) {
				safeSetDefragNotFoundError(client, true)
			},
		})
		stopCh := make(chan struct{})
		go func() {
			factory.Start(stopCh)
			if !cache.WaitForCacheSync(stopCh, informer.HasSynced) {
				klog.V(util.LogWarningLev).Infof("defrag: configmap informer cache sync failed")
				return
			}
			safeSetDefragNotFoundError(client, false)
			klog.V(util.LogInfoLev).Infof("defrag: configmap informer synced")
		}()
	})
}

func storeDefragCM(client kubernetes.Interface, obj interface{}) {
	cm, ok := obj.(*v1.ConfigMap)
	if !ok || cm == nil {
		return
	}
	cmCacheMu.Lock()
	cmCache = &cmCacheEntry{client: client, cm: cm.DeepCopy()}
	cmCacheMu.Unlock()
}

func loadDefragConfigMap(client kubernetes.Interface) (*v1.ConfigMap, error) {
	if client == nil {
		return nil, fmt.Errorf("kube client is nil: %s", util.ArgumentError)
	}
	cmCacheMu.RLock()
	entry := cmCache
	cmCacheMu.RUnlock()
	if entry != nil && entry.client == client {
		if entry.cm == nil {
			return nil, entry.err
		}
		return entry.cm.DeepCopy(), nil
	}
	return k8s.GetConfigMap(client, pinnedScheduleCMNamespace, pinnedScheduleCMName)
}

func writeDefragResponse(env *plugin.ScheduleEnv, response *DefragResponse) error {
	if response == nil {
		return fmt.Errorf("invalid arguments: %s", util.ArgumentError)
	}
	payload, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("marshal migration response failed: %w", err)
	}
	return patchDefragConfigMap(env, map[string]interface{}{
		"metadata": map[string]interface{}{"labels": map[string]string{enableLabel: "false"}},
		"data":     map[string]string{responseKey: string(payload)},
	})
}

func disableDefragRequest(env *plugin.ScheduleEnv) error {
	return patchDefragConfigMap(env, map[string]interface{}{
		"metadata": map[string]interface{}{"labels": map[string]string{enableLabel: "false"}},
	})
}

func patchDefragConfigMap(env *plugin.ScheduleEnv, patch map[string]interface{}) error {
	if env == nil || env.FrameAttr.KubeClient == nil {
		return fmt.Errorf("invalid arguments: %s", util.ArgumentError)
	}
	body, err := json.Marshal(patch)
	if err != nil {
		return fmt.Errorf("marshal ConfigMap patch failed: %w", err)
	}
	updated, err := env.FrameAttr.KubeClient.CoreV1().ConfigMaps(pinnedScheduleCMNamespace).
		Patch(context.TODO(), pinnedScheduleCMName, types.MergePatchType, body, metav1.PatchOptions{})
	if err != nil {
		return err
	}
	storeDefragCM(env.FrameAttr.KubeClient, updated)
	return nil
}

func parseMigrationJobs(cm *v1.ConfigMap, env *plugin.ScheduleEnv) ([]*MigrationJob, error) {
	if cm == nil {
		return nil, fmt.Errorf("request ConfigMap is nil: %s", util.ArgumentError)
	}
	requestStr := strings.TrimSpace(cm.Data[requestKey])
	if requestStr == "" {
		return nil, fmt.Errorf("request is empty")
	}
	var decoded []*MigrationJob
	if err := json.Unmarshal([]byte(requestStr), &decoded); err != nil {
		return nil, fmt.Errorf("unmarshal migration request failed: %w", err)
	}
	for _, job := range decoded {
		if job == nil {
			return nil, fmt.Errorf("request contains a null entry")
		}
		jobID, err := resolveMigrationJobID(env, job.JobID)
		if err != nil {
			return nil, err
		}
		job.JobID = jobID
	}
	if len(decoded) == 0 {
		return nil, fmt.Errorf("request contains no migration entries")
	}
	return decoded, nil
}

func resolveMigrationJobID(env *plugin.ScheduleEnv, raw string) (string, error) {
	key := strings.TrimSpace(raw)
	if key == "" {
		return "", fmt.Errorf("JobID is empty")
	}
	for id, sJob := range env.Jobs {
		if string(sJob.Owner.UID) == key {
			return string(id), nil
		}
	}
	return "", fmt.Errorf("job %q cannot be resolved in the ascend session: no job owns it", key)
}

// parseDefragResponse decodes the previous response, or nil if absent or invalid.
func parseDefragResponse(cm *v1.ConfigMap) *DefragResponse {
	if cm == nil || cm.Data[responseKey] == "" {
		return nil
	}
	var response DefragResponse
	if err := json.Unmarshal([]byte(cm.Data[responseKey]), &response); err != nil {
		klog.V(util.LogWarningLev).Infof("defrag: unmarshal migration response failed: %v", err)
		return nil
	}
	return &response
}

func buildRunResponse(run []*jobContext) *DefragResponse {
	response := &DefragResponse{
		Code:    responseOK,
		Details: DefragDetails{Message: "success"},
	}
	for _, jc := range run {
		message := "success"
		if jc.status != MigrationCompleted {
			message = jc.failureReason
			if message == "" {
				message = "migration failed"
			}
			response.Code = responseFailed
			response.Details.Message = "one or more migrations failed"
		}
		response.Jobs = append(response.Jobs, newJobResponse(jc, jc.status, message))
	}
	return response
}

func newJobResponse(jc *jobContext, status MigrationStatus, message string) JobResponse {
	return JobResponse{
		JobID:      jc.migration.JobID,
		Status:     status,
		RaBlockSet: jc.migration.RaBlockSet,
		Details:    DefragDetails{Message: message},
	}
}

func buildRejectResponse(run []*jobContext, err error) *DefragResponse {
	response := &DefragResponse{
		Code:    responseFailed,
		Details: DefragDetails{Message: err.Error()},
	}
	for _, jc := range run {
		message := jc.failureReason
		if message == "" {
			message = "migration aborted: another entry of the request is invalid"
		}
		response.Jobs = append(response.Jobs, newJobResponse(jc, MigrationFailed, message))
	}
	return response
}

func logFinalResponse(response *DefragResponse) {
	klog.V(util.LogErrorLev).Infof("defrag: the request ConfigMap is gone, final result: %+v", response)
}
