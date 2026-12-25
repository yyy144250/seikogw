package doctor

import (
	"strconv"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

type Difference struct{ Label, Before, After, State string }
type Environment struct {
	Changes, Gaps int
	Fields        []Difference
	Signal        string
}

// CompareEnvironment keeps the requested model distinct from the routed target.
// Only compare corresponding stages. Unknown observations never count as a match.
func CompareEnvironment(base, current *insight.Event) Environment {
	var report Environment
	add := func(label, left, right string) {
		state := "same"
		switch {
		case left == "" || right == "":
			state = "unknown"
			report.Gaps++
		case left != right:
			state = "changed"
			report.Changes++
		}
		report.Fields = append(report.Fields, Difference{label, left, right, state})
	}
	a, b := metering.ObserveConfig(base), metering.ObserveConfig(current)
	// An explicit effort can be compared to an observed absence. A truncated
	// trace or a relay cannot establish that a parameter disappeared.
	if known(b.Inbound) != "" && b.Inbound != "unset" && known(b.Effort) != "" && b.Effort != b.Inbound {
		report.Signal = "入口与最终出站推理档位不同"
		if b.Effort == "unset" {
			report.Signal = "入口指定了推理档位，最终出站未设置"
		}
	}
	add("入口档位", setting(a.Inbound), setting(b.Inbound))
	add("最终出站档位", setting(a.Effort), setting(b.Effort))
	add("入口模型 / 组", a.Entry, b.Entry)
	add("出站模型", a.Target, b.Target)
	add("客户端", a.Client, b.Client)
	add("调用用途", known(base.Purpose), known(current.Purpose))
	if base.OriginDevice != "" || current.OriginDevice != "" {
		add("设备", base.OriginDevice, current.OriginDevice)
	}
	if base.CodexBuiltin || current.CodexBuiltin {
		source := func(e *insight.Event) string {
			if e.CodexBuiltin {
				return "内置 OpenAI"
			}
			if e.Client == "codex-login" {
				return "原生融合"
			}
			return ""
		}
		add("内置入口", source(base), source(current))
	}
	if a.Launcher != "" || b.Launcher != "" {
		add("启动器版本", a.Launcher, b.Launcher)
	}
	if a.Expected != "" || b.Expected != "" {
		add("预期选择", a.Expected, b.Expected)
	}
	add("供应商", provider(a.Provider), provider(b.Provider))
	add("来源类型", a.Source, b.Source)
	add("账号引用", a.Account, b.Account)
	add("入口协议", a.Path, b.Path)
	add("最终协议", a.Protocol, b.Protocol)
	add("协议回退", fallback(base), fallback(current))
	add("传输方式", a.Stream, b.Stream)
	add("入口输出上限", setting(a.Limit), setting(b.Limit))
	if a.ConfiguredWindow > 0 || b.ConfiguredWindow > 0 {
		add("上下文设置", number(a.ConfiguredWindow), number(b.ConfiguredWindow))
	}
	add("工具定义字节", tools(base), tools(current))
	add("省略工具数", strconv.Itoa(base.OmittedTools), strconv.Itoa(current.OmittedTools))
	add("协议结束", known(string(base.StreamEnd)), known(string(current.StreamEnd)))
	add("生成原因", known(base.Generation), known(current.Generation))
	add("请求结果", known(base.Result()), known(current.Result()))
	return report
}
func known(s string) string {
	if s == "other" || s == "unknown" {
		return ""
	}
	return s
}
func setting(s string) string {
	if s == "unset" {
		return "未指定"
	}
	return known(s)
}
func number(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}
func provider(n int64) string {
	if n == 0 {
		return ""
	}
	if n == -2 {
		return "订阅"
	}
	return "#" + strconv.FormatInt(n, 10)
}
func tools(e *insight.Event) string {
	if e.Inbound == nil {
		return ""
	}
	return strconv.Itoa(e.Inbound.Tools)
}
func fallback(e *insight.Event) string {
	seen, known := ProtocolFallback(e)
	if !known {
		return ""
	}
	if seen {
		return "有"
	}
	return "无"
}

// ProtocolFallback requires the full sequence of local attempts. One request
// contributes at most one fallback, even when there are multiple retries.
func ProtocolFallback(e *insight.Event) (seen, known bool) {
	w := e.Wire
	if w == nil || w.Truncated || len(w.Attempts) != e.Attempts || e.Attempts == 0 {
		return false, false
	}
	for _, a := range w.Attempts {
		if a.Relay {
			return false, false
		}
		seen = seen || a.Fallback
	}
	return seen, true
}
