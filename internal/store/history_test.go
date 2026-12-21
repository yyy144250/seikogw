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
