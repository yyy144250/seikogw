package store

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestDailyOpportunities(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "day"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 3, 8, 12, 0, 0, 0, time.FixedZone("east", 8*3600))
	start := Today(now).From
	tool := []insight.Tool{{ID: "tool", Result: "digest", Bytes: 7000}}
	e := pairEvent("previous-day", start-100, 30000, 0)
	e.Session, e.Tools = "overnight", tool
	events := []insight.Event{e}
	e.At, e.ID = start, "today-only"
	events = append(events, e)
	// The second event in this pair inherits its session via a parent.
	first := pairEvent("first", start, 6000, 5000)
	first.Session, first.Response = "growth", "parent"
	next := pairEvent("next", start+20, 13000, 5000)
	next.Session, next.Parent = "", "parent"
	events = append(events, next, first)
	for i := 0; i < 6; i++ {
		a := pairEvent(fmt.Sprintf("a%d", i), start+100, int64(4300-500*i), 0)
		a.Session, a.Tools = fmt.Sprint(i), tool
		b := a
		b.ID, b.At = fmt.Sprintf("b%d", i), a.At+100
		events = append(events, a, b)
	}
	future := e
	future.ID, future.At = "future", now.UnixMilli()+1
	events = append(events, future)
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	snap, err := db.ActivitySnapshot()
	if err != nil {
		t.Fatal(err)
	}
	old, err := db.DailySpend(now, snap)
	if err != nil {
		t.Fatal(err)
	}
	if len(old.Opportunities) != 4 || len(old.Sessions.Tokens) != 5 {
		t.Fatal(old.Opportunities, old.Sessions)
	}
	for i, tip := range old.Opportunities {
		if tip.Session != old.Sessions.Tokens[i+1].Kind {
			t.Fatal(tip)
		}
		r := tip.Opportunity
		if i == 0 {
			if r.Kind != "input_growth" || r.ID != "next" || r.PreviousID != "first" {
				t.Fatal(r)
			}
		} else if r.Kind != "tool_carry" || r.Bytes != 7000 || r.Hits != 1 {
			t.Fatal(r)
		}
		for _, id := range []string{r.ID, r.PreviousID} {
			page, err := db.Activity(ActivityQuery{ID: id, Session: tip.Session, Snapshot: snap, From: start, Until: now.UnixMilli() + 1, Outlet: true})
			if err != nil || page.Count != 1 {
				t.Fatal(id, page.Count, err)
			}
		}
	}
	// A later insert may change today's report, never a frozen one.
	e.At, e.ID = start+500, "arrived-late"
	if err = db.write([]insight.Event{e}); err != nil {
		t.Fatal(err)
	}
	pinned, err := db.DailySpend(now, snap)
	if err != nil || !reflect.DeepEqual(pinned, old) {
		t.Fatal(pinned.Opportunities, err)
	}
	latest, err := db.DailySpend(now, snap+1)
	if err != nil || len(latest.Opportunities) != 5 || latest.Opportunities[0].Opportunity.ID != e.ID {
		t.Fatal(latest.Opportunities, err)
	}
}
