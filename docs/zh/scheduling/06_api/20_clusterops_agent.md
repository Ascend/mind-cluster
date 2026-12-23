# Agent Core、Node Collector与Kubectl Plugin<a name="ZH-CN_TOPIC_00000026ascendclusterops01"></a>

集群运维Agent特性包含以下三个组件，Agent Core是诊断的集中控制中心，Node Collector负责节点日志采集与清洗，Kubectl Plugin提供`kubectl ascend-diag`和`kubectl clusterops`命令入口。

Agent Core在诊断能力之外还提供4个只读查询工具（故障设备、隔离卡、集群资源、任务状态）和1个封装后的诊断工具，通过`GET /tools`与`POST /tools/{name}`统一对外，详见[查询工具接口](21_clusterops_agent_tools.md)。

- **Agent Core**：Deployment形态部署，维护任务与Pod的中心关系缓存，向各节点Node Collector下发采集指令，聚合清洗产物并调用ascend-fd diag执行集中诊断，生成诊断报告。
- **Node Collector**：DaemonSet形态部署，每个NPU节点一份，按采集契约从宿主机采集任务日志，本地调用ascend-fd parse完成清洗并上报。
- **Kubectl Plugin**：纯标准库实现，复用本机kubeconfig认证，通过`kubectl port-forward`访问Agent Core服务。

## ConfigMap说明<a name="sectionascendclusteropscm"></a>

### Agent Core创建ConfigMap

#### clusterops-pathmap

该ConfigMap位于cluster-system命名空间，数据键为`pathmap.json`，用于记录任务Pod的挂载对、env值和主机IP。Agent Core重启时会从中读取内容恢复关系数据，并在TriggerCollect采集指令中随Pod列表下发。快照按顺序填充分片写入（`clusterops-pathmap`、`clusterops-pathmap-1`…`clusterops-pathmap-N`，分片0写满后写分片1，依此类推；分片数固定为100），每个分片不超过ConfigMap的1MB数据上限。

**表1** clusterops-pathmap

<a name="tableclusteropspathmap"></a>

|参数|说明|
|--|--|
|profiles|任务Pod的挂载对集合。键为profile_id（挂载对内容哈希），值为挂载对列表`pairs`（`host:container`格式），同一任务挂载相同的Pod共享一个profile。|
|pods|任务Pod条目。键为Pod UID，包含以下字段。|
|-profile|该Pod所属的profile_id。|
|-env|任务Pod的字面env值（跳过valueFrom引用），用于解析env类采集实体（如`ASCEND_PROCESS_LOG_PATH`）。|
|-pod_ip|Pod主机IP（hostIP，为空时回退Pod IP），用于共享存储plog目录匹配。|
|-namespace|Pod命名空间。|
|-owner_name|所属任务（CR）名称。|
|-owner_uid|所属任务（CR）UID，用于任务重建时清理旧实例条目。|
|-deleted_at|Pod删除时间戳，存活Pod为null。|
|-shard|该条目所属分片号（内部路由字段）。|

#### agent-core-relcache

该ConfigMap位于cluster-system命名空间，数据键为`snapshot`，用于保存任务与Pod的中心关系缓存快照。Agent Core重启时会从中读取内容恢复关系数据。快照按顺序填充分片写入（`agent-core-relcache`、`agent-core-relcache-1`…`agent-core-relcache-N`，分片0写满后写分片1，依此类推；分片数固定为100），每个分片不超过ConfigMap的1MB数据上限。

**表2** agent-core-relcache

<a name="tableagentcorerelcache"></a>

|参数|说明|
|--|--|
|pods|任务Pod列表，每个元素包含以下字段。|
|-pod_name|Pod名称。|
|-pod_uid|Pod UID。|
|-namespace|Pod命名空间。|
|-node|Pod所在节点。|
|-host_ip|Pod主机IP，用于共享存储plog目录匹配。|
|-rank|Pod在任务中的Rank（来自`ascend/job-rank`或`rank`注解）。|
|-owner_name|所属任务（CR）名称。|
|-owner_uid|所属任务（CR）UID，用于任务重建时清理旧实例条目。|
|-deleted_at|Pod删除时间戳，存活Pod为null。|
|-phase|Pod当前阶段，取值Pending、Running、Succeeded、Failed、Unknown。该阶段由Kubernetes（kubelet）依据容器退出状态与重启策略判定并写入`pod.status.phase`，Agent Core通过watch机制读取：所有容器退出码为0时为Succeeded；任一容器退出码非0或被系统终止（如OOM）且不再重启时为Failed。|
|-shard|该条目所属分片号（内部路由字段）。|

