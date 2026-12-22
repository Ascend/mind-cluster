# 亲和性调度说明<a name="ZH-CN_TOPIC_0000002511426833"></a>

亲和性调度是指通过减少资源碎片和减少网络拥塞，最大化利用昇腾AI处理器算力。

- 减少资源碎片

    任务部署后，尽量将剩余昇腾AI处理器集中在网络更通畅的单元（如节点、超节点或同一交换机下的节点）内；避免因资源分散造成昇腾AI处理器总数足够，但是任务却无法调度的场景。

- 减少网络拥塞

    昇腾AI处理器之间存在多种网络连接方式。不同产品内昇腾AI处理器的互联方式不同；产品之间根据组网的不同，昇腾AI处理器的互联方式也不同；不同的连接方式之间，网络带宽差异较大。根据不同的昇腾AI处理器互联方式，选用不同的调度策略，可以减少网络拥塞。

## 基于昇腾AI处理器的亲和性调度<a name="section926413474357"></a>

在硬件产品内部，有三种芯片互联方式。它们的调度优先级为：优先将任务调度到同一张推理卡或者训练卡内的昇腾AI处理器中；其次调度到使用HCCS互联的昇腾AI处理器中；最后调度到使用PCIe互联的昇腾AI处理器中。

> [!NOTE]
>HCCS（Huawei Cache Coherence System）是HCCL（Huawei Collective Communication Library）的硬件形态，HCCL提供了深度学习训练场景中服务器间高性能集合通信的功能。

**图 1** 昇腾AI处理器互联方式<a name="fig19751440101616"></a>

![昇腾AI处理器三种互联方式的拓扑示意：卡内互联、HCCS环内互联与PCIe环间互联](../../../../figures/scheduling/昇腾AI处理器互联方式.png "昇腾AI处理器互联方式")

不同的硬件产品内部，可能包含这三种互联方式的一种或多种，具体的调度策略如下所示：

**表 1** **基于昇腾AI处理器的亲和性调度**

