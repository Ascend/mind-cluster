# 安装前准备<a name="ZH-CN_TOPIC_0000002479386432"></a>

本章节介绍集群调度组件的安装前准备工作，包括创建用户、创建日志目录、创建节点标签、创建命名空间和准备镜像等。

## 创建用户<a name="ZH-CN_TOPIC_0000002511346353"></a>

为了减少手工操作，宿主机上可不新创建用户，只需要保证没有其他用户占用UID为9000的情况即可。启动用户为hwMindX的组件（可查阅[表1](#table125971501113)），提供以下两种方式，用户可以根据实际情况选择。

- 创建用户：用户可执行以下命令创建hwMindX用户，也可以创建自定义用户，需将以下命令中的用户名和UID替换为实际值，同时修改对应组件的Dockerfile中`useradd`命令的UID，使其与实际值一致。

   - <a name="li1069651515405"></a>Ubuntu操作系统

     ```shell
     useradd -d /home/hwMindX -u 9000 -m -s /usr/sbin/nologin hwMindX
     usermod -a -G HwHiAiUser hwMindX
     ```

   - <a name="li19202165424015"></a>CentOS操作系统

     ```shell
     useradd -d /home/hwMindX -u 9000 -m -s /sbin/nologin hwMindX
     usermod -a -G HwHiAiUser hwMindX
     ```

- 使用环境中已有用户：需执行 <code>usermod -a -G HwHiAiUser <i>{your_username}</i></code>，并修改对应组件的Dockerfile和YAML文件：openEuler版需将Dockerfile里`groupadd`命令中的GID与`useradd`命令中的UID分别替换为已有用户的实际GID和UID（如`groupadd -g 9000 hwMindX`与`useradd -u 9000 -g hwMindX`需同步修改）；alpine版使用`adduser`命令，需将`adduser -u 9000`中的UID替换为已有用户的实际UID（busybox `adduser`会自动创建同名组，GID默认与UID一致，无需单独修改）；同时将组件YAML文件initContainer命令中的`chown 9000:9000`修改为对应的UID:GID。

>[!NOTE]
>
>- 其余操作系统创建用户：
>     - 基于Ubuntu操作系统开发的操作系统，参考[Ubuntu操作系统](#li1069651515405)。
>     - 基于CentOS操作系统开发的操作系统，参考[CentOS操作系统](#li19202165424015)。
>- HwHiAiUser是驱动或CANN软件包所需的软件运行用户。
>- 执行**getent passwd**命令，查看所有物理机（存储节点、管理节点、计算节点）和容器内，HwHiAiUser的UID和GID是否一致，且都为1000。如果被占用可能会导致服务不可用，可以参见[用户UID或GID被占用](https://gitcode.com/Ascend/mind-cluster/issues/337)章节进行处理。
>- 如果不在宿主机上创建用户，Dockerfile会默认在容器内创建UID为9000的用户，容器内进程以该UID运行并映射到宿主机，需确保宿主机上该UID未被其他用户占用。
>- 针对容器启动用户为hwMindX的组件，主容器（业务容器）及Pod级securityContext中的`runAsUser`、`runAsGroup`、`fsGroup`等字段，请确保已将其值修改为实际使用的UID和GID。`runAsUser`需指定为实际使用的UID，`runAsGroup`、`fsGroup`需指定为实际使用的GID。**initContainer中的`runAsUser: 0`（root）保持不变**，因为initContainer需要以root权限创建日志目录并执行`chown`命令；如需修改启动用户，仅需将initContainer命令中的`chown 9000:9000`修改为实际使用的UID:GID（参见上文"使用环境中已有用户"）。

**表 1**  组件用户说明

<a name="table125971501113"></a>
<table><thead align="left"><tr id="zh-cn_topic_0299839362_row86431704617"><th class="cellrowborder" valign="top" width="20.962096209620963%" id="mcps1.2.4.1.1"><p id="zh-cn_topic_0299839362_p464201754614"><a name="zh-cn_topic_0299839362_p464201754614"></a><a name="zh-cn_topic_0299839362_p464201754614"></a>组件</p>
</th>
<th class="cellrowborder" valign="top" width="34.13341334133413%" id="mcps1.2.4.1.2"><p id="zh-cn_topic_0299839362_p11647172468"><a name="zh-cn_topic_0299839362_p11647172468"></a><a name="zh-cn_topic_0299839362_p11647172468"></a>启动用户</p>
</th>
<th class="cellrowborder" valign="top" width="44.90449044904491%" id="mcps1.2.4.1.3"><p id="zh-cn_topic_0299839362_p56451734620"><a name="zh-cn_topic_0299839362_p56451734620"></a><a name="zh-cn_topic_0299839362_p56451734620"></a>是否使用特权容器</p>
</th>
</tr>
</thead>
<tbody><tr id="zh-cn_topic_0299839362_row3641172465"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="p671453716107"><a name="p671453716107"></a><a name="p671453716107"></a><span id="ph14925450192719"><a name="ph14925450192719"></a><a name="ph14925450192719"></a>NPU Exporter</span></p>
</td>
<td class="cellrowborder" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><a name="ul124012695512"></a><a name="ul124012695512"></a><ul id="ul124012695512"><li>二进制运行：hwMindX</li><li>容器运行：root</li></ul>
</td>
<td class="cellrowborder" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><a name="ul8401830195518"></a><a name="ul8401830195518"></a><ul id="ul8401830195518"><li>二进制运行：不涉及。</li><li>容器运行：需要使用特权容器，建议用户使用二进制运行。</li></ul>
</td>
</tr>
<tr id="row_dpu_exporter_user"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="p_dpu_exporter_user"><span id="span_dpu_exporter_user">DPU Exporter</span></p>
</td>
<td class="cellrowborder" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><ul id="ul_dpu_exporter_user"><li>二进制运行：hwMindX</li><li>容器运行：root</li></ul>
</td>
<td class="cellrowborder" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><ul id="ul_dpu_exporter_priv"><li>二进制运行：不涉及。</li><li>容器运行：需要使用特权容器，建议用户使用二进制运行。</li></ul>
</td>
</tr>
<tr id="zh-cn_topic_0299839362_row1064121764612"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0299839362_p16641317134612"><a name="zh-cn_topic_0299839362_p16641317134612"></a><a name="zh-cn_topic_0299839362_p16641317134612"></a><span id="ph522114212719"><a name="ph522114212719"></a><a name="ph522114212719"></a>Ascend Device Plugin</span></p>
</td>
<td class="cellrowborder" rowspan="4" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><p id="p53735269103"><a name="p53735269103"></a><a name="p53735269103"></a>root</p>
</td>
<td class="cellrowborder" rowspan="4" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><p id="p29286561106"><a name="p29286561106"></a><a name="p29286561106"></a>需要使用特权容器。</p>
</td>
</tr>
<tr id="row10935147171519"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="p1935947181513"><a name="p1935947181513"></a><a name="p1935947181513"></a><span id="ph5551115391513"><a name="ph5551115391513"></a><a name="ph5551115391513"></a>NodeD</span></p>
</td>
</tr>
<tr id="row2597060117201"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="p1597060117201"><a name="p1597060117201"></a><a name="p1597060117201"></a><span id="ph2597060117201"><a name="ph2597060117201"></a><a name="ph2597060117201"></a>K8s RDMA Shared Dev Plugin</span></p>
</td>
</tr>
<tr id="row3597060117201"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="p3597060117201"><a name="p3597060117201"></a><a name="p3597060117201"></a><span id="ph3597060117201"><a name="ph3597060117201"></a><a name="ph3597060117201"></a>Ascend Dynamic Resource Allocation</span></p>
</td>
</tr>
<tr id="zh-cn_topic_0299839362_row664817164615"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="zh-cn_topic_0299839362_p0649177466"><a name="zh-cn_topic_0299839362_p0649177466"></a><a name="zh-cn_topic_0299839362_p0649177466"></a><span id="ph175881448132716"><a name="ph175881448132716"></a><a name="ph175881448132716"></a>Volcano</span></p>
</td>
<td class="cellrowborder" rowspan="3" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><p id="p153424813128"><a name="p153424813128"></a><a name="p153424813128"></a>hwMindX</p>
</td>
<td class="cellrowborder" rowspan="3" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><p id="p17327314131212"><a name="p17327314131212"></a><a name="p17327314131212"></a>不涉及。</p>
</td>
</tr>
<tr id="row24141825191817"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="p1941515259187"><a name="p1941515259187"></a><a name="p1941515259187"></a><span id="ph16899408574"><a name="ph16899408574"></a><a name="ph16899408574"></a>ClusterD</span></p>
</td>
</tr>
<tr id="row1674814434406"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="p97491434407"><a name="p97491434407"></a><a name="p97491434407"></a><span id="ph1566531814589"><a name="ph1566531814589"></a><a name="ph1566531814589"></a>Ascend Operator</span></p>
</td>
</tr>
<tr id="row6784854202610"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="p11621711181811"><a name="p11621711181811"></a><a name="p11621711181811"></a><span id="ph1790811553279"><a name="ph1790811553279"></a><a name="ph1790811553279"></a>TaskD</span></p>
</td>
<td class="cellrowborder" rowspan="1" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><p id="p161622011121819"><a name="p161622011121819"></a><a name="p161622011121819"></a>由用户自行决定，建议使用非root用户。</p>
</td>
<td class="cellrowborder" rowspan="1" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><p id="p1916271131815"><a name="p1916271131815"></a><a name="p1916271131815"></a>由用户自行决定，建议不使用特权容器。</p>
</td>
</tr>
<tr id="row3502131311115"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="p175021513201117"><a name="p175021513201117"></a><a name="p175021513201117"></a><span id="ph16988102112717"><a name="ph16988102112717"></a><a name="ph16988102112717"></a>Container Manager</span></p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><p id="p1450212134110"><a name="p1450212134110"></a><a name="p1450212134110"></a>root</p>
</td>
<td class="cellrowborder" rowspan="2" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><p id="p6502191318116"><a name="p6502191318116"></a><a name="p6502191318116"></a>不涉及。</p>
</td>
</tr>
<tr id="row1674814434406"><td class="cellrowborder" valign="top" headers="mcps1.2.4.1.1 "><p id="p97491434407"><a name="p97491434407"></a><a name="p97491434407"></a><span id="ph1566531814589"><a name="ph1566531814589"></a><a name="ph1566531814589"></a>Infer Operator</span></p>
</td>
</tr>
<tr id="row_agent_core"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="p_agent_core"><a name="p_agent_core"></a><a name="p_agent_core"></a><span id="span_agent_core"><a name="span_agent_core"></a><a name="span_agent_core"></a>Agent Core</span></p>
</td>
<td class="cellrowborder" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><p id="p_agent_core_user"><a name="p_agent_core_user"></a><a name="p_agent_core_user"></a>hwMindX</p>
</td>
<td class="cellrowborder" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><p id="p_agent_core_priv"><a name="p_agent_core_priv"></a><a name="p_agent_core_priv"></a>不涉及。</p>
</td>
</tr>
<tr id="row_node_collector"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="p_node_collector"><a name="p_node_collector"></a><a name="p_node_collector"></a><span id="span_node_collector"><a name="span_node_collector"></a><a name="span_node_collector"></a>Node Collector</span></p>
</td>
<td class="cellrowborder" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><p id="p_node_collector_user"><a name="p_node_collector_user"></a><a name="p_node_collector_user"></a>root</p>
</td>
<td class="cellrowborder" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><p id="p_node_collector_priv"><a name="p_node_collector_priv"></a><a name="p_node_collector_priv"></a>需要使用特权容器。</p>
</td>
</tr>
<tr id="row_kubectl_plugin"><td class="cellrowborder" valign="top" width="20.962096209620963%" headers="mcps1.2.4.1.1 "><p id="p_kubectl_plugin"><a name="p_kubectl_plugin"></a><a name="p_kubectl_plugin"></a><span id="span_kubectl_plugin"><a name="span_kubectl_plugin"></a><a name="span_kubectl_plugin"></a>Kubectl Plugin</span></p>
</td>
<td class="cellrowborder" valign="top" width="34.13341334133413%" headers="mcps1.2.4.1.2 "><p id="p_kubectl_plugin_user"><a name="p_kubectl_plugin_user"></a><a name="p_kubectl_plugin_user"></a>由用户自行决定。</p>
</td>
<td class="cellrowborder" valign="top" width="44.90449044904491%" headers="mcps1.2.4.1.3 "><p id="p_kubectl_plugin_priv"><a name="p_kubectl_plugin_priv"></a><a name="p_kubectl_plugin_priv"></a>不涉及。</p>
</td>
</tr>
</tbody>
</table>

## （可选）创建日志目录<a name="ZH-CN_TOPIC_0000002511346417"></a>

TaskD之外的其他组件安装可跳过本章节。

在对应节点创建组件日志父目录和各组件的日志目录，并设置目录对应属主和权限。

**操作步骤<a name="section124928122416"></a>**

1. 执行以下命令，按照[表1 集群调度组件日志路径列表](#table957112617314)，在各节点创建组件日志父目录。

    ```shell
    mkdir -m 755 /var/log/mindx-dl
    chown root:root /var/log/mindx-dl
    ```

2. 根据所使用组件的具体情况，创建相应的日志目录。用户名需使用[创建用户](#ZH-CN_TOPIC_0000002511346353)步骤所创建出来的用户，此处以hwMindX用户为例，请根据实际情况将以下命令中的hwMindX替换为实际使用的用户名。若宿主机上未创建用户，`chown`命令中需使用数字UID替代用户名，例如`chown 9000:9000 /var/log/mindx-dl/clusterd`。对于已安装的组件修改启动用户时，需使用`chown -R`递归修改日志目录属主，否则目录下已有的日志文件仍属于原用户，可能导致新用户无法读取。

    **表 1** 集群调度组件日志路径列表

    <a name="table957112617314"></a>
    <table><thead align="left"><tr id="row2057210616310"><th class="cellrowborder" valign="top" width="21.93%" id="mcps1.2.5.1.1"><p id="p10572761231"><a name="p10572761231"></a><a name="p10572761231"></a>组件</p>
    </th>
    <th class="cellrowborder" valign="top" width="41.91%" id="mcps1.2.5.1.2"><p id="p11572156430"><a name="p11572156430"></a><a name="p11572156430"></a>创建日志目录命令</p>
    </th>
    <th class="cellrowborder" valign="top" width="17.05%" id="mcps1.2.5.1.3"><p id="p25721364319"><a name="p25721364319"></a><a name="p25721364319"></a>日志路径创建节点</p>
    </th>
    <th class="cellrowborder" valign="top" width="19.11%" id="mcps1.2.5.1.4"><p id="p16572661320"><a name="p16572661320"></a><a name="p16572661320"></a>说明</p>
    </th>
    </tr>
    </thead>
    <tbody><tr id="row457296131"><td class="cellrowborder" valign="top" width="21.93%" headers="mcps1.2.5.1.1 "><p id="p1572469315"><a name="p1572469315"></a><a name="p1572469315"></a><span id="ph9572196532"><a name="ph9572196532"></a><a name="ph9572196532"></a>Ascend Device Plugin</span></p>
    </td>
    <td class="cellrowborder" valign="top" width="41.91%" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen1657216638"><a name="screen1657216638"></a><a name="screen1657216638"></a>mkdir -m 750 /var/log/mindx-dl/devicePlugin
   chown root:root /var/log/mindx-dl/devicePlugin</pre>
    </td>
    <td class="cellrowborder" rowspan="7" valign="top" width="17.05%" headers="mcps1.2.5.1.3 "><p id="p11572661536"><a name="p11572661536"></a><a name="p11572661536"></a>计算节点</p>
    </td>
    <td class="cellrowborder" rowspan="6" valign="top" width="19.11%" headers="mcps1.2.5.1.4 "><p id="p557592110325"><a name="p557592110325"></a><a name="p557592110325"></a>-</p>
    </td>
    </tr>
    <tr id="row95721761536"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p125721269315"><a name="p125721269315"></a><a name="p125721269315"></a><span id="ph14572161034"><a name="ph14572161034"></a><a name="ph14572161034"></a>NPU Exporter</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen457213611313"><a name="screen457213611313"></a><a name="screen457213611313"></a>mkdir -m 750 /var/log/mindx-dl/npu-exporter
   chown root:root /var/log/mindx-dl/npu-exporter</pre>
    </td>
    </tr>
    <tr id="row_dpu_exporter_log"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p_dpu_exporter_log"><span id="ph_dpu_exporter_log">DPU Exporter</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen_dpu_exporter_log">mkdir -m 750 /var/log/mindx-dl/dpu-exporter
   chown root:root /var/log/mindx-dl/dpu-exporter</pre>
    </td>
    </tr>
    <tr id="row105739620318"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p195731868318"><a name="p195731868318"></a><a name="p195731868318"></a><span id="ph11573862310"><a name="ph11573862310"></a><a name="ph11573862310"></a>NodeD</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen1957396735"><a name="screen1957396735"></a><a name="screen1957396735"></a>mkdir -m 750 /var/log/mindx-dl/noded
   chown root:root /var/log/mindx-dl/noded</pre>
    </td>
    </tr>
    <tr id="row2597060117202"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p1597060117202"><a name="p1597060117202"></a><a name="p1597060117202"></a><span id="ph2597060117202"><a name="ph2597060117202"></a><a name="ph2597060117202"></a>K8s RDMA Shared Dev Plugin</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen2597060117202"><a name="screen2597060117202"></a><a name="screen2597060117202"></a>mkdir -m 750 /var/log/mindx-dl/k8s-rdma-shared-dp
   chown root:root /var/log/mindx-dl/k8s-rdma-shared-dp</pre>
    </td>
    </tr>
    <tr id="row3597060117202"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p3597060117202"><a name="p3597060117202"></a><a name="p3597060117202"></a><span id="ph3597060117202"><a name="ph3597060117202"></a><a name="ph3597060117202"></a>Ascend Dynamic Resource Allocation</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen3597060117202"><a name="screen3597060117202"></a><a name="screen3597060117202"></a>mkdir -m 750 /var/log/mindx-dl/ascend-dra
   chown root:root /var/log/mindx-dl/ascend-dra</pre>
    </td>
    </tr>
    <tr id="row189638410329"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p7963164113217"><a name="p7963164113217"></a><a name="p7963164113217"></a><span id="ph11742444163719"><a name="ph11742444163719"></a><a name="ph11742444163719"></a>TaskD</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen929012103313"><a name="screen929012103313"></a><a name="screen929012103313"></a>mkdir  -m 750  <em id="i15660102313617"><a name="i15660102313617"></a><a name="i15660102313617"></a>训练脚本目录</em>/taskd_log
   chown <em id="i4956143053617"><a name="i4956143053617"></a><a name="i4956143053617"></a>由用户自行定义</em> <em id="i6187123720366"><a name="i6187123720366"></a><a name="i6187123720366"></a>训练脚本目录</em>/taskd_log </pre>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><a name="ul9461980353"></a><a name="ul9461980353"></a><ul id="ul9461980353"><li>目录属主由用户自定义。注意：安装TaskD的用户属组、调用TaskD的运行用户属组请保持一致。</li><li><span id="ph1524182517352"><a name="ph1524182517352"></a><a name="ph1524182517352"></a>TaskD</span>在运行过程中可以自动创建对应日志目录，日志目录前缀一般为任务YAML中执行<strong id="b5881131073711"><a name="b5881131073711"></a><a name="b5881131073711"></a>bash命令</strong>或拉起训练时所在目录。</li></ul>
    </td>
    </tr>
    <tr id="row65749616319"><td class="cellrowborder" valign="top" width="21.93%" headers="mcps1.2.5.1.1 "><p id="p8574136838"><a name="p8574136838"></a><a name="p8574136838"></a><span id="ph13574365316"><a name="ph13574365316"></a><a name="ph13574365316"></a>Ascend Operator</span></p>
    </td>
    <td class="cellrowborder" valign="top" width="41.91%" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen05746613313"><a name="screen05746613313"></a><a name="screen05746613313"></a>mkdir -m 750 /var/log/mindx-dl/ascend-operator
   chown hwMindX:hwMindX /var/log/mindx-dl/ascend-operator</pre>
    </td>
    <td class="cellrowborder" rowspan="5" valign="top" width="17.05%" headers="mcps1.2.5.1.3 "><p id="p65611868135"><a name="p65611868135"></a><a name="p65611868135"></a>管理节点</p>
    </td>
    <td class="cellrowborder" rowspan="5" valign="top" width="19.11%" headers="mcps1.2.5.1.4 "><p id="p11355115061313"><a name="p11355115061313"></a><a name="p11355115061313"></a>-</p>
    </td>
    </tr>
    <tr id="row45741461130"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p18574466314"><a name="p18574466314"></a><a name="p18574466314"></a><span id="ph13574176736"><a name="ph13574176736"></a><a name="ph13574176736"></a>Infer Operator</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen1574064313"><a name="screen1574064313"></a><a name="screen1574064313"></a>mkdir -m 750 /var/log/mindx-dl/infer-operator
   chown root:root /var/log/mindx-dl/infer-operator</pre>
    </td>
    </tr>
    <tr id="row68981954111810"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p28991454191811"><a name="p28991454191811"></a><a name="p28991454191811"></a><span id="ph16899408574"><a name="ph16899408574"></a><a name="ph16899408574"></a>ClusterD</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen161652618196"><a name="screen161652618196"></a><a name="screen161652618196"></a>mkdir -m 750 /var/log/mindx-dl/clusterd
   chown hwMindX:hwMindX /var/log/mindx-dl/clusterd</pre>
    </td>
    </tr>
    <tr id="row957413616315"><td class="cellrowborder" rowspan="2" valign="top" headers="mcps1.2.5.1.1 "><p id="p1657414618311"><a name="p1657414618311"></a><a name="p1657414618311"></a><span id="ph185741164311"><a name="ph185741164311"></a><a name="ph185741164311"></a>Volcano</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen145741661036"><a name="screen145741661036"></a><a name="screen145741661036"></a>mkdir -m 750 /var/log/mindx-dl/volcano-controller
   chown hwMindX:hwMindX /var/log/mindx-dl/volcano-controller</pre>
    </td>
    </tr>
    <tr id="row18574568314"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><pre class="screen" id="screen1257416635"><a name="screen1257416635"></a><a name="screen1257416635"></a>mkdir -m 750 /var/log/mindx-dl/volcano-scheduler
   chown hwMindX:hwMindX /var/log/mindx-dl/volcano-scheduler</pre>
    </td>
    </tr>
    <tr id="row14307175681213"><td class="cellrowborder" valign="top" width="21.93%" headers="mcps1.2.5.1.1 "><p id="p1030717560124"><a name="p1030717560124"></a><a name="p1030717560124"></a><span id="ph172417011305"><a name="ph172417011305"></a><a name="ph172417011305"></a>Container Manager</span></p>
    </td>
    <td class="cellrowborder" valign="top" width="41.91%" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen44681417291"><a name="screen44681417291"></a><a name="screen44681417291"></a>mkdir -m 750 /var/log/mindx-dl/container-manager
   chown root:root /var/log/mindx-dl/container-manager</pre>
    </td>
    <td class="cellrowborder" valign="top" width="17.05%" headers="mcps1.2.5.1.3 "><p id="p53074565125"><a name="p53074565125"></a><a name="p53074565125"></a>需要使用容器恢复特性的节点</p>
    </td>
    <td class="cellrowborder" valign="top" width="19.11%" headers="mcps1.2.5.1.4 "><p id="p1518124119135"><a name="p1518124119135"></a><a name="p1518124119135"></a>-</p>
    </td>
    </tr>
    <tr id="row15240277142119"><td class="cellrowborder" valign="top" width="21.93%" headers="mcps1.2.5.1.1 "><p id="p142813122113"><a name="p142813122113"></a><a name="p142813122113"></a><span id="ph19341812117"><a name="ph19341812117"></a><a name="ph19341812117"></a>Agent Core</span></p>
    </td>
    <td class="cellrowborder" valign="top" width="41.91%" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen14281121213"><a name="screen14281121213"></a><a name="screen14281121213"></a>mkdir -m 750 /var/log/mindx-dl/agent-core
   chown hwMindX:hwMindX /var/log/mindx-dl/agent-core
   mkdir -m 750 -p /user/clusterops/agent-core
   chown hwMindX:hwMindX /user/clusterops/agent-core</pre>
    </td>
    <td class="cellrowborder" valign="top" width="17.05%" headers="mcps1.2.5.1.3 "><p id="p121012411212"><a name="p121012411212"></a><a name="p121012411212"></a>管理节点</p>
    </td>
    <td class="cellrowborder" valign="top" width="19.11%" headers="mcps1.2.5.1.4 "><p id="p828125121211"><a name="p828125121211"></a><a name="p828125121211"></a>/user/clusterops/agent-core目录用于存放采集日志、诊断产物和结果缓存。</p>
    </td>
    </tr>
    <tr id="row94125171218"><td class="cellrowborder" valign="top" width="21.93%" headers="mcps1.2.5.1.1 "><p id="p4121114121211"><a name="p4121114121211"></a><a name="p4121114121211"></a><span id="ph5121101211214"><a name="ph5121101211214"></a><a name="ph5121101211214"></a>Node Collector</span></p>
    </td>
    <td class="cellrowborder" valign="top" width="41.91%" headers="mcps1.2.5.1.2 "><pre class="screen" id="screen812141221219"><a name="screen812141221219"></a><a name="screen812141221219"></a>mkdir -m 750 /var/log/mindx-dl/node-collector
   chown root:root /var/log/mindx-dl/node-collector
   mkdir -m 750 -p /user/clusterops/node-collector
   chown root:root /user/clusterops/node-collector</pre>
    </td>
    <td class="cellrowborder" valign="top" width="17.05%" headers="mcps1.2.5.1.3 "><p id="p5121412101214"><a name="p5121412101214"></a><a name="p5121412101214"></a>计算节点</p>
    </td>
    <td class="cellrowborder" valign="top" width="19.11%" headers="mcps1.2.5.1.4 "><p id="p1412122121119"><a name="p1412122121119"></a><a name="p1412122121119"></a>/user/clusterops/node-collector目录用于存放日志采集和清洗产物。</p>
    </td>
    </tr>
    </tbody>
    </table>

## 创建节点标签<a name="ZH-CN_TOPIC_0000002511426279"></a>

K8s集群中，如果将包含昇腾AI处理器的节点作为K8s的管理节点，此时该节点既是管理节点又是计算节点，除了需要管理节点对应的标签外，还需要根据节点的昇腾AI处理器类型，打上计算节点的相关标签。生产环境中，管理节点一般为通用服务器，不包含昇腾AI处理器。

**操作步骤<a name="section847765415564"></a>**

1. 在任意节点执行以下命令，查询节点名称。

    ```shell
    kubectl get node
    ```

    回显示例如下：

    ```output
    NAME       STATUS   ROLES           AGE   VERSION
    ubuntu     Ready    worker          23h   v1.17.3
    ```

2. 按照[表1](#table202738181704)的标签信息，为对应节点打标签，方便集群调度组件在各种不同形态的工作节点之间进行调度。为节点打标签的命令参考如下。

    ```shell
    kubectl label nodes 主机名称 标签
    ```

    以主机名称“ubuntu”，标签“masterselector=dls-master-node”为例，命令参考如下。

    ```shell
    kubectl label nodes ubuntu masterselector=dls-master-node
    ```

    回显示例如下，表示操作成功。

    ```output
    node/ubuntu labeled
    ```

    >[!NOTE]
    >- [表1](#table202738181704)中各节点标签的详细说明请参见[K8s原生对象说明](../../../06_api/12_k8s.md)章节。
    >- 请按[表1](#table202738181704)，根据节点类型，配置所列出的所有标签。

    **表 1**  节点对应的标签信息

    <a name="table202738181704"></a>
    <table><thead align="left"><tr id="row627331819017"><th class="cellrowborder" valign="top" width="40%" id="mcps1.2.3.1.1"><p id="p19273918201"><a name="p19273918201"></a><a name="p19273918201"></a>节点类型</p>
    </th>
    <th class="cellrowborder" valign="top" width="60%" id="mcps1.2.3.1.2"><p id="p19273118301"><a name="p19273118301"></a><a name="p19273118301"></a>标签</p>
    </th>
    </tr>
    </thead>
    <tbody><tr id="row227451815011"><td class="cellrowborder" valign="top" width="40%" headers="mcps1.2.3.1.1 "><p id="p142747189017"><a name="p142747189017"></a><a name="p142747189017"></a>管理节点</p>
    </td>
    <td class="cellrowborder" valign="top" width="60%" headers="mcps1.2.3.1.2 "><p id="p1227417181004"><a name="p1227417181004"></a><a name="p1227417181004"></a>masterselector=dls-master-node</p>
    </td>
    </tr>
    <tr id="row127412189015"><td class="cellrowborder" valign="top" width="40%" headers="mcps1.2.3.1.1 "><p id="p14274118905"><a name="p14274118905"></a><a name="p14274118905"></a>计算节点</p>
    </td>
    <td class="cellrowborder" valign="top" width="60%" headers="mcps1.2.3.1.2 "><a name="ul727421813014"></a><a name="ul727421813014"></a><ul id="ul727421813014"><li>node-role.kubernetes.io/worker=worker</li><li>workerselector=dls-worker-node</li><li>servertype=soc（可选，仅Atlas 200I SoC A1核心板需要打该标签）</li></ul>
    </td>
    </tr>
    </tbody>
    </table>

## 创建命名空间<a name="ZH-CN_TOPIC_0000002479226384"></a>

- 集群调度的NodeD、ClusterD、Infer Operator、Ascend Operator、Agent Core、Node Collector组件会运行在K8s的mindx-dl命名空间下，请在K8s的管理节点执行如下命令，创建对应的命名空间。

    ```shell
    kubectl create ns mindx-dl
    ```

- MindCluster上报超节点信息、pingmesh配置信息、公共故障信息需手动创建名为cluster-system命名空间。请在K8s的管理节点执行如下命令。

    ```shell
    kubectl create ns cluster-system
    ```

- NPU Exporter的命名空间为npu-exporter；DPU Exporter的命名空间为dpu-exporter；Volcano的命名空间为volcano-system；Ascend Device Plugin、K8s RDMA Shared Dev Plugin和Ascend Dynamic Resource Allocation的命名空间为kube-system，上述组件的命名空间由系统创建，用户无需再次创建。

## 准备镜像<a name="ZH-CN_TOPIC_0000002479226488"></a>

用户可通过以下两种方式准备镜像。

- （推荐）[制作镜像](#section106851195114)。本章节以Ascend Operator为例，介绍了制作集群调度组件容器部署时所需镜像的操作步骤。软件包中的Dockerfile仅作为参考，用户可基于本示例制作定制化镜像。

- [从昇腾镜像仓库拉取镜像](#section133861705416)。用户可以从镜像仓库获取制作好的集群调度各组件的镜像。

>[!NOTE]
>
>- Agent Core和Node Collector共用同一个镜像ascend-clusterops-agent，镜像内同时包含两个组件，通过SERVICE环境变量区分启动角色。
>- 拉取或者制作镜像完成后，请及时进行安全加固，如修复基础镜像的漏洞、安装第三方依赖导致的漏洞等。
>- 在K8s所使用的容器运行时中导入镜像。如K8s 1.24以上版本默认使用Containerd作为容器运行时，拉取或者制作完镜像后需要将镜像导入到Containerd中。
>- NPU Exporter和Ascend Device Plugin的运行用户为root，在对应的Dockerfile中配置了LD\_LIBRARY\_PATH环境变量，其中的值包含了驱动库的相关路径。组件运行时会使用到其中的文件，建议驱动安装时指定的运行用户为root，避免用户不一致带来的提权风险。
>- 启动用户为hwMindX的组件，若在[创建用户](#ZH-CN_TOPIC_0000002511346353)时使用了自定义用户或已有用户，需在制作镜像前修改对应组件Dockerfile中`useradd`命令的UID，使其与宿主机上的用户UID一致。

**制作镜像<a name="section106851195114"></a>**

1. 在[获取软件包](./00_obtaining_software_packages.md)章节，获取需要安装的集群调度组件软件包。
2. 将软件包解压后，上传到制作镜像服务器的任意目录。以Ascend Operator为例，放到“/home/ascend-operator”目录，目录结构如下。

    ```text
    total 41388
    drwxr-xr-x 2 root root     4096 Aug 26 20:20 ./
    drwxr-xr-x 6 root root     4096 Aug 26 20:20 ../
    -r-------- 1 root root 41992192 Aug 26 02:02 agreement.txt
    -r-x------ 1 root root 41992192 Aug 26 02:02 ascend-operator*
    -r-------- 1 root root   372291 Aug 26 02:02 ascend-operator-v{version}.yaml
    -r-------- 1 root root      482 Aug 26 02:02 Dockerfile
    -r-------- 1 root root     1024 Aug 26 02:02 Dockerfile.openeuler
    ```

    >[!NOTE]
    >NPU Exporter和Ascend Device Plugin若以镜像方式部署在Atlas 200I SoC A1核心板上，需要进行如下操作。
    >1. 在制作镜像时检查宿主机HwHiAiUser、HwDmUser、HwBaseUser用户的UID和GID，并记录该GID和UID的取值。
    >2. 查看在Dockerfile-310P-1usoc中创建HwHiAiUser、HwDmUser、HwBaseUser用户时指定的GID和UID是否与宿主机的一致。如果一致则不做修改；如果不一致，请手动修改Dockerfile-310P-1usoc文件使其保持一致，同时需要保证每台宿主机上HwHiAiUser、HwDmUser、HwBaseUser用户的GID和UID的取值一致。

3. 检查制作集群调度组件镜像的节点是否存在如下基础镜像。

    - 如果需要以Ubuntu镜像为基础镜像进行构建，则需要检查Ubuntu镜像是否存在。执行**docker images | grep ubuntu**命令检查Ubuntu镜像，ARM架构和x86\_64架构镜像大小有差异。

        ```output
        ubuntu              22.04               6526a1858e5d        2 years ago         64.2MB
        ```

    - 如果需要以openEuler镜像为基础镜像进行构建，则需要检查openEuler镜像是否存在。执行**docker images | grep openeuler**命令检查openEuler镜像，ARM架构和x86\_64架构镜像大小有差异。

       ```output
       openeuler/openeuler              24.03-lts               2fc1d956e7ed        2 years ago         205MB
       ```

    - 如果需要安装Volcano，则需要检查alpine镜像是否存在。执行**docker images | grep alpine**命令检查，回显示例如下，ARM架构和x86\_64架构镜像大小有差异。

        ```output
        alpine            latest              a24bb4013296        2 years ago         5.57MB
        ```

    - 如果需要安装Agent Core和Node Collector，则需要检查Python镜像是否存在。Agent Core和Node Collector共用同一个镜像ascend-clusterops-agent，该镜像以python:3.13-slim为基础镜像构建。执行 **docker images | grep python** 命令检查Python镜像是否存在。

        ```output
        python            3.13-slim           1f9d5b4f2b5a        2 years ago         123MB
        ```

    若上述基础镜像不存在，使用[表1](#table17241135718196)中相关命令拉取基础镜像（拉取镜像需要服务器能访问互联网）。

    **表 1**  获取基础镜像命令

    <a name="table17241135718196"></a>
    <table><thead align="left"><tr><th class="cellrowborder" valign="top" width="20%"><p>基础镜像</p>
    </th>
    <th class="cellrowborder" valign="top" width="60%"><p>拉取镜像命令</p>
    </th>
    <th class="cellrowborder" valign="top" width="20%"><p>说明</p>
    </th>
    </tr>
    </thead>
    <tbody><tr><td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.1"><p>ubuntu:22.04</p>
    </td>
    <td class="cellrowborder" valign="top" width="60%" headers="mcps1.2.4.1.2 "><pre class="screen">docker pull ubuntu:22.04</pre>
    </td>
    <td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.3 "><p>拉取时自动识别系统架构。</p>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.1"><p>openeuler/openeuler:24.03-lts</p>
    </td>
    <td class="cellrowborder" valign="top" width="60%" headers="mcps1.2.4.1.2 "><pre class="screen">docker pull openeuler/openeuler:24.03-lts</pre>
    </td>
    <td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.3 "><p>拉取时自动识别系统架构。</p>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.1"><p>alpine:latest</p>
    </td>
    <td class="cellrowborder" valign="top" width="60%" headers="mcps1.2.4.1.2 "><ul><li>x86_64架构<pre class="screen">docker pull alpine:latest</pre></li><li>ARM架构<pre class="screen">docker pull arm64v8/alpine:latest
   docker tag arm64v8/alpine:latest alpine:latest</pre></li></ul>
    </td>
    <td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.3 "><p>-</p>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.1"><p>python:3.13-slim</p>
    </td>
    <td class="cellrowborder" valign="top" width="60%" headers="mcps1.2.4.1.2 "><pre class="screen">docker pull python:3.13-slim</pre>
    </td>
    <td class="cellrowborder" valign="top" width="20%" headers="mcps1.2.4.1.3 "><p>Agent Core和Node Collector共用镜像的基础镜像，拉取时自动识别系统架构。</p>
    </td>
    </tr>
    </tbody>
    </table>

4. 进入组件解压目录，执行**docker build**命令制作镜像，命令参考如下[表2](#table998719467243)。

    **表 2**  各组件镜像制作命令

    <a name="table998719467243"></a>
    <table><thead align="left"><tr id="row4988174618246"><th class="cellrowborder" valign="top" width="12.941294129412938%" id="mcps1.2.5.1.1"><p id="p14926203952810"><a name="p14926203952810"></a><a name="p14926203952810"></a>节点产品类型</p>
    </th>
    <th class="cellrowborder" valign="top" width="13.081308130813083%" id="mcps1.2.5.1.2"><p id="p09883468245"><a name="p09883468245"></a><a name="p09883468245"></a>组件名称</p>
    </th>
    <th class="cellrowborder" valign="top" width="54.76547654765477%" id="mcps1.2.5.1.3"><p id="p998884619247"><a name="p998884619247"></a><a name="p998884619247"></a>镜像制作命令</p>
    </th>
    <th class="cellrowborder" valign="top" width="19.21192119211921%" id="mcps1.2.5.1.4"><p id="p438416952520"><a name="p438416952520"></a><a name="p438416952520"></a>说明</p>
    </th>
    </tr>
    </thead>
    <tbody><tr id="row2098819467246"><td class="cellrowborder" valign="top" width="12.941294129412938%" headers="mcps1.2.5.1.1 "><p id="p179024214293"><a name="p179024214293"></a><a name="p179024214293"></a>其他产品</p>
    </td>
    <td class="cellrowborder" rowspan="3" valign="top" width="13.081308130813083%" headers="mcps1.2.5.1.2 "><p id="p34169197258"><a name="p34169197258"></a><a name="p34169197258"></a><span id="ph36246385212"><a name="ph36246385212"></a><a name="ph36246385212"></a>Ascend Device Plugin</span></p>
    </td>
    <td class="cellrowborder" valign="top" width="54.76547654765477%" headers="mcps1.2.5.1.3 "><ul><li>基础镜像为Ubuntu的Ascend Device Plugin镜像制作命令。<pre class="screen" id="screen3237730141519"><a name="screen3237730141519"></a><a name="screen3237730141519"></a>docker build --no-cache -t ascend-k8sdeviceplugin:<em id="i02419301157"><a name="i02419301157"></a><a name="i02419301157"></a>{</em><em id="i133991029173612"><a name="i133991029173612"></a><a name="i133991029173612"></a>tag}</em> ./</pre></li><li>基础镜像为openEuler的Ascend Device Plugin镜像制作命令。<pre class="screen">docker build --no-cache -t ascend-k8sdeviceplugin:<em>{</em><em>tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    <td class="cellrowborder" rowspan="17" valign="top" width="19.21192119211921%" headers="mcps1.2.5.1.4 "><p id="p10280193431010"><a name="p10280193431010"></a><a name="p10280193431010"></a><em id="i472612293915"><a name="i472612293915"></a><a name="i472612293915"></a>{tag}</em>需要参考软件包上的版本。如：软件包上版本为<span id="ph18653133316811"><a name="ph18653133316811"></a><a name="ph18653133316811"></a>26.3.0</span>，则<em id="i1572610273910"><a name="i1572610273910"></a><a name="i1572610273910"></a>{tag}</em>为v<span id="ph205239348813"><a name="ph205239348813"></a><a name="ph205239348813"></a>26.3.0</span>。</p>
    <div class="note" id="note1217913258443"><a name="note1217913258443"></a><a name="note1217913258443"></a><span class="notetitle">[!NOTE] 说明</span><div class="notebody"><p id="p11793259444"><a name="p11793259444"></a><a name="p11793259444"></a>请确保Dockerfile-310P-1usoc中HwDmUser和HwBaseUser的<span id="ph18833164913291"><a name="ph18833164913291"></a><a name="ph18833164913291"></a>GID</span>和<span id="ph5530185193011"><a name="ph5530185193011"></a><a name="ph5530185193011"></a>UID</span>与物理机上的保持一致。</p>
    </div></div>
    <p id="p7733142881719"><a name="p7733142881719"></a><a name="p7733142881719"></a></p>
    </td>
    </tr>
    <tr id="row11961911142910"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p1519601142915"><a name="p1519601142915"></a><a name="p1519601142915"></a><span id="ph138789131469"><a name="ph138789131469"></a><a name="ph138789131469"></a>Atlas 200I SoC A1核心板</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><ul><li>基础镜像为Ubuntu的Atlas 200I SoC A1核心板上Ascend Device Plugin镜像制作命令。<pre class="screen" id="screen11251535101518"><a name="screen11251535101518"></a><a name="screen11251535101518"></a>docker build --no-cache -t<strong id="b412563510158"><a name="b412563510158"></a><a name="b412563510158"></a> </strong>ascend-k8sdeviceplugin:<em id="i14896103963618"><a name="i14896103963618"></a><a name="i14896103963618"></a>{</em><em id="i108961395368"><a name="i108961395368"></a><a name="i108961395368"></a>tag}</em> -f Dockerfile-310P-1usoc ./</pre></li><li>基础镜像为openEuler的Atlas 200I SoC A1核心板上Ascend Device Plugin镜像制作命令。<pre class="screen">docker build --no-cache -t ascend-k8sdeviceplugin:<em>{</em><em>tag}</em> -f Dockerfile-310P-1usoc.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p><a name="p1519601142916"></a><a name="p1519601142916"></a><span id="ph138789131470"><a name="ph138789131470"></a><a name="ph138789131470"></a>Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 950 SuperPoD液冷超节点</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen">docker build --no-cache -t ascend-k8sdeviceplugin:<em>{</em><em>tag}</em> --build-arg UMDK_PKG=<em>{</em><em>umdk_pkg}</em> -f Dockerfile.openeuler ./</pre><p>UMDK_PKG参数取值为UMDK软件包文件名，需要从<a href="https://mirrors.huaweicloud.com/ascend/">华为云镜像仓地址</a>的archive目录下载。当前UMDK软件包仅支持aarch64架构。</p>
    </td>
    </tr>
    <tr id="row098844612415"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p3927139182817"><a name="p3927139182817"></a><a name="p3927139182817"></a>其他产品</p>
    </td>
    <td class="cellrowborder" rowspan="3" valign="top" headers="mcps1.2.5.1.2 "><p id="p114161919102520"><a name="p114161919102520"></a><a name="p114161919102520"></a><span id="ph5113121424115"><a name="ph5113121424115"></a><a name="ph5113121424115"></a>NPU Exporter</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><ul><li>基础镜像为Ubuntu的NPU Exporter镜像制作命令。<pre class="screen" id="screen194843931520"><a name="screen194843931520"></a><a name="screen194843931520"></a>docker build --no-cache -t npu-exporter:<em id="i1233412449361"><a name="i1233412449361"></a><a name="i1233412449361"></a>{</em><em id="i16334174433615"><a name="i16334174433615"></a><a name="i16334174433615"></a>tag}</em> ./</pre></li><li>基础镜像为openEuler的NPU Exporter镜像制作命令。<pre class="screen">docker build --no-cache -t npu-exporter:<em>{</em><em>tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr id="row435991410290"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p6359161411292"><a name="p6359161411292"></a><a name="p6359161411292"></a><span id="ph1257419163460"><a name="ph1257419163460"></a><a name="ph1257419163460"></a>Atlas 200I SoC A1核心板</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><ul><li>基础镜像为Ubuntu的Atlas 200I SoC A1核心板上NPU Exporter镜像制作命令。<pre class="screen" id="screen18159134401518"><a name="screen18159134401518"></a><a name="screen18159134401518"></a>docker build --no-cache -t<strong id="b416024416154"><a name="b416024416154"></a><a name="b416024416154"></a> </strong>npu-exporter:<em id="i1316184923612"><a name="i1316184923612"></a><a name="i1316184923612"></a>{</em><em id="i21616493369"><a name="i21616493369"></a><a name="i21616493369"></a>tag}</em> -f Dockerfile-310P-1usoc ./</pre></li><li>基础镜像为openEuler的Atlas 200I SoC A1核心板上NPU Exporter镜像制作命令。<pre class="screen">docker build --no-cache -t npu-exporter:<em>{</em><em>tag}</em> -f Dockerfile-310P-1usoc.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p><a name="p1519601142917"></a><a name="p1519601142917"></a><span id="ph138789131471"><a name="ph138789131471"></a><a name="ph138789131471"></a>Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 950 SuperPoD液冷超节点</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen">docker build --no-cache -t npu-exporter:<em>{</em><em>tag}</em> --build-arg UMDK_PKG=<em>{</em><em>umdk_pkg}</em> -f Dockerfile.openeuler ./</pre><p>UMDK_PKG参数取值为UMDK软件包文件名，需要从<a href="https://mirrors.huaweicloud.com/ascend/">华为云镜像仓地址</a>的archive目录下载。当前UMDK软件包仅支持aarch64架构。</p>
    </td>
    </tr>
    <tr id="row098844612416"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p3927139182818"><a name="p3927139182818"></a><a name="p3927139182818"></a>其他产品</p>
    </td>
    <td class="cellrowborder" rowspan="2" valign="top" headers="mcps1.2.5.1.2 "><p id="p114161919102521"><a name="p114161919102521"></a><a name="p114161919102521"></a><span id="ph5113121424116"><a name="ph5113121424116"></a><a name="ph5113121424116"></a>NodeD</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><ul><li>基础镜像为Ubuntu的NodeD镜像制作命令。<pre class="screen" id="screen194843931521"><a name="screen194843931521"></a><a name="screen194843931521"></a>docker build --no-cache -t noded:<em id="i1233412449362"><a name="i1233412449362"></a><a name="i1233412449362"></a>{</em><em id="i16334174433616"><a name="i16334174433616"></a><a name="i16334174433616"></a>tag}</em> ./</pre></li><li>基础镜像为openEuler的NodeD镜像制作命令。<pre class="screen">docker build --no-cache -t noded:<em>{</em><em>tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p><a name="p1519601142918"></a><a name="p1519601142918"></a><span id="ph138789131472"><a name="ph138789131472"></a><a name="ph138789131472"></a>Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 950 SuperPoD液冷超节点</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen">docker build --no-cache -t noded:<em>{</em><em>tag}</em> --build-arg UMDK_PKG=<em>{</em><em>umdk_pkg}</em> -f Dockerfile.openeuler ./</pre><p>UMDK_PKG参数取值为UMDK软件包文件名，需要从<a href="https://mirrors.huaweicloud.com/ascend/">华为云镜像仓地址</a>的archive目录下载。当前UMDK软件包仅支持aarch64架构。</p>
    </td>
    </tr>
    <tr id="row3597060117204"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p3597060117204"><a name="p3597060117204"></a><a name="p3597060117204"></a>其他产品</p>
    </td>
    <td class="cellrowborder" rowspan="2" valign="top" headers="mcps1.2.5.1.2 "><p id="p3597060117205"><a name="p3597060117205"></a><a name="p3597060117205"></a><span id="ph3597060117205"><a name="ph3597060117205"></a><a name="ph3597060117205"></a>Ascend Dynamic Resource Allocation</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><ul><li>基础镜像为Ubuntu的Ascend Dynamic Resource Allocation镜像制作命令。<pre class="screen" id="screen3597060117204"><a name="screen3597060117204"></a><a name="screen3597060117204"></a>docker build --no-cache -t ascend-dra:<em id="i3597060117204"><a name="i3597060117204"></a><a name="i3597060117204"></a>{</em><em id="i3597060117205"><a name="i3597060117205"></a><a name="i3597060117205"></a>tag}</em> ./</pre></li><li>基础镜像为openEuler的Ascend Dynamic Resource Allocation镜像制作命令。<pre class="screen">docker build --no-cache -t ascend-dra:<em>{</em><em>tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p><a name="p3597060117206"></a><a name="p3597060117206"></a><span id="ph3597060117206"><a name="ph3597060117206"></a><a name="ph3597060117206"></a>Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 950 SuperPoD液冷超节点</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><pre class="screen">docker build --no-cache -t ascend-dra:<em>{</em><em>tag}</em> --build-arg UMDK_PKG=<em>{</em><em>umdk_pkg}</em> -f Dockerfile.openeuler ./</pre><p>UMDK_PKG参数取值为UMDK软件包文件名，需要从<a href="https://mirrors.huaweicloud.com/ascend/">华为云镜像仓地址</a>的archive目录下载。当前UMDK软件包仅支持aarch64架构。</p>
    </td>
    </tr>
    <tr id="row_dpu_exporter_build"><td class="cellrowborder" rowspan="7" valign="top" headers="mcps1.2.5.1.1 "><p id="p119247391094"><a name="p119247391094"></a><a name="p119247391094"></a>其他产品</p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p_dpu_exporter_build"><span id="ph_dpu_exporter_build">DPU Exporter</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><ul><li>基础镜像为Ubuntu的DPU Exporter镜像制作命令。<pre class="screen" id="screen_dpu_exporter_build_ubuntu">docker build --no-cache -t dpu-exporter:<em>{</em><em>tag}</em> ./</pre></li><li>基础镜像为openEuler的DPU Exporter镜像制作命令。<pre class="screen" id="screen_dpu_exporter_build_openeuler">docker build --no-cache -t dpu-exporter:<em>{</em><em>tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr id="row16602529173910"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p4603162993920"><a name="p4603162993920"></a><a name="p4603162993920"></a><span id="ph2247144612408"><a name="ph2247144612408"></a><a name="ph2247144612408"></a>Ascend Operator</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><ul><li>基础镜像为Ubuntu的Ascend Operator镜像制作命令。<pre class="screen" id="screen118201953161519"><a name="screen118201953161519"></a><a name="screen118201953161519"></a>docker build --no-cache -t ascend-operator:<em id="i1582195311159"><a name="i1582195311159"></a><a name="i1582195311159"></a>{tag} </em>./</pre></li><li>基础镜像为openEuler的Ascend Operator镜像制作命令。<pre class="screen">docker build --no-cache -t ascend-operator:<em>{tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr id="row17988246152414"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p1741731972511"><a name="p1741731972511"></a><a name="p1741731972511"></a><span id="ph16157133165316"><a name="ph16157133165316"></a><a name="ph16157133165316"></a>Infer Operator</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><ul><li>基础镜像为Ubuntu的Infer Operator镜像制作命令。<pre class="screen" id="screen2020115813153"><a name="screen2020115813153"></a><a name="screen2020115813153"></a>docker build --no-cache -t infer-operator:<em id="i1078611616374"><a name="i1078611616374"></a><a name="i1078611616374"></a>{tag}</em> ./</pre></li><li>基础镜像为openEuler的Infer Operator镜像制作命令。<pre class="screen">docker build --no-cache -t infer-operator:<em>{tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr id="row2597060117203"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p1597060117203"><a name="p1597060117203"></a><a name="p1597060117203"></a><span id="ph2597060117203"><a name="ph2597060117203"></a><a name="ph2597060117203"></a>K8s RDMA Shared Dev Plugin</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><ul><li>基础镜像为Ubuntu的K8s RDMA Shared Dev Plugin镜像制作命令。<pre class="screen" id="screen2597060117203"><a name="screen2597060117203"></a><a name="screen2597060117203"></a>docker build --no-cache -t k8s-rdma-shared-dp:<em id="i2597060117203"><a name="i2597060117203"></a><a name="i2597060117203"></a>{tag}</em> ./</pre></li><li>基础镜像为openEuler的K8s RDMA Shared Dev Plugin镜像制作命令。<pre class="screen">docker build --no-cache -t k8s-rdma-shared-dp:<em>{tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr id="row273319281179"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p1973362871712"><a name="p1973362871712"></a><a name="p1973362871712"></a><span id="ph143563971716"><a name="ph143563971716"></a><a name="ph143563971716"></a>ClusterD</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><ul><li>基础镜像为Ubuntu的ClusterD镜像制作命令。<pre class="screen" id="screen134421047161717"><a name="screen134421047161717"></a><a name="screen134421047161717"></a>docker build --no-cache -t clusterd:<em id="i1344219474175"><a name="i1344219474175"></a><a name="i1344219474175"></a>{tag}</em> ./</pre></li><li>基础镜像为openEuler的ClusterD镜像制作命令。<pre class="screen">docker build --no-cache -t clusterd:<em>{tag}</em> -f Dockerfile.openeuler ./</pre></li></ul>
    </td>
    </tr>
    <tr id="row1498819461243"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p7417181910258"><a name="p7417181910258"></a><a name="p7417181910258"></a><span id="ph1841103815159"><a name="ph1841103815159"></a><a name="ph1841103815159"></a>Volcano</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p7611881466"><a name="p7611881466"></a><a name="p7611881466"></a>进入<span id="ph11611128154615"><a name="ph11611128154615"></a><a name="ph11611128154615"></a>Volcano</span>组件解压目录，选择以下版本路径并进入对应基础镜像目录（Alpine镜像进入<em id="i76118814661"><a name="i76118814661"></a><a name="i76118814661"></a>alpine</em>目录，openEuler镜像进入<em id="i76118814662"><a name="i76118814662"></a><a name="i76118814662"></a>openeuler</em>目录），执行以下命令。</p>
    <a name="ul1193395714453"></a><a name="ul1193395714453"></a><pre class="screen" id="screen73221362140"><a name="screen73221362140"></a><a name="screen73221362140"></a>docker build --no-cache -t volcanosh/vc-scheduler:<em id="i73221362140"><a name="i73221362140"></a><a name="i73221362140"></a>{version}</em>-<em id="i73221362140"><a name="i73221362140"></a><a name="i73221362140"></a>{tag}</em> ./ -f ./Dockerfile-scheduler
   docker build --no-cache -t volcanosh/vc-controller-manager:<em id="i73221362140"><a name="i73221362140"></a><a name="i73221362140"></a>{version}</em>-<em id="i73221362141"><a name="i73221362141"></a><a name="i73221362141"></a>{tag}</em> ./ -f ./Dockerfile-controller</pre>
    <p>低版本Docker出于安全管控会限制clone系统调用，但其拦截策略过于严苛，会误拦截正常线程创建行为。Volcano内部CGO程序依赖原生线程能力，一旦线程创建被拦截将直接引发进程崩溃。因此，使用openEuler作为基础镜像构建Volcano组件镜像时，Docker版本需不低于<b>20.10.10</b>。</p>
    </td>
    </tr>
    <tr id="row141082412331"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p1410824123311"><a name="p1410824123311"></a><a name="p1410824123311"></a><span id="ph1410824123312"><a name="ph1410824123312"></a><a name="ph1410824123312"></a>Agent Core/Node Collector</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>Agent Core和Node Collector共用同一个镜像ascend-clusterops-agent，一个镜像即可满足两个组件的部署。在软件包解压目录执行以下命令。</p>
    <p>由于基础镜像python:3.13-slim的限制，构建该镜像要求Docker版本不低于<b>20.10.10</b>（推荐24.0及以上版本）。该基础镜像使用新版glibc（2.41），其apt-get会调用clone3系统调用；Docker版本低于20.10.10时默认seccomp策略会将clone3系统调用返回ENOSYS，导致构建过程中执行<b>apt-get update</b>时报“Problem executing scripts APT::Update::Post-Invoke”错误，镜像构建失败。</p>
    <pre class="screen" id="screen141082412331"><a name="screen141082412331"></a><a name="screen141082412331"></a>docker build --no-cache -t ascend-clusterops-agent:<em id="i141082412331"><a name="i141082412331"></a><a name="i141082412331"></a>{tag}</em> .</pre>
    <p>构建命令在软件包解压目录执行（组件Whl与Dockerfile同层）。该镜像以python:3.13-slim为基础镜像，构建前请提前下载<a href="https://gitcode.com/Ascend/mind-cluster/releases">Ascend-mindxdl-faultdiag_<i>{version}</i>_linux-<i>{arch}</i>.zip</a>，解压后仅提取其中ascend_faultdiag-*.whl，放到软件包解压目录（与Dockerfile同目录），否则镜像内无法安装ascend-fd，诊断功能不可用。</p>
    <p>Agent Core和Node Collector的组件包为通用架构，构建镜像时还需服务器能访问互联网，镜像内pip会自动安装运行依赖。软件包解压目录（与Dockerfile同目录）中需放置ascend_faultdiag-*.whl，构建时Dockerfile会自动挑选与目标架构匹配的wheel（默认x86_64，检测到aarch64时选aarch64架构），匹配架构的wheel缺失时镜像构建会直接报错。</p>
    </td>
    </tr>
    </tbody>
    </table>

    以Ascend Operator组件的镜像制作为例，执行<b>docker build --no-cache -t ascend-operator:v\{version\} .</b>命令进行制作，回显示例如下。**注意不要遗漏命令结尾的**“.”。

    ```output
    DEPRECATED: The legacy builder is deprecated and will be removed in a future release.
                Install the buildx component to build images with BuildKit:
                https://docs.docker.com/go/buildx/
    Sending build context to Docker daemon  42.37MB
    Step 1/5 : FROM ubuntu:22.04 as build
     ---> 1f37bb13f08a
    Step 2/5 : RUN useradd -d /home/hwMindX -u 9000 -m -s /usr/sbin/nologin hwMindX &&     usermod root -s /usr/sbin/nologin
     ---> Running in d43f1927b1fd
    Removing intermediate container d43f1927b1fd
     ---> 9f1d64e06ee6
    Step 3/5 : COPY ./ascend-operator  /usr/local/bin/
     ---> 5022b58c516e
    Step 4/5 : RUN chown -R hwMindX:hwMindX /usr/local/bin/ascend-operator  &&    chmod 500 /usr/local/bin/ascend-operator &&    chmod 750 /home/hwMindX &&    echo 'umask 027' >> /etc/profile &&     echo 'source /etc/profile' >> /home/hwMindX/.bashrc
     ---> Running in a781bde3dc56
    Removing intermediate container a781bde3dc56
     ---> 3d7e2ee7a3bd
    Step 5/5 : USER hwMindX
     ---> Running in 338954be8d99
    Removing intermediate container 338954be8d99
     ---> 103f6a2b43a5
    Successfully built 103f6a2b43a5
    Successfully tagged ascend-operator:v{version}
    ```

5. 满足以下场景可以跳过本步骤。

    - 已将制作好的集群调度组件镜像上传到私有镜像仓库，各节点可以通过私有镜像仓库拉取集群调度组件的镜像。
    - 已在安装集群调度组件各节点制作好了组件对应的镜像。

    如不满足上述场景，则需要手动分发各组件镜像到各个节点。以NodeD组件为例，使用离线镜像包的方式，分发镜像到其他节点。

    1. 将制作完成的镜像保存成离线镜像。

        ```shell
        docker save noded:v{version} > noded-v{version}-linux-aarch64.tar
        ```

    2. 将镜像拷贝到其他节点。

        ```shell
        scp noded-v{version}-linux-aarch64.tar root@{目标节点IP地址}:保存路径
        ```

    3. 以root用户登录各个节点载入离线镜像。

        ```shell
        docker load < noded-v{version}-linux-aarch64.tar
        ```

6. （可选）导入离线镜像到Containerd中。本步骤适用于容器运行时为Containerd场景，其他场景下可跳过。

    以NodeD组件为例，使用离线镜像包的方式，执行以下命令。

    ```shell
    ctr -n k8s.io images import noded-v{version}-linux-aarch64.tar
    ```

**从昇腾镜像仓库拉取镜像<a name="section133861705416"></a>**

1. 确保服务器能访问互联网后，访问[昇腾镜像仓库](https://www.hiascend.com/developer/ascendhub)。
2. <a name="li1381232414410"></a>在搜索栏输入下表中的镜像名称进行搜索，并按镜像tag拉取镜像。拉取的镜像需重命名后方可用于组件启动YAML部署，具体操作请参考[步骤3](#li14816124549)。

    **表 3**  镜像列表

    <a name="table981217243412"></a>
    <table><thead align="left"><tr id="row1781262416419"><th class="cellrowborder" valign="top" width="28.689999999999998%" id="mcps1.2.5.1.1"><p id="p168129241348"><a name="p168129241348"></a><a name="p168129241348"></a>组件</p>
    </th>
    <th class="cellrowborder" valign="top" width="34.43%" id="mcps1.2.5.1.2"><p id="p581214248413"><a name="p581214248413"></a><a name="p581214248413"></a>镜像名称</p>
    </th>
    <th class="cellrowborder" valign="top" width="17.21%" id="mcps1.2.5.1.3"><p id="p12812122410414"><a name="p12812122410414"></a><a name="p12812122410414"></a>镜像tag</p>
    </th>
    <th class="cellrowborder" valign="top" width="19.67%" id="mcps1.2.5.1.4"><p id="p28136241144"><a name="p28136241144"></a><a name="p28136241144"></a>拉取镜像的节点</p>
    </th>
    </tr>
    </thead>
    <tbody><tr id="row38132241945"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p138133241142"><a name="p138133241142"></a><a name="p138133241142"></a><span id="ph88139247418"><a name="ph88139247418"></a><a name="ph88139247418"></a>Volcano</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><a name="ul158133245418"></a><a name="ul158133245418"></a><ul id="ul158133245418"><li><a href="https://www.hiascend.com/developer/ascendhub/detail/54545fa4ff9f446e914bf44b85efdb61" target="_blank" rel="noopener noreferrer">volcanosh/vc-scheduler</a></li><li><a href="https://www.hiascend.com/developer/ascendhub/detail/16f17a3c95d54f9da710a9c51bfceaa3" target="_blank" rel="noopener noreferrer">volcanosh/vc-controller-manager</a></li></ul>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p id="p38142241846"><a name="p38142241846"></a><a name="p38142241846"></a>根据需要选择镜像：</p><p>v1.9.0-v26.3.0-openeuler24.03</p><p>v1.12.0-v26.3.0-openeuler24.03</p><p>v1.15.0-v26.3.0-openeuler24.03</p><p>v1.9.0-v26.3.0-alpinelatest</p><p>v1.12.0-v26.3.0-alpinelatest</p><p>v1.15.0-v26.3.0-alpinelatest</p>
    </td>
    <td class="cellrowborder" rowspan="4" valign="top" width="19.67%" headers="mcps1.2.5.1.4 "><p id="p18131924748"><a name="p18131924748"></a><a name="p18131924748"></a>管理节点</p>
    <p id="p1081314241741"><a name="p1081314241741"></a><a name="p1081314241741"></a></p>
    </td>
    </tr>
    <tr id="row38143241742"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p128147241147"><a name="p128147241147"></a><a name="p128147241147"></a><span id="ph168144244410"><a name="ph168144244410"></a><a name="ph168144244410"></a>Ascend Operator</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p1381415241342"><a name="p1381415241342"></a><a name="p1381415241342"></a><a href="https://www.hiascend.com/developer/ascendhub/detail/a066319600634cf6a1e522856a63a1c5" target="_blank" rel="noopener noreferrer">ascend-operator</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03</p><p>v26.3.0-ubuntu22.04</p>
    </td>
    </tr>
    <tr><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p>Infer Operator</p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p><a href="https://www.hiascend.com/developer/ascendhub/detail/13f3dee71712420d8b583b9275c04899" target="_blank" rel="noopener noreferrer">infer-operator</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03</p><p>v26.3.0-ubuntu22.04</p>
    </td>
    </tr>
    <tr id="row1381419241342"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p1814324740"><a name="p1814324740"></a><a name="p1814324740"></a><span id="ph88147247419"><a name="ph88147247419"></a><a name="ph88147247419"></a>ClusterD</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p98151024149"><a name="p98151024149"></a><a name="p98151024149"></a><a href="https://www.hiascend.com/developer/ascendhub/detail/b554929b470747448924bc786b5ab95d" target="_blank" rel="noopener noreferrer">clusterd</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03</p><p>v26.3.0-ubuntu22.04</p>
    </td>
    </tr>
    <tr id="row138151249410"><td class="cellrowborder" valign="top" width="28.689999999999998%" headers="mcps1.2.5.1.1 "><p id="p1881520248414"><a name="p1881520248414"></a><a name="p1881520248414"></a><span id="ph081511241449"><a name="ph081511241449"></a><a name="ph081511241449"></a>NodeD</span></p>
    </td>
    <td class="cellrowborder" valign="top" width="34.43%" headers="mcps1.2.5.1.2 "><p id="p1681572413418"><a name="p1681572413418"></a><a name="p1681572413418"></a><a href="https://www.hiascend.com/developer/ascendhub/detail/cc7e6c0a10834f1888d790174fba4bc5" target="_blank" rel="noopener noreferrer">noded</a></p>
    </td>
    <td class="cellrowborder" valign="top" width="17.21%" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03</p><p>v26.3.0-ubuntu22.04</p><div class="note"><span class="notetitle">[!NOTE] 说明</span><div class="notebody"><p>针对Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 950 SuperPoD液冷超节点，需拉取tag为v26.3.0-openeuler24.03的镜像。</p></div></div>
    </td>
    <td class="cellrowborder" rowspan="6" valign="top" width="19.67%" headers="mcps1.2.5.1.4 "><p id="p128156248413"><a name="p128156248413"></a><a name="p128156248413"></a>计算节点</p>
    </td>
    </tr>
    <tr id="row08151024548"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p281518242412"><a name="p281518242412"></a><a name="p281518242412"></a><span id="ph481514241548"><a name="ph481514241548"></a><a name="ph481514241548"></a>NPU Exporter</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p481512243413"><a name="p481512243413"></a><a name="p481512243413"></a><a href="https://www.hiascend.com/developer/ascendhub/detail/1b1a8c3cc1ff4710bdb0222514a8a7a3" target="_blank" rel="noopener noreferrer">npu-exporter</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03</p><p>v26.3.0-ubuntu22.04</p><div class="note"><span class="notetitle">[!NOTE] 说明</span><div class="notebody"><p>针对Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 950 SuperPoD液冷超节点，需拉取tag为v26.3.0-openeuler24.03的镜像。</p></div></div>
    </td>
    </tr>
    <tr id="row_dpu_exporter_image"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p_dpu_exporter_image"><span id="ph_dpu_exporter_image">DPU Exporter</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p_dpu_exporter_image_name"><a href="https://www.hiascend.com/developer/ascendhub/detail/08f948dc1dd745fd896501377ce73b2c" target="_blank" rel="noopener noreferrer">dpu-exporter</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03-arm64</p><p>v26.3.0-ubuntu22.04-arm64</p>
    </td>
    </tr>
    <tr id="row1781532410415"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p78163241644"><a name="p78163241644"></a><a name="p78163241644"></a><span id="ph148168241849"><a name="ph148168241849"></a><a name="ph148168241849"></a>Ascend Device Plugin</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p1081612418413"><a name="p1081612418413"></a><a name="p1081612418413"></a><a href="https://www.hiascend.com/developer/ascendhub/detail/a592da7bd2ab4dffa8864abd4eac5068" target="_blank" rel="noopener noreferrer">ascend-k8sdeviceplugin</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03</p><p>v26.3.0-ubuntu22.04</p><div class="note"><span class="notetitle">[!NOTE] 说明</span><div class="notebody"><p>针对Atlas 850E风冷超节点、Atlas 850风冷超节点、Atlas 650E服务器、Atlas 650服务器、Atlas 950 SuperPoD液冷超节点，需拉取tag为v26.3.0-openeuler24.03的镜像。</p></div></div>
    </td>
    </tr>
    <tr id="row2597060117204"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p1597060117204"><a name="p1597060117204"></a><a name="p1597060117204"></a><span id="ph2597060117204"><a name="ph2597060117204"></a><a name="ph2597060117204"></a>K8s RDMA Shared Dev Plugin</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p2597060117204"><a name="p2597060117204"></a><a name="p2597060117204"></a><a href="https://www.hiascend.com/developer/ascendhub/detail/k8s-rdma-shared-dp" target="_blank" rel="noopener noreferrer">k8s-rdma-shared-dp</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03-arm64</p><p>v26.3.0-ubuntu22.04-arm64</p>
    </td>
    </tr>
    <tr id="row_ascend_dra_image"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p_ascend_dra_image"><span id="ph_ascend_dra_image">Ascend Dynamic Resource Allocation</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p_ascend_dra_image_name"><a href="https://www.hiascend.com/developer/ascendhub/detail/ascend-dra" target="_blank" rel="noopener noreferrer">ascend-dra</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0-openeuler24.03-arm64</p><p>v26.3.0-ubuntu22.04-arm64</p>
    </td>
    </tr>
    <tr id="row141082412329"><td class="cellrowborder" valign="top" headers="mcps1.2.5.1.1 "><p id="p24129111236"><a name="p24129111236"></a><a name="p24129111236"></a><span id="ph84128121239"><a name="ph84128121239"></a><a name="ph84128121239"></a>Agent Core/Node Collector</span></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.2 "><p id="p941210912311"><a href="https://www.hiascend.com/developer/ascendhub/detail/243bbc4ea26b45c2b2fe8205eee7e00e" target="_blank" rel="noopener noreferrer">ascend-clusterops-agent</a></p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.3 "><p>v26.3.0</p>
    </td>
    <td class="cellrowborder" valign="top" headers="mcps1.2.5.1.4 "><p id="p941212012312"><a name="p941212012312"></a><a name="p941212012312"></a>Agent Core在管理节点，Node Collector在计算节点</p>
    </td>
    </tr>
    </tbody>
    </table>

    >[!NOTE]
    >若无下载权限，请根据页面提示申请权限。提交申请后等待管理员审核，审核通过后即可下载镜像。

3. <a name="li14816124549"></a>昇腾镜像仓库中拉取的集群调度镜像与组件启动YAML中的名字不一致，需要重命名拉取的镜像后才能启动。根据以下步骤将[步骤2](#li1381232414410)中获取的镜像重新命名，同时建议删除原始名字的镜像。具体操作如下。
    1. 执行以下命令，重命名镜像（用户需根据所使用的组件，选取对应命令执行）。
        >[!NOTE]
        >请根据实际拉取的镜像tag，将下方命令中的tag替换为对应tag，如`v26.3.0-openeuler24.03`替换为`v26.3.0-ubuntu22.04`、`{version}-v26.3.0-openeuler24.03`替换为`{version}-v26.3.0-alpinelatest`。

        ```shell
        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-operator:v26.3.0-openeuler24.03 ascend-operator:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/infer-operator:v26.3.0-openeuler24.03 infer-operator:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/npu-exporter:v26.3.0-openeuler24.03 npu-exporter:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/dpu-exporter:v26.3.0-openeuler24.03-arm64 dpu-exporter:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-k8sdeviceplugin:v26.3.0-openeuler24.03 ascend-k8sdeviceplugin:v26.3.0

        # 根据实际使用的Volcano版本，将{version}替换为对应版本号（如v1.9.0、v1.12.0、v1.15.0）
        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/vc-controller-manager:{version}-v26.3.0-openeuler24.03 volcanosh/vc-controller-manager:{version}-v26.3.0
        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/vc-scheduler:{version}-v26.3.0-openeuler24.03 volcanosh/vc-scheduler:{version}-v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/noded:v26.3.0-openeuler24.03 noded:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/clusterd:v26.3.0-openeuler24.03 clusterd:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/k8s-rdma-shared-dp:v26.3.0-openeuler24.03-arm64 k8s-rdma-shared-dp:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-dra:v26.3.0-openeuler24.03-arm64 ascend-dra:v26.3.0

        docker tag swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-clusterops-agent:v26.3.0 ascend-clusterops-agent:v26.3.0
        ```

    2. （可选）执行以下命令，删除原始名字镜像（用户需根据所使用的组件，选取对应命令执行）。
        >[!NOTE]
        >请根据实际拉取的镜像tag，将下方命令中的tag替换为对应tag，如`v26.3.0-openeuler24.03`替换为`v26.3.0-ubuntu22.04`、`{version}-v26.3.0-openeuler24.03`替换为`{version}-v26.3.0-alpinelatest`。

        ```shell
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-operator:v26.3.0-openeuler24.03
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/infer-operator:v26.3.0-openeuler24.03
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/npu-exporter:v26.3.0-openeuler24.03
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/dpu-exporter:v26.3.0-openeuler24.03-arm64
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-k8sdeviceplugin:v26.3.0-openeuler24.03
        # 根据实际使用的Volcano版本，将{version}替换为对应版本号（如v1.9.0、v1.12.0、v1.15.0）
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/vc-controller-manager:{version}-v26.3.0-openeuler24.03
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/vc-scheduler:{version}-v26.3.0-openeuler24.03

        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/noded:v26.3.0-openeuler24.03
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/clusterd:v26.3.0-openeuler24.03
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/k8s-rdma-shared-dp:v26.3.0-openeuler24.03-arm64
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-dra:v26.3.0-openeuler24.03-arm64
        docker rmi swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-clusterops-agent:v26.3.0
        ```

4. （可选）导入离线镜像到Containerd中。本步骤适用于容器运行时为Containerd场景，其他场景下可跳过。

    以NodeD组件为例，使用离线镜像包的方式，执行以下步骤。

    1. 将制作完成的镜像保存成离线镜像。

        ```shell
        docker save noded:v{version} > noded-v{version}-linux-aarch64.tar
        ```

    2. 将离线镜像导入Containerd中。

        ```shell
        ctr -n k8s.io images import noded-v{version}-linux-aarch64.tar
        ```
