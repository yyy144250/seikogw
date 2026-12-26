package store

import (
	"cmp"
	"slices"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

type ProjectHealthRow struct {
	Key, Label string
	metering.ProjectPulse
}

type ProjectHealth struct {
	Period               metering.ProjectPeriod
	Snapshot             int64
	Rows                 []ProjectHealthRow
	Assigned, Unassigned metering.ProjectPulse
}

// ProjectHealth projects local identity at read time. The two windows share
// a journal watermark and a single SQL read, including any late arrivals.
func (s *Store) ProjectHealth(now time.Time, days int) (ProjectHealth, error) {
	period, err := metering.ProjectPeriods(now, days)
	if err != nil {
		return ProjectHealth{}, err
	}
	return s.projectHealthFor(period, nil)
}

// The weekly chart consumes assigned calls during the same snapshot read.
func (s *Store) projectHealthFor(period metering.ProjectPeriod, assigned func(*insight.Event)) (ProjectHealth, error) {
	r := ProjectHealth{Period: period}
	var err error
	if r.Snapshot, err = s.ActivitySnapshot(); err != nil {
		return ProjectHealth{}, err
	}
	projects := map[string]*ProjectHealthRow{}
	err = s.walkAt(Scope{From: period.Previous, Until: period.Until}, r.Snapshot, func(e *insight.Event) {
		add := func(p *metering.ProjectPulse) {
			if e.At >= period.From {
				p.After.Observe(e)
			} else {
				p.Before.Observe(e)
			}
		}
		if !projectID.MatchString(e.ProjectID) {
			add(&r.Unassigned)
			return
		}
		add(&r.Assigned)
		if assigned != nil {
			assigned(e)
		}
		row := projects[e.ProjectID]
		if row == nil {
			row = &ProjectHealthRow{Key: e.ProjectID, Label: metering.ProjectName(e)}
			projects[e.ProjectID] = row
		}
		add(&row.ProjectPulse)
	})
	if err != nil {
		return ProjectHealth{}, err
	}
	r.Assigned.Compare()
	r.Unassigned.Compare()
	r.Rows = make([]ProjectHealthRow, 0, len(projects))
	for _, row := range projects {
		row.Compare()
		r.Rows = append(r.Rows, *row)
	}
	slices.SortFunc(r.Rows, func(a, b ProjectHealthRow) int {
		if a.Tokens != nil && b.Tokens != nil {
			if n := cmp.Compare(b.Tokens.Delta, a.Tokens.Delta); n != 0 {
				return n
			}
		} else if a.Tokens != nil {
			return -1
		} else if b.Tokens != nil {
			return 1
		}
		return cmp.Or(cmp.Compare(b.After.Input+b.After.Output, a.After.Input+a.After.Output), cmp.Compare(a.Key, b.Key))
	})
	return r, nil
}
