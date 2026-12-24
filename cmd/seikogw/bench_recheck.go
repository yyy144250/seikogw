package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/yyy144250/seikogw/internal/bench"
	"github.com/yyy144250/seikogw/internal/bench/local"
)

type benchRecheck struct {
	Diff      bench.Report
	ElapsedNS [2]int64
	Toolchain string
}

// Run only the two compiled-in candidates. A recheck never creates mock
// generations, invokes an agent or inserts a record into experiment history.
func (d *Desktop) BenchRecheck(id string) (string, error) {
	e, err := readExample(id)
	if err != nil {
		return "", err
	}
	b := &d.bench
	b.mu.Lock()
	if b.repo == "" || b.cancel != nil {
		b.mu.Unlock()
		return "", errors.New("请先选择仓库并等待当前验收结束")
	}
	repo := b.repo
	ctx, cancel := context.WithTimeout(local.WithInstalledTools(context.Background()), 5*time.Minute)
	b.cancel, b.done, b.rechecking = cancel, make(chan struct{}), true
	b.mu.Unlock()
	defer func() {
		cancel()
		b.mu.Lock()
		defer b.mu.Unlock()
		b.cancel, b.rechecking = nil, false
		close(b.done)
	}()

	s, err := local.Prepare(ctx, repo, id)
	if err != nil {
		return "", errors.New("请核对 Git 和仓库历史，需要起点 " + e.Task.Base[:7])
	}
	if err = s.CheckDependencies(ctx); err != nil {
		return "", err
	}
	var runs [2]local.Run
	for i, name := range []string{e.Baseline, "fixed"} {
		candidate, err := s.Candidate(name)
		if err != nil {
			return "", err
		}
		r := s.Record(ctx, candidate)
		if r.Status != local.Passed && r.Status != local.Failed {
			return "", fmt.Errorf("补丁 %s 无法复验 · %s", name, r.Hint)
		}
		runs[i] = r
	}
	cmp := local.CompareRuns(runs[0], runs[1])
	if cmp.Confidence != local.Comparable || cmp.Diff == nil {
		return "", errors.New("验收条件不一致或证据不足，无法比较")
	}
	result := benchRecheck{*cmp.Diff, [2]int64{runs[0].ElapsedNS, runs[1].ElapsedNS}, runs[0].Conditions.Toolchain}
	data, err := json.Marshal(result)
	return string(data), err
}
