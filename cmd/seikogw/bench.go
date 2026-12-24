package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yyy144250/seikogw/benchmarks"
	"github.com/yyy144250/seikogw/internal/bench"
	exp "github.com/yyy144250/seikogw/internal/bench/experiment"
)

type samplePatch struct {
	SHA256, Body string
	Files        []string
}
type benchExample struct {
	Task     bench.Task
	Baseline string
	Diff     bench.Report
	Patches  map[string]samplePatch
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
		patches := map[string]samplePatch{}
		for _, name := range []string{spec.name, "fixed"} {
			data := exp.Fixture(spec.id, name)
			patch := samplePatch{SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Body: string(data)}
			for line := range strings.SplitSeq(string(data), "\n") {
				if after, ok := strings.CutPrefix(line, "+++ b/"); ok {
					patch.Files = append(patch.Files, after)
				}
			}
			patches[name] = patch
		}
		rows = append(rows, benchExample{e.Task, spec.name, bench.Diff(e.Suite.Tests, a, b), patches})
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
