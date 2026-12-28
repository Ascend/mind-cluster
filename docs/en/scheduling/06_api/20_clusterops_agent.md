# Agent Core, Node Collector, and Kubectl Plugin<a name="ZH-CN_TOPIC_00000026ascendclusterops01"></a>

The ClusterOps Agent includes the following three components: Agent Core is the centralized control center for diagnosis, Node Collector is responsible for node log collection and parsing, and Kubectl Plugin provides the `kubectl ascend_diag` and `kubectl clusterops` command entries.

In addition to the diagnosis capability, Agent Core provides four read-only query tools (faulty device, isolated chip, cluster resource, and job status) and one wrapped diagnosis tool, which are exposed through `GET /tools` and `POST /tools/{name}`. For details, see [Query Tool APIs](21_clusterops_agent_tools.md).

- **Agent Core**: Deployed as a Deployment. It maintains the central relationship cache between jobs and Pods, delivers collection instructions to Node Collector on each node, aggregates the parsing output and calls ascend-fd diag to perform centralized diagnosis, and generates a diagnosis report.
- **Node Collector**: Deployed as a DaemonSet, one for each NPU node. It collects job logs from the host according to the collection contract, locally calls ascend-fd parse to complete cleansing, and reports the result.
- **Kubectl Plugin**: Implemented with the pure standard library. It reuses the local kubeconfig for authentication and accesses the Agent Core service through `kubectl port-forward`.

## ConfigMap Description<a name="sectionascendclusteropscm"></a>

### ConfigMaps Created by Agent Core

#### clusterops-pathmap

This ConfigMap resides in the `cluster-system` namespace, and its data key is `pathmap.json`. It records the mount pairs, env values, and host IPs of job Pods. When Agent Core restarts, it reads the content to restore the relationship data, and delivers the content together with the Pod list in the TriggerCollect instruction. The snapshot is written into shards in sequence (`clusterops-pathmap`, `clusterops-pathmap-1`...`clusterops-pathmap-N`; shard 1 is written after shard 0 is full, and so on; the number of shards is fixed at 100). Each shard does not exceed the 1 MB data upper limit of a ConfigMap.

**Table 1** clusterops-pathmap

<a name="tableclusteropspathmap"></a>

|Parameter|Description|
|--|--|
|profiles|Set of mount pairs of job Pods. The key is `profile_id` (the hash of the mount pair content), and the value is the mount pair list `pairs` (`host:container` format). Pods with the same mounts in the same job share one profile.|
|pods|Job Pod entries. The key is the Pod UID and the entry contains the following fields.|
|-profile|`profile_id` to which the Pod belongs.|
|-env|Literal `env` values of the Pod (`valueFrom` references are skipped), used to resolve env-type collection entities (such as `ASCEND_PROCESS_LOG_PATH`).|
|-pod_ip|Host IP of the Pod (hostIP; the Pod IP is used when hostIP is empty), used to match the plog directory on shared storage.|
|-namespace|Pod namespace.|
|-owner_name|Name of the job (CR) to which the Pod belongs.|
|-owner_uid|UID of the job (CR) to which the Pod belongs, used to clean up old instance entries when the job is rebuilt.|
|-deleted_at|Pod deletion timestamp. The value is `null` for a surviving Pod.|
|-shard|Shard number to which the entry belongs (internal routing field).|

#### agent-core-relcache

This ConfigMap resides in the `cluster-system` namespace, and its data key is `snapshot`. It stores the central relationship cache snapshot of jobs and Pods. When Agent Core restarts, it reads the content to restore the relationship data. The snapshot is written into shards in sequence (`agent-core-relcache`, `agent-core-relcache-1`...`agent-core-relcache-N`; shard 1 is written after shard 0 is full, and so on; the number of shards is fixed at 100). Each shard does not exceed the 1 MB data upper limit of a ConfigMap.

**Table 2** agent-core-relcache

<a name="tableagentcorerelcache"></a>

