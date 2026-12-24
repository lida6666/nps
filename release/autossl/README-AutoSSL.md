## NPS AutoSSL 服务端

基于 NPS 0.26.43，支持 Linux 和 Windows 的 amd64 服务器。保留原有 NPC 通信协议，现有兼容客户端可继续使用。

| 下载文件 | 用途 |
| --- | --- |
| `linux_amd64_server.tar.gz` | Linux 64 位 x86 服务端 |
| `windows_amd64_server.zip` | Windows 64 位 x86 服务端 |
| `SHA256SUMS.txt` | 核对两个安装包的 SHA-256 校验值 |

### 证书密钥算法

在新增或编辑主机时可选择 **RSA 2048（默认）**、RSA 3072、RSA 4096、ECDSA P-256 或 ECDSA P-384。

- Web API 在 `/index/addhost` 和 `/index/edithost` 使用表单字段 `auto_ssl_key_type`。可选值为 `rsa2048`、`rsa3072`、`rsa4096`、`ecdsa256` 和 `ecdsa384`。
- `auto_ssl=1&auto_ssl_key_type=` 使用 RSA 2048。省略算法字段或仅传空白也使用该默认值。**编辑时如需保留其他算法，请传回原值。**
- 展开主机可对照申请算法与实际证书。更改算法后优先复用匹配的证书。现有证书有效但不匹配时，下次续期将切换算法，也可点击「立即换发」。

### 升级

1. 停止 NPS，备份程序和整个 `conf` 目录，包括 `conf/acme/`。
2. 解压对应平台的安装包，只替换 `nps` 或 `nps.exe`。保留原配置、启动参数和文件权限。
3. 启动服务，强制刷新管理页面。服务端已内置 Web 界面。

### 自动申请证书

在「域名解析 / 主机列表」新增或编辑主机，选择「HTTPS」或「所有」，将目标设为内网 HTTP 服务，再选择「自动申请并续期（Let's Encrypt）」。**保存自动模式会清空该主机记录中手填的证书和密钥，请先备份。**

- 使用具体的公网域名。确保 DNS 已指向 NPS，公网 TCP 443 可直接到达 NPS 的 HTTPS 监听端口，以便完成 TLS-ALPN-01 验证。暂不支持泛域名。
- 展开主机并点击「立即申请」，或访问该域名的 HTTPS 地址。展开详情可分别查看 ECDSA 和 RSA 证书的剩余天数、到期时间和最近错误。
- 第一次失败后等待 5 分钟，第二次等待 30 分钟，连续失败 3 次后暂停。修复后请点击「手动重试」。成功后恢复自动续期，签发机构的限流等待时间仍然生效。

[部署说明](https://github.com/lida6666/nps/blob/master/docs/server/nps_extend.md) · [Web API](https://github.com/lida6666/nps/blob/master/docs/extend/webapi.md)
