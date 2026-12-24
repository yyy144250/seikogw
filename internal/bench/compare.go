// Package bench compares independently produced go test -json reports.
// It does not execute submissions, inspect chat logs or depend on the gateway.
package bench

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type Suite struct {
	Version int      `json:"version"`
	Package string   `json:"package"`
	Tests   []string `json:"tests"`
}
type Row struct {
	Test   string `json:"test"`
	Before bool   `json:"before"`
	After  bool   `json:"after"`
}
type Report struct {
	Rows      []Row `json:"rows"`
	Before    int   `json:"before"`
	After     int   `json:"after"`
	Fixed     int   `json:"fixed"`
	Regressed int   `json:"regressed"`
}

func Compare(manifest, before, after io.Reader) (Report, error) {
	var s Suite
	d := json.NewDecoder(manifest)
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF {
		return Report{}, errors.New("无法读取验收清单")
	}
	selected, err := s.selected()
	if err != nil {
		return Report{}, err
	}
	a, err := read(before, s.Package, selected)
	if err != nil {
		return Report{}, fmt.Errorf("基线报告 · %w", err)
	}
	b, err := read(after, s.Package, selected)
	if err != nil {
		return Report{}, fmt.Errorf("候选报告 · %w", err)
	}
	return Diff(s.Tests, a, b), nil
}

// Diff groups complete, previously validated results in manifest order.
func Diff(tests []string, a, b map[string]bool) Report {
	var report Report
	for _, name := range tests {
		report.Rows = append(report.Rows, Row{name, a[name], b[name]})
		if a[name] {
			report.Before++
		}
		if b[name] {
			report.After++
		}
		if !a[name] && b[name] {
			report.Fixed++
		}
		if a[name] && !b[name] {
			report.Regressed++
		}
	}
	return report
}

// Require a complete run. A build error, skipped test, or truncated stream
// must not silently count as a candidate failure or a valid smaller suite.
func read(r io.Reader, pkg string, selected map[string]bool) (map[string]bool, error) {
	d := json.NewDecoder(r)
	results := map[string]bool{}
	var terminal string
	failed := false
	for {
		var e struct{ Action, Package, Test string }
		err := d.Decode(&e)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New("无法解析 go test -json 事件")
		}
		if e.Package != pkg {
			continue
		}
		if terminal != "" {
			return nil, errors.New("包结束后又有事件，请使用 -count=1")
		}
		switch e.Action {
		case "pass", "fail", "skip":
			if e.Test == "" {
				terminal = e.Action
				continue
			}
			if !selected[e.Test] {
				continue
			}
			if _, ok := results[e.Test]; ok || e.Action == "skip" {
				return nil, fmt.Errorf("验收项重复或跳过 · %s", e.Test)
			}
			results[e.Test] = e.Action == "pass"
			failed = failed || e.Action == "fail"
		}
	}
	if len(results) != len(selected) || terminal == "" || terminal == "skip" {
		return nil, fmt.Errorf("验收不完整，收到 %d/%d 项，请检查包名、构建与结束事件", len(results), len(selected))
	}
	if (terminal == "fail") != failed {
		return nil, errors.New("包结果与验收项不一致，请单独运行指定用例")
	}
	return results, nil
}

func (s Suite) selected() (map[string]bool, error) {
	if s.Version != 1 || s.Package == "" || len(s.Tests) == 0 {
		return nil, errors.New("需要版本 1 的清单、包名和验收项")
	}
	selected := map[string]bool{}
	for _, test := range s.Tests {
		if test == "" || selected[test] {
			return nil, errors.New("验收项为空或重复")
		}
		selected[test] = true
	}
	return selected, nil
}

// Read requires one complete package run with all selected assertions.
func (s Suite) Read(events io.Reader) (map[string]bool, error) {
	selected, err := s.selected()
	if err != nil {
		return nil, err
	}
	return read(events, s.Package, selected)
}
