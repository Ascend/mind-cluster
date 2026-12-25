# MindCluster PR 前冒烟

前冒烟用 Python `unittest` 验证 PR 涉及的组件和基础功能。

## 目录和公共方法

- [cases/](cases/) 按一级、二级、三级领域存放新用例。[cases/testcases/](cases/testcases/) 保留原有的部署、调度、训练和恢复场景。
- [set_env.py](set_env.py) 在 Python 导入时读取环境变量。[tools/](tools/) 提供公共方法。

| tools 下的文件 | 用途 |
| --- | --- |
| `ssh_client.py`、`command_tools.py` | 通过 SSH 执行命令。用 `execute_command` 获取退出码和输出，要求命令成功时用 `run_checked`。 |
| `node_client.py`、`cluster_client.py` | 建立节点连接，提供集群命令入口。 |
| `common.py`、`component_deploy/` | 识别架构、选择安装包、构建镜像、部署和恢复组件。 |
| `kubernetes_tools.py`、`job_tools.py` | 操作 Kubernetes 资源，检查 Pod、运行镜像、作业落点和通信表。 |
| `training_tools.py`、`kwok/` | 前者读取训练日志，后者模拟节点和故障。 |

## 怎么写用例

参考 [unittest 骨架](case_templates/example_case.py)。在 `setUp` 准备资源，在 `test_*` 执行操作并断言。每创建一个资源就用 `self.addCleanup(清理函数, 参数)` 登记清理，后续步骤失败也能回收。多条用例共享的资源放在 `setUpClass`，用 `addClassCleanup` 回收。

[NodeD](cases/component_apply/yaml_deployment/noded/noded_deploy.py) 是部署专用示例。[deploy_for_test](cases/component_apply/yaml_deployment/common.py) 已封装日构检查、组件部署、结果校验和恢复登记。

## 本地测试

在 Linux 测试机的仓库根目录执行，使用 Bash 和 Python 3.10+，安装 `paramiko` 和 `PyYAML`。

### 1. 准备构建产物/冒烟包文件（安装部署/参数校验用例需要）

| 场景 | 需要准备什么 |
| --- | --- |
| YAML 部署 | 把本轮同架构的 ZIP 放在 `$HOME/presmoke-packages/` 顶层，例如 `Ascend-mindxdl-noded_26.3.0_linux-aarch64.zip`。同一组件只放一份。 |
| 启动参数校验 | 本次构建的可执行文件及依赖，如 `component/noded/output/noded`。也可从 ZIP 解压。直接测参数解析时无需部署清单。 |
| 设备发现 | 在已部署的节点上用 `npu-smi` 和 `kubectl` 查询设备和上报信息，无需准备安装包。 |
| 调度、训练、推理 | 使用已部署的集群，按用例准备任务 YAML、镜像及必要的模型和数据。 |

### 2. 设置环境变量

在同一个终端按需设置。直接在本机校验启动参数或只读查询设备时，下面两组都可以跳过。

**使用 SSH 执行命令时**，设置登录信息。下面以测试机 SSH 回连本机为例。

```bash
export ipv4_address=192.0.2.10  # 示例，请替换为测试机本机的 IPv4 地址
export username=xxx    # 本机 SSH 登录用户，默认使用当前用户
export password=xxx             # 隐藏输入，避免将密码写入命令历史
```

**运行独立 YAML 部署用例时**，除 SSH 信息外，还要设置以下目录。

```bash
export PR_OUTPUT_DIR=/home/update/cluster       # 构建产物存放目录
export BACKUP_YAML_DIR=/home/update/yamls       # 冒烟YAML备份目录
export MIND_CLUSTER_YAML_DIR=/workspace/yamls   # 组件部署YAML工作目录
cp "$BACKUP_YAML_DIR"/*.yaml "${MIND_CLUSTER_YAML_DIR:?}/"
```

### 3. 执行用例

以NodeD的安装部署用例为例。确认 SSH、kubectl 和 Docker 指向同一台空闲测试机。安装器会重建 `/workspace/dlPackage` 和 `/workspace/dlDeployPackages` 下对应组件的目录。

```bash
# 只测 某一个用例
python3 -m unittest discover -s presmoke/cases/component_apply/yaml_deployment/noded -p "*.py" -v

# 测全部独立部署用例
python3 -m unittest discover -s presmoke/cases/component_apply/yaml_deployment -p "*_deploy.py" -v
```

`-s` 指定用例目录，`-p` 匹配文件名。不要在整个 `cases/` 上匹配 `*.py`，部分旧脚本导入时就会连接集群。结束后核对执行条数、测试结果和日构恢复情况。
