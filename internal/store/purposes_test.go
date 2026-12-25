package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"strconv"
	"testing"
)

func TestPurposeAccounting(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "usage"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var events []insight.Event
	for i := range 1010 {
		events = append(events, insight.Event{ID: strconv.Itoa(i), At: int64(i), Purpose: "suggestion", Model: "m", Status: 502, Attempts: 2, Provider: -2, Known: i != 0, Input: 20, Cached: 10, CacheReported: true, Priced: true, Cost: 9})
	}
	events = append(events, insight.Event{ID: "old", Status: 200}, insight.Event{ID: "relay", RelayOnly: true})
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	q := ActivityQuery{WithPurposes: true, Outlet: true, Limit: 1}
	p, err := db.Activity(q)
	if err != nil {
		t.Fatal(err)
	}
	m := p.Purposes["suggestion"]
	if p.Count != 1011 || m.Failures != 1010 || m.Totals.Known != 1009 || m.Totals.Input != 20180 || m.Totals.Cached != 10090 || m.Totals.Priced != 0 || p.Purposes["unknown"].Count != 1 {
		t.Fatal(p)
	}
	q.Purpose = "suggestion"
	q.Provider = "-2"
	q.Model = "m"
	q.Offset = 1000
	q.Snapshot = p.Snapshot
	d, err := db.Activity(q)
	if err != nil || d.Count != 1010 || len(d.Rows) != 1 || d.Attempts != 2020 {
		t.Fatal(d, err)
	}
}
