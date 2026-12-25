// Package brief projects measured facts onto a closed, shareable vocabulary.
// Source and Preview contain local identifiers. Only Text or JSON may leave the device.
package brief

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

const (
	MaxBytes   = 8192
	MaxSamples = 5
)

type Source struct {
	SingleAccount                   bool
	Kind, ID                        string
	Snapshot, From, Until, Provider int64
	Model, SourceKind, Account      string
}

type Options struct {
	Samples, Amounts bool
	Exclude          []string
}

type Preview struct {
	Text, JSON string
	Keys       []string
	Links      map[string]string
	Choices    []Choice
	Omitted    int
}

type Choice struct{ ID, Key string }

type document struct {
	Version  string
	Scope    string
	Question string `json:"-"`
	Evidence []fact
	Limits   string
	Next     string `json:"-"`
	Omitted  int
}

type fact struct{ Ref, Observation string }

type Builder struct {
	kind    string
	d       document
	options Options
	local   Preview
	aliases map[string]int
}

func New(kind string, opts Options) (*Builder, error) {
	b := &Builder{kind: kind, options: opts, aliases: map[string]int{}}
	b.local.Links = make(map[string]string)
	b.d.Version = "seiko-brief/1"
	switch kind {
	case "request":
		b.d.Scope = "单次网关请求"
		b.d.Question = "这次请求在哪一步结束了？哪些原因还需要验证？"
		b.d.Limits = "没有正文，协议结束不能证明任务完成。未记录的上游状态或用量未知。"
		b.d.Next = "核对上游响应、流结束和实际生成原因。"
	case "session":
		b.d.Scope = "同一快照的完整会话"
		b.d.Question = "这段会话的消耗主要来自哪里？下一次该检查什么？"
		b.d.Limits = "按已报告 Token 列出各维度前三组，各维度不能相加。缓存读取属于输入，订阅次数不代表费用。样本不代表全部请求。"
		b.d.Next = "先核对用途占比、单次峰值和计量缺口。"
	case "quality":
		b.d.Scope = "同一线路相邻等长窗口"
		b.d.Question = "这条线路的完成率变化能否由请求构成解释？"
		b.d.Limits = "只比较可观测条件。完成率不能证明回答质量或模型身份。"
		b.d.Next = "核对共有组、匹配覆盖和账号证据，再检查协议回退。"
	default:
		return nil, errors.New("请选择可核查的记录")
	}
	if len(opts.Exclude) > MaxSamples {
		return nil, errors.New("请重新选择样本")
	}
	return b, nil
}

func (b *Builder) Omit(n int) { b.d.Omitted += n }

func (b *Builder) add(text, id string) string {
	key := fmt.Sprintf("E%d", len(b.d.Evidence)+1)
	b.d.Evidence = append(b.d.Evidence, fact{key, text})
	if id != "" {
		b.local.Links[key] = id
	}
	return key
}

func (b *Builder) alias(s string) string {
	if s == "" {
		return "未知"
	}
	if b.aliases[s] == 0 {
		b.aliases[s] = len(b.aliases) + 1
	}
	return fmt.Sprintf("M%d", b.aliases[s])
}

func closed(v, list string) string {
	if v != "" && !strings.Contains(v, " ") && strings.Contains(" "+list+" ", " "+v+" ") {
		return v
	}
	return "未知"
}

func httpStatus(code int) string {
	if code < 100 || code >= 600 {
		return "未知"
	}
	return fmt.Sprint(code)
}

var purposes = map[string]string{
	"ordinary": "普通调用", "title": "会话标题", "description": "会话描述", "suggestion": "提示词建议",
	"safety": "建议安全检查", "approval": "审批检查", "review": "代码审查", "compact": "上下文压缩",
	"memory": "记忆整理", "subagent": "子 Agent",
}

func purpose(s string) string {
	if label := purposes[s]; label != "" {
		return label
	}
	return "未知"
}

func effort(s string) string {
	return closed(s, "none minimal low medium high xhigh max ultra persistent unset")
}

func (b *Builder) usage(t metering.Totals) string {
	s := fmt.Sprintf("%d 次请求，订阅 %d 次，计量 %d/%d", t.Requests, t.Subscription, t.Known, t.Requests)
	if t.Known > 0 {
		s += fmt.Sprintf("，输入 %d、输出 %d Token", t.Input, t.Output)
		if t.ReadReported > 0 {
			s += fmt.Sprintf("，缓存读取 %d（%d 次上报）", t.Cached, t.ReadReported)
		} else {
			s += "，缓存读取未知"
		}
	}
	if b.options.Amounts {
		if t.Priced > 0 {
			s += fmt.Sprintf("，已计价 %d 次小计 %g USD", t.Priced, t.Cost)
		} else {
			s += "，无已计价记录"
		}
	}
	return s
}

func (b *Builder) Session(t metering.Totals, attempts, failed, unknown, canceled int) {
	b.add(b.usage(t), "")
	b.add(fmt.Sprintf("上游尝试 %d 次，失败 %d、未确认 %d、取消 %d 次", attempts, failed, unknown, canceled), "")
}

func (b *Builder) Billing(bill metering.SessionBilling) {
	c := bill.Cache
	text := fmt.Sprintf("可核对缓存 %d 次，其中零读取 %d 次，未报告 %d 次，冲突 %d 次", c.Samples, c.Zero, c.Missing, c.Conflicts)
	if c.Input > 0 {
		text += fmt.Sprintf("，同批读取/输入 %d/%d", c.Read, c.Input)
	}
	b.add(text, "")
	if b.options.Amounts && (bill.Output.Samples > 0 || bill.Incomplete > 0) {
		b.add(fmt.Sprintf("已计价部分（USD）普通输入 %.8g、缓存读取 %.8g、输出 %.8g、未解释差额 %.8g", bill.Input.Amount, bill.Read.Amount, bill.Output.Amount, bill.Unexplained), "")
	}
}

