package server

import "time"

// Rank only peers already admitted by priority, health and model constraints.
// Unknown costs are never treated as free. Latencies expire for periodic sampling.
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
			if t.InputPerMillion <= 0 || t.OutputPerMillion <= 0 {
				continue
			}
			value = 4*t.InputPerMillion + t.OutputPerMillion
		case "speed":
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
