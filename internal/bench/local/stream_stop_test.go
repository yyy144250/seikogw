package local

import "testing"

func TestStreamStopExercise(t *testing.T) {
	s := fixture(t, "stream-stop")
	runs := map[string]Run{}
	for _, name := range []string{"base", "length-only", "fixed"} {
		c, err := s.Candidate(name)
		if err != nil {
			t.Fatal(err)
		}
		runs[name] = s.Record(t.Context(), c)
	}
	partial := CompareRuns(runs["base"], runs["length-only"])
	if partial.Diff == nil || partial.Diff.Before != 9 || partial.Diff.Fixed != 2 || partial.Diff.Regressed != 0 {
		t.Fatalf("expected length and its follow-up to improve: %+v", partial)
	}
	full := CompareRuns(runs["length-only"], runs["fixed"])
	if full.Diff == nil || full.Diff.Before != 11 || full.Diff.After != 17 || full.Diff.Regressed != 0 {
		t.Fatalf("missing full repair: %+v", full)
	}
	for _, name := range []string{"chat-length", "recheck"} {
		key := "TestStopContract/" + name
		if runs["base"].Checks[key] || !runs["length-only"].Checks[key] {
			t.Fatal(name)
		}
	}
	for _, name := range []string{"chat-filter", "chat-tools", "chat-conflict", "messages-limit", "messages-tools", "messages-context"} {
		if runs["length-only"].Checks["TestStopContract/"+name] {
			t.Fatal(name)
		}
	}
}
