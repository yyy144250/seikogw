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
