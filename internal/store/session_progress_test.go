package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestSessionProgressSnapshot(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "progress"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := insight.Event{ID: "a", Client: "client", Session: "thread", At: 1, Response: "parent", Requested: []insight.Tool{{ID: "tool"}}}
	b := insight.Event{ID: "b", Client: a.Client, Parent: a.Response, At: 2, Status: 502, DurationMS: 1}
	batch := []insight.Event{b, a}
	for i := range 64 {
		e := insight.Event{ID: fmt.Sprint(i), Client: a.Client, Session: a.Session, At: int64(3 + i), Purpose: "ordinary", Status: 200, StreamEnd: insight.Completed, Generation: insight.GenStop}
		if i == 63 {
			e.Tools = []insight.Tool{{ID: "tool", Result: "digest"}}
		}
		batch = append(batch, e)
	}
	for i := range 5 {
		e := batch[5]
		e.ID = fmt.Sprintf("other-%d", i)
		switch i {
		case 0:
			e.LauncherRevision = "new"
		case 1:
			e.OriginDevice = "new"
		case 2:
			e.Client = "new"
		case 3:
			e.Task.ID = "new"
		case 4:
			e.RelayOnly = true
		}
		batch = append(batch, e)
	}
	if err = db.write(batch); err != nil {
		t.Fatal(err)
	}
	p, err := db.SessionProgress("b", 0)
	if err != nil || p.Session != insight.SessionKey(&a) || p.Activity.Overlapping != 1 || p.Activity.Replies != 63 || len(p.Activity.Steps) != 4 {
		t.Fatal(p, err)
	}
	r, err := db.SessionReview(p.Session, p.Snapshot)
	if err != nil || r.Handoffs.Matched != 1 || r.Handoffs.Samples[0].Returned != "63" {
		t.Fatal(r.Handoffs, err)
	}
	a.ID = "late"
	if err = db.write([]insight.Event{a}); err != nil {
		t.Fatal(err)
	}
	if n, err := db.SessionProgress("b", 0); err != nil || n.Session != "" {
		t.Fatal(n, err)
	}
	if n, err := db.SessionProgress("b", p.Snapshot); err != nil || !reflect.DeepEqual(p, n) {
		t.Fatal(n, err)
	}
	if _, err = db.SessionProgress("late", p.Snapshot); err == nil {
		t.Fatal("late request in frozen view")
	}
	if _, err = db.SessionProgress("b", p.Snapshot+2); err == nil {
		t.Fatal("future snapshot accepted")
	}
}
