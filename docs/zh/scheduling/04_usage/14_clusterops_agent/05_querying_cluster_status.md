# 工具使用<a name="ZH-CN_TOPIC_00000026clusteropsquery01"></a>

集群运维Agent除故障诊断外，还提供故障设备、隔离卡、集群资源和任务状态四类只读查询，并可通过统一入口调用诊断工具。无需登录节点或逐个查看ConfigMap，通过`kubectl clusterops`即可获取统一格式的查询结果。

## 前提条件<a name="sectionclusteropsqueryprereq"></a>

- 已完成Agent Core、Node Collector和Kubectl Plugin的安装部署，操作请参见[手动安装](../../03_installation_guide/02_installation/01_manual_installation.md)。
- 本机已安装kubectl，且kubeconfig具备访问集群的权限；`kubectl port-forward`可用（依赖socat）。
- Agent Core运行正常，且ServiceAccount具备查询所需的ConfigMap与任务CR只读权限（`agent-core.yaml`默认已包含，权限要求参见[查询工具接口](../../06_api/21_clusterops_agent_tools.md#sectionclusteropstoolspermissions)）。

## 获取工具清单<a name="sectionclusteropsquerycatalog"></a>

如果不清楚当前Agent Core提供了哪些工具，可以先执行以下命令查看工具清单：

```shell
kubectl clusterops tools
```

命令输出工具清单，包含全部工具及入参概要。加`--json`可查看工具清单中的完整信息（工具名、说明、参数定义），用于确认参数名称与类型。

## 查询故障设备<a name="sectionclusteropsqueryfaulty"></a>

### 用法1：查询全集群

```shell
kubectl clusterops tool faulty_device
```

不传`node`参数（缺省为`null`）时查询全集群。不加`--json`时默认以表格展示（下文称表格模式），先输出故障设备表，存在节点健康记录时再输出节点健康表（表格中以`NODE_HEALTH`标识）。

输出示例如下（数据仅供参考）：

```output
NODE      SOURCE   DEVICE        TYPE             HANDLING      CODES      LAST_TIME                  EXTRA
worker-a  devices  Ascend910-3   CardUnhealthy    SeparateNPU   00776711   2026-11-09T02:11:26Z       superpod=1/0/3
NODE_HEALTH
NODE      STATUS
worker-a  UnHealthy
```

### 用法2：查询单个节点

```shell
kubectl clusterops tool faulty_device --param node=worker-a
```

传入`node`参数时只查询传入的节点，输出格式与用法1相同，表中只包含指定节点的记录。输出示例如下（数据仅供参考）：

```output
NODE      SOURCE   DEVICE        TYPE             HANDLING      CODES      LAST_TIME                  EXTRA
worker-a  devices  Ascend910-3   CardUnhealthy    SeparateNPU   00776711   2026-11-09T02:11:26Z       superpod=1/0/3
NODE_HEALTH
NODE      STATUS
worker-a  UnHealthy
```

### 用法3：查询单个节点并输出JSON

```shell
kubectl clusterops tool faulty_device --param node=worker-a --json
```

加`--json`输出完整、准确的JSON结果。表格只是结果摘要，内容由JSON结果中`data.node`下的记录整理得到。各列含义及取值来源见[故障设备表格字段说明](#故障设备表格字段说明)。

JSON输出示例如下（数据仅供参考）：

```json
{
  "request_id": "3e6ca7b69e224443beb154543b7cbfb9",
  "tool": "faulty_device",
  "status": "ok",
  "elapsed_ms": 35,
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
                "fault_code": "00776711",
                "fault_handling": "SeparateNPU",
                "last_time": "2026-11-09T02:11:26Z"
              }
            ],
            "superpod": {
              "super_pod_id": 1,
              "rack_id": 0,
              "server_index": 3
            }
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

响应体解读：

- `status=ok`表示本次范围内读取完整且解析无误；`status`取值说明见[理解返回结果](#理解返回结果)。
- `data.node`的键是指定节点`worker-a`；`devices`中每条记录对应故障设备表的一行，`device_id`对应`DEVICE`列，`fault_type`对应`TYPE`列。
- `devices[].faults[]`中的`fault_code`、`fault_handling`、`last_time`分别对应`CODES`、`HANDLING`、`LAST_TIME`列；`superpod`对应`EXTRA`列。
- `node_health.node_status`对应节点健康表`NODE_HEALTH`的`STATUS`列；`switch`、`dpu`、`public_faults`为空数组表示本次查询范围内没有对应来源的记录。

### 故障设备表格字段说明

故障设备表列名说明：

| 列 | 说明 |
|---|---|
| NODE | 节点名 |
| SOURCE | 记录来源 |
| DEVICE | 设备标识 |
| TYPE | 故障类型 |
| HANDLING | 故障等级 |
| CODES | 故障码 |
| LAST_TIME | 最近一次故障时间（UTC） |
| EXTRA | 关联信息 |

`TYPE`列显示来源记录的故障类型（`fault_type`），该字段为空时显示记录类别（`device_type`）。常见取值包括`CardUnhealthy`（芯片故障）、`CardNetworkUnhealthy`（参数面网络故障）、`NodeUnhealthy`（节点故障）、`PublicFault`（公共故障），以及节点级故障记录的设备类别原值（如`PSU`、`CPU`，保留来源大小写）。该列不做额外转换，取值和大小写均以来源数据为准。字段定义见[查询工具接口](../../06_api/21_clusterops_agent_tools.md#tableclusteropsfaultrecord)。

节点健康表（`NODE_HEALTH`）列名说明：

| 列 | 说明 |
|---|---|
| NODE | 节点名 |
| STATUS | 节点健康状态，如`Healthy`、`UnHealthy`等 |

表格列与返回JSON字段的对应关系如下。

| 表格/列 | 返回JSON中的字段 |
|---|---|
| 故障设备表NODE | `data.node`的节点名键 |
| 故障设备表SOURCE | `data.node.<节点名>`下的记录来源：`devices`记录为设备或节点级故障，`switch`记录为交换机告警，`dpu`记录为DPU故障或节点事件，`public_faults`记录为公共故障 |
| 故障设备表DEVICE | 上述记录中的`device_id` |
| 故障设备表TYPE | `devices`记录中的`fault_type`，为空时取`device_type`；`public_faults`记录中的`fault_type`；`switch`/`dpu`记录无对应字段 |
| 故障设备表HANDLING | `devices`记录下`faults`记录中的`fault_handling`；`switch`/`dpu`/`public_faults`记录中的`fault_handling` |
| 故障设备表CODES | `devices`记录下`faults`记录中的`fault_code`；`switch`/`dpu`/`public_faults`记录中的`fault_code` |
| 故障设备表LAST_TIME | `devices`记录下`faults`记录中的`last_time`；`switch`/`dpu`/`public_faults`记录中的`last_time` |
| 故障设备表EXTRA | `devices`记录中的`superpod`；`dpu`设备故障记录中的`affected_npu` |
| 节点健康表NODE | `data.node`的节点名键 |
| 节点健康表STATUS | `data.node.<节点名>.node_health.node_status` |

> [!NOTE]
>
> - 表中的每条记录都是查询时刻数据来源中保留的故障记录。故障恢复且数据来源不再保留该记录后，后续查询不再显示；记录是否显示与`HANDLING`处理等级无关。
> - 记录只表示数据来源报告了该故障，不代表设备已被隔离或不可调度；隔离状态请使用`tool isolated_device`查询。
> - 只有数据来源中存在节点健康状态的节点才会显示在节点健康表（`NODE_HEALTH`）中；存在`switch`/`dpu`/`public_faults`记录的节点会显示在故障设备表中对应来源的行里。表格只输出实际记录，不会为没有设备故障记录的节点补`SOURCE=devices`的占位行。

## 查询隔离卡<a name="sectionclusteropsqueryisolated"></a>

### 用法1：查询全集群

```shell
kubectl clusterops tool isolated_device
```

不传`node`参数（缺省为`null`）时查询全集群。不加`--json`时默认以表格逐卡输出隔离记录，不输出汇总数。

输出示例如下（数据仅供参考）：

```output
NODE      DEVICE        FAULT_LEVEL           FAULT_CODE   LAST_SEPARATE_TIME
worker-a  Ascend910-6   ManuallySeparateNPU   00776711     2026-11-09T02:11:26Z
```

| 列 | 说明 |
|---|---|
| NODE | 节点名 |
| DEVICE | 隔离设备名 |
| FAULT_LEVEL | 隔离状态，取自ClusterD隔离名单中的故障等级原值，如`ManuallySeparateNPU`、`SilentFault`等；同一设备有多个等级时按英文逗号拼接；无可用等级时为`unknown` |
| FAULT_CODE | 触发隔离的故障码，多个以逗号拼接 |
| LAST_SEPARATE_TIME | 最近一次触发或刷新隔离的时间（UTC） |

### 用法2：查询单个节点

```shell
kubectl clusterops tool isolated_device --param node=worker-a
```

传入`node`参数时只查询传入的节点，输出格式与用法1相同，表中只包含指定节点的记录。输出示例如下（数据仅供参考）：

```output
NODE      DEVICE        FAULT_LEVEL           FAULT_CODE   LAST_SEPARATE_TIME
worker-a  Ascend910-6   ManuallySeparateNPU   00776711     2026-11-09T02:11:26Z
```

### 用法3：查询单个节点并输出JSON

```shell
kubectl clusterops tool isolated_device --param node=worker-a --json
```

加`--json`输出完整、准确的JSON结果。表格只是结果摘要，内容由JSON结果中`data.node`下的记录整理得到。隔离卡表列名与JSON字段的对应关系如下。

| 表格/列 | 返回JSON中的字段 |
|---|---|
| 隔离卡表NODE | `data.node`的节点名键 |
| 隔离卡表DEVICE | `data.node.<节点名>.devices`记录中的`device_id` |
| 隔离卡表FAULT_LEVEL | `data.node.<节点名>.devices`记录中的`fault_level` |
| 隔离卡表FAULT_CODE | `data.node.<节点名>.devices`记录中的`fault_code` |
| 隔离卡表LAST_SEPARATE_TIME | `data.node.<节点名>.devices`记录中的`last_separate_time` |

JSON输出示例如下（数据仅供参考）：

```json
{
  "request_id": "3e6ca7b69e224443beb154543b7cbfb9",
  "tool": "isolated_device",
  "status": "ok",
  "elapsed_ms": 12,
  "data": {
    "node": {
      "worker-a": {
        "devices": [
          {
            "device_id": "Ascend910-6",
            "fault_level": "ManuallySeparateNPU",
            "fault_code": "00776711",
            "last_separate_time": "2026-11-09T02:11:26Z"
          }
        ]
      }
    }
  },
  "errors": []
}
```

响应体解读：

- `status=ok`表示本次范围内读取完整且解析无误；`status`取值说明见[理解返回结果](#理解返回结果)。
- `data.node`以节点名为键，本例中指定节点为`worker-a`；该节点的`devices`中每条记录对应隔离卡表的一行，`device_id`、`fault_level`、`fault_code`、`last_separate_time`分别对应`DEVICE`、`FAULT_LEVEL`、`FAULT_CODE`、`LAST_SEPARATE_TIME`列。
- `errors`为空数组表示本次查询没有上报执行错误。

> [!NOTE]
>
> 隔离名单只来自ClusterD的`clusterd-manual-info-cm`，不读取Ascend Device Plugin在`mindx-dl-deviceinfo-<节点>`中上报的`ManuallySeparateNPU`。故障记录中的处理等级为`SeparateNPU`（隔离）或`PreSeparateNPU`（预隔离）时，不代表设备已进入该名单；只有已进入ClusterD隔离名单的设备才会在查询结果中显示。

## 查询集群资源<a name="sectionclusteropsqueryresource"></a>

### 用法1：查询全集群

```shell
kubectl clusterops tool cluster_resource
```

不传`node`参数（缺省为`null`）时查询全集群。不加`--json`时默认以表格按节点、资源类型输出明细，不输出全集群汇总。

输出示例如下（数据仅供参考）：

```output
NODE      RESOURCE   CAPACITY   ALLOCATABLE   USED   IDLE   FAULT   ISOLATED
worker-a  cpu        128.0      120.0         2.0    118.0
worker-a  Ascend910  8          7             1      6      1       1
worker-b  cpu        128.0      120.0         0.0    120.0
worker-b  Ascend910  8          8             0      8      0       0
```

`NODE`和`RESOURCE`共同标识一行。例如，`worker-a`的`Ascend910`行给出该节点整卡的容量、可分配、已占用、空闲、故障和隔离数量；纯CPU节点不出现。

| 列 | 说明 |
|---|---|
| NODE | 节点名 |
| RESOURCE | 资源类型：`cpu`，或整卡资源类型`Ascend910`/`npu` |
| CAPACITY | 节点上该资源的总量；CPU按核、NPU按卡 |
| ALLOCATABLE | 节点上该资源可分配给Pod的数量；CPU按核、NPU按卡 |
| USED | 该节点上Running Pod的普通容器`requests`之和；不计initContainer、limits，也不读实际利用率 |
| IDLE | 可分配量`ALLOCATABLE`减去已占用数量`USED`后的剩余量；`ALLOCATABLE`无法确定时为空 |
| FAULT | 该节点该资源类型的故障卡数，同一张卡只计一次；无法确定时为空，确认没有故障卡时为`0` |
| ISOLATED | 该节点该资源类型的隔离卡数，同一张卡只计一次；无法确定时为空，确认没有隔离卡时为`0` |

`RESOURCE`列中的`Ascend910`和`npu`分别对应Kubernetes资源名`huawei.com/Ascend910`和`huawei.com/npu`：Atlas训练系列产品、Atlas A2系列产品、Atlas A3系列产品等使用`huawei.com/Ascend910`，Ascend 950PR&950DT系列产品使用`huawei.com/npu`。同一节点同时存在两种整卡资源时，分别输出一行。

### 用法2：查询单个节点

```shell
kubectl clusterops tool cluster_resource --param node=worker-a
```

传入`node`参数时只查询传入的节点。输出格式与用法1相同，表中只包含指定节点的资源明细。输出示例如下（数据仅供参考）：

```output
NODE      RESOURCE   CAPACITY   ALLOCATABLE   USED   IDLE   FAULT   ISOLATED
worker-a  cpu        128.0      120.0         2.0    118.0
worker-a  Ascend910  8          7             1      6      1       1
```

### 用法3：查询全集群并输出JSON

```shell
kubectl clusterops tool cluster_resource --json
```

加`--json`输出完整、准确的JSON结果。表格只是结果摘要，内容由JSON结果中`data.node`下的记录整理得到。可同时使用`--param node=worker-a`限定查询范围。

表格列与返回JSON字段的对应关系如下。以下字段均在`data.node.<节点名>`下，`<资源类型>`为`Ascend910`或`npu`。

| 表格/列 | 返回JSON中的字段 |
|---|---|
| 集群资源表NODE | `data.node`的节点名键 |
| 集群资源表RESOURCE | 资源对象名：`cpu`、`Ascend910`或`npu` |
| 集群资源表CAPACITY | `RESOURCE`为`cpu`时，对应`cpu.capacity_cores`；`RESOURCE`为`Ascend910`或`npu`时，对应`<资源类型>.capacity` |
| 集群资源表ALLOCATABLE | `RESOURCE`为`cpu`时，对应`cpu.allocatable_cores`；`RESOURCE`为`Ascend910`或`npu`时，对应`<资源类型>.allocatable` |
| 集群资源表USED | `RESOURCE`为`cpu`时，对应`cpu.used_cores`；`RESOURCE`为`Ascend910`或`npu`时，对应`<资源类型>.used` |
| 集群资源表IDLE | `RESOURCE`为`cpu`时，对应`cpu.idle_cores`；`RESOURCE`为`Ascend910`或`npu`时，对应`<资源类型>.idle` |
| 集群资源表FAULT | `RESOURCE`为`Ascend910`或`npu`时，对应`<资源类型>.fault`；`RESOURCE`为`cpu`时无对应字段 |
| 集群资源表ISOLATED | `RESOURCE`为`Ascend910`或`npu`时，对应`<资源类型>.isolated`；`RESOURCE`为`cpu`时无对应字段 |

JSON输出示例如下（数据仅供参考）：

```json
{
  "request_id": "3e6ca7b69e224443beb154543b7cbfb9",
  "tool": "cluster_resource",
  "status": "ok",
  "elapsed_ms": 18,
  "data": {
    "node": {
      "worker-a": {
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
      },
      "worker-b": {
        "cpu": {
          "capacity_cores": 128.0,
          "allocatable_cores": 120.0,
          "used_cores": 0.0,
          "idle_cores": 120.0
        },
        "Ascend910": {
          "capacity": 8,
          "allocatable": 8,
          "used": 0,
          "idle": 8,
          "fault": 0,
          "isolated": 0
        }
      }
    }
  },
  "errors": []
}
```

响应体解读：

- `status=ok`表示本次范围内读取完整且解析无误；`status`取值说明见[理解返回结果](#理解返回结果)。
- `data.node`以节点名为键。每个节点下，`cpu`是CPU资源对象，`Ascend910`和`npu`是整卡资源对象，每个对象对应资源表中的一行；两种整卡资源都存在时分别输出。
- 例如，`data.node["worker-a"].Ascend910`的`capacity`、`allocatable`、`used`、`idle`、`fault`、`isolated`分别对应资源表的`CAPACITY`、`ALLOCATABLE`、`USED`、`IDLE`、`FAULT`、`ISOLATED`列；`worker-b`的记录采用同一结构。
- `data.node["worker-a"].cpu`的`capacity_cores`、`allocatable_cores`、`used_cores`、`idle_cores`分别对应资源表的`CAPACITY`、`ALLOCATABLE`、`USED`、`IDLE`列，单位为核；CPU记录不包含`FAULT`和`ISOLATED`对应的字段。
- `errors`为空数组表示本次查询没有上报执行错误。

> [!NOTE]
>
> - `FAULT`和`ISOLATED`分别统计，同一张卡可以同时计入两项。
> - `FAULT`或`ISOLATED`为空表示对应信息当前不可用；具体原因请查看agent-core日志。
> - 只统计具有整卡资源（`Ascend910`/`npu`）的节点；纯CPU节点不出现。

## 查询任务状态<a name="sectionclusteropsquerytask"></a>

### 用法1：查询默认命名空间中的任务

```shell
kubectl clusterops tool task_status --param job=train-a
```

传入`job`参数查询指定任务，不传`namespace`时默认查询`default`命名空间。不加`--json`时默认以表格模式输出任务行和Pod清单，不输出全集群汇总。

输出示例如下（数据仅供参考）：

```output
job: train-a ns=default type=acjob status=running
pod                status
train-a-worker-0   running
train-a-worker-1   running
```

第一行是任务行，`ns=default`表示任务位于`default`命名空间；下面的`pod`和`status`两列是当前任务实例的Pod清单，不是其他任务的Pod。

同名同namespace同时命中ACJob和VCJob时，按任务逐项输出，任务块之间以空行分隔。示例：

```output
job: train-a ns=default type=acjob status=running
pod                status
train-a-worker-0   running

job: train-a ns=default type=vcjob status=failed
pod                status
train-a-worker-9   failed
```

任务行字段含义如下。

| 字段 | 说明 |
|---|---|
| job | 任务名 |
| ns | 任务所在命名空间 |
| type | 任务类型：`acjob`或`vcjob` |
| status | 任务状态，取值为`running`/`completed`/`failed`/`pending`/`unknown` |

Pod清单字段含义如下。

| 字段 | 说明 |
|---|---|
| pod | 当前任务实例的Pod名 |
| status | Pod状态，取值为`running`/`pending`/`completed`/`failed`/`unknown`/`CrashLoopBackOff` |

### 用法2：查询指定命名空间中的任务

```shell
kubectl clusterops tool task_status --param job=train-a --param namespace=training
```

通过`namespace`参数指定任务所在命名空间，输出格式与用法1相同。输出示例如下（数据仅供参考）：

```output
job: train-a ns=training type=acjob status=running
pod                status
train-a-worker-0   running
train-a-worker-1   running
```

### 用法3：查询指定任务并输出JSON

```shell
kubectl clusterops tool task_status --param job=train-a --param namespace=training --json
```

加`--json`输出完整、准确的JSON结果。省略`--param namespace`时查询`default`命名空间中的任务。任务行与Pod清单列名和JSON字段的对应关系如下。

| 表格/列 | 返回JSON中的字段 |
|---|---|
| 任务行job | `data.jobs[].job_name` |
| 任务行ns | `data.jobs[].namespace` |
| 任务行type | `data.jobs[].job_type` |
| 任务行status | `data.jobs[].status` |
| Pod清单pod | `data.jobs[].pods[].pod_name` |
| Pod清单status | `data.jobs[].pods[].status` |

JSON输出示例如下（数据仅供参考）：

```json
{
  "request_id": "3e6ca7b69e224443beb154543b7cbfb9",
  "tool": "task_status",
  "status": "ok",
  "elapsed_ms": 10,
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
          },
          {
            "pod_name": "train-a-worker-1",
            "status": "running"
          }
        ]
      }
    ]
  },
  "errors": []
}
```

响应体解读：

- `status=ok`表示本次范围内读取完整且解析无误；`status`取值说明见[理解返回结果](#理解返回结果)。
- `data.jobs[]`按名称列出全部命中的任务项，每项包含`namespace`、`job_name`、`job_type`、`status`、`pods`；单任务命中时列表长度为1，同名ACJob和VCJob同时命中时包含2项，按ACJob、VCJob顺序排列。`data.jobs[]`中的`namespace`和`job_name`分别对应任务行的`ns`和`job`；`job_type`和`status`分别对应`type`和`status`。`data.jobs[].pods[]`中每条记录对应Pod清单的一行，其`pod_name`和`status`分别对应`pod`与`status`列。这里的任务`status`来自对应任务对象自身，Pod的`status`只表示该Pod的状态，不表示任务状态。
- `errors`为空数组表示本次查询没有上报执行错误。

> [!NOTE]
>
> 任务状态取自ACJob/VCJob对象自身的`status`字段，不根据Pod状态推断。同名ACJob和VCJob同时存在时不构成类型冲突：`data.jobs[]`分别列出每个任务及其状态。单个任务项状态无法判定时该项`status=unknown`、返回体`status=partial`。任务不存在时返回`status=error`（`errors[0].code=TARGET_NOT_FOUND`）；任务对象读取失败（无权限、超时等）时返回`status=partial`。

## 使用故障诊断工具<a name="sectionclusteropsquerydiagnose"></a>

可通过统一入口调用诊断工具`diagnose`，按任务维度执行日志采集、清洗与故障诊断。诊断工具会触发节点采集并生成诊断产物，不是只读操作；诊断流程、输出样例、缓存、数据落盘和采集契约配置与`kubectl ascend-diag`一致，参数含义详见[使用故障诊断](./03_using_fault_diagnosis.md#sectionfaultdiagnosisexecute)。诊断前请确保已完成前提条件中的安装部署，并按需完成任务类型和日志采集配置。

### 诊断用法1：诊断默认命名空间中的任务

```shell
kubectl clusterops tool diagnose --param job=train-a
```

不传`namespace`时默认诊断`default`命名空间中的任务`train-a`。有模型时对诊断报告做智能总结；未配置模型时输出确定性诊断报告文本。

输出示例如下（数据仅供参考）：

```output
$ kubectl clusterops tool diagnose --param job=train-a
The diag job starts. Please wait. Job id: [20260918163512389528_b1b293d4-1c70-4e11-916e-a9023da3660a], run log file is [ascend_faultdiag_36.log].
+--------------------------------------------------------------------------------------------------------------------------------------------+
|                                                        Ascend-fd Fault-Diag Report                                                         |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|   版本信息   |    类型    | 版本                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|              | Fault-Diag | 26.3.0                                                                                                         |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 根因节点分析 |    类型    | 描述                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|              |  根因节点  | ['worker0 device-7']                                                                                           |
|              |  现象描述  | 所有节点的Plog都没有记录超时类错误日志。日志中有报错的节点为疑似根因节点，请排查。                             |
|              |  首错节点  | worker0 device-7: 2026-09-18-12:19:30.141986                                                                   |
|              |  尾错节点  | worker0 device-7: 2026-09-18-12:19:30.141986                                                                   |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 故障事件分析 |    类型    | 描述                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 疑似根因故障 |   状态码   | Comp_OS_Service_Container_04                                                                                   |
|              |  故障分类  | 类型:Software 组件:HostOS 模块:OS                                                                              |
|              |  故障设备  | ['worker0']                                                                                                    |
|              |  故障名称  | 容器存储异常                                                                                                   |
|              |  故障描述  | docker存储时延。                                                                                               |
|              |  建议方案  | 1. 更新存储磁盘，重启创建容器；                                                                                |
|              |  关键日志  | Sep 18 12:19:24 localhost /usr/sbin/irqbalance[3091]: Cannot change IRQ 1145 affinity: No space left on device |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
The diag job is complete.

