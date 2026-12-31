# gofastgithub

fastgithub 的 Go 低内存复刻版，面向玩客云等 arm32 低配设备。

**完整复刻 fastgithub 核心能力**：本地 HTTPS 反代(MITM) + 自签 CA 动态签发 + IP 优选直连 + 本地 DNS 分流 + iptables 透明反代。单二进制 **5.7MB**，运行内存 **~14MB**。

## 原理（与 fastgithub-cli 一致）

```
浏览器/DNS ──► gofastgithub ──► GitHub 真实服务器（优选 IP 直连）
   │                │
   │                ├─ DoH 解析链：Google(8.8.8.8) → Cloudflare(1.1.1.1) → 阿里云兜底
   │                ├─ TCP 测速取 top4 → 持久化池 → 失败拉黑 10min
   │                ├─ TLS 直连：SNI=真实域名，证书 SAN 覆盖校验（无 MITM 风险）
   │                └─ 自签 CA 动态签发叶子证书（MITM 解密加速域名）
   └─ 非 github 域名：透明隧道/DNS 上游转发，不经 CA
```

## 部署（玩客云 armv7）

```bash
# 1. 传二进制与配置
scp dist/gofastgithub_linux-arm box:/usr/local/bin/gofastgithub
scp config.yaml box:/etc/gofastgithub.yaml

# 2. 安装 CA（MITM 加速域名需要）
gofastgithub -install-ca   # 打印安装命令，一般设备执行：
cp /var/lib/gofastgithub/ca.crt /usr/local/share/ca-certificates/
update-ca-certificates

# 3. 启动（老固件无 systemd）
cp scripts/gofastgithub.initd /etc/init.d/gofastgithub && chmod +x /etc/init.d/gofastgithub
/etc/init.d/gofastgithub start

# 4. 使用（三选一，可叠加）
# a) 浏览器/系统代理设为 http://玩客云IP:8118 —— 最简单，无需 root
# b) 系统 DNS 设为 玩客云IP —— github 域名直接回优选 IP，无需代理
# c) root 时启用透明模式: ./scripts/iptables.sh start
```

## CLI

```
gofastgithub -c /etc/gofastgithub.yaml   # 启动（默认）
gofastgithub -install-ca                  # 打印 CA 安装方法
gofastgithub -v                           # 版本
```

## 配置

见 `config.yaml`，全部有默认值，覆盖任意子集即可。核心项：
- `domains`：加速域名（后缀匹配），随时加
- `doh`：解析链顺序（默认 Google → CF → 阿里云，记住可用源）
- `probe.keep_top`：每域名保留的最快 IP 数

## 构建

```bash
./build.sh   # 产出 linux-arm(armv7) / arm64 / amd64 三个二进制
```

## 与 fastgithub-cli 的差异

| | fastgithub-cli (C#/.NET8) | gofastgithub (Go) |
|---|---|---|
| 运行内存 | 80~150MB | **~14MB** |
| 二进制 | ~40MB 单文件 | **5.7MB** |
| arm32 | 不支持 | 支持 armv7 |
| 包拦截 | Windows WinDivert / Linux 无 | iptables 透明（可选） |
| DNS | 外置 dnscrypt-proxy 子进程 | 内置 DoH + 分流 DNS，无外部依赖 |
| 配置 | 多个 json | 单 yaml |

## 已验证

- MITM 代理直连 github.com 拉回完整页面（HTTP 200, 154KB）
- DNS 分流：github.com 回优选 IP，其余域名上游转发
- 污染 IP（SAN 不匹配）自动拦截 + 拉黑换源
