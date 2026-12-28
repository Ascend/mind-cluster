# Third-Party Scheduler Adaptation<a name="section-third-party-scheduler"></a>

This section describes how a third-party scheduler adapts to Ascend Device Plugin and Ascend Docker Runtime to complete the scheduling and mounting of Ascend AI processors.

## Adaptation Principle<a name="section-adaptation-principle"></a>

Ascend Device Plugin reports chip, fault, and topology information to the node. Based on this information, the third-party scheduler selects the node and chips, writes the chip allocation result into the Pod annotation `huawei.com/<resource name>`, and submits it with the binding request. The service Pod reads the chips from this annotation through the Downward API and injects them into `ASCEND_VISIBLE_DEVICES`, and Ascend Docker Runtime completes the device mounting. The overall process is as follows:

1. After Ascend Device Plugin is started, it reports the following information to the node:
    - Node annotation `huawei.com/npu.base-device-infos`: basic information about the chips that actually exist on the node (JSON, where the key is the chip name, for example, `Ascend910-0`). The scheduler can use it to determine the actual number of chips on the node. For details, see [Usage of Node Annotations by Cluster Scheduling Components](../06_api/12_k8s.md#section9144358124519).
    - Node annotation `huawei.com/npu.topology`: topology relationship of the chips (slots) on the node, whose value is a two-dimensional JSON array. For example, `[[0,1],[2,3]]` indicates that chip 0 and chip 1 are more network-affine to each other, and so are chip 2 and chip 3. For details, see [npu.topology Annotation Description](../06_api/12_k8s.md#section-npu-topology).
    - Node labels `huawei.com/topotree.superpodid` and `huawei.com/topotree.rackid`: the SuperPoD ID and rack ID. For details, see [Usage of Node Labels by Cluster Scheduling](../06_api/12_k8s.md#section121401114162912).
    - ConfigMap `mindx-dl-deviceinfo-{nodeName}` (in the `kube-system` namespace): faulty chip information, whose fields include `huawei.com/<resource name>-Unhealthy`. For details, see [DeviceInfoCfg](../06_api/02_ascend_device_plugin.md#section11555858123711).
2. The third-party scheduler reads the preceding node annotations, ConfigMap, and labels to obtain the actual number of chips and the number of healthy chips on the node, and then subtracts the number of allocated chips (count the `huawei.com/<resource name>` annotations of the pods already scheduled on the node) to obtain the number of idle chips on the node.
3. The third-party scheduler reads `huawei.com/npu.topology` to obtain the affinity relationship of the chips within the node, and reads labels such as `huawei.com/topotree`, `huawei.com/topotree.superpodid`, and `huawei.com/topotree.rackid` to obtain the affinity relationship between nodes. For details, see [In-Node General Affinity Scheduling Policy](../04_usage/03_basic_scheduling/01_affinity_scheduling/03_ascend_ai_processor_based_affinity.md#section_in_node_general_affinity_scheduling_strategy) and [Multi-Level Scheduling](../04_usage/03_basic_scheduling/04_multi_level_scheduling.md).
4. The third-party scheduler selects the most appropriate node and chips based on the resource requirements of the job, the number of idle chips on each node, and the affinity topology.
5. The third-party scheduler writes the list of allocated chip IDs into the `huawei.com/<resource name>` annotation and the allocation time into the `predicate-time` annotation, and then submits the binding request, so that kube-apiserver sets both `spec.nodeName` and `metadata.annotations` of the Pod.
6. kubelet creates the Pod and calls the Allocate API of Ascend Device Plugin according to its own allocation result (the device ID passed in is randomly allocated by kubelet and may be inconsistent with the allocation result of the scheduler), and rewrites `predicate-time` to the maximum uint64 value, indicating that the Pod has been processed.
7. The service Pod injects the `huawei.com/<resource name>` annotation as `ASCEND_VISIBLE_DEVICES` through the `Downward` API. Ascend Docker Runtime reads this environment variable, mounts the corresponding chips, and mounts other necessary files.

In the preceding process, a third-party scheduler adaptation needs to focus on the following:

- The third-party scheduler writes the list of allocated chip IDs into the Pod annotation. For details, see [Third-Party Scheduler Adaptation](#section-write-annotations).
- The service Pod injects `ASCEND_VISIBLE_DEVICES` through the Downward API. For details, see [Injecting ASCEND_VISIBLE_DEVICES Through the Downward API](#section-ascend-docker-runtime).

## Third-Party Scheduler Adaptation<a name="section-write-annotations"></a>

### Obtaining Scheduling Information<a name="section-get-scheduling-info"></a>

A third-party scheduler must first obtain the chip, fault, and topology information reported by Ascend Device Plugin as the basis for allocating chips.
The sources and meanings of the information are as follows:

| Information | Source | Description |
|------|------|------|
| Basic chip information | Node annotation `huawei.com/npu.base-device-infos` | JSON, where the key is the chip name (for example, `Ascend910-0`). It can be used to obtain the chips that actually exist on the node |
| Fault information | `DeviceInfoCfg` field of the ConfigMap `mindx-dl-deviceinfo-{nodeName}` | Contains the list of faulty chips in `huawei.com/<resource name>-Unhealthy` |
| In-node topology | Node annotation `huawei.com/npu.topology` | Two-dimensional JSON array. Chips in the same sub-array are more network-affine, and are used for chip affinity scheduling |
| Inter-node topology | Node labels `huawei.com/topotree.superpodid`, `huawei.com/topotree.rackid`, and so on | SuperPoD ID, rack ID, and group ID, used for multi-level scheduling |
| Occupied chips | `huawei.com/<resource name>` annotation of the Pods already scheduled on the node | Allocation result written by the scheduler. Count this annotation of all Pods on the node to obtain the chips that are already occupied |

### Allocating Chips<a name="section-allocate-devices"></a>

The third-party scheduler allocates chips according to the following principles:

- Select only from healthy chips, filtering out the chips in the `-Unhealthy` list.
- The chip ID must exist in `huawei.com/npu.base-device-infos`, and the chips occupied by other Pods on the node must be filtered out (count the `huawei.com/<resource name>` annotations of the Pods already scheduled on the node). Select only from the remaining idle chips.
- According to `huawei.com/npu.topology`, preferentially select the chips that are more network-affine within the node; according to labels such as `huawei.com/topotree.superpodid` and `huawei.com/topotree.rackid`, preferentially select the nodes that are more network-affine within the SuperPoD or rack.

### Writing the Result into Pod Annotations<a name="section-required-annotations"></a>

| Annotation Name | Mandatory | Value Format | Description |
|--------|---------|---------|------|
| `huawei.com/<resource name>` (for example, `huawei.com/Ascend910` or `huawei.com/npu`) | Yes | String. A list of chip IDs separated by commas, for example, `Ascend910-0,Ascend910-1` or `npu-0,npu-1` | The chips allocated by the scheduler to the Pod|
| `predicate-time` | Yes | String. A nanosecond Unix timestamp in the form of a decimal unsigned integer | The basis for Ascend Device Plugin to determine the order in which chips are allocated to Pods |

For the detailed meaning of the annotations, see [Usage of Pod Annotations by Cluster Scheduling Components](../06_api/12_k8s.md#section16927154663513).

>[!NOTE]
>
>- The annotations must be submitted together with the binding request. If the annotations are updated after the Pod is bound, they may be later than the Allocate call of kubelet, causing an exception.
>- The chip ID must be a chip that actually exists on the target node, is healthy, and is not occupied. Faulty chips cannot be allocated.
>- The number of chips in the annotation must be the same as the number of NPUs requested by the Pod (full-NPU scheduling scenario).
>- `predicate-time` must increase monotonically and must not be duplicated among concurrent Pods on the same node; otherwise, Ascend Device Plugin may match the wrong Pod.
>- The value of the `huawei.com/<resource name>` annotation indicates the `davinciX` under the corresponding /dev directory. For <term>Ascend 950PR&950DT products</term>, it is the NPU ID; for other products, it is the physical ID.

## Injecting ASCEND_VISIBLE_DEVICES Through the Downward API<a name="section-ascend-docker-runtime"></a>

In the service YAML, use the Downward API to inject the Pod annotation `huawei.com/Ascend910` written by the scheduler directly as the `ASCEND_VISIBLE_DEVICES` environment variable. After reading this environment variable, Ascend Docker Runtime mounts the devices according to the chips allocated by the scheduler:

```yaml
env:
- name: ASCEND_VISIBLE_DEVICES
  valueFrom:
    fieldRef:
      fieldPath: metadata.annotations['huawei.com/Ascend910']   # The annotation name must be the same as the NPU resource name requested in resources
```

>[!NOTE]
>
>- Make sure that Ascend Docker Runtime is installed on the node and correctly configured as the container runtime.
>- The annotation name must be the same as the NPU resource name requested in `resources.requests/limits` of the Pod; otherwise, the environment variable is empty and the devices cannot be mounted.

## Verification<a name="section-verification"></a>

1. Check the Pod annotations to confirm the chip information written by the scheduler.

    ```shell
    kubectl describe pod <pod-name> -n <namespace>
    ```

    The command output is as follows:

    ```output
    Annotations:  huawei.com/Ascend910: Ascend910-0,Ascend910-1
                  predicate-time: 18446744073709551615
    ```

2. Access the container to verify NPU availability.

    ```shell
    kubectl exec -it <pod-name> -n <namespace> -- /bin/bash
    ```

    Run the following command in the container to view the environment variable:

    ```shell
    echo $ASCEND_VISIBLE_DEVICES
    ```

    The following command output indicates that the current container is allocated chip 0.

    ```output
    0
    ```

    Run the following command to view the device nodes:

    ```shell
    ls /dev/davinci*
    ```

    The command output is as follows:

    ```output
    /dev/davinci0 /dev/davinci_manager
    ```

## Constraints and Precautions<a name="section-constraints"></a>

- Ascend Device Plugin must be started with `-volcanoType=true`. For parameter details, see [Parameter Description](./00_installation_deployment/00_manual_installation/04_ascend_device_plugin.md#section479917441223).
- Ascend Device Plugin is responsible for reporting node chip, fault, and topology information, but not for cross-node scheduling, resource accounting, or preemption. The number of available chips on a node, job queuing, and Gang scheduling must be implemented by the third-party scheduler.
- If an annotation is missing or incorrectly formatted, the `ASCEND_VISIBLE_DEVICES` injected through the Downward API is empty or the chip ID is invalid. In that case, the Pod cannot mount NPU devices and remains in the `ContainerCreating` state with retries. You can check the kubelet and Ascend Docker Runtime logs to locate the problem.
