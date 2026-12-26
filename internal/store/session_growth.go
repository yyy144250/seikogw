package store

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/requestshape"
)

// GrowthPage is anchored to the same session snapshot as SessionReview.
// Indices are one-based, in start order, including unmeasured calls.
type GrowthPage struct {
	Snapshot           int64
	Total, Start, Size int
	Previous           *GrowthPoint
	Points             []GrowthPoint
}

type GrowthPoint struct {
	Index            int
	ID               string
	At               int64
	Purpose, Outcome string
	Shape            *requestshape.Shape
	Input, Cached    *int64
	HasTools         bool
	Change           *requestshape.Change
	Gap              string
}

const growthPageSize = 24

// Compute ordering and overlap on compact index rows before loading at most
// one page plus its predecessor. A long call may cover multiple later starts.
const growthQuery = sessionMembers + `, ranked AS (
 SELECT i.seq,i.at,i.ended,row_number() OVER w AS n,count(*) OVER () AS total,
 max(max(i.at,i.ended)) OVER (w ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING) AS busy,
 lead(i.at) OVER w AS following
 FROM members m CROSS JOIN session_index i ON i.seq=m.seq
 WINDOW w AS (ORDER BY i.at,i.seq)
)
SELECT r.n,r.total,coalesce(r.busy>=r.at,0) OR coalesce(r.following<=max(r.at,r.ended),0),c.event
FROM ranked r CROSS JOIN calls c ON c.rowid=r.seq
WHERE r.n BETWEEN :lo AND :hi ORDER BY r.n`

func (s *Store) SessionGrowth(key string, snapshot int64, index int) (GrowthPage, error) {
	if key == "" || snapshot <= 0 || index < 1 || int64(index) > snapshot {
		return GrowthPage{}, errors.New("请重新选择会话和请求序号")
	}
	if _, err := s.indexSessions(snapshot); err != nil {
		return GrowthPage{}, err
	}
	start := index - (index-1)%growthPageSize
	page := GrowthPage{Start: start, Size: growthPageSize, Snapshot: snapshot}
	rows, err := s.db.Query(growthQuery, sql.Named("sid", key), sql.Named("snapshot", snapshot), sql.Named("lo", start-1), sql.Named("hi", start+growthPageSize-1))
	if err != nil {
		return GrowthPage{}, err
	}
	defer rows.Close()
	var prev requestshape.Reading
	for rows.Next() {
		var raw []byte
		var r requestshape.Reading
		if err := rows.Scan(&r.Index, &page.Total, &r.Overlap, &raw); err != nil {
			return GrowthPage{}, err
		}
		var e insight.Event
		if err := json.Unmarshal(raw, &e); err != nil {
			return GrowthPage{}, err
		}
		r.NoTime = e.At <= 0 || e.DurationMS <= 0
		if e.Inbound.Valid() {
			r.Shape = e.Inbound
		}
		p := GrowthPoint{Index: r.Index, ID: e.ID, At: e.At, Shape: r.Shape, Purpose: e.PurposeKind(), Outcome: e.Result(), HasTools: len(e.Tools) > 0}
		if e.Known && !metering.UsageConflict(&e) {
			p.Input = &e.Input
		}
		if metering.CacheReported(&e) {
			p.Cached = &e.Cached
		}
		if r.Index < start {
			page.Previous = &p
		} else {
			p.Change, p.Gap = requestshape.Difference(prev, r)
			page.Points = append(page.Points, p)
		}
		prev = r
	}
	if err := rows.Err(); err != nil {
		return GrowthPage{}, err
	}
	if index > page.Total {
		return GrowthPage{}, errors.New("该序号不在所选会话快照中")
	}
	return page, nil
}
