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

func TestBenchJobs(t *testing.T) {
	if shallow, _ := exec.Command("git", "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(shallow)) == "true" {
		t.Skip("full history required")
	}
	repo, _ := filepath.Abs("../..")
	root := t.TempDir()
	d := new(Desktop)
	b := &d.bench
	b.repo = repo
	b.dir = filepath.Join(root, "v1")
	data, _ := os.ReadFile(filepath.Join(repo, "benchmarks/experiments/effort.json"))
	var cfg exp.Config
	json.Unmarshal(data, &cfg)
	cfg.Repeats = 1
	cfg.Tasks = cfg.Tasks[:1]
	data, _ = json.Marshal(cfg)
	launch := func() string {
		raw, err := d.BenchPlan(string(data))
		if err != nil {
			t.Fatal(err)
		}
		var p exp.Plan
		json.Unmarshal([]byte(raw), &p)
		id, err := d.BenchStart(p.ID, false)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := launch()
	d.BenchCancel("other")
	<-b.done
	fresh := new(Desktop)
	fresh.bench.dir = b.dir
	report := filepath.Join(root, "out.json")
	fresh.bench.save = func(string) (string, error) { return report, nil }
	if ok, err := fresh.BenchExport(id); !ok || err != nil {
		t.Fatal(id, err)
	}
	raw, err := os.ReadFile(report)
	if err != nil || strings.Contains(string(raw), repo) {
		t.Fatal("report")
	}
	out, err := fresh.BenchImport(string(raw))
	var r exp.Report
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Summary.Passed != 2 || r.Summary.Comparable != 2 {
		t.Fatal(err, r.Summary)
	}
	// A new evaluation ID does not turn a replayed generation into another sample.
	copyRun := r.Experiment
	copyRun.Results[1].Generation.ID = copyRun.Results[0].Generation.ID
	copyRun.Results[1].Evaluation.GenerationID = copyRun.Results[0].Generation.ID
	if audit, err := exp.Summarize(copyRun); err != nil || audit.Summary.Independent != 0 || audit.Summary.Comparable != 0 {
		t.Fatal("duplicate generation counted")
	}
	second := launch()
	if second == id {
		t.Fatal("replayed")
	}
	d.BenchCancel(second)
	<-b.done
	if b.job.Experiment.Results[0].State == exp.Completed {
		t.Fatal("not canceled")
	}
	b.job.Finished = false
	b.job.Experiment.Results[0].State = exp.Generating
	if b.persist() != nil {
		t.Fatal("checkpoint")
	}
	recovered, err := fresh.BenchHistory(true)
	var h history
	if err != nil || json.Unmarshal([]byte(recovered), &h) != nil || len(h.Items) != 2 || len(h.Interrupted) != 1 || h.Active != nil {
		t.Fatal(err, h.Warning)
	}
	if ok, _ := fresh.BenchExport(second); ok {
		t.Fatal("incomplete export")
	}
}
