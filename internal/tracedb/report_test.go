package tracedb

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/pkg/apptrace"
)

func TestCohort(t *testing.T) {
	ctx := t.Context()
	s, key, _ := journal(t)
	q := Query{Scope: example(1).Scope, Days: 7}
	if err := s.SetPrice(ctx, q.Scope, "openai", "demo-mini", apptrace.Price{Input: 2, Cached: 1, Output: 4}); err != nil {
		t.Fatal(err)
	}
	add := func(r apptrace.Run) {
		t.Helper()
		if ok, err := s.Insert(ctx, key, r); !ok || err != nil {
			t.Fatal(err)
		}
	}
	report := func() Report {
		t.Helper()
		v, err := s.Report(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	r := example(1)
	r.Spans[0].DurationMS = 12
	r.Spans[0], r.Spans[1] = r.Spans[1], r.Spans[0] // child before its parent
	add(r)
	r.TraceID = example(2).TraceID
	r.Status = "error"
	r.Spans[0].Status = "error"
	add(r)
	d := report()
	if d.Stats.Runs != 2 || d.Stats.OK != 1 || d.Stats.Error != 1 || d.Stats.ModelErrors != 1 || d.Stats.Calls != 2 ||
		d.Stats.Cached != 800 || d.Stats.Input != 2000 || d.Stats.DurationMS != 24 || d.Stats.PerSuccessUSD == nil || *d.Stats.PerSuccessUSD != 0.004 ||
		len(d.Steps) != 2 || len(d.Stages) != 1 || d.Stages[0].Name != "check" || d.Stages[0].CostUSD != 0.004 || len(d.Models) != 1 {
		t.Fatalf("%+v", d)
	}
	r = example(3)
	r.Status = "canceled"
	r.Name = "other"
	r.Spans[1].Usage = nil
	add(r)
	r = example(4)
	r.Name = "other"
	r.Spans = []apptrace.Span{}
	r.Status = "unknown"
	r.Dropped = 2
	add(r)
	r = example(5)
	r.StartedAt -= 8 * 86400000
	add(r)
	d = report()
	if d.Stats.PerSuccessUSD != nil || d.Stats.Priced != 2 || d.Stats.Calls != 3 || d.Stats.Runs != 4 || d.Stats.Canceled != 1 || d.Stats.Unknown != 1 || d.Stats.Dropped != 2 || len(d.Rows) != 4 {
		t.Fatal(d)
	}
	q.Name = "inspect"
	if rep := report(); rep.Stats.Runs != 2 || len(rep.Names) != 2 {
		t.Fatal(rep)
	}
	q.Status = "error"
	if rep := report(); rep.Stats.Runs != 1 || rep.Stats.PerSuccessUSD != nil || rep.Stats.CostUSD != .002 {
		t.Fatal(rep)
	}
	q.Status = "canceled"
	if rep := report(); rep.Stats.Runs != 0 || len(rep.Rows) != 0 {
		t.Fatal(rep)
	}
}

func TestFixedPages(t *testing.T) {
	ctx := t.Context()
	s, key, _ := journal(t)
	q := Query{Scope: example(1).Scope, Days: 1}
	stamp := time.Now().UnixMilli() - 100
	for i := 1; i <= 21; i++ {
		r := example(i)
		r.StartedAt = stamp
		if _, err := s.Insert(ctx, key, r); err != nil {
			t.Fatal(err)
		}
	}
	a, err := s.Report(ctx, q)
	if err != nil || len(a.Rows) != 20 || a.Stats.Runs != 21 || a.Stats.Priced != 0 || a.Stats.PerSuccessUSD != nil {
		t.Fatal(err, a)
	}
	late := example(22)
	late.StartedAt = stamp
	if _, err = s.Insert(ctx, key, late); err != nil {
		t.Fatal(err)
	}
	q.Snapshot, q.To, q.Offset = a.Snapshot, a.To, 20
	b, err := s.Report(ctx, q)
	if err != nil || len(b.Rows) != 1 || b.Rows[0].TraceID != example(1).TraceID || b.Stats.Runs != 21 || b.To != a.To {
		t.Fatal(b, err)
	}
	q.To = 0
	if _, err = s.Report(ctx, q); err == nil {
		t.Fatal("unbound offset")
	}
}

func TestReportVolume(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	s, key, _ := journal(t)
	ctx := t.Context()
	for i := 1; i <= 1001; i++ {
		r := example(i)
		r.Name = fmt.Sprintf("test-%d", i)
		if _, err := s.Insert(ctx, key, r); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	result, err := s.Report(ctx, Query{Scope: example(1).Scope, Days: 7})
	t.Log("1001 runs / 2002 spans", time.Since(start))
	if err != nil || result.Stats.Calls != 1001 || !result.Limited || len(result.Names) != groupLimit || math.Abs(result.Stats.CostUSD) > 0 || len(result.Rows) != 20 {
		t.Fatal(err, result.Stats)
	}
}
