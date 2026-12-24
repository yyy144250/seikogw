package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestParallelChecks(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	repo := t.TempDir()
	must(exec.Command("git", "init", "-q", repo).Run())
	must(exec.Command("git", "-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.org", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "--allow-empty", "-qm", "base").Run())
	d.chooseRepo = func() (string, error) { return repo, nil }
	must(d.StartUnified(freeCatalogPort(t)))
	a, e := d.CreateRun("test", "codex", model, 3, 0)
	must(e)
	b, e := d.CreateRun("review", "codex", model, 4, 0)
	must(e)
	must(d.StartHandoff(a, b))
	h := d.runs[a].handoff
	barrier := t.TempDir()
	for i, id := range []string{a, b} {
		l := &d.runs[id].launch
		l.content = []byte("#!/bin/sh\nset -eu\ntouch " + quote(barrier+"/"+id) + "\nfor i in $(seq 1 100); do if [ -f " + quote(barrier+"/"+[]string{b, a}[i]) + " ]; then echo PASS; echo evidence; exit 0; fi; sleep 0.02; done; exit 1\n")
		must(os.WriteFile(l.path, l.content, 0700))
	}
	must(d.ParallelChecks(h.ID, false))
	if d.ParallelChecks(h.ID, false) == nil {
		t.Fatal("duplicate")
	}
	for range 500 {
		d.mu.Lock()
		snap := *h
		d.mu.Unlock()
		if !snap.Running {
			if snap.Test.Suggestion != "建议通过" || snap.Review.Evidence != "evidence" || snap.Test.Result != "" {
				t.Fatal(snap)
			}
			if snap.Status != "已完成执行，请核对结果" {
				t.Fatal(snap.Status)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timeout")
}

func TestIncompleteAdvice(t *testing.T) {
	for _, s := range []string{"PASS", "success", "FAIL", "PASSING\ntext"} {
		var o reviewOutput
		o.Write([]byte(s))
		if v, _ := checkAdvice(o, false); v != "需人工复核" {
			t.Fatal(v)
		}
	}
}
