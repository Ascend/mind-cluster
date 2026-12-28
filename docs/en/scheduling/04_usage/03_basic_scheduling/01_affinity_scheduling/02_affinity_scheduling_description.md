# Affinity Scheduling Description<a name="ZH-CN_TOPIC_0000002511426833"></a>

Affinity scheduling refers to maximizing the computing power of Ascend AI processors by reducing resource fragmentation and reducing network congestion.

- Reduce resource fragmentation

    After task deployment, concentrate the remaining Ascend AI processors as much as possible in units with smoother network connectivity (such as nodes, SuperPoDs, or nodes under the same switch); avoid scenarios where the total number of Ascend AI processors is sufficient, but tasks cannot be scheduled due to resource fragmentation.

- Reduce network congestion

There are multiple network connection modes between Ascend AI processors. The interconnection modes of Ascend AI processors vary across different products; they also differ depending on the networking between products; and the network bandwidth varies significantly among different connection modes. Selecting different scheduling strategies based on the interconnection modes of Ascend AI processors can reduce network congestion.

## Affinity Scheduling Based on Ascend AI Processors<a name="section926413474357"></a>

Within a hardware product, there are three chip link modes. Their scheduling priorities are: first, schedule tasks to Ascend AI processors within the same inference card or training card; second, schedule to Ascend AI processors interconnected via HCCS; finally, schedule to Ascend AI processors interconnected via PCIe.

> [!NOTE]
> HCCS (Huawei Cache Coherence System) is the hardware form factor of HCCL (Huawei Collective Communication Library). HCCL provides high-performance collective communication functions between servers in deep learning training scenarios.

**Figure 1** Ascend AI processor interconnection modes<a name="fig19751440101616"></a>

![](../../../../figures/scheduling/ascend-ai-processor-interconnection-modes.png)

Different hardware products may contain one or more of these three interconnection modes. The specific scheduling policies are as follows:

**Table 1** **Affinity scheduling based on Ascend AI processors**

