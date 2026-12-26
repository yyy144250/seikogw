package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/requestshape"
)

type CostRecheck struct {
	Snapshot, Latest int64
	State            string // unavailable, changed, waiting, ready
	Limited          bool   // native Codex subscription, no account evidence
	Before, After    CostWindow
}

type CostWindow struct {
	Context                     *requestshape.Totals // sum over all selected calls, nil for incomplete partitions
	LegacyContext               bool
	ExcludedBy                  Exclusions
	IDs                         []string // chronological, at most three local requests
	Samples, Excluded, Overflow int      // selected, ineligible, eligible beyond the limit
	MeanInput, MeanResultBytes  float64
	CacheRatio, MeanCost        *float64 // nil when evidence is incomplete
}

// Record one reason per excluded call so the UI can explain a waiting
// check without exposing a request ID or guessing what the user did.
type Exclusions struct {
	Timing, Purpose, Evidence, Conditions, Classification int
}

// Resolve the session at both watermarks. Each old row must occur twice,
// including parent-linked calls outside the sample. A late parent can add
// an old row just as a duplicate response can remove one.
//
// Compute overlaps before filtering anything. The running maximum catches
// nested calls. The index truncates the end time to milliseconds, so a start
// in the same millisecond as an end cannot establish independent requests.
var costRecheckRows = `WITH versions AS (
 SELECT seq FROM (` + strings.ReplaceAll(sessionMembers, ":snapshot", ":base") + ` SELECT seq FROM members)
 UNION ALL
 SELECT seq FROM (` + sessionMembers + ` SELECT seq FROM members)
), history AS (
 SELECT seq, seq<=:base AND count(*)<>2 AS changed FROM versions GROUP BY seq
), spans AS (
 SELECT i.seq,i.at,i.ended,h.changed,
 max(max(i.at,i.ended)) FILTER (WHERE i.seq<=:base) OVER earlier AS oldEnd,
 min(i.at) FILTER (WHERE i.seq<=:base) OVER later AS oldNext,
 max(max(i.at,i.ended)) OVER earlier AS lastEnd,
 min(i.at) OVER later AS next
 FROM history h CROSS JOIN session_index i ON i.seq=h.seq
 WINDOW earlier AS (ORDER BY i.at,i.seq ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING),
        later AS (ORDER BY i.at,i.seq ROWS BETWEEN 1 FOLLOWING AND UNBOUNDED FOLLOWING)
)
SELECT s.seq,s.changed,coalesce(s.oldEnd>=s.at OR s.oldNext<=s.ended,0),
 coalesce(s.lastEnd>=s.at OR s.next<=s.ended,0),c.event
FROM spans s CROSS JOIN calls c ON c.rowid=s.seq
ORDER BY s.changed DESC,s.seq>:base,CASE WHEN s.seq<=:base THEN -s.at ELSE s.at END,s.seq`

// CostRecheck uses a journal watermark and a wall-clock cut in Unix milliseconds.
// A zero watermark starts an observation. Buffered calls arriving later cannot
// qualify as follow-up merely because they were written after the watermark.
func (s *Store) CostRecheck(key string, snapshot, cutAt int64) (CostRecheck, error) {
	var r CostRecheck
	if key == "" || snapshot < 0 || cutAt <= 0 {
		return r, errors.New("请重新选择会话和观察起点")
	}
	latest, err := s.indexSessions(0)
	if err != nil {
		return r, err
	}
	if snapshot > latest {
		return r, errors.New("会话快照已失效，请刷新")
	}
	if snapshot == 0 {
		snapshot = latest
	}
	r.Snapshot, r.Latest, r.State = snapshot, latest, "unavailable"
	rows, err := s.db.Query(costRecheckRows, sql.Named("base", snapshot), sql.Named("snapshot", latest), sql.Named("sid", key))
	if err != nil {
		return r, err
	}
	return readCostRecheck(rows, r, cutAt, nil)
}

