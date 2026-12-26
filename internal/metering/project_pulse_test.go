package metering

import (
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestProjectPeriods(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 10, 14, 0, 0, 0, loc)
	for _, days := range []int{7, 30} {
		p, err := ProjectPeriods(now, days)
		if err != nil || p.Until-p.From != int64((days*24-1)*3600000) ||
			p.From-p.Previous != int64(days*86400000) || time.UnixMilli(p.Until).In(loc).Hour() != 0 {
			t.Fatal(p, err)
		}
	}
	p, err := ProjectPeriods(now, 0)
	if err != nil || p.Until != now.UnixMilli()+1 || p.From-p.Previous != 86400000 || p.Until-p.From != 86400000 {
		t.Fatal(p, err)
	}
	if _, err := ProjectPeriods(now, 123); err == nil {
		t.Fatal("unexpected range")
	}
}

func TestProjectPulseCoverage(t *testing.T) {
	var p ProjectPulse
	call := insight.Event{Status: 200, Known: true, Priced: true, Cost: .5, Input: 80, Cached: 60, Output: 20}
	p.After.Observe(&call)
	p.Compare()
	if p.Tokens != nil || p.CostDelta != nil {
		t.Fatal(p)
	}
	p.Before.Observe(&call)
	p.Compare()
	if p.Tokens == nil || *p.Tokens != (TokenMovement{}) || p.CostDelta == nil || *p.CostDelta != 0 {
		t.Fatal(p)
	}
	call.Input = 20
	call.Cached = 10
	p.After.Observe(&call)
	p.Compare()
	if p.Tokens == nil || *p.Tokens != (TokenMovement{40, 100, -60}) || *p.CostDelta != .5 {
		t.Fatal(p)
	}
	call.SourceKind = "subscription"
	p.After.Observe(&call)
	p.Compare()
	if p.Tokens == nil || p.CostDelta != nil || p.After.Priced != 2 {
		t.Fatal(p)
	}
	p.After.Observe(&insight.Event{Status: 499})
	p.After.Observe(&insight.Event{Status: 200, StreamEnd: insight.Incomplete})
	p.Compare()
	if p.Tokens != nil || p.After.Canceled != 1 || p.After.FailedCalls != 1 || p.After.Known != 3 {
		t.Fatal(p)
	}
}
