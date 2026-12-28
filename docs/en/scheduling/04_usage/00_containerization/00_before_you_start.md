# Before You Start<a name="ZH-CN_TOPIC_0000002511427169"></a>

Containerization is a technical capability that packages an application and its dependencies into an independent, portable environment (container).

## Prerequisites<a name="section1632062465010"></a>

- Before using the containerization feature, ensure that the Ascend Docker Runtime component is installed. If it is not installed, refer to the [Installation and Deployment](../../05_developer_guide/00_installation_deployment/00_manual_installation/00_obtaining_software_packages.md) section for instructions.
<!-- npu="950" id2 -->
- (Optional) In the Atlas 950 SuperPoD (Liquid-Cooled) and Atlas 850 SuperPoD (Air-Cooled) scenarios, the following conditions must also be met to mount UB NIC devices and drivers:
  - Ascend Docker Runtime is installed, and the legacy injection mode is used. For details about the installation method, see [Ascend Docker Runtime](../../05_developer_guide/00_installation_deployment/00_manual_installation/02_ascend_docker_runtime.md).
  - The host is equipped with UB NICs, and the UB NIC driver is installed and loaded. The installed OS version is openEuler 24.03 LTS SP4.
  - Ensure that the `glibc` version in the container is not earlier than that on the host, and that the `rdma-core` version is the same as that on the host. Run the `rpm -qa | grep rdma-core` command on the host and in the container to query the `rdma-core` version. If the requirements are not met, prepare a compatible image first.
<!-- end id2 -->

## Usage Instructions<a name="section44381612353"></a>

- Containerization can be used together with all features in training scenarios, and can also be used together with all features in inference scenarios.
- If Volcano is used for job scheduling, it is not recommended to create/mount containers with NPUs through Docker or containerd commands, as this may trigger Volcano scheduling issues.
- Containerization support automatically mounts the host machine's binary and dynamic library files into the container, which may involve glibc dependencies. In this case, the glibc version of the container OS must be >= the glibc version of the host OS, so that they can run properly after being mounted into the container.
<!-- npu="950" id1 -->
- In product forms with a UB bus, such as Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled), Atlas 650E Server, Atlas 650 Server, and Atlas 950 SuperPoD (Liquid-Cooled), the UB driver-related content in `ub_driver.list` is mounted by default. The files in `ub_driver.list` depend on the host machine's glibc version. The currently supported OS versions and glibc versions are as follows:
  - Host: openEuler 24.03 (glibc 2.38)
  - Container: openEuler 24.03 (glibc 2.38), Ubuntu 24.04 (glibc 2.39)
- In the Atlas 950 SuperPoD (Liquid-Cooled) and Atlas 850 SuperPoD (Air-Cooled) scenarios, the environment variable `ASCEND_RDMA_DEVICES` can be used to specify the HCA names of the RDMA devices to be mounted (the value is the complete HCA name of the UB NIC under "/sys/class/infiniband/", for example, `hrn5_0,hrn5_1`), so that the corresponding UB NIC character devices and driver files are mounted into the container. `ASCEND_RDMA_DEVICES` and `ASCEND_VISIBLE_DEVICES` are configured independently. You can mount only NPU devices, only RDMA devices, or both:
  - Only the legacy mode is supported. In CDI mode, `ASCEND_RDMA_DEVICES` is ignored, and RDMA devices and the corresponding driver files are not injected based on this parameter. In CDI mode, if this parameter is neither empty nor `void` after leading and trailing whitespaces are removed, a warning is recorded, and container creation is not terminated.
  - For each selected HCA, the "device/infiniband_verbs/" directory must contain a `uverbsX` whose `ibdev` content is the same as the HCA name. The same directory can contain multiple `uverbsX` entries corresponding to different HCAs. Ascend Docker Runtime mounts the corresponding "/dev/infiniband/uverbsX" character device accordingly (if "/dev/infiniband/rdma_cm" exists on the host, it is mounted as well), and does not mount the entire "/dev/infiniband" directory.
  - When RDMA driver files are mounted, the glibc version in the container must not be earlier than that on the host. The supported OS versions are as follows:
    - Host: openEuler 24.03.
    - Container: openEuler 24.03, Ubuntu 24.04.
  - Ascend Docker Runtime reads the "/etc/ascend-docker-runtime.d/rdma_driver.list" file by default, and mounts the UB NIC driver configuration files and dynamic libraries in the file to the container in read-only mode. If the OS and glibc of the host and container do not meet the preceding requirements, modify the configuration file based on the actual environment and the host driver files. The default configuration file is as follows:

    ```text
    /etc/libibverbs.d/hrn5.driver
    /usr/lib64/libibverbs/libhrn5-rdmav34.so
    /usr/lib64/libhrn5-rdmav34.so
    /usr/lib64/libhrn5.so
    /usr/lib64/libhrn5.so.1
    /usr/lib64/libibv_extend.so
    /usr/lib64/libibv_extend.so.4
    /usr/lib64/libibv_extend.so.4.2.0
    /usr/lib64/libc_sec.so
    ```

    >[!NOTE]
    >
    >- In the default configuration file, "/usr/lib64/libibverbs/libhrn5-rdmav34.so" is skipped when it does not exist on the host. For all other cases, such as a missing driver file, an invalid symbolic link, or a selected HCA or its `uverbsX` device node that does not exist or fails the verification, an error is reported and container creation is terminated.
    >- Valid symbolic links are automatically allowed when RDMA driver files are mounted (the symbolic link and its target file must be owned by root). You do not need to specify `ASCEND_ALLOW_LINK=True` additionally.
    >- When `ASCEND_RUNTIME_OPTIONS=NODRV` is specified, automatic mounting of files and directories in common collections and RDMA collections is skipped (the selected character devices are still injected and host RDMA dependencies are still verified). You can mount driver files as required through container volumes (such as Docker `--mount`/`-v`, containerd `--mount`, CRI-O `mounts`, or Kubernetes `volumeMounts`).

  - The `rdma-core` version in the container must be the same as that on the host. `/usr/lib64/libhrn5-rdmav34.so` in the default configuration file corresponds to PABI version 34 (the `IBVERBS_PABI_VERSION` macro). If the driver library on the host uses another PABI version, before creating the container, manually modify `/etc/ascend-docker-runtime.d/rdma_driver.list` on the host and replace the entry with the absolute path of the driver library of the corresponding version on the host.

<!-- end id1 -->

## Supported Product Forms<a name="section169961844182917"></a>

The following products support containerization.

- <term>Atlas training products</term>
- <term>Atlas A2 training products</term>
- <term>Atlas A3 training products</term>
- Inference server (with Atlas 300I inference card)
- <term>Atlas 200/300/500 inference products</term>
- <term>Atlas 200I/500 A2 inference products</term>
- <term>Atlas inference products</term>
- Atlas 800I A2
- A200I A2 Box
- Atlas 800I A3
- <term>Ascend 950PR&950DT products</term>

## Use Cases<a name="section124697813416"></a>

Ascend Docker Runtime supports containerization in the following 3 scenarios.

- [Usage on the Docker Client](./02_usage_on_the_docker_client.md)
- [Usage on the containerd Client](./03_usage_on_the_containerd_client.md)
- [Usage on the CRI-O Client Using the crictl CLI](./04_usage_on_the_crio_client.md)
