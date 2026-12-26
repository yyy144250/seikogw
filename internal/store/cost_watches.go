package store

// CostWatch is a shortcut, not a comparison. Opening the overview does not
// re-scan any sessions. The name is a live, local display label only.
type CostWatch struct {
	Key, Name, Target string
	CutAt             int64
}

func (s *Store) CostWatches() ([]CostWatch, error) {
	var ready bool
	if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='cost_watches') AND EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='session_names')").Scan(&ready); err != nil || !ready {
		return nil, err
	}
	if err := s.ensureWatchSchema(); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT w.sid,coalesce(n.name,''),w.cut_at,w.target
 FROM cost_watches w LEFT JOIN session_names n ON w.sid=n.sid
 ORDER BY w.cut_at DESC,w.sid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CostWatch
	for rows.Next() {
		var w CostWatch
		if err = rows.Scan(&w.Key, &w.Name, &w.CutAt, &w.Target); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
