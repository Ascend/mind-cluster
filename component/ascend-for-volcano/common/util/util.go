/*
Copyright 2020-2025 Huawei Technologies Co., Ltd.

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
Package util is using for the total variable.
*/
package util

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"k8s.io/api/core/v1"
	"k8s.io/klog/v2"
	"volcano.sh/volcano/pkg/scheduler/api"
)

// ParseDevList
func ParseDevList(devStr, prefix string) map[int]struct{} {
	res := make(map[int]struct{})
	if len(devStr) == 0 {
		return res
	}
	for _, name := range strings.Split(devStr, ",") {
		ids := ChangeTopToIntArray(strings.TrimSpace(name), prefix)
		for _, id := range ids {
			res[id] = struct{}{}
		}
	}
	return res
}

// ChangeTopToIntArray Change npu card ids from string to int array.
func ChangeTopToIntArray(topStr string, npuCardPreName string) []int {
	topInt := make([]int, 0)
	var cardStr string
	var topStrArray []string

	if topStr == "" {
		return []int{}
	}

	topStrArray = strings.Split(topStr, ",")
	for _, cardStr = range topStrArray {
		// cannot use strings 's Trim
		v := strings.TrimPrefix(cardStr, npuCardPreName)
		cardInt, err := strconv.Atoi(v)
		if err != nil {
			klog.V(LogErrorLev).Infof("ChangeTopToIntArray conv failed %v.", err)
			continue
		}

		topInt = append(topInt, cardInt)
	}
	klog.V(LogDebugLev).Infof("ChangeTopToIntArray %v.", topInt)
	return topInt
}

// IsMapHasNPUResource Determines whether a target string exists in the map.
func IsMapHasNPUResource(resMap map[v1.ResourceName]float64, npuName string) bool {
	for k := range resMap {
		// must contain "huawei.com"
		if strings.Contains(string(k), npuName) {
			return true
		}
	}
	return false
}

// ChangeIntArrToStr Covert []int to string. Like [0,1] -> "Ascend910-0,Ascend910-1".
func ChangeIntArrToStr(top []int, npuCardPreName string) string {
	var tmp int
	var str string

	i := 0
	for i, tmp = range top {
		str += npuCardPreName + strconv.Itoa(tmp)
		if i+1 < len(top) {
			str += ","
		}
	}

	return str
}

// Max return the bigger one
func Max(x, y int) int {
	if x > y {
		return x
	}
	return y
}

// Min return the smaller one
func Min(x, y int) int {
	if x < y {
		return x
	}
	return y
}

// IsSliceContain judges whether keyword in targetSlice
func IsSliceContain(keyword interface{}, targetSlice interface{}) bool {
	if targetSlice == nil {
		klog.V(LogErrorLev).Infof("IsSliceContain :%s", ArgumentError)
		return false
	}
	kind := reflect.TypeOf(targetSlice).Kind()
	if kind != reflect.Slice && kind != reflect.Array {
		klog.V(LogErrorLev).Infof(
			"the input %#v of type %T isn't a slice or array", targetSlice, targetSlice)
		return false
	}

	v := reflect.ValueOf(targetSlice)
	m := make(map[interface{}]struct{}, v.Len())
	for j := 0; j < v.Len(); j++ {
		m[v.Index(j).Interface()] = struct{}{}
	}

	_, ok := m[keyword]
	return ok
}

// RemoveSliceDuplicateElement remove duplicate element in slice
func RemoveSliceDuplicateElement(languages []string) []string {
	result := make([]string, 0, len(languages))
	temp := map[string]struct{}{}
	for _, item := range languages {
		if _, ok := temp[item]; !ok {
			temp[item] = struct{}{}
			result = append(result, item)
		}
	}
	return result
}

// RemoveCommonElement remove common element from s1
func RemoveCommonElement(s1, s2 []int) []int {
	res := make([]int, 0)
	for _, e1 := range s1 {
		existFlag := false
		for _, e2 := range s2 {
			if e1 == e2 {
				existFlag = true
				break
			}
		}
		if !existFlag {
			res = append(res, e1)
		}
	}
	return res
}

// Add add resource
func (vResource *VResource) Add(resource VResource) {
	vResource.Aicore += resource.Aicore
	vResource.Aicpu += resource.Aicpu
}

// Sub sub resource
func (vResource *VResource) Sub(resource VResource) {
	vResource.Aicore -= resource.Aicore
	vResource.Aicpu -= resource.Aicpu
}

// BeGreater judge resource greater or equal to
func (vResource VResource) BeGreater(resource VResource) bool {
	return vResource.Aicore >= resource.Aicore && vResource.Aicpu >= resource.Aicpu
}

