# 升级

本章节介绍ascend-fd-tk工具的版本升级流程。

1. 升级Whl包

   - 若当前环境工具版本与升级版本不一致，直接使用 `--upgrade` 参数升级工具：

    ```bash
    pip3 install --upgrade ascend_faultdiag_toolkit-{version}-py3-none-any.whl
    ```

   - 若当前环境工具版本与升级版本一致，使用 `--force-reinstall` 参数升级工具：

    ```bash
    pip3 install --force-reinstall ascend_faultdiag_toolkit-{version}-py3-none-any.whl
    ```

    回显示例如下，说明升级成功。

    ```output
    Successfully installed ascend-faultdiag-toolkit-{version}
    ```

2. 查看版本信息。

    ```bash
    ascend-fd-tk about
    ```

    回显示例如下，说明升级成功。

    ```output
    MindCluster ascend-faultdiag-toolkit诊断工具版本：{version}
    ```
