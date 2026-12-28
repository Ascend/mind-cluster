# Telegraf数据信息说明<a name="ZH-CN_TOPIC_0000002511426775"></a>

运行Telegraf后，会显示监测的昇腾AI处理器的数据信息，回显示例如下，仅供参考，以实际回显为准。数据信息的详细说明参见下文或[数据信息说明.xlsx](https://raw.gitcode.com/Ascend/mind-cluster/blobs/a07c5655aec3aa38c02d2f5abbb6cc3f1ef99abf/%E6%95%B0%E6%8D%AE%E4%BF%A1%E6%81%AF%E8%AF%B4%E6%98%8E.xlsx)。

```output
...
Ascend910-0,host=xxx  npu_chip_link_speed=104857600000i,npu_chip_roce_rx_cnp_pkt_num=0i,npu_chip_roce_unexpected_ack_num=0i,npu_chip_optical_vcc=3245.1,npu_chip_optical_rx_power_1=0.8585,npu_chip_info_hbm_used_memory=0i,npu_chip_mac_rx_pause_num=0i,npu_chip_roce_tx_all_pkt_num=0i,npu_chip_roce_tx_cnp_pkt_num=0i,npu_chip_info_temperature=46,npu_chip_mac_rx_bad_pkt_num=0i,npu_chip_roce_tx_err_pkt_num=0i,npu_chip_optical_rx_power_3=0.8466,npu_chip_optical_rx_power_0=0.7933,npu_chip_info_network_status=0i,npu_chip_mac_rx_pfc_pkt_num=0i,npu_chip_mac_tx_bad_pkt_num=0i,npu_chip_roce_rx_all_pkt_num=0i,npu_chip_mac_rx_bad_oct_num=0i,npu_chip_optical_tx_power_1=0.9162,npu_chip_info_utilization=0,npu_chip_info_power=73.9000015258789,npu_chip_info_link_status=1i,npu_chip_info_bandwidth_rx=0,npu_chip_mac_tx_pfc_pkt_num=0i,npu_chip_roce_rx_err_pkt_num=0i,npu_chip_roce_verification_err_num=0i,npu_chip_optical_state=1i,npu_chip_info_bandwidth_tx=0,npu_chip_mac_tx_bad_oct_num=0i,npu_chip_roce_out_of_order_num=0i,npu_chip_roce_qp_status_err_num=0i,npu_chip_optical_rx_power_2=0.855,npu_chip_optical_tx_power_0=0.9095,npu_chip_info_hbm_utilization=0,npu_chip_link_up_num=2i,npu_chip_mac_tx_pause_num=0i,npu_chip_roce_new_pkt_rty_num=0i,npu_chip_optical_temp=53,npu_chip_optical_tx_power_2=1.0342,npu_chip_optical_tx_power_3=0.9715 1694772754612200641,npu_chip_info_process_info_num=0i
Ascend910-0,host=xxx,status=Healthy npu_chip_info_health_status=1i 1694772754612200641
```

本接口支持查询默认指标组和自定义指标组。自定义指标组的方法详细请参见[自定义指标开发](../../05_developer_guide/01_custom_metrics_development.md)；默认指标组包含如下几个部分。指标组的采集和上报由配置文件中的开关控制，若开关配置为开启，则对应的指标组会进行采集和上报；若开关配置为关闭，则对应的指标组不会进行采集和上报。

- [版本数据信息](#section170316521436141)

- [节点基本信息](#section170316521436120)
- [NPU数据信息](#section1442282202316)
- [利用率数据信息](#section1379685784315)
<!-- npu="A3,910b,310p" id1 -->
- [vNPU数据信息](#section814111613432)
<!-- end id1 -->
<!-- npu="950,A3,910b,910" id3 -->
- [network_bandwidth数据信息](#section1358881214551)
<!-- end id3 -->
<!-- npu="950,A3,910b,910" id5 -->
- [network_link数据信息](#section1358881214552)
<!-- end id5 -->
<!-- npu="950,A3,910b,910" id7 -->
- [片上内存数据信息](#section177232045203114)
<!-- end id7 -->
<!-- npu="A3,910b" id9 -->
- [HCCS数据信息](#section039816240252)
<!-- end id9 -->
<!-- npu="910b" id11 -->
- [PCIe数据信息](#section1240520241824136)
<!-- end id11 -->
<!-- npu="A3,910b,910" id13 -->
- [RoCE数据信息](#section184516450323)
<!-- end id13 -->
<!-- npu="950,A3" id15 -->
- [SIO数据信息](#section7109037161515)
<!-- end id15 -->
<!-- npu="950,A3,910b,910" id17 -->
- [光模块数据信息](#section1517163183510)
<!-- end id17 -->
<!-- npu="910,310p" id19 -->
- [DDR数据信息](#section114607361931169)
<!-- end id19 -->
<!-- npu="950" id21 -->
- [UB数据信息](#section998877563214)
<!-- end id21 -->
<!-- npu="950,A3,910b" id23 -->
- [软切分利用率数据信息](#section_enpu_telegraf)
<!-- end id23 -->

>[!NOTE]
>
>- NPU Exporter是通过调用底层的HDK接口，获取相应的信息。数据信息调用的HDK接口请参考[调用的HDK接口](#section345820153363)。
>- 若查询某项数据信息时，NPU Exporter组件不支持该设备形态或调用HDK接口失败，则不会上报该数据信息。

## 版本数据信息<a name="section170316521436141"></a>

**表 1** 版本数据信息

<a name="table81981837143713"></a>

|类别|数据信息名称|数据信息说明|单位|支持的产品形态|
|------|-------------|-------------|------|---------------|
|版本|npu_exporter_version_info|NPU Exporter版本信息|-|<ul><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>推理服务器（插Atlas 300I推理卡）</li><li><term>Atlas推理系列产品</term></li><li>Atlas 800I A2推理服务器</li><li>A200I A2 Box异构组件</li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>|

## 节点基本信息<a name="section170316521436120"></a>

**表 2** 节点基本信息

|类别|数据信息名称|数据信息说明|单位|支持的产品形态|
|------|-------------|-------------|------|---------------|
|nodeBase|node_base_info|节点基本信息，包括：<ul><li>exporterVersion：当前NPU Exporter版本信息</li><li>driverVersion：驱动版本信息</li><li>dcmiVersion：DCMI版本信息</li></ul>| 1：占位字符，无实际含义 |<ul><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>推理服务器（插Atlas 300I推理卡）</li><li><term>Atlas推理系列产品</term></li><li>Atlas 800I A2推理服务器</li><li>A200I A2 Box异构组件</li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>|

## NPU数据信息<a name="section1442282202316"></a>

**表 3** NPU数据信息

<a name="table18223172210289"></a>
<table><thead align="left"><tr id="row8223722122814"><th class="cellrowborder" valign="top" width="9.8%" id="mcps1.2.6.1.1"><p id="p14952185417289"><a name="p14952185417289"></a><a name="p14952185417289"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="24.279999999999998%" id="mcps1.2.6.1.2"><p id="p4953105472810"><a name="p4953105472810"></a><a name="p4953105472810"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="22.3%" id="mcps1.2.6.1.3"><p id="p11953954142813"><a name="p11953954142813"></a><a name="p11953954142813"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="19.68%" id="mcps1.2.6.1.4"><p id="p149531054142812"><a name="p149531054142812"></a><a name="p149531054142812"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="23.94%" id="mcps1.2.6.1.5"><p id="p14953115412284"><a name="p14953115412284"></a><a name="p14953115412284"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody>
<tr id="row_machine_card_nums"><td class="cellrowborder" valign="top" width="9.8%" headers="mcps1.2.6.1.1 "><p id="p_machine_card_nums_cat">NPU</p>
</td>
<td class="cellrowborder" valign="top" width="24.279999999999998%" headers="mcps1.2.6.1.2 "><p id="p_machine_card_nums_name">machine_card_nums</p>
</td>
<td class="cellrowborder" valign="top" width="22.3%" headers="mcps1.2.6.1.3 "><p id="p_machine_card_nums_desc"><span>昇腾AI处理器</span>模组数目</p>
</td>
<td class="cellrowborder" valign="top" width="19.68%" headers="mcps1.2.6.1.4 "><p id="p_machine_card_nums_unit">单位：个</p>
</td>
<td class="cellrowborder" valign="top" width="23.94%" headers="mcps1.2.6.1.5 "><ul><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>推理服务器（插Atlas 300I推理卡）</li><li><term>Atlas推理系列产品</term></li><li><span>Atlas 800I A2推理服务器</span></li><li><span>A200I A2 Box异构组件</span></li></ul>
</td>
</tr>
<tr id="row1999144418467"><td class="cellrowborder" valign="top" width="9.8%" headers="mcps1.2.6.1.1 "><p id="p1549615614460"><a name="p1549615614460"></a><a name="p1549615614460"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" width="24.279999999999998%" headers="mcps1.2.6.1.2 "><p id="p949618565464"><a name="p949618565464"></a><a name="p949618565464"></a>machine_npu_nums</p>
</td>
<td class="cellrowborder" valign="top" width="22.3%" headers="mcps1.2.6.1.3 "><p id="p12496205674616"><a name="p12496205674616"></a><a name="p12496205674616"></a>昇腾AI处理器数目</p>
</td>
<td class="cellrowborder" valign="top" width="19.68%" headers="mcps1.2.6.1.4 "><p id="p19999944144617"><a name="p19999944144617"></a><a name="p19999944144617"></a>单位：个</p>
</td>
<td class="cellrowborder" rowspan="15" valign="top" width="23.94%" headers="mcps1.2.6.1.5 "><a name="ul1142611144613"></a><a name="ul1142611144613"></a><ul id="ul1142611144613"><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>推理服务器（插Atlas 300I推理卡）</li><li><term>Atlas推理系列产品</term></li><li><span id="ph279972618380"><a name="ph279972618380"></a><a name="ph279972618380"></a>Atlas 800I A2推理服务器</span></li><li><span id="ph1823654413571"><a name="ph1823654413571"></a><a name="ph1823654413571"></a>A200I A2 Box异构组件</span></li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>
<p id="p72006546535"><a name="p72006546535"></a><a name="p72006546535"></a></p>
<p id="p4385659175311"><a name="p4385659175311"></a><a name="p4385659175311"></a></p>
<p id="p11457148195318"><a name="p11457148195318"></a><a name="p11457148195318"></a></p>
<p id="p17569728105411"><a name="p17569728105411"></a><a name="p17569728105411"></a></p>
<p id="p1523083720553"><a name="p1523083720553"></a><a name="p1523083720553"></a></p>
<p id="p1723003712552"><a name="p1723003712552"></a><a name="p1723003712552"></a></p>
<p id="p13230937195511"><a name="p13230937195511"></a><a name="p13230937195511"></a></p>
<p id="p152301237155517"><a name="p152301237155517"></a><a name="p152301237155517"></a></p>
<p id="p328564335513"><a name="p328564335513"></a><a name="p328564335513"></a></p>
<p id="p1913317507563"><a name="p1913317507563"></a><a name="p1913317507563"></a></p>
<p id="p1660195725612"><a name="p1660195725612"></a><a name="p1660195725612"></a></p>
<p id="p15286124311550"><a name="p15286124311550"></a><a name="p15286124311550"></a></p>
<p id="p18452227195416"><a name="p18452227195416"></a><a name="p18452227195416"></a></p>
<p id="p745242713549"><a name="p745242713549"></a><a name="p745242713549"></a></p>
<p id="p34521527205414"><a name="p34521527205414"></a><a name="p34521527205414"></a></p>
<p id="p19452027175413"><a name="p19452027175413"></a><a name="p19452027175413"></a></p>
<p id="p1945262715417"><a name="p1945262715417"></a><a name="p1945262715417"></a></p>
<p id="p156813447544"><a name="p156813447544"></a><a name="p156813447544"></a></p>
<p id="p589672265514"><a name="p589672265514"></a><a name="p589672265514"></a></p>
</td>
</tr>
<tr id="row_machine_healthy_npu_nums"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p_machine_healthy_npu_nums_cat">NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p_machine_healthy_npu_nums_name">machine_healthy_npu_nums</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p_machine_healthy_npu_nums_desc">昇腾AI处理器健康数目</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p_machine_healthy_npu_nums_unit">单位：个</p>
</td>
</tr>
<tr id="row_machine_unhealthy_npu_nums"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p_machine_unhealthy_npu_nums_cat">NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p_machine_unhealthy_npu_nums_name">machine_unhealthy_npu_nums</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p_machine_unhealthy_npu_nums_desc">昇腾AI处理器故障数目</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p_machine_unhealthy_npu_nums_unit">单位：个</p>
</td>
</tr>
<tr id="row_machine_unknown_npu_nums"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p_machine_unknown_npu_nums_cat">NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p_machine_unknown_npu_nums_name">machine_unknown_npu_nums</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p_machine_unknown_npu_nums_desc">无法通过DCMI接口获取健康状态的昇腾AI处理器数目</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p_machine_unknown_npu_nums_unit">单位：个</p>
</td>
</tr>
<tr id="row1883144115448"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p18433255105719"><a name="p18433255105719"></a><a name="p18433255105719"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p243318551574"><a name="p243318551574"></a><a name="p243318551574"></a>npu_chip_info_name</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p843414559571"><a name="p843414559571"></a><a name="p843414559571"></a><span id="ph543465525716"><a name="ph543465525716"></a><a name="ph543465525716"></a>昇腾AI处理器</span>名称和ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1831841114417"><a name="p1831841114417"></a><a name="p1831841114417"></a>-</p>
</td>
</tr>
<tr id="row1320035495310"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p12169113820544"><a name="p12169113820544"></a><a name="p12169113820544"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p111691338155414"><a name="p111691338155414"></a><a name="p111691338155414"></a>npu_chip_info_health_status</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p20169193819546"><a name="p20169193819546"></a><a name="p20169193819546"></a><span id="ph1169163818542"><a name="ph1169163818542"></a><a name="ph1169163818542"></a><span id="ph11169203811544"><a name="ph11169203811544"></a><a name="ph11169203811544"></a>昇腾AI处理器</span></span>健康状态。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p316933865416"><a name="p316933865416"></a><a name="p316933865416"></a>取值为0、1或-1</p>
<a name="ul1016913885417"></a><a name="ul1016913885417"></a><ul id="ul1016913885417"><li>1：健康</li><li>0：不健康</li><li>-1：未知（DCMI接口调用失败）</li></ul>
<div class="note"><span class="notetitle">[!NOTE] 说明</span><div class="notebody">
<p>Telegraf场景下，npu_chip_info_health_status指标新增status标签，取值与样本值的对应关系如下：</p>
<ul>
<li>status="Healthy"：原始健康码0，样本值为1</li>
<li>status="Warning"：原始健康码1（一般告警），样本值为0</li>
<li>status="Alarm"：原始健康码2（重要告警），样本值为0</li>
<li>status="Critical"：原始健康码3（紧急告警），样本值为0</li>
<li>status="Unknown"：DCMI接口调用失败或返回未定义状态，样本值为-1</li>
</ul>
<p>该status标签仅用于npu_chip_info_health_status指标，其他指标不新增该标签。</p>
</div></div>
</td>
</tr>
<tr id="row10385175935311"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p316943810545"><a name="p316943810545"></a><a name="p316943810545"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p116913381548"><a name="p116913381548"></a><a name="p116913381548"></a>npu_chip_info_power</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p3169638165419"><a name="p3169638165419"></a><a name="p3169638165419"></a><span id="ph10169183819548"><a name="ph10169183819548"></a><a name="ph10169183819548"></a><span id="ph1616953865415"><a name="ph1616953865415"></a><a name="ph1616953865415"></a>昇腾AI处理器</span></span>功耗。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1516963825410"><a name="p1516963825410"></a><a name="p1516963825410"></a>单位：瓦特（W）</p>
</td>
</tr>
<tr id="row556922812544"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p13169838125413"><a name="p13169838125413"></a><a name="p13169838125413"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p71693385547"><a name="p71693385547"></a><a name="p71693385547"></a>npu_chip_info_temperature</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p11169113815412"><a name="p11169113815412"></a><a name="p11169113815412"></a><span id="ph216910388546"><a name="ph216910388546"></a><a name="ph216910388546"></a><span id="ph1716913384544"><a name="ph1716913384544"></a><a name="ph1716913384544"></a>昇腾AI处理器</span></span>温度。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1717023895414"><a name="p1717023895414"></a><a name="p1717023895414"></a>单位：摄氏度（℃）</p>
</td>
</tr>
<tr id="row922903714555"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p8470111915614"><a name="p8470111915614"></a><a name="p8470111915614"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p9470151955618"><a name="p9470151955618"></a><a name="p9470151955618"></a>第一个错误码为：npu_chip_info_error_code</p>
<p id="p1658317311118"><a name="p1658317311118"></a><a name="p1658317311118"></a>其他错误码：npu_chip_info_error_code_X</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p547061925610"><a name="p547061925610"></a><a name="p547061925610"></a><span id="ph1415520117467"><a name="ph1415520117467"></a><a name="ph1415520117467"></a>昇腾AI处理器</span>错误码。</p>
<p id="p2011915418141"><a name="p2011915418141"></a><a name="p2011915418141"></a>当昇腾AI处理器上没有错误码时，不会上报该字段。</p>
<div class="note" id="note71551511134616"><a name="note71551511134616"></a><a name="note71551511134616"></a><span class="notetitle">[!NOTE] 说明</span><div class="notebody"><a name="ul01551011174616"></a><a name="ul01551011174616"></a><ul id="ul01551011174616"><li>Prometheus场景：若该<span id="ph4155141154620"><a name="ph4155141154620"></a><a name="ph4155141154620"></a>昇腾AI处理器</span>上同时存在多个错误码，由于Prometheus格式限制，当前只支持上报前十个出现的错误码。X的取值范围：1~9。</li><li>Telegraf场景：最多支持上报128个错误码。</li><li>错误码的详细说明，请参见<a href="../../07_references/05_appendix.md#芯片故障码参考文档">芯片故障码参考文档</a>章节。</li></ul>
</div></div>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p2470171915560"><a name="p2470171915560"></a><a name="p2470171915560"></a>-</p>
</td>
</tr>
<tr id="row19230153714559"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p74701519145618"><a name="p74701519145618"></a><a name="p74701519145618"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p14708196563"><a name="p14708196563"></a><a name="p14708196563"></a>npu_chip_info_process_info_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p10470101985611"><a name="p10470101985611"></a><a name="p10470101985611"></a>占用<span id="ph13471719205614"><a name="ph13471719205614"></a><a name="ph13471719205614"></a>昇腾AI处理器</span>的进程数量。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p17471219115612"><a name="p17471219115612"></a><a name="p17471219115612"></a>-</p>
</td>
</tr>
<tr id="row15230837165519"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p4471171935616"><a name="p4471171935616"></a><a name="p4471171935616"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p15471161918560"><a name="p15471161918560"></a><a name="p15471161918560"></a>npu_chip_info_aicore_current_freq</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p19471819155615"><a name="p19471819155615"></a><a name="p19471819155615"></a>昇腾AI处理器的AICore当前频率</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p104711319115610"><a name="p104711319115610"></a><a name="p104711319115610"></a>单位：MHz</p>
</td>
</tr>
<tr id="row13285243115515"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1047112197565"><a name="p1047112197565"></a><a name="p1047112197565"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p8471161912564"><a name="p8471161912564"></a><a name="p8471161912564"></a>npu_chip_info_process_info</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p847161945616"><a name="p847161945616"></a><a name="p847161945616"></a>占用昇腾AI处理器进程的信息。</p>
<p id="p647171965610"><a name="p647171965610"></a><a name="p647171965610"></a>仅当没有进程占用昇腾AI处理器时上报，值为0</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p16471519205612"><a name="p16471519205612"></a><a name="p16471519205612"></a>单位：MB</p>
</td>
</tr>
<tr id="row1013365095611"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1238710217578"><a name="p1238710217578"></a><a name="p1238710217578"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1838716285712"><a name="p1838716285712"></a><a name="p1838716285712"></a>npu_chip_info_process_info_PID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1938722125716"><a name="p1938722125716"></a><a name="p1938722125716"></a>占用昇腾AI处理器进程的信息，其中PID为进程在宿主机上的PID；取值为进程使用的内存。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p113876216576"><a name="p113876216576"></a><a name="p113876216576"></a>单位：MB</p>
</td>
</tr>
<tr id="row18601657145611"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1738710215716"><a name="p1738710215716"></a><a name="p1738710215716"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p16387025573"><a name="p16387025573"></a><a name="p16387025573"></a>npu_chip_info_voltage</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p93871624575"><a name="p93871624575"></a><a name="p93871624575"></a>昇腾AI处理器电压</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p83871222579"><a name="p83871222579"></a><a name="p83871222579"></a>单位：伏特（V）</p>
</td>
</tr>
<tr id="row18962022155516"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1376232724113"><a name="p1376232724113"></a><a name="p1376232724113"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p197621927104119"><a name="p197621927104119"></a><a name="p197621927104119"></a>npu_chip_info_serial_number</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p11762142754113"><a name="p11762142754113"></a><a name="p11762142754113"></a>昇腾AI处理器序列号</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p158961122195514"><a name="p158961122195514"></a><a name="p158961122195514"></a>-</p>
</td>
</tr>
<tr id="row_aicore_freq_reduction_cause"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p>NPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p>npu_chip_info_aicore_freq_reduction_cause</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p>昇腾AI处理器的AICore降频原因位图</p>
<div class="note" id="note_aicore_freq_reduction_cause"><a name="note_aicore_freq_reduction_cause"></a><a name="note_aicore_freq_reduction_cause"></a><span class="notetitle">[!NOTE] 说明</span><div class="notebody"><p>指标值以十进制数值上报，用户需自行按bit位解析各降频原因，0表示没有降频。各bit位对应的降频原因参见<a href="https://gitcode.com/cann/driver/blob/master/docs/zh/Ascend_950_DCMI_API/Ascend_950_DCMI_API/dcmiv2_get_device_info.md#dcmi_main_cmd_lp">DCMI接口说明</a></p>
</div></div>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p>-</p>
</td>
<td class="cellrowborder" valign="top" width="23.94%" headers="mcps1.2.6.1.5 "><ul><li>Atlas 950 SuperPoD液冷超节点</li><li>Atlas 950 SuperPoD Flex液冷超节点</li><li>Atlas 850E风冷超节点</li><li>Atlas 850风冷超节点</li><li>Atlas 650E服务器</li><li>Atlas 650服务器</li><li>Atlas 350加速卡</li></ul>
</td>
</tr>
<tr id="row9224102218282"><td class="cellrowborder" valign="top" width="9.8%" headers="mcps1.2.6.1.1 "><p id="p1095345410280"><a name="p1095345410280"></a><a name="p1095345410280"></a>NPU</p>
</td>
<td class="cellrowborder" valign="top" width="24.279999999999998%" headers="mcps1.2.6.1.2 "><p id="p209531154112810"><a name="p209531154112810"></a><a name="p209531154112810"></a>npu_chip_info_network_status</p>
</td>
<td class="cellrowborder" valign="top" width="22.3%" headers="mcps1.2.6.1.3 "><p id="p395385413282"><a name="p395385413282"></a><a name="p395385413282"></a><span id="ph1395316544284"><a name="ph1395316544284"></a><a name="ph1395316544284"></a><span id="ph3953105462815"><a name="ph3953105462815"></a><a name="ph3953105462815"></a>昇腾AI处理器</span>的网络健康状态</span>。</p>
</td>
<td class="cellrowborder" valign="top" width="19.68%" headers="mcps1.2.6.1.4 "><p id="p169536543281"><a name="p169536543281"></a><a name="p169536543281"></a>取值为0、1或-1</p>
<a name="ul1695355411281"></a><a name="ul1695355411281"></a><ul id="ul1695355411281"><li>1：健康，可以连通</li><li>0：不健康，无法连通</li><li>-1：未知，DCMI接口调用失败</li></ul>
</td>
<td class="cellrowborder" valign="top" width="23.94%" headers="mcps1.2.6.1.5 "><a name="ul195418540284"></a><a name="ul195418540284"></a><ul id="ul195418540284"><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li><span id="ph79376229499"><a name="ph79376229499"></a><a name="ph79376229499"></a>Atlas 800I A2推理服务器</span></li><li><span id="ph288515314573"><a name="ph288515314573"></a><a name="ph288515314573"></a>A200I A2 Box异构组件</span></li></ul>
</td>
</tr>
<tr><td><p>NPU</p>
</td>
<td><p>npu_chip_info_product_type</p>
</td>
<td><p>昇腾AI处理器产品形态</p>
</td>
<td><p>1：占位字符，无实际含义</p>
</td>
<td><p><term>Atlas推理系列产品</term></p>
</td>
</tr>
</tbody>
</table>

## 利用率数据信息<a name="section1379685784315"></a>

**表 4** 利用率数据信息

| 类别 | 数据信息名称 | 数据信息说明 | 单位 | 支持的产品形态 |
| --- | --- | --- | --- | --- |
| utilization | npu_chip_info_utilization | 昇腾AI处理器AICore利用率 | % |<ul><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>推理服务器（插Atlas 300I推理卡）</li><li><term>Atlas推理系列产品</term></li><li>Atlas 800I A2推理服务器</li><li>A200I A2 Box异构组件</li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>|
| utilization | npu_chip_info_vector_utilization | 昇腾AI处理器AIVector利用率 | % |<ul><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>推理服务器（插Atlas 300I推理卡）</li><li><term>Atlas推理系列产品</term></li><li>Atlas 800I A2推理服务器</li><li>A200I A2 Box异构组件</li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>|
| utilization | npu_chip_info_cube_utilization | 昇腾AI处理器AICube利用率| % |<ul><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>Atlas 800I A2推理服务器</li><li>A200I A2 Box异构组件</li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>|
| utilization | npu_chip_info_overall_utilization | 昇腾AI处理器整体利用率 | % |<ul><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li>Atlas 800I A2推理服务器</li><li>A200I A2 Box异构组件</li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>|

<!-- npu="A3,910b,310p" id2 -->
## vNPU数据信息<a name="section814111613432"></a>

**表 5** vNPU数据信息

<a name="table176992573417"></a>
<table><thead align="left"><tr id="row147006579418"><th class="cellrowborder" valign="top" width="9.8009800980098%" id="mcps1.2.6.1.1"><p id="p1380213250210"><a name="p1380213250210"></a><a name="p1380213250210"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="28.822882288228826%" id="mcps1.2.6.1.2"><p id="p580352532112"><a name="p580352532112"></a><a name="p580352532112"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="25.182518251825186%" id="mcps1.2.6.1.3"><p id="p280372562117"><a name="p280372562117"></a><a name="p280372562117"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="12.55125512551255%" id="mcps1.2.6.1.4"><p id="p1580317257217"><a name="p1580317257217"></a><a name="p1580317257217"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="23.642364236423642%" id="mcps1.2.6.1.5"><p id="p0803132522113"><a name="p0803132522113"></a><a name="p0803132522113"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row1470011579414"><td class="cellrowborder" valign="top" width="9.8009800980098%" headers="mcps1.2.6.1.1 "><p id="p0803142511215"><a name="p0803142511215"></a><a name="p0803142511215"></a>vNPU</p>
</td>
<td class="cellrowborder" valign="top" width="28.822882288228826%" headers="mcps1.2.6.1.2 "><p id="p78031825162113"><a name="p78031825162113"></a><a name="p78031825162113"></a>vnpu_pod_aicore_utilization</p>
</td>
<td class="cellrowborder" valign="top" width="25.182518251825186%" headers="mcps1.2.6.1.3 "><p id="p7803225132114"><a name="p7803225132114"></a><a name="p7803225132114"></a>vNPU的AICore利用率</p>
</td>
<td class="cellrowborder" valign="top" width="12.55125512551255%" headers="mcps1.2.6.1.4 "><p id="p480452542116"><a name="p480452542116"></a><a name="p480452542116"></a>单位：%</p>
</td>
<td class="cellrowborder" rowspan="3" valign="top" width="23.642364236423642%" headers="mcps1.2.6.1.5 "><ul><li><term>Atlas推理系列产品</term></li><li><term>Atlas A2系列产品</term></li><li><term>Atlas A3系列产品</term></li></ul>
</td>
</tr>
<tr id="row17703155715411"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p7804152519214"><a name="p7804152519214"></a><a name="p7804152519214"></a>vNPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p198041725182114"><a name="p198041725182114"></a><a name="p198041725182114"></a>vnpu_pod_total_memory</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p380482517215"><a name="p380482517215"></a><a name="p380482517215"></a>vNPU拥有的总内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1880432511212"><a name="p1880432511212"></a><a name="p1880432511212"></a>单位：KB</p>
</td>
</tr>
<tr id="row20706115712414"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1180492520213"><a name="p1180492520213"></a><a name="p1180492520213"></a>vNPU</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p5805925152119"><a name="p5805925152119"></a><a name="p5805925152119"></a>vnpu_pod_used_memory</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p128051725192114"><a name="p128051725192114"></a><a name="p128051725192114"></a>vNPU使用中的内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p108050258215"><a name="p108050258215"></a><a name="p108050258215"></a>单位：KB</p>
</td>
</tr>
</tbody>
</table>
<!-- end id2 -->

<!-- npu="950,A3,910b,910" id4 -->
## network_bandwidth数据信息<a name="section1358881214551"></a>

**表 6** network_bandwidth数据信息

<a name="table133306180110"></a>
<table><thead align="left"><tr id="row1033041814119"><th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.1"><p id="p9187428181111"><a name="p9187428181111"></a><a name="p9187428181111"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.2"><p id="p18187728181116"><a name="p18187728181116"></a><a name="p18187728181116"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.3"><p id="p1118742891112"><a name="p1118742891112"></a><a name="p1118742891112"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.4"><p id="p9187152818113"><a name="p9187152818113"></a><a name="p9187152818113"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.5"><p id="p124519421113"><a name="p124519421113"></a><a name="p124519421113"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row103308189112"><td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.6.1.1 "><p id="p141871428111110"><a name="p141871428111110"></a><a name="p141871428111110"></a>network_bandwidth</p>
</td>
<td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.6.1.2 "><p id="p718722816112"><a name="p718722816112"></a><a name="p718722816112"></a>npu_chip_info_bandwidth_rx</p>
</td>
<td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.6.1.3 "><p id="p14187162841116"><a name="p14187162841116"></a><a name="p14187162841116"></a><span id="ph7187192814119"><a name="ph7187192814119"></a><a name="ph7187192814119"></a><span id="ph4187182811114"><a name="ph4187182811114"></a><a name="ph4187182811114"></a>昇腾AI处理器</span></span>的网口实时接收速率。</p>
</td>
<td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.6.1.4 "><p id="p19187928171115"><a name="p19187928171115"></a><a name="p19187928171115"></a>单位：MB/s</p>
</td>

<td class="cellrowborder" rowspan="2" valign="top" width="20%" headers="mcps1.2.6.1.5 "><a name="ul19245194241111"></a><a name="ul19245194241111"></a><ul id="ul19245194241111"><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li><span id="ph206765471804"><a name="ph206765471804"></a><a name="ph206765471804"></a>Atlas 800I A2推理服务器</span></li><li><span id="ph6245242151119"><a name="ph6245242151119"></a><a name="ph6245242151119"></a>A200I A2 Box异构组件</span></li></ul>
</td></tr><tr id="row93303180110"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p19187142811114"><a name="p19187142811114"></a><a name="p19187142811114"></a>network_bandwidth</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p01871528121114"><a name="p01871528121114"></a><a name="p01871528121114"></a>npu_chip_info_bandwidth_tx</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p21872283116"><a name="p21872283116"></a><a name="p21872283116"></a><span id="ph318772811113"><a name="ph318772811113"></a><a name="ph318772811113"></a><span id="ph141873288114"><a name="ph141873288114"></a><a name="ph141873288114"></a>昇腾AI处理器</span></span>的网口实时发送速率。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p191872283111"><a name="p191872283111"></a><a name="p191872283111"></a>单位：MB/s</p>
</td>
</tr><tr><td class="cellrowborder" valign="top" width="11.21%" headers="mcps1.1.7.1.1 "><p>network_bandwidth</p>
</td>
<td class="cellrowborder" valign="top" width="21.73%" headers="mcps1.1.7.1.2 "><p>npu_chip_info_bandwidth_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" width="21.61%" headers="mcps1.1.7.1.3 "><p>昇腾AI处理器端口实时接收速率。</p><p>其中，X为Udie ID，Y为Port ID。使用的-time参数为100。</p>
</td>
<td class="cellrowborder" valign="top" width="10%" headers="mcps1.1.7.1.5 "><p>单位：MB/s</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="19.91%" headers="mcps1.1.7.1.6 "><p><term>Ascend 950PR&950DT系列产品</term></p><p>其中，Atlas 350加速卡仅支持4Pmesh互联</p>
</td></tr><tr><td class="cellrowborder" valign="top" width="11.21%" headers="mcps1.1.7.1.1 "><p>network_bandwidth</p>
</td>
<td class="cellrowborder" valign="top" width="21.73%" headers="mcps1.1.7.1.2 "><p>npu_chip_info_bandwidth_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" width="21.61%" headers="mcps1.1.7.1.3 "><p>昇腾AI处理器端口实时发送速率。</p><p>其中，X为Udie ID，Y为Port ID。使用的-time参数为100。</p>
</td>
<td class="cellrowborder" valign="top" width="10%" headers="mcps1.1.7.1.5 "><p>单位：MB/s</p>
</td>
</tr></tbody>
</table>
<!-- end id4 -->

<!-- npu="950,A3,910b,910" id6 -->
## network_link数据信息<a name="section1358881214552"></a>

**表 7** network_link数据信息

<a name="table133306180111"></a>
<table><thead align="left"><tr id="row1033041814119"><th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.1"><p id="p9187428181111"><a name="p9187428181111"></a><a name="p9187428181111"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.2"><p id="p18187728181116"><a name="p18187728181116"></a><a name="p18187728181116"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.3"><p id="p1118742891112"><a name="p1118742891112"></a><a name="p1118742891112"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.4"><p id="p9187152818113"><a name="p9187152818113"></a><a name="p9187152818113"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="20%" id="mcps1.2.6.1.5"><p id="p124519421113"><a name="p124519421113"></a><a name="p124519421113"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row133011181117"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p181872028151119"><a name="p181872028151119"></a><a name="p181872028151119"></a>network_link</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p12187122801111"><a name="p12187122801111"></a><a name="p12187122801111"></a>npu_chip_info_link_status</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1187142891114"><a name="p1187142891114"></a><a name="p1187142891114"></a><span id="ph91871728141110"><a name="ph91871728141110"></a><a name="ph91871728141110"></a><span id="ph7187132813117"><a name="ph7187132813117"></a><a name="ph7187132813117"></a>昇腾AI处理器</span></span>的网口Link状态。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1118714283116"><a name="p1118714283116"></a><a name="p1118714283116"></a>取值为0、1或-1</p>
<a name="ul5187128201110"></a><a name="ul5187128201110"></a><ul id="ul5187128201110"><li>1：UP</li><li>0：DOWN</li><li>-1：未知（hccn_tool工具调用失败）</li></ul>
</td>
<td class="cellrowborder" rowspan="3" valign="top" width="20%" headers="mcps1.2.6.1.5 "><a name="ul19245194241111"></a><a name="ul19245194241111"></a><ul id="ul19245194241111"><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li><span id="ph206765471804"><a name="ph206765471804"></a><a name="ph206765471804"></a>Atlas 800I A2推理服务器</span></li><li><span id="ph6245242151119"><a name="ph6245242151119"></a><a name="ph6245242151119"></a>A200I A2 Box异构组件</span></li></ul>
</td></tr><tr id="row7330418111118"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p10187122819116"><a name="p10187122819116"></a><a name="p10187122819116"></a>network_link</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p218782813114"><a name="p218782813114"></a><a name="p218782813114"></a>npu_chip_link_speed</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p618712861114"><a name="p618712861114"></a><a name="p618712861114"></a><span id="ph15187192831111"><a name="ph15187192831111"></a><a name="ph15187192831111"></a><span id="ph1187102851116"><a name="ph1187102851116"></a><a name="ph1187102851116"></a>昇腾AI处理器</span></span>网口默认速率。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p61871028181113"><a name="p61871028181113"></a><a name="p61871028181113"></a>单位：MB/s</p>
</td>
</tr><tr id="row1133111810118"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p11188142815112"><a name="p11188142815112"></a><a name="p11188142815112"></a>network_link</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p418852851110"><a name="p418852851110"></a><a name="p418852851110"></a>npu_chip_link_up_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p7188142817112"><a name="p7188142817112"></a><a name="p7188142817112"></a><span id="ph1618852818116"><a name="ph1618852818116"></a><a name="ph1618852818116"></a><span id="ph141881428161117"><a name="ph141881428161117"></a><a name="ph141881428161117"></a>昇腾AI处理器</span></span>网口UP的统计次数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p018822815114"><a name="p018822815114"></a><a name="p018822815114"></a>单位：次</p>
</td>
</tr><tr><td class="cellrowborder" valign="top" width="11.21%" headers="mcps1.1.7.1.1 "><p>network_link</p>
</td>
<td class="cellrowborder" valign="top" width="21.73%" headers="mcps1.1.7.1.2 "><p>npu_chip_info_link_status_X_Y</p>
</td>
<td class="cellrowborder" valign="top" width="21.61%" headers="mcps1.1.7.1.3 "><p>昇腾AI处理器端口Link状态。</p><p>其中，X为Udie ID，Y为Port ID。</p>
</td>
<td class="cellrowborder" valign="top" width="10%" headers="mcps1.1.7.1.5 "><p>取值为0、1或-1</p><ul><li>1：UP</li><li>0：DOWN</li><li>-1：未知（hccn_tool工具调用失败）</li></ul>
</td>

<td class="cellrowborder" rowspan="2" valign="top" width="19.91%" headers="mcps1.1.7.1.6 "><p><term>Ascend 950PR&950DT系列产品</term></p><p>其中，Atlas 350加速卡仅支持4Pmesh互联</p>
</td></tr><tr><td class="cellrowborder" valign="top" width="11.21%" headers="mcps1.1.7.1.1 "><p>network_link</p>
</td>
<td class="cellrowborder" valign="top" width="21.73%" headers="mcps1.1.7.1.2 "><p>npu_chip_info_link_speed_X_Y</p>
</td>
<td class="cellrowborder" valign="top" width="21.61%" headers="mcps1.1.7.1.3 "><p>物理端口的速率。</p><p>其中，X为Udie ID，Y为Port ID。</p>
</td>
<td class="cellrowborder" valign="top" width="10%" headers="mcps1.1.7.1.5 "><p>单位：G</p>
</td>
</tr></tbody>
</table>
<!-- end id6 -->

<!-- npu="950,A3,910b,910" id8 -->
## 片上内存数据信息<a name="section177232045203114"></a>

**表 8** 片上内存数据信息

<a name="table728745315300"></a>
<table><thead align="left"><tr id="row72881853103019"><th class="cellrowborder" valign="top" width="9.21%" id="mcps1.2.6.1.1"><p id="p11126227312"><a name="p11126227312"></a><a name="p11126227312"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="26.97%" id="mcps1.2.6.1.2"><p id="p21121225312"><a name="p21121225312"></a><a name="p21121225312"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="22.3%" id="mcps1.2.6.1.3"><p id="p11123222316"><a name="p11123222316"></a><a name="p11123222316"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="14.91%" id="mcps1.2.6.1.4"><p id="p17112182293120"><a name="p17112182293120"></a><a name="p17112182293120"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="26.61%" id="mcps1.2.6.1.5"><p id="p71121822153119"><a name="p71121822153119"></a><a name="p71121822153119"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row1288953163016"><td class="cellrowborder" valign="top" width="9.21%" headers="mcps1.2.6.1.1 "><p id="p537581413115"><a name="p537581413115"></a><a name="p537581413115"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" width="26.97%" headers="mcps1.2.6.1.2 "><p id="p1637571420317"><a name="p1637571420317"></a><a name="p1637571420317"></a>npu_chip_info_hbm_used_memory</p>
</td>
<td class="cellrowborder" valign="top" width="22.3%" headers="mcps1.2.6.1.3 "><p id="p1837671483116"><a name="p1837671483116"></a><a name="p1837671483116"></a><span id="ph837613143312"><a name="ph837613143312"></a><a name="ph837613143312"></a><span id="ph3376131453120"><a name="ph3376131453120"></a><a name="ph3376131453120"></a>昇腾AI处理器</span></span>的片上内存已使用量。</p>
</td>
<td class="cellrowborder" valign="top" width="14.91%" headers="mcps1.2.6.1.4 "><p id="p1376214173120"><a name="p1376214173120"></a><a name="p1376214173120"></a>单位：MB</p>
</td>
<td class="cellrowborder" rowspan="12" valign="top" width="26.61%" headers="mcps1.2.6.1.5 "><a name="ul1737721403120"></a><a name="ul1737721403120"></a><ul id="ul1737721403120"><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li><span id="ph043025116483"><a name="ph043025116483"></a><a name="ph043025116483"></a>A200I A2 Box异构组件</span></li><li><span id="ph1201913534"><a name="ph1201913534"></a><a name="ph1201913534"></a>Atlas 800I A2推理服务器</span></li></ul><ul><li><term>Ascend 950PR&950DT系列产品</term></li></ul>
<p id="p744164714207"><a name="p744164714207"></a><a name="p744164714207"></a></p>
<p id="p1642204722019"><a name="p1642204722019"></a><a name="p1642204722019"></a></p>
</td>
</tr>
<tr id="row8376151714335"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p930919134154"><a name="p930919134154"></a><a name="p930919134154"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p13687292332"><a name="p13687292332"></a><a name="p13687292332"></a>npu_chip_info_hbm_total_memory</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p15368729183317"><a name="p15368729183317"></a><a name="p15368729183317"></a>昇腾AI处理器片上总内存。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1537617171338"><a name="p1537617171338"></a><a name="p1537617171338"></a>单位：MB</p>
</td>
</tr>
<tr id="row152881353163011"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1937671413114"><a name="p1937671413114"></a><a name="p1937671413114"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p137614149311"><a name="p137614149311"></a><a name="p137614149311"></a>npu_chip_info_hbm_utilization</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1737631433115"><a name="p1737631433115"></a><a name="p1737631433115"></a><span id="ph143778147311"><a name="ph143778147311"></a><a name="ph143778147311"></a><span id="ph10377161417316"><a name="ph10377161417316"></a><a name="ph10377161417316"></a>昇腾AI处理器</span></span>的片上内存利用率。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1337761412315"><a name="p1337761412315"></a><a name="p1337761412315"></a>单位：%</p>
</td>
</tr>
<tr id="row1944471872714"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1899921617152"><a name="p1899921617152"></a><a name="p1899921617152"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p208411785402"><a name="p208411785402"></a><a name="p208411785402"></a>npu_chip_info_hbm_ecc_enable_flag</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p12841489405"><a name="p12841489405"></a><a name="p12841489405"></a>昇腾AI处理器片上内存的ECC启动状态。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1898013114817"><a name="p1898013114817"></a><a name="p1898013114817"></a>取值为1或0</p>
<a name="ul089881311484"></a><a name="ul089881311484"></a><ul id="ul089881311484"><li>0：ECC检测未开启</li><li>1：ECC检测开启</li></ul>
</td>
</tr>
<tr id="row1713612195407"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p11591181911516"><a name="p11591181911516"></a><a name="p11591181911516"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1149010582404"><a name="p1149010582404"></a><a name="p1149010582404"></a>npu_chip_info_hbm_ecc_single_bit_error_cnt</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1449045884011"><a name="p1449045884011"></a><a name="p1449045884011"></a>昇腾AI处理器片上内存单比特当前错误计数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p21361419184019"><a name="p21361419184019"></a><a name="p21361419184019"></a>-</p>
</td>
</tr>
<tr id="row51361219184015"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p5700142221516"><a name="p5700142221516"></a><a name="p5700142221516"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p5608101654112"><a name="p5608101654112"></a><a name="p5608101654112"></a>npu_chip_info_hbm_ecc_double_bit_error_cnt</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p160871694114"><a name="p160871694114"></a><a name="p160871694114"></a>昇腾AI处理器片上内存多比特当前错误计数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p9136181915405"><a name="p9136181915405"></a><a name="p9136181915405"></a>-</p>
</td>
</tr>
<tr id="row41361919134011"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p12199426201519"><a name="p12199426201519"></a><a name="p12199426201519"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p65349266419"><a name="p65349266419"></a><a name="p65349266419"></a>npu_chip_info_hbm_ecc_total_single_bit_error_cnt</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p753442694119"><a name="p753442694119"></a><a name="p753442694119"></a>昇腾AI处理器片上内存生命周期内所有单比特错误数量。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p413618196403"><a name="p413618196403"></a><a name="p413618196403"></a>-</p>
</td>
</tr>
<tr id="row14137719124010"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p101371819194013"><a name="p101371819194013"></a><a name="p101371819194013"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p101041130121610"><a name="p101041130121610"></a><a name="p101041130121610"></a>npu_chip_info_hbm_ecc_total_double_bit_error_cnt</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1810412305163"><a name="p1810412305163"></a><a name="p1810412305163"></a>昇腾AI处理器片上内存生命周期内所有多比特错误数量。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p161377192404"><a name="p161377192404"></a><a name="p161377192404"></a>-</p>
</td>
</tr>
<tr id="row65841633144013"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p155841733204015"><a name="p155841733204015"></a><a name="p155841733204015"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p37841238171612"><a name="p37841238171612"></a><a name="p37841238171612"></a>npu_chip_info_hbm_ecc_single_bit_isolated_pages_cnt</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p9784173861615"><a name="p9784173861615"></a><a name="p9784173861615"></a>昇腾AI处理器片上内存单比特错误隔离内存页数量。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p14584333134019"><a name="p14584333134019"></a><a name="p14584333134019"></a>-</p>
</td>
</tr>
<tr id="row15584173374015"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p11194724184"><a name="p11194724184"></a><a name="p11194724184"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p41947271811"><a name="p41947271811"></a><a name="p41947271811"></a>npu_chip_info_hbm_ecc_double_bit_isolated_pages_cnt</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p819417291813"><a name="p819417291813"></a><a name="p819417291813"></a>昇腾AI处理器片上内存多比特错误隔离内存页数量。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p6584633144018"><a name="p6584633144018"></a><a name="p6584633144018"></a>-</p>
</td>
</tr>
<tr id="row838319296204"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p16912264198"><a name="p16912264198"></a><a name="p16912264198"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p5691826121920"><a name="p5691826121920"></a><a name="p5691826121920"></a>npu_chip_info_hbm_temperature</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p12691112601911"><a name="p12691112601911"></a><a name="p12691112601911"></a>昇腾AI处理器片上内存的温度。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1871185411812"><a name="p1871185411812"></a><a name="p1871185411812"></a>单位：&deg;C</p>
</td>
</tr>
<tr id="row6486636112012"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p36914261197"><a name="p36914261197"></a><a name="p36914261197"></a>片上内存</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p5691142631920"><a name="p5691142631920"></a><a name="p5691142631920"></a>npu_chip_info_hbm_bandwidth_utilization</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p86911726101915"><a name="p86911726101915"></a><a name="p86911726101915"></a>昇腾AI处理器片上内存的带宽利用率。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1130779198"><a name="p1130779198"></a><a name="p1130779198"></a>单位：%</p>
</td>
</tr>
</tbody>
</table>
<!-- end id8 -->

<!-- npu="A3,910b" id10 -->
## HCCS数据信息<a name="section039816240252"></a>

**表 9** HCCS数据信息

<a name="table9399845122516"></a>
<table><thead align="left"><tr id="row153998454253"><th class="cellrowborder" valign="top" width="8.950000000000001%" id="mcps1.2.6.1.1"><p id="p94879162267"><a name="p94879162267"></a><a name="p94879162267"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="28.190000000000005%" id="mcps1.2.6.1.2"><p id="p10487151652611"><a name="p10487151652611"></a><a name="p10487151652611"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="21.990000000000006%" id="mcps1.2.6.1.3"><p id="p1648711682615"><a name="p1648711682615"></a><a name="p1648711682615"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="15.570000000000004%" id="mcps1.2.6.1.4"><p id="p174873165265"><a name="p174873165265"></a><a name="p174873165265"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="25.300000000000004%" id="mcps1.2.6.1.5"><p id="p0487161620269"><a name="p0487161620269"></a><a name="p0487161620269"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row2040184552518"><td class="cellrowborder" valign="top" width="8.950000000000001%" headers="mcps1.2.6.1.1 "><p id="p14401145172516"><a name="p14401145172516"></a><a name="p14401145172516"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" width="28.190000000000005%" headers="mcps1.2.6.1.2 "><p id="p338114141712"><a name="p338114141712"></a><a name="p338114141712"></a>npu_chip_info_hccs_statistic_info_tx_cnt_X</p>
<p id="p1024171512455"><a name="p1024171512455"></a><a name="p1024171512455"></a>X范围：1~7（<term>Atlas A2训练系列产品</term>或Atlas 900 A3 SuperPoD超节点）、2~7（Atlas 9000 A3 SuperPoD集群算力系统）</p>
</td>
<td class="cellrowborder" valign="top" width="21.990000000000006%" headers="mcps1.2.6.1.3 "><a name="ul1424913612438"></a><a name="ul1424913612438"></a><ul id="ul1424913612438"><li>第X个HDLC链路发送报文数，单位是flit。</li><li>采集失败时上报-1。</li></ul>
</td>
<td class="cellrowborder" valign="top" width="15.570000000000004%" headers="mcps1.2.6.1.4 "><p id="p840184516254"><a name="p840184516254"></a><a name="p840184516254"></a>-</p>
</td>
<td class="cellrowborder" rowspan="8" valign="top" width="25.300000000000004%" headers="mcps1.2.6.1.5 "><a name="ul11925372813"></a><a name="ul11925372813"></a><ul id="ul11925372813"><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li></ul>
</td>
</tr>
<tr id="row1140184517258"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1240115459259"><a name="p1240115459259"></a><a name="p1240115459259"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p186021875020"><a name="p186021875020"></a><a name="p186021875020"></a>npu_chip_info_hccs_statistic_info_rx_cnt_X</p>
<p id="p11562871013"><a name="p11562871013"></a><a name="p11562871013"></a>X范围：1~7（<term>Atlas A2训练系列产品</term>或Atlas 900 A3 SuperPoD超节点）、2~7（Atlas 9000 A3 SuperPoD集群算力系统）</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><a name="ul1234520167435"></a><a name="ul1234520167435"></a><ul id="ul1234520167435"><li>第X个HDLC链路接收报文数，单位是flit。</li><li>采集失败时上报-1。</li></ul>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1668141520283"><a name="p1668141520283"></a><a name="p1668141520283"></a>-</p>
</td>
</tr>
<tr id="row1240254522514"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p5402245122513"><a name="p5402245122513"></a><a name="p5402245122513"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1139102394715"><a name="p1139102394715"></a><a name="p1139102394715"></a>npu_chip_info_hccs_statistic_info_crc_err_cnt_X</p>
<p id="p1429534131018"><a name="p1429534131018"></a><a name="p1429534131018"></a>X范围：1~7（<term>Atlas A2训练系列产品</term>或Atlas 900 A3 SuperPoD超节点）、2~7（Atlas 9000 A3 SuperPoD集群算力系统）</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><a name="ul112792234316"></a><a name="ul112792234316"></a><ul id="ul112792234316"><li>第X个HDLC链路接收报文CRC错误，单位是flit。</li><li>采集失败时上报-1。</li></ul>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p712111832818"><a name="p712111832818"></a><a name="p712111832818"></a>-</p>
</td>
</tr>
<tr id="row1461410598130"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p193164531143"><a name="p193164531143"></a><a name="p193164531143"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p549382011151"><a name="p549382011151"></a><a name="p549382011151"></a>npu_chip_info_hccs_bandwidth_info_profiling_time</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p549382012152"><a name="p549382012152"></a><a name="p549382012152"></a>HCCS链路带宽采样时长，取值范围1~1000。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p04931220171514"><a name="p04931220171514"></a><a name="p04931220171514"></a>单位：ms</p>
</td>
</tr>
<tr id="row1620614518148"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p18316753201414"><a name="p18316753201414"></a><a name="p18316753201414"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p7493220191514"><a name="p7493220191514"></a><a name="p7493220191514"></a>npu_chip_info_hccs_bandwidth_info_total_tx</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p11493120161511"><a name="p11493120161511"></a><a name="p11493120161511"></a>HCCS链路总发送数据带宽，采集失败时上报-1。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p204931620131517"><a name="p204931620131517"></a><a name="p204931620131517"></a>单位：GB/s</p>
</td>
</tr>
<tr id="row122341714181411"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p3316185361418"><a name="p3316185361418"></a><a name="p3316185361418"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p149302010159"><a name="p149302010159"></a><a name="p149302010159"></a>npu_chip_info_hccs_bandwidth_info_total_rx</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p7493820131511"><a name="p7493820131511"></a><a name="p7493820131511"></a>HCCS链路总接收数据带宽，采集失败时上报-1。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p164936208158"><a name="p164936208158"></a><a name="p164936208158"></a>单位：GB/s</p>
</td>
</tr>
<tr id="row1853162231416"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p153161253161412"><a name="p153161253161412"></a><a name="p153161253161412"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p549352091516"><a name="p549352091516"></a><a name="p549352091516"></a>npu_chip_info_hccs_bandwidth_info_tx_X</p>
<p id="p2493172021511"><a name="p2493172021511"></a><a name="p2493172021511"></a>X范围：1~7（<term>Atlas A2训练系列产品</term>、Atlas 900 A3 SuperPoD超节点）、2~7（Atlas 9000 A3 SuperPoD集群算力系统）</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p3493152051511"><a name="p3493152051511"></a><a name="p3493152051511"></a>HCCS单链路发送数据带宽，采集失败时上报-1。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p194946203153"><a name="p194946203153"></a><a name="p194946203153"></a>单位：GB/s</p>
</td>
</tr>
<tr id="row18299930131419"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1031665361416"><a name="p1031665361416"></a><a name="p1031665361416"></a>HCCS</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p7494122091513"><a name="p7494122091513"></a><a name="p7494122091513"></a>npu_chip_info_hccs_bandwidth_info_rx_X</p>
<p id="p10494720131520"><a name="p10494720131520"></a><a name="p10494720131520"></a>X范围：1~7（<term>Atlas A2训练系列产品</term>、Atlas 900 A3 SuperPoD超节点）、2~7（Atlas 9000 A3 SuperPoD集群算力系统）</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p449492011517"><a name="p449492011517"></a><a name="p449492011517"></a>HCCS单链路接收数据带宽，采集失败时上报-1。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1649442041518"><a name="p1649442041518"></a><a name="p1649442041518"></a>单位：GB/s</p>
</td>
</tr>
</tbody>
</table>
<!-- end id10 -->

<!-- npu="910b" id12 -->
## PCIe数据信息<a name="section1240520241824136"></a>

**表 10** PCIe数据信息

<a name="table1341911380255"></a>
<table><thead align="left"><tr id="row941993842520"><th class="cellrowborder" valign="top" width="9.85%" id="mcps1.2.6.1.1"><p id="p5917122513215"><a name="p5917122513215"></a><a name="p5917122513215"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="21.37%" id="mcps1.2.6.1.2"><p id="p14918182519219"><a name="p14918182519219"></a><a name="p14918182519219"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="26.279999999999998%" id="mcps1.2.6.1.3"><p id="p6406358175813"><a name="p6406358175813"></a><a name="p6406358175813"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="11.59%" id="mcps1.2.6.1.4"><p id="p79189258216"><a name="p79189258216"></a><a name="p79189258216"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="30.91%" id="mcps1.2.6.1.5"><p id="p169182258212"><a name="p169182258212"></a><a name="p169182258212"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row174206389252"><td class="cellrowborder" valign="top" width="9.85%" headers="mcps1.2.6.1.1 "><p id="p79181025142113"><a name="p79181025142113"></a><a name="p79181025142113"></a>PCIe</p>
</td>
<td class="cellrowborder" valign="top" width="21.37%" headers="mcps1.2.6.1.2 "><p id="p59181925142118"><a name="p59181925142118"></a><a name="p59181925142118"></a>npu_chip_info_pcie_rx_p_bw</p>
</td>
<td class="cellrowborder" valign="top" width="26.279999999999998%" headers="mcps1.2.6.1.3 "><p id="p243612169285"><a name="p243612169285"></a><a name="p243612169285"></a><span id="ph643661692816"><a name="ph643661692816"></a><a name="ph643661692816"></a>昇腾AI处理器</span>接收远端写的PCIe带宽。</p>
</td>
<td class="cellrowborder" valign="top" width="11.59%" headers="mcps1.2.6.1.4 "><p id="p1191992510210"><a name="p1191992510210"></a><a name="p1191992510210"></a>单位：MB/ms</p>
</td>
<td class="cellrowborder" rowspan="6" valign="top" width="30.91%" headers="mcps1.2.6.1.5 "><a name="ul64395165289"></a><a name="ul64395165289"></a><ul id="ul64395165289"><li><p id="li2043917168282p0"><a name="li2043917168282p0"></a><a name="li2043917168282p0"></a><term>Atlas A2训练系列产品</term></p>
</li><li><p id="li114396166286p0"><a name="li114396166286p0"></a><a name="li114396166286p0"></a><span id="ph1722042181618"><a name="ph1722042181618"></a><a name="ph1722042181618"></a>Atlas 800I A2推理服务器</span></p>
</li><li><p id="p258313228429"><a name="p258313228429"></a><a name="p258313228429"></a><span id="ph18642192315427"><a name="ph18642192315427"></a><a name="ph18642192315427"></a>A200I A2 Box异构组件</span></p>
</li></ul>
</td>
</tr>
<tr id="row34233384255"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p7919182532111"><a name="p7919182532111"></a><a name="p7919182532111"></a>PCIe</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1091942532114"><a name="p1091942532114"></a><a name="p1091942532114"></a>npu_chip_info_pcie_rx_np_bw</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p174481716202815"><a name="p174481716202815"></a><a name="p174481716202815"></a><span id="ph10448141613285"><a name="ph10448141613285"></a><a name="ph10448141613285"></a>昇腾AI处理器</span>接收远端读的PCIe带宽。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p20919225172118"><a name="p20919225172118"></a><a name="p20919225172118"></a>单位：MB/ms</p>
</td>
</tr>
<tr id="row54261838112518"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p15919122502119"><a name="p15919122502119"></a><a name="p15919122502119"></a>PCIe</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p139191025142118"><a name="p139191025142118"></a><a name="p139191025142118"></a>npu_chip_info_pcie_rx_cpl_bw</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1945841616288"><a name="p1945841616288"></a><a name="p1945841616288"></a><span id="ph1745831612816"><a name="ph1745831612816"></a><a name="ph1745831612816"></a>昇腾AI处理器</span>从远端读收到CPL回复的PCIe带宽。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p16920122520215"><a name="p16920122520215"></a><a name="p16920122520215"></a>单位：MB/ms</p>
</td>
</tr>
<tr id="row184291938102510"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p992032582117"><a name="p992032582117"></a><a name="p992032582117"></a>PCIe</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p29201625102111"><a name="p29201625102111"></a><a name="p29201625102111"></a>npu_chip_info_pcie_tx_p_bw</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p746851613289"><a name="p746851613289"></a><a name="p746851613289"></a><span id="ph10468616112812"><a name="ph10468616112812"></a><a name="ph10468616112812"></a>昇腾AI处理器</span>向远端写PCIe带宽。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p17920152552119"><a name="p17920152552119"></a><a name="p17920152552119"></a>单位：MB/ms</p>
</td>
</tr>
<tr id="row34321838132519"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p7921125152120"><a name="p7921125152120"></a><a name="p7921125152120"></a>PCIe</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1692115258214"><a name="p1692115258214"></a><a name="p1692115258214"></a>npu_chip_info_pcie_tx_np_bw</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p9406658175816"><a name="p9406658175816"></a><a name="p9406658175816"></a><span id="ph1148018161281"><a name="ph1148018161281"></a><a name="ph1148018161281"></a>昇腾AI处理器</span>从远端读PCIe带宽。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p169211251214"><a name="p169211251214"></a><a name="p169211251214"></a>单位：MB/ms</p>
</td>
</tr>
<tr id="row743773816250"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p6921325192115"><a name="p6921325192115"></a><a name="p6921325192115"></a>PCIe</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p692118258210"><a name="p692118258210"></a><a name="p692118258210"></a>npu_chip_info_pcie_tx_cpl_bw</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p144901216132813"><a name="p144901216132813"></a><a name="p144901216132813"></a><span id="ph84901416192811"><a name="ph84901416192811"></a><a name="ph84901416192811"></a>昇腾AI处理器</span>回复远端读操作CPL的PCIe带宽。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p119211225102110"><a name="p119211225102110"></a><a name="p119211225102110"></a>单位：MB/ms</p>
</td>
</tr>
</tbody>
</table>
<!-- end id12 -->

<!-- npu="A3,910b,910" id14 -->
## RoCE数据信息<a name="section184516450323"></a>

**表 11** RoCE数据信息

<a name="table1562691116332"></a>
<table><thead align="left"><tr id="row126261011133318"><th class="cellrowborder" valign="top" width="9.01%" id="mcps1.2.6.1.1"><p id="p149115619355"><a name="p149115619355"></a><a name="p149115619355"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="27.07%" id="mcps1.2.6.1.2"><p id="p15911466357"><a name="p15911466357"></a><a name="p15911466357"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="22.1%" id="mcps1.2.6.1.3"><p id="p14911667358"><a name="p14911667358"></a><a name="p14911667358"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="13.52%" id="mcps1.2.6.1.4"><p id="p59116653520"><a name="p59116653520"></a><a name="p59116653520"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="28.299999999999997%" id="mcps1.2.6.1.5"><p id="p199115623510"><a name="p199115623510"></a><a name="p199115623510"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row862751110336"><td class="cellrowborder" valign="top" width="9.01%" headers="mcps1.2.6.1.1 "><p id="p6133145318341"><a name="p6133145318341"></a><a name="p6133145318341"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" width="27.07%" headers="mcps1.2.6.1.2 "><p id="p17133115323411"><a name="p17133115323411"></a><a name="p17133115323411"></a>npu_chip_mac_rx_pause_num</p>
</td>
<td class="cellrowborder" valign="top" width="22.1%" headers="mcps1.2.6.1.3 "><p id="p5134105313348"><a name="p5134105313348"></a><a name="p5134105313348"></a>MAC接收的Pause帧总报文数。</p>
</td>
<td class="cellrowborder" valign="top" width="13.52%" headers="mcps1.2.6.1.4 "><p id="p1413585319348"><a name="p1413585319348"></a><a name="p1413585319348"></a>-</p>
</td>
<td class="cellrowborder" rowspan="21" valign="top" width="28.299999999999997%" headers="mcps1.2.6.1.5 "><a name="ul3135253123412"></a><a name="ul3135253123412"></a><ul id="ul3135253123412"><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><term>Atlas A3训练系列产品</term></li><li><span id="ph1241332842611"><a name="ph1241332842611"></a><a name="ph1241332842611"></a>Atlas 800I A2推理服务器</span></li><li><span id="ph6496152317452"><a name="ph6496152317452"></a><a name="ph6496152317452"></a>A200I A2 Box异构组件</span></li></ul>
</td>
</tr>
<tr id="row762714116330"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p13135135314348"><a name="p13135135314348"></a><a name="p13135135314348"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p9135125317341"><a name="p9135125317341"></a><a name="p9135125317341"></a>npu_chip_mac_tx_pause_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p4136353183411"><a name="p4136353183411"></a><a name="p4136353183411"></a>MAC发送的Pause帧总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p3136185317341"><a name="p3136185317341"></a><a name="p3136185317341"></a>-</p>
</td>
</tr>
<tr id="row1562751114333"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p17136155363415"><a name="p17136155363415"></a><a name="p17136155363415"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1513735318347"><a name="p1513735318347"></a><a name="p1513735318347"></a>npu_chip_mac_rx_pfc_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p113710536343"><a name="p113710536343"></a><a name="p113710536343"></a>MAC接收的PFC帧总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1213755314346"><a name="p1213755314346"></a><a name="p1213755314346"></a>-</p>
</td>
</tr>
<tr id="row14628211153320"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p181389536343"><a name="p181389536343"></a><a name="p181389536343"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p18138145313416"><a name="p18138145313416"></a><a name="p18138145313416"></a>npu_chip_mac_tx_pfc_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p91385532343"><a name="p91385532343"></a><a name="p91385532343"></a>MAC发送的PFC帧总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p8138205373419"><a name="p8138205373419"></a><a name="p8138205373419"></a>-</p>
</td>
</tr>
<tr id="row1562881110335"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1113965343414"><a name="p1113965343414"></a><a name="p1113965343414"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p171391253143419"><a name="p171391253143419"></a><a name="p171391253143419"></a>npu_chip_mac_rx_bad_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p10139175315340"><a name="p10139175315340"></a><a name="p10139175315340"></a>MAC接收的坏包总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p16139125393416"><a name="p16139125393416"></a><a name="p16139125393416"></a>-</p>
</td>
</tr>
<tr id="row862816116333"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p151391753173410"><a name="p151391753173410"></a><a name="p151391753173410"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p171407538349"><a name="p171407538349"></a><a name="p171407538349"></a>npu_chip_mac_tx_bad_oct_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p14140853173416"><a name="p14140853173416"></a><a name="p14140853173416"></a>MAC发送的坏包总报文字节数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p11401153113412"><a name="p11401153113412"></a><a name="p11401153113412"></a>-</p>
</td>
</tr>
<tr id="row1162961119337"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1714014537344"><a name="p1714014537344"></a><a name="p1714014537344"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p41401253143415"><a name="p41401253143415"></a><a name="p41401253143415"></a>npu_chip_mac_rx_bad_oct_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p18141155311348"><a name="p18141155311348"></a><a name="p18141155311348"></a>MAC接收的坏包总报文字节数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p51411053173410"><a name="p51411053173410"></a><a name="p51411053173410"></a>-</p>
</td>
</tr>
<tr id="row693213413419"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p15141753183414"><a name="p15141753183414"></a><a name="p15141753183414"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p171411533341"><a name="p171411533341"></a><a name="p171411533341"></a>npu_chip_mac_tx_bad_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p114213531347"><a name="p114213531347"></a><a name="p114213531347"></a>MAC发送的坏包总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p314295312342"><a name="p314295312342"></a><a name="p314295312342"></a>-</p>
</td>
</tr>
<tr id="row17933124113410"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p12142185318343"><a name="p12142185318343"></a><a name="p12142185318343"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p614214538344"><a name="p614214538344"></a><a name="p614214538344"></a>npu_chip_roce_rx_all_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p5143125311343"><a name="p5143125311343"></a><a name="p5143125311343"></a>RoCE接收的总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1114305343415"><a name="p1114305343415"></a><a name="p1114305343415"></a>-</p>
</td>
</tr>
<tr id="row1293474173411"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p14143185363416"><a name="p14143185363416"></a><a name="p14143185363416"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p814320538348"><a name="p814320538348"></a><a name="p814320538348"></a>npu_chip_roce_tx_all_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p61441953123412"><a name="p61441953123412"></a><a name="p61441953123412"></a>RoCE发送的总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p10144135310342"><a name="p10144135310342"></a><a name="p10144135310342"></a>-</p>
</td>
</tr>
<tr id="row109345413348"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1114513534341"><a name="p1114513534341"></a><a name="p1114513534341"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p8145353193418"><a name="p8145353193418"></a><a name="p8145353193418"></a>npu_chip_roce_rx_err_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p814665311347"><a name="p814665311347"></a><a name="p814665311347"></a>RoCE接收的坏包总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p18146155316347"><a name="p18146155316347"></a><a name="p18146155316347"></a>-</p>
</td>
</tr>
<tr id="row4935124133411"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p71476534343"><a name="p71476534343"></a><a name="p71476534343"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p10147185333416"><a name="p10147185333416"></a><a name="p10147185333416"></a>npu_chip_roce_tx_err_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1214775393414"><a name="p1214775393414"></a><a name="p1214775393414"></a>RoCE发送的坏包总报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p201477531346"><a name="p201477531346"></a><a name="p201477531346"></a>-</p>
</td>
</tr>
<tr id="row99353413412"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p614811539346"><a name="p614811539346"></a><a name="p614811539346"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p614995363419"><a name="p614995363419"></a><a name="p614995363419"></a>npu_chip_roce_rx_cnp_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1114915363411"><a name="p1114915363411"></a><a name="p1114915363411"></a>RoCE接收的CNP类型报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p2149115323411"><a name="p2149115323411"></a><a name="p2149115323411"></a>-</p>
</td>
</tr>
<tr id="row693504203411"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p12150125313417"><a name="p12150125313417"></a><a name="p12150125313417"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1115118535345"><a name="p1115118535345"></a><a name="p1115118535345"></a>npu_chip_roce_tx_cnp_pkt_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p111516539341"><a name="p111516539341"></a><a name="p111516539341"></a>RoCE发送的CNP类型报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p81514535345"><a name="p81514535345"></a><a name="p81514535345"></a>-</p>
</td>
</tr>
<tr id="row149361242344"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p315275317344"><a name="p315275317344"></a><a name="p315275317344"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p8152653183414"><a name="p8152653183414"></a><a name="p8152653183414"></a>npu_chip_roce_new_pkt_rty_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p21521153143412"><a name="p21521153143412"></a><a name="p21521153143412"></a>RoCE发送的重传数量统计。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p5152353173416"><a name="p5152353173416"></a><a name="p5152353173416"></a>-</p>
</td>
</tr>
<tr id="row1893410440349"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p14153205323412"><a name="p14153205323412"></a><a name="p14153205323412"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p18154253193418"><a name="p18154253193418"></a><a name="p18154253193418"></a>npu_chip_roce_unexpected_ack_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p31543535343"><a name="p31543535343"></a><a name="p31543535343"></a>RoCE接收的非预期ACK报文数，NPU做丢弃处理，不影响业务。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p151541353153412"><a name="p151541353153412"></a><a name="p151541353153412"></a>-</p>
</td>
</tr>
<tr id="row0935164412342"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p31551553153414"><a name="p31551553153414"></a><a name="p31551553153414"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p915565393419"><a name="p915565393419"></a><a name="p915565393419"></a>npu_chip_roce_out_of_order_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p2155155311342"><a name="p2155155311342"></a><a name="p2155155311342"></a>RoCE接收的PSN &gt; 预期PSN的报文，或重复PSN报文数。乱序或丢包，会触发重传。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p20155125314344"><a name="p20155125314344"></a><a name="p20155125314344"></a>-</p>
</td>
</tr>
<tr id="row1936144463416"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p915613539340"><a name="p915613539340"></a><a name="p915613539340"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p31561153123417"><a name="p31561153123417"></a><a name="p31561153123417"></a>npu_chip_roce_verification_err_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p2156175353417"><a name="p2156175353417"></a><a name="p2156175353417"></a>RoCE接收的域段校验失败的报文数，域段校验的场景包括：ICRC、报文长度、目的端口号等。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p215675314348"><a name="p215675314348"></a><a name="p215675314348"></a>-</p>
</td>
</tr>
<tr id="row793704413343"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p10157155314349"><a name="p10157155314349"></a><a name="p10157155314349"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p71577532341"><a name="p71577532341"></a><a name="p71577532341"></a>npu_chip_roce_qp_status_err_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p91571453163410"><a name="p91571453163410"></a><a name="p91571453163410"></a>RoCE接收的QP连接状态异常产生的报文数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p415795323418"><a name="p415795323418"></a><a name="p415795323418"></a>-</p>
</td>
</tr>
<tr id="row1334918433510"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p1349443653"><a name="p1349443653"></a><a name="p1349443653"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p123491043457"><a name="p123491043457"></a><a name="p123491043457"></a>npu_chip_info_rx_ecn_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p103491431157"><a name="p103491431157"></a><a name="p103491431157"></a>昇腾AI处理器网络接收ECN数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p103499431552"><a name="p103499431552"></a><a name="p103499431552"></a>-</p>
</td>
</tr>
<tr id="row1433394916519"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p833313493511"><a name="p833313493511"></a><a name="p833313493511"></a>RoCE</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p14334174915514"><a name="p14334174915514"></a><a name="p14334174915514"></a>npu_chip_info_rx_fcs_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p6334349155"><a name="p6334349155"></a><a name="p6334349155"></a>昇腾AI处理器网络接收FCS数。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p123341491158"><a name="p123341491158"></a><a name="p123341491158"></a>-</p>
</td>
</tr>
</tbody>
</table>
<!-- end id14 -->

<!-- npu="950,A3" id16 -->
## SIO数据信息<a name="section7109037161515"></a>

**表 12** SIO数据信息

<a name="table1910972371718"></a>
<table><thead align="left"><tr id="row10109122321710"><th class="cellrowborder" valign="top" width="9.509999999999998%" id="mcps1.2.6.1.1"><p id="p18120184111178"><a name="p18120184111178"></a><a name="p18120184111178"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="28.559999999999995%" id="mcps1.2.6.1.2"><p id="p1121144111714"><a name="p1121144111714"></a><a name="p1121144111714"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="21.109999999999996%" id="mcps1.2.6.1.3"><p id="p312116415171"><a name="p312116415171"></a><a name="p312116415171"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="17.509999999999998%" id="mcps1.2.6.1.4"><p id="p1212112418173"><a name="p1212112418173"></a><a name="p1212112418173"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="23.309999999999995%" id="mcps1.2.6.1.5"><p id="p12121204113171"><a name="p12121204113171"></a><a name="p12121204113171"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row12110123121718"><td class="cellrowborder" valign="top" width="9.509999999999998%" headers="mcps1.2.6.1.1 "><p id="p6113184916172"><a name="p6113184916172"></a><a name="p6113184916172"></a>SIO</p>
</td>
<td class="cellrowborder" valign="top" width="28.559999999999995%" headers="mcps1.2.6.1.2 "><p id="p211316490178"><a name="p211316490178"></a><a name="p211316490178"></a>npu_chip_info_sio_crc_tx_err_cnt</p>
</td>
<td class="cellrowborder" valign="top" width="21.109999999999996%" headers="mcps1.2.6.1.3 "><p id="p6113194914170"><a name="p6113194914170"></a><a name="p6113194914170"></a>SIO发送的错包数</p>
</td>
<td class="cellrowborder" valign="top" width="17.509999999999998%" headers="mcps1.2.6.1.4 "><p id="p10113449181711"><a name="p10113449181711"></a><a name="p10113449181711"></a>-</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="23.309999999999995%" headers="mcps1.2.6.1.5 "><ul><li><term>Atlas A3训练系列产品</term></li><li><term>Ascend 950PR&950DT系列产品</term></li></ul>
</td>
</tr>
<tr id="row1111082310171"><td class="cellrowborder" valign="top" width="9.509999999999998%" headers="mcps1.2.6.1.1 "><p id="p10114204910174"><a name="p10114204910174"></a><a name="p10114204910174"></a>SIO</p>
</td>
<td class="cellrowborder" valign="top" width="28.559999999999995%" headers="mcps1.2.6.1.2 "><p id="p411484911177"><a name="p411484911177"></a><a name="p411484911177"></a>npu_chip_info_sio_crc_rx_err_cnt</p>
</td>
<td class="cellrowborder" valign="top" width="21.109999999999996%" headers="mcps1.2.6.1.3 "><p id="p1911454914173"><a name="p1911454914173"></a><a name="p1911454914173"></a>SIO接收的错包数</p>
</td>
<td class="cellrowborder" valign="top" width="17.509999999999998%" headers="mcps1.2.6.1.4 "><p id="p9114104916179"><a name="p9114104916179"></a><a name="p9114104916179"></a>-</p>
</td>
</tr>
</tbody>
</table>
<!-- end id16 -->

<!-- npu="950,A3,910b,910" id18 -->
## 光模块数据信息<a name="section1517163183510"></a>

**表 13** 光模块数据信息

<a name="table1379935213357"></a>
<table><thead align="left"><tr id="row1279915521353"><th class="cellrowborder" valign="top" width="9.08%" id="mcps1.2.6.1.1"><p id="p570012555368"><a name="p570012555368"></a><a name="p570012555368"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="27.27%" id="mcps1.2.6.1.2"><p id="p670145511363"><a name="p670145511363"></a><a name="p670145511363"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="19.24%" id="mcps1.2.6.1.3"><p id="p14701955113619"><a name="p14701955113619"></a><a name="p14701955113619"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="17.52%" id="mcps1.2.6.1.4"><p id="p5701115514361"><a name="p5701115514361"></a><a name="p5701115514361"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="26.889999999999997%" id="mcps1.2.6.1.5"><p id="p970175515360"><a name="p970175515360"></a><a name="p970175515360"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row28001952103515"><td class="cellrowborder" valign="top" width="9.08%" headers="mcps1.2.6.1.1 "><p id="p176808377361"><a name="p176808377361"></a><a name="p176808377361"></a>光模块</p>
</td>
<td class="cellrowborder" valign="top" width="27.27%" headers="mcps1.2.6.1.2 "><p id="p368103793614"><a name="p368103793614"></a><a name="p368103793614"></a>npu_chip_optical_state</p>
</td>
<td class="cellrowborder" valign="top" width="19.24%" headers="mcps1.2.6.1.3 "><p id="p13681143793613"><a name="p13681143793613"></a><a name="p13681143793613"></a>光模块在位状态。</p>
</td>
<td class="cellrowborder" valign="top" width="17.52%" headers="mcps1.2.6.1.4 "><p id="p12681133718365"><a name="p12681133718365"></a><a name="p12681133718365"></a>取值为0或1</p>
<a name="ul14681837183617"></a><a name="ul14681837183617"></a><ul id="ul14681837183617"><li>0：不在位</li><li>1：在位</li></ul>
</td>
<td class="cellrowborder" rowspan="5" valign="top" width="26.889999999999997%" headers="mcps1.2.6.1.5 "><a name="ul1868114372365"></a><a name="ul1868114372365"></a><ul id="ul1868114372365"><li><term>Atlas训练系列产品</term></li><li><term>Atlas A2训练系列产品</term></li><li><span id="ph1768263703612"><a name="ph1768263703612"></a><a name="ph1768263703612"></a>Atlas 900 A3 SuperPoD超节点</span></li><li><span id="ph16373157182715"><a name="ph16373157182715"></a><a name="ph16373157182715"></a>Atlas 800I A2推理服务器</span></li><li><span id="ph103551958184611"><a name="ph103551958184611"></a><a name="ph103551958184611"></a>A200I A2 Box异构组件</span></li></ul>
</td>
</tr>
<tr id="row780035203510"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p7682143773611"><a name="p7682143773611"></a><a name="p7682143773611"></a>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p668263773619"><a name="p668263773619"></a><a name="p668263773619"></a>npu_chip_optical_tx_power_X（X范围：0~3）</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1682133783619"><a name="p1682133783619"></a><a name="p1682133783619"></a>光模块发送功率。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p968363753614"><a name="p968363753614"></a><a name="p968363753614"></a>单位：mW</p>
</td>
</tr>
<tr id="row5175131619363"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p19685173716367"><a name="p19685173716367"></a><a name="p19685173716367"></a>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p16851337173614"><a name="p16851337173614"></a><a name="p16851337173614"></a>npu_chip_optical_rx_power_X（X范围：0~3）</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p15685173713364"><a name="p15685173713364"></a><a name="p15685173713364"></a>光模块接收功率。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p268533719363"><a name="p268533719363"></a><a name="p268533719363"></a>单位：mW</p>
</td>
</tr>
<tr id="row16175111616365"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p4686837133615"><a name="p4686837133615"></a><a name="p4686837133615"></a>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p136861437133613"><a name="p136861437133613"></a><a name="p136861437133613"></a>npu_chip_optical_vcc</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1868663753610"><a name="p1868663753610"></a><a name="p1868663753610"></a>光模块电压。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p166863375361"><a name="p166863375361"></a><a name="p166863375361"></a>单位：mV</p>
</td>
</tr>
<tr id="row5800105220358"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p2068715375363"><a name="p2068715375363"></a><a name="p2068715375363"></a>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p1368793719362"><a name="p1368793719362"></a><a name="p1368793719362"></a>npu_chip_optical_temp</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p20687183763617"><a name="p20687183763617"></a><a name="p20687183763617"></a>光模块温度。</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p106882371361"><a name="p106882371361"></a><a name="p106882371361"></a>单位：摄氏度（℃）</p>
</td>
</tr>
<tr><td class="cellrowborder" valign="top" width="8.150815081508151%" headers="mcps1.2.7.1.1 "><p>光模块</p>
</td>
<td class="cellrowborder" valign="top" width="22.852285228522852%" headers="mcps1.2.7.1.2 "><p>npu_chip_info_optical_index_num_X_Y</p>
</td>
<td class="cellrowborder" valign="top" width="19.401940194019403%" headers="mcps1.2.7.1.3 "><p>芯片Udie Port连接的光模块Lane数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" width="11.96119611961196%" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
<td class="cellrowborder" rowspan="7" valign="top" width="22.872287228722872%" headers="mcps1.2.7.1.6 "><ul><li>Atlas 850E风冷超节点</li><li>Atlas 850风冷超节点</li><li>Atlas 650E服务器</li><li>Atlas 650服务器</li><li>Atlas 950 SuperPoD Flex液冷超节点</li></ul>
</td>
</tr>
<tr id="row184616483311"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_optical_tx_power_Z_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>光模块发送功率。Z为Lane的index，取值为[0:3]，X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>单位：mW</p>
</td>
</tr>
<tr id="row1846416482311"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_optical_rx_power_Z_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>光模块接收功率。Z为Lane的index，取值为[0:3]，X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>单位：mW</p>
</td>
</tr>
<tr id="row_optical_host_snr"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_optical_host_snr</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>光模块ODSP主机侧信噪比。udie、port、lane、optical_type为标签，lane取值为[0:3]，optical_type为ODSP</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>单位：dB</p>
</td>
</tr>
<tr id="row_optical_media_snr"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_optical_media_snr</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>光模块ODSP介质侧信噪比。udie、port、lane、optical_type为标签，lane取值为[0:3]，optical_type为ODSP</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>单位：dB</p>
</td>
</tr>
<tr id="row_optical_tx_vpp"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_optical_tx_vpp</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>光模块LPO发端VPP。udie、port、lane、optical_type为标签，lane取值为[0:3]，optical_type为LPO</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>单位：mV</p>
</td>
</tr>
<tr id="row_optical_rx_vpp"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>光模块</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_optical_rx_vpp</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>光模块LPO收端VPP。udie、port、lane、optical_type为标签，lane取值为[0:3]，optical_type为LPO</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>单位：mV</p>
</td>
</tr>
</tbody>
</table>
<!-- end id18 -->

## SERDES数据信息<a name="section_serdes_metrics"></a>

**表 14** SERDES数据信息

<a name="table_serdes_metrics"></a>
<table><thead align="left"><tr id="row_serdes_header"><th class="cellrowborder" valign="top" width="9.08%" id="mcps1.2.9.1.1"><p>类别</p>
</th>
<th class="cellrowborder" valign="top" width="27.27%" id="mcps1.2.9.1.2"><p>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="24%" id="mcps1.2.9.1.3"><p>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="12%" id="mcps1.2.9.1.4"><p>单位</p>
</th>
<th class="cellrowborder" valign="top" width="27.65%" id="mcps1.2.9.1.5"><p>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody>
<tr id="row_optical_serdes_snr"><td class="cellrowborder" valign="top" headers="mcps1.2.9.1.1 "><p>SERDES</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.9.1.2 "><p>npu_chip_info_serdes_snr</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.9.1.3 "><p>端口SerDes信噪比。udie、port、lane为标签，lane取值为[0:3]</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.9.1.4 "><p>-</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.9.1.5 "><ul><li>Atlas 950 SuperPoD液冷超节点</li><li>Atlas 950 SuperPoD Flex液冷超节点</li><li>Atlas 850E风冷超节点</li><li>Atlas 850风冷超节点</li><li>Atlas 650E服务器</li><li>Atlas 650服务器</li><li>Atlas 350加速卡</li></ul>
</td>
</tr>
</tbody>
</table>

<!-- npu="910,310p" id20 -->
## DDR数据信息<a name="section114607361931169"></a>

**表 15** DDR数据信息

<a name="table1251541123212"></a>
<table><thead align="left"><tr id="row152510419324"><th class="cellrowborder" valign="top" width="11.288871112888712%" id="mcps1.2.6.1.1"><p id="p191542026122120"><a name="p191542026122120"></a><a name="p191542026122120"></a>类别</p>
</th>
<th class="cellrowborder" valign="top" width="28.43715628437156%" id="mcps1.2.6.1.2"><p id="p121551826102119"><a name="p121551826102119"></a><a name="p121551826102119"></a>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="24.897510248975102%" id="mcps1.2.6.1.3"><p id="p2015511264214"><a name="p2015511264214"></a><a name="p2015511264214"></a>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="11.668833116688331%" id="mcps1.2.6.1.4"><p id="p515513269215"><a name="p515513269215"></a><a name="p515513269215"></a>单位</p>
</th>
<th class="cellrowborder" valign="top" width="23.707629237076294%" id="mcps1.2.6.1.5"><p id="p191558266210"><a name="p191558266210"></a><a name="p191558266210"></a>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr id="row7261741103215"><td class="cellrowborder" valign="top" width="11.288871112888712%" headers="mcps1.2.6.1.1 "><p id="p101556265217"><a name="p101556265217"></a><a name="p101556265217"></a>DDR</p>
</td>
<td class="cellrowborder" valign="top" width="28.43715628437156%" headers="mcps1.2.6.1.2 "><p id="p1915532642112"><a name="p1915532642112"></a><a name="p1915532642112"></a>npu_chip_info_used_memory</p>
</td>
<td class="cellrowborder" valign="top" width="24.897510248975102%" headers="mcps1.2.6.1.3 "><p id="p2155182642119"><a name="p2155182642119"></a><a name="p2155182642119"></a><span id="ph16848144816402"><a name="ph16848144816402"></a><a name="ph16848144816402"></a>昇腾AI处理器</span>DDR内存已使用量</p>
</td>
<td class="cellrowborder" valign="top" width="11.668833116688331%" headers="mcps1.2.6.1.4 "><p id="p151555262211"><a name="p151555262211"></a><a name="p151555262211"></a>单位：MB</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="23.707629237076294%" headers="mcps1.2.6.1.5 "><a name="ul12849124816407"></a><a name="ul12849124816407"></a><ul id="ul12849124816407"><li><p id="li16850648204019p0"><a name="li16850648204019p0"></a><a name="li16850648204019p0"></a><term>Atlas训练系列产品</term></p>
</li><li><p id="li1785018488403p0"><a name="li1785018488403p0"></a><a name="li1785018488403p0"></a>推理服务器（插Atlas 300I推理卡）</p>
</li><li><p id="li9850948124020p0"><a name="li9850948124020p0"></a><a name="li9850948124020p0"></a><term>Atlas推理系列产品</term></p>
</li></ul>
</td>
</tr>
<tr id="row20281241173220"><td class="cellrowborder" valign="top" headers="mcps1.2.6.1.1 "><p id="p315632620214"><a name="p315632620214"></a><a name="p315632620214"></a>DDR</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.2 "><p id="p615682622115"><a name="p615682622115"></a><a name="p615682622115"></a>npu_chip_info_total_memory</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.3 "><p id="p1156626172118"><a name="p1156626172118"></a><a name="p1156626172118"></a><span id="ph8854114810407"><a name="ph8854114810407"></a><a name="ph8854114810407"></a>昇腾AI处理器</span>DDR内存总量</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.6.1.4 "><p id="p1215682615214"><a name="p1215682615214"></a><a name="p1215682615214"></a>单位：MB</p>
</td>
</tr>
</tbody>
</table>
<!-- end id20 -->

<!-- npu="950" id22 -->
## UB数据信息<a name="section998877563214"></a>

**表 16** UB数据信息

<a name="table998877563214"></a>
<table><thead align="left"><tr><th class="cellrowborder" valign="top" width="8.150815081508151%"><p>类别</p>
</th>
<th class="cellrowborder" valign="top" width="22.852285228522852%"><p>数据信息名称</p>
</th>
<th class="cellrowborder" valign="top" width="19.401940194019403%"><p>数据信息说明</p>
</th>
<th class="cellrowborder" valign="top" width="11.96119611961196%"><p>单位</p>
</th>
<th class="cellrowborder" valign="top" width="22.872287228722872%"><p>支持的产品形态</p>
</th>
</tr>
</thead>
<tbody><tr><td class="cellrowborder" valign="top" width="8.150815081508151%" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" width="22.852285228522852%" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_ipv4_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" width="19.401940194019403%" headers="mcps1.2.7.1.3 "><p>RX侧接收到的IPv4 UB报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" width="11.96119611961196%" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
<td class="cellrowborder" rowspan="49" valign="top" width="22.872287228722872%" headers="mcps1.2.7.1.6 "><p><term>Ascend 950PR&950DT系列产品</term></p><p>其中，Atlas 350加速卡仅支持4Pmesh互联</p><p>_X_Y后缀格式指标即将日落，相关资料将于2027年12月30日的版本删除。</p>
</td>
</tr>
<tr><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_ipv6_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的IPv6 UB报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row1846416482311"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_unic_ipv4_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p id="p1515522153519"><a name="p1515522153519"></a><a name="p1515522153519"></a>RX侧接收到的IPv4 UNIC报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row20466104816315"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_unic_ipv6_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的IPv6 UNIC报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_compact_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的CFG6报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_umoc_ctph_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的CFG7 CLAN报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_umoc_ntph_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的CFG7 非CLAN报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_mem_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的UB mem报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_unknown_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的未知报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_drop_ind_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的带drop_ind的报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_err_ind_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的ERR报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_to_host_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过路由后的落地报文数量（不包含枚举配置和管理报文）。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_to_imp_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过路由后落地的枚举配置和管理报文数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_to_mar_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过路由后落地的UB memory报文数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_to_link_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过路由后转发到同Port的TX侧的报文数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_to_noc_pkt_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过路由后的P2P报文数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_route_err_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过路由后出现路由查表错误的报文数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_out_err_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过校验后的错误报文总数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_length_err_cnt_rx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX侧接收到的报文经过校验后的长度错误报文数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_rx_busi_flit_num_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX报文字节数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_rx_send_ack_flit_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX向对端返回响应的报文字节数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_ipv4_pkt_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的IPv4 UB报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_ipv6_pkt_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的IPv6 UB报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_unic_ipv4_pkt_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的IPv4 UNIC报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_unic_ipv6_pkt_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的IPv6 UNIC报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_compact_pkt_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的CFG6报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_umoc_ctph_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的CFG7 CLAN报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_umoc_ntph_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的CFG7 非CLAN报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_ub_mem_pkt_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的UB mem报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_unknown_pkt_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的未知报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_drop_ind_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的带drop_ind的报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_err_ind_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的ERR报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_lpbk_ind_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送报文在NL环回的报文个数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_out_err_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的报文经过校验后的错误报文总数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_length_err_cnt_tx_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX侧发送的报文经过校验后的长度错误报文数量。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_tx_busi_flit_num_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX报文字节数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_tx_recv_ack_flit_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX收到对端响应的报文字节数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_retry_req_sum_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>发起重传次数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_retry_ack_sum_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>响应重传次数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_crc_error_sum_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>CRC校验错误次数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_rxpausepkts_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX Pause帧总报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_txpausepkts_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX Pause帧总报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_rxpfcpkts_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX PFC帧总报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_txpfcpkts_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX PFC帧总报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_rxbadpkts_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX坏包总报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_txbadpkts_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX坏包总报文数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_rxbadoctets_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>RX坏包总报文字节数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_core_mib_txbadoctets_X_Y</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>TX坏包总报文字节数。X为Udie ID，Y为Port ID</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
<tr id="row11470648143118"><td class="cellrowborder" valign="top" headers="mcps1.2.7.1.1 "><p>UB</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.2 "><p>npu_chip_info_decoded_fail_block_num</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.3 "><p>UB端口解码失败块数</p>
</td>
<td class="cellrowborder" valign="top" headers="mcps1.2.7.1.5 "><p>-</p>
</td>
</tr>
</tbody>
</table>
<!-- end id22 -->

<!-- npu="950,A3,910b" id24 -->
## 软切分利用率数据信息<a name="section_enpu_telegraf"></a>

该组指标为软切分（vCANN-RT）场景下的指标，由enpu-manager提供，measurement名称为`enpu`，默认不采集；若需要采集，请参考[NPU Exporter安装部署](../../05_developer_guide/00_installation_deployment/00_manual_installation/03_npu_exporter.md#section83111543151612)。

该组指标与[vNPU数据信息](#section814111613432)中的`vnpu_pod_*`指标来源不同：前者来自enpu-manager，仅适用于软切分场景；后者由DCMI采集。两者不可混算，HBM相关指标单位为Byte（1 KB = 1024 Byte）。

**表 17** 软切分利用率数据信息

<table>
<thead align="left">
<tr>
<th class="cellrowborder" valign="top" width="8%"><p>类别</p></th>
<th class="cellrowborder" valign="top" width="32%"><p>数据信息名称</p></th>
<th class="cellrowborder" valign="top" width="30%"><p>数据信息说明</p></th>
<th class="cellrowborder" valign="top" width="9%"><p>单位</p></th>
<th class="cellrowborder" valign="top" width="21%"><p>支持的产品形态</p></th>
</tr>
</thead>
<tbody align="left">
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_npu_utilization_percent</td><td class="cellrowborder">物理NPU整卡利用率</td><td class="cellrowborder">%</td><td class="cellrowborder" rowspan="16" valign="top"><ul><li><term>Atlas A2系列产品</term></li><li><term>Atlas A3系列产品</term></li><li><term>Ascend 950PR&950DT系列产品</term></li></ul></td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_npu_aicore_utilization_percent</td><td class="cellrowborder">物理NPU的AICore利用率</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_npu_aicpu_utilization_percent</td><td class="cellrowborder">物理NPU的AICPU利用率</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_npu_ctrlcpu_utilization_percent</td><td class="cellrowborder">物理NPU的CtrlCPU利用率</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_npu_cube_utilization_percent</td><td class="cellrowborder">物理NPU的AICube利用率</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_npu_vector_utilization_percent</td><td class="cellrowborder">物理NPU的VectorCore利用率</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_npu_metric_valid</td><td class="cellrowborder">物理NPU指标的数据是否有效，1表示有效，0表示无效</td><td class="cellrowborder">-</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_allocation_info</td><td class="cellrowborder">vNPU分配信息，值固定为1，用于关联业务信息与物理设备</td><td class="cellrowborder">-</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_utilization_percent</td><td class="cellrowborder">vNPU的利用率估算值，非配额使用率</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_aicore_utilization_percent</td><td class="cellrowborder">vNPU的AICore利用率估算值，非配额使用率</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_aicore_quota_percent</td><td class="cellrowborder">vNPU配置的AICore算力配额，仅在启用算力限流时输出</td><td class="cellrowborder">%</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_core_limit_enabled</td><td class="cellrowborder">vNPU是否启用AICore算力限流，1表示启用，0表示未启用</td><td class="cellrowborder">-</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_hbm_request_bytes</td><td class="cellrowborder">vNPU配置的HBM申请量</td><td class="cellrowborder">Byte</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_hbm_limit_bytes</td><td class="cellrowborder">vNPU配置的HBM上限</td><td class="cellrowborder">Byte</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_hbm_used_bytes</td><td class="cellrowborder">业务容器在所绑定设备上的HBM实际用量</td><td class="cellrowborder">Byte</td></tr>
<tr><td class="cellrowborder">enpu</td><td class="cellrowborder">enpu_vnpu_metric_valid</td><td class="cellrowborder">vNPU指标的数据是否有效，1表示有效，0表示无效</td><td class="cellrowborder">-</td></tr>
</tbody>
</table>

指标详细信息（包括标签、有效性及调度策略相关说明）可参考[enpu-manager资料](https://gitcode.com/openeuler/ubs-virt/tree/master/ubs-virt-enpu/enpu-manager)中的“查询 Prometheus 指标”章节。
<!-- end id24 -->

## 调用的HDK接口<a name="section345820153363"></a>

NPU Exporter是通过调用底层的HDK接口，获取相应的信息。数据信息调用的HDK接口请参考[NPU Exporter调用的HDK接口.xlsx](https://raw.gitcode.com/Ascend/mind-cluster/blobs/c8cc50ea2fb9a37ab10dea4a7a494ef07f39662f/NPU-Exporter%E8%B0%83%E7%94%A8%E7%9A%84HDK%E6%8E%A5%E5%8F%A3.xlsx)。查找数据信息对应的HDK接口，可参考如下步骤。

1. 登录[昇腾计算文档](https://support.huawei.com/enterprise/zh/category/ascend-computing-pid-1557196528909?submodel=doc)中心，选择并单击对应产品名称，进入文档界面。例如Atlas 800I A2推理服务器产品的用户，单击“Atlas 800I A2”。
2. 在左侧导航栏选择“二次开发”，根据接口的类型选择对应文档。
    - DCMI接口选择“API参考”，单击进入《[DCMI API参考](https://support.huawei.com/enterprise/zh/ascend-computing/ascend-hdk-pid-252764743?category=developer-documents&subcategory=api-reference)》。
    - HCCN Tool接口选择“接口参考”，单击进入《[Atlas A2 中心推理和训练硬件 HCCN Tool 接口参考](https://support.huawei.com/enterprise/zh/doc/EDOC1100621102/426cffd9)》。

3. 在文档首页搜索栏中，直接搜索对应的接口名称或者关键词，获取接口的相关信息。
