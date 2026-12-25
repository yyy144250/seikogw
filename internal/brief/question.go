package brief

import (
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// Copied text should work on its own, without the desktop's system message.
const answerHint = "请用日常中文先回答问题，引用相关编号如 [E1]。正常就简短说清楚，有问题再给一个具体建议。只依据记录，不猜测未记录的原因。"

// User-authored text is deliberately separate from evidence and omitted
// from JSON. Disallow hidden direction changes and non-printing controls.
func validQuestion(q string) bool {
	if len(q) > MaxQuestion*utf8.UTFMax || !utf8.ValidString(q) || utf8.RuneCountInString(q) > MaxQuestion {
		return false
	}
	for _, r := range q {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' || unicode.Is(unicode.Bidi_Control, r) {
			return false
		}
	}
	return true
}

// This short reading is computed locally. It never implies delivery to the
// client, successful tool execution or completion of a larger agent task.
func requestSummary(e insight.Event) (string, string) {
	switch e.Result() {
	case "canceled":
		return "这次请求被取消了，不能据此判断服务出了问题。", "取消前有用量记录吗？"
	case "failure":
		question := "这次请求为什么失败？我先检查哪里？"
		if p := e.Explain(); p != nil {
			if connectionProblem(p) {
				question = "这次失败需要我处理吗？如果原对话还在继续，我要不要重发？"
			}
			text := p.Title + "。" + p.Hint
			if p.Code == "unknown_502" {
				text = "这次请求失败了（HTTP 502），记录里没有更具体的原因。" + p.Hint
			}
			return text, question
		}
		switch e.Generation {
		case insight.GenTruncated:
			return "回答达到长度限制，可能还没说完。", "回答被截断了，我该怎么调整？"
		case insight.GenContextLimit:
			return "这次请求超过了模型能接收的上下文长度。", "我可以先减少哪些输入？"
		case insight.GenFiltered, insight.GenRefused:
			return "模型拒绝了回答，或内容被过滤了。", "这次为什么没有收到正常回答？"
		}
		if e.Status >= 400 && e.Status <= 599 {
			return fmt.Sprintf("这次请求失败了（HTTP %d）。", e.Status), question
		}
		return "回答没有正常结束。", question
	case "success":
		if e.StreamEnd == "" {
			return "请求返回成功，但旧记录没有标明回答是否完整。", "这条记录能看出哪些结果？"
		}
		if e.Generation == insight.GenTools {
			return "模型发出了工具调用请求。工具是否执行成功，要看后续记录。", "这一步结束后，还需要检查什么？"
		}
		s := "网关收到了正常结束的响应。"
		if e.Generation == insight.GenStop {
			s = "模型正常结束了这次回答。"
		}
		if e.Attempts == 1 {
			s += "没有重试。"
		} else if e.Attempts > 1 {
			s += fmt.Sprintf("共尝试了 %d 次。", e.Attempts)
		}
		if metering.CacheReported(&e) && e.Input > 0 && e.Cached > 0 {
			s += fmt.Sprintf("输入中 %.1f%% 来自缓存。", 100*float64(e.Cached)/float64(e.Input))
		}
		return s, "这次请求正常吗？用量有什么值得注意的地方？"
	default:
		if e.StreamEnd == insight.MissingEnd {
			return "网关没等到结束标记，无法确认回答是否完整。", "为什么不确定回答是否完整？我该怎么看？"
		}
		return "现有记录无法判断这次响应是否完整。", "这次请求进行到了哪一步？"
	}
}
