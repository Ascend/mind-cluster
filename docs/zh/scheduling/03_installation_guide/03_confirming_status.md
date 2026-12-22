# 组件状态确认<a name="ZH-CN_TOPIC_0000002479386390"></a>

MindCluster各组件安装完成后，可通过执行查询命令并比对回显示例，确认组件是否安装成功、功能是否正常。

## Ascend Docker Runtime<a name="ZH-CN_TOPIC_0000002511426307"></a>

如已安装Ascend Docker Runtime，请在所有安装了该组件的节点上执行如下步骤确认Ascend Docker Runtime的状态。

**操作步骤<a name="section44081649104318"></a>**

1. 执行以下命令，查看配置文件是否修改成功。

   - Docker（或K8s集成Docker场景）

       ```shell
       cat /etc/docker/daemon.json | grep ascend
       ```

     回显示例如下，表示修改成功。

       ```output
       "default-runtime": "ascend",
           "ascend": {
               "path": "/usr/local/Ascend/Ascend-Docker-Runtime/ascend-docker-runtime",
       ```

   - Containerd（或K8s集成Containerd场景）

       ```shell
       cat /etc/containerd/config.toml | grep ascend
       ```

     回显示例如下，表示修改成功。

       ```output
       default_runtime_name = "ascend"
           [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.ascend]
               [plugins."io.containerd.cri.v1.runtime".containerd.runtimes.ascend.options]
                   BinaryName = "/usr/local/Ascend/Ascend-Docker-Runtime/ascend-docker-runtime"
       ```

   - CRI-O（或K8s集成CRI-O场景）

       ```shell
       cat /etc/crio/crio.conf.d/99-ascend-runtime.conf | grep ascend
       ```

     回显示例如下，表示修改成功。

        ```output
        default_runtime = "ascend"
            [crio.runtime.runtimes.ascend]
                runtime_path = "/usr/local/Ascend/Ascend-Docker-Runtime/ascend-docker-runtime"
        ```

   >[!NOTE]
   >Docker、Containerd或CRI-O的配置文件路径如果与用户实际路径不符，请自行修改。

2. 执行以下命令，查看是否存在基础镜像。

   - Docker（或K8s集成Docker场景）

       ```shell
       docker images | grep ubuntu
       ```

     回显示例如下，表示存在基础镜像ubuntu:22.04。若不存在基础镜像，可以执行**docker pull ubuntu:22.04**命令，拉取基础镜像。

       ```output
       ubuntu              22.04               6526a1858e5d        2 years ago         64.2MB
       ```

   - Containerd（或K8s集成Containerd场景）

       ```shell
       ctr i ls | grep ubuntu
       ```

     回显示例如下，表示存在基础镜像ubuntu:22.04。若不存在基础镜像，可以执行**ctr images pull docker.io/library/ubuntu:22.04**命令，拉取基础镜像。

       ```output
       docker.io/library/ubuntu:22.04    application/vnd.docker.distribution.manifest.v2+json sha256:555f8bd7441bb97303961a52ec7dec94d755f9f39077801de3e11c706c9ee7dc 68.5 MiB  linux/arm64 io.cri-containerd.image=managed
       ```

   - CRI-O（或K8s集成CRI-O场景）

       ```shell
       crictl images | grep ubuntu
       ```

     回显示例如下，表示存在基础镜像ubuntu:22.04。若不存在基础镜像，可以执行**crictl pull docker.io/library/ubuntu:22.04**命令，拉取基础镜像。

       ```output
       docker.io/library/ubuntu:22.04     22.04              ec1c05cc9451e       246MB
       ```

3. 执行以下命令，使用Ascend Docker Runtime挂载物理芯片ID为0的芯片。

   - Docker（或K8s集成Docker场景）

       ```shell
       docker run -it -e ASCEND_VISIBLE_DEVICES=0 ubuntu:22.04 /bin/bash
       ```

   - Containerd（或K8s集成Containerd场景）

     执行以下命令，挂载物理芯片。

       ```shell
       ctr run --runc-binary /usr/local/Ascend/Ascend-Docker-Runtime/ascend-docker-runtime -t --env ASCEND_VISIBLE_DEVICES=0 docker.io/library/ubuntu:22.04 {containerID}
       ```

   - CRI-O（或K8s集成CRI-O场景）

     CRI-O场景使用方法可参见：[CRI-O场景使用方法](../04_usage/00_containerization/04_usage_on_the_crio_client.md)

   >[!NOTE]
   >- ASCEND\_VISIBLE\_DEVICES参数表示挂载的芯片ID。
   >- containerID为用户自定义的容器ID。

4. 执行以下命令，查询芯片是否挂载成功。

    ```shell
    ls /dev
    ```

   若回显中存在**davinci0**字段，表示芯片挂载成功，安装Ascend Docker Runtime成功且组件功能正常。

<!-- npu="950,A3,910b,910,310p" id1 -->
## NPU Exporter<a name="ZH-CN_TOPIC_0000002511346363"></a>

本章节以对接Prometheus，上报Prometheus数据为例，确认NPU Exporter组件是否正常运行。

**NPU Exporter使用镜像部署<a name="section1595201114126"></a>**

请在任意节点执行以下步骤验证NPU Exporter的安装状态。

1. 通过如下命令查看K8s集群中NPU Exporter的Pod，需要满足Pod的STATUS为Running，READY为1/1。如果集群中有多个节点安装了NPU Exporter，需要逐个确认。

    ```shell
    kubectl get pods -n npu-exporter -o wide | grep npu-exporter
    ```

   回显示例：

    ```output
    npu-exporter-4ln8w   1/1     Running   0          36m   192.0.2.x   ubuntu       <none>           <none>
    ```

