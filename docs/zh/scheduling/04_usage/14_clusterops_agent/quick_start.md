# Ascend ClusterOps Agent快速入门

本例介绍如何部署Ascend ClusterOps Agent（集群运维Agent），通过WebUI或`kubectl`查询集群资源和任务状态，并使用`kubectl`诊断训练任务。

首次使用时，请从[前提条件](#前提条件)开始。已完成部署和插件安装时，可直接选择[WebUI网页对话](#模式一-使用webui对话)或[kubectl命令行](#模式二-使用kubectl命令行)。

**操作流程**（点击步骤跳转到对应章节）

<div role="navigation" aria-label="快速入门操作流程" style="overflow-x:auto;padding:4px 2px 8px;margin-bottom:1em">
  <div style="display:flex;align-items:center;gap:.32em;min-width:62em;text-align:center;font-size:clamp(12px,1.55vw,14px);font-weight:600;line-height:1.4;color:#7394af;word-break:keep-all">
    <a href="#前提条件" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#e5f2ff;color:#15496f;border:1px solid #97c4e7">前提<wbr>条件</a> →
    <a href="#步骤1-获取组件" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#e5f2ff;color:#15496f;border:1px solid #97c4e7">获取<wbr>组件</a> →
    <a href="#步骤2-部署组件" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#e5f2ff;color:#15496f;border:1px solid #97c4e7">部署<wbr>组件</a> →
    <a href="#步骤3-安装命令行插件" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#e5f2ff;color:#15496f;border:1px solid #97c4e7">安装<wbr>插件</a>
    <div style="display:flex;flex:7.3;flex-direction:column;min-width:0;gap:.65em">
      <div style="display:flex;align-items:center;gap:.3em">
        ↗ <a href="#步骤1-配置大模型" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#c7edff;color:#06466b;border:1px solid #63bbe6">配置<wbr>大模型</a> →
        <a href="#步骤2-登录webui" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#c7edff;color:#06466b;border:1px solid #63bbe6">登录WebUI</a> →
        <a href="#步骤3-使用交互功能" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#c7edff;color:#06466b;border:1px solid #63bbe6">网页<wbr>对话</a> →
        <a href="#示例1-通过webui查询集群资源" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#c7edff;color:#06466b;border:1px solid #63bbe6">查询<wbr>资源</a> 或
        <a href="#示例2-通过webui查询任务和pod状态" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#c7edff;color:#06466b;border:1px solid #63bbe6">任务<wbr>状态</a>
      </div>
      <div style="display:flex;align-items:center;gap:.3em">
        ↘ <a href="#模式二-使用kubectl命令行" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#d6f5ef;color:#0d584c;border:1px solid #70c7b6">kubectl<wbr>工具</a> →
        <a href="#示例1查询集群资源" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#d6f5ef;color:#0d584c;border:1px solid #70c7b6">查询<wbr>资源</a> 或
        <a href="#示例2诊断训练任务" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#d6f5ef;color:#0d584c;border:1px solid #70c7b6">诊断<wbr>任务</a> 或
        <a href="#其他查询示例" style="flex:1;min-width:0;padding:.6em .18em;border-radius:8px;background:#d6f5ef;color:#0d584c;border:1px solid #70c7b6">其他<wbr>查询</a>
      </div>
    </div>
  </div>
</div>

## 前提条件

**集群和操作环境**

- Kubernetes 集群已为管理节点和计算节点配置<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#创建节点标签" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#创建节点标签">默认标签</a>，并创建了 `mindx-dl` 和 `cluster-system` <a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#创建命名空间" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#创建命名空间">命名空间</a>。
- 集群支持在昇腾 NPU 上运行模型训练任务（如 `AscendJob`）。
- 已在Linux环境中安装Python 3和`curl`，可通过`kubectl`访问集群。
- Linux账号具备`sudo`权限，集群账号具备组件部署权限。

**WebUI 对话**

- 模型服务兼容 OpenAI 接口，支持工具调用。
- 已获取 API 密钥、基础地址和模型名称。
- Agent Core 无法直连模型网关时，需配置网络代理。

**命令行查询和诊断**

- 集群账号需有Agent Core所在命名空间的`kubectl port-forward`权限，若转发依赖`socat`，请在Agent Core所在节点安装。

## 安装部署

### 步骤1 获取组件

参见<a href="https://gitcode.com/Ascend/mind-cluster/blob/dea249b73b507c41e04e456da87140b7ba6e4f83/docs/zh/scheduling/04_usage/14_clusterops_agent/prerequisites.md#获取软件包" data-href="./prerequisites.md#获取软件包">部署准备</a>，获取软件包、准备镜像并更新部署清单。

### 步骤2 部署组件

#### 准备节点目录

在各目标节点上执行`ls -ld /var/log/mindx-dl`，若回显包含`No such file or directory`，请先按<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#可选创建日志目录" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#可选创建日志目录">创建日志目录</a>中的步骤1创建父目录。

在<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#可选创建日志目录" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#可选创建日志目录">（可选）创建日志目录</a>的步骤2中，查看表1“集群调度组件日志路径列表”的“创建日志目录命令”列，按以下方式创建日志目录和工作目录：

- 在每个目标管理节点上执行“Agent Core”行中的4条命令。若未创建`hwMindX`用户，请将`hwMindX:hwMindX`替换为`9000:9000`。
- 在每个目标NPU计算节点上执行“Node Collector”行中的4条命令。节点需安装昇腾驱动、DCMI、`msnpureport`和`dmesg`。

#### 启动并验证服务

在软件包解压目录中执行以下命令，部署Agent Core和Node Collector：

```shell
kubectl apply -f agent-core.yaml -f node-collector.yaml
```

首次部署成功后，回显包含`created`。

执行以下命令，查看组件运行状态：

```shell
kubectl -n mindx-dl get daemonset node-collector
kubectl -n mindx-dl get pods -l 'app in (agent-core,node-collector)' -o wide
```

组件启动后，请核对以下各项：

- Agent Core有1个Pod，每个目标计算节点有1个Node Collector Pod。
- 各Pod的`READY`为`1/1`，`STATUS`为`Running`。
- Node Collector的`DESIRED`和`READY`均等于目标计算节点数。

### 步骤3 安装命令行插件

在软件包解压目录中安装`kubectl`插件（用于配置大模型、查询集群资源和诊断训练任务）：

```shell
bash kubectl-plugin/install.sh
```

安装成功后，末行回显如下：

```output
OK: kubectl ascend-diag / kubectl clusterops 可用
```

## 模式一 使用WebUI对话

### 步骤1 配置大模型

大模型已配置时，可直接[登录WebUI](#步骤2-登录webui)。

执行以下命令，按提示依次输入模型服务信息，每输入一项按回车键确认：

```shell
kubectl clusterops --create-llm-config
```

- `LLM API Key:` 输入模型服务商提供的API密钥（输入时不回显）。
- `LLM Base URL:` 输入模型服务商提供的API基础地址，保留版本路径，例如`https://gateway.example.com/v1`，无需追加`/models`。
- `LLM Model:` 输入模型服务商提供的模型名称。

**首次配置成功后的回显示例**

```output
secret/llm-secret created
llm-secret updated, effective immediately
```

### 步骤2 登录WebUI

**获取登录令牌**

Agent Core启动时会从Kubernetes Secret `agent-core-webui-token`读取共享登录令牌。首次部署时，若该Secret不存在，Agent Core会自动生成并保存令牌。

>[!NOTE]
>
>WebUI不区分用户账号，同一部署的所有用户共用一个登录令牌。请在未共享、未录屏的终端中获取令牌，并妥善保管。

使用有权读取该Secret的账号执行以下命令：

```shell
kubectl -n mindx-dl get secret agent-core-webui-token -o jsonpath='{.data.token}' | base64 -d
echo
```

**打开WebUI登录页**

查询WebUI服务端口和节点IP地址的参考命令如下：

```shell
kubectl -n mindx-dl get service agent-core-ui
kubectl get nodes -o wide
```

选择浏览器可访问的节点IP地址，打开`https://<节点IP>:30443/ui/`，其中`30443`为`agent-core-ui`的默认NodePort。

>[!NOTE]
>
>WebUI默认使用自签名证书，首次访问时请核实访问地址和证书信息。

**图1** WebUI登录页面

[![WebUI登录页面，包含共享令牌输入框和登录按钮][webui-login]][webui-login]

[webui-login]: https://raw.gitcode.com/Ascend/mind-cluster/raw/5b756359a071a4ea27b55bfb2b92d7269f37a86f/docs/zh/figures/scheduling/clusterops_webui_login.png

**登录并查看模型状态**

将令牌粘贴到“共享 WebUI token”输入框，单击“登录”。进入“MindCluster 运维助手”后，根据页面左下角的模型状态执行以下操作：

- 显示“LLM：未配置”时，请按[步骤1 配置大模型](#步骤1-配置大模型)完成配置，然后刷新页面。
- 显示“LLM：就绪”时，即可[使用交互功能](#步骤3-使用交互功能)。

### 步骤3 使用交互功能

单击“＋ 新建会话”，在对话框中输入问题后单击“发送”。以下两个示例可分别操作。

#### 示例1 通过WebUI查询集群资源

> 请查询集群资源，按节点列出每种NPU的可分配卡数、已申请卡数和空闲卡数。

回答按节点和NPU型号列出卡数。展开`cluster_resource`工具卡，可在“入参”中查看查询范围，在“返回”中查看资源数据。

**图2** WebUI查询集群资源

[![WebUI资源查询结果，ascend-142节点的Ascend910空闲8张，同时上报故障8张、隔离1张][webui-cluster-resource]][webui-cluster-resource]

[webui-cluster-resource]: https://raw.gitcode.com/Ascend/mind-cluster/raw/5b756359a071a4ea27b55bfb2b92d7269f37a86f/docs/zh/figures/scheduling/clusterops_webui_cluster_resource.png

#### 示例2 通过WebUI查询任务和Pod状态

请将问题中的`training`和`train-a`分别替换为实际的命名空间和任务名称。

> 请查询training命名空间中train-a任务和各个Pod的状态。

`task_status`工具卡显示“成功”，表示查询已完成。回答显示，任务`train-a`和Pod`train-a-master-0`的状态均为`failed`。

图3根据实测对话还原，已隐藏节点IP。

**图3** 任务和Pod状态查询结果

[![WebUI任务查询结果，任务train-a和Pod train-a-master-0的状态均为failed][webui-task-status]][webui-task-status]

[webui-task-status]: https://raw.gitcode.com/Ascend/mind-cluster/raw/5b756359a071a4ea27b55bfb2b92d7269f37a86f/docs/zh/figures/scheduling/clusterops_webui_task_status.png

## 模式二 使用kubectl命令行

使用`kubectl`插件查询集群资源和诊断训练任务时，无需配置大模型。以下示例均可独立执行。

<a id="步骤1-查询支持的工具" name="步骤1-查询支持的工具"></a>

### 查询支持的工具

执行以下命令，查看 Agent Core 已注册的工具及其参数：

```shell
kubectl clusterops tools
```

回显包含工具名称、功能说明和参数，以下仅展示部分工具名称。

```output
name: cluster_resource
name: task_status
name: diagnose
```

<a id="步骤2-使用命令行工具" name="步骤2-使用命令行工具"></a>
<a id="示例1-通过kubectl查询集群资源" name="示例1-通过kubectl查询集群资源"></a>

### 示例1：查询集群资源

执行以下命令，查询各节点的资源分配情况：

```shell
kubectl clusterops tool cluster_resource
```

**查询结果示例**（仅列出两个计算节点的 Ascend910 资源）

```output
NODE      RESOURCE   CAPACITY   ALLOCATABLE   USED   IDLE   FAULT   ISOLATED
worker-a  Ascend910  8          7             1      6      1       1
worker-b  Ascend910  8          8             0      8      0       0
```

**结果解读**

- `worker-a` 共有 8 张卡，其中 7 张可供调度，运行中的 Pod 已申请 1 张，剩余 6 张空闲卡。
- `worker-b` 的 8 张卡均为空闲卡，两个节点共有 14 张空闲卡。
- `worker-a` 上报了 1 张故障卡和 1 张隔离卡。同一张卡可能同时计入 `FAULT` 和 `ISOLATED`，无需从 `IDLE` 中再次扣减。

**字段含义**

| 字段 | 含义 |
| --- | --- |
| `CAPACITY` | 节点上报的资源总量 |
| `ALLOCATABLE` | 节点可供调度的资源量 |
| `USED` | 处于 Running 状态的 Pod 中，普通容器申请的资源总量（实时利用率请查看监控数据） |
| `IDLE` | 剩余可分配的资源量，等于 `ALLOCATABLE - USED` |
| `FAULT` | 故障卡数 |
| `ISOLATED` | 隔离卡数 |

<a id="示例2-通过kubectl诊断训练任务" name="示例2-通过kubectl诊断训练任务"></a>

### 示例2：诊断训练任务

执行以下命令，诊断指定的训练任务并在终端查看诊断报告：

```shell
kubectl ascend-diag --job train-a -n training
```

`--job` 指定训练任务的名称，`-n` 指定任务所在的命名空间。请将示例中的 `train-a` 和 `training` 分别替换为实际的任务名称和命名空间。

在命令末尾添加 `--json` 参数可查看完整的 JSON 格式诊断结果，其他参数的含义请参见<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/04_usage/14_clusterops_agent/03_using_fault_diagnosis.md#执行诊断" data-href="./03_using_fault_diagnosis.md#执行诊断">执行诊断</a>。

### 其他查询示例

| 查询对象 | 命令 | 回显说明 |
| --- | --- | --- |
| 故障设备 | `kubectl clusterops tool faulty_device` | 查看设备名称（`DEVICE`）和故障码（`CODES`） |
| 隔离设备 | `kubectl clusterops tool isolated_device` | 查看隔离状态（`FAULT_LEVEL`）和故障码（`FAULT_CODE`） |
| 任务和 Pod 状态 | `kubectl clusterops tool task_status --param namespace=training --param job=train-a` | 首行的 `status` 表示任务状态，后续各行列出关联 Pod 的名称和状态 |

<div>
  <a href="#ascend-clusterops-agent快速入门" title="返回顶部" aria-label="返回顶部"
     style="position: fixed; right: 12px; bottom: 16px; z-index: 20;
            display: grid; place-items: center; width: 40px; height: 40px;
            border-radius: 50%; text-decoration: none;
            color: #0c4268;
            background: skyblue;
            box-shadow: inset 0 1px 0 #ffffff40, 0 2px 4px #0002, 0 5px 14px #0002;">
    <svg aria-hidden="true" width="24" height="24" viewBox="0 0 24 24" fill="none"
         stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"
         style="pointer-events: none"><path d="M5 4h14M6 14l6-6 6 6M12 8v12"/></svg>
    <span style="display: none">↑ 返回顶部</span>
  </a>
</div>