Tip: to output the full diagnosis JSON, add --json after the command
```

### 诊断用法2：诊断指定命名空间中的任务

```shell
kubectl clusterops tool diagnose --param job=train-a --param namespace=training
```

`--param namespace=<命名空间>`指定任务所在命名空间；对应`kubectl ascend-diag`的`-n/--namespace`。

输出示例如下（数据仅供参考）：

```output
$ kubectl clusterops tool diagnose --param job=train-a --param namespace=training
The diag job starts. Please wait. Job id: [20260918163512389528_b1b293d4-1c70-4e11-916e-a9023da3660a], run log file is [ascend_faultdiag_36.log].
+--------------------------------------------------------------------------------------------------------------------------------------------+
|                                                        Ascend-fd Fault-Diag Report                                                         |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|   版本信息   |    类型    | 版本                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|              | Fault-Diag | 26.3.0                                                                                                         |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 根因节点分析 |    类型    | 描述                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|              |  根因节点  | ['worker0 device-7']                                                                                           |
|              |  现象描述  | 所有节点的Plog都没有记录超时类错误日志。日志中有报错的节点为疑似根因节点，请排查。                             |
|              |  首错节点  | worker0 device-7: 2026-09-18-12:19:30.141986                                                                   |
|              |  尾错节点  | worker0 device-7: 2026-09-18-12:19:30.141986                                                                   |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 故障事件分析 |    类型    | 描述                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 疑似根因故障 |   状态码   | Comp_OS_Service_Container_04                                                                                   |
|              |  故障分类  | 类型:Software 组件:HostOS 模块:OS                                                                              |
|              |  故障设备  | ['worker0']                                                                                                    |
|              |  故障名称  | 容器存储异常                                                                                                   |
|              |  故障描述  | docker存储时延。                                                                                               |
|              |  建议方案  | 1. 更新存储磁盘，重启创建容器；                                                                                |
|              |  关键日志  | Sep 18 12:19:24 localhost /usr/sbin/irqbalance[3091]: Cannot change IRQ 1145 affinity: No space left on device |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
The diag job is complete.

