# Affinity Based on Ascend AI Processors<a name="ZH-CN_TOPIC_0000002511426813"></a>

## Affinity Rules<a name="ZH-CN_TOPIC_0000002479386908"></a>

<!-- npu="910" id1 -->
### Atlas Training Products<a name="ZH-CN_TOPIC_0000002511346851"></a>

The Ascend AI processor in the <term>Atlas training products</term> is a high-performance AI processor developed by Huawei. The internal processors are connected via HCCS (for example, A0 to A3 form one HCCS).

Each device has two HCCS rings with a total of eight Ascend AI processors (A0 to A7). Each HCCS contains four Ascend AI processors. Ascend AI processors within the same HCCS can exchange data, while Ascend AI processors in different HCCS rings cannot communicate. The Ascend AI processors allocated to the same Pod (if less than or equal to four) must be within the same HCCS ring; otherwise, the job will fail. The interconnection topology of <term>Atlas training products</term> is shown in [Figure 1](#fig17063331201), where K0 to K3 are Kunpeng processors.

**Figure 1** Interconnection topology of <term>Atlas training products</term><a name="fig17063331201"></a>

![](../../../../figures/scheduling/Atlas-train.png)

> [!NOTE]
> The Atlas 800T A2 and the Atlas 900 A2 PoD do not support affinity scheduling of Ascend AI processors.
<!-- end id1 -->

<!-- npu="910b" id2 -->
### Atlas 200T A2 Box16/Atlas 200I A2 Box16<a name="ZH-CN_TOPIC_0000002479386922"></a>

The Ascend AI processors in the Atlas 200T A2 Box16 and Atlas 200I A2 Box16 are high-performance AI processors developed by Huawei, and the internal AI processors are interconnected via HCCS. Each Atlas 200T A2 Box16 or Atlas 200I A2 Box16 has two HCCS rings with a total of 16 Ascend AI processors. Each HCCS ring has 8 Ascend AI processors. Data exchange can be performed within the same HCCS ring, but communication between different HCCS rings is not possible. That is, the Ascend AI processors allocated to a job (if less than or equal to 8) must be within the same HCCS ring; otherwise, the job will fail to run. The interconnection topology diagram of the Atlas 200T A2 Box16 and Atlas 200I A2 Box16 is shown in [Figure 2](#fig1920102817143).

**Figure 2** Interconnection topology of Atlas 200T/200I A2 Box16<a name="fig1920102817143"></a>

![](../../../../figures/scheduling/interconnection-topology-of-atlas-200t-200i-a2-box16-heterogeneous-subrack.png)
<!-- end id2 -->

<!-- npu="A3" id3 -->
### Atlas 900 A3 SuperPoD<a name="ZH-CN_TOPIC_0000002511346847"></a>

The Atlas 900 A3 SuperPoD is a high-performance AI computing cluster developed by Huawei, consisting of multiple compute nodes. On each compute node, two Ascend AI processors are interconnected via SIO to form a HiAM module. For example, Ascend AI processor 0 and processor 1 form a HiAM module; each compute node contains eight HiAM modules. HiAM modules are interconnected using HCCS-L1 connections, while compute nodes are interconnected using HCCS-L2 connections. SuperPoDs of various specifications can be expanded through L1 port cascading and L2 switch interconnection.

Jobs can request 1, 2, 4, 6, 8, 10, 12, 14, or 16 Ascend AI processors. The requested Ascend AI processors must preferentially occupy entire compute nodes. When the number of requested Ascend AI processors is even, they must occupy entire HiAM modules. For example, if a job requests two Ascend AI processors, and the remaining Ascend AI processor IDs on the compute node are 0, 2, 3, and 4, the job can only use Ascend AI processors 2 and 3 because only processors 2 and 3 belong to the same HiAM module. Distributed jobs can request 2, 4, 6, 8, 10, 12, 14, or 16 Ascend AI processors. If the job is a logical SuperPoD affinity job, meaning the `sp-block` field in the job YAML is configured with a logical SuperPoD size, the number of requested Ascend AI processors can only be 16.

**UnifiedBus Device Node Network Description<a name="section151785619495"></a>**

- Compute nodes within the same logical SuperPoD communicate using the HCCS network, while compute nodes in different logical SuperPoDs communicate using the RoCE network. When the number of logical SuperPoDs for a job (number of job logical SuperPoDs = total job chip count/`sp-block`) is greater than 1, ensure the RoCE network connectivity between compute nodes.
- For example, if the number of chips in a compute node is 16, the total number of chips for the job is 64, and `sp-block` is 32, then this job will be divided into 2 logical SuperPoDs. That is, Pod (rank=0) and Pod (rank=1) will be divided into one logical SuperPoD, while Pod (rank=2) and Pod (rank=3) will be divided into another logical SuperPoD.
- In this case, Pod (rank=0) and Pod (rank=1) communicate using the HCCS network, and Pod (rank=2) and Pod (rank=3) also communicate using the HCCS network. However, Pod (rank=0/1) and Pod (rank=2/3) communicate using the RoCE network.

**Figure 3** UnifiedBus device network<a name="fig1054553210321"></a>

![](../../../../figures/scheduling/unifiedbus-device-network.png)
<!-- end id3 -->

<!-- npu="A3" id4 -->
### A200T A3 Box8/Atlas 800I A3/Atlas 800T A3<a name="ZH-CN_TOPIC_0000002479386928"></a>

The intra-node affinity of the A200T A3 Box8, Atlas 800I A3, and Atlas 800T A3 is basically the same as that of the Atlas 900 A3 SuperPoD.

The Ascend AI processors in the A200T A3 Box8, Atlas 800I A3, and Atlas 800T A3 are high-performance AI processors developed by Huawei. Internally, every two Ascend AI processors are interconnected via SIO to form a HiAM module. For example, Ascend AI processors 0 and 1 form a HiAM module. Each A200T A3 Box8, Atlas 800I A3, and Atlas 800T A3 contains eight HiAM modules. The HiAM modules are interconnected using HCCS.

The number of Ascend AI processors that a job can request is 1, 2, 4, 6, 8, 10, 12, 14, or 16. The requested Ascend AI processors must preferentially occupy the entire node. When the number of requested Ascend AI processors is even, the entire HiAM module must be occupied. For example, if a job requests two Ascend AI processors and the remaining Ascend AI processor numbers on the node are 0, 2, 3, and 4, the job can only use Ascend AI processors 2 and 3 because only processors 2 and 3 are in the same HiAM module. The number of Ascend AI processors that a distributed job can request is 2, 4, 6, 8, 10, 12, 14, or 16.
<!-- end id4 -->

<!-- npu="950" id5 -->
### Atlas 850E SuperPoD (Air-Cooled)/Atlas 850 SuperPoD (Air-Cooled)<a name="ZH-CN_TOPIC_0000002479386928"></a>

The Ascend AI processor in the Atlas 850E SuperPoD (Air-Cooled) and Atlas 850 SuperPoD (Air-Cooled) is a high-performance AI processor developed by Huawei. Internally, it consists of two compute DIEs and two IO DIEs packaged into a single chip. Each SuperPoD contains eight Ascend AI processors. The Ascend AI processors are interconnected via HCCS to form a full-mesh connection. Servers are connected through 5808 switches, with each 5808 switch supporting a maximum of 16 SuperPoDs and a maximum of 128 Ascend AI processors. A two-layer 5808 switch network can support a 1K-scale SuperPoD, allowing flexible customization of the SuperPoD scale based on requirements.

The number of Ascend AI processors that a standalone job can request is 1 to 8. The requested Ascend AI processors must preferentially occupy the entire node. Distributed jobs only support full-NPU scheduling, that is, configured as 8. The scheduling priority is sorted from high to low based on communication efficiency, meaning that scheduling within the node is prioritized. If node resources are insufficient, scheduling is performed on Ascend AI processors within the SuperPoD.

### Atlas 950 SuperPoD (Liquid-Cooled)<a name="ZH-CN_TOPIC_0000002479386928"></a>

The Ascend AI processor of the Atlas 950 SuperPoD (Liquid-Cooled) is a high-performance AI processor developed by Huawei. Its interior consists of two compute DIEs and two IO DIEs packaged into a single chip. Each Atlas 950 SuperPoD (Liquid-Cooled) contains eight Ascend AI processors. The Ascend AI processors are interconnected via HCCS to form a full-mesh connection, constituting the X-axis in 1D-FullMesh. The rack of the Atlas 950 SuperPoD (Liquid-Cooled) contains eight OSs. Ascend AI processors at the same Y-axis position within the rack achieve cross-board interconnection through LRS, and the 64 Ascend AI processors across the eight OSs achieve 2D full interconnection, constituting the Y-axis in 2D-FullMesh. Between racks of the Atlas 950 SuperPoD (Liquid-Cooled), LRS outputs UB x128 IO for Z-axis connection, and multiple racks form a physical SuperPoD, creating direct full interconnection and constituting the Z-axis in 3D-FullMesh. Matching LLM traffic locality, the X-Y-Z axes provide progressively converged bandwidth.

**Figure 4** Atlas 950 SuperPoD (Liquid-Cooled) interconnection topology<a name="fig1920102817143"></a>

![](../../../../figures/scheduling/Atlas-950-SuperPoD.png)

A single-node job can request 1 to 8 Ascend AI processors, and the requested Ascend AI processors need to preferentially occupy an entire node. Distributed jobs only support full-NPU scheduling, that is, 8 Ascend AI processors are configured. The scheduling priority is sorted from high to low based on communication efficiency, that is, priority scheduling to the X-axis in 1D-FullMesh (within a node). If X-axis resources are insufficient, scheduling proceeds to the Y-axis in 2D-FullMesh (within a rack). If Y-axis resources are insufficient, scheduling proceeds to the Z-axis in 3D-FullMesh (within a SuperPoD).
<!-- end id5 -->

<!-- npu="310p" id6 -->
### Inference Server (with Atlas 300I Inference Card)<a name="ZH-CN_TOPIC_0000002511426841"></a>

The inference server (with Atlas 300I inference card) supports affinity scheduling. For example, an Atlas 800 inference server (model 3000) supports up to 8 Atlas 300I inference cards, and each Atlas 300I inference card has 4 Ascend AI processors. Users of the inference server (with Atlas 300I inference card) can specify the scheduling policy through the `npu-310-strategy` parameter when delivering a job YAML. Affinity scheduling can only be achieved when scheduling by inference card is specified.

The value description of the `npu-310-strategy` parameter is as follows:

- `card`: Schedule by inference card. The number of Ascend AI processors requested does not exceed 4, and the Ascend AI processors on the same Atlas 300I inference card are used.
- `chip:` Schedule by Ascend AI processor. The number of Ascend AI processors requested does not exceed the maximum number of processors that a single node hosts.

### Inference Server (with Atlas 300I Duo Inference Card) <a name="ZH-CN_TOPIC_0000002511426809"></a>

Inference servers (with Atlas 300I Duo inference cards) supports affinity scheduling. For example, an Atlas 800 inference server (model 3000) supports a maximum of 4 Atlas 300I Duo inference cards, and each Atlas 300I Duo inference card has 2 Ascend AI processors. When delivering a job YAML, users of inference servers (with Atlas 300I Duo inference cards) can first specify the use of Atlas 300I Duo inference cards through the `duo` parameter, then specify the scheduling mode through the `npu-310-strategy` parameter, and finally specify the scheduling policy through the `distributed` parameter. For details on each parameter, see [Table 1](#table65039365119).

**Table 1** Parameter description

<a name="table65039365119"></a>

|Parameter Name|Default Value|Value Description|
|--|--|--|
|duo|false|<ul><li>true: Use Atlas 300I Duo inference cards.</li><li>false: Do not use Atlas 300I Duo inference cards.</li></ul>|
|npu-310-strategy|chip|<ul><li>card: Schedule by inference card. The number of Ascend AI processors requested does not exceed 2, using Ascend AI processors on the same Atlas 300I Duo inference card.</li><li>chip: Schedule by Ascend AI processor. The number of Ascend AI processors requested does not exceed the maximum number of processors that a single node hosts.</li></ul>|
|distributed|false|<ul><li>true: Distributed inference scheduling policy. When using chip mode, jobs must be scheduled to an entire Atlas 300I Duo inference card. If the number of Ascend AI processors required by the job is odd, the portion using a single Ascend AI processor will be preferentially scheduled to an Atlas 300I Duo inference card with 1 remaining Ascend AI processor.</li><li>false: Non-distributed inference scheduling policy. When using chip mode, the number of Ascend AI processors requested does not exceed the maximum number of processors that a single node hosts.</li></ul>Regardless of whether it is distributed inference, the scheduling policy for card mode remains unchanged.|
<!-- end id6 -->

## General In-Node Affinity Scheduling Policy<a name="section_in_node_general_affinity_scheduling_strategy"></a>

The chip affinity scheduling policy is the default in-node chip affinity scheduling policy of Volcano for NPUs. When a job YAML does not have the `huawei.com/schedule_policy` annotation or the deprecated `accelerator-type` label configured, Volcano applies the chip affinity scheduling policy by default to jobs that request the `huawei.com/Ascend910` or `huawei.com/npu` resource. Based on the interconnection (affinity) topology of chips within a node, this policy preferentially allocates the chips requested by a job to a more tightly interconnected domain, reducing cross-chip communication overhead.

### Prerequisites<a name="section_chip_affinity_precondition"></a>

To use the chip affinity scheduling policy, a node must have chip interconnection topology information. A node declares the interconnection (affinity) topology between chips within the node through the `huawei.com/npu.topology` annotation, which is written by Ascend Device Plugin at startup. The annotation value is a nested JSON integer array. Chips in the same sub-array belong to the same, more tightly interconnected domain (for example, the same HCCS ring), and the deeper the nesting, the tighter the interconnection. If the node does not have this annotation configured, Volcano constructs a flat topology based on the number of chips on the node (no grouping, that is, no chip topology affinity). For details about the format, valid values, and self-configuration rules of this annotation, see the "npu.topology Annotation Description" section in [K8s Native Object Description](../../../06_api/12_k8s.md).

### Compatibility Description<a name="section_chip_affinity_compatibility"></a>

- If a job has the `huawei.com/schedule_policy` annotation or the deprecated `accelerator-type` label configured, the chip affinity scheduling policy does not take effect, and the job is scheduled according to the original policy.
- If a job does not have the preceding annotation or label configured and the node does not declare the `huawei.com/npu.topology` annotation, on <term>Atlas training products</term>, the chip affinity scheduling policy imposes no restriction on the number of chips requested by the job. The job can be scheduled as long as the number of available chips on the node is sufficient.

### Scheduling Principles<a name="section_chip_affinity_strategy_principle"></a>

The scheduling principles of the chip affinity scheduling policy are as follows:

- **Closest interconnection domain first**: The chips requested by a job are preferentially placed in the affinity domain with the closest interconnection (the group with the deepest topology nesting). If the closest affinity domain cannot satisfy the request, the scope is progressively expanded to a larger interconnection domain.
- **Node preference**: Nodes are scored. A node that can strictly satisfy the chip topology request of a job obtains the highest score and is preferentially selected. A node that can satisfy the request only through soft affinity allocation or eviction obtains a lower score.
- **Chip-level eviction**: When the available chips on a node cannot satisfy the request of a high-priority job, preemptible jobs that occupy chips on the node (for example, low-priority jobs) can be evicted to release the chips, and then the high-priority job is scheduled.

### Scheduling Mode<a name="section_chip_affinity_schedule_mode"></a>

A job can configure the strictness of chip affinity scheduling through the `huawei.com/schedule.mode` annotation. For details about the values and default behavior of this annotation, see the "huawei.com/schedule.mode" row in the annotations table of [PodGroup](../../../06_api/01_volcano.md#podgroup) and [Pod](../../../06_api/01_volcano.md#pod).

### Single-Node Scheduling Scenario<a name="section_chip_affinity_single_node_scene"></a>

In the single-node scheduling scenario, a job does not need to have the `huawei.com/schedule_policy` annotation configured, and Volcano applies the chip affinity scheduling policy by default. For example, for a single-node job on Atlas 950 SuperPoD Flex (Liquid-Cooled) (16 Ascend AI processors on a single node, with every eight processors on one interconnection ring), the job only needs to request the `huawei.com/npu` resource without configuring `huawei.com/schedule_policy`. Volcano then preferentially places the chips requested by the job into the same interconnection ring with closer interconnection according to the chip affinity scheduling policy, reducing cross-ring communication overhead.

### Constraints<a name="section_chip_affinity_constraint"></a>

- The number of chips requested by a job cannot be greater than the total number of chips on the node. A single node supports a maximum of 64 chips.
- If a node declares the `huawei.com/npu.topology` annotation and its value is over-scaled (the maximum chip ID exceeds the number of physical cards on the node), the node is unschedulable on the chip affinity scheduling path.

## Affinity Policy in Single-Node Scenarios<a name="ZH-CN_TOPIC_0000002511346873"></a>

<!-- npu="910" id7 -->
### Atlas Training Products<a name="ZH-CN_TOPIC_0000002479226924"></a>

#### Affinity Scheduling Policy<a name="ZH-CN_TOPIC_0000002479226916"></a>

The characteristics of the Ascend AI processors in <term>Atlas training products</term> and the rules for resource utilization are shown in [Table 2](#table1436611225137).

**Table 2** AI processor affinity policy for <term>Atlas training products</term>

<a name="table1436611225137"></a>

|**Priority**|**Policy Name**|**Details**|
|--|--|--|
|1|HCCS affinity scheduling principle|Select Ascend AI processors within the same HCCS to improve communication performance.<ul><li>If the requested number of Ascend AI processors is 1, the optimal choice is a node within the same HCCS with 1 currently available Ascend AI processor, followed by nodes with 3 available, then 2, then 4.</li><li>If the requested number of Ascend AI processors is 2, the optimal choice is a node within the same HCCS with 2 available Ascend AI processors, followed by nodes with 4 available, then 3.</li><li>If the requested number of Ascend AI processors is 4, choose a node within the same HCCS with 4 available Ascend AI processors.</li><li>If the requested number of Ascend AI processors is 8, all 8 Ascend AI processors of the requested node will be selected.</li></ul>|
|2|Preferentially occupying a node|Prioritize allocating nodes that already have Ascend AI processors assigned to reduce fragmentation.<ul><li>If the requested number of Ascend AI processors is 1, the optimal choice is a node with a capacity (resource capacity on the node) of 8 and 1 available Ascend AI processor in the HCCS, followed by nodes with 3 available processors, then 2, then 4.</li><li>If the requested number of Ascend AI processors is 2, the optimal choice is a node with a capacity of 8 and 2 available Ascend AI processors in the HCCS, followed by nodes with 4 available processors, then 3.</li><li>If the requested number of Ascend AI processors is 4, the optimal choice is a node with a capacity of 8 and 4 available Ascend AI processors.</li><li>If the requested number of Ascend AI processors is a positive integer multiple of 8, choose a node with a capacity of 8 and 0 Ascend AI processors used.</li></ul><p>When a delivered distributed job may not fully occupy a node according to this principle:</p><ul><li>Phenomenon description: For example, in a cluster of two Atlas 800 training servers (model 9000), when submitting 3-processor, 4-processor, and 1-processor jobs simultaneously, the 3-processor and 4-processor jobs may be scheduled to the same node, while the 1-processor job is scheduled to the other node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in the Ascend Device Plugin reporting the topology of the scheduled Ascend AI processors to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail in verifying the number of Ascend AI processors on that node and schedule the job to another node.</li></ul>|
|3|Even-number priority|First, select the HCCS that satisfies the above scheduling principles 1 and 2; then, select the HCCS with an even number of remaining Ascend AI processors.|

#### Resource Request Constraint<a name="ZH-CN_TOPIC_0000002511426849"></a>

**Resource Request Constraints for Atlas Training Products<a name="section84725398320"></a>**

Based on the service model, the following requirements apply to training jobs:

- The number of Ascend AI processors requested by a training job cannot exceed the total number of Ascend AI processors in a node.
- When the number of Ascend AI processors requested by a training job is no more than 4, the required Ascend AI processors must be scheduled within the same HCCS.
- When the number of Ascend AI processors requested by a training job is 8, all Ascend AI processors in a node must be allocated to the job.
- When the Ascend AI processor requested by a training job is a virtual device (vNPU), the requested count can only be 1.
- Follow other constraints of the open-source Volcano component.

**Scenario Description<a name="section102891131162919"></a>**

The scenarios sorted out based on affinity policies and service models are shown in [Table 3](#table1226225517318).

**Table 3** Affinity policy scenarios for Atlas training products

<a name="table1226225517318"></a>

|**Requested Number of Processors**|**A**|**B**|**C**|**D**|
|--|--|--|--|--|
|1|1~[0,1,2,3,4]|3~[0,2,3,4]|2~[0,2,4]|4~[0,4]|
|2|2~[0,1,2,3,4]|4~[0,1,3,4]|3~[0,1]|-|
|4|4~[0,1,2,3,4]|-|-|-|
|8|8|-|-|-|

- Columns A to D represent four groups, each indicating a scenario for selecting Ascend AI Processors on the node. These four scenarios are prioritized in descending order. That is, scenario B, C, or D is selected only when scenario A does not meet the scheduling requirements.
- Remaining Ascend AI Processors on the node when HCCS affinity is satisfied within a group: To the left of the tilde (~) is the remaining count for the HCCS that meets the requirements, and to the right is the remaining count for the other HCCS. For example, in the case of group A when requesting 1 Ascend AI Processor, the other HCCS may have 0, 1, 2, 3, or 4 remaining Ascend AI Processors.
- When the number of requested Ascend AI Processors is 8 or more, the request is placed in group A and requires full occupancy.
<!-- end id7 -->

<!-- npu="910b" id8 -->
### Atlas 200T A2 Box16/Atlas 200I A2 Box16<a name="ZH-CN_TOPIC_0000002511346843"></a>

#### Affinity Scheduling Policy<a name="ZH-CN_TOPIC_0000002479386904"></a>

The characteristics and resource utilization rules of the Atlas 200T A2 Box16/Atlas 200I A2 Box16 are shown in [Table 4](#table768417221315).

**Table 4** Affinity policy for Atlas 200T A2 Box16/Atlas 200I A2 Box16

<a name="table768417221315"></a>

| Priority | Policy Name | Policy Description |
|--|--|--|
| 1 | HCCS allocation | If the number of requested Ascend AI processors is 1 to 8, they must be scheduled to the same HCCS ring. If the number of requested Ascend AI processors is 10, 12, or 14, the required Ascend AI processors must be evenly distributed across two rings, with corresponding physical addresses also being identical. |
| 2 | Preferentially occupying a node | Prioritize allocation to nodes that already have Ascend AI processors assigned to reduce fragmentation. Using 1, 2, 4, and 8 as examples, the details are as follows: <ul><li>If requesting 1 Ascend AI processor, prioritize nodes with 1 available Ascend AI processor in the HCCS ring, followed by nodes with 2, 3, up to 8 available processors. For the same quantity, prioritize nodes with fewer total Ascend AI processors.</li><li>If requesting 2 Ascend AI processors, prioritize nodes with 2 available Ascend AI processors in the HCCS ring, followed by nodes with 3, 4, up to 8 available processors. For the same quantity, prioritize nodes with fewer total Ascend AI processors.</li><li>If requesting 4 Ascend AI processors, prioritize nodes with 4 available Ascend AI processors in the HCCS ring, followed by nodes with 5, 6, up to 8 available processors. For the same quantity, prioritize nodes with fewer total Ascend AI processors.</li><li>If requesting 8 Ascend AI processors, only request nodes with 8 available Ascend AI processors in the HCCS ring. For the same quantity, prioritize nodes with fewer total Ascend AI processors.</li></ul><p>When a delivered distributed job may not fully occupy a node according to this principle:</p><ul><li>Phenomenon description: For example, in a cluster of two Atlas 200T A2 Box16s or Atlas 200I A2 Box16, when submitting 5-processor, 4-processor, and 3-processor jobs simultaneously, the 4-processor and 3-processor jobs may be scheduled to the same node, while the 5-processor job is scheduled to another node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in Ascend Device Plugin reporting the topology of the scheduled Ascend AI processors to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail when verifying the number of Ascend AI processors on that node, resulting in the job being scheduled to another node.</li></ul> |

#### Resource Request Constraint <a name="ZH-CN_TOPIC_0000002511426829"></a>

**Resource Request Constraints for Atlas 200T A2 Box16/Atlas 200I A2 Box16 <a name="section1283218207311"></a>**

Based on the service model, the following requirements are imposed on the resource requests for training jobs on the Atlas 200T A2 Box16/Atlas 200I A2 Box16:

- The number of Ascend AI processors requested by a training job cannot exceed the total number of Ascend AI processors in a node.
- The number of Ascend AI processors requested by a training job is 1 to 8, 10, 12, 14, and 16.
- When the number of Ascend AI processors requested by a training job is no more than 8, the Ascend AI processors must be selected from within the same HCCS ring.
- When the number of Ascend AI processors requested by a training job is 10, 12, or 14, the required Ascend AI processors must be evenly distributed across two rings, with the corresponding physical addresses also being identical.
- When the number of Ascend AI processors requested by a training job is 16, all Ascend AI processors in the node must be allocated to this job.
- Follow other constraints of the open-source Volcano component.
<!-- end id8 -->

<!-- npu="A3" id9 -->
### Atlas 900 A3 SuperPoD<a name="ZH-CN_TOPIC_0000002511346861"></a>

#### Affinity Scheduling Policy<a name="ZH-CN_TOPIC_0000002479226958"></a>

The resource utilization rules for the Atlas 900 A3 SuperPoD are shown in [Table 5](#table42428468401).

**Table 5** Atlas 900 A3 SuperPoD affinity policy

<a name="table42428468401"></a>

| Priority | Policy Name | Policy Description |
|--|--|--|
| 1 | Preferentially occupying a node | The fewer the number of processors in a node, the higher the priority. <p>When a single-node job is dispatched, the job may not fully occupy a node according to this principle.</p><ul><li>Phenomenon description: For example, in the Atlas 900 A3 SuperPoD, when 2-processor and 14-processor jobs are dispatched simultaneously, the 2-processor and 14-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in Ascend Device Plugin reporting the topology of the scheduled Ascend AI processor to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail to verify the number of Ascend AI processors on the node and schedule the job to another node.</li></ul> |
| 2 | Remaining node priority | When the number of reserved nodes in a SuperPoD is 2, and two SuperPoDs have 3 remaining nodes and 2 remaining nodes respectively, the SuperPoD with 3 remaining nodes is preferred. |
| 3 | Preferentially occupying a SuperPoD | When the number of reserved nodes in a SuperPoD is 2, and two SuperPoDs have 4 remaining nodes and 3 remaining nodes respectively, the SuperPoD with 3 remaining nodes is preferred. |

#### Resource Request Constraint<a name="ZH-CN_TOPIC_0000002511426825"></a>

Based on the service model, the following requirements are imposed on the resource requests for training jobs on the Atlas 900 A3 SuperPoD:

- The number of Ascend AI processors requested by a training job cannot exceed the total number of Ascend AI processors in a node.
- The number of Ascend AI processors requested by a training job can only be 1, 2, 4, 6, 8, 10, 12, 14, or 16.
- Follow other constraints of the open-source Volcano component.

### Atlas 800I A3/Atlas 800T A3<a name="ZH-CN_TOPIC_0000002479226934"></a>

#### Affinity scheduling policy<a name="ZH-CN_TOPIC_0000002479226920"></a>

The resource utilization rules for the Atlas 800I A3/Atlas 800T A3 are shown in [Table 6](#table424284684011).

**Table 6** Affinity policies for Atlas 800I A3/Atlas 800T A3

<a name="table424284684011"></a>

| Priority | Policy Name | Policy Description |
|--|--|--|
| 1 | Preferentially occupying a node | The fewer processors a node has, the higher its priority.<p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, on the Atlas 800I A3/Atlas 800T A3, when 2-processor and 14-processor jobs are delivered simultaneously, the 2-processor and 14-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in the Ascend Device Plugin reporting the topology of the scheduled Ascend AI processors to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail when verifying the number of Ascend AI processors on the node, and the job is scheduled to another node.</li></ul>|

#### Resource Request Constraints<a name="ZH-CN_TOPIC_0000002511346857"></a>

Based on the service model, the following requirements apply to training job resource requests for the Atlas 800I A3/Atlas 800T A3:

- The number of Ascend AI processors requested by a training job cannot exceed the total number of Ascend AI processors on a node.
- The number of Ascend AI processors requested by a training job can only be 1, 2, 4, 6, 8, 10, 12, 14, or 16.
- Other constraints of the open-source Volcano component must be followed.

### A200T A3 Box8<a name="ZH-CN_TOPIC_0000002479226954"></a>

#### Affinity Scheduling Policy<a name="ZH-CN_TOPIC_0000002511426851"></a>

The resource utilization rules for the A200T A3 Box8 are shown in [Table 7](#table424284684013).

**Table 7** A200T A3 Box8 affinity policy

<a name="table424284684013"></a>

|Priority|Policy Name|Policy Description|
|--|--|--|
|1|Preferentially occupying a node|Nodes with fewer processors have higher priority.<p>When a distributed job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, on the A200T A3 Box8, when 2-processor and 14-processor jobs are submitted simultaneously, the 2-processor and 14-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in the Ascend Device Plugin reporting the topology of the scheduled Ascend AI processor to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail to verify the number of Ascend AI processors on the node and schedule the job to another node.</li></ul>|

#### Resource Request Constraint<a name="ZH-CN_TOPIC_0000002511346869"></a>

Based on the service model, the following requirements are imposed on the resource request of training jobs for the A200T A3 Box8:

- The number of Ascend AI processors requested by a training job cannot exceed the total number of Ascend AI processors in a node.
- The number of Ascend AI processors requested by a training job can only be 1, 2, 4, 6, 8, 10, 12, 14, or 16.
- Other constraints of the open-source Volcano component must be followed.
<!-- end id9 -->

<!-- npu="310p" id10 -->
### Inference Server (with Atlas 300I Inference Card) <a name="ZH-CN_TOPIC_0000002479226950"></a>

#### Affinity Scheduling Policy<a name="ZH-CN_TOPIC_0000002511426811"></a>

The characteristics and resource utilization rules of the inference server (with Atlas 300I inference card) are shown in [Table 8](#table768417221325).

**Table 8** Affinity policy for inference server (with Atlas 300I inference card)

<a name="table768417221325"></a>

|Policy Name|Policy Description|
|--|--|
|Scheduling by inference card affinity|Prioritize the Ascend AI processor on the same Atlas 300I inference card.<p>If the number of requested Ascend AI processors is 1 to 4, select the same Atlas 300I inference card. The optimal node is the one with 1 available Atlas 300I inference card, followed by 3, then 2, and finally 4.</p>|

#### Resource Request Constraint<a name="ZH-CN_TOPIC_0000002511346877"></a>

Based on the service model, the following requirements apply to inference jobs:

- The number of Ascend AI processors requested by an inference job cannot exceed the total number of Ascend AI processors on the node.
- When the number of Ascend AI processors requested by an inference job is less than or equal to 4, the inference job must be scheduled to the same Atlas 300I inference card.
- Other constraints from the open-source Volcano component must be followed.

### Inference Server (with Atlas 300I Duo Inference Card) <a name="ZH-CN_TOPIC_0000002479386934"></a>

#### Affinity Scheduling Policy <a name="ZH-CN_TOPIC_0000002479226926"></a>

The characteristics and resource utilization rules of the inference server (with Atlas 300I Duo inference card) are shown in the following table.

**Table 9** Affinity policy for inference server (with Atlas 300I Duo inference card)

|Policy Name|Policy Description|
|--|--|
|Scheduling by inference card affinity|Prioritize the Ascend AI processor on the same Atlas 300I Duo inference card.<p>If the number of requested Ascend AI processors is 1 to 2, select the same Atlas 300I Duo inference card. The optimal node is the one with 1 available Atlas 300I inference card, followed by 2.</p>|
|Distributed inference scheduling by Ascend AI processor|The job must be scheduled to an entire Atlas 300I Duo inference card. If the number of Ascend AI processors required by the job is an odd number, the part using a single Ascend AI processor will be preferentially scheduled to an Atlas 300I Duo inference card with 1 remaining Ascend AI processor.|

#### Resource Request Constraints<a name="ZH-CN_TOPIC_0000002511426815"></a>

Based on the service model, the following requirements apply to such inference jobs:

- The number of Ascend AI processors requested by an inference job cannot exceed the total number of Ascend AI processors on a node.
- When the number of Ascend AI processors requested by an inference job is less than or equal to 2, the inference job must be scheduled within the same Atlas 300I Duo inference card.
- When distributed inference is used, all replicas of the job can only be deployed within the same node, and the total number of Ascend AI processors requested cannot exceed the total number of Ascend AI processors on a node.
- Other constraints from the open-source Volcano component must be followed.
<!-- end id10 -->

<!-- npu="950" id11 -->
### Server with Atlas 350 Accelerator Cards (Non-interconnected Eight Cards)

#### Affinity Scheduling Policy

The characteristics and resource utilization rules are shown in the following table.

**Table 10** Affinity policy

| Priority | Policy Name | Policy Description |
|--|--|--|
| 1 | Preferentially occupying a node | Nodes with fewer processors have higher priority. <p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, in the Atlas 350 accelerator card, when 2-processor and 6-processor jobs are submitted simultaneously, the 2-processor and 6-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay for the Ascend Device Plugin to report the topology of the scheduled Ascend AI processors to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail to verify the number of Ascend AI processors on that node, and the job is scheduled to another node.</li></ul> |

#### Resource Request Constraint

- There is one Ascend AI processor in the Atlas 350 accelerator card, with no internal interconnection.
- The number of Ascend AI processors requested by a single-node/distributed job supports 1-8.
- When multiple job Pods are scheduled to a single node, collective communication between Pods is not supported.

### Server with Atlas 350 Accelerator Cards (Non-interconnected 16 Cards)

#### Affinity Scheduling Policy

The characteristics and resource utilization rules are shown in the following table.

**Table 11** Affinity policy

|Priority|Policy Name|Policy Description|
|--|--|--|
|1|Preferentially occupying a node|Nodes with fewer processors have higher priority.<p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, on a server (with Atlas 350 accelerator card inserted), if 2-processor and 14-processor jobs are delivered at the same time, the 2-processor and 14-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay before the Ascend Device Plugin reports the topology of the scheduled Ascend AI processor to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail to verify the number of Ascend AI processors on the node and schedule the job to another node.</li></ul>|

#### Resource Request Constraints

- There is one Ascend AI processor in the Atlas 350 accelerator card, with no internal interconnection.
- The number of Ascend AI processors requested by a single-node/distributed job supports 1–16.
- When multiple job Pods are scheduled to a single node, collective communication between Pods is not supported.

### Server with Atlas 350 Accelerator Cards (Eight Cards, with Every Four Meshed)

#### Affinity Scheduling Policy

The characteristics and resource utilization rules are shown in the following table.

**Table 12** Affinity policy

|Priority|Policy Name|Policy Description|
|--|--|--|
|1|Preferentially occupying a node|Nodes with fewer processors have higher priority.<p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, on an Atlas 350 accelerator card, if 2-processor and 6-processor jobs are submitted simultaneously, the 2-processor and 6-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay before the Ascend Device Plugin reports the topology of the scheduled Ascend AI processors to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail to verify the number of Ascend AI processors on that node, and the job is scheduled to another node.</li></ul>|

#### Resource Request Constraint

- A server has eight Atlas 350 accelerator cards, and each Atlas 350 accelerator card contains one Ascend AI Processor. Every four Atlas 350 accelerator cards are interconnected in a full mesh via a mezzanine board.
- The number of Ascend AI processors requested by a standalone/distributed job supports 1, 2, 3, 4, or 8 (affinity guaranteed), while requesting 5, 6, or 7 does not guarantee affinity.
- When multiple job Pods are scheduled to a single node, collective communication between Pods is not supported.

### Server with Atlas 350 Accelerator Cards (16 Cards, with Every Four Meshed)

#### Affinity Scheduling Policy

The characteristics and resource utilization rules are shown in the following table.

**Table 13** Affinity policy

| Priority | Policy Name | Policy Description |
|--|--|--|
| 1 | Preferentially occupying a node | Nodes with fewer processors have higher priority.<p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, on a server (with Atlas 350 accelerator card inserted), if 2-processor and 14-processor jobs are delivered simultaneously, the 2-processor and 14-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay for the Ascend Device Plugin to report the topology of the scheduled Ascend AI processors to mindx-dl-deviceinfo-${node_name}, causing Volcano to fail to verify the number of Ascend AI processors on the node and schedule the job to another node.</li></ul>|

#### Resource Request Constraint

- A server has 16 Atlas 350 accelerator cards, and each Atlas 350 accelerator card contains one Ascend AI Processor. Every four Atlas 350 accelerator cards are interconnected in a full mesh via a mezzanine board.
- For standalone/distributed jobs, the number of requested Ascend AI processors supports 1, 2, 3, 4, 8, 12, and 16 (affinity guaranteed), while requesting 5, 6, 7, 9, 10, 11, 13, 14, or 15 does not guarantee affinity.
- When multiple job Pods are scheduled to a single node, collective communication between Pods is not supported.

### Atlas 650E and Atlas 650

#### Affinity Scheduling Policy

The characteristics and resource utilization rules of Atlas 650E and Atlas 650 are shown in the following table.

**Table 14** Affinity scheduling policy for Atlas 650E and Atlas 650

|Priority|Policy Name|Policy Description|
|--|--|--|
|1|Preferentially occupying a node | Nodes with fewer processors have higher priority.<p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, on a server, when 2-processor and 6-processor jobs are submitted simultaneously, the 2-processor and 6-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in the Ascend Device Plugin reporting the topology of the scheduled Ascend AI processor to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail to verify the number of Ascend AI processors on that node and schedule the job to another node.</li></ul>|

#### Resource Request Constraint

- There are 8 Ascend AI processors in a server, and the internal 8 Ascend AI processors are fully meshed.
- The number of Ascend AI processors requested by a standalone/distributed job supports 1, 2, 4, and 8 (affinity satisfied).
- When multiple job Pods are scheduled to a single node, collective communication between Pods is not supported.

### Atlas 850E SuperPoD (Air-Cooled) and Atlas 850 SuperPoD (Air-Cooled)

#### Affinity Scheduling Policy

The characteristics and resource utilization rules of Atlas 850E SuperPoD (Air-Cooled) and Atlas 850 SuperPoD (Air-Cooled) are shown in the following table.

**Table 15** Affinity policy for Atlas 850E SuperPoD (Air-Cooled) and Atlas 850 SuperPoD (Air-Cooled)

| Priority | Policy Name | Policy Description |
|--|--|--|
| 1 | Preferentially occupying a node | Nodes with fewer processors have higher priority.<p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, in a SuperPoD, when 2-processor and 6-processor jobs are dispatched simultaneously, the 2-processor and 6-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in the Ascend Device Plugin reporting the topology of the scheduled Ascend AI processor to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail in verifying the number of Ascend AI processors on that node, and the job is scheduled to another node.</li></ul> |
| 2 | Remaining node priority | When the number of reserved nodes for a SuperPoD is 2, and two SuperPoDs have 3 and 2 remaining nodes respectively, the SuperPoD with 3 remaining nodes is preferred. |
| 3 | Preferentially occupying a SuperPoD | When the number of reserved nodes for a SuperPoD is 2, and two SuperPoDs have 4 and 3 remaining nodes respectively, the SuperPoD with 3 remaining nodes is preferred. |

#### Resource Request Constraints

- Within a server, there are 8 Ascend AI processors, and the internal 8 Ascend AI processors are fully meshed.
- The number of Ascend AI processors requested by a standalone job supports 1, 2, 4, or 8 (satisfying affinity), while distributed jobs only support full-processor scheduling, meaning the configuration is 8.
- When multiple job Pods are scheduled to a single node, collective communication between Pods is not supported.

### Atlas 950 SuperPoD (Liquid-Cooled)

#### Affinity Scheduling Policy

The characteristics and resource utilization rules of Atlas 950 SuperPoD (Liquid-Cooled) are shown in the following table.

**Table 16** Atlas 950 SuperPoD (Liquid-Cooled) affinity policy

|Priority|Policy Name|Policy Description|
|--|--|--|
|1|Preferentially occupying a node | Nodes with fewer processors have higher priority.<p>When a single-node job is submitted, the job may not fully occupy a node.</p><ul><li>Phenomenon description: For example, in Atlas 950 SuperPoD (Liquid-Cooled), when 2-processor and 6-processor jobs are submitted simultaneously, the 2-processor and 6-processor jobs may not be scheduled to the same node.</li><li>Cause analysis: After Volcano schedules a job, there is a delay in the Ascend Device Plugin reporting the topology of the scheduled Ascend AI processor to mindx-dl-deviceinfo-${node_name}. This causes Volcano to fail in verifying the number of Ascend AI processors on that node, and the job is scheduled to another node.</li></ul>|
|2|Remaining node priority|When the number of reserved nodes for a SuperPoD is 2, and the two SuperPoDs have 3 and 2 remaining nodes respectively, the SuperPoD with 3 remaining nodes is prioritized.|
|3|Preferentially occupying a SuperPoD|When the number of reserved nodes for a SuperPoD is 2, and the two SuperPoDs have 4 and 3 remaining nodes respectively, the SuperPoD with 3 remaining nodes is prioritized.|

#### Resource Request Constraint

- Within an OS, there are 8 Ascend AI processors, and the internal 8 Ascend AI processors are fully meshed.
- The number of Ascend AI processors requested by a single-node job supports 1–8 (satisfying affinity), while distributed jobs only support full-NPU scheduling, that is, the requested number of Ascend AI processors is 8.
- When multiple job Pods are scheduled to a single node, collective communication between Pods is not supported.

### Atlas 950 SuperPoD Flex (Liquid-Cooled)

#### Affinity Scheduling Policy

The characteristics and resource utilization rules of Atlas 950 SuperPoD Flex (Liquid-Cooled) are shown in the following table.

**Table 17** Atlas 950 SuperPoD Flex (Liquid-Cooled) affinity policies

|Priority|Policy Name|Policy Description|
|--|--|--|
|1|Preferentially occupying a node|Nodes with fewer processors have higher priority.|
|2|Preferentially scheduling within the same 8P mesh|When the number of requested processors is no greater than 8, all processors are preferentially allocated to the same 8P mesh. If both meshes can accommodate them, the mesh with fewer remaining available processors is preferentially selected (bin packing principle, keeping the other mesh completely idle as far as possible), and processors within the mesh are allocated in ascending order of the processor sequence number.|
|3|Cross-mesh fallback|In `soft` mode, the job is first packed within a single 8P mesh, and if that cannot be satisfied (9-15 processors requested), processors are allocated across two meshes. In `hard` mode, processors must be strictly limited to the same affinity domain, so 9-15 processors cannot be requested.|

#### Resource Request Constraint

- A single node has 16 Ascend AI processors in total, and every 8 Ascend AI processors form an 8P mesh via UBC (2 8P meshes per node); 8P meshes and servers are interconnected via 5808 switches. The node declares mesh grouping through the `huawei.com/npu.topology` annotation, with a value such as `[[0,1,2,3,4,5,6,7],[8,9,10,11,12,13,14,15]]`, where each sub-array corresponds to an 8P mesh that Volcano identifies as an independent affinity domain (allocation domain).
- The number of Ascend AI processors requested by a single-node job is determined by `huawei.com/schedule.mode`: 1-16 when it is `soft` (default), and only 1-8 and 16 when it is `hard`.
- Logical SuperPoD affinity jobs: When the `sp-block` field in the job YAML is configured to specify the number of processors in a logical SuperPoD, the `sp-block` value of a single-node job must be the same as the number of processors requested by the job.

> [!NOTE]
> For job YAML scheduling policy configuration examples, see [Selecting a YAML Example](../03_full_npu_scheduling.md#selecting-a-yaml-example) in "Full-NPU Scheduling".
<!-- end id11 -->

## Affinity Policy in Distributed Scenarios<a name="ZH-CN_TOPIC_0000002511426821"></a>

<!-- npu="910" id12 -->
**Distributed Affinity Policy for Atlas Training Products<a name="section141921857164115"></a>**

For distributed training jobs, the number of Ascend AI processors requested per node supports 1, 2, 4, and 8, and each job must be scheduled to a different node.

- Before MindCluster 5.0.RC1, due to underlying limitations, the number of Ascend AI processors requested per node for distributed training jobs only supported 8.
- In MindCluster 5.0.RC1 and later versions, the number of Ascend AI processors requested per node for distributed training jobs supports 1, 2, 4, and 8. For the affinity policy of a single node, see [Affinity Policy in Single-Node Scenarios](#affinity-policy-in-single-node-scenarios).
<!-- end id12 -->

<!-- npu="910b" id13 -->
**Distributed Affinity Policy for Atlas 200T A2 Box16/Atlas 200I A2 Box16<a name="section1514432814143"></a>**

- For distributed jobs on the Atlas 200T A2 Box16/Atlas 200I A2 Box16, the number of Ascend AI processors requested per node supports 1 to 8, 10, 12, 14, and 16.
- When the number of Ascend AI processors requested by a training job is not greater than 8, Ascend AI processors within the HCCS ring must be selected.
- When the number of Ascend AI processors requested by a training job is 10, 12, or 14, the required Ascend AI processors only need to be evenly distributed across two rings, and the corresponding physical addresses may be inconsistent.
<!-- end id13 -->

<!-- npu="A3" id14 -->
**Distributed Affinity Policy for Atlas 900 A3 SuperPoD<a name="section4162187114513"></a>**

- For logical SuperPoD affinity jobs, that is, when the `sp-block` field in the job YAML is configured with a logical SuperPoD size, the number of Ascend AI processors requested can only be 16.
- If distributed scheduling with a non-16-processor configuration is used, after setting the `huawei.com/schedule_policy` field in the job YAML to `chip2-node16`, its affinity policy is the same as that of the Atlas 800T A3. When multiple job pods are scheduled to a single node, collective communication between pods is not supported.

**Distributed Affinity Policy for A200T A3 Box8/Atlas 800I A3/Atlas 800T A3<a name="section13474194413317"></a>**

The number of Ascend AI processors requested by the job supports 2, 4, 6, 8, 10, 12, 14, and 16. When multiple job pods are scheduled to a single node, collective communication between pods is not supported.
<!-- end id14 -->

<!-- npu="310p" id15 -->
**Distributed Affinity Policy for Inference Server (with Atlas 300I Inference Card)<a name="section4705578519"></a>**

- The number of Ascend AI processors requested by the inference job cannot exceed the total number of Ascend AI processors on the node.
- When the number of Ascend AI processors requested by an inference job is less than or equal to 4, the inference job must be scheduled to the same Atlas 300I inference card.

**Distributed Affinity Policy for Inference Server (with Atlas 300I Duo Inference Card)**<a name="section195417249277"></a>

- The number of Ascend AI processors requested by an inference job cannot exceed the total number of Ascend AI processors in a node.
- When the number of Ascend AI processors requested by an inference job is less than or equal to 2, the inference job must be scheduled to the same Atlas 300I Duo inference card.
<!-- end id15 -->

<!-- npu="950" id16 -->
**Distributed Affinity Policy for Atlas 650E/Atlas 650**<a name="section225141656114618"></a>

- The number of Ascend AI processors requested by a job cannot exceed the total number of Ascend AI processors on a node.
- When the number of Ascend AI processors requested by a job is less than or equal to 8, the job must be scheduled within the same server.

**Distributed Affinity Policy for Atlas 850E SuperPoD (Air-Cooled)/Atlas 850 SuperPoD (Air-Cooled)<a name="section235141656114619"></a>**

- For distributed jobs on Atlas 850E SuperPoD (Air-Cooled) and Atlas 850 SuperPoD (Air-Cooled), the number of Ascend AI processors requested per node is fixed at 8, and the eight processors within the server are fully meshed.
- For logical SuperPoD affinity jobs, that is, when the `sp-block` field in the job YAML configures the logical SuperPoD size, the number of Ascend AI processors requested can only be a multiple of `sp-block`.

**Distributed Affinity Policy for Atlas 950 SuperPoD (Liquid-Cooled)<a name="section245141656114620"></a>**

- For Atlas 950 SuperPoD (Liquid-Cooled) distributed jobs, the number of Ascend AI processors requested per node is fixed at 8, and the 8 processors within the OS are fully meshed.
- For logical SuperPoD affinity jobs, where the `sp-block` field in the job YAML configures the logical SuperPoD size, the number of Ascend AI processors requested must be a multiple of `sp-block`.
- For rack affinity jobs, where the `ra-block` field in the job YAML configures the logical rack size, the number of Ascend AI processors requested must be a common multiple of `ra-block` and `sp-block`.

**Distributed Affinity Policy for Atlas 950 SuperPoD Flex (Liquid-Cooled)<a name="section245141656114621"></a>**

- When `huawei.com/schedule_policy` is `chip8-node16-sp`, distributed jobs are scheduled by logical SuperPoD, and the number of Ascend AI processors requested per node is fixed at 16.
- When scheduling by logical SuperPoD, if the `sp-block` field in the job YAML configures the logical SuperPoD size, the number of Ascend AI processors requested can only be a multiple of `sp-block`, and the `sp-block` value must be a multiple of 16.
- For jobs that are not logical SuperPoD jobs (without `huawei.com/schedule_policy` configured), chip affinity scheduling is used by default, and the scheduling policy can be declared by `huawei.com/schedule.mode`: when it is `soft` (default), a distributed job can be scheduled as long as the number of processors is sufficient; when it is `hard`, only jobs requesting 1-8 and 16 Ascend AI processors are supported.

> [!NOTE]
> For job YAML scheduling policy configuration examples, see [Selecting a YAML Example](../03_full_npu_scheduling.md#selecting-a-yaml-example) in "Full-NPU Scheduling".
<!-- end id16 -->
