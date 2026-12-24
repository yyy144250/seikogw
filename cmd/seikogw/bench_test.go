package main

import (
	"encoding/json"
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"github.com/yyy144250/seikogw/internal/bench/local"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBenchExamples(t *testing.T) {
	d := new(Desktop)
	s, err := d.BenchExamples()
	var examples []benchExample
	if err != nil || json.Unmarshal([]byte(s), &examples) != nil || len(examples) != 2 {
		t.Fatal(err)
	}
	if b, _ := exec.Command("git", "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(b)) == "true" {
		t.Skip("full history required")
	}
	for _, e := range examples {
		snap, err := local.Prepare(t.Context(), "../..", e.Task.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{e.Baseline, "fixed"} {
			c, err := snap.Candidate(name)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]bool{}
			for _, row := range e.Diff.Rows {
				want[row.Test] = row.Before
				if name == "fixed" {
					want[row.Test] = row.After
				}
			}
			if got := snap.Execute(t.Context(), c); !maps.Equal(want, got.Checks) {
				t.Fatal(name, got)
			}
		}
	}
}

func TestBenchImport(t *testing.T) {
	d := new(Desktop)
	for _, data := range []string{"{}", "null", `{"version":2}`, `{"version":1,"experiment":{"plan":{"id":"../../"}}}`} {
		if _, err := d.BenchImport(data); err == nil {
			t.Fatal("invalid report")
		}
	}
	dir := os.Getenv("SEIKO_BENCH_REPORTS")
	if dir == "" {
		return
	}
	for name, n := range map[string]int{"effort": 12, "codex": 4, "synthetic": 8} {
		data, err := os.ReadFile(filepath.Join(dir, name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var r exp.Report
		if err = json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		r.Summary.Passed = 999
		data, _ = json.Marshal(r)
		out, err := d.BenchImport(string(data))
		if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Summary.Executed != n || r.Summary.EngineeringComparable != n || r.Summary.Passed > n || r.Summary.Independent != 0 {
			t.Fatal(name, err, r.Summary.Executed, r.Summary.EngineeringComparable)
		}
		t.Log(name, r.Summary.Executed, r.Summary.Passed, r.Summary.Failed)
	}
}
