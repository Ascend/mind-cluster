---
name: task-status
description: 查询某个训练/推理任务的权威状态与逐 Pod 状态：任务类型、归一化任务状态、恒为数组的 Pod 列表；同名多类型时返回全部任务项。当用户问"任务起了吗""任务卡在哪""这个任务的 Pod 什么状态"时使用。
allowed-tools: [task_status]
---

# 任务状态查询

## 什么时候用

- 追问某一个具体任务的权威状态与 Pod 明细：任务类型、归一化任务状态、每个关联 Pod 的状态；同名多类型时逐项查看 `data.jobs[]`。
- 典型问法："train-xxx 这个任务起来了吗？""任务卡在哪个环节？""worker Pod 现在什么状态？"
- 需要看日志或做故障定位时用 `diagnose`；需要看节点还剩多少卡用 `cluster-resource`。

## 调用工具与参数

工具名 `task_status`（下划线）：

| 参数 | 类型 | 规则 |
|---|---|---|
| `job` | 字符串，**必填** | 任务名（不需要带命名空间前缀） |
| `namespace` | 字符串，可选 | 任务所在命名空间，默认 `default` |

```json
{"job": "train-xxx"}
```

```json
{"job": "train-xxx", "namespace": "train-ns"}
```

- 按名称自动识别 ACJob / VCJob 两类任务对象，**没有类型入参**；任务名必须来自用户输入或上一轮返回，**不要猜**，用户没给任务名时先问。
- 用户没说命名空间时可用 `default`；如果返回空态或缺口，要主动提示"任务可能在别的命名空间，请确认"。

## 返回字段与解读

**返回是工具层原始信封 JSON**，不经过任何摘要或改写：`request_id`、`tool`、`status`、`elapsed_ms`、`data`、`errors[]`。下面的字段路径就是 JSON 里的实际路径，直接用路径引用，不要把整段 JSON 贴给用户。返回超过长度上限时末尾会带一句「已截断」声明：被截断的部分没有输出，不代表为空或不存在，需要完整数据请缩小查询范围或改用 kubectl 查询，并把这一点写进结论。

成功时 `data` 是任务级对象（无节点分组）：

- `data.jobs[]`：按名称命中的**全部任务项**，每项含 `namespace`、`job_name`、`job_type`、`status`、`pods[]`，按 ACJob、VCJob 的固定顺序排列；单任务命中时也包含一项

解读要点：

- **始终以 `data.jobs[]` 为准**：单任务是长度为 1 的列表，同名多类型时是多项；不要只读取第一项，也不要把多个任务合并成一个状态。
- **不要把外层 `status` 当任务状态**：外层只表示查询质量（`ok`/`partial`/`error`），任务状态只看 `data.jobs[].status`。
- **`data.jobs[].status=unknown` 的情况**：命中的任务对象存在，但其状态不可判定，该项 `status=unknown`，外层 `status=partial`。
- **任务对象读取失败**：权限不足或超时时无法确认该类型任务是否存在，返回 `status=partial`；两类都未命中时 `data.jobs=[]`，另一类已命中时仍返回已命中的任务项。
- **任务确实不存在**：`errors[0].code=TARGET_NOT_FOUND` 表示 ACJob 和 VCJob 两类对象都明确不存在。此时应明确告知用户该 namespace 下没有该任务，并建议核对任务名和 namespace。
- **`data.jobs[].pods` 恒为数组**：任务对象存在但归属无法核验或 Pod 列表不完整时是 `[]`，字段不会缺失，可直接读取。
- **`CrashLoopBackOff` 只出现在 `pods[].status`，是 Pod 级状态，不是任务状态**：任务状态只随任务对象变化，不要用 Pod 状态反推任务状态，也不要把任务本身说成"CrashLoopBackOff"。
- 旧口径的 ranktable 状态、rank/server 计数、server 与设备分布、调度原因列表都不在返回中；用户追问时如实说明本工具不提供，不要编造。

## 无数据与异常提示

- 外层 `status` 是**查询质量**而非任务成败：`ok` 说明本次结果完整；`partial` 说明只查到一部分——先给已观察到的结果，再说缺口，**缺口明细不在返回中**（`errors[]` 仍为空，只能凭 `request_id` 查服务端日志）；`error` 表示本次没有可用的任务结果，`data` 为 `null`，按 `errors[].code` 说明原因。其中 `TARGET_NOT_FOUND` 表示该 namespace 下确实没有这个任务，其它 `error` 不要猜成“任务不存在/一切正常”。
- `errors[]` 只承载执行失败（`INVALID_ARGUMENT` / `TOOL_NOT_FOUND` / `TARGET_NOT_FOUND` / `INTERNAL_ERROR`），条目含 `code` 与 `message`，`retryable` 恒为 `false`，不要据此自动重试。
- 仅 `status=ok` 时空 Pod 列表才可读作"当前没有关联 Pod"。
- 只读技能：不执行重启、删除或其他变更；需要动作时引导用户走命令行或变更流程。

## 回答格式（三段式，缺一不可）

1. **总结**：1~3 句直接回答，先给结论（任务是 running/failed/无法确认，或该 namespace 下不存在该任务）。
2. **依据**：逐条列出结论出处，写清工具名与字段路径（如 `task_status` → `data.jobs[].status`、`data.jobs[].pods[].status`），数值与状态必须与返回一致。
3. **说明与建议**：若 `errors[0].code=TARGET_NOT_FOUND`，明确说明该 namespace 下未找到该任务，建议核对任务名和 namespace；若为 `partial`（例如 `data.jobs` 为空或状态缺口）或发生截断，先交代本次缺口与限制，并建议核对任务名和 namespace 等可能原因。

三段都要写，也不要把整段信封 JSON 贴给用户。

## 禁止事项

- 不编造返回里没有的字段、Pod 名或计数；空 Pod 列表不等于任务健康。
- 不把技能名当工具名：工具名必须是 `task_status`（本技能名是 `task-status`）。
- 不跨技能臆测：设备故障查 `faulty_device`，隔离名单查 `isolated_device`，资源查 `cluster_resource`，任务状态查 `task_status`，任务日志诊断查 `diagnose`。

契约依据：`agent-core/tools/builtin.py`（工具注册）、`query_schemas.py`（入参与返回模型）。
