package store

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"github.com/yyy144250/seikogw/internal/insight"
)

// CarryTrail partitions distinct results in the selected request by whether
// they were recorded earlier in the session. Only first observations are
// followed. One later request can carry several results, each counted once.
type CarryTrail struct {
	NewResults, ExistingResults int
	Repeats, UnknownRepeats     int
	RepeatBytes                 int64
	Partial                     bool
	Items                       []CarryItem
}

// CarryItem contains no call ID, arguments or result digest. Zero Bytes
// denotes an unknown size. Both sample IDs are empty without a later copy.
type CarryItem struct {
	Name, NextID, LastID string
	Bytes, RepeatedBytes int64
	Repeats              int
}

// SessionCarryTrail follows observed start order, even for overlapping
// requests. The snapshot fixes both membership and the set of observations.
func (s *Store) SessionCarryTrail(key string, snapshot int64, id string) (CarryTrail, error) {
	if key == "" || snapshot <= 0 || id == "" {
		return CarryTrail{}, errors.New("请重新选择会话和请求")
	}
	if _, err := s.indexSessions(snapshot); err != nil {
		return CarryTrail{}, err
	}
	rows, err := s.db.Query(sessionMembers+`
 SELECT c.id,c.event -> '$.Tools',coalesce(json_extract(c.event,'$.Inbound.Results'),0)>0
 FROM members m CROSS JOIN calls c ON c.rowid=m.seq
 ORDER BY c.at,c.rowid`, sql.Named("sid", key), sql.Named("snapshot", snapshot))
	if err != nil {
		return CarryTrail{}, err
	}
	defer rows.Close()

	var index carriageIndex
	var next map[*carriers]string
	var out CarryTrail
	for rows.Next() {
		var e insight.Event
		var raw []byte
		var hasResults bool
		if err := rows.Scan(&e.ID, &raw, &hasResults); err != nil {
			return CarryTrail{}, err
		}
		// SQLite -> distinguishes a missing field in old records (SQL
		// NULL) from an explicitly empty tool list (JSON null or []).
		if raw == nil {
			index.partial = true
		} else if err := json.Unmarshal(raw, &e.Tools); err != nil {
			return CarryTrail{}, err
		}
		if hasResults && len(e.Tools) == 0 {
			index.partial = true
		}
		index.add(&e)
		if e.ID == id {
			next = make(map[*carriers]string)
			// Each indexed result occurs once here even if the selected
			// request contains several copies of it.
			for _, v := range index.results {
				if v.first == id {
					next[v] = ""
				} else if v.last == id {
					out.ExistingResults++
				}
			}
		} else if len(next) > 0 {
			for _, t := range e.Tools {
				v := index.results[resultKey{t.ID, t.Result}]
				if _, ok := next[v]; ok && v.n == 2 {
					next[v] = e.ID
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return CarryTrail{}, err
	}
	if next == nil {
		return CarryTrail{}, errors.New("该请求不在所选会话快照中")
	}
	out.Partial, out.NewResults = index.partial, len(next)
	for v, firstRepeat := range next {
		sample := v.sample()
		item := CarryItem{Name: sample.Name, Bytes: sample.Bytes, RepeatedBytes: sample.RepeatedBytes, Repeats: sample.Repeats}
		if sample.Repeats > 0 {
			item.NextID, item.LastID = firstRepeat, sample.RepeatID
		}
		out.Repeats += item.Repeats
		out.RepeatBytes += item.RepeatedBytes
		if v.conflict {
			out.UnknownRepeats += item.Repeats
		}
		out.Items = append(out.Items, item)
	}
	slices.SortFunc(out.Items, func(a, b CarryItem) int {
		return cmp.Or(cmp.Compare(b.RepeatedBytes, a.RepeatedBytes), cmp.Compare(b.Repeats, a.Repeats),
			cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.LastID, b.LastID), cmp.Compare(a.Name, b.Name), cmp.Compare(a.NextID, b.NextID))
	})
	out.Items = out.Items[:min(3, len(out.Items))]
	return out, nil
}
