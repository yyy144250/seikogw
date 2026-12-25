package insight

import "testing"

func TestProgressAfterFailure(t *testing.T) {
	base := Event{ID: "failed", Status: 502, At: 10, DurationMS: 3}
	var p Progress
	for i := 0; i < 100; i++ {
		e := Event{At: int64(i), Purpose: "ordinary", Status: 200, Generation: GenStop, StreamEnd: Completed}
		switch i {
		case 14:
			e.Purpose = "suggestion"
		case 15:
			e.Purpose = "private"
		case 16:
			e.StreamEnd = ""
		case 17:
			e.Generation = GenTools
		case 18:
			e.Status = 502
		case 19:
			e.Status = 499
		case 20:
			e.StreamEnd = MissingEnd
		case 21:
			e.Generation = ""
		case 22:
			e.Requested = []Tool{{ID: "a"}}
		case 99:
			e.Purpose = "title"
		}
		p.Observe(&base, &e)
	}
	if p.Overlapping != 4 || p.Ordinary != 83 || p.Auxiliary != 2 || p.Unknown != 1 || p.UnknownReplies != 1 || p.Replies != 76 || p.Unconfirmed != 4 || p.Tools != 1 || p.Failures != 1 || p.Canceled != 1 {
		t.Fatal(p)
	}
	if len(p.Steps) != 9 || p.Steps[0].At != 14 || p.Steps[1].Purpose != "unknown" || p.Steps[3].State != "tools" || p.Steps[8].At != 99 {
		t.Fatal(p.Steps)
	}
}

func TestProgressNoOrdinary(t *testing.T) {
	var p Progress
	for i, k := range []string{"unknown", "review", "compact", "subagent", "memory", "safety"} {
		p.Observe(&Event{ID: "base"}, &Event{At: int64(i + 1), Purpose: k, Status: 200, Generation: GenStop, StreamEnd: NonStream})
	}
	if p.Ordinary != 0 || p.Replies != 0 || len(p.Steps) != 4 || p.Steps[3].At != 6 {
		t.Fatal(p)
	}
}
