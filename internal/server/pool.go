package server

// pool.go 按模型、场景、优先级和健康状态选择上游，并记录冷却与探测。

import (
	"github.com/yyy144250/seikogw/internal/config"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// target 把静态配置与运行状态放在一起。
type target struct {
	config.Target
	first      time.Duration // 最近一次成功请求的首段耗时
	sampled    time.Time     // 首段耗时的采样时间，过期后不再用于速度策略
	score      int           // 平滑加权轮询的当前分数
	failures   int           // 连续服务端失败次数
	lastStatus int           // 最近一次 429 或 5xx 状态
	until      time.Time     // 冷却截止时间。未冷却时为零值
	probing    bool          // 已有请求在验证这个上游是否恢复
}

// pool 保护多个请求共享的选取状态。锁只覆盖选择和结果更新，不跨网络调用。
type pool struct {
	strategy string     // 同优先级内的二次筛选策略。空为加权轮询
	mu       sync.Mutex // 只保护选择和结果更新，不跨网络调用
	targets  []*target  // 当前可参与选路的上游
}

// newPool 把旧版单上游配置视为一个权重为 1 的候选。
func newPool(cfg config.Config) *pool {
	p := &pool{strategy: cfg.Strategy}
	for _, t := range cfg.Policy.Targets {
		t.Weight = max(1, t.Weight)
		p.targets = append(p.targets, &target{Target: t})
	}
	if len(p.targets) == 0 && cfg.UpstreamURL != "" {
		p.targets = append(p.targets, &target{Target: config.Target{URL: cfg.UpstreamURL, Key: cfg.UpstreamKey, Weight: 1}})
	}
	return p
}

// 同优先级平滑加权轮询。冷却结束后仅放行一个探测请求。
func (p *pool) pick(model, scene string, tried map[*target]bool) *target {
	p.mu.Lock()
	defer p.mu.Unlock()
	var candidates []*target
	now := time.Now()
	for _, t := range p.targets {
		// 跳过本次已试过、正在探测、仍在冷却，或模型/场景不匹配的上游。
		if tried[t] || t.probing || now.Before(t.until) || t.Model != "" && model != t.Model || t.Scene != "" && scene != t.Scene {
			continue
		}
		if q, ok := t.Driver.(interface{ QuotaUntil() time.Time }); ok && now.Before(q.QuotaUntil()) {
			continue
		}
		// 优先级数字越小越优先。发现更优的一组时，丢弃此前收集的备用候选。
		if len(candidates) > 0 && t.Priority > candidates[0].Priority {
			continue
		}
		if len(candidates) > 0 && t.Priority < candidates[0].Priority {
			candidates = nil
		}
		candidates = append(candidates, t)
	}
	// 例如权重 2 和 1，每轮分别加 2 和 1，胜者减去总权重 3。
	// 从零开始前三轮依次选出 A、B、A，长期流量比接近 2 比 1。
	candidates = p.prefer(candidates, now)
	var best *target
	total := 0
	for _, t := range candidates {
		t.score += t.Weight
		total += t.Weight
		if best == nil || t.score > best.score {
			best = t
		}
	}
	if best != nil {
		best.score -= total
		best.probing = !best.until.IsZero()
	}
	return best
}

// finish 在每次尝试结束后更新健康状态。status 为 0 表示客户端取消，不计入上游故障。
func (p *pool) finish(t *target, status int, retry string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	probe := t.probing
	t.probing = false
	if status == 0 {
		return
	}
	now := time.Now()
	if status == 429 || status >= 500 {
		t.lastStatus = status
	}
	if status == 429 {
		// Retry-After 可以是等待秒数或 HTTP 日期。缺失或无法解析时默认冷却 30 秒。
		delay := 30 * time.Second
		if n, e := strconv.Atoi(retry); e == nil && n > 0 && n <= 86400 {
			delay = time.Duration(n) * time.Second
		} else if d, e := http.ParseTime(retry); e == nil && d.After(now) {
			delay = d.Sub(now)
		}
		t.until = now.Add(delay)
	} else if status >= 500 {
		t.failures++
		// 普通请求累计三次服务端失败后暂停使用，恢复探测失败时立即重新冷却。
		if probe || t.failures >= 3 {
			t.until = now.Add(30 * time.Second)
		}
	} else if probe || t.until.IsZero() {
		t.failures = 0
		t.until = time.Time{}
	}
}
