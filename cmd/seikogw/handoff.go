package main

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"strings"
)

// A shared handoff is referenced by two independent runs. State returns a
// value snapshot, so a UI poll cannot race a result arriving from a worktree.
type Handoff struct {
	Accepted, Running     bool
	Status                string
	root                  string
	stop                  context.CancelFunc
	ID, Project, Revision string
	Test, Review          CheckResult
}
type CheckResult struct {
	Suggestion, Evidence    string
	Run, Name, Result, Note string
}

func (d *Desktop) StartHandoff(test, review string) error {
	if test == review {
		return errors.New("测试和审查需要两个独立任务")
	}
	if d.chooseRepo == nil {
		return errors.New("请选择仓库")
	}
	root, e := d.chooseRepo()
	if e != nil || root == "" {
		return e
	}
	project, rev, e := checkoutRevision(root)
	if e != nil || rev == "" {
		return e
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	a, b := d.runs[test], d.runs[review]
	if a == nil || b == nil || a.handoff != nil || b.handoff != nil {
		return errors.New("任务已结束或已加入其他交接")
	}
	h := &Handoff{root: root, ID: uuid.NewString(), Project: project, Revision: rev, Test: CheckResult{Run: test, Name: a.tracker.Current().Name}, Review: CheckResult{Run: review, Name: b.tracker.Current().Name}}
	a.handoff = h
	b.handoff = h
	return nil
}

// A user selects the actual checkout used by each worker. A matching HEAD
// identifies the commit only; local edits and test outcomes are not inferred.
func (d *Desktop) ReportCheck(id, run, result, note string) error {
	note = strings.TrimSpace(note)
	if (result != "pass" && result != "fail") || note == "" || len([]rune(note)) > 300 {
		return errors.New("请填写 1–300 字的测试或审查结论")
	}
	_, rev, e := d.selectedRevision()
	if e != nil || rev == "" {
		return e
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	r := d.runs[run]
	if r == nil || r.handoff == nil || r.handoff.ID != id {
		return errors.New("交接已变化，请刷新")
	}
	h := r.handoff
	if h.Running || h.Revision != rev {
		return errors.New("所选工作区 HEAD 与交接版本不同，请核对提交")
	}
	item := &h.Test
	if run == h.Review.Run {
		item = &h.Review
	}
	if item.Run != run || item.Result != "" {
		return errors.New("无效或已回报的任务")
	}
	item.Result = result
	item.Note = note
	return nil
}

func (d *Desktop) ClearHandoff(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.runs {
		if r.handoff != nil && r.handoff.ID == id {
			if r.handoff.Running {
				return
			}
			r.handoff = nil
		}
	}
}

// Acceptance is a dependent step. Never infer it from a process exit.
func (d *Desktop) AcceptHandoff(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.runs {
		h := r.handoff
		if h == nil || h.ID != id {
			continue
		}
		if h.Accepted || h.Test.Result != "pass" || h.Review.Result != "pass" {
			break
		}
		h.Accepted = true
		return nil
	}
	return errors.New("仅可验收两项均通过且未验收的交接")
}
