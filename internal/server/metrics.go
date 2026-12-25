package server

// metrics.go 累计进程内请求数、用量和延迟，并向持有管理密钥的调用方提供查看入口。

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
	live              liveTicket
	end               insight.StreamEnd
	protocol          string
	generation        string
	reasoningReported bool

	firstModel      string
	audit           insight.Audit
	requested       []insight.Tool // 模型本轮提出的工具调用摘要
	completed       bool           // 订阅流是否收到 response.completed
	failureStatus   int            // 需要改写给客户端的失败状态。0 表示沿用原状态
	failureCode     string         // 固定分类，和返回给客户端的提示分开
	failure         string         // 固定失败标签
	hasMessageInput bool           // Messages 用量是否已读到输入计数
	responseID      string         // 上游响应 ID，写入历史前会做摘要
	cacheReported   bool
	cacheWrite      *int64
	cached          int64         // 缓存读取 Token
	reasoning       int64         // 推理 Token
	known           bool          // 是否读到可用的累计用量
	start           time.Time     // 请求开始时间
	path            string        // 客户端入口路径
	status          int           // 最终 HTTP 状态
	attempts        int           // 上游尝试次数
	target          *target       // 最终成功回传的上游。失败时可能为空
	input           int64         // 输入 Token
	output          int64         // 输出 Token
	first           time.Duration // 首段有效输出耗时
}

// totals 记录本进程启动以来的累计值，重启后清零。
type totals struct {
	// Only calls dispatched upstream. Local admission failures do not change the last call.
	calls, successes int64
	lastStatus       int
	lastMS           float64
	requests         int64   // 已结束的请求数
	failures         int64   // 状态码大于等于 400 的请求数
	retries          int64   // 额外尝试次数，不含首次调用
	input            int64   // 累计输入 Token
	output           int64   // 累计输出 Token
	samples          int64   // 观察到首段输出的请求数
	cost             float64 // 累计估算费用
	ttft             float64 // 首段耗时总和，秒
	duration         float64 // 请求总耗时，秒
}

// metrics 用互斥锁保证读到的所有计数来自同一个时间点。
type metrics struct {
	quiet bool
	mu    sync.Mutex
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
	if r.attempts > 0 {
		m.calls++
		if r.status >= 200 && r.status < 300 {
			m.successes++
		}
		m.lastStatus = r.status
		m.lastMS = elapsed * 1000
	}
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
	if m.quiet {
		return
	}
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
	Calls, Successes int64
	LastStatus       int
	LastMS           float64
	Requests         int64   // 请求次数
	Failures         int64   // 失败次数
	Retries          int64   // 重试次数
	Input            int64   // 输入 Token
	Output           int64   // 输出 Token
	FirstMS          float64 // 平均首段耗时，毫秒
}

func (m *metrics) snapshot() Summary {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Summary{
		Requests: m.requests, Failures: m.failures, Retries: m.retries, Input: m.input, Output: m.output,
		FirstMS: 1000 * m.ttft / float64(max(1, m.samples)),
		Calls:   m.calls, Successes: m.successes, LastStatus: m.lastStatus, LastMS: m.lastMS,
	}
}
