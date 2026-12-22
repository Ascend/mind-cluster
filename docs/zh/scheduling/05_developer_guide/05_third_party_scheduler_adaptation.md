# 第三方调度器适配<a name="section-third-party-scheduler"></a>

本文介绍第三方调度器如何适配Ascend Device Plugin与Ascend Docker Runtime，完成昇腾AI处理器的调度与挂载。

## 适配原理<a name="section-adaptation-principle"></a>

Ascend Device Plugin向节点上报芯片、故障和拓扑信息；第三方调度器据此选择节点和芯片，将芯片分配结果写入Pod注解`huawei.com/<资源名>`并随绑定请求提交；业务Pod通过Downward API从该注解读取芯片并注入`ASCEND_VISIBLE_DEVICES`，由Ascend Docker Runtime完成设备挂载。整体流程如下：

1. Ascend Device Plugin启动后，向节点上报以下信息：
    - 节点注解`huawei.com/npu.base-device-infos`：节点上实际存在的芯片基础信息（JSON，key为芯片名，如`Ascend910-0`），调度器可据此确定节点实际卡数，详见[集群调度组件对Node annotation使用说明](../06_api/12_k8s.md#section9144358124519)。
    - 节点注解`huawei.com/npu.topology`：节点内芯片（卡槽）的拓扑关系，取值为JSON二维数组。例如`[[0,1],[2,3]]`表示0号卡和1号卡网络更亲和、2号卡和3号卡网络更亲和，详见[npu.topology注解说明](../06_api/12_k8s.md#section-npu-topology)。
    - 节点标签`huawei.com/topotree.superpodid`、`huawei.com/topotree.rackid`：分别表示超节点ID和机框ID，详见[集群调度对Node label使用说明](../06_api/12_k8s.md#section121401114162912)。
    - ConfigMap `mindx-dl-deviceinfo-{nodeName}`（`kube-system`命名空间）：故障芯片信息，字段为`huawei.com/<资源名>-Unhealthy`等，详见[DeviceInfoCfg](../06_api/02_ascend_device_plugin.md#section11555858123711)。
2. 第三方调度器读取上述节点注解、ConfigMap和标签，得到节点的实际卡数和健康卡数，再减去已分配的卡数（统计节点上已调度Pod的`huawei.com/<资源名>`注解），得到节点的空闲卡数。
3. 第三方调度器读取`huawei.com/npu.topology`得到节点内芯片的亲和关系，读取`huawei.com/topotree`、`huawei.com/topotree.superpodid`、`huawei.com/topotree.rackid`等标签得到节点间的亲和关系，参见[节点内通用亲和性调度策略](../04_usage/03_basic_scheduling/01_affinity_scheduling/03_ascend_ai_processor_based_affinity.md#section_in_node_general_affinity_scheduling_strategy)和[多级调度](../04_usage/03_basic_scheduling/04_multi_level_scheduling.md)。
4. 第三方调度器结合任务的资源诉求、各节点的空闲卡数和亲和拓扑，选择最合适的节点和芯片。
5. 第三方调度器将分配的芯片ID列表写入`huawei.com/<资源名>`注解、分配时间写入`predicate-time`注解，并提交绑定请求，由kube-apiserver同时设置Pod的`spec.nodeName`和`metadata.annotations`。
6. kubelet创建Pod，并按kubelet的分配结果调用Ascend Device Plugin的Allocate（传入的device ID由kubelet随机分配，可能与调度器分配结果不一致），将`predicate-time`改写为uint64最大值，表示该Pod已被处理。
7. 业务Pod通过Downward API将`huawei.com/<资源名>`注解注入为`ASCEND_VISIBLE_DEVICES`，Ascend Docker Runtime读取该环境变量后挂载对应芯片，并挂载其他必要文件。

上述流程中，第三方调度器适配需要关注的内容如下：

- 第三方调度器将分配的芯片ID列表写入Pod注解，具体请参见[第三方调度器适配](#section-write-annotations)。
- 业务Pod通过Downward API注入`ASCEND_VISIBLE_DEVICES`，具体请参见[通过Downward API注入ASCEND_VISIBLE_DEVICES](#section-ascend-docker-runtime)。

## 适配步骤<a name="section-write-annotations"></a>

### 获取调度信息<a name="section-get-scheduling-info"></a>

第三方调度器需要先获取Ascend Device Plugin上报的芯片、故障和拓扑信息，作为分配芯片的依据。
各信息的来源和含义如下：

| 信息 | 来源 | 说明 |
|------|------|------|
| 芯片基础信息 | 节点注解`huawei.com/npu.base-device-infos` | JSON，key为芯片名（如`Ascend910-0`），可据此得到节点上实际存在的芯片 |
| 故障信息 | ConfigMap `mindx-dl-deviceinfo-{nodeName}`的`DeviceInfoCfg`字段 | 包含`huawei.com/<资源名>-Unhealthy`故障芯片列表 |
| 节点内拓扑 | 节点注解`huawei.com/npu.topology` | JSON二维数组，同一子数组内的芯片网络更亲和，用于芯片亲和调度 |
| 节点间拓扑 | 节点标签`huawei.com/topotree.superpodid`、`huawei.com/topotree.rackid`等 | 超节点ID、机框ID、组ID，用于多级调度 |
| 已占用芯片 | 节点上已调度Pod的`huawei.com/<资源名>`注解 | 调度器写入的分配结果，统计节点上所有Pod的该注解即可得到已被占用的芯片 |

### 分配芯片<a name="section-allocate-devices"></a>

第三方调度器按以下原则分配芯片：

- 仅从健康芯片中选择，过滤掉`-Unhealthy`列表中的芯片。
- 芯片ID必须存在于`huawei.com/npu.base-device-infos`中，并过滤掉已被节点上其他Pod占用的芯片（统计节点上已调度Pod的`huawei.com/<资源名>`注解），只从剩余的空闲芯片中选择。
- 根据`huawei.com/npu.topology`优先选择节点内网络更亲和的芯片，根据`huawei.com/topotree.superpodid`、`huawei.com/topotree.rackid`等标签优先选择超节点、机框内网络更亲和的节点。

### 结果写入Pod注解<a name="section-required-annotations"></a>

| 注解名 | 是否必须 | 取值格式 | 说明 |
|--------|---------|---------|------|
| `huawei.com/<资源名>`（如`huawei.com/Ascend910`、`huawei.com/npu`） | 是 | 字符串。芯片ID列表，多个ID以英文逗号分隔，例如`Ascend910-0,Ascend910-1`、`npu-0,npu-1` | 调度器为Pod分配的芯片|
| `predicate-time` | 是 | 字符串。十进制无符号整数形式的纳秒级Unix时间戳 | Ascend Device Plugin为Pod分配芯片的顺序依据 |

注解的详细含义请参见[集群调度组件对Pod annotation使用说明](../06_api/12_k8s.md#section16927154663513)。

>[!NOTE]
>
>- 注解必须随绑定请求一并提交，若在Pod绑定后再更新注解，可能晚于kubelet调用Allocate，导致异常。
>- 芯片ID必须是目标节点上实际存在、健康且未被占用的芯片，故障芯片不可分配。
>- 注解中的芯片数量必须与Pod请求的NPU数量一致（整卡调度场景）。
>- `predicate-time`必须单调递增，同一节点上的并发Pod之间不能重复，否则Ascend Device Plugin可能匹配到错误的Pod。
>- `huawei.com/<资源名>`注解具体的取值含义表示对应/dev/下的davinciX，<term>Ascend 950PR&950DT系列产品</term>是NPU ID，其他产品是物理ID。

## 通过Downward API注入ASCEND_VISIBLE_DEVICES<a name="section-ascend-docker-runtime"></a>

在业务YAML中通过Downward API将调度器写入的Pod注解`huawei.com/Ascend910`直接注入为`ASCEND_VISIBLE_DEVICES`环境变量。Ascend Docker Runtime读取该环境变量后，按调度器分配的芯片挂载设备：

```yaml
env:
- name: ASCEND_VISIBLE_DEVICES
  valueFrom:
    fieldRef:
      fieldPath: metadata.annotations['huawei.com/Ascend910']   # 注解名需与resources中请求的NPU资源名一致
```

>[!NOTE]
>
>- 需确保节点已安装Ascend Docker Runtime并已正确配置为容器运行时。
>- 注解名必须与Pod中`resources.requests/limits`请求的NPU资源名保持一致，否则环境变量取值为空，设备无法挂载。

## 验证<a name="section-verification"></a>

1. 查看Pod注解，确认调度器写入的芯片信息。

    ```shell
    kubectl describe pod <pod-name> -n <namespace>
    ```

    回显示例如下：

    ```output
    Annotations:  huawei.com/Ascend910: Ascend910-0,Ascend910-1
                  predicate-time: 18446744073709551615
    ```

2. 进入容器验证NPU可用性。

    ```shell
    kubectl exec -it <pod-name> -n <namespace> -- /bin/bash
    ```

    在容器内执行以下命令查看环境变量：

    ```shell
    echo $ASCEND_VISIBLE_DEVICES
    ```

    回显示例如下，表示当前容器分配到了0号NPU芯片。

    ```output
    Ascend910-0,Ascend910-1
    ```

    执行以下命令查看设备节点：

    ```shell
    ls /dev/davinci*
    ```

    回显示例如下：

    ```output
    /dev/davinci0 /dev/davinci1 /dev/davinci_manager
    ```

## 约束与注意事项<a name="section-constraints"></a>

- Ascend Device Plugin必须以`-volcanoType=true`启动，参数详情请参见[参数说明](./00_installation_deployment/00_manual_installation/04_ascend_device_plugin.md#section479917441223)。
- Ascend Device Plugin负责上报节点芯片、故障和拓扑信息，不负责跨节点调度、资源核算和抢占。节点可用芯片数、任务排队、Gang调度等由第三方调度器自行实现。
- 若注解缺失或格式错误，会导致Downward API注入的`ASCEND_VISIBLE_DEVICES`为空或芯片ID非法，Pod将无法挂载NPU设备，处于`ContainerCreating`状态并重试。可查看kubelet和Ascend Docker Runtime日志定位问题。
