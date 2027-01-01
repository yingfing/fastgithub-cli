package main

import (
	"fmt"
	"log"
	"sync"
)

// SysProxyManager 系统代理自动接管器（PAC 模式）
// 原理：程序启动时把系统代理指向本程序生成的 PAC 地址（仅加速域走代理，其余直连），
// 退出时自动还原为接管前的状态。用户全程无需手动填写任何代理地址。
//
// 平台实现：
//   Windows  写注册表 Internet Settings 的 AutoConfigURL 并广播立即生效
//   macOS    networksetup -setautoproxyurl（所有启用的网络服务）
//   Linux    GNOME 桌面走 gsettings；无桌面环境自动跳过（服务器建议透明反代模式）
type SysProxyManager struct {
	mu     sync.Mutex
	cfg    *Config
	handle any   // 平台相关的备份句柄（sysProxySet 的返回值）
	active bool  // 当前是否已接管
}

// NewSysProxyManager 创建并按配置立即接管系统代理
func NewSysProxyManager(cfg *Config) *SysProxyManager {
	m := &SysProxyManager{cfg: cfg}
	if cfg.SysProxyEnabled() {
		m.Enable()
	} else {
		log.Printf("[sysproxy] 配置已关闭自动系统代理（auto_sys_proxy: false），跳过接管")
	}
	return m
}

// PacURL 本机 PAC 地址（面板端口下发，内容里的代理端口自动换算为正代端口）
func (m *SysProxyManager) PacURL() string {
	return fmt.Sprintf("http://127.0.0.1:%d/pac", m.cfg.Listen.Panel)
}

// Enable 接管系统代理（幂等；已接管则不重复写）
func (m *SysProxyManager) Enable() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active {
		return
	}
	if m.cfg.Listen.Proxy <= 0 || m.cfg.Listen.Panel <= 0 {
		log.Printf("[sysproxy] 代理端口或面板端口未开启，无法接管系统代理")
		return
	}
	pacURL := m.PacURL()
	h, err := sysProxySet(pacURL)
	if err != nil {
		log.Printf("[sysproxy] 自动接管系统代理失败: %v（可手动把 PAC 设为 %s）", err, pacURL)
		return
	}
	m.handle = h
	m.active = true
	log.Printf("[sysproxy] 已自动接管系统代理 → PAC %s（退出时自动还原）", pacURL)
}

// Disable 还原系统代理为接管前状态（幂等）
func (m *SysProxyManager) Disable() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.active {
		return
	}
	if err := sysProxyRestore(m.handle); err != nil {
		log.Printf("[sysproxy] 还原系统代理失败: %v", err)
	}
	m.handle = nil
	m.active = false
	log.Printf("[sysproxy] 已还原系统代理")
}

// Active 当前是否处于接管状态（面板状态展示用）
func (m *SysProxyManager) Active() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}
