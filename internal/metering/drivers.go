package metering

import (
	"github.com/yyy144250/seikogw/internal/insight"
)

type DriverReport struct {
	Project, Model    Comparison
	Previous, Current Usage
	Hints             []Hint
}
type Hint struct {
	Title, Advice string
	Count         int
	IDs           []string
}
type observed struct {
	id              string
	input           int64
	tools, messages int
	known           bool
}
type Drivers struct {
	out              DriverReport
	models, projects Breakdown
	notes            map[string]int
	sessions         map[[8]string]observed
	prices           map[[2]string]struct {
		price insight.Price
		id    string
	}
}

func (d *Drivers) hint(title, advice string, ids ...string) {
	ix, ok := d.notes[title]
	if !ok {
		ix = len(d.out.Hints)
		d.notes[title] = ix
		d.out.Hints = append(d.out.Hints, Hint{Title: title, Advice: advice})
	}
	h := &d.out.Hints[ix]
	h.Count++
	if len(h.IDs) < 6 {
		h.IDs = append(h.IDs, ids...)
	}
}

// Add expects newest first. Clues can overlap; only Breakdown partitions money.
func (d *Drivers) Add(e *insight.Event, current bool) {
	if e.RelayOnly {
		return
	}
	if d.notes == nil {
		d.notes = map[string]int{}
		d.sessions = map[[8]string]observed{}
		d.prices = map[[2]string]struct {
			price insight.Price
			id    string
		}{}
	}
	d.models.Add(Target(e), *e, current)
	d.projects.Add(ProjectName(e), *e, current)
	if e.Priced && e.Known && e.Provider != -2 && e.SourceKind != "subscription" {
		key := [2]string{LineKey(e), Target(e)}
		if last, ok := d.prices[key]; ok && last.price != e.Price {
			d.hint("同线路计价快照有变化", "核对两条请求采用的单价和缓存价格。", last.id, e.ID)
			delete(d.prices, key)
		}
		if current {
			d.prices[key] = struct {
				price insight.Price
				id    string
			}{e.Price, e.ID}
		}
	}
	if !current {
		d.out.Previous.Observe(e)
		return
	}
	d.out.Current.Observe(e)
	if e.Status == 429 {
		d.hint("请求受限", "核对账号配额和任务预算，区分本机限制与上游限流。", e.ID)
	}
	if e.Result() == "failure" && !e.GenerationLimited() {
		d.hint("失败调用", "查看错误类型与重试路径，失败也可能产生计量。", e.ID)
	}
	if e.Attempts > 1 {
		d.hint("多次上游尝试", "检查协议回退和重试，尝试次数无法推算多付的费用。", e.ID)
	}
	if e.Result() != "canceled" && e.Generation == insight.GenTruncated {
		d.hint("输出达到上限", "核对输出上限，避免重复启动同一任务。", e.ID)
	}
	if !e.Known && e.Inbound != nil && e.Inbound.Total >= 32768 {
		d.hint("大请求缺少计量", "输入结构超过 32 KiB，请核对用量上报。字节数不代表 Token。", e.ID)
	}
	if e.Session == "" {
		return
	}
	key := [8]string{ProjectKey(e), e.Session, e.Client, LineKey(e), Target(e), e.Task.ID, e.LauncherRevision, e.OriginDevice}
	now := observed{id: e.ID, input: e.Input, known: e.Known}
	if e.Inbound != nil {
		now.tools = e.Inbound.Tools
		now.messages = e.Inbound.Messages
	}
	if last, ok := d.sessions[key]; ok {
		if now.known && last.known && last.input-now.input >= 4096 {
			d.hint("会话输入增长", "相邻输入增加至少 4,096 Token，检查历史和工具结果。", last.id, e.ID)
		}
		if now.tools >= 1024 && last.tools == now.tools {
			d.hint("工具定义体积重复", "相邻请求工具定义字节数相同且至少 1 KiB，检查是否需要所有工具。大小相同无法证明内容相同。", last.id, e.ID)
		}
		if now.messages >= 8192 && now.messages == last.messages {
			d.hint("上下文体积重复", "相邻消息字节数相同且至少 8 KiB，请核对客户端是否重复发送。未比较正文。", last.id, e.ID)
		}
	}
	d.sessions[key] = now
}
func (d *Drivers) Report() DriverReport {
	a, b := d.out.Previous, d.out.Current
	if a.Known >= 5 && b.Known >= 5 && a.ReadReported == a.Known && b.ReadReported == b.Known && a.Input > 0 && b.Input > 0 && float64(a.Cached)/float64(a.Input)-float64(b.Cached)/float64(b.Input) >= 0.10 {
		d.hint("缓存读取占比下降", "两期各至少 5 次有计量，均上报缓存且占比下降至少 10 个百分点。查看两期最近的请求，检查会话和模型变化。", a.Latest, b.Latest)
	}
	o := d.out
	o.Model = d.models.Report()
	o.Project = d.projects.Report()
	return o
}
