package metering

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/insight"
	"slices"
	"strconv"
)

// ObservedConfig is a projection of an actual request, never a model catalog
// lookup performed at report time. Missing fields stay missing.
type ObservedConfig struct {
	ConfiguredWindow                                                                                   int `json:",omitempty"`
	Stream, Fallback                                                                                   string
	Client, Launcher, Expected, Entry, Target, Account, Source, Path, Protocol, Inbound, Effort, Limit string
	Provider                                                                                           int64
	Partial                                                                                            bool
}

// ObserveConfig projects the same wire evidence for dashboard and per-call checks.
func ObserveConfig(e *insight.Event) ObservedConfig {
	c := ObservedConfig{ConfiguredWindow: e.ConfiguredWindow, Client: e.Client, Launcher: e.LauncherRevision, Expected: e.ExpectedModel, Entry: e.Model, Target: e.Upstream, Account: e.AccountRef, Source: e.SourceKind, Path: e.Path, Protocol: e.Protocol, Provider: e.Provider}
	c.Partial = e.Client == "" || e.SourceKind == "" || e.Upstream == "" || e.AccountRef == "" || e.Protocol == "" || e.Provider == 0 || e.Wire == nil || e.Attempts != 1
	if e.StreamRequested != nil {
		if *e.StreamRequested {
			c.Stream = "流式"
		} else {
			c.Stream = "非流式"
		}
	}
	if w := e.Wire; w != nil {
		c.Inbound = w.Inbound
		c.Limit = w.OutputLimit
		if !w.Truncated && len(w.Attempts) == e.Attempts && e.Attempts > 0 {
			last := w.Attempts[e.Attempts-1]
			if !last.Relay {
				c.Effort = last.Effort
			}
			if e.Attempts == 2 && last.Fallback && (w.Attempts[0].Status == 405 || w.Attempts[0].Status == 501) {
				c.Fallback = strconv.Itoa(w.Attempts[0].Status)
				c.Partial = e.Client == "" || e.SourceKind == "" || e.Upstream == "" || e.AccountRef == "" || e.Protocol == "" || e.Provider == 0
			}
		}
	}
	for _, v := range []string{c.Effort, c.Inbound, c.Limit, c.Stream, c.Path, c.Entry} {
		if v == "" || v == "unknown" || v == "other" {
			c.Partial = true
		}
	}
	return c
}

// ConfigurationKey links a dashboard observation to the exact comparison
// group. The client never needs to reconstruct the configuration identity.
func ConfigurationKey(e *insight.Event) string { return ObserveConfig(e).key() }

func (c ObservedConfig) key() string {
	b, _ := json.Marshal(c)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:16])
}

type Variant struct {
	ObservedConfig
	Key string
	Usage
	Samples                                                     []string
	Projects, Tasks, FirstSamples, Unattributed, NoTask, Normal int
	First                                                       int64
	MeanFirst, P50, P95                                         float64
	sum                                                         float64
	first                                                       []float64
	projects, tasks                                             map[string]int
}
type VariantReport struct {
	Options     []*Variant
	Left, Right string
	Notes       []string
	Total       int
}
type Variants struct {
	groups        map[ObservedConfig]*Variant
	latest, prior *Variant
}

func (v *Variants) Add(e *insight.Event) {
	if e.RelayOnly {
		return
	}
	if v.groups == nil {
		v.groups = map[ObservedConfig]*Variant{}
	}
	c := ObserveConfig(e)
	g := v.groups[c]
	if g == nil {
		g = &Variant{ObservedConfig: c, Key: c.key(), projects: map[string]int{}, tasks: map[string]int{}}
		v.groups[c] = g
	}
	if v.latest == nil {
		v.latest = g
	} else if v.prior == nil && g != v.latest && g.Client == v.latest.Client {
		v.prior = g
	}
	g.Observe(e)
	g.First = e.At
	if len(g.Samples) < 5 {
		g.Samples = append(g.Samples, e.ID)
	}
	if e.ProjectID != "" {
		g.projects[e.ProjectID]++
	} else {
		g.Unattributed++
	}
	if e.Task.ID != "" {
		g.tasks[e.Task.ID]++
	} else {
		g.NoTask++
	}
	if e.Result() == "success" && e.Generation == insight.GenStop {
		g.Normal++
	}
	if e.FirstMS > 0 && e.Result() != "canceled" {
		g.first = append(g.first, e.FirstMS)
		g.sum += e.FirstMS
	}
}
func (v *Variants) Report(left, right string) VariantReport {
	r := VariantReport{Total: len(v.groups)}
	var a, b *Variant
	for _, g := range v.groups {
		g.Tasks = len(g.tasks)
		g.Projects = len(g.projects)
		if n := len(g.first); n > 0 {
			slices.Sort(g.first)
			g.FirstSamples = n
			g.MeanFirst = g.sum / float64(n)
			g.P50 = g.first[(n-1)/2]
			g.P95 = g.first[(95*n-1)/100]
		}
		if g.Key == left {
			a = g
		}
		if g.Key == right {
			b = g
		}
		r.Options = append(r.Options, g)
	}
	slices.SortFunc(r.Options, func(x, y *Variant) int { return cmp.Or(cmp.Compare(y.Last, x.Last), cmp.Compare(x.Key, y.Key)) })
	note := func(s string) { r.Notes = append(r.Notes, s) }
	if right == "" {
		b = v.latest
	}
	if left == "" {
		a = v.prior
		if a == nil || a == b {
			for _, g := range r.Options {
				if g != b {
					a = g
					break
				}
			}
		}
	}
	if a != nil {
		r.Left = a.Key
	}
	if b != nil {
		r.Right = b.Key
	}
	if len(r.Options) > 200 {
		r.Options = r.Options[:200]
		for _, g := range []*Variant{a, b} {
			if g != nil && !slices.Contains(r.Options, g) {
				r.Options = append(r.Options, g)
			}
		}
	}
	if a == nil || b == nil {
		note("筛选范围内找不到两组配置，请调整日期或重选。")
		return r
	}
	if a == b {
		note("两侧为相同配置。")
	}
	if a.Partial || b.Partial {
		note("部分配置证据缺失或尝试归属不完整。")
	}
	if a.Requests < 10 || b.Requests < 10 {
		note("至少一组不足 10 次，仅查看样本。")
	}
	if a.Known < a.Requests || b.Known < b.Requests {
		note("计量不完整，平均值只计算上报样本。")
	}
	if a.Unattributed+b.Unattributed > 0 || differentMix(a.projects, b.projects) {
		note("项目构成不同或缺少项目归属。")
	}
	if a.NoTask+b.NoTask > 0 || differentMix(a.tasks, b.tasks) {
		note("任务构成不同或缺少任务标识。")
	}
	if a.Known > 0 && b.Known > 0 && float64(a.Input)/float64(a.Known) != float64(b.Input)/float64(b.Known) {
		note("两组平均输入长度不同。")
	}
	if a.FirstSamples < 20 || b.FirstSamples < 20 {
		note("至少一组首段样本不足 20，P95 易受极端值影响。")
	}
	return r
}
func differentMix(a, b map[string]int) bool {
	if len(a) != len(b) {
		return true
	}
	var x, y int64
	for k, n := range a {
		x += int64(n)
		y += int64(b[k])
	}
	for k, n := range a {
		if int64(b[k])*x != int64(n)*y {
			return true
		}
	}
	return y == 0 && x > 0
}
