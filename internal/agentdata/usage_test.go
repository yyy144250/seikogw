package agentdata

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

var now = time.Date(2026, 1, 1, 8, 0, 0, 0, time.FixedZone("local", 8*3600))

const private = "secret-private"

func seed(t *testing.T, events ...insight.Event) *store.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "usage")
	write := func(events ...insight.Event) {
		db, err := store.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		j := db.Journal()
		for _, e := range events {
			j.Record(e)
		}
		j.Close()
	}
	write(events...)
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func checkPrivate(t *testing.T, report any) {
	t.Helper()
	b, err := json.Marshal(report)
	if err != nil || strings.Contains(string(b), private) || strings.Contains(string(b), "usd") {
		t.Fatalf("%s %v", b, err)
	}
}

func TestToday(t *testing.T) {
	day := store.Today(now).From
	db := seed(t, insight.Event{ID: private, At: day, Model: private, Session: private, Status: 502, Known: true, Priced: true, Cost: 7, Input: 10},
		insight.Event{ID: "sub", At: day + 1, Provider: -2, Known: true, Priced: true, Cost: 13, CacheReported: true},
		insight.Event{ID: "cancel", At: day + 2, Status: 499}, insight.Event{ID: "old", At: day - 1}, insight.Event{ID: "future", At: now.UnixMilli() + 1})
	d, err := New(db, false).Today(now)
	if err != nil || d.Total.Requests != 3 || d.Total.Unmetered != 1 || *d.Total.Input != 10 || *d.Total.Cached != 0 || d.Total.Subscription != 1 || d.Total.Priced != 1 || d.Unassigned.Requests != 2 || d.Categories["failure"].Requests != 1 || d.Categories["canceled"].Input != nil || d.Categories["canceled"].Requests != 1 {
		t.Fatal(d, err)
	}
	checkPrivate(t, d)
	d, err = New(db, true).Today(now)
	if err != nil || *d.Total.USD != 7 || d.Unassigned.USD != nil {
		t.Fatal(d, err)
	}
}