func (b *Builder) Group(model bool, name string, other bool, t metering.Totals) {
	label := "用途 " + purpose(name)
	if model {
		label = "出站模型 " + b.alias(name)
	}
	if other {
		label = "其他合计"
	}
	b.add(label+" · "+b.usage(t), "")
}

func (b *Builder) Period(previous bool, requests, success, matched, matchedSuccess, excluded, unknown, unverified int, adjusted float64, comparable bool) {
	label := "本期"
	if previous {
		label = "上期"
	}
	s := fmt.Sprintf("%s完成 %d/%d，共有组完成 %d/%d，排除 %d、未知 %d、账号未核实 %d", label, success, requests, matchedSuccess, matched, excluded, unknown, unverified)
	if comparable {
		s += fmt.Sprintf("，统一权重后 %.2f%%", 100*adjusted)
	}
	b.add(s, "")
}

func (b *Builder) Quality(window int64, common int, verdict string) {
	labels := map[string]string{"insufficient": "证据不足", "no_overlap": "无共同组", "mix": "构成变化", "decline": "同组下降", "stable": "未达到下降阈值", "mixed": "构成与同组均变化"}
	label := labels[verdict]
	if label == "" {
		label = "未知"
	}
	b.add(fmt.Sprintf("每期 %d 天，共有 %d 组，复核结果 · %s", window/86400000, common, label), "")
}

// Request is the sole subject or one of the optional examples. No arbitrary
// error, model, protocol, purpose or generation label is interpolated here.
func (b *Builder) Request(e insight.Event) {
	if b.kind != "request" {
		if !b.options.Samples {
			return
		}
		if len(b.local.Choices) >= MaxSamples {
			b.d.Omitted++
			return
		}
		b.local.Choices = append(b.local.Choices, Choice{ID: e.ID})
		if slices.Contains(b.options.Exclude, e.ID) {
			b.d.Omitted++
			return
		}
	} else if e.Result() == "failure" {
		b.d.Question = "这次请求为什么失败？最先该核对哪一步？"
	}
	end := closed(string(e.StreamEnd), "none complete failed incomplete missing canceled")
	generation := closed(e.Generation, "context_limit conflict truncated filtered refused failed incomplete stop tools")
	status := httpStatus(e.Status)
	s := fmt.Sprintf("HTTP %s，结果 %s，流结束 %s，生成原因 %s，尝试 %d 次", status, e.Result(), end, generation, e.Attempts)
	s += fmt.Sprintf("，用途 %s，入口 %s，出站 %s", purpose(e.Purpose), b.alias(e.Model), b.alias(e.Upstream))
	if w := e.Wire; w != nil {
		s += "，入口档位 " + effort(w.Inbound)
		for _, a := range w.Attempts[:min(3, len(w.Attempts))] {
			s += fmt.Sprintf(" → %s · %s · %s", closed(a.Protocol, "/v1/responses /v1/chat/completions /v1/messages"), httpStatus(a.Status), effort(a.Effort))
			if a.Fallback {
				s += "（回退）"
			}
		}
		if w.Truncated || len(w.Attempts) > 3 {
			s += "（尝试链不完整）"
		}
	}
	if e.StreamEnd == "" {
		s += "，旧记录未采集结束证据"
	}
	if e.Audit != nil && (e.Audit.TotalMismatch || e.Audit.Invalid) {
		s += "，计量存在冲突"
	}
	if e.OmittedTools > 0 {
		s += fmt.Sprintf("，省略工具 %d 个", e.OmittedTools)
	}
	var t metering.Totals
	t.Add(e)
	key := b.add(s+"。"+b.usage(t), e.ID)
	if len(b.local.Choices) > 0 {
		b.local.Choices[len(b.local.Choices)-1].Key = key
	}
}

func (b *Builder) Finish() (Preview, error) {
	d, p := b.d, b.local
	for len(d.Evidence) > 0 {
		raw, err := json.MarshalIndent(d, "", "  ")
		if err != nil {
			return Preview{}, err
		}
		var out strings.Builder
		fmt.Fprintf(&out, "%s\n范围 · %s（%s）\n", d.Question, d.Scope, d.Version)
		for _, f := range d.Evidence {
			fmt.Fprintf(&out, "[%s] %s\n", f.Ref, f.Observation)
		}
		if d.Omitted > 0 {
			fmt.Fprintf(&out, "省略 %d 项。\n", d.Omitted)
		}
		fmt.Fprintf(&out, "限制 · %s\n建议 · %s\n请引用上述编号，分别给出观察、可能原因、缺失证据和下一步。不要推测未记录的数据。", d.Limits, d.Next)
		if len(raw) <= MaxBytes && out.Len() <= MaxBytes {
			p.JSON, p.Text, p.Omitted = string(raw), out.String(), d.Omitted
			for _, f := range d.Evidence {
				p.Keys = append(p.Keys, f.Ref)
			}
			return p, nil
		}
		n := len(d.Evidence) - 1
		key := d.Evidence[n].Ref
		delete(p.Links, key)
		for i, c := range p.Choices {
			if c.Key == key {
				p.Choices[i].Key = ""
			}
		}
		d.Evidence = d.Evidence[:n]
		d.Omitted++
	}
	return Preview{}, errors.New("没有可分享的证据")
}
