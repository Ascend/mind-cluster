# collect_bmc_dump_info

## 命令功能

在线收集BMC dump info日志。基于 `set_conn_config` 配置的BMC连接信息，远程登录BMC执行日志采集并下载到本地缓存目录。该命令仅触发BMC一侧的采集，不会自动启动诊断。

## 命令格式

| 命令格式 | 描述                    |
|---------|-----------------------|
| `collect_bmc_dump_info` | 在线收集BMC dump info日志 |
| `collect_bmc_dump_info ?` | 查看详情                  |

## 参数说明

- 无业务参数，`?` 为内置帮助标识，用于查看命令用法。
- 执行前需通过 `set_conn_config` 命令配置BMC设备连接信息。

## 输出说明

收集完成后控制台返回：`收集完成，请查看日志路径{path}`，日志默认存放于 `{家目录}/cache/bmc_dump_cache`。

## 示例

**非交互式命令执行**

```bash
ascend-fd-tk set_conn_config /home/user/conn.ini collect_bmc_dump_info
```

**交互式命令执行**

```bash
ascend-fd-tk
set_conn_config /home/user/conn.ini
collect_bmc_dump_info
```

回显示例如下：

```output
收集完成，请查看日志路径/home/user/.ascend-faultdiag-toolkit/cache/bmc_dump_cache
```
