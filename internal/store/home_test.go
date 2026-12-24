package store

import (
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestHomeSinglePassAndSnapshot(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "home"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2025, 3, 9, 15, 30, 0, 0, loc)
	load := func(snapshot, day int64, at time.Time) *HomeReport {
		t.Helper()
		r, err := db.HomeActivity(snapshot, day, at)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	empty := load(0, 0, now)
	if empty.Today.Summary.Requests != 0 || len(empty.Today.Series) != 23 || len(empty.Recent) != 0 || load(0, empty.Day, now) != nil {
		t.Fatal("idle day or DST boundary")
	}
	batch := []insight.Event{
		{ID: "later", At: now.AddDate(0, 0, -1).Add(time.Minute).UnixMilli(), Status: 200},
		{ID: "prior", At: now.AddDate(0, 0, -1).UnixMilli(), Status: 200, Known: true, Input: 3},
		{ID: "older", At: empty.Day, Status: 200, Client: "codex", LauncherRevision: "first", Model: "m"},
		{ID: "other", At: empty.Day + 1, Status: 200, Client: "claude", LauncherRevision: "different"},
		{ID: "relay", At: empty.Day + 2, Status: 200, RelayOnly: true, Input: 10000},
		{ID: "check", At: empty.Day + 3, Model: "peer/x/test/0/0/seiko-check", Status: 500},
		{ID: "canceled", At: empty.Day + 4, Status: 499},
		{ID: "missing", At: empty.Day + 5, Status: 200, StreamEnd: insight.MissingEnd},
	}
	for i := 1; i <= 1100; i++ {
		batch = append(batch, insight.Event{ID: "sample" + strconv.Itoa(i), At: empty.Day + int64(100+i), Client: "codex", Model: "m", Upstream: "target", LauncherRevision: "second", Known: true, Input: 5, Status: 200})
	}
	if err = db.write(batch); err != nil {
		t.Fatal(err)
	}
	r := load(0, empty.Day, now)
	u := r.Today.Summary
	if r.ActiveClients != 2 || u.Requests != 1104 || u.Canceled != 1 || u.Issues != 1 || u.Input != 5500 || r.Previous.Requests != 1 || r.Previous.Input != 3 || len(r.Today.Problems) != 1 || r.Today.Problems[0].ID != "missing" || len(r.Recent) != 8 || r.Recent[0].ID != "sample1100" || r.Today.Ranks["Target"][0].Requests != 1100 || len(r.Launches) != 2 || r.Launches[1].Key == "" || r.Launches[1].Key == r.Launches[0].Key || r.Launches[1].ID != "older" || r.Launches[0].ID != "sample1100" {
		t.Fatalf("%+v %+v", u, r.Launches)
	}
	if load(r.Snapshot, r.Day, now) != nil {
		t.Fatal("idle data recomputed")
	}
	if err = db.write([]insight.Event{{ID: "late", At: empty.Day + 6, Status: 429}}); err != nil {
		t.Fatal(err)
	}
	n := load(r.Snapshot, r.Day, now)
	if n.Today.Summary.Issues != 2 {
		t.Fatal(n.Today.Summary)
	}
	p, err := db.Activity(ActivityQuery{Snapshot: r.Snapshot, From: r.Day, Until: r.Until, Outlet: true})
	if err != nil || int64(p.Count) != u.Requests {
		t.Fatal(p.Count, err)
	}
	if load(n.Snapshot, n.Day, now.AddDate(0, 0, 1)).Today.Summary.Requests != 0 {
		t.Fatal("old data on new day")
	}
}