2. 通过如下命令查看K8s集群中NPU Exporter的日志。

    ```shell
    kubectl logs -n npu-exporter {npu-exporter组件的Pod名字}
    ```

   回显示例：

    ```output
    [INFO]     2023/12/08 07:38:56.551173 1       hwlog/api.go:108    npu-exporter.log's logger init success
    [INFO]     2023/12/08 07:38:56.551275 1       npu-exporter/main.go:205    listen on: 0.0.0.0
    [INFO]     2023/12/08 07:38:56.551369 1       npu-exporter/main.go:325    npu exporter starting and the version is v26.3.0_linux-x86_64
    [WARN]     2023/12/08 07:38:56.684424 1       npu-exporter/main.go:339    enable unsafe http server
    [WARN]     2023/12/08 07:39:01.686205 98      container/runtime_ops.go:150    failed to get OCI connection: context deadline exceeded
    [WARN]     2023/12/08 07:39:01.686311 98      container/runtime_ops.go:152    use backup address to try again
    [INFO]     2023/12/08 07:39:01.687444 98      collector/npu_collector.go:418    Starting update cache every 5 seconds
    [WARN]     2023/12/08 07:39:01.688039 157     collector/npu_collector.go:463    get info of npu-exporter-network-info failed: no value found, so use initial net info
    [INFO]     2023/12/08 07:39:01.744739 157     collector/npu_collector.go:476    update cache,key is npu-exporter-network-info
    [INFO]     2023/12/08 07:39:01.852413 158     collector/npu_collector.go:499    update cache,key is npu-exporter-containers-devices
    [INFO]     2023/12/08 07:39:05.055247 148     collector/npu_collector.go:442    update cache,key is npu-exporter-npu-list
    [INFO]     2023/12/08 07:39:06.688352 157     collector/npu_collector.go:476    update cache,key is npu-exporter-network-info
    [INFO]     2023/12/08 07:39:06.750876 158     collector/npu_collector.go:499    update cache,key is npu-exporter-containers-devices
    [INFO]     2023/12/08 07:39:09.843914 148     collector/npu_collector.go:442    update cache,key is npu-exporter-npu-list
    [INFO]     2023/12/08 07:39:11.688505 157     collector/npu_collector.go:476    update cache,key is npu-exporter-network-info
    [INFO]     2023/12/08 07:39:11.701081 158     collector/npu_collector.go:499    update cache,key is npu-exporter-containers-devices
    [INFO]     2023/12/08 07:39:14.859243 148     collector/npu_collector.go:442    update cache,key is npu-exporter-npu-list
    ...
    ```

**NPU Exporter使用二进制部署<a name="zh-cn_topic_0000001497205429_section2976165515363"></a>**

请在安装NPU Exporter的节点执行以下步骤验证组件的安装状态。

1. 登录部署NPU Exporter的节点，使用如下命令，查看组件服务的状态，需要满足组件状态为active \(running\)。

    ```shell
    systemctl status npu-exporter
    ```

   回显示例：

    ```output
    root@ubuntu:~# systemctl status npu-exporter
    ● npu-exporter.service - Ascend npu exporter
       Loaded: loaded (/etc/systemd/system/npu-exporter.service; enabled; vendor preset: enabled)
       Active: active (running) since Thu 2022-11-17 16:24:41 CST; 3 days ago
     Main PID: 25121 (npu-exporter)
        Tasks: 8 (limit: 7372)
       CGroup: /system.slice/npu-exporter.service
               └─25121 /usr/local/bin/npu-exporter -ip=127.0.0.1 -port=8082 -logFile=/var/log/mindx-dl/npu-exporter/npu-exporter.log
    ...
    ```

2. 查看组件日志。

    ```shell
    cat /var/log/mindx-dl/npu-exporter/npu-exporter.log
    ```

   回显示例：

    ```output
    [INFO]     2023/12/08 07:38:56.551173 1       hwlog/api.go:108    npu-exporter.log's logger init success
    [INFO]     2023/12/08 07:38:56.551275 1       npu-exporter/main.go:205    listen on: 0.0.0.0
    [INFO]     2023/12/08 07:38:56.551369 1       npu-exporter/main.go:325    npu exporter starting and the version is v26.3.0_linux-x86_64
    [WARN]     2023/12/08 07:38:56.684424 1       npu-exporter/main.go:339    enable unsafe http server
    [WARN]     2023/12/08 07:39:01.686205 98      container/runtime_ops.go:150    failed to get OCI connection: context deadline exceeded
    [WARN]     2023/12/08 07:39:01.686311 98      container/runtime_ops.go:152    use backup address to try again
    [INFO]     2023/12/08 07:39:01.687444 98      collector/npu_collector.go:418    Starting update cache every 5 seconds
    [WARN]     2023/12/08 07:39:01.688039 157     collector/npu_collector.go:463    get info of npu-exporter-network-info failed: no value found, so use initial net info
    [INFO]     2023/12/08 07:39:01.744739 157     collector/npu_collector.go:476    update cache,key is npu-exporter-network-info
    [INFO]     2023/12/08 07:39:01.852413 158     collector/npu_collector.go:499    update cache,key is npu-exporter-containers-devices
    [INFO]     2023/12/08 07:39:05.055247 148     collector/npu_collector.go:442    update cache,key is npu-exporter-npu-list
    [INFO]     2023/12/08 07:39:06.688352 157     collector/npu_collector.go:476    update cache,key is npu-exporter-network-info
    [INFO]     2023/12/08 07:39:06.750876 158     collector/npu_collector.go:499    update cache,key is npu-exporter-containers-devices
    [INFO]     2023/12/08 07:39:09.843914 148     collector/npu_collector.go:442    update cache,key is npu-exporter-npu-list
    [INFO]     2023/12/08 07:39:11.688505 157     collector/npu_collector.go:476    update cache,key is npu-exporter-network-info
    [INFO]     2023/12/08 07:39:11.701081 158     collector/npu_collector.go:499    update cache,key is npu-exporter-containers-devices
    [INFO]     2023/12/08 07:39:14.859243 148     collector/npu_collector.go:442    update cache,key is npu-exporter-npu-list
    ...
    ```

## Ascend Device Plugin<a name="ZH-CN_TOPIC_0000002511426319"></a>

请在任意节点执行以下步骤验证Ascend Device Plugin的安装状态。

**操作步骤<a name="zh-cn_topic_0000001497205413_section197491249115016"></a>**

1. 通过如下命令查看K8s集群中Ascend Device Plugin的Pod，需要满足Pod的“STATUS”为Running，READY为1/1。如果集群中有多个节点安装了Ascend Device Plugin，每一个节点都需要确认。

    ```shell
    kubectl get pods -n kube-system -o wide | grep device-plugin
    ```

   回显示例：

    ```output
    ascend-device-plugin-daemonset-910-85p9v   1/1     Running   0          19h     192.168.x.x   ubuntu       <none>           <none>
    ```

