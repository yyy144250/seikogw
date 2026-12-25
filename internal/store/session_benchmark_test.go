package store

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Compare first-use projection cost with repeated reads at a fixed watermark.
// Run with -benchtime=1x -count=1. Synthetic setup and insertion are excluded.
func BenchmarkSessionReview(b *testing.B) {
	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			db, err := Open(filepath.Join(b.TempDir(), "sessions.db"))
			if err != nil {
				b.Fatal(err)
			}
			defer db.Close()
			for start := 0; start < size; start += 500 {
				batch := make([]insight.Event, 500)
				for i := range batch {
					n := start + i
					batch[i] = insight.Event{Client: "codex", ID: fmt.Sprint(n), At: int64(n+1) * 100, Session: fmt.Sprint(n / 50), Status: 200, Attempts: 1, Purpose: "ordinary", Model: "entry", Upstream: "model", Known: true, Input: 1000, Cached: 800, Output: 200, CacheReported: true}
					if n%50 == 48 {
						batch[i].Response = fmt.Sprint(n)
					}
					if n%50 == 49 {
						batch[i].Session = ""
						batch[i].Parent = fmt.Sprint(n - 1)
					}
				}
				if err = db.write(batch); err != nil {
					b.Fatal(err)
				}
			}
			b.ResetTimer()
			start := time.Now()
			list, err := db.Sessions(SessionQuery{})
			if err != nil || list.Total != size/50 || list.Rows[0].Count != 50 {
				b.Fatal(err, list.Total)
			}
			cold := time.Since(start)
			key, snap := list.Rows[0].Key, list.Snapshot
			elapsed := map[string]time.Duration{}
			measure := func(name string, f func() bool) {
				start := time.Now()
				if !f() {
					b.Fatal(name)
				}
				elapsed[name] += time.Since(start)
			}
			for i := 0; i < b.N; i++ {
				measure("list", func() bool { x, err := db.Sessions(SessionQuery{}); return err == nil && x.Total == list.Total })
				measure("lookup", func() bool {
					x, err := db.Sessions(SessionQuery{Request: fmt.Sprint(size - 1), Snapshot: snap})
					return err == nil && x.Total == 1 && x.Rows[0].Key == key
				})
				measure("progress", func() bool {
					x, err := db.SessionProgress(fmt.Sprint(size-50), snap)
					return err == nil && x.Activity.Ordinary == 49
				})
				measure("review", func() bool { x, err := db.SessionReview(key, snap); return err == nil && x.Totals.Requests == 50 })
				measure("group", func() bool {
					x, err := db.Activity(ActivityQuery{Session: key, Snapshot: snap, SessionGroup: &SessionMatch{Dimension: "model", Key: "model"}})
					return err == nil && x.Count == 50 && len(x.Rows) == 30
				})
				measure("request", func() bool {
					x, err := db.Activity(ActivityQuery{ID: fmt.Sprint(size - 1), Session: key, Snapshot: snap})
					return err == nil && x.Count == 1 && x.Rows[0].Session == key
				})
			}
			b.StopTimer()
			b.ReportMetric(cold.Seconds()*1000, "cold-list-ms")
			for name, d := range elapsed {
				b.ReportMetric(d.Seconds()*1000/float64(b.N), name+"-ms")
			}
		})
	}
}
