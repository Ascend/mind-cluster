# 升级

本章节介绍ascend-fd的升级操作。

1. 获取新的软件包 `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip`，获取方式请参见[获取软件包](01_installation.md#获取软件包)。

2. 下载并解压软件包 `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip`。

3. 执行以下命令安装新的软件包。

    ```shell
    pip3 install --upgrade ascend_faultdiag-{version}-py3-none-linux_{arch}.whl --log ~/.ascend_faultdiag/install.log
    ```

    > [!NOTE]
    >
    > - `{version}`为ascend-fd版本。
    > - `{arch}`为软件包架构，分为x86_64和aarch64，请根据实际需要修改，可通过`arch`命令查看。
    > - 如果版本号相同，可以使用`--force-reinstall`参数强制重新安装。
    > - 请确保没有未完成的清洗或诊断任务。

4. 执行以下命令验证升级是否成功。

    ```shell
    ascend-fd version
    ```

    回显新的版本号即表示升级成功：

    ```output
    ascend-fd v26.3.0
    ```

    若升级失败，请参考[卸载指南](03_uninstallation.md)进行卸载，然后参考[安装指南](01_installation.md)重新进行安装。
