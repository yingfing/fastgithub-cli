package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// PanelServer Web 管理面板：状态/证书下载/PAC 分发/DNS 节点/门户开关/智能优选
type PanelServer struct {
	cfg      *Config
	cfgPath  string
	pool     *IPPool
	ca       *CertAuthority
	portal   *PortalState
	fallback *AutoFallback
	sysProxy *SysProxyManager
}

func NewPanelServer(cfg *Config, cfgPath string, pool *IPPool, ca *CertAuthority, portal *PortalState, fb *AutoFallback, sp *SysProxyManager) *PanelServer {
	return &PanelServer{cfg: cfg, cfgPath: cfgPath, pool: pool, ca: ca, portal: portal, fallback: fb, sysProxy: sp}
}

// Start 启动面板监听（端口 0 则跳过）
func (p *PanelServer) Start() error {
	if p.cfg.Listen.Panel <= 0 {
		return nil
	}
	addr := net.JoinHostPort("0.0.0.0", strconv.Itoa(p.cfg.Listen.Panel))
	mux := http.NewServeMux()
	mux.HandleFunc("/", p.serve)
	log.Printf("[panel] Web 管理面板监听 %s（证书/PAC/配置热更）", addr)
	go http.ListenAndServe(addr, mux)
	return nil
}

func (p *PanelServer) serve(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch path {
	case "/panel", "/":
		if path == "/" && r.URL.Query().Get("panel") == "" && r.Header.Get("User-Agent") == "" {
			// 根路径空请求交给代理/探活，避免与 PAC 历史习惯冲突
		}
		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		w.Write([]byte(panelHTML))
		return
	case "/pac":
		w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
		w.Write([]byte(p.buildPAC(r.Host)))
		return
	case "/panel/cert":
		p.serveCert(w)
		return
	case "/panel/api/status":
		p.serveStatus(w, r)
		return
	case "/panel/api/config":
		if r.Method == http.MethodPost {
			p.serveConfig(w, r)
			return
		}
	case "/panel/api/cert-ok":
		if r.Method == http.MethodPost {
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			p.portal.MarkOK(ip)
			w.Write([]byte("ok"))
			return
		}
	case "/panel/api/cert-fail":
		if r.Method == http.MethodPost {
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			p.portal.MarkFail(ip)
			w.Write([]byte("ok"))
			return
		}
	case "/panel/api/fallback-remove":
		if r.Method == http.MethodPost {
			var body struct{ Host string }
			json.NewDecoder(r.Body).Decode(&body)
			p.fallback.Remove(body.Host)
			w.Write([]byte("ok"))
			return
		}
	}
	http.NotFound(w, r)
}

