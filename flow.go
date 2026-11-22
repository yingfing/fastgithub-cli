package main

import (
	"io"
	"log"
	"sort"
	"sync"
	"time"
)

// FlowAnalyzer 流量统计（对齐 fastgithub-cli 的 FastGithub.FlowAnalyze）
// 按域名统计上下行字节，周期打印汇总，内存开销极小
type FlowAnalyzer struct {
	mu       sync.Mutex
	stats    map[string]*flowEntry
	interval time.Duration
}

type flowEntry struct {
	up   uint64 // 请求方向（客户端→上游）
	down uint64 // 响应方向（上游→客户端）
}

var flow = NewFlowAnalyzer(5 * time.Minute)

func NewFlowAnalyzer(interval time.Duration) *FlowAnalyzer {
	f := &FlowAnalyzer{stats: map[string]*flowEntry{}, interval: interval}
	go f.loop()
	return f
}

func (f *FlowAnalyzer) Add(host string, up, down uint64) {
	f.mu.Lock()
	e := f.stats[host]
	if e == nil {
		e = &flowEntry{}
		f.stats[host] = e
	}
	e.up += up
	e.down += down
	f.mu.Unlock()
}

func (f *FlowAnalyzer) loop() {
	for {
		time.Sleep(f.interval)
		f.mu.Lock()
		if len(f.stats) == 0 {
			f.mu.Unlock()
			continue
		}
		type row struct {
			host string
			up   uint64
			down uint64
		}
		rows := make([]row, 0, len(f.stats))
		var totalUp, totalDown uint64
		for h, e := range f.stats {
			rows = append(rows, row{h, e.up, e.down})
			totalUp += e.up
			totalDown += e.down
		}
		f.stats = map[string]*flowEntry{}
		f.mu.Unlock()

		sort.Slice(rows, func(i, j int) bool { return rows[i].down > rows[j].down })
		log.Printf("[flow] 周期汇总 ↑%.1fMB ↓%.1fMB（Top 域名）", mb(totalUp), mb(totalDown))
		for i, r := range rows {
			if i >= 5 {
				break
			}
			log.Printf("[flow]   %-32s ↑%.1fMB ↓%.1fMB", r.host, mb(r.up), mb(r.down))
		}
	}
}

func mb(b uint64) float64 { return float64(b) / (1 << 20) }

// CountingReader 统计下行字节的包装
type CountingReader struct {
	r    io.Reader
	host string
}

func (c *CountingReader) Close() error {
	if rc, ok := c.r.(io.Closer); ok {
		return rc.Close()
	}
	return nil
}

func (c *CountingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 {
		flow.Add(c.host, 0, uint64(n))
	}
	return n, err
}

// CountingWriter 统计上行字节的包装
type CountingWriter struct {
	w    io.Writer
	host string
}

func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	if n > 0 {
		flow.Add(c.host, uint64(n), 0)
	}
	return n, err
}
