# Querying Cluster and Job Status<a name="ZH-CN_TOPIC_00000026clusteropsquery01"></a>

In addition to fault diagnosis, ClusterOps Agent provides four types of read-only queries: faulty devices, isolated devices, cluster resources, and job status. You can obtain uniformly formatted query results with `kubectl clusterops`, without logging in to nodes or checking ConfigMaps one by one.

## Prerequisites<a name="sectionclusteropsqueryprereq"></a>

- Agent Core, Node Collector, and Kubectl Plugin have been installed and deployed. For the operations, see [Manual Installation](../../03_installation_guide/02_installation/01_manual_installation.md).
- kubectl has been installed on the local host, the kubeconfig has the permission to access the cluster, and `kubectl port-forward` is available (which depends on socat).
- Agent Core is running properly, and the ServiceAccount has the read-only permissions on the ConfigMaps and job CRs required for queries (`agent-core.yaml` already includes them by default; for the permission requirements, see [Query Tool APIs](../../06_api/21_clusterops_agent_tools.md#sectionclusteropstoolspermissions)).

## Viewing the Capability List<a name="sectionclusteropsquerycatalog"></a>

```shell
kubectl clusterops tools
```

The command outputs all tools currently registered by Agent Core and a summary of their input parameters. Add `--json` to view the complete descriptors (tool name, description, and input schema) to confirm parameter names and types.

## Querying Faulty Devices<a name="sectionclusteropsqueryfaulty"></a>

```shell
kubectl clusterops tool faulty_device
kubectl clusterops tool faulty_device --param node=worker-a
```

When `node` is not specified (defaults to `null`), the whole cluster is queried; when it is specified, only that node is queried. In table mode, the faulty device table and the node health table are output. The columns are described as follows.

| Column | Description |
|--|--|
| NODE | Node name |
| SOURCE | Record source: `devices` (device- or node-level faults), `switch` (switch alarms), `dpu` (DPU faults or node events), `public_faults` (public faults) |
| DEVICE | Device name. For node-level faults in the device summary, this column is empty; for the node summary under the `FaultDevList` path, it is the device ID |
| TYPE | Fault type (`fault_type`). When it is missing, the record category (`device_type`) is used, for example, `CardUnhealthy`, `NodeUnhealthy`, or `psu` |
| HANDLING | Fault handling level, for example, `SeparateNPU` or `PreSeparateNPU` |
| CODES | Fault code, one code per row |
| LAST_TIME | The most recent time of this fault code (UTC) |
| EXTRA | Associated information: for device records, `superpod=supernode ID/chassis ID/node position`; for DPU device records, `affected_npu=...` |

Example (the data is for reference only):

```text
NODE      SOURCE   DEVICE        TYPE             HANDLING      CODES      LAST_TIME                  EXTRA
worker-a  devices  Ascend910-3   CardUnhealthy    SeparateNPU   00776711   2026-11-09T02:11:26Z       superpod=1/0/3
NODE_HEALTH
NODE      STATUS
worker-a  UnHealthy
```

>[!NOTE]
>A record (including `NotHandleFault`) means that a fault was reported; it does not mean that the device has been isolated or cannot be scheduled. To check the isolation status, use `tool isolated_device`.
>When a node appears only because it has a health status, or only Switch/DPU/public fault records, no empty `devices` row is added.

## Querying Isolated Devices<a name="sectionclusteropsqueryisolated"></a>

```shell
kubectl clusterops tool isolated_device
kubectl clusterops tool isolated_device --param node=worker-a
```

In table mode, isolation records are output per device (no summary count is output):

```text
NODE      DEVICE        FAULT_LEVEL           FAULT_CODE   LAST_SEPARATE_TIME
worker-a  Ascend910-6   ManuallySeparateNPU   00776711     2026-11-09T02:11:26Z
```

| Column | Description |
|--|--|
| DEVICE | Name of the isolated device |
| FAULT_LEVEL | Isolation status (the original `FaultLevel` value in `Detail`), for example, `ManuallySeparateNPU` or `SilentFault`. Different levels of multiple details are joined with commas. When there is no valid detail, the value is `unknown` |
| FAULT_CODE | Fault code that triggered the isolation; multiple codes are joined with commas |
| LAST_SEPARATE_TIME | The most recent isolation or upgrade time (UTC) |

>[!NOTE]
>The isolation list comes only from `clusterd-manual-info-cm` of ClusterD and does not read `ManuallySeparateNPU` of the DP. Devices that only have `SeparateNPU`/`PreSeparateNPU` and are not in this list are not displayed.

## Querying Cluster Resources<a name="sectionclusteropsqueryresource"></a>

```shell
kubectl clusterops tool cluster_resource
kubectl clusterops tool cluster_resource --param node=worker-a
```

In table mode, details are output by node and by resource type (no cluster-wide summary is output):

```text
NODE      RESOURCE   CAPACITY   ALLOCATABLE   USED   IDLE   FAULT   ISOLATED
worker-a  cpu        128.0      120.0         2.0    118.0
worker-a  Ascend910  8          7             1      6      1       1
worker-b  Ascend910  8          8             0      8      0       0
```

| Column | Description |
|--|--|
| NODE | Node name |
| RESOURCE | Resource type: `cpu`, or the full-chip resource bucket `Ascend910`/`npu` (a node can have multiple buckets at the same time) |
| CAPACITY | The value of the resource in the Node `status.capacity`; CPU is counted in cores and NPU in chips |
| ALLOCATABLE | The value of the resource in the Node `status.allocatable` |
| USED | The sum of the `requests` of the regular containers of Running pods on the node. initContainers and limits are not counted, and the actual utilization is not read |
| IDLE | `allocatable−used`. It is empty when allocatable is unknown, and negative values are retained |
| FAULT / ISOLATED | Number of faulty chips / number of isolated chips. They are deduplicated by device identity and the two columns are independent of each other (the same chip can be counted in both). They are empty when the evidence is unknown, and are `0` when read successfully with no corresponding identity |

>[!NOTE]
>
>- `FAULT+ISOLATED` is not a split of `capacity−allocatable`, and the tool does not perform this "closure" check. Do not use these columns for hard assertions.
>- A failure to read the fault/isolation source only leaves the corresponding column empty, and the top-level status may still be `ok` (the status of this tool only checks the completeness of Node/Pod and resource fields). Check the agent-core logs for the specific cause.
>- Only nodes with supported full-chip resource keys are counted. Pure CPU nodes do not appear.

## Querying Job Status<a name="sectionclusteropsquerytask"></a>

```shell
kubectl clusterops tool task_status --param job=train-a
kubectl clusterops tool task_status --param job=train-a --param namespace=training
```

In table mode, the job row and the pod list are output:

```text
job: train-a ns=default type=acjob status=running
pod                status
train-a-worker-0   running
train-a-worker-1   running
```

| Field | Description |
|--|--|
| job/ns/type | Job name, namespace, and job type (`acjob`/`vcjob`, or `-` when it cannot be uniquely determined) |
| status | Job status: `running`, `completed`, `failed`, `pending`, or `unknown` |
| pod/status | Pod name and normalized status of the current job instance (`running`, `pending`, `completed`, `failed`, or `unknown`. When the pod status is `running` but the container is in `CrashLoopBackOff`, the status is displayed as is.) |

>[!NOTE]
>The task status is normalized only from the `status` of the acjob/vcjob object itself and is not inferred from pods. When the task object does not exist, task types with the same name conflict, or the status cannot be determined, `unknown` is displayed and the envelope is `partial`.

## Parameter Usage<a name="sectionclusteropsquerytool"></a>

`tool <name>` is the only entry point for service calls, and parameters are driven by the `input_schema` returned by the server. The common parameters and the syntax for multiple nodes and an empty scope are as follows:

```shell
kubectl clusterops tool faulty_device --param node=worker-a
kubectl clusterops tool faulty_device --param node=worker-a --param node=worker-b
kubectl clusterops tool isolated_device --param node=worker-a --param node=worker-b
kubectl clusterops tool isolated_device --params-json '{"node": []}'
kubectl clusterops tool task_status --param job=train-a --param namespace=training
kubectl clusterops tool diagnose --param job=train-a
```

- `--param NAME=VALUE` can be repeated, and the same name used multiple times means an array; `--params-json` passes a complete parameter object directly and is used for empty arrays, nested objects, and `null`. It is mutually exclusive with `--param`.
- Parameters are converted according to the `input_schema` returned by the server; unknown parameters and type errors are reported locally (exit code 2) and no request is sent.
- `node` set to `null` (the default) means the whole cluster, and `[]` means an explicit empty scope (which does not trigger a cluster-wide read). The `data.node` of a full result contains only the nodes in the current Node list; residual records of deleted nodes in the CM are not returned.
- An explicit `node` is first checked against the current cluster: if none of the nodes exist, an error is returned directly; if only some of them do not exist, the existing nodes are still queried and the missing nodes are reported in a consolidated entry in `errors[]`. When the Node list itself cannot be read (permission, timeout, or pagination interruption), `faulty_device`/`isolated_device` return empty node objects and are marked `partial`; `cluster_resource` is still handled according to its own Node/Pod read results.

## Understanding the Returned Result<a name="sectionclusteropsqueryresult"></a>

All queries return a unified structure: `request_id`, `tool`, `status`, `elapsed_ms`, `data`, and `errors` (six fields in total, with no `warnings`).

- `status=ok`: the read within this scope is complete and parsed correctly. An empty array or empty node object in `data` means that there are indeed no records in the scope.
- `status=partial`: the query was executed but the result is incomplete. Typical cases include: some nodes are not covered by device facts; an entry in the node summary cannot provide a usable health status; a sharded read fails; resource fields are missing; an explicit `node` contains nodes that do not belong to the current cluster (`errors[]` gives a consolidated `node <name1>,<name2> not found`, or `node <name> not found` for a single node); and the node scope cannot be determined because the Node list cannot be read (in which case the `data.node` of `faulty_device`/`isolated_device` is empty). When the data value of `cluster-info-node-cm` is an empty string, it means that there are currently no node-level faults, and it is not counted as a gap described above. Data that has been read is retained, and the causes of other gaps are recorded only in server logs.
- `status=error`: the tool did not complete (invalid parameters, tool not found, or internal exception), or **none** of the explicitly specified `node` values is in the cluster (`errors[0].message=all requested nodes were not found: node <name1>,<name2> not found`); `data` is `null`.

`--json` outputs the complete JSON for easy script processing. The exit codes are as follows.

| Scenario | Exit Code |
|--|--|
| Query succeeded (`ok`) | 0 |
| Query incomplete (`partial`) | 3 |
| Query failed (`error`) | 1 |
| Local parameter error | 2 |

Common return cases:

| Scenario | Behavior |
|--|--|
| Explicit empty scope (`node=[]`) | `status=ok`, the node object in `data` is empty, and the cluster is not read |
| Some nodes were not read or a shard is missing | `status=partial`, stderr prints `warning: partial result (request_id=...); see agent-core logs for the uncovered targets`, and the data that has been read is retained |
| The Node list cannot be read | `faulty_device`/`isolated_device`: `status=partial`, `data.node={}`, `errors=[]`; `cluster_resource` is handled according to its own Node/Pod read results and is also empty and marked `partial` when the read fails |
| Insufficient permissions | `status=partial` (data missing), `errors=[]`; the server logs record `SOURCE_FORBIDDEN` |
| None of the explicitly specified nodes exist | `status=error`, `errors[0].code=TARGET_NOT_FOUND`, message `all requested nodes were not found: node <name1>,<name2> not found`, `data=null` |
| Some of the explicitly specified nodes do not exist | `status=partial`, `errors[]` contains one consolidated entry `node <name1>,<name2> not found` (`node <name> not found` for a single node), and the existing nodes are returned normally |
| No node-level fault in the cluster (the data value of `cluster-info-node-cm` is an empty string) | `status=ok`, and `data.node` does not contain `node_health` |
| Some nodes have node-level faults | `status=ok`, the nodes with node-level fault records contain `node_health`, and the other nodes do not contain this field |
| The specified task does not exist | `task_status` returns `status=partial`, `data.status=unknown`, `pods=[]`; the server logs record `SOURCE_NOT_FOUND` |
| Parameter or tool error | `status=error`, `errors[].code` is `INVALID_ARGUMENT`, `TOOL_NOT_FOUND`, or `INTERNAL_ERROR` |

`errors[]` is non-empty when tool execution fails and when some of the explicitly specified `node` values do not exist; each entry contains `code`, `source_id`, `path`, `message`, and `retryable`. Other business-layer source problems (`SOURCE_*`) are written only to server logs and do not change the HTTP status.

## FAQ<a name="sectionclusteropsqueryfaq"></a>

| Symptom | Possible Cause | Suggestion |
|--|--|--|
| `status=partial` | Some nodes are not covered by device facts, an entry in the node summary cannot provide a usable health status, a sharded read fails, resource fields are missing, or the Node list cannot be read | The data that has been read is still for reference; check the agent-core logs by `tool` and time (business-layer logs do not contain `request_id`, so the `request_id` in the response cannot be used for searching directly) |
| Deleted nodes do not appear in the full query | Expected behavior: a full result returns only the nodes in the current Node list, and residual CMs do not participate in the query | Use `kubectl get nodes` to confirm whether the node still exists |
| `SOURCE_FORBIDDEN` appears in the server logs | The ServiceAccount of Agent Core lacks the read permission on the corresponding ConfigMap/Node/Pod | Check the ClusterRole and RoleBinding in `agent-core.yaml` and confirm that the read-only permission has been granted |
| `TARGET_NOT_FOUND` appears in the response `errors[]` | A node in the explicit `node` is not in the current cluster | If none of the nodes exist, the result is `error`; if only some do not exist, it is `partial`. Use `kubectl get nodes` to check the node names |
| `SOURCE_NOT_FOUND` appears in the server logs | The corresponding ConfigMap does not exist, or the task object does not exist | Check whether ClusterD/DP has written the corresponding CM; when querying a task, confirm the `namespace` |
| Local parameter error (exit code 2) | The parameter name, type, or value does not comply with the `input_schema` returned by the server | Run `kubectl clusterops tools --json` first to view the parameter definitions; for an explicit empty scope, use `--params-json '{"node": []}'` |
| `FAULT`/`ISOLATED` of `cluster_resource` is empty | The resource bucket has no attributable fault/isolation identity, the corresponding source cannot be read, or the Node scope cannot be determined | This is the normal behavior: the two columns are counted independently and are not split by `capacity−allocatable`; when the Node scope is unknown, `isolated` is null rather than 0. To check the isolation list, use `tool isolated_device` |
| The command reports a connection failure | `kubectl port-forward` is unavailable on the local host (socat is missing), or the local port is occupied | Install `socat`, release the occupied port, and confirm that the Agent Core pod is in `Running` state |
| The tool is reported as not found | The old hyphenated form is used, or the current Agent Core version does not provide this tool | Run `kubectl clusterops tools` to view the registered tool names; tool names are all in underscore form (for example, `isolated_device`) |

## References<a name="sectionclusteropsqueryref"></a>

- Interface contract (parameters, return fields, error codes, and behavior boundaries): [Query Tool APIs](../../06_api/21_clusterops_agent_tools.md)
- Diagnosis process and cache: [Using Fault Diagnosis](./03_using_fault_diagnosis.md)
