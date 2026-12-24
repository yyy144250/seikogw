package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
)

func TestExperimentCLI(t *testing.T) {
	t.Chdir("../..")
	var out, errout bytes.Buffer
	call := func(want int, args ...string) {
		t.Helper()
		out.Reset()
		errout.Reset()
		if got := run(append([]string{"experiment"}, args...), &out, &errout); got != want {
			t.Fatalf("exit %d: %s", got, errout.String())
		}
	}
	call(0, "plan", "benchmarks/experiments/effort.json")
	if !strings.Contains(out.String(), "计划 12 轮") || !strings.Contains(out.String(), "总上限 36") {
		t.Fatal(out.String())
	}
	call(2, "run", "benchmarks/experiments/codex.json")
	b, _ := exec.Command("git", "rev-parse", "--is-shallow-repository").Output()
	if strings.TrimSpace(string(b)) == "true" {
		t.Skip("requires Git history")
	}
	call(1, "run", "-json", "benchmarks/experiments/synthetic.json")
	var file exp.Report
	if err := json.Unmarshal(out.Bytes(), &file); err != nil {
		t.Fatal(err)
	}
	s := file.Summary
	if s.Comparable != 8 || s.Passed != 4 || s.Failed != 4 || s.Requests != 8 || s.Attempts != 8 || s.ReportedTokens == nil || *s.ReportedTokens != 80 || s.CostUSD != nil || s.Groups[0].First != "failed" {
		t.Fatal(s)
	}
	for i, n := range []int{9, -9, 10, -10} {
		d := s.Pairs[i].Comparison.Diff
		if d == nil || d.Fixed-d.Regressed != n {
			t.Fatal(i, d)
		}
	}
	path := filepath.Join(t.TempDir(), "report.json")
	save := func() {
		t.Helper()
		b, err := json.Marshal(file)
		if err != nil || os.WriteFile(path, b, 0600) != nil {
			t.Fatal("write report")
		}
	}
	file.Summary.Comparable = 999
	save()
	call(1, "report", path)
	if !strings.Contains(out.String(), "配对可比 8 轮") {
		t.Fatal(out.String())
	}
	e := file.Experiment
	for name, mutate := range map[string]func([]exp.Result){
		"reused":    func(r []exp.Result) { r[2].Evaluation = r[0].Evaluation },
		"protected": func(r []exp.Result) { r[0].Evaluation.Changed = []string{"go.mod"} },
		"attempts":  func(r []exp.Result) { r[0].Generation.Trace.Requests[0].Attempts = -100 },
		"planned":   func(r []exp.Result) { r[0].State = exp.Planned },
		"path": func(r []exp.Result) {
			tr := r[0].Generation.Trace
			q := &tr.Requests[0]
			a := q.Wire.Attempts[0]
			q.Wire.Attempts[0].Status = 405
			a.Protocol = "/v1/chat/completions"
			a.Fallback = true
			q.Attempts++
			q.Wire.Attempts = append(q.Wire.Attempts, a)
			receipt := tr.Received[0]
			receipt.Protocol = a.Protocol
			tr.Received = append(tr.Received, receipt)
		},
		"drift": func(r []exp.Result) {
			for i := 2; i < 4; i++ {
				r[i].Evaluation.Conditions.Toolchain = "other"
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			var x exp.Experiment
			data, _ := json.Marshal(e)
			if err := json.Unmarshal(data, &x); err != nil {
				t.Fatal(err)
			}
			mutate(x.Results)
			v, err := exp.Summarize(x)
			if err != nil {
				t.Fatal(err)
			}
			sum := v.Summary
			body, _ := json.Marshal(sum)
			if name == "drift" {
				if !bytes.Contains(body, []byte("toolchain_drift")) {
					t.Error("missing drift")
				}
				return
			}
			if sum.Comparable == 8 || sum.Attempts < 0 || name == "planned" && sum.Requests != 7 {
				t.Errorf("comparable=%d requests=%d attempts=%d", sum.Comparable, sum.Requests, sum.Attempts)
			}
		})
	}
	for _, mutate := range []func(*exp.Result){
		func(r *exp.Result) { r.Generation.Trace = nil },
		func(r *exp.Result) { r.Generation.Trace.Received[0].Effort = "unknown" },
		func(r *exp.Result) { r.Generation.ElapsedNS = nil },
		func(r *exp.Result) { r.Generation.SHA256 = "bad" },
		func(r *exp.Result) { r.ConfigDigest = "bad" },
		func(r *exp.Result) { r.Evaluation.Conditions.Toolchain = "different" },
	} {
		var copy exp.Experiment
		b, _ := json.Marshal(e)
		if err := json.Unmarshal(b, &copy); err != nil {
			t.Fatal(err)
		}
		mutate(&copy.Results[0])
		v, err := exp.Summarize(copy)
		if err != nil || v.Summary.Comparable != 6 || len(v.Summary.Pairs[0].Comparison.Reasons) == 0 {
			t.Fatal(err, v.Summary)
		}
	}
	// Both repeats use the partial patch once, on opposite arms. Changing
	// one failed check without changing the outcome must invalidate both pairs.
	var inconsistent exp.Experiment
	original, _ := json.Marshal(e)
	if err := json.Unmarshal(original, &inconsistent); err != nil {
		t.Fatal(err)
	}
	v := inconsistent.Results[0].Evaluation
	for name, ok := range v.Checks {
		if !ok {
			v.Checks[name] = true
			break
		}
	}
	bad, err := exp.Summarize(inconsistent)
	if err != nil || bad.Summary.Comparable != 4 {
		t.Fatal(err, bad.Summary)
	}
	file.Experiment.Results[0].Generation.Trace.Requests[0].Usage = nil
	save()
	call(1, "report", path)
	if !strings.Contains(out.String(), "缺失 1 次") {
		t.Fatal("missing usage")
	}
	file.Experiment.Results[0].Trial.ID = e.Results[1].Trial.ID
	save()
	call(2, "report", path)
}
