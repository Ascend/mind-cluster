# Manual uninstallation<a name="ZH-CN_TOPIC_0000002511426389"></a>

This chapter describes how to manually uninstall cluster scheduling components.

- To uninstall Ascend Docker Runtime, see [Uninstalling Ascend Docker Runtime](#section6134163311244).
<!-- npu="950,A3,910b,910,310p" id2 -->
- To uninstall Container Manager, see [Uninstalling Container Manager](#section1461059103619).
<!-- end id2 -->
- To uninstall Kubectl Plugin, see [Uninstalling Kubectl Plugin](#section1664298135126).
- To uninstall NPU Exporter, DPU Exporter, Ascend Device Plugin, K8s RDMA Shared Dev Plugin, Volcano, ClusterD, Ascend Operator, Infer Operator, NodeD, Ascend Dynamic Resource Allocation, Resilience Controller, Agent Core, and Node Collector, see [Uninstalling Other Components](#section6361146202520).

## Uninstalling Ascend Docker Runtime<a name="section6134163311244"></a>

- Scenario 1: Different installation paths are used.

    When uninstalling Ascend Docker Runtime, perform the uninstallation operation twice for different container engines according to [Step 2](#li345320287225). Each uninstallation requires specifying the corresponding installation path, i.e., the `--install-path` parameter.

- Scenario 2: The same installation path is used.

    When uninstalling Ascend Docker Runtime, perform the uninstallation operation once according to [Step 2](#li345320287225). After the uninstallation is complete, you need to manually restore the `daemon.json` file of the other engine to its content before Ascend Docker Runtime was installed.

>[!NOTE]
>
>- If you need to retain one of the container engines, reinstall it for the corresponding scenario after Ascend Docker Runtime is uninstalled.
>- Uninstalling Ascend Docker Runtime will restore the default runtime of Docker, containerd, or CRI-O to runc.

1. (Optional) Disable pingmesh UnifiedBus network detection.
    1. Run the following command to edit the `pingmesh-config` ConfigMap.

        ```shell
        kubectl edit cm -n cluster-system pingmesh-config
        ```

    2. Modify the value of the `activate` field.
        - If the SuperPoD node ID is in the `pingmesh-config` file, set `activate` to `off` under the corresponding SuperPoD ID field.
        - If the SuperPoD ID is not in the `pingmesh-config` file, you can set it in the following two ways.
            - Add the SuperPoD information in the configuration file and set `activate` to `off`.
            - Delete all SuperPoD information in the `pingmesh-config` file and set the value of the `activate` field in the global configuration to `off`.

2. <a name="li345320287225"></a>You can choose one of the following methods to uninstall Ascend Docker Runtime.
    - Method 1: (Recommended) Use the software package to uninstall
        1. First, go to the path where the installation package (run package) is located.

            ```shell
            cd <path to run package>
            ```

        2. Run the following uninstall command to uninstall Ascend Docker Runtime in the default installation path.

            - Docker scenario (or K8s integrated with Docker)

                ```shell
                ./Ascend-docker-runtime_{version}_linux-{arch}.run --uninstall
                ```

            - containerd scenario (or K8s integrated with containerd)

                ```shell
                ./Ascend-docker-runtime_{version}_linux-{arch}.run --uninstall --install-scene=containerd
                ```

            - CRI-O scenario

                ```shell
                ./Ascend-docker-runtime_{version}_linux-{arch}.run --uninstall --install-scene=crio
                ```

            >[!NOTE]
            >- If the Docker configuration file path is not the default `/etc/docker/daemon.json`, add the `--config-file-path` parameter to specify the configuration file path.
            >- If the containerd configuration file path is not the default `/etc/containerd/config.toml`, add the `--config-file-path` parameter to specify the configuration file path.
            >- If the CRI-O drop-in configuration file path is not the default `/etc/crio/crio.conf.d/99-ascend-runtime.conf`, add the `--config-file-path` parameter to specify the configuration file path.
            >- To uninstall Ascend Docker Runtime in a specified installation path, add the `--install-path=<path>` parameter to the uninstallation command.

            The command output is as follows, indicating a successful uninstallation.

            ```output
            Uncompressing ascend-docker-runtime  100%
            ...
            [INFO] ascend-docker-runtime uninstall success
            ```

    - Method 2: Use the script to uninstall

        1. First, go to the `script` directory under the installation path of Ascend Docker Runtime (the default installation path is: `/usr/local/Ascend/Ascend-Docker-Runtime`):

            ```shell
            cd /usr/local/Ascend/Ascend-Docker-Runtime/script
            ```

        2. Run the uninstallation script to uninstall.

            - Docker scenario (or K8s integration with Docker)

                ```shell
                ./uninstall.sh docker docker <daemon.json file path>
                ```

            - containerd scenario (or K8s integrated with containerd)

                ```shell
                ./uninstall.sh containerd containerd <config.toml file path>
                ```

            - CRI-O scenario

                ```shell
                ./uninstall.sh crio crio <drop-in file path under crio.conf.d>
                ```

            >[!NOTE]
            >- You can omit the path to the Docker configuration file `daemon.json`. If not specified, `/etc/docker/daemon.json` is used by default.
            >- You can omit the path to the containerd configuration file `config.toml`. If not specified, `/etc/containerd/config.toml` is used by default.
            >- You can omit the CRI-O drop-in file path. If not specified, `/etc/crio/crio.conf.d/99-ascend-runtime.conf` is used by default.

        The command output example is as follows, indicating a successful uninstallation.

        ```output
        [INFO]: You will recover Docker's daemon
        ...
        [INFO] uninstall.sh exec success
        ```

3. (Optional) In the K8s integrated with containerd scenario, if you need to restore the modified `kubeadm-flags.env`, see the [K8s official documentation](https://kubernetes.io/docs/tasks/administer-cluster/migrating-from-dockershim/change-runtime-containerd/) to restore the `kubeadm-flags.env` configuration file. This step can be skipped in other scenarios.
4. Restart the service.
    - Docker scenario (or K8s integrated with Docker)

        ```shell
        systemctl daemon-reload && systemctl restart docker
        ```

    - containerd scenario (or K8s integrated with containerd)

        ```shell
        systemctl daemon-reload && systemctl restart containerd
        ```

    - CRI-O scenario

        ```shell
        systemctl daemon-reload && systemctl restart crio
        ```

    >[!NOTE]
    > After the restart, some Pods on the node may report errors. An example of the error message is as follows:
    >
    > ```output
    >  Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: unable to retrieve OCI runtime error (open /run/containerd/io.containerd.runtime.v2.task/k8s.io/device-plugin-01/log.json: no such file or directory): fork/exec /usr/local/Ascend/Ascend-Docker-Runtime/ascend-docker-runtime: no such file or directory
    >  ```
    >
    > Solution: Delete the faulty Pod using the command `kubectl delete pod --force -n {pod_namespace} {pod_name}` and wait for the Pod to be recreated.

<!-- npu="950,A3,910b,910,310p" id1 -->
## Uninstalling Container Manager<a name="section1461059103619"></a>

Use the deployment script (`deploy.sh`) for uninstallation. The script automatically completes operations such as stopping and disabling the service, deleting the systemd unit file, and removing binary files.

1. Log in to the node where Container Manager is deployed as the `root` user.

2. Go to the directory where the Container Manager package is extracted, and run the `deploy.sh` script to uninstall the Container Manager service.

    ```shell
    bash deploy.sh uninstall
    ```

    The uninstall script performs the following operations in sequence: stops and disables the systemd service and timer, deletes the systemd unit files, and deletes the binary files. The log directory is retained by default. Manually delete it if cleanup is required.

    The following command output indicates a successful uninstallation:

    ```output
    [INFO] Uninstalling container-manager...
    [INFO] Stopping service...
    [INFO] Disabling service...
    [INFO] Stopping timer...
    [INFO] Disabling timer...
    [INFO] Removing systemd service unit...
    [INFO] Removing systemd timer unit...
    [INFO] Removing binary...
    [INFO] Log directory preserved at /var/log/mindx-dl/container-manager
    [INFO] Uninstallation completed successfully
    ```

3. (Optional) Delete the log files. Confirm the actual path before deletion.

    ```shell
    rm -rf /var/log/mindx-dl/container-manager
    ```
<!-- end id1 -->

## Uninstalling Kubectl Plugin<a name="section1664298135126"></a>

Kubectl Plugin is a client command-line tool installed to the `/usr/local/bin` directory through the installation script (`install.sh`). To uninstall it, delete the plugin files.

On the user machine where Kubectl Plugin is installed, run the following command to delete the plugin files.

```shell
rm -f /usr/local/bin/kubectl-ascend_diag /usr/local/bin/kubectl-clusterops
```

>[!NOTE]
>
>Uninstalling Kubectl Plugin does not affect the Agent Core and Node Collector services already deployed in the cluster.

## Uninstalling Other Components<a name="section6361146202520"></a>

You can uninstall cluster scheduling components and then reinstall the latest version. To do this, uninstall each component one by one and delete the corresponding namespace, log directory, configuration files, and so on. Select the appropriate uninstallation method based on how the component is installed.

1. (Optional) Disable pingmesh UnifiedBus network detection.
    1. Run the following command to edit the `pingmesh-config` ConfigMap.

        ```shell
        kubectl edit cm -n cluster-system   pingmesh-config
        ```

    2. Modify the value of the `activate` field.
        - If the SuperPoD ID is in the `pingmesh-config` file, modify the activate field under this SuperPoD ID to off.
        - If the SuperPoD ID is not in the `pingmesh-config` file, you can configure it using the following two methods.
            - Add the SuperPoD information in the configuration file and set `activate` to `off`.
            - Delete the information of all SuperPoDs in the `pingmesh-config` file and set the value of the `activate` field in the global configuration to `off`.

2. Uninstall components. Choose the corresponding uninstallation method based on how they were installed.
    - Uninstall via image method. The uninstallation method is similar for each component: navigate to the directory containing the component's YAML configuration file and perform a delete operation. This operation must be performed on the K8s management node. The following uses uninstalling Ascend Device Plugin as an example; you should complete the uninstallation of the remaining components on your own.

        1. Log in to the management node as the root user.
        2. Navigate to the directory containing the Ascend Device Plugin YAML configuration file (e.g., `/home/ascend-device-plugin`).

            ```shell
            cd /home/ascend-device-plugin
            ```

        3. In the Ascend Device Plugin installation environment, run the following command to uninstall Ascend Device Plugin.

            ```shell
            kubectl delete -f device-plugin-volcano-v{version}.yaml
            ```

            Command output:

            ```output
            serviceaccount "ascend-device-plugin-sa-910" deleted
            clusterrole.rbac.authorization.k8s.io "pods-node-ascend-device-plugin-role-910" deleted
            clusterrolebinding.rbac.authorization.k8s.io "pods-node-ascend-device-plugin-rolebinding-910" deleted
            deployment.apps "ascend-device-plugin-daemonset-910" deleted
            ```

        >[!NOTE]
        >When Ascend Device Plugin is used with Volcano, a ConfigMap is created. Run the following command to delete it.
        >
        >```shell
        >kubectl delete cm mindx-dl-deviceinfo-<node-name> -n kube-system
        >```

    - Uninstall via the binary method. The following uses NPU Exporter as an example. You need to uninstall the remaining components yourself.
        1. Log in to the node where the component is deployed as the root user.
        2. In the NPU Exporter installation environment, run the following commands in sequence to uninstall NPU Exporter.

            ```shell
            systemctl stop npu-exporter.service
            systemctl disable npu-exporter.service
            chattr -i /etc/systemd/system/npu-exporter.service
            rm -f /etc/systemd/system/npu-exporter.service
            systemctl daemon-reload
            systemctl reset-failed
            chattr -i /usr/local/bin/npu-exporter
            rm -f /usr/local/bin/npu-exporter
            ```

3. Delete the namespaces. The namespace `npu-exporter` for NPU Exporter and the namespace `volcano-system` for Volcano are already deleted synchronously when the components are uninstalled, so you can skip this step.

    Run the following command to delete the namespace created when installing the cluster scheduling components. Deleting a namespace will delete all resources under that namespace. Confirm before executing.

    ```shell
    kubectl delete ns mindx-dl cluster-system
    ```

    The command output is as follows:

    ```output
    namespace "mindx-dl" deleted
    namespace "cluster-system" deleted
    ```

4. (Optional) Delete log files. Refer to the [Creating Log Directories](./00_manual_installation/01_preparing_for_installation.md#optional-creating-log-directories) section and delete the log directories of the cluster scheduling components on the corresponding nodes. Take ClusterD as an example. Confirm before deleting.

    ```shell
    rm -rf /var/log/mindx-dl/clusterd
    ```
