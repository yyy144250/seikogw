package store

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func BenchmarkWorkspace(b *testing.B) {
	for _, size := range []int{0, 12, 1200, 10000, 100000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			db, err := Open(filepath.Join(b.TempDir(), "qa.db"))
			if err != nil {
				b.Fatal(err)
			}
			defer db.Close()
			var launches [4]string
			var pick string
			for i := range launches {
				label, err := db.ProjectIdentity("demo", fmt.Sprint("repo-", i))
				if err != nil {
					b.Fatal(err)
				}
				launches[i] = uuid.NewString()
				if err = db.LinkProject("launcher:"+launches[i], label, ""); err != nil {
					b.Fatal(err)
				}
				_, pick, _ = strings.Cut(label, " / ")
			}
			now := time.Date(2026, 4, 12, 18, 0, 0, 0, time.Local).UnixMilli()
			for j := 0; j < size; j += 500 {
				batch := make([]insight.Event, 0, 500)
				for i := j; i < min(size, j+500); i++ {
					e := sampleStream(fmt.Sprint(i), now-int64(i)*500)
					e.Session = fmt.Sprint("s", i/100)
					e.LauncherRevision = launches[i%4]
					e.Generation = "stop"
					e.Known = true
					e.Input = int64(300 + i%1000)
					e.Output = 80
					e.FirstMS = 5
					if i%11 == 0 {
						e.Generation = "truncated"
					}
					e.AccountRef = fmt.Sprint("account-", i%5)
					e.Wire.OutputLimit = "unset"
					batch = append(batch, e)
				}
				if err := db.write(batch); err != nil {
					b.Fatal(err)
				}
			}
			q := Scope{From: now - 86400000, Until: now + 1}
			runtime.GC()
			var start, finish runtime.MemStats
			runtime.ReadMemStats(&start)
			b.ResetTimer()
			measure := func(name string, fn func() error) {
				now := time.Now()
				if err := fn(); err != nil {
					b.Fatal(err)
				}
				b.Log(name, time.Since(now))
			}
			for i := 0; i < b.N; i++ {
				var home *HomeReport
				measure("home", func() error { var err error; home, err = db.HomeActivity(-1, 0, time.UnixMilli(now)); return err })
				measure("idle", func() error {
					r, err := db.HomeActivity(home.Snapshot, home.Day, time.UnixMilli(now))
					if r != nil {
						b.Fatal("unchanged")
					}
					return err
				})
				measure("first", func() error {
					r, err := db.Portfolio(q)
					if r.Summary.Requests != int64(size) {
						b.Fatal(r.Summary)
					}
					return err
				})
				measure("project", func() error { x := q; x.Project = pick; _, err := db.Portfolio(x); return err })
				measure("date", func() error { x := q; x.From = now - 3600000; _, err := db.Portfolio(x); return err })
				measure("config", func() error { _, err := db.Variants(q, "", ""); return err })
				measure("cost", func() error { _, err := db.Drivers(q, q.From-86400000, q.From); return err })
				measure("filter", func() error {
					_, err := db.Activity(ActivityQuery{ProjectID: pick, Outcome: "failure", From: q.From, Until: q.Until})
					return err
				})
				measure("diagnosis", func() error { r, err := db.Diagnose(q); b.Log("groups", r.Total); return err })
			}
			b.StopTimer()
			runtime.ReadMemStats(&finish)
			b.Log("heapMiB", finish.HeapAlloc>>20, "allocMiB", (finish.TotalAlloc-start.TotalAlloc)>>20)
		})
	}
}
