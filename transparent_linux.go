//go:build linux

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"syscall"
	"time"
	"unsafe"
)

const soOriginalDst = 80 // SO_ORIGINAL_DST，iptables REDIRECT 后取原始目标地址

// StartTransparent Linux 透明反代（iptables REDIRECT 到 listen.HTTP/HTTPS 端口）
// 配合本地 DNS（加速域回优选 IP）使用：客户端直连真源 IP，TLS 合法无需信任 CA
func StartTransparent(cfg *Config, up *Upstream) {
	if cfg.Listen.HTTPS > 0 {
		go serveTransparent(cfg, up, true)
	}
	if cfg.Listen.HTTP > 0 {
		go serveTransparent(cfg, up, false)
	}
}

func serveTransparent(cfg *Config, up *Upstream, tlsMode bool) error {
	var port int
	if tlsMode {
		port = cfg.Listen.HTTPS
	} else {
		port = cfg.Listen.HTTP
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", fmt.Sprintf("%d", port)))
	if err != nil {
		return err
	}
	log.Printf("[transparent] 监听 :%d（TLS=%v，配合 iptables 重定向）", port, tlsMode)
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go handleTransparent(cfg, up, conn, tlsMode)
	}
}

func handleTransparent(cfg *Config, up *Upstream, client net.Conn, tlsMode bool) {
	defer client.Close()
	origHost, err := originalDst(client)
	if err != nil {
		return
	}
	host := TrimPort(origHost)
	if !cfg.MatchDomain(host) {
		// 非加速域名：按原目标直连转发
		upconn, err := net.DialTimeout("tcp", origHost, 10*time.Second)
		if err != nil {
			return
		}
		defer upconn.Close()
		go io.Copy(upconn, &CountingReader{r: client, host: origHost})
		io.Copy(client, &CountingReader{r: upconn, host: origHost})
		return
	}

	if tlsMode {
		// 加速域 + TLS：DNS 已把域名解析为优选 IP（真源），客户端 TLS 直连真源——
		// 证书天然合法，无需 MITM。按原目标转发即可
		upconn, err := net.DialTimeout("tcp", origHost, 10*time.Second)
		if err != nil {
			return
		}
		defer upconn.Close()
		go io.Copy(upconn, &CountingReader{r: client, host: host})
		io.Copy(client, &CountingReader{r: upconn, host: host})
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
	resp, err := up.tr.RoundTrip(req)
	if err != nil {
		if up.fallback.Try(host) {
			resp, err = up.tr.RoundTrip(req)
		}
		if err != nil {
			up.fallback.Fail(host)
			return
		}
	}
	up.fallback.Success(host)
	resp.Body = &CountingReader{r: resp.Body, host: host}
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
