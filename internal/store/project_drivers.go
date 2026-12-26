package store

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// Keep drill-down reads bounded by the two windows and original rowid.
// Manual project links, like those on the parent page, are resolved live.
type ProjectSelection struct {
	Key      string
	Period   metering.ProjectPeriod
	Snapshot int64
}

func (s *Store) validateProject(q ProjectSelection) error {
	p := q.Period
	end := time.UnixMilli(p.Until)
	if p.Days == 0 {
		end = end.Add(-time.Millisecond)
	}
	valid, err := metering.ProjectPeriods(end, p.Days)
	if err != nil || p != valid || !projectID.MatchString(q.Key) || q.Snapshot <= 0 {
		return errors.New("项目或时间段无效，请刷新")
	}
	latest, err := s.ActivitySnapshot()
	if err != nil {
		return err
	}
	if latest < q.Snapshot {
		return errors.New("请求快照已过期，请刷新")
	}
	return nil
}

type ProjectDrivers struct {
	Summary           metering.ProjectPulse
	Series            []metering.Slice
	Targets, Purposes []ProjectDriver
}

type ProjectDriver struct {
	Key           string
	Before, After metering.Usage
	// Contribution to the recorded difference. Unlike the overall project,
	// a group may appear in just one of two observed windows.
	Contribution *int64
}

type driverRows map[string]*ProjectDriver

func (d driverRows) add(key string, e *insight.Event, current bool) {
	if d[key] == nil {
		d[key] = &ProjectDriver{Key: key}
	}
	if current {
		d[key].After.Observe(e)
	} else {
		d[key].Before.Observe(e)
	}
}

func (d driverRows) leaders(full bool) []ProjectDriver {
	out := make([]ProjectDriver, 0, len(d))
	for _, g := range d {
		if full {
			delta := g.After.Input + g.After.Output - g.Before.Input - g.Before.Output
			g.Contribution = &delta
		}
		out = append(out, *g)
	}
	// Missing coverage switches the entire ranking to observed usage.
	rank := func(g ProjectDriver) int64 {
		if g.Contribution == nil {
			return g.After.Input + g.After.Output
		}
		return max(*g.Contribution, -*g.Contribution)
	}
	slices.SortFunc(out, func(a, b ProjectDriver) int { return cmp.Or(cmp.Compare(rank(b), rank(a)), cmp.Compare(a.Key, b.Key)) })
	return out[:min(len(out), 8)]
}

func (s *Store) ProjectDrivers(q ProjectSelection) (ProjectDrivers, error) {
	var r ProjectDrivers
	if err := s.validateProject(q); err != nil {
		return r, err
	}
	p := q.Period
	b := metering.NewPortfolio(p.From, p.Until, q.Key)
	targets, purposes := driverRows{}, driverRows{}
	err := s.walkAt(Scope{From: p.Previous, Until: p.Until}, q.Snapshot, func(e *insight.Event) {
		if e.ProjectID != q.Key {
			return
		}
		current := e.At >= p.From
		if current {
			b.Add(e)
		} else {
			r.Summary.Before.Observe(e)
		}
		targets.add(metering.Target(e), e, current)
		purposes.add(e.PurposeKind(), e, current)
	})
	if err != nil {
		return ProjectDrivers{}, err
	}
	report := b.Report()
	r.Series, r.Summary.After = report.Series, report.Summary
	r.Summary.Compare()
	full := r.Summary.Tokens != nil
	r.Targets, r.Purposes = targets.leaders(full), purposes.leaders(full)
	return r, nil
}
