package store

import (
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func healthFixture(t *testing.T) (*Store, time.Time, func(locator string) string) {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "calls"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, time.Date(2026, 5, 15, 12, 0, 0, 0, time.Local), func(locator string) string {
		t.Helper()
		p, err := db.ProjectIdentity("same", locator)
		if err != nil {
			t.Fatal(err)
		}
		key := uuid.NewString()
		if err = db.LinkProject("launcher:"+key, p, ""); err != nil {
			t.Fatal(err)
		}
		return key
	}
}

func TestProjectHealthIdentityAndBounds(t *testing.T) {
	db, now, bind := healthFixture(t)
	a, b := bind("one"), bind("two")
	p, err := db.ProjectHealth(now, 7)
	if err != nil || len(p.Rows) != 0 {
		t.Fatal(p, err)
	}
	w := p.Period
	var events []insight.Event
	add := func(key string, at, input int64) *insight.Event {
		e := sampleStream(uuid.NewString(), at)
		e.LauncherRevision, e.Input, e.Known = key, input, true
		events = append(events, e)
		return &events[len(events)-1]
	}
	add(a, w.Previous-1, 999)
	add(a, w.Previous, 10)
	add(b, w.From-1, 80)
	add(a, w.From, 60)
	add(b, w.Until-1, 20)
	add(a, w.Until, 999)
	add(a, w.From, 999).Path = "local"
	add(a, w.From, 999).Model = "test/test/0/0/seiko-check"
	add(a, w.From, 999).RelayOnly = true
	add("", w.From, 50).ProjectID = "010203040506"
	legacy := uuid.NewString()
	if err = db.LinkProject(legacy, "same", strings.Repeat("f", 40)); err != nil {
		t.Fatal(err)
	}
	add(b, w.From, 60).Task.ID = legacy
	add(bind("new"), w.From, 0).Known = false
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	r, err := db.ProjectHealth(now, 7)
	if err != nil || len(r.Rows) != 3 || r.Unassigned.After.Requests != 2 || r.Assigned.Before.Input != 90 || r.Assigned.After.Input != 80 || r.Assigned.Tokens != nil {
		t.Fatal(r, err)
	}
	x, y := r.Rows[0], r.Rows[1]
	if x.Key == y.Key || x.Tokens.Delta != 50 || y.Tokens.Delta != -60 || r.Rows[2].Tokens != nil {
		t.Fatal(r)
	}
	if err = db.RenameProject(x.Key, "renamed"); err != nil {
		t.Fatal(err)
	}
	renamed, err := db.ProjectHealth(now, 7)
	if err != nil || renamed.Rows[0].Key != x.Key || renamed.Rows[0].Label != "renamed / "+x.Key {
		t.Fatal(renamed, err)
	}
}
