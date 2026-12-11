# 版本说明

## 关键特性

**MindCluster集群调度组件关键特性**

- **断点续训与故障恢复能力增强**：支持DPU故障与DPU亚健康触发断点续训，支持RL场景实例级恢复。Atlas 950 SuperPoD液冷超节点支持UB网络故障进程级在线恢复。
- **推理高可用增强**：支持弹性伸缩复合指标定义；支持弹性扩缩容时使能容器快照；支持推理任务缩卡、缩Pod恢复。
- **调度与设备管理**：支持任务调度忽略RoCE网络健康状态；支持节点内的通用亲和性调度与跨迭代混合调度。支持Atlas 950 SuperPoD Flex液冷超节点亲和性调度。
- **生态版本适配**：支持Kubernetes 1.36版本和Volcano 1.15版本。
- **运行时能力扩展**：Ascend Docker Runtime新增支持CRI-O，支持挂载UMDK和UB驱动用户态文件。
- **可观测性增强**：新增DPU Exporter组件，支持1825指标采集；NPU Exporter支持上报可用芯片数量；Ascend Device Plugin支持上报设备NUMA信息。
- **机型适配**：适配Atlas 950 SuperPoD Flex液冷超节点。

**MindCluster Ascend FaultDiag关键特性**

- **新增K8s集群运维Agent组件**：支持根据用户指令收集K8s集群中失败的昇腾训练/推理任务日志并执行故障诊断；支持接入模型API，优化诊断报告。
- **集群运维Agent新增四类只读查询**：提供故障设备、隔离卡、集群资源和任务状态查询，统一经`kubectl clusterops tool <name>`调用，返回`status/data/errors`统一信封与固定退出码，便于脚本化取数与核对。
- **链路诊断工具增强**：新增支持<term>Ascend 950PR&950DT系列产品</term>光链路故障诊断；故障阈值支持通过配置文件修改，并可按光模块类型、指标设置不同阈值。

## 版本配套说明

### 产品版本信息

<table><tbody><tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.1.1"><p>产品名称</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.1.1 "><p>MindCluster</p>
</td>
</tr>
<tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.2.1"><p>产品版本</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.2.1 "><p>26.2.0</p>
</td>
</tr>
<tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.3.1"><p>版本类型</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.3.1 "><p>Release版本</p>
</td>
</tr>
</tbody>
</table>

> [!NOTE]
>
> MindCluster 26.0版本规划：MindCluster 26.0.0、MindCluster 26.1.0、MindCluster 26.2.0和MindCluster 26.3.0。

### 相关产品版本配套说明

**表 1** MindCluster软件版本配套表

|MindCluster|CANN| HDK    |MindSpeed-LLM|TorchNPU|
|--|--|--------|--|--|
|26.2.0|9.2.0| 26.2.0 |26.2.0|26.2.0|

## 版本兼容性说明

MindCluster各组件需要配套使用，请勿跨版本混用各组件。
>[!NOTE]
>本节表格中“/”表示不可配套，“Y”表示可配套。

**表 2** MindCluster与CANN版本兼容

<table style="table-layout: fixed; width: 433px"><colgroup>
<col style="width: 156px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="4">CANN版本</th>
  </tr>
  <tr>
    <th>8.5.X</th>
    <th>9.0.X</th>
    <th>9.1.X</th>
    <th>9.2.X</th>
  </tr></thead>
<tbody>
  <tr>
    <td>7.3.0</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.0.0</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.1.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
  </tr>
  <tr>
    <td>26.2.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
</tbody>
</table>

**表 3** MindCluster与HDK版本兼容

<table style="table-layout: fixed; width: 433px"><colgroup>
<col style="width: 156px">
<col style="width: 232px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="1">Ascend 950PR&950DT系列产品2026年6月30日及之前的HDK版本</th>
  </tr>
  <tr>
    <th>25.1.RC1/25.6.RC1/25.7.RC1</th>
  </tr></thead>
<tbody>

  <tr>
    <td>26.0.0</td>
    <td>Y</td>
  </tr>
  <tr>
    <td>26.1.0</td>
    <td>Y</td>
  </tr>
  <tr>
    <td>26.2.0</td>
    <td>Y</td>
  </tr>
</tbody>
</table>

<table style="table-layout: fixed; width: 433px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 91px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="4">HDK版本</th>
  </tr>
  <tr>
    <th>25.5.X</th>
    <th>26.0.X</th>
    <th>26.1.X</th>
    <th>26.2.X</th>
  </tr></thead>
<tbody>
  <tr>
    <td>7.3.0</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.0.0</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.1.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
  </tr>
  <tr>
    <td>26.2.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
</tbody>
</table>

**表 4** MindCluster与MindSpeed-LLM版本兼容

<table style="table-layout: fixed; width: 433px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 91px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="4">MindSpeed-LLM版本</th>
  </tr>
  <tr>
    <th>2.3.X</th>
    <th>26.0.X</th>
    <th>26.1.X</th>
    <th>26.2.X</th>
  </tr></thead>
