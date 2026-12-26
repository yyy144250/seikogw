package store

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

type DailySpend struct {
	Contexts            map[string]ContextReport
	Opportunities       []DailyOpportunity
	Snapshot, Day, AsOf int64
	Totals              metering.Totals
	Categories          []metering.Spend
	Sessions, Purposes  SpendRanks
	Unassigned          metering.Spend
	Names               map[string]string
}

type SpendRanks struct {
	Count        int
	Tokens, Cost []metering.Spend
}

func rankSpendGroups(groups map[string]*metering.Spend) SpendRanks {
	r := SpendRanks{Count: len(groups)}
	for _, s := range groups {
		if s.Totals.Known > 0 {
			r.Tokens = append(r.Tokens, *s)
		}
		if s.Totals.Priced > 0 {
			r.Cost = append(r.Cost, *s)
		}
	}
	metering.RankSpend(r.Tokens, false)
	metering.RankSpend(r.Cost, true)
	r.Tokens = r.Tokens[:min(5, len(r.Tokens))]
	r.Cost = r.Cost[:min(5, len(r.Cost))]
	return r
}

// DailySpend uses the overview's local calendar day, clock cutoff and
// append watermark. Zero is an empty overview here, never "read latest".
func (s *Store) DailySpend(now time.Time, snapshot int64) (DailySpend, error) {
	d := DailySpend{Snapshot: snapshot, Day: Today(now).From, AsOf: now.UnixMilli(), Names: map[string]string{}}
	if d.Day < 0 || d.AsOf < d.Day || snapshot < 0 {
		return d, errors.New("请刷新今日概览")
	}
	if snapshot == 0 {
		return d, nil
	}
	if _, err := s.indexSessions(snapshot); err != nil {
		return d, err
	}
	// Restrict recursion to today's unanchored calls. Their parents may
	// predate midnight, but only today's usage goes into the totals.
	rows, err := s.db.Query(`SELECT i.id FROM calls c CROSS JOIN session_index i ON i.seq=c.rowid
 WHERE c.at>=? AND c.at<=? AND c.rowid<=? AND i.sid='' AND i.parent<>''`, d.Day, d.AsOf, snapshot)
	if err != nil {
		return d, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return d, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return d, err
	}
	inherited := map[string]string{}
	if len(ids) > 0 {
		err = s.sessionKeys(ids, snapshot, func(id, key string) { inherited[id] = key })
		if err != nil {
			return d, err
		}
	}
	sessions, purposes := map[string]*metering.Spend{}, map[string]*metering.Spend{}
	categories := metering.Attribution{}
	add := func(m map[string]*metering.Spend, k string, e *insight.Event) {
		if m[k] == nil {
			m[k] = &metering.Spend{Kind: k}
		}
		m[k].Observe(e)
	}
	err = s.walkAt(Scope{From: d.Day, Until: d.AsOf + 1}, snapshot, func(e *insight.Event) {
		d.Totals.Add(*e)
		categories.Observe(e)
		add(purposes, e.PurposeKind(), e)
		key := e.Session
		if key == "" {
			key = inherited[e.ID]
		}
		if key == "" {
			d.Unassigned.Observe(e)
		} else {
			add(sessions, key, e)
		}
	})
	if err != nil {
		return d, err
	}
	d.Categories = categories.Report()
	d.Sessions, d.Purposes = rankSpendGroups(sessions), rankSpendGroups(purposes)
	if err := s.dailyOpportunities(&d, inherited); err != nil {
		return d, err
	}
	var keys []string
	for _, list := range [][]metering.Spend{d.Sessions.Tokens, d.Sessions.Cost} {
		for _, s := range list {
			keys = append(keys, s.Kind)
		}
	}
	if len(keys) == 0 {
		return d, nil
	}
	raw, err := json.Marshal(keys)
	if err != nil {
		return d, err
	}
	names, err := s.db.Query("SELECT sid,name FROM session_names WHERE sid IN (SELECT value FROM json_each(?))", string(raw))
	if err != nil {
		return d, err
	}
	defer names.Close()
	for names.Next() {
		var k, n string
		if err = names.Scan(&k, &n); err != nil {
			return d, err
		}
		d.Names[k] = n
	}
	return d, names.Err()
}