Tip: to output the full diagnosis JSON, add --json after the command
```

### 诊断用法3：忽略缓存重新诊断

```shell
kubectl clusterops tool diagnose --param job=train-a --param refresh=true
```

`--param refresh=true`表示忽略缓存，重新执行诊断并刷新缓存；对应`kubectl ascend-diag`的`--refresh`，缓存行为见[使用故障诊断](./03_using_fault_diagnosis.md#sectionfaultdiagnosisrepeat)。

输出示例如下（数据仅供参考）：

```output
$ kubectl clusterops tool diagnose --param job=train-a --param refresh=true
The diag job starts. Please wait. Job id: [20260918163512389528_b1b293d4-1c70-4e11-916e-a9023da3660a], run log file is [ascend_faultdiag_36.log].
+--------------------------------------------------------------------------------------------------------------------------------------------+
|                                                        Ascend-fd Fault-Diag Report                                                         |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|   版本信息   |    类型    | 版本                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|              | Fault-Diag | 26.3.0                                                                                                         |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 根因节点分析 |    类型    | 描述                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
|              |  根因节点  | ['worker0 device-7']                                                                                           |
|              |  现象描述  | 所有节点的Plog都没有记录超时类错误日志。日志中有报错的节点为疑似根因节点，请排查。                             |
|              |  首错节点  | worker0 device-7: 2026-09-18-12:19:30.141986                                                                   |
|              |  尾错节点  | worker0 device-7: 2026-09-18-12:19:30.141986                                                                   |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 故障事件分析 |    类型    | 描述                                                                                                           |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
| 疑似根因故障 |   状态码   | Comp_OS_Service_Container_04                                                                                   |
|              |  故障分类  | 类型:Software 组件:HostOS 模块:OS                                                                              |
|              |  故障设备  | ['worker0']                                                                                                    |
|              |  故障名称  | 容器存储异常                                                                                                   |
|              |  故障描述  | docker存储时延。                                                                                               |
|              |  建议方案  | 1. 更新存储磁盘，重启创建容器；                                                                                |
|              |  关键日志  | Sep 18 12:19:24 localhost /usr/sbin/irqbalance[3091]: Cannot change IRQ 1145 affinity: No space left on device |
+--------------+------------+----------------------------------------------------------------------------------------------------------------+
The diag job is complete.

