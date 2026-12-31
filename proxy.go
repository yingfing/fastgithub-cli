package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

// Upstream 优选 IP 直连通道（移植 fastgithub-cli 的 ConnectCallback 策略）：
// 按优选 IP 列表逐个尝试 → TLS 直连（SNI=真实域名）→ 证书按 SAN 覆盖域名校验 → 失败拉黑换下一个
type Upstream struct {
	cfg      *Config
	pool     *IPPool
	ca       *CertAuthority
	tr       *http.Transport
	portal   *PortalState
	fallback *AutoFallback
}

func NewUpstream(cfg *Config, pool *IPPool, fallback *AutoFallback) (*Upstream, error) {
	ca, err := LoadOrGenCA(cfg)
	if err != nil {
		return nil, fmt.Errorf("CA 初始化失败: %w", err)
	}
	log.Printf("CA 证书: %s（MITM 加速域名需在客户端信任此 CA）", cfg.CAFile)
	u := &Upstream{cfg: cfg, pool: pool, ca: ca, portal: NewPortalState(), fallback: fallback}
	u.tr = &http.Transport{
		DialTLSContext:      u.dialTLS,
		DialContext:         u.dialPlain,
		ForceAttemptHTTP2:   false, // 低内存，HTTP/1.1 足够
		MaxIdleConns:        8,
		IdleConnTimeout:     60 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}
	return u, nil
}

// dialTLS 直连优选 IP:443，SNI 用真实域名，证书做 SAN 覆盖校验（非校验连接 IP，与 fastgithub 一致）
func (u *Upstream) dialTLS(ctx context.Context, network, addr string) (net.Conn, error) {
	host := TrimPort(addr)
	ips := u.pool.Best(host)
	if len(ips) == 0 {
		// 无优选 IP：退回系统 DNS 直连（标准证书校验）
		return tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	}
	var lastErr error
	for _, ip := range ips {
		raw, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "443"), u.cfg.ProbeTimeout())
		if err != nil {
			continue
		}
		cfg := &tls.Config{
			ServerName: host,
			// 证书校验：不用默认链式验证（按 IP 连接必然主机名不匹配），
			// 自行校验证书 SAN 覆盖目标域名 —— 连的是真源服务器，无 MITM 风险
			InsecureSkipVerify:    true,
			VerifyPeerCertificate: sanVerifier(host),
		}
		conn := tls.Client(raw, cfg)
		hsCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if err := conn.HandshakeContext(hsCtx); err != nil {
			cancel()
			raw.Close()
			lastErr = err
			u.pool.MarkBad(host, ip)
			log.Printf("[upstream] 直连失败 %s ← %s: %v", host, ip, err)
			continue
		}
		cancel()
		log.Printf("[upstream] 直连成功 %s ← %s", host, ip)
		return conn, nil
	}
	return nil, lastErr
}

// dialPlain HTTP 明文：连优选 IP，Host 头由 http.Transport 保留
func (u *Upstream) dialPlain(ctx context.Context, network, addr string) (net.Conn, error) {
	host := TrimPort(addr)
	ips := u.pool.Best(host)
	var d net.Dialer
	if len(ips) == 0 {
		return d.DialContext(ctx, "tcp", addr)
	}
	var lastErr error
	for _, ip := range ips {
		conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, "80"))
		if err != nil {
			u.pool.MarkBad(host, ip)
			lastErr = err
			continue
		}
		return conn, nil
	}
	return nil, lastErr
}

// sanVerifier 仿 fastgithub 的 ValidateServerCertificate：校验证书 SAN（含通配）覆盖域名
func sanVerifier(host string) func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
	return func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
		if len(rawCerts) == 0 {
			return errors.New("空证书")
		}
		cert, err := x509.ParseCertificate(rawCerts[0])
		if err != nil {
			return err
		}
		names := append(cert.DNSNames, cert.Subject.CommonName)
		for _, n := range names {
			n = strings.TrimSpace(n)
			if n == host {
				return nil
			}
			if strings.HasPrefix(n, "*.") && len(host) > len(n) && host[len(host)-len(n)+1:] == n[2:] {
				return nil
			}
		}
		return errors.New("证书 SAN 不覆盖 " + host)
	}
}

