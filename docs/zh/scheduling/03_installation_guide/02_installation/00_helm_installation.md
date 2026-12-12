# 使用Helm安装<a name="ZH-CN_centerIC_0000002479226452"></a>

本章节介绍使用Helm安装MindCluster组件，包括安装前准备、执行安装、默认配置和参数说明。

## 安装说明<a name="ZH-CN_centerIC_0000002511346381_install_desc"></a>

Helm是一个用于管理Kubernetes应用程序的工具，它可以帮助用户快速部署、升级和管理Kubernetes应用程序。MindCluster Helm部署工具可以快速部署和管理MindCluster组件。

**使用约束**

- 仅支持使用Helm 3.x版本。
- 支持使用Helm安装的组件包括：
    - [Ascend Device Plugin](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002479226928)
    - [Ascend Operator](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002511426817)
    - [Volcano](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002479386902)
    - [ClusterD](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002511346859)
    - [NodeD](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002479386924)
    - [NPU Exporter](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002479226948)
    - [DPU Exporter](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002524312665)
    - [Infer Operator](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002511426821)
    - [K8s RDMA Shared Dev Plugin](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002524312660)
    - [Ascend Dynamic Resource Allocation](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002524312670)
- 安装[Container Manager](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002524312655)组件请参考[手动安装 Container Manager](../../05_developer_guide/00_installation_deployment/00_manual_installation/10_container-manager.md#ZH-CN_TOPIC_0000002524428759) 章节。
- [TaskD](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002479386914)和[MindIO](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002479226942) 安装在业务容器中，不在本章节涉及的组件范围内。
- [Ascend Dynamic Resource Allocation](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002524312670)组件与[Ascend Device Plugin](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002479226928)组件功能等价，均提供昇腾NPU设备的发现上报、分配与挂载能力，区别在于前者基于K8s动态资源分配机制，后者基于K8s设备插件机制，部署其中一种即可。默认安装Ascend Device Plugin组件，不安装Ascend Dynamic Resource Allocation组件；使用Ascend Dynamic Resource Allocation组件时，建议关闭Ascend Device Plugin组件。

## 安装前准备<a name="ZH-CN_centerIC_0000002511346381_install_prepare"></a>

1. 安装[Ascend Docker Runtime](../../01_introduction/01_component_description.md#ZH-CN_TOPIC_0000002511426843)<a name="zh-cn_centerIC_0000002511346381_install_prepare_docker_runtime"></a>。
   1. 若未安装过Ascend Docker Runtime，请参考[手动安装Ascend Docker Runtime](../../05_developer_guide/00_installation_deployment/00_manual_installation/02_ascend_docker_runtime.md#ZH-CN_TOPIC_0000002479226434)章节，在所有节点上安装此组件。
   2. 请参照[组件状态确认](../03_confirming_status.md#ZH-CN_TOPIC_0000002511426307)章节，在所有安装了该组件的节点上确认Ascend Docker Runtime的状态。

2. 在管理节点安装Helm命令<a name="zh-cn_centerIC_0000002511346381_install_prepare_helm"></a>。若环境中已经存在Helm 3.x版本，可以跳过此步骤。
   1. 安装Helm前请参考[Helm 版本支持策略](https://v3.helm.sh/zh/docs/v3/topics/version_skew/)查询Helm与K8s间的版本兼容性，根据实际情况选择Helm版本。
   2. 请参考[Helm安装文档](https://helm.sh/zh/docs/v3/intro/install)，在管理节点安装Helm命令。
   3. 安装成功后，执行如下命令检查Helm版本：

      ```bash
      helm version
      ```

      回显示例如下：

      ```output
      version.BuildInfo{Version:"v3.17.0", GitCommit:"065003584b62a79f329070a946936374936021d6", GitTreeState:"clean",    GoVersion:"go1.19.5"}
      ```

## 执行安装<a name="ZH-CN_centerIC_0000002511346381_install_exec"></a>

安装步骤如下：

1. 参考[创建节点标签](../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#ZH-CN_TOPIC_0000002511426279)小节，给节点打标签。

   >[!NOTE]
   >- 默认日志路径无需用户手动创建，组件YAML文件initContainer命令会自动创建，默认日志路径可参考[集群调度组件日志路径列表](../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#table957112617314)。
   >- 宿主机上可不新创建用户，只需要保证没有其他用户占用UID为9000的情况即可，用户信息可参考[创建用户](../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#ZH-CN_TOPIC_0000002511346353)。

2. 获取MindCluster Helm部署工具。
   1. 下载部署工具。

      ```bash
      # 请用户自行将命令中的{version}替换为对应版本号，如26.3.0
      wget https://gitcode.com/Ascend/mind-cluster/releases/download/v{version}/Ascend-helm-deploy-tool_{version}_linux.zip
      ```

   2. 解压部署工具压缩包。

      ```bash
      unzip Ascend-helm-deploy-tool_{version}_linux.zip
      ```

   3. 查看解压后的文件。

      ```bash
      ls -l
      ```

      回显如下：

      ```output
      -r-------- 1 root root  2026 Mar 24 15:25 mindcluster-crds-deploy-tool-{chart_version}.tgz
      -r-------- 1 root root  2026 Mar 24 15:25 mindcluster-deploy-tool-{chart_version}.tgz
      -rw-r--r-- 1 root root  2026 Mar 24 15:25 helm_tool.sh
      ```

      > [!NOTE]
      >- {version}表示MindCluster组件版本，如26.3.0。
      >- {chart_version}表示Helm Chart版本，与MindCluster组件版本保持一致。
      >- 解压后的文件用途请参考[表4](#table15274931175244)。

3. 使用Helm安装MindCluster组件所需的CRD（Custom Resource Definition，自定义资源定义）的Release实例（Helm部署单元）。
    > [!NOTE]
    >- 以下三个组件包含CRD：Ascend Operator、Volcano和Infer Operator。若用户不需要安装这三个组件，可跳过此步骤。
    >- 请用户按需选择**默认配置安装**或**自定义配置安装**其中一种方式进行操作即可。
    - **默认配置安装**：若[CRD默认配置](#default_crds_yaml_install_config)符合用户需求，可执行如下命令安装CRD。

      ```bash
      #（可选）--dry-run不实际创建任何资源，可以用来验证模板语法、检查生成的配置是否符合预期
      helm install mindcluster-crds mindcluster-crds-deploy-tool-{chart_version}.tgz --dry-run
      # 正式执行安装
      helm install mindcluster-crds mindcluster-crds-deploy-tool-{chart_version}.tgz
      ```

    - **自定义配置安装<a name="update_crd_values_before_install_crds"></a>**：若[CRD默认配置](#default_crds_yaml_install_config)不符合用户需求，请创建crds-values.yaml文件，将[CRD默认配置](#default_crds_yaml_install_config)的YAML文件内容复制到crds-values.yaml文件中，修改相关配置后执行如下命令：

      ```bash
      #（可选）--dry-run不实际创建任何资源，可以用来验证模板语法、检查生成的配置是否符合预期
      helm install mindcluster-crds mindcluster-crds-deploy-tool-{chart_version}.tgz -f crds-values.yaml --dry-run
      # 正式执行安装
      helm install mindcluster-crds mindcluster-crds-deploy-tool-{chart_version}.tgz -f crds-values.yaml
      ```

      回显示例如下，表示安装成功：

      ```output
      Release "mindcluster-crds" does not exist. Installing it now.
      NAME: mindcluster-crds
      LAST DEPLOYED: ...
      NAMESPACE: default
      STATUS: deployed
      REVISION: 1
      TEST SUITE: None
      ```

4. 使用Helm安装MindCluster应用组件的Release实例。
    > [!NOTE]
    >- **默认配置安装方式**会从昇腾镜像仓库下载应用组件的镜像。若用户节点无法连接互联网且本地未缓存镜像，可能会导致安装失败。
    >- 用户安装26.1.0版本组件时需注意：昇腾镜像仓库中，26.1.0版本的组件，镜像tag是`v26.1.0-ubuntu22.04`、`v26.1.0-alpinelatest`或`v26.1.0-openeuler24.03`，但26.1.0版本Helm工具的默认配置中，tag只指定了`v26.1.0`。若采用**默认配置安装**，安装时会因找不到镜像而报错，因此需使用**自定义配置安装**方式配置正确的tag。
    >- 除26.1.0版本必须采用**自定义配置安装**并配置正确的tag外，其余版本可按需选择**默认配置安装**或**自定义配置安装**。
    - **默认配置安装**：若[应用组件默认配置](#default_app_yaml_install_config)符合用户需求，可执行如下命令安装应用组件。

      ```bash
      #（可选）--dry-run不实际创建任何资源，可以用来验证模板语法、检查生成的配置是否符合预期
      helm install mindcluster mindcluster-deploy-tool-{chart_version}.tgz --dry-run
      # 正式执行安装
      helm install mindcluster mindcluster-deploy-tool-{chart_version}.tgz
      ```

      > [!NOTE]
      > 执行命令后，如果拉取镜像失败，可参考[Helm工具安装或升级组件时拉取镜像失败](https://gitcode.com/Ascend/mind-cluster/issues/1013)章节进行处理。

    - **自定义配置安装<a name="update_app_values_before_install_app"></a>**：若[应用组件默认配置](#default_app_yaml_install_config)不符合用户需求，请创建values.yaml文件，将[应用组件默认配置](#default_app_yaml_install_config)的YAML文件内容复制到values.yaml文件中，修改相关配置。例如，修改Ascend Device Plugin组件的镜像名、日志级别和离线热复位的配置示例如下：

        ```yaml
        ...
        ascend-device-plugin:
          enabled: true
          is310P1usoc: false
          volcanoType: true
          image:
            repository: "ascend-k8sdeviceplugin" # 修改Ascend Device Plugin镜像名
            tag: "v26.3.0"
            pullPolicy: "IfNotPresent"
          args: [ "device-plugin -volcanoType=true -presetVirtualDevice=true -logFile=/var/log/mindx-dl/devicePlugin/devicePlugin.log -logLevel=-1 --enable-healthz=true --healthz-address=11251 -hotReset=2" ] #日志级别改为Debug级别，开启离线热复位功能
        ...
        ```

      然后执行如下命令：

      ```bash
      #（可选）--dry-run不实际创建任何资源，可以用来验证模板语法、检查生成的配置是否符合预期
      helm install mindcluster mindcluster-deploy-tool-{chart_version}.tgz -f values.yaml --dry-run
      # 正式执行安装
      helm install mindcluster mindcluster-deploy-tool-{chart_version}.tgz -f values.yaml
      ```

      回显示例如下，表示安装成功：

      ```output
      Release "mindcluster" does not exist. Installing it now.
      NAME: mindcluster
      LAST DEPLOYED: ...
      NAMESPACE: default
      STATUS: deployed
      REVISION: 1
      TEST SUITE: None
      ```

5. 参考[组件状态确认](../03_confirming_status.md#ZH-CN_TOPIC_0000002479386390)章节确认组件安装状态。
6. 若组件状态异常，请检查安装配置是否正确，排查异常原因后重新安装。

   重新安装前执行如下命令卸载相关资源。

    ```bash
    helm uninstall mindcluster      # 卸载应用组件
    helm uninstall mindcluster-crds # 卸载CRD
    ```

## 默认配置

- CRD默认配置<a name="default_crds_yaml_install_config"></a>。
    > [!NOTE]
    >- 默认安装CRD的组件包括：Infer Operator、Volcano、Ascend Operator，Volcano版本为v1.9.0。
    >- 参数说明可参见[表1](#table15274931175241)。

   ```yaml
   ascend-operator-crds:
     enabled: true              # 安装ascend-operator组件的crd
   ascend-for-volcano-crds:
     enabled: true              # 安装ascend-for-volcano组件的crd
     volcanoVersion: "v1.9.0"   # volcano crd的版本
   infer-operator-crds:
     enabled: true              # 安装infer-operator组件的crd
   ```

- 应用组件默认配置<a name="default_app_yaml_install_config"></a>。
    > [!NOTE]
    >- 默认安装的组件包括：Ascend Device Plugin、Ascend Operator、Volcano、ClusterD、NodeD、NPU Exporter和Infer Operator，Volcano版本为v1.9.0。
    >- 默认不安装的组件包括：K8s RDMA Shared Dev Plugin、DPU Exporter和Ascend Dynamic Resource Allocation。
    >- Ascend Dynamic Resource Allocation组件与Ascend Device Plugin组件功能等价，均提供昇腾NPU设备的发现上报、分配与挂载能力，部署其中一种即可，因此默认安装Ascend Device Plugin组件、不安装Ascend Dynamic Resource Allocation组件。该组件要求K8s版本为1.36.x，低版本K8s集群请勿开启。若需要使用动态资源分配功能，请通过自定义配置将该组件的enabled设置为true，并建议同时将Ascend Device Plugin组件的enabled设置为false。
    >- 参数说明可参见[表2](#table15274931175242)和[表3](#table15274931175243)，其中[表3](#table15274931175243)中的参数未在下方YAML配置中展示，用户可根据实际情况新增或修改。
    >- 26.1.0版本中，tag字段默认值为`v26.1.0`，不带`-openeuler24.03`、`-ubuntu22.04`或`-alpinelatest`后缀，与昇腾镜像仓库中的镜像tag不一致，直接使用默认值可能导致镜像拉取失败。可将其配置为`v26.1.0-openeuler24.03`、`v26.1.0-ubuntu22.04`、`v1.9.0-v26.1.0-alpinelatest`等带后缀的tag。

   ```yaml
   # 安装应用组件时的默认YAML配置如下
   clusterd:
     enabled: true                                                         # 安装ClusterD组件
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/clusterd"   # ClusterD组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03"或"v26.3.0-ubuntu22.04"
       tag: "v26.3.0-openeuler24.03"                                                      # ClusterD组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                          # ClusterD组件镜像拉取策略，请根据实际情况修改

   noded:
     enabled: true                                                         # 安装NodeD组件
     enabledStorageCheck: ""                                                # 开启的共享存储故障检测类型，为空表示不开启
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/noded"      # NodeD组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03"或"v26.3.0-ubuntu22.04"
       tag: "v26.3.0-openeuler24.03"                                                      # NodeD组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                          # NodeD组件镜像拉取策略，请根据实际情况修改

   npu-exporter:
     enabled: true                                                         # 安装NPU Exporter组件
     is310P1usoc: false                                                    # false表示产品不是Atlas 200I SoC A1核心板
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/npu-exporter" # NPU Exporter组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03"或"v26.3.0-ubuntu22.04"
       tag: "v26.3.0-openeuler24.03"                                                      # NPU Exporter组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                          # NPU Exporter组件镜像拉取策略，请根据实际情况修改

   dpu-exporter:
     enabled: false                                                         # false表示不安装DPU Exporter
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/dpu-exporter" # DPU Exporter组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03-arm64"或"v26.3.0-ubuntu22.04-arm64"
       tag: "v26.3.0-openeuler24.03-arm64"                                   # DPU Exporter组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                          # DPU Exporter组件镜像拉取策略，请根据实际情况修改

   ascend-operator:
     enabled: true                                                         # 安装Ascend Operator组件
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-operator" # Ascend Operator组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03"或"v26.3.0-ubuntu22.04"
       tag: "v26.3.0-openeuler24.03"                                                      # Ascend Operator组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                          # Ascend Operator组件镜像拉取策略，请根据实际情况修改

   ascend-for-volcano:
     enabled: true                                                         # 安装Volcano组件
     volcanoVersion: "v1.9.0"                                              # 设置要安装的Volcano版本
     scheduler:
       image:
         repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/vc-scheduler"      # Volcano Scheduler组件镜像名，请根据实际情况修改
         # 昇腾镜像仓库镜像tag为"v1.9.0-v26.3.0-openeuler24.03"或"v1.9.0-v26.3.0-alpinelatest"
         tag: "v1.9.0-v26.3.0-openeuler24.03"                                                      # Volcano Scheduler组件镜像标签
         pullPolicy: "IfNotPresent"                                                 # Volcano Scheduler组件镜像拉取策略
     controller:
       image:
         repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/vc-controller-manager" # Volcano Controller组件镜像名，请根据实际情况修改
         # 昇腾镜像仓库镜像tag为"v1.9.0-v26.3.0-openeuler24.03"或"v1.9.0-v26.3.0-alpinelatest"
         tag: "v1.9.0-v26.3.0-openeuler24.03"                                                          # Volcano Controller组件镜像标签，请根据实际情况修改
         pullPolicy: "IfNotPresent"                                                     # Volcano Controller组件镜像拉取策略

   infer-operator:
     enabled: true                                                         # 安装Infer Operator组件
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/infer-operator" # Infer Operator组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03"或"v26.3.0-ubuntu22.04"
       tag: "v26.3.0-openeuler24.03"                                                      # Infer Operator组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                          # Infer Operator组件镜像拉取策略，请根据实际情况修改

   ascend-device-plugin:
     enabled: true                                                         # 安装Ascend Device Plugin组件
     is310P1usoc: false                                                    # false表示产品不是Atlas 200I SoC A1核心板
     volcanoType: true                                                     # true表示使用Volcano进行调度，请根据实际情况修改
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-k8sdeviceplugin" # Ascend Device Plugin组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03"或"v26.3.0-ubuntu22.04"
       tag: "v26.3.0-openeuler24.03"                                                      # Ascend Device Plugin组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                          # Ascend Device Plugin组件镜像拉取策略，请根据实际情况修改

   k8s-rdma-shared-dev-plugin:
     enabled: false                                                           # false表示不安装K8s RDMA Shared Dev Plugin组件
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/k8s-rdma-shared-dp" # K8s RDMA Shared Dev Plugin组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03-arm64"或"v26.3.0-ubuntu22.04-arm64"
       tag: "v26.3.0-openeuler24.03-arm64"                                                           # K8s RDMA Shared Dev Plugin组件镜像标签，请根据实际情况修改
       pullPolicy: "IfNotPresent"                                                  # K8s RDMA Shared Dev Plugin组件镜像拉取策略，请根据实际情况修改

   ascend-dynamic-resource-allocation:
     enabled: false                                                          # false表示不安装Ascend Dynamic Resource Allocation组件，该组件要求K8s版本为1.36.x
     image:
       repository: "swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-dra"   # Ascend Dynamic Resource Allocation组件镜像名，请根据实际情况修改
       # 昇腾镜像仓库镜像tag为"v26.3.0-openeuler24.03"或"v26.3.0-ubuntu22.04"
       tag: "v26.3.0-openeuler24.03"                                                        # Ascend Dynamic Resource Allocation组件镜像标签，请根据实际情况修改，需根据节点操作系统选择带对应后缀的tag
       pullPolicy: "IfNotPresent"                                            # Ascend Dynamic Resource Allocation组件镜像拉取策略，请根据实际情况修改
   ```

> [!NOTE]
> Ascend DRA的故障检测及按健康状态筛选物理整卡当前为概念验证（POC）特性。

启用Ascend Dynamic Resource Allocation后，Helm随组件创建两个DeviceClass。`npu-chip-healthy.huawei.com`用于筛选芯片健康的物理整卡，`npu-all-healthy.huawei.com`用于筛选芯片和网络均健康的物理整卡。安装Ascend DRA后，请参见[组件状态确认](../03_confirming_status.md#ZH-CN_TOPIC_0000002511426342)，检查两个DeviceClass是否已创建以及ResourceSlice是否已上报。

Helm安装使用Ascend DRA镜像内置的故障码表。DRA启动故障检测时，从`/usr/local/faultCode.json`读取一次故障码表。如需挂载自定义故障码表，请参见手动安装中的[通过ConfigMap挂载故障码表](../../05_developer_guide/00_installation_deployment/00_manual_installation/13_ascend_dynamic_resource_allocation.md#section_dra_fault_code_configmap)。自定义故障码表的文件格式和分组示例请参见[使用faultCode.json配置故障级别](../../04_usage/04_fault_detection_and_diagnosis/03_configuration/03_chip_faults.md#zh-cn_topic_0000001951258609_section112139052513)。

>[!NOTE]
>若K8s安装时通过`--root-dir`参数（或kubelet配置文件中的`rootDirectory`字段）自定义了kubelet根目录，kubelet会将Pod资源socket放置于`<kubelet根目录>/pod-resources`目录，默认挂载的`/var/lib/kubelet/pod-resources`下将找不到该socket。Helm部署工具暂未开放该目录的配置项，使用Helm安装后，需手动修改Ascend Device Plugin的DaemonSet：将`pod-resource`卷的`hostPath`改为`<kubelet根目录>/pod-resources`，`mountPath`保持`/var/lib/kubelet/pod-resources`不变。`device-plugin`卷默认为`/var/lib/kubelet/device-plugins`，不受`--root-dir`影响，无需修改。
>
>以kubelet根目录`/data/kubelet`为例，执行`kubectl -n kube-system edit daemonset ascend-device-plugin-daemonset`（Atlas 200I SoC A1核心板对应的DaemonSet名称为`ascend-device-plugin3-daemonset-310p-1usoc`），修改示例如下：
>
>```yaml
>volumes:
>  - name: pod-resource
>    hostPath:
>      path: /data/kubelet/pod-resources
>```

## 参数说明

**表 1** CRD的可配置参数说明
<a name="table15274931175241"></a>
<table>
<thead align="left">
  <tr>
    <th class="cellrowborder" valign="center" width="20%" id="mcps1.2.51.1"><p>CRD所属组件</p></th>
    <th class="cellrowborder" valign="center" width="30%" id="mcps1.2.5.1.2"><p>参数名称</p></th>
    <th class="cellrowborder" valign="center" width="20%" id="mcps1.2.5.1.2"><p>取值类型</p></th>
    <th class="cellrowborder" valign="center" width="30%" id="mcps1.2.5.1.3"><p>说明</p></th>
  </tr>
</thead>
<tbody>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>Ascend Operator</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-operator-crds.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Ascend Operator组件的CRD。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" rowspan="2" valign="center" headers="mcps1.2.5.1.1 "><p>Volcano</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-for-volcano-crds.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Volcano组件的CRD。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-for-volcano-crds.volcanoVersion</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p><p>string</p><ul><li>v1.9.0</li><li>v1.12.0</li><li>v1.15.0</li></ul></p><p>默认值为v1.9.0</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>选择Volcano版本。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>Infer Operator</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>infer-operator-crds.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Infer Operator组件的CRD。</p></td>
  </tr>
</tbody>
</table>

**表 2** 组件的可配置参数说明
<a name="table15274931175242"></a>
<table>
<thead align="left">
  <tr>
    <th class="cellrowborder" valign="center" width="20%" id="mcps1.2.51.1"><p>所属组件</p></th>
    <th class="cellrowborder" valign="center" width="30%" id="mcps1.2.5.1.2"><p>参数名称</p></th>
    <th class="cellrowborder" valign="center" width="20%" id="mcps1.2.5.1.2"><p>取值类型</p></th>
    <th class="cellrowborder" valign="center" width="30%" id="mcps1.2.5.1.3"><p>说明</p></th>
  </tr>
</thead>
<tbody>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>ClusterD</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>clusterd.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用ClusterD组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" rowspan="2" valign="center" headers="mcps1.2.5.1.1 "><p>NodeD</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>noded.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用NodeD组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>noded.enabledStorageCheck</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>默认值为空</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>开启的共享存储故障检测类型，值域包括""、"dpc"、"dtfs"、"dpc,dtfs"、"container-snapshot"。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" rowspan="2" valign="center" headers="mcps1.2.5.1.1 "><p>NPU Exporter</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>npu-exporter.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用NPU Exporter组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>npu-exporter.is310P1usoc</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为false</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示产品为Atlas 200I SoC A1核心板。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>DPU Exporter</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>dpu-exporter.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为false</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用DPU Exporter组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>Ascend Operator</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-operator.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Ascend Operator组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" rowspan="2" valign="center" headers="mcps1.2.5.1.1 "><p>Volcano</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-for-volcano.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Volcano组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-for-volcano.volcanoVersion</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>取值包括：<ul><li>v1.9.0</li><li>v1.12.0</li><li>v1.15.0</li></ul></p><p>默认值为v1.9.0</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>选择启用的Volcano版本。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>Infer Operator</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>infer-operator.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Infer Operator组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" rowspan="3" valign="center" headers="mcps1.2.5.1.1 "><p>Ascend Device Plugin</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-device-plugin.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Ascend Device Plugin组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-device-plugin.is310P1usoc</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为false</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示产品为Atlas 200I SoC A1核心板。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-device-plugin.volcanoType</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为true</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示使用Volcano进行调度。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>K8s RDMA Shared Dev Plugin</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>k8s-rdma-shared-dev-plugin.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为false</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用K8s RDMA Shared Dev Plugin组件。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>Ascend Dynamic Resource Allocation</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>ascend-dynamic-resource-allocation.enabled</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>bool</p><p>默认值为false</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>设置为true表示启用Ascend Dynamic Resource Allocation组件。该组件要求K8s版本为1.36.x，低版本K8s集群请勿开启。</p></td>
  </tr>
</tbody>
</table>

**表 3** 组件的其他可配置参数
<a name="table15274931175243"></a>
<table>
<thead align="left">
  <tr>
    <th class="cellrowborder" valign="center" width="30%" id="mcps1.2.51.1"><p>参数名称</p></th>
    <th class="cellrowborder" valign="center" width="20%" id="mcps1.2.5.1.2"><p>取值范围</p></th>
    <th class="cellrowborder" valign="center" width="50%" id="mcps1.2.5.1.3"><p>说明</p></th>
  </tr>
</thead>
<tbody>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.args</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string array</p><p>不设置或设置为""则使用组件默认启动命令。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的启动命令。</p><p>若用户为开启组件某些功能需要修改启动命令（如ascend-device-plugin开启热复位等），请自行设置此参数。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.image.repository</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><ul><li>设置为""则使用组件默认镜像名。</li><li>不设置则默认配置为昇腾镜像仓库地址。</li></ul></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的镜像仓库地址或镜像名。</p><p>若使用昇腾镜像仓库地址，需保证节点能够正常访问互联网，否则会因缺乏镜像导致部署后组件状态异常。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.image.tag</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>不设置或设置为""则使用组件默认镜像tag。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的镜像版本标签。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.image.pullPolicy</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>取值为：<ul><li>IfNotPresent</li><li>Always</li><li>Never</li></ul></p><p>设置为""则使用组件默认镜像拉取策略。</p><p>不填则默认为IfNotPresent。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的镜像拉取策略。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.resources.requests.memory</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>不设置或设置为""则使用组件默认内存请求大小。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的请求内存大小，如"512Mi"。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.resources.requests.cpu</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>不设置或设置为""则使用组件默认CPU请求大小。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的请求CPU大小，如"500m"。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.resources.limits.memory</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>不设置或设置为""则使用组件默认内存限制大小。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的内存限制大小，如"1Gi"。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>&lt;component&gt;.resources.limits.cpu</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>string</p><p>不设置或设置为""则使用组件默认CPU限制大小。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.3 "><p>表示组件的CPU限制大小，如"1000m"。</p></td>
  </tr>
</tbody>
</table>

>[!NOTE]
> 表3中`<component>`取值为：clusterd、noded、npu-exporter、dpu-exporter、ascend-operator、**ascend-for-volcano.scheduler**、**ascend-for-volcano.controller**、infer-operator、ascend-device-plugin、k8s-rdma-shared-dev-plugin、ascend-dynamic-resource-allocation。以clusterd为例，`<component>.image.repository` 替换为 `clusterd.image.repository`，依此类推。

**表 4** Helm部署工具压缩包文件列表说明
<a name="table15274931175244"></a>
<table>
<thead align="left">
  <tr>
    <th class="cellrowborder" valign="center" width="20%" id="mcps1.2.51.1"><p>文件名</p></th>
    <th class="cellrowborder" valign="center" width="30%" id="mcps1.2.5.1.2"><p>文件用途</p></th>
    <th class="cellrowborder" valign="center" width="30%" id="mcps1.2.5.1.2"><p>说明</p></th>
  </tr>
</thead>
<tbody>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>mindcluster-crds-deploy-tool-{chart_version}.tgz</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>Helm Chart打包文件，用于在K8s集群中部署和管理MindCluster各组件所需的CRD部署工具。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>用户可配置的安装参数说明可参见<a href="#table15274931175241">表1</a>。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>mindcluster-deploy-tool-{chart_version}.tgz</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>Helm Chart打包文件，用于在K8s集群中部署和管理MindCluster项目各组件的部署工具。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>用户可配置的安装参数说明可参见<a href="#table15274931175242">表2</a>和<a href="#table15274931175243">表3</a>。</p></td>
  </tr>
  <tr>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.1 "><p>helm_tool.sh</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 "><p>作用包括：<ul><li><p>给各组件资源添加Helm元数据的脚本。</p></li><li>删除Ascend Device Plugin组件26.1.0版本前的DaemonSet资源</li></ul></p><p>仅在升级时使用。</p></td>
    <td class="cellrowborder" valign="center" headers="mcps1.2.5.1.2 ">脚本会为以下资源打上Helm元数据，包括：<ul><li>Ascend Operator组件相关资源</li><li>Ascend Device Plugin组件相关资源</li><li>Volcano组件相关资源</li><li>ClusterD组件相关资源</li><li>NodeD组件相关资源</li><li>NPU Exporter组件相关资源</li><li>DPU Exporter组件相关资源</li><li>Infer Operator组件相关资源</li><li>K8s RDMA Shared Dev Plugin组件相关资源</li><li>Ascend Dynamic Resource Allocation组件相关资源</li><li>命名空间，包括"mindx-dl"和"cluster-system"</li></ul></td>
  </tr>
</tbody>
</table>

 > [!NOTE]
 > {chart_version}表示Helm Chart版本，与MindCluster组件版本保持一致。
