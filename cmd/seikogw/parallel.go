package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"time"
)

func (d *Desktop) ParallelChecks(id string, stop bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.runs {
		h := r.handoff
		if h == nil || h.ID != id {
			continue
		}
		if stop && h.stop != nil {
			h.stop()
			return nil
		}
		if stop || h.Running || h.Test.Result != "" || h.Review.Result != "" {
			break
		}
		var paths [2]string
		for i, item := range []CheckResult{h.Test, h.Review} {
			worker := d.runs[item.Run]
			if worker == nil || worker.launch.Name != "codex" || worker.paused() || worker.review != nil {
				return errors.New("需要两个可用且没有远端审查授权的 Codex 任务")
			}
			t := worker.tracker.Current()
			if t.Limit <= t.Used {
				return errors.New("请为两个任务设置次数上限并保留可用次数")
			}
			paths[i] = worker.launch.path
			b, e := os.ReadFile(paths[i])
			if e != nil || !bytes.Equal(b, worker.launch.content) {
				return errors.New("启动器已变化")
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		h.stop = cancel
		h.Running = true
		h.Status = "正在准备两个只读工作区"
		go d.performChecks(ctx, h, paths)
		return nil
	}
	return errors.New("交接已变化，请刷新")
}

func (d *Desktop) performChecks(ctx context.Context, h *Handoff, paths [2]string) {
	status := "已完成执行，请核对结果"
	defer func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		h.stop()
		h.stop = nil
		h.Running = false
		h.Status = status
	}()
	trees, e := newCheckTrees(ctx, h.root, h.Revision)
	if e != nil {
		status = e.Error()
		return
	}
	defer func() {
		if e := trees.close(); e != nil {
			status += " · " + e.Error()
		}
	}()
	d.mu.Lock()
	h.Status = "两个 Codex 正在并行检查"
	d.mu.Unlock()
	done := make(chan error, 2)
	var reports [2]reviewOutput
	for i, role := range []string{"Check test coverage and run relevant read-only tests", "Review correctness and regression risks"} {
		go func() {
			home, e := os.MkdirTemp("", "SeikoGW-agent-")
			if e != nil {
				done <- e
				return
			}
			defer os.RemoveAll(home)

			cmd := checkCommand(ctx, paths[i], home, trees.dirs[i], role+" for commit "+h.Revision+". Do not modify files. First line exactly PASS, FAIL or UNKNOWN. Then report evidence and limitations. Use UNKNOWN for incomplete checks.", &reports[i])
			done <- cmd.Run()
		}()
	}
	var failed bool
	for range 2 {
		if <-done != nil {
			failed = true
			status = "检查执行失败，请核对入口和额度"
		}
	}
	if ctx.Err() != nil {
		status = "检查已取消或超时"
		failed = true
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, item := range []*CheckResult{&h.Test, &h.Review} {
		item.Suggestion, item.Evidence = checkAdvice(reports[i], failed)
	}
}

// Suggestions never alter the owner's acceptance or manual reports.
func checkAdvice(out reviewOutput, failed bool) (string, string) {
	raw := strings.TrimSpace(out.String())
	verdict, body, _ := strings.Cut(raw, "\n")
	if !failed && !out.truncated && strings.TrimSpace(body) != "" {
		switch strings.TrimSpace(verdict) {
		case "PASS":
			return "建议通过", body
		case "FAIL":
			return "建议修复", body
		}
	}
	return "需人工复核", raw
}
