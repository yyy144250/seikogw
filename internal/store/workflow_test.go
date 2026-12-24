package store

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/trace"
	"path/filepath"
	"testing"
)

func TestReturnFromIncident(t *testing.T) {
	path := filepath.Join(t.TempDir(), "evidence.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	rows := []insight.Event{}
	for i, id := range []string{"normal", "interrupted", "limited", "auth", "fallback", "recovered"} {
		e := sampleStream(id, int64(10+i*100))
		e.Generation = insight.GenStop
		e.Wire.OutputLimit = "4096"
		switch id {
		case "interrupted":
			e.StreamEnd = insight.MissingEnd
			e.Generation = ""
		case "limited":
			e.Generation = insight.GenTruncated
		case "auth":
			e.Status = 401
			e.Wire.Attempts[0].Status = 401
			e.Generation = ""
			e.StreamEnd = insight.Uncertain
		case "fallback":
			e.Protocol = "/v1/chat/completions"
			e.Attempts = 2
			e.Wire.Attempts[0].Status = 405
			e.Wire.Attempts = append(e.Wire.Attempts, trace.Attempt{Protocol: e.Protocol, Status: 200, Fallback: true, Effort: "high"})
		}
		rows = append(rows, e)
	}
	if err := db.write(rows[:5]); err != nil {
		t.Fatal(err)
	}
	if f, err := db.FollowUp("interrupted"); err != nil || f.State == "completed" {
		t.Fatal(f, err)
	}
	if err := db.write(rows[5:]); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q := Scope{Until: 1000}
	r, err := db.Diagnose(q)
	if err != nil || r.Count < 3 {
		t.Fatal(r, err)
	}
	for _, id := range []string{"interrupted", "limited", "auth"} {
		f, err := db.FollowUp(id)
		if err != nil || f.State != "completed" {
			t.Fatal(id, f, err)
		}
	}
	p, err := db.Portfolio(q)
	if err != nil || p.Summary.Requests != 6 || p.Summary.Truncated != 1 || p.Summary.Fallbacks != 1 {
		t.Fatal(p.Summary, err)
	}
}

func TestWorkspaceConcurrentReports(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "concurrent.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 40; i++ {
			e := sampleStream(fmt.Sprint(i), int64(i+1))
			if err := db.write([]insight.Event{e}); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for i := 0; i <= 20; i++ {
		if i == 20 {
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		}
		p, err := db.Portfolio(Scope{Until: 100})
		if err != nil {
			t.Fatal(err)
		}
		if i == 20 && p.Summary.Requests != 40 {
			t.Fatal(p.Summary)
		}
		for _, s := range [][]metering.Slice{p.Series, p.Projects, p.Ranks["Target"]} {
			var total int64
			for _, row := range s {
				total += row.Requests
			}
			if total != p.Summary.Requests {
				t.Fatalf("ranked %d of %d", total, p.Summary.Requests)
			}
		}
	}
}
