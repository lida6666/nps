# Web API

> 除 `AuthController` 和 `LoginController` 外，所有接口均需通过鉴权，详见 [API 鉴权说明](api.html)。

## 通用响应格式

| 响应类型 | 格式 |
| --- | --- |
| 成功 | `{"status": 1, "msg": "success"}` |
| 成功（含 id） | `{"status": 1, "msg": "success", "id": 123}` |
| 失败 | `{"status": 0, "msg": "error message"}` |
| 列表 | `{"rows": [...], "total": 100}` |

> 单个查询接口（`GetClient`、`GetOneTunnel`、`GetHost`）返回 `{"code": 1, "data": {...}}` 或 `{"code": 0}`。

---

## Client 客户端管理

### 客户端列表

```
POST /client/list/
```

| 参数 | 含义 |
| --- | --- |
| search | 搜索关键词 |
| sort | 排序字段 |
| order | asc 正序 / desc 倒序 |
| offset | 分页起始 |
| limit | 每页条数 |

返回 `AjaxTable` 格式，额外含 `ip`、`bridgeType`、`bridgePort` 字段。

---

### 获取单个客户端

```
POST /client/getclient/
```

| 参数 | 含义 |
| --- | --- |
| id | 客户端 id |

---

### 添加客户端

```
POST /client/add/
```

| 参数 | 含义 |
| --- | --- |
| remark | 备注 |
| vkey | 客户端验证密钥 |
| u | basic 权限认证用户名 |
| p | basic 权限认证密码 |
| compress | 是否压缩传输，`true` / `false` |
| crypt | 是否加密传输，`true` / `false` |
| config_conn_allow | 是否允许客户端以配置文件模式连接，`true` / `false` |
| rate_limit | 带宽限制，单位 KB/s，留空不限制 |
| flow_limit | 流量限制，单位 M，留空不限制 |
| max_conn | 最大连接数，留空不限制 |
| max_tunnel | 最大隧道数，留空不限制 |
| web_username | web 用户登录用户名 |
| web_password | web 用户登录密码 |
| blackiplist | 黑名单 IP 列表，`\r\n` 分隔 |
| ipwhite | 是否开启 IP 白名单，`true` / `false` |
| ipwhitepass | IP 白名单授权密码 |
| ipwhitelist | 白名单 IP 列表，`\r\n` 分隔 |
| expire_time | 到期时间，留空表示永不过期。支持格式：`2006-01-02 15:04:05`、`2006-01-02 15:04`、`2006-01-02T15:04:05`、`2006-01-02T15:04`、`2006-01-02` |

---

### 修改客户端

```
POST /client/edit/
```

| 参数 | 含义 |
| --- | --- |
| id | 要修改的客户端 id |
| remark | 备注 |
| vkey | 客户端验证密钥（仅管理员可修改） |
| u | basic 权限认证用户名 |
| p | basic 权限认证密码 |
| compress | 是否压缩传输，`true` / `false` |
| crypt | 是否加密传输，`true` / `false` |
| config_conn_allow | 是否允许客户端以配置文件模式连接，`true` / `false` |
| rate_limit | 带宽限制，单位 KB/s（仅管理员可修改） |
| flow_limit | 流量限制，单位 M（仅管理员可修改） |
| max_conn | 最大连接数（仅管理员可修改） |
| max_tunnel | 最大隧道数（仅管理员可修改） |
| web_username | web 用户登录用户名 |
| web_password | web 用户登录密码 |
| blackiplist | 黑名单 IP 列表，`\r\n` 分隔 |
| ipwhite | 是否开启 IP 白名单，`true` / `false` |
| ipwhitepass | IP 白名单授权密码 |
| ipwhitelist | 白名单 IP 列表，`\r\n` 分隔 |
| expire_time | 到期时间，格式同新增接口 |
| flow_inlet | 入口流量，单位字节，传入则覆盖原值（留空不修改） |
| flow_export | 出口流量，单位字节，传入则覆盖原值（留空不修改） |

---

### 更改客户端状态

```
POST /client/changestatus/
```

| 参数 | 含义 |
| --- | --- |
| id | 客户端 id |
| status | `true` 启用 / `false` 禁用 |

---

### 删除客户端

```
POST /client/del/
```

| 参数 | 含义 |
| --- | --- |
| id | 要删除的客户端 id |

---

## Index 隧道管理

### 隧道列表

```
POST /index/gettunnel/
```

| 参数 | 含义 |
| --- | --- |
| client_id | 客户端 id |
| type | 隧道类型：`tcp`、`udp`、`httpProxy`、`socks5`、`secret`、`p2p`、`file` |
| search | 搜索关键词 |
| sort | 排序字段 |
| order | asc 正序 / desc 倒序 |
| offset | 分页起始 |
| limit | 每页条数 |

