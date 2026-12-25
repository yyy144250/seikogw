package store

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Evidence returns a small, ordered subset of an already selected snapshot.
// The calls primary key avoids rebuilding the session index for every example.
func (s *Store) Evidence(ids []string, snapshot int64) ([]insight.Event, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	invalid := errors.New("请求证据已不可用")
	if len(ids) > 16 || snapshot <= 0 {
		return nil, invalid
	}
	args := []any{snapshot}
	for _, id := range ids {
		if id == "" {
			return nil, invalid
		}
		args = append(args, id)
	}
	rows, err := s.db.Query("SELECT id,event FROM calls WHERE rowid<=? AND id IN (?"+strings.Repeat(",?", len(ids)-1)+")", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	found := map[string]insight.Event{}
	for rows.Next() {
		var id string
		var raw []byte
		if err = rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var e insight.Event
		if json.Unmarshal(raw, &e) != nil || e.ID != id || e.RelayOnly || e.Path == "local" {
			return nil, invalid
		}
		found[id] = e
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(found) != len(ids) {
		return nil, invalid
	}
	out := make([]insight.Event, 0, len(ids))
	for _, id := range ids {
		out = append(out, found[id])
	}
	return out, nil
}
