//go:build !linux

package main

import (
	"log"
)

// StartTransparent 非 Linux 平台无 iptables 透明反代：
// Windows/macOS 使用「浏览器代理 / PAC」模式（正代端口），功能等价
func StartTransparent(cfg *Config, up *Upstream) {
	if cfg.Listen.HTTP > 0 || cfg.Listen.HTTPS > 0 {
		log.Printf("[transparent] 当前平台不支持 iptables 透明反代，已跳过；请使用代理模式（PAC：%s:%d）",
			"127.0.0.1", cfg.Listen.Proxy)
	}
}
