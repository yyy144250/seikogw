package local

import "testing"

func TestReasoningExercise(t *testing.T) {
	s := fixture(t, "reasoning-effort")
	runs := map[string]Run{}
	for _, name := range []string{"base", "hardcoded", "fixed"} {
		c, err := s.Candidate(name)
		if err != nil {
			t.Fatal(err)
		}
		runs[name] = s.Record(t.Context(), c)
	}
	surface := CompareRuns(runs["base"], runs["hardcoded"])
	if surface.Diff == nil || surface.Diff.Before != 5 || surface.Diff.Fixed != 2 || surface.Diff.Regressed != 3 {
		t.Fatalf("expected two high fixes but three default regressions: %+v", surface)
	}
	correct := CompareRuns(runs["hardcoded"], runs["fixed"])
	if correct.Diff == nil || correct.Diff.Before != 4 || correct.Diff.After != 14 || correct.Diff.Regressed != 0 {
		t.Fatalf("incomplete effort repair: %+v", correct)
	}
	if runs["hardcoded"].Checks["TestEffortContract/405-medium"] || !runs["fixed"].Checks["TestEffortContract/405-medium"] {
		t.Fatal("failed to detect hardcoded high")
	}
}
