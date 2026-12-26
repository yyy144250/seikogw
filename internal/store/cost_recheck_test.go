package store

import (
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func recheckCall(id string, at, input, read int64, results int) insight.Event {
	e := pairEvent(id, at, input, read)
	e.Inbound.Results = results
	e.Inbound.Other -= results
	e.Priced = true
	e.Price = insight.Price{Input: 10, Cache: 1, Output: 20}
	e.Cost = e.Price.Estimate(input, read, 0)
	return e
}

func recheckStore(t *testing.T, events ...insight.Event) (*Store, string) {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "history"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	return db, insight.SessionKey(&events[0])
}

func TestCostRecheckFixedWindows(t *testing.T) {
	const cut = 200
	other := recheckCall("other", 120, 1, 1, 0)
	other.Model = "another"
	root := recheckCall("root", 140, 3000, 600, 30)
	root.Response = "parent"
	db, key := recheckStore(t,
		recheckCall("old", 10, 9, 0, 100),
		recheckCall("b", 80, 2000, 200, 0),
		recheckCall("a", 40, 1000, 1000, 60),
		other, root)
	start, err := db.CostRecheck(key, 0, cut)
	if err != nil || start.State != "waiting" || start.Latest != start.Snapshot || start.Snapshot != 5 {
		t.Fatal(err, start)
	}
	child := recheckCall("child", 220, 1000, 1000, 100)
	child.Session, child.Parent = "", root.Response
	device := recheckCall("unrelated", 220, 10, 0, 0)
	device.OriginDevice = "other"
	if err = db.write([]insight.Event{
		recheckCall("overflow", 300, 1, 1, 0),
		recheckCall("f", 280, 200, 0, 0),
		recheckCall("e", 260, 800, 0, 50),
		child, device,
	}); err != nil {
		t.Fatal(err)
	}
	r, err := db.CostRecheck(key, start.Snapshot, cut)
	if err != nil || r.State != "ready" || r.Snapshot != start.Snapshot || r.Latest != 10 || r.Limited {
		t.Fatal(err, r)
	}
	for _, test := range []struct {
		w                           CostWindow
		ids                         []string
		excluded                    int
		input, results, ratio, cost float64
	}{
		{r.Before, []string{"a", "b", "root"}, 1, 2000, 30, 0.3, 0.0146},
		{r.After, []string{"child", "e", "f"}, 0, 2000.0 / 3, 50, 0.5, 0.011 / 3},
	} {
		w := test.w
		if !slices.Equal(w.IDs, test.ids) || w.Samples != 3 || w.Excluded != test.excluded || w.Overflow != 1 ||
			w.MeanInput != test.input || w.MeanResultBytes != test.results || w.CacheRatio == nil || *w.CacheRatio != test.ratio ||
			w.MeanCost == nil || math.Abs(*w.MeanCost-test.cost) > 1e-12 {
			t.Fatal(w)
		}
		for _, id := range w.IDs {
			page, err := db.Activity(ActivityQuery{Session: key, Snapshot: r.Latest, ID: id, Limit: 1})
			if err != nil || page.Count != 1 || page.Rows[0].ID != id {
				t.Fatal(err, page)
			}
		}
	}
}

func TestCostRecheckBoundaries(t *testing.T) {
	call := func(id string, at int64) insight.Event { return recheckCall(id, at, 10, 0, 0) }
	outer := call("outer", 50)
	outer.DurationMS = 50.5
	db, key := recheckStore(t,
		call("before", 1), outer, call("nested", 60), call("also nested", 90),
		call("same", 120), call("same too", 120), call("at cut", 190))
	start, err := db.CostRecheck(key, 0, 200)
	if err != nil || start.State != "waiting" || !slices.Equal(start.Before.IDs, []string{"before"}) || start.Before.Excluded != 6 {
		t.Fatal(err, start)
	}
	crossing := call("crossing", 180)
	crossing.DurationMS = 50.8
	background := call("background", 255)
	background.Purpose = "title"
	events := []insight.Event{
		call("late", 150), crossing, call("boundary", 200), call("during", 220), call("last millisecond", 230),
		call("overlap", 250), background, call("tie", 280), call("tied", 280),
		call("missing duration", 300), call("no meter", 320), call("bad meter", 340),
		call("wrong account", 360), call("other purpose", 380), call("incomplete", 400),
	}
	events[9].DurationMS = 0
	events[10].Known = false
	events[11].Audit = &insight.Audit{Invalid: true}
	events[12].AccountRef = "other"
	events[13].Purpose = "subagent"
	events[14].StreamEnd = insight.MissingEnd
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	check := func(state string) CostRecheck {
		t.Helper()
		r, err := db.CostRecheck(key, start.Snapshot, 200)
		if err != nil || r.State != state {
			t.Fatal(err, r)
		}
		return r
	}
	if r := check("waiting"); r.After.Excluded != len(events) || r.Before.Excluded != 6 ||
		r.After.ExcludedBy != (Exclusions{Timing: 9, Purpose: 1, Conditions: 1, Evidence: 4}) {
		t.Fatal(r)
	}
	if err = db.write([]insight.Event{call("after", 430)}); err != nil {
		t.Fatal(err)
	}
	if r := check("ready"); !slices.Equal(r.After.IDs, []string{"after"}) || r.After.CacheRatio == nil || *r.After.CacheRatio != 0 {
		t.Fatal(r)
	}
	if err = db.write([]insight.Event{call("late overlap", 5)}); err != nil {
		t.Fatal(err)
	}
	if r := check("changed"); r.Before.Samples != 0 || r.After.Samples != 0 {
		t.Fatal(r)
	}
}

func TestCostRecheckMembership(t *testing.T) {
	root := recheckCall("root", 1, 10, 0, 0)
	root.Response = "known"
	child := recheckCall("child", 20, 20, 0, 0)
	child.Session, child.Parent = "", "known"
	orphan := recheckCall("orphan", 40, 30, 0, 0)
	orphan.Session, orphan.Parent = "", "absent"
	db, key := recheckStore(t, root, child, orphan)
	start, err := db.CostRecheck(key, 0, 60)
	if err != nil || start.Before.Samples != 2 {
		t.Fatal(err, start)
	}
	// One old member leaves while another joins, preserving the count.
	duplicate := recheckCall("duplicate", 80, 40, 0, 0)
	duplicate.Response, duplicate.Session = "known", "different"
	parent := recheckCall("parent", 100, 50, 0, 0)
	parent.Response = "absent"
	if err = db.write([]insight.Event{duplicate, parent}); err != nil {
		t.Fatal(err)
	}
	if r, err := db.CostRecheck(key, start.Snapshot, 60); err != nil || r.State != "changed" || r.Before.Samples != 0 || r.After.Samples != 0 {
		t.Fatal(err, r)
	}
}

func TestCostRecheckUnavailable(t *testing.T) {
	e := recheckCall("unknown account", 1, 10, 0, 0)
	e.AccountRef = ""
	db, key := recheckStore(t, e)
	if r, err := db.CostRecheck(key, 0, 100); err != nil || r.State != "unavailable" || r.Before.Excluded != 1 {
		t.Fatal(err, r)
	}
	for _, q := range []struct {
		key           string
		snapshot, cut int64
	}{{"", 0, 10}, {key, -1, 10}, {key, 2, 10}, {key, 0, 0}} {
		if _, err := db.CostRecheck(q.key, q.snapshot, q.cut); err == nil {
			t.Fatal(q)
		}
	}
}

func TestCostRecheckAcrossPages(t *testing.T) {
	events := make([]insight.Event, 1050)
	for i := range events {
		events[i] = recheckCall(strconv.Itoa(i), int64(i+1)*20, 10, 0, 0)
		if i >= 500 && i < 550 {
			events[i].Purpose = "title"
		}
	}
	db, key := recheckStore(t, events...)
	r, err := db.CostRecheck(key, 525, 10515)
	if err != nil || r.State != "ready" || !slices.Equal(r.Before.IDs, []string{"497", "498", "499"}) ||
		!slices.Equal(r.After.IDs, []string{"550", "551", "552"}) || r.Before.Excluded != 25 ||
		r.After.Excluded != 25 || r.Before.Overflow != 497 || r.After.Overflow != 497 {
		t.Fatal(err, r)
	}
}

func TestCostRecheckOptionalMetrics(t *testing.T) {
	for _, change := range []string{"price", "unpriced", "mismatch", "missing cache", "native", "builtin"} {
		t.Run(change, func(t *testing.T) {
			a := recheckCall("before", 1, 100, 50, 9)
			b := recheckCall("after", 50, 200, 0, 0)
			c := recheckCall("also", 70, 400, 100, 60)
			native := change == "native" || change == "builtin"
			switch change {
			case "price":
				b.Price.Cache++
			case "unpriced":
				b.Priced = false
			case "mismatch":
				b.Cost++
			case "missing cache":
				b.CacheReported = false
			default:
				for _, e := range []*insight.Event{&a, &b, &c} {
					e.Client, e.CodexBuiltin = "codex-login", change == "builtin"
					e.Provider, e.SourceKind, e.AccountRef = -2, "subscription", ""
				}
			}
			db, key := recheckStore(t, a)
			d := b
			d.ID, d.At, d.AccountRef = "other account", 90, "different"
			if err := db.write([]insight.Event{b, c, d}); err != nil {
				t.Fatal(err)
			}
			r, err := db.CostRecheck(key, 1, 30)
			if err != nil || r.State != "ready" || r.Limited != native || r.Before.Samples != 1 || r.After.Samples != 2 ||
				r.After.Excluded != 1 || r.Before.MeanCost != nil || r.After.MeanCost != nil ||
				r.After.MeanInput != 300 || r.After.MeanResultBytes != 30 ||
				(r.Before.CacheRatio == nil) != native || (r.After.CacheRatio == nil) != (native || change == "missing cache") {
				t.Fatal(err, r)
			}
		})
	}
}

func TestCostRecheckContextWindows(t *testing.T) {
	makeCall := func(id string, at int64, body string) insight.Event {
		e := recheckCall(id, at, 500, 100, 0)
		e.Inbound = insight.Measure([]byte(body))
		return e
	}
	a := makeCall("a", 10, `{"instructions":"abc","tools":[],"input":"demo"}`)
	b := makeCall("b", 30, `{"input":[{"type":"shell_call_output","output":"text"}]}`)
	c := makeCall("c", 230, `{"input":"next"}`)
	db, key := recheckStore(t, a, b)
	start, err := db.CostRecheck(key, 0, 100)
	if err != nil || start.State != "waiting" || start.Before.Context == nil || start.After.Context != nil {
		t.Fatal(err, start)
	}
	old := makeCall("old", 200, `{"input":"old version"}`)
	old.Inbound.Version = 0
	if err := db.write([]insight.Event{old, c}); err != nil {
		t.Fatal(err)
	}
	r, err := db.CostRecheck(key, start.Snapshot, 100)
	if err != nil || r.State != "ready" || r.Before.Samples != 2 || r.After.Samples != 1 || r.After.ExcludedBy.Classification != 1 {
		t.Fatal(err, r)
	}
	x, y := r.Before.Context, r.After.Context
	if x == nil || y == nil || *start.Before.Context != *x || x.Total != int64(a.Inbound.Total+b.Inbound.Total) || x.Results != int64(b.Inbound.Results) || x.Messages != 6 || x.Instructions != 5 || x.Tools != 2 || y.Results != 0 || y.Messages != 6 || r.After.LegacyContext {
		t.Fatal(x, y)
	}
	// Reject an invalid partition for all metrics, including mean tool result size.
	broken := makeCall("broken", 260, `{"input":"x"}`)
	broken.Inbound.Other++
	if err = db.write([]insight.Event{broken}); err != nil {
		t.Fatal(err)
	}
	r, err = db.CostRecheck(key, start.Snapshot, 100)
	if err != nil || r.After.Samples != 1 || r.After.ExcludedBy.Evidence != 1 || r.After.Context == nil || r.Before.Context == nil || r.After.MeanInput != 500 {
		t.Fatal(err, r)
	}
	var w CostWindow
	w.measure([]*insight.Event{&old}, old.Price, true)
	if !w.LegacyContext || w.Context == nil || w.MeanCost != nil || w.CacheRatio != nil {
		t.Fatal(w)
	}
}

func TestCostRecheckUpgrade(t *testing.T) {
	old := recheckCall("old", 10, 100, 0, 0)
	db, key := recheckStore(t, old)
	start, err := db.CostRecheck(key, 0, 100)
	if err != nil || !start.Before.LegacyContext {
		t.Fatal(err, start)
	}
	next := recheckCall("new", 200, 100, 0, 0)
	next.Inbound = insight.Measure([]byte(`{"input":"ok"}`))
	if err = db.write([]insight.Event{next}); err != nil {
		t.Fatal(err)
	}
	r, err := db.CostRecheck(key, start.Snapshot, 100)
	if err != nil || r.State != "waiting" || r.After.ExcludedBy.Classification != 1 || r.After.Samples != 0 {
		t.Fatal(err, r)
	}
	refreshed, err := db.CostRecheck(key, 0, 300)
	if err != nil || refreshed.Before.Samples != 1 || refreshed.Before.LegacyContext || refreshed.Before.IDs[0] != "new" {
		t.Fatal(err, refreshed)
	}
}
