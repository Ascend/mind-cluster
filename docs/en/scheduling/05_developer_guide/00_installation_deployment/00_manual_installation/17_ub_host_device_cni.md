# UB Host Device CNI

UB Host Device CNI is installed as a binary in the CNI plugin directory of each compute node and does not require a separate Pod. Install this plugin when RoCE NICs are used for containerized networking.

## Prerequisites

- See [Obtaining Software Packages](./00_obtaining_software_packages.md) to obtain the UB Host Device CNI package that matches the node CPU architecture, and decompress it to obtain the `ub-host-device` binary. To compile from source, see [Setting Up the Development and Compilation Environment](../../04_development_environment.md) to prepare the environment, and run the following commands in the source root directory. The output is located in `component/ub-host-device-cni/output/ub-host-device`.

    ```shell
    cd component/ub-host-device-cni
    bash build/build.sh
    ```

## Procedure

1. Distribute `ub-host-device` to all compute nodes running 1825 services, and run the following commands as the `root` user in the directory where the binary is located.

    ```shell
    cp ub-host-device /opt/cni/bin/ub-host-device
    chmod 0755 /opt/cni/bin/ub-host-device
    ```

    `/opt/cni/bin` must be the same CNI binary directory used by Multus and the container runtime.

2. Verify that the binary is installed.

    ```shell
    ls -l /opt/cni/bin/ub-host-device
    ```

    The `type` in the NAD is `ub-host-device`, and the binary name must match it.
