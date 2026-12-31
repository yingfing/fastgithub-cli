package main

import (
	"encoding/binary"
	"log"
	"net"
	"strings"
)

// DNSServer 极简本地 DNS：
// 命中加速域名的 A 查询 → 回优选 IP（浏览器直连真 IP，SNI 域名天然合法）
// 其余查询 → 透明转发上游 DNS
type DNSServer struct {
	cfg  *Config
	pool *IPPool
}

func StartDNS(cfg *Config, pool *IPPool) error {
	addr := net.JoinHostPort("0.0.0.0", itoa(cfg.Listen.DNS))
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	log.Printf("[dns] 监听 %s（上游 %s）", addr, cfg.UpstreamDNS)
	go func() {
		buf := make([]byte, 1500)
		for {
			n, cli, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			go handleDNSQuery(pc, cli, append([]byte(nil), buf[:n]...), cfg, pool)
		}
	}()
	return nil
}

func handleDNSQuery(pc net.PacketConn, cli net.Addr, query []byte, cfg *Config, pool *IPPool) {
	if len(query) < 12 {
		return
	}
	name, qtype, ok := parseQuestion(query)
	if !ok {
		return
	}

	host := strings.TrimSuffix(name, ".")
	if qtype == 1 && cfg.MatchDomain(host) {
		ips := pool.Best(host)
		if len(ips) == 0 {
			return // 无答案，客户端超时重试触发刷新
		}
		reply := buildAReply(query, name, ips)
		pc.WriteTo(reply, cli)
		log.Printf("[dns] %s → %v", host, ips)
		return
	}

	// 其余查询转发上游，原样回包
	up, err := net.Dial("udp", cfg.UpstreamDNS)
	if err != nil {
		return
	}
	defer up.Close()
	up.SetDeadline(deadline(3))
	up.Write(query)
	rbuf := make([]byte, 1500)
	n, err := up.Read(rbuf)
	if err != nil {
		return
	}
	pc.WriteTo(rbuf[:n], cli)
}

// parseQuestion 解析首条 question 的域名与类型
func parseQuestion(q []byte) (string, uint16, bool) {
	pos := 12
	var labels []string
	for {
		if pos >= len(q) {
			return "", 0, false
		}
		l := int(q[pos])
		pos++
		if l == 0 {
			break
		}
		if pos+l > len(q) {
			return "", 0, false
		}
		labels = append(labels, string(q[pos:pos+l]))
		pos += l
	}
	if pos+4 > len(q) {
		return "", 0, false
	}
	qtype := binary.BigEndian.Uint16(q[pos:])
	return strings.Join(labels, "."), qtype, true
}

// buildAReply 构造无压缩指针的 A 记录应答（多 IP 各一条）
func buildAReply(query []byte, name string, ips []string) []byte {
	qEnd := 12
	for qEnd < len(query) && query[qEnd] != 0 {
		qEnd += int(query[qEnd]) + 1
	}
	qEnd += 5 // 0 + qtype + qclass

	ans := []byte{}
	for _, ip := range ips {
		parsed := net.ParseIP(ip)
		if parsed == nil {
			continue
		}
		v4 := parsed.To4()
		if v4 == nil {
			continue
		}
		// name（标签格式，无压缩）
		for _, label := range strings.Split(name, ".") {
			if label == "" {
				continue
			}
			ans = append(ans, byte(len(label)))
			ans = append(ans, label...)
		}
		ans = append(ans, 0)
		ans = binary.BigEndian.AppendUint16(ans, 1)  // type A
		ans = binary.BigEndian.AppendUint16(ans, 1)  // class IN
		ans = binary.BigEndian.AppendUint32(ans, 600) // TTL 10min
		ans = binary.BigEndian.AppendUint16(ans, 4)
		ans = append(ans, v4...)
	}

	flags := binary.BigEndian.Uint16(query[2:])
	reply := make([]byte, 0, qEnd+len(ans))
	reply = append(reply, query[:2]...)
	reply = binary.BigEndian.AppendUint16(reply, flags|0x8000) // QR=1
	reply = binary.BigEndian.AppendUint16(reply, 1)            // QDCOUNT
	reply = binary.BigEndian.AppendUint16(reply, uint16(len(ips)))
	reply = binary.BigEndian.AppendUint16(reply, 0)
	reply = binary.BigEndian.AppendUint16(reply, 0)
	reply = append(reply, query[12:qEnd]...)
	reply = append(reply, ans...)
	return reply
}
