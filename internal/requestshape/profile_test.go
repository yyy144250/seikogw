package requestshape

import "testing"

func TestProfileCoverage(t *testing.T) {
	var p Profile
	p.Observe("missing", nil)
	p.Observe("broken", &Shape{Total: 45, Tools: 7})
	if p.Requests != 2 || p.Measured != 0 || p.Invalid != 1 || p.Peak != nil || p.Latest != nil {
		t.Fatal(p)
	}
	old := Shape{Total: 100, Instructions: 25, Tools: 3, Messages: 15, Results: 55, Other: 2}
	p.Observe("old", &old)
	old.Results = 1
	next := Shape{Total: 100, Messages: 80, Other: 20, Version: Version}
	p.Observe("tie", &next)
	p.Observe("small", Measure([]byte("{}")))
	p.Observe("unmeasured", nil)
	if p.Measured != 3 || p.Requests != 6 || p.Legacy != 1 || p.Invalid != 1 ||
		p.Peak.ID != "old" || p.Peak.Shape.Results != 55 || p.Latest.ID != "small" || p.Latest.Shape.Total != 2 {
		t.Fatal(p)
	}
	if p.Total != (Totals{Total: 202, Instructions: 25, Tools: 3, Messages: 95, Results: 55, Other: 24}) {
		t.Fatal(p.Total)
	}
}
func TestProfileLongSession(t *testing.T) {
	var p Profile
	for range 2048 {
		p.Observe("a", &Shape{Version: Version, Total: MaxBytes, Messages: MaxBytes - 2, Other: 2})
	}
	if p.Total.Total != 1<<32 || p.Total.Messages != 1<<32-4096 || p.Measured != 2048 {
		t.Fatal(p)
	}
}

func TestRecurringLargePart(t *testing.T) {
	for _, part := range []string{"instructions", "tools", "messages", "results"} {
		var p Profile
		s := Shape{Version: Version, Total: 16383, Other: 8191}
		*map[string]*int{"instructions": &s.Instructions, "tools": &s.Tools, "messages": &s.Messages, "results": &s.Results}[part] = 8192
		p.Observe("1", &s)
		p.Observe("2", &s)
		legacy := s
		legacy.Version = 0
		p.Observe("old", &legacy)
		if p.Recurring() != nil {
			t.Fatal("legacy should not trigger a suggestion")
		}
		p.Observe("3", &s)
		p.Observe("4", &s)
		p.Observe("missing", nil)
		if got := p.Recurring(); got == nil || got.Part != part || got.Hits != 4 {
			t.Fatalf("%s: %+v", part, got)
		}
		p.Observe("invalid", &Shape{Total: 42})
		if p.Recurring() != nil {
			t.Fatal("must cover at least two thirds of all requests")
		}
	}
	for _, shape := range []Shape{
		{Total: 8192, Tools: 8191, Other: 1},
		{Total: 16384, Messages: 8192, Results: 8192},
		{Total: 16384, Other: 16384},
	} {
		shape.Version = Version
		var p Profile
		for range 5 {
			p.Observe("small/tie/other", &shape)
		}
		p.Observe("outlier", &Shape{Version: Version, Total: MaxBytes, Tools: MaxBytes - 2, Other: 2})
		if p.Recurring() != nil {
			t.Fatal(shape)
		}
	}
}
