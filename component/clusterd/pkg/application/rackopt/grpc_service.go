/*
Copyright 2026 Huawei Technologies Co., Ltd.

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

// Package rackopt orchestrates super pod rack and virtual rack collection,
// Python optimization invocation and the resulting ConfigMap publishing.
package rackopt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/domain/pod"
	"clusterd/pkg/domain/rackopt"
	pbrackopt "clusterd/pkg/interface/grpc/rackopt"
	"clusterd/pkg/interface/kube"
)

const (
	optCmName              = "resource-optimization-invoke"
	optCmNamespace         = "volcano-system"
	optCmMigrationTasksKey = "migrationTasks"
	optCmLabelKey          = "mx-npu-superpod-optimize-consumer-cim"
	optCmLabelValue        = "true"

	codeOK  = 0
	codeErr = 1

	// pythonFrameworkPath is the directory inside the clusterd container that holds
	// the bridge script and the underlying Python analysis framework modules.
	pythonFrameworkPath = "/home/hwMindX/migration-analysis"
	// bridgeScriptPath is the bridge script executed by the Python interpreter.
	bridgeScriptPath = pythonFrameworkPath + "/rack_optimize_bridge.py"

	// pythonOptimizerTimeout bounds the Python optimization subprocess duration.
	pythonOptimizerTimeout = 60 * time.Second
	// pythonOptimizerMaxOutput bounds stdout/stderr to avoid unbounded memory growth.
	pythonOptimizerMaxOutput = 10 << 20
	// maxInvokeConfigMapSize bounds the invoke payload below the ConfigMap size limit.
	maxInvokeConfigMapSize = 1 << 20
)

// RackOptServer implements the RackOpt gRPC service.
type RackOptServer struct {
	pbrackopt.UnimplementedRackOptServer
}

// NewRackOptServer creates a RackOptServer.
func NewRackOptServer() *RackOptServer {
	return &RackOptServer{}
}

// GetSuperPodVirtualRacks collects the rack and virtual rack view and returns the migration plan.
func (s *RackOptServer) GetSuperPodVirtualRacks(ctx context.Context,
	req *pbrackopt.GetSuperPodVirtualRacksRequest) (*pbrackopt.GetSuperPodVirtualRacksResponse, error) {
	if req == nil || req.SuperPodId == "" {
		return &pbrackopt.GetSuperPodVirtualRacksResponse{Code: codeErr, Info: "superPodId is empty"}, nil
	}

	input, err := rackopt.Collect(req.SuperPodId)
	if err != nil {
		hwlog.RunLog.Errorf("collect super pod %s rack info failed: %v", req.SuperPodId, err)
		return &pbrackopt.GetSuperPodVirtualRacksResponse{Code: codeErr, Info: err.Error()}, nil
	}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		hwlog.RunLog.Errorf("marshal rack info input failed: %v", err)
		return &pbrackopt.GetSuperPodVirtualRacksResponse{Code: codeErr, Info: err.Error()}, nil
	}
	hwlog.RunLog.Infof("inputJSON is %v", string(inputJSON))

	resultJSON, err := callPythonOptimizer(ctx, inputJSON)
	if err != nil {
		hwlog.RunLog.Errorf("call python optimizer failed: %v", err)
		return &pbrackopt.GetSuperPodVirtualRacksResponse{Code: codeErr, Info: err.Error()}, nil
	}

	hwlog.RunLog.Infof("callPythonOptimizer result: %s", resultJSON)
	if err := writeInvokeConfigMap(input, resultJSON); err != nil {
		hwlog.RunLog.Errorf("write optimize invoke configmap failed: %v", err)
		return &pbrackopt.GetSuperPodVirtualRacksResponse{Code: codeErr, Info: err.Error()}, nil
	}

	return &pbrackopt.GetSuperPodVirtualRacksResponse{
		Code:       codeOK,
		Info:       "success",
		ResultJson: string(resultJSON),
	}, nil
}

// limitWriter caps the bytes written so a misbehaving child process cannot exhaust memory.
type limitWriter struct {
	buf bytes.Buffer
	max int
}

func (w *limitWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.max {
		return 0, fmt.Errorf("output exceeds limit %d", w.max)
	}
	return w.buf.Write(p)
}

func callPythonOptimizer(ctx context.Context, inputJSON []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, pythonOptimizerTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "python3", bridgeScriptPath)
	cmd.Env = pythonEnv()
	cmd.Stdin = bytes.NewReader(inputJSON)
	stdout := &limitWriter{max: pythonOptimizerMaxOutput}
	stderr := &limitWriter{max: pythonOptimizerMaxOutput}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("run python optimizer failed: %v, stderr: %s", err, stderr.buf.String())
	}
	return stdout.buf.Bytes(), nil
}

// pythonEnv returns the child process environment with PYTHONPATH extended by the
// framework directory, so the bridge script can import the analysis modules
// regardless of the clusterd working directory.
func pythonEnv() []string {
	pythonPath := pythonFrameworkPath
	env := make([]string, 0, len(os.Environ())+1)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "PYTHONPATH=") {
			if existing := strings.TrimPrefix(kv, "PYTHONPATH="); existing != "" {
				pythonPath += string(os.PathListSeparator) + existing
			}
			continue
		}
		env = append(env, kv)
	}
	return append(env, "PYTHONPATH="+pythonPath)
}

// migrationResult is the Python optimizer output.
type migrationResult struct {
	MigrationPlan []migrationPlan `json:"migrationPlan"`
}

type migrationPlan struct {
	JobId                 string `json:"jobId"`
	VirtualRackId         int    `json:"virtualRackId"`
	Size                  int    `json:"size"`
	SourceRack            string `json:"sourceRack"`
	OriginalServerIndexes []int  `json:"originalServerIndexes"`
	OriginalNpuIndexes    []int  `json:"originalNpuIndexes"`
	TargetRack            string `json:"targetRack"`
	NewServerIndexes      []int  `json:"newServerIndexes"`
	NewNpuIndexes         []int  `json:"newNpuIndexes"`
}

type cmNodeNpuRef struct {
	NodeName string `json:"nodeName"`
	NpuList  []int  `json:"npuList"`
	PodName  string `json:"podName"`
}

type cmRaBlockItem struct {
	Source     []cmNodeNpuRef `json:"source"`
	SourceRack string         `json:"sourceRack"`
	Target     []cmNodeNpuRef `json:"target"`
	TargetRack string         `json:"targetRack"`
}

type cmJobRequest struct {
	JobID        string          `json:"JobID"`
	JobName      string          `json:"jobName"`
	JobNamespace string          `json:"jobNamespace"`
	SuperPodId   string          `json:"superPodId"`
	RaBlockSet   []cmRaBlockItem `json:"raBlockSet"`
}

func writeInvokeConfigMap(input *rackopt.SuperPodRackInfo, resultJSON []byte) error {
	var result migrationResult
	if err := json.Unmarshal(resultJSON, &result); err != nil {
		return fmt.Errorf("unmarshal migration result failed: %v", err)
	}
	requests := buildInvokeRequest(input, result)
	data, err := json.Marshal(requests)
	if err != nil {
		return fmt.Errorf("marshal invoke request failed: %v", err)
	}
	if len(data) > maxInvokeConfigMapSize {
		return fmt.Errorf("invoke request size %d exceeds configmap limit %d", len(data), maxInvokeConfigMapSize)
	}
	label := map[string]string{optCmLabelKey: optCmLabelValue}
	return kube.UpdateOrCreateConfigMap(optCmName, optCmNamespace,
		map[string]string{optCmMigrationTasksKey: string(data)}, label)
}

func buildInvokeRequest(input *rackopt.SuperPodRackInfo, result migrationResult) []cmJobRequest {
	vrackByJob := make(map[string]map[int]*rackopt.VirtualRack, len(input.JobList))
	namespaceByJob := make(map[string]string, len(input.JobList))
	jobNameByJob := make(map[string]string, len(input.JobList))
	for _, job := range input.JobList {
		namespaceByJob[job.JobId] = job.Namespace
		jobNameByJob[job.JobId] = job.JobName
		byID := make(map[int]*rackopt.VirtualRack, len(job.VirtualRackList))
		for i := range job.VirtualRackList {
			vrack := &job.VirtualRackList[i]
			byID[vrack.VirtualRackId] = vrack
		}
		vrackByJob[job.JobId] = byID
	}
	rackByID := make(map[string][]rackopt.Server, len(input.RackList))
	for _, rack := range input.RackList {
		rackByID[rack.RackId] = rack.ServerList
	}

	podByNodeCache := make(map[string]map[string]string)
	raBlockByJob := make(map[string][]cmRaBlockItem)
	for _, plan := range result.MigrationPlan {
		vrack := vrackByJob[plan.JobId][plan.VirtualRackId]
		if vrack == nil {
			continue
		}
		podByNode, ok := podByNodeCache[plan.JobId]
		if !ok {
			podByNode = buildPodNameByNode(plan.JobId)
			podByNodeCache[plan.JobId] = podByNode
		}
		item := cmRaBlockItem{
			Source: buildNodeNpuRefs(rackByID[plan.SourceRack], plan.OriginalServerIndexes,
				plan.OriginalNpuIndexes, podByNode),
			SourceRack: plan.SourceRack,
			Target: buildNodeNpuRefs(rackByID[plan.TargetRack], plan.NewServerIndexes,
				plan.NewNpuIndexes, podByNode),
			TargetRack: plan.TargetRack,
		}
		raBlockByJob[plan.JobId] = append(raBlockByJob[plan.JobId], item)
	}

	requests := make([]cmJobRequest, 0, len(raBlockByJob))
	for jobID, blocks := range raBlockByJob {
		requests = append(requests, cmJobRequest{
			JobID:        jobID,
			JobName:      jobNameByJob[jobID],
			JobNamespace: namespaceByJob[jobID],
			SuperPodId:   input.SuperPodId,
			RaBlockSet:   blocks,
		})
	}
	return requests
}

// buildNodeNpuRefs maps rack-local server indexes to nodes and slices the flattened
// npu indexes equally across servers. The optimizer reports rack-local server indexes
// (0..7 within a rack), not server ids and not virtual-rack array indexes.
func buildNodeNpuRefs(serverList []rackopt.Server, serverIndexes, npuIndexes []int,
	podByNode map[string]string) []cmNodeNpuRef {
	if len(serverIndexes) == 0 {
		return nil
	}
	perNode := len(npuIndexes) / len(serverIndexes)
	refs := make([]cmNodeNpuRef, 0, len(serverIndexes))
	cursor := 0
	for _, idx := range serverIndexes {
		npuList := make([]int, 0, perNode)
		for i := 0; i < perNode && cursor < len(npuIndexes); i++ {
			npuList = append(npuList, npuIndexes[cursor])
			cursor++
		}
		if idx < 0 || idx >= len(serverList) {
			hwlog.RunLog.Warnf("server index %d out of rack range %d", idx, len(serverList))
			continue
		}
		refs = append(refs, cmNodeNpuRef{
			NodeName: serverList[idx].NodeName,
			NpuList:  npuList,
			PodName:  podByNode[serverList[idx].NodeName],
		})
	}
	return refs
}

func buildPodNameByNode(jobKey string) map[string]string {
	res := make(map[string]string)
	for _, p := range pod.GetPodByJobId(jobKey) {
		if p.Spec.NodeName != "" {
			res[p.Spec.NodeName] = p.Name
		}
	}
	return res
}
