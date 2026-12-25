package store

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

// One journal backs the alert, purpose breakdown, timeline, pinned comparison
// and follow-up. Keep the input synthetic and reopen it like a desktop restart.
func TestDailyEvidenceWorkflow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "day.db")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(path)
	check(err)
	defer func() {
		if db != nil {
			db.Close()
		}
	}()
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	at := now.UnixMilli()
	call := func(id string, delta int64) insight.Event {
		r := sampleStream(id, at+delta)
		r.Session = insight.Fingerprint("demo")
		r.Purpose = "ordinary"
		return r
	}
	ref := call("reference", -5000)
	check(db.write([]insight.Event{ref}))
	pin, err := db.SaveBaseline(0, "before", ref.ID)
	check(err)
	var events []insight.Event
	for i := range 3 {
		r := call(fmt.Sprint(i), int64(i)*100-500)
		r.Status = 502
		r.Wire.Attempts[0].Status = 502
		r.StreamEnd = insight.StreamFailed
		events = append(events, r)
	}
	check(db.write(events))
	panel, err := db.Alerts(0, now)
	check(err)
	if len(panel.Items) != 1 || panel.Items[0].Count != 3 || panel.Items[0].Request != "2" {
		t.Fatal(panel)
	}
	failed := panel.Items[0].Request
	before, err := db.Sessions(SessionQuery{Request: failed})
	check(err)
	if before.Total != 1 || before.Rows[0].Failed != 3 {
		t.Fatal(before)
	}
	key := before.Rows[0].Key
	check(db.RenameSession(key, "gateway check"))
	var noise []insight.Event
	for i := range 1010 {
		noise = append(noise, insight.Event{ID: fmt.Sprint("noise", i), Client: "other", Model: "different", Status: 200, At: at + int64(i)})
	}
	check(db.write(noise))
	ok := call("fixed", 2000)
	ok.Known = true
	ok.Input = 20
	ok.Output = 3
	helper := call("aux", 3000)
	helper.Purpose = "suggestion"
	helper.Session = ""
	helper.Parent = "unique"
	ok.Response = "unique"
	check(db.write([]insight.Event{ok, helper}))
	check(db.Close())
	db, err = Open(path)
	check(err)
	page, err := db.Activity(ActivityQuery{Outlet: true, WithPurposes: true, Session: key, Limit: 1})
	check(err)
	if page.Count != 6 || page.Rows[0].ID != "aux" || page.Rows[0].Session != key || page.Purposes["ordinary"] == nil || page.Purposes["suggestion"] == nil ||
		page.Purposes["ordinary"].Failures != 3 || page.Purposes["suggestion"].Count != 1 {
		t.Fatal(page)
	}
	saved, err := db.Sessions(SessionQuery{Search: "gateway check"})
	check(err)
	if saved.Total != 1 || saved.Rows[0].Key != key || saved.Rows[0].Tokens != 23 {
		t.Fatal(saved)
	}
	frozen, err := db.SessionCalls(key, before.Snapshot, 0)
	check(err)
	if len(frozen) != 4 {
		t.Fatal(len(frozen))
	}
	later, err := db.FollowUp(failed)
	check(err)
	if later.State != "completed" || later.Later == nil || later.Later.ID != "fixed" {
		t.Fatal(later)
	}
	result, err := db.CompareBaseline(pin, ref.ID, ok.ID)
	check(err)
	if result.Request != ok.ID || result.Difference.Changes != 0 {
		t.Fatal(result)
	}
}