Tip: to output the full diagnosis JSON, add --json after the command
```

### 诊断用法4：以JSON输出完整诊断结果

```shell
kubectl clusterops tool diagnose --param job=train-a --json
```

加`--json`输出完整JSON响应体；对应`kubectl ascend-diag`的`--json`，`data`字段说明见[查询工具接口](../../06_api/21_clusterops_agent_tools.md#sectionclusteropstoolsdiagnose)。

JSON输出示例如下（数据仅供参考）：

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

### 诊断用法5：更新采集契约

```shell
kubectl clusterops tool diagnose --param collect_manifest=./collect_manifest.yaml
```

`--param collect_manifest=<本地文件路径>`使用本地kubeconfig将采集契约写入集群ConfigMap后直接退出，不要求`job`，不调用Agent Core，也不触发诊断；对应`kubectl ascend-diag`的`--collect-manifest`。采集契约的详细说明见[配置日志采集](./02_configuring_log_collection.md#更新采集契约)。

输出示例如下：

```output
collect manifest written to ConfigMap collect-manifest/cluster-system: ./collect_manifest.yaml
subsequent diagnostics will use the updated collect manifest (node-collector re-reads this CM on every collection, no restart needed)
```

## 参数写法<a name="sectionclusteropsquerytool"></a>

`kubectl clusterops tool <name>`用于调用查询或诊断工具。常用参数、多节点和空范围写法如下：

```shell
kubectl clusterops tool faulty_device --param node=worker-a
kubectl clusterops tool faulty_device --param node=worker-a --param node=worker-b
kubectl clusterops tool faulty_device --params-json '{"node": ["worker-a", "worker-b"]}'
kubectl clusterops tool isolated_device --param node=worker-a --param node=worker-b
kubectl clusterops tool isolated_device --params-json '{"node": []}'
kubectl clusterops tool cluster_resource
kubectl clusterops tool cluster_resource --param node=worker-a
kubectl clusterops tool task_status --param job=train-a --param namespace=training
kubectl clusterops tool diagnose --param job=train-a
kubectl clusterops tool diagnose --param job=train-a --param refresh=true
```

`diagnose`加`--param refresh=true`表示忽略缓存，重新执行诊断。

- 对数组参数，同一个参数名可以重复出现，例如`--param node=worker-a --param node=worker-b`；重复的节点名会自动去重。`--params-json`以JSON对象传入参数，适合空数组等写法（如`{"node": []}`），与`--param`互斥。
- 参数名无法识别或参数值类型错误时，在本地报错，不发起请求。例如执行`kubectl clusterops tool faulty_device --param bogus=1`会提示`error: unknown parameter(s): bogus (known: node)`；执行`kubectl clusterops tool diagnose --param job=train-a --param refresh=maybe`会提示`error: invalid value for --param refresh: 'maybe' (expected true or false)`。
- `node`取`null`（缺省）表示查询全集群；取`[]`表示不查询任何节点，直接返回空结果。全量结果只包含当前Node列表中的节点；已删除节点的残留记录不会返回。
- 指定`node`参数时，会先校验节点是否在当前集群：全部不存在直接报错；部分不存在仍查询存在的节点，并在`errors[]`中合并提示缺失节点。Node列表未能完整读取（权限不足、超时或分页中断，即使已读到部分节点）时，`faulty_device`和`isolated_device`不会返回节点数据，而是返回空节点对象并标记`partial`；`cluster_resource`仍按当前已读到的Node/Pod结果处理。

## 理解返回结果<a name="sectionclusteropsqueryresult"></a>

建议使用`--json`获取完整、准确的结果（表格模式仅为摘要）。例如：

```shell
kubectl clusterops tool faulty_device --param node=worker-a --json
```

JSON输出示例如下（数据仅供参考）：

```json
{
  "request_id": "3e6ca7b69e224443beb154543b7cbfb9",
  "tool": "faulty_device",
  "status": "ok",
  "elapsed_ms": 35,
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
                "fault_code": "00776711",
                "fault_handling": "SeparateNPU",
                "last_time": "2026-11-09T02:11:26Z"
              }
            ],
            "superpod": {
              "super_pod_id": 1,
              "rack_id": 0,
              "server_index": 3
            }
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

