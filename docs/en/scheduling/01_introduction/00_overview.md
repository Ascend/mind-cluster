# Overview

Based on Kubernetes—the industry's leading cluster scheduling system—the cluster scheduling components add support for Ascend AI Processors (NPUs). They provide essential functions such as NPU resource management, affinity scheduling, fault recovery, and metrics monitoring. You can directly use K8s commands to launch Ascend jobs, or quickly develop Ascend deep learning platforms based on MindCluster.

This document is a guide on how to use cluster scheduling components. Before installing and using them, familiarize yourself with [their features](./02_feature_description.md), and [install the corresponding components](../03_installation_guide/02_installation/00_helm_installation.md) based on your actual needs.

## Usage Process<a name="section10118105218514"></a>

The figure below shows the component installation and usage process.

![Cluster scheduling component installation and usage process](../../figures/scheduling/image_0000002511426865-en.png)

**Table 1** Usage process

<a name="table475516228316"></a>

|Step|Description|
|--|--|
|Select features.|Multiple features for training and inference jobs are provided. Each feature requires different components, and the component configurations also vary. Select features as needed. Multiple features can be used simultaneously.|
|Install the related components.|After selecting features, you need to install the corresponding components via Helm installation, manual installation, or Ascend Deployer-based installation.|
|Refer to examples.|Feature usage examples are provided, including training job examples and inference job examples. The examples include the frameworks, models, and corresponding script adaptation operations supported by cluster scheduling components, helping you better understand and use the cluster scheduling components.|

## Disclaimer<a name="section7267115610496"></a>

- This document may contain third-party information, products, services, software, components, data, or content (collectively referred to as "third-party content"). Huawei does not control and assumes no responsibility for any third-party content including but not limited to its accuracy, compatibility, reliability, availability, legality, appropriateness, performance, non-infringement, or update status, unless otherwise expressly stated in this document. Any mention or reference to third-party content in this document does not imply endorsement or warranty by Huawei.
- If users require third-party licenses, they must obtain such licenses through legal means, unless otherwise expressly stated in this document.
