package store

import (
	"database/sql"
	"encoding/json"

	"github.com/yyy144250/seikogw/internal/insight"
)

// RequestContext uses one fixed journal watermark across the time window,
// session links and the independent, stricter follow-up check.
func (s *Store) RequestContext(e *insight.Event, snapshot int64) (insight.RequestContext, error) {
	var c insight.RequestContext
	span := insight.BurstWindow.Milliseconds()
	err := s.walkAt(Scope{From: max(0, e.At-span), Until: e.At + span + 1}, snapshot, func(item *insight.Event) { c.Observe(e, item) })
	if err != nil {
		return c, err
	}
	if e.CanCompare() && e.Result() != "success" && e.Result() != "canceled" {
		follow, err := s.followAt(e.ID, snapshot)
		if err != nil {
			return c, err
		}
		c.FollowState, c.Later = follow.State, follow.Later
	}
	err = s.sessionNeighbors(e, snapshot, &c)
	return c, err
}

func (s *Store) sessionNeighbors(e *insight.Event, snapshot int64, c *insight.RequestContext) error {
	if e.Session == "" && e.Parent == "" {
		return nil
	}
	if _, err := s.indexSessions(snapshot); err != nil {
		return err
	}
	key := insight.SessionKey(e)
	if key == "" {
		err := s.sessionKeys([]string{e.ID}, snapshot, func(_, k string) { key = k })
		if err != nil || key == "" {
			return err
		}
	}
	c.HasSession = true
	p, err := s.progressAt(e, key, snapshot)
	if err != nil {
		return err
	}
	c.Progress = p
	// Nearest starts in this session, not necessarily independent turns.
	rows, err := s.db.Query(sessionMembers+`
 , neighbors AS (
 SELECT m.seq, row_number() OVER (PARTITION BY i.at<:at ORDER BY abs(i.at-:at),m.seq DESC) AS n
 FROM members m JOIN session_index i ON i.seq=m.seq WHERE i.at<>:at
 )
 SELECT c.event FROM neighbors n JOIN calls c ON c.rowid=n.seq WHERE n.n=1`,
		sql.Named("sid", key), sql.Named("snapshot", snapshot), sql.Named("at", e.At))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err = rows.Scan(&raw); err != nil {
			return err
		}
		var item insight.Event
		if err = json.Unmarshal(raw, &item); err != nil {
			return err
		}
		item.Session = key
		item.Problem = item.Explain()
		item.Outcome = item.Result()
		if item.At < e.At {
			c.Before = &item
		} else {
			c.After = &item
		}
	}
	return rows.Err()
}