|Hardware Form Factor|Ascend AI processor Interconnection Method|Reduce Network Congestion|Reduce Resource Fragmentation|
|--|--|--|--|
|<term>Atlas training products</term>|4 Ascend AI processors interconnected via HCCS; Ascend AI processors between HCCS rings interconnected via PCIe.|Jobs requesting 4 or fewer Ascend AI processors are scheduled onto the same HCCS ring.|If two resources have the same network conditions, the resource that results in less fragmentation after scheduling is selected.|
|<p>Atlas 200T A2 Box16</p><p>Atlas 200I A2 Box16</p>|8 Ascend AI processors interconnected via HCCS; Ascend AI processors between HCCS rings interconnected via PCIe.|<ul><li>Jobs requesting 8 or fewer Ascend AI processors are scheduled onto the same HCCS ring.</li><li>Jobs requesting more than 8 Ascend AI processors are scheduled evenly across two rings</li></ul>|If two resources have the same network conditions, the resource that results in less fragmentation after scheduling is selected.|
|<p>Atlas 900 A3 SuperPoD</p><p>A200T A3 Box8</p><p>Atlas 800I A3</p><p>Atlas 800T A3</p>|2 Ascend AI processors interconnected via SIO, forming 8 HiAM modules; each HiAM module is interconnected via HCCS.|When the number of requested Ascend AI processors is even, they must be scheduled onto the same HiAM module.|-|
|Atlas 800 inference server (model 3000) (with Atlas 300I inference card inserted)|4 Ascend AI processors interconnected within each inference card; inference cards are not interconnected with each other.|When the number of requested Ascend AI processors is less than 4 and scheduling by inference card is configured, the job will definitely be scheduled onto a single inference card.|If two resources have the same network conditions, the resource that results in less fragmentation after scheduling is selected.|
|Atlas 800 inference server (model 3000) (with Atlas 300I Duo inference card inserted)|2 Ascend AI processors interconnected via HCCS within each inference card; inference cards are interconnected via PCIe.|<p>For distributed inference scheduling, the job must be scheduled onto a full Atlas 300I Duo inference card.</p><p>If the number of Ascend AI processors required by the job is odd, the portion using a single Ascend AI processor will be preferentially scheduled to an Atlas 300I Duo inference card that has exactly 1 remaining Ascend AI processor.</p>|If two resources have the same network conditions, the resource that results in less fragmentation after scheduling is selected.|
|Server (with Atlas 350 accelerator card inserted) (4P mesh 8/16 processors)|Each Atlas 350 accelerator card contains 1 Ascend AI processor; every 4 Atlas 350 accelerator cards form a FullMesh interconnection via mezzanine boards.|<p>For single-node/distributed job scheduling, the job must be scheduled onto one or more 4P groups within a full Atlas 350 accelerator card.</p><p>If the number of Ascend AI processors required by the job is odd, the portion using a single Ascend AI processor will be preferentially scheduled to an Atlas 350 accelerator card that has exactly 1 remaining Ascend AI processor.</p>|If two resources have the same network conditions, the resource that results in less fragmentation after scheduling is selected.|
|<p>Atlas 650E</p><p>Atlas 650</p>|Within each server, 8 Ascend AI processors form an 8P mesh via UBC; servers are interconnected via PCIe. |<p>For single-node job scheduling, the job must be scheduled to a certain server.</p><p>If the number of Ascend AI processors required by the job is odd, the part using a single Ascend AI processor will preferentially be scheduled to the server with 1 remaining Ascend AI processor.</p>|If the network conditions of two resources are the same, choose the resource that produces less resource fragmentation after scheduling.|
|<p>Atlas 850E SuperPoD (Air-Cooled)</p><p>Atlas 850 SuperPoD (Air-Cooled)</p>|Within each server, 8 Ascend AI processors are interconnected via HCCS to form a fully connected mesh; servers are interconnected via 5808 switches, each switch connects at most 16 servers, up to 128 Ascend AI processors.|<p>For single-node jobs, the number of Ascend AI processors that can be requested is 1-8, and the entire node should be filled first; for distributed jobs, each node is fixed at 8 Ascend AI processors.</p>|If the network conditions of two resources are the same, choose the resource that produces less resource fragmentation after scheduling (priority order: prioritize filling nodes, prioritize remaining reserved nodes, prioritize filling the SuperPoD).|
|Atlas 950 SuperPoD (Liquid-Cooled)|Within each Atlas 950 SuperPoD (Liquid-Cooled), 8 Ascend AI processors are interconnected via HCCS to form a fully connected mesh, constituting the X-axis in a 1D-FullMesh. Within a rack, 8 OSs with a total of 64 Ascend AI processors achieve 2D full interconnection via LRS, constituting the Y-axis in a 2D-FullMesh. Between racks, LRS outputs UB x128 IO for Z-axis connection, forming the Z-axis in a 3D-FullMesh. |<p>For single-node jobs, the number of Ascend AI processors that can be requested is 1-8, and the entire node should be filled first; for distributed jobs, each node is fixed at 8 Ascend AI processors.</p>|If the network conditions of two resources are the same, choose the resource that produces less resource fragmentation after scheduling (priority order: prioritize filling nodes, prioritize remaining reserved nodes, prioritize filling the SuperPoD).|
|Atlas 950 SuperPoD Flex (Liquid-Cooled)|Within each Atlas 950 SuperPoD Flex (Liquid-Cooled), a single node has 16 Ascend AI processors in total, and every 8 Ascend AI processors form an 8P mesh via UBC (2 8P meshes per node). 8P meshes and servers are interconnected via 5808 switches.|<p>For single-node jobs, the number of Ascend AI processors that can be requested is determined by `huawei.com/schedule.mode`: 1-16 when it is `soft` (default), and only 1-8 and 16 when it is `hard`.</p><p>For distributed jobs: when `huawei.com/schedule_policy` is set to `chip8-node16-sp`, each node requests a fixed number of 16 Ascend AI processors; when `huawei.com/schedule_policy` is not configured, chip affinity scheduling is used by default, and the job can be scheduled as long as the number of processors is sufficient when `huawei.com/schedule.mode` is `soft` (default), while only 1-8 and 16 Ascend AI processors can be requested when it is `hard`.</p>|If two resources have the same network conditions, the resource that results in less fragmentation after scheduling is selected.|

>[!NOTE]
>For job YAML scheduling policy configuration examples, see [Selecting a YAML Example](../03_full_npu_scheduling.md#selecting-a-yaml-example) in "Full-NPU Scheduling".

## Node-Based Affinity Scheduling<a name="section1144182323712"></a>

Nodes are connected through RoCE networks or UnifiedBus devices + RoCE networks. When scheduling tasks, the UnifiedBus device network is used preferentially. The RoCE network adopts a Spine-Leaf network architecture, prioritizing network traffic control within the Leaf layer. When the Spine layer must be used, traffic is evenly distributed across all Spine layers.

- Products using RoCE connections: Atlas 800T A2, Atlas 800I A2, A200I A2 Box, Atlas 200T A2 Box16, Atlas 200I A2 Box16, Atlas 800 training server (model 9000), and Atlas 800 training server (model 9010)
- Products using single-layer RoCE connections: Atlas 800I A2, and A200I A2
- Products using UnifiedBus + RoCE connections: Atlas 900 A3 SuperPoD, Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled), Atlas 950 SuperPoD (Liquid-Cooled), and Atlas 950 SuperPoD Flex (Liquid-Cooled)

