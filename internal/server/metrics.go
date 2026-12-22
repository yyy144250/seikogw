package server

import (
	"crypto/subtle"
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"
)

// record 只属于一次客户端请求。attempts 包含首次调用和所有重试。
type record struct {
	requested         []insight.Tool
	completed         bool
	failureStatus     int
	failure           string
	hasMessageInput   bool
	responseID        string
	cached, reasoning int64
	known             bool
	start             time.Time
	path              string
	status, attempts  int
	target            *target
	input, output     int64
	first             time.Duration
}

// totals 记录本进程启动以来的累计值，重启后清零。
type totals struct {
	requests, failures, retries, input, output, samples int64
	cost, ttft, duration                                float64
}

// metrics 用互斥锁保证读到的所有计数来自同一个时间点。
type metrics struct {
	mu sync.Mutex
	totals
}

var logger = slog.New(slog.NewJSONHandler(os.Stderr, nil))

// add 汇总一次请求，只记录数值和路径，不记录密钥、提示词或模型回答。
func (m *metrics) add(r *record) {
	elapsed := time.Since(r.start).Seconds()
	cost := 0.0
	if t := r.target; t != nil {
		// 单价按每百万 token 配置。上游未返回用量时无法估算该次费用。
		cost = (float64(r.input-r.cached)*t.InputPerMillion + float64(r.cached)*t.CachePerMillion + float64(r.output)*t.OutputPerMillion) / 1e6
	}
	m.mu.Lock()
	m.requests++
	m.duration += elapsed
	m.cost += cost
	m.input += r.input
	m.output += r.output
	m.retries += int64(max(0, r.attempts-1))
	if r.status >= 400 {
		m.failures++
	}
	if r.first > 0 {
		m.samples++
		m.ttft += r.first.Seconds()
	}
	m.mu.Unlock()
	logger.Info("request", "path", r.path, "status", r.status, "attempts", r.attempts, "seconds", elapsed, "ttft_seconds", r.first.Seconds(), "input_tokens", r.input, "output_tokens", r.output, "cost", cost, "tps", float64(r.output)/elapsed)
}

// observe 只允许持有管理 Key 的请求查看指标。未配置管理 Key 时关闭两个查看入口。
func (g *gateway) observe(w http.ResponseWriter, r *http.Request) {
	if g.admin == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+g.admin)) != 1 {
		w.WriteHeader(401)
		return
	}
	g.stats.mu.Lock()
	// 锁内复制快照，锁外渲染，避免慢客户端阻塞其他请求更新计数。
	v := g.stats.totals
	g.stats.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/dashboard" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset=utf-8><title>Seiko Gateway</title><style>body{font:20px system-ui;background:#102133;color:#def;margin:8vw}b{color:#5edcc2}p{padding:1em;border-bottom:1px solid #456}</style><h1>Seiko Gateway · 本次启动</h1><p>请求 <b>%d</b>　失败 %d　重试 %d</p><p>输入 %d　输出 %d tokens　估算费用 %.6f</p><p>平均首段 %.3f 秒（%d 个样本）</p>`, v.requests, v.failures, v.retries, v.input, v.output, v.cost, v.ttft/float64(max(1, v.samples)), v.samples)
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, `seikogw_requests_total %d
seikogw_errors_total %d
seikogw_retries_total %d
seikogw_input_tokens_total %d
seikogw_output_tokens_total %d
seikogw_cost_total %f
seikogw_ttft_seconds_sum %f
seikogw_ttft_seconds_count %d
seikogw_request_seconds_sum %f
`, v.requests, v.failures, v.retries, v.input, v.output, v.cost, v.ttft, v.samples, v.duration)
}

// Summary 是一次加锁复制的数字快照，不含请求内容和凭证。
type Summary struct {
	Requests, Failures, Retries, Input, Output int64
	FirstMS                                    float64
}

func (m *metrics) snapshot() Summary {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Summary{m.requests, m.failures, m.retries, m.input, m.output, 1000 * m.ttft / float64(max(1, m.samples))}
}
