# Multi-level Scheduling<a name="ZH-CN_TOPIC_000000987564duoji"></a>

This chapter describes the implementation principles of the multi-level scheduling feature and the configuration process on the cluster side and on the job side.

## Before You Start<a name="ZH-CN_TOPIC_0000002511987564duoji"></a>

**Prerequisites<a name="section52051339787duoji"></a>**

Before using the multi-level scheduling feature in command-line scenarios, ensure that the following components are installed. If they are not installed, refer to [Installation and Deployment](../../03_installation_guide/02_installation/00_helm_installation.md) for instructions. The multi-level scheduling feature supports only Volcano as the scheduler; other schedulers are not supported.

- Volcano
- Ascend Device Plugin
- Ascend Docker Runtime
- Ascend Operator (mandatory for AscendJob)
- ClusterD
- NodeD
- Infer Operator (mandatory for InferServiceSet jobs)

**Usage<a name="section179431435174811duoji"></a>**

- Using via command line: Install cluster scheduling components and use the multi-level scheduling feature through the command line.
- Using after integration: Integrate cluster scheduling components into an existing third-party AI platform or an AI platform developed based on these components.

**Usage Notes<a name="section577625973520duoji"></a>**

The multi-level scheduling feature only supports distributed jobs whose job Pod replicas are configured with full-node NPU resources. Distributed jobs without full-node NPU resources are not supported.

**Supported Product Forms<a name="section169961844182917duoji"></a>**

- Atlas 900 A3 SuperPoD
- Atlas 9000 A3 SuperPoD

**Usage Process**