func (p *PanelServer) serveCert(w http.ResponseWriter) {
	data, err := os.ReadFile(p.cfg.CAFile)
	if err != nil {
		http.Error(w, "CA 证书不存在: "+err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", "attachment; filename=gofastgithub.cer")
	w.Write(data)
}

func (p *PanelServer) serveStatus(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	p.cfg.Lock()
	status := map[string]any{
		"version":        version,
		"platform":       runtime.GOOS + "/" + runtime.GOARCH,
		"listen":         p.cfg.Listen,
		"domainCount":    len(p.cfg.Domains),
		"dohEndpoints":   p.cfg.DoH,
		"captivePortal":  p.cfg.CaptiveEnabled(),
		"autoFallback":   p.cfg.FallbackEnabled(),
		"autoFbMax":      p.cfg.AutoFallbackMax,
		"sysProxy":       p.sysProxy.Active(),
		"sysProxyPac":    p.sysProxy.PacURL(),
		"certTrusted":    p.portal.Allowed(ip),
		"dynamicDomains": p.fallback.List(),
		"upstreamDNS":    p.cfg.UpstreamDNS,
	}
	p.cfg.Unlock()
	p.pool.mu.Lock()
	status["poolSize"] = len(p.pool.pool)
	status["poolDomains"] = poolKeys(p.pool.pool)
	p.pool.mu.Unlock()
	// 流量统计 top10
	flow.mu.Lock()
	type kv struct {
		H string
		U uint64
		D uint64
	}
	list := []kv{}
	for h, e := range flow.stats {
		list = append(list, kv{h, e.up, e.down})
	}
	flow.mu.Unlock()
	sort.Slice(list, func(i, j int) bool { return list[i].U+list[i].D > list[j].U+list[j].D })
	if len(list) > 10 {
		list = list[:10]
	}
	status["flowTop"] = list
	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	json.NewEncoder(w).Encode(status)
}

func poolKeys(m map[string][]IPEntry) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// serveConfig 配置热更：写入内存并持久化回 yaml（热生效，无需重启）
func (p *PanelServer) serveConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Key == "" {
		http.Error(w, "无效请求", 400)
		return
	}
	p.cfg.Lock()
	defer p.cfg.Unlock()
	switch body.Key {
	case "captive_portal":
		var v bool
		if err := json.Unmarshal(body.Value, &v); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		p.cfg.CaptivePortal = &v
	case "auto_fallback":
		var v bool
		if err := json.Unmarshal(body.Value, &v); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		p.cfg.AutoFallback = &v
	case "auto_fallback_max":
		var v int
		if err := json.Unmarshal(body.Value, &v); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		p.cfg.AutoFallbackMax = v
	case "auto_sys_proxy":
		var v bool
		if err := json.Unmarshal(body.Value, &v); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		p.cfg.AutoSysProxy = &v
		if v {
			p.sysProxy.Enable() // 幂等；失败仅日志提示
		} else {
			p.sysProxy.Disable()
		}
	case "doh":
		var v []string
		if err := json.Unmarshal(body.Value, &v); err != nil || len(v) == 0 {
			http.Error(w, "DoH 节点至少保留一个", 400)
			return
		}
		p.cfg.DoH = v
	case "domains":
		var v []string
		if err := json.Unmarshal(body.Value, &v); err != nil || len(v) == 0 {
			http.Error(w, "域清单不能为空", 400)
			return
		}
		p.cfg.Domains = v
	default:
		http.Error(w, "未知配置项: "+body.Key, 400)
		return
	}
	if err := p.cfg.Save(p.cfgPath); err != nil {
		log.Printf("[panel] 配置持久化失败: %v", err)
	}
	w.Write([]byte("ok"))
}

// buildPAC PAC 脚本：加速域与动态优选域走代理，其余 DIRECT
func (p *PanelServer) buildPAC(proxyHostPort string) string {
	host := proxyHostPort
	if host == "" {
		host = "127.0.0.1:" + strconv.Itoa(p.cfg.Listen.Proxy)
	}
	// PAC 里去掉面板端口误用：若访问 PAC 的端口是面板端口，代理端口换成正代端口
	if h, port, err := net.SplitHostPort(host); err == nil && port == strconv.Itoa(p.cfg.Listen.Panel) && p.cfg.Listen.Proxy > 0 {
		host = net.JoinHostPort(h, strconv.Itoa(p.cfg.Listen.Proxy))
	}
	var b strings.Builder
	b.WriteString("function FindProxyForURL(url, host) {\n")
	b.WriteString("  var domains = {")
	p.cfg.Lock()
	for i, d := range p.cfg.Domains {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "%q:1", d)
	}
	p.cfg.Unlock()
	for _, h := range p.fallback.List() {
		fmt.Fprintf(&b, ",%q:1", h)
	}
	b.WriteString("};\n")
	b.WriteString(`  var h = host.toLowerCase();
  for (var d in domains) {
    if (h === d || (h.length > d.length && h.lastIndexOf("." + d) === h.length - d.length - 1)) {
      return "PROXY ` + host + `; DIRECT";
    }
  }
  return "DIRECT";
}
`)
	return b.String()
}
