# Node-Based Affinity<a name="ZH-CN_TOPIC_0000002479226930"></a>

## Solution Introduction<a name="ZH-CN_TOPIC_0000002479386916"></a>

<!-- npu="910b,910" id14 -->
To address the issue of downstream traffic conflicts on Spine switches in a Spine-Leaf network architecture, MindCluster provides users with switch affinity scheduling.
<!-- end id14 -->
<!-- npu="910b" id15 -->
To reduce networking costs, MindCluster supports switch affinity scheduling for single-layer networking.
<!-- end id15 -->
<!-- npu="950,A3" id16 -->
To maximize the utilization of the higher-bandwidth SuperPoD UnifiedBus network, MindCluster provides users with logical SuperPoD affinity scheduling and logical rack affinity scheduling.
<!-- end id16 -->
<!-- npu="910b,910" id17 -->
Switch affinity means that multiple nodes exist under a Leaf switch. The system selects the most appropriate node for a training job based on the configured switch affinity rules.
<!-- end id17 -->

<!-- npu="910b,910" id6 -->
- Switch Affinity Scheduling 1.0

    Affinity scheduling is performed by Volcano to ensure that traffic during job training does not cause downstream traffic conflicts on Spine switches. Currently supported products are <term>Atlas training products</term> and <term>Atlas A2 training products</term>; supported frameworks are PyTorch and MindSpore.
<!-- end id6 -->

<!-- npu="910b" id5 -->
- Switch Affinity Scheduling 2.0

    This solution adopts Volcano + iMaster NCE-Fabric. iMaster NCE-Fabric dynamically calculates the network path for training job communication, so the scheduler is no longer used to resolve downstream traffic conflicts on Spine switches. It also allows nodes under one switch to be used by multiple cross-switch jobs, improving cluster resource utilization. The currently supported products are <term>Atlas A2 training products</term>, and the supported framework is PyTorch.

<!-- end id5 -->

<!-- npu="910b" id4 -->
- Single-Layer Switch Affinity Scheduling

    Supports Atlas 800I A2 and A200I A2 Box in single-layer networking (only the Leaf layer, without the Spine layer). Single-layer switch affinity scheduling is used to select the most suitable nodes for distributed inference jobs.
<!-- end id4 -->

<!-- npu="A3" id3 -->
- Logical SuperPoD Affinity Scheduling

    For Atlas 900 A3 SuperPoD, when delivering training jobs, the cluster scheduling components divide the physical SuperPoD into logical SuperPoDs based on the partitioning policy, which are used for affinity scheduling of training jobs.
<!-- end id3 -->

<!-- npu="950" id1 -->
- Logical Rack Affinity Scheduling

    The Atlas 950 SuperPoD (Liquid-Cooled) consists of multiple physical racks, and each physical rack has 8 nodes in total. The network communication performance between nodes in a rack is better. When delivering training jobs, the cluster scheduling components divide the physical racks into logical racks based on the partitioning policy, which are used for affinity scheduling of training jobs.
<!-- end id1 -->

>[!NOTE]
>
>Currently, only full-NPU switch affinity scheduling is supported for training and inference jobs. Static or dynamic vNPU scheduling is not supported.

<!-- npu="910b,910" id7 -->
**Switch Affinity Scheduling 1.0 Flowchart<a name="section116221319144514"></a>**

