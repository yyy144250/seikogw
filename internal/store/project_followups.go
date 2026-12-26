package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

type ProjectFollowups struct {
	Rows      []ProjectFollowup
	Truncated bool
}

type ProjectFollowup struct {
	CostWatch
	State                 string // waiting, changed, no_drop, sustained, rebounded
	Limited               bool
	Before, After, Recent FollowupWindow
}

type FollowupWindow struct {
	Samples   int
	MeanBytes float64
	LastAt    int64
}

const (
	followupRows    = 5
	followupWatches = 30
	followupCalls   = 2000
)

// ProjectFollowups uses one current journal watermark and one transaction
// for the marks, names and live project links. No chart period applies.
func (s *Store) ProjectFollowups(id string) (ProjectFollowups, error) {
	out := ProjectFollowups{Rows: []ProjectFollowup{}}
	if !projectID.MatchString(id) {
		return out, errors.New("请重新选择项目")
	}
	// An absent or pre-target table cannot contain context observations.
	var ready bool
	if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('cost_watches') WHERE name='target')").Scan(&ready); err != nil || !ready {
		return out, err
	}
	latest, err := s.indexSessions(0)
	if err != nil {
		return out, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return out, err
	}
	defer tx.Rollback()

	// Use the first explicit anchor as an inexpensive candidate filter.
	// It cannot prove ownership of parent-linked or manually bound calls.
	rows, err := tx.Query(`SELECT w.sid,coalesce(n.name,''),w.cut_at,w.target,w.snapshot
 FROM cost_watches w CROSS JOIN session_index i ON i.seq=(
 SELECT seq FROM session_index WHERE sid=w.sid AND seq<=? ORDER BY seq LIMIT 1)
 `+sessionProject+`
 LEFT JOIN session_names n ON n.sid=w.sid
 WHERE w.target<>'' AND substr(p.project,-15)=' / '||?
 ORDER BY w.cut_at DESC,w.sid LIMIT ?`, latest, id, followupWatches+1)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	type marker struct {
		CostWatch
		snapshot int64
	}
	var marks []marker
	for rows.Next() {
		var m marker
		if err = rows.Scan(&m.Key, &m.Name, &m.CutAt, &m.Target, &m.snapshot); err != nil {
			return out, err
		}
		marks = append(marks, m)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	for i, m := range marks {
		if i == followupWatches || len(out.Rows) == followupRows {
			out.Truncated = true
			break
		}
		if m.snapshot <= 0 || m.snapshot > latest || m.CutAt <= 0 {
			continue
		}
		args := []any{sql.Named("base", m.snapshot), sql.Named("snapshot", latest), sql.Named("sid", m.Key)}
		var count int
		var owned bool
		err = tx.QueryRow(followupOwnership, append(args, sql.Named("project", id), sql.Named("cap", followupCalls+1))...).Scan(&count, &owned)
		if err != nil {
			return out, err
		}
		if count > followupCalls {
			out.Truncated = true
			continue
		}
		if !owned {
			continue
		}
		calls, err := tx.Query(costRecheckRows, args...)
		if err != nil {
			return out, err
		}
		var samples followupSamples
		check, err := readCostRecheck(calls, CostRecheck{Snapshot: m.snapshot, Latest: latest, State: "unavailable"}, m.CutAt, samples.observe)
		if err != nil {
			return out, err
		}
		out.Rows = append(out.Rows, samples.report(m.CostWatch, check))
	}
	return out, nil
}

// Bound both membership walks before computing overlaps. Even an old
// member lost to a duplicate parent must belong to the selected project.
// Never compare a truncated prefix of a large session.
var followupOwnership = `WITH history AS (
 SELECT seq FROM (` + strings.ReplaceAll(sessionMembers, ":snapshot", ":base") + ` SELECT seq FROM members LIMIT :cap)
 UNION
 SELECT seq FROM (` + sessionMembers + ` SELECT seq FROM members LIMIT :cap)
)
SELECT count(*),count(*)>0 AND count(*)=count(*) FILTER (WHERE p.project_id=:project)
FROM history h LEFT JOIN calls c ON c.rowid=h.seq ` + projectJoin

type followupSamples struct {
	before, after, recent []*insight.Event
	nextDay               int64
}

func (f *followupSamples) observe(before bool, e *insight.Event) {
	switch {
	case before:
		if len(f.before) < 3 {
			f.before = append(f.before, e)
		}
	case len(f.after) < 3:
		f.after = append(f.after, e)
		if len(f.after) == 3 {
			t := time.UnixMilli(e.At)
			f.nextDay = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location()).UnixMilli()
		}
	case e.At >= f.nextDay:
		if len(f.recent) == 3 {
			copy(f.recent, f.recent[1:])
			f.recent = f.recent[:2]
		}
		f.recent = append(f.recent, e)
	}
}

func (f *followupSamples) report(w CostWatch, check CostRecheck) ProjectFollowup {
	r := ProjectFollowup{CostWatch: w, Limited: check.Limited, State: "changed"}
	if check.State == "changed" || check.Before.Context == nil || check.Before.LegacyContext {
		return r
	}
	r.Before = followupWindow(w.Target, f.before)
	r.After = followupWindow(w.Target, f.after)
	r.Recent = followupWindow(w.Target, f.recent)
	switch {
	case r.Before.Samples < 3 || r.After.Samples < 3 || r.Recent.Samples < 3:
		r.State = "waiting"
	case r.After.MeanBytes >= r.Before.MeanBytes:
		r.State = "no_drop"
	case r.Recent.MeanBytes < r.Before.MeanBytes:
		r.State = "sustained"
	default:
		r.State = "rebounded"
	}
	return r
}

func followupWindow(target string, events []*insight.Event) FollowupWindow {
	var w FollowupWindow
	var total int
	for _, e := range events {
		w.LastAt = max(w.LastAt, e.At)
		switch target {
		case "instructions":
			total += e.Inbound.Instructions
		case "tools":
			total += e.Inbound.Tools
		case "messages":
			total += e.Inbound.Messages
		case "results":
			total += e.Inbound.Results
		case "total":
			total += e.Inbound.Total
		default:
			return FollowupWindow{}
		}
	}
	w.Samples = len(events)
	if w.Samples > 0 {
		w.MeanBytes = float64(total) / float64(w.Samples)
	}
	return w
}