// ServeProxy HTTP/CONNECT 正代入口（浏览器代理/PAC 指向此端口）
// 加速域名走 MITM（自签证书 + 优选直连），其余域名按门户开关决定 MITM 引导或透明隧道
func (u *Upstream) ServeProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodConnect {
		// 普通代理请求：全部按域名分流（加速域名自动优选直连）
		host := TrimPort(r.Host)
		resp, err := u.tr.RoundTrip(r)
		if err != nil {
			// 智能优选：非清单域名无法访问时自动纳入
			if !u.cfg.MatchDomain(host) && u.fallback.Try(host) {
				resp, err = u.tr.RoundTrip(r)
			}
			if err != nil {
				u.fallback.Fail(host)
				http.Error(w, err.Error(), 502)
				return
			}
		}
		u.fallback.Success(host)
		defer resp.Body.Close()
		copyHeader(w.Header(), resp.Header)
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, &CountingReader{r: resp.Body, host: host})
		return
	}

	host := TrimPort(r.Host)
	hij, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "不支持 hijack", 500)
		return
	}
	client, _, err := hij.Hijack()
	if err != nil {
		return
	}
	defer client.Close()
	client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	// MITM 判定：门户开启 → 全站 MITM（未装证书设备可被引导到面板）；关闭 → 仅加速域名 MITM
	needMITM := u.cfg.CaptiveEnabled() || u.cfg.MatchDomain(host)
	if !needMITM {
		// 非加速域名：透明隧道，不动 TLS、无需信任 CA
		up, err := net.DialTimeout("tcp", r.Host, 10*time.Second)
		if err != nil {
			return
		}
		defer up.Close()
		go io.Copy(up, &CountingReader{r: client, host: r.Host})
		io.Copy(client, &CountingReader{r: up, host: r.Host})
		return
	}

	// MITM——本地用自签证书完成握手，再用优选 IP 直连真源
	log.Printf("[mitm] CONNECT %s", host)
	mitmTLS := tls.Server(client, u.ca.TLSConfig())
	if err := mitmTLS.Handshake(); err != nil {
		return
	}
	u.serveMITM(mitmTLS, host)
}

// serveMITM 处理解密后的明文 HTTP 请求：门户引导 → 优选转发 → 智能优选兜底
func (u *Upstream) serveMITM(tlsConn *tls.Conn, host string) {
	defer tlsConn.Close()
	for {
		req, err := http.ReadRequest(bufio.NewReader(tlsConn))
		if err != nil {
			return
		}
		req.RequestURI = ""
		if req.URL.Host == "" {
			req.URL.Scheme = "https"
			req.URL.Host = host
		}

		// 强制门户：客户端未通过证书自检时，非面板路径全部 302 到面板引导装证书
		if u.cfg.CaptiveEnabled() && !u.portal.Allowed(clientIPKey(tlsConn.RemoteAddr())) &&
			!strings.HasPrefix(req.URL.Path, "/panel") {
			portalURL := fmt.Sprintf("http://%s/panel?from=%s",
				u.panelAddrFor(tlsConn.LocalAddr()), urlQueryEscape(req.URL.String()))
			resp := &http.Response{
				StatusCode: 302,
				Status:     "302 Found",
				Header:     http.Header{"Location": []string{portalURL}},
				Body:       http.NoBody,
				Proto:      "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
			}
			resp.Write(tlsConn)
			continue
		}

		resp, err := u.tr.RoundTrip(req)
		if err != nil && !u.cfg.MatchDomain(host) && u.fallback.Try(host) {
			resp, err = u.tr.RoundTrip(req) // 动态纳入后重试一次
		}
		if err != nil {
			log.Printf("[mitm] 转发失败 %s: %v", host, err)
			if !u.cfg.MatchDomain(host) {
				u.fallback.Fail(host)
			}
			tlsConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\n\r\n"))
			continue
		}
		u.fallback.Success(host)
		resp.Body = &CountingReader{r: resp.Body, host: req.Host}
		resp.Write(tlsConn)
		resp.Body.Close()
	}
}

func urlQueryEscape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "?", "%3F"), "=", "%3D")
}

// panelAddrFor 基于连接的本地地址构造客户端可达的面板 URL host:port
func (u *Upstream) panelAddrFor(local net.Addr) string {
	ip := "127.0.0.1"
	if local != nil {
		if h, _, err := net.SplitHostPort(local.String()); err == nil && h != "" {
			ip = h
		}
	}
	port := u.cfg.Listen.Panel
	if port <= 0 {
		port = u.cfg.Listen.Proxy
	}
	return fmt.Sprintf("%s:%d", ip, port)
}

func copyHeader(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}
