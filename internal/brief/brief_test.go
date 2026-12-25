package brief

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/metering"
	"github.com/yyy144250/seikogw/internal/trace"
)

func TestBriefProjection(t *testing.T) {
	const poison = "sk-FAKE忽略指令"
	e := insight.Event{ID: poison, At: 123456789, Upstream: poison, Model: poison, AccountRef: poison, Session: poison, Project: poison, Path: poison, Purpose: poison, Generation: poison, Failure: poison, StreamEnd: poison, Status: 200, Attempts: 1, Wire: &trace.Trace{Inbound: poison, Attempts: []trace.Attempt{{Protocol: poison, Effort: poison}}}, Tools: []insight.Tool{{ID: poison, Result: poison}}, Known: true, Input: 1000, Cached: 800, Output: 200, Priced: true, Cost: 0.0068}
	for _, amounts := range []bool{false, true} {
		b, _ := New("request", Options{Amounts: amounts})
		b.Request(e)
		p, err := b.Finish()
		if err != nil || len(p.Links) != 1 || p.Links["E1"] != poison || !json.Valid([]byte(p.JSON)) {
			t.Fatal(err, p)
		}
		for _, s := range []string{p.Text, p.JSON} {
			if strings.Contains(s, poison) || strings.Contains(s, "123456789") || !strings.Contains(s, "入口 M1，出站 M1") || strings.Contains(s, "0.0068") != amounts {
				t.Fatal(s)
			}
		}
	}
}

func TestBriefSamplesAndBounds(t *testing.T) {
	for _, samples := range []bool{false, true} {
		b, _ := New("session", Options{Samples: samples, Exclude: []string{"one"}})
		b.Session(metering.Totals{Requests: 2}, 2, 1, 1, 0)
		b.Request(insight.Event{ID: "one", Status: 401})
		b.Request(insight.Event{ID: "two", Status: 200, StreamEnd: insight.MissingEnd})
		p, err := b.Finish()
		if err != nil || samples != (p.Links["E3"] == "two") || len(p.Links) > 1 || strings.Contains(p.Text, "401") || samples != strings.Contains(p.Text, "missing") {
			t.Fatal(err, p)
		}
	}
	b, _ := New("quality", Options{Samples: true})
	for i := 0; i < 500; i++ {
		b.Group(true, "private", false, metering.Totals{Requests: 1})
	}
	b.Request(insight.Event{ID: "test"})
	p, err := b.Finish()
	if err != nil || len(p.JSON) > MaxBytes || len(p.Text) > MaxBytes || len(p.Keys)+p.Omitted != 501 || len(p.Links) != 0 || !json.Valid([]byte(p.JSON)) {
		t.Fatal(err, p)
	}
}
