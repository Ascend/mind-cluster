# Feature Description<a name="ZH-CN_TOPIC_0000002511426281vcann"></a>

The vCANN-RT-based virtual instance feature mounts the NPU (Ascend AI Processor) configured on the physical machine into containers by providing a soft partitioning configuration file to vCANN-RT.

This feature offers the following advantages:

- **Lower usage threshold and cost**: Multiple users can request NPU resources on demand and share the computing power of a single NPU card.
- **Finer-grained computing power allocation**: The computing power soft partitioning solution is based on time-division multiplexing, enabling finer-grained computing power allocation.

## Principle Introduction<a name="section154002962818vcann"></a>

Ascend NPU hardware resources mainly include AICore (used for AI model computation), AICPU, and memory. The core principle of the vCANN-RT-based virtual instance feature is to allocate resources on demand through vCANN-RT by means of a soft partitioning configuration file according to the resource requirements specified by the user. For example, when a user needs only 50% of the AICore computing power and 2 GB of high-bandwidth memory, the system creates an `npu_info` configuration file and obtains the above resources from the NPU through vCANN-RT for use by the container. The vCANN-RT-based virtual instance solution is shown in [Figure 1](#fig987114711574vcann).

**Figure 1** vCANN-RT-based virtual instance solution<a name="fig987114711574vcann"></a>

![Architecture of the vCANN-RT-based virtual instance solution: the physical machine generates a soft partitioning configuration file and then allocates the NPU to multiple containers in proportion](../../../../figures/scheduling/virtual_instance_vcann.PNG "virtual_instance_vcann")

## Supported Products<a name="section17326115542216vcann"></a>

**Table 1** Supported products

<a name="table32786155236vcann"></a>
<table>
<thead align="left">
<tr>
<th class="cellrowborder" align="center" valign="center" width="30%"><p>Product Series</p></th>
<th class="cellrowborder" align="center" valign="center" width="40%"><p>Supported Scenario</p></th>
<th class="cellrowborder" align="center" valign="center" width="15%"><p>Virtualization Mode</p></th>
<th class="cellrowborder" align="center" valign="center" width="15%"><p>Supported</p></th>
</tr>
</thead>
<tbody align="left">
<tr>
<td class="cellrowborder" valign="top" width="30%"><term>Atlas A2 products</term></td>
<td class="cellrowborder" rowspan="3" valign="center" width="40%"><p>Generate a soft partitioning configuration file on the physical machine, and mount the NPU and configuration file to the container</p></td>
<td class="cellrowborder" rowspan="3" align="center" valign="center" width="15%"><p>Soft partitioning virtualization</p></td>
<td class="cellrowborder" rowspan="3" align="center" valign="center" width="10%"><p>Yes</p></td>
</tr>
<tr>
<td class="cellrowborder" valign="top" width="30%"><term>Atlas A3 products</term></td>
</tr>
<tr>
<td class="cellrowborder" valign="top" width="30%"><term>Ascend 950PR&950DT products</term></td>
</tr>
</tbody>
</table>

## Usage Instructions<a name="section1296713336303vcann"></a>

- Soft partitioning virtualization is implemented based on [vCANN-RT](https://gitcode.com/openeuler/ubs-virt/blob/master/ubs-virt-enpu/vcann-rt/README.md)
by repeatedly mounting the NPU to multiple containers. The CANN inside each container uses NPU resources according to the configured ratio.
- To use the soft partitioning virtualization feature, see [Soft Partitioning Scheduling (Inference)](./01_soft_allocation_scheduling_inference.md).

>[!NOTE]
>If [vCANN-RT](https://gitcode.com/openeuler/ubs-virt/blob/master/ubs-virt-enpu/vcann-rt/README.md) is not compiled and deployed as required, the soft partitioning virtualization feature will not work properly.

## Usage Constraints<a name="section911013420264vcann"></a>

- The soft partitioning virtualization feature supports inference jobs only.
- In the soft partitioning virtualization scenario, concurrent submission is not supported; only serial submission is supported. You must wait until the previous job has been fully brought up before submitting a new soft partitioning job.
- In the soft partitioning virtualization scenario, a container can mount only one NPU.
- The data corresponding to requests in the job YAML indicates the requested AICore percentage of the NPU, not the actual number of NPUs.
<!-- npu="A3" id1 -->
- When <term>Atlas A3 products</term>use the soft partitioning virtualization feature, single-die passthrough mode must be enabled. That is, add `-useSingleDieMode=true` to the YAML of Ascend Device Plugin.
<!-- end id1 -->
- After a physical NPU is virtualized through soft partitioning, the physical NPU can only be mounted to containers and cannot be passed through to virtual machines.
- In the soft partitioning virtualization scenario, if all containers mount the same physical NPU, the physical NPU must use the same soft partitioning policy.
- Due to hardware device limitations (see [Usage Constraints](https://www.hiascend.com/document/detail/en/CANNCommunityEdition/920/others/acldevg/docs/en/app-dev/c/constraints.md)), it is recommended that the maximum number of vCANN-RT partitions not exceed the maximum number of user processes supported by a single device.
