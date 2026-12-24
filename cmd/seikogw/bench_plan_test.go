package main

import (
	"encoding/json"
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBenchPlan(t *testing.T) {
	repo, _ := filepath.Abs("../..")
	d := &Desktop{chooseRepo: func() (string, error) { return repo, nil }}
	if _, err := d.BenchChooseRepo(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"codex", "effort"} {
		data, err := os.ReadFile(filepath.Join(repo, "benchmarks/experiments/"+name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := d.BenchPlan(string(data))
		var p exp.Plan
		if err != nil || json.Unmarshal([]byte(raw), &p) != nil || p.Validate() != nil {
			t.Fatal(err)
		}
		if name == "codex" {
			if _, _, err = d.bench.take(p.ID, false); err == nil {
				t.Fatal("missing consent")
			}
			continue
		}
		if p.RequestBudget != 36 {
			t.Fatal("wrong budget")
		}
		if _, _, err = d.bench.take(p.ID, false); err != nil {
			t.Fatal(err)
		}
		if _, _, err = d.bench.take(p.ID, false); err == nil {
			t.Fatal("replayed")
		}
		t.Chdir(t.TempDir())
		if err = benchPreflight(t.Context(), ".", p.Config); err == nil {
			t.Fatal("wrong checkout")
		}
		if shallow, _ := exec.Command("git", "-C", repo, "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(shallow)) == "true" {
			t.Skip("full history required")
		}
		if err = benchPreflight(t.Context(), repo, p.Config); err != nil {
			t.Fatal(err)
		}
	}
}
