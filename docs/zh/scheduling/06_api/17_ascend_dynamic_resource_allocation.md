# Ascend Dynamic Resource Allocation<a name="ZH-CN_TOPIC_0000002511426dra"></a>

Ascend Dynamic Resource Allocation（简称Ascend DRA）组件基于K8s动态资源分配（Dynamic Resource Allocation）机制，以kubelet插件方式运行在每个计算节点上，负责枚举本节点NPU设备、向API Server上报ResourceSlice、并在kubelet驱动下完成ResourceClaim的Prepare/Unprepare。本文说明该组件的健康检查接口、ResourceSlice格式和节点故障注解。

## 健康检查<a name="section_dra_healthz"></a>

Ascend DRA启动内置的HTTP健康检查服务，用于K8s livenessProbe机制探测组件存活状态。探针服务与业务逻辑解耦，使用独立端口，支持HTTP与HTTPS两种协议。

**表1** 健康探针接口

<a name="table_dra_healthz_interface"></a>

| 项目 | 说明 |
|------|------|
| 路径 | `/` |
| 方法 | GET |
| 默认端口 | 11258 |
| 协议 | HTTP（正确配置`--tls-cert-file`和`--tls-private-key-file`参数时为HTTPS） |
| 请求限流 | 1 QPS，突发上限5；超限返回429 |

**表2** 响应说明

<a name="table_dra_healthz_response"></a>

