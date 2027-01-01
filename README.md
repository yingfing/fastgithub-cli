# gofastgithub

fastgithub 的 Go 全平台复刻版（yingfing/fastgithub-cli 主线，v4.0.0 起）。

**完整复刻 fastgithub 核心能力 + 新增**：本地 HTTPS 反代(MITM) + 自签 CA 动态签发 + IP 优选直连 + 本地 DNS 分流 + Linux iptables 透明反代 + **Web 管理面板 + PAC + 强制门户 + 智能优选**。静态单二进制 **~6MB**，运行内存 **~13MB**（C# 版 55-75MB）。

## 原理

```
浏览器/DNS ──► gofastgithub ──► GitHub/微软/Cloudflare 真实服务器（优选 IP 直连）
   │                │
   │                ├─ DoH 6 节点直连 IP 并行聚合：Cloudflare×2 / Google×2 / 阿里 / 腾讯（无域名解析死锁）
   │                ├─ TCP 测速取 top4 → 持久化池 → 失败拉黑 10min
   │                ├─ TLS 直连：SNI=真实域名，证书 SAN 覆盖校验（无 MITM 风险）
   │                ├─ 自签 CA 动态签发叶子证书（MITM 解密加速域名）
   │                └─ 智能优选：无法访问的非清单域名自动纳入（上限可配，连续 3 败拉黑 24h）
   └─ 非加速域名：透明隧道 / DNS 上游转发，不经 CA
```

- 56 个内置加速域：GitHub / 微软(44) / Cloudflare(10) / Google / fastly / s3 / nuget / maven / imgur / v2ex / bootcss
- **强制门户**：未安装证书的设备访问任意 https 网站时 302 引导到面板装证书，自检通过按客户端 IP 放行 24h（面板可关）
- **Web 面板**（默认 `http://<IP>:38457/panel`，Fluent 风格）：运行状态 / 证书下载 / PAC 分发 / 门户开关 / 智能优选 / DoH 节点勾选 / 流量 Top10，配置热更并持久化回写 yaml

## 部署（玩客云 armv7 / NAS / 任何设备）

```bash
# 1. 传二进制与配置（从 Release 页下载对应平台产物）
scp dist/gofastgithub_linux-arm box:/usr/local/bin/gofastgithub
scp config.yaml box:/etc/gofastgithub.yaml

# 2. 启动（老固件无 systemd）
cp scripts/gofastgithub.initd /etc/init.d/gofastgithub && chmod +x /etc/init.d/gofastgithub
/etc/init.d/gofastgithub start

# 3. 安装证书：浏览器访问 http://设备IP:38457/panel —— 面板自动引导下载/安装/自检
#    （命令行方式：gofastgithub install-ca 打印手动安装命令）

# 4. 使用（三选一，可叠加）
# a) Windows/macOS：什么都不用填！程序启动自动把系统代理指向 PAC（仅加速域走代理），
#    退出时自动还原。Linux 桌面同样自动（GNOME）；其它场景手动设 PAC http://设备IP:38457/pac
# b) 系统 DNS 设为 设备IP —— 加速域名直接回优选 IP，无需代理与证书
# c) Linux root 透明模式: ./scripts/iptables.sh start
```

**平台能力矩阵**：Windows（amd64/arm64/386）与 macOS（amd64/arm64）使用代理/PAC 模式（面板/门户/智能优选全功能，**系统代理自动接管、退出自动还原，无需手动填写**）；Linux 额外支持透明反代 + DNS 接管（iptables）；**Android**（arm64/amd64）在 Termux 中直接运行，手机 WiFi 代理设 PAC `http://127.0.0.1:38457/pac` 即可。

## CLI

```
gofastgithub -c /etc/gofastgithub.yaml   # 启动（默认）
gofastgithub install-ca                  # 打印 CA 安装方法
gofastgithub test                        # 对全部加速域名做一轮 DoH + 测速
gofastgithub version                     # 版本
```

## 配置

见 `config.yaml`，全部有默认值，覆盖任意子集即可；面板热更后自动回写。核心项：
- `domains`：加速域清单（后缀匹配，空则用内置 56 域）
- `doh`：直连 IP 端点列表（默认 6 节点，多节点并行聚合，任一存活即可解析）
- `captive_portal`：强制门户开关（默认开）
- `auto_fallback` / `auto_fallback_max`：智能优选开关与动态域上限（默认开 / 10）
- `auto_sys_proxy`：自动接管系统代理（默认开）：启动写 PAC、退出自动还原；可关闭

## 与 C# 版（v3.0.0 及更早）的差异

| | fastgithub-cli v3.x (C#) | gofastgithub v4.x (Go) |
|---|---|---|
| 运行内存 | 55~75MB | **~13MB** |
| 二进制 | 20MB（self-contained） | **~6MB 静态单文件** |
| 平台 | 10 RID | 12 平台（含 musl 静态 + Android 手机） |
| Windows 透明拦截 | WinDivert | 暂无（代理/PAC 模式，功能等价） |
| DNS | dnscrypt-proxy 子进程 + DoH | 内置 DoH 直连 IP 多节点，零外部依赖 |
| 面板 | ✔ | ✔（Fluent 风格，配置热更回写 yaml） |
| 强制门户 / 智能优选 | ✔ | ✔ |
| 配置 | 多个 json | 单 yaml |

## 已验证

- MITM 代理直连 github.com 拉回完整页面（HTTP 200）
- 未装证书访问 https://example.com → 302 门户引导 → 自检 → 放行 → 真站转发
- 智能优选：清单外域名失败自动纳入（日志 `已自动纳入优选（1/10）`）→ 优选直连
- DoH 直连 IP 并行聚合、配置热更（内存+yaml 持久化）、PAC 分流
- 交叉编译：Windows amd64/386/arm64、macOS amd64/arm64、Linux glibc/musl、Android arm64/amd64 全部通过