|硬件形态|昇腾AI处理器互联方式|减少网络拥塞|减少资源碎片|
|--|--|--|--|
|<term>Atlas训练系列产品</term>|4个昇腾AI处理器通过HCCS互联；HCCS环间昇腾AI处理器通过PCIe互联。|申请4个及以下昇腾AI处理器的任务调度到一个HCCS环上。|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|<p>Atlas 200T A2 Box16异构子框</p><p>Atlas 200I A2 Box16异构子框</p>|8个昇腾AI处理器通过HCCS互联；HCCS环间昇腾AI处理器通过PCIe互联。|<ul><li>申请8个及以下昇腾AI处理器的任务调度到一个HCCS环上。</li><li>申请8个以上昇腾AI处理器的任务平均调度到两个环上。</li></ul>|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|<p>Atlas 900 A3 SuperPoD超节点</p><p>A200T A3 Box8超节点服务器</p><p>Atlas 800I A3超节点服务器</p><p>Atlas 800T A3超节点服务器</p>|2个昇腾AI处理器通过SIO互联，形成8个HiAM模组；每个HiAM模组通过HCCS互联。|申请的昇腾AI处理器个数为偶数时，必须调度到同一个HiAM模组上。|-|
|Atlas 800推理服务器（型号：3000）（插Atlas 300I推理卡）|每张推理卡内4个昇腾AI处理器互联，推理卡间不互联。|申请的昇腾AI处理器的个数小于4，且配置了按推理卡调度时，该任务一定调度到一张推理卡上。|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|Atlas 800推理服务器（型号：3000）（插Atlas 300I Duo推理卡）|每张推理卡内2个昇腾AI处理器通过HCCS互联，推理卡间通过PCIe互联。|<p>分布式推理调度，必须将任务调度到整张Atlas 300I Duo推理卡。</p><p>若任务需要的昇腾AI处理器数量为单数时，使用单个昇腾AI处理器的部分，将优先调度到剩余昇腾AI处理器数量为1的Atlas 300I Duo推理卡。</p>|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|服务器（插Atlas 350加速卡）（4P mesh 8/16卡）|每个Atlas 350加速卡中包含1个昇腾AI处理器，每4个Atlas 350加速卡通过扣板组成FullMesh互联。|<p>单机/分布式任务调度，必须将任务调度到整张Atlas 350加速卡内的1个或多个4P中。</p><p>若任务需要的昇腾AI处理器数量为单数时，使用单个昇腾AI处理器的部分，将优先调度到剩余昇腾AI处理器数量为1的Atlas 350加速卡。</p>|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|<p>Atlas 650E服务器</p><p>Atlas 650服务器</p>|每个服务器内8个昇腾AI处理器通过UBC形成8P mesh，服务器间通过PCIe互联。|<p>单机任务调度，必须将任务调度到某个服务器中。</p><p>若任务需要的昇腾AI处理器数量为单数时，使用单个昇腾AI处理器的部分，将优先调度到剩余昇腾AI处理器数量为1的服务器。</p>|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|<p>Atlas 850E风冷超节点</p><p>Atlas 850风冷超节点</p>|每个服务器内8个昇腾AI处理器通过HCCS互联组成mesh全连接，服务器间通过5808交换机互联，每个交换机下最多连接16个服务器，最多128个昇腾AI处理器。|<p>单机任务可申请昇腾AI处理器的数量为1-8，需要优先占满整个节点；分布式任务每个节点固定为8个昇腾AI处理器。</p>|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源（优先级依次为：优先占满节点、优先剩余保留节点、优先占满超节点）。|
|Atlas 950 SuperPoD液冷超节点|每个Atlas 950 SuperPoD液冷超节点内8个昇腾AI处理器通过HCCS互联组成mesh全连接，构成1D-FullMesh中的X轴。机架内8个OS共64个昇腾AI处理器通过LRS实现2D全互联，构成2D-FullMesh中的Y轴。机架间通过LRS输出UB x128 I/O用于Z轴连接，形成3D-FullMesh中的Z轴。|<p>单机任务可申请昇腾AI处理器的数量为1-8，需要优先占满整个节点；分布式任务每个节点固定为8个昇腾AI处理器。</p>|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源（优先级依次为：优先占满节点、优先剩余保留节点、优先占满超节点）。|
|Atlas 950 SuperPoD Flex液冷超节点|每个Atlas 950 SuperPoD Flex液冷超节点内，单节点共16个昇腾AI处理器，每8个昇腾AI处理器通过UBC形成1个8P mesh（单节点共2个8P mesh）；8P mesh间及服务器间通过5808交换机互联。|<p>单机任务可申请昇腾AI处理器的数量由huawei.com/schedule.mode决定：为soft（缺省值）时支持1-16；为hard时仅支持申请1-8和16。</p><p>分布式任务：配置huawei.com/schedule_policy为chip8-node16-sp时，每个节点固定为16个昇腾AI处理器；未配置huawei.com/schedule_policy时，默认采用芯片亲和性调度策略，huawei.com/schedule.mode为soft（缺省值）时处理器数量足够即可调度，为hard时仅支持申请1-8和16个昇腾AI处理器。</p>|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|