2. 通过如下命令查看K8s集群中Ascend Device Plugin的日志。

    ```shell
    kubectl logs -n kube-system {Ascend Device Plugin组件的Pod名字}
    ```

   回显示例如下，表示组件正常。

    ```output
    root@ubuntu:~# kubectl logs -n kube-system ascend-device-plugin-daemonset-910-85p9v
    [INFO]     2022/11/21 11:20:04.534992 1       hwlog@v0.0.0/api.go:96    devicePlugin.log's logger init success
    [INFO]     2022/11/21 11:20:04.535750 1       main.go:127    ascend device plugin starting and the version is xxx_linux-x86_64
    [INFO]     2022/11/21 11:20:05.992823 1       K8stool@v0.0.0/self_K8s_client.go:116    start to decrypt cfg
    [INFO]     2022/11/21 11:20:06.002773 1       K8stool@v0.0.0/self_K8s_client.go:125    Config loaded from file: ****tc/mindx-dl/device-plugin/.config/config6
    [INFO]     2022/11/21 11:20:06.003751 1       main.go:153    init kube client success
    [INFO]     2022/11/21 11:20:06.003923 1       device/ascendcommon.go:104    Found Huawei Ascend, deviceType: Ascend910, deviceName: Ascend910-4
    [INFO]     2022/11/21 11:20:06.003970 1       main.go:160    init device manager success
    [INFO]     2022/11/21 11:20:06.004157 21      device/manager.go:125    starting the listen device
    [INFO]     2022/11/21 11:20:06.004285 7       device/manager.go:206    Serve start
    [INFO]     2022/11/21 11:20:06.004970 7       server/server.go:88    device plugin (Ascend910) start serving.
    [INFO]     2022/11/21 11:20:06.007285 7       server/server.go:36    register Ascend910 to kubelet success.
    [INFO]     2022/11/21 11:20:06.007521 7       server/pod_resource.go:44    pod resource client init success.
    [INFO]     2022/11/21 11:20:06.007755 35      server/plugin.go:87    ListAndWatch resp devices: Ascend910-4 Healthy# 上报K8s的芯片，请以实际为准
    [INFO]     2022/11/21 11:20:11.063218 21      kubeclient/client_server.go:123    reset annotation success
    ...
    ```

3. 通过如下命令查看K8s中节点的详细情况。如果节点详情中的“Capacity”字段和“Allocatable”字段出现了昇腾AI处理器的相关信息，表示Ascend Device Plugin给K8s上报芯片正常，组件运行正常。

    ```shell
    kubectl describe node {K8s中的节点名}
    ```

   >[!NOTE]
   >
   >在K8s管理节点执行以下命令，可查询K8s中的节点名。
   >
   >```shell
    >kubectl get node
    >```
   >
   >回显示例如下：
   >
   >```output
    >NAME       STATUS   ROLES           AGE   VERSION
    >ubuntu     Ready    worker          23h   v1.17.3
    >```

   - 以Atlas 800训练服务器为例，回显示例如下：

       ```output
       root@ubuntu:~# kubectl describe node ubuntu
       Name:               ubuntu
       Roles:              worker
       Labels:             accelerator=huawei-Ascend910
                           beta.kubernetes.io/arch=amd64
       ...
       CreationTimestamp:  Wed, 22 Dec 2021 20:10:04 +0800
       Taints:             <none>
       Unschedulable:      false
       ...
       Capacity:
         cpu:                      72
         ephemeral-storage:        479567536Ki
         huawei.com/Ascend910:     8# K8s已感知到该节点总共有8个NPU
       ...
       Allocatable:
         cpu:                      72
         ephemeral-storage:        441969440446
         huawei.com/Ascend910:     8  # K8s已感知到该节点可供分配的NPU总个数为8
       ...
       ```

   - 以服务器（插Atlas 300I推理卡）为例，回显示例如下，节点上芯片个数请以实际为准。

       ```output
       root@ubuntu:~# kubectl describe node ubuntu
       Name:               ubuntu
       Roles:              worker
       Labels:             accelerator=huawei-Ascend310
                           beta.kubernetes.io/arch=amd64
       ...
       CreationTimestamp:  Wed, 22 Dec 2021 20:10:04 +0800
       Taints:             <none>
       Unschedulable:      false
       ...
       Capacity:
         cpu:                       72
         ephemeral-storage:         163760Mi
         huawei.com/Ascend310:      4
       ...
       Allocatable:
         cpu:                       72
         ephemeral-storage:         154543324929
         huawei.com/Ascend310:      4
       ...
       ```

   - 以服务器（插Atlas 300I Pro推理卡）为例，非混插模式，节点包含<term>Atlas推理系列产品</term>，回显示例如下，节点上芯片个数请以实际为准。

       ```output
       root@ubuntu:~# kubectl describe node ubuntu
       Name:               ubuntu
       Roles:              worker
       Labels:             accelerator=huawei-Ascend310
                           beta.kubernetes.io/arch=amd64
       ...
       CreationTimestamp:  Wed, 22 Dec 2021 20:10:04 +0800
       Taints:             <none>
       Unschedulable:      false
       ...
       Capacity:
         cpu:                      96
         ephemeral-storage:        95596964Ki
         huawei.com/Ascend310P:    3
       ...
       Allocatable:
         cpu:                      96
         ephemeral-storage:        88102161877
         huawei.com/Ascend310P:    3
       ...
       ```

   - 以服务器（插Atlas 300I Pro推理卡）为例，混插模式，节点包含<term>Atlas推理系列产品</term>，回显示例如下，节点上芯片个数请以实际为准。

       ```output
       root@ubuntu:~# kubectl describe node ubuntu
       Name:               ubuntu
       Roles:              worker
       Labels:             accelerator=huawei-Ascend310
                           beta.kubernetes.io/arch=amd64
       ...
       CreationTimestamp:  Wed, 22 Dec 2021 20:10:04 +0800
       Taints:             <none>
       Unschedulable:      false
       ...
       Capacity:
         cpu:                      96
         ephemeral-storage:        95596964Ki
         huawei.com/Ascend310P-IPro:    1
         huawei.com/Ascend310P-V:       1
         huawei.com/Ascend310P-VPro:    1
       ...
       Allocatable:
         cpu:                      96
         ephemeral-storage:        88102161877
         huawei.com/Ascend310P-IPro:    1
         huawei.com/Ascend310P-V:       1
         huawei.com/Ascend310P-VPro:    1
       ...
       ```

<!-- end id1 -->

<!-- npu="950" id2 -->
## K8s RDMA Shared Dev Plugin<a name="ZH-CN_TOPIC_0000002524312662"></a>

请在任意节点执行以下步骤验证K8s RDMA Shared Dev Plugin的安装状态。

**操作步骤<a name="section-k8s-rdma-check"></a>**

