package main

import (
	"encoding/json"
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBenchExamples(t *testing.T) {
	d := new(Desktop)
	s, err := d.BenchExamples()
	var examples []benchExample
	if err != nil || json.Unmarshal([]byte(s), &examples) != nil || len(examples) != 3 {
		t.Fatal(err)
	}
	if b, _ := exec.Command("git", "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(b)) == "true" {
		t.Skip("full history required")
	}
	d.bench.repo = "../.."
	for _, e := range examples {
		out, err := d.BenchRecheck(e.Task.ID)
		var got benchRecheck
		if err != nil || json.Unmarshal([]byte(out), &got) != nil || !reflect.DeepEqual(e.Diff, got.Diff) || got.Toolchain == "" || got.ElapsedNS[0] <= 0 || got.ElapsedNS[1] <= 0 {
			t.Fatal(e.Task.ID, err, got)
		}
		if d.bench.cancel != nil || d.bench.rechecking || d.bench.job.Version != 0 {
			t.Fatal("recheck mutated experiment state")
		}
	}
}

func TestBenchExpectedNames(t *testing.T) {
	spec := exampleSpec{"demo", map[string]string{"one": "pass", "two": "fail"}}
	got, err := spec.expected([]string{"two", "one"})
	if err != nil || got.Rows[0].Before || !got.Rows[1].Before {
		t.Fatal("display depended on suite order")
	}
	for _, names := range [][]string{{"two"}, {"one", "three"}, {"one", "one"}} {
		if _, err := spec.expected(names); err == nil {
			t.Fatal("stale example accepted", names)
		}
	}
	d := new(Desktop)
	if _, err := d.BenchRecheck("stream-stop"); err == nil {
		t.Fatal("missing repository")
	}
	if _, err := d.BenchRecheck("../custom"); err == nil {
		t.Fatal("unknown task")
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
