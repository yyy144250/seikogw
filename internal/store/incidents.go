package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"slices"
	"strconv"
)

type Incident struct {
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
		purpose, kind, client, model, project, provider, account, target, protocol, task, revision, device, path, effort, wire, uncertain string
		status                                                                                                                            int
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
		if e.Wire != nil {
			k.effort = e.Wire.Inbound
			k.wire = e.Wire.OutputLimit
			for _, a := range e.Wire.Attempts {
				k.wire += "|" + a.Protocol + "/" + a.Effort + "/" + strconv.Itoa(a.Status)
			}
		}
		if e.Client == "" || e.Task.ID == "" && e.LauncherRevision == "" || e.Wire != nil && e.Wire.Truncated {
			k.uncertain = e.ID
		}
		g := groups[k]
		if g == nil {
			g = &Incident{Purpose: e.Purpose, Kind: kind, Status: e.Status, Client: e.Client, Project: e.Project, Model: e.Model, Provider: provider, Account: e.AccountRef, Outcome: e.Outcome, Last: e.At, State: "unknown", Reason: "缺少可比证据"}
			groups[k] = g
			d.Total++
			if d.Total > q.Offset && len(d.Groups) < 30 {
				d.Groups = append(d.Groups, g)
				if e.CanCompare() {
					g.State = "check"
				}
			}
		}
		g.Count++
		g.First = e.At
		if g.Count == 2 {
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
