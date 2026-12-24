package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestHandoff(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	repo := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
		check(cmd.Run())
	}
	git("init", "-q")
	git("commit", "--allow-empty", "-m", "first")
	d.chooseRepo = func() (string, error) { return filepath.Abs(repo) }
	check(d.StartUnified(freeCatalogPort(t)))
	a, e := d.CreateRun("test", "codex", model, 5, 0)
	check(e)
	b, e := d.CreateRun("review", "claude", model, 10, 0)
	check(e)
	if d.StartHandoff(a, a) == nil {
		t.Fatal("same worker")
	}
	check(d.StartHandoff(a, b))
	h := d.runs[a].handoff
	if h == nil || h != d.runs[b].handoff || h.Revision == "" {
		t.Fatal(h)
	}
	snap := d.runViews()[0]
	check(d.ReportCheck(h.ID, a, "pass", "unit tests"))
	if snap.Handoff.Test.Result != "" || d.ReportCheck(h.ID, a, "fail", "duplicate") == nil {
		t.Fatal("mutable snapshot or duplicate")
	}
	git("commit", "--allow-empty", "-m", "second")
	if d.ReportCheck(h.ID, b, "pass", "wrong revision") == nil {
		t.Fatal("accepted wrong version")
	}
	git("checkout", "--detach", h.Revision)
	check(d.ReportCheck(h.ID, b, "fail", "needs changes"))
	if h.Test.Result != "pass" || h.Review.Result != "fail" {
		t.Fatal(h)
	}
	d.ClearHandoff(h.ID)
	check(d.StartHandoff(a, b))
	if d.ReportCheck(h.ID, b, "pass", "stale") == nil {
		t.Fatal("stale report")
	}
}

func TestParentDependencies(t *testing.T) {
	h := &Handoff{ID: "parent", Test: CheckResult{Result: "pass"}}
	d := &Desktop{runs: map[string]*taskRun{"a": {handoff: h}}}
	for _, s := range []string{"", "fail"} {
		h.Review.Result = s
		if d.AcceptHandoff(h.ID) == nil {
			t.Fatal(s)
		}
	}
	h.Review.Result = "pass"
	if d.AcceptHandoff(h.ID) != nil || !h.Accepted || d.AcceptHandoff(h.ID) == nil {
		t.Fatal("acceptance")
	}
}

func TestCheckTrees(t *testing.T) {
	dir := t.TempDir()
	if exec.Command("git", "init", "-q", dir).Run() != nil || exec.Command("git", "-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.org", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "--allow-empty", "-qm", "base").Run() != nil {
		t.Fatal("fixture")
	}
	_, rev, _ := checkoutRevision(dir)
	trees, e := newCheckTrees(t.Context(), dir, rev)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(trees.dirs[0], "local")
	if os.WriteFile(path, []byte("test"), 0600) != nil {
		t.Fatal("write")
	}
	if _, e = os.Stat(filepath.Join(trees.dirs[1], "local")); !os.IsNotExist(e) {
		t.Fatal("shared")
	}
	if trees.close() == nil || trees.dirs[1] != "" {
		t.Fatal("dirty cleanup")
	}
	if os.Remove(path) != nil || trees.close() != nil {
		t.Fatal("cleanup")
	}
}
