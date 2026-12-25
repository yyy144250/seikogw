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
