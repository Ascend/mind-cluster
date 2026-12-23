/*
Copyright 2024 Huawei Technologies Co., Ltd.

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

/*
Package common is common function or object of ranktable.
*/
package common

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"sort"
	"strconv"
	"sync"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	commonutils "ascend-common/common-utils/utils"
	mindxdlv1 "ascend-operator/pkg/api/v1"
	"ascend-operator/pkg/ranktable/generator"
	"ascend-operator/pkg/ranktable/utils"
	mindxdlutils "ascend-operator/pkg/utils"
)

const (
	defaultPerm   = 0644
	rankTableFile = "hccl.json"
	versionFile   = "version"
	decimal       = 10
	// Version1 is the version of ranktable v1.0.
	Version1 = "1.0"
	// Version1Dot2 is the version of ranktable v1.2
	Version1Dot2 = "1.2"
	// OnePodOneNode indicates that for a job all pods are on different node
	OnePodOneNode = "onePodOneNode"
	// RanktableStr the string of ranktable
	RanktableStr = "ranktable"
)

// BaseGenerator is the base struct for ranktable generator.
type BaseGenerator struct {
	dir            string
	path           string
	configmapExist utils.ConfigmapCheck
	timestamp      uint64
	cmStatus       utils.RankTableStatus
	fileStatus     utils.RankTableStatus
	// rtMu serializes rank table file and configmap writes of this generator,
	// statusMu protects the status fields (configmapExist/timestamp/cmStatus/fileStatus/Status).
	rtMu     sync.Mutex
	statusMu sync.RWMutex

	servers        *sync.Map
	rankTabler     generator.RankTableGenerator
	IsMindIEEPJob  bool `json:"-"`
	isSoftStrategy bool
	spBlockNum     int
	// needGenerate for A5
	needGenerate bool
	Status       utils.RankTableStatus `json:"status"`
	ServerList   []*Server             `json:"server_list,omitempty"`  // hccl_json server list
	ServerCount  string                `json:"server_count,omitempty"` // hccl_json server count
	Version      string                `json:"version,omitempty"`      // hccl_json version
}

// NewBaseGenerator is the constructor for BaseGenerator.
func NewBaseGenerator(job *mindxdlv1.AscendJob, version string, r generator.RankTableGenerator) *BaseGenerator {
	rankTableDir := utils.GenRankTableDir(job)
	return &BaseGenerator{
		dir:            rankTableDir,
		path:           path.Join(rankTableDir, rankTableFile),
		cmStatus:       utils.InitialRTStatus,
		fileStatus:     utils.InitialRTStatus,
		servers:        &sync.Map{},
		rankTabler:     r,
		Status:         utils.InitialRTStatus,
		ServerList:     []*Server{},
		Version:        version,
		IsMindIEEPJob:  mindxdlutils.IsMindIEEPJob(job),
		isSoftStrategy: mindxdlutils.IsSoftStrategyJob(job),
		needGenerate:   true,
	}
}

// GetTimeStamp is used to get the timestamp of the last update
func (r *BaseGenerator) GetTimeStamp() uint64 {
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	return r.timestamp
}

// SetTimeStamp is used to set the timestamp of the last update
func (r *BaseGenerator) SetTimeStamp(timestamp uint64) {
	r.statusMu.Lock()
	defer r.statusMu.Unlock()
	r.timestamp = timestamp
}

// Lock is used to access the permission of rank table operations
func (r *BaseGenerator) Lock() {
	r.rtMu.Lock()
}

// Unlock is used to release the permission of rank table operations
func (r *BaseGenerator) Unlock() {
	r.rtMu.Unlock()
}

// GetConfigmapExist is used to get the configmap exist status.
func (r *BaseGenerator) GetConfigmapExist() utils.ConfigmapCheck {
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	return r.configmapExist
}

// SetConfigmapExist is used to set the configmap exist status.
func (r *BaseGenerator) SetConfigmapExist(exist utils.ConfigmapCheck) {
	r.statusMu.Lock()
	defer r.statusMu.Unlock()
	r.configmapExist = exist
}

// SetStatus is used to set the status of ranktable.
func (r *BaseGenerator) SetStatus(status utils.RankTableStatus) {
	r.statusMu.Lock()
	defer r.statusMu.Unlock()
	r.Status = status
}

// GetStatus is used to get the status of ranktable.
func (r *BaseGenerator) GetStatus() utils.RankTableStatus {
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	return r.Status
}

// SetFileStatus is used to set the status of ranktable in file.
func (r *BaseGenerator) SetFileStatus(status utils.RankTableStatus) {
	r.statusMu.Lock()
	defer r.statusMu.Unlock()
	r.fileStatus = status
}

// GetFileStatus is used to get the status of ranktable in file.
func (r *BaseGenerator) GetFileStatus() utils.RankTableStatus {
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	return r.fileStatus
}

// SetConfigmapStatus is used to set the status of ranktable in configmap.
func (r *BaseGenerator) SetConfigmapStatus(status utils.RankTableStatus) {
	r.statusMu.Lock()
	defer r.statusMu.Unlock()
	r.cmStatus = status
}