**Figure 2** Inter-node network<a name="fig1728811518184"></a>

![](../../../../figures/scheduling/inter-node-network.png)

**Table 2** **Inter-node affinity scheduling**

|Interconnection Mode|Ascend AI Processor Interconnection Mode|Scheduling Mode|Reduce Network Congestion|Reduce Networking Costs|Reduce Resource Fragmentation|
|--|--|--|--|--|--|
|RoCE-connected dual-layer interconnection|Global dual-layer interconnection via Spine-Leaf|Switch affinity scheduling 1.0|<ul><li>Prioritize node resources under one Leaf.</li><li>When using cross-Leaf resources, ensure even distribution of upstream traffic to each Spine.</li><li>Among multiple tasks under one Leaf, at most one task can use Spine traffic; other tasks are small tasks within the Leaf.</li></ul>|-|If the network conditions of two resources are the same, select the resource that produces less resource fragmentation after scheduling.|
|RoCE-connected dual-layer interconnection|Global dual-layer interconnection via Spine-Leaf|Switch affinity scheduling 2.0|<ul><li>Prioritize node resources under one Leaf.</li><li>When using cross-Leaf resources, ensure even distribution of upstream traffic to each Spine.</li><li>Allow multiple tasks under a specific number of Leaves to use Spine traffic.</li><li>Among multiple tasks under one Leaf, at most one task can use Spine traffic; other tasks are small tasks within the Leaf.</li></ul>|-|If the network conditions of two resources are the same, select the resource that produces less resource fragmentation after scheduling.|
|RoCE-connected single-layer connection|Single-layer connection via Leaf|Single-layer switch affinity scheduling|-|A single-layer network can meet parameter plane interconnection requirements, greatly reducing networking costs.|If the network conditions of two resources are the same, select the resource that produces less resource fragmentation after scheduling.|
|UnifiedBus + RoCE|Global interconnection via Spine-Leaf, forming multiple SuperPoDs through the UnifiedBus network|Logical SuperPoD affinity scheduling|Based on the task partitioning strategy, obtain network affinity units with high network communication requirements. Ensure that each network affinity unit is distributed under one UnifiedBus network.|-|If the network conditions of two resources are the same, select the resource that produces less resource fragmentation after scheduling.|

<!-- npu="950,A3" id5 -->
## Affinity Scheduling Constraints<a name="section_affinity_scheduling_constraints"></a>

When the SuperPoD scheduling policy (the `huawei.com/schedule_policy` value ends with `-sp`) or the multi-level scheduling policy (`multilevel`) is used, the job configuration must also meet the following constraints:

- All Pods in the same PodGroup must be configured with the same scheduling constraints, and no difference is allowed. The scheduling constraints include the scheduling policy `huawei.com/schedule_policy`, the logical SuperPoD size `sp-block`, the logical rack size `ra-block`, and the hierarchical topology constraint `huawei.com/affinity-config` for multi-level scheduling. If the scheduling constraints of Pods are inconsistent, the job cannot be scheduled according to the configured SuperPoD or multi-level topology.
- The minimum number of job replicas for scheduling (`huawei.com/schedule_minAvailable`) must be equal to the number of job replicas. The SuperPoD scheduling policy and the multi-level scheduling policy plan the topology based on the complete number of job replicas. If the minimum number of replicas is less than the number of job replicas, some Pods may have been scheduled according to the topology while subsequent Pods no longer meet the affinity constraints.
<!-- end id5 -->

<!-- npu="950,A3" id1 -->
## Automatic Affinity Downgrade<a name="section_affinity_auto_downgrade"></a>

