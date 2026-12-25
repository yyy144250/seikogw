package store

import (
	"encoding/json"
	"errors"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"strings"
)

type Scope struct {
	From, Until                                              int64
	Project, Client, Model, Account, Provider, Kind, Outcome string
	Offset                                                   int
}

// walk reads a consistent time window newest first. The caller only publishes
// aggregates and bounded evidence. No conversation or credential data is read.
func (s *Store) walk(q Scope, visit func(*insight.Event)) error {
	return s.walkAt(q, 1<<62, visit)
}

func (s *Store) walkAt(q Scope, snapshot int64, visit func(*insight.Event)) error {
	return s.walkPeriods(q, snapshot, 0, 0, visit)
}

// Read two disjoint intervals in one SQLite snapshot without decoding the gap.
func (s *Store) walkPeriods(q Scope, snapshot, previous, until int64, visit func(*insight.Event)) error {
	if q.From < 0 || q.Until <= q.From || q.Offset < 0 {
		return errors.New("请选择有效时间范围")
	}
	where := "c.at>=? AND c.at<?"
	args := []any{q.From, q.Until}
	if until > previous {
		where = "(" + where + " OR (c.at>=? AND c.at<?))"
		args = append(args, previous, until)
	}
	args = append(args, snapshot)
	rows, err := s.db.Query("SELECT c.event,"+projectFields+" FROM calls c "+projectJoin+" WHERE "+where+" AND c.rowid<=? ORDER BY c.at DESC,c.rowid DESC", args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var project, revision, id, source string
		if err := rows.Scan(&raw, &project, &revision, &id, &source); err != nil {
			return err
		}
		var e insight.Event
		if err := json.Unmarshal(raw, &e); err != nil {
			return err
		}
		if !outlet(&e) {
			continue
		}
		e.Project, e.Revision, e.ProjectID, e.ProjectSource = project, revision, id, source
		e.Session = insight.SessionKey(&e)
		e.Outcome = e.Result()
		visit(&e)
	}
	return rows.Err()
}

func (s *Store) Portfolio(q Scope) (metering.Portfolio, error) {
	if q.From < 0 || q.Until <= q.From || q.Until-q.From > 20*366*86400000 {
		return metering.Portfolio{}, errors.New("时间范围须在二十年以内")
	}
	b := metering.NewPortfolio(q.From, q.Until, q.Project)
	err := s.walk(q, b.Add)
	return b.Report(), err
}

func outlet(e *insight.Event) bool {
	return !e.RelayOnly && e.Path != "local" && !strings.HasSuffix(e.Model, "/test/0/0/seiko-check")
}
func (s *Store) Drivers(q Scope, before, until int64) (metering.DriverReport, error) {
	var d metering.Drivers
	if before < 0 || until <= before || until > q.From || q.Until <= q.From {
		return d.Report(), errors.New("对照期应在当前周期之前")
	}
	start := q.From
	err := s.walkPeriods(q, 1<<62, before, until, func(e *insight.Event) {
		if q.Project != "" && metering.ProjectKey(e) != q.Project {
			return
		}
		d.Add(e, e.At >= start)
	})
	return d.Report(), err
}
func (s *Store) Variants(q Scope, left, right string) (metering.VariantReport, error) {
	var v metering.Variants
	err := s.walk(q, func(e *insight.Event) {
		if q.Project == "" || metering.ProjectKey(e) == q.Project {
			v.Add(e)
		}
	})
	return v.Report(left, right), err
}