// ConvertErrSliceToError convert []error to one error.
func ConvertErrSliceToError(reErrors []error) error {
	var reE error

	for _, value := range reErrors {
		if reE == nil {
			reE = value
			continue
		}
		reE = fmt.Errorf("%s %s", reE, value)
	}

	return reE
}

// SafePrint safe print error
func SafePrint(args ...interface{}) string {
	msg := fmt.Sprint(args...)
	trimMsg := strings.Replace(msg, "\r", " ", -1)
	trimMsg = strings.Replace(trimMsg, "\n", " ", -1)
	return trimMsg
}

// ChangeNodesToNodeMaps change nodes slice into node maps
func ChangeNodesToNodeMaps(nodes []*api.NodeInfo) map[string]*api.NodeInfo {
	if len(nodes) == 0 {
		return nil
	}
	tmpNodes := make(map[string]*api.NodeInfo, len(nodes))
	for _, node := range nodes {
		tmpNodes[node.Name] = node
	}
	return tmpNodes
}

// CheckStrInSlice return whether str in string slice
func CheckStrInSlice(str string, slice []string) bool {
	for _, item := range slice {
		if item == str {
			return true
		}
	}
	return false
}

// IsNodeReady returns the node ready status
func IsNodeReady(node *v1.Node) bool {
	for _, cond := range node.Status.Conditions {
		if cond.Type == v1.NodeReady {
			return cond.Status == v1.ConditionTrue
		}
	}
	return false
}

// MakeDataHash check code for configmap
func MakeDataHash(data interface{}) string {
	var dataBuffer []byte
	if dataBuffer = MarshalData(data); len(dataBuffer) == 0 {
		return ""
	}
	h := sha256.New()
	if _, err := h.Write(dataBuffer); err != nil {
		klog.V(LogErrorLev).Info("hash data error")
		return ""
	}
	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}

// MarshalData get marshaled bytes from origin struct
func MarshalData(data interface{}) []byte {
	dataBuffer, err := json.Marshal(data)
	if err != nil {
		klog.V(LogErrorLev).Infof("marshal data err: %s", SafePrint(err))
		return nil
	}
	return dataBuffer
}

// SortByNumericValue sort string
func SortByNumericValue(s []string) {
	sort.Slice(s, func(i, j int) bool {
		num1, err1 := strconv.Atoi(s[i])
		if err1 != nil {
			klog.V(LogErrorLev).Infof("Atoi data err: %s", SafePrint(err1))
			return false
		}
		num2, err2 := strconv.Atoi(s[j])
		if err2 != nil {
			klog.V(LogErrorLev).Infof("Atoi data err: %s", SafePrint(err2))
			return true
		}
		return num1 >= num2
	})
}

// PtrInit return base type ptr
func PtrInit[T any](v T) *T { return &v }

// GetDeviceType get device type from dev list
func GetDeviceType(devList map[string]string) string {
	for key := range devList {
		if strings.HasPrefix(key, NPUCardName) {
			return NPULowerCase
		}
		if strings.Contains(key, Ascend910) {
			return Ascend910
		}
		if strings.Contains(key, Ascend310P) {
			return Ascend310P
		}
		if strings.Contains(key, Ascend310) {
			return Ascend310
		}
	}
	klog.V(LogDebugLev).Info("cannot decide device type from dev list")
	return Ascend910
}

// GetNodeDevListFromAnno get node device list from annotation
func GetNodeDevListFromAnno(nodeInfo *api.NodeInfo) ([]string, bool, error) {
	baseInfo, ok := GetAnnotationValue(nodeInfo.Node.Annotations, NPUBaseDevInfosAnnotation, BaseDeviceInfoKeyDeprecated)
	if !ok {
		str := fmt.Sprintf("node annotation[%s]&[%s] does not exist", NPUBaseDevInfosAnnotation, BaseDeviceInfoKeyDeprecated)
		klog.V(LogErrorLev).Infof("%s", str)
		return nil, false, fmt.Errorf("%s", str)
	}
	devIpMap := make(map[string]NpuBaseInfo)
	if err := json.Unmarshal([]byte(baseInfo), &devIpMap); err != nil {
		klog.V(LogErrorLev).Infof("unmarshal node device list failed, error: %v", err)
		return nil, false, errors.New("unmarshal node device list failed")
	}
	var nodeDevList = make([]string, 0)
	hasVnpu := false
	for devName := range devIpMap {
		splitDev := strings.Split(devName, "-")
		// remove vnpu card
		if len(splitDev) > DevSplitNum {
			hasVnpu = true
			continue
		}
		nodeDevList = append(nodeDevList, devName)
	}
	return nodeDevList, hasVnpu, nil
}

