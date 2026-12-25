package store

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/yyy144250/seikogw/internal/insight"
)

type SessionProgress struct {
	Request, Session string
	Snapshot         int64
	Activity         insight.Progress
}

// SessionProgress starts with an exact journal row. The caller cannot
// supply its time, duration, scope, or session key.
func (s *Store) SessionProgress(id string, snapshot int64) (SessionProgress, error) {
	var out SessionProgress
	if id == "" {
		return out, errors.New("请选择一条本机请求")
	}
	snap, err := s.indexSessions(snapshot)
	if err != nil {
		return out, err
	}
	anchors, err := s.Evidence([]string{id}, snap)
	if err != nil {
		return out, err
	}
	out.Request, out.Snapshot = id, snap
	err = s.sessionKeys([]string{id}, snap, func(_, k string) { out.Session = k })
	if err != nil || out.Session == "" {
		return out, err
	}
	out.Activity, err = s.progressAt(&anchors[0], out.Session, snap)
	return out, err
}

func (s *Store) progressAt(base *insight.Event, key string, snap int64) (insight.Progress, error) {
	var p insight.Progress
	rows, err := s.db.Query(sessionMembers+`
 SELECT c.event FROM members m CROSS JOIN calls c ON c.rowid=m.seq
 WHERE c.at>=:start ORDER BY c.at,c.rowid`, sql.Named("sid", key), sql.Named("snapshot", snap), sql.Named("start", base.At))
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return p, err
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return p, err
		}
		p.Observe(base, &e)
	}
	return p, rows.Err()
}
