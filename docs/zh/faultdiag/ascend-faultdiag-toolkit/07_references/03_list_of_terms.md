# 术语表

本章节介绍ascend-fd-tk的术语定义。

| 术语              | 说明 |
|-----------------|------|
| AIV             | NPU 算子执行 / 总线访问相关的故障类型，触发后可能导致 NPU 热复位 |
| BER             | Bit Error Rate，误码率，衡量链路传输质量的指标，用于诊断链路稳定性 |
| BMC             | Baseboard Management Controller，基板管理控制器 |
| CDR             | Clock Data Recovery，时钟数据恢复 |
| FaultLevel      | 故障等级分类，包含故障态、次故障态、亚健康态三级 |
| FRU             | Field Replaceable Unit，现场可更换单元 |
| HBM             | High Bandwidth Memory，高带宽内存 |
| Host            | 主机服务器，运行训练或推理任务的计算节点 |
| hinicadm5       | 华为 hinic 网卡管理命令行工具，用于查询网卡列表、端口数及 SFP 光模块信息 |
| iBMC            | Intelligent Baseboard Management Controller，华为服务器智能基板管理控制器 |
| IIC             | Inter-Integrated Circuit，集成电路总线 |
| L1 交换机          | 灵衢网络第一层交换设备，实现单机内多 NPU 高速互通 |
| L2 交换机          | 灵衢网络第二层交换设备，完成跨机柜算力节点互联 |
| LLD.xlsx        | 机房位置配置文件，含「灵衢L1网络对应关系」「灵衢L2网络对应关系」两个 Sheet |
| NIC             | Network Interface Card，网卡。通过 hinicadm5 命令采集 NIC 端口 SFP 光模块 lane 级信息用于诊断 |
| PoDManager      | Atlas 950 SuperPoD液冷超节点的设备统一管理入口。配置其 IP 后工具登录并按槽位逐台采集信息 |
| PSIP            | Power Supply Integrated Package，NPU 供电集成模块（如 6A PSIP、20A PSIP），故障时需联系运维处理 |
| PSU             | Power Supply Unit，电源模块，工具可检测 PSU 过温等告警 |
| RoCE            | RDMA over Converged Ethernet，基于以太网的 RDMA 技术 |
| RoCE 交换机        | RoCE 参数平面使用的叶脊以太网交换机，承载参数同步、数据读写等业务流量 |
| SerDes          | Serializer / Deserializer，串行器 / 解串器 |
| SEL             | System Event Log，系统事件日志（BMC 侧） |
| SNR             | Signal-to-Noise Ratio，信噪比 |
| SFP             | Small Form-factor Pluggable，小封装可插拔收发器。NIC 端口使用 SFP 光模块，通过 hinicadm5 命令采集 lane 级指标 |
| SPOD            | Single Port Of Death，NPU 故障端口定位信息 |
| TX LoL / RX LoL | 发送 / 接收失锁（Loss of Lock） |
| TX Los / RX Los | 发送 / 接收信号丢失（Loss of Signal） |
| uncorr_cw_cnt   | Uncorrectable Codeword Count，不可纠正码字数 |
| VRP             | Versatile Routing Platform，华为通用路由平台操作系统，交换机需运行 VRP 以支持工具采集命令 |

>[!NOTE]
> 更多术语请参见[昇腾术语表](https://www.hiascend.com/document/detail/zh/Glossary/gls/gls_0001.html)。
