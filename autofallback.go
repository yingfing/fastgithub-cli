package main

import (
	"log"
	"sync"
	"time"
)

// AutoFallback 智能优选：无法访问的非清单域名自动纳入优选通道（上限可配、可关闭）
// 连续 3 次转发失败的动态域名移除并拉黑 24h，防止反复探测消耗流量
type AutoFallback struct {
	mu        sync.Mutex
	cfg       *Config
	pool      *IPPool
	cfgPath   string
	dynamic   map[string]*fbEntry
	blacklist map[string]time.Time
}

type fbEntry struct {
	fails    int
	succeeds int
	addedAt  time.Time
}

func NewAutoFallback(cfg *Config, pool *IPPool, cfgPath string) *AutoFallback {
	a := &AutoFallback{cfg: cfg, pool: pool, cfgPath: cfgPath,
		dynamic: map[string]*fbEntry{}, blacklist: map[string]time.Time{}}
	go a.gcLoop()
	return a
}

// Try 智能优选触发：非清单域名转发失败时调用。
// 返回是否成功将该域名纳入动态优选池（纳入后 pool.Best 有 IP，重试即走优选直连）
func (a *AutoFallback) Try(host string) bool {
	if !a.cfg.FallbackEnabled() {
		return false
	}
	host = TrimPort(host)
	a.mu.Lock()
	if t, ok := a.blacklist[host]; ok && time.Now().Before(t) {
		a.mu.Unlock()
		return false
	}
	max := a.cfg.AutoFallbackMax
	if max <= 0 {
		max = 10
	}
	if _, ok := a.dynamic[host]; !ok && len(a.dynamic) >= max {
		a.mu.Unlock()
		log.Printf("[autofb] 动态优选已达上限 %d，跳过 %s", max, host)
		return false
	}
	if _, ok := a.dynamic[host]; !ok {
		a.dynamic[host] = &fbEntry{addedAt: time.Now()}
		log.Printf("[autofb] 已自动纳入优选（%d/%d）: %s", len(a.dynamic), max, host)
	}
	a.mu.Unlock()

	// 现场刷新优选池（DoH 解析 + TCP 测速）
	return a.pool.Refresh(host)
}

// Success 转发成功，清零失败计数
func (a *AutoFallback) Success(host string) {
	host = TrimPort(host)
	a.mu.Lock()
	defer a.mu.Unlock()
	if e, ok := a.dynamic[host]; ok {
		e.fails = 0
		e.succeeds++
	}
}

// Fail 转发失败，连续 3 次移除并拉黑 24h
func (a *AutoFallback) Fail(host string) {
	host = TrimPort(host)
	a.mu.Lock()
	defer a.mu.Unlock()
	e, ok := a.dynamic[host]
	if !ok {
		return
	}
	e.fails++
	if e.fails >= 3 {
		delete(a.dynamic, host)
		a.blacklist[host] = time.Now().Add(24 * time.Hour)
		log.Printf("[autofb] %s 连续失败 3 次，移除并拉黑 24h", host)
	}
}

// IsDynamic 是否已纳入动态优选
func (a *AutoFallback) IsDynamic(host string) bool {
	host = TrimPort(host)
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.dynamic[host]
	return ok
}

// List 当前动态域清单（面板展示）
func (a *AutoFallback) List() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]string, 0, len(a.dynamic))
	for h := range a.dynamic {
		out = append(out, h)
	}
	return out
}

// Remove 面板手动移除
func (a *AutoFallback) Remove(host string) {
	host = TrimPort(host)
	a.mu.Lock()
	delete(a.dynamic, host)
	a.mu.Unlock()
}

func (a *AutoFallback) gcLoop() {
	for {
		time.Sleep(time.Hour)
		now := time.Now()
		a.mu.Lock()
		for h, t := range a.blacklist {
			if now.After(t) {
				delete(a.blacklist, h)
			}
		}
		a.mu.Unlock()
	}
}