// GetActivePodUsedDevFromNode get active pod used device from node
func GetActivePodUsedDevFromNode(nodeInfo *api.NodeInfo, devType string) []string {
	var usedDev = make([]string, 0)
	for _, pod := range nodeInfo.Pods() {
		if pod.Status.Phase == v1.PodFailed || pod.Status.Phase == v1.PodSucceeded {
			continue
		}
		if err := CheckPodNameOrSpace(PodName, pod.GetName(), PodNameMaxLength); err != nil {
			klog.V(LogErrorLev).Infof("pod name is illegal, error: %v", err)
			continue
		}
		if err := CheckPodNameOrSpace(Namespace, pod.GetNamespace(), PodNameSpaceMaxLength); err != nil {
			klog.V(LogErrorLev).Infof("pod namespace is illegal, error: %v", err)
			continue
		}
		usedDev = append(usedDev, getActivePodUsedDev(pod, devType)...)
	}
	klog.V(LogDebugLev).Infof("nodeName: %s, usedDev: %v", nodeInfo.Name, usedDev)
	return usedDev
}

func getActivePodUsedDev(pod *v1.Pod, devType string) []string {
	usedDev, ok := pod.Annotations[AscendNPUPodRealUse]
	if !ok || len(usedDev) == 0 || len(usedDev) > PodAnnotationMaxLength {
		usedDev, ok = pod.Annotations[fmt.Sprintf("%s%s", HwPreName, devType)]
		if !ok || len(usedDev) == 0 || len(usedDev) > PodAnnotationMaxLength {
			return nil
		}
	}

	tmpDevList := strings.Split(usedDev, ",")
	if len(tmpDevList) == 0 || len(tmpDevList) > MaxDevicesNum {
		klog.V(LogErrorLev).Info("invalid device list length from annotation")
		return nil
	}
	return tmpDevList
}

// GetAvailableDevInfo get available device info from device list
func GetAvailableDevInfo(devList map[string]string) (string, []string) {
	availDevKey := HwPreName + GetDeviceType(devList)
	klog.V(LogDebugLev).Infof("available device key: %s", availDevKey)
	availDevStr := devList[availDevKey]
	if len(availDevStr) == 0 {
		return availDevKey, []string{}
	}
	availDevList := strings.Split(availDevStr, ",")
	klog.V(LogDebugLev).Infof("available device list: %v", availDevList)
	return availDevKey, availDevList
}

// GetUnhealthyDevInfo get unhealthy device info from device list
func GetUnhealthyDevInfo(devList map[string]string) (string, []string) {
	unHealthyKey := HwPreName + GetDeviceType(devList) + "-Unhealthy"
	klog.V(LogDebugLev).Infof("unhealthy device key: %s", unHealthyKey)
	unHealthyDevStr := devList[unHealthyKey]
	if len(unHealthyDevStr) == 0 {
		return unHealthyKey, []string{}
	}
	unHealthyDevList := strings.Split(unHealthyDevStr, ",")
	klog.V(LogDebugLev).Infof("unhealthy device list: %v", unHealthyDevList)
	return unHealthyKey, unHealthyDevList
}

// GetRecoveringDevInfo get recovering device info from device list
func GetRecoveringDevInfo(devList map[string]string) (string, []string) {
	recoveringKey := HwPreName + GetDeviceType(devList) + RecoveringSuffix
	klog.V(LogDebugLev).Infof("recovering device key: %s", recoveringKey)
	recoveringDevStr := devList[recoveringKey]
	if len(recoveringDevStr) == 0 {
		return recoveringKey, []string{}
	}
	recoveringDevList := strings.Split(recoveringDevStr, ",")
	klog.V(LogDebugLev).Infof("recovering device list: %v", recoveringDevList)
	return recoveringKey, recoveringDevList
}

// CheckPodNameOrSpace check pod name or pod namespace
func CheckPodNameOrSpace(checkItem, podParam string, maxLength int) error {
	if len(podParam) > maxLength {
		return fmt.Errorf("length %d is bigger than %d", len(podParam), maxLength)
	}

	pattern, ok := podRegexp[checkItem]
	if !ok {
		return errors.New("invalid check item")
	}
	if match := pattern.MatchString(podParam); !match {
		return errors.New("does not meet regex")
	}
	return nil
}

