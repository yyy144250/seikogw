package benchbridge

import (
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"testing"
)

func TestWire(t *testing.T) {
	for name, b := range map[string]Runner{"native": {}, "405": {nativeStatus: 405}, "501": {nativeStatus: 501}, "401": {nativeStatus: 401}, "budget": {requests: 2}, "missing": {omitUsage: true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := exp.Input{Trial: exp.Trial{ID: name, Effort: "medium", Task: "stream-format"}, Config: exp.Config{Mode: "loopback", RequestLimit: 1, Model: "gpt-5"}}
			g := b.Generate(t.Context(), in)
			e := g.Trace
			if e == nil || e.Accepted != 1 || len(e.Requests) == 0 || e.TrialID != name {
				t.Fatalf("%+v", e)
			}
			gap := e.Gap(in.Config, in.Trial)
			r := e.Requests[0]
			switch name {
			case "budget":
				if len(e.Requests) != 2 || len(e.Received) != 1 || g.Problem != "gateway_429" || gap == "" {
					t.Fatalf("%s %+v", g.Problem, e)
				}
				return
			case "401":
				if len(e.Received) != 1 || r.Attempts != 1 || r.Wire.Attempts[0].Status != 401 || gap == "" || g.Problem == "" {
					t.Fatalf("%+v", e)
				}
				return
			case "405", "501":
				if len(e.Received) != 2 || r.Attempts != 2 {
					t.Fatalf("%+v", e)
				}
			}
			if gap != "" || g.Problem != "" || len(g.Patch) == 0 || (r.Usage == nil) != (name == "missing") {
				t.Fatalf("%s %s %+v", gap, g.Problem, e)
			}
			e.Received[0].Model = "other"
			if e.Gap(in.Config, in.Trial) == "" {
				t.Fatal("model switch")
			}
			e.Received[0].Model = in.Config.Model
			e.Requests[0].Wire.Truncated = true
			if e.Gap(in.Config, in.Trial) == "" {
				t.Fatal("truncated")
			}
		})
	}
}
