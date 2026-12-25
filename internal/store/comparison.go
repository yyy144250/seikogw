package store

import (
	"encoding/json"
	"errors"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"time"
)

// Both days use the same SQLite read snapshot, with no UI pagination.
func (s *Store) CompareUsage(before, after, dimension string) (metering.Comparison, error) {
	var empty metering.Comparison
	a, e := time.Parse(time.DateOnly, before)
	b, err := time.Parse(time.DateOnly, after)
	if e != nil || err != nil || a.Year() < 1970 || b.Year() > 2100 || !a.Before(b) {
		return empty, errors.New("请选择先后两个不同的 UTC 日期")
	}
	if dimension != "model" && dimension != "client" && dimension != "project" && dimension != "session" {
		return empty, errors.New("不支持的分析维度")
	}
	rows, e := s.db.Query(`SELECT c.event,CASE WHEN p.source='legacy' THEN '旧绑定 · '||p.project||' · '||p.task ELSE coalesce(p.project,'') END,c.at FROM calls c `+projectJoin+`
 WHERE (c.at>=? AND c.at<?) OR (c.at>=? AND c.at<?)`, a.UnixMilli(), a.AddDate(0, 0, 1).UnixMilli(), b.UnixMilli(), b.AddDate(0, 0, 1).UnixMilli())
	if e != nil {
		return empty, e
	}
	defer rows.Close()
	groups := metering.Breakdown{}

	for rows.Next() {
		var raw, project string
		var at int64
		if e = rows.Scan(&raw, &project, &at); e != nil {
			return empty, e
		}
		var r insight.Event
		if e = json.Unmarshal([]byte(raw), &r); e != nil {
			return empty, e
		}
		var key string
		switch dimension {
		case "client":
			key = r.Client
		case "model":
			key = r.Upstream
			if key == "" {
				key = r.Model
			}
		case "project":
			key = project
		case "session":
			key = insight.SessionKey(&r)
		}
		if key == "" {
			key = "未归属"
		}
		current := at >= b.UnixMilli()
		groups.Add(key, r, current)
	}
	if e = rows.Err(); e != nil {
		return empty, e
	}
	return groups.Report(), nil
}
