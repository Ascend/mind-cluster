# Upgrade

This section describes the version upgrade process of ascend-fd-tk.

1. Upgrade the wheel package.

   - If the tool version in the current environment differs from the upgrade version, directly use the `--upgrade` parameter to upgrade the tool.

        ```bash
        pip3 install --upgrade ascend_faultdiag_toolkit-{version}-py3-none-any.whl
        ```

   - If the tool version in the current environment is the same as the upgrade version, use the `--force-reinstall` parameter to upgrade the tool.

        ```bash
        pip3 install --force-reinstall ascend_faultdiag_toolkit-{version}-py3-none-any.whl
        ```

    The output is as follows, indicating that the upgrade is successful.

    ```output
    Successfully installed ascend-faultdiag-toolkit-{version}
    ```

2. View the version information.

    ```bash
    ascend-fd-tk about
    ```

    The output is as follows, indicating that the upgrade is successful.

    ```output
    MindCluster ascend-faultdiag-toolkit version: {version}
    ```