// GetConfigmapStatus is used to get the status of ranktable in configmap.
func (r *BaseGenerator) GetConfigmapStatus() utils.RankTableStatus {
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	return r.cmStatus
}

// GetIsSoftStrategy get is soft strategy
func (r *BaseGenerator) GetIsSoftStrategy() bool {
	return r.isSoftStrategy
}

// GetSpBlockNum get sp block num
func (r *BaseGenerator) GetSpBlockNum() int {
	return r.spBlockNum
}

// SetSpBlockNum set sp block num
func (r *BaseGenerator) SetSpBlockNum(spBlockNum int) {
	r.spBlockNum = spBlockNum
}

// WriteToFile is used to write ranktable to file.
func (r *BaseGenerator) WriteToFile() error {
	if r.dir == "" {
		return nil
	}
	hwlog.RunLog.Infof("start write info into file: %s", r.path)
	if err := func() (err error) {
		f, err := os.OpenFile(r.path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, defaultPerm)
		if err != nil {
			return err
		}
		defer func() {
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
		}()
		_, err = commonutils.CheckPath(r.path)
		if err != nil {
			return err
		}
		rtStr, err := r.ToString()
		if err != nil {
			return err
		}
		if _, err = f.WriteString(rtStr); err != nil {
			return err
		}
		return nil
	}(); err != nil {
		return err
	}

	if err := os.Chmod(r.path, defaultPerm); err != nil {
		return err
	}
	hwlog.RunLog.Infof("write info into file: %s, and change mod to %d success", r.path, defaultPerm)
	if err := r.writeVersion(); err != nil {
		hwlog.RunLog.Errorf("failed to write version to file, err: %v", err)
		return err
	}
	return nil
}

func (r *BaseGenerator) writeVersion() error {
	versionPath := path.Join(r.dir, versionFile)
	if err := func() (err error) {
		f, err := os.OpenFile(versionPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, defaultPerm)
		if err != nil {
			return err
		}
		defer func() {
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
		}()
		_, err = commonutils.CheckPath(versionPath)
		if err != nil {
			return err
		}
		versionStr := strconv.FormatUint(r.GetTimeStamp(), decimal)
		if _, err = f.WriteString(versionStr); err != nil {
			return err
		}
		return nil
	}(); err != nil {
		return err
	}
	if err := os.Chmod(versionPath, defaultPerm); err != nil {
		return err
	}
	hwlog.RunLog.Infof("write version into file: %s, and change mod to 644 success", versionPath)
	return nil
}

// DeleteFile is used to delete ranktable file.
func (r *BaseGenerator) DeleteFile() error {
	hwlog.RunLog.Infof("delete file(%s)", r.path)
	rmErr := os.Remove(r.path)
	if rmErr != nil {
		return fmt.Errorf("failed to remove file(%s): %v", r.path, rmErr)
	}
	return nil
}

