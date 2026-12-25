package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestDayMeter(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "summary"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2025, 7, 1, 10, 0, 0, 0, time.UTC)
	at := now.UnixMilli()
	add := func(rows ...insight.Event) {
		t.Helper()
		if err := db.write(rows); err != nil {
			t.Fatal(err)
		}
	}
	load := func(prev DayMeter, ts time.Time) DayMeter {
		t.Helper()
		next, err := db.ReadDayMeter(context.Background(), prev, ts)
		if err != nil {
			t.Fatal(err)
		}
		return next
	}
	add(insight.Event{At: at, ID: "a", Status: 200, Known: true, Input: 5, Cached: 4, Output: 2}, insight.Event{At: at, ID: "b", Status: 500, RelayOnly: true}, insight.Event{At: at, ID: "c", Model: "peer/q/test/0/0/seiko-check"})
	first := load(DayMeter{}, now)
	if first.Usage.Requests != 1 || first.Usage.Input != 5 || first.LatestOutcome != "success" || load(first, now) != first {
		t.Fatal(first)
	}
	add(insight.Event{At: at - 200, ID: "late", Status: 502})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := db.ReadDayMeter(ctx, first, now); err == nil || result != first {
		t.Fatal("advanced on canceled read")
	}
	second := load(first, now)
	if second.Usage.Issues != 1 || second.Usage.Requests != 2 || second.Usage.Known != 1 || second.LatestOutcome != "success" || second.Usage.Latest != "a" {
		t.Fatal(second)
	}
	add(insight.Event{At: at, ID: "same-ms", Status: 502})
	for _, prev := range []DayMeter{second, {}} {
		if next := load(prev, now); next.LatestOutcome != "failure" || next.Usage.Latest != "same-ms" {
			t.Fatal(next)
		}
	}
	if tomorrow := load(second, now.AddDate(0, 0, 1)); tomorrow.Usage.Requests != 0 || tomorrow.LatestOutcome != "" {
		t.Fatal(tomorrow)
	}
}
