package store

import (
	"database/sql"
	"errors"
	"time"
)

// CostCheck re-reads the journal on demand. Only the local scoped session
// key, append watermark and time boundary are persisted.
type CostCheck struct {
	CutAt int64
	CostRecheck
}

const watchSchema = `CREATE TABLE IF NOT EXISTS cost_watches(
 sid TEXT PRIMARY KEY, snapshot INTEGER NOT NULL, cut_at INTEGER NOT NULL)`

var errCostWatchChanged = errors.New("观察标记已经变化，请刷新后再试")

func (s *Store) StartCostCheck(key string, now time.Time) (CostCheck, error) {
	cutAt := now.UnixMilli()
	r, err := s.CostRecheck(key, 0, cutAt)
	if err != nil {
		return CostCheck{}, err
	}
	out := CostCheck{CutAt: cutAt, CostRecheck: r}
	if r.State != "waiting" {
		return out, nil
	}
	if _, err = s.db.Exec(watchSchema); err != nil {
		return CostCheck{}, err
	}
	// Two windows can start at once. Never replace a baseline on a stale click.
	res, err := s.db.Exec("INSERT INTO cost_watches(sid,snapshot,cut_at) VALUES(?,?,?) ON CONFLICT(sid) DO NOTHING", key, r.Snapshot, cutAt)
	if err != nil {
		return CostCheck{}, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return CostCheck{}, err
	} else if n != 1 {
		return CostCheck{}, errCostWatchChanged
	}
	return out, nil
}

func (s *Store) CostCheck(key string) (*CostCheck, error) {
	if _, err := s.db.Exec(watchSchema); err != nil {
		return nil, err
	}
	var snapshot, cutAt int64
	err := s.db.QueryRow("SELECT snapshot,cut_at FROM cost_watches WHERE sid=?", key).Scan(&snapshot, &cutAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r, err := s.CostRecheck(key, snapshot, cutAt)
	if err != nil {
		return nil, err
	}
	return &CostCheck{CutAt: cutAt, CostRecheck: r}, nil
}

func (s *Store) ClearCostCheck(key string, cutAt int64) error {
	if _, err := s.db.Exec(watchSchema); err != nil {
		return err
	}
	res, err := s.db.Exec("DELETE FROM cost_watches WHERE sid=? AND cut_at=?", key, cutAt)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errCostWatchChanged
	}
	return nil
}
