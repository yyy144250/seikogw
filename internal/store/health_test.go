package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/trace"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestProviderHealth(t *testing.T) {
	db, e := Open(filepath.Join(t.TempDir(), "health"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	const day = 86400000
	var batch []insight.Event
	add := func(r insight.Event) { r.ID = strconv.Itoa(len(batch)); batch = append(batch, r) }
	r := insight.Event{At: day, Provider: 1, Model: "group/a", Upstream: "x", Protocol: "/v1/responses", Attempts: 1, Status: 200}
	for i := 1; i <= 1200; i++ {
		r.FirstMS = float64(i)
		add(r)
	}
	r.FirstMS = 0
	r.Audit = &insight.Audit{Reported: true, Different: true, Invalid: true, TotalMismatch: true}
	add(r)
	r.Audit = nil
	r.Status = 429
	for i := 1; i <= 6; i++ {
		r.At = day + int64(i)
		add(r)
	}
	r.At = 0
	add(r)
	r.At = 2 * day
	add(r)
	r.Provider = 2
	r.At = day
	r.Status = 200
	r.Attempts = 2
	r.Known = true
	add(r)
	r.Status = 499
	add(r)
	r.Status = 200
	r.RelayOnly = true
	add(r)
	if err := db.write(batch); err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(2 * day)
	if _, err := db.ProviderHealth(0, now); err == nil {
		t.Fatal("invalid range")
	}
	v, err := db.ProviderHealth(1, now)
	if err != nil || len(v.Lines) != 2 || v.Skipped != 2 {
		t.Fatal(v, err)
	}
	a, b := v.Lines[0], v.Lines[1]
	c := a.Current
	if a.Previous.Requests != 1 || c.Requests != 1207 || c.Success != 1201 || c.FirstSamples != 1200 || c.P50 != 600 || c.P95 != 1140 || c.NameSamples != 1 || c.NameFlags != 1 || c.UsageSamples != 1 || c.UsageFlags != 1 || c.Limited != 6 || len(a.Recent) != 5 || a.Recent[0].At != day+6 || b.Current.Retried != 1 || b.Current.UsageSamples != 0 {
		t.Fatalf("%+v %+v", a, b)
	}
}

// Samples are deliberately interleaved: the denominator and evidence for a
// source must survive other accounts serving the same target model.
func TestHealthAccountSignalsAndHistory(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "quality"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const day = 86400000
	const model = "m"
	var events []insight.Event
	add := func(id string, mutate func(*insight.Event)) {
		e := insight.Event{ID: id, At: day, Provider: 1, SourceKind: "api", AccountRef: "1/1", Upstream: model, Protocol: "/v1/responses", Attempts: 1, Status: 200, StreamEnd: insight.Completed}
		mutate(&e)
		events = append(events, e)
	}
	traceFor := func(in string, attempts ...trace.Attempt) *trace.Trace {
		return &trace.Trace{Inbound: in, Attempts: attempts}
	}
	fallback := traceFor("high", trace.Attempt{Status: 405, Effort: "high"}, trace.Attempt{Status: 200, Effort: "unset", Fallback: true})
	add("recovered", func(e *insight.Event) {
		e.Known, e.CacheReported = true, true
		e.FirstMS, e.DurationMS, e.Output = 50, 1000, 20
		e.Attempts, e.Wire = 2, fallback
		e.Audit = &insight.Audit{Reported: true, Changed: true}
	})
	add("same", func(e *insight.Event) {
		e.At = day + day/6
		e.Known = true
		e.FirstMS, e.DurationMS, e.Output = 200, 3000, 0
		e.Attempts, e.Wire = 2, traceFor("medium", trace.Attempt{Status: 500, Effort: "medium"}, trace.Attempt{Status: 200, Effort: "medium"})
	})
	add("missing", func(e *insight.Event) { e.StreamEnd = insight.MissingEnd })
	add("error", func(e *insight.Event) { e.StreamEnd = insight.StreamFailed })
	add("cancel", func(e *insight.Event) { e.StreamEnd = insight.Canceled; e.Generation = insight.GenTruncated })
	add("limit", func(e *insight.Event) { e.Generation = insight.GenTruncated })
	add("refused", func(e *insight.Event) { e.Generation = insight.GenRefused })
	add("before", func(e *insight.Event) { e.At = day - 1; e.FirstMS = 100 })
	add("excluded", func(e *insight.Event) { e.RelayOnly = true })
	add("limited", func(e *insight.Event) { e.AccountRef = "1/2"; e.Status = 429; e.StreamEnd = insight.NonStream })
	add("invalid", func(e *insight.Event) {
		e.AccountRef = "1/2"
		e.Known = true
		e.Audit = &insight.Audit{Invalid: true}
		e.Output = 99999
		e.DurationMS = 1
	})
	add("empty", func(e *insight.Event) { e.AccountRef = ""; e.SourceKind = "" })
	if err := db.write(events); err != nil {
		t.Fatal(err)
	}
	report, err := db.ProviderHealth(1, time.UnixMilli(day*2))
	if err != nil || len(report.Lines) != 1 || report.Skipped != 2 {
		t.Fatal(err, report)
	}
	line := report.Lines[0]
	if len(line.Accounts) != 3 || line.Current.Requests != 7 || line.Current.Failed != 2 || line.Current.Unconfirmed != 1 || line.Current.Canceled != 1 || line.Current.GenerationLimited != 2 || line.Current.MeanOutput != 10 || line.Current.OutputSamples != 2 || line.Current.SpeedSamples != 2 || line.Current.OutputRate != 5 || line.Current.Examples["usage"] != "invalid" {
		t.Fatalf("%+v", line)
	}
	if line.Accounts[0].AccountRef != "" || line.Accounts[0].Current.Requests != 1 || line.Accounts[2].Current.Limited != 1 || line.Accounts[2].Current.OutputSamples != 0 {
		t.Fatal("account attribution")
	}
	a := line.Accounts[1]
	h := a.Current
	if a.AccountRef != "1/1" || h.Requests != 4 || h.Failed != 1 || h.Unconfirmed != 1 || h.Success != 2 || h.Interrupted != 1 || h.StreamFailures != 1 || h.Streams != 4 || h.Truncated != 1 || h.GenerationLimited != 2 || h.Measured != 2 || h.CacheSamples != 1 || h.Retries != 1 || h.Fallbacks != 1 || h.EffortSamples != 2 || h.EffortFlags != 1 || h.NameFlags != 1 || h.NameSamples != 1 || h.Examples["effort"] != "recovered" || h.Examples["p95"] != "same" || h.Examples["output"] != "recovered" || h.Examples["uncached"] != "same" || h.Examples["missing"] != "missing" || a.Previous.Examples["p95"] != "before" {
		t.Fatalf("%+v", a)
	}
	if len(h.Trend) != 6 || h.Trend[0].From != day || h.Trend[0].Requests != 3 || h.Trend[1].Requests != 1 || h.Trend[1].P95 != 200 || h.Trend[2].FirstSamples != 0 || h.Trend[5].Until != day*2 || len(a.Previous.Trend) != 0 {
		t.Fatal(h.Trend)
	}
}
