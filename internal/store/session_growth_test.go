package store

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func growthEvents(n int) []insight.Event {
	events := make([]insight.Event, n)
	for i := range events {
		e := pairEvent(fmt.Sprint(i+1), int64(20+20*i), int64(i), 0)
		e.Inbound.Messages = i
		e.Inbound.Total += i
		events[i] = e
	}
	return events
}

func TestSessionGrowthLong(t *testing.T) {
	events := growthEvents(1050)
	events[24].Inbound.Total += 1024
	events[24].Inbound.Results = 1024
	events[24].AccountRef = "private-account"
	events[24].Tools = []insight.Tool{{Name: "private-tool", Result: "private-digest"}}
	events[25].Cached = 26
	events[26].CacheReported = false
	events[27].Known = false
	events[28].Status = 499
	events[29].Inbound.Total = 1
	events[47].Inbound = nil
	events[49].Inbound = insight.Measure([]byte("{}"))
	events[50].DurationMS = 0
	db, key := recheckStore(t, events...)
	get := func(i int) GrowthPage {
		t.Helper()
		page, err := db.SessionGrowth(key, 1050, i)
		if err != nil || page.Start != (i-1)/24*24+1 || page.Snapshot != 1050 || page.Total != 1050 || page.Size != 24 || len(page.Points) != min(24, 1051-page.Start) {
			t.Fatal(page, err)
		}
		return page
	}
	first := get(1)
	if p := first.Points[0]; first.Previous != nil || p.Index != 1 || p.Gap != "first" || *p.Input != 0 || *p.Cached != 0 {
		t.Fatal(p)
	}
	second := get(48)
	r := second.Points
	if p := r[0]; p.Index != 25 || p.Change == nil || p.Change.Delta != 1025 || !p.HasTools || p.Change.Part != "results" || second.Previous.ID != "24" || p.Purpose != "ordinary" || p.Outcome != "success" {
		t.Fatal(p)
	}
	if r[1].Input != nil || r[1].Cached != nil || *r[2].Input != 26 || r[2].Cached != nil || r[3].Input != nil || r[4].Outcome != "canceled" || r[5].Gap != "missing" || r[5].Shape != nil {
		t.Fatal(r[:6])
	}
	if raw, err := json.Marshal(second); err != nil || strings.Contains(string(raw), "private") {
		t.Fatal(string(raw), err)
	}
	third := get(49)
	if p := third.Points; p[0].Gap != "previous_missing" || p[1].Gap != "version" || p[3].Gap != "timing" {
		t.Fatal(p[:4])
	}
	last := get(1050)
	if p := last.Points[len(last.Points)-1]; p.ID != "1050" || p.Change.Delta != 1 {
		t.Fatal(p)
	}
	review, err := db.SessionReview(key, 1050)
	if err != nil || *review.Context.Growth.Rise != *r[0].Change {
		t.Fatal(review.Context.Growth, err)
	}
}

func TestSessionGrowthOverlap(t *testing.T) {
	e := growthEvents(55)
	e[24].DurationMS = 65
	e[47].At = e[48].At
	db, key := recheckStore(t, e...)
	compared := 0
	for _, i := range []int{1, 25, 49} {
		page, err := db.SessionGrowth(key, 55, i)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range page.Points {
			overlap := p.Index >= 25 && p.Index <= 29 || p.Index >= 48 && p.Index <= 50
			if overlap != (p.Gap == "overlap") {
				t.Fatal(p)
			}
			if p.Change != nil {
				compared++
			}
		}
	}
	r, err := db.SessionReview(key, 55)
	if err != nil || compared != 46 || r.Context.Growth.Compared != compared {
		t.Fatal(compared, r.Context.Growth, err)
	}
}

func TestSessionGrowthSnapshot(t *testing.T) {
	e := growthEvents(3)
	e[0].Response = "parent"
	e[2].Session, e[2].Parent = "", "parent"
	db, key := recheckStore(t, e[0], e[2], e[1])
	for _, tc := range []struct {
		key      string
		snapshot int64
		index    int
	}{
		{"", 3, 1}, {"bad", 3, 1}, {key, 0, 1}, {key, 4, 1}, {key, 1, 0}, {key, 2, 3},
	} {
		if _, err := db.SessionGrowth(tc.key, tc.snapshot, tc.index); err == nil {
			t.Fatal(tc)
		}
	}
	for _, snap := range []int64{3, 2} {
		p, err := db.SessionGrowth(key, snap, 2)
		if err != nil || p.Total != int(snap) || p.Points[1].ID != fmt.Sprint(5-snap) {
			t.Fatal(p, err)
		}
	}
}

func BenchmarkSessionGrowthPage(b *testing.B) {
	db, err := Open(b.TempDir() + "/history")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	events := growthEvents(5000)
	if err = db.write(events); err != nil {
		b.Fatal(err)
	}
	key := insight.SessionKey(&events[0])
	if _, err = db.indexSessions(5000); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for range b.N {
		if _, err = db.SessionGrowth(key, 5000, 4700); err != nil {
			b.Fatal(err)
		}
	}
}
