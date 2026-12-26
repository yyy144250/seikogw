package metering

import (
	"errors"
	"time"
)

// Offset zero is the last closed Monday–Sunday week. Allow the seven
// preceding weeks, plus an explicit rolling mode for a recent start.
const (
	RollingWeek = -1
	OldestWeek  = 7
)

func ProjectWeek(now time.Time, offset int) (ProjectPeriod, error) {
	if offset < RollingWeek || offset > OldestWeek {
		return ProjectPeriod{}, errors.New("请选择最近八个完整自然周或最近七天")
	}
	if offset == RollingWeek {
		return ProjectPeriods(now, 7)
	}
	daysSinceMonday := (int(now.Weekday()) + 6) % 7
	// Anchor the calendar arithmetic at noon, including on clock-change days.
	end := time.Date(now.Year(), now.Month(), now.Day()-daysSinceMonday-7*offset, 12, 0, 0, 0, now.Location())
	return ProjectPeriods(end, 7)
}
