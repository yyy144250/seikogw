package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestProject(t *testing.T) {
	tempDB(t)
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	id := uuid.NewString()
	j.Record(insight.Event{ID: "a", Task: insight.Task{ID: id}})
	j.Close()
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		if err := cmd.Run(); err != nil {
			t.Fatal(args, err)
		}
	}
	git("init", "-q")
	git("commit", "--allow-empty", "-qm", "first")
	work := filepath.Join(t.TempDir(), "other")
	git("worktree", "add", "--detach", work)
	git("commit", "--allow-empty", "-qm", "second")
	d := Desktop{chooseRepo: func() (string, error) { return dir, nil }}
	if err = d.Project(id, false); err != nil {
		t.Fatal(err)
	}
	rows, err := d.History()
	if err != nil || len(rows) != 1 || rows[0].ProjectSource != "task" || rows[0].Revision == "" || len(rows[0].ProjectID) != 12 {
		t.Fatal(rows, err)
	}
	if err = d.RenameProject(rows[0].ProjectID, "新名称"); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(work, "sub")
	if err = os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err = os.Symlink(sub, link); err != nil {
		t.Fatal(err)
	}
	d.chooseProject = func() (string, error) { return link, nil }
	if err = d.Project(id, false); err != nil {
		t.Fatal(err)
	}
	h, err := d.History()
	if err != nil || h[0].Revision == "" || h[0].Revision == rows[0].Revision || h[0].Project != "新名称 / "+rows[0].ProjectID {
		t.Fatal(h, err)
	}
	if err = d.Project(id, true); err != nil {
		t.Fatal(err)
	}
	h, _ = d.History()
	if h[0].Revision != "" || h[0].ProjectID != "" || h[0].ProjectSource != "" {
		t.Fatal(h)
	}
}

func TestProjectPlainDirectory(t *testing.T) {
	tempDB(t)
	a, b := filepath.Join(t.TempDir(), "same"), filepath.Join(t.TempDir(), "same")
	for _, dir := range []string{a, b} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	first, rev, err := identifyProject(a)
	if err != nil || first == "" || rev != "" {
		t.Fatal(first, rev, err)
	}
	second, _, err := identifyProject(b)
	if err != nil || first == second {
		t.Fatal(second, err)
	}
	if runtime.GOOS != "darwin" {
		return
	}
	moved := a + "-moved"
	if err = os.Rename(a, moved); err != nil {
		t.Fatal(err)
	}
	if got, _, err := identifyProject(moved); err != nil || got != first {
		t.Fatal(got, err)
	}
	if err = os.Mkdir(a, 0700); err != nil {
		t.Fatal(err)
	}
	if got, _, err := identifyProject(a); err != nil || got == first {
		t.Fatal(got, err)
	}
}
