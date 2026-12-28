# Usage on the CRI-O Client Using the crictl CLI<a name="ZH-CN_TOPIC_0000002511347204"></a>

This section describes how to create and start a container using CRI-O through the crictl CLI.

## Usage Instructions<a name="section0966931165318"></a>

- Ascend Docker Runtime supports mounting physical chips and virtual chips. Before mounting virtual chips, refer to the [Creating vNPUs](../02_virtual_instance/00_virtual_instance_with_hdk/04_static_vnpu_scheduling/01_creating_vnpu.md) section to virtualize physical chips. Both static virtualization and dynamic virtualization of physical chips are supported.
- You can query the currently available physical chip IDs by running the `ls /dev/davinci\*` command, and query the currently available virtual chip IDs by running the `ls /dev/vdavinci\*` command.
- If you do not need to mount all content from the default Ascend Docker Runtime configuration file `/etc/ascend-docker-runtime.d/base.list`, you can create a custom configuration file (for example, `hostlog.list`) to reduce the mounted content. For details, refer to the [(Optional) Configuring Custom Mounted Content](./01_configuring_custom_mounted_content.md) section.
<!-- npu="950" id2 -->
- In the Atlas 950 SuperPoD (Liquid-Cooled) and Atlas 850 SuperPoD (Air-Cooled) scenarios, you can specify the complete HCA name of the UB NIC under "/sys/class/infiniband/" through `ASCEND_RDMA_DEVICES` in Legacy mode (you can query it by running the <b>ls /sys/class/infiniband</b> command), so that the corresponding RDMA character devices and driver files are mounted to the container. For prerequisites and the default driver mounting description, see [Before You Start](./00_before_you_start.md).
<!-- end id2 -->

## Usage Examples<a name="section148905517123"></a>

crictl is the standard client of CRI-O. To start a container, you must first prepare the Pod Sandbox configuration file (for example, `pod-config.json`) and the container configuration file (for example, `container-config.json`), and then run the `crictl run` command to create and start the container based on the two configuration files. In the following examples, the Pod Sandbox configuration can be reused and its content is as follows:

```json
{
  "metadata": {
    "name": "npu-pod",
    "namespace": "default"
  },
  "log_directory": "/tmp",
  "linux": {
    "security_context": {
      "namespace_options": {
        "pid": 1
      }
    }
  }
}
```

