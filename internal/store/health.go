package store

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// Compare adjacent rolling intervals using one read snapshot, independent of pagination.
func (s *Store) ProviderHealth(days int, now time.Time) (metering.HealthReport, error) {
	var empty metering.HealthReport
	if days != 1 && days != 7 && days != 30 {
		return empty, errors.New("请选择 1、7 或 30 天")
	}
	w := metering.HealthWindow{Until: now.UnixMilli(), From: now.Add(-time.Duration(days) * 24 * time.Hour).UnixMilli()}
	snapshot, err := s.ActivitySnapshot()
	if err != nil {
		return empty, err
	}
	rows, err := s.db.Query("SELECT event FROM calls WHERE at>=? AND at<? AND rowid<=? ORDER BY at DESC,rowid DESC", 2*w.From-w.Until, w.Until, snapshot)
	if err != nil {
		return empty, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return empty, err
		}
		var e insight.Event
		if err := json.Unmarshal(raw, &e); err != nil {
			return empty, err
		}
		w.Add(e)
	}
	if err := rows.Err(); err != nil {
		return empty, err
	}
	r := w.Report()
	r.Snapshot = snapshot
	return r, nil
}