>[!NOTE]
>任务YAML的调度策略配置示例，请参见整卡调度中的[选择YAML示例](../03_full_npu_scheduling.md#选择yaml示例)。

## 基于节点的亲和性调度<a name="section1144182323712"></a>

节点间通过RoCE网络或者灵衢总线设备+RoCE网络连接。调度任务时，优先使用灵衢总线设备网络。RoCE网络采用Spine-Leaf网络架构，优先将网络流量控制在Leaf层内，必须使用Spine层时，保证流量均匀分布到各个Spine层。

- 采用RoCE连接的产品：Atlas 800T A2训练服务器、Atlas 800I A2推理服务器、A200I A2 Box异构组件、Atlas 200T A2 Box16异构子框、Atlas 200I A2 Box16异构子框、Atlas 800训练服务器（型号：9000）和Atlas 800训练服务器（型号：9010）
- 采用RoCE连接单层连接的产品：Atlas 800I A2推理服务器、A200I A2 Box异构组件
- 采用灵衢+RoCE连接的产品：Atlas 900 A3 SuperPoD超节点、Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 950 SuperPoD液冷超节点、Atlas 950 SuperPoD Flex液冷超节点

**图 2** 节点间网络<a name="fig1728811518184"></a>

![节点间组网示意：Spine-Leaf双层互联与单层Leaf连接，以及灵衢总线设备组成的超节点网络](../../../../figures/scheduling/节点间网络.png "节点间网络")

**表 2** **节点间亲和性调度**

|互联方式|昇腾AI处理器互联方式|调度方式|减少网络拥塞|减少组网成本|减少资源碎片|
|--|--|--|--|--|--|
|RoCE连接双层互联|通过Spine-Leaf全局双层互联|交换机亲和性调度1.0|<ul><li>优先使用一个Leaf下的节点资源。</li><li>使用跨Leaf资源时，保证上行到各个Spine的流量均匀。</li><li>一个Leaf下的多个任务，最多有一个任务可以使用Spine流量，其他任务为Leaf内的小任务。</li></ul>|-|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|RoCE连接双层互联|通过Spine-Leaf全局双层互联|交换机亲和性调度2.0|<ul><li>优先使用一个Leaf下的节点资源。</li><li>使用跨Leaf资源时，保证上行到各个Spine的流量均匀。</li><li>允许特定数量Leaf下的多个任务使用Spine流量。</li><li>一个Leaf下的多个任务，最多有一个任务可以使用Spine流量，其他任务为Leaf内的小任务。</li></ul>|-|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|RoCE连接单层连接|通过Leaf单层连接|单层交换机亲和性调度|-|使用单层组网即可满足参数面互联要求，大大降低组网成本。|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|
|灵衢总线设备+RoCE|通过Spine-Leaf全局互联，通过灵衢总线设备网络形成多个超节点|逻辑超节点亲和性调度|根据任务的切分策略，获取网络通信需求高的网络亲和单元。保证每一个网络亲和单元都是分布在一个灵衢总线设备网络下。|-|若两个资源的网络情况一致，则选择调度后产生的资源碎片少的资源。|

<!-- npu="950,A3" id5 -->
## 亲和性调度约束<a name="section_affinity_scheduling_constraints"></a>

使用超节点调度策略（`huawei.com/schedule_policy`取值以`-sp`结尾）或多级调度策略（`multilevel`）时，任务配置须同时满足以下约束：

- **可选节点一致**：同一PodGroup下的所有Pod在调度时可选择的节点必须相同，不能存在差异。各Pod可选择的节点不一致时，部分Pod无法按原拓扑调度，任务无法完成超节点或多级调度。影响可选节点的配置如下，同一PodGroup下所有Pod的配置必须相同：
    - MindCluster亲和性配置：调度策略`huawei.com/schedule_policy`、逻辑超节点大小`sp-block`、逻辑框大小`ra-block`，以及多级调度的层级拓扑约束`huawei.com/affinity-config`。
    - Kubernetes原生调度约束：`nodeSelector`、`tolerations`（节点污点taint容忍配置），以及`nodeAffinity`、`podAffinity`、`podAntiAffinity`中`requiredDuringSchedulingIgnoredDuringExecution`声明的必须项。
    - 请求资源数量：昇腾AI处理器等资源的请求数量，调度时按单个Pod请求的资源数量计算逻辑超节点或各层级所需的节点数量。
- **最小副本数等于任务副本数**：`huawei.com/schedule_minAvailable`必须等于任务副本数。超节点调度策略和多级调度策略按任务的完整副本数规划拓扑，最小副本数小于任务副本数时，部分Pod按拓扑完成调度后，剩余Pod不再满足拓扑约束。

> [!NOTE]
>
> 各Pod的调度约束相同时，`podAffinity`、`podAntiAffinity`的必须项仍会随调度过程变化：先调度的Pod占用节点后，后续Pod可选择的节点随之改变（`podAntiAffinity`排除已占用的节点，`podAffinity`要求调度到满足标签选择器的已调度Pod所在的拓扑域），导致同一任务中前后Pod可选择的节点不一致。配置此类必须项时，需保证先调度的Pod不会改变后续Pod可选择的节点，否则任务无法按原拓扑完成超节点或多级调度。
<!-- end id5 -->

<!-- npu="950,A3" id1 -->
## 亲和性自动降级<a name="section_affinity_auto_downgrade"></a>

超节点任务按`sp-block`、`ra-block`划分逻辑超节点（详细请参见[逻辑超节点亲和性调度](./04_node_based_affinity.md#逻辑超节点亲和性调度)），多级调度任务通过`huawei.com/affinity-config`声明层级拓扑约束。当集群资源碎片化、节点故障未恢复时，任务可能长时间无法按原始拓扑约束调度而持续处于Pending状态。开启亲和性自动降级后，Volcano会在任务持续无法按原始约束调度时按档位自动放宽约束，使任务能够使用更小粒度的资源完成调度，避免任务无限等待。

> [!NOTE]
>
> 降级仅放宽节点间或层级间的拓扑约束，不改变节点内昇腾AI处理器的亲和性，也不会修改任务YAML中配置的`sp-block`、`ra-block`或`affinity-config`。降级后任务通信性能可能下降。对拓扑敏感的任务请谨慎开启。

**支持的产品形态与调度策略<a name="section_downgrade_products"></a>**

| 产品形态                                                  |调度策略|降级约束字段|
|-------------------------------------------------------|--|--|
| Atlas 900 A3 SuperPoD超节点、Atlas 9000 A3 SuperPoD集群算力系统 |`chip2-node16-sp`、`chip2-node8-sp`|`sp-block`|
| Atlas 850E风冷超节点、Atlas 850风冷超节点                        |`chip8-node8-sp`|`sp-block`|
| Atlas 950 SuperPoD Flex液冷超节点                            |`chip8-node16-sp`|`sp-block`|
| Atlas 950 SuperPoD液冷超节点                               |`chip8-node8-ra64-sp`|`ra-block`、`sp-block`|
| 多级调度                                                  |`multilevel`|层级`affinity-config`|

**通用降级规则<a name="section_downgrade_rules"></a>**

- 任务每持续1个回退时间（`huawei.com/scheduler.downgrade.timeout`，参见[Volcano启动参数](../../../05_developer_guide/00_installation_deployment/00_manual_installation/05_volcano.md#row_scheduler_downgrade_timeout)）无法调度，任务亲和性降级档位加1。
- 降级档位由每个任务全部Pod Pending的时长确定。Volcano同一调度session内不会连续下调。
- 任务首次按降级后的约束完成调度后，当前档位固定，不再继续降级。仅Job级重调度（本次调度范围内全部任务重新待调度）会将档位重置为原始配置，并按已累计的等待时长重新推导。
- 任务全部完成调度后，降级档位仍保留；后续该任务的部分Pod重新待调度时，未调度的Pod沿用已生效档位，不会继续降级。

**使用约束<a name="section_downgrade_constraints"></a>**

- 本功能仅支持在MindCluster 26.3.0及以上版本中使用。
- 仅使用超节点调度策略（`huawei.com/schedule_policy`配置为`chip2-node16-sp`、`chip2-node8-sp`、`chip8-node8-sp`或`chip8-node8-ra64-sp`）以及多级调度策略（`multilevel`）的任务生效，其他调度策略即使配置降级窗口也不会降级。
- 降级特性默认开启。可通过Volcano启动参数或任务注解`huawei.com/scheduler.downgrade.timeout`配置降级窗口并关闭降级开关，任务级别配置优先于全局配置。开启后与Job级重调度、Pod级重调度及进程级恢复兼容。
- 任务调度最小副本数（`huawei.com/schedule_minAvailable`）需要等于任务副本数，参见[亲和性调度约束](#section_affinity_scheduling_constraints)。

**配置降级窗口<a name="section_downgrade_config"></a>**

降级窗口支持全局配置与任务级别配置，均使用`huawei.com/scheduler.downgrade.timeout`，取值范围为`[1, 86400]`（单位：秒）或`-1`，详细取值说明请参见[huawei.com/scheduler.downgrade.timeout](../../../06_api/01_volcano.md#row_scheduler_downgrade_pod)：

- 全局配置：通过Volcano启动参数配置，对所有任务生效，默认值为120秒，配置为`-1`时关闭全局降级开关。配置方法请参见[安装Volcano](../../../05_developer_guide/00_installation_deployment/00_manual_installation/05_volcano.md#安装volcano)。
- 任务级别配置：在任务PodGroup或Pod的`metadata.annotations`中增加如下注解，对该任务生效；存在任务级别配置时忽略全局配置。

```yaml
metadata:
  annotations:
    huawei.com/scheduler.downgrade.timeout: "60"   # 任务级降级窗口为60秒，配置为-1时关闭该任务的降级开关
```

**查看降级结果<a name="section_downgrade_observe"></a>**

降级生效后，Volcano在成功调度的Pod上写入以下只读注解，用户不可修改：

- `huawei.com/scheduler.downgrade.timestamp`：降级生效时间，Unix时间戳，单位为秒。
- `huawei.com/scheduler.downgrade.effected-config`：当前生效的降级约束，由调度策略序列化的JSON表示，具体取值参见下文各策略说明。

同一任务的不同Pod可能记录不同的降级档位，判断任务当前生效的档位时，取该任务所有Pod中最新的`huawei.com/scheduler.downgrade.timestamp`及对应的`huawei.com/scheduler.downgrade.effected-config`。

<!-- npu="950,A3" id2 -->
### 超节点亲和性自动降级（sp-block）<a name="section_sp_block_downgrade"></a>

适用于A3超节点、Atlas 850E风冷超节点、Atlas 850风冷超节点与Atlas 950 SuperPoD Flex液冷超节点（`chip2-node16-sp`、`chip2-node8-sp`、`chip8-node8-sp`、`chip8-node16-sp`策略），降级仅约束`sp-block`，逐档减半。减半后的`sp-block`必须为整节点数（即节点内昇腾AI处理器数量的整数倍），否则直接降至单节点底线。降级底线为单个节点的昇腾AI处理器数量，降至底线后不再继续降级；若资源仍不满足，任务继续等待。

**表 3** 超节点亲和性自动降级档位示例（每节点16个昇腾AI处理器，原始`sp-block`为4个节点，如Atlas 950 SuperPoD Flex液冷超节点）

<a name="table_a3_downgrade_level"></a>

|档位|累计等待时长|生效`sp-block`（昇腾AI处理器个数）|逻辑超节点的节点数|
|--|--|--|--|
|第0档（原始）|小于1个回退时间|64|4|
|第1档|达到1个回退时间|32|2|
|第2档|达到2个回退时间|16|1|

`huawei.com/scheduler.downgrade.effected-config`取值为`{"sp-block":16}`这类取值，数值为生效`sp-block`对应的昇腾AI处理器个数，例如`{"sp-block":16}`表示已降至单节点底线。
<!-- end id2 -->

<!-- npu="950" id3 -->
### 逻辑框亲和性自动降级（ra-block、sp-block）<a name="section_ra64_sp_downgrade"></a>

适用于Atlas 950 SuperPoD液冷超节点（`chip8-node8-ra64-sp`策略），降级分两个阶段：先降低`ra-block`，逐档减半直至整节点（rack内节点数）；`ra-block`降至整节点后，再逐档降低`sp-block`直至单节点底线。

`huawei.com/scheduler.downgrade.effected-config`取值为`{"sp-block":16,"ra-block":8}`这类取值，数值分别为生效的sp-block与ra-block对应的NPU数量。
<!-- end id3 -->

<!-- npu="A3" id4 -->
### 多级调度亲和性自动降级<a name="section_multi_level_downgrade"></a>

多级调度任务通过`huawei.com/affinity-config`声明层级拓扑约束（如`level1=2,level2=4`）。开启亲和性自动降级后，任务持续无法按原始层级调度时，按`level1`、`level2`……由低到高（由细到粗）的顺序逐档放宽约束，直至全部层级约束消失（等价于整卡调度）。

- 每经过一个回退时间（`huawei.com/scheduler.downgrade.timeout`），对当前待降层级的ReqNode逐档减半；某层ReqNode降至1（约束消失）后，开始降上一层级，依此类推。
- 减半后若破坏“上层ReqNode是下层的整数倍”关系，该层直接降到1。
- 全部中间层级ReqNode均为1后，层级约束完全失效，退化为整卡调度。

`huawei.com/scheduler.downgrade.effected-config`取值为JSON对象，键为层级名、值为生效后的ReqNode，如`{"level1":1,"level2":2}`。
<!-- end id4 -->

<!-- end id1 -->