| 状态码 | 触发条件 | 说明 |
|--------|---------|------|
| 200 OK | 组件正常运行 | 响应体为 `ok` |
| 404 Not Found | 请求路径非 `/` | 探针只响应根路径 |
| 405 Method Not Allowed | 请求方法非GET | K8s livenessProbe默认使用GET，正常不会触发 |
| 429 Too Many Requests | 请求频率超出限流阈值 | 限流配置见[表1](#table_dra_healthz_interface) |
| 503 Service Unavailable | 注册了自定义健康检查回调且检查失败 | 响应体包含具体错误信息，格式为 `unhealthy: <error>` |

Ascend DRA内置一个健康检查回调`draHealthChecker`，只要插件进程可达即返回健康，因此正常情况下探针恒为200。

**表3** 健康探针启动参数

<a name="table_dra_healthz_flags"></a>

| 参数 | 含义 | 默认值 |
|------|------|--------|
| --enable-healthz | 是否启用健康检查服务 | false |
| --healthz-address | 健康检查服务监听端口，取值范围[1025, 65535] | 11258 |
| --tls-cert-file | HTTPS证书文件路径，需与--tls-private-key-file同时配置或同时留空 | 空 |
| --tls-private-key-file | HTTPS私钥文件路径，需与--tls-cert-file同时配置或同时留空 | 空 |

> [!NOTE]
> --enable-healthz默认为false，镜像启动命令需显式开启。推荐配置为 `--enable-healthz=true --healthz-address=11258`。

**K8s livenessProbe配置示例：**

```yaml
livenessProbe:
  httpGet:
    path: /
    port: 11258
    scheme: HTTP
  failureThreshold: 3
  periodSeconds: 10
```

## ResourceSlice上报格式<a name="section_dra_resourceslice"></a>

Ascend DRA启动时枚举本节点全部NPU设备，按K8s资源API（resource.k8s.io/v1）要求组装`DriverResources`，经kubelet插件Helper发布为集群中的ResourceSlice对象。每个节点对应一个Pool，Pool名称为本节点NodeName；每个Pool内包含一个Slice，Slice中包含本节点全部NPU设备。

> [!NOTE]
> Ascend DRA上报芯片和网络健康属性及通过健康DeviceClass筛选整卡当前为概念验证（POC）特性。

首次上报的芯片和网络健康属性均为`Healthy`。对于部署<term>Ascend 950PR&950DT系列产品</term>的节点，DRA启动故障检测时立即执行首轮检测。后续检测由故障事件订阅通知提前触发，或在上一轮检测结束5秒后触发。DRA按检测结果更新这两项属性。设备故障时仍保留在设备列表中，健康筛选由DeviceClass执行。

[表4](#table_dra_resourceslice)说明ResourceSlice对象的通用字段。每个ResourceSlice本身是一个Slice对象，设备及其属性直接位于`spec.devices`下。健康筛选使用的`chipHealth`和`networkHealth`请参见[表5](#table_dra_device_attributes)。

**表4** ResourceSlice对象字段说明

<a name="table_dra_resourceslice"></a>

| 名称 | 含义 | 说明 |
|--|--|--|
| spec.nodeName | 上报该ResourceSlice的节点名称 | 取自DRA容器的环境变量`NODE_NAME`。 |
| spec.driver | DRA驱动名称 | 固定值 `npu.huawei.com`。 |
| spec.pool.name | 资源池名称 | 等于本节点NodeName，每个节点独占一个Pool。 |
| spec.pool.generation | 资源池代际 | 由kubelet插件Helper维护。单个Slice的设备属性更新可以沿用当前代际。 |
| spec.pool.resourceSliceCount | Slice数量 | 当前资源池包含的Slice数量为1。 |
| spec.devices | 设备列表 | 本节点枚举到的NPU设备。 |
| spec.devices[].name | 设备名称 | 物理整卡名称格式为`npu-<phyID>`，例如`npu-0`、`npu-12`。 |
| spec.devices[].attributes | 设备属性 | 设备属性集合，详细说明见[表5](#table_dra_device_attributes)。 |

**表5** 设备属性（Device.attributes）说明

<a name="table_dra_device_attributes"></a>

| 属性名 | 类型 | 含义 | 说明 |
|--|--|--|--|
| type | string | 设备类型 | 固定值 `npu`。 |
| physicId | int | 设备物理ID | 取自设备管理器GetPhysicIDFromLogicID的返回值，与DeviceName后缀一致。 |
| chipName | string | 芯片名称 | 取自设备管理器GetChipInfo的返回值。获取失败时为空字符串，但属性仍会上报。 |
| deviceKind | string | 设备形态 | 未切分的物理整卡为`physical-npu`。 |
| chipHealth | string | 芯片健康状态 | 按芯片面和UB超平面的最高有效故障级别判定。无这两类故障，或最高级别为`NotHandleFault`、`SubHealthFault`时，显示`Healthy`。最高级别为`PreSeparateNPU`时，若设备仍被至少一个已完成Prepare的ResourceClaim占用，则显示`Healthy`，否则显示`Unhealthy`。其他级别显示`Unhealthy`。 |
| networkHealth | string | 网络健康状态 | 按参数面的最高有效故障级别判定。无参数面故障或最高级别为`NotHandleFault`时，显示`Healthy`。其他级别（包括`SubHealthFault`和`PreSeparateNPU`）均显示`Unhealthy`，不受设备占用状态影响。 |

DeviceClass通过`device.attributes['npu.huawei.com']`访问这些属性。`npu-chip-healthy.huawei.com`用于筛选芯片健康的物理整卡，`npu-all-healthy.huawei.com`用于筛选芯片和网络均健康的物理整卡。

**ResourceSlice示例：**

以下示例展示了Ascend DRA为包含两块NPU的节点创建ResourceSlice时提交的部分字段。K8s API Server在`metadata.generateName`指定的前缀后追加随机后缀，生成`metadata.name`。

```yaml
apiVersion: resource.k8s.io/v1
kind: ResourceSlice
metadata:
  generateName: 00000-npu.huawei.com-node-alpha-
spec:
  nodeName: node-alpha
  driver: npu.huawei.com
  pool:
    name: node-alpha
    generation: 1
    resourceSliceCount: 1
  devices:
  - name: npu-0
    attributes:
      type: {string: npu}
      physicId: {int: 0}
      chipName: {string: Ascend950DT}
      deviceKind: {string: physical-npu}
      chipHealth: {string: Healthy}
      networkHealth: {string: Healthy}
  - name: npu-1
    attributes:
      type: {string: npu}
      physicId: {int: 1}
      chipName: {string: Ascend950DT}
      deviceKind: {string: physical-npu}
      chipHealth: {string: Healthy}
      networkHealth: {string: Unhealthy}
```

> [!NOTE]
> 集群中同时部署了ValidatingAdmissionPolicy，限制每个DRA Pod只能修改本节点对应的ResourceSlice，防止跨节点误写。详见部署文件ascend-dra-driver.yaml中的resourceslices-policy-ascend-dra-driver。

## 节点故障注解<a name="section_dra_node_fault_annotations"></a>

> [!NOTE]
> Ascend DRA通过节点注解上报故障明细当前为概念验证（POC）特性。

DRA通过Node对象的`metadata.annotations`发布故障明细。ResourceSlice中的设备健康属性用于调度筛选，节点注解用于查看故障码和故障级别。

| 注解键 | 值及说明 |
|--|--|
| `huawei.com/npu.unhealthy` | 芯片健康状态为`Unhealthy`的设备名列表，使用英文逗号（`,`）分隔。没有这类设备时写入空字符串。 |
| `huawei.com/npu.fault` | 值为JSON数组格式的字符串。每个设备按故障类型分组，每组一条明细。没有活跃故障时写入`[]`。 |

故障明细字段如下。

| 字段 | 类型 | 说明 |
|--|--|--|
| `fault_type` | string | 参数面故障为`CardNetworkUnhealthy`，芯片面和UB超平面故障为`CardUnhealthy`。缺少平面信息时归入`CardUnhealthy`。 |
| `device_name` | string | 与ResourceSlice中的`spec.devices[].name`一致。物理整卡使用`npu-<phyID>`。 |
| `fault_level` | string | 该设备的最高有效重调度级别。`CardUnhealthy`取芯片面和UB超平面故障中的最高级别，`CardNetworkUnhealthy`取参数面故障中的最高级别。 |
| `fault_code` | string | 此组故障码以英文逗号（`,`）分隔。故障码使用大写十六进制，省略`0x`前缀，不足8位时补前导零。同一设备的同一故障类型下，每个故障码只列出一次。 |
| `fault_time_and_level_map` | object | 键为单个故障码，值包含该码的`fault_time`和`fault_level`，分别表示首次发生时间（Unix毫秒时间戳）和有效重调度级别。 |

以下是`huawei.com/npu.fault`解码后的示例。`npu-1`同时有参数面和芯片面故障，参数面组中的两个故障码保留各自的级别。

```json
[
  {
    "fault_type": "CardNetworkUnhealthy",
    "device_name": "npu-1",
    "fault_level": "PreSeparateNPU",
    "fault_code": "110001024,81078607",
    "fault_time_and_level_map": {
      "110001024": {"fault_time": 1730000000000, "fault_level": "PreSeparateNPU"},
      "81078607": {"fault_time": 1730000000000, "fault_level": "NotHandleFault"}
    }
  },
  {
    "fault_type": "CardUnhealthy",
    "device_name": "npu-1",
    "fault_level": "SubHealthFault",
    "fault_code": "81B18605",
    "fault_time_and_level_map": {
      "81B18605": {"fault_time": 1730000001000, "fault_level": "SubHealthFault"}
    }
  }
]
```

DRA先确定单个故障码的重调度级别，再汇总对应维度的最高有效级别。参数面故障码若配置到重启类级别，加载故障码表时会降为`NotHandleFault`。故障码未收录时，驱动上报的原始故障严重度为`Suggestion`或`Minor`的故障判为`NotHandleFault`，其余判为`SeparateNPU`。故障码表加载失败时，DRA记录错误，所有故障码按未收录处理。

> [!NOTE]
> ResourceSlice由后台控制器写入，节点注解单独写入，两者短时间内可能对应不同故障版本。排查时按节点和设备名分别读取两类对象。`huawei.com/npu.fault`的完整JSON值超过128 KiB时，DRA记录错误并保留该注解的上一次值。