// observe receives eligible calls, including overflow, in the same order
// used to select the two windows. Discard observations if the check changes.
func readCostRecheck(rows *sql.Rows, r CostRecheck, cutAt int64, observe func(before bool, e *insight.Event)) (CostRecheck, error) {
	defer rows.Close()
	snapshot := r.Snapshot
	var err error

	// Visit the original side newest first. Its most recent eligible call
	// fixes the conditions for both sides, independent of follow-up results.
	var before, after []*insight.Event
	for rows.Next() {
		var seq int64
		var changed, oldBusy, busy bool
		var raw []byte
		if err = rows.Scan(&seq, &changed, &oldBusy, &busy, &raw); err != nil {
			return r, err
		}
		if changed {
			r.State = "changed"
			return r, nil
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return r, err
		}
		w, selected := &r.Before, &before
		ok := !oldBusy && e.At < cutAt && e.DurationMS < float64(cutAt-e.At)
		if seq > snapshot {
			w, selected = &r.After, &after
			ok = len(before) > 0 && !busy && e.At > cutAt
		}
		switch {
		case !ok:
			w.ExcludedBy.Timing++
		case usageKind(&e) != "ordinary":
			w.ExcludedBy.Purpose++
		case !recheckEvidence(&e):
			w.ExcludedBy.Evidence++
		case len(before) > 0 && e.Inbound.Version != before[0].Inbound.Version:
			w.ExcludedBy.Classification++
		case len(before) > 0 && !sameSessionConditions(before[0], &e):
			w.ExcludedBy.Conditions++
		default:
			if observe != nil {
				observe(seq <= snapshot, &e)
			}
			if len(*selected) == 3 {
				w.Overflow++
				continue
			}
			if seq <= snapshot && busy {
				// New overlap evidence invalidates a pinned sample. Never
				// silently substitute an older, potentially cheaper request.
				r.State = "changed"
				return r, nil
			}
			*selected = append(*selected, &e)
			continue
		}
		w.Excluded++
	}
	if err = rows.Err(); err != nil || len(before) == 0 {
		return r, err
	}
	price := before[0].Price
	r.Limited = before[0].AccountRef == ""
	slices.Reverse(before)
	r.Before.measure(before, price, r.Limited)
	r.State = "waiting"
	if len(after) > 0 {
		r.State = "ready"
		r.After.measure(after, price, r.Limited)
		if r.Before.MeanCost == nil || r.After.MeanCost == nil {
			r.Before.MeanCost, r.After.MeanCost = nil, nil
		}
	}
	return r, nil
}

// Native Codex records deliberately omit the account. This exception
// permits only context measurements, and only within the same entry.
func recheckEvidence(e *insight.Event) bool {
	return pairEvidence(e) || e.Client == "codex-login" && e.Provider == -2 &&
		e.SourceKind == "subscription" && e.AccountRef == "" && pairContextEvidence(e)
}

// Optional metrics use the entire selected window. Missing cache data is
// distinct from an explicit zero. Never drop a sample just to match prices.
func (w *CostWindow) measure(events []*insight.Event, price insight.Price, limited bool) {
	var input, results, read, cost float64
	var profile requestshape.Profile
	cache, priced := !limited, !limited
	for _, e := range events {
		profile.Observe(e.ID, e.Inbound)
		w.IDs = append(w.IDs, e.ID)
		input += float64(e.Input)
		results += float64(e.Inbound.Results)
		read += float64(e.Cached)
		cache = cache && metering.CacheReported(e)
		var billing metering.SessionBilling
		billing.Add(e)
		priced = priced && e.Price == price && billing.Input.Samples == 1 && e.Cost >= 0 && math.Abs(billing.Unexplained) < 1e-9
		cost += e.Cost
	}
	w.Samples = len(events)
	if profile.Measured == w.Samples {
		w.Context = &profile.Total
		w.LegacyContext = profile.Legacy > 0
	}
	w.MeanInput = input / float64(w.Samples)
	w.MeanResultBytes = results / float64(w.Samples)
	if cache {
		ratio := read / input
		w.CacheRatio = &ratio
	}
	if priced {
		mean := cost / float64(w.Samples)
		w.MeanCost = &mean
	}
}
