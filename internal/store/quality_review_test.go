package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/trace"
)

func qualityEvent(id string, at int64) insight.Event {
	e := sampleStream(id, at)
	e.Purpose = "ordinary"
	e.Wire.OutputLimit = "unset"
	e.Audit = &insight.Audit{Reported: true}
	return e
}

func TestQualityReviewSnapshotAndEntries(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "review.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const day = 86400000
	rows := []insight.Event{qualityEvent("prior", day-1), qualityEvent("outside", 2*day)}
	for _, code := range []int{405, 501} {
		e := qualityEvent(fmt.Sprint(code), day+int64(code))
		e.Attempts = 2
		e.Wire.Attempts[0].Status = code
		e.Protocol = "chat"
		e.Wire.Attempts = append(e.Wire.Attempts, trace.Attempt{Status: 200, Protocol: "chat", Effort: "unset", Fallback: true})
		rows = append(rows, e)
	}
	other := qualityEvent("other", day)
	other.AccountRef = "other"
	canceled := qualityEvent("cancel", day)
	canceled.StreamEnd = insight.Canceled
	limit := qualityEvent("limit", day)
	limit.Generation = insight.GenTruncated
	legacy := qualityEvent("legacy", day)
	legacy.StreamRequested = nil
	legacy.StreamEnd = ""
	missing := qualityEvent("missing", day)
	missing.StreamEnd = insight.MissingEnd
	unknown := qualityEvent("unknown", day)
	unknown.AccountRef = ""
	rows = append(rows, other, canceled, limit, legacy, missing, unknown)
	for i := range 2 {
		e := qualityEvent(fmt.Sprint("native", i), int64(i)*day)
		e.Provider = -2
		e.Client = "codex-login"
		e.SourceKind = "subscription"
		e.AccountRef = ""
		rows = append(rows, e)
	}
	if err = db.write(rows); err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(2 * day)
	h, err := db.ProviderHealth(1, now)
	if err != nil || len(h.Lines) != 2 || h.Snapshot != int64(len(rows)) {
		t.Fatal(h, err)
	}
	q := metering.QualityQuery{Provider: 1, Model: "m", From: h.From, Until: h.Until, Snapshot: h.Snapshot}
	r, err := db.QualityReview(q)
	if err != nil || r.Common != 1 || r.Total != 2 || r.Current.Requests != 6 || r.Current.Requests != h.Lines[1].Current.Requests ||
		r.Current.Success != 5 || r.Current.Matched != 3 || r.Current.MatchedSuccess != 2 || r.Current.Excluded != 2 || r.Current.Unknown != 2 || r.Current.Unmatched != 1 || r.Previous.Requests != 1 || r.Groups[0].Current.Sample != "501" {
		t.Fatal(r, err)
	}
	if d, err := db.QualityDifference("prior", "501", q.Snapshot); err != nil || d.Changes < 3 || d.Signal == "" {
		t.Fatal(d, err)
	}
	if err = db.write([]insight.Event{qualityEvent("late", day)}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.QualityDifference("prior", "late", q.Snapshot); err == nil {
		t.Fatal("late sample in frozen snapshot")
	}
	if again, err := db.QualityReview(q); err != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, err)
	}
	q.Snapshot++
	if fresh, err := db.QualityReview(q); err != nil || fresh.Current.Matched != 4 {
		t.Fatal(fresh, err)
	}
	q.SourceKind = "api"
	q.AccountRef = "other"
	if account, err := db.QualityReview(q); err != nil || account.Current.Requests != 1 || account.Common != 0 {
		t.Fatal(account, err)
	}
	q.Provider = -2
	q.SourceKind = "subscription"
	q.AccountRef = ""
	q.SingleAccount = true
	if native, err := db.QualityReview(q); err != nil || native.Common != 1 || native.Current.Unverified != 1 || native.Previous.Unverified != 1 || native.Groups[0].Account != "" {
		t.Fatal(native, err)
	}
	q.Snapshot++
	if _, err = db.QualityReview(q); err == nil {
		t.Fatal("future snapshot")
	}
}

// Run with go test ./internal/store -run '^$' -bench '^BenchmarkQualityReview$' -benchtime=1x -v
// Build each fixture outside the measured loop. Twenty destinations are
// interleaved across a pair of consecutive 24-hour intervals.
func BenchmarkQualityReview(b *testing.B) {
	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			db, err := Open(filepath.Join(b.TempDir(), "bench.db"))
			if err != nil {
				b.Fatal(err)
			}
			defer db.Close()
			const day = 86400000
			for i := 0; i < size; i += 500 {
				rows := make([]insight.Event, 500)
				for j := range rows {
					n := i + j
					e := qualityEvent(fmt.Sprint(n), int64(2*day*n/size))
					e.Provider = int64(1 + n%20)
					if n%3 == 0 {
						e.Purpose = "suggestion"
					}
					if n%7 == 0 {
						e.Status = 429
					}
					rows[j] = e
				}
				if err = db.write(rows); err != nil {
					b.Fatal(err)
				}
			}
			q := metering.QualityQuery{Provider: 1, Model: "m", From: day, Until: 2 * day, Snapshot: int64(size)}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for _, stage := range []string{"index+query", "indexed"} {
					start := time.Now()
					r, err := db.QualityReview(q)
					elapsed := time.Since(start)
					if err != nil || r.Current.Matched != size/40 || r.Previous.Matched != size/40 || r.Common != 2 {
						b.Fatal(r, err)
					}
					b.Log(stage, "rows", size, "matched", r.Current.Matched+r.Previous.Matched, elapsed)
				}
			}
		})
	}
}
