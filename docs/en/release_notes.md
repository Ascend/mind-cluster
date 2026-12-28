# Release Notes

## Key Features

**Key features of MindCluster cluster scheduling components**

- **Enhanced resumable training and fault recovery**: Supports resumable training triggered by DPU faults and DPU sub-health faults, and supports instance-level recovery in reinforcement learning (RL) scenarios. The Atlas 950 SuperPoD (Liquid-Cooled) supports process-level online recovery for UB network faults.
- **Enhanced inference high availability**: Supports composite metric definitions for elastic scaling, container snapshots during elastic scaling, and inference job recovery by reducing the number of NPUs or Pods.
- **Scheduling and device management**: Supports ignoring the RoCE network health status during job scheduling, and supports generic affinity scheduling within a node and cross-iteration hybrid scheduling. Supports affinity scheduling of the Atlas 950 SuperPoD Flex (Liquid-Cooled).
- **Ecosystem version adaptation**: Supports Kubernetes 1.36 and Volcano 1.15.
- **Runtime capability extension**: Ascend Docker Runtime adds support for CRI-O and supports mounting UMDK and UB driver user-mode files.
- **Enhanced observability**: Adds DPU Exporter component, which supports metric collection for the 1825 DPU. NPU Exporter supports reporting the number of available chips, and Ascend Device Plugin supports reporting device NUMA information.
- **Hardware adaptation**: Adapts the Atlas 950 SuperPoD Flex (Liquid-Cooled).

**Key features of MindCluster Ascend FaultDiag**

- **New K8s ClusterOps Agent**: Supports collecting the logs of failed Ascend training/inference jobs in a K8s cluster and performing fault diagnosis according to user instructions, and supports connecting to model APIs to optimize diagnosis reports.
- **Four read-only queries added to ClusterOps Agent**: Provides queries for faulty devices, isolated NPUs, cluster resources, and job status. All of them are invoked through `kubectl clusterops tool <name>`, which returns a unified `status/data/errors` envelope and fixed exit codes, facilitating scripted data retrieval and verification.
- **Enhanced link diagnosis tool**: Adds support for optical link fault diagnosis of <term>Ascend 950PR&950DT products</term>. Fault thresholds can be modified through the configuration file, and different thresholds can be set by optical module type and metric.

## Version Mapping Description

### Product Version Information

<table><tbody><tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.1.1"><p>Product</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.1.1 "><p>MindCluster</p>
</td>
</tr>
<tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.2.1"><p>Product Version</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.2.1 "><p>26.2.0</p>
</td>
</tr>
<tr><th class="firstcol" valign="top" width="25%" id="mcps1.1.3.3.1"><p>Version Type</p>
</th>
<td class="cellrowborder" valign="top" width="75%" headers="mcps1.1.3.3.1 "><p>Release</p>
</td>
</tr>
</tbody>
</table>

> [!NOTE]
>
> MindCluster 26.0 version planning: MindCluster 26.0.0, MindCluster 26.1.0, MindCluster 26.2.0, and MindCluster 26.3.0.

### Related Product Version Compatibility

**Table 1** MindCluster software version compatibility

|MindCluster|CANN| HDK    |MindSpeed-LLM|TorchNPU|
|--|--|--------|--|--|
|26.2.0|9.2.0| 26.2.0 |26.2.0|26.2.0|

## Version Compatibility

MindCluster components must be used together as a matched set. Do not mix components across different versions.
>[!NOTE]
>In the tables in this section, "/" indicates that versions are not compatible, and "Y" indicates versions are compatible.

**Table 2** MindCluster and CANN version compatibility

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
    <th colspan="4">CANN</th>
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

**Table 3** MindCluster and HDK version compatibility

<table style="table-layout: fixed; width: 433px"><colgroup>
<col style="width: 156px">
<col style="width: 232px">
</colgroup>
<thead>
  <tr>
    <th rowspan="2">MindCluster</th>
    <th colspan="1">HDK of Ascend 950PR&950DT Products (Before June 30, 2026)</th>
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
    <th colspan="4">HDK</th>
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

**Table 4** MindCluster and MindSpeed-LLM version compatibility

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
    <th colspan="4">MindSpeed-LLM</th>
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

**Table 5** MindCluster and TorchNPU version compatibility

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
    <th colspan="4">TorchNPU</th>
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

**Table 6** MindCluster and MindSpore version compatibility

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
    <th colspan="5">MindSpore version</th>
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

## Version Usage Notes

