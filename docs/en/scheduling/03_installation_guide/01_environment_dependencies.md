# Environment Dependencies<a name="ZH-CN_TOPIC_0000002511346315"></a>

This chapter describes the environment dependencies for deploying cluster scheduling components, including software dependencies, networking requirements, and software and hardware specifications.

## Software Dependencies<a name="ZH-CN_TOPIC_0000002479226378"></a>

**Ascend Docker Runtime<a name="section14779174114012"></a>**

- The Docker version in the current environment must be 18.09 and later.
- The host machine must have the drivers and firmware installed. For details, see [Installing the NPU Driver and Firmware](https://www.hiascend.com/document/detail/en/CANNCommunityEdition/920/softwareinst/instg/instg_0005.html?Mode=PmIns&InstallType=local&OS=openEuler) in the *CANN Software Installation*.
<!-- npu="310b" id1 -->
- For Atlas 500 A2 intelligent station, installing Ascend Docker Runtime requires modifying the Docker configuration. Run the **vi /etc/sysconfig/docker** command to delete the `--config-file=""` parameter, and run **systemctl restart docker** to make the configuration take effect.
- The MEF service pre-installed on the Atlas 500 A2 intelligent station performs security hardening on Docker. Ascend Docker Runtime does not support running in a security-hardened Docker environment. If you need to use Ascend Docker Runtime, manually uninstall the MEF service by referring to the "[Uninstalling MEF Edge](https://gitcode.com/Ascend/MEF/blob/master/docs/en/user_guide/installation_guide.md#uninstalling-mef-edge)" in the *MindEdge Framework User Guide*.

    >[!NOTE]
    >
    >Run the **systemctl status docker** command. If the returned information contains the `/docker_entrypoint.sh` field, Docker has been security-hardened by the MEF service.
<!-- end id1 -->

**Other Cluster Scheduling Components<a name="section172351929104018"></a>**

The dependencies for the Arm architecture and x86_64 architecture are different. The cluster scheduling components support both IPv4 and IPv6, and use IPv4 by default.

**Table 1** Software environment

<a name="table20235172944010"></a>

|Software Name|Supported Version                                                                                                                                                                                                                                                                                                               |Installation Location| Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
|--|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Kubernetes | 1.17.x ~ 1.36.x (1.21.x and later recommended) <ul><li>It is recommended to choose the latest patch version.</li><li>If Volcano is required, install Kubernetes 1.21.x or later. For specific Kubernetes versions, refer to the [Volcano official website for corresponding Kubernetes versions](https://github.com/volcano-sh/volcano/blob/master/README.md#kubernetes-compatibility).</li><li>If Ascend Dynamic Resource Allocation is required, install Kubernetes 1.36.x.</li></ul> | All nodes | For usage guidance, see the [Kubernetes documentation](https://kubernetes.io/docs/). |
| (Optional) Docker | 18.09.x ~ 28.5.1                                                                                                                                                                                                                                                                                                      | All nodes | Available from the [Docker community or official website](https://docs.docker.com/engine/install/). The Docker version must be compatible with Kubernetes; refer to the Kubernetes [release notes](https://github.com/kubernetes/kubernetes/tree/master/CHANGELOG) or the Kubernetes community for compatibility information. It is recommended to choose the latest patch version. <div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody"><p>Lower versions of Docker restrict the `clone` system call for security reasons, but the interception policy is overly strict and may incorrectly block legitimate thread creation. Volcano's internal CGO components rely on native threading capabilities; if thread creation is blocked, it will directly cause process crashes. Therefore, when using openEuler as the base image to build Volcano component images, Docker version must be no lower than <b>20.10.10</b>.</p></div></div> |
| (Optional) containerd | 1.4.x ~ 2.3.3 (1.6.x recommended)                                                                                                                                                                                                                                                                                            | All nodes | Available from the [containerd official website](https://containerd.io/downloads/) or [community](https://github.com/containerd/containerd/blob/main/docs/getting-started.md#installing-containerd). It is recommended to choose the latest patch version. Pay attention to the [CRI version](https://kubernetes.io/docs/setup/production-environment/container-runtimes/#cri-versions) compatible with your Kubernetes version. |
| (Optional) CRI-O | 1.17.x ~ 1.36.x                                                                                                                                                                                                                                                                                            | All nodes | Available from the [CRI-O community](https://github.com/cri-o/cri-o). It is recommended to choose the latest patch version. Pay attention to the [CRI version](https://kubernetes.io/docs/setup/production-environment/container-runtimes/#cri-versions) compatible with your Kubernetes version. |
| Ascend AI Processor driver and firmware | Select the driver and firmware compatible with MindCluster based on the actual hardware device model by referring to [Version Mapping–Training](https://support.huawei.com/enterprise/en/ascend-computing/ascend-training-solution-pid-258915853/software) or [Version Mapping–Inference](https://support.huawei.com/enterprise/en/ascend-computing/ascend-inference-solution-pid-258915651) | Compute nodes | For guidance, refer to the [Driver and Firmware Installation and Upgrade Guide](https://support.huawei.com/enterprise/en/ascend-computing/ascend-hdk-pid-252764743) for each hardware product. <div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody"><p>To ensure that NPU Exporter can be installed by a non-root user (e.g., hwMindX) in binary deployment, use the `--install-for-all` parameter when installing the driver. Example:</p><pre class="screen">./Ascend-hdk-&lt;chip_type&gt;-npu-driver_&lt;version&gt;_linux-&lt;arch&gt;.run --full --install-for-all</pre></div></div> |
| (Optional) CANN | If only cluster scheduling components are installed, CANN is not required. Users can choose to install the required CANN package based on actual needs; refer to the version compatibility table for the corresponding software package. | Compute nodes or training/inference containers | For installing CANN package on the host, refer to the [CANN Software Installation](https://www.hiascend.com/document/detail/en/CANNCommunityEdition/920/softwareinst/instg/instg_0000.html?Mode=PmIns&InstallType=netconda&OS=openEuler). <div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody">If using soft partitioning virtualization, CANN must be installed. The compatible CANN version is 8.5.0. For details, see [vCANN-RT](https://gitcode.com/openeuler/ubs-virt/blob/master/ubs-virt-enpu/vcann-rt/README.md).</div></div> |
| Python | 3.8 ~ 3.12 | Inside training or inference containers | The Python version should align with the specific AI framework being used. |

>[!NOTE]
>
>- Choose to install Docker, containerd, or CRI-O based on the actual service scenario.
>- For installing the operating system on Atlas servers, see the [Installation Guide (Arm)](https://support.huawei.com/enterprise/en/ascend-computing/a800-9000-pid-250702818?category=installation-upgrade&subcategory=software-deployment-guide) and [Installation Guide (x86_64)](https://support.huawei.com/enterprise/en/ascend-computing/a800-9010-pid-250702809?category=installation-upgrade&subcategory=software-deployment-guide). The installation guides do not cover all the operating systems mentioned above and are for reference only.
>- <term>Atlas A2 training products</term> have different operating system requirements in virtual machine scenarios.

## Networking Requirements<a name="ZH-CN_TOPIC_0000002479386452"></a>

Since Volcano, the core scheduling component for cluster scheduling, is currently deployed on the management node of K8s, the following recommendations are made for deploying the management node based on K8s deployment requirements to ensure service health and stability. You can make adjustments based on your own service characteristics.

- Management nodes should be separated from compute nodes and storage nodes. It is recommended to use a dedicated server for deployment.
- If the cluster is large in scale or has high requirements for service reliability, multiple management nodes are required.

**Deployment Logic Diagram<a name="section10677192773320"></a>**

**Figure 1** Deployment logic diagram<a name="zh-cn_topic_0000001382921066_fig1081627298"></a>

![Cluster deployment logic diagram: management, compute, and storage nodes are deployed separately, and the network planes are divided into the service plane, storage plane, and parameter plane](../../figures/scheduling/deployment-logic-3.png)

The node types in a data center cluster are generally classified into the following three types:

- Management node (Master node): Manages the cluster and is responsible for distributing training and inference jobs to each compute node for execution. Cluster scheduling components associated with the master node can be installed.
- Compute node (Worker node): Executes training and inference jobs. Cluster scheduling components associated with the worker node can be installed.
- Storage node: stores data such as datasets and models output from training.

Divide the network planes into:

- Service plane: Used for K8s cluster service management.
- Storage plane: Used to read training datasets from storage nodes. Because there are certain bandwidth requirements, it is recommended to use a separate network plane and network port to connect training nodes (management nodes or compute nodes) with storage nodes.
- Parameter plane: Used for parameter exchange between training nodes during distributed training.

## Software and Hardware Specifications<a name="ZH-CN_TOPIC_0000002479386424"></a>

**Operating System Disk Partition<a name="section13457101811533"></a>**

The recommended operating system disk partition is shown in [Table 2](#table147711423499).

**Table 2**  Disk space planning

<a name="table147711423499"></a>

|Partition|Description|Size|Boot Flag|
|--|--|--|--|
|/boot|Boot partition.|500 MB|on|
|/var|Partition for storing data generated during software operation, such as logs and caches.|> 300 GB|off|
|/var/lib/docker|Partition for storing Docker images and containers.<div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody">Docker images and containers are stored in the /var/lib/docker partition by default. If the usage of the /var/lib/docker partition exceeds 85%, K8s will trigger the resource eviction mechanism. Ensure that the usage of the /var/lib/docker partition remains below 85% during use.</div></div>|> 300 GB|off|
|/etc/mindx-dl|This partition stores imported certificates, KubeConfig, and other files. It is recommended to configure 100 MB, which can be adjusted based on actual conditions.|100 MB|off|
|/|Main partition.|> 300 GB|off|

**Hardware Specifications<a name="section8991121132815"></a>**

The hardware must meet the following requirements:

**Table 3** Resource requirements

<a name="table292311420386"></a>

|Name|Requirement|
|--|--|
|CPU|Management node CPU > 32 cores|
|Memory|Management node memory > 64 GB|
|Disk space|> 1 TB. For disk space planning, see [Table 2](#table147711423499)|
|Network|<ul><li>Out-of-band management (BMC): ≥ 1 Gbit/s</li><li>In-band management (SSH): ≥ 1 Gbit/s</li><li>Service plane: ≥ 10 Gbit/s</li><li>Storage plane: ≥ 25 Gbit/s</li><li>Parameter plane: 100 Gbit/s or 200 Gbit/s</li></ul>|

**Cluster Scheduling Component Resource Configuration Requirements<a name="section168471642185618"></a>**

The cluster scheduling component resource configuration must meet the following requirements:

**Table 4** Resource configuration requirements for components installed on management nodes

<a name="table1259491717587"></a>
<table><thead align="left"><tr id="row13594171755810"><th class="cellrowborder" rowspan="2" valign="top" id="mcps1.2.8.1.1"><p id="p16594201795815"><a name="p16594201795815"></a><a name="p16594201795815"></a>Component</p>
</th>
<th class="cellrowborder" colspan="2" valign="top" id="mcps1.2.8.1.2"><p id="p115944179581"><a name="p115944179581"></a><a name="p115944179581"></a>Up to 100 Nodes</p>
</th>
<th class="cellrowborder" colspan="2" valign="top" id="mcps1.2.8.1.3"><p id="p12594217115811"><a name="p12594217115811"></a><a name="p12594217115811"></a>500 Nodes</p>
</th>
<th class="cellrowborder" colspan="2" valign="top" id="mcps1.2.8.1.4"><p id="p1293144765912"><a name="p1293144765912"></a><a name="p1293144765912"></a>1,000 Nodes</p>
</th>
</tr>
<tr id="row124371832162218"><th class="cellrowborder" valign="top" id="mcps1.2.8.2.1"><p id="p243733210220"><a name="p243733210220"></a><a name="p243733210220"></a>CPU (Unit: Core)</p>
</th>
<th class="cellrowborder" valign="top" id="mcps1.2.8.2.2"><p id="p1437193212222"><a name="p1437193212222"></a><a name="p1437193212222"></a>Memory (Unit: GB)</p>
</th>
<th class="cellrowborder" valign="top" id="mcps1.2.8.2.3"><p id="p543773216224"><a name="p543773216224"></a><a name="p543773216224"></a>CPU (Unit: Core)</p>
</th>
<th class="cellrowborder" valign="top" id="mcps1.2.8.2.4"><p id="p1260710142233"><a name="p1260710142233"></a><a name="p1260710142233"></a>Memory (Unit: GB)</p>
</th>
<th class="cellrowborder" valign="top" id="mcps1.2.8.2.5"><p id="p54375321221"><a name="p54375321221"></a><a name="p54375321221"></a>CPU (Unit: Core)</p>
</th>
<th class="cellrowborder" valign="top" id="mcps1.2.8.2.6"><p id="p1965417425238"><a name="p1965417425238"></a><a name="p1965417425238"></a>Memory (Unit: GB)</p>
</th>
</tr>
</thead>
<tbody><tr id="row10594191713589"><td class="cellrowborder" valign="top" width="14.34%" headers="mcps1.2.8.1.1 mcps1.2.8.2.1 "><p id="p75941817155816"><a name="p75941817155816"></a><a name="p75941817155816"></a><span id="ph525518226126"><a name="ph525518226126"></a><a name="ph525518226126"></a>Volcano</span> Scheduler</p>
</td>
<td class="cellrowborder" valign="top" width="14.729999999999999%" headers="mcps1.2.8.1.2 mcps1.2.8.2.2 "><p id="p16594161785820"><a name="p16594161785820"></a><a name="p16594161785820"></a>2.5</p>
</td>
<td class="cellrowborder" valign="top" width="14.05%" headers="mcps1.2.8.1.2 mcps1.2.8.2.3 "><p id="p75661624202111"><a name="p75661624202111"></a><a name="p75661624202111"></a>2.5</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.3 mcps1.2.8.2.4 "><p id="p359415171584"><a name="p359415171584"></a><a name="p359415171584"></a>4</p>
</td>
<td class="cellrowborder" valign="top" width="13.780000000000001%" headers="mcps1.2.8.1.3 mcps1.2.8.2.5 "><p id="p960771462311"><a name="p960771462311"></a><a name="p960771462311"></a>5</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.4 mcps1.2.8.2.6 "><p id="p5931164705914"><a name="p5931164705914"></a><a name="p5931164705914"></a>5.5</p>
</td>
<td class="cellrowborder" valign="top" width="14.000000000000002%" headers="mcps1.2.8.1.4 "><p id="p14654342142315"><a name="p14654342142315"></a><a name="p14654342142315"></a>8</p>
</td>
</tr>
<tr id="row859401719586"><td class="cellrowborder" valign="top" width="14.34%" headers="mcps1.2.8.1.1 mcps1.2.8.2.1 "><p id="p185941517145811"><a name="p185941517145811"></a><a name="p185941517145811"></a><span id="ph154111939182412"><a name="ph154111939182412"></a><a name="ph154111939182412"></a>Volcano</span> Controller</p>
</td>
<td class="cellrowborder" valign="top" width="14.729999999999999%" headers="mcps1.2.8.1.2 mcps1.2.8.2.2 "><p id="p19594101705811"><a name="p19594101705811"></a><a name="p19594101705811"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="14.05%" headers="mcps1.2.8.1.2 mcps1.2.8.2.3 "><p id="p18566172414211"><a name="p18566172414211"></a><a name="p18566172414211"></a>2.5</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.3 mcps1.2.8.2.4 "><p id="p15941817195810"><a name="p15941817195810"></a><a name="p15941817195810"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="13.780000000000001%" headers="mcps1.2.8.1.3 mcps1.2.8.2.5 "><p id="p19607101417238"><a name="p19607101417238"></a><a name="p19607101417238"></a>3</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.4 mcps1.2.8.2.6 "><p id="p9931144725915"><a name="p9931144725915"></a><a name="p9931144725915"></a>2.5</p>
</td>
<td class="cellrowborder" valign="top" width="14.000000000000002%" headers="mcps1.2.8.1.4 "><p id="p10654542122312"><a name="p10654542122312"></a><a name="p10654542122312"></a>4</p>
</td>
</tr>
<tr id="row19828191113591"><td class="cellrowborder" valign="top" width="14.34%" headers="mcps1.2.8.1.1 mcps1.2.8.2.1 "><p id="p182871175916"><a name="p182871175916"></a><a name="p182871175916"></a>Infer Operator</p>
</td>
<td class="cellrowborder" valign="top" width="14.729999999999999%" headers="mcps1.2.8.1.2 mcps1.2.8.2.2 "><p id="p2082881195911"><a name="p2082881195911"></a><a name="p2082881195911"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="14.05%" headers="mcps1.2.8.1.2 mcps1.2.8.2.3 "><p id="p12567122472117"><a name="p12567122472117"></a><a name="p12567122472117"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.3 mcps1.2.8.2.4 "><p id="p15828111145917"><a name="p15828111145917"></a><a name="p15828111145917"></a>4</p>
</td>
<td class="cellrowborder" valign="top" width="13.780000000000001%" headers="mcps1.2.8.1.3 mcps1.2.8.2.5 "><p id="p460741414230"><a name="p460741414230"></a><a name="p460741414230"></a>4</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.4 mcps1.2.8.2.6 "><p id="p1993154735916"><a name="p1993154735916"></a><a name="p1993154735916"></a>8</p>
</td>
<td class="cellrowborder" valign="top" width="14.000000000000002%" headers="mcps1.2.8.1.4 "><p id="p265434215235"><a name="p265434215235"></a><a name="p265434215235"></a>8</p>
</td>
</tr>
<tr id="row19828191113591"><td class="cellrowborder" valign="top" width="14.34%" headers="mcps1.2.8.1.1 mcps1.2.8.2.1 "><p id="p182871175916"><a name="p182871175916"></a><a name="p182871175916"></a>Ascend Operator</p>
</td>
<td class="cellrowborder" valign="top" width="14.729999999999999%" headers="mcps1.2.8.1.2 mcps1.2.8.2.2 "><p id="p2082881195911"><a name="p2082881195911"></a><a name="p2082881195911"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="14.05%" headers="mcps1.2.8.1.2 mcps1.2.8.2.3 "><p id="p12567122472117"><a name="p12567122472117"></a><a name="p12567122472117"></a>2.5</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.3 mcps1.2.8.2.4 "><p id="p15828111145917"><a name="p15828111145917"></a><a name="p15828111145917"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="13.780000000000001%" headers="mcps1.2.8.1.3 mcps1.2.8.2.5 "><p id="p460741414230"><a name="p460741414230"></a><a name="p460741414230"></a>3</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.4 mcps1.2.8.2.6 "><p id="p1993154735916"><a name="p1993154735916"></a><a name="p1993154735916"></a>2.5</p>
</td>
<td class="cellrowborder" valign="top" width="14.000000000000002%" headers="mcps1.2.8.1.4 "><p id="p265434215235"><a name="p265434215235"></a><a name="p265434215235"></a>4</p>
</td>
</tr>
<tr id="row138951522135910"><td class="cellrowborder" valign="top" width="14.34%" headers="mcps1.2.8.1.1 mcps1.2.8.2.1 "><p id="p9895152214593"><a name="p9895152214593"></a><a name="p9895152214593"></a><span id="ph189871659101117"><a name="ph189871659101117"></a><a name="ph189871659101117"></a>ClusterD</span></p>
</td>
<td class="cellrowborder" valign="top" width="14.729999999999999%" headers="mcps1.2.8.1.2 mcps1.2.8.2.2 "><p id="p10895152216594"><a name="p10895152216594"></a><a name="p10895152216594"></a>1</p>
</td>
<td class="cellrowborder" valign="top" width="14.05%" headers="mcps1.2.8.1.2 mcps1.2.8.2.3 "><p id="p175671244212"><a name="p175671244212"></a><a name="p175671244212"></a>1</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.3 mcps1.2.8.2.4 "><p id="p158951922165910"><a name="p158951922165910"></a><a name="p158951922165910"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="13.780000000000001%" headers="mcps1.2.8.1.3 mcps1.2.8.2.5 "><p id="p1460717147234"><a name="p1460717147234"></a><a name="p1460717147234"></a>2</p>
</td>
<td class="cellrowborder" valign="top" width="14.549999999999999%" headers="mcps1.2.8.1.4 mcps1.2.8.2.6 "><p id="p129318474598"><a name="p129318474598"></a><a name="p129318474598"></a>4</p>
</td>
<td class="cellrowborder" valign="top" width="14.000000000000002%" headers="mcps1.2.8.1.4 "><p id="p1265416427235"><a name="p1265416427235"></a><a name="p1265416427235"></a>8</p>
</td>
</tr>
</tbody>
</table>

**Table 5** Resource configuration requirements for components installed on compute nodes

<a name="table8522160193317"></a>

|Component |CPU (Unit: Core)|Memory (Unit: GB)|
|--|--|--|
|Ascend Device Plugin|0.5|0.5|
|NodeD|0.5|0.3|
|NPU Exporter|1|1|
|K8s RDMA Shared Dev Plugin|0.5|0.5|
|Ascend Dynamic Resource Allocation|0.5|0.5|
|Ascend Docker Runtime|A Docker service plugin that does not require dedicated CPU|A Docker service plugin that does not require dedicated memory space|
