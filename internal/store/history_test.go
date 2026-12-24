package store

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"testing"
)

func TestJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	j := db.Journal()
	for i := range 100 {
		j.Record(insight.Event{ID: fmt.Sprint(i), At: int64(i)})
	}
	j.Close()
	j.Record(insight.Event{})
	db, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	events, e := db.History(100)
	if e != nil || len(events) != 100 || events[0].At != 99 {
		t.Fatal(len(events), e)
	}
}
func TestUsageSnapshot(t *testing.T) {
	db, e := Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var a []insight.Event
	for i := range 1002 {
		a = append(a, insight.Event{At: 20, ID: fmt.Sprint(i), Known: true, Input: 5, Priced: true, Cost: 0.5})
	}
	if e = db.write(a); e != nil {
		t.Fatal(e)
	}
	p, e := db.Usage(20, 21, 0, 0)
	if e != nil || p.Tokens != 5010 || p.Count != 1002 || p.Cost != 501 || len(p.Rows) != 1000 {
		t.Fatal(e, p.Count)
	}
	if e = db.write([]insight.Event{{ID: "new", At: 20}}); e != nil {
		t.Fatal(e)
	}
	v, e := db.Usage(20, 21, p.Snapshot, 1000)
	if e != nil || len(v.Rows) != 2 || v.Rows[1].ID != "0" {
		t.Fatal(e, v.Count)
	}
}

func TestUsageAndActivityAgree(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows := []insight.Event{
		{ID: "relay", At: 1, RelayOnly: true, Known: true, Input: 40, Priced: true, Cost: 5},
		{ID: "subscription", At: 2, Provider: -2, Known: true, Output: 6, Priced: true, Cost: 2},
		{ID: "api", At: 3, Known: true, Input: 10, Output: 1, Priced: true, Cost: 1},
	}
	if err = db.write(rows); err != nil {
		t.Fatal(err)
	}
	p, err := db.Usage(0, 4, 0, 0)
	if err != nil || p.Count != 3 || p.Known != 2 || p.Tokens != 17 || p.Priced != 1 || p.Cost != 1 {
		t.Fatal(p, err)
	}
	recent, err := db.Recent(8, p.Snapshot-1)
	if err != nil || len(recent) != 2 || recent[0].ID != "subscription" {
		t.Fatal(recent, err)
	}
}
