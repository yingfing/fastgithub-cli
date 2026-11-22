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
	"syscall"
	"time"
	"unsafe"
)

const soOriginalDst = 80 // SO_ORIGINAL_DST，iptables REDIRECT 后取原始目标地址

// Upstream 优选 IP 直连通道（移植 fastgithub-cli 的 HttpClientHandler.ConnectCallback 策略）：
// 按优选 IP 列表逐个尝试 → TLS 直连（SNI=真实域名）→ 证书按 SAN 覆盖域名校验 → 失败拉黑换下一个
type Upstream struct {
	cfg  *Config
	pool *IPPool
	ca   *CertAuthority
	tr   *http.Transport
}

func NewUpstream(cfg *Config, pool *IPPool, caFile string) (*Upstream, error) {
	ca, err := LoadOrGenCA(cfg)
	if err != nil {
		return nil, fmt.Errorf("CA 初始化失败: %w", err)
	}
	log.Printf("CA 证书: %s（MITM 加速域名需在客户端信任此 CA）", cfg.CAFile)
	u := &Upstream{cfg: cfg, pool: pool, ca: ca}
	u.tr = &http.Transport{
		DialTLSContext:      u.dialTLS,
		DialContext:         u.dialPlain,
		ForceAttemptHTTP2:   false, // arm32 低内存，HTTP/1.1 足够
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
		// 无优选 IP：退回系统 DNS 直连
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

// ServeProxy HTTP/CONNECT 正代入口（浏览器代理指向此端口）
// 加速域名走 MITM（自签证书 + 优选直连），其余域名原样隧道转发
func (u *Upstream) ServeProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodConnect {
		// 普通代理请求：全部按域名分流（加速域名自动优选直连）
		resp, err := u.tr.RoundTrip(r)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()
		copyHeader(w.Header(), resp.Header)
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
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

	if !u.cfg.MatchDomain(host) {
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

	// 加速域名：MITM——本地用自签证书完成握手，再用优选 IP 直连真源
	log.Printf("[mitm] CONNECT %s", host)
	mitmTLS := tls.Server(client, u.ca.TLSConfig())
	if err := mitmTLS.Handshake(); err != nil {
		return
	}
	serveMITM(mitmTLS, u, host)
}

// serveMITM 处理解密后的明文 HTTP 请求，转发走优选通道
func serveMITM(tlsConn *tls.Conn, u *Upstream, host string) {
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
		resp, err := u.tr.RoundTrip(req)
		if err != nil {
			log.Printf("[mitm] 转发失败: %v", err)
			tlsConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\n\r\n"))
			return
		}
		resp.Body = &CountingReader{r: resp.Body, host: req.Host}
		resp.Write(tlsConn)
		resp.Body.Close()
	}
}

func copyHeader(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

// ServeTransparent 透明反代（iptables REDIRECT 到此端口，通过 SO_ORIGINAL_DST 取原始目标）
func (u *Upstream) ServeTransparent(tlsMode bool) error {
	var port int
	if tlsMode {
		port = u.cfg.Listen.HTTPS
	} else {
		port = u.cfg.Listen.HTTP
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", itoa(port)))
	if err != nil {
		return err
	}
	log.Printf("[transparent] 监听 :%d（TLS=%v，配合 iptables 重定向）", port, tlsMode)
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go u.handleTransparent(conn, tlsMode)
	}
}

func (u *Upstream) handleTransparent(client net.Conn, tlsMode bool) {
	defer client.Close()
	origHost, err := originalDst(client)
	if err != nil {
		return
	}
	if !u.cfg.MatchDomain(TrimPort(origHost)) {
		// 非加速域名：按原目标直连转发
		up, err := net.DialTimeout("tcp", origHost, 10*time.Second)
		if err != nil {
			return
		}
		defer up.Close()
		go io.Copy(up, &CountingReader{r: client, host: origHost})
		io.Copy(client, &CountingReader{r: up, host: origHost})
		return
	}

	if tlsMode {
		// MITM + 优选直连
		mitmTLS := tls.Server(client, u.ca.TLSConfig())
		if err := mitmTLS.Handshake(); err != nil {
			return
		}
		serveMITM(mitmTLS, u, TrimPort(origHost))
		return
	}

	// HTTP 明文：读请求 → 改连优选 IP，Host 头保留
	req, err := http.ReadRequest(bufio.NewReader(client))
	if err != nil {
		return
	}
	req.RequestURI = ""
	req.URL.Scheme = "http"
	req.URL.Host = origHost
	resp, err := u.tr.RoundTrip(req)
	if err != nil {
		return
	}
	resp.Write(client)
	resp.Body.Close()
}

// originalDst 从 TCP socket 取 iptables REDIRECT 前的原始目标地址
func originalDst(conn net.Conn) (string, error) {
	tcp, ok := conn.(*net.TCPConn)
	if !ok {
		return "", errors.New("非 TCP 连接")
	}
	raw, err := tcp.SyscallConn()
	if err != nil {
		return "", err
	}
	var sa syscall.RawSockaddrInet4
	slen := uint32(unsafe.Sizeof(sa))
	var errno syscall.Errno
	raw.Control(func(fd uintptr) {
		_, _, errno = syscall.Syscall6(syscall.SYS_GETSOCKOPT, fd,
			uintptr(syscall.SOL_IP), uintptr(soOriginalDst),
			uintptr(unsafe.Pointer(&sa)), uintptr(unsafe.Pointer(&slen)), 0)
	})
	if errno != 0 {
		return "", errno
	}
	ip := net.IPv4(sa.Addr[0], sa.Addr[1], sa.Addr[2], sa.Addr[3])
	return fmt.Sprintf("%s:%d", ip.String(), sa.Port), nil
}
