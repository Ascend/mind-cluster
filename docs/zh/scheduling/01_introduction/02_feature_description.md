# 特性介绍

本章节介绍MindCluster集群调度组件相关的特性，说明各特性的功能特点、所需组件与使用指引。

## 容器化支持<a name="ZH-CN_TOPIC_0000002479386930"></a>

**功能特点<a name="section1788818281655"></a>**

- 为所有的训练或推理作业提供NPU容器化支持，自动挂载所需文件和设备依赖，简化容器拉起命令。
- 支持vNPU的自动创建和挂载。
- 支持Docker、Containerd及CRI-O。

**所需组件<a name="section15655185785119"></a>**

Ascend Docker Runtime

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[安装部署](../05_developer_guide/00_installation_deployment/00_manual_installation/00_obtaining_software_packages.md)章节进行操作。
2. 特性使用指导请参见[容器化支持特性指南](../04_usage/00_containerization/00_before_you_start.md)章节进行操作。

<!-- npu="950,A3,910b,910,310p" id1 -->
## 资源监测<a name="ZH-CN_TOPIC_0000002479386910"></a>

**功能特点<a name="section1788818281655"></a>**

NPU资源监测

- 支持在执行训练或者推理任务时，对昇腾AI处理器资源各种数据信息的实时监测，可实时获取昇腾AI处理器利用率、温度、电压、内存，以及昇腾AI处理器在容器中的分配状况等信息，实现资源的实时监测。
- 支持通过自定义插件上报其他指标。

<!-- npu="950" id2 -->
DPU资源监测

支持监测DPU的运行状态与各项统计指标：DPU卡级全局指标包括RoCE错包、丢包、接收ECN、发送/接收CNP及PSN异常重传等；RDMA设备级全局指标包括保护域（PD）、完成队列（CQ）、队列对（QP）、通信管理ID（CM ID）、内存区域（MR）、上下文（CTX）及共享接收队列（SRQ）；Interface级指标包括每个网卡端口的链路运行状态、收发流量与异常错误状态等。
<!-- end id2 -->

**所需组件<a name="section15655185785119"></a>**

NPU资源监测所需组件：NPU Exporter

<!-- npu="950" id3 -->
DPU资源监测所需组件：DPU Exporter
<!-- end id3 -->

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[资源监测特性指南](../04_usage/01_resource_monitoring/menu_resource_monitoring.md)章节进行操作。
<!-- end id1 -->

<!-- npu="950,A3,910b,910,310p" id4 -->
## 故障检测<a name="ZH-CN_TOPIC_FAULT_DETECTION"></a>

**功能特点<a name="section_fault_detection_features"></a>**

故障检测能力用于获取集群和训练或推理业务的故障状态，供断点续训、芯片故障恢复、重调度等下游特性根据检测结果进行故障处理。当前，故障检测特性主要提供昇腾硬件故障、训练业务故障和其他故障发送方提供的故障的检测能力。

Ascend DRA支持检测<term>Ascend 950PR&950DT系列产品</term>的NPU硬件故障，通过ResourceSlice上报芯片和网络的健康状态，通过节点注解上报故障明细。申请物理整卡时，`npu-chip-healthy.huawei.com`要求芯片健康，允许网络异常；`npu-all-healthy.huawei.com`要求芯片和网络均健康。

> [!NOTE]
> 本节所述Ascend DRA的故障检测、故障上报及按健康状态筛选物理整卡当前为概念验证（POC）特性。

**所需组件<a name="section_fault_detection_components"></a>**

不同故障类型所需组件不同，详细说明请参见[故障检测特性指南](../04_usage/04_fault_detection_and_diagnosis/00_feature_description.md)。