>[!NOTE]
>Agent Core启动时读取该快照恢复任务→Pod关系数据，诊断时按任务名查询该关系表获取Pod及所在节点，再向各节点Node Collector下发采集指令。

### 其他业务相关ConfigMap/Secret

**表3** 其他业务相关ConfigMap/Secret

|资源|命名空间|写入方|读取方|作用|
|--|--|--|--|--|
|agent-core-task-crds|cluster-system|用户|Agent Core|任务CR GVK配置，Agent Core启动时读取一次，仅跟踪这些任务CR管理的Pod。新增任务类型时需同时在该ConfigMap增补GVK，详见[配置任务类型](../04_usage/14_clusterops_agent/01_configuring_task_crds.md)。|
|collect-manifest|cluster-system|Kubectl Plugin（`kubectl ascend-diag --collect-manifest`）|Node Collector|采集契约，Node Collector每次采集时读取，详见[配置日志采集](../04_usage/14_clusterops_agent/02_configuring_log_collection.md)。|
|llm-secret|mindx-dl|Kubectl Plugin（`kubectl clusterops --create-llm-config`）|Agent Core|LLM配置（api-key、base-url、model），Agent Core实时监听，详见[配置和清除LLM](../04_usage/14_clusterops_agent/04_configuring_llm.md)。|

### 容量与历史数据保留<a name="sectionascendclusteropscapacity"></a>

relcache/pathmap快照按顺序填充分片存储，分片0写满后写分片1，依此类推，总容量 = 分片数 × 1MB，分片数固定为100（100MB）；本地内存表上限与快照容量一致，超出后按最老优先淘汰。

按每任务8卡估算，100MB容量可容纳的数据量如下：

|任务Pod形态|单条记录大小|100MB可存记录数|可容纳任务数|
|--|--|--|--|
|每任务1个Pod、每Pod8卡|约264B|约39.7万条|约4个十万卡任务|

- 昇腾单集群上限10万卡（约1.25万个节点）。
- 4个十万卡任务包含删除后保留的默认7天内的任务。
- 历史任务过期：已删除Pod条目默认保留**7天**（可通过agent-core.yaml中环境变量`POD_TTL`进行修改），超期后从内存表与分片快照中删除；内存占用超过容量上限时，按最老优先淘汰。

## HTTP接口<a name="sectionascendclusteropshttp"></a>

**表4** HTTP API总表

| 方法 | 路径 | 监听面 | 接口 |
|------|------|------|------|
| POST | `/diag` | 9700（CLI，集群内） | 诊断接口 |
| GET | `/tools` | 9700（CLI，集群内） | 获取工具清单 |
| POST | `/tools/{name}` | 9700（CLI，集群内） | 工具执行 |
| POST | `/chat/stream` | 30443（对外，容器侧9743） | 对话接口 |
| POST | `/api/v1/auth/check` | 30443（对外，容器侧9743） | token校验 |
| GET | `/ui` | 30443（对外，容器侧9743） | WebUI界面入口 |

>[!NOTE]
>
> 监听面为该接口的主入口：`/diag`、`/tools`、`/tools/{name}`主走9700（集群内），同时可经业务监听面（30443，容器侧9743）携带有效WebUI token访问；`/chat/stream`、`/api/v1/auth/check`、`/ui`仅在业务面提供服务，9700上返回404。

