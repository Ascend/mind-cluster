# 卸载

本章节介绍ascend-fd组件的卸载方法，涵盖命令行方式安装与MindCluster Ascend Deployer安装两种方式的卸载流程，以及卸载后残留文件的清理步骤。

## 命令行方式安装的卸载

以组件的安装用户执行以下命令：

```shell
pip3 uninstall ascend-faultdiag -y
```

卸载完成后，可以通过 `pip3 show ascend-faultdiag` 查看，返回非0、提示Package(s) not found即表示已成功卸载。

## 使用MindCluster Ascend Deployer安装的卸载

以组件的安装用户执行删除二进制文件命令：

```shell
rm /usr/local/bin/ascend-fd
```

## 清理残留文件

`~/.ascend_faultdiag`目录保存了日志等信息，不会随着卸载自动删除。如果不再需要，请手动删除：

```shell
rm -rf ~/.ascend_faultdiag
```

>[!NOTE]
>
> `rm -rf ~/.ascend_faultdiag` 仅适用于未设置环境变量 `ASCEND_FD_HOME_PATH` 的情况。
> 若用户在安装或使用过程中设置过 `ASCEND_FD_HOME_PATH`，残留文件可能存放在该变量指向的目录，此时请先确认该目录是否专供ascend-fd使用，再谨慎删除：
>
> - 若专供ascend-fd使用，可删除整个目录：`rm -rf "$ASCEND_FD_HOME_PATH"`
> - 若与其他程序共用，请仅删除ascend-fd生成的残留：
>   - "$ASCEND_FD_HOME_PATH"/RUN_LOG
>   - "$ASCEND_FD_HOME_PATH"/custom-ascend-kg-config.json
>   - "$ASCEND_FD_HOME_PATH"/custom-fd-config.json
>   - "$ASCEND_FD_HOME_PATH"/custom-blacklist.json
>   - "$ASCEND_FD_HOME_PATH"/ascend_faultdiag_operation.log*
