# 版本说明

## 关键特性

**MindCluster集群调度组件关键特性**

- **训练高可用增强**：Atlas 950 SuperPoD液冷超节点支持进程级重调度；Atlas 950 SuperPoD Flex液冷超节点支持进程级重调度和进程级在线恢复。
- **推理高可用增强**：支持基于DPU故障的重调度；业务故障场景下，支持基于容器快照恢复业务；通过外部回收的Pod，支持不优先调度。
- **调度**：支持退避调度，允许任务在资源不足的场景下使用网络带宽稍差的资源。
- **设备管理**：DRA方式管理NPU资源，兼容DRA Extended Resource特性；支持非主机网络下的DPU设备挂载。
- **容器化**：支持CDI的方式挂载NPU的驱动文件。
- **指标监控**：基于vCANN-RT的虚拟化实例支持上报各实例的利用率信息。

**MindCluster故障诊断工具关键特性**

- **K8s集群运维Agent组件增强**：新增Web UI交互界面；新增支持查询集群故障设备、隔离卡、集群资源信息和任务状态。
- **日志诊断工具能力增强**：新增支持<term>Ascend 950PR&950DT系列产品</term>掉卡故障模式库、首节点定界逻辑；增量更新推理场景故障模式库；适配新UB维测日志，兼容事前/事后采集，部分维测信息可仅事后采集一次。

## 版本配套说明

### 产品版本信息

<table><tbody><tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.1.1"><p>产品名称</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.1.1 "><p>MindCluster</p>
</td>
</tr>
<tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.2.1"><p>产品版本</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.2.1 "><p>26.3.0</p>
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

**表1** MindCluster软件版本配套表

| MindCluster | CANN  | HDK    | MindSpeed LLM | TorchNPU |
|-------------|-------|--------|---------------|----------|
| 26.3.0      | 9.3.0 | 26.3.0 | 26.3.0        | 26.3.0   |

## 版本兼容性说明

MindCluster各组件需要配套使用，请勿跨版本混用各组件。
>[!NOTE]
>本节表格中“ ”表示不可配套，“Y”表示可配套。

**表2** MindCluster与CANN版本兼容

<table style="table-layout: fixed; width: 646px"><colgroup>
<col style="width: 156px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="5">CANN版本</th>
  </tr>
  <tr>
    <th>8.5.X</th>
    <th>9.0.X</th>
    <th>9.1.X</th>
    <th>9.2.X</th>
    <th>9.3.X</th>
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

**表3** MindCluster与HDK版本兼容

<term>Ascend 950PR&950DT系列产品</term>（2026年6月30日至2026年9月30日版本）

<table style="table-layout: fixed; width: 704px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 88px">
<col style="width: 93px">
<col style="width: 93px">
<col style="width: 93px">
<col style="width: 93px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="2">Atlas 350加速卡</th>
    <th colspan="2">Atlas 850风冷超节点/Atlas 850E风冷超节点<br>Atlas 650服务器/Atlas 650E服务器</th>
    <th colspan="2">Atlas 950 SuperPoD液冷超节点<br>Atlas 950 SuperPoD Flex液冷超节点</th>
  </tr>
  <tr>
    <th>25.7.RC1</th>
    <th>25.7.0</th>
    <th>25.6.RC1</th>
    <th>25.6.RC3</th>
    <th>25.1.RC1</th>
    <th>25.1.RC3</th>
  </tr></thead>
<tbody>
  <tr>
    <td>26.0.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
  <tr>
    <td>26.1.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
  <tr>
    <td>26.2.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
 <tr>
    <td>26.3.0</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
    <td>Y</td>
  </tr>
</tbody>
</table>

其他产品以及<term>Ascend 950PR&950DT系列产品</term>（2026年12月30日及之后版本）

<table style="table-layout: fixed; width: 629px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 91px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="5">HDK版本</th>
  </tr>
  <tr>
    <th>25.5.X</th>
    <th>26.0.X</th>
    <th>26.1.X</th>
    <th>26.2.X</th>
    <th>26.3.X</th>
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

**表4** MindCluster与MindSpeed LLM版本兼容

<table style="table-layout: fixed; width: 629px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 91px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="5">MindSpeed LLM版本</th>
  </tr>
  <tr>
    <th>2.3.X</th>
    <th>26.0.X</th>
    <th>26.1.X</th>
    <th>26.2.X</th>
    <th>26.3.X</th>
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

**表5** MindCluster与TorchNPU版本兼容

<table style="table-layout: fixed; width: 629px"><colgroup>
<col style="width: 156px">
<col style="width: 88px">
<col style="width: 91px">
<col style="width: 98px">
<col style="width: 98px">
<col style="width: 98px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="5">TorchNPU版本</th>
  </tr>
  <tr>
    <th>7.3.X</th>
    <th>26.0.X</th>
    <th>26.1.X</th>
    <th>26.2.X</th>
    <th>26.3.X</th>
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