// IsNPUTask to judge the task either is NPU task or not.
func IsNPUTask(nT *api.TaskInfo) bool {
	if nT == nil || nT.Resreq == nil {
		return false
	}
	for k := range nT.Resreq.ScalarResources {
		if IsNPUResource(k) || IsStaticVnpuResource(k) {
			return true
		}
	}
	return false
}

// IsNPUResource check the resource is npu or not
func IsNPUResource(res v1.ResourceName) bool {
	return res == NPUCardName || res == NPU310CardName || res == NPU910CardName || res == NPU310PCardName || res == AscendNPUCore
}

// IsStaticVnpuResource reports whether res is a static segmentation vNPU resource
// name, e.g. huawei.com/Ascend910-2c.
func IsStaticVnpuResource(res v1.ResourceName) bool {
	return ascend910VirtualDevNameReg.MatchString(string(res)) || ascend310VirtualDevNameReg.MatchString(string(res))
}

// IsNPUDeviceInfoAnnotation reports whether key is an annotation maintained
// from the device info CM: a canonical NPU resource list or one of its health
// lists (-Unhealthy, -NetworkUnhealthy, -Fault, -Recovering). syncAnnotation
// rebuilds the node annotation map every session, while
// updateNPUNodeDeviceInfos re-merges the CM only when its UpdateTime advances,
// so these keys must be carried across sessions or they disappear until the
// device info changes.
func IsNPUDeviceInfoAnnotation(key string) bool {
	if IsNPUResource(v1.ResourceName(key)) {
		return true
	}
	if !strings.HasPrefix(key, HwPreName) {
		return false
	}
	return strings.HasSuffix(key, NPUUnhealthySuffix) ||
		strings.HasSuffix(key, NPUNetworkUnhealthy) ||
		strings.HasSuffix(key, DeviceFaultCmKeySuffix) ||
		strings.HasSuffix(key, RecoveringSuffix)
}

// IsDRATask reports whether the task requests devices through Kubernetes Dynamic Resource Allocation.
func IsDRATask(nT *api.TaskInfo) bool {
	if nT == nil || nT.Pod == nil {
		return false
	}
	return len(nT.Pod.Spec.ResourceClaims) > 0
}

// IsDRAJob reports whether any task of the job uses DRA.
func IsDRAJob(job *api.JobInfo) bool {
	if job == nil {
		return false
	}
	for _, task := range job.Tasks {
		if IsDRATask(task) {
			return true
		}
	}
	return false
}

// IsStrategyInSubHealthyStrategs to judge the subHealthyStrategy is in subHealthyStrategs or not.
func IsStrategyInSubHealthyStrategs(subHealthyStrategy string) bool {
	return CheckStrInSlice(subHealthyStrategy, subHealthyStrategs)
}

// IsFullDpuCardTask reports whether the task requests a FULL dpu card of the
// node's rdma/dpu resource family (count == DpuFullCardNum). It keeps the
// legacy full-card semantics for the old rdma paths; rescheduling and the
// chip-affinity gate use the unified IsDpuTask check instead.
func IsFullDpuCardTask(nT *api.TaskInfo, nodeAnnotation map[string]string) bool {
	if nT == nil || nT.Resreq == nil {
		return false
	}
	rdmaResSet := make(map[string]bool)
	for _, name := range DpuResourceNames(nodeAnnotation) {
		rdmaResSet[name] = true
	}
	for k, v := range nT.Resreq.ScalarResources {
		if rdmaResSet[string(k)] && int(v/NPUHexKilo) == DpuFullCardNum {
			return true
		}
	}
	return false
}

// IsRdmaTask is the deprecated compatibility alias of IsFullDpuCardTask, kept
// for the old rdma scheduling and rescheduling paths that still call it.
func IsRdmaTask(nT *api.TaskInfo, nodeAnnotation map[string]string) bool {
	return IsFullDpuCardTask(nT, nodeAnnotation)
}

