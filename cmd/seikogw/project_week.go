package main

import (
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/store"
)

func (d *Desktop) ProjectWeekly(offset int) (store.ProjectWeekReport, error) {
	db, err := openStore()
	if err != nil {
		return store.ProjectWeekReport{}, err
	}
	defer db.Close()
	return db.ProjectWeekly(time.Now(), offset)
}

// The overview needs just one local observation, not all request references,
// historical project rows or seven pairs of daily counters.
type WeeklyPreview struct {
	Until         int64
	Active, Count int
	Label, Fact   string
}

func (d *Desktop) ProjectWeeklyPreview() (WeeklyPreview, error) {
	r, err := d.ProjectWeekly(0)
	if err != nil {
		return WeeklyPreview{}, err
	}
	return weeklyPreview(r), nil
}

func weeklyPreview(r store.ProjectWeekReport) WeeklyPreview {
	p := WeeklyPreview{Until: r.Period.Until, Active: r.Active, Count: len(r.Signals)}
	if p.Count > 0 {
		lead := r.Signals[0]
		for _, row := range r.Rows {
			if row.Key == lead.Key {
				p.Label, p.Fact = strings.TrimSuffix(row.Label, " / "+row.Key), lead.Fact
				for _, other := range r.Rows {
					if other.Key != row.Key && strings.TrimSuffix(other.Label, " / "+other.Key) == p.Label {
						p.Label = row.Label
						break
					}
				}
				break
			}
		}
	}
	return p
}
