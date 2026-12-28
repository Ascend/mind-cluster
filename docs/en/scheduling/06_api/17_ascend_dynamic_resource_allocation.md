# Ascend Dynamic Resource Allocation<a name="ZH-CN_TOPIC_0000002511426dra"></a>

The Ascend Dynamic Resource Allocation (Ascend DRA) component developed  is based on the K8s Dynamic Resource Allocation mechanism. It runs on each compute node as a kubelet plugin and is responsible for enumerating the NPU devices on the node, reporting ResourceSlices to the API Server, and completing the Prepare/Unprepare of ResourceClaims driven by kubelet. This document describes its health check interfaces and the reported ResourceSlice format.

## Health Check<a name="section_dra_healthz"></a>

Ascend DRA starts a built-in HTTP health probe service, which is used by the K8s livenessProbe mechanism to detect the component liveness status. The probe service is decoupled from the service logic, uses a dedicated port, and supports both HTTP and HTTPS.

**Table 1** Health probe interfaces

<a name="table_dra_healthz_interface"></a>

| Item | Description |
|------|------|
| Path | `/` |
| Method | GET |
| Default port | 11258 |
| Protocol | HTTP (HTTPS when the `--tls-cert-file` and `--tls-private-key-file` parameters are correctly configured) |
| Request throttling | 1 QPS, with a burst limit of 5; 429 is returned when the limit is exceeded |

**Table 2**  Response description

<a name="table_dra_healthz_response"></a>