<tbody>
  <tr>
    <td>7.3.0</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.0.0</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.1.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
  </tr>
  <tr>
    <td>26.2.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
</tbody>
</table>

**表 5** MindCluster与TorchNPU版本兼容

<table style="table-layout: fixed; width: 433px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 91px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="4">TorchNPU版本</th>
  </tr>
  <tr>
    <th>7.3.X</th>
    <th>26.0.X</th>
    <th>26.1.X</th>
    <th>26.2.X</th>
  </tr></thead>
<tbody>
  <tr>
    <td>7.3.0</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.0.0</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.1.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
  </tr>
  <tr>
    <td>26.2.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
</tbody>
</table>

**表 6** MindCluster与MindSpore版本兼容

<table style="table-layout: fixed; width: 596px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 88px">
<col style="width: 88px">
<col style="width: 88px">
<col style="width: 88px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="5">MindSpore版本</th>
  </tr>
  <tr>
    <th>2.7.2</th>
    <th>2.9.X</th>
    <th>2.10.X</th>
    <th>2.11.X</th>
    <th>2.12.X</th>
  </tr></thead>
<tbody>
  <tr>
    <td>7.3.0</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.0.0</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.1.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
    <td> </td>
  </tr>
  <tr>
    <td>26.2.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td> </td>
  </tr>
  <tr>
    <td>26.3.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
</tbody>
</table>

## 版本使用注意事项

- HDK版本针对不同硬件、不同代际的版本号各不相同，需要先明确硬件形态，再根据硬件形态找到对应HDK版本，最后根据对照表找到MindCluster配套版本。
- MindCluster 26.3.0版本可与MindSpore 2.7.2～2.12.X版本配套使用，配套关系请参见表 6。其中，静态图场景支持MindSpore 2.7.2～2.11.X版本，动态图（PyNative）场景支持MindSpore 2.12.X版本。
- MindSpore 2.11.0及以上版本不再支持与MindCluster配合使能进程级重调度、进程级在线恢复、在线压测、借轨通信等高阶断点续训能力，仅保留Job级重调度和Pod级重调度能力。即：MindSpore 2.7.2～2.10.X版本支持上述高阶能力，MindSpore 2.11.X～2.12.X版本仅支持Job级重调度和Pod级重调度。

## 更新说明

### 新增特性说明

**MindCluster集群调度组件**

**1、断点续训与故障恢复**

- Atlas 950 SuperPoD液冷超节点支持DPU故障触发断点续训。
- Atlas 950 SuperPoD液冷超节点支持DPU亚健康可配置策略主动触发断点续训。
- Atlas 900 A3 SuperPoD超节点支持RL场景实例级恢复。
- Atlas 950 SuperPoD液冷超节点支持UB网络故障进程级在线恢复。

**2、推理高可用**

- 支持弹性伸缩复合指标定义。
- 支持弹性扩缩容时使能容器快照。
- 支持推理任务缩卡、缩Pod恢复。

**3、可靠性与健壮性**

- 完成Atlas 950 SuperPoD Flex液冷超节点的Job重调度、Pod重调度、进程级重调度、进程级在线恢复可靠性能力验证。
- 完成Atlas 950 SuperPoD Flex液冷超节点的降lane等亚健康故障主动隔离节点可靠性能力验证。
- 支持Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 350加速卡双机一体机自愈型故障100%自愈。

**4、调度**

- K8s资源调度支持PD实例异构。
- 未申请NPU的Pod无需配置skip标识即可正常调度。
- 支持Kubernetes 1.36版本kube-scheduler与worker节点组件。
- 支持Volcano 1.15版本。
- job-summary中的ranktable支持<term>Ascend 950PR&950DT系列产品</term>。
- 支持节点内的通用亲和性调度与跨迭代混合调度。
- 支持Atlas 950 SuperPoD Flex液冷超节点亲和性调度。
- 亲和性调度支持Pod类型。
- 提供硬件基础能力标签。
- Infer Operator支持自动配置实例亲和性。
- Infer Operator支持MetaService拉起。
- 支持任务调度忽略RoCE网络健康状态。

**5、设备管理**

- NPU Exporter组件部分hccn_tool命令修改为DCMI接口，优化调度耗时。
- 支持组件对外版本信息输出。

**6、Ascend Docker Runtime**

- 支持CRI-O。
- 支持挂载UB驱动用户态文件。

**7、可观测性**

- DPU Exporter支持1825指标采集。
- NPU Exporter支持上报可用芯片数量。
- Ascend Device Plugin支持上报设备NUMA信息。
- <term>Atlas A2系列产品</term>/<term>Atlas A3系列产品</term>支持vNPU硬切分的利用率指标展示。
- 支持<term>Ascend 950PR&950DT系列产品</term>的NPU利用率新指标接口。

**8、机型适配**

适配Atlas 950 SuperPoD Flex液冷超节点。

**9、架构优化**

- 完成MindCluster内部组件解耦。
- 消减三方依赖。

