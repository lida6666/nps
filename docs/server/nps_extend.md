# 增强功能

## 使用 https

在「域名解析」中新增或编辑主机，协议选择「HTTPS」或「所有」，再选择 SSL 证书方式。

| SSL 证书 | NPS 的处理方式 | 内网目标 |
| --- | --- | --- |
| 自动申请并续期（Let's Encrypt） | NPS 管理证书并终止 TLS | HTTP 服务 |
| 手动配置证书和私钥 | NPS 加载证书并终止 TLS | HTTP 服务 |
| 手动配置，两项留空 | NPS 透传 TLS，由内网服务解密 | HTTPS 服务 |

前两种方式支持转发访问者的真实 IP。已有主机默认保留原有方式。

![image](/image/new/https.png)

## 自动申请并续期

1. 将具体的公网域名（如 `app.example.com`）解析到 NPS。若配置了 IPv6，请确保 AAAA 记录也能访问该服务。国际化域名请填写 Punycode。自动模式不支持 IP 或泛域名。
2. 在 `conf/nps.conf` 启用 `https_proxy_port`（默认 `443`）。公网 TCP 443 须直达这个监听端口。可以使用 TCP 端口映射，前置代理不能提前解密 TLS。验证使用 [TLS-ALPN-01](https://letsencrypt.org/docs/challenge-types/#tls-alpn-01)，无需开放 80 端口。
3. 填写内网 HTTP 目标，例如 `127.0.0.1:8080`，选择「自动申请并续期（Let's Encrypt）」并保存。启用即同意 [Let's Encrypt 服务条款](https://letsencrypt.org/repository/)。**切换到自动模式会清空这条主机配置中的手填证书和私钥，请先备份。** 同一域名下已启用的 HTTPS 路由须使用相同的证书模式和自动证书密钥算法。
4. 在「主机列表」展开这条记录，点击「立即申请」，或直接访问 `https://app.example.com` 触发首次申请。首次连接可能需要等待。列表中的「自动 SSL」表示已启用该模式，签发结果请查看展开详情。

### 选择证书密钥算法

自动模式可选择 RSA 2048（默认）、RSA 3072、RSA 4096、ECDSA P-256 和 ECDSA P-384。选择决定首次申请、续期、换发和手动重试所用的证书密钥，ACME 账户密钥保持不变。通过 [Web API](../extend/webapi.md#自动证书密钥算法) 新增或编辑主机时，`auto_ssl_key_type` 未提供、为空或只含空白时都按 `rsa2048` 处理。

升级后，未设置算法的旧主机默认使用 RSA 2048。更改设置时，NPS 优先复用匹配的有效证书。若只有其他算法或位数的有效证书，NPS 会继续使用它，等到续期再切换。要提前切换，请在主机详情中点击「立即换发」。申请失败时原证书仍可使用到期。

### 查看证书与手动重试

展开 `/index/hostlist` 中的主机可查看证书状态、剩余天数、到期时间、连续失败次数、最近错误和重试时间。剩余不足一天按一天计算，过期显示 0 天。手动证书只读取证书有效期，透传模式由后端管理证书。展开和刷新不会发起申请。

- 同一个域名的所有路径共用证书和失败记录。主机详情分别显示申请算法和已有证书的实际密钥类型、位数及有效期。若同时有 RSA 和 ECDSA 证书，NPS 优先使用所选类型，按客户端能力回退到另一张有效证书。客户端不会触发其他算法的申请。
- NPS 只为所选算法申请和续期。证书进入最后三分之一有效期时开始自动续期，最早提前 30 天。同一域名一次只处理一个订单，续期失败不会替换仍有效的证书。
- 签发或续期失败一次后等待 5 分钟，第二次后等待 30 分钟，第三次后暂停。每分钟检查一次到期的重试任务。访客再次访问、停用后启用主机或重启服务都不会解除暂停。
- 请检查 DNS 解析（包括 IPv6）、公网 TCP 443、服务器时间、系统根证书及出站 HTTPS。修复后点击「手动重试」。成功后清零并恢复自动续期。暂停后的手动重试如果失败，仍保持暂停，至少 1 分钟后可再次操作。签发机构要求的更长等待时间也适用于手动操作。可在日志中搜索 `AutoSSL` 查看详情。

证书、私钥、ACME 账户及重试状态保存在当前配置目录的 `conf/acme/` 下。请限制访问权限，确保 NPS 可读写并在迁移时一并保留。容器部署请持久化 `/conf`。当域名下最后一条自动证书路由停用、删除或切回手动时，NPS 会阻止后续续期请求并保留磁盘缓存。重新启用后仍可复用有效证书。

此选项仅用于主机反向代理，管理面板仍使用 `web_open_ssl`、`web_cert_file` 和 `web_key_file`。

## 自动 HTTPS 跳转

如需将 HTTP 请求以 301 重定向到 HTTPS，请选择「所有」并单独开启跳转。
跳转保留原路径和查询参数。自动证书模式使用公网 443 端口。手动配置和透传模式使用 `https_proxy_port` 指定的端口。

## 手动配置 HTTPS 证书

web 域名编辑页的「证书」/「私钥」字段同时支持：

- **直接粘贴证书 / 私钥内容**
- **填写服务器上的文件路径**（例如 `/etc/letsencrypt/live/proxy.com/fullchain.pem`）

nps 会自动识别是文件路径还是内容。文件路径方式便于配合 acme.sh / certbot 自动续期，无需每次手工拷贝。



## TLS 桥接加密

为防止客户端到服务端的桥接流量被防火墙识别和拦截，可启用 TLS：

```ini
# nps.conf
tls_enable=true
tls_bridge_port=8025      # v0.26.18 引入，与 bridge_port 并存
```

客户端任选一种方式接入：

```shell
npc.exe -server=1.1.1.1:8024 -vkey=xxx                       # 明文桥接（bridge_port）
npc.exe -server=1.1.1.1:8025 -vkey=xxx -tls_enable=true      # TLS 桥接（tls_bridge_port）
```

> 客户端忽略证书校验，请勿暴露在不可信网络里。

## 全局参数

> 全局参数保存在 `conf/global.json`，通过 Web 后台保存后**立即生效，无需重启**。全新安装会直接生成默认文件；升级时首次启动会自动把 `nps.conf` 中对应的开关迁移过来，之后以 Web 页面为准。

web 后台 → 全局参数 页面（对应 `conf/global.json`）：

| 字段 | 原 nps.conf 参数 | 含义 |
| --- | --- | --- |
| 全局 IP 黑名单 | - | 一行一个 IPv4，不支持范围匹配。命中后所有 TCP/HTTP/HTTPS/UDP 入口请求都会被直接关闭。用于防止扫描和暴力破解 |
| 服务地址 | - | 用于在 web 上生成 [客户端快捷启动命令]、隧道访问 URL 时拼接的服务端地址。留空则使用浏览器当前访问地址 |
| 允许端口 | `allow_ports` | 限制可开放的隧道端口范围，例如 `9001-9009,10001,11000-12000`，留空不限制 |
| IP 校验 | `ip_limit` | 开启后，客户端必须完成 IP 授权后才能建立隧道 |
| 显示 HTTP 代理端口 | `show_http_proxy_port` | 是否在管理面板展示 HTTP 代理端口 |
| 允许流量限制 | `allow_flow_limit` | 是否在客户端编辑页开放流量上限设置 |
| 允许限速 | `allow_rate_limit` | 是否在客户端编辑页开放限速设置 |
| 允许连接数限制 | `allow_connection_num_limit` | 是否在客户端编辑页开放最大连接数设置 |
| 允许隧道数限制 | `allow_tunnel_num_limit` | 是否在客户端编辑页开放最大隧道数设置 |
| 一隧道多 IP | `allow_multi_ip` | 是否允许为单个隧道配置多个服务端 IP |
| 允许本地代理 | `allow_local_proxy` | 是否允许隧道直接使用服务端本地代理 |
| 客户端账号登录 | `allow_user_login` | 是否允许客户端使用自己的账号登录管理面板 |
| 允许注册 | `allow_user_register` | 是否允许在登录页注册新账号 |
| 允许修改用户名 | `allow_user_change_username` | 是否允许客户端修改自己的登录用户名 |
| 登录验证码 | `open_captcha` | 登录时是否需要输入图形验证码 |
| 系统监控图表 | `system_info_display` | 是否在仪表盘展示 CPU、内存、负载等图表 |
| 注入真实 IP 头 | `http_add_origin_header` | 转发请求时是否写入 `X-Forwarded-For` 和 `X-Real-IP` |

> 端口、监听地址、证书路径、日志、TLS、数据库连接等参数仍只支持在 `nps.conf` 中配置，修改后需重启服务。


## 客户端黑名单
在客户端编辑页可填写多个 IP，命中后该客户端下所有隧道都会拒绝服务，用于针对单个客户端阻断。

## 客户端白名单 + IP 授权

在客户端编辑页：

1. 直接添加 IP 到白名单
2. 或填写「IP 授权密码」。当外网 IP 不在白名单时，会被重定向到 IP 授权页面，输入正确密码即可把该 IP 自动加入白名单。

![img](/image/new/ip.png)


##  Proxy Protocol

在 web 上 TCP 隧道编辑页开启「Proxy Protocol」开关，nps 会以 PROXY v1/v2 协议向后端转发原始来源 IP。后端服务（nginx、HAProxy 等）只需正常解析 PROXY 协议即可拿到真实客户端 IP。

![img](/image/new/protocol.png)


## WEB登录验证码

在 **Web 后台 → 全局参数** 中开启「登录验证码」（对应 `conf/global.json` 的 `open_captcha`）。

开启后 web 登录页会要求图形验证码。结合「web 管理保护」（连续 10 次失败封禁 1 分钟，见 [说明](/extend/description.html#web管理保护)），可以有效缓解暴力破解。

## 关闭代理

如需关闭 http 代理，将 `http_proxy_port` 留空；如需关闭 https 代理，将 `https_proxy_port` 留空。

## 流量数据持久化
服务端支持将流量数据持久化，默认关闭。在 `nps.conf` 中设置 `flow_store_interval`（单位分钟）即可开启。

**注意：** nps 不会持久化通过公钥连接的客户端。

## 系统信息显示
nps 服务端支持在 web 上显示和统计服务器相关信息。如需开启请在 **Web 后台 → 全局参数** 中开启「系统监控图表」（对应 `conf/global.json` 的 `system_info_display`）。


## 关闭 web 管理
将 `nps.conf` 中的 `web_port` 设置为空或删除。

## 服务端多用户登录
在 **Web 后台 → 全局参数** 中开启「客户端账号登录」（对应 `conf/global.json` 的 `allow_user_login`）。登录用户名 `user`，密码为对应客户端的验证密钥。登录后可进入客户端编辑修改 web 登录用户名密码，默认开启。

## 用户注册功能
在 **Web 后台 → 全局参数** 中开启「允许注册」（对应 `conf/global.json` 的 `allow_user_register`）后，登录页会出现注册入口。

## 监听指定 IP

nps 支持每个隧道监听不同的服务端 IP。在 **Web 后台 → 全局参数** 中开启「一隧道多 IP」（对应 `conf/global.json` 的 `allow_multi_ip`）后，可在 web 中控制，或 npc 配置文件中指定：

```ini
server_ip=xxx
```

## 客户端到期时间

在创建 / 修改客户端时可填写「到期时间」（可留空表示永不过期）。到期后该客户端会被**自动暂停**，所有隧道停止服务，直到管理员手工延长或清空到期时间。
支持格式：`2006-01-02 15:04:05` / `2006-01-02 15:04` / `2006-01-02T15:04:05` / `2006-01-02T15:04` / `2006-01-02`。

## 首次启动随机凭据

为避免默认密码被恶意扫描，**首次启动时** `web_username`（默认 `admin`）、`web_password`、`auth_key`、`auth_crypt_key` 全部随机生成，并直接打印到终端：

```text
[INFO] generated random web_password: <xxxxxxxx>
[INFO] generated random auth_key: <xxxxxxxx>
[INFO] generated random auth_crypt_key: <xxxxxxxxxxxxxxxx>
```

请在第一次启动时妥善记录。后续可在 `nps.conf` 中手工修改。



## 与 nginx 配合

有时需要在云服务器上跑 nginx 做静态缓存或多服务复用 80/443。把 `http_proxy_port` 设为非 80 端口（例如 8010），由 nginx 反代：

```
server {
    listen 80;
    server_name *.proxy.com;
    location / {
        proxy_set_header Host  $http_host;
        proxy_pass http://127.0.0.1:8010;
    }
}
```

如需 https 也由 nginx 终结，将 `https_proxy_port` 留空关闭，由 nginx 监听 443：

```
server {
    listen 443;
    server_name *.proxy.com;
    ssl on;
    ssl_certificate  certificate.crt;
    ssl_certificate_key private.key;
    ssl_session_timeout 5m;
    ssl_ciphers ECDHE-RSA-AES128-GCM-SHA256:ECDHE:ECDH:AES:HIGH:!NULL:!aNULL:!MD5:!ADH:!RC4;
    ssl_protocols TLSv1 TLSv1.1 TLSv1.2;
    ssl_prefer_server_ciphers on;
    location / {
        proxy_set_header Host  $http_host;
        proxy_pass http://127.0.0.1:8020;
    }
}
```

## web 管理使用 https
在 `nps.conf` 中设置 `web_open_ssl=true`，并配置 `web_cert_file` 与 `web_key_file`。

## web 使用 Caddy 代理

实现子路径访问 nps，假设想通过 `http://caddy_ip:caddy_port/nps` 访问后台：

```nginx
caddy_ip:caddy_port/nps {
  ##server_ip 为 nps 服务器IP
  ##web_port 为 nps 后台端口
  proxy / http://server_ip:web_port/nps {
	transparent
  }
}
```

`nps.conf` 中设置：
```
web_base_url=/nps
```
