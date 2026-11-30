# NPU硬件故障检测与恢复<a name="ZH-CN_TOPIC_0000002518340693"></a>

在无K8s的场景下，训练或推理进程异常后，没有有效的恢复手段。为了解决上述问题，可以配置容器恢复特性。若要支持容器恢复特性，需要安装Container Manager组件。Container Manager组件的安装操作详细请参见[安装部署](../../05_developer_guide/00_installation_deployment/00_manual_installation/00_obtaining_software_packages.md)。

## 特性说明<a name="ZH-CN_TOPIC_0000002486738074"></a>

<a name="table1866285218270"></a>

|功能名称|说明|原理介绍及配置步骤|
|--|--|--|
|故障检测|该特性具有故障检测功能，支持实时检测350+硬件类故障。|[故障检测](#故障检测)|
|故障处理|该特性具有故障处理功能，以下故障发生后不需要人工介入就可自动恢复故障设备。<ul><li>故障级别为RestartRequest；配置项为RestartRequestCodes</li><li>故障级别为RestartBusiness；配置项为RestartBusinessCodes</li><li>故障级别为FreeRestartNPU；配置项为FreeRestartNPUCodes</li><li>故障级别为RestartNPU；配置项为RestartNPUCodes</li></ul>|[故障处理](#故障处理)|
|容器恢复|该特性具有容器恢复功能，用户可配置容器启停的策略，针对故障级别配置为RestartRequestCodes、RestartBusinessCodes、FreeRestartNPUCodes和RestartNPUCodes的故障，故障发生时将容器停止，故障恢复后重新将容器拉起。对于分布式任务容器，可通过`-leaderIp`和`-leaderAddrs`等启动参数配置Leader节点和普通节点，实现跨节点一致性恢复。|[容器恢复](#容器恢复)|

>[!NOTE]
>本特性不适用于算力虚拟化场景，不支持共享设备特性及混插模式。特权容器需通过设备配置或ASCEND_VISIBLE_DEVICES环境变量显式挂载NPU才会被管理。

## 故障检测<a name="ZH-CN_TOPIC_0000002518738073"></a>

### 方案说明<a name="ZH-CN_TOPIC_0000002518738601"></a>

Container Manager启动时会先注册DCMI故障订阅接口，故障发生时驱动通过该接口将故障事件上报给Container Manager，故障恢复时通过该接口将恢复事件上报给Container Manager。

NPU发生故障时，将该信息上报给NPU驱动的故障管理框架。故障管理框架收到故障信息后，通过DCMI接口上报给Container Manager，如[图1](#fig610813710515)所示。

**图 1** 故障检测原理图<a name="fig610813710515"></a>

![故障检测原理图：NPU故障管理框架经DCMI接口向Container Manager上报故障与恢复事件的处理链路](../../../figures/scheduling/故障检测原理图.png "故障检测原理图")

### 故障级别配置<a name="ZH-CN_TOPIC_0000002518737701"></a>

#### 故障配置说明<a name="ZH-CN_TOPIC_0000002486577908"></a>

针对芯片故障进行分级处理时，Container Manager组件获取当前故障的故障码，并根据故障级别执行相应处理。

**默认故障码配置<a name="section44743445012"></a>**

Container Manager启动后，会默认按照如下配置作为当前故障处理依据：

```json
{
  "NotHandleFaultCodes":[
    "80E21007","80E38003","80F78006","80C98006","80CB8006","81318006","80A18006","80A18005","80FB8000","8C1F8609",
    "80CD8006","80CD8003","80A38006","80A38003","80A58006","80A58003","80DE1805","80F18006","80F18003","80DF8006",
    "80E01805","80E18400","80E01809","80E18401","80E00209","80F38006","80F38003","80E18006","80D38009","819B800D",
    "80DD8008","80DD8007","80B98006","80BD8006","819B8006","80DE1803","819D8000","81998006","81978006","81978004",
    "815F8006","815F8004","81338006","81338004","817F8006","817F8004","816F8006","816F8004","814F8006","814F8004",
    "81938006","81938004","81478006","81478004","813B8006","813B8004","81578006","81578004","81958006","81958004",
    "81078603","8C2FA009","A4025021","A60250C1","A4025081","A214000D","A414000D","A4028801","A4025101","A2140007",
    "A4140007","A2140008","A4140008","A40250E1","A214000A","A414000A","A4025061","A4025041","A214000B","A414000B",
    "A414000C","A2140009","A4140009","A4303002","80B78006","80B78005","80E1800F","80DE0200","814D8006","8C1F860B",
    "8C1F8608","4C1F8608","819B8003","80DF8401","80DF8400","80818200","80818201","80818202","80818203","80818204",
    "80818205","80F38009","81A3880C","81AD8605","80E20207","81078605","80DE0207","8C2FA001","819B8605","80818C06",
    "8C1F860A","80E18405"
  ],
  "RestartRequestCodes":[
    "80C98008","80C98002","80C98003","80C98009","80CB8002","80CB8008","80CB8009","80CF8003","81318008","80D58000",
    "80D58009","80D98008","80DB800A","80DB8000","80DD8000","80DD8003","80C98000","81AB800D","81AB8003","80BD8000",
    "80BB8009","80BD8003","80BD8009","80BB8000","80BB8003","80BB8008","80BB800A","81AB8008","80C9800A","80CB800A"
  ],
  "RestartBusinessCodes":[
    "8C204E00","A8028802","A4302003","A4302004","A4302005","A4302006","A4302009","A430200A", "A6301002","B4060011",
    "B406009C","B4060008","B4060009","B406000E","A60250A1","A2301001","A2301002","A2303001", "B4060006","B4060007",
    "B406000D","B4060014","B4060010","B4060011","80E01801", "81B38009","81B38004"
  ],
  "FreeRestartNPUCodes":[
    "8C0E4E00","8C104E00","8C0C4E00","8C044E00","8C064E00","8C17A005","8C1DA005","8C19A005","8C0A4E00","8C084E00",
    "A4193217","A4193218","A42A0000","A42F3917","A42F3918","8C464E00","8C124E00","80E21008"
  ],
  "RestartNPUCodes":[
    "8C03A000","8C1FA006","40F84E00","80E24E00","80E21E01","80E38008","80E3A202","80E3A203","80E39200","819B800A",
    "80E2120D","80E78000","80E78008","80FA4E00","812E4E00","80C78008","80F78009","80F78008","80F78003","80E18404",
    "80FB8005","80A18008","80CD8008","80A38008","80A58008","80DE1801","80F18008","80F18000","80F1800A","80CF8000",
    "80DF8000","80DF8009","80DF8008","80DF800A","80F38008","80F2180D","80E18005","80E18008","80E1800A","812F8000",
    "80B98000","80B98008","80BD8008","80CB8001","81998009","81998008","81978008","815F8008","81338008","817F8008",
    "81478008","813B8008","81578008","81958008","A2141004","A2141006","A2142004","A2142006","A2145004","A4183200",
    "A6023001","A6023002","A6023003","A6023004","A6060000","A6060001","A6060002","A6060003","A6060004","A6060005",
    "A606000A","A606000B","A606000C","A606000F","A606009D","A6060FFF","A607FFFF","A6140001","A6140002","A6140003",
    "A6140004","A6140005","A6140006","A6141003","A6142003","A6143003","A6144003","A6145003","A6192D15","A6193206",
    "A6193215","A6193248","A62F3905","A62FFFFF","A6303003","A6303004","A6360000","A6361000","A6362000","A8021004",
    "A8060FFF","A807FFFF","A82A0000","80B78000","80B58000","81498004","80F78C02","80F78C03","80F78C04","81B38008",
    "80E18000","80C98001","80E58005","80E58009","80E58E02","80E58E03","816F8008","814F8008","81938008",
    "80E44E00","80CF8009","80CF8008","813B8002","81338002","81578002","81958002","81938002","81478002","81978002",
    "815F8002","81C9800A","81C7800A","81C5800A","813F800A","8139800A","8145800A","8C4BA00C","80E3A207"
  ],
  "SeparateNPUCodes":[
    "80E3A201","80E18402","80E0020B","817F8002","816F8002","814F8002","9419321B","A2301000","A2301001","A2302001",
    "A4192C1A","A4193216","A419321B","A419321C","A42F390F","A42F3916","A42F391A","A6183207","A62F3934","A8028801",
    "A819320F","A8193234","A8193235","80818c00","80818C05","80DF8402","80818C00","4C4BA00C"
  ]
}
```

>[!NOTE]
>
>- 每个故障对应的故障信息请参见[芯片故障码参考文档](../../07_references/05_appendix.md#芯片故障码参考文档)。
>- 芯片故障支持配置的故障级别请参见[故障码级别说明](#zh-cn_topic_0000002171521445_section5245155017242)。

**故障码级别说明<a name="zh-cn_topic_0000002171521445_section5245155017242"></a>**

Container Manager从驱动获取到芯片故障码后，根据故障码对设备及业务的影响将故障划分为以下六种级别，详细说明请参见[表1](#zh-cn_topic_0000002171521445_table7618951152212)。若用户需要修改故障码的故障级别，请参见[（可选）配置芯片故障级别](#可选配置芯片故障级别)。

**表 1** 故障级别及处理说明

<a name="zh-cn_topic_0000002171521445_table7618951152212"></a>
<table><thead align="left"><tr id="zh-cn_topic_0000002171521445_row461812518228"><th class="cellrowborder" valign="top" width="23.830000000000002%" id="mcps1.2.4.1.1"><p id="zh-cn_topic_0000002171521445_p12618851162220"><a name="zh-cn_topic_0000002171521445_p12618851162220"></a><a name="zh-cn_topic_0000002171521445_p12618851162220"></a>故障级别</p>
</th>
<th class="cellrowborder" valign="top" width="44.73%" id="mcps1.2.4.1.2"><p id="zh-cn_topic_0000002171521445_p16618125162219"><a name="zh-cn_topic_0000002171521445_p16618125162219"></a><a name="zh-cn_topic_0000002171521445_p16618125162219"></a>NPU复位策略</p>
</th>
<th class="cellrowborder" valign="top" width="31.44%" id="mcps1.2.4.1.3"><p id="zh-cn_topic_0000002171521445_p171971327125410"><a name="zh-cn_topic_0000002171521445_p171971327125410"></a><a name="zh-cn_topic_0000002171521445_p171971327125410"></a>容器处理策略</p>
</th>
</tr>
</thead>
<tbody><tr id="zh-cn_topic_0000002171521445_row961811511228"><td class="cellrowborder" valign="top" width="23.830000000000002%" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0000002171521445_p7618125114229"><a name="zh-cn_topic_0000002171521445_p7618125114229"></a><a name="zh-cn_topic_0000002171521445_p7618125114229"></a>NotHandleFault</p>
</td>
<td class="cellrowborder" valign="top" width="44.73%" headers="mcps1.2.4.1.2 "><p id="zh-cn_topic_0000002171521445_p1261835110227"><a name="zh-cn_topic_0000002171521445_p1261835110227"></a><a name="zh-cn_topic_0000002171521445_p1261835110227"></a>该类故障判定为无需处理，但该类故障仍可能对业务产生影响，如果遇到实际影响业务的故障，请按需调整为其他故障等级。</p>
</td>
<td class="cellrowborder" valign="top" width="31.44%" headers="mcps1.2.4.1.3 "><p id="zh-cn_topic_0000002171521445_p719714273546"><a name="zh-cn_topic_0000002171521445_p719714273546"></a><a name="zh-cn_topic_0000002171521445_p719714273546"></a>暂不处理。</p>
</td>
</tr>
<tr id="zh-cn_topic_0000002171521445_row116184515226"><td class="cellrowborder" valign="top" width="23.830000000000002%" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0000002171521445_p5618751102216"><a name="zh-cn_topic_0000002171521445_p5618751102216"></a><a name="zh-cn_topic_0000002171521445_p5618751102216"></a>RestartRequest</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="44.73%" headers="mcps1.2.4.1.2 "><p id="zh-cn_topic_0000002171521445_p05771854113911"><a name="zh-cn_topic_0000002171521445_p05771854113911"></a><a name="zh-cn_topic_0000002171521445_p05771854113911"></a><span id="ph6926121810160"><a name="ph6926121810160"></a><a name="ph6926121810160"></a>Container Manager</span>在故障持续60秒后，将故障芯片和关联芯片加入到待复位芯片缓存中。芯片复位逻辑详细请参见<a href="#故障处理">故障处理</a>。</p>
</td>
<td class="cellrowborder" rowspan="4" valign="top" width="31.44%" headers="mcps1.2.4.1.3 "><p id="p11041540152412"><a name="p11041540152412"></a><a name="p11041540152412"></a>当命令run的启动参数<span class="parmname" id="parmname127339182715"><a name="parmname127339182715"></a><a name="parmname127339182715"></a>“-ctrStrategy”</span>配置为<span class="parmvalue" id="parmvalue058714462711"><a name="parmvalue058714462711"></a><a name="parmvalue058714462711"></a>“singleRecover”</span>或者<span class="parmvalue" id="parmvalue1923725032719"><a name="parmvalue1923725032719"></a><a name="parmvalue1923725032719"></a>“ringRecover”</span>时，开启容器启停功能。两个配置参数的差异请参见<a href="../../05_developer_guide/00_installation_deployment/00_manual_installation/10_container-manager.md#参数说明">Container Manager启动参数</a>。</p>
</td>
</tr>
<tr id="zh-cn_topic_0000002171521445_row14618105116225"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0000002171521445_p15618851132212"><a name="zh-cn_topic_0000002171521445_p15618851132212"></a><a name="zh-cn_topic_0000002171521445_p15618851132212"></a>RestartBusiness</p>
</td>
</tr>
<tr id="zh-cn_topic_0000002171521445_row561825132214"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0000002171521445_p66188511222"><a name="zh-cn_topic_0000002171521445_p66188511222"></a><a name="zh-cn_topic_0000002171521445_p66188511222"></a>FreeRestartNPU</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" headers="mcps1.2.4.1.2 "><p id="p17596495131"><a name="p17596495131"></a><a name="p17596495131"></a><span id="ph1559049101318"><a name="ph1559049101318"></a><a name="ph1559049101318"></a>Container Manager</span>收到故障后，立即将故障芯片和关联芯片加入到待复位芯片缓存中。芯片复位逻辑详细请参见<a href="#故障处理">故障处理</a>。</p>
</td>
</tr>
<tr id="zh-cn_topic_0000002171521445_row14618125152210"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0000002171521445_p17618155116227"><a name="zh-cn_topic_0000002171521445_p17618155116227"></a><a name="zh-cn_topic_0000002171521445_p17618155116227"></a>RestartNPU</p>
</td>
</tr>
<tr id="zh-cn_topic_0000002171521445_row1061895115227"><td class="cellrowborder" valign="top" width="23.830000000000002%" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0000002171521445_p961885142215"><a name="zh-cn_topic_0000002171521445_p961885142215"></a><a name="zh-cn_topic_0000002171521445_p961885142215"></a>SeparateNPU</p>
</td>
<td class="cellrowborder" valign="top" width="44.73%" headers="mcps1.2.4.1.2 "><p id="zh-cn_topic_0000002171521445_p18618151202216"><a name="zh-cn_topic_0000002171521445_p18618151202216"></a><a name="zh-cn_topic_0000002171521445_p18618151202216"></a>故障无法通过复位恢复，需要隔离芯片。</p>
</td>
<td class="cellrowborder" valign="top" width="31.44%" headers="mcps1.2.4.1.3 "><p id="zh-cn_topic_0000002171521445_p019742745411"><a name="zh-cn_topic_0000002171521445_p019742745411"></a><a name="zh-cn_topic_0000002171521445_p019742745411"></a>暂不处理。</p>
</td>
</tr>
</tbody>
</table>

#### （可选）配置芯片故障级别<a name="ZH-CN_TOPIC_0000002486737872"></a>

如果用户想要自定义故障级别，可以创建自定义故障码配置文件，启动Container Manager组件时，作为“-faultConfigPath”参数的值传入即可。以故障名称dmp\_daemon节点状态检测异常，对应故障码80E21007为例。将当前故障的处理策略NotHandleFault修改为RestartNPU的操作示例如下。

1. 登录环境，进入任意目录（以下以“/home/container-manager”目录为例）。
2. 创建自定义故障码配置文件，以文件名为faultCode.json为例。

    ```shell
    vi faultCode.json
    ```

3. 按“i”进入编辑模式，将[默认故障码配置](#故障配置说明)中的默认故障码配置拷贝到该文件中。
4. 找到故障码80E21007。

    <pre codetype="json">
    <strong>"NotHandleFaultCodes"</strong>:[
       <strong>"80E21007"</strong>,"80E38003","80F78006","80C98006","80CB8006","81318006","80A18006","80A18005","80FB8000","8C1F8609",
    ...
      ],
    ...</pre>

    >[!NOTE]
    >同一故障码配置在多个故障级别中，会显示设置成功，但默认按照高等级故障处理。

5. 将故障码80E21007从**NotHandleFaultCodes**中删除，并添加到**RestartNPUCodes**中。

    <pre codetype="json">
    <strong>"NotHandleFaultCodes"</strong>:[
       "80E38003","80F78006","80C98006","80CB8006","81318006","80A18006","80A18005","80FB8000","8C1F8609",
    ...
      ],
    ...
    <strong>"RestartNPUCodes"</strong>:[
       "8C204E00","A8028802","A4302003","A4302004","A4302005","A4302006","A4302009","A430200A","80CF8009","80CF8008",<strong>"80E21007"</strong>,...
    ...
       ],</pre>

6. 修改完成后，按“Esc”键，输入:wq!保存并退出。
7. 确认自定义故障码配置文件的权限，确保其权限不高于640。
8. 启动Container Manager。如果Container Manager服务已经安装完成，需要重启Container Manager服务使配置生效。

    ```shell
    systemctl daemon-reload && systemctl restart container-manager.service # 重新加载服务配置，且重启已经安装完成的Container Manager服务
    ```

    若日志出现“load custom fault config file from /home/container-manager/faultCode.json success”，表示自定义配置故障码操作成功。

>[!NOTICE]
>
>- 故障码配置为系统配置，若用户无特殊需求，请勿随意修改，否则可能会导致系统故障处理功能出错。
>- 自定义故障码配置文件被修改后，需要重启Container Manager使其生效。如果自定义的配置文件内容存在格式错误等问题，Container Manager会直接报错退出。

## 故障处理<a name="ZH-CN_TOPIC_0000002486738174"></a>

Container Manager在RestartRequest和RestartBusiness故障持续60秒，或者获取到FreeRestartNPU和RestartNPU类型故障时，将故障芯片和关联芯片放入待复位芯片缓存中。Container Manager会周期性尝试复位待复位芯片缓存中的芯片，当芯片满足以下条件时，Container Manager调用DCMI接口执行芯片复位操作。

- 当前故障芯片和关联芯片上不存在任务进程。
- 当前故障芯片和关联芯片没有被正在运行的容器占用。
- 当前故障芯片或关联芯片依然存在任意最高为RestartRequest、RestartBusiness、FreeRestartNPU、RestartNPU四种级别的故障。

>[!NOTE]
>
>- Container Manager在周期内成功执行了芯片复位并获取到芯片成功启动的结果后，故障复位功能会暂停30秒等待芯片初始化完成。
>- 芯片连续复位失败3次以后，Container Manager不再尝试复位此芯片。

## 容器恢复<a name="ZH-CN_TOPIC_0000002486578214"></a>

Container Manager在感知到芯片处于RestartRequest、RestartBusiness、FreeRestartNPU和RestartNPU类型故障时，会按照命令run的启动参数“-ctrStrategy”配置的容器启停策略，进行容器停止与恢复。具体的容器停止与恢复的范围请参见[Container Manager启动参数](../../05_developer_guide/00_installation_deployment/00_manual_installation/10_container-manager.md#参数说明)。

按容器是否属于分布式任务，容器恢复分为普通容器恢复和分布式任务容器恢复：

- 普通容器恢复：适用于未参与分布式任务的容器。由本节点的Container Manager单独完成容器停止与恢复，不涉及跨节点协调。
- 分布式任务容器恢复：适用于任务包含多个容器，需要开启分布式协调，进行同步启停的场景。由Leader节点的Container Manager跨节点统一协调任务的启停，保证整个分布式任务的一致性恢复。支持分布式任务容器恢复时，需通过`-leaderIp`和`-leaderAddrs`等启动参数配置Leader节点和普通节点，详细说明参见[分布式任务容器恢复](#分布式任务恢复)。

容器启停过程中，会发生状态变化：

- 当容器正在停止时，容器状态为pausing。当容器状态为pausing，且状态持续时间超过30秒时，通过status命令查询到的容器描述信息为"Container pause may fail. Please manually delete the container"。
- 容器停止后，容器状态会变更为paused。当容器状态为paused，且状态持续时间超过400秒时，通过status命令查询到的容器描述信息为"Device hot reset may fail. Please check of device status and recovery are required"。
- 当容器正在恢复时，容器状态为resuming。当容器状态为resuming，且状态持续时间超过30秒时，通过status命令查询到的容器描述信息为"The device has been recovered, but the container failed to be resumed. Please manually pull up the container"。
- 其余时间，容器状态均为running，描述信息提示为“normal”，通过status命令查询到的容器状态开始时间为Container Manager感知到容器启动的时间或者容器恢复后的时间。

>[!NOTE]
>
>- Container Manager仅恢复由它本身停止的容器。
>- 上述涉及到的容器启停过程中的容器状态，仅为Container Manager自定义，非容器运行时给出的官方定义。
>- 在containerd场景下，如果容器的task不存在，则会停止失败。
>- 容器恢复通过设备配置或ASCEND_VISIBLE_DEVICES环境变量识别NPU挂载，容器拉起时必须显式配置。

### 普通容器恢复<a name="普通容器恢复"></a>

未配置任务标识`huawei.com/job.id`，或`huawei.com/job.replica`配置为1的容器为普通容器。芯片故障后，本节点的Container Manager按照启动参数`-ctrStrategy`配置的容器启停策略以及普通容器label`huawei.com/job.enableRecover`配置的恢复开关，直接停止并恢复本节点上挂载故障芯片的普通容器。普通容器启停过程中的状态变化参见本文档[容器恢复](#ZH-CN_TOPIC_0000002486578214)。容器label的详细说明请参见[Container Manager任务信息](../../06_api/18_container-manager.md#section_cm_task_info)。

### 分布式任务容器恢复<a name="分布式任务恢复"></a>

分布式任务存在多个容器，分布在不同节点上，当其中某个节点上的芯片发生故障时，仅停止故障节点上的容器会导致整个分布式任务中断，因此需要跨节点统一协调任务的启停，保证整个分布式任务的一致性恢复。在无K8s场景下，该能力由Container Manager的分布式协调功能提供。

**协调机制**

- 集群中部署了Container Manager组件的节点被分为Leader节点和普通节点。Leader节点维护集群内所有节点的分布式任务容器信息，普通节点定期向Leader节点上报本节点的分布式任务容器信息（数据同步）。
- 启用分布式协调需配置启动参数`-leaderAddrs`。Leader节点通过启动参数`-leaderIp`、`-leaderPort`启动gRPC服务。相关启动参数说明请参见[Container Manager启动参数](../../05_developer_guide/00_installation_deployment/00_manual_installation/10_container-manager.md#参数说明)。
- 普通节点与每个非本机Leader节点之间维护常驻的gRPC广播流，连接断开后自动重连。集群最多可配置2个Leader节点，任一Leader节点故障后，普通节点可自动切换到其他Leader节点继续协调。
- 容器可通过容器label标识其所属的分布式任务：`huawei.com/job.id`（任务标识）、`huawei.com/job.replica`（任务副本数）、`huawei.com/job.enableRecover`（是否参与恢复），各label的详细说明请参见[Container Manager任务信息](../../06_api/18_container-manager.md#section_cm_task_info)。

**分布式任务容器启动方式**

启动分布式任务容器时，需通过容器label声明任务属性，示例如下，示例中的image-name:tag为镜像名称与标签，containerID为容器ID。

```shell
# docker
docker run -it -e ASCEND_VISIBLE_DEVICES=0 \
  --label huawei.com/job.id=job-123 \
  --label huawei.com/job.replica=2 \
  --label huawei.com/job.enableRecover=true \
  {image-name:tag} /bin/bash
# containerd
ctr run -t --env ASCEND_VISIBLE_DEVICES=0 \
  --runc-binary /usr/local/Ascend/Ascend-Docker-Runtime/ascend-docker-runtime \
  --label huawei.com/job.id=job-123 \
  --label huawei.com/job.replica=2 \
  --label huawei.com/job.enableRecover=true \
  {image-name:tag} {containerID} bash
```

>[!NOTE]
>
>当`huawei.com/job.replica`配置为1时，该容器按普通容器对待，不参与分布式协调，不会向Leader节点发起协调请求。

**故障停止流程**

1. 节点感知到芯片故障后，将本节点上挂载故障芯片的分布式任务容器加入待停止列表，并向Leader节点发起停止（stop）协调请求。
2. Leader节点校验该任务下所有容器的恢复开关均已开启，然后校验各节点上报的容器数量与任务副本数一致，校验通过后将停止请求通过广播流下发给该任务关联的所有节点（包括发起节点自身）。
3. 各节点收到停止请求后，为其余容器打上停止标识，并在本节点的故障处理周期中停止这些容器。
4. 所有节点执行完成后，Leader节点汇总各节点执行结果并返回给发起节点。若任一节点执行失败，本次协调失败，发起节点将在下一个周期重试。
若停止（stop）协调请求在全部Leader节点上均协调失败，则本次协调失败，本周期不停止任何容器（包括分布式任务容器和普通容器），发起节点将在下一个周期重试。

**故障恢复启动流程**

1. 故障芯片复位成功后，发起节点向Leader节点发起启动（start）协调请求。
2. Leader节点校验该任务下所有容器均已停止，且启动发起节点与停止发起节点一致，校验通过后将启动请求通过广播流下发给该任务关联的所有节点。
3. 各节点收到启动请求后，校验停止协调请求与启动协调请求为同一节点发起，然后清除停止标记，并在本节点的恢复周期中启动这些容器。
4. 所有节点执行完成后，Leader节点汇总各节点执行结果并返回给发起节点。
若启动（start）协调请求在全部Leader节点上均协调失败，则本次协调失败，本周期不启动需要协调的分布式任务容器，但普通容器仍会正常启动。

>[!NOTE]
>
>- 任务容器的启停仍遵循启动参数`-ctrStrategy`配置的容器启停策略，当策略为never时，不进行容器启停，分布式协调不生效。
>- 分布式协调依赖各节点之间的网络连通性，请确保各节点可以访问Leader节点的gRPC服务端口。
>- 当节点为Leader节点（`-leaderIp`不为空）且`-leaderAddrs`中配置了本节点的监听地址时，该节点不会通过gRPC连接自身，协调请求使用本地调用方式处理。
>- 分布式任务容器启停过程中涉及的状态变化与单机场景一致，请参见本文档[容器恢复](#ZH-CN_TOPIC_0000002486578214)。
>- 分布式协调使用的gRPC接口说明请参见[Container Manager](../../06_api/18_container-manager.md)。