**10、资料**

优化断点续训和故障检测相关资料。

**MindCluster Ascend FaultDiag故障诊断**

**1、日志诊断工具**

- 基于CQE error status错误类型并结合日志细化、增强UB链路故障诊断能力。
- 新增支持Atlas 950 SuperPoD Flex液冷超节点故障诊断。

**2、链路诊断工具**

- 新增支持<term>Ascend 950PR&950DT系列产品</term>光链路故障诊断。
- 故障阈值支持通过配置文件修改，并可按光模块类型、指标设置不同阈值。

**3、K8s集群运维Agent组件**

支持根据用户指令收集K8s集群中失败的昇腾训练/推理任务日志并执行故障诊断；支持接入模型API，优化诊断报告。

### 关键特性变更

本版本继承MindCluster 26.1.0及其之前发布版本的部分特性。主要变更如下：

NPU Exporter部分hccn_tool命令接口调整为基于DCMI接口实现，优化调度耗时。

### 业务接口变更

- Ascend Docker Runtime新增支持CRI-O。
- Ascend Device Plugin新增上报设备NUMA信息。
- Ascend Device Plugin移除启动参数linkdownTimeout。
- NPU Exporter新增上报可用芯片数量。
- NPU Exporter部分hccn_tool命令接口调整为基于DCMI接口实现，优化调度耗时。
- 未申请NPU的Pod无需配置skip标识即可正常调度（调度行为调整）。
- Volcano支持任务调度忽略RoCE网络健康状态。
- Ascend DRA 端侧二进制由 `ascend-dra` 更名为 `npu-kubelet-plugin`，容器名同步调整为 `npu-kubelet-plugin`，默认日志文件改为 `/var/log/mindx-dl/ascend-dra/npu-kubelet-plugin.log`。
- 其他兼容性问题请参见[MindCluster组件兼容性问题公告](https://gitcode.com/Ascend/mind-cluster/issues/588)。

### 已解决的问题

- 旧版本中针对81078603故障码的恢复检测周期为5分钟，本版本优化为带有退避机制的短周期快速检测机制，能够更快速检测恢复事件并消除故障。
- MindCluster 26.1.0版本以及之前的版本中，Atlas A3系列产品开启算子重执行，在linkdown故障场景下，进程级重调度有概率失败。本版本中已修复，详细请参见[PR 4253](https://gitcode.com/Ascend/mind-cluster/pull/4253)。

### 遗留问题

进程级重调度特性在多次重调度恢复后，存在PyTorch原生组件gloo的段错误问题，概率约0.00125，详细请参见[issue 188266](https://github.com/pytorch/pytorch/issues/188266)。可以通过配置Job/Pod重调度作为兜底措施。

## 升级影响

### 升级过程对现行系统的影响

无。

### 升级后对现行系统的影响

- Infer Operator组件从26.1.0之前版本升级到26.1.0及之后版本时，需删除日志目录重新创建为root权限或修改日志目录及日志文件的权限为root。
- Ascend Device Plugin组件从26.1.1之前版本升级到26.2.0及之后版本时，需删除linkdownTimeout启动参数。
- ascend-for-volcano组件从26.3.0之前版本升级到26.3.0及之后版本后，默认在10s内不允许调度亚健康资源，在无冗余场景下，可能会导致任务调度延迟10s；在Pod级重调度场景，可能会降级为Job级重调度。
- Ascend DRA 从 26.3.0 之前版本升级到 26.3.0 及之后版本时，端侧二进制名、容器名和默认日志文件发生变化；依赖旧二进制名、`kubectl logs -c plugin` 或旧日志路径的脚本需同步调整。

## 版本配套文档

| 文档名称 | 内容简介 | 更新说明                                                                          |
| --- | --- |-------------------------------------------------------------------------------|
| 《[MindCluster 集群调度用户指南](./scheduling/01_introduction/00_overview.md)》 | 提供集群调度组件说明、特性原理和使用参考，包括各组件的安装部署、集成适配示例和API参考，以及部分调度方案的原理介绍参考。 | 新增断点续训（DPU故障/亚健康触发）、PD实例异构等特性指导，重构断点续训章节，其余变更详见《[MindCluster 集群调度用户指南](./scheduling/01_introduction/00_overview.md)》。 |
| 《[MindCluster 故障诊断用户指南](./faultdiag/ascend-faultdiag/01_introduction/01_overview.md)》 | 提供日志采集、日志清洗与转储、故障诊断等功能的使用指导。 | 新增Ascend 950PR&950DT系列产品光链路故障诊断内容，其余变更详见《[MindCluster 故障诊断用户指南](./faultdiag/ascend-faultdiag/01_introduction/01_overview.md)》。                          |

## 病毒扫描结果

病毒扫描通过。

## 漏洞修补列表

无。

## 修订记录

| 文档版本 | 发布日期       | 修改说明 |
| --- |------------| --- |
| 01 | 2026-10-15 | 第一次正式发布。 |
