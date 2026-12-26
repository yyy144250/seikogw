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

type dailyEvidence struct {
	observations sessionObservations
	carriage     carriageIndex
}

// Fetch just today's candidates, oldest first. A full SessionReview for
// each ranked session would also include yesterday's tools and input.
func (s *Store) dailyOpportunities(d *DailySpend, inherited map[string]string) error {
	if len(d.Sessions.Tokens) == 0 {
		return nil
	}
	evidence := make(map[string]*dailyEvidence)
	var keys []string
	for _, row := range d.Sessions.Tokens {
		evidence[row.Kind] = &dailyEvidence{}
		keys = append(keys, row.Kind)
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
		group.observations.add(&e)
		group.carriage.add(&e)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	for _, rank := range d.Sessions.Tokens {
		group := evidence[rank.Kind]
		if tip := chooseOpportunity(group.observations.report(), group.carriage.report()); tip != nil {
			d.Opportunities = append(d.Opportunities, DailyOpportunity{rank.Kind, *tip})
		}
	}
	return nil
}
