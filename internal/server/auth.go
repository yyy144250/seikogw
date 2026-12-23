package server

// auth.go 校验客户端 Key，并用令牌桶限制请求频率和总额度。

import (
	"crypto/subtle"
	"github.com/yyy144250/seikogw/internal/config"
	"net/http"
	"strings"
	"sync"
	"time"
)

// bucket 记录一个虚拟 Key 的使用情况。used 是累计请求数，tokens 是当前可用的请求次数。
// 这里的令牌用于限制请求频率，与模型处理文本时计算的 token 无关。
type bucket struct {
	config.Client
	used   int64     // 已受理请求数
	tokens float64   // 当前可用的请求令牌
	last   time.Time // 上次补充令牌的时间
}

// gate 在所有入口间共享。客户端配置只读，计数和补充令牌时需要加锁。
type gate struct {
	mu      sync.Mutex // 保护额度扣减和令牌补充
	clients []*bucket  // 已配置的虚拟 Key。为空时表示免鉴权
}

// newGate 优先采用虚拟 Key 列表，未配置列表时沿用单个网关 Key。
func newGate(cfg config.Config) *gate {
	g := new(gate)
	clients := cfg.Policy.Clients
	if len(clients) == 0 && cfg.GatewayKey != "" {
		clients = []config.Client{{Key: cfg.GatewayKey}}
	}
	for _, c := range clients {
		c.Burst = max(1, c.Burst)
		g.clients = append(g.clients, &bucket{Client: c, tokens: float64(c.Burst), last: time.Now()})
	}
	return g
}

// check 返回 0 表示通过，401 表示凭证无效，429 表示超额或请求过快。
// charge 为 false 时只验身份，为 true 时还要检查额度并扣减。
func (g *gate) check(r *http.Request, charge bool) int {
	// 兼容本地免鉴权模式。对外提供服务前应配置访问凭证。
	if len(g.clients) == 0 {
		return 0
	}
	// 兼容 Anthropic 的 X-Api-Key 和 OpenAI 的 Bearer，同时提供时优先使用后者。
	key := r.Header.Get("X-Api-Key")
	if auth := r.Header.Get("Authorization"); auth != "" {
		scheme, value, _ := strings.Cut(auth, " ")
		if !strings.EqualFold(scheme, "Bearer") {
			return 401
		}
		key = value
	}
	for _, b := range g.clients {
		if subtle.ConstantTimeCompare([]byte(key), []byte(b.Key)) != 1 {
			continue
		}
		if !charge {
			return 0
		}
		// 检查和扣减必须在同一个临界区，否则两个并发请求可能同时拿到最后一个名额。
		g.mu.Lock()
		defer g.mu.Unlock()
		if b.Quota > 0 && b.used >= b.Quota {
			return 429
		}
		if b.RPS > 0 {
			now := time.Now()
			// 按经过的秒数乘以每秒补充量计算。空闲再久也只能攒到 Burst 个令牌。
			b.tokens = min(float64(b.Burst), b.tokens+now.Sub(b.last).Seconds()*b.RPS)
			b.last = now
			if b.tokens < 1 {
				return 429
			}
			b.tokens--
		}
		b.used++
		return 0
	}
	return 401
}
