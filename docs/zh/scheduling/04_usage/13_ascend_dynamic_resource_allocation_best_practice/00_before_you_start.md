# 使用前必读<a name="ZH-CN_TOPIC_000000_dra_overview"></a>

MindCluster集群调度组件支持通过Ascend Dynamic Resource Allocation（简称Ascend DRA）组件接入Kubernetes动态资源分配（Dynamic Resource Allocation，DRA）机制，实现NPU设备的发现、上报与按需分配。

本章节说明Ascend DRA组件的部署方法，并演示一次完整的设备分配（Prepare）与设备释放（Unprepare）流程，帮助用户理解DRA机制下NPU资源的生命周期管理。

## 概述<a name="section_dra_overview"></a>

Ascend DRA组件以kubelet插件方式运行在每个计算节点上，基于Kubernetes DRA机制完成NPU资源管理。相比传统的Device Plugin + Extended Resource方式，DRA提供了更灵活的设备分配能力，支持按需选择具体设备并通过CDI（Container Device Interface）规范注入容器。

Ascend DRA组件的核心职责包括：

- **设备发现与上报**：启动时枚举本节点全部NPU设备，按ResourceSlice格式上报到API Server，供调度器感知可用资源。
- **设备分配（Prepare）**：当Pod引用了ResourceClaim并调度到本节点时，kubelet调用DRA插件为该Claim分配设备，生成CDI spec文件，并将CDI设备ID注入容器。
- **设备释放（Unprepare）**：当Pod删除时，kubelet调用DRA插件释放Claim对应的设备，清理CDI spec文件。
- **健康检查**：内置HTTP健康探针，配合Kubernetes livenessProbe机制探测组件存活状态。

## 生命周期<a name="section_dra_life_cycle"></a>

Ascend DRA组件的完整生命周期包含如下六个阶段：

![Ascend DRA六阶段生命周期流程图：部署与发现、用户提交、调度、Prepare设备分配、容器运行、Unprepare设备释放](../../../figures/scheduling/ascend_dra_life_cycle.png "Ascend DRA生命周期")

<a name="fig_dra_life_cycle"></a>

1. **部署与发现**：用户通过API Server下发DeviceClass、RBAC及DaemonSet；DRA组件启动后通过DCMI查询本节点NPU列表，并发布ResourceSlice到API Server。
2. **用户提交**：用户提交引用了ResourceClaim的Pod，ResourceClaim Controller负责创建并关联Claim。
3. **调度**：kube-scheduler/Volcano Scheduler读取ResourceSlice匹配DeviceClass，锁定设备并写入Claim.status.allocation，将Pod绑定到目标节点。
4. **设备分配（Prepare）**：kubelet读取Claim确认分配结果后调用DRA插件的NodePrepareResources回调；插件校验allocation，生成CDI spec文件并产出CDI device IDs返回给kubelet。
5. **运行**：kubelet调用CRI创建容器，CRI自动合并静态与动态CDI spec，注入设备节点、挂载及环境变量。
6. **设备释放（Unprepare）**：用户删除Pod后，kubelet调用DRA插件的NodeUnprepareResources回调，清理对应的CDI spec，Claim随之释放，设备归还资源池。

## 前提条件<a name="section_dra_prerequisites"></a>

在部署和使用Ascend DRA组件前，需要确保相关组件已经安装，若没有安装，可以参考[安装部署](../../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。

- Kubernetes集群版本为1.36.x。
- 计算节点的容器运行时支持CDI，如Containerd 1.7.0及以上版本，不支持以cri-dockerd作为容器运行时。
- Ascend DRA组件通过CDI机制向业务容器注入NPU设备，不安装也不依赖Ascend Docker Runtime。
- （可选）Volcano调度器。使用Volcano调度DRA任务时，ascend-volcano-plugin会对DRA任务旁路NPU专用调度逻辑。
- NPU节点已安装NPU驱动与固件，且设备运行正常。

> [!NOTE]
> Ascend DRA组件与Ascend Device Plugin是两种不同的设备接入方式，两者功能在同一节点上互斥，无需同时部署。

## 支持的产品形态<a name="section_dra_products"></a>

Ascend DRA组件支持的产品形态如下：

<term>Ascend 950PR&950DT系列产品</term>

## 使用方式<a name="section_dra_usage"></a>

MindCluster集群调度组件支持通过以下方式使用Ascend DRA组件：

[部署DRA组件并运行Prepare/Unprepare验证](./01_deploying_dra_and_running_task.md)：通过部署DRA组件并下发引用ResourceClaim的任务，验证完整的设备分配与释放流程。

申请NPU物理整卡时，可通过`npu-chip-healthy.huawei.com`筛选芯片健康的整卡，或通过`npu-all-healthy.huawei.com`筛选芯片和网络均健康的整卡。配置方法见[配置ResourceClaimTemplate](./01_deploying_dra_and_running_task.md#section_claim_template_config)。

> [!NOTE]
> Ascend DRA通过健康DeviceClass筛选物理整卡当前为概念验证（POC）特性。
>
> 关于Ascend DRA组件上报的ResourceSlice格式与健康检查接口的详细说明，请参见[Ascend Dynamic Resource Allocation](../../06_api/17_ascend_dynamic_resource_allocation.md)。
