//go:build !linux && !darwin && !windows

package main

import "fmt"

// 其它平台（freebsd 等）暂不支持自动接管系统代理，手动设置 PAC 即可
func sysProxySet(pacURL string) (any, error) {
	return nil, fmt.Errorf("当前平台暂不支持自动系统代理，请手动设置 PAC: %s", pacURL)
}

func sysProxyRestore(any) error { return nil }
