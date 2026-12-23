# Ascend ClusterOps Agent部署准备

## 获取软件包

1. 在<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/00_obtaining_software_packages.md#下载软件包" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/00_obtaining_software_packages.md#下载软件包">下载软件包</a>表中找到`Agent Core / Node Collector / Kubectl Plugin`一行，单击“获取链接”，下载与集群所用MindCluster版本配套的软件包。
2. 解压软件包，进入包含`agent-core.yaml`、`node-collector.yaml`和`kubectl-plugin/`的目录。

## 准备共用镜像

Agent Core和Node Collector共用`ascend-clusterops-agent`镜像。以下以`v26.3.0`为例，请使用与软件包配套的镜像标签。

目标节点包括运行Agent Core的管理节点和运行Node Collector的NPU计算节点。

若所有目标节点均能访问昇腾镜像仓库，推荐直接拉取镜像，无需自行构建或手动分发。如不确定各节点可访问的仓库，请向集群管理员确认。

请在同一Bash终端中设置和使用`IMAGE`（用于保存镜像地址，赋值后无回显）。

| 目标节点的网络条件 | 操作顺序 |
| --- | --- |
| 均可从昇腾镜像仓库拉取 | [设置镜像地址](#方式一-从昇腾镜像仓库拉取) → [更新部署清单](#更新部署清单) |
| 只能从私有镜像仓库拉取 | [拉取镜像](#方式一-从昇腾镜像仓库拉取)或[自行构建](#方式二-自行构建镜像) → [推送到私有镜像仓库](#通过私有镜像仓库分发) → [更新部署清单](#更新部署清单) |
| 无法从镜像仓库拉取 | [拉取镜像](#方式一-从昇腾镜像仓库拉取)或[自行构建](#方式二-自行构建镜像) → [手动上传并导入](#手动上传到各节点) → [更新部署清单](#更新部署清单) |

### 方式一 从昇腾镜像仓库拉取

按<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#table981217243412" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#L656">表 3 镜像列表</a>中`Agent Core/Node Collector`一行的镜像名称和标签，设置完整镜像地址：

```shell
IMAGE=swr.cn-south-1.myhuaweicloud.com/ascendhub/ascend-clusterops-agent:v26.3.0
```

若各目标节点可直接拉取镜像，请跳至[更新部署清单](#更新部署清单)。如需推送到私有仓库或手动上传，请在已安装Docker且可联网的环境中执行以下命令：

```shell
docker pull "$IMAGE"
```

回显包含`Digest: sha256:`时，表示拉取成功，可继续[分发镜像](#分发镜像)。

### 方式二 自行构建镜像

请在已安装Docker且可联网的环境中执行以下操作：

1. 在构建镜像的主机和目标节点上分别执行`uname -m`，确认CPU架构一致后，用输出值（`x86_64`或`aarch64`）替换文件名中的`{arch}`。
2. 从[MindCluster发布页](https://gitcode.com/Ascend/mind-cluster/releases)下载`Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip`（`{version}`为与Agent配套的软件包版本号，如`26.3.0`），解压后将`ascend_faultdiag-*.whl`放到`Dockerfile`所在目录。
3. 将<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#table998719467243" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#L468">表 2 各组件镜像制作命令</a>中`Agent Core/Node Collector`一行的`{tag}`替换为镜像标签（如`v26.3.0`），在`Dockerfile`所在目录中执行该行的构建命令。
4. 构建成功后，将`IMAGE`设为构建命令中`-t`指定的镜像名称和标签：

   ```shell
   IMAGE=ascend-clusterops-agent:v26.3.0
   ```

## 分发镜像

### 节点可直接拉取镜像

若各目标节点均可访问镜像所在的仓库，直接使用完整镜像地址[更新部署清单](#更新部署清单)，部署时由各节点拉取镜像。

### 通过私有镜像仓库分发

向私有镜像仓库管理员获取仓库地址和项目名，确认当前账号有推送权限、各目标节点有拉取权限。

沿用拉取或构建时设置的`IMAGE`，将`TARGET`替换为实际镜像地址（`仓库地址/项目名/镜像名:标签`）：

```shell
TARGET=registry.example.com/team/ascend-clusterops-agent:v26.3.0
docker login "${TARGET%%/*}"
docker tag "$IMAGE" "$TARGET"
docker push "$TARGET"
IMAGE="$TARGET"
```

推送成功后，回显包含`digest: sha256:`，请使用`IMAGE`指向的私有仓库地址[更新部署清单](#更新部署清单)。

### 手动上传到各节点

1. 按<a href="https://gitcode.com/Ascend/mind-cluster/blob/cea77fec3fa878c536a097c9376818622dd12ffc/docs/zh/scheduling/05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#section106851195114" data-href="../../05_developer_guide/00_installation_deployment/00_manual_installation/01_preparing_for_installation.md#L374">制作镜像</a>步骤5的第1、2项保存镜像并上传到各目标节点，将示例中的NodeD镜像名替换为`$IMAGE`，tar包名统一替换为`ascend-clusterops-agent.tar`。
2. 执行`kubectl get nodes -o wide`，根据各目标节点`CONTAINER-RUNTIME`列的前缀选择导入方式：
   - `docker://` → [使用Docker导入镜像](#使用docker导入镜像)
   - `containerd://` → [使用containerd导入镜像](#使用containerd导入镜像)
3. 各目标节点均完成导入后，回到设置`IMAGE`的终端[更新部署清单](#更新部署清单)。

#### 使用Docker导入镜像

以root用户登录目标节点，在tar包所在目录执行以下命令：

```shell
docker load < ascend-clusterops-agent.tar
```

导入成功后，回显包含`Loaded image:`。

#### 使用containerd导入镜像

以root用户登录目标节点，在tar包所在目录执行以下命令，将镜像导入`k8s.io`命名空间：

```shell
ctr -n k8s.io images import ascend-clusterops-agent.tar
ctr -n k8s.io images list -q | grep 'ascend-clusterops-agent'
```

回显中应包含导入的镜像名称和标签。

## 更新部署清单

在包含`agent-core.yaml`和`node-collector.yaml`的目录中执行以下命令，更新两份清单中的镜像地址：

```shell
sed -i -E "s|^([[:space:]]*image:).*|\1 $IMAGE|" agent-core.yaml node-collector.yaml
grep 'image:' agent-core.yaml node-collector.yaml
```

预期输出两行，两份清单中的`image:`均指向`IMAGE`指定的镜像。

返回<a href="https://gitcode.com/Ascend/mind-cluster/blob/dea249b73b507c41e04e456da87140b7ba6e4f83/docs/zh/scheduling/04_usage/14_clusterops_agent/quick_start.md#步骤2-部署组件" data-href="./quick_start.md#步骤2-部署组件">步骤2 部署组件</a>。
