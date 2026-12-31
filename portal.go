package main

import (
	"net"
	"sync"
	"time"
)

// PortalState 强制门户状态：已通过证书自检的客户端按 IP 放行 24 小时
type PortalState struct {
	mu sync.Mutex
	ok map[string]time.Time // clientIP → 放行截止时间
}

func NewPortalState() *PortalState {
	p := &PortalState{ok: map[string]time.Time{}}
	go p.gcLoop()
	return p
}

// Allowed 客户端是否已放行
func (p *PortalState) Allowed(ip string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	deadline, ok := p.ok[ip]
	return ok && time.Now().Before(deadline)
}

// MarkOK 自检通过，放行 24h
func (p *PortalState) MarkOK(ip string) {
	p.mu.Lock()
	p.ok[ip] = time.Now().Add(24 * time.Hour)
	p.mu.Unlock()
}

// MarkFail 自检失败/证书卸载，撤销放行
func (p *PortalState) MarkFail(ip string) {
	p.mu.Lock()
	delete(p.ok, ip)
	p.mu.Unlock()
}

func (p *PortalState) gcLoop() {
	for {
		time.Sleep(time.Hour)
		now := time.Now()
		p.mu.Lock()
		for ip, t := range p.ok {
			if now.After(t) {
				delete(p.ok, ip)
			}
		}
		p.mu.Unlock()
	}
}

func clientIPKey(addr net.Addr) string {
	host, _, err := net.SplitHostPort(addr.String())
	if err != nil {
		return addr.String()
	}
	return host
}
