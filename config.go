package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 单配置文件，兼容玩客云等低配设备
// 面板热更后持久化回写同文件
type Config struct {
	mu sync.Mutex `yaml:"-"`

	Listen struct {
		Proxy int `yaml:"proxy"` // HTTP/CONNECT MITM 正代端口（浏览器代理指向这里）
		HTTP  int `yaml:"http"`  // 透明反代 :80（Linux iptables 重定向，0=关闭）
		HTTPS int `yaml:"https"` // 透明反代 :443（Linux iptables 重定向，0=关闭）
		DNS   int `yaml:"dns"`   // 本地 DNS 端口（加速域名回优选 IP，0=关闭）
		Panel int `yaml:"panel"` // Web 管理面板/PAC/证书分发端口
	} `yaml:"listen"`

	Domains []string `yaml:"domains"` // 加速域清单（后缀匹配；空则用内置 56 域）

	// DoH 直连 IP 端点（多节点并行查询聚合，任一可用即可解析；全部直连 IP，无域名解析死锁）
	DoH []string `yaml:"doh"`

	UpstreamDNS string `yaml:"upstream_dns"` // DNS 服务的普通域名上游
	Probe       struct {
		TimeoutMs int `yaml:"timeout_ms"` // 单次 TCP 测速超时
		KeepTop   int `yaml:"keep_top"`   // 每域名保留前 N 个 IP
	} `yaml:"probe"`
	PoolFile   string `yaml:"poolfile"` // 优选池持久化路径
	CAFile     string `yaml:"ca_file"`  // CA 证书路径（自动生成）
	CAKeyFile  string `yaml:"ca_key_file"`
	RefreshMin int    `yaml:"refresh_min"` // 优选池刷新周期（分钟）

	// —— 以下支持面板热更（写回配置文件） ——
	// 强制门户：未安装证书的设备访问任意 https 网站时 302 引导到面板装证书（自检通过按客户端 IP 放行 24h）
	CaptivePortal *bool `yaml:"captive_portal,omitempty"`
	// 智能优选：无法访问的非清单域名自动纳入优选通道
	AutoFallback *bool `yaml:"auto_fallback,omitempty"`
	// 动态优选域上限（防止无限探测炸流量）
	AutoFallbackMax int `yaml:"auto_fallback_max,omitempty"`
	// 自动系统代理：启动时把系统代理指向本程序 PAC（仅加速域走代理），退出时自动还原
	// Windows=注册表 PAC / macOS=networksetup / Linux=GNOME gsettings（无桌面自动跳过）
	AutoSysProxy *bool `yaml:"auto_sys_proxy,omitempty"`
}

func DefaultConfig() *Config {
	c := &Config{}
	c.Listen.Proxy = 8118
	c.Listen.HTTP = 0
	c.Listen.HTTPS = 0
	c.Listen.DNS = 0
	c.Listen.Panel = 38457
	c.Domains = DefaultAccelerateDomains
	c.DoH = DefaultDohEndpoints
	c.UpstreamDNS = "223.5.5.5:53"
	c.Probe.TimeoutMs = 3000
	c.Probe.KeepTop = 4
	c.PoolFile = "/var/lib/gofastgithub/ippool.json"
	c.CAFile = "/var/lib/gofastgithub/ca.crt"
	c.CAKeyFile = "/var/lib/gofastgithub/ca.key"
	c.RefreshMin = 360
	c.AutoFallbackMax = 10
	on := true
	c.CaptivePortal = &on
	c.AutoFallback = &on
	c.AutoSysProxy = &on
	return c
}

// DefaultDohEndpoints 默认 DoH 节点（全部直连 IP：Cloudflare×2 / Google×2 / 阿里 / 腾讯）
var DefaultDohEndpoints = []string{
	"https://1.1.1.1/dns-query",
	"https://1.0.0.1/dns-query",
	"https://8.8.8.8/dns-query",
	"https://8.8.4.4/dns-query",
	"https://223.5.5.5/dns-query",
	"https://120.53.53.53/dns-query",
}

func LoadConfig(path string) (*Config, error) {
	c := DefaultConfig()
	if path == "" {
		return c, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil // 无配置文件用默认值
		}
		return nil, fmt.Errorf("读取配置 %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("解析配置 %s: %w", path, err)
	}
	if len(c.Domains) == 0 {
		c.Domains = DefaultAccelerateDomains
	}
	if len(c.DoH) == 0 {
		c.DoH = DefaultDohEndpoints
	}
	return c, nil
}

// Save 写回配置文件（面板热更后持久化）。调用方必须已持有 c.mu（不可重入）
func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Lock / Unlock 供面板热更临界区使用
func (c *Config) Lock()   { c.mu.Lock() }
func (c *Config) Unlock() { c.mu.Unlock() }

func (c *Config) ProbeTimeout() time.Duration {
	return time.Duration(c.Probe.TimeoutMs) * time.Millisecond
}

func (c *Config) CaptiveEnabled() bool {
	return c.CaptivePortal == nil || *c.CaptivePortal
}

func (c *Config) FallbackEnabled() bool {
	return c.AutoFallback == nil || *c.AutoFallback
}

func (c *Config) SysProxyEnabled() bool {
	return c.AutoSysProxy == nil || *c.AutoSysProxy
}

// MatchDomain 后缀匹配：host == d 或 host 以 ".d" 结尾（等价 *.d 通配）
func (c *Config) MatchDomain(host string) bool {
	host = TrimPort(host)
	for _, d := range c.Domains {
		if host == d || (len(host) > len(d) && host[len(host)-len(d):] == d && host[len(host)-len(d)-1] == '.') {
			return true
		}
	}
	return false
}

func TrimPort(hostport string) string {
	for i := len(hostport) - 1; i >= 0; i-- {
		if hostport[i] == ':' {
			if i > 0 && hostport[i-1] == ':' { // IPv6 无端口
				return hostport
			}
			return hostport[:i]
		}
	}
	return hostport
}