SuperPoD jobs divide logical SuperPoDs by `sp-block` and `ra-block` (for details, see [Logical SuperPoD Affinity Scheduling](./04_node_based_affinity.md#logical-superpod-affinity-scheduling)), and multi-level scheduling jobs declare hierarchical topology constraints through `huawei.com/affinity-config`. When cluster resources are fragmented or nodes are faulty and not yet recovered, a job may remain pending for a long time because it cannot be scheduled according to the original topology constraints. After automatic affinity downgrade is enabled, Volcano automatically relaxes the constraints level by level when the job continuously cannot be scheduled according to the original constraints, so that the job can be scheduled with finer-grained resources and does not wait indefinitely.

> [!NOTE]
>
> Downgrade relaxes only the topology constraints between nodes or between levels. It does not change the affinity of Ascend AI processors within a node, nor does it modify the `sp-block`, `ra-block`, or `affinity-config` configured in the job YAML. Communication performance of the job may decrease after downgrade. Enable this feature with caution for topology-sensitive jobs.

**Supported Product Forms and Scheduling Policies<a name="section_downgrade_products"></a>**

| Product Form |Scheduling Policy|Downgrade Constraint Field|
|--|--|--|
| Atlas 900 A3 SuperPoD, Atlas 9000 A3 SuperPoD |`chip2-node16-sp`, `chip2-node8-sp`|`sp-block`|
| Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled) |`chip8-node8-sp`|`sp-block`|
| Atlas 950 SuperPoD Flex (Liquid-Cooled) |`chip8-node16-sp`|`sp-block`|
| Atlas 950 SuperPoD (Liquid-Cooled) |`chip8-node8-ra64-sp`|`ra-block`, `sp-block`|
| Multi-level scheduling |`multilevel`|Hierarchical `affinity-config`|

**General Downgrade Rules<a name="section_downgrade_rules"></a>**

- For each consecutive downgrade window (`huawei.com/scheduler.downgrade.timeout`, see the Volcano startup parameters) during which the job cannot be scheduled, the job affinity downgrade level increases by 1.
- The downgrade level is determined by the pending duration of all Pods of each job. Volcano does not lower the level continuously within the same scheduling session.
- After the job is scheduled for the first time according to the downgraded constraints, the current level is fixed and is not lowered further. Only Job-level re-scheduling (all jobs within the current scheduling scope become pending again) resets the level to the original configuration and re-derives it based on the accumulated waiting duration.
- After all Pods of the job are scheduled, the downgrade level is retained. When some Pods of the job become pending again later, the unscheduled Pods inherit the level already in effect and are not downgraded further.

**Usage Constraints<a name="section_downgrade_constraints"></a>**

- This feature is supported only in MindCluster 26.3.0 and later versions.
- It takes effect only for jobs that use a SuperPoD scheduling policy (`huawei.com/schedule_policy` set to `chip2-node16-sp`, `chip2-node8-sp`, `chip8-node8-sp`, or `chip8-node8-ra64-sp`) or the multi-level scheduling policy (`multilevel`). Other scheduling policies are not downgraded even if a downgrade window is configured.
- The downgrade feature is enabled by default. You can configure the downgrade window and disable the downgrade switch through the Volcano startup parameter or the job annotation `huawei.com/scheduler.downgrade.timeout`. The job-level configuration takes precedence over the global configuration. After it is enabled, it is compatible with job-level re-scheduling, Pod-level re-scheduling, and process-level recovery.
- The minimum number of job replicas for scheduling (`huawei.com/schedule_minAvailable`) must be equal to the number of job replicas. For details, see [Affinity Scheduling Constraints](#section_affinity_scheduling_constraints).

**Configuring the Downgrade Window<a name="section_downgrade_config"></a>**

The downgrade window can be configured globally or at the job level, both using `huawei.com/scheduler.downgrade.timeout`. The value range is `[1, 86400]` (unit: seconds) or `-1`. For details about the values, see [huawei.com/scheduler.downgrade.timeout](../../../06_api/01_volcano.md#row_scheduler_downgrade_pod).

- Global configuration: Configure it through the Volcano startup parameter to take effect for all jobs. The default value is 120 seconds. When it is set to `-1`, the global downgrade switch is disabled. For the configuration method, see [Installing Volcano](../../../05_developer_guide/00_installation_deployment/00_manual_installation/05_volcano.md#installing-volcano).
- Job-level configuration: Add the following annotation to the `metadata.annotations` of the job PodGroup or Pod to take effect for the job. When a job-level configuration exists, the global configuration is ignored.

```yaml
metadata:
  annotations:
    huawei.com/scheduler.downgrade.timeout: "60"   # The job-level downgrade window is 60 seconds. When set to -1, the downgrade switch for the job is disabled.
```

**Viewing Downgrade Results<a name="section_downgrade_observe"></a>**

After the downgrade takes effect, Volcano writes the following read-only annotations to successfully scheduled Pods. Users cannot modify them:

- `huawei.com/scheduler.downgrade.timestamp`: Time when the downgrade takes effect, as a Unix timestamp in seconds.
- `huawei.com/scheduler.downgrade.effected-config`: Downgrade constraint currently in effect, represented by the JSON serialized from the scheduling policy. For details about the values, see the description of each policy below.

Different Pods of the same job may record different downgrade levels. To determine the level currently in effect for a job, use the latest `huawei.com/scheduler.downgrade.timestamp` among all Pods of the job and the corresponding `huawei.com/scheduler.downgrade.effected-config`.

<!-- npu="950,A3" id2 -->
### Automatic SuperPoD Affinity Downgrade (sp-block)<a name="section_sp_block_downgrade"></a>

Applies to A3 SuperPoDs, Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled), and Atlas 950 SuperPoD Flex (Liquid-Cooled) (`chip2-node16-sp`, `chip2-node8-sp`, `chip8-node8-sp`, and `chip8-node16-sp` policies). The downgrade constrains only `sp-block`, halving it level by level. The halved `sp-block` must be a whole number of nodes (that is, an integer multiple of the number of Ascend AI processors in a node); otherwise, it directly goes to the single-node bottom line. The downgrade bottom line is the number of Ascend AI processors in a single node. After the bottom line is reached, no further downgrade is performed. If resources are still insufficient, the job continues to wait.

**Table 3** Example of automatic SuperPoD affinity downgrade levels (16 Ascend AI processors per node, original `sp-block` of 4 nodes, for example, Atlas 950 SuperPoD Flex (Liquid-Cooled))

<a name="table_a3_downgrade_level"></a>

|Level|Accumulated Waiting Duration|Effective `sp-block` (Number of Ascend AI Processors)|Number of Nodes in the Logical SuperPoD|
|--|--|--|--|
|Level 0 (original)|Less than 1 downgrade window|64|4|
|Level 1|1 downgrade window reached|32|2|
|Level 2|2 downgrade windows reached|16|1|

The value of `huawei.com/scheduler.downgrade.effected-config` is similar to `{"sp-block":16}`, where the number is the number of Ascend AI processors corresponding to the effective `sp-block`. For example, `{"sp-block":16}` indicates that the level has been lowered to the single-node bottom line.
<!-- end id2 -->

<!-- npu="950" id3 -->
### Automatic Logical Rack Affinity Downgrade (ra-block, sp-block)<a name="section_ra64_sp_downgrade"></a>

Applies to Atlas 950 SuperPoD (Liquid-Cooled) (the `chip8-node8-ra64-sp` policy). The downgrade is performed in two phases: `ra-block` is lowered first, halved level by level until a whole node (the number of nodes in a rack) is reached; after `ra-block` reaches a whole node, `sp-block` is lowered level by level until the single-node bottom line.

The value of `huawei.com/scheduler.downgrade.effected-config` is similar to `{"sp-block":16,"ra-block":8}`, where the numbers are the NPU quantities corresponding to the effective sp-block and ra-block.
<!-- end id3 -->

<!-- npu="A3" id4 -->
### Automatic Multi-Level Scheduling Affinity Downgrade<a name="section_multi_level_downgrade"></a>

Multi-level scheduling jobs declare hierarchical topology constraints through `huawei.com/affinity-config` (for example, `level1=2,level2=4`). After automatic affinity downgrade is enabled, when the job continuously cannot be scheduled according to the original hierarchy, the constraints are relaxed level by level in the order of `level1`, `level2`, ... from low to high (from fine to coarse), until all hierarchical constraints disappear (equivalent to full-NPU scheduling).

- Every downgrade window (`huawei.com/scheduler.downgrade.timeout`), the `ReqNode` of the current level to be downgraded is halved level by level. After the `ReqNode` of a level is reduced to 1 (the constraint disappears), the downgrade of the next higher level starts, and so on.
- If halving breaks the relationship that "the upper-level ReqNode is an integer multiple of the lower-level `ReqNode`", that level is directly reduced to 1.
- After the `ReqNode` of all intermediate levels is 1, the hierarchical constraints completely become invalid, and the scheduling degrades to full-NPU scheduling.

The value of `huawei.com/scheduler.downgrade.effected-config` is a JSON object, where the key is the level name and the value is the effective ReqNode, for example, `{"level1":1,"level2":2}`.
<!-- end id4 -->

<!-- end id1 -->
