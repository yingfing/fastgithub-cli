//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Linux 系统代理自动接管：
// 仅 GNOME/类似桌面环境（gsettings 可用且有图形会话）生效；
// 无桌面环境（玩客云/软路由等服务器场景）自动跳过 —— 这些场景请用 iptables 透明反代模式，本就零配置。

type linuxSysProxyBackup struct {
	hasGSettings bool
	mode         string // 原代理模式（如 'none'）
	url          string // 原 autoconfig-url（GVariant 表示，含引号）
	hasURL       bool
}

func gsettings(args ...string) (string, error) {
	out, err := exec.Command("gsettings", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func sysProxySet(pacURL string) (any, error) {
	if _, err := exec.LookPath("gsettings"); err != nil {
		return nil, fmt.Errorf("未检测到 gsettings（非 GNOME 桌面）")
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil, fmt.Errorf("未检测到图形会话（服务器场景建议用透明反代模式，无需系统代理）")
	}
	b := &linuxSysProxyBackup{hasGSettings: true}
	if mode, err := gsettings("get", "org.gnome.system.proxy", "mode"); err == nil && mode != "" {
		b.mode = mode
	}
	if url, err := gsettings("get", "org.gnome.system.proxy", "autoconfig-url"); err == nil {
		b.url = url
		b.hasURL = true
	}
	if _, err := gsettings("set", "org.gnome.system.proxy", "mode", "'auto'"); err != nil {
		return nil, fmt.Errorf("设置 GNOME 代理模式失败: %w", err)
	}
	if _, err := gsettings("set", "org.gnome.system.proxy", "autoconfig-url", fmt.Sprintf("%q", pacURL)); err != nil {
		return nil, fmt.Errorf("设置 GNOME PAC 地址失败: %w", err)
	}
	return b, nil
}

func sysProxyRestore(h any) error {
	b, ok := h.(*linuxSysProxyBackup)
	if !ok || b == nil || !b.hasGSettings {
		return nil
	}
	if _, err := exec.LookPath("gsettings"); err != nil {
		return nil
	}
	if b.mode != "" {
		gsettings("set", "org.gnome.system.proxy", "mode", b.mode)
	}
	if b.hasURL && b.url != "" {
		gsettings("set", "org.gnome.system.proxy", "autoconfig-url", b.url)
	} else {
		gsettings("reset", "org.gnome.system.proxy", "autoconfig-url")
	}
	return nil
}
