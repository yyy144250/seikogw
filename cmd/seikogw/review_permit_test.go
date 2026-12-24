package main

import (
	"os/exec"
	"testing"
)

func TestReviewPermit(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	must(exec.Command("git", "init", "-q", dir).Run())
	must(exec.Command("git", "-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "--allow-empty", "-qm", "init").Run())
	d.chooseRepo = func() (string, error) { return dir, nil }
	must(d.StartUnified(freeCatalogPort(t)))
	must(d.StartSharing("127.0.0.1"))
	defer d.StopSharing()
	id, e := d.CreateRun("review", "codex", model, 5, 0)
	must(e)
	other, e := d.CreateRun("other", "codex", model, 0, 0)
	must(e)
	if _, e = d.ReviewInvitation(other); e == nil {
		t.Fatal("unbounded")
	}
	raw, e := d.ReviewInvitation(id)
	must(e)
	b := new(Desktop)
	must(b.PairReview(raw))
	grant := d.Devices().Granted[0]
	rows, e := b.PeerTasks(grant)
	must(e)
	if len(rows) != 1 || rows[0].ID != id {
		t.Fatal(rows)
	}
	_, e = d.ReviewInvitation(id)
	must(e)
	rows, e = b.PeerTasks(grant)
	must(e)
	if len(rows) != 0 {
		t.Fatal("obsolete review")
	}
}
