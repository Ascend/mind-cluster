# tft_report_train_ready

## 接口功能

全局 rank 0 通知 Controller，作业已完成启动阶段的初始化，可以开始按稳态规则检测心跳超时。

> **高风险开关** `TTP_ENABLE_STARTUP_HEARTBEAT_GUARD` 默认关闭。开启后，启动阶段可能无法及时发现网络断链或进程静默退出。如果 Controller 一直没有收到就绪上报，正常巡检将一直暂缓心跳超时判定。请先确认 Controller 和 Processor 的版本均支持该功能，并在两端配置相同的[环境变量](../环境变量.md)。

## 接口格式

```python
mindio_ttp.framework_ttp.tft_report_train_ready()
```

无参数，返回值为 `None`。开关关闭或当前进程为非零 rank 时直接返回。开关开启时，全局 rank 0 需要先成功启动 Processor，否则调用会抛出 `RuntimeError`。

## 调用时机

使用 [tft_exception_handler](tft_exception_handler.md) 时，装饰器在首次调用训练函数前自动上报。使用自定义装饰器时，请在所有 rank 已完成初始化和首次 DataLoader worker 创建后、首次调用训练函数前执行以下代码。

```python
from mindio_ttp.framework_ttp import tft_report_train_ready

if global_rank == 0:
    tft_report_train_ready()
```

接口仅设置本地标志，后续心跳持续携带就绪信息。调用返回时 Controller 可能尚未收到上报。Controller 首次接受后打印 `rank 0 reported training ready`，并对所有 rank 从切换时刻开始计算超时。后续心跳按实际更新时间计时，重复上报不会重置窗口。检测周期和超时仍由 `TTP_HEARTBEAT_INTERVAL_SEC` 和 `TTP_HEARTBEAT_TIMEOUT_SEC` 控制。

接口不执行全局同步。如果 rank 0 可能提前进入训练，其他 rank 仍在创建 worker，请保持开关关闭。显式异常、暂停和故障恢复仍按原有规则处理。

## 日志确认

- Controller 启用保护时打印一次 WARN 日志，包含 `TTP_ENABLE_STARTUP_HEARTBEAT_GUARD=1` 和网络断链风险提示。
- 保护期间首次观察到心跳间隔达到阈值时，Controller 打印一次 `startup heartbeat guard deferred timeout`，记录一个受保护的 rank、间隔和阈值。
- 全局 rank 0 的 Processor 首次设置就绪标志时打印 `rank:0 marked training ready`。以 Controller 的 `rank 0 reported training ready` 日志确认稳态切换时间、检测周期和超时窗口。以上处理记录为 INFO 级别。
