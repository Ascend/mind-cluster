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
	"fmt"
	"strings"

	"volcano.sh/volcano/pkg/scheduler/api"
	"volcano.sh/volcano/pkg/scheduler/framework"

	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/common/util"
	"volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/plugin"
)

func validateMigrationRequest(migration *MigrationJob) error {
	if migration == nil {
		return fmt.Errorf("migration job is nil: %s", util.ArgumentError)
	}
	if ns, name, ok := strings.Cut(migration.JobID, "/"); !ok || ns == "" || name == "" {
		return fmt.Errorf("JobID %q is not a <namespace>/<name> key", migration.JobID)
	}
	if len(migration.RaBlockSet) == 0 {
		return fmt.Errorf("raBlockSet is empty")
	}
	seenPods := make(map[string]struct{})
	podCount := 0
	for i, raBlock := range migration.RaBlockSet {
		if raBlock == nil {
			return fmt.Errorf("raBlockSet[%d] is nil", i)
		}
		if len(raBlock.Source) == 0 {
			return fmt.Errorf("raBlockSet[%d] source is empty", i)
		}
		if len(raBlock.Target) == 0 {
			return fmt.Errorf("raBlockSet[%d] target is empty", i)
		}
		if len(raBlock.Source) != len(raBlock.Target) {
			return fmt.Errorf("raBlockSet[%d] source count %d != target count %d",
				i, len(raBlock.Source), len(raBlock.Target))
		}
		podCount += len(raBlock.Source)
		if podCount > maxMigrationPodsPerJob {
			return fmt.Errorf("raBlockSet lists %d migrating pods, exceeds maximum %d",
				podCount, maxMigrationPodsPerJob)
		}
		for j, source := range raBlock.Source {
			if source == nil {
				return fmt.Errorf("raBlockSet[%d].source[%d] is nil", i, j)
			}
			if source.NodeName == "" {
				return fmt.Errorf("raBlockSet[%d].source[%d] nodeName is empty", i, j)
			}
			if source.PodName == "" {
				return fmt.Errorf("raBlockSet[%d].source[%d] podName is empty", i, j)
			}
			target := raBlock.Target[j]
			if target == nil {
				return fmt.Errorf("raBlockSet[%d].target[%d] is nil", i, j)
			}
			if target.NodeName == "" {
				return fmt.Errorf("raBlockSet[%d].target[%d] nodeName is empty", i, j)
			}
			if source.NodeName == target.NodeName {
				return fmt.Errorf("raBlockSet[%d].source[%d] and target[%d] on same node %s",
					i, j, j, source.NodeName)
			}
			if _, dup := seenPods[source.PodName]; dup {
				return fmt.Errorf("raBlockSet[%d].source[%d] duplicate podName %s across blocks",
					i, j, source.PodName)
			}
			seenPods[source.PodName] = struct{}{}
		}
	}
	return nil
}

func validateUniqueJobIDs(jobs []*jobContext) error {
	seen := make(map[string]struct{}, len(jobs))
	for _, jc := range jobs {
		if _, dup := seen[jc.migration.JobID]; dup {
			return fmt.Errorf("duplicate JobID %q in request", jc.migration.JobID)
		}
		seen[jc.migration.JobID] = struct{}{}
	}
	return nil
}

func validateMigrationJob(env *plugin.ScheduleEnv, migration *MigrationJob) error {
	sJob, hasJob := env.Jobs[api.JobID(migration.JobID)]
	if !hasJob {
		return fmt.Errorf("job not found in ascend session (DRA, non-NPU or unsupported job)")
	}
	if sJob.NPUJob == nil || sJob.ReqNPUNum <= 0 {
		return fmt.Errorf("job does not request NPU resources")
	}
	return nil
}

// validateMigrationTasks checks every pod listed in the request is still on the
// reported source node; the request is rejected when it is stale.
func validateMigrationTasks(ssn *framework.Session, migration *MigrationJob) error {
	jobInfo, ok := ssn.Jobs[api.JobID(migration.JobID)]
	if !ok {
		return fmt.Errorf("job %s not found in session", migration.JobID)
	}
	for _, raBlock := range migration.RaBlockSet {
		for _, source := range raBlock.Source {
			task := findJobTask(jobInfo, source.PodName)
			if task == nil {
				return fmt.Errorf("source pod %s not found in job %s", source.PodName, migration.JobID)
			}
			if task.NodeName != source.NodeName {
				return fmt.Errorf("source pod %s is on node %s, request says %s",
					source.PodName, task.NodeName, source.NodeName)
			}
			if !isDefragNPUTask(task) {
				return fmt.Errorf("source pod %s is not a defrag NPU task", source.PodName)
			}
		}
	}
	return nil
}

// checkNodeHealth rejects nodes that are missing or unhealthy.
func checkNodeHealth(env *plugin.ScheduleEnv, nodeName string) error {
	node, ok := env.Nodes[nodeName]
	if !ok {
		return fmt.Errorf("node %s not found in cluster", nodeName)
	}
	if status := node.Annotation[util.NodeHealthyStatusKey]; status == util.NodeUnHealthy ||
		status == util.PreSeparateFaultCode {
		return fmt.Errorf("node %s is %s", nodeName, status)
	}
	if status := node.Annotation[util.SwitchNodeHealtyStatuskey]; status == util.NodeUnHealthy {
		return fmt.Errorf("node %s is unhealthy (switch)", nodeName)
	}
	return nil
}

func validateNodeSet(env *plugin.ScheduleEnv, nodes map[string]struct{}) error {
	if len(nodes) == 0 {
		return fmt.Errorf("target node set is empty")
	}
	for nodeName := range nodes {
		if err := checkNodeHealth(env, nodeName); err != nil {
			return fmt.Errorf("target node %s check failed: %w", nodeName, err)
		}
	}
	return nil
}

// validateRunPlacement validates every node of each job's target node set.
func validateRunPlacement(env *plugin.ScheduleEnv, run []*jobContext) error {
	for _, jc := range run {
		if err := validateNodeSet(env, jc.targetNodes); err != nil {
			return fmt.Errorf("job %s placement validation failed: %w", jc.migration.JobID, err)
		}
	}
	return nil
}

// validateRun rejects the whole round if any entry is invalid.
func validateRun(env *plugin.ScheduleEnv, ssn *framework.Session,
	run []*jobContext) error {
	if len(run) > maxMigrationJobs {
		return fmt.Errorf("request contains %d jobs, exceeds maximum %d", len(run), maxMigrationJobs)
	}
	if err := validateUniqueJobIDs(run); err != nil {
		return err
	}
	for _, jc := range run {
		if err := validateJob(env, ssn, jc); err != nil {
			jc.failureReason = err.Error()
			return err
		}
	}
	return nil
}

func validateJob(env *plugin.ScheduleEnv, ssn *framework.Session,
	jc *jobContext) error {
	migration := jc.migration
	if err := validateMigrationRequest(migration); err != nil {
		return fmt.Errorf("job %s request validation failed: %w", migration.JobID, err)
	}
	if err := validateMigrationJob(env, migration); err != nil {
		return fmt.Errorf("job %s rejected: %w", migration.JobID, err)
	}
	if err := validateMigrationTasks(ssn, migration); err != nil {
		return fmt.Errorf("job %s task validation failed: %w", migration.JobID, err)
	}
	return nil
}
