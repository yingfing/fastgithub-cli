//go:build windows

package main

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// Windows 系统代理自动接管：
// 写 HKCU\...\Internet Settings 的 AutoConfigURL（PAC 模式），
// 保留用户原有的手动代理设置（PAC 优先于手动代理），
// InternetSetOption 广播让浏览器立即生效，无需重启。

const winInetSettingsKey = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

var (
	wininet                = syscall.NewLazyDLL("wininet.dll")
	procInternetSetOptionW = wininet.NewProc("InternetSetOptionW")
)

const (
	internetOptionSettingsChanged = 39 // 通知系统代理设置已变更
	internetOptionRefresh         = 37 // 要求立即刷新（免重启）
)

type winSysProxyBackup struct {
	proxyEnable   uint32
	proxyServer   string
	autoConfigURL string
	hasPAC        bool // 接管前是否已有 PAC 设置
}

// winInetRefresh 广播变更（Edge/Chrome/系统组件即时生效）
func winInetRefresh() {
	procInternetSetOptionW.Call(0, internetOptionSettingsChanged, 0, 0)
	procInternetSetOptionW.Call(0, internetOptionRefresh, 0, 0)
}

func sysProxySet(pacURL string) (any, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, winInetSettingsKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return nil, fmt.Errorf("打开 Internet Settings 注册表失败: %w", err)
	}
	defer k.Close()

	b := &winSysProxyBackup{}
	if v, _, err := k.GetIntegerValue("ProxyEnable"); err == nil {
		b.proxyEnable = uint32(v)
	}
	if v, _, err := k.GetStringValue("ProxyServer"); err == nil {
		b.proxyServer = v
	}
	if v, _, err := k.GetStringValue("AutoConfigURL"); err == nil {
		b.autoConfigURL = v
		b.hasPAC = true
	}

	if err := k.SetStringValue("AutoConfigURL", pacURL); err != nil {
		return nil, fmt.Errorf("写入 AutoConfigURL 失败: %w", err)
	}
	winInetRefresh()
	return b, nil
}

func sysProxyRestore(h any) error {
	b, ok := h.(*winSysProxyBackup)
	if !ok || b == nil {
		return nil
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, winInetSettingsKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if b.hasPAC {
		k.SetStringValue("AutoConfigURL", b.autoConfigURL) // 恢复用户原有 PAC
	} else {
		k.DeleteValue("AutoConfigURL") // 原本没有 PAC 就删掉（不存在时报错可忽略）
	}
	winInetRefresh()
	return nil
}
