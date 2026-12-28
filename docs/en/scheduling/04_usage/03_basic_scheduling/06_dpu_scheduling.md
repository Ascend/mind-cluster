# DPU Job Scheduling<a name="ZH-CN_TOPIC_dpu_scheduling"></a>

K8s RDMA Shared Dev Plugin reports the DPU (UB RDMA device) on a node as a `<resourcePrefix>/<resourceName>` resource (for example, `huawei.com/ub_rdma`). A service Pod can use the resource after applying for it. The following two modes are supported:

- **Shared mode**: After a service Pod applies for the resource, the component mounts all RDMA devices on the node to the Pod, and multiple Pods share the devices.
- **Exclusive mode (beta feature)**: After a service Pod applies for the resource, the component mounts the RDMA device allocated to the Pod by kubelet into the Pod. A single device is allocated to only one Pod at a time.

## Before You Start<a name="ZH-CN_TOPIC_dpu_scheduling_prerequisite"></a>

- K8s RDMA Shared Dev Plugin has been installed. For the installation method, see [K8s RDMA Shared Dev Plugin](../../05_developer_guide/00_installation_deployment/00_manual_installation/11_k8s_rdma_shared_dev_plugin.md).
- The resource name `<resourcePrefix>/<resourceName>` reported by the component is defined in the component configuration file. For details, see [Configuration File Description](../../06_api/11_k8s_rdma_shared_dev_plugin.md#ZH-CN_TOPIC_config_k8s_rdma_shared_dev_plugin).
- For details about the character devices, driver configuration files, and dynamic libraries required for a service container to use DPU devices, see [Configuration in Container Scenarios](../../06_api/11_k8s_rdma_shared_dev_plugin.md#configuration-in-container-scenarios).
- When containerized networking uses RDMA devices, install Multus CNI and UB Host Device CNI in the cluster. For details, see [Using RoCE NICs in Containerized Networking](../00_containerization/05_1825_container_network.md).

## Shared Mode<a name="ZH-CN_TOPIC_biz_pod_check_k8s_rdma_shared_dev_plugin"></a>

When a service Pod uses an RDMA shared device, K8s RDMA Shared Dev Plugin automatically mounts all RDMA devices to the Pod. The following steps are used to verify the resource application and device mounting status of the service Pod.

### Configuring Service Pod Resources<a name="ZH-CN_TOPIC_biz_pod_resource_config"></a>

A service Pod that uses an RDMA shared device needs to declare a resource request in the Pod configuration. The configuration example is as follows (applying for one RDMA device resource; for the maximum value configuration, see `rdmaHcaMax` in [Configuration File Description](../../06_api/11_k8s_rdma_shared_dev_plugin.md#ZH-CN_TOPIC_config_k8s_rdma_shared_dev_plugin)):

<pre codetype="yaml">
apiVersion: v1
kind: Pod
metadata:
   name: mofed-test-pod
spec:
   restartPolicy: OnFailure
   hostNetwork: true
   containers:
      - image: ubuntu:22.04
        name: mofed-test-ctr
        imagePullPolicy: IfNotPresent
        securityContext:
           capabilities:
              add: [ "NET_ADMIN", "SYS_ADMIN", "IPC_LOCK" ]
        resources:
           requests:
              huawei.com/npu: 8
              <strong>huawei.com/ub_rdma: 1</strong>
           limits:
              huawei.com/npu: 8
              <strong>huawei.com/ub_rdma: 1</strong>
        command:
           - sh
           - -c
           - |
              ls -l /dev/infiniband /sys/class/infiniband
              sleep 1000000
</pre>

> [!NOTE]
>
>- The resource name format is `<resourcePrefix>/<resourceName>`, which must be defined in the configuration file of K8s RDMA Shared Dev Plugin (for details, see [Configuration File Description](../../06_api/11_k8s_rdma_shared_dev_plugin.md#ZH-CN_TOPIC_config_k8s_rdma_shared_dev_plugin)).
>- For the complete job yaml, see [acjob-8npu.yaml](https://gitcode.com/Ascend/mindcluster-deploy/tree/master/samples/train/with-dpu-training/rdma-shared/acjob-8npu.yaml).

### Checking the Service Pod Status<a name="ZH-CN_TOPIC_biz_pod_status_check"></a>

> [!NOTE]
>
> When a service container uses a 1825 DPU device, in addition to component mounting, you also need to configure the user-mode driver. Choose either of the following methods:
>
>- Install the OFED driver of the 1825 DPU in the image.
>- Mount the OFED driver of the 1825 DPU from the host (for the mounting method, see [Configuration in Container Scenarios](../../06_api/11_k8s_rdma_shared_dev_plugin.md#configuration-in-container-scenarios)).

Run the following command to check whether the service Pod is created successfully:

```shell
kubectl get pod rdma-app -o wide
```

The following is an example. **Running** indicates that the Pod is created successfully:

```output
NAME       READY   STATUS    RESTARTS   AGE   IP            NODE
rdma-app   1/1     Running   0          10s   10.244.1.*   compute-node-1
```

## Exclusive Mode (Beta Feature)<a name="ZH-CN_TOPIC_ub_excl_alloc_k8s_rdma_shared_dev_plugin"></a>

After the `-ub-excl-mode` startup parameter is added for the component, the component works in exclusive mode. For the enabling method and parameter description, see [Exclusive Mode Configuration](../../05_developer_guide/00_installation_deployment/00_manual_installation/11_k8s_rdma_shared_dev_plugin.md#section187410285361).

In exclusive mode, kubelet selects devices, and K8s RDMA Shared Dev Plugin mounts the corresponding devices based on the device IDs in the Allocate request. A DPU character device is allocated to only one Pod.

## Verifying RDMA Devices in a Pod<a name="ZH-CN_TOPIC_biz_pod_rdma_verify"></a>

After the service Pod is created successfully, perform the following steps to verify the RDMA devices in the Pod.

1. Verify whether the RDMA character devices are correctly mounted by the component.

   1. Access the Pod.

      ```shell
      kubectl exec -it rdma-app -- /bin/bash
      ```

   2. Check the RDMA device nodes.

      ```shell
      ls -la /dev/infiniband/
      ```

      Normally, device node files such as `uverbs0` and `uverbs1` are displayed. If the device node is empty or does not exist, the RDMA character device is not mounted correctly.

2. Check the mounting of RDMA NIC devices and the corresponding network interfaces.

   1. Check the InfiniBand device information.

      ```shell
      ibv_devices
      ```

      Normally, the RDMA NIC devices on the current node are displayed, such as `hrn5_0` and `hrn5_1`.

   2. Check the network interface information.

      ```shell
      ls -la /sys/class/net
      ```

      Normally, the network interfaces corresponding to the RDMA NICs requested by the job are displayed (for example, `ens***`).

   3. Check the number of NIC devices.

      ```shell
      hinicadm5 info
      ```

      Normally, the card information of the current node is displayed, including `Card num` and `Device Information` (the tool needs to be installed or mounted separately).
