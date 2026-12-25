package brief

import (
	"fmt"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Related is opt-in. Render only fixed vocabulary and counts. Evidence
// references are local navigation, not extra entries in the traffic total.
func (b *Builder) Related(base *insight.Event, c insight.RequestContext) {
	var lines []string
	add := func(text, id string) {
		lines = append(lines, text)
		b.add(text, id)
	}
	if c.Calls > 0 {
		scope := "同一入口和目标"
		if c.VerifiedAccount {
			scope = "同一入口、模型和账号"
		} else {
			scope += "（账号未核实）"
		}
		text := fmt.Sprintf("前后各 10 分钟内，%s共 %d 次请求，成功 %d 次、失败 %d 次", scope, c.Calls, c.Completed, c.Failures)
		if c.SameFailure > 1 {
			text += fmt.Sprintf("，其中 %d 次有相同的错误提示", c.SameFailure)
		}
		if c.Unconfirmed+c.Canceled > 0 {
			text += fmt.Sprintf("，另有 %d 次取消、%d 次结果不明", c.Canceled, c.Unconfirmed)
		}
		if c.Calls > 1 && c.Canceled < c.Calls {
			text += fmt.Sprintf("。排除取消后，成功率 %.1f%%", 100*float64(c.Completed)/float64(c.Calls-c.Canceled))
		}
		text += "。含本次，只统计已记录的请求。"
		if p := base.Explain(); connectionProblem(p) {
			b.local.Summary = connectionAdvice(p, c)
			if c.Calls > 1 && c.Completed == c.Calls-1 && c.FollowState != "failed" && c.FollowState != "completed" {
				b.local.Summary = fmt.Sprintf("附近 %d 次请求里，只有这次连接出了问题。", c.Calls) + b.local.Summary
			}
			text += windowBreakdown(c)
		}
		add(text, "")
	}
	if c.PreviousVersionKnown {
		text := "与此前最近一次有版本记录的请求相比，启动器版本相同。"
		if c.VersionChanged {
			text = "与此前最近一次有版本记录的请求相比，启动器版本不同。不能据此认定是配置造成的。"
		}
		add(text, "")
	}
	for _, n := range []struct {
		label string
		e     *insight.Event
	}{{"上一条", c.Before}, {"下一条", c.After}} {
		if n.e == nil {
			continue
		}
		e := n.e
		s := "同一会话的" + n.label + "请求"
		if float64(e.At-base.At) <= base.DurationMS && float64(base.At-e.At) <= e.DurationMS {
			s += "（时间可能重叠）"
		}
		switch e.Result() {
		case "success":
			if e.Generation == insight.GenTools {
				s += "要求调用工具"
			} else if e.StreamEnd == "" {
				s += "按旧记录显示成功，完整性未知"
			} else {
				s += "正常返回"
			}
		case "failure":
			s += "失败"
			if p := e.Explain(); p != nil {
				s += "，" + p.Title
			}
		case "canceled":
			s += "被取消"
		default:
			s += "结果未确认"
		}
		if e.Upstream != base.Upstream || e.Provider != base.Provider || e.AccountRef != base.AccountRef {
			s += "，使用的目标或账号不同"
		}
		add(s+"。", e.ID)
	}
	if c.HasSession {
		p := c.Progress
		text := fmt.Sprintf("原会话进展 · 本次结束后，不限线路和十分钟窗口。普通调用 %d 次，辅助 %d 次，用途未知 %d 次。", p.Ordinary, p.Auxiliary, p.Unknown)
		if p.Ordinary > 0 {
			text += fmt.Sprintf("普通调用中，回复正常结束 %d 次，提出工具请求 %d 次，失败或受限 %d 次，取消 %d 次，未确认 %d 次。", p.Replies, p.Tools, p.Failures, p.Canceled, p.Unconfirmed)
		}
		if p.UnknownReplies+p.UnknownTools > 0 {
			text += fmt.Sprintf("用途未知的调用中，正常结束 %d 次，提出工具请求 %d 次。", p.UnknownReplies, p.UnknownTools)
		}
		if p.Overlapping > 0 {
			text += fmt.Sprintf("排除可能重叠的 %d 次调用。", p.Overlapping)
		}
		add(text+"会话有活动无法证明原线路恢复或任务完成。", "")
	}
	b.d.Limits += " 相邻记录按发起时间选取，不一定是重试。"
	if base.Result() == "success" || base.Result() == "canceled" {
		b.local.Context = lines
		return
	}
	state := map[string]string{
		"completed": "同条件下最近一次请求已完成。仅代表那次调用。",
		"changed":   "另一次请求成功了，但条件有变化，无法确认原线路恢复。",
		"failed":    "同条件下最近一次请求仍有异常。",
		"handoff":   "后续请求发出了工具调用，最终结果未知。",
	}[c.FollowState]
	var id string
	if state == "" {
		state = "没有足够信息判断原线路是否恢复。"
		if c.FollowState == "" {
			state = "账号或请求条件无法核实，不能确认原线路是否恢复。"
		}
	} else if c.Later != nil {
		id = c.Later.ID
	}
	if c.FollowState != "" {
		state = "此后 7 天内，" + state
	}
	add("原线路核对 · "+state, id)
	b.local.Context = lines
}
