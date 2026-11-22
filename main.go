// gofastgithub —— fastgithub 的 Go 低内存复刻版，面向玩客云等 arm32 设备
// 完整复刻：本地 HTTPS 反代(MITM) + 自签 CA 动态签发 + IP 优选直连 + 本地 DNS + 透明反代
// 单配置文件 + CLI；目标运行内存 < 40MB
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// CLI 子命令（对齐 fastgithub-cli 的命令风格）
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install-ca":
			installCA()
			return
		case "version":
			fmt.Println("gofastgithub", version)
			return
		case "test":
			testDomains()
			return
		case "serve", "start", "-c", "-v":
			// serve 直接落到默认流程；-c/-v 保持 flag 兼容
		default:
			fmt.Printf("未知命令 %s\n用法:\n  gofastgithub [serve]           启动服务（默认）\n  gofastgithub install-ca        打印 CA 安装方法\n  gofastgithub test              对加速域名做一轮优选测速\n  gofastgithub version           版本\n", os.Args[1])
			return
		}
	}

	flagCfg := flag.String("c", "/etc/gofastgithub.yaml", "配置文件路径")
	showVersion := flag.Bool("v", false, "显示版本")
	flag.Parse()
	if *showVersion {
		fmt.Println("gofastgithub", version)
		return
	}

	cfg, err := LoadConfig(*flagCfg)
	if err != nil {
		log.Fatalf("配置错误: %v", err)
	}

	pool := NewIPPool(cfg)
	pool.StartRefreshLoop()
	log.Printf("IP 优选池就绪（持久化 %s）", cfg.PoolFile)

	up, err := NewUpstream(cfg, pool, cfg.CAFile)
	if err != nil {
		log.Fatalf("上游初始化失败: %v", err)
	}

	// 启动各监听（端口为 0 时跳过）
	if cfg.Listen.Proxy > 0 {
		addr := net.JoinHostPort("0.0.0.0", itoa(cfg.Listen.Proxy))
		log.Printf("[proxy] HTTP/CONNECT 正代监听 %s（浏览器代理指向此端口）", addr)
		go http.ListenAndServe(addr, http.HandlerFunc(up.ServeProxy))
	}
	if cfg.Listen.HTTPS > 0 {
		go func() {
			if err := up.ServeTransparent(true); err != nil {
				log.Fatalf("透明 HTTPS: %v", err)
			}
		}()
	}
	if cfg.Listen.HTTP > 0 {
		go func() {
			if err := up.ServeTransparent(false); err != nil {
				log.Fatalf("透明 HTTP: %v", err)
			}
		}()
	}
	if cfg.Listen.DNS > 0 {
		if err := StartDNS(cfg, pool); err != nil {
			log.Fatalf("DNS 启动失败: %v", err)
		}
	}

	log.Printf("gofastgithub %s 启动完成", version)
	select {} // 常驻
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }

func deadline(sec int64) time.Time { return time.Now().Add(time.Duration(sec) * time.Second) }

func mustDir(path string) string {
	dir := filepath.Dir(path)
	os.MkdirAll(dir, 0755)
	return dir
}

// installCA 打印 CA 安装命令
func installCA() {
	cfg, err := LoadConfig(os.Getenv("GFG_CONFIG"))
	if err != nil {
		log.Fatalf("配置错误: %v", err)
	}
	fmt.Println("CA 证书:", cfg.CAFile)
	fmt.Println("安装（Debian/Ubuntu/OpenWrt 类）:")
	fmt.Printf("  cp %s /usr/local/share/ca-certificates/gofastgithub.crt && update-ca-certificates\n", cfg.CAFile)
	fmt.Println("客户端也可手动导入该 crt 文件")
}

// testDomains 对所有加速域名做一轮 DoH + 测速，打印结果（类似 cli 的诊断能力）
func testDomains() {
	cfgPath := "/etc/gofastgithub.yaml"
	if v := os.Getenv("GFG_CONFIG"); v != "" {
		cfgPath = v
	}
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		log.Fatalf("配置错误: %v", err)
	}
	pool := NewIPPool(cfg)
	fmt.Printf("%-28s %s\n", "域名", "优选 IP（按延迟排序）")
	for _, d := range cfg.Domains {
		if pool.Refresh(d) {
			pool.mu.Lock()
			entries := pool.pool[d]
			pool.mu.Unlock()
			line := ""
			for _, e := range entries {
				line += fmt.Sprintf("%s(%.0fms) ", e.IP, e.Ms)
			}
			fmt.Printf("%-28s %s\n", d, line)
		} else {
			fmt.Printf("%-28s ✗ 解析/测速失败\n", d)
		}
	}
}
