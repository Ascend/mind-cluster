# Before You Start<a name="ZH-CN_TOPIC_0000002479387018"></a>

Resource monitoring mainly includes real-time monitoring in two aspects: monitoring the AICore utilization, total memory, and used memory of virtual NPUs (vNPUs); and real-time monitoring of various NPU resource data during training or inference jobs, that is, obtaining information such as Ascend AI Processor utilization, temperature, voltage, memory, and the allocation status of Ascend AI Processors in containers in real time.

The resource monitoring feature is a basic feature that does not distinguish between training or inference scenarios, nor does it distinguish between scenarios using Volcano or other schedulers. This feature needs to be used together with either Prometheus or Telegraf. If used with Prometheus, resource monitoring is implemented by calling NPU Exporter-related interfaces after Prometheus is deployed. If used with Telegraf, Telegraf needs to be deployed and run to implement resource monitoring.

- Prometheus is an open-source monitoring solution featuring easy management, high efficiency, scalability, and visualization. Used with NPU Exporter, it enables real-time monitoring of information such as Ascend AI Processor utilization, temperature, voltage, memory, and the allocation status of Ascend AI Processors in containers. It supports monitoring the AICore utilization, total memory, and used memory of vNPUs.
- Telegraf is used to collect statistical data of systems and services, featuring low memory usage and support for extension with other services. Used with NPU Exporter, it allows you to view reported information about Ascend AI Processors through command outputs in the environment.

## Prerequisites<a name="section1632062465010"></a>

- Before using the resource monitoring feature, ensure that NPU Exporter has been installed. If it is not installed, see [Installation and Deployment](../../../03_installation_guide/02_installation/00_helm_installation.md) for instructions.
- Before starting NPU Exporter, ensure that NPUs are available.

## Usage Instructions<a name="section44381612353"></a>

- Resource monitoring can be used together with all features in training scenarios and all features in inference scenarios.
- NPU Exporter obtains metrics from the underlying layer by calling driver interfaces and other means, which may occupy some resources. You can disable other irrelevant metrics based on the metrics you care about. For details, see [NPU Exporter Installation and Deployment](../../../05_developer_guide/00_installation_deployment/00_manual_installation/03_npu_exporter.md).

## Supported Product Forms<a name="section169961844182917"></a>

The following products support resource monitoring.

- <term>Atlas training products</term>
- <term>Atlas A2 training products</term>
- <term>Atlas A3 training products</term>
- Inference server (with Atlas 300I inference card)
- <term>Atlas inference products</term>
- Atlas 800I A2
- A200I A2 Box
- Atlas 800I A3
- Atlas 350 accelerator card
- Atlas 950 SuperPoD (Liquid-Cooled)
- Atlas 950 SuperPoD Flex (Liquid-Cooled)
