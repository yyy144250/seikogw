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
	MaxBytes    = 8192
	MaxSamples  = 5
	MaxSessions = 5
	MaxQuestion = 400
)

type Source struct {
	SingleAccount                   bool
	Kind, ID                        string
	IDs                             []string
	Snapshot, From, Until, Provider int64
	Model, SourceKind, Account      string
}

type Options struct {
	Samples, Amounts, Related bool
	Exclude                   []string
	Question                  string
}

type Preview struct {
	Snapshot   int64    `json:",omitempty"`
	Context    []string `json:",omitempty"`
	Text, JSON string
	Summary    string `json:",omitempty"`
	Keys       []string
	Links      map[string]string
	Choices    []Choice
	Omitted    int
}

type Choice struct {
	ID, Key string
	Session int `json:",omitempty"`
}

type document struct {
	Version  string
	Scope    string
	Question string `json:"-"`
	Evidence []fact
	Limits   string
	Omitted  int
}

type fact struct{ Ref, Observation string }

type Builder struct {
	kind             string
	d                document
	options          Options
	local            Preview
	aliases          map[string]int
	connectionReview bool
}

func New(kind string, opts Options) (*Builder, error) {
	if opts.Related && kind != "request" {
		return nil, errors.New("请选择单次请求")
	}
	if !validQuestion(opts.Question) {
		return nil, errors.New("问题请控制在 400 字内，不能包含控制字符")
	}
	b := &Builder{kind: kind, options: opts, aliases: map[string]int{}}
	b.local.Links = make(map[string]string)
	b.d.Version = "seiko-brief/1"
	switch kind {
	case "request":
		b.d.Scope = "单次网关请求"
		b.d.Question = "这次请求正常吗？我需要做什么？"
		b.d.Limits = "记录只反映网关看到的响应，不包含对话正文。"
	case "daily":
		b.d.Scope = "本机当天出口请求，截止概览快照"
		b.d.Question = "今天的用量主要花在哪里？下次可以先检查或调整什么？"
		b.d.Limits = "会话和用途各列已上报 Token 前三组，编号只在本摘要内有效。不同维度和样本不能相加。缓存读取属于输入，订阅不折算金额，未计价不等于免费。失败也可能计费，不能由此推算节省金额。"
	case "session":
		b.d.Scope = "同一快照的完整会话"
		b.d.Question = "这段会话主要消耗在哪儿？有值得省下来的用量吗？"
		b.d.Limits = "按已报告 Token 列出各维度前三组，各维度不能相加。缓存读取属于输入，订阅次数不代表费用。样本不代表全部请求。"
	case "sessions":
		b.d.Scope = "同一时间点选中的多个完整会话"
		b.d.Question = "哪个会话消耗最多？差在哪儿？有哪一步值得调整？"
		b.d.Limits = "总量只含已上报的用量。缓存读取已含在输入中，样本已计入各自会话。没有价格不等于免费。"
	case "quality":
		b.d.Scope = "同一线路相邻等长窗口"
		b.d.Question = "这条线路的完成率变了吗？是请求类型变了，还是同类请求更容易失败？"
		b.d.Limits = "只比较可观测条件。完成率不能证明回答质量或模型身份。"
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
	b.local.Summary = fmt.Sprintf("这段会话有 %d 次请求，", t.Requests)
	if t.Known == 0 {
		b.local.Summary += "暂时没有用量数据。"
	} else {
		b.local.Summary += fmt.Sprintf("其中 %d 次上报了用量，共 %d Token。", t.Known, t.Input+t.Output)
	}
	if failed > 0 || unknown > 0 {
		b.local.Summary += fmt.Sprintf("有 %d 次失败，%d 次无法确认是否完成。", failed, unknown)
	}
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
	b.local.Summary = map[string]string{
		"insufficient": "可比较的请求还太少，暂时判断不了这条线路是否变差。",
		"no_overlap":   "两段时间里的请求类型不同，暂时没法公平比较。",
		"mix":          "两段时间里的请求构成变了。先看哪类请求变多了。",
		"decline":      "比较同类请求后，这条线路近期的完成率下降了。",
		"stable":       "同类请求的完成率没有达到下降提醒的标准。",
		"mixed":        "请求构成变了，同类请求的完成率也下降了。",
	}[verdict]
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
	} else {
		b.local.Summary, b.d.Question = requestSummary(e)
	}
	end := closed(string(e.StreamEnd), "none complete failed incomplete missing canceled")
	generation := closed(e.Generation, "context_limit conflict truncated filtered refused failed incomplete stop tools")
	status := httpStatus(e.Status)
	s := fmt.Sprintf("网关 HTTP %s，结果 %s，流结束 %s，生成原因 %s，尝试 %d 次", status, e.Result(), end, generation, e.Attempts)
	problem := e.Explain()
	b.connectionReview = b.kind == "request" && connectionProblem(problem)
	if b.kind == "request" && problem == nil {
		s = b.local.Summary + " " + s
	}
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
	if len(e.Route) > 1 {
		first := e.Route[0]
		for _, next := range e.Route[1:] {
			changedAccount := first.Account != "" && next.Account != "" && first.Account != next.Account
			changedModel := first.Model != "" && next.Model != "" && first.Model != next.Model
			if changedAccount || changedModel {
				s += "。本次尝试过不同账号或目标模型"
				break
			}
		}
	}
	if p := problem; p != nil {
		s += "。" + p.Stage + "：" + p.Title
		// A generic next step for a single event may contradict the
		// observed follow-up. Keep observations separate from advice.
		if !b.options.Related || !b.connectionReview {
			s += "。建议：" + p.Hint
		}
		if p.UpstreamStatus != 0 {
			s += fmt.Sprintf("。最后一次上游响应 HTTP %d", p.UpstreamStatus)
		}
	}
	if e.StreamEnd == "" {
		s += "，旧记录未采集结束证据"
	}
	if metering.UsageConflict(&e) {
		s += "，计量存在冲突"
	} else if b.kind != "request" && metering.CacheReported(&e) && e.Input > 0 {
		s += fmt.Sprintf("，输入中 %.1f%% 来自缓存", float64(e.Cached)*100/float64(e.Input))
	}
	if e.OmittedTools > 0 {
		s += fmt.Sprintf("，省略工具 %d 个", e.OmittedTools)
	}
	var t metering.Totals
	t.Add(e)
	usage := b.usage(t)
	if !e.Known {
		usage = "这次没有上报用量，费用未知"
	}
	key := b.add(s+"。"+usage, e.ID)
	if len(b.local.Choices) > 0 {
		b.local.Choices[len(b.local.Choices)-1].Key = key
	}
}

func (b *Builder) Finish() (Preview, error) {
	d, p := b.d, b.local
	if q := strings.TrimSpace(b.options.Question); q != "" {
		d.Question = q
	}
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
		fmt.Fprintf(&out, "说明 · %s\n%s", d.Limits, answerHint)
		if b.connectionReview {
			out.WriteString(" 排查连接问题时先说现在是否需要处理。不要逐项复述统计和相邻请求。若原对话仍在继续，不建议重发。若卡住，先确认上一步是否执行。只发生一次时不要直接建议改代理或换线路。除非用户询问，省略费用和无关记录。")
		}
		// The first line of the default text is the replaceable question.
		// Reserve its full UTF-8 budget so editing a question never changes
		// the evidence, references, or data-only JSON in the open preview.
		if len(raw) <= MaxBytes && out.Len()-len(d.Question)+MaxQuestion*4 <= MaxBytes {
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
