# 使用前必读

MindCluster集群调度组件支持用户通过Infer Operator部署推理任务进行调度和故障实例重调度。

本章节仅说明Infer Operator推理任务的特性原理及对应配置示例。用户可以参考配置示例部署Infer Operator推理任务。

## 前提条件

在部署Infer Operator推理任务前，需要确保相关组件已经安装，若没有安装，可以参考[安装部署](../../03_installation_guide/02_installation/00_helm_installation.md)章节进行操作。

- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- Infer Operator
- ClusterD
- NodeD（可选）

## 支持的产品形态

- Atlas 800I A2推理服务器
- Atlas 800I A3超节点服务器
- Atlas 350加速卡
- Atlas 850E风冷超节点
- Atlas 850风冷超节点
- Atlas 650E服务器
- Atlas 650服务器
- Atlas 950 SuperPoD液冷超节点

## 使用方式

MindCluster集群调度组件支持通过以下方式部署Infer Operator推理任务。

- [基于vLLM Proxy部署Infer Operator推理任务](./01_deploying_infer_operator_inference_job_with_vllm_proxy.md)。支持通过以下两种方式部署：
  - [通过命令行使用](./01_deploying_infer_operator_inference_job_with_vllm_proxy.md#通过命令行使用)：通过配置的YAML文件部署任务。
  - [通过MindCluster社区部署工具一键部署使用](./01_deploying_infer_operator_inference_job_with_vllm_proxy.md#通过mindcluster社区部署工具一键部署使用)：通过自动化脚本参考设计部署任务。
- [基于MindIE PyMotor部署Infer Operator推理任务](./02_deploying_infer_operator_inference_job_with_mindie_pymotor.md)。

>[!NOTE]
>
> 如果用户未配置RoCE网络或者RoCE网络不健康：
>
> - 在非超节点调度场景下，单机推理实例可以正常调度，但是推理实例间的KV传输可能异常，导致推理任务无法正常运行。
> - 在超节点调度场景下，如果推理实例的逻辑超节点数量为1，推理实例可以正常调度，但是推理实例间的KV传输可能异常，导致推理任务无法正常运行。
>
> Infer Operator支持在同一个InferServiceSet中下发如下角色：
>
> - 请求NPU资源的推理角色（如Prefill、Decode）。
> - 不请求NPU资源的通算角色（如路由Router、管理中心MetaService等）。
>
> 通算角色的下发、优先级与重调度配置与推理角色一致，复用现有YAML参数，区别在于：
>
> - 通算角色不请求NPU资源，`resources.requests`中无需配置`huawei.com/`字段。ascend-for-volcano的NPU调度插件在过滤、打分、预留各阶段提前返回，不参与NPU分配。Pod由Volcano默认插件调度到节点（含无NPU节点）。
> - 通算角色的故障重调度仅通过节点故障、业务面故障触发，NPU故障不会触发通算角色的故障重调度。