**表6** MindCluster与MindSpore版本兼容<a name="tab_01"></a>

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

- HDK版本针对不同硬件、不同代际的版本号各不相同，需要先明确硬件形态，再根据硬件形态查找对应HDK版本，最后根据对照表查找MindCluster配套版本。
- MindCluster 26.3.0版本可与MindSpore 2.7.2～2.12.X版本配套使用，配套关系请参见[表6](#tab_01)。其中，静态图场景支持MindSpore 2.7.2～2.11.X版本；动态图（PyNative）场景支持MindSpore 2.12.X版本。
- MindSpore 2.11.0及之后版本不再支持与MindCluster配合使能进程级重调度、进程级在线恢复、在线压测、借轨通信等高阶断点续训能力，仅保留Job级重调度和Pod级重调度能力。即：MindSpore 2.7.2～2.10.X版本支持上述高阶能力，MindSpore 2.11.X～2.12.X版本仅支持Job级重调度和Pod级重调度。

## 更新说明

### 新增特性说明

**MindCluster集群调度组件**

**1、训练高可用**

- Atlas 950 SuperPoD液冷超节点参数面使用DPU网卡设备时，支持进程级重调度。
- Atlas 950 SuperPoD Flex液冷超节点参数面使用UBG网络通信时，支持进程级重调度和进程级在线恢复。
- Atlas 950 SuperPoD液冷超节点和Atlas 950 SuperPoD Flex液冷超节点支持RL实例级恢复。

**2、推理高可用**

- 支持感知DPU故障，并基于DPU故障进行推理任务的恢复。
- 推理EP分离部署场景下支持Pod级重调度。
- 推理EP分离部署场景下支持DP级扩容恢复。
- 推理EP分离部署场景下，针对HBM多bit UCE故障，支持原地快速恢复。
- 业务故障场景下，支持通过容器快照恢复推理业务。
- Infer Operator实例回收能力优化，支持优先回收故障实例。

**3、故障发现**

支持通过首报错节点，预测静默故障节点。

**4、调度**

- 重调度策略为`external-force`、`external-grace`、`external-force-pod-failed`时，支持故障Pod优先不调度回原节点。
- 支持退避调度。若资源长时间未调度成功，自动降低网络带宽要求。
- 针对有亚健康故障的设备，不优先调度。

**5、设备管理**

- 支持DRA方式管理NPU资源，兼容DRA Extended Resource特性。
- 支持从驱动获取NPU与DPU网卡设备的亲和关系。
- 故障升级策略，支持时长升级策略、频率升级策略分开配置。
- 使用非主机网络的容器，支持挂载DPU网卡及其eth设备。

**6、容器化**

- 支持CDI方式挂载NPU的字符设备及驱动文件。
- Ascend Docker Runtime支持挂载DPU的字符设备及驱动文件。
- Ascend Docker Runtime新增`/usr/local/Ascend/driver/version.info`、`/etc/ascend_install.info`默认挂载路径。
- Ascend Docker Runtime支持自定义容器内映射路径。

**7、指标监控**

- DPU Exporter新增部分DPU相关指标。
- 基于vCANN-RT的虚拟化实例支持上报各实例的利用率信息。

**8、新机型适配**

Container Manager适配Atlas 650E服务器（4模组）。

**9、易用性**

构建OS切换为openEuler。

**10、资料**

Ascend 950PR&950DT系列产品中超节点名称统一修改为风冷超节点/液冷超节点。

**MindCluster故障诊断工具**

**1、日志诊断工具**

- 新增支持<term>Ascend 950PR&950DT系列产品</term>掉卡故障识别，涵盖硬件、软件、过温、电源类型的场景。
- 新增支持<term>Ascend 950PR&950DT系列产品</term>通过Plog实现首节点定界逻辑。
- UB链路故障部分维测指标支持仅在事后采集，之前事前、事后采集的场景不受影响，依然可以使用。

**2、K8s集群运维Agent组件**

- 新增Web UI交互界面，可通过Web网页查询集群信息。
- 新增支持查询集群故障设备、隔离卡、集群资源信息和任务状态，均可被网页端使用，同时也提供了后台kubectl插件能力。

### 关键特性变更

本版本继承MindCluster 26.2.0及其之前发布版本的部分特性。主要变更如下：

- 26.3.0版本正式发布昇腾DRA特性，DRA相关组件命名与26.2.0版本存在差异，请使用正式发布版本。
- 26.3.0版本Ascend Docker Runtime会自动挂载`/usr/local/Ascend/driver/version.info`和`/etc/ascend_install.info`文件，文件不存在时自动跳过挂载。
- 26.3.0版本Infer Operator在触发实例缩容时，不再按实例编号进行缩容，优先缩容故障、未调度成功的实例。
- 26.3.0版本Ascend for Volcano自动开启退避调度，资源不足的场景下，会使用网络带宽较低的资源拉起任务。若不想降低任务的网络带宽要求，请在任务上配置不允许退避调度。
- Ascend DRA上报的ResourceSlice内容变更。
- Elastic Agent、优雅容错功能正式日落。

### 业务接口变更

- ClusterD新增静默故障配置接口，默认开启，基于业务故障首报错节点，识别并上报静默故障。
- Ascend for Volcano支持网络亲和的退避调度，在Ascend for Volcano的启动参数上，新增全局的退避调度开启按钮、退避周期配置。
- Ascend for Volcano支持网络亲和的退避调度，在任务的配置上，新增任务级别的退避调度开启按钮、退避周期配置。
- Ascend for Volcano支持亚健康故障的退避调度，在任务的配置上，新增任务级别的亚健康故障退避周期配置。
- Ascend Docker Runtime默认挂载配置文件，新增`/usr/local/Ascend/driver/version.info`和`/etc/ascend_install.info`两个默认挂载文件。
- Ascend Docker Runtime默认挂载配置文件，支持配置默认挂载文件，映射到容器中的路径，不再强制要求默认挂载文件在宿主机和容器内的路径一致。
- NPU Exporter新增基于vCANN-RT的虚拟化实例的利用率指标。
- Ascend DRA端侧二进制由`ascend-dra`更名为`npu-kubelet-plugin`，容器名同步调整为`npu-kubelet-plugin`，默认日志文件改为`/var/log/mindx-dl/ascend-dra/npu-kubelet-plugin.log`。
- Ascend DRA上报的ResourceSlice信息，`spec.slices[].devices[]`改为`spec.devices[]`，新增`resourceSliceCount`、`deviceKind`、`chipHealth`、`networkHealth`字段。
- Pod上的`k8s.v1.cni.cncf.io/device-status`字段删除。
- NPU Exporter的指标项，新增标签`uuid`。
- MindIO的`tft_destroy_controller`方法，从无返回值变为返回`0`成功/`1`失败。
- Ascend Docker Runtime新增支持DPU设备的挂载，以环境变量`ASCEND_RDMA_DEVICES`为识别条件。
- `external-force-pod-failed`重调度策略模式，不再记录首报错节点到`job-reschedule-reason`。
- 其他兼容性问题请参见[MindCluster组件兼容性问题公告](https://gitcode.com/Ascend/mind-cluster/issues/588)。

### 已解决的问题

无。

### 遗留问题

无。

## 升级影响

### 升级过程对现行系统的影响

无。

### 升级后对现行系统的影响

- Infer Operator组件从26.1.0之前版本升级到26.1.0及之后版本时，需删除日志目录重新创建为root权限或修改日志目录及日志文件的权限为root。
- Ascend Device Plugin组件从26.1.1之前版本升级到26.2.0及之后版本时，需删除`linkdownTimeout`启动参数。
- Ascend for Volcano组件从26.3.0之前版本升级到26.3.0及之后版本时，默认在10s内不允许调度亚健康资源，在无冗余场景下，可能会导致任务调度延迟10s；在Pod级重调度场景，可能会降级为Job级重调度。
- Ascend DRA从26.3.0之前版本升级到26.3.0及之后版本时，端侧二进制名、容器名和默认日志文件发生变化，依赖旧二进制名、`kubectl logs -c plugin`或旧日志路径的脚本需同步调整。

## 版本配套文档

| 文档名称 | 内容简介 | 更新说明                                                                          |
| --- | --- |-------------------------------------------------------------------------------|
| 《[MindCluster 集群调度用户指南](./scheduling/01_introduction/00_overview.md)》 | 提供集群调度组件说明、特性原理和使用参考，包括各组件的安装部署、集成适配示例和API参考，以及部分调度方案的原理介绍参考。 | 新增退避调度、DRA方式管理NPU资源等，其余变更详见《[MindCluster 集群调度用户指南](./scheduling/01_introduction/00_overview.md)》。 |
| 《[MindCluster 故障诊断用户指南](./faultdiag/ascend-faultdiag/01_introduction/01_overview.md)》 | 提供日志采集、日志清洗与转储、故障诊断等功能的使用指导。 | 新增推理场景故障诊断类型等，其余变更详见《[MindCluster 故障诊断用户指南](./faultdiag/ascend-faultdiag/01_introduction/01_overview.md)》。                          |

## 病毒扫描结果

病毒扫描通过。

## 漏洞修补列表

无。

## 修订记录

| 文档版本 | 发布日期       | 修改说明 |
| --- |------------| --- |
| 01 | 2026-12-30 | 第一次正式发布。 |
