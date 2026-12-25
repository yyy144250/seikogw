package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// ActivityQuery filters persisted gateway events. Until is exclusive.
// Empty Client means all clients unless Shared requests unassigned traffic.
type ActivityQuery struct {
	SessionGroup                                 *SessionMatch
	Purpose, Model, Account, Provider            string
	WithPurposes                                 bool
	Target, Session, Launcher, Line              string
	Outlet                                       bool
	ID, Task, Client, Project, Revision, Outcome string
	ProjectID                                    string
	Unassigned                                   bool
	Shared                                       bool
	From, Until, Snapshot                        int64
	Offset, Limit                                int
}

func Today(now time.Time) ActivityQuery {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return ActivityQuery{From: start.UnixMilli(), Until: start.AddDate(0, 0, 1).UnixMilli()}
}

type ActivityPage struct {
	Purposes                                                                              map[string]*PurposeUsage `json:",omitempty"`
	Choices                                                                               map[string][]string      `json:",omitempty"`
	Rows                                                                                  []insight.Event
	Snapshot                                                                              int64
	Count, Successful, Failures, Relayed, Attempts, Fallbacks, OtherRetries, Unclassified int
	Totals                                                                                metering.Totals
	Canceled, Unconfirmed                                                                 int
	HighestID                                                                             string
	HighestCost                                                                           float64
}

func (s *Store) Recent(limit int, snapshot int64) ([]insight.Event, error) {
	rows, err := s.rangeRows(limit, 0, 1<<62, snapshot, 0)
	insight.Diagnose(rows)
	return rows, err
}

func (s *Store) ActivitySnapshot() (int64, error) {
	return s.activitySnapshot(context.Background())
}
func (s *Store) activitySnapshot(ctx context.Context) (int64, error) {
	var n int64
	err := s.db.QueryRowContext(ctx, "SELECT coalesce(max(rowid),0) FROM calls").Scan(&n)
	return n, err
}

// Activity streams the filtered set once. Only the requested page crosses the bridge.
func (s *Store) Activity(q ActivityQuery) (ActivityPage, error) {
	return s.activity(q, 100, nil)
}

// Usage retains its legacy page size but shares the same billing and relay rules.
func (s *Store) activity(q ActivityQuery, maxPage int, density *metering.DensityWindow) (ActivityPage, error) {
	return s.activityContext(context.Background(), q, maxPage, density)
}

// ActivityContext propagates the reader's lifetime into snapshot and row queries.
func (s *Store) ActivityContext(ctx context.Context, q ActivityQuery) (ActivityPage, error) {
	return s.activityContext(ctx, q, 100, nil)
}