For the scheduling logic of switch affinity scheduling 1.0, see [Figure 1](#fig1189110673717).

**Figure 1** Scheduling process<a name="fig1189110673717"></a>

![](../../../../figures/scheduling/scheduling-process.png)

The steps are described as follows:

1. Volcano reads the `basic-tor-node-cm` file to obtain the cluster topology information in preparation for job scheduling.
2. The user submits a training job from the deep learning platform or via CLI.
3. Based on the information obtained from `basic-tor-node-cm`, Volcano schedules the job Pod to an appropriate compute node and writes the switch status of the current node at the time of Pod scheduling into the job Pod's annotation.
<!-- end id7 -->

<!-- npu="910b" id8 -->
**Switch Affinity Scheduling 2.0 Flowchart<a name="section109765354917"></a>**

For the scheduling logic of switch affinity scheduling 2.0, see [Figure 2](#fig178701112193911).

**Figure 2** Scheduling process<a name="fig178701112193911"></a>

![](../../../../figures/scheduling/scheduling-process-0.png)

The steps are described as follows:

1. Volcano reads the `basic-tor-node-cm` file to obtain the cluster topology information. Volcano reads the annotations on all job Pods in the cluster to obtain the status of each switch in the cluster, preparing for job scheduling.
2. The user submits a training job from the deep learning platform or via CLI.
3. Based on the information obtained from `basic-tor-node-cm`, Volcano schedules the job Pods to appropriate compute nodes and writes the switch status of the current node at the time of scheduling into the annotation of the job Pod.
4. ClusterD detects that the job has been scheduled to appropriate compute nodes through the informer mechanism and aggregates the information of all Pods in the job.
5. ClusterD writes the job information into the `job-summary-_<JobName>_` ConfigMap.
6. iMaster NCE-Fabric reads the job information from the `job-summary-_<JobName>_` ConfigMap file and dynamically calculates the network path for communication during the training job.
<!-- end id8 -->

<!-- npu="910b,910" id13 -->
**Job Description<a name="section1853122363817"></a>**

Switch affinity scheduling selects different scheduling policies based on the job type. The job type is the value of the `tor-affinity` field in the YAML file for submitting training jobs. Different job types have different replica count requirements for jobs, as described below:

**Table 1** Job type description

|Job Type|Job Label|Job Replica Count|
|--|--|--|
|Normal job|normal-schema|Unlimited|
|Large model job|large-model-schema|Greater than or equal to 4|
|Filler job|large-model-schema|Less than 4|
<!-- end id13 -->

<!-- npu="910b,910" id9 -->
## Switch Affinity Scheduling 1.0<a name="ZH-CN_TOPIC_0000002479386912"></a>

**Usage Instructions<a name="section176781621152118"></a>**

- The same switch cannot be invoked by multiple cross-switch jobs simultaneously. When a switch is used only for normal jobs, multiple cross-switch normal jobs are allowed to invoke the switch.
- The switches mentioned in this section are Leaf switches by default.

**Switch Affinity for Normal Jobs<a name="section1768451918221"></a>**

- When the normal job replica count is less than `M`, where `M` is the node count under a single Leaf switch, nodes under a switch that meets the replica requirement and has the fewest remaining available nodes are prioritized first, followed by nodes under a switch that is not currently in use. When selecting nodes across switches, only switches occupied by general jobs are chosen, and then nodes that will not cause congestion on the Spine switch downlink traffic are selected, with random scheduling as the final fallback.
- When the normal job replica count is greater than or equal to `M`, the scheduling logic for large‑model jobs is applied first. If a suitable node cannot be found, nodes under a switch that meets the replica requirement and has the most available nodes are prioritized, followed by switches occupied only by general jobs when cross‑switch selection is required, then nodes that will not cause Spine downlink congestion, and random scheduling as the final resort.

**Switch Affinity for Large Model Jobs<a name="section11162033112319"></a>**

- When the replica count of a large model job is less than 4, nodes under a switch that meets the replica requirement and has the fewest remaining available nodes are prioritized first, followed by nodes under a switch that is not currently in use.
- When the replica count of a large model job is greater than or equal to 4 and less than `M`, where `M` is the node count under one Leaf switch, the same priority is given to switches that meet the replica requirement with the fewest remaining available nodes, then to unused switches, and finally to nodes that will not cause congestion on the Spine switch downlink traffic when scheduling across switches.
- When the replica count of a large model job is greater than or equal to `M`, nodes under a switch that meets the replica requirement and has the most available nodes are prioritized first, followed by nodes that will not cause Spine downlink congestion when scheduling across switches.

**Switch Affinity for Filler Jobs<a name="section31461971908"></a>**

For filler jobs, nodes under a switch that meets the replica requirement and has the most remaining available nodes are prioritized first, followed by nodes under a switch that is not currently in use.

**Fault Rescheduling<a name="section1614032710011"></a>**

When a fault occurs on the node where a job is located or on an Ascend AI processor, fault rescheduling is triggered for the job. Before rescheduling, Pods on normal nodes will be scheduled back to their original nodes to continue training, while Pods on the faulty node will select new nodes.
<!-- end id9 -->

<!-- npu="910b" id10 -->
## Switch Affinity Scheduling 2.0<a name="ZH-CN_TOPIC_0000002479226944"></a>

Currently, only the PyTorch framework supports switch affinity scheduling 2.0.

**Usage Instructions<a name="section12471415896"></a>**

- The switches mentioned in this chapter default to leaf switches. Nodes under a single switch can be scheduled by multiple cross-switch jobs.
- A cross-switch job refers to a job whose Pods can be deployed on nodes under multiple switches.
- Switches have the following states. You can query the switch status in the cluster by running the `kubectl describe cm -n volcano-system tor-share-cm` command.

    >[!NOTE]
    >
    >The key field values in the ConfigMap are described as follows.
    >- `IsSharedTor`: A value of `0` indicates an idle switch; a value of `1` indicates a shared switch; a value of `2` indicates an exclusive switch.
    >- `IsHealthy`: A value of `0` indicates a healthy shared switch; a value of `1` indicates an unhealthy shared switch.

    - Exclusive switch: A switch that has only one cross-switch job under it, and no new cross-switch jobs are allowed to be scheduled to nodes under this switch.
    - Shared switch: A switch used by multiple cross-switch jobs.
        - Healthy shared switch: A switch where the number of shared switches used by the jobs under it meets the cluster's maximum shared switch count requirement.
        - Unhealthy shared switch: A switch where the number of shared switches used by the jobs under it exceeds the cluster's maximum shared switch count requirement.

            >[!NOTE]
            >Large model jobs cannot be scheduled to nodes under unhealthy shared switches. Filler jobs and normal jobs can be scheduled to unhealthy shared switches.

    - Idle switch: The nodes under this switch have no jobs or no cross-switch jobs.

- The number of shared switches used by a job cannot exceed the limit on the number of shared switches in the cluster.

**Switch Affinity for Normal Jobs<a name="section2189181015505"></a>**

- If the cluster resources can satisfy the scheduling logic for large‑model jobs, the scheduling logic for large‑model jobs is used for scheduling.
- If the cluster resources cannot satisfy the scheduling logic for large model jobs, preferentially occupy all idle switches in the cluster and change the switch attribute to `exclusive`; use shared switches for the remaining unscheduled N Pods. The remaining N Pods are preferentially scheduled to nodes under unhealthy shared switches, and then scheduled to nodes under shared switches that only have normal jobs. If there are still Pods that have not been scheduled, change the job status to `Pending`.

**Switch Affinity for Large Model Jobs<a name="section173070553422"></a>**

**Table 2** Node affinity policy

|Affinity Scheduling Policy|Details|
|--|--|
|Exclusive switch scheduling policy|Based on the number of available nodes under a switch, nodes under idle switches are fully occupied in descending order until N Pods remain unscheduled or the nodes under a single switch cannot be fully occupied.<p>The attribute of the fully occupied idle switch is changed to `exclusive` switch. The unscheduled N Pods use shared switches, following the shared switch scheduling policy.</p>|
|Shared switch scheduling policy|The exclusive switch policy is used first. After nodes under idle switches are fully occupied, if N Pods remain unscheduled, the following shared switch scheduling policies are adopted.<ul><li>When the number of shared switches available for the job in the cluster is 1<ul><li>Select the switch whose node count is closest to N for scheduling.</li><li>If no shared switch meets the requirement, select the idle switch whose node count is closest to N for scheduling, and change the attribute of this switch to `shared`.</li></ul></li><li>When the number of shared switches available for the job in the cluster is 2<ul><li>Select one shared switch whose available node count, or two shared switches whose sum of available node counts, is closest to N for scheduling.</li><li>If the node count of one switch and the combination of two switches are the same, preferentially select the combination of two switches.</li><li>If no shared switch meets the requirement, select the idle and exclusive switch whose node count is closest to N for scheduling, and change the attribute of this switch to `shared`.</li></ul></li></ul>|

**Switch Affinity for Filler Jobs<a name="section1252971975613"></a>**

Cross-switch scheduling is not allowed. Pods can only be deployed within a single switch. Nodes under the exclusive switch whose node count is closest to the number of job Pods are preferentially selected, nodes under shared switches are secondarily selected, and nodes under idle switches are selected last.

**Fault Rescheduling<a name="section1614032710011"></a>**

When a fault occurs on the node or Ascend AI Processor where the job is running, the job undergoes fault‑triggered rescheduling. Before rescheduling, Pods on healthy nodes will be scheduled back to their original nodes to continue training, while Pods on faulty nodes will be relocated to new nodes. The rescheduling priority is as follows: first, other nodes under the exclusive switch that was used by the job before rescheduling; second, other nodes under the shared switch that was used by the job before rescheduling; and finally, nodes that were not used before rescheduling.
<!-- end id10 -->

<!-- npu="910b" id11 -->
## Single-Layer Switch Affinity Scheduling<a name="ZH-CN_TOPIC_0000002511346841"></a>

**Usage Instructions<a name="section1320110477345"></a>**

- Only distributed inference jobs are supported for single-layer switch affinity scheduling.
- The total number of job replicas does not exceed the maximum node count under a single switch.
- Jobs can only be deployed under the same switch.
- On the premise of satisfying job requirements, preferentially select nodes under the switch with fewer remaining nodes.

**Fault Job Rescheduling<a name="section1980293903511"></a>**

When a fault occurs on the node or Ascend AI processor where the job is located, the job will undergo fault rescheduling. Before rescheduling, the Pods on the normally running nodes will be scheduled to the original nodes again to continue training, and the Pods on the faulty nodes will be rescheduled to new nodes.
<!-- end id11 -->

<!-- npu="A3" id12 -->
## Logical SuperPoD Affinity Scheduling<a name="ZH-CN_TOPIC_0000002479386896"></a>

**Usage Instructions<a name="section773381911315"></a>**

- The number of logical SuperPoDs must be less than the number of physical SuperPoDs.
- Nodes within a logical SuperPoD must be within a physical SuperPoD.
- The rank IDs of NPUs within a logical SuperPoD are consecutive.
- When submitting jobs, it is recommended to reserve backup nodes within each physical SuperPoD to enable rapid recovery after fault-triggered job rescheduling.

**Normal Job Scheduling<a name="section082914315117"></a>**

- Logical SuperPoD scheduling preferentially ensures that reserved nodes exist within the physical SuperPoD, and secondarily prioritizes SuperPoDs with fewer remaining nodes.
- You can specify the `sp-block` field in the job YAML to define the number of chips per logical SuperPoD. For a single node, it must match the number of chips requested by the job. For distributed scenarios, it must be an integer multiple of the number of chips per node, and the total number of chips for the job must be an integer multiple of it. If the user does not specify this field, Volcano will set the logical SuperPoD size for this job to the total number of NPUs configured for the job during scheduling.

**Fault Rescheduling<a name="section84520611516"></a>**

- If no nodes in the logical SuperPoD have failed, the nodes under that logical SuperPoD must continue to be used during rescheduling.
- If some nodes in the logical SuperPoD become faulty and unavailable, nodes are selected from the physical SuperPoD where they reside, while other nodes remain unchanged.
- If the remaining nodes in the physical SuperPoD can no longer satisfy the logical SuperPoD requirements, all jobs on the logical SuperPoD are scheduled to other physical SuperPoDs.
- Nodes that have only experienced software faults may still be used during rescheduling.
- If the soft affinity feature is enabled (that is, the `super-pod-affinity` parameter is set to `soft`, which allows the job to continue being scheduled using fragmented resources in the cluster when cluster resources do not satisfy SuperPoD affinity), Pod-level rescheduling is not supported.

**MindIE Service Inference Job Scheduling<a name="section243084619505"></a>**

For MindIE Service inference jobs, the following affinity scheduling policy is added. For detailed configuration instructions of this affinity scheduling policy, see the [Configuring Instance-Level Affinity Scheduling](../../07_mindie_motor_best_practice/01_deploying_mindie_motor.md#optional-configuring-instance-level-affinity-scheduling) section.

- You can specify the `sp-block` field in the job YAML. The value of `sp-block` must be consistent with the number of job chips to ensure that the entire job is scheduled to one physical SuperPoD.

- Logical SuperPoD scheduling preferentially ensures that reserved nodes exist within the physical SuperPoD.
- For the same inference job, communication between nodes within the same physical SuperPoD uses the internal HCCS network.

- If `sp-fit` is set to `idlest`, the logical SuperPoD is scheduled to a more idle physical SuperPoD.
- If `podAffinity` is set, the logical SuperPoD is scheduled to a physical SuperPoD with more affinity Pods.
<!-- end id12 -->

<!-- npu="950" id2 -->
## Logical Rack Affinity Scheduling<a name="ZH-CN_TOPIC_0000002479386897"></a>

**Usage Instructions<a name="section_logic_frame_usage"></a>**

- The number of logical racks must be less than the number of physical rack.
- Nodes within a logical rack must be within a physical rack.
- The rank IDs of NPUs within a logical rack are consecutive.

**Normal Job Scheduling<a name="section_logic_frame_normal"></a>**

- You can specify the `ra-block` field in the job YAML to define the number of logical rack chips. The value of this field must be a power of 2. For a single node, it must match the number of chips requested by the job. For distributed scenarios, it must be an integer multiple of the node chip count, and the total number of job chips must be an integer multiple of it. If you do not specify this field, Volcano will set the logical rack size of this job to the total number of NPUs on the node during scheduling.

**Fault Rescheduling**<a name="section_logic_frame_fault"></a>

- If all nodes in the logical rack have no faults, the nodes under this logical rack must continue to be used during rescheduling.
- If some nodes in the logical rack become faulty and unavailable, nodes are selected from the physical rack they belong to, while other nodes remain unchanged.
- If the remaining nodes in the physical rack can no longer satisfy the logical rack requirements, all jobs on the logical rack are scheduled to other physical racks.
- Nodes that have only experienced software faults may still be used during rescheduling.
- If the soft affinity feature is enabled (that is, the `super-pod-affinity` parameter is set to `soft`, which allows the job to continue being scheduled using fragmented resources in the cluster when cluster resources do not satisfy SuperPoD affinity), Pod-level rescheduling is not supported.
<!-- end id2 -->
