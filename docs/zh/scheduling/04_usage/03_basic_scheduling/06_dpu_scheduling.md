# DPU调度<a name="ZH-CN_TOPIC_dpu_scheduling"></a>

K8s RDMA Shared Dev Plugin将节点上的DPU（UB RDMA设备）上报为`<resourcePrefix>/<resourceName>`资源（如`huawei.com/ub_rdma`），业务Pod申请该资源后即可使用，支持以下两种模式：

- **共享模式**：业务Pod申请资源后，组件将节点上的所有RDMA设备挂载到Pod中，多个Pod共享设备。
- **独占模式（beta特性）**：业务Pod申请资源后，组件将kubelet为该Pod分配的RDMA设备挂载到Pod中，单个设备同一时间仅分配给一个Pod。

## 使用前必读<a name="ZH-CN_TOPIC_dpu_scheduling_prerequisite"></a>

- K8s RDMA Shared Dev Plugin已安装，安装方法请参见[K8s RDMA Shared Dev Plugin](../../05_developer_guide/00_installation_deployment/00_manual_installation/11_k8s_rdma_shared_dev_plugin.md)。
- 组件上报的资源名称`<resourcePrefix>/<resourceName>`通过组件配置文件定义，参见[配置文件说明](../../06_api/11_k8s_rdma_shared_dev_plugin.md#ZH-CN_TOPIC_config_k8s_rdma_shared_dev_plugin)。
- 业务容器使用DPU设备所需的字符设备、驱动配置文件与动态库说明，请参见[容器内RDMA设备及驱动配置](#ZH-CN_TOPIC_dpu_rdma_container_config)。
- 主机网络（`hostNetwork: true`）场景下，业务Pod直接使用宿主机网络，无需通过NAD挂载RoCE网卡。
- 容器化网络（`hostNetwork: false`）场景下，需在集群中安装Multus CNI与UB Host Device CNI，通过NAD挂载RoCE网卡。详情请参见[容器化网络场景下使用RoCE网卡](./09_roce_nic_in_container_network.md)。

## 容器内RDMA设备及驱动配置<a name="ZH-CN_TOPIC_dpu_rdma_container_config"></a>

业务容器使用UB网卡时，需具备RDMA字符设备、网卡驱动配置文件、动态库及`rdma-core`等用户态组件。字符设备、驱动配置文件及动态库的路径示例请参见[表1](#table_dpu_container_resources)。

**表 1**  容器内使用UB网卡所需的资源
<a name="table_dpu_container_resources"></a>

| 资源路径 | 类型 |
|---------|------|
| /dev/infiniband/rdma_cm | 字符设备 |
| /dev/infiniband/uverbs{N} | 字符设备（N为设备编号） |
| /etc/libibverbs.d/hrn5.driver | 驱动配置文件 |
| /usr/lib64/libibverbs/libhrn5-rdmav34.so | 动态库（存在时需挂载） |
| /usr/lib64/libhrn5-rdmav34.so | 动态库 |
| /usr/lib64/libhrn5.so | 动态库 |
| /usr/lib64/libhrn5.so.1 | 动态库 |
| /usr/lib64/libibv_extend.so | 动态库 |
| /usr/lib64/libibv_extend.so.4 | 动态库 |
| /usr/lib64/libibv_extend.so.4.2.0 | 动态库 |
| /usr/lib64/libc_sec.so | 动态库 |

**资源获取方式**

- **使用Ascend Docker Runtime**

  如需通过Ascend Docker Runtime自动挂载RDMA设备和驱动，请先安装并配置[Ascend Docker Runtime](../../05_developer_guide/00_installation_deployment/00_manual_installation/02_ascend_docker_runtime.md)，确保K8s RDMA Shared Dev Plugin和业务容器均由该运行时创建。

  业务Pod申请`<resourcePrefix>/<resourceName>`资源后，K8s RDMA Shared Dev Plugin通过`ASCEND_RDMA_DEVICES`环境变量传递待挂载的RDMA设备名称。Ascend Docker Runtime自动挂载对应的RDMA字符设备，并根据宿主机上的`/etc/ascend-docker-runtime.d/rdma_driver.list`以只读方式挂载网卡驱动配置文件及动态库。具体挂载内容及使用约束请参见[使用前必读](../00_containerization/00_before_you_start.md#section44381612353)。

- **未使用Ascend Docker Runtime**

  业务Pod申请`<resourcePrefix>/<resourceName>`资源后，kubelet根据K8s RDMA Shared Dev Plugin返回的设备信息，在创建容器时自动注入RDMA字符设备，用户无需手动挂载字符设备。

  K8s RDMA Shared Dev Plugin不会自动挂载网卡驱动配置文件及动态库。用户可通过以下任一方式提供所需文件。

  - 在业务镜像中预先安装对应的网卡用户态驱动。
  - 通过`hostPath`从宿主机挂载驱动配置文件及动态库，配置方法请参见下方示例。

> [!NOTE]
>
> - `rdma-core`提供libibverbs、librdmacm等基础库及`ibv_devinfo`等工具。无论是否使用Ascend Docker Runtime，均需确保业务镜像中已安装`rdma-core`。
> - 使用Ascend Docker Runtime自动挂载RDMA驱动时，容器内的`rdma-core`版本需与宿主机一致。
> - 若配置`ASCEND_RUNTIME_OPTIONS=NODRV`，Ascend Docker Runtime仍会注入RDMA字符设备，但会跳过驱动文件的自动挂载。此时需在业务镜像中预装相应驱动或手动挂载驱动文件。
> - 若使用非UB网卡，请咨询网卡提供商确认所需的驱动文件。

业务容器还需配置`NET_ADMIN`、`SYS_ADMIN`和`IPC_LOCK`权限，配置方式请参见[配置业务Pod资源](#ZH-CN_TOPIC_biz_pod_resource_config)。

**（可选）手动挂载驱动配置文件及动态库**

若未通过Ascend Docker Runtime自动挂载驱动文件，且业务镜像中未预装对应的网卡用户态驱动，可通过`hostPath`和`volumeMounts`将宿主机上的驱动配置文件及动态库挂载至业务容器中。以下示例采用Ascend Docker Runtime默认配置文件`rdma_driver.list`中的驱动文件清单。

若宿主机上不存在`/usr/lib64/libibverbs/libhrn5-rdmav34.so`，请同时删除下方示例中`volumeMounts`和`volumes`下名为`hrn5-provider`的挂载项。

```yaml
apiVersion: v1
kind: Pod
metadata:
   name: rdma-test
spec:
   restartPolicy: OnFailure
   hostNetwork: true
   containers:
      - image: rdma-test:latest
        name: ub-rdma-test-ctr
        imagePullPolicy: IfNotPresent
        securityContext:
           capabilities:
              add: [ "NET_ADMIN", "SYS_ADMIN", "IPC_LOCK" ]
        resources:
           requests:
              huawei.com/ub_rdma: '1'
           limits:
              huawei.com/ub_rdma: '1'
        volumeMounts:
           - name: hrn5-driver-config
             mountPath: /etc/libibverbs.d/hrn5.driver
           - name: hrn5-provider
             mountPath: /usr/lib64/libibverbs/libhrn5-rdmav34.so
           - name: hrn5-rdmav34
             mountPath: /usr/lib64/libhrn5-rdmav34.so
           - name: hrn5
             mountPath: /usr/lib64/libhrn5.so
           - name: hrn5-1
             mountPath: /usr/lib64/libhrn5.so.1
           - name: ibv-extend
             mountPath: /usr/lib64/libibv_extend.so
           - name: ibv-extend-4
             mountPath: /usr/lib64/libibv_extend.so.4
           - name: ibv-extend-4-2-0
             mountPath: /usr/lib64/libibv_extend.so.4.2.0
           - name: libc-sec
             mountPath: /usr/lib64/libc_sec.so
   volumes:
      - name: hrn5-driver-config
        hostPath:
           path: /etc/libibverbs.d/hrn5.driver
           type: File
      - name: hrn5-provider
        hostPath:
           path: /usr/lib64/libibverbs/libhrn5-rdmav34.so
           type: File
      - name: hrn5-rdmav34
        hostPath:
           path: /usr/lib64/libhrn5-rdmav34.so
           type: File
      - name: hrn5
        hostPath:
           path: /usr/lib64/libhrn5.so
           type: File
      - name: hrn5-1
        hostPath:
           path: /usr/lib64/libhrn5.so.1
           type: File
      - name: ibv-extend
        hostPath:
           path: /usr/lib64/libibv_extend.so
           type: File
      - name: ibv-extend-4
        hostPath:
           path: /usr/lib64/libibv_extend.so.4
           type: File
      - name: ibv-extend-4-2-0
        hostPath:
           path: /usr/lib64/libibv_extend.so.4.2.0
           type: File
      - name: libc-sec
        hostPath:
           path: /usr/lib64/libc_sec.so
           type: File
```

> [!NOTE]
>
> - 挂载动态库时，容器内挂载路径必须与宿主机路径保持一致（如`/usr/lib64`），否则动态库之间可能因依赖关系无法互相找到。
> - [表1](#table_dpu_container_resources)及上述示例中的文件路径和版本号（如`libibv_extend.so.4.2.0`）仅为UB网卡场景下的示例，随着驱动版本升级，动态库的小版本号可能变化，请以宿主机实际安装的驱动文件为准。

## 共享模式<a name="ZH-CN_TOPIC_biz_pod_check_k8s_rdma_shared_dev_plugin"></a>

业务Pod使用RDMA共享设备时，K8s RDMA Shared Dev Plugin会自动将所有RDMA设备挂载到Pod中。以下步骤用于验证业务Pod的资源申请和设备挂载状态。

### 配置业务Pod资源<a name="ZH-CN_TOPIC_biz_pod_resource_config"></a>

业务Pod使用RDMA共享设备时，需在Pod配置中声明资源请求。UB场景下，`rdmaHcaMax`不生效，资源申请量应以节点上该资源的实际可用数量为准。以下示例申请1个`huawei.com/ub_rdma`资源。

<pre codetype="yaml">
apiVersion: v1
kind: Pod
metadata:
   name: rdma-app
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
>- 资源名称格式为`<resourcePrefix>/<resourceName>`，需要在K8s RDMA Shared Dev Plugin的配置文件中定义（详见[配置文件说明](../../06_api/11_k8s_rdma_shared_dev_plugin.md#ZH-CN_TOPIC_config_k8s_rdma_shared_dev_plugin)）。
>- 完整任务yaml参考[acjob-8npu.yaml](https://gitcode.com/Ascend/mindcluster-deploy/tree/master/samples/train/with-dpu-training/rdma-shared/acjob-8npu.yaml)。

### 检查业务Pod状态<a name="ZH-CN_TOPIC_biz_pod_status_check"></a>

执行以下命令，查看业务Pod是否创建成功：

```shell
kubectl get pod rdma-app -o wide
```

回显示例如下，出现**Running**表示Pod创建成功：

```output
NAME       READY   STATUS    RESTARTS   AGE   IP            NODE
rdma-app   1/1     Running   0          10s   10.244.1.*   compute-node-1
```

## 独占模式（beta特性）<a name="ZH-CN_TOPIC_ub_excl_alloc_k8s_rdma_shared_dev_plugin"></a>

为组件增加`-ub-excl-mode`启动参数后，组件工作在独占模式，开启方法与参数说明请参见[独占模式配置](../../05_developer_guide/00_installation_deployment/00_manual_installation/11_k8s_rdma_shared_dev_plugin.md#section187410285361)。

独占模式下，kubelet选择设备，K8s RDMA Shared Dev Plugin按Allocate请求中的设备ID挂载相应的设备，一个DPU字符设备只会分配给一个Pod使用。

## 验证Pod内RDMA设备<a name="ZH-CN_TOPIC_biz_pod_rdma_verify"></a>

业务Pod创建成功后，可以通过以下步骤验证Pod内RDMA设备。

1. 验证RDMA字符设备是否被组件正确挂载。

   1. 进入Pod内部。

      ```shell
      kubectl exec -it rdma-app -- /bin/bash
      ```

   2. 检查RDMA设备节点。

      ```shell
      ls -la /dev/infiniband/
      ```

      正常情况下显示`uverbs0`、`uverbs1`等设备节点文件。如果设备节点为空或不存在，说明RDMA字符设备未正确挂载。

2. 检查RDMA网卡设备及对应的网络接口挂载情况。

   1. 检查Infiniband设备信息。

      ```shell
      ibv_devices
      ```

      正常情况下显示当前节点上的RDMA网卡设备，如`hrn5_0`、`hrn5_1`。

   2. 检查网络接口信息。

      ```shell
      ls -la /sys/class/net
      ```

      正常情况下显示任务申请的RDMA网卡对应的网络接口（如ens***）。

   3. 检查NIC设备数量。

      ```shell
      hinicadm5 info
      ```

      正常情况下显示当前节点的card信息，包含`Card num`和`Device Information`信息（需自行安装或挂载该工具）。
