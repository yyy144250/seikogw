package brief

import (
	"fmt"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// SessionStats contains one complete session, with the largest groups by
// reported tokens. Group keys go through the same vocabulary as single reviews.
type SessionStats struct {
	Totals                          metering.Totals
	Cache                           metering.CacheSample
	Failures, Unconfirmed, Canceled int
	Purpose, Model                  string
	PurposeTokens, ModelTokens      int64
}

func (b *Builder) Sessions(rows []SessionStats) {
	var all SessionStats
	var largest int64
	leader := 0
	for i, row := range rows {
		t := row.Totals
		if n := t.Input + t.Output; n > largest {
			largest, leader = n, i+1
		} else if n == largest {
			leader = 0 // No unique leader.
		}
		all.Totals.Requests += t.Requests
		all.Totals.Known += t.Known
		all.Totals.Subscription += t.Subscription
		all.Totals.Input += t.Input
		all.Totals.Output += t.Output
		all.Totals.Priced += t.Priced
		all.Totals.Cost += t.Cost
		all.Cache.Samples += row.Cache.Samples
		all.Cache.Input += row.Cache.Input
		all.Cache.Read += row.Cache.Read
		all.Cache.Conflicts += row.Cache.Conflicts
		all.Failures += row.Failures
		all.Unconfirmed += row.Unconfirmed
		all.Canceled += row.Canceled
	}
	t := all.Totals
	summary := fmt.Sprintf("%d 个会话共 %d 次请求。", len(rows), t.Requests)
	if t.Known == 0 {
		summary += "都没有上报用量，暂时无法比较消耗。"
	} else {
		summary += fmt.Sprintf("其中 %d 次上报了用量，共 %d Token。", t.Known, t.Input+t.Output)
		if leader > 0 {
			summary += fmt.Sprintf("会话 %d 上报的用量最多（%d Token）。", leader, largest)
		}
	}
	b.local.Summary = summary
	b.add(fmt.Sprintf("%d 个会话合计 · %s", len(rows), b.sessionUsage(all)), "")
	for i, row := range rows {
		text := fmt.Sprintf("会话 %d · %s", i+1, b.sessionUsage(row))
		if row.PurposeTokens > 0 {
			text += fmt.Sprintf("。用量最高的用途 %s（%d Token）", purpose(row.Purpose), row.PurposeTokens)
		}
		if row.ModelTokens > 0 {
			text += fmt.Sprintf("，用量最高的模型 %s（%d Token）", b.alias(row.Model), row.ModelTokens)
		}
		b.add(text, "")
	}
}

func (b *Builder) sessionUsage(row SessionStats) string {
	t, c := row.Totals, row.Cache
	success := t.Requests - int64(row.Failures+row.Canceled+row.Unconfirmed)
	s := fmt.Sprintf("%d 次请求，成功 %d、失败 %d、取消 %d、未确认 %d。订阅 %d 次", t.Requests, success, row.Failures, row.Canceled, row.Unconfirmed, t.Subscription)
	if t.Known == 0 {
		s += "。未上报用量"
	} else {
		s += fmt.Sprintf("。已上报用量 %d/%d，共 %d Token（输入 %d、输出 %d）", t.Known, t.Requests, t.Input+t.Output, t.Input, t.Output)
	}
	if c.Samples > 0 {
		s += fmt.Sprintf("。%d 次可核对缓存，读取 %d Token", c.Samples, c.Read)
		if c.Input > 0 {
			s += fmt.Sprintf("，占这些请求输入的 %.1f%%", float64(c.Read)*100/float64(c.Input))
		}
	} else {
		s += "。缓存用量未知"
	}
	if c.Conflicts > 0 {
		s += fmt.Sprintf("（%d 次计量冲突已排除）", c.Conflicts)
	}
	if b.options.Amounts {
		if t.Priced > 0 {
			s += fmt.Sprintf("。仅已计价的 %d 次合计 %.8g USD", t.Priced, t.Cost)
		} else {
			s += "。没有可核对的费用"
		}
	}
	return s
}

// SessionSample preserves request redaction, exclusion and local evidence links.
// The ordinal remains tied to selection order, even after excluding an example.
func (b *Builder) SessionSample(ordinal int, e insight.Event) {
	n, k := len(b.local.Choices), len(b.d.Evidence)
	b.Request(e)
	if len(b.local.Choices) > n {
		b.local.Choices[n].Session = ordinal
	}
	if len(b.d.Evidence) > k {
		f := &b.d.Evidence[k]
		f.Observation = fmt.Sprintf("会话 %d 样本 · %s", ordinal, f.Observation)
	}
}
