# Using RoCE NICs in Containerized Networking

This section describes how to use RoCE NICs in containerized networking scenarios in Kubernetes through Multus CNI, UB Host Device CNI, and K8s RDMA Shared Dev Plugin.

## Implementation Principle

**Table 1** Component responsibilities

| Component or Configuration | Purpose |
|-----------|------|
| K8s RDMA Shared Dev Plugin | Discovers and reports RDMA resources and mounts RDMA character devices for service Pods. In the Ascend Docker Runtime scenario, write the names of the devices to be mounted into the `ASCEND_RDMA_DEVICES` environment variable, and Ascend Docker Runtime performs the mounting. |
| Ascend Docker Runtime | Reads the `ASCEND_RDMA_DEVICES` environment variable and mounts RDMA character devices and driver files for service Pods. |
| Multus CNI | Reads the `k8s.v1.cni.cncf.io/networks` annotation of the pod and the corresponding NAD, and calls UB Host Device CNI to mount network devices. |
| UB Host Device CNI | Moves the requested host NIC into the pod network namespace. |

## Constraints

- In containerized networking scenarios, when K8s RDMA Shared Dev Plugin is in exclusive mode, the job must request all RoCE NIC devices on the node; when K8s RDMA Shared Dev Plugin is in shared mode, the requested RoCE NIC devices must satisfy the affinity relationship with the NPUs.
- The NIC to be migrated cannot be used as the host management network or the default cluster network. After the NIC is moved into the Pod, the host cannot continue to communicate through this interface.
- The NAD name, the host NIC name specified by `device` in the NAD, and the interface name requested in the Pod must be the same, for example, `ens0f0@ens0f0`.
- Policy routing must be configured for each RoCE NIC in the container and completed before the service starts.

## Environment Preparation

1. Ensure that the RoCE NICs on each compute node are available. You can run `rdma link show` to view the names of the RoCE NIC network devices, for example:

    ```shell
    link hrn5_0/1 state ACTIVE physical_state LINK_UP netdev ens0f0
    ```

    In the command output, `ens0f0` is the network interface name, which is used in the NAD and the job network annotation.

2. (Optional) Install Ascend Docker Runtime. K8s RDMA Shared Dev Plugin can work with Ascend Docker Runtime to mount character devices. Install Ascend Docker Runtime first, and then deploy K8s RDMA Shared Dev Plugin. For the installation procedure, see [Ascend Docker Runtime](../../05_developer_guide/00_installation_deployment/00_manual_installation/02_ascend_docker_runtime.md).

    > [!NOTE]
    > Ascend Docker Runtime mounts only RoCE NIC driver files and RDMA character devices. Open-source user-mode libraries such as `rdma-core` are not mounted automatically and must be installed in the service image in advance.
    > In scenarios without Ascend Docker Runtime, rdma-dp mounts only RDMA character devices, and `rdma-core` and RoCE NIC driver files must be manually installed and mounted. For details, see [Container Scenario Configuration](../../06_api/11_k8s_rdma_shared_dev_plugin.md)

3. Deploy the Multus CNI plugin. You can refer to the official repository `https://github.com/k8snetworkplumbingwg/multus-cni` and run the following command to deploy it as a DaemonSet.

    ```shell
    kubectl apply -f https://raw.githubusercontent.com/k8snetworkplumbingwg/multus-cni/master/deployments/multus-daemonset.yml
    ```

    Run the following command to check whether Multus CNI is deployed successfully.

    ```shell
    kubectl get pod -n kube-system -l app=multus
    ```

    The command output is as follows. All Multus Pods in **Running** state indicate a successful deployment. At this point, the `multus` binary has been generated in the `/opt/cni/bin` directory of each node.

    ```output
    NAME                READY   STATUS    RESTARTS   AGE
    kube-multus-ds-8xkl2   1/1   Running   0        74s
    kube-multus-ds-pq6vz   1/1   Running   0        68s
    ```

