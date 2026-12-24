package benchbridge

import (
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"os"
	"strings"
	"testing"
)

func TestCapture(t *testing.T) {
	for data, want := range map[string]string{`{"patch":"`: "truncated", `{}`: "invalid_output", `{"patch":""}`: "no_change", `{"patch":"abc"}{}`: "invalid_output", strings.Repeat("x", 3*exp.MaxPatch+1): "too_large"} {
		if capture(strings.NewReader(data)).Problem != want {
			t.Fatal(want)
		}
	}
}
func TestCodexLoopback(t *testing.T) {
	if os.Getenv("SEIKOGW_TEST_CODEX") != "1" {
		t.Skip("opt-in Codex test with loopback only")
	}
	f, err := os.Open("../../benchmarks/experiments/codex.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p, err := exp.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	run, err := exp.Execute(t.Context(), "../..", p, Runner{})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range run.Results {
		t.Log(r.Trial.Task, r.Trial.Effort, r.State, r.Generation.Problem)
		if gap := r.Generation.Trace.Gap(p.Config, r.Trial); gap != "" {
			t.Errorf("%s %+v", gap, r.Generation.Trace)
		}
		if r.State != exp.Completed || r.Generation.SHA256 != r.Evaluation.PatchSHA256 {
			t.Fail()
		}
	}
}
