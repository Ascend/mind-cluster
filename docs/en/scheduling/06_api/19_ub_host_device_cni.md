# UB Host Device CNI<a name="ZH-CN_TOPIC_ub_host_device_cni"></a>

UB Host Device CNI is called by Multus CNI to move host UB NICs into the Pod network namespace. For the installation method, see [UB Host Device CNI Installation and Deployment](../05_developer_guide/00_installation_deployment/00_manual_installation/17_ub_host_device_cni.md).

## Configuration File Description<a name="ZH-CN_TOPIC_config_ub_host_device_cni"></a>

The plugin receives JSON-formatted CNI configuration through `spec.config` of the NetworkAttachmentDefinition (NAD). When containerized networking uses RoCE NICs, use the NADs configured by NIC name, with one NAD for each network interface.

For the meaning of the common NAD fields, see the upstream official documentation: Multus CNI (`https://github.com/k8snetworkplumbingwg/multus-cni`) and host-device CNI (`https://github.com/k8snetworkplumbingwg/host-device-cni`).

**Table 1** Field constraints of UB Host Device CNI

| Field | Type | Description |
|------|------|------|
| spec.config.type | string | CNI plugin type, which is fixed to `ub-host-device`. Multus uses it to locate the plugin in the CNI binary directory. |
| spec.config.ubMode | bool | Whether to enable the UB device mounting logic. When enabled, only the UB path is used, and PCI classification and DPDK detection are not performed. The default value is false. |
| spec.config.inheritHostIP | bool | Whether to inherit the host IP address and user-mode routes when the NIC is moved into the Pod. If this field is not enabled, `ipam` must be configured. Policy routing rules of the host are not migrated and must be configured separately in the container. |

## UB Device Allocation Source<a name="ZH-CN_TOPIC_ub_device_source"></a>

The sequence of obtaining the device ID in `ubMode` is as follows:

1. **`device` configured in the NAD (standard host-device mechanism)**: The device is directly specified in the NAD, and the CNI finds the device on the UB bus based on this information, without relying on kubelet/Multus injection. `device` is the host NIC name, and the plugin scans `/sys/bus/ub/devices` to find the UB device to which the NIC name belongs.
2. **runtimeConfig.deviceID**: When `device` is not configured in the NAD, configure `"capabilities": { "deviceID": true }` to use the delivered `runtimeConfig.deviceID` and mount it directly as the UB device address.

## NAD Configuration Example<a name="ZH-CN_TOPIC_nad_config_example"></a>

The NAD resource YAML file (`k8s-rdma-shared-dp-nad.yaml`) predefines the following 16 NADs. The `metadata.name`, `spec.config.name`, and `spec.config.device` of each NAD must use the same NIC name.

**Table 2** Predefined NAD names

| Group | NAD Name (Consistent with the Host NIC Name) |
|------|---------------------------|
| ens0 | ens0f0, ens0f1, ens0f2, ens0f3 |
| ens1 | ens1f0, ens1f1, ens1f2, ens1f3 |
| ens2 | ens2f0, ens2f1, ens2f2, ens2f3 |
| ens3 | ens3f0, ens3f1, ens3f2, ens3f3 |

The following is the complete template of `ens0f0`.

```yaml
apiVersion: k8s.cni.cncf.io/v1
kind: NetworkAttachmentDefinition
metadata:
  name: ens0f0
  namespace: default
spec:
  config: |
    {
      "cniVersion": "0.3.1",
      "name": "ens0f0",
      "type": "ub-host-device",
      "ubMode": true,
      "inheritHostIP": true,
      "device": "ens0f0"
    }
```

Before creation, run the following command on each target compute node to query the actual NIC names. If a NIC has been moved into a Pod, query it in the network namespace of that Pod.

```shell
rdma link show
```

If the actual NIC name on the node is different from the predefined NAD name, adjust the NAD based on the actual name queried by `rdma link show`. For example, if the actual NIC name is `ens5f0`, replace all the three places `metadata.name`, `spec.config.name`, and `spec.config.device` in the `ens0f0` template with `ens5f0`, and keep the other fields unchanged.

## Service Pod Usage and Mounted Resources<a name="ZH-CN_TOPIC_biz_pod_check_ub_host_device_cni"></a>

### Service Pod Resource Request Configuration<a name="ZH-CN_TOPIC_biz_pod_resource_config"></a>

A Pod references a NAD through `k8s.v1.cni.cncf.io/networks` in the format `<NAD name>@<in-container interface name>`. For example, `ens0f0@ens0f0`.

UB Host Device CNI renames the NIC based on the interface name passed by Multus. Therefore, you must explicitly specify an interface name consistent with the host network device in the configuration.

For detailed guidance on using RoCE NICs in containerized networking, see [Using RoCE NICs in Containerized Networking](../04_usage/00_containerization/05_1825_container_network.md).

### Service Pod Status Check Procedure<a name="ZH-CN_TOPIC_biz_pod_status_check"></a>

1. **Check the Pod status.**

   Run the following command to check whether the service Pod is created successfully:

   ```shell
   kubectl get pod testpod1 -o wide
   ```

   The following is the output example. **Running** indicates that the Pod is created successfully:

   ```output
   NAME      READY   STATUS    RESTARTS   AGE   IP            NODE
   testpod1  1/1     Running   0          10s   10.244.102.*   localhost.localdomain
   ```

2. **Check the network mounting status.**

   Run the following command to view the Pod network mounting information (the `k8s.v1.cni.cncf.io/network-status` annotation):

   ```shell
   kubectl describe pod testpod1
   ```

   Normally, the `network-status` annotation should contain the requested network device (for example, `ens0f0`) and the corresponding IP address (for example, `10.244.102.182`).

### Device Verification in the Pod<a name="ZH-CN_TOPIC_biz_pod_device_verify"></a>

After the service Pod is created successfully, perform the following steps to verify whether the UB device is mounted correctly:

1. **Access the Pod.**

   ```shell
   kubectl exec -it testpod1 -- /bin/bash
   ```

2. **Check the network interface.**

   ```shell
   ip link show
   ```

   Normally, the mounted UB NIC should be displayed (the host NIC name is retained, for example, `ens2f0`), and the link status should be UP.

3. **Check the IP address.**

   ```shell
   ip addr show
   ```

   In `inheritHostIP` mode, the original IP address of the host NIC should be displayed. In IPAM mode, the IP address allocated by the IPAM should be displayed.
