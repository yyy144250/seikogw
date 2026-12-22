package server

// strategy.go 在同优先级候选中按价格或首段延迟再筛选，缺价线路不会被当成免费。

import "time"

// prefer 只在已经通过优先级、健康和模型过滤的候选里再筛选。
// 未知价格不当成免费。首段耗时过期后不再参与速度排序。
func (p *pool) prefer(peers []*target, now time.Time) []*target {
	if len(peers) < 2 || p.strategy == "" {
		return peers
	}
	best := 0.0
	var ranked []*target
	for _, t := range peers {
		var value float64
		switch p.strategy {
		case "cost":
			// 缺价线路不参与比价，避免被当成免费。输入按 4 倍加权，贴近常见输入更长的请求。
			if t.InputPerMillion <= 0 || t.OutputPerMillion <= 0 {
				continue
			}
			value = 4*t.InputPerMillion + t.OutputPerMillion
		case "speed":
			// 超过 5 分钟的首段样本作废，迫使线路重新采样。
			if now.Sub(t.sampled) < 5*time.Minute {
				value = float64(t.first)
			}
		default:
			return peers
		}
		if len(ranked) == 0 || value < best {
			ranked = nil
			best = value
		}
		if value == best {
			ranked = append(ranked, t)
		}
	}
	if len(ranked) == 0 {
		return peers
	}
	return ranked
}
func (p *pool) observeFirst(t *target, elapsed time.Duration) {
	if p.strategy != "speed" || elapsed <= 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if t.first == 0 || time.Since(t.sampled) >= 5*time.Minute {
		t.first = elapsed
	} else {
		t.first = (3*t.first + elapsed) / 4
	}
	t.sampled = time.Now()
}
