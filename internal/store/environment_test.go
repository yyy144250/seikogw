package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
)

func TestBaselineComparison(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().Add(-time.Minute).UnixMilli()
	base := sampleStream("first", now)
	base.Upstream = "resolved"
	id, err := s.SaveBaseline(0, "sample", base.ID)
	if err == nil {
		t.Fatal("accepted missing request")
	}
	if err = s.write([]insight.Event{base}); err != nil {
		t.Fatal(err)
	}
	id, err = s.SaveBaseline(0, "sample", base.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.CompareBaseline(id, base.ID, ""); err != nil || got.Request != "" {
		t.Fatal(got, err)
	}
	wired := sampleStream("bridge", now+500)
	wired.Upstream = "resolved"
	wired.Protocol = "/v1/chat/completions"
	wired.Wire.Attempts[0].Status = 405
	wired.Wire.Add(trace.Attempt{Protocol: wired.Protocol, Effort: "high", Status: 200, Fallback: true})
	wired.Attempts = 2
	loss := sampleStream("lost", now+900)
	loss.Wire.Attempts[0].Effort = "unset"
	other := sampleStream("peer", now+1000)
	other.OriginDevice = "different"
	unknown := sampleStream("gap", now+1200)
	unknown.Wire.Truncated = true
	unknown.Model = "different"
	if err = s.write([]insight.Event{wired, loss, other, unknown}); err != nil {
		t.Fatal(err)
	}
	if r, err := s.CompareBaseline(id, base.ID, wired.ID); err != nil || r.Difference.Changes != 2 || r.Difference.Signal != "" {
		t.Fatal(r, err)
	}
	if r, err := s.CompareBaseline(id, base.ID, ""); err != nil || r.Request != loss.ID || r.Difference.Signal == "" {
		t.Fatal(r, err)
	}
	if r, err := s.CompareBaseline(id, base.ID, unknown.ID); err != nil || r.Difference.Signal != "" || r.Difference.Gaps == 0 {
		t.Fatal(r, err)
	}
	if _, err := s.CompareBaseline(id, other.ID, ""); err == nil {
		t.Fatal("stale client compared wrong reference")
	}
}

func TestBaselineWindows(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := sampleStream("a", 1000)
	b := sampleStream("b", 1100)
	b.Known = true
	b.Input = 100
	b.Cached = 80
	boundary := sampleStream("start", 1001)
	boundary.FirstMS = 12
	boundary.Known = true
	boundary.Input = 100
	bad := sampleStream("unknown", 1100)
	bad.StreamEnd = insight.MissingEnd
	unrelated := sampleStream("other", 1050)
	unrelated.AccountRef = "different"
	title := sampleStream("helper", 1050)
	title.Purpose = "title"
	if err = s.write([]insight.Event{a, b, boundary, bad, unrelated, title}); err != nil {
		t.Fatal(err)
	}
	id, err := s.SaveBaseline(0, "a", a.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, reverse := range []bool{false, true} {
		if reverse {
			a, b = b, a
			id, err = s.SaveBaseline(id, "b", a.ID)
			if err != nil {
				t.Fatal(err)
			}
		}
		r, err := s.BaselineMetrics(id, a.ID, b.ID)
		if err != nil {
			t.Fatal(err)
		}
		x, y := r.Base, r.Selected
		if reverse {
			x, y = y, x
		}
		if x.Data.Requests != 1 || y.Data.Requests != 3 || y.Data.Completed != 2 || y.Data.FirstSamples != 1 || y.Data.P50 != 12 || y.CacheInput != 100 || y.CacheRead != 80 || x.Until != y.From || len(r.Notes) == 0 {
			t.Fatalf("%+v %+v", x, y)
		}
	}
}
