package tracedb

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/yyy144250/seikogw/pkg/apptrace"
)

const PageSize = 20
const groupLimit = 256

type Query struct {
	apptrace.Scope
	Days     int    `json:"days"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Offset   int    `json:"offset"`
	Snapshot int64  `json:"snapshot"`
	To       int64  `json:"to"`
}
type Totals struct {
	Calls      int64   `json:"calls"`
	Metered    int64   `json:"metered"`
	Priced     int64   `json:"priced"`
	Input      int64   `json:"input"`
	Output     int64   `json:"output"`
	CostUSD    float64 `json:"costUsd"`
	DurationMS int64   `json:"durationMs"`
}
type Stats struct {
	Totals
	Runs             int64    `json:"runs"`
	OK               int64    `json:"ok"`
	Error            int64    `json:"error"`
	Canceled         int64    `json:"canceled"`
	Unknown          int64    `json:"unknown"`
	Dropped          int64    `json:"dropped"`
	ModelErrors      int64    `json:"modelErrors"`
	Cached           int64    `json:"cached"`
	Reasoning        int64    `json:"reasoning"`
	CacheReports     int64    `json:"cacheReports"`
	ReasoningReports int64    `json:"reasoningReports"`
	PerSuccessUSD    *float64 `json:"perSuccessUsd,omitempty"`
}
type Breakdown struct {
	Totals
	Name     string `json:"name"`
	Provider string `json:"provider,omitempty"`
	Kind     string `json:"kind,omitempty"`
	Errors   int64  `json:"errors"`
}
type Row struct {
	Totals
	TraceID   string `json:"traceId"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Dropped   int64  `json:"dropped"`
	StartedAt int64  `json:"startedAt"`
}
type Report struct {
	Scope    apptrace.Scope `json:"scope"`
	Snapshot int64          `json:"snapshot"`
	From     int64          `json:"from"`
	To       int64          `json:"to"`
	Names    []string       `json:"names"`
	Stats    Stats          `json:"stats"`
	Rows     []Row          `json:"rows"`
	Models   []Breakdown    `json:"models"`
	Steps    []Breakdown    `json:"steps"`
	Stages   []Breakdown    `json:"stages"` // One direct parent per model call, never rolled up twice.
	Limited  bool           `json:"limited"`
}

// Report fixes both insertion order and wall-clock boundaries. New runs can
// arrive late with an old timestamp. Keying pagination by time alone loses rows.
func (s *Store) Report(ctx context.Context, q Query) (Report, error) {
	now := time.Now().UnixMilli()
	if !q.Scope.Valid() || (q.Days != 1 && q.Days != 7 && q.Days != 30) ||
		q.Status != "" && !apptrace.ValidStatus(q.Status) || q.Name != "" && !apptrace.ValidName(q.Name) ||
		q.Offset < 0 || q.Offset%PageSize != 0 || q.Snapshot < 0 || q.To < 0 || q.To > now ||
		(q.To == 0) != (q.Snapshot == 0) || q.Offset > 0 && q.Snapshot == 0 {
		return Report{}, apptrace.ErrInvalid
	}
	var scope, latest int64
	err := s.db.QueryRowContext(ctx, `SELECT a.id,coalesce((SELECT max(id) FROM runs WHERE scope=a.id),0)
 FROM apps a WHERE app=? AND env=?`, q.App, q.Environment).Scan(&scope, &latest)
	if errors.Is(err, sql.ErrNoRows) {
		return Report{}, ErrScope
	}
	if err != nil {
		return Report{}, err
	}
	if q.Snapshot > latest {
		return Report{}, apptrace.ErrInvalid
	}
	if q.Snapshot == 0 {
		q.Snapshot = latest
		q.To = now
	}
	rep := Report{Scope: q.Scope, Snapshot: q.Snapshot, To: q.To, From: q.To - int64(q.Days)*86400000, Names: []string{}, Rows: []Row{}}
	// Runs are immutable. Always restrict by app and time before joining. Avoid
	// decoding full run JSON or loading credentials and request IDs into reports.
	const cohort = " FROM runs r WHERE r.scope=? AND r.started BETWEEN ? AND ? AND r.id<=?"
	args := []any{scope, rep.From, rep.To, q.Snapshot}
	names, err := s.db.QueryContext(ctx, "SELECT DISTINCT r.name"+cohort+" ORDER BY r.name LIMIT ?", append(args, groupLimit+1)...)
	if err != nil {
		return Report{}, err
	}
	defer names.Close()
	for names.Next() {
		var name string
		if err = names.Scan(&name); err != nil {
			return Report{}, err
		}
		if len(rep.Names) == groupLimit {
			rep.Limited = true
		} else {
			rep.Names = append(rep.Names, name)
		}
	}
	if err = names.Err(); err != nil {
		return Report{}, err
	}
	query := "SELECT r.id,r.trace,r.name,r.status,r.started,r.duration,r.dropped" + cohort
	if q.Name != "" {
		query += " AND r.name=?"
		args = append(args, q.Name)
	}
	if q.Status != "" {
		query += " AND r.status=?"
		args = append(args, q.Status)
	}
	rows, err := s.db.QueryContext(ctx, `WITH selected AS (`+query+`)
 SELECT r.trace,r.name,r.status,r.started,r.duration,r.dropped,
 coalesce(s.span,''),coalesce(s.parent,''),coalesce(s.kind,''),coalesce(s.name,''),coalesce(s.status,''),
 coalesce(s.provider,''),coalesce(s.model,''),coalesce(s.duration,0),s.input,s.output,s.cached,s.reasoning,s.cost
 FROM selected r LEFT JOIN spans s ON s.run=r.id ORDER BY r.started DESC,r.id DESC,s.pos`, args...)
	if err != nil {
		return Report{}, err
	}
	defer rows.Close()
	err = rep.collect(rows, int64(q.Offset))
	if err != nil {
		return Report{}, err
	}
	return rep, nil
}

