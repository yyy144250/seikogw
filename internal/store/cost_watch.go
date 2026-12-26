package store

import (
	"database/sql"
	"errors"
	"time"
)

// CostCheck re-reads the journal on demand. A target is optional and only
// names a JSON category. No measurements are copied into the marker.
type CostCheck struct {
	CutAt  int64
	Target string
	CostRecheck
}

const watchTargetColumn = `target TEXT NOT NULL DEFAULT ''
 CHECK(target IN ('','results','messages','tools','instructions','total'))`

const watchSchema = `CREATE TABLE IF NOT EXISTS cost_watches(
 sid TEXT PRIMARY KEY, snapshot INTEGER NOT NULL, cut_at INTEGER NOT NULL, ` + watchTargetColumn + `)`

// This optional table predates targets. Keep old clients able to open the
// database and insert their three fields, even after clearing a new mark.
func (s *Store) ensureWatchSchema() error {
	if _, err := s.db.Exec(watchSchema); err != nil {
		return err
	}
	const query = "SELECT EXISTS(SELECT 1 FROM pragma_table_info('cost_watches') WHERE name='target')"
	var exists bool
	if err := s.db.QueryRow(query).Scan(&exists); err != nil || exists {
		return err
	}
	if _, err := s.db.Exec("ALTER TABLE cost_watches ADD COLUMN " + watchTargetColumn); err != nil {
		// Another process may have added it since the schema read.
		if s.db.QueryRow(query).Scan(&exists) != nil || !exists {
			return err
		}
	}
	return nil
}

var errCostWatchChanged = errors.New("观察标记已经变化，请刷新后再试")

func (s *Store) StartCostCheck(key string, now time.Time) (CostCheck, error) {
	return s.startCostCheck(key, "", now)
}

func (s *Store) StartContextCheck(key, target string, now time.Time) (CostCheck, error) {
	switch target {
	case "results", "messages", "tools", "instructions", "total":
		return s.startCostCheck(key, target, now)
	default:
		return CostCheck{}, errors.New("请选择有效的上下文复查目标")
	}
}

func (s *Store) startCostCheck(key, target string, now time.Time) (CostCheck, error) {
	cutAt := now.UnixMilli()
	r, err := s.CostRecheck(key, 0, cutAt)
	if err != nil {
		return CostCheck{}, err
	}
	// Legacy partitions predate shell and patch result classification.
	// Keep the ordinary cost check usable for those requests.
	if target != "" && r.State == "waiting" && (r.Before.Context == nil || r.Before.LegacyContext) {
		r.State = "unavailable"
	}
	out := CostCheck{CutAt: cutAt, Target: target, CostRecheck: r}
	if r.State != "waiting" {
		return out, nil
	}
	if err = s.ensureWatchSchema(); err != nil {
		return CostCheck{}, err
	}
	// Two windows can start at once. Never replace a baseline on a stale click.
	res, err := s.db.Exec(`INSERT INTO cost_watches(sid,snapshot,cut_at,target)
 VALUES(?,?,?,?) ON CONFLICT(sid) DO NOTHING`, key, r.Snapshot, cutAt, target)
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
	if err := s.ensureWatchSchema(); err != nil {
		return nil, err
	}
	var snapshot, cutAt int64
	var target string
	err := s.db.QueryRow("SELECT snapshot,cut_at,target FROM cost_watches WHERE sid=?", key).Scan(&snapshot, &cutAt, &target)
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
	return &CostCheck{CutAt: cutAt, Target: target, CostRecheck: r}, nil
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
