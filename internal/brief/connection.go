package brief

import (
	"fmt"
	"strings"

	"github.com/yyy144250/seikogw/internal/insight"
)

func connectionProblem(p *insight.Problem) bool {
	if p == nil {
		return false
	}
	switch p.Code {
	case "connection", "timeout", "first_timeout", "reset_connection", "refused_connection", "early_eof":
		return true
	}
	return false
}

// Count only independent calls. A tool request is a valid protocol response,
// but it cannot tell us that the original operation ran or finished.
func windowBreakdown(c insight.RequestContext) string {
	describe := func(label string, w insight.WindowResults) string {
		if w.Calls == 0 {
			return label + "没有独立请求。"
		}
		parts := []string{}
		for _, outcome := range []struct {
			label string
			n     int
		}{
			{"正常回复", w.Replies}, {"返回工具调用", w.Tools}, {"失败", w.Failures}, {"其他", w.Calls - w.Replies - w.Tools - w.Failures},
		} {
			if outcome.n > 0 {
				parts = append(parts, fmt.Sprintf("%s %d 次", outcome.label, outcome.n))
			}
		}
		message := label + strings.Join(parts, "、")
		if w.SameFailure > 0 {
			message += fmt.Sprintf("（同类失败 %d 次）", w.SameFailure)
		}
		return message + "。"
	}
	return "不含并行请求，" + describe("此前", c.Earlier) + describe("之后", c.LaterWindow)
}

// The strict follow-up is stronger than the traffic window. A later failure
// in the wider scope remains relevant but does not prove the same cause.
func connectionAdvice(p *insight.Problem, c insight.RequestContext) string {
	w := c.LaterWindow
	switch {
	case c.FollowState == "failed":
		return "相同条件下最近一次调用也失败了。点「核对后续调用」查看两次失败的原因是否相同。"
	case c.FollowState == "completed":
		return "同样的配置后来收到了完整回复。先不用改设置，回原对话确认上一步有没有完成。"
	case w.SameFailure > 0:
		return "这次之后，同一入口和目标再次出现了相同错误。" + repeatCheck(p.Code)
	case w.Failures > 0:
		return "之后还有其他请求失败。先在「请求诊断」看最近一次失败的原因，再决定是否调整配置。"
	case c.SameFailure > 1:
		return "附近不止一次出现这个错误。点「核对后续调用」查看最近一次结果，再决定是否调整配置。"
	}
	const action = "原对话还在继续就不要重复提交。若已停住，先确认上一步有没有执行。"
	switch {
	case w.Replies > 0:
		return "之后有正常回复，先不用改设置。" + action
	case w.Tools > 0:
		return "先不用改设置。之后有请求返回了工具调用，但还没看到正常结束的回答。" + action
	case w.Calls == 0:
		return "之后 10 分钟内还没看到同类请求。" + action
	default:
		return "之后的记录还不能说明回答是否完整。" + action
	}
}

func repeatCheck(code string) string {
	switch code {
	case "refused_connection":
		return "先核对供应商地址和端口。如果使用了本机代理，确认代理正在运行。"
	case "timeout", "first_timeout":
		return "在「供应商健康」查看同一目标的响应时间是否也变长了。"
	}
	return "在「请求诊断」筛选这段时间，看看其他供应商是否也断开了。只有一条线路反复失败时，优先检查这条线路。"
}