For the process of using the multi-level scheduling feature through the command line, see [Figure 1](#fig2425249866601duoji).

**Figure 1** Usage flow<a name="fig2425249866601duoji"></a>

![Multi-level scheduling usage flow: install the cluster scheduling components, configure the node network topology labels and Volcano startup parameters, then prepare the job YAML and submit the job](../../../figures/scheduling/multi-level-scheduling-process.PNG)

## Implementation Principles<a name="ZH-CN_TOPIC_0000002479387150duoji"></a>

Multi-level scheduling is an advanced scheduling strategy within the ascend-for-volcano plugin, designed specifically for NPU clusters with complex network topologies. Through an innovative resource tree structure and intelligent scheduling algorithms, it abstracts cluster resources into a multi-level hierarchy, providing NPU clusters with efficient, flexible, and reliable scheduling capabilities. This feature is particularly suitable for large-scale distributed training jobs, as it can schedule jobs based on actual network-level affinity, improving cluster resource utilization.

**Core Concepts**

- Resource tree: Foundation of multi-level scheduling, which organizes cluster resources according to physical or logical hierarchies.

  - Root: Represents the resources of the entire cluster that belong to the same topology network. A single multi-level scheduling job can only be scheduled to a single topology network.
  - Intermediate nodes: Represent resource aggregation at different levels (such as racks, switches, etc.).
  - Leaf nodes: Represent specific computing resources (servers).

  For the network levels in the resource tree, refer to the `HyperNode` definition in Volcano's [Network Topology Aware Scheduling](https://volcano.sh/en/docs/network_topology_aware_scheduling/) feature.

  **Figure 2** Resource tree example<a name="fig69396965487duoji"></a>

  ![Resource tree example with three layers of switches S0 to S6 in cascade: node0 and node1 belong to the same switch S0 and have the highest communication efficiency, while node0 and node4 communicate across three layers of switches and have the lowest communication efficiency](../../../figures/scheduling/resource_tree.PNG)

  - The first-layer switches S0-S3 are directly connected to the worker nodes.
  - The second-layer switch S4 is connected to switches S0 and S1, and S5 is connected to switches S2 and S3.
  - The third-layer switch S6 is connected to switches S4 and S5.

  In the preceding sample structure:

  - node0 and node1 both belong to S0, so they have the highest communication efficiency.
  - Communication between node0 and node2 requires passing through the Layer-2 switch, resulting in lower communication efficiency.
  - Communication between node0 and node4 requires passing through the Layer-3 switch, resulting in the lowest communication efficiency.

  The actual hardware networking mode can be mapped to one or more tree structures for subsequent job scheduling. For details on resource tree configuration in multi-level scheduling scenarios, see [Configuring Volcano Startup Parameters](#configuring-volcano-startup-parameters).

- Job tree: Represents the multi-level resource requirements of a job.

  - Each layer corresponds to a level of the resource tree.
  - The size of each layer indicates the number of resource nodes required at that level.
  - The job tree reflects the distributed topology requirements of the job.

- Scheduling tree: A temporary structure built on the resource tree to execute scheduling algorithms.

  - Contains scheduling information such as the allocability and fragmentation score of resource nodes.
  - Supports resource reservation and fragmentation optimization.
  - The scheduling tree is the primary object operated on by the scheduling algorithm.

**Scheduling Process**

- Job validation phase

  Before scheduling begins, the system validates the job:

  1. Check NPU resource requirements: Ensure that the distributed job requests complete node NPU resources.
  2. Verify multi-level configuration: Parse and verify that the job's tiered configuration is valid.

- Resource tree construction phase

  1. Collect healthy nodes: Filter out available NPU nodes.
  2. Build resource tree: Build a multi-level resource tree based on the nodes' topology labels.

- Scheduling execution phase

  1. Create a scheduling tree: Create a scheduling tree based on the resource tree and add scheduling-related attributes.
  2. Initialize nodes: Calculate the number of assignable jobs and the fragmentation score for each node.
  3. Execute the scheduling algorithm:

     - Prioritize scheduling using non-reserved resources. If scheduling fails, attempt to use reserved resources for scheduling.
     - Select the scheduling scheme with the lowest fragmentation score.

  For the detailed configuration method and scheduling effect, see [Configuration Example](#configuration-example).

## Using via Command Line (Volcano) <a name="ZH-CN_TOPIC_0000002479227158duoji"></a>

>[!NOTE]
>
>The multi-level scheduling feature is configured based on full-NPU scheduling.

### Creating an Image <a name="ZH-CN_TOPIC_0000002479227164duoji"></a>

For details, see [Creating an Image](./03_full_npu_scheduling.md#image-creation).

### Script Adaptation <a name="ZH-CN_TOPIC_0000002511347097duoji"></a>

For details, see [Script Adaptation](./03_full_npu_scheduling.md#script-adaptation).

### Configuring Volcano Startup Parameters<a name="ZH-CN_TOPIC_000000251196358duoji"></a>

In `volcano-v{version}.yaml`, configure the Volcano startup parameters based on the actual network cluster topology.

```yaml
...
data:
  volcano-scheduler.conf: |
...
    configurations:
      - name: init-params
        arguments: {"grace-over-time":"900","presetVirtualDevice":"true","nslb-version":"1.0","shared-tor-num":"2","useClusterInfoManager":"false","self-maintain-available-card":"true","super-pod-size": "128","reserve-nodes": "2","forceEnqueue":"true","resource-level-config": '{"default":  {"level1": {"label": "huawei.com/topotree.superpodid", "reservedNode": 1}, "level2": {"label": "huawei.com/topotree.groupid"}}}'}
...
```

The preceding example shows the configured topology tree `default`. The node label corresponding to the network level1 is `huawei.com/topotree.superpodid`, the number of reserved nodes in each level1 node group is `1`, and the node label corresponding to the network level2 is `huawei.com/topotree.groupid`. Volcano obtains the network topology information of nodes in the cluster through node labels.

>[!NOTE]
>
>If the above configurations are modified after Volcano is started, you need to re-run the `kubectl apply volcano-v{version}.yaml` command and restart the Pods of Volcano for the configurations to take effect.

### Configuring Node Network Topology Labels<a name="ZH-CN_TOPIC_00000025666duoji"></a>

Node labels are used to identify the node network hierarchy and need to be configured by users based on the actual network topology in the cluster.
Ascend Device Plugin automatically obtains the valid SuperPoD ID corresponding to the node through the Ascend hardware driver and adds it to the `huawei.com/topotree.superpodid` label after Ascend Device Plugin starts.

Users can add labels to nodes in the following ways:

- [Adding Node Labels Manually](#adding-node-labels-manually)
- [Adding Node Labels via Script](#adding-node-labels-via-script)

The keys and values of the labels required on the node are as follows:

- Use `huawei.com/topotree` as the key of the node label, and the name of the network topology tree in the Volcano Scheduler startup parameter configuration as the value. The Ascend Volcano plugin will classify nodes with the same `huawei.com/topotree` label value into the same topology tree during job scheduling. If the `huawei.com/topotree` label is not configured on a node, Volcano will, by default, consider the node as belonging to the default topology tree during scheduling.
- The value of the `label` field in the network layer definition configured in the Volcano Scheduler topology startup parameter configuration serves as the key, and the node's ID in the physical network layer serves as the value. The value must be unique within the cluster.

#### Adding Node Labels Manually

Add labels to cluster nodes using the `kubectl` command or the K8s API. For details, see the [K8s community documentation](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/).

#### Adding Node Labels via Script

Manually adding node labels using `kubectl` commands is inefficient and error-prone. To address this, MindCluster provides an automated deployment script for adding node labels, replacing tedious manual operations. Users only need to provide basic label configuration information, and the script will automatically complete the addition or removal of node labels using `kubectl` commands.

**Prerequisites**

- Python is installed in the environment.
- A KubeConfig file and the kubectl binary tool are available, and the kubectl tool can communicate normally with the K8s cluster.
- The CSV configuration file is ready.

**Procedure**

1. Obtain the source code from the `MindCluster-Samples` repository and go to the `multilevel-label-tool` directory.

    ```shell
    git clone https://gitcode.com/Ascend/mindcluster-deploy.git && cd mindcluster-deploy/multilevel-label-tool
    ```

2. (Optional) Create and activate a Python virtual environment. This allows different Python projects to use different versions of libraries without interfering with each other.

    ```shell
    python -m venv venv && source venv/bin/activate
    ```

    Use Python or Python3 depending on the actual environment.

3. Install dependencies.

    ```shell
    pip install -r requirements.txt
    ```

4. Prepare the network configuration file.

   The configuration file is in CSV format. The first row of the header contains nodeName and the node label key in sequence. Each subsequent row contains the node name and node label value in the cluster. The following is an example:

    ```csv
    nodeName,huawei.com/topotree,huawei.com/topotree.groupid
    node0,default,0
    node1,default,0
    ...
    node192,default,1
    node193,default,1
    ...
    ```

   For the Atlas 9000 A3 SuperPoD, you can generate a network configuration CSV file by using a script together with an LLD document in XLSX format. The command is as follows:

    ```shell
    python3 lld_parser.py --input {LLD file path}  --output {Generated csv configuration file path} --topotree-name default
    ```

    If the following information is displayed, the configuration file has been generated successfully.

    ```output
    ...
    CSV file successfully generated: {Generated csv configuration file name}
    ...
    ```

5. Run the script to add node labels.

    ```shell
    python3 label-tool.py apply --config-path {csv configuration file path}
    ```

    If the following information is displayed, the node labels have been added successfully.

    ```output
    Adding labels completed successfully!
    ```

>[!NOTE]
>For other detailed instructions, see the `-h` parameter of each script or the README in the `multilevel-label-tool` directory.

### Configuration Example<a name="section1674351750duoji"></a>

For multi-level scheduling, level information must be configured separately on the cluster side and the job side: the cluster side describes network levels through node labels (which nodes are close to each other), and the job side declares the level requirements of Pods through annotations (which Pods need to be placed close together). The scheduler matches the two. This section uses an eight-node cluster and a four-node training job (four replicas in total, with each Pod requesting eight NPUs) as an example to describe the entire process from configuration to scheduling result in three steps.

**Step 1: Configure Network Levels on the Cluster Side (Node Labels and Volcano Startup Parameters)**

The cluster contains eight nodes, which are divided into two SuperPoD levels (`superpodid 0` and `superpodid 1`). All nodes belong to the same group ID (`groupid 0`). Assume that the node labels are as follows:

|Node|huawei.com/topotree|huawei.com/topotree.superpodid|huawei.com/topotree.groupid|
|--|--|--|--|
|node0 to node3|default|0|0|
|node4 to node7|default|1|0|

node0 to node3 belong to `superpodid 0` and are directly interconnected through the first-layer switch, providing the highest communication efficiency. node4 to node7 belong to `superpodid 1`. Communication between the two groups of nodes must pass through an upper-layer switch, resulting in lower communication efficiency.

In `volcano-v{version}.yaml`, define the node label corresponding to each network level through the `resource-level-config` parameter:

```yaml
...
data:
  volcano-scheduler.conf: |
...
    configurations:
      - name: init-params
        arguments: {"resource-level-config": '{"default":  {"level1": {"label": "huawei.com/topotree.superpodid", "reservedNode": 1}, "level2": {"label": "huawei.com/topotree.groupid"}}}'}
...
```

- level1: The network level closest to the nodes. Node groups are divided using the `superpodid` label. One node is reserved in each level1 node group (`reservedNode: 1`), that is, node3 and node7 are reserved nodes, which participate in scheduling only when other resources are insufficient.
- level2: A higher-layer network aggregation. Node groups are divided using the `groupid` label.

>[!NOTE]
>
>The number of levels must be consistent with the actual networking depth of the cluster. Multiple levels such as level1, level2, and level3 can be defined, and the levels must start from level1 and be consecutive. In this example, the networking has two layers, so only two levels are configured.

**Step 2: Configure Level Requirements on the Job Side (Job YAML Annotations)**

The YAML annotation configuration of a four-node job (four replicas in total) is as follows:

```yaml
annotations:
  huawei.com/schedule_policy: multilevel # Configures the scheduling policy as multilevel scheduling policy
  huawei.com/affinity-config: level1=2,level2=4 # Configures the network group size for different levels according to the actual needs of the job
```

For the complete job YAML configuration, see [pytorch_multinodes_acjob_super_pod_multilevel.yaml](https://gitcode.com/Ascend/mindcluster-deploy/tree/master/samples/train/basic-training/multilevel/pytorch_multinodes_acjob_super_pod_multilevel.yaml).

In `affinity-config`, the number after `level` indicates the network level sequence number, and the number after the equal sign indicates how many Pods are grouped together within the network at that level. In this example:

- level1=2: Every two Pods form a close-knit group, and the Pods in the group must be placed under the same `superpodid`.
- level2=4: Four Pods form a large group, and the Pods in the group must be placed under the same `groupid`.

The job tree obtained after the preceding annotations are expanded is as follows. The job tree describes the communication structure of the job: Pods in the same level1 group communicate most frequently and must be directly connected through the first-layer switch. Pods in different level1 groups but the same level2 group do not communicate very frequently and are allowed to pass through an upper-layer switch.

```text
Job tree (what the job requires)
root (4 Pods)
└── level2 group (4 Pods, must be in the same groupid)
    ├── level1 group A (2 Pods, must be in the same superpodid) → Pod 1, Pod 2
    └── level1 group B (2 Pods, must be in the same superpodid) → Pod 3, Pod 4
```

In addition, the number of NPUs requested by each Pod must be consistent with the maximum number of NPUs on the node ("huawei.com/Ascend910: 8" in this example).

**Step 3: The Scheduler Matches the Job Tree with the Resource Tree (Scheduling Result)**

The scheduler collects healthy nodes to build a resource tree and attaches scheduling attributes (number of assignable jobs, reservation flag, and fragmentation score) to it to form a scheduling tree. The scheduling tree is the operation object of the scheduling algorithm:

```text
Resource tree (what the cluster has)
root (default topology tree, groupid=0, 8 nodes in total)
├── superpodid=0 (level1 node group, 4 nodes)
│   ├── node0 (8 NPUs, idle)
│   ├── node1 (8 NPUs, idle)
│   ├── node2 (8 NPUs, idle)
│   └── node3 (8 NPUs, idle, reserved node)
└── superpodid=1 (level1 node group, 4 nodes)
    ├── node4 (8 NPUs, idle)
    ├── node5 (8 NPUs, idle)
    ├── node6 (8 NPUs, idle)
    └── node7 (8 NPUs, idle, reserved node)
```

The scheduler traverses the scheduling tree to find a placement scheme that allows the job tree to fit completely. In this example, the job tree requires that "4 Pods belong to `groupid 0` and every 2 Pods belong to the same `superpodid`". The candidate schemes that satisfy the constraints are as follows:

|Candidate Scheme|Placement of Pod 1 and Pod 2|Placement of Pod 3 and Pod 4|
|--|--|--|
|Scheme 1|node0 and node1 (superpodid 0)|node4 and node5 (superpodid 1)|
|Scheme 2|node0 and node1 (superpodid 0)|node4 and node6 (superpodid 1)|
|Scheme 3|node0 and node2 (superpodid 0)|node5 and node6 (superpodid 1)|
|...|...|...|

After scheduling, two idle nodes remain in both `superpodid 0` and `superpodid 1` for each candidate scheme, and the fragmentation score (which measures how scattered the remaining resources are) is the same. The scheduler selects nodes based on node priority. Eventually, Pod 1 and Pod 2 are scheduled to node0 and node1, and Pod 3 and Pod 4 are scheduled to node4 and node5.

If the cluster is partially occupied by other jobs (for example, node1 and node2 are fully occupied), the only idle non-reserved node left in `superpodid` 0 is node0, which cannot accommodate a level1 group alone (two nodes are required). Therefore, one level1 group can be scheduled only by using node0 and the reserved node node3, and the other level1 group preferentially uses the non-reserved nodes node4 and node5. Only when the number of idle non-reserved nodes is insufficient does the scheduler include reserved nodes in scheduling.

If the annotation is changed to "level1=4,level2=4", the job tree requires that all four Pods belong to the same `superpodid`, and the scheduling result changes to node0 to node3. All Pods are directly connected through the first-layer switch, providing the highest communication efficiency. You can select an appropriate level configuration based on the job requirements for scale and communication performance.

**Configuration Verification Failure Example**

If the total number of job replicas is 4 but "level1=1,level2=3" is configured, the total number of job replicas must be an integer multiple of all level values (4 is not an integer multiple of 3). As a result, verification fails in the job verification phase and the scheduler rejects the job. Based on the verification failure information in the scheduler log, you can check whether the level configuration of `affinity-config` meets the following requirements:

- When a job has more than one level, the value of level n must be an integer multiple of n-1.
- The total number of job replicas must be an integer multiple of all levels.
- The job level configuration must start from level1 and be consecutive in ascending order.

### Preparing the Job YAML<a name="ZH-CN_TOPIC_000000296583duoji"></a>

#### Select a YAML Example<a name="ZH-CN_TOPIC_0000002479duoji"></a>

Multi-level scheduling jobs are configured additionally on top of full-NPU scheduling. The following YAML examples illustrate this.

**Table 1** YAML examples

<a name="table57051049102614duoji"></a>
<table><thead align="left"><tr><th class="cellrowborder" valign="top" width="8.799999999999999%" id="mcps1.2.7.1.1"><p>Job Type</p>
</th>
<th class="cellrowborder" valign="top" width="11.65%" id="mcps1.2.7.1.3"><p>Training Framework</p>
</th>
<th class="cellrowborder" valign="top" width="39.269999999999996%" id="mcps1.2.7.1.4"><p>YAML File Name</p>
</th>
<th class="cellrowborder" valign="top" width="10.280000000000001%" id="mcps1.2.7.1.5"><p>Description</p>
</th>
<th class="cellrowborder" valign="top" width="15%" id="mcps1.2.7.1.6"><p>Link</p>
</th>
</tr>
</thead>
<tbody><tr id="row570610499268"><td class="cellrowborder" rowspan="2" valign="top" width="8.799999999999999%" headers="mcps1.2.7.1.1 "><p>Ascend Job</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p><span>PyTorch</span></p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>pytorch_multinodes_acjob_super_pod.yaml</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="10.280000000000001%" headers="mcps1.2.7.1.5 "><p id="p3707749162616"><a name="p3707749162616"></a><a name="p3707749162616"></a>The example defaults to a two-node job.</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="15%" headers="mcps1.2.7.1.6 "><p><a href="https://gitcode.com/Ascend/mindcluster-deploy/tree/release_v26.3.0/samples/train/basic-training/without-ranktable
">Get YAML</a></p>
</td>
</tr>
<tr id="row7707164912262"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p><span>MindSpore</span></p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>mindspore_multinodes_acjob_super_pod.yaml</p>
</td>
</tr>
</tbody>
</table>

#### YAML Parameter Description<a name="ZH-CN_TOPIC_000000251196386duoji"></a>

This section only provides the YAML parameters required for multi-level scheduling. For detailed YAML parameter descriptions, see [acjob YAML Description](../../06_api/15_yaml_configuration.md).

**Table 2** YAML parameter description

<a name="table159746356276duoji"></a>

|Parameter|Value|Description|
|--|--|--|
|`huawei.com/schedule_policy`|multilevel|A multi-level scheduling job must specify this unique scheduling policy.|
|`huawei.com/affinity-config`|<p>level1=x,level2=y,...</p><p>Where x, y... are the subjob sizes at the corresponding network levels.</p>|<p>Configures the affinity levels for multi-level scheduling of the job. For the value meaning and scheduling effect, see [Configuration Example](#configuration-example).</p><p>The format must be a concatenation of strings in the style of leveli=ni, separated by commas. Here, i is the network level sequence number, and ni is the number of replicas for the subjob at that network level. For example, for a job with a total of 8 replicas, "level1=2,level2=4" means that every 2 Pods in the job are assigned to nodes with the same level1 label, and every 4 Pods are assigned to nodes with the same level2 label.</p><p>The network level configuration must meet the following requirements:<ul><li>When the job has more than one level, the value of level n must be an integer multiple of n-1.</li><li>The total number of job replicas must be an integer multiple of all levels.</li><li>The level configuration must start from level1 and be consecutive in ascending order.</li></ul></p>|

#### Configuring YAML<a name="ZH-CN_TOPIC_00000025113471duoji"></a>

This section guides users on how to configure the job YAML for the multi-level scheduling feature. Taking `pytorch_multinodes_acjob_super_pod.yaml` as an example, create a multi-level scheduling training job on the Atlas 9000 A3 SuperPoD. The modification example is as follows.

<pre codetype="yaml">
apiVersion: mindxdl.gitee.com/v1
kind: AscendJob
metadata:
  name: default-test-pytorch
  labels:
    framework: pytorch    # Framework type
    ring-controller.atlas: ascend-{xxx}b  # Identifies the product type
    podgroup-sched-enable: "true"  # Only configured when the cluster uses the openFuyao customized Kubernetes and volcano-ext components. When set to the string "true", batch scheduling is enabled; when set to any other string, batch scheduling does not take effect and normal scheduling is used; if this parameter is not configured, batch scheduling does not take effect and normal scheduling is used.
  annotations:
    <strong>huawei.com/schedule_policy: multilevel # Configures the scheduling policy as multilevel scheduling policy</strong>
    <strong>huawei.com/affinity-config: level1=2,level2=4 # Configures the network group size for different levels according to the actual needs of the job</strong>
spec:
  schedulerName: volcano  # Takes effect when the Ascend Operator component's startup parameter enableGangScheduling is set to true
  runPolicy:
    ttlSecondsAfterFinished: 30 # TTL (time to live) after the job is completed.
    schedulingPolicy:    # Takes effect when the Ascend Operator component's startup parameter enableGangScheduling is set to true
      minAvailable: 8     # Total number of job replicas
      queue: default  # Queue to which the job belongs
  successPolicy: AllWorkers     # Prerequisite for job success
  replicaSpecs:
    Master:
      replicas: 1   # Number of job Master replicas, can only be 1
      restartPolicy: Never
      template:
        metadata:
          labels:
            ring-controller.atlas: ascend-{xxx}b
        spec:
          nodeSelector:
            example-key: example-value    # Example value; users can configure nodeSelector according to scheduling intent
          containers:
          - name: ascend  # Must be "ascend", cannot be modified
            image: pytorch-test:latest      # Training base image
            imagePullPolicy: IfNotPresent
            env:
...
              - name: ASCEND_VISIBLE_DEVICES     # Used by Ascend Docker Runtime
                valueFrom:
                  fieldRef:
                    fieldPath: metadata.annotations['huawei.com/Ascend910']
...
            ports:                     # Distributed training collective communication ports
              - containerPort: 2222         # Determined by user
                name: ascendjob-port        # Do not modify
            resources:
              limits:
                huawei.com/Ascend910: 8   # Number of chips requested by the job; for multilevel scheduling jobs, this must match the maximum number of NPUs per node
              requests:
                huawei.com/Ascend910: 8   # Must match the limits value
...
    Worker:
      replicas: 7   # Number of job worker replicas; configure according to actual requirements
      restartPolicy: Never
      template:
        metadata:
          labels:
            ring-controller.atlas: ascend-{xxx}b
        spec:
          nodeSelector:
            example-key: example-value    # Optional value; users can configure nodeSelector according to actual needs
          containers:
          - name: ascend  # Must be "ascend", cannot be modified
            image: pytorch-test:latest      # Training base image
            imagePullPolicy: IfNotPresent
            env:
...
              - name: ASCEND_VISIBLE_DEVICES     # Used by Ascend Docker Runtime
                valueFrom:
                  fieldRef:
                    fieldPath: metadata.annotations['huawei.com/Ascend910']
...
            ports:                     # Distributed training collective communication ports
              - containerPort: 2222         # Determined by user
                name: ascendjob-port        # Do not modify
            resources:
              limits:
                huawei.com/Ascend910: 8   # Number of chips requested by the job; for multilevel scheduling jobs, this must match the maximum number of NPUs per node
              requests:
                huawei.com/Ascend910: 8   # Must match the limits value
</pre>

If you need to configure CPU and memory resources, or modify the mount paths of training scripts and code, see the corresponding steps in [Configuring YAML](./03_full_npu_scheduling.md#configuring-yaml).

### Delivering a Job

For details, see [Delivering a Job](./03_full_npu_scheduling.md#delivering-a-job).

### Viewing Job Progress

For details, see [Viewing Job Progress](./03_full_npu_scheduling.md#viewing-job-progress).

### Viewing Job Scheduling Results

For details, see [Viewing Job Scheduling Results](./03_full_npu_scheduling.md#viewing-full-npu-scheduling-results).

### Deleting a Job

For details, see [Deleting a Job](./03_full_npu_scheduling.md#deleting-a-job).

## Using After Integration

This section requires you to be familiar with programming and development, and to have some understanding of K8s. If you already have your own AI platform or want to develop an AI platform based on cluster scheduling components, complete the following:

1. Find the corresponding K8s [official API library](https://github.com/kubernetes-client) based on the programming language.
2. Create, query, and delete jobs based on the K8s official API library.
3. When creating, querying, or deleting jobs, you need to convert the content of the [sample YAML](#preparing-the-job-yaml) into objects defined in the K8s official APIs, and send them to the K8s API Server through the official API, or convert the YAML content into JSON format and send it directly to the K8s API Server.
