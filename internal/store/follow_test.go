package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func sampleStream(id string, at int64) insight.Event {
	yes := true
	return insight.Event{Client: "codex", LauncherRevision: "rev", ExpectedModel: "group/x", Provider: 1, AccountRef: "1/1", SourceKind: "api", Model: "group/x", Path: "/v1/responses", Protocol: "/v1/responses", Upstream: "m", At: at, DurationMS: 4, StreamRequested: &yes, StreamEnd: insight.Completed, Status: 200, Attempts: 1, Wire: &trace.Trace{Inbound: "high", Attempts: []trace.Attempt{{Protocol: "/v1/responses", Effort: "high", Status: 200}}}, ID: id}
}
func TestFollowUp(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "calls"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	initial := sampleStream("base", 100)
	initial.StreamEnd = insight.MissingEnd
	var batch []insight.Event
	batch = append(batch, initial, sampleStream("ok", 150))
	for i := range 10001 {
		e := sampleStream(strconv.Itoa(i), int64(i+200))
		e.Model = "other"
		batch = append(batch, e)
	}
	check := func(state string, v ...insight.Event) {
		t.Helper()
		if err := db.write(v); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		r, err := db.FollowUp("base")
		if err != nil || r.State != state {
			t.Fatal(r, err)
		}
		t.Log(state, time.Since(start))
	}
	check("completed", batch...)
	check("completed", sampleStream("late", 110))
	change := sampleStream("new", 200)
	change.AccountRef = "1/2"
	check("changed", change)
	fail := sampleStream("fail", 220)
	fail.StreamEnd = insight.StreamFailed
	check("failed", fail)
	check("unknown", sampleStream("overlap", 223))
	clipped := sampleStream("clipped", 260)
	clipped.Wire.Truncated = true
	check("unknown", clipped)
	old := sampleStream("old", 280)
	old.LauncherRevision = ""
	check("unknown", old)
	retry := sampleStream("retry", 300)
	retry.Attempts = 2
	retry.Wire.Attempts = append(retry.Wire.Attempts, retry.Wire.Attempts[0])
	check("unknown", retry)
	check("completed", sampleStream("latest", 320), sampleStream("outside", 700000000))
}

func TestFollowConditions(t *testing.T) {
	a := sampleStream("initial", 100)
	a.StreamEnd = insight.Incomplete
	b := sampleStream("again", 200)
	for _, e := range []*insight.Event{&a, &b} {
		e.Attempts = 2
		e.Protocol = "/v1/chat/completions"
		e.Wire.Attempts[0].Status = 405
		e.Wire.Attempts = append(e.Wire.Attempts, trace.Attempt{Status: 200, Protocol: e.Protocol, Effort: "high", Fallback: true})
	}
	check := func(want string) {
		t.Helper()
		if got, _ := a.CompareLater(&b); got != want {
			t.Fatal(want, got)
		}
	}
	check("completed")
	b.Wire.Attempts[0].Status = 501
	check("changed")
	b.Wire.Attempts[0].Status = 405
	b.LauncherRevision = "other"
	check("changed")
	b.Wire.Attempts[1].Effort = "unset"
	check("unknown")
	b.Wire.Attempts[1].Effort = "high"
	b.OriginDevice = "different"
	check("unknown")
	b.OriginDevice = ""
	b.Task.ID = "different"
	check("unknown")
}

func TestNoRecoveryFromGenerationLimits(t *testing.T) {
	a, b := sampleStream("a", 10), sampleStream("b", 50)
	a.StreamEnd = insight.MissingEnd
	for _, g := range []string{"truncated", "tools", "conflict", "filtered", "refused", "context_limit"} {
		b.Generation = g
		if got, _ := a.CompareLater(&b); got == "completed" {
			t.Errorf("generation %s presented as recovery", g)
		}
	}
	a.Generation = "truncated"
	b.Generation = ""
	if got, _ := a.CompareLater(&b); got == "completed" {
		t.Error("missing stop reason presented as recovery")
	}
}

func TestFollowUpPurpose(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "calls"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	turn := func(id string, at int64) insight.Event {
		e := sampleStream(id, at)
		e.Purpose = "ordinary"
		return e
	}
	original := turn("base", 100)
	original.StreamEnd = insight.StreamFailed
	check := func(state, latest string, events ...insight.Event) {
		t.Helper()
		if err := db.write(events); err != nil {
			t.Fatal(err)
		}
		r, err := db.FollowUp(original.ID)
		if err != nil || r.State != state || r.Later == nil || r.Later.ID != latest {
			t.Fatalf("%+v %v", r, err)
		}
	}
	suggestion := turn("suggestion", 129)
	suggestion.Purpose = "suggestion"
	title := turn("title", 150)
	title.Purpose = "title"
	builtin := turn("builtin", 160)
	builtin.CodexBuiltin = true
	check("completed", "retry", original, suggestion, turn("retry", 130), title, builtin)
	fail := turn("again", 170)
	fail.StreamEnd = insight.StreamFailed
	check("failed", "again", fail)
	// Missing purpose evidence cannot be silently skipped to claim recovery.
	check("unknown", "no-evidence", turn("ok", 180), sampleStream("no-evidence", 190))
}
