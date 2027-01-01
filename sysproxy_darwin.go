//go:build darwin

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// macOS 系统代理自动接管：
// 枚举所有启用的网络服务，逐个 networksetup -setautoproxyurl 写 PAC，
// 退出时按接管前的记录还原（原本启用则恢复原 PAC，原本关闭则保持关闭）。
// 修改系统网络设置需要 root，故建议 sudo 运行本程序。

type darwinServicePAC struct {
	service string
	enabled bool
	url     string
}

type darwinSysProxyBackup struct {
	services []darwinServicePAC
}

func listDarwinServices() []string {
	out, err := exec.Command("networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return nil
	}
	var services []string
	for i, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		line = strings.TrimSpace(line)
		if line == "" || (i == 0 && strings.HasPrefix(line, "An asterisk")) {
			continue
		}
		if strings.HasPrefix(line, "*") { // 已禁用的服务不处理
			continue
		}
		services = append(services, line)
	}
	return services
}

func getDarwinAutoProxy(service string) (bool, string) {
	out, err := exec.Command("networksetup", "-getautoproxyurl", service).Output()
	if err != nil {
		return false, ""
	}
	var enabled bool
	var url string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Enabled: ") {
			enabled = strings.TrimSpace(strings.TrimPrefix(line, "Enabled: ")) == "Yes"
		} else if strings.HasPrefix(line, "Proxy Auto Config URL: ") {
			url = strings.TrimSpace(strings.TrimPrefix(line, "Proxy Auto Config URL: "))
		}
	}
	return enabled, url
}

func sysProxySet(pacURL string) (any, error) {
	if _, err := exec.LookPath("networksetup"); err != nil {
		return nil, fmt.Errorf("未找到 networksetup（非标准 macOS 环境）")
	}
	services := listDarwinServices()
	if len(services) == 0 {
		return nil, fmt.Errorf("networksetup 未列出可用网络服务（请用 sudo 运行）")
	}
	b := &darwinSysProxyBackup{}
	for _, s := range services {
		enabled, url := getDarwinAutoProxy(s)
		b.services = append(b.services, darwinServicePAC{s, enabled, url})
		if err := exec.Command("networksetup", "-setautoproxyurl", s, pacURL).Run(); err != nil {
			return nil, fmt.Errorf("设置 %s 自动代理失败: %w", s, err)
		}
	}
	return b, nil
}

func sysProxyRestore(h any) error {
	b, ok := h.(*darwinSysProxyBackup)
	if !ok || b == nil {
		return nil
	}
	for _, s := range b.services {
		if s.enabled && s.url != "" {
			exec.Command("networksetup", "-setautoproxyurl", s.service, s.url).Run()
		} else {
			exec.Command("networksetup", "-setautoproxystate", s.service, "off").Run()
		}
	}
	return nil
}
