# Before You Start<a name="ZH-CN_TOPIC_000000_dra_overview"></a>

MindCluster cluster scheduling components support connecting to the Kubernetes Dynamic Resource Allocation (DRA) mechanism through the Ascend Dynamic Resource Allocation (Ascend DRA for short) component, implementing NPU device discovery, reporting, and on-demand allocation.

This chapter describes how to deploy Ascend DRA and demonstrates a complete device allocation (Prepare) and device release (Unprepare) process, to help users understand the lifecycle management of NPU resources under the DRA mechanism.

## Overview<a name="section_dra_overview"></a>

Ascend DRA runs as a kubelet plugin on each compute node and manages NPU resources based on the Kubernetes DRA mechanism. Compared with the traditional Device Plugin + Extended Resource approach, DRA provides more flexible device allocation capabilities. It supports selecting specific devices on demand and injecting them into containers according to the Container Device Interface (CDI) specification.

The core responsibilities of Ascend DRA include:

- **Device discovery and reporting**: Enumerate all NPU devices on the local node at startup, and report them to the API Server in the ResourceSlice format so that the scheduler can be aware of available resources.
- **Device allocation (Prepare)**: When a Pod references a ResourceClaim and is scheduled to the local node, kubelet calls the DRA plugin to allocate devices for the claim, generates a CDI spec file, and injects the CDI device IDs into the container.
- **Device release (Unprepare)**: When the Pod is deleted, kubelet calls the DRA plugin to release the devices corresponding to the claim and cleans up the CDI spec file.
- **Health check**: Provides a built-in HTTP health probe that works with the Kubernetes livenessProbe mechanism to detect the component's liveness.

## Lifecycle<a name="section_dra_life_cycle"></a>

The complete lifecycle of Ascend DRA consists of the following six phases.

![Ascend DRA lifecycle](../../../figures/scheduling/ascend_dra_life_cycle.png)

<a name="fig_dra_life_cycle"></a>

1. **Deployment and discovery**: The user delivers the DeviceClass, RBAC, and DaemonSet through the API Server. After DRA starts, it queries the local node's NPU list through DCMI and publishes a ResourceSlice to the API Server.
2. **User submission**: The user submits a Pod that references a ResourceClaim, and ResourceClaim Controller creates and associates Claim.
3. **Scheduling**: kube-scheduler or the Volcano Scheduler reads the ResourceSlice to match the DeviceClass, locks the device and writes it to Claim.status.allocation, and binds the Pod to the target node.
4. **Device allocation (Prepare)**: After reading the claim and confirming the allocation result, kubelet calls the DRA plugin's NodePrepareResources callback. The plugin validates the allocation, generates a CDI spec file, and returns the CDI device IDs to kubelet.
5. **Running**: kubelet calls CRI to create the container. CRI automatically merges the static and dynamic CDI specs and injects the device nodes, mounts, and environment variables.
6. **Device release (Unprepare)**: After the user deletes the Pod, kubelet calls the DRA plugin's NodeUnprepareResources callback, cleans up the corresponding CDI spec, releases the claim, and returns the device to the resource pool.

## Prerequisites<a name="section_dra_prerequisites"></a>

Before deploying and using Ascend DRA, ensure that the related components have been installed. If they are not installed, see [Installation and Deployment](../../03_installation_guide/02_installation/00_helm_installation.md).

- The Kubernetes cluster version is 1.36.x.
- The container runtime on compute nodes must support CDI, for example containerd 1.7.0 or later. Using cri-dockerd as the container runtime is not supported.
- Ascend DRA injects NPU devices into service containers through the CDI mechanism. It neither installs nor depends on Ascend Docker Runtime.
- (Optional) The Volcano scheduler. When Volcano is used to schedule DRA jobs, ascend-volcano-plugin bypasses the NPU-specific scheduling logic for DRA jobs.
- The NPU driver and firmware have been installed on the NPU nodes, and the devices are running properly.

> [!NOTE]
> Ascend DRA and Ascend Device Plugin are two different device access methods, and their functions are mutually exclusive on the same node. They do not need to be deployed at the same time.

## Supported Product Forms<a name="section_dra_products"></a>

Ascend DRA supports the following product forms:

- <term>Ascend 950PR&950DT products</term>

## Usage<a name="section_dra_usage"></a>

MindCluster cluster scheduling components support using Ascend DRA in the following way:

[Deploying the DRA Component and Running Prepare/Unprepare Verification](./01_deploying_dra_and_running_task.md): Deploy the DRA component and deliver a job that references a ResourceClaim, to verify the complete device allocation and release process.

When applying for full NPUs, you can filter full NPUs with healthy chips through `npu-chip-healthy.huawei.com`, or filter full NPUs with both healthy chips and healthy networks through `npu-all-healthy.huawei.com`. For the configuration method, see [Configuring ResourceClaimTemplate](./01_deploying_dra_and_running_task.md#section_claim_template_config).

> [!NOTE]
> Filtering full NPUss by healthy `DeviceClass` in Ascend DRA is currently a proof of concept (POC) feature.
>
> For details about the ResourceSlice format reported by the Ascend DRA component and the health check API, see [Ascend Dynamic Resource Allocation](../../06_api/17_ascend_dynamic_resource_allocation.md).