---

### 获取单条隧道

```
POST /index/getonetunnel/
```

| 参数 | 含义 |
| --- | --- |
| id | 隧道 id |

---

### 添加隧道

```
POST /index/add/
```

| 参数 | 含义 |
| --- | --- |
| client_id | 客户端 id |
| type | 隧道类型：`tcp`、`udp`、`httpProxy`、`socks5`、`secret`、`p2p`、`file` |
| remark | 备注 |
| port | 服务端端口（端口为 0 或留空时自动分配） |
| server_ip | 绑定的服务端 IP（多 IP 场景） |
| target | 内网目标，格式 `ip:端口` |
| local_proxy | 是否转发到 nps 服务器本地，`true` / `false` |
| password | 隧道密码（secret 模式） |
| local_path | 本地文件路径（file 模式） |
| strip_pre | URL 前缀去除（httpProxy 模式） |
| proto_version | 协议版本 |

---

### 复制隧道

```
POST /index/copy/
```

| 参数 | 含义 |
| --- | --- |
| id | 要复制的源隧道 id |

复制后自动分配新端口和新 id，其他配置沿用源隧道。

---

### 修改隧道

```
POST /index/edit/
```

| 参数 | 含义 |
| --- | --- |
| id | 隧道 id |
| client_id | 客户端 id |
| type | 隧道类型 |
| port | 服务端端口 |
| server_ip | 绑定的服务端 IP |
| target | 内网目标 |
| local_proxy | 是否转发到 nps 服务器本地 |
| remark | 备注 |
| password | 隧道密码 |
| local_path | 本地文件路径 |
| strip_pre | URL 前缀去除 |
| proto_version | 协议版本 |
| flow_inlet | 入口流量，单位字节，传入则覆盖原值（留空不修改） |
| flow_export | 出口流量，单位字节，传入则覆盖原值（留空不修改） |

---

### 停止隧道

```
POST /index/stop/
```

| 参数 | 含义 |
| --- | --- |
| id | 隧道 id |

---

### 启动隧道

```
POST /index/start/
```

| 参数 | 含义 |
| --- | --- |
| id | 隧道 id |

---

### 删除隧道

```
POST /index/del/
```

| 参数 | 含义 |
| --- | --- |
| id | 隧道 id |

---

## Host 域名解析管理

### 域名列表

```
POST /index/hostlist/
```

| 参数 | 含义 |
| --- | --- |
| client_id | 客户端 id |
| search | 搜索关键词（域名/备注） |
| offset | 分页起始 |
| limit | 每页条数 |
| omit_certificates | 传 `1` 时不返回手填的证书、私钥和路径。主机列表页面默认使用该选项 |

---

### 获取单条域名解析

```
POST /index/gethost/
```

| 参数 | 含义 |
| --- | --- |
| id | 域名解析 id |

---

### 添加域名解析

```
POST /index/addhost/
```

| 参数 | 含义 |
| --- | --- |
| client_id | 客户端 id |
| remark | 备注 |
| host | 域名 |
| scheme | 协议类型：`all`、`http`、`https` |
| location | URL 路由，留空不限制 |
| target | 内网目标，格式 `ip:端口` |
| local_proxy | 是否转发到 nps 服务器本地，`true` / `false` |
| header | 自定义 request header |
| hostchange | 修改 request host |
| key_file_path | HTTPS 证书私钥文本或路径 |
| cert_file_path | HTTPS 证书文件文本或路径 |
| auto_ssl | 传 `1` 自动申请和续期 Let's Encrypt 证书，默认为 `0`。仅适用于具体域名和 `https` 或 `all` 协议。启用后清空手填证书和私钥 |
| auto_ssl_key_type | 自动证书的密钥算法，省略或留空时使用 `rsa2048`。可选值见下方说明 |
| AutoHttps | 是否将 HTTP 请求以 301 重定向到 HTTPS，与证书模式独立 |

---

### 修改域名解析

```
POST /index/edithost/
```

| 参数 | 含义 |
| --- | --- |
| id | 域名解析 id |
| client_id | 客户端 id |
| remark | 备注 |
| host | 域名 |
| scheme | 协议类型 |
| location | URL 路由 |
| target | 内网目标 |
| local_proxy | 是否转发到 nps 服务器本地 |
| header | 自定义 request header |
| hostchange | 修改 request host |
| key_file_path | HTTPS 证书私钥文本或路径 |
| cert_file_path | HTTPS 证书文件文本或路径 |
| auto_ssl | `1` 启用自动申请并清空手填证书和私钥，`0` 切回手动配置或透传。省略时保留原模式，切换到 `http` 时默认关闭 |
| auto_ssl_key_type | 自动模式下，省略或留空也会设为 `rsa2048`。如需保留其他算法，请传回原值 |
| AutoHttps | 是否将 HTTP 请求以 301 重定向到 HTTPS |
| flow_inlet | 入口流量，单位字节，传入则覆盖原值（留空不修改） |
| flow_export | 出口流量，单位字节，传入则覆盖原值（留空不修改） |

