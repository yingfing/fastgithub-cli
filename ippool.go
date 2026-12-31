package main

import (
	"encoding/json"

	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// IPPool 移植 fastgithub-cli 的 IP 优选策略：
// DoH 解析（Google→Cloudflare→阿里云，记住可用源）→ TCP 测速 → 排序取 top N
// → 本地持久化 → 失败 IP 拉黑 → 周期刷新
type IPPool struct {
	mu     sync.Mutex
	cfg    *Config
	pool   map[string][]IPEntry // host → 按延迟排序的 IP
	banned map[string]time.Time // ip → 拉黑到期时间
}

type IPEntry struct {
	IP string  `json:"ip"`
	Ms float64 `json:"ms"`
}

func NewIPPool(cfg *Config) *IPPool {
	p := &IPPool{cfg: cfg, pool: map[string][]IPEntry{}, banned: map[string]time.Time{}}
	p.load()
	return p
}

// DoH 解析：全部直连 IP 端点并行查询（3s 超时），结果聚合去重。
// 任一节点存活即可出结果，全部失败返回空（调用方回退系统解析）。
func (p *IPPool) resolveDoH(host string) []string {
	endpoints := p.cfg.DoH
	if len(endpoints) == 0 {
		return nil
	}
	type result struct{ ips []string }
	ch := make(chan result, len(endpoints))
	cli := &http.Client{Timeout: 3 * time.Second}
	for _, ep := range endpoints {
		go func(ep string) {
			url := ep + "?name=" + url.QueryEscape(host) + "&type=A"
			resp, err := cli.Get(url)
			if err != nil {
				ch <- result{}
				return
			}
			var body struct {
				Answer []struct {
					Type int    `json:"type"`
					Data string `json:"data"`
				} `json:"Answer"`
			}
			err = json.NewDecoder(resp.Body).Decode(&body)
			resp.Body.Close()
			if err != nil {
				ch <- result{}
				return
			}
			ips := []string{}
			for _, a := range body.Answer {
				if a.Type == 1 && net.ParseIP(a.Data) != nil {
					ips = append(ips, a.Data)
				}
			}
			ch <- result{ips}
		}(ep)
	}
	seen := map[string]bool{}
	ips := []string{}
	for range endpoints {
		r := <-ch
		for _, ip := range r.ips {
			if !seen[ip] {
				seen[ip] = true
				ips = append(ips, ip)
			}
		}
	}
	return ips
}

// probe 对单个 IP 做 TCP connect 测速
func (p *IPPool) probe(ip string) (float64, bool) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "443"), p.cfg.ProbeTimeout())
	if err != nil {
		return 0, false
	}
	conn.Close()
	return float64(time.Since(start).Microseconds()) / 1000.0, true
}

func (p *IPPool) blacklisted(ip string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	deadline, ok := p.banned[ip]
	return ok && time.Now().Before(deadline)
}

func (p *IPPool) blacklist(ip string) {
	p.mu.Lock()
	p.banned[ip] = time.Now().Add(10 * time.Minute)
	p.mu.Unlock()
}

// Refresh 解析 + 测速 + 排序 + 持久化。返回是否成功更新
func (p *IPPool) Refresh(host string) bool {
	ips := p.resolveDoH(host)
	if len(ips) == 0 {
		return false
	}
	type result struct {
		ip string
		ms float64
	}
	ch := make(chan result, len(ips))
	for _, ip := range ips {
		go func(ip string) {
			if p.blacklisted(ip) {
				ch <- result{ip, -1}
				return
			}
			ms, ok := p.probe(ip)
			if ok {
				ch <- result{ip, ms}
			} else {
				p.blacklist(ip)
				ch <- result{ip, -1}
			}
		}(ip)
	}
	entries := []IPEntry{}
	for range ips {
		r := <-ch
		if r.ms >= 0 {
			entries = append(entries, IPEntry{IP: r.ip, Ms: r.ms})
		}
	}
	if len(entries) == 0 {
		return false
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Ms < entries[j].Ms })
	if len(entries) > p.cfg.Probe.KeepTop {
		entries = entries[:p.cfg.Probe.KeepTop]
	}
	p.mu.Lock()
	p.pool[host] = entries
	p.mu.Unlock()
	p.save()
	return true
}

// Best 返回 host 的优选 IP 列表；池空则现场刷新一次
func (p *IPPool) Best(host string) []string {
	p.mu.Lock()
	entries := p.pool[host]
	p.mu.Unlock()
	if len(entries) == 0 {
		if !p.Refresh(host) {
			return nil
		}
		p.mu.Lock()
		entries = p.pool[host]
		p.mu.Unlock()
	}
	ips := make([]string, len(entries))
	for i, e := range entries {
		ips[i] = e.IP
	}
	return ips
}

// MarkBad 上游连接失败时拉黑并从池中剔除
func (p *IPPool) MarkBad(host, ip string) {
	p.blacklist(ip)
	p.mu.Lock()
	entries := p.pool[host]
	out := entries[:0]
	for _, e := range entries {
		if e.IP != ip {
			out = append(out, e)
		}
	}
	p.pool[host] = out
	p.mu.Unlock()
}

// StartRefreshLoop 周期刷新所有已缓存的域名
func (p *IPPool) StartRefreshLoop() {
	go func() {
		interval := time.Duration(p.cfg.RefreshMin) * time.Minute
		if interval < 10*time.Minute {
			interval = 10 * time.Minute
		}
		for {
			time.Sleep(interval)
			p.mu.Lock()
			hosts := make([]string, 0, len(p.pool))
			for h := range p.pool {
				hosts = append(hosts, h)
			}
			p.mu.Unlock()
			for _, h := range hosts {
				p.Refresh(h)
			}
		}
	}()
}

func (p *IPPool) load() {
	data, err := os.ReadFile(p.cfg.PoolFile)
	if err != nil {
		return
	}
	p.mu.Lock()
	json.Unmarshal(data, &p.pool)
	p.mu.Unlock()
}

func (p *IPPool) save() {
	p.mu.Lock()
	data, err := json.MarshalIndent(p.pool, "", "  ")
	p.mu.Unlock()
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Dir(p.cfg.PoolFile), 0755)
	os.WriteFile(p.cfg.PoolFile, data, 0644)
}
