package store

import (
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
	return r, nil
}