**使用说明<a name="section_fault_detection_usage"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[故障检测特性指南](../04_usage/04_fault_detection_and_diagnosis/00_feature_description.md)章节进行操作。
3. Ascend DRA的健康属性和故障明细格式请参见[Ascend Dynamic Resource Allocation API参考](../06_api/17_ascend_dynamic_resource_allocation.md#section_dra_resourceslice)。
<!-- end id4 -->

<!-- npu="950,A3,910b,910,310p" id5 -->
## 虚拟化实例<a name="ZH-CN_TOPIC_0000002511346855"></a>

<!-- npu="A3,910b" id14 -->
虚拟化实例可将一张NPU切分成多份，分给不同的任务使用。按照切分的方式，分为基于HDK的虚拟化实例和基于vCANN-RT的虚拟化实例。
<!-- end id14 -->

<!-- npu="A3,910b,910,310p" id13 -->
### 基于HDK的虚拟化实例<a name="ZH-CN_TOPIC_0000002511346855hdk"></a>

**功能介绍<a name="section1337420477275"></a>**

基于HDK的虚拟化实例功能是指通过资源虚拟化的方式将物理机或虚拟机配置的NPU（昇腾AI处理器）切分成若干份vNPU（虚拟NPU）挂载到容器中使用，虚拟化管理方式能够实现不同规格资源的分配和回收处理，满足多用户反复申请/释放资源的操作请求。

**所需组件<a name="ZH-CN_TOPIC_0000002479226932"></a>**

- 静态虚拟化：通过npu-smi工具**手动**创建多个vNPU。基于固定大小、固定数量的vNPU进行调度。
- 动态虚拟化：通过Volcano和Ascend Device Plugin配合，动态地**自动**创建vNPU，容器销毁前，自动销毁vNPU。

静态虚拟化实例所需组件：

- Ascend Docker Runtime
- Ascend Device Plugin

动态虚拟化实例所需组件：

- Ascend Docker Runtime
- Ascend Device Plugin
- Volcano

**使用说明<a name="section1350915844811"></a>**

1. 安装请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[基于HDK的虚拟化实例](../04_usage/02_virtual_instance/00_virtual_instance_with_hdk/01_description.md)章节进行操作。
<!-- end id13 -->

<!-- npu="950,A3,910b" id6 -->
### 基于vCANN-RT的虚拟化实例<a name="ZH-CN_TOPIC_0000002511346855vcann"></a>

**功能介绍<a name="section1337420477275vcann"></a>**

基于vCANN-RT的虚拟化实例功能是指通过向vCANN-RT提供软切分配置文件的方式将物理机配置的NPU（昇腾AI处理器）挂载到容器中使用，虚拟化管理方式能够实现不同规格资源的分配和回收处理，满足多用户反复申请/释放资源的操作请求。

**所需组件<a name="ZH-CN_TOPIC_0000002479226932vcann"></a>**

- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- Ascend Operator
- ClusterD

**使用说明<a name="section1350915844811vcann"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[基于vCANN-RT的虚拟化实例](../04_usage/02_virtual_instance/01_virtual_instance_with_vcann_rt/00_description.md)章节进行操作。
<!-- end id6 -->
<!-- end id5 -->

<!-- npu="950,A3,910b,910,310p" id7 -->
## 基础调度<a name="ZH-CN_TOPIC_0000002511346871"></a>

### 整卡调度<a name="ZH-CN_TOPIC_0000002479386926"></a>

**功能特点<a name="section1788818281655"></a>**

支持用户运行训练或者推理任务时，将训练或推理任务调度到节点的整张NPU卡上，独占整张卡执行训练或者推理任务。整卡调度特性借助Kubernetes（以下简称K8s）支持的基础调度功能，配合Volcano或者其他调度器，根据NPU设备物理拓扑，选择合适的NPU设备，最大化发挥NPU性能，实现训练或者推理任务的NPU卡的调度和其他资源的最佳分配。

芯片间的网络拓扑越复杂，调度逻辑越复杂，详细信息可参见[亲和性调度](../04_usage/03_basic_scheduling/01_affinity_scheduling/00_solution_description.md)。

支持Preempt（抢占）和Reclaim Action（回收）操作。Preempt用于同一个队列中任务之间的资源抢占，当高优先级任务需要资源时，可以抢占低优先级任务的资源；Reclaim用于不同队列之间的资源回收，当某个队列中的任务需要资源且该队列资源未超用时，可以从其他可回收队列中回收资源。两者均可实现资源的动态调整和优化分配。关于Preempt和Reclaim Action的详细说明，请参见[Volcano官方文档](https://volcano.sh/zh/docs/Scheduler/Actions)。

支持通过Ascend Dynamic Resource Allocation组件，以K8s动态资源分配（Dynamic Resource Allocation，DRA）机制申请整张NPU卡，业务容器通过ResourceClaim申请NPU资源。DRA机制调度时暂不支持亲和性调度、动态虚拟化等高级调度特性，仅支持基于K8s和Volcano 1.15的基础整卡调度。

**所需组件<a name="section15655185785119"></a>**

- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- Ascend Operator
- Infer Operator
- ClusterD
- NodeD

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[整卡调度](../04_usage/03_basic_scheduling/03_full_npu_scheduling.md)章节进行操作。
3. Preempt和Reclaim Action的使用样例请参见[潮汐调度最佳实践](../04_usage/11_tidal_scheduling/00_before_you_start.md)章节进行操作。
4. DRA机制调度的使用样例请参见[DRA调度最佳实践](../04_usage/13_ascend_dynamic_resource_allocation_best_practice/00_before_you_start.md)章节进行操作。

<!-- npu="A3" id8 -->
### 多级调度<a name="ZH-CN_TOPIC_0000002511346873"></a>

**功能特点<a name="section1788818281655"></a>**

多级调度是ascend-for-volcano插件中的一种高级调度策略，专为具有复杂网络拓扑的NPU集群设计。多级调度是整卡调度的一种特殊场景，它根据NPU的网络拓扑层级关系将集群资源抽象为多层级结构。用户运行训练任务时，根据网络拓扑选择合适的NPU设备，最大化发挥NPU性能，实现训练任务的NPU卡调度的最佳分配。

**所需组件<a name="section15655185785119"></a>**

- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- Ascend Operator
- ClusterD
- NodeD

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[多级调度](../04_usage/03_basic_scheduling/04_multi_level_scheduling.md)章节进行操作。
<!-- end id8 -->

### 重调度<a name="ZH-CN_TOPIC_0000002511346875"></a>

**功能特点<a name="section119259203315"></a>**

集群调度组件管理的NPU资源出现故障后，集群调度组件将对故障资源（对应NPU）进行隔离并自动进行重调度。

**所需组件<a name="section15655185785119"></a>**

- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- ClusterD
- NodeD
- Ascend Operator
- Infer Operator

**使用说明<a name="section18894171918127"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[重调度](../04_usage/03_basic_scheduling/05_rescheduling.md)章节进行操作。
<!-- end id7 -->

## 芯片故障恢复<a name="ZH-CN_TOPIC_0000002479226952"></a>

**功能特点<a name="section113779818313"></a>**

集群调度组件管理的NPU资源出现故障后，将对故障资源（对应NPU）进行热复位操作，使NPU恢复健康。

**所需组件<a name="section143231032154719"></a>**

Ascend Device Plugin

**使用说明<a name="section74221327111220"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[芯片故障恢复](../04_usage/05_fault_recovery/00_chip_fault_recovery.md)章节进行操作。

<!-- npu="950,A3,910b" id9 -->
## 断点续训<a name="ZH-CN_TOPIC_0000002511346867"></a>

**功能特点<a name="section1788818281655"></a>**

当训练任务出现故障时，断点续训依赖故障检测特性提供的故障事件、故障级别和资源状态，将任务重调度到健康设备上继续训练。

- **故障检测（前置依赖）**：通过故障检测特性获取任务故障，详细说明请参见[故障检测特性指南](../04_usage/04_fault_detection_and_diagnosis/00_feature_description.md)。
- **故障处理**：故障发生后，根据上报的故障信息进行故障处理，将任务重调度到其他健康设备上继续运行。
- **恢复加速**：在任务重新调度之后，训练任务会使用故障前自动保存的CKPT，重新拉起训练任务继续训练。

**所需组件<a name="section15655185785119"></a>**

- Volcano
- Ascend Operator
- Ascend Device Plugin
- Ascend Docker Runtime
- NodeD
- ClusterD
- TaskD
- MindIO ACP（可选）
- MindIO TFT（可选）

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[断点续训](../04_usage/05_fault_recovery/01_resumable_training/00_feature_description.md)章节进行操作。
3. TaskD需安装在容器内，详细请参见[制作镜像](../04_usage/05_fault_recovery/01_resumable_training/03_examples_and_verification/01_pytorch_examples_and_verification.md#制作镜像)章节。
4. MindIO ACP的详细介绍及安装步骤请参见[Checkpoint保存与加载优化](../07_references/01_optimizing_saving_and_loading_checkpoints/01_product_description.md)章节。
5. MindIO TFT的详细介绍及安装步骤请参见[故障恢复加速](../07_references/00_fault_recovery_acceleration/01_product_description.md)。
<!-- end id9 -->

<!-- npu="950,A3,910b,910,310p" id10 -->
## 容器恢复<a name="ZH-CN_TOPIC_0000002492192948"></a>

**功能特点<a name="section1788818281655"></a>**

在无K8s的场景下，训练或推理进程异常后，通过配置容器恢复功能，可以进行容器故障恢复。

- **故障检测**：通过Container Manager组件，发现任务故障。
- **故障处理**：故障发生后，不需要人工介入就可自动恢复故障容器。
- **容器恢复**：故障发生时，将容器停止，故障恢复后重新将容器拉起。

**所需组件<a name="section15655185785119"></a>**

Container Manager

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[安装部署](../05_developer_guide/00_installation_deployment/00_manual_installation/00_obtaining_software_packages.md)章节进行操作。
2. 特性使用指导请参见[一体机特性指南](../04_usage/06_appliance/00_before_you_start.md)章节进行操作。
<!-- end id10 -->

<!-- npu="A3,910b" id11 -->
## 容器快照<a name="ZH-CN_TOPIC_0000002511346881"></a>

**功能特点<a name="section1788818281655"></a>**

本特性实现推理服务的容器快照能力，支持大模型推理服务快速启动和故障场景下的快速恢复。通过MindCluster的Infer Operator、NodeD和Ascend Docker Runtime组件协作，在推理任务完成warm up后生成Host和Device侧快照，在异常删除Pod后通过快照快速恢复服务，将推理服务启动时间从30分钟以上缩短至分钟级。

**所需组件<a name="section15655185785119"></a>**

- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- ClusterD
- NodeD
- Infer Operator

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. 特性使用指导请参见[容器快照部署及使用](../04_usage/10_infer_operator_best_practice/06_container_snapshot_usage.md)章节进行操作。
<!-- end id11 -->

<!-- npu="A3,910b" id12 -->
## 推理高可用<a name="ZH-CN_TOPIC_0000002511346885"></a>

**功能特点<a name="section2288818281659"></a>**

推理高可用模块提供推理任务的最佳实践指导，涵盖多种推理引擎的部署、重调度、弹性扩缩容等场景，支持用户在生产环境中实现推理服务的高可用部署。主要功能包括：

- **推理引擎支持**：支持vLLM、MindIE CMotor、SGLang等多种推理引擎的最佳实践。
- **调度能力**：支持推理任务的优先级调度配置和交换机亲和性配置。
- **故障处理**：支持推理任务的故障重调度、弹性扩缩容和故障隔离。

**所需组件<a name="section33655185785111"></a>**

- Infer Operator
- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- ClusterD
- NodeD

**使用说明<a name="section3245612501586"></a>**

1. 安装组件请参见[安装部署](../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。
2. Infer Operator推理任务最佳实践请参见[Infer Operator推理任务最佳实践](../04_usage/10_infer_operator_best_practice/00_before_you_start.md)章节进行操作。
3. MindIE CMotor推理任务最佳实践（已日落）请参见[MindIE CMotor推理任务最佳实践（已日落）](../04_usage/07_mindie_motor_best_practice/00_before_you_start.md)章节进行操作。
4. SGLang推理任务最佳实践请参见[SGLang推理任务最佳实践](../04_usage/08_sglang_best_practice/00_before_you_start.md)章节进行操作。
5. vLLM推理任务最佳实践请参见[vLLM推理任务最佳实践](../04_usage/09_vllm_best_practice/00_before_you_start.md)章节进行操作。
<!-- end id12 -->

## 集群运维Agent<a name="ZH-CN_TOPIC_0000002524312690"></a>

**功能特点<a name="section1788818281655"></a>**

训练或推理任务在运行过程中出现故障时，需要快速定位故障根因。任务通常分布在多个节点，故障相关日志（系统日志、设备日志、业务日志、plog等）分散在各节点的宿主机上，人工排查成本高、效率低。MindCluster提供集群运维Agent特性，通过`kubectl ascend_diag`命令按任务维度一键触发诊断，自动完成节点日志采集、日志清洗、集中诊断的全流程，帮助用户快速定位任务故障根因。

- **一键诊断**：通过`kubectl ascend_diag`命令按任务维度触发诊断，无需登录各节点手动采集日志。
- **自动采集调度**：Agent Core作为故障诊断的集中控制中心，自动维护任务与Pod的映射关系，并向各计算节点的Node Collector下发采集指令。
- **本地清洗上报**：Node Collector按采集契约从宿主机采集任务日志，本地调用ascend-fd parse完成日志清洗，并将清洗结果打包上报给Agent Core。
- **集中诊断**：Agent Core聚合各节点上报的清洗结果，组装为诊断输入目录，调用ascend-fd diag执行集中诊断，生成诊断报告。
- **结果缓存**：每次诊断之后缓存诊断结果，重复诊断直接返回缓存，支持通过--refresh参数强制刷新。
- **智能总结**：可选对接LLM服务，对诊断报告进行智能总结，输出根因报告。

**所需组件<a name="section15655185785119"></a>**

- Agent Core
- Node Collector
- Kubectl Plugin（kubectl-ascend_diag，kubectl-clusterops）
- ascend-faultdiag
- LLM服务（可选）

**使用说明<a name="section1245612501584"></a>**

1. 安装组件请参见[手动安装](../03_installation_guide/02_installation/01_manual_installation.md)章节进行操作。
2. 特性使用指导请参见[集群运维Agent](../04_usage/14_clusterops_agent/00_before_you_start.md)章节进行操作。
