package metering

import (
	"fmt"
	"math"
)

// WeeklySignal contains only aggregate evidence. Across projects sort by
// ascending Priority, then descending Magnitude, then stable project key.
// Magnitude is a count for failures and an absolute Token contribution otherwise.
type WeeklySignal struct {
	Kind, Fact, Evidence, Action string
	Priority                     int
	Magnitude                    float64
}

// WeeklySignals returns at most one failure observation and one usage explanation.
// The cutoffs limit noise. They are not estimates of statistical significance.
func WeeklySignals(p ProjectPulse) []WeeklySignal {
	const (
		minFailures = 2
		minRequests = 3
		minPercent  = 25
		minTokens   = 1000
	)
	a, b := p.Before, p.After
	var out []WeeklySignal
	if b.FailedCalls >= minFailures {
		unconfirmed := b.Requests - b.Completed - b.FailedCalls - b.Canceled
		out = append(out, WeeklySignal{
			Kind: "failures", Priority: 1, Magnitude: float64(b.FailedCalls),
			Fact:     fmt.Sprintf("本期 %d 次请求中有 %d 次明确失败", b.Requests, b.FailedCalls),
			Evidence: fmt.Sprintf("至少 %d 次失败才提示。取消 %d 次、未确认 %d 次均不计入失败。", minFailures, b.Canceled, unconfirmed),
			Action:   "打开失败请求，核对状态码、流结束状态和生成停止原因。",
		})
	}

	// Recompute on the copy so a prior comparison cannot mask a coverage gap.
	p.Compare()
	m := p.Tokens
	if m == nil || a.Requests < minRequests || b.Requests < minRequests {
		return out
	}
	before, after := a.Input+a.Output, b.Input+b.Output
	coverage := fmt.Sprintf("两期各至少 %d 次且全部已计量。", minRequests)
	if m.Volume > m.PerRequest && m.Delta >= minTokens && float64(m.Delta)*100 >= float64(before)*minPercent {
		return append(out, WeeklySignal{
			Kind: "volume_up", Priority: 3, Magnitude: m.Volume,
			Fact: fmt.Sprintf("请求从 %d 次增至 %d 次，Token 总量增长主要来自请求增多", a.Requests, b.Requests),
			Evidence: coverage + fmt.Sprintf("总量从 %d 增至 %d Token，增幅至少 %d%% 且增加至少 %d Token。按上期均值拆分，次数变化约 %+.0f Token，均值变化约 %+.0f Token。",
				before, after, minPercent, minTokens, m.Volume, m.PerRequest),
			Action: "按用途查看两期请求次数，核对哪些工作增加了调用。",
		})
	}

	// Compare means using the same denominator. A measured zero baseline
	// has no percentage change, so only the absolute contribution applies.
	impact := math.Abs(m.PerRequest)
	old := float64(before) * float64(b.Requests)
	current := float64(after) * float64(a.Requests)
	if impact < minTokens || math.Abs(current-old)*100 < old*minPercent {
		return out
	}
	threshold := fmt.Sprintf("均值变化至少 %d%%", minPercent)
	if before == 0 {
		threshold = "上期实测为 0，仅看绝对变化"
	}
	kind, priority, direction := "mean_up", 2, "升至"
	action := "先对比两期的模型和用途，再到相似会话里核对输入和输出。"
	if m.PerRequest < 0 {
		kind, priority, direction = "mean_down", 4, "降至"
		action = "核对两期工作和模型是否相近，再看后续请求能否保持较低用量。"
	}
	return append(out, WeeklySignal{
		Kind: kind, Priority: priority, Magnitude: impact,
		Fact: fmt.Sprintf("每次请求的平均用量从 %s %s %s Token", weeklyMean(before, a.Requests), direction, weeklyMean(after, b.Requests)),
		Evidence: coverage + fmt.Sprintf("上期 %d Token / %d 次，本期 %d Token / %d 次。%s，按本期次数折算约 %+.0f Token（绝对值至少 %d Token）。",
			before, a.Requests, after, b.Requests, threshold, m.PerRequest, minTokens),
		Action: action,
	})
}

func weeklyMean(tokens, requests int64) string {
	if tokens%requests == 0 {
		return fmt.Sprint(tokens / requests)
	}
	mean := float64(tokens) / float64(requests)
	if mean < 1 {
		return fmt.Sprintf("约 %.2g", mean)
	}
	return fmt.Sprintf("约 %.1f", mean)
}
