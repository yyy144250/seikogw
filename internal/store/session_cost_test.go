package store

import (
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
)

// The most expensive request is outside both the first timeline and usage page.
func mixedSession(t *testing.T) (*Store, string, int64) {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "history"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	write := int64(50)
	events := []insight.Event{
		{ID: "root", Session: "same", Client: "codex", At: 1, Response: "r", Model: "entry", Upstream: "m", Purpose: "ordinary", Attempts: 2, Status: 200, Known: true, Input: 1000, Cached: 800, CacheReported: true, CacheWrite: &write, Output: 200, Reasoning: 80, Priced: true, Price: insight.Price{Input: 10, Cache: 1, Output: 20}, Cost: 0.0068},
		{ID: "child", Parent: "r", Response: "s", Client: "codex", At: 2, Model: "entry", Purpose: "title", Attempts: 1, Status: 200, StreamEnd: insight.MissingEnd, Known: true, Input: 2, Output: 3},
		{ID: "grandchild", Parent: "s", Client: "codex", At: 3, Attempts: 1, Status: 499, Known: true, Input: 1, SourceKind: "subscription", Priced: true, Cost: 900},
		{ID: "other-device", Session: "same", Client: "codex", At: 4, OriginDevice: "another", Response: "r", Known: true, Input: 999999},
		{ID: "failed", Client: "codex", Session: "same", At: 5, Attempts: 1, Status: 200, Generation: insight.GenTruncated},
	}
	for i := range 1010 {
		events = append(events, insight.Event{ID: fmt.Sprint(i), Client: "codex", Session: "noise", At: 100 + int64(i)})
	}
	for i := range 33 {
		events = append(events, insight.Event{ID: fmt.Sprintf("sub-%d", i), Client: "codex", Session: "same", Model: "entry", Upstream: fmt.Sprintf("m%d", i%8), Purpose: "suggestion", Provider: -2, At: 2000 + int64(i), Status: 200, Attempts: 1, Known: true, Input: 100, CacheReported: true, Cached: 30})
	}
	if err = db.write(events); err != nil {
		t.Fatal(err)
	}
	list, err := db.Sessions(SessionQuery{Request: "grandchild"})
	if err != nil || list.Total != 1 || list.Rows[0].Count != 37 {
		t.Fatal(err, list)
	}
	return db, list.Rows[0].Key, list.Snapshot
}

func TestSessionCostSnapshot(t *testing.T) {
	db, key, snap := mixedSession(t)
	review := func(s int64) SessionReview {
		r, err := db.SessionReview(key, s)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := review(snap)
	x := r.Totals
	if b := r.Billing; b.Cache.Input != 4300 || b.Cache.Read != 1790 || b.Input.Amount != 0.002 || b.Read.Amount != 0.0008 || b.Output.Amount != 0.004 || b.Unexplained != 0 || b.NoPrice != 1 {
		t.Fatal(b)
	}
	if x.Requests != 37 || r.Attempts != 38 || x.Known != 36 || r.Unmetered != 1 || x.Priced != 1 || x.Subscription != 34 || r.Unpriced != 2 || x.Cost != 0.0068 || x.Input+x.Output != 4506 || r.Subscription.Input != 3301 || r.Subscription.Cost != 0 || r.Failures != 1 || r.Unconfirmed != 1 || r.Canceled != 1 || r.PeakID != "root" {
		t.Fatal(r)
	}
	if err := db.write([]insight.Event{{ID: "late", Client: "codex", Session: "same", At: 2, Status: 401, Attempts: 1}}); err != nil {
		t.Fatal(err)
	}
	next := review(0)
	if next.Failures != 2 || next.Totals.Requests != 38 || next.Revision == r.Revision || !reflect.DeepEqual(r, review(snap)) {
		t.Fatal(next)
	}
	if db.LinkSession(key, snap, r.Revision, "") == nil {
		t.Fatal("a stale session was editable")
	}
}

func TestSessionGroupDrilldown(t *testing.T) {
	db, key, snap := mixedSession(t)
	r, err := db.SessionReview(key, snap)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.write([]insight.Event{{ID: "late", Client: "codex", Session: "same", At: 2, Status: 401, Attempts: 1}}); err != nil {
		t.Fatal(err)
	}
	if len(r.Groups) != 6 || r.Groups["purpose:tokens"][0].Key != "suggestion" || r.Groups["purpose:cost"][0].Key != "ordinary" {
		t.Fatal(r.Groups)
	}
	for _, dim := range []string{"purpose", "model", "result"} {
		for _, metric := range []string{"tokens", "cost"} {
			name := dim + ":" + metric
			t.Run(name, func(t *testing.T) {
				seen := map[string]bool{}
				var combined metering.Totals
				var share float64
				var unknown, other bool
				for _, g := range r.Groups[name] {
					if g.Key == "entry" {
						t.Fatal("entry alias presented as observed model")
					}
					if g.Other {
						other = true
					} else if g.Key == "" {
						unknown = true
						if g.Totals.Requests != 3 {
							t.Fatal(g)
						}
					}
					if g.Share == nil {
						t.Fatal(g)
					}
					share += *g.Share
					mergeSessionTotals(&combined, g.Totals)
					q := ActivityQuery{Session: key, Snapshot: snap, Limit: 7, SessionGroup: &SessionMatch{Dimension: dim, Key: g.Key, Exclude: g.Exclude}}
					for q.Offset < int(g.Totals.Requests) {
						p, err := db.Activity(q)
						if err != nil || p.Totals != g.Totals || len(p.Rows) == 0 {
							t.Fatal(err, g, p.Totals)
						}
						for _, e := range p.Rows {
							if seen[e.ID] || e.Session != key || e.ID == "late" || e.ID == "other-device" {
								t.Fatal(e.ID)
							}
							seen[e.ID] = true
						}
						q.Offset += len(p.Rows)
					}
				}
				if len(seen) != 37 || combined != r.Totals || math.Abs(share-1) > 1e-12 || dim == "model" && (!unknown || !other) {
					t.Fatal(len(seen), combined, share)
				}
			})
		}
	}
	for _, q := range []ActivityQuery{
		{SessionGroup: &SessionMatch{Dimension: "model"}},
		{Session: key, SessionGroup: &SessionMatch{Dimension: "result"}},
		{Session: key, Snapshot: snap, SessionGroup: &SessionMatch{Dimension: "unsupported"}},
	} {
		if _, err := db.Activity(q); err == nil {
			t.Fatal("unscoped drilldown", q)
		}
	}
}
