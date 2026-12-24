# 查询工具接口<a name="ZH-CN_TOPIC_00000026clusteropstools01"></a>

集群运维Agent在诊断能力之外，提供4个只读查询工具（`faulty_device`、`isolated_device`、`cluster_resource`、`task_status`）和1个诊断工具（`diagnose`），并以统一契约对外暴露：同一份工具定义同时供HTTP/HTTPS接口与Kubectl Plugin（`kubectl clusterops`命令行）使用，外部智能体经这两个入口复用同一份定义，新增工具无需改动客户端。

本文描述上述接口的获取工具清单、工具执行、参数、返回体、错误码与行为边界。诊断接口的既有说明（`/diag`、诊断结果缓存、gRPC、Kubectl Plugin安装）请参见[Agent Core、Node Collector与Kubectl Plugin](20_clusterops_agent.md)。

> [!NOTE]
>
> 9700为集群内部端口，不对外暴露；集群外请通过Kubectl Plugin（`kubectl clusterops`，经`kubectl port-forward`访问）调用。

## 工具清单<a name="sectionclusteropstoolstools"></a>

**表1** 工具清单

|工具名|读写|用途|入参|
|---|---|---|---|
|`faulty_device`|只读|查询NPU故障设备：以ClusterD设备摘要为主源，节点未被覆盖时回退到Ascend Device Plugin节点设备信息；同时汇总节点健康、Switch/DPU/公共故障|`node`|
|`isolated_device`|只读|查询隔离卡：从ClusterD隔离名单读取隔离设备、故障等级、故障码和最近隔离时间|`node`|
|`cluster_resource`|只读|查询集群资源：按节点、按资源类型统计CPU与整卡的容量、可分配、Running请求占用、空闲，并独立统计故障卡数和隔离卡数|`node`|
|`task_status`|只读|查询任务状态：以AscendJob/Volcano Job对象自身的`status`为唯一状态源，附当前任务实例的实时Pod状态|`job`，`namespace`|
|`diagnose`|非只读|诊断任务：对任务执行采集、清洗与诊断，返回诊断结果；HTTP/HTTPS接口或Kubectl Plugin命令行入口有模型时自动总结，无模型时返回确定性报告文本；Agent调用时返回原始诊断data|`job`，`namespace`，`refresh`|