### 自动证书密钥算法

`POST /index/addhost` 和 `POST /index/edithost` 都使用表单参数 `auto_ssl_key_type`。它只对开启自动证书的主机生效。服务器去掉首尾空白，忽略大小写。省略字段、空字符串和纯空白均使用 `rsa2048`。其他未列出的值会返回 `status=0`，原配置保持不变。

| 参数值 | 证书密钥 |
| --- | --- |
| `rsa2048` | RSA 2048 位（默认） |
| `rsa3072` | RSA 3072 位 |
| `rsa4096` | RSA 4096 位 |
| `ecdsa256` | ECDSA P-256 |
| `ecdsa384` | ECDSA P-384 |

以下是已认证的新增请求的表单正文示例。最后一项留空，保存后使用 RSA 2048。

```text
client_id=1&host=app.example.com&scheme=all&target=127.0.0.1%3A8080&auto_ssl=1&auto_ssl_key_type=
```

如需 ECDSA P-256，将末尾参数改为 `auto_ssl_key_type=ecdsa256`。主机列表和详情中的 `AutoSSL` 表示是否启用，`AutoSSLKeyType` 返回设置的算法。同域名已启用的自动证书路由必须选用相同算法。

首次 HTTPS 握手或手动操作会触发申请。设置变更后会优先复用匹配的有效证书。若只有其他算法的有效证书，默认等到续期再切换。需要提前换发时，请先查询 `CanRetry`，再调用 `/index/hostcertretry`。部署条件见[自动申请并续期](../server/nps_extend.md#自动申请并续期)。

### 查询证书状态与手动重试

管理员或该主机所属的客户端可使用以下接口。参数 `id` 为域名解析 ID。

| 方法和路径 | 作用 |
| --- | --- |
| `POST /index/hostcertstatus` | 仅读取状态。成功时 `status` 为 1，数据在 `data` 中 |
| `POST /index/hostcertretry` | 立即申请、换发或手动重试。成功时 `status` 为 1，表示任务已启动。请再次查询签发结果。失败时 `status` 为 0，原因在 `msg` 中 |

| 状态字段 | 含义 |
| --- | --- |
| `State` | 自动证书有 `pending`、`issuing`、`valid`、`renewing`、`backoff`、`paused`、`stopped` 和 `unavailable` 等状态。其他情况包括 `http`、`manual`、`passthrough`、`invalid` 和 `expired` |
| `ExpiresAt`、`DaysLeft` | 最早到期时间和向上取整的剩余天数。无证书时到期时间为 0，已过期时剩余 0 天 |
| `AutoSSLKeyType` | 自动申请或续期时使用的算法，如 `rsa2048` |
| `KeyChangePending` | 为 `true` 时，现有有效证书均与设置的算法或位数不同。为假时省略 |
| `Certificates` | 各证书的 `Algorithm`、`KeyType`、`ExpiresAt` 和 `DaysLeft`。例如 `Algorithm=RSA`、`KeyType=rsa3072`。有有效证书时仅列出有效证书 |
| `Failures`、`FailureLimit`、`Paused` | 连续失败次数、自动重试上限、是否已暂停。连续失败 3 次后需要手动重试，成功后恢复 |
| `LastError`、`LastAttempt` | 最近的失败原因、上次尝试时间 |
| `NextRetry`、`RetryAfter`、`CanRetry` | 下次自动重试时间、手动操作的最早允许时间、当前是否允许手动操作 |

时间字段为 Unix 时间戳（秒），0 表示无对应时间。状态按域名共享。正在处理、主机已停用、受签发机构限流或已有匹配且未进入续期窗口的有效证书时，不能重复提交。

### 停用域名解析

```
POST /index/hoststop/
```

| 参数 | 含义 |
| --- | --- |
| id | 域名解析 id |

---

### 启动域名解析

```
POST /index/hoststart/
```

| 参数 | 含义 |
| --- | --- |
| id | 域名解析 id |

---

### 删除域名解析

```
POST /index/delhost/
```

| 参数 | 含义 |
| --- | --- |
| id | 域名解析 id |

---

## Global 全局设置

### 查看全局设置

```
GET /global/index/
```

返回全局黑名单 IP 列表和服务端 URL。

---

### 保存全局设置

```
POST /global/save/
```

| 参数 | 含义 |
| --- | --- |
| globalBlackIpList | 全局黑名单 IP 列表，`\r\n` 分隔 |
| serverUrl | 服务端访问地址（用于更正显示 IP） |

---
