package store

import (
	"encoding/json"

	"github.com/yyy144250/seikogw/internal/insight"
)

// DailyOpportunity links one observation to the same session and journal
// watermark as the token ranking. Session is the scoped local key.
type DailyOpportunity struct {
	Session     string
	Opportunity CostOpportunity
}

// Fetch just today's candidates, oldest first. A full SessionReview for
// each ranked session would also include yesterday's tools and input.
func (s *Store) dailyOpportunities(d *DailySpend, inherited map[string]string) error {
	if len(d.Sessions.Tokens) == 0 {
		return nil
	}
	evidence := make(map[string]*sessionEvidence)
	var keys []string
	for _, row := range d.Sessions.Tokens {
		evidence[row.Kind] = &sessionEvidence{}
		keys = append(keys, row.Kind)
	}
	if err := s.dailyOverlap(d, evidence); err != nil {
		return err
	}
	// session_index already excludes relay, offline and demo calls. Resolve
	// headerless calls from the same parent map used by the ranking.
	ranked, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	rows, err := s.db.Query(`SELECT i.sid,i.id,c.event
 FROM calls c CROSS JOIN session_index i ON i.seq=c.rowid
 WHERE c.at>=? AND c.at<=? AND c.rowid<=?
 AND (i.sid IN (SELECT value FROM json_each(?)) OR (i.sid='' AND i.parent<>''))
 ORDER BY c.at,c.rowid`, d.Day, d.AsOf, d.Snapshot, string(ranked))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var key, id string
		var raw []byte
		if err = rows.Scan(&key, &id, &raw); err != nil {
			return err
		}
		if key == "" {
			key = inherited[id]
		}
		group := evidence[key]
		if group == nil {
			continue
		}
		var e insight.Event
		if err = json.Unmarshal(raw, &e); err != nil {
			return err
		}
		group.add(&e)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	d.Contexts = make(map[string]ContextReport, len(evidence))
	for _, rank := range d.Sessions.Tokens {
		group := evidence[rank.Kind]
		c := group.carriage.report()
		d.Contexts[rank.Kind] = group.context(c)
		if tip := chooseOpportunity(group.observations.report(), c); tip != nil {
			d.Opportunities = append(d.Opportunities, DailyOpportunity{rank.Kind, *tip})
		}
	}
	return nil
}

// A call started yesterday can still overlap today's first steps. Query only
// the compact index and resolve headerless calls against the same watermark.
func (s *Store) dailyOverlap(d *DailySpend, groups map[string]*sessionEvidence) error {
	rows, err := s.db.Query(`SELECT sid,id,ended FROM session_index
 WHERE ended>=? AND at<? AND ended>at AND seq<=?`, d.Day, d.Day, d.Snapshot)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids []string
	pending := map[string]int64{}
	for rows.Next() {
		var key, id string
		var end int64
		if err := rows.Scan(&key, &id, &end); err != nil {
			return err
		}
		if key == "" {
			ids = append(ids, id)
			pending[id] = end
		} else if g := groups[key]; g != nil {
			g.sequence.IncludePriorEnd(end)
		}
	}
	if err := rows.Err(); err != nil || len(ids) == 0 {
		return err
	}
	return s.sessionKeys(ids, d.Snapshot, func(id, key string) {
		if g := groups[key]; g != nil {
			g.sequence.IncludePriorEnd(pending[id])
		}
	})
}