>[!NOTE]
> In non-K8s scenarios, setting `linux.security_context.namespace_options.pid` to `1` (CONTAINER) in the Pod Sandbox configuration means that the container uses an independent PID namespace, avoiding dependence on the pause container. `drop_infra_ctr` is enabled by default in CRI-O, which discards the pause container. If `linux.security_context.namespace_options.pid` is left at the default value `0` (POD, which shares the PID namespace of the pause container), container creation may fail. For details about CRI-O configuration, see the [official CRI-O documentation](https://github.com/cri-o/cri-o/blob/main/docs/crio.conf.5.md).

In the following examples, `{image-name:tag}` is the image name and tag, such as "ascend-pytorch:pytorch\_TAG".

- Example 1: Mount the physical chip with chip ID 0 when starting the container.

    Specify `ASCEND_VISIBLE_DEVICES` in `envs` of `container-config.json` to mount NPU 0:

    ```json
    {
      "metadata": {
        "name": "npu-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "0"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

- Example 2: Mount only the NPU device and management device when starting the container, without mounting driver-related directories.

    Append `ASCEND_RUNTIME_OPTIONS=NODRV` to `envs`:

    ```json
    {
      "metadata": {
        "name": "npu-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "0"
        },
        {
          "key": "ASCEND_RUNTIME_OPTIONS",
          "value": "NODRV"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

- Example 3: When starting the container, mount the physical chip with chip ID 0 and read the mounted content from the custom configuration file `hostlog.list`.

    Append `ASCEND_RUNTIME_MOUNTS=hostlog` to `envs`:

    ```json
    {
      "metadata": {
        "name": "npu-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "0"
        },
        {
          "key": "ASCEND_RUNTIME_MOUNTS",
          "value": "hostlog"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

- Example 4: Mount the virtual chip with chip ID 100 when starting the container.

    In static virtualization scenarios, the value of `ASCEND_VISIBLE_DEVICES` is the virtual chip ID, and the value of `ASCEND_RUNTIME_OPTIONS` must be `VIRTUAL`:

    ```json
    {
      "metadata": {
        "name": "npu-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "100"
        },
        {
          "key": "ASCEND_RUNTIME_OPTIONS",
          "value": "VIRTUAL"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

- Example 5: When starting the container, allocate 4 AICores from the physical chip with chip ID 0 as a virtual device and mount it into the container.

    ```json
    {
      "metadata": {
        "name": "npu-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "0"
        },
        {
          "key": "ASCEND_VNPU_SPECS",
          "value": "vir04"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

<!-- npu="310b" id1 -->
- Example 6: Mount the physical chip with chip ID 0 when starting the container and allow symbolic links in the mounted driver files (applicable only to Atlas 500 A2 intelligent station, Atlas 200I A2 accelerator module, and Atlas 200I DK A2 scenarios).

    ```json
    {
      "metadata": {
        "name": "npu-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "0"
        },
        {
          "key": "ASCEND_ALLOW_LINK",
          "value": "True"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

<!-- end id1 -->
For details about the container configuration environment variables, see [Table 1](#table5134121862415).

After the container is started, run the following commands to check whether the corresponding devices and drivers are mounted successfully. For the specific mount directory of each product model, see [Content Mounted by Ascend Docker Runtime](../../07_references/05_appendix.md#content-mounted-by-ascend-docker-runtime). Example commands are as follows:

```shell
ls /dev | grep davinci* && ls /dev | grep devmm_svm && ls /dev | grep hisi_hdc && ls /usr/local/Ascend/driver && ls /usr/local/ |grep dcmi && ls /usr/local/bin
```

The possible output is as follows:

```output
davinci0
davinci_manager
devmm_svm
hisi_hdc
include lib64
dcmi
npu-smi
```

<!-- npu="950" id3 -->

### Mounting UB NIC Devices and Drivers<a name="section_rdma_crio_usage"></a>

In the Atlas 950 SuperPoD (Liquid-Cooled) and Atlas 850 SuperPoD (Air-Cooled) scenarios, you can mount the RDMA character devices and driver files of the UB NIC through `ASCEND_RDMA_DEVICES`. Modify the HCA names and NPU IDs based on the actual environment:

- Example 1: When starting the container, mount NPU device 0 and the RDMA devices corresponding to `hrn5_0` and `hrn5_1` at the same time, and automatically mount the NPU and RDMA driver files.

    Specify both `ASCEND_VISIBLE_DEVICES` and `ASCEND_RDMA_DEVICES` in the `envs` of container-config.json:

    ```json
    {
      "metadata": {
        "name": "npu-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "0"
        },
        {
          "key": "ASCEND_RDMA_DEVICES",
          "value": "hrn5_0,hrn5_1"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

- Example 2: When starting the container, mount only the RDMA device and driver files corresponding to `hrn5_0`, without mounting NPU devices or NPU drivers.

    Configure `ASCEND_VISIBLE_DEVICES=void` and `ASCEND_RDMA_DEVICES=hrn5_0` in `envs`:

    ```json
    {
      "metadata": {
        "name": "rdma-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "void"
        },
        {
          "key": "ASCEND_RDMA_DEVICES",
          "value": "hrn5_0"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

- Example 3: When starting the container, mount only the NPU and RDMA character devices, without automatically mounting driver files (the driver is provided by the container image, or the required driver files are mounted on demand through volumes).

    Append `ASCEND_RUNTIME_OPTIONS=NODRV` to `envs`:

    ```json
    {
      "metadata": {
        "name": "npu-rdma-container"
      },
      "image": {
        "image": "{image-name:tag}"
      },
      "command": [
        "/bin/bash",
        "-c",
        "# Replace with your custom business program here"
      ],
      "envs": [
        {
          "key": "ASCEND_VISIBLE_DEVICES",
          "value": "0"
        },
        {
          "key": "ASCEND_RDMA_DEVICES",
          "value": "hrn5_0"
        },
        {
          "key": "ASCEND_RUNTIME_OPTIONS",
          "value": "NODRV"
        }
      ],
      "linux": {
        "security_context": {
          "namespace_options": {
            "pid": 1
          }
        }
      }
    }
    ```

    Pull the image and start the container:

    ```shell
    crictl pull {image-name:tag}
    crictl run container-config.json pod-config.json
    ```

    >[!NOTE]
    >
    >- After `NODRV` is enabled, if you need to mount the NPU driver directory or the RDMA driver files in `rdma_driver.list` from the host on demand (without mounting the entire "/usr/lib64" directory), you can configure mount items with `readonly: true` in the `mounts` field of container-config.json.
    >- In the Kubernetes integrated with CRI-O scenario, you can configure `ASCEND_RDMA_DEVICES` in the `env` of the Pod container to automatically mount the RDMA character devices and driver files. After `NODRV` is enabled, you can use `volumeMounts` and `hostPath` to mount the driver directory or the driver files in `rdma_driver.list` on demand in read-only mode.

After the container is started, run the following command in the container to check whether the RDMA character devices and UB NIC devices are identified:

```shell
ls -l /dev/infiniband && ibv_devices
```

<!-- end id3 -->

>[!NOTE]
>During use, do not redefine or fix environment variables such as `ASCEND_VISIBLE_DEVICES`, `ASCEND_RDMA_DEVICES`, `ASCEND_RUNTIME_OPTIONS`, `ASCEND_RUNTIME_MOUNTS`, and `ASCEND_VNPU_SPECS` in the container image.
>Resumable training (checkpoint/restore) currently depends on the containerd snapshotter to export rootfs differences and is not supported in CRI-O scenarios. Support is planned for a later version.

**Table 1** Description of Ascend Docker Runtime container configuration environment variables

<a name="table5134121862415"></a>

|Parameter|Description|Example|
|--|--|--|
| `ASCEND_VISIBLE_DEVICES` | <ul><li>If the task does not require NPU devices, set `ASCEND_VISIBLE_DEVICES` to `void` or leave it empty.</li><li>If the task requires NPU devices, you must use `ASCEND_VISIBLE_DEVICES` to specify the NPU devices to be mounted into the container; otherwise, NPU device mounting will fail. When specifying devices by device ID, one or more devices can be specified (mixed specification is supported). When specifying devices by chip name, multiple chip names of the same type can be specified simultaneously.</li></ul> | <ul><li>`ASCEND_VISIBLE_DEVICES=void` means NPU devices and NPU drivers are not mounted. In Legacy mode, if `ASCEND_RDMA_DEVICES` is not specified, the hook mounting process is not executed. If `ASCEND_RDMA_DEVICES` is specified, only the selected RDMA devices and the corresponding RDMA driver files are mounted. If `ASCEND_RUNTIME_OPTIONS=NODRV` is also specified, automatic mounting of driver files is skipped, and only the selected RDMA character devices are injected and the host RDMA dependencies are verified.</li>\<li>Mounting physical chips (NPUs)<ul><li>`ASCEND_VISIBLE_DEVICES=0` means NPU device 0 (`/dev/davinci0`) is mounted into the container.</li><li>`ASCEND_VISIBLE_DEVICES=1,3` means NPU devices 1 and 3 are mounted into the container.</li><li>`ASCEND_VISIBLE_DEVICES=0-2` means NPU devices 0 through 2 (inclusive) are mounted, equivalent to `-e ASCEND_VISIBLE_DEVICES=0,1,2`.</li><li>`ASCEND_VISIBLE_DEVICES=0-2,4` means NPU devices 0 through 2 and device 4 are mounted, equivalent to `-e ASCEND_VISIBLE_DEVICES=0,1,2,4`.</li><li>`ASCEND_VISIBLE_DEVICES=XXX-Y`, where `XXX` represents the NPU device type (supported values: `npu`, `Ascend910`, `Ascend310`, `Ascend310B`, `Ascend310P`) and `Y` represents the physical NPU device ID.<ul><li>`ASCEND_VISIBLE_DEVICES=npu-1` means NPU device 1 is mounted into the container.</li><li>`ASCEND_VISIBLE_DEVICES=npu-1,npu-3` means NPU devices 1 and 3 are mounted into the container.</li></ul></li></ul><div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody"><ul><li>When specifying devices by chip name, it is recommended to use `npu` uniformly.</li><li>Mixing device IDs and NPU names in the same parameter is not supported. For example, `ASCEND_VISIBLE_DEVICES=0,npu-1` is not supported.</li></ul></div></div><li>Mounting virtual chips (vNPU)<ul><li>**Static virtualization**: The usage is the same as for physical chips; simply replace the physical chip ID with the virtual chip ID (vNPU ID).</li><li>**Dynamic virtualization**: `ASCEND_VISIBLE_DEVICES=0` means allocating a certain number of AICores from NPU device 0.<div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody"><ul><li>A single dynamic virtualization command can only specify one physical NPU ID for dynamic virtualization.</li><li>`ASCEND_VNPU_SPECS` must be used together with this parameter to specify the number of AICores to allocate from the specified NPU.</li><li>`ASCEND_RUNTIME_OPTIONS` can also be used with the value `NODRV`, meaning driver-related directories are not mounted.</li></ul></div></div></li></ul></li></ul> |
| `ASCEND_ALLOW_LINK` | Whether to allow symbolic links in mounted files or directories. This parameter must be specified for Atlas 500 A2 intelligent station, Atlas 200I A2 AI accelerator module, and Atlas 200I DK A2. <p>Other devices such as <term>Atlas training products</term>, <term>Atlas A2 training products</term>, and Atlas 200I SoC A1 core board can also use this parameter, but since their default mounted contents do not contain symbolic links, it is not necessary to specify this parameter.</p> | <ul><li>`ASCEND_ALLOW_LINK=True` allows mounting driver files with symbolic links on Atlas 500 A2 intelligent station, Atlas 200I A2 accelerator module, Atlas 200I DK A2, Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled), Atlas 650E server, Atlas 650 server, and Atlas 950 SuperPoD (Liquid-Cooled).</li><li>`ASCEND_ALLOW_LINK=False` or omitting this parameter means Atlas 500 A2 intelligent station, Atlas 200I A2 AI accelerator module, and Atlas 200I DK A2 cannot use Ascend Docker Runtime.</li><li>When the driver files of the selected RDMA devices are mounted, symbolic links that pass the owner, permission, and path verification are automatically allowed, and `ASCEND_ALLOW_LINK=True` does not need to be specified. If `ASCEND_ALLOW_LINK=False` is set, `True` is still used in this process.</li></ul> |
|`ASCEND_UB_DRV_MOUNT`|Whether to mount UnifiedBus driver-related files. In scenarios that require support for the UnifiedBus communication protocol, such as Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled), Atlas 650E server, Atlas 650 server, and Atlas 950 SuperPoD (Liquid-Cooled), specifying this parameter determines whether to mount the host machine's UnifiedBus driver-related files into the container. <p>Other products, such as <term>Atlas training products</term>, <term>Atlas A2 training products</term>, and <term>Atlas A3 training products</term> can use this parameter, but because they do not depend on UnifiedBus driver-related files, there is no need to additionally specify this parameter. </p>|<ul><li>`ASCEND_UB_DRV_MOUNT=False` indicates that in Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled), Atlas 650E server, Atlas 650 server, and Atlas 950 SuperPoD (Liquid-Cooled) scenarios, UnifiedBus driver-related files are not mounted. In this case, related functions can be supported by installing the UnifiedBus driver user-mode software package in the container.</li><li>`ASCEND_UB_DRV_MOUNT=True` or omitting this parameter means Atlas 850E SuperPoD (Air-Cooled), Atlas 850 SuperPoD (Air-Cooled), Atlas 650E server, Atlas 650 server, and Atlas 950 SuperPoD (Liquid-Cooled) will mount UnifiedBus driver-related files. Because UnifiedBus driver-related files contain soft links, to mount successfully, soft link verification is automatically skipped, and there is no need to specify the `ASCEND_ALLOW_LINK=True` environment variable. In scenarios where `ub_driver.list` needs to be mounted, specifying `ASCEND_ALLOW_LINK=False` will be ineffective.</li></ul>|
| `ASCEND_RUNTIME_OPTIONS` | Configures the mount and virtualization options of the container runtime: <ul><li>`NODRV`: NPU and RDMA driver-related files and directories are not automatically mounted (if `ASCEND_RDMA_DEVICES` is specified, RDMA character devices are still injected, and the host RDMA devices, device table, manifest, and required files are verified).</li><li>`VIRTUAL`: A virtual chip is mounted.</li><li>`NODRV,VIRTUAL`: A virtual chip is mounted, and NPU and RDMA driver-related files and directories are not automatically mounted.</li></ul> | <ul><li>`ASCEND_RUNTIME_OPTIONS=NODRV`</li><li>`ASCEND_RUNTIME_OPTIONS=VIRTUAL`</li><li>`ASCEND_RUNTIME_OPTIONS=NODRV,VIRTUAL`</li></ul><div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody"><ul><li>In static virtualization scenarios, `ASCEND_RUNTIME_OPTIONS` is mandatory and must include `VIRTUAL`.</li><li>In dynamic virtualization scenarios, if `ASCEND_RUNTIME_OPTIONS` is used, its value cannot include `VIRTUAL`.</li></ul></div></div> |
| `ASCEND_RUNTIME_MOUNTS` | The configuration file name(s) for content to be mounted, which lists files and directories to be mounted into the container. | <ul><li>`ASCEND_RUNTIME_MOUNTS=base`</li><li>`ASCEND_RUNTIME_MOUNTS=hostlog`</li><li>`ASCEND_RUNTIME_MOUNTS=hostlog,hostlog1,hostlog2`</li></ul><div class="note"><span class="notetitle">[!NOTE]</span><div class="notebody"><ul><li>By default, the configuration file `/etc/ascend-docker-runtime.d/base.list` is read.</li><li>Modify `hostlog.list` according to the actual custom configuration file name.</li><li>Multiple custom configuration files can be read.</li><li>File names must be lowercase and cannot contain uppercase letters.</li></ul></div></div> |
| `ASCEND_VNPU_SPECS` | Allocates a certain number of AICores from a physical NPU device and designates them as virtual devices. For supported values, see the "Virtualization Instance Template" column in Table 1 of [Virtualization Templates](../02_virtual_instance/00_virtual_instance_with_hdk/03_virtualization_templates.md). <ul><li>This parameter can only be used on product models that support dynamic virtualization.</li><li>Must be used together with `ASCEND_VISIBLE_DEVICES`, which specifies the physical NPU device for virtualization.</li></ul> | `ASCEND_VNPU_SPECS=vir04` means allocating 4 AICores as a virtual device and mounting it into the container. |
|ASCEND_RDMA_DEVICES|Specifies the RDMA devices to be mounted. The value is the complete HCA name of the UB NIC under "/sys/class/infiniband/". This parameter is used in the Atlas 950 SuperPoD (Liquid-Cooled) and Atlas 850 SuperPoD (Air-Cooled) scenarios, and is supported only in Legacy injection mode. In CDI mode, `ASCEND_RDMA_DEVICES` is ignored, and RDMA devices are not automatically injected or driver files mounted according to this parameter. <ul><li>If `ASCEND_RDMA_DEVICES` is not set, empty, or set to void, the RDMA device table is not read, and RDMA devices and drivers are not automatically discovered or injected.</li><li>Only full HCA device names separated by commas (,) are supported, and a maximum of 512 names are supported after deduplication. Names can contain only letters, digits, and underscores. Pure numbers or range formats such as "0-7" are not supported, and a name must start with a letter.</li></ul><p>This parameter is independent of `ASCEND_VISIBLE_DEVICES`. For prerequisites and the default driver mounting description, see [Before You Start](./00_before_you_start.md).</p>|<ul><li>`ASCEND_RDMA_DEVICES=void` means RDMA devices and drivers are not automatically discovered or injected. If NPUs are still requested, the sets manually specified by `ASCEND_RUNTIME_MOUNTS` are still mounted according to normal rules. If neither NPU nor RDMA is requested, the hook mounting process is not executed.</li><li>`ASCEND_RDMA_DEVICES=hrn5_0` means mounting the "/dev/infiniband/uverbsX" character device corresponding to hrn5_0 (if "/dev/infiniband/rdma_cm" exists on the host, it is mounted as well) and the matching RDMA driver files.</li><li>`ASCEND_RDMA_DEVICES=hrn5_0,hrn5_1` means mounting the RDMA character devices and driver files corresponding to both hrn5_0 and hrn5_1.</li></ul>|
