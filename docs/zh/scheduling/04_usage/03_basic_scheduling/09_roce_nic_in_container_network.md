# 容器化网络场景下使用RoCE网卡

本章节介绍在Kubernetes中，通过Multus CNI、UB Host Device CNI和K8s RDMA Shared Dev Plugin在容器化网络场景下使用RoCE网卡的方法。

## 实现原理

**表1** 组件分工

| 组件或配置 | 作用 |
|-----------|------|
| K8s RDMA Shared Dev Plugin | 发现并上报RDMA资源；为业务Pod挂载RDMA字符设备。使用Ascend Docker Runtime场景下将需要挂载的设备名称写入 `ASCEND_RDMA_DEVICES`环境变量，由Ascend Docker Runtime完成挂载。 |
| Ascend Docker Runtime | 读取`ASCEND_RDMA_DEVICES`环境变量，为业务Pod挂载RDMA字符设备及驱动文件。 |
| Multus CNI | 读取Pod的`k8s.v1.cni.cncf.io/networks`注解及对应NAD，调用UB Host Device CNI进行网络设备挂载。 |
| UB Host Device CNI | 将申请的宿主机网卡移入Pod网络命名空间。开启`inheritHostIP`时，支持继承宿主机网卡的IP地址及关联的策略路由。 |

## 使用约束

