package main

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/bench/local"
	"maps"
	"os/exec"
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
