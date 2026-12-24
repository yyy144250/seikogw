package metering

import (
	"cmp"
	"github.com/yyy144250/seikogw/internal/insight"
	"slices"
	"strconv"
	"time"
)

type Usage struct {
	Totals
	Reasoning, ReasoningKnown, Issues, Completed, Truncated, Canceled, FailedCalls, Limited, Fallbacks int64
	Last                                                                                               int64
	Latest                                                                                             string
}

func (u *Usage) Observe(e *insight.Event) {
	if e.RelayOnly {
		return
	}
	u.Add(*e)
	if e.At > u.Last || u.Latest == "" {
		u.Last = e.At
		u.Latest = e.ID
	}
	if e.Known && (e.ReasoningReported || e.Reasoning > 0) {
		u.Reasoning += e.Reasoning
		u.ReasoningKnown++
	}
	switch e.Result() {
	case "success":
		u.Completed++
	case "failure":
		u.FailedCalls++
	case "canceled":
		u.Canceled++
	}
	if e.Result() != "canceled" && e.Incident() != "" {
		u.Issues++
	}
	if e.Result() != "canceled" && e.Generation == insight.GenTruncated {
		u.Truncated++
	}
	if e.Status == 429 {
		u.Limited++
	}
	if e.Wire != nil {
		for _, a := range e.Wire.Attempts {
			if a.Fallback {
				u.Fallbacks++
			}
		}
	}
}

type Slice struct {
	Usage
	Key, Label  string
	From, Until int64
}
type Highlight struct {
	ID, Model, Note string
	At              int64
	Tokens          int64
	Known           bool
}
type Portfolio struct {
	Summary           Usage
	Sessions, Tasks   int
	Projects, Series  []Slice
	Ranks             map[string][]Slice
	Biggest, Problems []Highlight
}
type ranks map[string]*Slice

func (r ranks) add(key, label string, e *insight.Event) {
	if r[key] == nil {
		r[key] = &Slice{Key: key, Label: label}
	}
	r[key].Observe(e)
}
func (r ranks) sorted(limit int) []Slice {
	out := make([]Slice, 0, len(r))
	for _, g := range r {
		out = append(out, *g)
	}
	slices.SortFunc(out, func(a, b Slice) int {
		return cmp.Or(cmp.Compare(b.Input+b.Output, a.Input+a.Output), cmp.Compare(b.Requests, a.Requests), cmp.Compare(a.Key, b.Key))
	})
	return out[:min(limit, len(out))]
}
func ProjectKey(e *insight.Event) string {
	if e.ProjectID != "" {
		return e.ProjectID
	}
	return "-"
}
func ProjectName(e *insight.Event) string {
	if e.ProjectID != "" {
		return e.Project
	}
	return "未归属 / 旧记录"
}
func Target(e *insight.Event) string {
	if e.Upstream != "" {
		return e.Upstream
	}
	return e.Model
}
func LineKey(e *insight.Event) string {
	return strconv.FormatInt(e.Provider, 10) + " · " + e.AccountRef
}

type PortfolioBuilder struct {
	out      Portfolio
	projects ranks
	groups   map[string]ranks
	selected string
}

func NewPortfolio(from, until int64, project string) *PortfolioBuilder {
	b := &PortfolioBuilder{projects: ranks{}, groups: map[string]ranks{}, selected: project}
	// Local calendar boundaries avoid drift through daylight-saving transitions.
	for start := time.UnixMilli(from); start.UnixMilli() < until; {
		next := start.AddDate(0, 0, 1)
		if until-from <= 25*3600000 {
			next = start.Add(time.Hour)
		} else if until-from > 92*86400000 {
			next = time.Date(start.Year(), start.Month()+1, 1, 0, 0, 0, 0, start.Location())
		}
		b.out.Series = append(b.out.Series, Slice{From: start.UnixMilli(), Until: min(until, next.UnixMilli())})
		start = next
	}
	return b
}
func (b *PortfolioBuilder) Add(e *insight.Event) {
	if e.RelayOnly {
		return
	}
	key := ProjectKey(e)
	b.projects.add(key, ProjectName(e), e)
	if b.selected != "" && b.selected != key {
		return
	}
	o := &b.out
	o.Summary.Observe(e)
	if i := sortBucket(o.Series, e.At); i < len(o.Series) {
		o.Series[i].Observe(e)
	}
	group := func(dim, key, label string) {
		if b.groups[dim] == nil {
			b.groups[dim] = ranks{}
		}
		b.groups[dim].add(key, label, e)
	}
	group("Target", Target(e), Target(e))
	group("Client", e.Client, e.Client)
	group("Line", LineKey(e), LineKey(e))
	if e.Session != "" {
		group("Session", e.Session, e.Session)
	}
	if e.Task.ID != "" {
		group("Task", e.Task.ID, e.Task.Name+" · "+e.Task.ID[:min(8, len(e.Task.ID))])
	}
	if e.LauncherRevision != "" {
		group("Launcher", e.LauncherRevision, e.Model+" · "+e.LauncherRevision[:min(8, len(e.LauncherRevision))])
	}
	h := Highlight{e.ID, Target(e), e.Incident(), e.At, e.Input + e.Output, e.Known}
	if h.Note != "" && e.Result() != "canceled" && len(o.Problems) < 5 {
		o.Problems = append(o.Problems, h)
	}
	if e.Known && (len(o.Biggest) < 5 || h.Tokens > o.Biggest[4].Tokens) {
		o.Biggest = append(o.Biggest, h)
		slices.SortStableFunc(o.Biggest, func(a, b Highlight) int { return cmp.Compare(b.Tokens, a.Tokens) })
		o.Biggest = o.Biggest[:min(5, len(o.Biggest))]
	}
}
func sortBucket(series []Slice, at int64) int {
	i, _ := slices.BinarySearchFunc(series, at, func(s Slice, x int64) int {
		if s.Until <= x {
			return -1
		}
		if s.From > x {
			return 1
		}
		return 0
	})
	return i
}
func (b *PortfolioBuilder) Report() Portfolio {
	o := b.out
	o.Projects = b.projects.sorted(len(b.projects))
	o.Ranks = map[string][]Slice{}
	for dim, r := range b.groups {
		o.Ranks[dim] = r.sorted(50)
	}
	o.Sessions = len(b.groups["Session"])
	o.Tasks = len(b.groups["Task"])
	return o
}