Agent Core的HTTP接口详情，均见本节下文：[诊断接口](#sectionascendclusteropsdiag)（`POST /diag`）主走9700监听面；[业务监听面接口](#sectionascendclusteropsbiz)统一适用[认证方式](#sectionascendclusteropsauth)与[响应约定](#sectionascendclusteropsresponse)，包括[对话接口](#sectionascendclusteropschat)（`POST /chat/stream`）、[WebUI界面](#sectionascendclusteropswebui)（`GET /ui`）与[共享token校验接口](#sectionascendclusteropsauthtoken)（`POST /api/v1/auth/check`）。此外还提供获取工具清单与工具执行接口（`GET /tools`、`POST /tools/{name}`），4个只读查询工具和诊断工具的请求/响应契约，请参见[查询工具接口](21_clusterops_agent_tools.md)。

### 诊断接口<a name="sectionascendclusteropsdiag"></a>

按任务维度触发诊断的接口，`kubectl ascend-diag`插件即封装该接口。

**表5** 诊断接口

| 项目 | 说明 |
|------|------|
| 路径 | `/diag` |
| 方法 | POST |
| 默认端口 | 9700 |
| 协议 | HTTP |

**表6** 请求参数

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| job | string | 是 | 任务名，即任务CR名称。 |
| namespace | string | 否 | 任务所在命名空间，默认default。 |
| refresh | bool | 否 | 是否忽略缓存强制刷新，默认false。 |

**表7** 响应说明

| 参数 | 类型 | 说明 |
|------|------|------|
| pods | array | 任务涉及的Pod信息。 |
| collected | array | 各节点采集与清洗结果（节点、host_ip、是否成功等）。 |
| diag_report | object | ascend-fd诊断报告。 |
| diag_report_text | string | 确定性诊断报告文本（含未完成节点等补充说明）。 |
| diag_input_dir | string | 诊断输入目录。 |
| diag_output_dir | string | 诊断输出目录。 |
| incomplete_nodes | array | 采集不完整的节点列表。 |
| empty_nodes | array | 未采集到日志的节点列表。 |
| final_text | string | 诊断报告文本，为LLM智能总结或确定性诊断报告。 |
| error | string | 错误信息，诊断失败（任务不存在、采集失败等）时存在。 |
| cached | bool | 是否命中缓存。 |
| cached_note | string | 命中缓存时的提示信息。 |
| llm_error | string | LLM总结失败原因，配置LLM且调用失败时存在。 |

>[!NOTE]
>
> 9700为集群内部端口，不对外暴露；集群外请通过Kubectl Plugin（`kubectl ascend-diag`，经`kubectl port-forward`访问）调用该接口，参见[Kubectl Plugin](#sectionascendclusteropskubectl)。也可经业务监听面（30443）携带有效token直接调用，认证要求见[认证方式](#sectionascendclusteropsauth)。

### 业务监听面接口<a name="sectionascendclusteropsbiz"></a>

#### 认证方式<a name="sectionascendclusteropsauth"></a>

业务监听面（30443）上需要token的接口通过请求头携带共享token，与WebUI登录共用同一token（获取方式参见[WebUI登录与凭据](../04_usage/14_clusterops_agent/07_https_access.md)）：

- token按UTF-8编码后经base64转化，放入`Authorization: Bearer <base64>`，并携带`X-WebUI-Token-Encoding: base64`。
- 服务端按token原值精确校验，不去除空白、不改变大小写。
- 同一个请求出现多个`Authorization`头会被拒绝。

>[!NOTE]
>
> `X-WebUI-Token-Encoding`为可选请求头：不带该头时，`Authorization`中的值按token原值处理，组件生成的token仅含ASCII字符，原值形式合法；token含非ASCII字符时须使用base64形式。

使用示例：

```shell
curl -k https://<节点IP>:30443/api/v1/auth/check \
  -X POST \
  -H "Authorization: Bearer <token的base64值>" \
  -H "X-WebUI-Token-Encoding: base64"
```

#### 响应约定<a name="sectionascendclusteropsresponse"></a>

业务监听面（30443）各接口的认证失败响应与通用状态码如下：

**表8** 业务监听面响应约定

| 场景 | 状态码 | 响应 |
|------|------|------|
| 认证失败（token缺失或无效） | 200 | 携带`X-WebUI-Auth: unauthenticated`响应头：接口返回JSON错误体`{"ok": false, "error": {"code": "UNAUTHENTICATED", "message": "共享 token 无效或缺失"}}`，WebUI页面入口返回登录页 |
| 访问不存在的路径 | 404 | `{"detail": "Not Found"}` |
| 超出速率限制 | 429 | `{"detail": "Too Many Requests"}`，限流规则参见[WebUI登录与凭据](../04_usage/14_clusterops_agent/07_https_access.md) |
| 服务端内部异常（响应开始前） | 500 | `{"detail": "Internal Server Error"}` |

认证失败不使用错误状态码，调用方需检查响应体或`X-WebUI-Auth`响应头；异常发生在响应已开始之后时不返回500，响应中断，对话接口的流中错误以SSE `error`事件表达（见[对话接口](#sectionascendclusteropschat)）。

#### 对话接口<a name="sectionascendclusteropschat"></a>

Agent Core的对话式运维接口，WebUI界面即基于该接口实现。一次请求发送一条消息，响应为SSE流式事件，`session_id`相同的请求复用同一份会话记忆。请求/响应契约如下。

**表9** 对话接口

| 项目 | 说明 |
|------|------|
| 路径 | `/chat/stream` |
| 方法 | POST |
| 对外端口 | 30443（NodePort，容器侧9743；与WebUI、`/api/v1/*`同一业务监听面）。 |
| 协议 | HTTPS |
| 认证 | 请求头携带共享WebUI token，格式见[认证方式](#sectionascendclusteropsauth)。 |

**表10** 请求参数

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| session_id | string | 是 | 会话键，仅允许`A-Z`、`a-z`、`0-9`、`_`、`-`，最长128字符。 |
| message | string | 是 | 用户消息，UTF-8总字节不超过16384。 |

参数校验失败返回422，`detail`数组逐项说明校验失败原因。

**表11** 响应事件（SSE）

每帧两行：`event: <事件名>`与`data: <JSON载荷>`（心跳为SSE注释帧，除外）。事件顺序为`start` →（`token`零或多条，或`tool_call`后跟`tool_result`，可多轮）→ `done`；失败轮次在`done`前多一个`error`。已建立流的响应恒为HTTP 200，业务成败由事件表达；参数校验失败返回422，超过速率上限返回429，对话链路未初始化返回503，认证失败返回HTTP 200与JSON错误（见下文）。

| 事件 | 说明 |
|------|------|
| start | 轮次开始，载荷含session_id回显。 |
| token | 模型输出的增量文本片段，按序拼接即为回答。 |
| tool_call | Agent发起一次工具调用。 |
| tool_result | 工具返回结果；单条结果超过9000字符时截断并在结果内声明截断。 |
| error | 失败说明，固定文案：未配置LLM的使用引导、超出最大推理步数、单轮超时（1800秒）、模型服务不可用等。 |
| done | 轮次结束的收尾帧。 |

流的其他行为：

- 心跳：空闲等待期间服务端每15秒发送一个SSE注释帧（`: keep-alive`，不含`event`/`data`行，客户端应忽略），用于避免代理按空闲超时断开连接。
- 认证失败：返回HTTP 200与认证失败响应（见[响应约定](#sectionascendclusteropsresponse)），不进入SSE流。
- 会话记忆：仅存于Agent Core进程内存，服务重启后丢失；进程存活期间同一`session_id`延续上下文，被打断的轮次不重放、不续传。

>[!NOTE]
>
> 集群外直接调用需先获取共享WebUI token，接入细节参见[WebUI登录与凭据](../04_usage/14_clusterops_agent/07_https_access.md)；通过WebUI界面使用对话能力的操作说明参见[使用WebUI对话式运维](../04_usage/14_clusterops_agent/06_using_webui.md)。

使用示例：

```shell
curl -kN -X POST https://<节点IP>:30443/chat/stream \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <WebUI token>" \
  -d '{"session_id":"demo-1","message":"集群里有哪些工具"}'
```

#### WebUI界面<a name="sectionascendclusteropswebui"></a>

Agent Core内置的WebUI参考界面入口，浏览器访问并登录后即可使用对话式运维能力（底层即上文[对话接口](#sectionascendclusteropschat)）。

**表12** WebUI界面接口

| 项目 | 说明 |
|------|------|
| 路径 | `/ui`（等价入口：`/ui/`、`/ui/index.html`）。 |
| 方法 | GET |
| 对外端口 | 30443（NodePort，容器侧9743）。 |
| 协议 | HTTPS |
| 认证 | 未携带token或token无效时返回HTTP 200与登录页HTML；携带有效token时返回参考界面。 |

**表13** WebUI相关路径

| 路径 | 访问要求与行为 |
|------|------|
| /ui、/ui/、/ui/index.html | 界面入口，行为见上表。 |
| /ui/login、/ui/login.html | 登录路由与登录页，匿名访问；在登录页输入共享token，校验通过后载入界面。 |
| /ui/下的.js、.css | 界面静态资源，匿名访问。 |
| /ui/下其余HTML及带扩展名文件 | 需有效token；token无效时的响应见[响应约定](#sectionascendclusteropsresponse)。 |

>[!NOTE]
>
> 界面使用说明参见[使用WebUI对话式运维](../04_usage/14_clusterops_agent/06_using_webui.md)，token获取与接入细节参见[WebUI登录与凭据](../04_usage/14_clusterops_agent/07_https_access.md)。9700为CLI诊断端口，不提供WebUI页面。

使用示例：

```shell
curl -k https://<节点IP>:30443/ui/
curl -k -H "Authorization: Bearer <WebUI token>" https://<节点IP>:30443/ui/
```

`-k` 跳过自签证书校验。第一条不带token，返回HTTP 200与登录页HTML；第二条带token，返回参考界面。裸`/ui`在带token时会307重定向到`/ui/`（curl默认不跟随），示例直接用`/ui/`。

#### 共享token校验接口（POST /api/v1/auth/check）<a name="sectionascendclusteropsauthtoken"></a>

用于 WebUI 登录页和脚本校验共享 token，无请求体。

**表14** 共享token校验接口

| 项目 | 说明 |
|------|------|
| 路径 | `/api/v1/auth/check` |
| 方法 | POST |
| 端口 | 9743（对外默认 NodePort 30443） |
| 协议 | HTTPS |

请求头要求见[认证方式](#sectionascendclusteropsauth)。

响应示例（校验通过）：

```json
{"ok": true}
```

校验失败的响应见[响应约定](#sectionascendclusteropsresponse)。

使用示例：

```bash
curl -k https://<节点IP>:30443/api/v1/auth/check \
  -X POST -H "Authorization: Bearer <token>"
```

`-k`用于跳过自签证书校验，响应不会回显token。

## 诊断结果缓存<a name="sectionascendclusteropscache"></a>

Agent Core提供以下两级诊断结果缓存：

**近期结果缓存（内存，10秒）**

同一任务（ns, job）在10秒内重复诊断时，直接返回最近一次结果（标记cached并提示"This is cached data; add --refresh for real-time data"），不再重新采集。保留时长可通过环境变量DIAG_RECENT_TTL调整。

**持久结果缓存（磁盘）**

每次诊断成功后，诊断结果即写入持久缓存文件（任务运行中或停止均缓存）；再次诊断同一任务时，若命中缓存，直接返回缓存结果（提示"Result from cache; run --refresh for the latest diagnosis"）。

**表15** 缓存文件说明

| 项目 | 说明 |
|------|------|
| 缓存文件 | `{缓存目录}/cache/<ns>_<job>.json`，按任务命名空间与任务名命名，跨天可命中。 |
| 缓存目录 | 默认`{AGENT_WORK_ROOT}/cache`，即`/user/clusterops/agent-core/cache`（宿主导出目录），可通过环境变量`AGENT_CACHE_DIR`覆盖。 |
| 淘汰机制 | 缓存文件不设置固定保留期，每次诊断后按`WORK_ROOT`目录总容量配额（默认10GB，可通过环境变量`WORK_ROOT_MAX_BYTES`调整）淘汰，超限时连同诊断产物按最老优先删除。 |
| 可诊断窗口 | 任务结束或Pod删除后7天（agent-core.yaml中环境变量`POD_TTL`的默认值，可进行修改）内relcache中仍有该任务记录，仍可执行诊断并命中缓存；超期后任务记录过期，返回任务不存在。 |

**表16** 缓存数据说明

| 参数 | 说明 |
|------|------|
| pods | 任务涉及的Pod信息。 |
| diag_report | ascend-fd诊断报告。 |
| diag_report_text | 确定性诊断报告文本（含未完成节点等补充说明）。 |
| incomplete_nodes | 采集不完整的节点列表。 |
| empty_nodes | 未采集到日志的节点列表。 |
| final_text | 诊断报告文本（LLM智能总结或确定性诊断报告），LLM总结生成后写回缓存，命中缓存时直接返回，不重复调用LLM。 |
| error | 错误信息。 |
| cached_at | 缓存写入时间戳。 |

**缓存条件**

- 每次诊断成功后均缓存诊断结果，不依赖任务CR状态；命中缓存时直接返回缓存结果，提示使用`--refresh`强制刷新获取最新结果。
- 任务CR不存在（404，任务已删除）时：若relcache中仍有该任务Pod记录（删除TTL内，日志仍保留在节点/共享盘上），仍可执行诊断并缓存；仅当relcache中也没有该任务记录时，直接返回任务不存在。

>[!NOTE]
>缓存与诊断产物存放在Agent Core的`WORK_ROOT`目录（默认`/user/clusterops/agent-core`，宿主导出）。若需在Pod重建（重调度）后仍保留缓存与产物，需要为Agent Core配置PVC挂载`WORK_ROOT`目录；hostPath挂载仅支持同一节点上的Pod重建保留。

## gRPC接口<a name="sectionascendclusteropsgrpc"></a>

**表17** gRPC接口说明

| 服务 | 端口 | 接口 | 方向 | 说明 |
|------|------|------|------|------|
| agent-core | 9710 | UploadResult | node-collector → agent-core | 接收Node Collector上报的采集清洗结果（tar.gz流式回传）。 |
| node-collector | 9720 | TriggerCollect | agent-core → node-collector | 接收Agent Core下发的采集指令，立即返回受理结果并后台异步执行采集。 |

>[!NOTE]
>
> 9710和9720为集群内部端口，不对外暴露，仅供Agent Core与Node Collector在集群内互相调用。

## Kubectl Plugin<a name="sectionascendclusteropskubectl"></a>

### kubectl ascend-diag<a name="sectionascendclusteropsascenddiag"></a>

按任务维度触发集群运维Agent。

**表18** 参数说明

| 参数 | 说明 |
|------|------|
| --job | 任务名，即任务CR名称（必填）。和--collect-manifest互斥。 |
| -n / --namespace | 任务所在命名空间，默认default。搭配--job使用。 |
| --refresh | 忽略缓存，强制重新执行诊断并刷新缓存。搭配--job使用。 |
| --json | 输出完整JSON响应。搭配--job使用。 |
| --collect-manifest | 将本地采集契约写入集群ConfigMap后退出，单独使用和其他命令互斥。 |
| --agent-core-service | 指定agent-core服务，格式svc.ns:9700，默认agent-core.mindx-dl:9700。搭配--job使用。 |

使用示例：

```shell
kubectl ascend-diag --job job-x -n training
kubectl ascend-diag --job job-x --refresh
kubectl ascend-diag --collect-manifest ./collect_manifest.yaml
```

>[!NOTE]
>
> 当前按命名空间（`-n`或`--namespace`）和任务名（`--job`）识别任务，不区分任务类型。若同一命名空间下不同类型（例如ACJob和VCJob）存在同名任务，请自行确认所选任务，避免误诊断其他类型任务。

### kubectl clusterops<a name="sectionascendclusteropsclusterops"></a>

`kubectl clusterops`除配置和清除LLM服务配置外，还提供获取工具清单与工具执行入口（`tools`、`tool`）；四类查询和诊断工具统一经`kubectl clusterops tool <name>`调用，不再提供按工具划分的别名子命令。子命令、参数写法、返回体与退出码请参见[查询工具接口](21_clusterops_agent_tools.md#sectionclusteropstoolscli)；旧诊断入口`kubectl ascend-diag`保持不变。

配置和清除LLM服务配置的参数如下。

**表19** 参数说明

| 参数 | 说明 |
|------|------|
| --create-llm-config | 配置LLM Secret（llm-secret）。和--clear-llm-config互斥。|
| --clear-llm-config | 清除全部LLM配置（删除llm-secret）。和--create-llm-config、--base-url、--model互斥。|
| --base-url | LLM Base URL，可通过环境变量LLM_BASE_URL或交互输入指定。需搭配--create-llm-config使用。 |
| --model | LLM模型名，可通过环境变量LLM_MODEL或交互输入指定。需搭配--create-llm-config使用。 |

>[!NOTE]
>更新或清除后实时生效，无需重启Agent Core。

使用示例：

```shell
kubectl clusterops --create-llm-config
kubectl clusterops --create-llm-config --base-url https://open.bigmodel.cn/api/paas/v4 --model glm-4-plus
kubectl clusterops --clear-llm-config
```