|Parameter|Description|
|--|--|
|pods|List of Pods. Each element contains the following fields.|
|-pod_name|Pod name.|
|-pod_uid|Pod UID.|
|-namespace|Pod namespace.|
|-node|Node where the Pod resides.|
|-host_ip|Host IP of the Pod, used to match the plog directory on shared storage.|
|-rank|Rank of the Pod in the job (from the `ascend/job-rank` or `rank` annotation).|
|-owner_name|Name of the job (CR) to which the Pod belongs.|
|-owner_uid|UID of the job (CR) to which the Pod belongs, used to clean up old instance entries when the job is rebuilt.|
|-deleted_at|Pod deletion timestamp. The value is `null` for a surviving Pod.|
|-phase|Current phase of the Pod. The value can be Pending, Running, Succeeded, Failed, or Unknown. The phase is determined by Kubernetes (kubelet) based on the container exit status and the restart policy and is written to `pod.status.phase`. Agent Core reads it through the watch mechanism: the phase is Succeeded when the exit codes of all containers are 0; the phase is Failed when the exit code of any container is not 0 or the container is terminated by the system (for example, due to OOM) and is not restarted.|
|-shard|Shard number to which the entry belongs (internal routing field).|

>[!NOTE]
>When Agent Core is started, it reads this snapshot to restore the job-to-Pod relationship data. During diagnosis, it queries this relationship table by job name to obtain the Pods and the nodes where they reside, and then delivers collection instructions to Node Collector on each node.

### Other Service-Related ConfigMaps/Secrets

**Table 3** Other service-related ConfigMaps/Secrets

|Resource|Namespace|Writer|Reader|Purpose|
|--|--|--|--|--|
|agent-core-task-crds|cluster-system|User|Agent Core|Job CR GVK configuration. Agent Core reads it once at startup and tracks only the Pods managed by these job CRs. When a job type is added, the GVK must also be added to this ConfigMap. For details, see [Configuring Job Types](../04_usage/14_clusterops_agent/01_configuring_task_crds.md).|
|collect-manifest|cluster-system|Kubectl Plugin (`kubectl ascend_diag --collect-manifest`)|Node Collector|Collection contract. Node Collector reads it for each collection. For details, see [Configuring Log Collection](../04_usage/14_clusterops_agent/02_configuring_log_collection.md).|
|llm-secret|mindx-dl|Kubectl Plugin (`kubectl clusterops --create-llm-config`)|Agent Core|LLM configuration (api-key, base-url, and model). Agent Core monitors it in real time. For details, see [Configuring and Clearing the LLM](../04_usage/14_clusterops_agent/04_configuring_llm.md).|

### Capacity and Historical Data Retention<a name="sectionascendclusteropscapacity"></a>

`relcache`/`pathmap` snapshots are stored by filling shards in sequence. After shard 0 is full, shard 1 is written, and so on. Total capacity is the number of shards multiplied by 1 MB, and the number of shards is fixed at 100 (total capacity = 100 MB). The upper limit of the local in-memory table is the same as the snapshot capacity, and the oldest entries are evicted first when the limit is exceeded.

Estimated at 8 cards per job, the amount of data that can be stored in 100 MB is as follows:

|Job Pod Form|Size of a Single Record|Records Storable in 100 MB|Jobs Storable|
|--|--|--|--|
|1 Pod per job, 8 cards per Pod|About 264 B|About 397,000|About 4 jobs with 100,000 cards|

- A single Ascend cluster supports up to 100,000 cards (about 12,500 nodes).
- The four jobs with 100,000 cards include the jobs retained within the default 7 days after deletion.
- Historical job expiration: Deleted Pod entries are retained for **7 days** by default (adjustable through the environment variable `POD_TTL` in `agent-core.yaml`). After expiration, they are deleted from the in-memory table and the sharded snapshots. When the memory usage exceeds the capacity upper limit, the oldest entries are evicted first.

## HTTP Interfaces<a name="sectionascendclusteropshttp"></a>

**Table 4** HTTP API summary

| Method | Path | Listener | API |
|------|------|------|------|
| POST | `/diag` | 9700 (CLI, in-cluster) | Diagnostic API |
| GET | `/tools` | 9700 (CLI, in-cluster) | Tool capability discovery |
| POST | `/tools/{name}` | 9700 (CLI, in-cluster) | Unified tool execution |
| POST | `/chat/stream` | 30443 (external, 9743 on the container side) | Chat API |
| POST | `/api/v1/auth/check` | 30443 (external, 9743 on the container side) | Token verification |
| GET | `/ui` | 30443 (external, 9743 on the container side) | WebUI entry |

