# 通过Grafana使用<a name="ZH-CN_TOPIC_000000_npu_grafana"></a>

本章节指导用户安装部署Grafana软件，并通过Grafana查看NPU资源监测的相关数据信息。

## 前置条件<a name="section_npu_grafana_prerequisites"></a>

Grafana本身不采集NPU指标，需要根据选用的数据源完成以下组件的安装与配置：

- NPU Exporter已安装并正常运行。安装方法参见[安装NPU Exporter](../../../05_developer_guide/00_installation_deployment/00_manual_installation/03_npu_exporter.md)章节。
- 使用Prometheus数据源时，已安装并启动Prometheus，且已配置NPU Exporter抓取目标。安装和配置方法参见[通过Prometheus使用](./02_working_with_prometheus.md)章节。
- 使用Telegraf数据源时，已安装Telegraf，且已配置NPU Exporter抓取目标。安装和配置方法参见[通过Telegraf使用](./03_working_with_telegraf.md)章节。

## 安装Grafana<a name="section_npu_grafana_install"></a>

以下载Grafana OSS的Linux AMD64 tar.gz安装包为例，版本号、安装包名称和解压目录请根据实际情况调整。

1. 进入[Grafana官方下载页面](https://grafana.com/grafana/download)，选择需要安装的版本，下载安装包，例如`grafana-12.4.2.linux-amd64.tar.gz`。
2. 将上述安装包上传到管理节点任意路径。
3. 在安装包所在目录执行以下命令，解压安装包。示例如下。

    ```shell
    tar -zxvf grafana-12.4.2.linux-amd64.tar.gz -C /opt
    ```

4. 创建Grafana的systemd服务配置文件。

    ```shell
    vi /etc/systemd/system/grafana.service
    ```

    参考以下内容写入文件。

    ```ini
    [Unit]
    Description=Grafana
    After=network-online.target
    Wants=network-online.target

    [Service]
    Type=simple
    WorkingDirectory=/opt/grafana-12.4.2
    ExecStart=/opt/grafana-12.4.2/bin/grafana server --homepath /opt/grafana-12.4.2
    Restart=on-failure
    RestartSec=5
    LimitNOFILE=65536

    [Install]
    WantedBy=multi-user.target
    ```

    按“Esc”键，输入`:wq!`保存并退出。

5. 执行以下命令，加载systemd配置并启动Grafana。

    ```shell
    systemctl daemon-reload
    systemctl enable grafana
    systemctl start grafana
    ```

6. 执行以下命令，确认Grafana服务状态。

    ```shell
    systemctl status grafana --no-pager
    ```

    回显示例如下，`Active`为`active (running)`表示服务已正常启动。

    ```ColdFusion
    ● grafana.service - Grafana
         Loaded: loaded (/etc/systemd/system/grafana.service; enabled; preset: enabled)
         Active: active (running) since ...
    ```

7. 执行以下命令，确认Grafana健康状态。

    ```shell
    curl http://127.0.0.1:3000/api/health
    ```

    回显示例如下，`database`为`ok`表示服务正常且数据库连接正常。

    ```ColdFusion
    {"database":"ok","version":"12.4.2"}
    ```

8. 打开浏览器，在地址栏输入`http://<管理节点IP>:<端口号>`并按“Enter”，进入Grafana登录页面，默认端口为3000。首次登录时，使用默认账号和密码登录，并按提示修改密码。

## 配置Prometheus数据源<a name="section_npu_grafana_datasource"></a>

1. 登录Grafana后，在左侧导航栏选择**Connections > Data sources**。
2. 点击**Add new data source**，选择**Prometheus**。
3. 配置以下参数：
    - **Name**：自定义数据源名称，例如`npu-prometheus`。
    - **Prometheus server URL**：Prometheus服务的访问地址，例如`http://<管理节点IP>:<Prometheus端口>`。使用仓库自带的`prometheus.yaml`时，Prometheus的NodePort默认为30003；若Prometheus以二进制方式部署，请使用实际端口（如9090）。
4. 点击**Save & test**，出现连接成功提示即可。

>[!NOTE]
>Grafana的数据源必须指向Prometheus服务，不能直接配置为NPU Exporter的8082端口。

## 导入Telegraf数据（可选）<a name="section_npu_grafana_telegraf"></a>

Grafana不能直接导入Telegraf输出的行协议数据。使用Telegraf时，需要额外部署InfluxDB 1.x作为时序数据库，并完成基本准备：

- InfluxDB已安装并启动，HTTP服务（默认端口8086）可访问。
- Telegraf已配置`[[outputs.influxdb]]`，将数据写入指定的数据库；如果Telegraf已经在运行，修改配置后需要重启Telegraf。
- InfluxDB和Telegraf的具体安装、配置方法可参见[InfluxDB官方文档](https://docs.influxdata.com/influxdb/v1.8/)和[通过Telegraf使用](./03_working_with_telegraf.md)章节。

### 配置InfluxDB数据源<a name="section_npu_grafana_influxdb_datasource"></a>

1. 在Grafana左侧导航栏选择**Connections > Data sources**，点击**Add new data source**，选择**InfluxDB**。
2. 配置数据源：
    - **Name**：自定义数据源名称，例如`npu-influxdb`。
    - **Query language**：选择**InfluxQL**。
    - **HTTP URL**：InfluxDB服务的访问地址，默认端口为8086。
    - **Database**：填写已配置好的InfluxDB数据库名称。
    - 如果InfluxDB启用了认证，请同时填写**User**和**Password**。
3. 点击**Save & test**验证连接，出现连接成功提示即可。

## 使用示例<a name="section_npu_grafana_temperature_example"></a>

>[!NOTE]
>本文的NPU芯片温度示例以Prometheus数据源为例。

以下以`npu_chip_info_temperature`指标为例，介绍创建单个指标面板的步骤。

1. 在左侧导航栏选择**Dashboards > New > New dashboard**，点击**Add visualization**。
2. 在面板编辑页选择已配置的Prometheus数据源，并在查询编辑器中输入以下查询语句：

    ```promql
    npu_chip_info_temperature
    ```

3. 在查询编辑器下方展开**Options**（查询选项），将**Legend**设置为**Custom**（如果当前直接显示为输入框，则跳过此步），然后在输入框中填写`NPU {{id}}`，用于按NPU编号区分不同芯片的温度曲线。
4. 在右上角的**All visualizations**区域选择**Time series**；在右侧**Standard options > Unit**中选择**Temperature > Celsius (°C)**，时间范围选择**Last 15 minutes**。
5. 点击**Save dashboard**，输入看板名称（例如`NPU资源监测示例`）并保存。
6. 打开看板，即可查看各NPU芯片的温度曲线。

    **图 1**  查看NPU芯片温度<a name="fig-npu-grafana-temperature"></a>
    ![查看NPU芯片温度](../../../../figures/scheduling/Grafana-示例01.png "查看NPU芯片温度")

## 配置监控看板<a name="section_npu_grafana_dashboard"></a>

1. 在左侧导航栏选择**Dashboards > New > New dashboard**，点击**Add visualization**。
2. 在面板编辑页选择已配置的Prometheus数据源，并在查询编辑器中按需选择NPU资源相关指标。
3. 在面板编辑页右侧的**All visualizations**区域（通常位于右上角）选择展示方式，例如**Time series**用于时间序列、**Gauge**用于仪表显示、**Stat**用于统计值、**Table**用于表格展示，可根据列标签筛选数据等。
4. 根据业务需要，可在**Thresholds**中设置数据的正常阈值和显示颜色，便于直观判断当前数据是否正常。
5. 点击**Save dashboard**保存看板。
6. 如需继续添加面板，进入该看板的编辑模式，点击**Add > Visualization**，重复步骤2～4配置新面板，然后再次保存看板。

保存后，在左侧导航栏选择**Dashboards**，即可在列表中直接打开之前保存的看板；进入编辑模式后还可继续修改看板配置。

Dashboard由一个或多个Panel(面板)组成，开发者可以根据业务需要自行设计Dashboard的排版和组件，构建自己的监控平台。在Dashboard编辑模式下，可通过拖拽调整Panel的位置和大小。例如，本示例将芯片健康数量放在上方，使用Stat Panel展示异常和正常数量；下方使用Table展示各芯片健康状态，使用Time series展示芯片温度趋势。

**图 2**  自定义NPU监控Dashboard示例<a name="fig-npu-grafana-dashboard-layout"></a>
![自定义NPU监控Dashboard示例](../../../../figures/scheduling/Grafana-示例02.png "自定义NPU监控Dashboard示例")

## 注意事项<a name="section_npu_grafana_notes"></a>

- Grafana、Prometheus、Telegraf和NPU Exporter可以部署在同一服务器，也可以部署在不同节点。跨节点访问时，数据源地址必须填写Grafana所在节点能够访问的IP地址、域名或NodePort地址，不能使用`127.0.0.1`或`localhost`。
- 多节点场景可通过节点字段切换节点信息：使用Prometheus数据源时，通常按`instance`标签筛选（部分部署中节点名可能映射到`job`标签）。

## 常见问题<a name="section_npu_grafana_faq"></a>

### 无法打开Grafana页面<a name="section_npu_grafana_unreachable"></a>

执行`systemctl status grafana --no-pager`确认Grafana服务已启动；若启动失败，执行`journalctl -u grafana -n 100 --no-pager`查看日志。同时确认管理节点3000端口未被其他进程占用，并检查防火墙或安全组是否放通该端口。

### 数据源连接失败或看板无数据<a name="section_npu_grafana_no_data"></a>

#### Prometheus数据源

1. 检查Grafana数据源中的Prometheus地址和端口是否正确。
2. 在Prometheus页面的**Status > Target health**中，确认NPU Exporter对应抓取任务的**State**为`UP`。
3. 在管理节点执行`curl http://<管理节点IP>:<Prometheus端口>`，确认Prometheus服务可访问。

#### Telegraf/InfluxDB数据源

1. 检查Telegraf的`[[outputs.influxdb]]`配置：`urls`是否与Grafana数据源中配置的InfluxDB地址一致，`database`是否与Grafana数据源中的数据库名称一致；同时查看Telegraf日志中是否有写入失败或连接异常记录。
2. 修改Telegraf配置后需重启Telegraf，再刷新Grafana看板。