// ToString is used to get the string of ranktable.
func (r *BaseGenerator) ToString() (string, error) {
	// Status is marshaled here, so it must be read under statusMu like the other status accesses.
	r.statusMu.RLock()
	defer r.statusMu.RUnlock()
	b, err := json.Marshal(r.rankTabler)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// AddPod is used to add pod to ranktable.
func (r *BaseGenerator) AddPod(pod *corev1.Pod) error {
	instance, err := r.parseDeviceInfo(pod)
	if err != nil {
		return err
	}
	if instance == nil {
		return nil
	}

	// validate device IP for v1.0 and v1.2 scenarios
	if err := r.validateDeviceIP(instance); err != nil {
		return err
	}

	server, err := r.buildServerInfo(pod, instance)
	if err != nil {
		return err
	}

	r.servers.Store(pod.UID, server)
	return nil
}

// validateDeviceIP validates device IP based on ranktable version and sp-block num
// v1.0: must have valid IP
// v1.2: only need valid IP when sp-block num > 1 (cross logical super pod)
// v2.0: no IP validation needed
func (r *BaseGenerator) validateDeviceIP(instance *Instance) error {
	// check if IP validation is required
	needValidateIP := false
	if r.Version == Version1 {
		// v1.0 must have valid IP
		needValidateIP = true
	} else if r.Version == Version1Dot2 && r.GetSpBlockNum() > 1 {
		// v1.2 only need IP when sp-block num > 1 (cross logical super pod)
		needValidateIP = true
	}

	if !needValidateIP {
		return nil
	}

	// validate device IPs
	for _, device := range instance.Devices {
		if device.DeviceIP == api.DeviceIPErrorCodeStr {
			hwlog.RunLog.Errorf("device(%s) has invalid IP(%s) in version %s scenario",
				device.DeviceID, device.DeviceIP, r.Version)
			return fmt.Errorf("device(%s) has invalid IP(%s), cannot generate ranktable",
				device.DeviceID, device.DeviceIP)
		}
	}

	return nil
}

func (r *BaseGenerator) parseDeviceInfo(pod *corev1.Pod) (*Instance, error) {
	deviceInfo, ok := pod.Annotations[api.Pod910DeviceAnno]
	if !ok {
		deviceInfo, ok = pod.Annotations[api.PodNPUDeviceAnno]
	}
	if !ok {
		return nil, nil
	}
	var instance Instance
	if err := json.Unmarshal([]byte(deviceInfo), &instance); err != nil {
		hwlog.RunLog.Errorf("unmarshal pod(%s/%s) deviceInfo(%s) failed: %v",
			pod.Namespace, pod.Name, deviceInfo, err)
		return nil, err
	}
	hwlog.RunLog.Debugf("instance: %v", instance)
	return &instance, nil
}

func (r *BaseGenerator) buildServerInfo(pod *corev1.Pod, instance *Instance) (*Server, error) {
	if pod.Status.PodIP == "" {
		hwlog.RunLog.Errorf("pod(%s/%s) ip is empty", pod.Namespace, pod.Name)
		return nil, fmt.Errorf("pod(%s/%s) ip is empty", pod.Namespace, pod.Name)
	}

	rankIndex, err := strconv.Atoi(pod.Annotations[api.PodRankIndexAnno])
	if err != nil {
		hwlog.RunLog.Errorf("parse pod(%s/%s) rankIndex(%s) failed: %v",
			pod.Namespace, pod.Name, pod.Annotations[api.PodRankIndexAnno], err)
		return nil, err
	}

	// if all pods on different nodes, then server id is host ip. used in mindie EP.
	serverId := instance.ServerID
	if pod.Annotations != nil && pod.Annotations[OnePodOneNode] == "true" {
		serverId = instance.HostIp
	}
	server := &Server{
		ServerID:    serverId,
		HostIP:      instance.HostIp,
		ContainerIP: pod.Status.PodIP,
		DeviceList:  r.getDeviceList(instance.Devices, rankIndex),
	}

	r.setExtendedServerInfo(pod, server)
	return server, nil
}

func (r *BaseGenerator) getDeviceList(devices []Dev, rankIndex int) []*Device {
	deviceList := make([]*Device, 0, len(devices))
	rankFactor := len(devices)

	for index, device := range devices {
		var serverDevice Device
		serverDevice.DeviceID = device.DeviceID
		serverDevice.DeviceIP = device.DeviceIP
		serverDevice.RankID = strconv.Itoa(rankIndex*rankFactor + index)
		if r.Version == Version1Dot2 {
			serverDevice.SuperDeviceID = device.SuperDeviceID
		}
		deviceList = append(deviceList, &serverDevice)
	}
	return deviceList
}

func (r *BaseGenerator) setExtendedServerInfo(pod *corev1.Pod, server *Server) {
	if r.IsMindIEEPJob {
		server.Hardware = pod.Annotations[api.PodUsedHardwareTypeAnno]
		server.SuperPodID = pod.Annotations[api.SuperPodIDAnno]
	}
	if r.isSoftStrategy {
		server.SuperPodRank = pod.Annotations[mindxdlutils.SuperPodRankAnno]
	}
}

// DeletePod is used to delete pod from ranktable.
func (r *BaseGenerator) DeletePod() {
	r.servers = &sync.Map{}
	r.SetStatus(utils.InitialRTStatus)
}

// PodSetChanged checks whether the given pod set differs from the current servers stored in the generator.
func (r *BaseGenerator) PodSetChanged(pods []*corev1.Pod) bool {
	return PodUIDSetChanged(r.servers, pods)
}

// PodUIDSetChanged compares pod UIDs from a sync.Map against a pod slice to detect set changes.
func PodUIDSetChanged(m *sync.Map, pods []*corev1.Pod) bool {
	newUIDs := make(map[types.UID]struct{}, len(pods))
	for _, p := range pods {
		newUIDs[p.UID] = struct{}{}
	}
	oldCount := 0
	changed := false
	m.Range(func(key, _ interface{}) bool {
		oldCount++
		uid, ok := key.(types.UID)
		if !ok {
			changed = true
			return false
		}
		if _, ok := newUIDs[uid]; !ok {
			changed = true
			return false
		}
		return true
	})
	if changed || oldCount != len(pods) {
		return true
	}
	return false
}

// GatherServerList is used to gather server list.
func (r *BaseGenerator) GatherServerList() {
	r.ServerList = make([]*Server, 0)
	r.servers.Range(func(key, value interface{}) bool {
		server, ok := value.(*Server)
		if !ok {
			hwlog.RunLog.Errorf("ranktable server cache of pod(%v) holds unexpected type %T, skip it", key, value)
			return true
		}
		r.ServerList = append(r.ServerList, server)
		return true
	})

	sort.Slice(r.ServerList, func(i, j int) bool {
		ls1 := r.ServerList[i]
		ls2 := r.ServerList[j]
		if len(ls1.DeviceList) == 0 || len(ls2.DeviceList) == 0 {
			return false
		}
		iRankID, iErr := strconv.Atoi(ls1.DeviceList[0].RankID)
		jRankID, jErr := strconv.Atoi(ls2.DeviceList[0].RankID)
		if iErr != nil || jErr != nil {
			return false
		}
		return iRankID < jRankID
	})
	r.ServerCount = strconv.Itoa(len(r.ServerList))
}