- HDK version numbers vary with hardware and generations. Determine the hardware form first, then find the corresponding HDK version for that hardware form, and finally find the MindCluster version that matches it in the compatibility tables.
- MindCluster 26.3.0 can be used with MindSpore 2.7.2 to 2.12.X. For the compatibility, see Table 6. In static graph scenarios, MindSpore 2.7.2 to 2.11.X is supported; in dynamic graph (PyNative) scenarios, MindSpore 2.12.X is supported.
- MindSpore 2.11.0 and later no longer support advanced resumable training capabilities such as process-level rescheduling, process-level online recovery, online stress testing, and link failover communication when used with MindCluster. Only job-level and Pod-level rescheduling capabilities are retained. That is, MindSpore 2.7.2 to 2.10.X supports the preceding advanced capabilities, and MindSpore 2.11.X to 2.12.X supports only job-level and Pod-level rescheduling.

## Update Notes

### New Features

**MindCluster cluster scheduling components**

**1. Training high availability**

- Atlas 950 SuperPoD (Liquid-Cooled) supports process-level rescheduling when DPU NICs are used on the parameter plane.
- Atlas 950 SuperPoD Flex (Liquid-Cooled) supports process-level rescheduling and process-level online recovery when UBG network communication is used on the parameter plane.
- Atlas 950 SuperPoD (Liquid-Cooled) and Atlas 950 SuperPoD Flex (Liquid-Cooled) support RL instance-level recovery.

**2. High inference availability**

- Supports sensing DPU faults and recovering inference jobs based on DPU faults.
- Supports Pod-level rescheduling in inference EP-disaggregated deployment scenarios.
- Supports DP-level scale-out recovery in inference EP-disaggregated deployment scenarios.
- Supports fast in-place recovery from HBM multi-bit UCE faults in inference EP-disaggregated deployment scenarios.
- Supports recovering inference services from container snapshots in service fault scenarios.
- Optimizes the instance reclamation capability of Infer Operator to preferentially reclaim faulty instances.

**3. Fault discovery**

- Supports predicting silent-fault nodes based on the first error-reporting node.

**4. Scheduling**

- When the rescheduling policy is `external-force`, `external-grace`, or `external-force-pod-failed`, faulty Pods are preferentially not scheduled back to their original nodes.
- Supports backoff scheduling. If resources are not scheduled successfully for a long time, the network bandwidth requirement is automatically lowered.
- Devices with sub-health faults are not preferentially scheduled.

**5. Device management**

- Supports managing NPU resources in DRA mode and is compatible with the DRA Extended Resource feature.
- Supports obtaining the affinity relationship between NPU and DPU NIC devices from the driver.
- The fault escalation policy supports separate configuration of the duration escalation policy and the frequency escalation policy.
- Containers that do not use the host network support mounting DPU NICs and their ETH devices.

**6. Containerization**

- Supports mounting the character devices and driver files of NPUs in CDI mode.
- Ascend Docker Runtime supports mounting the character devices and driver files of DPUs.
- Ascend Docker Runtime adds the default mount paths `driver/version.info` and `/etc/ascend_install.info`.
- Ascend Docker Runtime supports customizing the mapping path in the container.

**7. Metrics monitoring**

- DPU-Exporter adds some DPU-related metrics.
- After virtualization based on vCANN-RT, supports querying the utilization information of each instance.

**8. Hardware adaptation**

- Container Manager is adapted to the Atlas 650E server (4 modules).

**9. Usability**

- The build OS is switched to openEuler.

**10. Documentation**

- The naming convention in the 950-generation documentation is unified to SuperPoD (Air-Cooled)/SuperPoD (Liquid-Cooled).

**MindCluster Ascend FaultDiag**

**1. Log diagnostic tool**

- Adds support for the card-drop fault mode library and the first-node demarcation logic for <term>Ascend 950PR&950DT products</term>.
- Incrementally updates the fault mode library for inference scenarios.
- Adapts to the new UB maintenance and test logs, supports both pre-event and post-event collection, and some maintenance and test information can be collected only once after the event.

**2. K8s ClusterOps Agent component**

- Adds a Web UI.
- Adds support for querying faulty devices, isolated cards, cluster resource information, and job status.

### Key Feature Changes

This release inherits some features of MindCluster 26.2.0 and earlier releases. The main changes are as follows:

1. MindCluster 26.3.0 officially releases the Ascend DRA feature. The names of DRA-related components differ from those in 26.2.0. Use the officially released features.
2. In 26.3.0, Ascend Docker Runtime automatically mounts `/usr/local/Ascend/driver/version.info` and `/etc/ascend_install.info`. If a file does not exist, the mounting is skipped.
3. In 26.3.0, when instance scale-in is triggered, Infer Operator no longer scales in by instance ID; it preferentially scales in faulty instances and instances that are not scheduled successfully.
4. In 26.3.0, Ascend for Volcano enables backoff scheduling by default. When resources are insufficient, jobs are started with resources that have lower network bandwidth. If you do not want to lower the network bandwidth requirement of a job, configure the job to disallow backoff scheduling.