// DpuResourceNames parses the node's huawei.com/dpu.resource.name annotation
// into the DPU scalar resource-name set. It is the authoritative definition of
// the node's DPU resource family; absent or empty annotation means the node
// reports no DPU resource.
func DpuResourceNames(nodeAnnotation map[string]string) []string {
	if nodeAnnotation == nil {
		return nil
	}
	raw, ok := nodeAnnotation[DpuResourceNameKey]
	if !ok || raw == "" {
		return nil
	}
	names := make([]string, 0)
	for _, name := range strings.Split(raw, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// IsDpuResourceName reports whether name is a DPU scalar resource of the node:
// it appears in huawei.com/dpu.resource.name and is NOT an NPU/vNPU resource.
// The explicit NPU/vNPU exclusion guards against a node mis-reporting an NPU
// family name inside the DPU resource annotation.
func IsDpuResourceName(name string, nodeAnnotation map[string]string) bool {
	if name == "" {
		return false
	}
	res := v1.ResourceName(name)
	if IsNPUResource(res) || IsStaticVnpuResource(res) {
		return false
	}
	for _, dpuName := range DpuResourceNames(nodeAnnotation) {
		if dpuName == name {
			return true
		}
	}
	return false
}

// IsDpuTask reports whether the task requests ANY dpu resource, regardless of
// the count. The full-card variant IsFullDpuCardTask keeps the legacy semantics
// for the old rdma paths; rescheduling and the chip-affinity gate use this
// unified check.
func IsDpuTask(nT *api.TaskInfo, nodeAnnotation map[string]string) bool {
	if nT == nil || nT.Resreq == nil || nodeAnnotation == nil {
		return false
	}
	for _, name := range DpuResourceNames(nodeAnnotation) {
		if _, ok := nT.Resreq.ScalarResources[v1.ResourceName(name)]; ok {
			return true
		}
	}
	return false
}

// GetTaskAllocatedDpuResNames returns the dpu resource names requested by the task among
// those registered on the node annotation. Different from IsRdmaTask, a partial request is
// also counted. It returns nil when the task requests none of them.
func GetTaskAllocatedDpuResNames(nT *api.TaskInfo, nodeAnnotation map[string]string) []string {
	if nT == nil || nT.Resreq == nil || nodeAnnotation == nil {
		return nil
	}
	var allocated []string
	for _, name := range DpuResourceNames(nodeAnnotation) {
		if _, exist := nT.Resreq.ScalarResources[v1.ResourceName(name)]; exist {
			allocated = append(allocated, name)
		}
	}
	return allocated
}

// GetLabelValue reads label value from map, trying keys in priority order (front to back).
// Returns the label value and a bool indicating whether the value was found.
func GetLabelValue(labels map[string]string, keys ...string) (string, bool) {
	if labels == nil {
		return "", false
	}
	for _, key := range keys {
		if val, ok := labels[key]; ok && val != "" {
			return strings.Trim(val, " "), true
		}
	}
	return "", false
}

// GetAnnotationValue reads annotation value from map, trying keys in priority order (front to back).
// Returns the annotation value and a bool indicating whether the value was found.
func GetAnnotationValue(annotations map[string]string, keys ...string) (string, bool) {
	if annotations == nil {
		return "", false
	}
	for _, key := range keys {
		if val, ok := annotations[key]; ok && val != "" {
			return strings.Trim(val, " "), true
		}
	}
	return "", false
}

// GetNodeLabel reads label value from node, trying keys in priority order (front to back).
// Returns the label value and a bool indicating whether the value was found.
func GetNodeLabel(node *v1.Node, keys ...string) (string, bool) {
	if node == nil {
		return "", false
	}
	return GetLabelValue(node.Labels, keys...)
}

// GetNodeAnnotation reads annotation value from node, trying keys in priority order (front to back).
// Returns the annotation value and a bool indicating whether the value was found.
func GetNodeAnnotation(node *v1.Node, keys ...string) (string, bool) {
	if node == nil {
		return "", false
	}
	return GetAnnotationValue(node.Annotations, keys...)
}

// SanitizeLabelValue sanitizes a label value to conform to K8s label value regex.
func SanitizeLabelValue(value string) string {
	invalidRegex := regexp.MustCompile(labelSanitizeRegex)
	sanitized := invalidRegex.ReplaceAllString(value, "")
	spaceRegex := regexp.MustCompile(` +`)
	sanitized = spaceRegex.ReplaceAllString(sanitized, "-")
	return sanitized
}

func GetAllocatedChipIDsFromPod(pod *v1.Pod) []int {
	chipIDs := make([]int, 0)
	if pod == nil || pod.Annotations == nil {
		return chipIDs
	}
	annoPrefixToNpuPre := map[string]string{
		NPU910CardName:  NPU910CardNamePre,
		NPU310PCardName: NPU310PCardNamePre,
		NPU310CardName:  NPU310CardNamePre,
		Ascend910bName:  NPU910CardNamePre,
		NPUCardName:     NPUCardNamePre,
	}
	for annoKey, npuPre := range annoPrefixToNpuPre {
		if topStr, ok := pod.Annotations[annoKey]; ok && topStr != "" {
			chipIDs = ChangeTopToIntArray(topStr, npuPre)
			if len(chipIDs) > 0 {
				return chipIDs
			}
		}
	}
	return chipIDs
}
