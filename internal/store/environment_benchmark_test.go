package store

import (
	"fmt"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Include every row in one of the two time windows, not only recent samples.
// Seed costs are excluded. The direct check needs no historical aggregation.
func BenchmarkEnvironment(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			db, err := Open(filepath.Join(b.TempDir(), "env.db"))
			if err != nil {
				b.Fatal(err)
			}
			defer db.Close()
			now := time.Now().UnixMilli()
			for offset := 0; offset < n; offset += 500 {
				batch := make([]insight.Event, 500)
				for j := range batch {
					i := j + offset
					e := sampleStream(strconv.Itoa(i), now-int64(n-i)*100)
					e.FirstMS = 2
					e.Purpose = "ordinary"
					batch[j] = e
				}
				if err := db.write(batch); err != nil {
					b.Fatal(err)
				}
			}
			left, right := fmt.Sprint(n/2-1), fmt.Sprint(n-1)
			id, err := db.SaveBaseline(0, "sample", left)
			if err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				started := time.Now()
				check, err := db.CompareBaseline(id, left, right)
				if err != nil || check.Request != right {
					b.Fatal(err)
				}
				b.ReportMetric(float64(time.Since(started).Nanoseconds())/1e6, "ms/check")
				started = time.Now()
				report, err := db.BaselineMetrics(id, left, right)
				if err != nil || report.Selected.Data.Requests+report.Base.Data.Requests != int64(n) {
					b.Fatal(err)
				}
				b.ReportMetric(float64(time.Since(started).Nanoseconds())/1e6, "ms/windows")
			}
		})
	}
}
