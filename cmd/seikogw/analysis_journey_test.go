package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/store"
	"github.com/yyy144250/seikogw/internal/trace"
)

// TestAnalysisJourney uses only synthetic gateway records. Every explicit
// confirmation goes to a temporary loopback receiver, never a live provider.
func TestAnalysisJourney(t *testing.T) {
	received := make(chan string, 4)
	d, _ := analysisFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-two" {
			t.Error("unexpected destination account")
		}
		var payload struct{ Messages []struct{ Content string } }
		if json.NewDecoder(r.Body).Decode(&payload) != nil || len(payload.Messages) != 2 {
			t.Error("expected instructions and evidence only")
			return
		}
		received <- payload.Messages[1].Content
		io.WriteString(w, analysisGood)
	})
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := openStore()
	check(err)
	j := db.Journal()
	now := time.Now().Truncate(time.Second)
	yes := true
	const entry = "work-model"
	const target = "example-code"
	for period, ordinary := range []int{80, 20} {
		for n := 0; n < 100; n++ {
			e := insight.Event{ID: fmt.Sprintf("fixture-%d-%d", period, n), Session: fmt.Sprintf("fixture-%d", period), Client: "codex", LauncherRevision: "fixture-rev", ExpectedModel: entry, Provider: 1, AccountRef: "1/1", SourceKind: "api", Model: entry, Path: "/v1/responses", Protocol: "/v1/responses", Upstream: target,
				At:         now.Add(-time.Duration(1-period)*7*24*time.Hour - time.Duration(100-n)*time.Minute).UnixMilli(),
				DurationMS: 1200, FirstMS: 340, StreamRequested: &yes, StreamEnd: insight.Completed, Status: 200, Attempts: 1, Generation: insight.GenStop, Purpose: "ordinary", PurposeSource: "thread",
				Known: true, Input: 1000, Output: 200, Cached: 800, CacheReported: true, Priced: true, Price: insight.Price{Input: 10, Cache: 1, Output: 20}}
			if n >= ordinary {
				e.Purpose = "suggestion"
				if n%2 == 1 {
					e.Status = 502
					e.StreamEnd = insight.StreamFailed
					e.Generation = insight.GenFailed
					e.Failure = "fake-private-error"
					e.Known = false
					e.Priced = false
					e.Input = 0
					e.Cached = 0
					e.Output = 0
					e.CacheReported = false
				}
			}
			e.Wire = &trace.Trace{Inbound: "high", OutputLimit: "unset", Attempts: []trace.Attempt{{Protocol: e.Protocol, Status: e.Status, Effort: "high"}}}
			e.Cost = e.Price.Estimate(e.Input, e.Cached, e.Output)
			j.Record(e)
		}
	}
	j.Close()

	l, err := d.Sessions(store.SessionQuery{})
	check(err)
	if l.Total != 2 || l.Snapshot != 200 {
		t.Fatal(l)
	}
	key := l.Rows[0].Key
	r, err := d.SessionReview(key, l.Snapshot)
	check(err)
	if r.Totals.Requests != 100 || r.Failures != 40 || r.Totals.Known != 60 || r.Totals.Input+r.Totals.Output != 72000 {
		t.Fatal(r.Totals)
	}
	db, err = openStore()
	check(err)
	defer db.Close()
	h, err := db.ProviderHealth(7, now)
	check(err)
	q := metering.QualityQuery{From: h.From, Until: h.Until, Snapshot: h.Snapshot, Provider: 1, Model: target}
	w, err := d.QualityReview(q)
	check(err)
	if w.Verdict != "mix" || w.Previous.Success != 90 || w.Current.Success != 60 {
		t.Fatal(w)
	}
	sources := []brief.Source{
		{Kind: "session", ID: key, Snapshot: l.Snapshot},
		{Kind: "quality", From: q.From, Until: q.Until, Provider: q.Provider, Model: q.Model, Snapshot: q.Snapshot},
		{Kind: "request", ID: "fixture-1-99"},
	}
	for _, s := range sources {
		for _, opts := range []brief.Options{{}, {Samples: true}, {Amounts: true, Samples: true}} {
			p, err := d.AnalysisPreview(s, opts)
			check(err)
			for _, v := range []string{"fixture-", target, entry, "fake-private-error"} {
				if strings.Contains(p.Text+p.JSON, v) {
					t.Fatalf("%s disclosed %q", s.Kind, v)
				}
			}
			if opts.Samples && len(p.Links) == 0 {
				t.Fatal(s.Kind, "missing evidence")
			}
			for _, id := range p.Links {
				a, err := d.Activity(store.ActivityQuery{Snapshot: s.Snapshot, ID: id})
				check(err)
				if len(a.Rows) != 1 || a.Rows[0].ID != id {
					t.Fatal(id)
				}
			}
			if opts.Samples && !opts.Amounts {
				plan, err := d.PrepareAnalysis(s, opts, analysisEntry)
				check(err)
				if len(received) != 0 || plan.Preview.Text != p.Text {
					t.Fatal("preview was unstable or sent")
				}
				result, err := d.ConfirmAnalysis(plan.ID)
				check(err)
				if result.Notice != "" || len(received) != 1 || <-received != p.Text {
					t.Fatal("wire content differed from preview", s.Kind)
				}
			}
			if !opts.Samples {
				t.Log(p.Text)
			}
		}
	}

	after, err := db.ActivitySnapshot()
	check(err)
	if after != l.Snapshot {
		t.Fatal("analysis changed gateway history")
	}
}
