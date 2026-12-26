package store

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestProjectFollowups(t *testing.T) {
	cut := time.Date(2026, 10, 1, 12, 0, 0, 0, time.Local)
	next := time.Date(2026, 10, 2, 0, 0, 0, 0, time.Local).UnixMilli()
	task := uuid.NewString()
	call := func(offset int64, size int) insight.Event {
		e := contextCheckEvent(strconv.FormatInt(offset, 10), cut.UnixMilli()+offset)
		e.Task.ID = task
		e.Inbound = &insight.Shape{Version: 1, Total: 2000, Messages: size, Other: 2000 - size}
		return e
	}
	db, key := recheckStore(t, call(-120, 1), call(-100, 80), call(-80, 100), call(-60, 120))
	label, err := db.ProjectIdentity("demo", "first")
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimPrefix(label, "demo / ")
	if err = db.LinkProject(task, label, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ProjectFollowups(label); err == nil {
		t.Fatal("accepted a label")
	}
	if out, err := db.ProjectFollowups(id); err != nil || len(out.Rows) != 0 {
		t.Fatal(out, err)
	}
	if _, err = db.StartContextCheck(key, "messages", cut); err != nil {
		t.Fatal(err)
	}
	if err = db.RenameSession(key, "复查"); err != nil {
		t.Fatal(err)
	}
	check := func(state string, events ...insight.Event) ProjectFollowup {
		t.Helper()
		if len(events) > 0 {
			if err := db.write(events); err != nil {
				t.Fatal(err)
			}
		}
		out, err := db.ProjectFollowups(id)
		if err != nil || out.Truncated || len(out.Rows) != 1 {
			t.Fatal(out, err)
		}
		x := out.Rows[0]
		if x.State != state || x.Key != key || x.Name != "复查" || x.CutAt != cut.UnixMilli() || x.Target != "messages" || x.Limited {
			t.Fatal(x)
		}
		return x
	}
	before := FollowupWindow{3, 100, cut.UnixMilli() - 60}
	if x := check("waiting"); x.Before != before || x.After.Samples != 0 {
		t.Fatal(x)
	}
	if x := check("waiting", call(60, 50), call(40, 40), call(80, 60), call(100, 1), call(120, 1), call(140, 1)); x.After != (FollowupWindow{3, 50, cut.UnixMilli() + 80}) || x.Recent.Samples != 0 {
		t.Fatal(x)
	}

	// The next local midnight is less than 24 hours after the initial window.
	d := next - cut.UnixMilli()
	bad := []insight.Event{call(d+60, 1), call(d+80, 1), call(d+100, 1), call(d+120, 1), call(d+140, 1), call(d+160, 1), call(d+180, 1), call(d+180, 2)}
	bad[0].SourceKind = "subscription"
	bad[1].Known = false
	bad[2].Inbound.Version = 0
	bad[3].Inbound.Other++
	bad[4].AccountRef = "different"
	bad[5].Purpose = "title"
	bad[7].ID = "overlap"
	if x := check("waiting", append(bad, call(d+40, 90), call(d, 80))...); x.Recent != (FollowupWindow{2, 85, next + 40}) {
		t.Fatal(x)
	}
	if x := check("sustained", call(d+200, 100)); x.Before != before || x.Recent != (FollowupWindow{3, 90, next + 200}) {
		t.Fatal(x)
	}
	if x := check("rebounded", call(d+220, 110)); x.Recent.MeanBytes != 100 || x.After.MeanBytes != 50 {
		t.Fatal(x)
	}
	if old, err := db.CostCheck(key); err != nil || old.State != "ready" || old.After.Samples != 3 || old.After.Overflow != 7 || old.After.Context.Messages != 150 {
		t.Fatal(old, err)
	}
	if x := check("changed", call(-65, 60)); x.Before.Samples+x.After.Samples+x.Recent.Samples != 0 {
		t.Fatal(x)
	}
	if err = db.ClearCostCheck(key, cut.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if out, err := db.ProjectFollowups(id); err != nil || len(out.Rows) != 0 {
		t.Fatal(out, err)
	}
}

func TestProjectFollowupsMixedMembership(t *testing.T) {
	root := contextCheckEvent("root", 10)
	root.Response = "response"
	db, key := recheckStore(t, root)
	a, err := db.ProjectIdentity("demo", "first")
	if err != nil {
		t.Fatal(err)
	}
	b, err := db.ProjectIdentity("demo", "second")
	if err != nil {
		t.Fatal(err)
	}
	link := func(id, label string) {
		t.Helper()
		if _, err := db.db.Exec("INSERT OR REPLACE INTO project_links VALUES(?,?,'')", "session:"+id, label); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(label string, n int) {
		t.Helper()
		out, err := db.ProjectFollowups(strings.TrimPrefix(label, "demo / "))
		if err != nil || out.Truncated || len(out.Rows) != n {
			t.Fatal(out, err)
		}
	}
	link("root", a)
	if _, err = db.StartContextCheck(key, "tools", time.UnixMilli(50)); err != nil {
		t.Fatal(err)
	}
	expect(a, 1)
	expect(b, 0)
	child := contextCheckEvent("child", 100)
	child.Session, child.Parent = "", root.Response
	if err = db.write([]insight.Event{child}); err != nil {
		t.Fatal(err)
	}
	expect(a, 0)
	link("child", b)
	expect(a, 0)
	expect(b, 0)
	link("child", a)
	expect(a, 1)
	link("root", b)
	expect(a, 0)
	link("child", b)
	expect(b, 1)
}

func TestProjectFollowupsLimits(t *testing.T) {
	task := uuid.NewString()
	base := contextCheckEvent("first", 10)
	base.Task.ID = task
	db, key := recheckStore(t, base)
	label, err := db.ProjectIdentity("demo", "project")
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimPrefix(label, "demo / ")
	if err = db.LinkProject(task, label, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = db.StartContextCheck(key, "total", time.UnixMilli(100)); err != nil {
		t.Fatal(err)
	}
	events := make([]insight.Event, followupCalls)
	for i := range events {
		events[i] = base
		events[i].ID = strconv.Itoa(i)
		events[i].At = 200 + int64(i)*20
	}
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	if out, err := db.ProjectFollowups(id); err != nil || !out.Truncated || len(out.Rows) != 0 {
		t.Fatal(out, err)
	}
	for i := range followupRows + 1 {
		e := base
		e.ID = "marker" + strconv.Itoa(i)
		e.Session = e.ID
		if err = db.write([]insight.Event{e}); err != nil {
			t.Fatal(err)
		}
		if _, err = db.StartContextCheck(insight.SessionKey(&e), "total", time.UnixMilli(200+int64(i))); err != nil {
			t.Fatal(err)
		}
	}
	out, err := db.ProjectFollowups(id)
	if err != nil || !out.Truncated || len(out.Rows) != followupRows || out.Rows[0].CutAt != 200+followupRows {
		t.Fatal(out, err)
	}
}

func TestProjectFollowupsSubscription(t *testing.T) {
	task := uuid.NewString()
	call := func(at int64) insight.Event {
		e := contextCheckEvent(strconv.FormatInt(at, 10), at)
		e.Task.ID = task
		e.Client, e.Provider, e.SourceKind, e.AccountRef = "codex-login", -2, "subscription", ""
		return e
	}
	db, key := recheckStore(t, call(10), call(30), call(50))
	label, err := db.ProjectIdentity("demo", "project")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.LinkProject(task, label, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = db.StartContextCheck(key, "tools", time.UnixMilli(100)); err != nil {
		t.Fatal(err)
	}
	const later = 48 * 60 * 60 * 1000
	if err = db.write([]insight.Event{call(120), call(140), call(160), call(later), call(later + 20), call(later + 40)}); err != nil {
		t.Fatal(err)
	}
	out, err := db.ProjectFollowups(strings.TrimPrefix(label, "demo / "))
	if err != nil || len(out.Rows) != 1 {
		t.Fatal(out, err)
	}
	x := out.Rows[0]
	if !x.Limited || x.State != "no_drop" || x.Before.MeanBytes != 2 || x.After.MeanBytes != 2 || x.Recent.MeanBytes != 2 {
		t.Fatal(x)
	}
}
