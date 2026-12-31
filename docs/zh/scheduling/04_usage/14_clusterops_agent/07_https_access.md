# WebUI登录与凭据<a name="ZH-CN_TOPIC_00000026clusteropswebui01"></a>

登录WebUI需使用共享token。本文说明token的获取与登录流程，以及浏览器会话、访问限流、更换token、证书规则和相关配置项。

浏览器访问`https://<节点IP>:30443/ui/`，未登录时自动展示登录页，输入共享token登录后进入WebUI。

## 快速开始<a name="sectionhttpsquickstart"></a>

1. **获取共享token**（在可访问集群Kubernetes API的机器上执行，通常为K8s管理节点；命名空间按实际部署替换，通用模板为`mindx-dl`）：

   ```bash
   kubectl -n mindx-dl get secret agent-core-webui-token \
     -o jsonpath='{.data.token}' | base64 -d; echo
   ```

2. **打开页面**：浏览器访问`https://<节点IP>:30443/ui/`。证书为自签，首次访问会出现浏览器告警，确认继续即可。
3. **登录**：在登录页输入token。登录成功后进入WebUI。

## 浏览器会话<a name="sectionhttpssession"></a>

- 登录成功后，token会保存在当前浏览器的本地存储中；刷新页面或新开标签页会自动校验，通过后直接进入WebUI，无需重复输入。
- 点击页面上的退出登录按钮会清除本地token并回到登录页。
- token被更换后，已登录页面在下一次请求时会收到200 + `X-WebUI-Auth: unauthenticated`，自动回到登录页，需要输入新的token。

## 限流<a name="sectionhttpsratelimit"></a>

- 全部HTTPS请求共用一个额度：默认60秒内最多600个请求，不区分来源IP或用户。
- 需要token的请求超出限额返回429；登录页不受影响，始终可访问。
- 无需token的请求同样会计入额度，占用已认证请求的份额。

>[!NOTE]
>
> 参数见[配置项](#sectionhttpsconfig)；非法值回退默认值并告警。

## 凭据存储（Kubernetes Secret）<a name="sectionhttpssecrets"></a>

共享token与证书保存在部署命名空间内的两个Kubernetes Secret资源中，由组件自动创建和维护，无需手工准备：

- `agent-core-webui-token`：存放共享token。token不会因组件重启而改变，更换方式见[更换token](#sectionhttpsrotatetoken)。
- `agent-core-webui-tls`：存放自签证书与私钥；证书覆盖的地址与规则见[证书](#sectionhttpscert)。

## 更换token<a name="sectionhttpsrotatetoken"></a>

默认通过删除Pod重建的方式更换（命令在可访问集群Kubernetes API的机器上执行）：

1. 删除token Secret：

   ```bash
   kubectl -n mindx-dl delete secret agent-core-webui-token
   ```

2. 删除Pod，等待Deployment自动重建：

   ```bash
   kubectl -n mindx-dl delete pod -l app=agent-core
   ```

3. 重建完成后，按[快速开始](#sectionhttpsquickstart)获取新token。

>[!NOTE]
>
> - 删除Secret并重建Pod后，旧token失效：使用旧token的接口请求会收到200 + `X-WebUI-Auth: unauthenticated`，已登录的浏览器页面回到登录页；所有调用方需同步更新token。
>
> - 只删除Pod而不删除Secret时，组件会复用原token。

## 证书<a name="sectionhttpscert"></a>

- 组件使用自签证书（RSA 4096 / SHA-256，有效期365天），浏览器首次访问会提示证书不受信任，选择继续访问即可。
- 组件仅在启动时校验证书，校验不通过则不启用HTTPS，WebUI无法访问。
- 证书覆盖的地址：启动时集群全部节点的内网IP、Pod所在节点IP（`HOST_IP`）、环境变量`WEBUI_TLS_SANS`中配置的IP/域名，以及`agent-core-ui`、`agent-core-ui.<命名空间>`、`agent-core-ui.<命名空间>.svc`、`agent-core-ui.<命名空间>.svc.cluster.local`。如需通过其他域名或地址访问，先将该域名或地址加入`WEBUI_TLS_SANS`（见[配置项](#sectionhttpsconfig)）并重启Pod。
- HTTPS访问使用TLS 1.2及以上版本的协议加密。

### 续签时机<a name="sectionhttpscertrenewal"></a>

- 每次启动时检查证书：已过期、距到期不足30天、或节点IP / Service域名变化导致证书未覆盖时，自动重签。
- 运行期间不后台重签：新增节点或修改环境变量`WEBUI_TLS_SANS`后，需重启Pod重签证书，新地址才会被纳入覆盖。
- 证书在运行中到期不会中断服务，但浏览器访问会持续提示证书已过期（经域名访问时无法跳过告警）；重启Pod后自动重签恢复。
- 证书尚未生效（生效时间晚于当前时间）时不进行重签，HTTPS保持关闭。

## 配置项<a name="sectionhttpsconfig"></a>

以下配置项均为组件启动时读取的环境变量，在部署清单 [`agent-core.yaml`](../../../../../component/ascend-clusterops-agent/build/agent-core.yaml)的Deployment `env`段中设置，修改后需重新应用部署清单，Pod重启后生效：

| 配置项                           | 默认值          | 说明                                                                                                                                                                        | 生效方式            | 取值范围及非法值处理                                    |
| -------------------------------- | --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------- | ------------------------------------------------------- |
| `WEBUI_HTTPS_PORT`               | `9743`          | HTTPS端口（容器内）；修改时同步调整Service `agent-core-ui`的端口映射（`targetPort`）                                                                                        | 重启Pod             | 取值范围1024～65535，且不能与HTTP端口相同，否则启动失败 |
| `WEBUI_TLS_SANS`                 | 空              | 额外加入证书覆盖范围的地址，逗号分隔的IP/域名；新增地址在下次启动时重签证书，删除不重签                                                                                     | 重启Pod             | 无法识别的地址忽略；最多100个                           |
| `WEBUI_RATELIMIT_MAX_REQUESTS`   | `600`           | 限流周期内允许的请求数                                                                                                                                                      | 重启Pod             | 取值范围1～1000000，非法时回退默认值`600`并告警         |
| `WEBUI_RATELIMIT_WINDOW_SECONDS` | `60`            | 限流周期长度（秒）                                                                                                                                                          | 重启Pod             | 取值范围1～3600，非法时回退默认值`60`并告警             |
| `POD_NAMESPACE`                  | Pod所在命名空间 | 部署命名空间；修改时需同步修改`agent-core.yaml`与`node-collector.yaml`内所有资源的命名空间与宿主机日志目录，以及`node-collector.yaml`内上报agent-core的地址（`AGENT_ADDR`） | 重启Pod             | 缺失或非法时回退到Pod所在命名空间                       |
| `HOST_IP`                        | Pod所在节点IP   | 节点IP，加入证书覆盖范围                                                                                                                                                    | Pod重启或迁移时更新 | 非法地址忽略                                            |
