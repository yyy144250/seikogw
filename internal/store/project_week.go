package store

import (
	"cmp"
	"slices"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// Each slot compares the same local weekday. Unassigned traffic is kept
// separate from the chart as well as from the project totals.
type WeekDay struct {
	From          int64
	Before, After metering.Usage
}

type ProjectWeekReport struct {
	ProjectHealth
	Signals                    []ProjectSignal
	Offset, Active, Comparable int
	Days                       [7]WeekDay
}

func (s *Store) ProjectWeekly(now time.Time, offset int) (ProjectWeekReport, error) {
	var r ProjectWeekReport
	p, err := metering.ProjectWeek(now, offset)
	if err != nil {
		return r, err
	}
	r.Offset = offset
	start := time.UnixMilli(p.From).In(now.Location())
	for i := range r.Days {
		r.Days[i].From = start.AddDate(0, 0, i).UnixMilli()
	}
	r.ProjectHealth, err = s.projectHealthFor(p, func(e *insight.Event) {
		day := time.UnixMilli(e.At).In(now.Location()).Weekday()
		slot := &r.Days[(int(day-start.Weekday())+7)%7]
		if e.At >= p.From {
			slot.After.Observe(e)
		} else {
			slot.Before.Observe(e)
		}
	})
	if err != nil {
		return ProjectWeekReport{}, err
	}
	for _, row := range r.Rows {
		if row.After.Requests != 0 {
			r.Active++
		}
		if row.Tokens != nil {
			r.Comparable++
		}
	}
	r.Signals = projectSignals(r.Rows)
	return r, nil
}

// A report keeps every observation. The first pass of the list gives
// each project a turn before any project receives a second recommendation.
type ProjectSignal struct {
	Key string
	metering.WeeklySignal
}

func projectSignals(rows []ProjectHealthRow) []ProjectSignal {
	primary := make([]ProjectSignal, 0)
	var more []ProjectSignal
	for _, row := range rows {
		for i, signal := range metering.WeeklySignals(row.ProjectPulse) {
			item := ProjectSignal{Key: row.Key, WeeklySignal: signal}
			if i == 0 {
				primary = append(primary, item)
			} else {
				more = append(more, item)
			}
		}
	}
	order := func(a, b ProjectSignal) int {
		return cmp.Or(cmp.Compare(a.Priority, b.Priority), cmp.Compare(b.Magnitude, a.Magnitude), cmp.Compare(a.Key, b.Key))
	}
	slices.SortFunc(primary, order)
	slices.SortFunc(more, order)
	return append(primary, more...)
}
