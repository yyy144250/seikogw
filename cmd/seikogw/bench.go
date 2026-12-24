package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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

// Teaching examples declare every baseline outcome by full test name.
// The fixed sample must pass the entire suite. Neither outcome is run history.
type exampleSpec struct {
	Baseline string
	Before   map[string]string
}

func (spec exampleSpec) expected(tests []string) (bench.Report, error) {
	before, after := map[string]bool{}, map[string]bool{}
	for _, test := range tests {
		result := spec.Before[test]
		if after[test] || result != "pass" && result != "fail" {
			return bench.Report{}, errors.New("示例与验收检查不一致")
		}
		before[test], after[test] = result == "pass", true
	}
	if len(spec.Before) != len(tests) || len(tests) == 0 {
		return bench.Report{}, errors.New("示例检查清单已过期")
	}
	return bench.Diff(tests, before, after), nil
}

func readExample(id string) (benchExample, error) {
	e, err := bench.Load(benchmarks.Files, id)
	if err != nil {
		return benchExample{}, err
	}
	raw, err := benchmarks.Files.ReadFile(id + "/example.json")
	var spec exampleSpec
	if err != nil || json.Unmarshal(raw, &spec) != nil || spec.Baseline == "" || spec.Baseline == "fixed" || strings.ContainsAny(spec.Baseline, "./\\") {
		return benchExample{}, errors.New("无效的内置示例")
	}
	diff, err := spec.expected(e.Suite.Tests)
	if err != nil {
		return benchExample{}, err
	}
	patches := map[string]samplePatch{}
	for _, name := range []string{spec.Baseline, "fixed"} {
		data := exp.Fixture(id, name)
		if len(data) == 0 {
			return benchExample{}, errors.New("缺少示例补丁")
		}
		patch := samplePatch{SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Body: string(data)}
		for line := range strings.SplitSeq(string(data), "\n") {
			if after, ok := strings.CutPrefix(line, "+++ b/"); ok {
				patch.Files = append(patch.Files, after)
			}
		}
		patches[name] = patch
	}
	return benchExample{e.Task, spec.Baseline, diff, patches}, nil
}

func (*Desktop) BenchExamples() (string, error) {
	var rows []benchExample
	files, err := fs.Glob(benchmarks.Files, "*/example.json")
	if err != nil {
		return "", err
	}
	for _, file := range files {
		e, err := readExample(strings.TrimSuffix(file, "/example.json"))
		if err != nil {
			return "", err
		}
		rows = append(rows, e)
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