所有查询返回统一结构，包含`request_id`，`tool`，`status`，`elapsed_ms`，`data`，`errors`。

`faulty_device`的`data.node.<节点名>`下包含`devices`，`switch`，`dpu`，`public_faults`四个列表字段，分别对应表格`SOURCE`列的四种取值；`node_health`是节点健康对象。其他工具的字段见[查询工具接口](../../06_api/21_clusterops_agent_tools.md#sectionclusteropstoolsdata)。

- `status=ok`：本次范围内读取完整且解析无误；`data`中的空数组、空节点对象表示“范围内确实没有记录”。
- `status=partial`：查询已执行，但结果不完整。可能缺少部分节点、节点健康或资源字段，此时已读取的部分数据仍会返回。指定的`node`节点中有节点不属于当前集群时，`errors[]`会合并给出`node <name1>,<name2> not found`（单节点为`node <name> not found`）；Node列表未能完整读取（如分页中断，只读到部分节点）时，`faulty_device`、`isolated_device`因无法确定节点范围而不返回节点数据（`data.node={}`），`cluster_resource`仍按已读到的Node/Pod数据返回，因为其容量数据直接来自已读到的Node和Pod对象。`task_status`的任务对象读取失败、无法确认是否存在时也返回`status=partial`、`data.jobs=[]`。未在`errors[]`中说明的原因需查看agent-core日志。
- `status=error`：查询工具没有执行完成（参数非法、工具不存在、内部异常），或指定的`node`节点**全部**不在集群内（`errors[0].message=all requested nodes were not found: node <name1>,<name2> not found`），或`task_status`指定的`namespace`/`job`在两类任务对象中都不存在（`errors[0].code=TARGET_NOT_FOUND`，`errors[0].message=task <namespace>/<job> not found`）。上述情况下没有业务数据，返回JSON的`data`字段为`null`，错误信息在`errors[]`中。表格模式下只输出错误信息。

常见返回情况：

| 场景 | 表现 |
|---|---|
| 空范围（`node=[]`） | `status=ok`，`data`中节点对象为空 |
| 部分节点数据未读到或分片缺失 | `status=partial`，命令行会输出告警`warning: partial result (request_id=...); see agent-core logs for the uncovered targets`，已读数据保留。Node列表本身未完整读取的情况见下一行 |
| Node列表未能完整读取 | `faulty_device`和`isolated_device`不返回节点数据（`data.node={}`）；`cluster_resource`使用读取失败前已读到的Node/Pod数据返回。上述情况结果状态均为`partial` |
| 权限不足 | `status=partial`，`errors=[]`，返回结果可能不完整 |
| 指定的节点全部不存在 | `status=error`，`errors[0].code=TARGET_NOT_FOUND`，`errors[0].message=all requested nodes were not found: node <name1>,<name2> not found`，`data=null` |
| 指定的节点部分不存在 | `status=partial`，`errors[]`合并为一条`node <name1>,<name2> not found`（单节点为`node <name> not found`），存在的节点正常返回 |
| 集群无节点级故障（`cluster-info-node-cm`数据值为空串） | `status=ok`，`data.node`中不包含`node_health` |
| 部分节点存在节点级故障 | `status=ok`，有节点级故障记录的节点包含`node_health`，其余节点不包含该字段 |
| 指定的任务不存在 | `task_status`返回`status=error`、`data=null`，`errors[0].code=TARGET_NOT_FOUND`、`errors[0].path=job`、`errors[0].message=task <namespace>/<job> not found`；`diagnose`返回`status=error`，`data.error`提示任务不存在，`data.pods=[]`，`errors[]`中给出错误说明 |
| 参数或工具错误 | `status=error`，`errors[].code`为`INVALID_ARGUMENT`/`TOOL_NOT_FOUND`/`INTERNAL_ERROR` |

`errors[]`只在工具执行失败、指定的`node`节点部分不存在、或`task_status`指定的任务不存在时非空，字段定义见[查询工具接口](../../06_api/21_clusterops_agent_tools.md#tableclusteropsissue)。例如，指定的节点部分不存在时，其中一项可能为：

```json
{
  "code": "TARGET_NOT_FOUND",
  "source_id": null,
  "path": "node",
  "message": "node worker-b not found",
  "retryable": false
}
```

## 常见问题<a name="sectionclusteropsqueryfaq"></a>

本节仅列出部署、权限、连接等运行环境相关的问题。`status=partial`、`status=error`、空结果、节点过滤等查询返回行为属于正常业务返回，请参见[理解返回结果](#理解返回结果)。

| 现象 | 可能原因 | 处理建议 |
|---|---|---|
| 命令提示连接失败 | 本机`kubectl port-forward`不可用（缺`socat`）或本地端口被占用 | 安装`socat`、释放被占用端口，并确认Agent Core的Pod处于`Running` |
| 提示工具不存在 | 当前Agent Core版本不提供该工具，或客户端/服务端版本不一致 | 执行`kubectl clusterops tools`查看工具清单；工具名均为下划线形式（如`isolated_device`） |

## 参考<a name="sectionclusteropsqueryref"></a>

- 接口契约（参数、返回字段、错误码、退出码、行为边界）：[查询工具接口](../../06_api/21_clusterops_agent_tools.md)
- 诊断流程与缓存：[使用故障诊断](./03_using_fault_diagnosis.md)