### Service Interface Changes

- ClusterD adds a silent fault configuration API, which is enabled by default and identifies and reports silent faults based on the first error-reporting node of a service fault.
- Ascend for Volcano supports network-affinity backoff scheduling. A global backoff scheduling switch and backoff period configuration are added to the Ascend for Volcano startup parameters.
- Ascend for Volcano supports network-affinity backoff scheduling. A job-level backoff scheduling switch and backoff period configuration are added to the job configuration.
- Ascend for Volcano supports backoff scheduling for sub-health faults. A job-level backoff period configuration for sub-health faults is added to the job configuration.
- Ascend Docker Runtime adds two default mount files: `/usr/local/Ascend/driver/version.info` and `/etc/ascend_install.info`.
- Ascend Docker Runtime supports configuring the path to which default mount files are mapped in the container. Default mount files are no longer required to have the same path on the host and in the container.
- NPU-Exporter adds the utilization metrics of instances virtualized by vCANN-RT.
- The Ascend DRA device-side binary is renamed from `ascend-dra` to `npu-kubelet-plugin`, the container name is changed to `npu-kubelet-plugin`, and the default log file is changed to `/var/log/mindx-dl/ascend-dra/npu-kubelet-plugin.log`.
- For other compatibility issues, see [MindCluster Component Compatibility Issue Announcement](https://gitcode.com/Ascend/mind-cluster/issues/588).

### Fixed Issues

- In earlier versions, the recovery detection period for fault code 81078603 was 5 minutes. In this release, it is optimized to a short-period fast detection mechanism with a backoff mechanism, which can detect recovery events and clear faults more quickly.
- In MindCluster 26.1.0 and earlier versions, when operator re-execution was enabled for <term>Atlas A3 products</term>, process-level rescheduling could fail in linkdown fault scenarios. This issue has been fixed in this release. For details, see the [PR 4253](https://gitcode.com/Ascend/mind-cluster/pull/4253).

### Known Issues

After multiple rescheduling recoveries, the process-level rescheduling feature is subject to a gloo segmentation fault in the native PyTorch component, with a probability of approximately 0.00125. For details, see [issue 188266](https://github.com/pytorch/pytorch/issues/188266). You can configure job/Pod-level rescheduling as a fallback measure.

## Upgrade Impact

### Impact of the Upgrade Process on the Current System

None

### Impact on the Current System After the Upgrade

- When upgrading the Infer Operator component from a version earlier than 26.1.0 to 26.1.0 or later, you need to delete the log directory and recreate it with `root` permissions, or change the permissions of the log directory and log files to `root`.
- When upgrading the Ascend Device Plugin component from a version earlier than 26.1.1 to 26.2.0 or later, delete the `linkdownTimeout` startup parameter.
- After the ascend-for-volcano component is upgraded from a version earlier than 26.3.0 to 26.3.0 or later, sub-health resources are not allowed to be scheduled within 10s by default. In a scenario without redundancy, job scheduling may be delayed by 10s. In a Pod-level rescheduling scenario, rescheduling may be downgraded to job-level rescheduling.
- When Ascend DRA is upgraded from a version earlier than 26.3.0 to 26.3.0 or later, the device-side binary name, container name, and default log file change. Scripts that depend on the old binary name, `kubectl logs -c plugin`, or the old log path must be adjusted accordingly.

## Document Reference

|Document|Description|Release Notes|
|--|--|--|
| [*MindCluster Cluster Scheduling User Guide*](./scheduling/01_introduction/00_overview.md) | Provides component descriptions, feature principles, and usage references for cluster scheduling, including installation and deployment of each component, integration and adaptation examples, API references, and principle introductions for some scheduling solutions. | Adds guidance for features such as resumable training (triggered by DPU faults or sub-health) and PD instance heterogeneity, and restructures the resumable training chapter. For details about other changes, see the [*MindCluster Cluster Scheduling User Guide*](./scheduling/01_introduction/00_overview.md). |
| [*MindCluster Fault Diagnosis User Guide*](./faultdiag/ascend-faultdiag/01_introduction/01_overview.md) | Provides usage guidance for log collection, log parsing and dumping, fault diagnosis, and other functions. | Adds content about optical link fault diagnosis for Ascend 950PR&950DT products. For details about other changes, see the [*MindCluster Fault Diagnosis User Guide*](./faultdiag/ascend-faultdiag/01_introduction/01_overview.md). |

## Virus Scan Results

The virus scan passed.

## Fixed Vulnerabilities List

None

## Change History

|Document Version|Release Date|Change Description|
|--|--|--|
| 01 | 2026-11-05 | First official release. |
