# 安装

本章节介绍ascend-fd-tk工具的安装，涵盖获取Whl包、安装Whl包与验证安装三个步骤。

## 安装前必读

- ascend-fd-tk工具要求Python版本不低于3.8，安装前请检查Python版本是否满足要求。
- 安装前请检查磁盘剩余空间是否充足（建议5GB以上）。
- 安装前请确认网络连接正常，安装过程需联网下载三方依赖库。
- 安装过程已声明相关三方库依赖，并验证了最低兼容版本。
- Windows上安装步骤与Linux类似，请参考以下步骤（Linux执行unzip命令解压，Windows手动解压）。Windows系统上使用工具是beta特性，不建议在正式环境中使用。

## 安装步骤

### 1. 获取Whl包

请参考本章获取所需软件包，下载二进制软件即表示您同意《[软件许可协议2.0](https://www.hiascend.com/legal/softlicense)》的条款和条件，下载源码软件即表示您同意Apache License Version 2.0的条款和条件。

通过以下任意一种方式获取Whl包。

**方式1：从发行版本下载**

| 软件包                                                | 子文件                                                          | 说明          | 链接                                                         |
|-------------------------------------------------------|-----------------------------------------------------------------|-------------|--------------------------------------------------------------|
| `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip` | `ascend_faultdiag_toolkit-{version}-py3-none-any.whl`          | 链路故障诊断组件安装包 | [下载链接](https://gitcode.com/Ascend/mind-cluster/releases/v26.2.0) |

>[!NOTE]
>
> - `{version}` 为软件包版本号，默认为最新版本。
> - `{arch}` 为软件包架构，分为x86_64 和 aarch64，请根据实际需要修改，可通过 `arch` 命令查看。
> - ascend-fd-tk Whl包不区分架构。
> - 为防止软件包在传递过程中或存储期间被恶意篡改，建议校验软件包的SUM值。如需对软件包进行 SUM 值校验，请参见[软件包 SUM 值校验](#参考)。

解压获取Whl包：

```bash
# 解压
unzip Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip
# 获取 Whl 包：ascend_faultdiag_toolkit-{version}-py3-none-any.whl
```

**方式2：源码编译生成**

使用pip安装编译所需三方依赖库：

```bash
pip3 install 'setuptools>=60.3.0' 'wheel>=0.45.1'
```

克隆源码并编译打包：

```bash
git clone https://gitcode.com/Ascend/mind-cluster.git
cd mind-cluster/component/ascend-faultdiag/toolkit_src
# 指定版本号，编译打包
python3 setup.py --version {version} bdist_wheel
```

>[!NOTE]
>
> - `{version}` 为版本号，需替换为实际版本，例：`1.0.0`。`setuptools`会尝试解析这个字符串，如果它检测到非标准的格式（如前缀v），它通常会自动剥离这个前缀，将其规范化为标准的版本号格式。
> - 根据Wheel标准生成Whl包名称：`ascend_faultdiag_toolkit-{version}-py3-none-any.whl`，例：`ascend_faultdiag_toolkit-1.0.0-py3-none-any.whl`。

生成的Whl包位于 `dist/` 目录下：

```text
dist/ascend_faultdiag_toolkit-{version}-py3-none-any.whl
```

### 2. 安装Whl包

安装如下三方依赖库，安装过程中会自动联网下载所需的三方依赖库。

| 依赖 | 版本要求 | 用途 |
|------|----------|------|
| `paramiko` | \>= 3.0.0 | SSH 在线采集 |
| `scp` | \>= 0.14.0 | 远程文件传输（用于 BMC 日志获取） |
| `cryptography` | \>= 41.0.0 | 连接配置加密 |
| `openpyxl` | \>= 3.1.0 | `.xlsx` 文件解析、Excel 报告生成 |

执行安装操作：

```bash
pip3 install ascend_faultdiag_toolkit-{version}-py3-none-any.whl
```

安装成功回显示例：

```output
Successfully installed ascend-faultdiag-toolkit-{version}
```

### 3. 验证安装

执行 `about` 命令查看版本信息，若执行成功并回显 `MindCluster ascend-faultdiag-toolkit诊断工具版本：{version}`，则说明安装成功。

```bash
ascend-fd-tk about
```

## 参考

**软件包SUM值校验步骤**：

1. 下载[Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip.sha256sum](https://gitcode.com/Ascend/mind-cluster/releases/v26.2.0)文件。

2. 将 `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip.sha256sum` 和 `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip` 放置到同一目录，执行以下命令进行校验。

    ```bash
    sha256sum -c Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip.sha256sum
    ```

3. 校验结果。

    回显示例如下，即代表软件包校验通过。

    ```output
    Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip: OK
    ```