1. 通过如下命令查看K8s集群中K8s RDMA Shared Dev Plugin的Pod，需要满足Pod的STATUS为Running，READY为1/1。如果集群中有多个计算节点安装了K8s RDMA Shared Dev Plugin，每一个节点都需要确认。

    ```shell
    kubectl get pods -n kube-system -o wide | grep rdma-shared-dp
    ```

   回显示例：

    ```output
    rdma-shared-dp-ds-fd6t8                           1/1     Running   0          74s   192.0.2.x   ubuntu       <none>           <none>
    ```

   > [!NOTE]
   > 如果Pod状态不为Running，可参考[组件Pod状态不为Running](https://gitcode.com/Ascend/mind-cluster/issues/342)章节进行处理。如果Pod状态为ContainerCreating，可参考[集群调度组件Pod处于ContainerCreating状态](https://gitcode.com/Ascend/mind-cluster/issues/343)章节进行处理。

2. 通过如下命令查看K8s集群中K8s RDMA Shared Dev Plugin的日志。

    ```shell
    kubectl logs -n kube-system {K8s RDMA Shared Dev Plugin组件的Pod名字}
    ```

   回显示例如下，表示组件正常。

    ```output
    root@ubuntu:~# kubectl logs -n kube-system rdma-shared-dp-ds-fd6t8
    [INFO]     2026/07/15 10:30:25.123456 1       hwlog/api.go:108    k8s-rdma-shared-dp.log's logger init success
    [INFO]     2026/07/15 10:30:25.456789 7       ub_device/server.go:157    huawei.com/ub_rdma device plugin endpoint started serving
    [INFO]     2026/07/15 10:30:25.567890 7       ub_device/server.go:280    ListAndWatch called by kubelet for: huawei.com/ub_rdma
    [INFO]     2026/07/15 10:30:25.567890 7       ub_device/server.go:284    Updating "huawei.com/ub_rdma" devices
    [INFO]     2026/07/15 10:30:25.567890 7       ub_device/server.go:289    exposing "8" devices
    ```

3. 通过如下命令查看K8s中节点的RDMA资源信息。如果节点详情中的“Capacity”字段和“Allocatable”字段出现了RDMA共享设备的相关信息，表示K8s RDMA Shared Dev Plugin给K8s上报资源正常，组件运行正常。

    ```shell
    kubectl describe node {K8s中的节点名}
    ```

   > [!NOTE]
   > 在K8s管理节点执行以下命令，可查询K8s中的节点名。
   >
   > ```shell
    > kubectl get node
    > ```
   >
   > 回显示例如下：
   >
   > ```output
    > NAME             STATUS   ROLES           AGE   VERSION
    > compute-node-1   Ready    worker          23h   v1.28.0
    > ```

   回显示例如下，节点上RDMA设备个数请以实际为准：

    ```output
    root@ubuntu:~# kubectl describe node compute-node-1
    Name:               compute-node-1
    Roles:              worker
    Labels:             kubernetes.io/arch=amd64
                        ...
    CreationTimestamp:  Wed, 15 Jul 2026 10:30:00 +0800
    Taints:             <none>
    Unschedulable:      false
    ...
    Capacity:
      cpu:                      64
      ephemeral-storage:        479567536Ki
      memory:                   256Gi
      huawei.com/ub_rdma:           8  # K8s已感知到该节点总共有8个RDMA共享设备
    ...
    Allocatable:
      cpu:                      64
      ephemeral-storage:        441969440446
      memory:                   256Gi
      huawei.com/ub_rdma:           8  # K8s已感知到该节点可供分配的RDMA共享设备总个数为8
    ...
    ```

<!-- end id2 -->

<!-- npu="950,A3,910b,910,310p" id3 -->
## Volcano<a name="ZH-CN_TOPIC_0000002511346325"></a>

1. 通过如下命令查看K8s集群中Volcano的两个Pod，需要满足Pod的STATUS都为Running，READY都为1/1。

    ```shell
    kubectl get pods -n volcano-system -o wide | grep volcano
    ```

   回显示例：

    ```output
    volcano-controllers-758b6d8bdd-b7g89   1/1     Running   2          166m   192.168.x.x   ubuntu       <none>           <none>
    volcano-scheduler-86775f88f-w649w      1/1     Running   2          166m   192.168.x.x     ubuntu       <none>           <none>
    ```

2. 登录Volcano Pod运行的节点，使用如下命令查看Volcano组件日志。
   - 查看volcano-controllers的日志。

       ```shell
       cat /var/log/mindx-dl/volcano-controller/volcano-controller.log
       ```

     回显示例如下，表示组件正常运行。

       ```output
       Log file created at: 2022/10/14 11:22:32
       Running on machine: volcano-controllers-758b6d8bdd-wc49r
       Binary: Built with gc go1.17.8-htrunk4 for linux/arm64
       Log line format: [IWEF]mmdd hh:mm:ss.uuuuuu threadid file:line] msg
       I1014 11:22:32.070656       1 garbagecollector.go:91] Starting garbage collector
       I1014 11:22:32.072772       1 queue_controller.go:171] Starting queue controller.
       I1014 11:22:32.652887       1 queue_controller.go:238] Begin execute SyncQueue action for queue default, current status
       I1014 11:22:32.653026       1 queue_controller_action.go:36] Begin to sync queue default.
       I1014 11:22:32.756216       1 queue_controller_action.go:82] End sync queue default.
       I1014 11:22:32.756254       1 queue_controller.go:220] Finished syncing queue default (103.399375ms).
       I1014 11:22:32.972001       1 pg_controller.go:109] PodgroupController is running ......
       I1014 11:22:32.972396       1 job_controller.go:252] JobController is running ......
       I1014 11:22:32.972423       1 job_controller.go:256] worker 1 start ......
       I1014 11:22:32.972426       1 job_controller.go:256] worker 0 start ......
       I1014 11:22:32.972426       1 job_controller.go:256] worker 2 start ......
       ...
       ```

   - 查看volcano-scheduler的日志。

       ```shell
       cat /var/log/mindx-dl/volcano-scheduler/volcano-scheduler.log
       ```

     回显示例如下，表示组件运行正常。

       ```output
       Log file created at: 2022/10/14 11:22:32
       Running on machine: volcano-scheduler-86775f88f-6dtqf
       Binary: Built with gc go1.17.8-htrunk4 for linux/arm64
       Log line format: [IWEF]mmdd hh:mm:ss.uuuuuu threadid file:line] msg
       ...
       ```

## ClusterD<a name="ZH-CN_TOPIC_0000002479386380"></a>

请在任意节点执行以下步骤验证ClusterD的安装状态。

1. 通过如下命令查看K8s集群中ClusterD的Pod，需要满足Pod的数量为1，STATUS为Running，READY为1/1。

    ```shell
    kubectl get pods -n mindx-dl -o wide | grep clusterd
    ```

   回显示例：

    ```output
    clusterd-7844cb867d-fwcj7   1/1     Running   0          2m14s   <none>   node133   <none>           <none>
    ```

2. 执行以下命令，查询ClusterD的Pod日志。

    ```shell
    kubectl logs -f -n mindx-dl {ClusterD组件的Pod名字}
    ```

   回显示例如下，表示组件正常运行。

    ```output
    [INFO]     2024/07/24 13:58:30.602051 CST 1       hwlog@v0.10.12/api.go:105    cluster-info.log's logger init success
    W0724 13:58:30.602197       1 client_config.go:617] Neither --kubeconfig nor --master was specified.  Using the inClusterConfig.  This might not work.
    [INFO]     2024/07/24 13:58:30.603416 CST 1       grpc/grpc_init.go:57    cluster info server start listen
    ...
    W0724 13:58:30.621433       1 client_config.go:617] Neither --kubeconfig nor --master was specified.  Using the inClusterConfig.  This might not work.
    [INFO]     2024/07/24 13:58:30.621911 CST 258     job/factory.go:172    delete job summary cm goroutine started
    ```

## Ascend Operator<a name="ZH-CN_TOPIC_0000002479386462"></a>

请在任意节点执行以下步骤验证Ascend Operator的安装状态。

1. 通过如下命令查看K8s集群中Ascend Operator的Pod，需要满足Pod的STATUS为Running，READY为1/1。

    ```shell
    kubectl get pods -n mindx-dl -o wide | grep ascend-operator
    ```

   回显示例：

    ```output
    ascend-operator-manager-b59774f7-8l5gn         1/1     Running   0          6m52s   192.168.x.x   ubuntu       <none>           <none>
    ```

2. 通过如下命令查看K8s集群中Ascend Operator的日志。

    ```shell
    kubectl logs -n mindx-dl {Ascend Operator组件的Pod名字}
    ```

   回显示例如下，表示组件正常运行。

    ```output
    root@ubuntu:~# kubectl logs -n mindx-dl ascend-operator-manager-b59774f7-8l5gn
    [INFO]     2023/03/20 17:48:34.308373 1       hwlog/api.go:108    ascend-operator.log's logger init success
    [INFO]     2023/03/20 17:48:34.308469 1       ascend-operator/main.go:86    ascend-operator starting and the version is xxx
    [INFO]     2023/03/20 17:48:34.964296 1       ascend-operator/main.go:101    starting manager
    ...
    ```

<!-- end id3 -->

<!-- npu="950,A3,910b" id4 -->
## Infer Operator<a name="ZH-CN_TOPIC_0000002511346370"></a>

请在任意节点执行以下步骤验证Infer Operator的安装状态。

1. 通过如下命令查看K8s集群中Infer Operator的Pod，需要满足Pod的STATUS为Running，READY为1/1。

    ```shell
    kubectl get pods -n mindx-dl -o wide | grep infer-operator
    ```

   回显示例：

    ```output
    infer-operator-manager-6bf95f6956-sdkbd         1/1     Running   0          6m52s   192.168.x.x   ubuntu       <none>           <none>
    ```

2. 通过如下命令查看K8s集群中Infer Operator的日志。

    ```shell
    kubectl logs -n mindx-dl {Infer Operator组件的Pod名字}
    ```

   回显示例如下，表示组件正常运行。

    ```output
    root@ubuntu:~# kubectl logs -n mindx-dl infer-operator-manager-6bf95f6956-sdkbd
    [INFO]     2026/03/20 16:22:12.668888 1       hwlog/api.go:164    infer-operator.log's logger init success
    ...
    ```

<!-- end id4 -->

<!-- npu="950,A3,910b,910,310p" id5 -->
## NodeD<a name="ZH-CN_TOPIC_0000002479386440"></a>

请在任意节点执行以下步骤验证NodeD的安装状态。

1. 通过如下命令查看K8s集群中NodeD的Pod，需要满足Pod的STATUS为Running，READY为1/1。如果集群中有多个节点安装了NodeD，每个节点都需要确认。

    ```shell
    kubectl get pods -n mindx-dl -o wide | grep noded
    ```

   回显示例：

    ```output
    noded-bnmwt                        1/1     Running   10         40d    192.168.x.x     ubuntu       <none>           <none>
    ```

2. 通过如下命令查看NodeD组件日志。

    ```shell
    kubectl logs -n mindx-dl {NodeD组件的Pod名字}
    ```

   回显示例如下，表示组件正常运行。

    ```output
    [INFO] 2025/05/25 15:24:19.897280 1 hwlog/api.go:108 noded.log's logger init success
    [INFO] 2025/05/25 15:24:19.897392 1 noded/main.go:93 noded starting and the version is v26.3.0_linux-x86_64
    W0525 15:24:19.897410 1 client_config.go:617] Neither --kubeconfig nor --master was specified. Using the inClusterConfig. This might not work.
    [INFO] 2025/05/25 15:24:19.994306 1 devmanager/devmanager.go:123 the dcmi version is 24.1.rc3.b060
    [INFO] 2025/05/25 15:24:19.994360 1 devmanager/devmanager.go:1071 get chip base info, cardID: 0, deviceID: 0, logicID: 0, physicID: 0
    [INFO] 2025/05/25 15:24:19.994386 1 devmanager/devmanager.go:1071 get chip base info, cardID: 1, deviceID: 0, logicID: 1, physicID: 1
    [INFO] 2025/05/25 15:24:19.994408 1 devmanager/devmanager.go:1071 get chip base info, cardID: 2, deviceID: 0, logicID: 2, physicID: 2
    [INFO] 2025/05/25 15:24:19.994430 1 devmanager/devmanager.go:1071 get chip base info, cardID: 3, deviceID: 0, logicID: 3, physicID: 3
    [INFO] 2025/05/25 15:24:19.994449 1 devmanager/devmanager.go:1071 get chip base info, cardID: 4, deviceID: 0, logicID: 4, physicID: 4
    [INFO] 2025/05/25 15:24:19.994476 1 devmanager/devmanager.go:1071 get chip base info, cardID: 5, deviceID: 0, logicID: 5, physicID: 5
    [INFO] 2025/05/25 15:24:19.994505 1 devmanager/devmanager.go:1071 get chip base info, cardID: 6, deviceID: 0, logicID: 6, physicID: 6
    [INFO] 2025/05/25 15:24:19.994528 1 devmanager/devmanager.go:1071 get chip base info, cardID: 7, deviceID: 0, logicID: 7, physicID: 7
    [WARN] 2025/05/25 15:24:19.994564 1 executor/dev_manager.go:71 deviceManager get hccsPingMeshState failed, err: dcmi get hccs ping mesh state failed cardID(0) deviceID(0) error code: -99998
    [ERROR] 2025/05/25 15:24:19.994588 1 pingmesh/controller.go:68 new device manager failed, err: dcmi get hccs ping mesh state failed cardID(0) deviceID(0) error code: -99998
    [INFO] 2025/05/25 15:24:19.999314 1 config/configurator.go:98 update fault config success
    [INFO] 2025/05/25 15:24:19.999350 1 config/configurator.go:231 init fault config from config map success
    [INFO] 2025/05/25 15:24:39.037815 1 control/controller.go:220 get node SN success, add SN(HS20200764) to node annotation
    ...
    ```

## Container Manager<a name="ZH-CN_TOPIC_0000002492269056"></a>

请在Container Manager组件部署的节点上执行以下步骤验证Container Manager组件的安装状态。

1. 查看组件服务的状态，需要满足组件状态为active \(running\)。

    ```shell
    systemctl status container-manager.service
    ```

   回显示例：

    ```output
    ● container-manager.service - Ascend container manager
         Loaded: loaded (/etc/systemd/system/container-manager.service; disabled; vendor preset: enabled)
         Active: active (running) since Wed 2025-11-26 20:56:50 UTC; 16s ago
        Process: 41459 ExecStart=/bin/bash -c container-manager run  -ctrStrategy ringRecover -logPath=/var/log/mindx-dl/container-manager/container-manager.log >/dev/null 2>&1 & (code=exited, status=0/SUCCESS)
       Main PID: 41464 (container-manag)
          Tasks: 10 (limit: 629145)
         Memory: 13.3M
         CGroup: /system.slice/container-manager.service
                 └─41464 /home/container-manager/container-manager run -ctrStrategy ringRecover
    ...
    ```

   >[!NOTE]
   >若回显中出现类似如下信息，可忽略，不影响实际功能，可能原因是未配置RoCE网卡IP地址和子网掩码。若不想打印该信息，可参见《Atlas A2 中心推理和训练硬件 HCCN Tool 接口参考》的“[配置功能\>配置RoCE网卡IP地址和子网掩码](https://support.huawei.com/enterprise/zh/doc/EDOC1100621102/426cffd9)”章节。
   >
   >```output
    >[dsmi_common_interface.c:1017][ascend][curpid:244135,244135][drv][dmp][dsmi_get_device_ip_address]devid 0 dsmi_cmd_get_device_ip_address return 1 error!
    >```

2. 查看组件日志。

    ```shell
    cat /var/log/mindx-dl/container-manager/container-manager.log
    ```

   回显以Atlas 800I A3超节点服务器为例：

    ```output
    [INFO]     2025/11/25 22:46:59.007163 1       hwlog/api.go:108    container-manager.log's logger init success
    [INFO]     2025/11/25 22:46:59.007288 1       command/run.go:150    init log success
    [INFO]     2025/11/25 22:46:59.007506 1       devmanager/devmanager.go:134    get card list from dcmi reset timeout is 60
    [INFO]     2025/11/25 22:46:59.250103 1       devmanager/devmanager.go:142    deviceManager get cardList is [0 1 2 3 4 5 6 7], cardList length equal to cardNum: 8
    [INFO]     2025/11/25 22:46:59.250267 1       devmanager/devmanager.go:171    the dcmi version is 25.5.0.b030
    [INFO]     2025/11/25 22:46:59.250405 1       devmanager/devmanager.go:235    chipName: Ascend910, devType: Ascend910A3
    ...
    ```

   如果出现如下打印信息，表示组件运行正常。

    ```output
    ...
    [INFO]     2025/11/25 22:46:59.289352 1       devmgr/workflow.go:57    init module <hwDev manager> success
    [INFO]     2025/11/25 22:46:59.293773 1       app/config.go:40    load fault config from faultCode.json success
    [INFO]     2025/11/25 22:46:59.293866 1       app/workflow.go:50    init module <fault manager> success
    [INFO]     2025/11/25 22:46:59.293901 1       app/workflow.go:76    init module <container controller> success
    [INFO]     2025/11/25 22:46:59.293930 1       app/workflow.go:64    init module <reset-manager> success
    [INFO]     2025/11/25 22:46:59.315101 378     devmgr/hwdevmgr.go:365    subscribe device fault event success
    ...
    ```

<!-- end id5 -->

<!-- npu="950" id6 -->
## DPU Exporter<a name="ZH-CN_TOPIC_0000002511346364"></a>

本章节以对接Prometheus，上报Prometheus数据为例，确认DPU Exporter组件是否正常运行。

**DPU Exporter使用镜像部署<a name="section1595201114127"></a>**

请在任意节点执行以下步骤验证DPU Exporter的安装状态。

1. 通过如下命令查看K8s集群中DPU Exporter的Pod，需要满足Pod的STATUS为Running，READY为1/1。如果集群中有多个节点安装了DPU Exporter，需要逐个确认。

    ```shell
    kubectl get pods -n dpu-exporter -o wide | grep dpu-exporter
    ```

   回显示例：

    ```output
    dpu-exporter-4ln8w   1/1     Running   0          36m   192.0.2.x   ubuntu       <none>           <none>
    ```

2. 通过如下命令查看K8s集群中DPU Exporter的日志。

    ```shell
    kubectl logs -n dpu-exporter {dpu-exporter组件的Pod名字}
    ```

   回显示例：

    ```output
    [2026-08-26 11:46:23.543462][INFO]     1       hwlog/api.go:164    dpu-exporter.log's logger init success
    [2026-08-26 11:46:23.543612][INFO]     1       logger/logger.go:59    starting dpu-exporter
    [2026-08-26 11:46:23.571542][INFO]     1       logger/logger.go:79    config loaded from /etc/dpu-exporter/config.json
    [2026-08-26 11:46:23.603552][INFO]     1       logger/logger.go:79    discovered 4 DPU cards
    [2026-08-26 11:46:23.603624][INFO]     1       logger/logger.go:79    huawei dpu manager initialized, dpu count: 4
    [2026-08-26 11:46:23.603658][INFO]     1       logger/logger.go:59    collector chains initialized
    [2026-08-26 11:46:23.603746][INFO]     1       logger/logger.go:79    config hot-reload watching /etc/dpu-exporter
    [2026-08-26 11:46:23.603801][INFO]     1       logger/logger.go:79    refresh dpu list, count: 4, time cost: 230ns
    [2026-08-26 11:46:23.603843][INFO]     1       logger/logger.go:79    dpu-exporter started, serving metrics on port 8083
    [2026-08-26 11:46:23.603963][INFO]     454     logger/logger.go:79    refresh dpu list, count: 4, time cost: 860ns
    [2026-08-26 11:46:23.604187][INFO]     460     logger/logger.go:79    starting prometheus metrics server on :8083
    ```

**DPU Exporter使用二进制部署<a name="zh-cn_topic_0000002511346365"></a>**

请在安装DPU Exporter的节点执行以下步骤验证组件的安装状态。

1. 登录部署DPU Exporter的节点，使用如下命令，查看组件服务的状态，需要满足组件状态为active \(running\)。

    ```shell
    systemctl status dpu-exporter
    ```

   回显示例：

    ```output
    root@ubuntu:~# systemctl status dpu-exporter
    ● dpu-exporter.service - Ascend dpu exporter
         Loaded: loaded (/etc/systemd/system/dpu-exporter.service; disabled; preset: disabled)
         Active: active (running) since Tue 2026-09-15 15:36:07 CST; 12min ago
    TriggeredBy: ● dpu-exporter.timer
         Process: 102249 ExecStart=/bin/bash -c /usr/local/bin/dpu-exporter -config=/etc/dpu-exporter/config.json -port=8083 >/dev/null 2>&1 & (code=exited, status=0/SUCCESS)
       Main PID: 102252 (dpu-exporter)
          Tasks: 8 (limit: 3355442)
         Memory: 9.7M
         CGroup: /system.slice/dpu-exporter.service
                 └─102252 /usr/local/bin/dpu-exporter -config=/etc/dpu-exporter/config.json -port=8083
    ...
    ```

2. 查看组件日志。

    ```shell
    cat /var/log/mindx-dl/dpu-exporter/dpu-exporter.log
    ```

   回显示例：

    ```output
    [2026-08-26 11:46:23.543462][INFO]     1       hwlog/api.go:164    dpu-exporter.log's logger init success
    [2026-08-26 11:46:23.543612][INFO]     1       logger/logger.go:59    starting dpu-exporter
    [2026-08-26 11:46:23.571542][INFO]     1       logger/logger.go:79    config loaded from /etc/dpu-exporter/config.json
    [2026-08-26 11:46:23.603552][INFO]     1       logger/logger.go:79    discovered 4 DPU cards
    [2026-08-26 11:46:23.603624][INFO]     1       logger/logger.go:79    huawei dpu manager initialized, dpu count: 4
    [2026-08-26 11:46:23.603658][INFO]     1       logger/logger.go:59    collector chains initialized
    [2026-08-26 11:46:23.603746][INFO]     1       logger/logger.go:79    config hot-reload watching /etc/dpu-exporter
    [2026-08-26 11:46:23.603801][INFO]     1       logger/logger.go:79    refresh dpu list, count: 4, time cost: 230ns
    [2026-08-26 11:46:23.603843][INFO]     1       logger/logger.go:79    dpu-exporter started, serving metrics on port 8083
    [2026-08-26 11:46:23.603963][INFO]     454     logger/logger.go:79    refresh dpu list, count: 4, time cost: 860ns
    [2026-08-26 11:46:23.604187][INFO]     460     logger/logger.go:79    starting prometheus metrics server on :8083
    ...
    ```

<!-- end id6 -->

<!-- npu="950,A3,910b" id7 -->
## Ascend Dynamic Resource Allocation<a name="ZH-CN_TOPIC_0000002511426342"></a>

使用K8s动态资源分配（Dynamic Resource Allocation，DRA）机制申请NPU资源的用户，才需要安装Ascend Dynamic Resource Allocation组件（以下简称DRA驱动）。请在任意节点执行以下步骤验证DRA驱动的安装状态。

> [!NOTE]
> 以下涉及的健康DeviceClass、设备健康属性及节点故障注解属于Ascend DRA的概念验证（POC）特性。

**操作步骤<a name="section-dra-confirm-status"></a>**

1. 通过如下命令查看K8s集群中DRA驱动的Pod，需要满足Pod的STATUS为Running，READY为1/1。如果集群中有多个计算节点安装了DRA驱动，每一个节点都需要确认。

    ```shell
    kubectl get pods -n kube-system -o wide | grep ascend-dra-driver
    ```

   回显示例：

    ```output
    NAME                                        READY   STATUS    RESTARTS   AGE     IP            NODE       NOMINATED NODE   READINESS GATES
    ascend-dra-driver-kubeletplugin-5m2xv       1/1     Running   0          74s     192.168.x.x  node1      <none>           <none>
    ```

   >[!NOTE]
   >如果Pod状态不为Running，可参考[组件Pod状态不为Running](https://gitcode.com/Ascend/mind-cluster/issues/342)章节进行处理。如果Pod状态为ContainerCreating，可参考[集群调度组件Pod处于ContainerCreating状态](https://gitcode.com/Ascend/mind-cluster/issues/343)章节进行处理。

2. 通过如下命令查看DRA驱动的日志。

    ```shell
    kubectl logs -n kube-system {DRA驱动组件的Pod名字} -c npu-kubelet-plugin
    ```

   回显示例如下，表示组件正常运行。

    ```output
    root@ubuntu:~# kubectl logs -n kube-system ascend-dra-driver-kubeletplugin-5m2xv -c npu-kubelet-plugin
    [INFO]     2026/08/30 10:20:15.123456 1       hwlog/api.go:158    npu-kubelet-plugin.log's logger init success
    [INFO]     2026/08/30 10:20:15.123567 1       main.go:44    init log module successfully.
    [INFO]     2026/08/30 10:20:15.124001 1       main.go:50    validate dra option successfully.
    [INFO]     2026/08/30 10:20:15.130221 1       main.go:57    auto-init device manager successfully.
    [INFO]     2026/08/30 10:20:15.135008 1       device/generation_910.go:69    Ascend910 enumerated 8 devices
    [INFO]     2026/08/30 10:20:15.140021 1       driver/driver.go:105    publishing ResourceSlice
    [INFO]     2026/08/30 10:20:15.141112 1       plugin/plugin.go:80    kubelet plugin registered, node=node1, driver=npu.huawei.com
    [INFO]     2026/08/30 10:20:15.142530 1       plugin/health.go:53    healthz server started, addr=11258
    [INFO]     2026/08/30 10:20:15.143008 1       main.go:71    ascend dra manager started successfully.
    ...
    ```

3. 执行以下命令，确认默认整卡类、两个健康整卡类，以及各计算节点对应的ResourceSlice。

    ```shell
    kubectl get deviceclass npu.huawei.com npu-chip-healthy.huawei.com npu-all-healthy.huawei.com
    kubectl get resourceslices --field-selector spec.driver=npu.huawei.com
    ```

   回显示例如下，节点上芯片个数请以实际为准。

    ```output
    NAME                          AGE
    npu.huawei.com                2m
    npu-chip-healthy.huawei.com   2m
    npu-all-healthy.huawei.com    2m

    NAME                                   POOLNAME   DEVICECOUNT   AGE
    00000-npu.huawei.com-node1-1a2b3       node1      8             2m
    ```

4. 对于部署<term>Ascend 950PR&950DT系列产品</term>的节点，查看该节点的ResourceSlice与节点故障明细。将命令中的`node1`和ResourceSlice名称替换为实际值。

    ```shell
    kubectl get resourceslice 00000-npu.huawei.com-node1-1a2b3 -o yaml
    kubectl get node node1 -o 'go-template={{index .metadata.annotations "huawei.com/npu.unhealthy"}}{{"\n"}}'
    kubectl get node node1 -o 'go-template={{index .metadata.annotations "huawei.com/npu.fault"}}{{"\n"}}'
    ```

   在ResourceSlice的`spec.devices`中按`name`定位设备，查看`attributes.chipHealth.string`和`attributes.networkHealth.string`。首次上报的两项属性均为`Healthy`，故障检测启动后按结果更新。`huawei.com/npu.unhealthy`列出芯片不健康的设备。`huawei.com/npu.fault`为故障明细数组，可按`device_name`和`fault_type`定位同一张卡的故障组。两类对象异步更新。注解字段说明请参见[节点故障注解](../06_api/17_ascend_dynamic_resource_allocation.md#section_dra_node_fault_annotations)。
<!-- end id7 -->

## Agent Core<a name="ZH-CN_TOPIC_0000002524428761"></a>

请在任意节点执行以下步骤验证Agent Core的安装状态。

**操作步骤<a name="section-agent-core-confirm-status"></a>**

1. 通过如下命令查看K8s集群中Agent Core的Pod，需要满足Pod的数量为1，STATUS为Running，READY为1/1。

    ```shell
    kubectl get pods -n mindx-dl -o wide | grep agent-core
    ```

   回显示例：

    ```output
    agent-core-7844cb867d-fwcj7   1/1     Running   0          2m14s   <none>   node133   <none>           <none>
    ```

2. 通过如下命令查看K8s集群中Agent Core的日志，出现“agent-core started”日志表示组件正常运行。

    ```shell
    kubectl logs -n mindx-dl {Agent Core组件的Pod名字}
    ```

   回显示例如下：

    ```output
    [2026-09-09 10:20:15,123] INFO   [agent_core.main][Process MainProcess:1][main.py:53] agent-core started: relcache + pathmap-writer + llm-secret-watch + upload gRPC :9710
    [2026-09-09 10:20:15,130] INFO   [agent_core.relcache][Process MainProcess:1][relcache.py:64] task CRs supported by agent-core: ["mindxdl.gitee.com/v1/AscendJob", "mindcluster.huawei.com/v1/InferServiceSet"]
    ...
    ```

## Node Collector<a name="ZH-CN_TOPIC_0000002524428762"></a>

请在任意节点执行以下步骤验证Node Collector的安装状态。

**操作步骤<a name="section-node-collector-confirm-status"></a>**

1. 通过如下命令查看K8s集群中Node Collector的Pod，需要满足每个计算节点均有一个Pod，且STATUS为Running，READY为1/1。

    ```shell
    kubectl get pods -n mindx-dl -o wide | grep node-collector
    ```

   回显示例：

    ```output
    node-collector-8j4kq   1/1     Running   0          45s   <none>   node1   <none>           <none>
    node-collector-m4j4r   1/1     Running   0          45s   <none>   node2   <none>           <none>
    ```

2. 通过如下命令查看K8s集群中Node Collector的日志，出现“diag node-collector gRPC listening”日志表示组件正常运行。

    ```shell
    kubectl logs -n mindx-dl {Node Collector组件的Pod名字}
    ```

   回显示例如下：

    ```output
    [2026-09-09 10:20:15,123] INFO   [node_collector.collector][Process MainProcess:1][collector.py:639] diag node-collector gRPC listening on :9720
    [2026-09-09 10:20:15,130] INFO   [node_collector.pathmap][Process MainProcess:1][pathmap.py:176] collect-manifest watch started: CM cluster-system/collect-manifest (fallback file /home/hwMindX/collect_manifest.yaml)
    ...
    ```

## Kubectl Plugin<a name="ZH-CN_TOPIC_0000002524428760"></a>

Kubectl Plugin为安装在用户机上的客户端命令行工具，不包含Pod。请在用户机执行以下步骤验证Kubectl Plugin的安装状态。

**操作步骤<a name="section-kubectl-plugin-confirm-status"></a>**

1. 执行以下命令，查看插件是否可用。

    ```shell
    kubectl ascend-diag --help
    kubectl clusterops --help
    ```

   回显示例如下，表示插件可用。

    ```output
    $ kubectl ascend-diag --help
    usage: kubectl-ascend_diag [-h] [--job JOB] [-n NAMESPACE] [--agent-core-service AGENT_CORE_SERVICE] [--refresh] [--json] [--collect-manifest PATH]

    Ascend fault diagnosis kubectl plugin

    optional arguments:
    -h, --help            show this help message and exit
    --job JOB             job name (job CR name)
    -n NAMESPACE, --namespace NAMESPACE
                            namespace
    --agent-core-service AGENT_CORE_SERVICE
                            Agent Core Service, format svc.ns:9700
    --refresh             ignore the cache, force rerun and refresh the cache
    --json                print the full JSON response
    --collect-manifest PATH
                            write a local collect_manifest.yaml into the cluster ConfigMap and exit

    $ kubectl clusterops --help
    usage: kubectl-clusterops [-h] [--create-llm-config] [--clear-llm-config] [--base-url BASE_URL] [--model MODEL]

    cluster operations kubectl plugin

    optional arguments:
    -h, --help           show this help message and exit
    --create-llm-config  configure the LLM Secret (llm-secret)
    --clear-llm-config   clear all LLM config (delete llm-secret, effective immediately)
    --base-url BASE_URL  LLM Base URL (prompted; or env LLM_BASE_URL)
    --model MODEL        LLM model name (prompted; or env LLM_MODEL)
    ```

2. （可选）执行以下命令，触发一次集群运维Agent，确认诊断链路正常。其中{job\_name}为训练任务的名称（即job CR的名称）。

    ```shell
    kubectl ascend-diag --job {job_name}
    ```
