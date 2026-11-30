# Prometheus Metrics接口<a name="ZH-CN_TOPIC_0000002511346366"></a>

## 功能说明<a name="section_dpu_metrics_desc"></a>

提供Metrics接口，供Prometheus调用和集成。

## URL<a name="section_dpu_metrics_url"></a>

`GET http://ip:port/metrics`

>[!NOTE]
>DPU Exporter默认侦听端口8083，请求IP为部署节点IP。

## 请求参数<a name="section_dpu_metrics_params"></a>

无

## 响应说明<a name="section_dpu_metrics_response"></a>

按照Prometheus的专用格式返回数据，仅供参考，以实际回显为准。DPU Exporter采集以下三类指标：

- [全局指标（DPU卡级）](#section_global_metrics)
- [全局指标（RDMA设备级）](#section_rdma_metrics)
- [Interface级指标](#section_interface_metrics)

## 全局指标（DPU卡级）<a name="section_global_metrics"></a>

通过`hinicadm5 counter -t 1 -i hinic0 -f feature:ROCE`命令查询DPU卡的RoCE计数器（详见[hinicadm5 counter命令说明](https://support.huawei.com/enterprise/zh/doc/EDOC1100587368/3885f9bc?idPath=23710424%7C251364417%7C261608284%7C262279635%7C266404674#ZH-CN_TOPIC_0000002578666279)），经白名单过滤并格式化后输出。指标名格式为`dpu_<metric_name>`（metric_name为小写），label包含`card`和`card_type`。

### 默认白名单

当未配置自定义白名单时，使用以下默认白名单过滤指标：

`roce_err_ctr_*`、`roce_warn_ctr_*`、`roce_cmdq_ctr_roce_cmd_2err_qp`、`roce_cmdq_ctr_roce_cmd_sqerr2rts_qp`、`roce_cmdq_ctr_roce_data_cqe_ro_enable`、`roce_cmdq_ctr_roce_rq_cqe_128_enable`、`roce_cmdq_ctr_roce_sq_cqe_128_enable`、`roce_cmdq_ctr_shadow_function_invalid`、`roce_dp_ctr_ccp_token_not_enough`、`roce_dp_ctr_db_mtu_error_cnt`、`roce_dp_ctr_sq_datalen_over_limit_cnt`、`roce_dp_ctr_rr_ecn_rx`、`roce_dp_ctr_sw_ecn_rx`、`roce_dp_ctr_cnp_rx_entry`、`roce_dp_ctr_cnp_tx_entry`、`roce_dp_ctr_fast_cnp_event_entry`、`roce_dp_ctr_port_cnp_rx_entry`、`roce_dp_ctr_port_cnp_tx_entry`。

白名单的配置方法和匹配规则详见[白名单配置说明](../05_developer_guide/00_installation_deployment/00_manual_installation/12_dpu_exporter.md#白名单配置说明)。

### 响应示例

```output
# HELP dpu_roce_cmdq_ctr_ext_cmd roce counter: cmdq_ctr_ext_cmd
# TYPE dpu_roce_cmdq_ctr_ext_cmd gauge
dpu_roce_cmdq_ctr_ext_cmd{card="hinic0",card_type="CAL_2X400G_UB_EXP"} 2
dpu_roce_cmdq_ctr_roce_cc_resource_drain{card="hinic0",card_type="CAL_2X400G_UB_EXP"} 1
...
```

## 全局指标（RDMA设备级）<a name="section_rdma_metrics"></a>

通过执行`rdma resource show`命令从Linux RDMA子系统查询当前网络命名空间（netns）内可见的RDMA设备的资源计数。指标名格式为`dpu_roce_<metric_name>`，label包含`rdma_device`，取值为命令输出中的RDMA设备名。各指标依次取自`pd`、`cq`、`qp`、`cm_id`、`mr`、`ctx`、`srq`字段。

**表 1**  RDMA指标

|指标名|说明|Labels|类型|
|------|----|------|----|
|dpu_roce_pd|RDMA设备上的保护域（PD）数量|rdma_device|gauge|
|dpu_roce_cq|RDMA设备上的完成队列（CQ）数量|rdma_device|gauge|
|dpu_roce_qp|RDMA设备上的队列对（QP）数量|rdma_device|gauge|
|dpu_roce_cm_id|RDMA设备上的通信管理ID（CM ID）数量|rdma_device|gauge|
|dpu_roce_mr|RDMA设备上的内存区域（MR）数量|rdma_device|gauge|
|dpu_roce_ctx|RDMA设备上的上下文（CTX）数量|rdma_device|gauge|
|dpu_roce_srq|RDMA设备上的共享接收队列（SRQ）数量|rdma_device|gauge|

以上指标均通过`rdma resource show`命令采集。当某个RDMA设备的某个指标连续未取到有效值时，前2个采集周期保留最近一次有效值，第3个采集周期起不再上报该指标；设备的所有指标均不再上报后，该设备也不再上报。新发现的设备在首次取到有效值前不上报。`rdma resource show`命令执行失败、输出为空或未解析到设备时，按上述缺失规则处理。

RDMA指标仅包含当前netns内可见的设备；当RDMA子系统运行在`exclusive`模式时，分配到其他netns的设备不会出现在指标中。

### 响应示例

```output
# HELP dpu_roce_qp Number of RDMA queue pairs (QP) on the RDMA device
# TYPE dpu_roce_qp gauge
dpu_roce_pd{rdma_device="hrn5_0"} 2
dpu_roce_cq{rdma_device="hrn5_0"} 1
dpu_roce_qp{rdma_device="hrn5_0"} 1
dpu_roce_cm_id{rdma_device="hrn5_0"} 0
dpu_roce_mr{rdma_device="hrn5_0"} 0
dpu_roce_ctx{rdma_device="hrn5_0"} 0
dpu_roce_srq{rdma_device="hrn5_0"} 0
...
```

## Interface级指标<a name="section_interface_metrics"></a>

通过读取`/sys/class/net/<interface_name>/`目录下的文件采集网络接口的链路状态和流量统计指标。指标名格式为`dpu_interface_<metric_name>`，label包含`card`和`interface`。

**表 2**  Interface级指标

|指标名|说明|Labels|类型|
|------|----|------|----|
|dpu_interface_carrier|物理链路载波状态（1=up, 0=down, -1=unknown）|card, interface|gauge|
|dpu_interface_carrier_changes|物理链路载波状态发生改变的累计次数|card, interface|counter|
|dpu_interface_operstate|网络接口的当前操作状态（1=up, 0=down, -1=other）|card, interface|gauge|
|dpu_interface_collisions|发送时检测到的数据包冲突数|card, interface|counter|
|dpu_interface_multicast|网络接口成功接收的多播（Multicast）数据包总数|card, interface|counter|
|dpu_interface_rx_bytes|网络接口成功接收的总数据量|card, interface|counter|
|dpu_interface_rx_packets|网络接口成功接收的总数据包数量|card, interface|counter|
|dpu_interface_rx_errors|接收过程中发生的总错误数|card, interface|counter|
|dpu_interface_rx_dropped|接收时丢弃的数据包数|card, interface|counter|
|dpu_interface_rx_crc_errors|接收时CRC失败的数据包数|card, interface|counter|
|dpu_interface_rx_frame_errors|接收时帧对齐错误的数据包数|card, interface|counter|
|dpu_interface_rx_fifo_errors|接收时由于硬件FIFO缓冲区溢出而丢失的数据包数|card, interface|counter|
|dpu_interface_rx_length_errors|接收时长度不符合规范的数据包数|card, interface|counter|
|dpu_interface_rx_missed_errors|接收时因硬件原因而错过/丢失的数据包数|card, interface|counter|
|dpu_interface_rx_over_errors|接收端过载导致的错误数|card, interface|counter|
|dpu_interface_rx_compressed|接收到的压缩数据包数量|card, interface|counter|
|dpu_interface_rx_nohandler|接收到的数据包因没有对应的协议处理器而被内核丢弃的数量|card, interface|counter|
|dpu_interface_tx_bytes|网络接口成功发送的总数据量|card, interface|counter|
|dpu_interface_tx_packets|网络接口成功发送的总数据包数量|card, interface|counter|
|dpu_interface_tx_errors|发送过程中发生的总错误数|card, interface|counter|
|dpu_interface_tx_dropped|发送时丢弃的数据包数|card, interface|counter|
|dpu_interface_tx_aborted_errors|发送过程中被异常中止的错误次数|card, interface|counter|
|dpu_interface_tx_carrier_errors|发送时载波错误数|card, interface|counter|
|dpu_interface_tx_fifo_errors|发送时由于硬件FIFO缓冲区下溢（欠载）而未能成功发送的数据包数|card, interface|counter|
|dpu_interface_tx_heartbeat_errors|发送时心跳信号丢失的错误数|card, interface|counter|
|dpu_interface_tx_window_errors|发送时的窗口错误数|card, interface|counter|
|dpu_interface_tx_compressed|发送的压缩数据包数量|card, interface|counter|

### 响应示例

```output
# HELP dpu_interface_carrier link carrier status (1=up, 0=down)
# TYPE dpu_interface_carrier gauge
dpu_interface_carrier{card="hinic0",interface="ens3f0"} 1
dpu_interface_rx_bytes{card="hinic0",interface="ens3f0"} 1234567890
dpu_interface_tx_bytes{card="hinic0",interface="ens3f0"} 987654321
...
```

## 健康探针<a name="section_dpu_health_probe"></a>

DPU Exporter启动组件内的HTTP健康探针服务，用于K8s livenessProbe机制探测组件存活状态。探针服务与DPU Exporter的业务HTTP服务完全解耦，使用独立端口（与Metrics端口8083互不影响）。

**表 3**  健康探针接口

| 项目 | 说明 |
|------|------|
| 路径 | `/` |
| 方法 | GET |
| 默认端口 | 11259 |
| 协议 | HTTP（正确配置`--tls-cert-file`和`--tls-private-key-file`参数时为HTTPS） |

**表 4**  响应说明

| 状态码 | 触发条件 | 说明 |
|--------|---------|------|
| 200 OK | 组件正常运行 | 响应体为 `ok` |
| 404 Not Found | 请求路径非 `/` | 探针只响应根路径 |
| 405 Method Not Allowed | 请求方法非GET | K8s livenessProbe默认使用GET，正常不会触发 |
| 503 Service Unavailable | 注册了自定义健康检查回调且检查失败 | 响应体包含具体错误信息 |

**K8s livenessProbe配置示例：**

```yaml
livenessProbe:
  httpGet:
    path: /
    port: 11259
    scheme: HTTP
  initialDelaySeconds: 10
  periodSeconds: 15
  timeoutSeconds: 5
  failureThreshold: 3
```

健康探针的启动参数说明详见[DPU Exporter启动参数](../05_developer_guide/00_installation_deployment/00_manual_installation/12_dpu_exporter.md#参数说明)。
