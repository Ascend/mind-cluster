# Upgrade

This section describes how to upgrade ascend-fd.

1. Obtain the new software package `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip`. For details about how to obtain the software package, see the [Obtaining the Software Package](01_installation.md#obtaining-the-software-package).

2. Download and decompress `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip`.

3. Run the following command to install the new software package.

    ```shell
    pip3 install --upgrade ascend_faultdiag-{version}-py3-none-linux_{arch}.whl --log ~/.ascend_faultdiag/install.log
    ```

    > [!NOTE]
    >
    > - `{version}` is the ascend-fd version.
    > - `{arch}` is the software package architecture, which can be `x86_64` or `aarch64`. Modify it based on the actual requirement. You can run the `arch` command to view it.
    > - If the version number is the same, you can use the `--force-reinstall` parameter to force reinstallation.
    > - Ensure that no parsing or diagnosis task is in progress.

4. Run the following command to verify whether the upgrade is successful.

    ```shell
    ascend-fd version
    ```

    If the new version number is displayed, the upgrade is successful:

    ```output
    ascend-fd v26.3.0
    ```

    If the upgrade fails, refer to the [uninstallation guide](03_uninstallation.md) to uninstall it, and then refer to the [installation guide](01_installation.md) to reinstall it.