- 通过Multus CNI和UB Host Device CNI挂载RoCE网卡时，业务Pod需使用容器化网络（`hostNetwork: false`）。主机网络（`hostNetwork: true`）场景下，容器运行时会跳过CNI网络配置流程，即使配置了`k8s.v1.cni.cncf.io/networks`注解，也无法通过NAD挂载RoCE网卡。
- 容器化网络使用场景下，K8s RDMA Shared Dev Plugin开启独占模式时，任务必须申请节点上全部的RoCE网卡设备；K8s RDMA Shared Dev Plugin开启共享模式时，申请的RoCE网卡设备需要满足与NPU的亲和关系。
- 待迁移网卡不能作为宿主机管理网络或集群默认网络使用。网卡移入Pod后，宿主机不能继续通过该接口通信。
- NAD名称、NAD中`device`指定的宿主机网卡名称、Pod中请求的接口名称必须一致。例如`ens0f0@ens0f0`。
- 多网卡场景下，需在业务启动前确保容器内各RoCE网卡的策略路由配置正确。具体请参见[检查和配置策略路由](#section_roce_policy_routing)。

## 环境准备

1. 确保各计算节点RoCE网卡处于可用状态。可以执行以下命令查看RoCE网卡网络设备的名称。

    ```shell
    rdma link show
    ```

    回显示例如下。

    ```output
    link hrn5_0/1 state ACTIVE physical_state LINK_UP netdev ens0f0
    ```

    其中，`ens0f0`为网络接口名称，用于NAD和任务网络注解。`LINK_UP`表示物理链路通，`state ACTIVE`表示可用状态。

    当NAD中的`inheritHostIP`设置为`true`时，UB Host Device CNI支持继承宿主机网卡的IP地址及关联的策略路由。建议在创建业务Pod前，根据实际组网需求在各计算节点上配置好RoCE网卡的策略路由。配置方法请参见[策略路由配置指导](https://support.huawei.com/carrier/productNewOffering?col=product&path=PBI1-262732867/PBI1-262735886/PBI1-22892969/PBI1-23710427/PBI1-258915853)。

2. （可选）安装Ascend Docker Runtime。K8s RDMA Shared Dev Plugin可与Ascend Docker Runtime协作进行字符设备的挂载，需先安装Ascend Docker Runtime，再部署K8s RDMA Shared Dev Plugin。安装流程请参见[Ascend Docker Runtime](../../05_developer_guide/00_installation_deployment/00_manual_installation/02_ascend_docker_runtime.md)。

    不同场景下RDMA字符设备、网卡驱动配置文件、动态库及`rdma-core`的配置方法请参见[容器内RDMA设备及驱动配置](./06_dpu_scheduling.md#ZH-CN_TOPIC_dpu_rdma_container_config)。

3. 部署Multus CNI插件，可参考[官方仓库](https://github.com/k8snetworkplumbingwg/multus-cni)。

   1. 执行以下命令，以DaemonSet方式部署。

      ```shell
      kubectl apply -f https://raw.githubusercontent.com/k8snetworkplumbingwg/multus-cni/master/deployments/multus-daemonset.yml
      ```

   2. 执行以下命令，确认Multus CNI是否部署成功。

      ```shell
      kubectl get pod -n kube-system -l app=multus
      ```

      回显示例如下，所有Multus Pod为**Running**表示部署成功，此时各节点的`/opt/cni/bin`目录下已生成`multus`二进制文件。

      ```output
      NAME                   READY   STATUS    RESTARTS   AGE
      kube-multus-ds-8xkl2   1/1     Running   0          74s
      kube-multus-ds-pq6vz   1/1     Running   0          68s
      ```

4. 部署UB Host Device CNI，部署流程请参见[UB Host Device CNI](../../05_developer_guide/00_installation_deployment/00_manual_installation/17_ub_host_device_cni.md)。
5. 部署K8s RDMA Shared Dev Plugin，部署流程请参见[K8s RDMA Shared Dev Plugin](../../05_developer_guide/00_installation_deployment/00_manual_installation/11_k8s_rdma_shared_dev_plugin.md)。
6. 实例化NAD。NAD资源YAML文件（`k8s-rdma-shared-dp-nad.yaml`）为RoCE网卡的各网络端口预定义NAD，NAD依赖Multus CNI提供的CRD，需在部署Multus CNI后，于YAML所在路径执行以下命令完成实例化。

    ```shell
    kubectl apply -f k8s-rdma-shared-dp-nad.yaml
    ```

    执行以下命令确认NAD实例化成功，回显应包含全部16个预定义NAD（`ens0f0`至`ens3f3`）。

    ```shell
    kubectl get network-attachment-definitions -n default
    ```

    每个网络端口对应一个NAD，共16个。以`ens0f0`为例，NAD内容示例如下。

    ```yaml
     apiVersion: "k8s.cni.cncf.io/v1"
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

    NAD字段约束及调整方法请参见[NAD配置示例](../../06_api/19_ub_host_device_cni.md#ZH-CN_TOPIC_nad_config_example)。

## 配置任务YAML

### 申请网络设备（NAD）

通过网络注解引用NAD，为业务Pod挂载RoCE网络接口，注解需覆盖全部RoCE接口。

```yaml
metadata:
  annotations:
    k8s.v1.cni.cncf.io/networks:
      ens0f0@ens0f0,ens0f1@ens0f1,ens0f2@ens0f2,ens0f3@ens0f3,
      ens1f0@ens1f0,ens1f1@ens1f1,ens1f2@ens1f2,ens1f3@ens1f3
```

- 网络注解格式为`<NAD名称>@<容器内接口名称>`，多个网络使用英文逗号分隔，如`ens0f0@ens0f0`。
- 每个接口仅引用一次，不能重复引用同一个NAD申请多张网卡。

### 申请字符设备

在业务容器中申请NPU和DPU资源。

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

## 检查和配置策略路由<a name="section_roce_policy_routing"></a>

多网卡场景下，仅依赖主路由表中的默认路由可能无法保证报文从预期的RoCE网卡发出。通过配置基于源IP地址的策略路由，可使不同源IP地址的报文通过对应的网卡发送。

当NAD中的`inheritHostIP`设置为`true`时，UB Host Device CNI在将网卡移入Pod网络命名空间时，会继承宿主机上与该网卡IP地址匹配的源地址规则，以及这些规则指定的路由表中属于该网卡的路由条目。

若宿主机已正确配置策略路由，且容器内继承的策略路由满足业务需求，则无需在容器内重复配置。

### 检查容器内策略路由<a name="section_check_roce_policy_routing"></a>

业务Pod创建成功后，进入业务容器，检查各RoCE网卡的策略路由配置。以下以IPv4为例，网卡信息及路由表规划请参见[表2](#table_roce_policy_routing_plan)。请根据实际组网情况替换示例中的参数。

**表2** 网卡及策略路由规划示例<a name="table_roce_policy_routing_plan"></a>

| 网卡名称 | IP地址 | 网关地址 | 路由表编号 | 规则优先级 |
|---------|--------|---------|----------|-----------|
| ens0f0 | 192.0.2.10/24 | 192.0.2.1 | 100 | 100 |
| ens0f1 | 198.51.100.10/24 | 198.51.100.1 | 101 | 101 |

1. 执行以下命令，查看策略路由规则。

    ```shell
    ip rule show
    ```

    回显示例如下。

    ```output
    0:      from all lookup local
    100:    from 192.0.2.10 lookup 100
    101:    from 198.51.100.10 lookup 101
    32766:  from all lookup main
    32767:  from all lookup default
    ```

    以`192.0.2.10`为源地址的报文匹配规则后查询路由表100，以`198.51.100.10`为源地址的报文匹配规则后查询路由表101。

2. 执行以下命令，查看对应路由表中的路由信息。

    ```shell
    ip route show table 100
    ip route show table 101
    ```

    回显示例如下。

    ```output
    default via 192.0.2.1 dev ens0f0 onlink
    default via 198.51.100.1 dev ens0f1 onlink
    ```

    路由表100中的默认路由指定通过网卡`ens0f0`发往网关`192.0.2.1`，路由表101中的默认路由指定通过网卡`ens0f1`发往网关`198.51.100.1`。

3. 检查各RoCE网卡的源IP地址、路由表、网关及出口网卡是否符合实际组网规划。若配置正确，则无需执行后续手动配置步骤。

### （可选）手动配置策略路由

若容器内未配置策略路由，或已有策略路由不满足业务需求，需在业务启动前根据实际组网情况在容器内补充或调整策略路由。

> [!NOTE]
>
> 若容器内已存在部分策略路由规则或路由条目，请仅补充缺失项或调整不符合组网规划的配置，避免重复添加。

以下为IPv4策略路由配置命令模板，参数说明请参见[表3](#table_roce_policy_routing_parameters)。

```shell
ip rule add from <NET_IP>/32 table <TABLE_ID> pref <PRIORITY>
ip route add default via <GW_IP> dev <IF_NAME> table <TABLE_ID> onlink
```

**表3** 策略路由命令参数说明<a name="table_roce_policy_routing_parameters"></a>

| 参数 | 说明 |
|------|------|
| `from <NET_IP>/32` | 匹配源地址为该IP的报文。 |
| `table <TABLE_ID>` | 匹配后查询的路由表编号。每张网卡使用不同的编号，例如8张网卡使用100～107，需确保未被其他配置占用。 |
| `pref <PRIORITY>` | 规则优先级，数值越小越先检查。 |
| `default via <GW_IP>` | 该表的默认路由及下一跳网关。 |
| `dev <IF_NAME>` | 出口接口，应与使用此路由表的网络接口名称一致。 |
| `onlink` | 将网关视为该接口链路上直接可达的地址。如果网关已可通过该接口直接到达，则无需配置该参数。 |

以[表2](#table_roce_policy_routing_plan)中的网卡及策略路由规划为例，配置示例如下。

```shell
# ens0f0，路由表100，规则优先级100
ip rule add from 192.0.2.10/32 table 100 pref 100
ip route add default via 192.0.2.1 dev ens0f0 table 100 onlink

# ens0f1，路由表101，规则优先级101
ip rule add from 198.51.100.10/32 table 101 pref 101
ip route add default via 198.51.100.1 dev ens0f1 table 101 onlink
```

对其余RoCE网卡按需执行上述操作。完成配置后，请参见[检查容器内策略路由](#section_check_roce_policy_routing)，确认配置是否正确。

更多组网场景下的配置方法请参见[策略路由配置指导](https://support.huawei.com/carrier/productNewOffering?col=product&path=PBI1-262732867/PBI1-262735886/PBI1-22892969/PBI1-23710427/PBI1-258915853)。
