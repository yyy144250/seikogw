package store

import (
	"github.com/yyy144250/seikogw/internal/deviceusage"
	"time"
)

// Only exit requests contribute. Aggregate in SQLite to keep prompts, IDs and
// account details out of the transfer format, even on high-volume installations.
func (s *Store) DeviceDay(exit string, date time.Time, revision int64) (deviceusage.Snapshot, error) {
	start := date.UTC().Truncate(24 * time.Hour)
	v := deviceusage.Snapshot{Version: 1, Exit: exit, Day: start.Format(time.DateOnly), Revision: revision, Buckets: []deviceusage.Bucket{}}
	rows, e := s.db.Query(`SELECT (at-?)/3600000, coalesce(nullif(json_extract(event,'$.OriginDevice'),''),?),
 count(*),coalesce(sum(json_extract(event,'$.Attempts')),0),coalesce(sum(json_extract(event,'$.Known')),0),
 sum(CASE WHEN json_extract(event,'$.Known') THEN json_extract(event,'$.Input')+json_extract(event,'$.Output') ELSE 0 END),
 coalesce(sum(json_extract(event,'$.Priced')),0),sum(CASE WHEN json_extract(event,'$.Priced') THEN json_extract(event,'$.Cost') ELSE 0 END)
 FROM calls WHERE at>=? AND at<? AND NOT coalesce(json_extract(event,'$.RelayOnly'),0)
 GROUP BY 1,2 ORDER BY 1,2`, start.UnixMilli(), exit, start.UnixMilli(), start.Add(24*time.Hour).UnixMilli())
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var b deviceusage.Bucket
		if e = rows.Scan(&b.Hour, &b.Origin, &b.Requests, &b.Attempts, &b.Known, &b.Tokens, &b.Priced, &b.Cost); e != nil {
			return v, e
		}
		v.Buckets = append(v.Buckets, b)
	}
	return v, rows.Err()
}
