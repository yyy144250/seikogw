package metering

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func weeklyUsage(n, tokens int64) Usage {
	return Usage{Totals: Totals{Requests: n, Known: n, Input: tokens}, Completed: n}
}

func TestWeeklySignalsFailures(t *testing.T) {
	var p ProjectPulse
	for _, e := range []insight.Event{
		{Status: 499}, {Status: 200, StreamEnd: insight.MissingEnd},
		{Status: 502, Attempts: 4}, {Status: 200}, {Status: 502, RelayOnly: true},
	} {
		p.After.Observe(&e)
	}
	if got := WeeklySignals(p); len(got) != 0 {
		t.Fatalf("canceled, unconfirmed, retried or relayed calls inflated failures: %+v", got)
	}
	// No prior requests and no usage reports. Only the present failures are known.
	p.After.Observe(&insight.Event{Status: 200, StreamEnd: insight.Incomplete})
	got := WeeklySignals(p)
	if len(got) != 1 || got[0].Kind != "failures" || got[0].Priority != 1 || got[0].Magnitude != 2 ||
		!strings.Contains(got[0].Fact, "5 次请求中有 2 次明确失败") ||
		!strings.Contains(got[0].Evidence, "取消 1 次、未确认 1 次") || got[0].Action == "" {
		t.Fatalf("unexpected failure evidence: %+v", got)
	}
	if got := WeeklySignals(ProjectPulse{Before: p.After}); len(got) != 0 {
		t.Fatalf("prior failures alone do not establish recovery: %+v", got)
	}
}

func TestWeeklySignalsComparison(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after Usage
		want          string
		priority      int
		magnitude     float64
	}{
		{"new", Usage{}, weeklyUsage(4, 5000), "", 0, 0},
		{"inactive", weeklyUsage(4, 5000), Usage{}, "", 0, 0},
		{"thin baseline", weeklyUsage(2, 1000), weeklyUsage(4, 5000), "", 0, 0},
		{"thin current", weeklyUsage(4, 5000), weeklyUsage(2, 1000), "", 0, 0},
		{"both zero", weeklyUsage(3, 0), weeklyUsage(3, 0), "", 0, 0},
		{"tiny from zero", weeklyUsage(3, 0), weeklyUsage(3, 999), "", 0, 0},
		{"measured zero baseline", weeklyUsage(3, 0), weeklyUsage(3, 1000), "mean_up", 2, 1000},
		{"measured zero current", weeklyUsage(3, 1000), weeklyUsage(3, 0), "mean_down", 4, 1000},
		{"small absolute change", weeklyUsage(4, 1000), weeklyUsage(4, 1999), "", 0, 0},
		{"small relative change", weeklyUsage(4, 8000), weeklyUsage(4, 9999), "", 0, 0},
		{"mean up boundary", weeklyUsage(4, 4000), weeklyUsage(4, 5000), "mean_up", 2, 1000},
		{"mean down boundary", weeklyUsage(4, 4000), weeklyUsage(4, 3000), "mean_down", 4, 1000},
		{"fewer requests alone", weeklyUsage(6, 6000), weeklyUsage(3, 3000), "", 0, 0},
		{"flat total larger calls", weeklyUsage(6, 6000), weeklyUsage(3, 6000), "mean_up", 2, 3000},
		{"flat total smaller calls", weeklyUsage(3, 6000), weeklyUsage(6, 6000), "mean_down", 4, 6000},
		{"volume boundary", weeklyUsage(4, 4000), weeklyUsage(5, 5000), "volume_up", 3, 1000},
		{"volume tiny", weeklyUsage(4, 4), weeklyUsage(8, 8), "", 0, 0},
		{"volume modest", weeklyUsage(5, 5000), weeklyUsage(6, 6000), "", 0, 0},
		{"volume offsets lower mean", weeklyUsage(3, 3000), weeklyUsage(6, 4500), "volume_up", 3, 3000},
		{"mean dominates", weeklyUsage(3, 3000), weeklyUsage(4, 6000), "mean_up", 2, 2000},
		{"equal contributions", weeklyUsage(3, 3000), weeklyUsage(4, 5000), "mean_up", 2, 1000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := WeeklySignals(ProjectPulse{Before: tc.before, After: tc.after})
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("expected no signal: %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Kind != tc.want || got[0].Priority != tc.priority || got[0].Magnitude != tc.magnitude {
				t.Fatalf("want %s rank %d magnitude %g, got %+v", tc.want, tc.priority, tc.magnitude, got)
			}
			s := got[0]
			if s.Fact == "" || s.Action == "" || !strings.Contains(s.Evidence, "1000 Token") ||
				strings.Contains(s.Evidence, "25%") != (tc.before.Input != 0) {
				t.Fatalf("incomplete evidence or undefined percentage: %+v", s)
			}
		})
	}
}

func TestWeeklySignalsCoverageAndPrivacy(t *testing.T) {
	p := ProjectPulse{Before: weeklyUsage(4, 4000), After: weeklyUsage(4, 4000)}
	p.Before.Latest, p.After.Latest = "private-before", "private-after"
	p.After.Completed, p.After.FailedCalls = 2, 2
	p.After.Output, p.After.Reasoning, p.After.Cached = 1000, 600, 2000
	p.Compare()
	original := p
	got := WeeklySignals(p)
	if p != original || len(got) != 2 || got[0].Kind != "failures" || got[1].Kind != "mean_up" ||
		got[1].Magnitude != 1000 || !strings.Contains(got[1].Evidence, "5000 Token") ||
		strings.Contains(fmt.Sprint(got), "private-") {
		t.Fatalf("expected ordered aggregate evidence only: %+v", got)
	}
	for _, u := range []*Usage{&p.Before, &p.After} {
		u.Known--
		if got := WeeklySignals(p); len(got) != 1 || got[0].Kind != "failures" {
			t.Fatalf("stale comparison with missing usage: %+v", got)
		}
		u.Known++
	}
}

func TestWeeklySignalsEvidence(t *testing.T) {
	p := ProjectPulse{Before: weeklyUsage(3, 3000), After: weeklyUsage(6, 4500)}
	got := WeeklySignals(p)
	if len(got) != 1 || !strings.Contains(got[0].Evidence, "次数变化约 +3000 Token，均值变化约 -1500 Token") {
		t.Fatalf("expected both signed contributions: %+v", got)
	}
	p.Before, p.After = weeklyUsage(4, 1), weeklyUsage(3, 3100)
	got = WeeklySignals(p)
	if len(got) != 1 || !strings.Contains(got[0].Fact, "约 0.25 升至 约 1033.3") {
		t.Fatalf("small measured average must not round to zero: %+v", got)
	}
}
