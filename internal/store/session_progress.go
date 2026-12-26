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
	return s.SessionProgressThrough(id, snapshot, 1<<63-1)
}

// SessionProgressThrough also pins the clock cutoff of a report.
func (s *Store) SessionProgressThrough(id string, snapshot, through int64) (SessionProgress, error) {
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
	out.Activity, err = s.progressThrough(&anchors[0], out.Session, snap, through)
	return out, err
}

func (s *Store) progressAt(base *insight.Event, key string, snap int64) (insight.Progress, error) {
	return s.progressThrough(base, key, snap, 1<<63-1)
}

func (s *Store) progressThrough(base *insight.Event, key string, snap, through int64) (insight.Progress, error) {
	var p insight.Progress
	rows, err := s.db.Query(sessionMembers+`
 SELECT c.event FROM members m CROSS JOIN calls c ON c.rowid=m.seq
 WHERE c.at>=:start AND c.at<=:through ORDER BY c.at,c.rowid`, sql.Named("sid", key), sql.Named("snapshot", snap), sql.Named("start", base.At), sql.Named("through", through))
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
