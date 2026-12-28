# (Optional) Configuring Custom Mounted Content<a name="ZH-CN_TOPIC_0000002511427171"></a>

Ascend Docker Runtime automatically mounts the driver and all contents from the base configuration files "/etc/ascend-docker-runtime.d/base.list" and "/etc/ascend-docker-runtime.d/ub_driver.list" for users by default. In addition, Ascend Docker Runtime checks the paths "/usr/local/Ascend/driver/lib64/common", "/usr/local/Ascend/driver/lib64/driver", and "/usr/lib64" by default. If they exist, they are automatically added to the `LD_LIBRARY_PATH` environment variable so that the npu-smi info command is available by default. The contents of `base.list` and `ub_driver.list` must be mounted to the container properly; otherwise, related functions in the container will be affected. The default mount path configurations already in the files do not need to be modified.

In legacy mode, when UB NIC RDMA devices are specified through `ASCEND_RDMA_DEVICES`, Ascend Docker Runtime selects the driver mount configuration file based on the device information. The default configuration file is "/etc/ascend-docker-runtime.d/rdma_driver.list", and the configured driver files are mounted to the container in read-only mode. You can modify this configuration file based on the actual environment. For details about the mounted content and verification rules, see [Before You Start](./00_before_you_start.md#section44381612353).

If you need to add mounts for other files or directories, you can create a custom configuration file as follows:

1. Enter the configuration file directory.

    ```shell
    cd /etc/ascend-docker-runtime.d/
    ```

    The base configuration files `base.list` and `ub_driver.list` already exist in this directory. Their contents are the default mounted content of Ascend Docker Runtime. For details, see [Content Mounted by Ascend Docker Runtime by Default](../../07_references/05_appendix.md#content-mounted-by-ascend-docker-runtime). In principle, you are not allowed to modify the `base.list` and `ub_driver.list` files.

2. Create a new configuration file. The file name can be customized (for example, `hostlog.list`).

    ```shell
    vi hostlog.list
    ```

3. Write the files or directories to be mounted into `hostlog.list`, then save and exit. The supported configuration methods are as follows.

    | Configuration Method | Entry Format | Example | Mount Result |
    |---|---|---|---|
    | Mount a file or directory | Host path | /var/log/npu | Mounted to the same path in the container |
    | Mount to a specified path in the container | Host path:Container path | /var/log/npu:/home/npu/log | Mounted to the "/home/npu/log" path in the container |
    | Match multiple files or directories with wildcards | Host path containing wildcards | /usr/local/Ascend/driver/lib64/*.so | Each matched item is mounted to the same path in the container |
    | Mount wildcard matches to a specified directory in the container | Host path containing wildcards:Container path | /usr/lib64/libummu*:/usr/lib64 | Each matched item is mounted to the directory with its original file name, for example, "/usr/lib64/libummu.so" |

    >[!NOTE]
    >- When the "host path:container path" method is used, the container path must be the complete target path: if the source path is a file, the container path must include the target file name (for example, /a/b.txt:/c/dir/b.txt); if the source path is a directory, the container path is the target directory path (for example, /a/logdir:/c/logdir).
4. Run the command to make the custom configuration file `hostlog.list` take effect. Example:

    ```shell
    docker run --rm -it -e ASCEND_VISIBLE_DEVICES=0 -e ASCEND_RUNTIME_MOUNTS=hostlog {image-name:tag} /bin/bash
    ```

    >[!NOTE]
    >- `ub_driver.list` is a mount configuration file for the UB driver. The contents of `ub_driver.list` are mounted by default only in UB bus scenarios. If you do not need to mount the contents of `ub_driver.list`, set the `ASCEND_UB_DRV_MOUNT` parameter to "False". It is not recommended to mount the contents of `ub_driver.list` through the `ASCEND_RUNTIME_MOUNTS` parameter.
    >- `{image-name:tag}` in the example is the image name and tag. For other parameters, see [Table 1](./02_usage_on_the_docker_client.md#parameter-description).
    >- For the configuration methods and constraints of mount entries, see "Constraints" below.

## Constraints<a name="section178269291000015"></a>

- Custom configuration files must be stored in the "/etc/ascend-docker-runtime.d/" directory, and the file names must be lowercase. When multiple configuration files are referenced through the ASCEND_RUNTIME_MOUNTS parameter, separate the file names with commas. The total length of the parameter value cannot exceed 128 characters; if exceeded, only the default content is mounted.
- A single configuration file cannot contain more than 128 mount entries (excluding blank lines and comment lines starting with "#").
- Host source paths support only letters, digits, and the characters "._-/~". Paths containing spaces or other special characters (such as "@" and "$") are not supported.
- If the host source path does not exist, the entry is automatically skipped. If the mounted content does not take effect, check whether the host source path exists.
- Host source paths support wildcards (*, ?, [) to match multiple files or directories.
- In the "host path:container path" method, the container path must be an absolute path starting with "/" and must not exceed 1023 characters. Its type must be the same as that of the host source path (a file source corresponds to a file target, and a directory source corresponds to a directory target). If the target path does not exist, it is created based on the host source type.
- Only the mount entry itself (the last level) is supported as a symbolic link, and `ASCEND_ALLOW_LINK=True` must be specified. The owner of the symbolic link and its target file must be root.
- Custom mounted content is always mounted to the container in read-only mode; writable mounts are not supported.
<!-- npu="950" id1 -->
- For the mount configuration file of UB NIC RDMA drivers and the verification rules, see [Before You Start](./00_before_you_start.md#section44381612353).
<!-- end id1 -->