| Status Code | Trigger Condition | Description |
|--------|---------|------|
| 200 OK | The component is running properly | The response body is `ok` |
| 404 Not Found | The request path is not `/` | The probe responds only to the root path |
| 405 Method Not Allowed | The request method is not GET | K8s livenessProbe uses GET by default, so this is not triggered normally |
| 429 Too Many Requests | The request frequency exceeds the throttling threshold | For the throttling configuration, see [Table 1](#table_dra_healthz_interface) |
| 503 Service Unavailable | A custom health check callback is registered and the check fails | The response body contains the specific error information in the format `unhealthy: <error>` |

Ascend DRA has a built-in health check callback `draHealthChecker`, which returns "healthy" as long as the plugin process is reachable. Therefore, the probe always returns 200 under normal conditions.

**Table 3**  Health probe startup parameters

<a name="table_dra_healthz_flags"></a>

| Parameter | Meaning | Default Value |
|------|------|--------|
| --enable-healthz | Whether to enable the health check service | false |
| --healthz-address | Listening port of the health check service, value range [1025, 65535] | 11258 |
| --tls-cert-file | Path of the HTTPS certificate file. It must be configured together with --tls-private-key-file, or both must be left empty | Empty |
| --tls-private-key-file | Path of the HTTPS private key file. It must be configured together with --tls-cert-file, or both must be left empty | Empty |

> [!NOTE]
> `--enable-healthz` is set to `false` by default, and it must be explicitly enabled in the image startup command. The recommended configuration is `--enable-healthz=true --healthz-address=11258`.

**K8s livenessProbe configuration example:**

```yaml
livenessProbe:
  httpGet:
    path: /
    port: 11258
    scheme: HTTP
  failureThreshold: 3
  periodSeconds: 10
```

## ResourceSlice Reporting Format<a name="section_dra_resourceslice"></a>

When Ascend DRA is started, it enumerates all NPU devices on the node and assembles `DriverResources` as required by the K8s resource API (`resource.k8s.io/v1`), which is published as a ResourceSlice object in the cluster through the kubelet plugin Helper. Each node corresponds to one Pool, and the Pool name is the `NodeName` of the node. Each Pool contains one Slice, and the Slice contains all NPU devices on the node.

> [!NOTE]
> Reporting chip and network health attributes and filtering whole cards by healthy DeviceClass are currently proof-of-concept (POC) features of Ascend DRA.

The chip and network health attributes reported for the first time are both `Healthy`. For nodes with <term>Ascend 950PR&950DT products</term> deployed, DRA performs the first health check immediately when fault detection starts. Subsequent checks are triggered in advance by fault event subscription notifications, or 5 seconds after the previous check ends. DRA updates the two attributes according to the check result. A faulty device is still retained in the device list, and health filtering is performed by DeviceClass.

Table 4 describes the general fields of the ResourceSlice object. Each ResourceSlice is itself a Slice object, and devices and their attributes are directly under `spec.devices`. For `chipHealth` and `networkHealth` used in health filtering, see [Table 5](#table_dra_device_attributes).

**Table 4** ResourceSlice object description

<a name="table_dra_resourceslice"></a>

| Name | Meaning | Description |
|--|--|--|
| spec.nodeName | Name of the node that reports this ResourceSlice | Obtained from the `NODE_NAME` environment variable of the DRA container. |
| spec.driver | DRA driver name | Fixed value `npu.huawei.com`. |
| spec.pool.name | Resource pool name | Equal to the NodeName of the node. Each node exclusively occupies one Pool. |
| spec.pool.generation | Resource pool generation | Maintained by the kubelet plugin Helper. When the device attributes of a single Slice are updated, the current generation can be retained. |
| spec.pool.resourceSliceCount | Number of Slices | The current resource pool contains one Slice. |
| spec.devices | Device list | NPU devices enumerated on the node. |
| spec.devices[].name | Device name | The name of a full NPU is in the format `npu-<phyID>`, for example `npu-0` and `npu-12`. |
| spec.devices[].attributes | Device attributes | Set of device attributes. For details, see [Table 5](#table_dra_device_attributes). |

**Table 5** Device.attributes description

<a name="table_dra_device_attributes"></a>

| Attribute Name | Type | Meaning | Description |
|--|--|--|--|
| type | string | Device type | Fixed value `npu`. |
| physicId | int | Device physical ID | Obtained from the return value of GetPhysicIDFromLogicID of the device manager, consistent with the DeviceName suffix. |
| chipName | string | Chip name | Obtained from the return value of GetChipInfo of the device manager. If the acquisition fails, the value is an empty string, but the attribute is still reported. |
| deviceKind | string | Device form | An unsliced full NPU is `physical-npu`. |
| chipHealth | string | Chip health status | Determined by the highest effective fault level of the chip plane and the UB superplane. If neither type of fault exists, or the highest level is `NotHandleFault` or `SubHealthFault`, the value is `Healthy`. If the highest level is `PreSeparateNPU`, the device is `Healthy` when an allocation for which Prepare has been completed exists, and `Unhealthy` after the allocation is released. Other levels indicate `Unhealthy`. |
| networkHealth | string | Network health status | Determined by the highest effective fault level of the parameter plane. If no parameter plane fault exists, or the highest level is `NotHandleFault`, the value is `Healthy`. Other levels indicate `Unhealthy`. |

DeviceClass accesses these attributes through `device.attributes['npu.huawei.com']`. `npu-chip-healthy.huawei.com` is used to filter full NPUs with healthy chips, and `npu-all-healthy.huawei.com` is used to filter full NPUs whose chips and networks are both healthy.

**ResourceSlice example:**

The following example shows a ResourceSlice reported by a node with two NPUs (some fields automatically filled by the cluster are omitted):

```yaml
apiVersion: resource.k8s.io/v1
kind: ResourceSlice
metadata:
  name: 00000-npu.huawei.com-node-alpha-1a2b3
spec:
  nodeName: node-alpha
  driver: npu.huawei.com
  pool:
    name: node-alpha
    generation: 1
    resourceSliceCount: 1
  devices:
  - name: npu-0
    attributes:
      type: {string: npu}
      physicId: {int: 0}
      chipName: {string: Ascend950DT}
      deviceKind: {string: physical-npu}
      chipHealth: {string: Healthy}
      networkHealth: {string: Healthy}
  - name: npu-1
    attributes:
      type: {string: npu}
      physicId: {int: 1}
      chipName: {string: Ascend950DT}
      deviceKind: {string: physical-npu}
      chipHealth: {string: Healthy}
      networkHealth: {string: Unhealthy}
```

> [!NOTE]
> A ValidatingAdmissionPolicy is also deployed in the cluster to restrict each DRA Pod to modifying only the ResourceSlice corresponding to its own node, preventing cross-node miswrites. For details, see `resourceslices-policy-ascend-dra-driver` in the deployment file `ascend-dra-driver.yaml`.

## Node Fault Annotations<a name="section_dra_node_fault_annotations"></a>

> [!NOTE]
> Reporting fault details through node annotations is currently a proof-of-concept (POC) feature of Ascend DRA.

DRA publishes fault details through `metadata.annotations` of the Node object. Device health attributes in ResourceSlice are used for scheduling filtering, while node annotations are used to view fault codes and fault levels.

| Annotation Key | Value and Description |
|--|--|
| `huawei.com/npu.unhealthy` | List of device names whose chip health status is `Unhealthy`, separated by commas (`,`). If no such device exists, an empty string is written. |
| `huawei.com/npu.fault` | A string in JSON array format. Devices are grouped by fault type, with one entry for each group. If no active fault exists, `[]` is written. |

The fault details contain the following fields.

| Field | Type | Description |
|--|--|--|
| `fault_type` | string | `CardNetworkUnhealthy` for parameter plane faults, and `CardUnhealthy` for chip plane and UB superplane faults. Faults without plane information are classified as `CardUnhealthy`. |
| `device_name` | string | Same as `spec.devices[].name` in ResourceSlice. For a full NPU, the format is `npu-<phyID>`. |
| `fault_level` | string | Highest effective rescheduling level of the device. For `CardUnhealthy`, it is the highest level among chip plane and UB superplane faults; for `CardNetworkUnhealthy`, it is the highest level among parameter plane faults. |
| `fault_code` | string | Fault codes in this group, separated by commas (`,`). Fault codes are in uppercase hexadecimal without the `0x` prefix, and are left-padded with zeros to 8 digits. Under the same fault type of the same device, each fault code is listed only once. |
| `fault_time_and_level_map` | object | The key is a single fault code, and the value contains the `fault_time` and `fault_level` of the code, which indicate the time of first occurrence (Unix timestamp in milliseconds) and the effective rescheduling level, respectively. |

The following is an example of the decoded `huawei.com/npu.fault`. `npu-1` has both parameter plane and chip plane faults, and the two fault codes in the parameter plane group retain their own levels.

```json
[
  {
    "fault_type": "CardNetworkUnhealthy",
    "device_name": "npu-1",
    "fault_level": "PreSeparateNPU",
    "fault_code": "110001024,81078607",
    "fault_time_and_level_map": {
      "110001024": {"fault_time": 1730000000000, "fault_level": "PreSeparateNPU"},
      "81078607": {"fault_time": 1730000000000, "fault_level": "NotHandleFault"}
    }
  },
  {
    "fault_type": "CardUnhealthy",
    "device_name": "npu-1",
    "fault_level": "SubHealthFault",
    "fault_code": "81B18605",
    "fault_time_and_level_map": {
      "81B18605": {"fault_time": 1730000001000, "fault_level": "SubHealthFault"}
    }
  }
]
```

DRA first determines the rescheduling level of each fault code and then summarizes the highest effective level for the corresponding dimension. If a parameter plane fault code is configured at a restart-level level, it is downgraded to `NotHandleFault` when the fault code table is loaded. If a fault code is not included in the table, the fault is judged as `NotHandleFault` when the raw fault severity reported by the driver is `Suggestion` or `Minor`, and as `SeparateNPU` otherwise. If the fault code table fails to load, DRA records an error and treats all fault codes as not included.

> [!NOTE]
> ResourceSlice is written by the background controller, while node annotations are written separately, so the two may correspond to different fault versions for a short period. During troubleshooting, read the two types of objects by node and device name. When the complete JSON value of `huawei.com/npu.fault` exceeds 128 KiB, DRA records an error and retains the previous value of the annotation.