>[!NOTE]
>
> The listener is the primary entry of the API: `/diag`, `/tools`, and `/tools/{name}` are mainly served on 9700 (in-cluster), and can also be accessed with a valid WebUI token through the service listener (30443, 9743 on the container side); `/chat/stream`, `/api/v1/auth/check`, and `/ui` are served only on the service listener and return 404 on 9700.

For details about the HTTP interfaces of Agent Core, see the sections below: [Diagnostic API](#sectionascendclusteropsdiag) (`POST /diag`), [Chat API](#sectionascendclusteropschat) (`POST /chat/stream`), [WebUI](#sectionascendclusteropswebui) (`GET /ui`), and [Shared Token Verification API](#sectionascendclusteropsauthtoken) (`POST /api/v1/auth/check`). Capability discovery and unified execution interfaces (`GET /tools` and `POST /tools/{name}`) are also provided. For the request/response contracts of the four read-only query tools and the diagnosis tool, see [Query Tool APIs](21_clusterops_agent_tools.md).

### Diagnostic API<a name="sectionascendclusteropsdiag"></a>

An API that triggers diagnosis at the job level. The `kubectl ascend_diag` plugin is a wrapper around this API.

**Table 5** Diagnostic API

| Item | Description |
|------|------|
| Path | `/diag` |
| Method | POST |
| Default port | 9700 |
| Protocol | HTTP |

**Table 6** Request parameters

| Parameter | Type | Mandatory | Description |
|------|------|------|------|
| job | string | Yes | Job name, that is, the job CR name. |
| namespace | string | No | Namespace where the job resides. The default value is `default`. |
| refresh | bool | No | Whether to ignore the cache and forcibly refresh. The default value is `false`. |

**Table 7** Response description

| Parameter | Type | Description |
|------|------|------|
| pods | array | Information about the Pods involved in the job. |
| collected | array | Collection and parsing results of each node (node, host_ip, success status, and so on). |
| diag_report | object | ascend-fd diagnosis report. |
| diag_report_text | string | Text of the deterministic diagnosis report (including supplementary notes such as incomplete nodes). |
| incomplete_nodes | array | List of nodes with incomplete collection. |
| empty_nodes | array | List of nodes from which no logs are collected. |
| final_text | string | Diagnosis report text, which is either an LLM intelligent summary or a deterministic diagnosis report. |
| error | string | Error information. This field exists when diagnosis fails (the job does not exist, collection fails, and so on). |
| cached | bool | Whether the cache is hit. |
| cached_note | string | Prompt information when the cache is hit. |
| llm_error | string | Reason why the LLM summarization failed. This field exists when an LLM is configured and the call fails. |

>[!NOTE]
>
> 9700 is an internal port of the cluster and is not exposed externally. From outside the cluster, call this API through Kubectl Plugin (`kubectl ascend_diag`, accessed through `kubectl port-forward`). For details, see [Kubectl Plugin](#sectionascendclusteropskubectl).

### Chat API<a name="sectionascendclusteropschat"></a>

The conversational O&M API of Agent Core, on which the WebUI is based. A single request sends one message and the response is a stream of SSE events. Requests with the same `session_id` reuse the same session memory. The request/response contract is as follows.

**Table 8** Chat API

| Item | Description |
|------|------|
| Path | `/chat/stream` |
| Method | POST |
| External port | 30443 (NodePort, 9743 on the container side; the same service listener as the WebUI and `/api/v1/*`). |
| Protocol | HTTPS |
| Authentication | The request header `Authorization: Bearer <shared WebUI token>`. The same token is used for WebUI login. |

**Table 9** Request parameters

| Parameter | Type | Mandatory | Description |
|------|------|------|------|
| session_id | string | Yes | Session key. Only `A-Z`, `a-z`, `0-9`, `_`, and `-` are allowed, up to 128 characters. |
| message | string | Yes | User message. The total number of UTF-8 bytes cannot exceed 16384. |

If parameter verification fails, 422 is returned, and the `detail` array describes the reason for each verification failure.

**Table 10** Response events (SSE)

Each frame consists of two lines: `event: <event name>` and `data: <JSON payload>` (heartbeat comment frames are the exception). The event sequence is `start` → (zero or more `token` events, or `tool_call` followed by `tool_result`, which may repeat for multiple rounds) → `done`. For a failed round, an `error` event is sent before `done`. Once the stream is established, the response is always HTTP 200, and success or failure is indicated by events; parameter verification failure returns 422, exceeding the rate limit returns 429, an uninitialized chat pipeline returns 503, and authentication failure returns HTTP 200 with a JSON error (see below).

| Event | Description |
|------|------|
| start | The round starts. The payload contains the echoed session_id. |
| token | Incremental text fragment output by the model. Concatenating them in order produces the answer. |
| tool_call | The agent initiates a tool call. |
| tool_result | The tool returns a result. If a single result exceeds 9000 characters, it is truncated and the truncation is declared in the result. |
| error | Failure description. The message is fixed: LLM not configured (with usage guidance), maximum number of inference steps exceeded, single-round timeout (1800 seconds), model service unavailable, and so on. |
| done | The final frame indicating the end of the round. |

Other stream behaviors:

- Heartbeat: During idle waiting, the server sends an SSE comment frame (`: keep-alive`, without `event`/`data` lines, which the client should ignore) every 15 seconds to prevent proxies from closing the connection due to an idle timeout.
- Authentication failure: If the token is missing or invalid, HTTP 200 and the JSON error body `{"ok": false, "error": {"code": "UNAUTHENTICATED", "message": "Shared token is invalid or missing"}}` are returned, the `X-WebUI-Auth` response header is `unauthenticated`, and the SSE stream is not entered.
- Session memory: It is stored only in the memory of the Agent Core process and is lost after the service restarts. While the process is alive, the same `session_id` continues the context; interrupted rounds are not replayed or resumed.

>[!NOTE]
>
> To call the API directly from outside the cluster, obtain the shared WebUI token first. For HTTPS access details, see [Secure HTTPS Access](../04_usage/14_clusterops_agent/07_https_access.md). For instructions on using the chat capability through the WebUI, see [Conversational O&M Using the WebUI](../04_usage/14_clusterops_agent/06_using_webui.md).

Example:

```shell
curl -kN -X POST https://<node IP>:30443/chat/stream \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <WebUI token>" \
  -d '{"session_id":"demo-1","message":"What tools are available in the cluster?"}'
```

### WebUI<a name="sectionascendclusteropswebui"></a>

The entry of the WebUI reference interface built into Agent Core. After accessing it in a browser and logging in, you can use the conversational O&M capability (which is based on the [Chat API](#sectionascendclusteropschat) above).

**Table 11** WebUI API

| Item | Description |
|------|------|
| Path | `/ui` (equivalent entries: `/ui/` and `/ui/index.html`). |
| Method | GET |
| External port | 30443 (NodePort, 9743 on the container side). |
| Protocol | HTTPS |
| Authentication | If no token is carried or the token is invalid, HTTP 200 and the login page HTML are returned; if a valid token is carried, the reference interface is returned. |

**Table 12** WebUI-related paths

| Path | Access Requirements and Behavior |
|------|------|
| /ui, /ui/, /ui/index.html | Interface entry. The behavior is described in the preceding table. |
| /ui/login, /ui/login.html | Login route and login page, accessible anonymously. Enter the shared token on the login page; after verification succeeds, the interface is loaded. |
| .js and .css files under /ui/ | Static resources of the interface, accessible anonymously. |
| Other HTML files and files with extensions under /ui/ | A valid token is required. If the token is invalid, HTTP 200 and a JSON error are returned, and the `X-WebUI-Auth` response header indicates authentication failure. |

>[!NOTE]
>
> For interface usage instructions, see [Conversational O&M Using the WebUI](../04_usage/14_clusterops_agent/06_using_webui.md). For token acquisition and HTTPS access details, see [Secure HTTPS Access](../04_usage/14_clusterops_agent/07_https_access.md). Port 9700 is the CLI diagnosis port and does not provide WebUI pages.

Example:

```shell
curl -k https://<node IP>:30443/ui/
curl -k -H "Authorization: Bearer <WebUI token>" https://<node IP>:30443/ui/
```

`-k` skips self-signed certificate verification. The first command does not carry a token and returns HTTP 200 with the login page HTML; the second command carries a token and returns the reference interface. A bare `/ui` with a token is redirected to `/ui/` with 307 (curl does not follow redirects by default), so the examples use `/ui/` directly.

### Shared Token Verification API (POST /api/v1/auth/check)<a name="sectionascendclusteropsauthtoken"></a>

Used by the WebUI login page and scripts to verify the shared token. There is no request body.

**Table 13** Shared token verification API

| Item | Description |
|------|------|
| Path | `/api/v1/auth/check` |
| Method | POST |
| Port | 9743 (default external NodePort: 30443) |
| Protocol | HTTPS |

**Table 14**  Request header description

| Parameter | Mandatory | Description |
|------|------|------|
| Authorization | Yes | `Bearer <token>` |
| X-WebUI-Token-Encoding | No | Set to `base64` when the token contains non-ASCII characters, and put the base64 of the UTF-8 encoded token in Authorization |

Response example:

Verification succeeds:

```json
{"ok": true}
```

Verification fails:

```json
{"ok": false, "error": {"code": "UNAUTHENTICATED", "message": "Shared token is invalid or missing"}}
```

Verification failure still returns 200 with the response header `X-WebUI-Auth: unauthenticated`; the caller must check the response body.

Example:

```bash
curl -k https://<node IP>:30443/api/v1/auth/check \
  -X POST -H "Authorization: Bearer <token>"
```

`-k` skips self-signed certificate verification. The token is matched exactly against the original value, and the response does not echo the token.

## Diagnosis Result Cache<a name="sectionascendclusteropscache"></a>

Agent Core provides the following two levels of diagnosis result cache:

**Recent Result Cache (Memory, 10 Seconds)**

When the same job (ns, job) is diagnosed repeatedly within 10 seconds, the latest result is directly returned (marked as cached, with the prompt "This is cached data; add --refresh for real-time data"), and collection is not performed again. The retention period can be adjusted through the environment variable `DIAG_RECENT_TTL`.

**Persistent Result Cache (Disk)**

After each successful diagnosis, the diagnosis result is written to the persistent cache file (the result is cached whether the job is running or stopped). When the same job is diagnosed again, if the cache is hit, the cached result is directly returned (with the prompt "Result from cache; run --refresh for the latest diagnosis").

**Table 15** Cache files

| Item | Description |
|------|------|
| Cache file | `{cache directory}/cache/<ns>_<job>.json`, named by the job namespace and job name. It can be hit across days. |
| Cache directory | `{AGENT_WORK_ROOT}/cache` by default, that is, `/user/clusterops/agent-core/cache` (host export directory). It can be overridden through the environment variable `AGENT_CACHE_DIR`. |
| Eviction mechanism | The cache file has no fixed retention period. After each diagnosis, the file is evicted according to the total capacity quota of the `WORK_ROOT` directory (10 GB by default, adjustable through the environment variable `WORK_ROOT_MAX_BYTES`). When the quota is exceeded, the file is deleted together with the diagnosis artifacts, with the oldest deleted first. |
| Diagnosable window | Within 7 days after the job ends or the Pod is deleted (the default value of the environment variable `POD_TTL` in `agent-core.yaml`, which can be modified), the job record still exists in relcache, and diagnosis can still be executed and the cache can still be hit. After this period, the job record expires and the system returns that the job does not exist. |

**Table 16** Cached data

| Parameter | Description |
|------|------|
| pods | Information about the Pods involved in the job. |
| diag_report | ascend-fd diagnosis report. |
| diag_report_text | Text of the deterministic diagnosis report (including supplementary notes such as incomplete nodes). |
| incomplete_nodes | List of nodes with incomplete collection. |
| empty_nodes | List of nodes from which no logs are collected. |
| final_text | Diagnosis report text (LLM intelligent summary or deterministic diagnosis report). After the LLM summary is generated, it is written back to the cache and directly returned when the cache is hit, without repeatedly calling the LLM. |
| error | Error information. |
| cached_at | Cache write timestamp. |

**Cache Conditions**

- The diagnosis result is cached after each successful diagnosis, independent of the job CR status. When the cache is hit, the cached result is directly returned, and you are prompted to use `--refresh` to forcibly refresh and obtain the latest result.
- When the job CR does not exist (404, the job has been deleted): if there is still a Pod record of the job in `relcache` (within the deletion TTL, and the logs are still retained on the node or shared disk), diagnosis can still be executed and cached. Only when there is no record of the job in `relcache` either is the job directly returned as not existing.

>[!NOTE]
>The cache and diagnosis outputs are stored in the `WORK_ROOT` directory of Agent Core (`/user/clusterops/agent-core` by default, exported by the host). If the cache and outputs need to be retained after Pod recreation (rescheduling), you need to configure a PVC for Agent Core to mount the `WORK_ROOT` directory. hostPath mounting supports retention only across Pod recreation on the same node.

## gRPC Interfaces<a name="sectionascendclusteropsgrpc"></a>

**Table 17** gRPC interfaces

| Service | Port | Interface | Direction | Description |
|------|------|------|------|------|
| Agent Core | 9710 | UploadResult | Node Collector -> Agent Core | Receives the collection and cleansing result reported by Node Collector (streamed back as tar.gz). |
| Node Collector | 9720 | TriggerCollect | Agent Core -> Node Collector | Receives the collection instruction delivered by Agent Core, immediately returns the acceptance result, and performs collection asynchronously in the background. |

>[!NOTE]
>
> Ports 9710 and 9720 are internal cluster ports that are not exposed externally. They are used only for calls between Agent Core and Node Collector within the cluster.

## Kubectl Plugin<a name="sectionascendclusteropskubectl"></a>

### kubectl ascend_diag<a name="sectionascendclusteropsascenddiag"></a>

Triggers the ClusterOps Agent by job dimension.

**Table 18** Parameter description

| Parameter | Description |
|------|------|
| --job | Job name, that is, the job CR name (mandatory). Mutually exclusive with `--collect-manifest`. |
| -n / --namespace | Namespace where the job resides. The default value is `default`. Used together with `--job`. |
| --refresh | Ignores the cache and forcibly re-executes diagnosis and refreshes the cache. Used together with `--job`. |
| --json | Outputs the complete JSON response. Used together with `--job`. |
| --collect-manifest | Writes the local collection contract to the cluster ConfigMap and then exits. It is used alone and is mutually exclusive with other commands. |
| --agent-core-service | Specifies the Agent Core service in the format svc.ns:9700. The default value is `agent-core.mindx-dl:9700`. Used together with `--job`. |

Example:

```shell
kubectl ascend_diag --job job-x -n training
kubectl ascend_diag --job job-x --refresh
kubectl ascend_diag --collect-manifest ./collect_manifest.yaml
```

### kubectl clusterops<a name="sectionascendclusteropsclusterops"></a>

In addition to configuring and clearing the LLM service configuration, `kubectl clusterops` also provides capability discovery and generic tool entries (`tools` and `tool`). The four types of query and diagnosis tools are invoked through `kubectl clusterops tool <name>`, and alias subcommands for individual tools are no longer provided. For details about subcommands, parameter syntax, response bodies, and exit codes, see [Query Tool APIs](21_clusterops_agent_tools.md#sectionclusteropstoolscli). The legacy diagnosis entry `kubectl ascend_diag` remains unchanged.

The parameters for configuring and clearing the LLM service configuration are as follows.

**Table 19**  Parameter description

| Parameter | Description |
|------|------|
| --create-llm-config | Configures the LLM Secret (`llm-secret`). Mutually exclusive with `--clear-llm-config`.|
| --clear-llm-config | Clears all LLM configurations (deletes `llm-secret`). Mutually exclusive with `--create-llm-config`, `--base-url`, and `--model`.|
| --base-url | LLM Base URL. It can be specified through the environment variable `LLM_BASE_URL` or by interactive input. It must be used together with `--create-llm-config`. |
| --model | LLM model name. It can be specified through the environment variable `LLM_MODEL` or by interactive input. It must be used together with `--create-llm-config`. |

>[!NOTE]
>The update or clearing takes effect in real time without restarting Agent Core.

Example:

```shell
kubectl clusterops --create-llm-config
kubectl clusterops --create-llm-config --base-url https://open.bigmodel.cn/api/paas/v4 --model glm-4-plus
kubectl clusterops --clear-llm-config
```