4. Deploy UB Host Device CNI. For the deployment procedure, see [UB Host Device CNI](../../05_developer_guide/00_installation_deployment/00_manual_installation/17_ub_host_device_cni.md).
5. Deploy K8s RDMA Shared Dev Plugin. For the deployment procedure, see [K8s RDMA Shared Dev Plugin](../../05_developer_guide/00_installation_deployment/00_manual_installation/11_k8s_rdma_shared_dev_plugin.md).
6. Instantiate the NAD. The NAD resource YAML file (`k8s-rdma-shared-dp-nad.yaml`) predefines a NAD for each network port of the RoCE NICs. The NAD depends on the CRD provided by Multus CNI, so after Multus CNI is deployed, run the following command in the path where the YAML file is located to complete the instantiation.

    ```shell
    kubectl apply -f k8s-rdma-shared-dp-nad.yaml
    ```

    Run the following command to confirm that the NADs are instantiated successfully. The command output should contain all 16 predefined NADs (`ens0f0` to `ens3f3`).

    ```shell
    kubectl get network-attachment-definitions -n default
    ```

    > [!NOTE]
    > Each network port corresponds to one NAD, 16 in total. The following example shows the NAD content of `ens0f0`.
    >
    > ```yaml
    > apiVersion: "k8s.cni.cncf.io/v1"
    > kind: NetworkAttachmentDefinition
    > metadata:
    >   name: ens0f0
    >   namespace: default
    > spec:
    >   config: |
    >     {
    >       "cniVersion": "0.3.1",
    >       "name": "ens0f0",
    >       "type": "ub-host-device",
    >       "ubMode": true,
    >       "inheritHostIP": true,
    >       "device": "ens0f0"
    >     }
    > ```
    >
    > For NAD field constraints and adjustment methods, see [NAD Configuration Example](../../06_api/19_ub_host_device_cni.md#ZH-CN_TOPIC_nad_config_example).

## Configuring the Job YAML

### Requesting Network Devices (NAD)

Reference the NAD through the network annotation to mount RoCE network interfaces for the service Pod. The annotation must cover all RoCE interfaces.

```yaml
metadata:
  annotations:
    k8s.v1.cni.cncf.io/networks:
      ens0f0@ens0f0,ens0f1@ens0f1,ens0f2@ens0f2,ens0f3@ens0f3,
      ens1f0@ens1f0,ens1f1@ens1f1,ens1f2@ens1f2,ens1f3@ens1f3,
```

- The network annotation format is `<NAD name>@<interface name in the container>`, and multiple networks are separated by commas, for example, `ens0f0@ens0f0`.
- Each interface can be referenced only once. The same NAD cannot be referenced repeatedly to request multiple NICs.

### Requesting Character Devices

Request NPU and DPU resources in the service container.

```yaml
spec:
  hostNetwork: false
  containers:
    - name: ascend
      image: training-image:tag
      securityContext:
        capabilities:
          add: ["SYS_ADMIN", "NET_ADMIN", "IPC_LOCK"]
      env:
        - name: ASCEND_VISIBLE_DEVICES
          valueFrom:
            fieldRef:
              fieldPath: metadata.annotations['huawei.com/npu']
      resources:
        requests:
          huawei.com/npu: 8
          huawei.com/ub_rdma: 8
        limits:
          huawei.com/npu: 8
          huawei.com/ub_rdma: 8
```

## Configuring Policy Routing in the Container

In multi-NIC scenarios, the default route in the main routing table alone cannot guarantee that packets are sent from the expected DPU NIC. Policy routing requires a separate routing table for each network interface that has an independent egress: set the default routing rule in the table for sending through that interface and its gateway, and add a source address matching rule so that packets whose source address is the IP of that interface query the corresponding routing table, thereby selecting the expected network egress. The rules and routes must be set **inside the service Pod**.

The following two command templates can be used for reference in policy routing configuration:

```shell
ip rule add from <NET_IP> table <TABLE_ID> pref <PRIORITY>
ip route add default via <GW_IP> dev <IF_NAME> table <TABLE_ID> onlink
```

**Table 2** Policy routing command parameters

| Parameter | Description |
|------|------|
| `from <NET_IP>/32` | Matches packets whose source address is this IP address. |
| `table <TABLE_ID>` | ID of the routing table queried after a match. Use a different ID for each NIC. For example, use 100 to 115 for 16 NICs, and make sure the IDs are not occupied by other configurations. |
| `pref <PRIORITY>` | Rule priority. A smaller value means the rule is checked earlier. |
| `default via <GW_IP>` | Default route of the table and the next-hop gateway. |
| `dev <IF_NAME>` | Egress interface. It must be the same as the name of the network interface that uses this routing table. |
| `onlink` | Treats the gateway as an address that is directly reachable on the link of this interface. It is not required if the gateway is reachable. |

The following uses IPv4 as an example: the address of `ens0f0` is `192.0.2.10/24` with gateway `192.0.2.1`, and the address of `ens0f1` is `198.51.100.10/24` with gateway `198.51.100.1`. These addresses are for illustration only and must be replaced with the actual network plan.

```shell
# ens0f0, routing table 100, rule priority 100
ip rule add from 192.0.2.10/32 table 100 pref 100
ip route add default via 192.0.2.1 dev ens0f0 table 100 onlink


ip -4 route replace table 101 default via 198.51.100.1 dev ens0f1 onlink
```

Packets whose source address is `192.0.2.10` match the rule and query table 100, and are sent to gateway `192.0.2.1` through `ens0f0`; packets whose source address is `198.51.100.10` query table 101 and are sent to gateway `198.51.100.1` through `ens0f1`.

Repeat the preceding configuration for the remaining NICs until all requested DPU NICs have an independent routing table, a directly connected route, a default route, and a source IP rule.

For more detailed guidance on configuring policy routing based on the actual network architecture, see [Policy Routing Configuration Guide](https://support.huawei.com/carrier/productNewOffering?col=product&path=PBI1-262732867/PBI1-262735886/PBI1-22892969/PBI1-23710427/PBI1-258915853).