表中“只读”表示工具只读取数据、不修改集群资源；“非只读”仅用于`diagnose`，指执行时会触发日志采集，并在节点侧生成采集产物、在Agent Core侧生成诊断产物和缓存，因此不是只读操作。查询工具的数据来源见[表2](#tableclusteropsdatasources)。

**表2** 查询工具数据来源

<a name="tableclusteropsdatasources"></a>

|工具|数据来源|提供内容|
|---|---|---|
|`faulty_device`|[`mindx-dl/cluster-info-device-{m}`](04_clusterd/00_cluster_resources.md#table915714719368)|ClusterD设备摘要分片：设备/节点级故障记录|
|`faulty_device`|[`mindx-dl/cluster-info-node-cm`](04_clusterd/00_cluster_resources.md#table25031946405)|ClusterD节点摘要：节点健康状态、节点级故障记录|
|`faulty_device`|[`kube-system/mindx-dl-deviceinfo-{node}`](02_ascend_device_plugin.md#table13817185391117)|Ascend Device Plugin节点设备信息：节点未被设备摘要覆盖时的设备/节点级故障补充|
|`faulty_device`|[`mindx-dl/cluster-info-switch-{x}`](04_clusterd/00_cluster_resources.md#table9246232250)|ClusterD交换机故障分片：交换机告警|
|`faulty_device`|[`mindx-dl/cluster-info-dpu-{n}`](04_clusterd/00_cluster_resources.md#table2511346791)|ClusterD DPU故障分片：DPU设备故障、DPU节点事件|
|`faulty_device`|[`cluster-system/statistic-fault-info`](04_clusterd/00_cluster_resources.md#section1153232554520)|公共故障记录|
|`isolated_device`|[`cluster-system/clusterd-manual-info-cm`](04_clusterd/00_cluster_resources.md#section15483421165190)|`Total`为隔离设备名单，`Detail`为按设备的故障明细，包含`FaultLevel`，`FaultCode`，`LastSeparateTime`|
|`cluster_resource`|Kubernetes `Node`、`Pod`对象；[`mindx-dl/cluster-info-device-{m}`](04_clusterd/00_cluster_resources.md#table915714719368)、[`kube-system/mindx-dl-deviceinfo-{node}`](02_ascend_device_plugin.md#table13817185391117)、[`cluster-system/clusterd-manual-info-cm`](04_clusterd/00_cluster_resources.md#section15483421165190)|Node的`status.capacity`，`status.allocatable`，Running Pod普通容器的`requests`，以及故障卡数和隔离卡数|
|`task_status`|Kubernetes [`AscendJob`](15_yaml_configuration.md#acjob)、Volcano [`Job`](15_yaml_configuration.md#vcjob)、[`Pod`](https://kubernetes.io/zh-cn/docs/concepts/workloads/pods/)对象|任务对象：自身的`status`；Pod：当前任务实例的Pod状态|

## 权限要求<a name="sectionclusteropstoolspermissions"></a>

查询工具需要读取Node、Pod、任务对象和ConfigMap，依赖以下RBAC规则（`agent-core.yaml`中已包含，部署时无需手工创建）。

**表3** RBAC权限

<a name="tableclusteropsrbac"></a>

|角色|类型|作用范围|资源|API组|操作|
|---|---|---|---|---|---|
|`agent-core`|ClusterRole|集群级|`pods`|`-`|`get/list/watch`|
|`agent-core`|ClusterRole|集群级|`nodes`|`-`|`get/list`|
|`agent-core`|ClusterRole|集群级|`configmaps`|`-`|`get`|
|`agent-core`|ClusterRole|集群级|`ascendjobs`|`mindxdl.gitee.com`|`get`|
|`agent-core`|ClusterRole|集群级|`jobs`|`batch.volcano.sh`|`get`|
|`agent-core-query-read`|Role|`mindx-dl`、`kube-system`、`cluster-system`|`configmaps`|`-`|`get/list`|

> [!NOTE]
>
> 若集群使用自定义RBAC，请保留上述权限，否则相关工具会因权限不足返回`status=partial`（服务端日志记`SOURCE_FORBIDDEN`），响应中没有对应错误码。

## 获取工具清单（GET /tools）<a name="sectionclusteropstoolscatalog"></a>

**功能说明<a name="sectionclusteropstoolscatalogdesc"></a>**

返回当前Agent Core的工具清单，包含每个工具的名称、用途和参数定义。调用方按名称选择工具，并按参数定义传入参数。

**接口说明<a name="sectionclusteropstoolscatalogapi"></a>**

**表4** 获取工具清单接口

|项目|说明|
|---|---|
|路径|`/tools`|
|方法|GET|
|默认端口|9700|
|响应|`request_id`、`tools`数组|

**响应说明<a name="sectionclusteropstoolscatalogresp"></a>**

**表5** 响应字段

|字段|类型|说明|
|---|---|---|
|request_id|string|服务端生成的本次请求标识。|
|tools|array|工具清单，按工具名排序；每个元素包含工具名、用途说明和参数定义。|
|tools[].name|string|工具名，用于`POST /tools/{name}`。|
|tools[].description|string|工具用途说明。|
|tools[].input_schema|object|该工具的参数定义，描述参数名、类型、是否必填及取值约束。|

**响应示例<a name="sectionclusteropstoolscatalogexample"></a>**

```json
{
  "request_id": "9d63c02f90e74e05bd2f5ebd81498819",
  "tools": [
    {
      "name": "cluster_resource",
      "description": "Report per-node CPU cores and per-chip-type card accounting (capacity, allocatable, used, idle) with independent fault/isolated counts.",
      "input_schema": {
        "additionalProperties": false,
        "properties": {
          "node": {
            "anyOf": [
              {
                "items": {
                  "maxLength": 253,
                  "minLength": 1,
                  "pattern": "^[a-z0-9](?:[-a-z0-9]*[a-z0-9])?(?:\\.[a-z0-9](?:[-a-z0-9]*[a-z0-9])?)*$",
                  "type": "string"
                },
                "type": "array"
              },
              {
                "type": "null"
              }
            ],
            "default": null,
            "title": "Node"
          }
        },
        "title": "NodeQuery",
        "type": "object"
      }
    }
  ]
}
```

## 工具执行（POST /tools/{name}）<a name="sectionclusteropstoolsexec"></a>

**功能说明<a name="sectionclusteropstoolsexecdesc"></a>**

执行工具清单中指定的工具。请求体为工具参数对象，服务端校验通过后执行工具并返回结果。

**接口说明<a name="sectionclusteropstoolsexecapi"></a>**

**表6** 工具执行接口

|项目|说明|
|---|---|
|路径|`/tools/{name}`|
|方法|POST|
|默认端口|9700|
|请求体|工具参数对象，见[请求参数](#sectionclusteropstoolsparams)|
|响应|统一返回体，见[返回体](#sectionclusteropstoolsenvelope)|
|未知工具|404，`TOOL_NOT_FOUND`|
|参数校验失败|422，`INVALID_ARGUMENT`|

## 请求参数<a name="sectionclusteropstoolsparams"></a>

**表7** 公共参数

|参数|类型|适用工具|默认/约束|
|---|---|---|---|
|node|string[]、string|除`task_status`、`diagnose`外的三类查询|可传单个节点名或节点名数组，节点名由小写字母、数字、`-`和`.`组成，须以小写字母或数字开头和结尾，长度为1～253字符。默认`null`表示ServiceAccount可见的全量节点，`[]`表示空范围。最多20000个节点，重复项去重并保持顺序。|
|job|string|`task_status`、`diagnose`|必填。任务名（任务CR名称）由小写字母、数字、`-`和`.`组成，须以小写字母或数字开头和结尾，长度为1～253字符。|
|namespace|string|`task_status`、`diagnose`|默认`default`。由小写字母、数字和`-`组成，须以小写字母或数字开头和结尾，长度为1～63字符，不允许包含`.`。|
|refresh|boolean|仅`diagnose`|默认`false`。置为`true`时忽略缓存，强制重新诊断。查询工具传入时按未知参数拒绝。|

> [!NOTE]
>
> - 查询工具不接受`refresh`：只读查询直接读取当前数据，没有缓存刷新语义。
> - 未知参数、类型错误和缺失必填参数统一返回`INVALID_ARGUMENT`，不执行工具。

## 返回体<a name="sectionclusteropstoolsenvelope"></a>

所有工具（含`diagnose`）的响应都使用同一结构，共6个字段。

**表8** 返回体字段

|字段|类型|说明|
|---|---|---|
|request_id|string|服务端生成的本次请求标识；业务层日志当前不带该字段，不能直接用它检索日志。|
|tool|string|工具名。|
|status|string|取值为`ok`/`partial`/`error`。`ok`表示执行成功且数据完整，`partial`表示已执行但数据不完整，`error`表示未执行完成；不表示设备健康或任务成败。|
|elapsed_ms|int|服务端耗时（毫秒）。|
|data|object|业务数据：4个查询工具见[查询结果data](#sectionclusteropstoolsdata)，`diagnose`见[诊断工具](#sectionclusteropstoolsdiagnose)。查询工具在`status=error`时，JSON响应中该字段为`null`，表示没有业务数据，与空对象不同。|
|errors|array|Issue对象数组，每个元素的字段见[表9](#tableclusteropsissue)；无错误时为`[]`，工具执行失败、`node`中指定的节点不存在，或`task_status`指定的任务不存在时非空。|

**表9** Issue字段

<a name="tableclusteropsissue"></a>

|字段|类型|说明|
|---|---|---|
|code|string|执行失败码，见[错误码与状态映射](#sectionclusteropstoolserrors)。|
|source_id|string|用于标识失败涉及的数据来源；未提供时，JSON响应中该字段为`null`。|
|path|string|出错位置，取值为出错字段的路径，例如`node.0`表示`node`数组的第1项。节点不存在时为`node`，任务不存在时为`job`，没有具体位置时，JSON响应中该字段为`null`。|
|message|string|可读说明。|
|retryable|boolean|是否可重试，当前固定为false。|

**status取值说明<a name="sectionclusteropstoolsenvelopestatus"></a>**

- `ok`：本次范围内读取完整且解析无误；空业务数组/空节点对象表示“范围内确实没有记录”。
- `partial`：查询已执行，但返回的数据不完整，`data`保留已读部分；具体判定条件见[查询行为边界](#sectionclusteropstoolsbounds)。
- `error`：工具没有执行完成，或诊断业务失败。参数非法、工具不存在、未预期异常、`node`中指定的节点**全部**不在集群内，或`task_status`指定的`namespace`/`job`未命中任何任务对象时，JSON响应中的`data`字段为`null`，原因见`errors[]`；`diagnose`的诊断业务已执行但失败、超时或并发冲突时，`data`仍包含诊断业务字段，失败原因见`data.error`和`errors[]`。

> [!NOTE]
>
> 读取返回体的固定顺序：先看`status`，再看`errors`，最后看`data`。只有`status=ok`时，空业务数组才可解释为“本次完整范围内没有记录”；`partial`时`errors`可能给出部分不存在的节点，其余缺口原因需查服务端日志（业务层日志不带`request_id`，只能按`tool`与时间定位）。

## 查询结果data<a name="sectionclusteropstoolsdata"></a>

三类节点查询的节点级数据统一挂在`data.node`下，键为节点名、按节点名排序；`task_status`的`data.jobs[]`按任务项返回该名称命中的全部任务对象。节点对象只包含该工具实际存在的属性。

各表的“取值来源”列给出字段对应的数据源字段；计算得到的字段在来源列中注明。

时间字段的值均为UTC时间。

### faulty_device<a name="sectionclusteropstoolsfaulty"></a>

设备信息有两个来源：一是`mindx-dl/cluster-info-device-{m}`中该节点条目内的`DeviceList`字段；若其中没有该节点，则取`kube-system/mindx-dl-deviceinfo-{node}`的`DeviceInfoCfg`中的`DeviceInfo.DeviceList`字段。数据源字段说明见[cluster-info-device-{m}](04_clusterd/00_cluster_resources.md#table915714719368)和[Ascend Device Plugin设备信息](02_ascend_device_plugin.md#table13817185391117)。`DeviceList`按资源类型组织设备信息，`-Fault`、`-Unhealthy`、`-NetworkUnhealthy`、`-Recovering`是资源类型的后缀，例如`huawei.com/Ascend910-Fault`表示`huawei.com/Ascend910`资源的故障明细。

**表10** faulty_device的data字段

|字段|类型|取值来源|说明|
|---|---|---|---|
|node|object|各数据源中的节点名|以节点名为键的节点容器，见下表。|

`data.node.<节点名>`的字段：

|字段|类型|取值来源|说明|
|---|---|---|---|
|devices|array|`DeviceList`的`-Fault`、`-Unhealthy`/`-NetworkUnhealthy`/`-Recovering`；`cluster-info-node-cm`的`FaultDevList`|设备/节点级故障记录，见[表11](#tableclusteropsfaultrecord)；设备信息可读但无故障记录时为`[]`；没有该节点的设备信息且无节点级故障记录时省略。|
|switch|array|`cluster-info-switch-{x}`的`FaultCode`|交换机活动告警，字段见[表12](#tableclusteropsswitchrecord)；无记录时为`[]`。|
|dpu|array|`cluster-info-dpu-{n}`的`DPUInfo.DPUList[].FaultList`、`DPUInfo.NodeEvent.FaultList`|DPU设备故障与DPU节点事件，字段见[表13](#tableclusteropsdpurecord)；无记录时为`[]`。|
|public_faults|array|`statistic-fault-info`的`PublicFaults`|公共故障，字段见[表14](#tableclusteropspublicfaultrecord)；无记录时为`[]`。|
|node_health|object|`cluster-info-node-cm`的`NodeStatus`|节点健康，字段见[表15](#tableclusteropsnodehealth)；节点健康状态缺失、为空或不可用，或无节点级故障记录时省略。|

**表11** devices[]字段

<a name="tableclusteropsfaultrecord"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|device_id|string|`DeviceList`中`-Fault[].npu_name`；`cluster-info-node-cm`的`FaultDevList[].DeviceId`|设备标识。芯片级故障记录为设备名（如`Ascend910-3`）；节点级故障记录为设备ID，`DeviceId`缺失或为空时返回空字符串`""`。|
|device_type|string|`cluster-info-node-cm`的`FaultDevList[].DeviceType`；`DeviceList`中`-Fault[].fault_type`（仅节点级记录）|设备类型，统一为小写：芯片级记录固定为`npu`；节点级记录为设备类别的小写形式（如`node`、`nodeunhealthy`、`psu`等）；节点级记录的类别缺失或为空白时，JSON响应中该字段为`null`。|
|chip_type|string|`DeviceList`的资源前缀|设备所属整卡资源类型：`Ascend910`或`npu`；节点级记录在JSON响应中该字段为`null`。|
|fault_type|string|`DeviceList`中`-Fault[].fault_type`；`cluster-info-node-cm`的`FaultDevList[].DeviceType`|故障类型原值，如`CardUnhealthy`、`CardNetworkUnhealthy`、`NodeUnhealthy`、`PublicFault`等；节点级记录为设备类别原值（如`PSU`，保留大小写）；未提供时，JSON响应中该字段为`null`。|
|faults|array|`DeviceList`中`-Fault[]`；`cluster-info-node-cm`的`FaultDevList[]`（明细见下表）|按故障码展开的明细，见下表；无可用故障码时给出一条明细，JSON响应中该明细的`fault_code`字段为`null`；无故障明细时为`[]`。|
|superpod|object|`cluster-info-device-{m}`节点条目或`mindx-dl-deviceinfo-{node}`的`DeviceInfoCfg`中的`SuperPodID`、`RackID`、`ServerIndex`|超节点拓扑`{super_pod_id,rack_id,server_index}`；无拓扑时，JSON响应中该字段为`null`，其子字段也可能为`null`。|

`faults[]`字段：

|字段|类型|取值来源|说明|
|---|---|---|---|
|fault_code|string|`DeviceList`中`-Fault[].fault_code`；`cluster-info-node-cm`的`FaultDevList[].FaultCode`|故障码；无可用故障码时，JSON响应中该字段为`null`。|
|fault_handling|string|`DeviceList`中`-Fault[]`的`fault_time_and_level_map.<fault_code>.fault_level`，缺失时取`-Fault[].fault_handling`/`large_model_fault_level`/`fault_level`；`cluster-info-node-cm`的`FaultDevList[].FaultLevel`|故障等级（如`SeparateNPU`、`PreSeparateNPU`等）；未提供时，JSON响应中该字段为`null`。|
|last_time|string|`DeviceList`中`-Fault[].fault_time_and_level_map.<fault_code>.fault_time`；`cluster-info-node-cm`的`UpdateTime`|该故障码最近一次故障时间。无可用时间时，JSON响应中该字段为`null`。|

**表12** switch[]字段

<a name="tableclusteropsswitchrecord"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|device_id|string|`cluster-info-switch-{x}`的`FaultCode[].SwitchChipId`、`FaultCode[].SwitchPortId`|交换机芯片/端口标识，格式为`switch:<芯片ID>:<端口ID>`，如`switch:0:3`。芯片ID或端口ID缺失时省略对应部分，芯片ID和端口ID都缺失时为`switch`。该字段始终返回字符串，不会因标识来源不完整而在JSON中为`null`。|
|fault_handling|string|`cluster-info-switch-{x}`的`FaultTimeAndLevelMap.<AssembledFaultCode>_<SwitchChipId>_<SwitchPortId>.fault_level`，缺失或为空时取`FaultLevel`|故障等级。来源未提供、为空，或当前告警没有匹配的映射条目且无可用级别时，JSON响应中该字段为`null`。|
|fault_code|string|`cluster-info-switch-{x}`的`FaultCode[].AssembledFaultCode`|故障码。来源缺失、为空值或空白时，JSON响应中该字段为`null`；不从芯片或端口信息生成。|
|last_time|string|`cluster-info-switch-{x}`的`FaultTimeAndLevelMap.<AssembledFaultCode>_<SwitchChipId>_<SwitchPortId>.fault_time`，缺失或为空时取`FaultCode[].AlarmRaisedTime`，再缺失或为空时取文档级`UpdateTime`|最近一次告警时间，格式为UTC时间字符串。映射中没有有效时间时，依次尝试同一告警的`AlarmRaisedTime`和文档级`UpdateTime`；没有可用时间时，JSON响应中该字段为`null`。并非所有来源值都能转换，回退取`UpdateTime`时，它表示来源文档的更新时间，不等同于该告警的触发时间。|

> [!NOTE]
>
> - `switch[]`记录始终不包含`fault_type`字段；`fault_handling`、`fault_code`、`last_time`则在记录中保留，来源缺失或无法确定时，JSON响应中这些字段为`null`。
> - 字段值为`null`不表示“没有告警”。是否返回该记录由`FaultCode[]`中的告警条目决定；来源缺口可能表现为该记录的字段在JSON中为`null`，是否导致响应体`status=partial`见[查询行为边界](#sectionclusteropstoolsbounds)。

**表13** dpu[]字段

<a name="tableclusteropsdpurecord"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|device_id|string|`cluster-info-dpu-{n}`的`DPUInfo.DPUList[].DeviceID`，缺失时依次取`HcaName`、`EthName`|DPU标识：`DeviceID`存在时取其值，否则取`HcaName`（HCA名称）或`EthName`（以太网接口名称），统一加`dpu:`前缀；若`DeviceID`、`HcaName`、`EthName`都未提供，值为`dpu`。DPU节点事件不关联具体设备，值为空字符串`""`。|
|fault_handling|string|`cluster-info-dpu-{n}`的`FaultList[].FaultLevel`|故障等级。来源缺失、为空或其他不可用值时，JSON响应中该字段为`null`，不回退为`0`或空字符串。|
|fault_code|string|`cluster-info-dpu-{n}`的`FaultList[].FaultCode`|故障码。来源缺失、为空值或空白时，JSON响应中该字段为`null`。|
|last_time|string|`cluster-info-dpu-{n}`的`FaultList[].Time`，缺失或为空时取文档级`UpdateTime`|故障时间，格式为UTC时间字符串。当前故障的`Time`没有有效时间（如缺失、为空或无法转换）时，回退取文档级`UpdateTime`；两者均无可用时间时，JSON响应中该字段为`null`。`UpdateTime`表示文档更新时间，不等同于该故障的发生时间。|
|affected_npu|array|`cluster-info-dpu-{n}`的`DPUInfo.DPUList[].AffectedNPU`|仅DPU设备故障携带：受该DPU故障影响的NPU设备ID列表，来源未提供时返回`[]`；DPU节点事件的JSON响应中不包含该字段（不是空数组）。|

**表14** public_faults[]字段

<a name="tableclusteropspublicfaultrecord"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|device_id|string|`statistic-fault-info`的`PublicFaults.<节点名>[].devIds[]`|设备物理ID（如`5`）。`devIds`为空数组，或其中的设备ID缺失、为空时，`device_id`为空字符串`""`；`devIds`缺失或不是数组时，不返回这条公共故障记录。|
|fault_type|string|`statistic-fault-info`的`PublicFaults.<节点名>[].type`|公共故障类型；`public`/`publicfault`/`public_fault`归一为`PublicFault`，`NPU`/`Node`/`Network`/`Storage`等原样保留。|
|fault_handling|string|`statistic-fault-info`的`PublicFaults.<节点名>[].level`|故障等级。来源缺失、为空或仅含空白字符时，JSON响应中该字段为`null`。|
|fault_code|string|`statistic-fault-info`的`PublicFaults.<节点名>[].faultCode`|故障码。来源缺失、为空值或空白时，JSON响应中该字段为`null`。|
|last_time|string|`statistic-fault-info`的`PublicFaults.<节点名>[].faultTime`|故障产生时间，格式为UTC时间字符串。来源缺失或无法转换时，JSON响应中该字段为`null`。|

**表15** node_health字段

<a name="tableclusteropsnodehealth"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|node_status|string|`cluster-info-node-cm`的`NodeStatus`|节点健康状态，如`Healthy`、`UnHealthy`等；该节点无节点级故障记录时不出现该字段。|

**响应示例**

```json
{
  "request_id": "a1b2c3d4e5f647089a0b1c2d3e4f5a6b",
  "tool": "faulty_device",
  "status": "ok",
  "elapsed_ms": 46,
  "data": {
    "node": {
      "worker-a": {
        "devices": [
          {
            "device_id": "Ascend910-3",
            "device_type": "npu",
            "chip_type": "Ascend910",
            "fault_type": "CardUnhealthy",
            "faults": [
              {
                "fault_code": "8C084E00",
                "fault_handling": "ManuallySeparateNPU",
                "last_time": "2026-12-17T01:02:03Z"
              }
            ]
          }
        ],
        "switch": [],
        "dpu": [],
        "public_faults": [],
        "node_health": {
          "node_status": "UnHealthy"
        }
      }
    }
  },
  "errors": []
}
```

### isolated_device<a name="sectionclusteropstoolsisolated"></a>

**表16** isolated_device的data字段

|字段|类型|取值来源|说明|
|---|---|---|---|
|node|object|`clusterd-manual-info-cm`的data键（节点名）|以节点名为键的节点容器，设备记录见[表17](#tableclusteropsisolationcard)；节点没有隔离设备时`devices`为`[]`，没有该节点记录时不出现该字段。|

**表17** devices[]字段

<a name="tableclusteropsisolationcard"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|device_id|string|`clusterd-manual-info-cm`的`Total[]`|设备名，如`Ascend910-6`。|
|fault_level|string|`clusterd-manual-info-cm`的`Detail.<device>[].FaultLevel`|隔离状态（如`ManuallySeparateNPU`、`SilentFault`等）；同一设备有多个等级时按英文逗号拼接；无可用等级时为`unknown`。|
|fault_code|string|`clusterd-manual-info-cm`的`Detail.<device>[].FaultCode`|触发隔离的故障码，多条明细和设备有多个故障码时以英文逗号拼接、去重；设备无明细或明细中没有非空故障码时，JSON响应中该字段为`null`。|
|last_separate_time|string|`clusterd-manual-info-cm`的`Detail.<device>[].LastSeparateTime`|最近一次触发或刷新隔离的时间，格式为UTC时间字符串。设备无明细或明细中没有可转换的时间时，JSON响应中该字段为`null`。|

> [!NOTE]
>
> 隔离记录不输出`chip_type`、`summary`等字段；设备属于哪种芯片资源，请在`cluster_resource`的`data.node.<节点名>`下查看对应的`Ascend910`或`npu`字段。故障等级为`SeparateNPU`或`PreSeparateNPU`不代表设备已进入ClusterD隔离名单；未进入名单的设备不产生隔离记录。

**响应示例**

```json
{
  "request_id": "b2c3d4e5f6a74899a0b1c2d3e4f5a6b7",
  "tool": "isolated_device",
  "status": "ok",
  "elapsed_ms": 32,
  "data": {
    "node": {
      "worker-a": {
        "devices": [
          {
            "device_id": "Ascend910-6",
            "fault_level": "ManuallySeparateNPU",
            "fault_code": "8C084E00",
            "last_separate_time": "2026-12-17T01:02:03Z"
          }
        ]
      }
    }
  },
  "errors": []
}
```

### cluster_resource<a name="sectionclusteropstoolsresource"></a>

取值来源中的`Node`是Kubernetes集群的节点对象，`Pod`是Pod对象。

**表18** cluster_resource的data字段

|字段|类型|取值来源|说明|
|---|---|---|---|
|node|object|Node的`metadata.name`|以节点名为键的节点容器。只包含具有`huawei.com/Ascend910`或`huawei.com/npu`整卡资源的节点；纯CPU节点不出现。|

`data.node.<节点名>`下，`cpu`与`Ascend910`/`npu`是并列字段：

|字段|类型|取值来源|说明|
|---|---|---|---|
|cpu|object|Node的`status.capacity[cpu]`、`status.allocatable[cpu]`；Running Pod的普通容器`resources.requests[cpu]`|CPU资源块，见[表19](#tableclusteropscpu)。|
|Ascend910 / npu|object|Node的`status.capacity[资源名]`、`status.allocatable[资源名]`；Running Pod的普通容器`resources.requests[资源名]`|每个存在的整卡资源类型各输出一组字段，见[表20](#tableclusteropsnoderesource)；两种资源都存在时分别输出，不合并、不换算。|

**表19** cpu字段

<a name="tableclusteropscpu"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|capacity_cores|float|Node的`status.capacity[cpu]`|CPU容量，按核输出；来源值缺失或无法解析时，JSON响应中该字段为`null`。|
|allocatable_cores|float|Node的`status.allocatable[cpu]`|可分配CPU，按核输出；来源值缺失或无法解析时，JSON响应中该字段为`null`。|
|used_cores|float|Running Pod的`spec.containers[].resources.requests[cpu]`|已占用CPU，按核输出；没有容器申请时为0。|
|idle_cores|float|计算值（`allocatable_cores − used_cores`）|空闲CPU，按核输出；allocatable_cores不可知时，JSON响应中该字段为`null`。|

**表20** 整卡资源字段

<a name="tableclusteropsnoderesource"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|capacity|int|Node的`status.capacity[资源名]`|节点上该资源类型的整卡总数；来源值缺失或无法解析时，JSON响应中该字段为`null`。|
|allocatable|int|Node的`status.allocatable[资源名]`|可分配整卡数；来源值缺失或无法解析时，JSON响应中该字段为`null`。|
|used|int|Running Pod的`spec.containers[].resources.requests[资源名]`|已占用整卡数；没有容器申请时为0。|
|idle|int|计算值（`allocatable − used`）|空闲整卡数；allocatable不可知时，JSON响应中该字段为`null`。|
|fault|int|`cluster-info-device-{m}`或`mindx-dl-deviceinfo-{node}`的`DeviceList`中`-Fault[].npu_name`，以及`-Unhealthy`/`-NetworkUnhealthy`/`-Recovering`中未出现在`-Fault[]`的设备名|该资源类型的故障卡数，按设备名去重计数（仅统计`device_type=npu`、`device_id`非空且`chip_type`非空的设备记录）；证据不可知时，JSON响应中该字段为`null`，读到且无对应身份时为0。|
|isolated|int|`clusterd-manual-info-cm`的`Total[]`；归属使用`DeviceList`的设备名|该资源类型的隔离卡数，按设备名去重计数；隔离来源不可读、Node范围无法判定或成员无法归属时，JSON响应中该字段为`null`，读到且无成员时为0。|

> [!NOTE]
>
> - 不输出跨节点/全集群汇总，也没有`capacity−allocatable`与故障/隔离数量的“闭合”校验。
> - `fault`与`isolated`相互独立：同一张卡既故障又隔离时两个字段都计数，`fault`不扣减`isolated`。
> - `used`只计Running Pod的普通容器`requests`；不计`initContainers`、`limits`、`overhead`，也不读取设备实际利用率。

**响应示例<a name="sectionclusteropstoolsresourceexample"></a>**

```json
{
  "request_id": "3e6ca7b69e224443beb154543b7cbfb9",
  "tool": "cluster_resource",
  "status": "ok",
  "elapsed_ms": 118,
  "data": {
    "node": {
      "ascend-142": {
        "cpu": {
          "capacity_cores": 128.0,
          "allocatable_cores": 120.0,
          "used_cores": 2.0,
          "idle_cores": 118.0
        },
        "Ascend910": {
          "capacity": 8,
          "allocatable": 7,
          "used": 1,
          "idle": 6,
          "fault": 1,
          "isolated": 1
        }
      }
    }
  },
  "errors": []
}
```

### task_status<a name="sectionclusteropstoolstask"></a>

**表21** task_status的data字段

|字段|类型|取值来源|说明|
|---|---|---|---|
|jobs|array|请求参数`namespace`、`job`及命中的任务对象|按名称命中的全部任务项，按ACJob、VCJob固定顺序排列；每项含`namespace`、`job_name`、`job_type`、`status`、`pods`。单任务命中时列表长度为1，同名多类型命中时包含多项；两类任务对象均未命中时返回`status=error`、`data=null`（`TARGET_NOT_FOUND`），不返回空数组。|

**表22** pods[]字段

<a name="tableclusteropspods"></a>

|字段|类型|取值来源|说明|
|---|---|---|---|
|pod_name|string|Pod的`metadata.name`|Pod名称。|
|status|string|Pod的`status.phase`；容器的`status.containerStatuses[].state.waiting.reason`、`status.initContainerStatuses[].state.waiting.reason`|Pod状态，取值为`running`/`pending`/`completed`/`failed`/`unknown`/`CrashLoopBackOff`。|

`data.jobs[]`任务项字段：`namespace`（请求的命名空间）、`job_name`（请求的任务名）、`job_type`（命中的任务对象类型，`acjob`或`vcjob`）、`status`（AscendJob的`status.conditions[].type`；Volcano Job的`status.state.phase`归一后的任务状态：`running`/`completed`/`failed`/`pending`/`unknown`）、`pods`（该任务项的实时Pod，见[表22](#tableclusteropspods)）。`pods`的`metadata.ownerReferences[].uid`与对应任务项的`metadata.uid`一致时才算该任务项的Pod；恒为数组，无可核验Pod时为`[]`。

> [!NOTE]
>
> 任务状态以任务对象自身状态为准，不从Pod推断；Pod只用于展示。同名ACJob和VCJob同时命中时，`data.jobs[]`分别返回每项任务及其状态，不合并为一个状态，也不因此标记`partial`。单个任务项状态无法判定时该项`status=unknown`、返回体`status=partial`。任务不存在时返回`status=error`（`errors[0].code=TARGET_NOT_FOUND`）；任务对象读取失败（无权限、超时等）时返回`status=partial`。

**响应示例**

```json
{
  "request_id": "c3d4e5f6a7b849009a0b1c2d3e4f5a6b",
  "tool": "task_status",
  "status": "ok",
  "elapsed_ms": 41,
  "data": {
    "jobs": [
      {
        "namespace": "training",
        "job_name": "train-a",
        "job_type": "acjob",
        "status": "running",
        "pods": [
          {
            "pod_name": "train-a-worker-0",
            "status": "running"
          }
        ]
      }
    ]
  },
  "errors": []
}
```

任务不存在时（HTTP状态码404）：

```json
{
  "request_id": "d4e5f6a7b8c949009a0b1c2d3e4f5a6b",
  "tool": "task_status",
  "status": "error",
  "elapsed_ms": 6,
  "data": null,
  "errors": [
    {
      "code": "TARGET_NOT_FOUND",
      "source_id": null,
      "path": "job",
      "message": "task training/missing-job not found",
      "retryable": false
    }
  ]
}
```

## 诊断工具（diagnose）<a name="sectionclusteropstoolsdiagnose"></a>

**表23** 诊断工具入参

|参数|类型|必填|说明|
|---|---|---|---|
|job|string|是|任务名（任务CR名称）。|
|namespace|string|否|任务所在命名空间，默认`default`。|
|refresh|boolean|否|默认`false`；置为`true`时忽略缓存，强制重新诊断。|

> [!NOTE]
>
> 当前按命名空间（`namespace`）和任务名（`job`）识别任务，不区分任务类型。若同一命名空间下不同类型（例如ACJob和VCJob）存在同名任务，请自行确认所选任务，避免误诊断其他类型任务。

`diagnose`的`data`字段与`/diag`响应中的业务字段一致，字段含义见[Agent Core、Node Collector与Kubectl Plugin](20_clusterops_agent.md#sectionascendclusteropsdiag)中的`/diag`响应说明。

`POST /tools/diagnose`（`kubectl clusterops tool diagnose`）会对诊断结果做展示处理，有模型时生成总结，无模型时使用确定性报告文本，结果写入`data.final_text`。诊断业务被执行时（包括诊断失败），HTTP响应都会包含`data.final_text`。缓存命中且缓存中已有`final_text`时直接复用，不再重新生成总结。

**表24** 诊断工具的status与错误码

|场景|status|error code|
|---|---|---|
|诊断成功|`ok`|—|
|部分节点未采集或上报为空|`partial`|—|
|任务不存在|`error`|`INTERNAL_ERROR`|
|同一任务诊断进行中|`error`|`INTERNAL_ERROR`|
|诊断失败|`error`|`INTERNAL_ERROR`|
|诊断超时|`error`|`INTERNAL_ERROR`|

`status=partial`时`errors[]`为空，没有错误码。未采集节点和上报为空的节点分别记录在`data.incomplete_nodes`、`data.empty_nodes`中，`data.diag_report_text`和`data.final_text`中也会附带这些节点的提示。

并发冲突只发生在同一任务重复诊断时：同一任务诊断进行中时，`data.error`和`errors[].message`会提示`job=<任务名> is being diagnosed (started at <时间>), please do not run it again`，错误码为`INTERNAL_ERROR`。不同任务可以同时诊断。

**响应示例**（省略部分空字段和报告明细）

```json
{
  "request_id": "d4e5f6a7b8c949009a0b1c2d3e4f5a6b",
  "tool": "diagnose",
  "status": "ok",
  "elapsed_ms": 52310,
  "data": {
    "pods": [
      {
        "pod_name": "train-a-worker-0",
        "node": "worker-a",
        "phase": "Running"
      }
    ],
    "collected": [
      {
        "node": "worker-a",
        "ok": true
      }
    ],
    "diag_report": {
      "Root_Cluster": {
        "analyze_success": true
      }
    },
    "diag_report_text": "故障诊断报告文本",
    "error": null,
    "final_text": "故障诊断报告文本"
  },
  "errors": []
}
```

## 错误码与状态映射<a name="sectionclusteropstoolserrors"></a>

`errors[]`只承载执行失败、显式指定的节点不存在，以及`task_status`指定的任务不存在三类情况。其错误码与HTTP状态、返回体`status`、`data`的对应关系如下。

**表25** `errors[]`错误码

|错误码|返回体`status`|HTTP状态|典型场景|
|---|---|---|---|
|`INVALID_ARGUMENT`|`error`|422|参数类型、取值或未知参数校验失败。|
|`TOOL_NOT_FOUND`|`error`|404|对应工具不存在。|
|`TARGET_NOT_FOUND`|`error`|404|`node`中指定的节点全部不在集群内；或`task_status`查询的`namespace`/`job`未命中任何任务对象。|
|`TARGET_NOT_FOUND`|`partial`|200|`node`中指定的节点部分不存在。|
|`INTERNAL_ERROR`|`error`|500|未预期内部异常；诊断失败、超时、并发冲突也归此码。|

说明：

- `status=error`时，JSON响应中的`data`字段为`null`（`diagnose`的业务失败除外，见[status取值说明](#sectionclusteropstoolsenvelopestatus)），`errors[]`中至少有一条issue，其`code`为表25中的错误码。
- `status=partial`时，`data`保留已读部分，HTTP状态为200；只有`TARGET_NOT_FOUND`（部分节点不存在）这种情况会在`errors[]`中给出错误码，其余`partial`场景的`errors[]`为空。

`TARGET_NOT_FOUND`的返回：

- `node`中指定的节点全部不在集群内：`status=error`，HTTP状态为404，JSON响应中的`data`字段为`null`，`errors[0].message=all requested nodes were not found: node <name1>,<name2> not found`。
- `node`中指定的节点部分不存在：`status=partial`，HTTP状态为200，`errors[]`合并为一条issue，其`message=node <name1>,<name2> not found`（单节点为`message=node <name> not found`），存在的节点在`data`中正常返回。
- `task_status`指定的`namespace`/`job`在ACJob和VCJob两类任务对象中都不存在：`status=error`，HTTP状态为404，JSON响应中的`data`字段为`null`，`errors[0]`的`code=TARGET_NOT_FOUND`、`path=job`、`message=task <namespace>/<job> not found`。若任务对象读取失败（无权限、超时等）而无法确认是否存在，则仍返回`status=partial`、`data.jobs=[]`、`errors=[]`，不能当作任务不存在。

> [!NOTE]
>
> 除指定的节点不存在、指定的任务不存在外，业务层查询问题不会出现在`errors[]`，也不改变HTTP状态，只记服务端日志。日志中的业务码包括`SOURCE_NOT_FOUND`（来源缺失）/`SOURCE_FORBIDDEN`（无权限）/`SOURCE_INVALID`（内容损坏、字段非法）/`SOURCE_UNAVAILABLE`（超时/不可达/分页中断）。它们的影响通过`status=partial`或JSON响应中`data`下的对应字段为`null`体现；该值为`null`表示不可知，不代表`0`或没有记录。

## 查询行为边界<a name="sectionclusteropstoolsbounds"></a>

- **读取超时与分页**：每次Kubernetes读取使用固定的5秒单次超时，分页读取时每页500个条目，使用`continue`翻页直至读完；超时与不可达统一归类为`SOURCE_UNAVAILABLE`，不重试。查询不设时间/字节预算，也不暴露配置项。
- **范围语义**：`node=null`表示ServiceAccount可见的全量节点；全量结果的`data.node`只包含当前Node列表中的节点，CM中不属于当前Node列表的残留节点记录不返回。`node=[]`表示空范围，返回空结果并标记`ok`；指定的节点列表去重保序，上限20000个节点。
- **指定节点的存在性**：`node`非空时，先按ServiceAccount可见的Node列表校验。全部节点不存在时返回`status=error`，部分节点不存在时从读取范围剔除缺失节点并返回`status=partial`，错误与返回格式见[错误码与状态映射](#sectionclusteropstoolserrors)。Node列表本身读不全（权限、超时或分页中断，即使已读到部分节点）时无法判定节点范围：`faulty_device`、`isolated_device`不返回任何节点数据（`data.node={}`），已读到的节点也不返回，返回`status=partial`；`cluster_resource`不依赖节点范围判定，按已成功读取的Node/Pod结果返回并标记`partial`，一个节点都没读到时`data.node={}`。
- **完整性判定**：
  - `faulty_device`：
    - `ok`：目标节点都被设备事实覆盖；节点健康状态可读；设备事实已提供该节点级故障记录，或节点级故障列表可读/为空；没有请求节点缺失。
    - `partial`：目标节点未被设备事实覆盖；节点摘要内容无法解析或`NodeStatus`不可读；节点级故障列表不可读且没有其他节点级记录；来源读取失败；请求节点部分不存在。
    - `cluster-info-node-cm`为空，或目标节点不在摘要条目中，表示没有节点级故障记录，不视为数据缺失。
    - `device_type`，`fault_type`，`fault_handling`无法确定时，JSON响应中对应字段为`null`，记录仍返回，不改变`status`。
    - Switch/DPU/公共故障读取失败不影响`faulty_device`返回体的`status`。
    - CM中不属于当前Node列表的残留节点不返回。
  - `isolated_device`：隔离CM可读且当前Node列表中的节点名单可完整解析即`ok`；CM不存在视为合法空集；CM中不在Node列表的残留节点不返回。
  - `cluster_resource`：Node/Pod列表完整、请求节点都存在、`capacity/allocatable`可解析且`capacity≥allocatable`即`ok`。请求节点存在但没有任何整卡资源键时，不生成该节点的条目，状态仍为`ok`；指定的节点只带不受支持的NPU类资源时为`partial`。JSON响应中`fault`字段为`null`表示对应资源类型的设备信息不可读或无法判定；`isolated`字段为`null`表示隔离名单不可读、Node范围无法判定、该节点的隔离名单解析不完整，或隔离设备无法归属到该资源类型。
  - `task_status`：已返回的全部任务项中，每个任务对象UID可核验、任务状态可判定（不为`unknown`），且Pod列表完整，返回体才为`ok`。同名ACJob/VCJob双命中本身不构成`partial`；任一任务项缺UID或状态无法判定、任务CR读取有缺口或Pod列表不完整时返回`partial`，已返回任务项仍各自保留其字段和状态。任务不存在的错误返回及读取失败时的返回口径见[错误码与状态映射](#sectionclusteropstoolserrors)。
- **读取中断**：分页在某一页失败后停止翻页并保留已读数据；按指定节点逐个读取时，遇到非404失败即停止后续读取并保留已读节点。以上均体现在`status=partial`，不进入`errors[]`；但Node列表本身未读完时，`faulty_device`、`isolated_device`按上一条整体不返回节点数据。
- **节点级故障与芯片级故障**：`mindx-dl/cluster-info-device-{m}`节点条目内`DeviceList`的`-Fault[]`，或`kube-system/mindx-dl-deviceinfo-{node}`的`DeviceInfoCfg`中`DeviceInfo.DeviceList`的`-Fault[]`，其中`npu_name`为空表示节点级事实（JSON响应中`chip_type`字段为`null`），非空表示芯片级；`mindx-dl/cluster-info-node-cm`的`FaultDevList[]`全部是节点级事实。工具按来源返回的`npu_name`判定层级，不额外推断。节点级补源只在设备信息中没有节点级条目时读取。
- **故障/隔离统计**：`cluster_resource`的`fault`和`isolated`独立统计。`fault`统计设备故障记录中的故障卡，`isolated`统计ClusterD隔离名单中的隔离卡，同一张卡可以同时计入两个字段。它们不从`capacity`和`allocatable`的差值推算，也不要求`capacity`、`allocatable`、`fault`、`isolated`之间满足加减关系。无法判定某资源类型的统计时，JSON响应中对应字段为`null`，例如Node范围无法判定时`fault`和`isolated`均为`null`，不会以`0`表示未知；`capacity`、`allocatable`、`used`、`idle`等其他字段仍按已读取的数据返回。
- **预隔离**：`fault_handling=PreSeparateNPU`保留在`faulty_device`的`devices[].faults[]`中，不单独计数，也不计为已隔离卡（隔离只认ClusterD名单）。
- **任务状态推断**：只读每个任务对象自身的`status`；Pod不参与判定。同名ACJob/VCJob同时命中时，JSON响应在`data.jobs[]`中逐项返回各自的任务状态。

## Kubectl Plugin使用<a name="sectionclusteropstoolscli"></a>

**表26** 查询相关子命令

|命令|说明|
|---|---|
|`kubectl clusterops tools [--json]`|获取工具清单（对应`GET /tools`）。|
|`kubectl clusterops tool <name> [--param NAME=VALUE ...] [--params-json JSON]`|工具执行（对应`POST /tools/{name}`），是唯一的工具执行子命令。|

**参数写法<a name="sectionclusteropstoolscliparams"></a>**

- `--param NAME=VALUE`可重复。同一个`NAME`出现多次时，表示一次传入多个值；只出现一次时，表示传入一个值。对于`node`，传入一个节点名时只查询该节点。
- `--params-json '<JSON>'`直接传完整参数对象，适合空数组等`--param`不便表达的写法；与`--param`互斥。
- `--param NAME=`表示空字符串；`null`用`--param NAME=null`；空数组请用`--params-json '{"node": []}'`。
- `VALUE`按工具参数定义（即`GET /tools`返回的`input_schema`字段）转换，布尔只接受`true`/`false`，整数/数字严格解析。未知参数和类型错误在本地报错，不发起执行请求。
- 每次执行时，都会先重新获取工具清单再执行，不缓存工具参数定义。服务端仍是最终校验方。

**示例<a name="sectionclusteropstoolscliexample"></a>**

```shell
kubectl clusterops tools
kubectl clusterops tools --json
kubectl clusterops tool faulty_device --param node=worker-a
kubectl clusterops tool isolated_device --param node=worker-a --json
kubectl clusterops tool cluster_resource
kubectl clusterops tool task_status --param job=train-a --param namespace=training
kubectl clusterops tool faulty_device --param node=worker-a --param node=worker-b
kubectl clusterops tool isolated_device --params-json '{"node": []}'
kubectl clusterops tool diagnose --param job=train-a --json
kubectl clusterops tool diagnose --param job=train-a --param refresh=true --json
```

**退出码<a name="sectionclusteropstoolscliexit"></a>**

退出码是`kubectl clusterops tool <name>`命令的进程退出状态，不会打印在命令输出中。

|场景|退出码|
|---|---|
|查询`status=ok`|0|
|查询`status=partial`|3|
|查询或诊断`status=error`|1|
|本地参数/转换失败|2|

> [!NOTE]
>
> 通过`kubectl clusterops tool <name>`命令执行时，加`--json`只输出一个JSON对象，不混入其他提示。不加`--json`时以表格展示结果（表格模式），`partial`会在表格结果之外单独输出提示（含`request_id`），并逐条列出`errors[]`中的缺失节点。其余缺口原因需查看agent-core日志。表格列与各工具的对应关系见[工具使用](../04_usage/14_clusterops_agent/05_querying_cluster_status.md)。

## 与`/diag`接口的关系<a name="sectionclusteropstoolsdiag"></a>

- `POST /diag`返回诊断JSON，不带统一返回体，供`kubectl ascend-diag`使用。
- `POST /tools/diagnose`是同一诊断链使用统一返回体的入口，HTTP响应的`data`字段与`/diag`业务字段一一对应（含`final_text`），供`kubectl clusterops tool diagnose`使用。
