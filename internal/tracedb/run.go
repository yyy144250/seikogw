package tracedb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/yyy144250/seikogw/pkg/apptrace"
)

// Insert handles a finished run atomically. The first statement takes the
// writer lock and checks the current credential in the same transaction.
// Identical retries succeed without re-pricing; conflicts preserve the original.
func (s *Store) Insert(ctx context.Context, key string, r apptrace.Run) (bool, error) {
	if err := r.Validate(time.Now()); err != nil {
		return false, err
	}
	if len(key) != 64 {
		return false, ErrDenied
	}
	auth := sha256.Sum256([]byte(key))
	canonical, err := json.Marshal(r)
	if err != nil {
		return false, err
	}
	digest := sha256.Sum256(canonical)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var scope, id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO runs(scope,trace,name,status,started,duration,dropped,digest)
 SELECT id,?,?,?,?,?,?,? FROM apps WHERE app=? AND env=? AND digest=?
 ON CONFLICT(scope,trace) DO NOTHING RETURNING scope,id`,
		r.TraceID, r.Name, r.Status, r.StartedAt, r.DurationMS, r.Dropped, digest[:], r.App, r.Environment, auth[:]).Scan(&scope, &id)
	if errors.Is(err, sql.ErrNoRows) {
		var old []byte
		err = tx.QueryRowContext(ctx, `SELECT r.digest FROM runs r JOIN apps a ON a.id=r.scope
 WHERE a.app=? AND a.env=? AND a.digest=? AND r.trace=?`, r.App, r.Environment, auth[:], r.TraceID).Scan(&old)
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrDenied
		}
		if err != nil {
			return false, err
		}
		if !bytes.Equal(old, digest[:]) {
			return false, ErrConflict
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for pos, sp := range r.Spans {
		if err = insertSpan(ctx, tx, scope, id, pos, sp); err != nil {
			return false, err
		}
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func insertSpan(ctx context.Context, tx *sql.Tx, scope, id int64, pos int, sp apptrace.Span) error {
	var in, out, cached, reason *int64
	var pin, pcache, pout, cost *float64
	if u := sp.Usage; u != nil {
		in, out, cached, reason = &u.Input, &u.Output, u.Cached, u.Reasoning
	}
	if sp.Kind == "model" {
		var p apptrace.Price
		err := tx.QueryRowContext(ctx, "SELECT pin,pcache,pout FROM prices WHERE scope=? AND provider=? AND model=?", scope, sp.Provider, sp.Model).Scan(&p.Input, &p.Cached, &p.Output)
		if err == nil {
			pin, pcache, pout, cost = &p.Input, &p.Cached, &p.Output, p.Estimate(sp.Usage)
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO spans(run,pos,scope,span,parent,kind,name,status,start,duration,provider,model,request,input,output,cached,reasoning,pin,pcache,pout,cost)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(scope,request) WHERE request <> '' DO NOTHING`,
		id, pos, scope, sp.ID, sp.ParentID, sp.Kind, sp.Name, sp.Status, sp.StartMS, sp.DurationMS, sp.Provider, sp.Model, sp.RequestID, in, out, cached, reason, pin, pcache, pout, cost)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrConflict
	}
	return nil
}

// Detail adds collector-owned price snapshots to the wire representation.
type Detail struct {
	apptrace.Run
	Steps []Step `json:"spans"`
}
type Step struct {
	apptrace.Span
	Price   *apptrace.Price `json:"price,omitempty"`
	CostUSD *float64        `json:"costUsd,omitempty"`
}

func (s *Store) Run(ctx context.Context, a apptrace.Scope, trace string) (Detail, error) {
	if !a.Valid() || !apptrace.ValidTraceID(trace) {
		return Detail{}, apptrace.ErrInvalid
	}
	d := Detail{Run: apptrace.Run{Version: apptrace.Version, Scope: a, TraceID: trace}, Steps: []Step{}}
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT r.id,r.name,r.status,started,duration,dropped FROM runs r
 JOIN apps a ON a.id=r.scope WHERE a.app=? AND a.env=? AND r.trace=?`, a.App, a.Environment, trace).Scan(&id, &d.Name, &d.Status, &d.StartedAt, &d.DurationMS, &d.Dropped)
	if err != nil {
		return Detail{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT span,parent,name,kind,status,start,duration,provider,model,request,input,output,cached,reasoning,pin,pcache,pout,cost
 FROM spans WHERE run=? ORDER BY pos`, id)
	if err != nil {
		return Detail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var sp Step
		var in, out, cached, reason *int64
		var pin, pcache, pout *float64
		if err = rows.Scan(&sp.ID, &sp.ParentID, &sp.Name, &sp.Kind, &sp.Status, &sp.StartMS, &sp.DurationMS, &sp.Provider, &sp.Model, &sp.RequestID,
			&in, &out, &cached, &reason, &pin, &pcache, &pout, &sp.CostUSD); err != nil {
			return Detail{}, err
		}
		if in != nil && out != nil {
			sp.Usage = &apptrace.Usage{Input: *in, Output: *out, Cached: cached, Reasoning: reason}
		}
		if pin != nil && pcache != nil && pout != nil {
			sp.Price = &apptrace.Price{Input: *pin, Cached: *pcache, Output: *pout}
		}
		d.Steps = append(d.Steps, sp)
		d.Spans = append(d.Spans, sp.Span)
	}
	return d, rows.Err()
}
