# NPS AutoSSL

![Version](https://img.shields.io/badge/version-v0.26.44-blue)
![AutoSSL](https://img.shields.io/badge/AutoSSL-0.26.44--1-emerald)
![License](https://img.shields.io/badge/license-GPL--3.0-green)
![Go](https://img.shields.io/badge/Go-%3E%3D1.24-00ADD8?logo=go)

> 一款轻量级、高性能、功能强大的内网穿透代理服务器。本仓库基于 [yisier/nps](https://github.com/yisier/nps)（`v0.26.44`，源自分支 [ehang-io/nps](https://github.com/ehang-io/nps) `0.26.10`）维护，新增内置自动 HTTPS 证书申请与续期（AutoSSL）功能，并与上游 `npc` 客户端保持通信协议兼容。

### 📖 文档导航
<small>[AutoSSL 部署说明](docs/server/nps_extend.md#自动申请并续期) · [AutoSSL Web API](docs/extend/webapi.md#自动证书密钥算法) · [AutoSSL 发行说明](release/autossl/README-AutoSSL.md) · [上游完整文档](https://yisier.github.io/nps) · [上游更新日志](https://yisier.github.io/nps/changelog/)</small>

---
## ✨ 本仓库主要改动

相比上游 `yisier/nps` `v0.26.44`，本仓库新增与改进了以下内容：

- **自动 HTTPS 证书申请与续期（AutoSSL）**：基于 Let's Encrypt 的 TLS-ALPN-01 自动签发与续期，支持具体公网域名的 `https` / `all` 路由（需公网 443 端口直达 NPS，暂不支持泛域名或 IP）；同域名多路径共享订单与证书缓存，持久化于 `conf/acme/`；续期期间旧有效证书不中断服务，停用或切回手动后停止后续续期并保留缓存；内置失败退避与保护机制（5 分钟 / 30 分钟，连续失败 3 次后暂停自动重试，排查修复后可手动重试恢复）；保留独立的 `AutoHttps`（HTTP → HTTPS 301 重定向，保留原路径与查询参数）。
- **证书密钥算法配置与多算法平滑升级**：支持在 Web 界面与 Web API（表单字段 `auto_ssl_key_type`）中选择 `RSA 2048`（默认）、`RSA 3072`、`RSA 4096`、`ECDSA P-256`、`ECDSA P-384`；支持同时缓存 ECDSA 与 RSA 证书并按客户端 TLS 能力选择匹配证书，更改算法后可等待下次续期切换，也可点击「立即换发」提前更换。
- **新版 Vue 3 管理界面适配与证书状态接口**：已同步上游 `yisier/nps` `v0.26.44`（含已停止隧道公网端口冲突修复、全局参数证书列表维护与域名表单下拉选择、登录验证码校验强化、主机链接按协议区分端口、自动 HTTPS 301 跳转保留路径与参数，以及 Vue 3 + shadcn-vue 新版管理界面与安全加固等），并将全部 AutoSSL 配置表单、帮助说明与主机详情证书状态面板移植至新版 Vue 3 SPA；展开主机行即可查看证书状态、算法、剩余天数、到期时间、失败记录与最近错误，并支持「立即申请」「手动重试」「立即换发」和「刷新状态」；主机列表支持 `omit_certificates=1` 避免下发手填证书/私钥原文，新增 `POST /index/hostcertstatus` 与 `POST /index/hostcertretry` 接口。
- **移动端 Web 控制台适配优化**：针对手机和平板小屏优化管理后台体验，新增底部快捷导航栏（仪表盘 / 客户端 / 域名 / 隧道 / 更多）并修复折叠状态下抽屉菜单不显示文字的问题（支持关闭按钮、遮罩与 `Esc` 退出及背景滚动锁定）；客户端、域名和隧道列表在小屏自动切换为**卡片视图**，支持一键复制密钥/命令、移动端排序菜单、全选栏、简洁分页及内嵌展开详情（含 AutoSSL 证书状态面板）；仪表盘改为 2×2 统计卡片并限制图表高度与提示框边界；表单与全局参数页适配触控高度、数字键盘、`16px` 输入防 iOS 自动缩放及底部吸底操作栏，同时优化登录/注册/帮助页小屏排版与安全区留白。
- **持久化、并发安全与容器/CI 发布优化**：修复主机配置更新/启停、keep-alive 路由切换、共享 HTTPS 监听器错误页、速率统计 JSON 序列化及主机映射存储的并发与一致性问题；`Dockerfile.nps` 内置 `ca-certificates.crt` 以支持 `scratch` 镜像访问 ACME；新增独立构建脚本 `release/autossl/build.sh` 与 GitHub Actions 工作流 `.github/workflows/autossl.yml`，自动测试并发布 Linux / Windows amd64 服务端安装包及 `SHA256SUMS.txt`（保持与上游 `npc` 客户端协议兼容）。

---
## 🚀 快速开始

### 下载

- **AutoSSL 服务端安装包（amd64）**：前往本仓库 [GitHub Releases](https://github.com/lida6666/nps/releases) 下载 `linux_amd64_server.tar.gz`、`windows_amd64_server.zip` 及 `SHA256SUMS.txt`。
- **`npc` 客户端**：与上游协议完全兼容，可继续使用上游 [yisier/nps Releases](https://github.com/yisier/nps/releases) 发布的对应平台客户端。

### 服务端

```shell
./nps -server    # 交互菜单：安装/卸载/启动/停止/更新
```

首次启动自动生成 `conf/nps.conf`，随机生成 `web_password`、`auth_key`、`auth_crypt_key`，请从启动日志或 `nps.conf` 获取。

![img](https://raw.githubusercontent.com/yisier/nps/master/docs/.vuepress/public/image/new/server.png)

### 客户端

```shell
./npc            # 直接双击运行，按提示输入即可
```

在 Web 后台复制【快捷启动命令】，客户端粘贴即可注册系统服务、启停或卸载。

![image](https://raw.githubusercontent.com/yisier/nps/master/docs/.vuepress/public/image/new/cmd.png)

#### GUI

![image](https://yisier.github.io/nps/image/new/gui.png)

#### 命令行直接启动

```shell
npc -server=ip:8024 -vkey=xxx                           # 标准
npc -server=ip:8025 -vkey=xxx -tls_enable=true           # TLS 桥接
npc -server=ip:8024 -vkey=vkey1,vkey2                    # 多隧道
```

---

## 📃 License

GPL-3.0 License — 基于 [yisier/nps](https://github.com/yisier/nps)（`v0.26.44`）与 [ehang-io/nps](https://github.com/ehang-io/nps)（`0.26.10`）二次开发。
