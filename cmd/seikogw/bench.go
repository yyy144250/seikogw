package main

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/benchmarks"
	"github.com/yyy144250/seikogw/internal/bench"
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
)

type benchExample struct {
	Task     bench.Task
	Baseline string
	Diff     bench.Report
}

// Expected checks of reviewed fixtures, not a run or part of local history.
func (*Desktop) BenchExamples() (string, error) {
	var rows []benchExample
	for _, spec := range []struct {
		id, name string
		passed   int
	}{{"stream-format", "partial", 1}, {"reasoning-effort", "hardcoded", 4}} {
		e, err := bench.Load(benchmarks.Files, spec.id)
		if err != nil {
			return "", err
		}
		a, b := map[string]bool{}, map[string]bool{}
		for i, name := range e.Suite.Tests {
			a[name] = i < spec.passed
			b[name] = true
		}
		rows = append(rows, benchExample{e.Task, spec.name, bench.Diff(e.Suite.Tests, a, b)})
	}
	data, err := json.Marshal(rows)
	return string(data), err
}

// BenchImport accepts bytes from the file picker, never a path or command.
func (*Desktop) BenchImport(data string) (string, error) {
	r, err := exp.Decode([]byte(data))
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(r)
	return string(b), err
}
