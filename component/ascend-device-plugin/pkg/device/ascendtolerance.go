/* Copyright 2023 Huawei Technologies Co., Ltd.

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

// Package device a series of device function
package device

import (
	"ascend-common/api"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/util/workqueue"

	"Ascend-device-plugin/pkg/common"
	"Ascend-device-plugin/pkg/kubeclient"
	"ascend-common/common-utils/hwlog"
)

// HotResetManager hot reset manager
type HotResetManager interface {
	SyncResetCM(context.Context, *kubeclient.ClientK8s)
	GetCMFromCache(string) (*v1.ConfigMap, error)
}

// HotResetTools hot reset tool
type HotResetTools struct {
	queue            workqueue.RateLimitingInterface
	podIndexer       cache.Indexer
	cmIndexer        cache.Indexer
	jobs             map[string]string
	noResetCmPodKeys map[string]struct{}
}

// NewHotResetManager create HotResetManager and init data
func NewHotResetManager(deviceNum int, boardId uint32) HotResetManager {
	if getResetDevNumOnce(deviceNum, boardId) == 0 {
		return nil
	}
	return &HotResetTools{
		jobs:             map[string]string{},
		noResetCmPodKeys: map[string]struct{}{},
	}
}

// getResetDevNumOnce get reset device num at a time.
// 910 and 910A2 device reset by ring, 910A3 reset all devices on the node
func getResetDevNumOnce(deviceNum int, boardId uint32) int {
	var resetDevNumOnce int
	switch common.ParamOption.RealCardType {
	case api.Ascend910A:
		resetDevNumOnce = common.Ascend910RingsNum
	case api.Ascend910B:
		if boardId == common.A300IA2BoardId || boardId == common.A300IA2GB64BoardId ||
			boardId == common.A800IA2NoneHccsBoardId || boardId == common.A800IA2NoneHccsBoardIdOld {
			resetDevNumOnce = common.Ascend910BRingsNumInfer
		} else if deviceNum > common.Ascend910BRingsNumTrain {
			resetDevNumOnce = common.A200TA2RingsNum
		} else {
			resetDevNumOnce = common.Ascend910BRingsNumTrain
		}
	case api.Ascend910A3:
		// 900A3 device, deviceNum is 16; 9000A3 device, deviceNum is 8
		resetDevNumOnce = deviceNum
	case api.Ascend910A5:
		resetDevNumOnce = common.Ascend910A5RingsNum
	case api.Ascend960:
		resetDevNumOnce = common.Ascend960RingsNum
	default:
		hwlog.RunLog.Error("only 910 device support grace tolerance")
	}
	return resetDevNumOnce
}

// SyncResetCM sync reset-cm event
func (hrt *HotResetTools) SyncResetCM(ctx context.Context, client *kubeclient.ClientK8s) {
	if client == nil {
		hwlog.RunLog.Error("client is nil, skip SyncResetCM")
		return
	}
	cmFactory := informers.NewSharedInformerFactoryWithOptions(client.Clientset, 0,
		informers.WithTweakListOptions(func(options *metav1.ListOptions) {
			options.LabelSelector = labels.SelectorFromSet(labels.Set{"reset": "true"}).String()
		}),
	)
	cmInformer := cmFactory.Core().V1().ConfigMaps().Informer()
	cmInformer.AddEventHandler(client.ResourceEventHandler(kubeclient.CMResource, checkConfigMap))
	go cmInformer.Run(ctx.Done())

	hrt.queue = client.Queue
	hrt.cmIndexer = cmInformer.GetIndexer()

	// client.Queue is shared with the pod informer's event handler (see initPodInformer).
	// In both apiserver and kubelet modes PodInformer is non-nil and pod events are
	// enqueued, so podIndexer must be set for handlePodEvent/getPodFromCache to work.
	// The nil-guard exists only for safety in environments where InitPodInformer has
	// not yet run.
	syncs := []cache.InformerSynced{cmInformer.HasSynced}
	if client.PodInformer != nil {
		hrt.podIndexer = client.PodInformer.GetIndexer()
		syncs = append(syncs, client.PodInformer.HasSynced)
	}
	cache.WaitForCacheSync(ctx.Done(), syncs...)

	go hrt.run()

	go func() {
		<-ctx.Done()
		hrt.queue.ShutDown()
	}()
}

func (hrt *HotResetTools) run() {
	hwlog.RunLog.Info("starting handle reset-cm event")
	for hrt.processNextWorkItem() {
	}
}

func (hrt *HotResetTools) processNextWorkItem() bool {
	hwlog.RunLog.Debugf("queue length: %d", hrt.queue.Len())
	obj, shutdown := hrt.queue.Get()
	if shutdown {
		hwlog.RunLog.Error("shutdown, stop processing work queue")
		return false
	}
	defer hrt.queue.Done(obj)
	_, ok := obj.(kubeclient.Event)
	if !ok {
		hrt.queue.Forget(obj)
		return true
	}
	hrt.handleEvent(obj)
	return true
}

func (hrt *HotResetTools) handleEvent(obj interface{}) {
	switch obj.(kubeclient.Event).Resource {
	case kubeclient.PodResource:
		hrt.handlePodEvent(obj)
	case kubeclient.CMResource:
		hrt.handleConfigMapEvent(obj)
	default:
		hrt.queue.Forget(obj)
		hwlog.RunLog.Errorf("unsupported resource: %s", obj.(kubeclient.Event).Resource)
	}
}

func (hrt *HotResetTools) handlePodEvent(obj interface{}) {
	switch obj.(kubeclient.Event).Type {
	case kubeclient.EventTypeAdd:
		hrt.handlePodAddEvent(obj)
	case kubeclient.EventTypeDelete:
		hrt.handlePodDeleteEvent(obj)
	default:
		hrt.queue.Forget(obj)
		hwlog.RunLog.Debugf("hotReset scene not watch %s event(%s)", obj.(kubeclient.Event).Resource,
			obj.(kubeclient.Event).Type)
	}
}

func (hrt *HotResetTools) handlePodAddEvent(obj interface{}) {
	event, ok := obj.(kubeclient.Event)
	if !ok {
		hwlog.RunLog.Error("get kubeclient event error")
		return
	}
	hwlog.RunLog.Debugf("handle pod(%s) %s event", event.Key, event.Type)
	pod, err := hrt.getPodFromCache(event.Key)
	if err != nil {
		hwlog.RunLog.Warn(err)
		if hrt.queue.NumRequeues(obj) < common.MaxPodEventRetryTimes {
			hrt.queue.AddRateLimited(obj)
		} else {
			hrt.queue.Forget(obj)
		}
		return
	}
	jobName := common.GetJobNameOfPod(pod)
	if jobName == "" {
		hwlog.RunLog.Warnf("pod(%s) is not a hot reset job pod, skip", event.Key)
		hrt.queue.Forget(obj)
		return
	}
	hrt.jobs[event.Key] = jobName
	hrt.writeCmToFileWhilePodAdd(pod, event)
	hrt.queue.Forget(obj)
}

func (hrt *HotResetTools) writeCmToFileWhilePodAdd(pod *v1.Pod, event kubeclient.Event) {
	if pod == nil {
		return
	}
	podNameSpace := pod.GetNamespace()
	jobName := common.GetJobNameOfPod(pod)
	dataTraceDir := fmt.Sprintf("%s/%s", common.DataTraceConfigDir, podNameSpace+"."+common.DataTraceCmPrefix+jobName)
	resetDir := common.GenResetDirName(podNameSpace, common.ResetInfoCMNamePrefix+jobName)
	if err := os.MkdirAll(dataTraceDir, common.DefaultPerm); err != nil {
		hwlog.RunLog.Warnf("failed to create data trace configmap dir for pod %s, err: %v", pod.Name, err)
	}
	if err := os.MkdirAll(resetDir, common.DefaultPerm); err != nil {
		hwlog.RunLog.Warnf("failed to create reset configmap dir for pod %s, err: %v", pod.Name, err)
	}

	dataTraceCm, err := hrt.GetCMFromCache(pod.GetNamespace() + "/" + common.DataTraceCmPrefix + jobName)
	if err != nil {
		hwlog.RunLog.Warnf("failed to get cm cache for pod %s", pod.Name)
	} else {
		if err := hrt.writeCMToFile(dataTraceCm); err != nil {
			hwlog.RunLog.Errorf("failed to write cm(%s) to file, err: %v", dataTraceCm.Name, err)
		}
	}

	resetCm, err := hrt.GetCMFromCache(pod.GetNamespace() + "/" + common.ResetInfoCMNamePrefix + jobName)
	if err != nil {
		_, ok := hrt.noResetCmPodKeys[event.Key]
		if !ok {
			hwlog.RunLog.Warn(err)
			hrt.noResetCmPodKeys[event.Key] = struct{}{}
		}
	} else {
		if err := hrt.writeCMToFile(resetCm); err != nil {
			hwlog.RunLog.Errorf("failed to write cm(%s) to file, err: %v", resetCm.Name, err)
		}
	}
}

func (hrt *HotResetTools) handlePodDeleteEvent(obj interface{}) {
	event, ok := obj.(kubeclient.Event)
	if !ok {
		hwlog.RunLog.Error("get kubeclient event error")
		return
	}
	hwlog.RunLog.Debugf("handle pod(%s) delete event", event.Key)
	if _, ok = hrt.noResetCmPodKeys[event.Key]; ok {
		delete(hrt.noResetCmPodKeys, event.Key)
	}
	jobName, ok := hrt.jobs[event.Key]
	if !ok {
		hwlog.RunLog.Warnf("pod(%s) is not a hot reset job pod, skip", event.Key)
		hrt.queue.Forget(obj)
		return
	}
	keySlice := strings.Split(event.Key, "/")
	if len(keySlice) != common.KeySliceLength {
		hwlog.RunLog.Errorf("pod(%s) is invalid", event.Key)
		hrt.queue.Forget(obj)
		return
	}
	namespace := keySlice[0]
	if rmErr := common.RemoveResetFileAndDir(namespace, common.ResetInfoCMNamePrefix+jobName); rmErr != nil {
		hwlog.RunLog.Errorf("failed to remove file: %v", rmErr)
	}
	if rmErr := common.RemoveDataTraceFileAndDir(namespace, jobName); rmErr != nil {
		hwlog.RunLog.Errorf("failed to remove file: %v", rmErr)
	}
	delete(hrt.jobs, event.Key)
	hrt.queue.Forget(obj)
}

func (hrt *HotResetTools) getPodFromCache(podKey string) (*v1.Pod, error) {
	item, exist, err := hrt.podIndexer.GetByKey(podKey)
	if err != nil || !exist {
		return nil, fmt.Errorf("get pod(%s) failed, err: %v, exist: %v", podKey, err, exist)
	}
	pod, ok := item.(*v1.Pod)
	if !ok {
		return nil, fmt.Errorf("convert pod(%s) failed", podKey)
	}
	return pod, nil
}

// GetCMFromCache get configmap from indexer cache
func (hrt *HotResetTools) GetCMFromCache(cmKey string) (*v1.ConfigMap, error) {
	item, exist, err := hrt.cmIndexer.GetByKey(cmKey)
	if err != nil || !exist {
		return nil, fmt.Errorf("get cm(%s) failed, err: %v, exist: %v", cmKey, err, exist)
	}
	cm, ok := item.(*v1.ConfigMap)
	if !ok {
		return nil, fmt.Errorf("convert pod(%s) failed", cmKey)
	}
	return cm, nil
}

func (hrt *HotResetTools) writeCMToFile(cm *v1.ConfigMap) error {
	if strings.HasPrefix(cm.Name, common.DataTraceCmPrefix) {
		dir := fmt.Sprintf("%s/%s", common.DataTraceConfigDir, cm.Namespace+"."+cm.Name)
		fileFullName := filepath.Join(dir, common.DataTraceCmProfilingSwitchKey)
		data, ok := cm.Data[common.DataTraceCmProfilingSwitchKey]
		if !ok {
			return fmt.Errorf("found cm %s, but without key %s",
				cm.Namespace+"."+cm.Name, common.DataTraceCmProfilingSwitchKey)
		}
		if err := common.WriteToFile(data, fileFullName); err != nil {
			return fmt.Errorf("failed to write file %s, err: %v", fileFullName, common.DataTraceCmProfilingSwitchKey)
		}
		hwlog.RunLog.Infof("successfully wrote file %s", fileFullName)
		return nil
	}
	if strings.HasPrefix(cm.Name, common.ResetInfoCMNamePrefix) {
		data, ok := cm.Data[common.ResetInfoCMDataKey]
		if !ok {
			return fmt.Errorf("cm(%s) data(%s) not exist", cm.Name, common.ResetInfoCMDataKey)
		}
		writeErr := common.WriteToFile(data, common.GenResetFileName(cm.Namespace, cm.Name))
		if writeErr != nil {
			return fmt.Errorf("failed to write data to file: %v", writeErr)
		}
		hwlog.RunLog.Debugf("write cm(%s) data(%s) to file success", cm.Name, data)

		restartType, ok := cm.Data[common.ResetInfoTypeKey]
		if ok {
			err := common.WriteToFile(restartType, common.GenResetTypeFileName(cm.Namespace, cm.Name))
			if err != nil {
				return fmt.Errorf("failed to write restartType to file: %v", err)
			}
			hwlog.RunLog.Debugf("write cm(%s) restartType(%s) to file success", cm.Name, restartType)
		}
	}
	return nil
}

func (hrt *HotResetTools) handleConfigMapEvent(obj interface{}) {
	switch obj.(kubeclient.Event).Type {
	case kubeclient.EventTypeAdd:
		hrt.handleCMUpdateEvent(obj)
	case kubeclient.EventTypeUpdate:
		hrt.handleCMUpdateEvent(obj)
	case kubeclient.EventTypeDelete:
		hrt.handleCMDeleteEvent(obj)
	default:
		hrt.queue.Forget(obj)
		hwlog.RunLog.Debugf("hotReset scene not watch %s event(%s)", obj.(kubeclient.Event).Resource,
			obj.(kubeclient.Event).Type)
	}
}

func (hrt *HotResetTools) handleCMUpdateEvent(obj interface{}) {
	event, ok := obj.(kubeclient.Event)
	if !ok {
		hwlog.RunLog.Error("get kube client event failed")
		return
	}
	hwlog.RunLog.Infof("handle cm(%s) update event", event.Key)
	cm, err := hrt.GetCMFromCache(event.Key)
	if err != nil {
		hwlog.RunLog.Errorf("get cm(%s) failed, err: %v", event.Key, err)
		hrt.queue.Forget(obj)
		return
	}
	if strings.HasPrefix(cm.Name, common.DataTraceCmPrefix) {
		dir := fmt.Sprintf("%s/%s", common.DataTraceConfigDir, cm.Namespace+"."+cm.Name)
		fileFullName := filepath.Join(dir, common.DataTraceCmProfilingSwitchKey)
		// if file is not created yet, will not deal with it, only when pod is sighted by this node
		// the file will be created in pod informer handler
		// then if the configmap is updated, this handler will update file
		if _, checkErr := os.Stat(dir); checkErr != nil {
			hwlog.RunLog.Debugf("check file(%s) failed, err: %v", dir, checkErr)
			hrt.queue.Forget(obj)
			return
		}
		if err = hrt.writeCmToFileSystem(cm, common.DataTraceCmProfilingSwitchKey, fileFullName, obj); err != nil {
			hwlog.RunLog.Error(err)
		}
		return
	}
	if strings.HasPrefix(cm.Name, common.ResetInfoCMNamePrefix) {
		dir := common.GenResetDirName(cm.Namespace, cm.Name)
		if _, checkErr := os.Stat(dir); checkErr != nil {
			hwlog.RunLog.Debugf("check file(%s) failed, err: %v", dir, checkErr)
			hrt.queue.Forget(obj)
			return
		}
		if err = hrt.writeCMToFile(cm); err != nil {
			hwlog.RunLog.Errorf("failed to write cm(%s) to file, err: %v", cm.Name, err)
			hrt.queue.AddRateLimited(obj)
			return
		}
	}
	hrt.queue.Forget(obj)
}

func (hrt *HotResetTools) handleCMDeleteEvent(obj interface{}) {
	event, ok := obj.(kubeclient.Event)
	if !ok {
		hwlog.RunLog.Errorf("get kube-client event failed")
		return
	}
	hwlog.RunLog.Debugf("handle cm(%s) delete event", event.Key)
	keySlice := strings.Split(event.Key, "/")
	if len(keySlice) != common.KeySliceLength {
		hrt.queue.Forget(obj)
		return
	}
	namespace, name := keySlice[0], keySlice[1]
	if strings.HasPrefix(name, common.ResetInfoCMNamePrefix) {
		file := common.GenResetFileName(namespace, name)
		rmErr := os.Remove(file)
		if rmErr != nil && !os.IsNotExist(rmErr) {
			hwlog.RunLog.Errorf("failed to remove file(%s): %v", file, rmErr)
		}
		typeFile := common.GenResetTypeFileName(namespace, name)
		rmErr = os.Remove(typeFile)
		if rmErr != nil && !os.IsNotExist(rmErr) {
			hwlog.RunLog.Errorf("failed to remove file(%s): %v", typeFile, rmErr)
		}
	}
	if strings.HasPrefix(name, common.DataTraceCmPrefix) {
		jobName := strings.TrimPrefix(name, common.DataTraceCmPrefix)
		dataTraceFileName := fmt.Sprintf("%s/%s/%s", common.DataTraceConfigDir,
			namespace+"."+common.DataTraceCmPrefix+jobName, common.DataTraceCmProfilingSwitchKey)
		hwlog.RunLog.Infof("will delete data trace file: %s", dataTraceFileName)
		if rmErr := os.Remove(dataTraceFileName); rmErr != nil && !os.IsNotExist(rmErr) {
			hwlog.RunLog.Errorf("failed to remove file(%s): %v", dataTraceFileName, rmErr)
		}
	}
	hrt.queue.Forget(obj)
}

// writeCmToFileSystem write the cm data cm.data[key] into filePath
func (hrt *HotResetTools) writeCmToFileSystem(cm *v1.ConfigMap, key, filePath string, obj interface{}) error {
	data, ok := cm.Data[key]
	if !ok {
		hwlog.RunLog.Warnf("found cm %s, but without key %s", cm.Namespace+"."+cm.Name, key)
		hrt.queue.Forget(obj)
		return fmt.Errorf("found cm %s, but without key %s", cm.Namespace+"."+cm.Name, key)
	}
	if err := common.WriteToFile(data, filePath); err != nil {
		hwlog.RunLog.Errorf("failed to write file: %s for cm: %s, err: %v", filePath,
			cm.Namespace+"."+cm.Name, err)
		hrt.queue.AddRateLimited(obj)
		return fmt.Errorf("failed to write file: %s for cm: %s, err: %v", filePath, cm.Namespace+"."+cm.Name, err)
	}
	hrt.queue.Forget(obj)
	return nil
}

func checkConfigMap(obj interface{}) bool {
	cm, ok := obj.(*v1.ConfigMap)
	if !ok {
		hwlog.RunLog.Debugf("Cannot convert to ConfigMap:%#v", obj)
		return false
	}
	return strings.HasPrefix(cm.Name, common.ResetInfoCMNamePrefix) || strings.HasPrefix(cm.Name, "data-trace-")
}
