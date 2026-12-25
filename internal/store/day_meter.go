package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// DayMeter is a single-reader cursor over the append-only journal. Keep no
// request bodies or project metadata. Rebuild the cursor at local midnight.
type DayMeter struct {
	Usage                            metering.Usage
	LatestOutcome                    string
	from, until, snapshot, latestRow int64
}

// ReadDayMeter returns the updated cursor only after a successful complete
// read. Late arrivals are discovered by rowid, not their request timestamps.
func (s *Store) ReadDayMeter(ctx context.Context, previous DayMeter, now time.Time) (DayMeter, error) {
	snapshot, err := s.ActivitySnapshot()
	if err != nil {
		return previous, err
	}
	day := Today(now)
	m := previous
	if m.from != day.From || m.until != day.Until || snapshot < m.snapshot {
		m = DayMeter{from: day.From, until: day.Until}
	}
	if m.snapshot == snapshot {
		return m, nil
	}
	query := "SELECT rowid, event FROM calls WHERE at>=? AND at<? AND rowid<=?"
	args := []any{day.From, day.Until, snapshot}
	if m.snapshot != 0 {
		// Restrict repeated checks to newly appended rows, even on busy days.
		query = "SELECT rowid, event FROM calls NOT INDEXED WHERE rowid>? AND rowid<=? AND at>=? AND at<?"
		args = []any{m.snapshot, snapshot, day.From, day.Until}
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return previous, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var row int64
		var e insight.Event
		if err = rows.Scan(&row, &raw); err != nil {
			return previous, err
		}
		if err = json.Unmarshal(raw, &e); err != nil {
			return previous, err
		}
		if !outlet(&e) {
			continue
		}
		latest := m.Usage.Latest == "" || e.At > m.Usage.Last || (e.At == m.Usage.Last && row > m.latestRow)
		m.Usage.Observe(&e)
		if latest {
			m.latestRow = row
			m.Usage.Latest = e.ID
			m.LatestOutcome = e.Result()
		}
	}
	if err = rows.Err(); err != nil {
		return previous, err
	}
	m.snapshot = snapshot
	return m, nil
}