type sample struct {
	id, parent, kind, name, status, provider, model string
	ms                                              int64
	input, output, cached, reasoning                sql.NullInt64
	cost                                            sql.NullFloat64
}

func (t *Totals) add(s sample) {
	t.Calls++
	if s.input.Valid {
		t.Metered++
		t.Input += s.input.Int64
		t.Output += s.output.Int64
	}
	if s.cost.Valid {
		t.Priced++
		t.CostUSD += s.cost.Float64
	}
}

type groups map[[2]string]*Breakdown

func (g groups) add(name, kind, provider string, s sample, rep *Report) {
	key := [2]string{name, kind + provider}
	row := g[key]
	if row == nil {
		if len(g) >= groupLimit {
			rep.Limited = true
			return
		}
		row = &Breakdown{Name: name, Kind: kind, Provider: provider}
		g[key] = row
	}
	row.add(s)
	row.DurationMS += s.ms
	if s.status == "error" {
		row.Errors++
	}
}
func (g groups) list() []Breakdown {
	list := make([]Breakdown, 0, len(g))
	for _, v := range g {
		list = append(list, *v)
	}
	slices.SortFunc(list, func(a, b Breakdown) int {
		if a.CostUSD > b.CostUSD {
			return -1
		}
		if a.CostUSD < b.CostUSD {
			return 1
		}
		if a.Name != b.Name {
			return strings.Compare(a.Name, b.Name)
		}
		return strings.Compare(a.Kind+a.Provider, b.Kind+b.Provider)
	})
	return list
}

// collect holds one bounded run at a time, even when a child precedes its
// parent. A parent step's duration can overlap a child's. Only the run's own
// wall clock belongs in the business average.
func (r *Report) collect(rows *sql.Rows, offset int64) error {
	stats := &r.Stats
	steps, models, stages := groups{}, groups{}, groups{}
	var current Row
	var spans []sample
	parents := map[string]int{}
	finish := func() {
		if current.TraceID == "" {
			return
		}
		stats.DurationMS += current.DurationMS
		stats.Dropped += current.Dropped
		switch current.Status {
		case "ok":
			stats.OK++
		case "error":
			stats.Error++
		case "canceled":
			stats.Canceled++
		default:
			stats.Unknown++
		}
		for _, s := range spans {
			steps.add(s.name, s.kind, "", s, r)
			if s.kind != "model" {
				continue
			}
			stats.add(s)
			current.add(s)
			if s.status == "error" {
				stats.ModelErrors++
			}
			if s.cached.Valid {
				stats.CacheReports++
				stats.Cached += s.cached.Int64
			}
			if s.reasoning.Valid {
				stats.ReasoningReports++
				stats.Reasoning += s.reasoning.Int64
			}
			models.add(s.model, "", s.provider, s, r)
			parent := s
			if i, ok := parents[s.parent]; ok {
				parent = spans[i]
			}
			stages.add(parent.name, parent.kind, "", s, r)
		}
		if stats.Runs >= offset && len(r.Rows) < PageSize {
			r.Rows = append(r.Rows, current)
		}
		stats.Runs++
		spans = spans[:0]
		clear(parents)
	}
	for rows.Next() {
		var rec Row
		var s sample
		err := rows.Scan(&rec.TraceID, &rec.Name, &rec.Status, &rec.StartedAt, &rec.DurationMS, &rec.Dropped,
			&s.id, &s.parent, &s.kind, &s.name, &s.status, &s.provider, &s.model, &s.ms, &s.input, &s.output, &s.cached, &s.reasoning, &s.cost)
		if err != nil {
			return err
		}
		if current.TraceID != rec.TraceID {
			finish()
			current = rec
		}
		if s.id != "" {
			parents[s.id] = len(spans)
			spans = append(spans, s)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	finish()
	if stats.OK > 0 && stats.Calls > 0 && stats.Calls == stats.Priced && stats.Dropped == 0 && stats.Unknown == 0 {
		avg := stats.CostUSD / float64(stats.OK)
		stats.PerSuccessUSD = &avg
	}
	r.Models, r.Steps, r.Stages = models.list(), steps.list(), stages.list()
	return nil
}
