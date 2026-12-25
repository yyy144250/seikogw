package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"slices"
	"strconv"
)

type Incident struct {
	Title                                                             string
	Similar                                                           bool
	Purpose, Kind, Model, Client, Account, Provider, Project, Outcome string
	First, Last                                                       int64
	Count, Status                                                     int
	Samples                                                           []string
	State, Reason                                                     string
}
type Diagnosis struct {
	Bursts                                      []insight.Burst
	Groups                                      []*Incident
	Choices                                     map[string][]string
	Count, Recurring, Verified, Total, Canceled int
}

func (s *Store) Diagnose(q Scope) (Diagnosis, error) {
	var d Diagnosis
	d.Choices = map[string][]string{}
	facets := map[string]map[string]bool{}
	type key struct {
		purpose, kind, client, model, project, provider, account, target, protocol, task, revision, device, path, source, wire, uncertain, projectID string
		builtin                                                                                                                                      bool
		status                                                                                                                                       int
	}
	groups := map[key]*Incident{}
	var bursts insight.Bursts
	err := s.walk(q, func(e *insight.Event) {
		if q.Offset == 0 && q.Kind == "" && q.Outcome == "" && q.Account == "" && q.Model == "" && q.Client == "" && q.Project == "" && q.Provider == "" {
			bursts.Observe(e)
		}
		kind := e.Incident()
		if kind == "" {
			return
		}
		provider := strconv.FormatInt(e.Provider, 10)
		pick := func(field, filter, val string) bool {
			if facets[field] == nil {
				facets[field] = map[string]bool{}
			}
			if val != "" {
				facets[field][val] = true
			}
			return filter == "" || filter == val
		}
		match := true
		for _, f := range [][3]string{{"Kind", q.Kind, kind}, {"Client", q.Client, e.Client}, {"Model", q.Model, e.Model}, {"Provider", q.Provider, provider}, {"Account", q.Account, e.AccountRef}, {"Project", q.Project, e.Project}, {"Outcome", q.Outcome, e.Outcome}} {
			if !pick(f[0], f[1], f[2]) {
				match = false
			}
		}
		if !match {
			return
		}
		if e.Outcome == "canceled" {
			d.Canceled++
			if q.Outcome == "" && q.Kind == "" {
				return
			}
		}
		d.Count++
		k := key{purpose: e.Purpose, kind: kind, client: e.Client, model: e.Model, project: e.Project, provider: provider, account: e.AccountRef, target: e.Upstream, protocol: e.Protocol, task: e.Task.ID, revision: e.LauncherRevision, device: e.OriginDevice, path: e.Path, status: e.Status}
		k.source, k.builtin, k.projectID = e.SourceKind, e.CodexBuiltin, e.ProjectID
		k.wire = e.SymptomCondition()
		title := ""
		problem := e.Explain()
		if problem != nil && problem.Code != "unknown_502" {
			title = problem.Title
		}
		// A complete trace can show repeated symptoms on a shared entry.
		// It cannot prove that the same account or configuration recovered.
		similar := false
		if e.Client == "" || e.Task.ID == "" && e.LauncherRevision == "" || e.Wire != nil && e.Wire.Truncated || problem != nil && !e.CanCompare() {
			similar = e.Client != "" && e.Model != "" && e.Upstream != "" && e.Protocol != "" && e.Provider != 0 &&
				problem != nil && problem.Code != "unknown_502" && e.Wire != nil &&
				!e.Wire.Truncated && e.Attempts == 1 && len(e.Wire.Attempts) == 1 && !e.Wire.Attempts[0].Relay
			if !similar {
				k.uncertain = e.ID
			}
		}
		g := groups[k]
		if g == nil || similar && g.Last-e.At > insight.BurstWindow.Milliseconds() {
			g = &Incident{Similar: similar, Title: title, Purpose: e.Purpose, Kind: kind, Status: e.Status, Client: e.Client, Project: e.Project, Model: e.Model, Provider: provider, Account: e.AccountRef, Outcome: e.Outcome, Last: e.At, State: "unknown", Reason: "缺少可比证据"}
			if similar {
				g.Reason = "按同一入口、目标和错误提示在 10 分钟内归组，无法确认账号和配置完全相同。"
			}
			groups[k] = g
			d.Total++
			if d.Total > q.Offset && len(d.Groups) < 30 {
				d.Groups = append(d.Groups, g)
				if !similar && e.CanCompare() {
					g.State = "check"
				}
			}
		}
		g.Count++
		g.First = e.At
		if g.Count == 2 && !similar {
			d.Recurring++
		}
		if len(g.Samples) < 6 {
			g.Samples = append(g.Samples, e.ID)
		}
	})
	if err != nil {
		return d, err
	}
	d.Bursts = bursts.Latest()
	for field, m := range facets {
		for k := range m {
			d.Choices[field] = append(d.Choices[field], k)
		}
		slices.Sort(d.Choices[field])
	}
	// Recheck only visible groups. Verification is explicitly page-scoped.
	for _, g := range d.Groups {
		if g.State == "check" {
			f, err := s.FollowUp(g.Samples[0])
			if err != nil {
				return d, err
			}
			g.State, g.Reason = f.State, f.Reason
			if f.State == "completed" {
				d.Verified++
			}
		}
	}
	return d, nil
}