func (s *Store) activityContext(ctx context.Context, q ActivityQuery, maxPage int, density *metering.DensityWindow) (ActivityPage, error) {
	var p ActivityPage
	if q.SessionGroup != nil && (q.Session == "" || q.Snapshot <= 0 || !q.SessionGroup.valid()) {
		return p, errors.New("请重新选择会话分组")
	}
	if (q.ProjectID != "" && !projectID.MatchString(q.ProjectID)) || (q.Unassigned && (q.ProjectID != "" || q.Project != "")) {
		return p, errors.New("无效的项目筛选")
	}
	if q.Limit == 0 {
		q.Limit = 30
	}
	if q.Limit < 1 || q.Limit > maxPage || q.Offset < 0 || q.Snapshot < 0 || q.From < 0 || q.Until < 0 || q.Until > 0 && q.Until <= q.From || q.Shared && q.Client != "" || q.Outcome != "" && q.Outcome != "success" && q.Outcome != "failure" && q.Outcome != "canceled" && q.Outcome != "unknown" {
		return p, errors.New("无效的活动查询")
	}
	p.Snapshot = q.Snapshot
	if p.Snapshot == 0 {
		var err error
		p.Snapshot, err = s.activitySnapshot(ctx)
		if err != nil {
			return p, err
		}
	}
	var prefix string
	source := " FROM calls c "
	var args []any
	if q.Session != "" {
		if _, err := s.indexSessions(p.Snapshot); err != nil {
			return p, err
		}
		prefix = sessionMembers
		// Force the scoped member set to drive rowid lookups. A normal join
		// can select by_time and walk every unrelated request just to sort.
		source = " FROM members m CROSS JOIN calls c ON m.seq=c.rowid "
		args = append(args, sql.Named("snapshot", p.Snapshot), sql.Named("sid", q.Session))
	}
	sql := prefix + "SELECT c.event," + projectFields + source + projectJoin + " WHERE c.rowid<=?"
	args = append(args, p.Snapshot)
	add := func(condition string, value any) { sql += " AND " + condition + "?"; args = append(args, value) }
	if q.From > 0 {
		add("c.at>=", q.From)
	}
	if q.Until > 0 {
		add("c.at<", q.Until)
	}
	if q.ID != "" {
		add("c.id=", q.ID)
	}
	if q.Task != "" {
		add("json_extract(c.event,'$.Task.ID')=", q.Task)
	}
	if q.Client != "" || q.Shared {
		add("coalesce(json_extract(c.event,'$.Client'),'')=", q.Client)
	}
	if q.Project != "" {
		add("p.project=", q.Project)
	}
	if q.ProjectID != "" {
		add("p.project_id=", q.ProjectID)
	}
	if q.Unassigned {
		sql += " AND coalesce(p.project_id,'')=''"
	}
	if q.Revision != "" {
		add("p.revision=", q.Revision)
	}
	rows, err := s.db.QueryContext(ctx, sql+" ORDER BY c.at DESC,c.rowid DESC", args...)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	p.Rows = []insight.Event{}
	var breakdown purposeBreakdown
	for rows.Next() {
		var raw []byte
		var project, revision, id, source string
		if err = rows.Scan(&raw, &project, &revision, &id, &source); err != nil {
			return p, err
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return p, err
		}
		if q.SessionGroup != nil && !q.SessionGroup.matches(&e) {
			continue
		}
		if q.Outlet && !outlet(&e) || q.Target != "" && metering.Target(&e) != q.Target || q.Line != "" && metering.LineKey(&e) != q.Line || q.Launcher != "" && q.Launcher != e.LauncherRevision {
			continue
		}
		e.Outcome = e.Result()
		if q.Outcome != "" && e.Outcome != q.Outcome {
			continue
		}
		e.Project, e.Revision, e.ProjectID, e.ProjectSource = project, revision, id, source
		if !breakdown.match(q, &e) {
			continue
		}
		visible := p.Count >= q.Offset && len(p.Rows) < q.Limit
		if density != nil && p.Count >= q.Offset {
			density.Observe(&e, visible)
		}
		if visible {
			if q.Session != "" {
				e.Session = q.Session
			} else {
				e.Session = insight.SessionKey(&e)
			}
			e.Problem = e.Explain()
			p.Rows = append(p.Rows, e)
		}
		p.Count++
		switch e.Outcome {
		case "success":
			p.Successful++
		case "failure":
			p.Failures++
		case "canceled":
			p.Canceled++
		default:
			p.Unconfirmed++
		}
		if e.RelayOnly {
			p.Relayed++
		}
		p.Attempts += e.Attempts
		if e.Wire != nil && !e.Wire.Truncated && len(e.Wire.Attempts) == e.Attempts {
			for i, a := range e.Wire.Attempts {
				if i > 0 {
					if a.Fallback {
						p.Fallbacks++
					} else {
						p.OtherRetries++
					}
				}
			}
		} else {
			p.Unclassified += max(0, e.Attempts-1)
		}
		old := p.Totals.Priced
		p.Totals.Add(e)
		if p.Totals.Priced > old && (p.HighestID == "" || e.Cost > p.HighestCost) {
			p.HighestID, p.HighestCost = e.ID, e.Cost
		}
	}
	p.Purposes, p.Choices = breakdown.report()
	if err = rows.Err(); err != nil {
		return p, err
	}
	if err = s.resolveSessionParents(p.Rows, p.Snapshot); err != nil {
		return p, err
	}
	insight.Diagnose(p.Rows)
	return p, nil
}
