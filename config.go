package main

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 单配置文件，兼容玩客云等低配 arm32 设备
type Config struct {
	Listen struct {
		Proxy   int `yaml:"proxy"`   // HTTP/CONNECT MITM 正代端口（浏览器代理指向这里）
		HTTP    int `yaml:"http"`    // 透明反代 :80（配合 iptables 重定向，0=关闭）
		HTTPS   int `yaml:"https"`   // 透明反代 :443（配合 iptables 重定向，0=关闭）
		DNS     int `yaml:"dns"`     // 本地 DNS 端口（github 域名回优选 IP，0=关闭）
	} `yaml:"listen"`
	Domains []string `yaml:"domains"` // 加速域名（后缀匹配）
	DoH     []string `yaml:"doh"`     // DoH 解析链，按序尝试（记住可用源）
	UpstreamDNS string `yaml:"upstream_dns"` // 非 github 域名的 DNS 上游
	Probe struct {
		TimeoutMs int `yaml:"timeout_ms"` // 单次 TCP 测速超时
		KeepTop   int `yaml:"keep_top"`   // 每域名保留前 N 个 IP
	} `yaml:"probe"`
	PoolFile   string `yaml:"poolfile"`   // 优选池持久化路径
	CAFile     string `yaml:"ca_file"`    // CA 证书路径（自动生成）
	CAKeyFile  string `yaml:"ca_key_file"`
	RefreshMin int    `yaml:"refresh_min"` // 优选池刷新周期（分钟）
}

func DefaultConfig() *Config {
	c := &Config{}
	c.Listen.Proxy = 8118
	c.Listen.HTTP = 8280
	c.Listen.HTTPS = 8443
	c.Listen.DNS = 53
	c.Domains = []string{
		"github.com", "githubusercontent.com", "githubassets.com",
		"github.io", "github.dev", "codeload.github.com",
		"objects.githubusercontent.com", "raw.githubusercontent.com",
		"gist.github.com", "gitlab.com",
	}
	c.DoH = []string{
		"https://dns.google/resolve?name=%s&type=A",          // 8.8.8.8/8.8.4.4
		"https://cloudflare-dns.com/dns-query?name=%s&type=A", // 1.1.1.1
		"https://dns.alidns.com/resolve?name=%s&type=A",       // 阿里云兜底
	}
	c.UpstreamDNS = "223.5.5.5:53"
	c.Probe.TimeoutMs = 3000
	c.Probe.KeepTop = 4
	c.PoolFile = "/var/lib/gofastgithub/ippool.json"
	c.CAFile = "/var/lib/gofastgithub/ca.crt"
	c.CAKeyFile = "/var/lib/gofastgithub/ca.key"
	c.RefreshMin = 360
	return c
}

func LoadConfig(path string) (*Config, error) {
	c := DefaultConfig()
	if path == "" {
		return c, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置 %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("解析配置 %s: %w", path, err)
	}
	return c, nil
}

func (c *Config) ProbeTimeout() time.Duration {
	return time.Duration(c.Probe.TimeoutMs) * time.Millisecond
}

// MatchDomain 判断 host 是否命中加速域名列表（后缀匹配）
func (c *Config) MatchDomain(host string) bool {
	host = TrimPort(host)
	for _, d := range c.Domains {
		if host == d || len(host) > len(d) && host[len(host)-len(d):] == d && host[len(host)-len(d)-1] == '.' {
			return true
		}
	}
	return false
}

func TrimPort(hostport string) string {
	for i := len(hostport) - 1; i >= 0; i-- {
		if hostport[i] == ':' {
			return hostport[:i]
		}
		if hostport[i] == ']' { // [IPv6]:port
			return hostport[1 : len(hostport)-1]
		}
	}
	return hostport
}
